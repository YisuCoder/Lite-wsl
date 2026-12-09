package config

import (
	"context"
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
