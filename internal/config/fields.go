package config

import (
	"errors"
	"regexp"
	"strconv"
	"strings"
)

var configSize = regexp.MustCompile(`(?i)^[0-9]+(KB|MB|GB|TB)?$`)
var configUser = regexp.MustCompile(`^[a-z_][a-z0-9_-]*[$]?$`)

// UpdateField 仅用于明确支持的结构化字段，高级文本仍保留未知键。
func UpdateField(text, section, key, value string) (string, error) {
	if strings.ContainsAny(value, "\r\n\x00") {
		return "", errors.New("字段不能包含换行或 NUL")
	}
	value = strings.TrimSpace(value)
	switch section + "." + key {
	case "wsl2.memory", "wsl2.swap":
		if !configSize.MatchString(value) {
			return "", errors.New("容量格式无效，例如 8GB 或 0")
		}
	case "wsl2.processors":
		n, e := strconv.Atoi(value)
		if e != nil || n < 1 || n > 1024 {
			return "", errors.New("CPU 数量应为 1–1024 的整数")
		}
	case "wsl2.networkingMode":
		switch value {
		case "nat", "mirrored", "virtioproxy", "consomme", "none":
		default:
			return "", errors.New("网络模式应为 nat / mirrored / virtioproxy / consomme / none")
		}
	case "boot.systemd", "interop.enabled", "interop.appendWindowsPath", "automount.enabled":
		if value != "true" && value != "false" {
			return "", errors.New("布尔字段应为 true 或 false")
		}
	case "user.default":
		if !configUser.MatchString(value) {
			return "", errors.New("Linux 用户名无效")
		}
	default:
		return "", errors.New("不支持的结构化字段")
	}
	doc, e := Parse([]byte(text))
	if e != nil {
		return "", e
	}
	if e = doc.Set(section, key, value); e != nil {
		return "", e
	}
	return string(doc.Bytes()), nil
}
