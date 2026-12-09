package config

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"strings"
	"time"

	"lite-wsl/internal/wsl"
)

type Executor interface {
	Exec(ctx context.Context, d wsl.Distro, root bool, input []byte, args ...string) (string, error)
}

// ReadDistroConfig 只读取 /etc/wsl.conf，缺失时返回空文档而不是报错。
func ReadDistroConfig(ctx context.Context, ex Executor, d wsl.Distro) (*Document, bool, error) {
	out, e := ex.Exec(ctx, d, true, nil, "sh", "-c", "if [ -f /etc/wsl.conf ]; then cat /etc/wsl.conf; fi")
	if e != nil {
		return nil, false, fmt.Errorf("读取 wsl.conf: %w", e)
	}
	doc, e := Parse([]byte(out))
	if e != nil {
		return nil, false, e
	}
	return doc, strings.TrimSpace(out) != "", nil
}

// WriteDistroConfig 以 root 写入，先在同目录备份，再原子替换；不保存任何口令。
func WriteDistroConfig(ctx context.Context, ex Executor, d wsl.Distro, doc *Document) (string, error) {
	if doc == nil {
		return "", errors.New("配置为空")
	}
	content := doc.Bytes()
	if len(content) > 1<<20 {
		return "", errors.New("配置超过 1 MiB")
	}
	if _, e := Parse(content); e != nil {
		return "", e
	}
	backup := fmt.Sprintf("/etc/wsl.conf.bak-%d", time.Now().Unix())
	script := "set -e; if [ -f /etc/wsl.conf ]; then cp -p /etc/wsl.conf " + backup + "; fi; cat > /etc/wsl.conf.tmp; chmod 644 /etc/wsl.conf.tmp; mv /etc/wsl.conf.tmp /etc/wsl.conf"
	if _, e := ex.Exec(ctx, d, true, content, "sh", "-c", script); e != nil {
		return "", fmt.Errorf("写入 wsl.conf: %w", e)
	}
	return backup, nil
}

// ReadDistroText 返回精确原文，作为冲突检测版本；不存在的文件与空配置均视为空文本。
func ReadDistroText(ctx context.Context, ex Executor, d wsl.Distro) (string, error) {
	return ex.Exec(ctx, d, true, nil, "sh", "-c", "if [ -f /etc/wsl.conf ]; then cat /etc/wsl.conf; fi")
}

// WriteDistroChecked 在同一 root 进程中检查原始摘要、备份并替换。
// 原始摘要在写入临时文件前和替换前各校验一次；本应用写入以目录锁互斥。
func WriteDistroChecked(ctx context.Context, ex Executor, d wsl.Distro, text, original string) (string, error) {
	if _, e := Parse([]byte(text)); e != nil {
		return "", e
	}
	if len(text) > 1<<20 {
		return "", errors.New("配置超过 1 MiB")
	}
	hash := fmt.Sprintf("%x", sha256.Sum256([]byte(original)))
	backup := fmt.Sprintf("/etc/wsl.conf.bak-%d", time.Now().UnixNano())
	script := `set -eu
command -v sha256sum >/dev/null || { echo '需要 sha256sum 以安全检测配置冲突' >&2; exit 2; }
mkdir /etc/.lite-wsl-conf.lock || { echo '配置正在被其他任务写入' >&2; exit 3; }
tmp=''
trap 'test -z "$tmp" || rm -f "$tmp"; rmdir /etc/.lite-wsl-conf.lock' EXIT HUP INT TERM
check_version() {
 actual=$(if [ -f /etc/wsl.conf ]; then cat /etc/wsl.conf; fi | sha256sum)
 actual=${actual%% *}
 [ "$actual" = '` + hash + `' ] || { echo '配置已被外部修改，请重新读取后合并' >&2; exit 4; }
}
check_version
tmp=$(mktemp /etc/.wsl.conf.XXXXXX)
cat > "$tmp"
chmod 644 "$tmp"
check_version
if [ -f /etc/wsl.conf ]; then cp -p /etc/wsl.conf '` + backup + `'; fi
mv "$tmp" /etc/wsl.conf
tmp=''
`
	if _, e := ex.Exec(ctx, d, true, []byte(text), "sh", "-c", script); e != nil {
		return "", e
	}
	return backup, nil
}
