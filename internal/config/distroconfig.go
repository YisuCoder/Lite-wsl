package config

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"lite-wsl/internal/wsl"
)

type Executor interface {
	Exec(ctx context.Context, d wsl.Distro, root bool, input []byte, args ...string) (string, error)
}

// IdentityResolver 由后端客户端（wsl.Client）实现。存在时，读写 wsl.conf 之前会核对
// 目标仍是同一个发行版（GUID 优先），避免把配置写进同名但已重新注册的发行版。
type IdentityResolver interface {
	Resolve(ctx context.Context, d wsl.Distro) (wsl.Distro, error)
}

func resolveDistro(ctx context.Context, ex Executor, d wsl.Distro) (wsl.Distro, error) {
	r, ok := ex.(IdentityResolver)
	if !ok {
		return d, nil
	}
	x, e := r.Resolve(ctx, d)
	if e != nil {
		return d, fmt.Errorf("核对目标发行版: %w", e)
	}
	return x, nil
}

// ReadDistroConfig 只读取 /etc/wsl.conf，缺失时返回空文档而不是报错。
func ReadDistroConfig(ctx context.Context, ex Executor, d wsl.Distro) (*Document, bool, error) {
	d, e := resolveDistro(ctx, ex, d)
	if e != nil {
		return nil, false, e
	}
	out, e := ex.Exec(ctx, d, true, nil, "sh", "-c", "if [ -f /etc/wsl.conf ]; then cat /etc/wsl.conf; fi")
	if e != nil {
		return nil, false, fmt.Errorf("读取 wsl.conf: %w", e)
	}
	if len(out) > MaxConfigBytes {
		return nil, false, errors.New("wsl.conf 超过 1 MiB，拒绝载入")
	}
	doc, e := Parse([]byte(out))
	if e != nil {
		return nil, false, e
	}
	return doc, strings.TrimSpace(out) != "", nil
}

// WriteDistroConfig 以 root 写入，先在同目录备份，再原子替换；不保存任何口令。
// 注意：这是不带冲突检测的写入路径，界面应优先使用 WriteDistroChecked。
func WriteDistroConfig(ctx context.Context, ex Executor, d wsl.Distro, doc *Document) (string, error) {
	if doc == nil {
		return "", errors.New("配置为空")
	}
	d, e := resolveDistro(ctx, ex, d)
	if e != nil {
		return "", e
	}
	content := doc.Bytes()
	if len(content) > MaxConfigBytes {
		return "", errors.New("配置超过 1 MiB")
	}
	if _, e := Parse(content); e != nil {
		return "", e
	}
	backup := fmt.Sprintf("/etc/wsl.conf.bak-%d", time.Now().Unix())
	script := "set -e; if [ -f /etc/wsl.conf ]; then cp -p /etc/wsl.conf '" + backup + "'; fi; cat > /etc/wsl.conf.tmp; chmod 644 /etc/wsl.conf.tmp; mv /etc/wsl.conf.tmp /etc/wsl.conf"
	if _, e := ex.Exec(ctx, d, true, content, "sh", "-c", script); e != nil {
		return "", fmt.Errorf("写入 wsl.conf: %w", e)
	}
	return backup, nil
}

// ReadDistroText 返回精确原文，作为冲突检测版本；不存在的文件与空配置均视为空文本。
func ReadDistroText(ctx context.Context, ex Executor, d wsl.Distro) (string, error) {
	d, e := resolveDistro(ctx, ex, d)
	if e != nil {
		return "", e
	}
	out, e := ex.Exec(ctx, d, true, nil, "sh", "-c", "if [ -f /etc/wsl.conf ]; then cat /etc/wsl.conf; fi")
	if e != nil {
		return "", e
	}
	if len(out) > MaxConfigBytes {
		return "", errors.New("wsl.conf 超过 1 MiB，拒绝载入")
	}
	return out, nil
}

// WriteDistroChecked 在同一 root 进程中检查原始摘要、备份并替换。
// 原始摘要在写入临时文件前和替换前各校验一次；本应用写入以目录锁互斥。
func WriteDistroChecked(ctx context.Context, ex Executor, d wsl.Distro, text, original string) (string, error) {
	d, e := resolveDistro(ctx, ex, d)
	if e != nil {
		return "", e
	}
	if _, e := Parse([]byte(text)); e != nil {
		return "", e
	}
	if len(text) > MaxConfigBytes {
		return "", errors.New("配置超过 1 MiB")
	}
	hash := fmt.Sprintf("%x", sha256.Sum256([]byte(original)))
	backup := fmt.Sprintf("/etc/wsl.conf.bak-%d", time.Now().UnixNano())
	script := distroWriteScript(distroWritePaths{
		Conf:   "/etc/wsl.conf",
		Backup: backup,
		Lock:   "/etc/.lite-wsl-conf.lock",
		Hash:   hash,
	})
	if _, e := ex.Exec(ctx, d, true, []byte(text), "sh", "-c", script); e != nil {
		return "", e
	}
	return backup, nil
}

// distroWritePaths 是写入脚本用到的全部路径；抽出来是为了能在临时目录里做真实的脚本测试。
type distroWritePaths struct {
	Conf, Backup, Lock, Hash string
	// Retries/Sleep 控制抢锁重试；零值表示生产默认（3 次，每次 1 秒）。
	Retries int
	Sleep   string
}

// lockStaleSeconds 之后即使锁的持有者仍显示存活也允许回收：
// 断电/强杀后 PID 可能被复用，单靠 kill -0 不可靠。
const lockStaleSeconds = 300

func shQuote(s string) string { return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'" }

// distroWriteScript 生成在发行版内以 root 执行的写入脚本：
//   - 目录锁带 PID 与时间戳；持锁进程已退出或锁超过 lockStaleSeconds 会被回收，
//     强杀/断电不会再永久阻塞后续保存；
//   - 解锁交给 trap，覆盖 EXIT/HUP/INT/TERM；
//   - 原始内容摘要（sha256）在写临时文件前和替换前各校验一次。
//
// 回收陈旧锁的瞬间仍有两个进程同时认为自己是持有者的极小窗口；脚本结尾的两次
// 摘要校验把“互相覆盖对方结果”的后果限制在最后的原子替换上，不会产生半写文件。
func distroWriteScript(p distroWritePaths) string {
	retries := p.Retries
	if retries <= 0 {
		retries = 3
	}
	pause := p.Sleep
	if pause == "" {
		pause = "1"
	}
	conf := shQuote(p.Conf)
	lock := shQuote(p.Lock)
	backup := shQuote(p.Backup)
	return `set -eu
command -v sha256sum >/dev/null || { echo '需要 sha256sum 以安全检测配置冲突' >&2; exit 2; }
conf=` + conf + `
lock=` + lock + `
backup=` + backup + `
hash='` + p.Hash + `'
acquired=0
tmp=''
release() {
 if [ "$acquired" = 1 ]; then rm -rf "$lock" 2>/dev/null || true; acquired=0; fi
 if [ -n "$tmp" ]; then rm -f "$tmp" 2>/dev/null || true; fi
}
trap 'release' EXIT HUP INT TERM
hold_lock() {
 if mkdir "$lock" 2>/dev/null; then
  printf '%s %s\n' "$$" "$(date +%s)" >"$lock/owner" 2>/dev/null || true
  acquired=1
  return 0
 fi
 owner_pid=''
 owner_at=''
 if [ -f "$lock/owner" ]; then read -r owner_pid owner_at <"$lock/owner" 2>/dev/null || true; fi
 now=$(date +%s)
 reclaim=0
 case "$owner_at" in
  ''|*[!0-9]*)
   # 没有可读的持有者信息：只有锁本身足够旧才回收，避免和正在 mkdir 的进程抢锁。
   if [ -n "$(find "$lock" -maxdepth 0 -mmin +5 2>/dev/null)" ]; then reclaim=1; fi ;;
  *)
   age=$((now - owner_at))
   if [ "$age" -gt ` + strconv.Itoa(lockStaleSeconds) + ` ]; then
    reclaim=1
   elif [ -n "$owner_pid" ] && ! kill -0 "$owner_pid" 2>/dev/null; then
    reclaim=1
   fi ;;
 esac
 if [ "$reclaim" != 1 ]; then return 1; fi
 rm -rf "$lock" 2>/dev/null || true
 mkdir "$lock" 2>/dev/null || return 1
 printf '%s %s\n' "$$" "$(date +%s)" >"$lock/owner" 2>/dev/null || true
 acquired=1
 return 0
}
try=0
while [ "$try" -lt ` + strconv.Itoa(retries) + ` ]; do
 if hold_lock; then break; fi
 try=$((try + 1))
 sleep ` + pause + `
done
[ "$acquired" = 1 ] || { echo '配置正在被其他任务写入（锁 '"$lock"'）；如确认没有其他写入，可删除该文件/目录后重试' >&2; exit 3; }
check_version() {
 actual=$(if [ -f "$conf" ]; then cat "$conf"; fi | sha256sum)
 actual=${actual%% *}
 [ "$actual" = "$hash" ] || { echo '配置已被外部修改，请重新读取后合并' >&2; exit 4; }
}
check_version
tmp=$(mktemp "$conf.XXXXXX")
cat > "$tmp"
chmod 644 "$tmp"
check_version
if [ -f "$conf" ]; then cp -p "$conf" "$backup"; fi
mv "$tmp" "$conf"
tmp=''
`
}
