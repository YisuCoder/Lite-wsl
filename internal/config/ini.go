package config

import (
	"errors"
	"strings"
)

// Document 保留原始行、注释、未知键与换行风格，只修改目标键。
type Document struct {
	lines        []string
	newline      string
	finalNewline bool
	sections     map[string]map[string]int
}

func Parse(data []byte) (*Document, error) {
	text := strings.TrimPrefix(string(data), "\ufeff")
	if strings.ContainsRune(text, '\x00') {
		return nil, errors.New("配置包含 NUL 字节")
	}
	d := &Document{newline: "\n", sections: map[string]map[string]int{}}
	if strings.Contains(text, "\r\n") {
		d.newline = "\r\n"
	}
	d.finalNewline = strings.HasSuffix(text, "\n")
	text = strings.TrimSuffix(text, "\n")
	text = strings.TrimSuffix(text, "\r")
	if text != "" {
		d.lines = strings.Split(text, "\n")
		for i := range d.lines {
			d.lines[i] = strings.TrimSuffix(d.lines[i], "\r")
		}
	}
	cur := ""
	for i, line := range d.lines {
		t := strings.TrimSpace(line)
		if strings.HasPrefix(t, "[") && strings.HasSuffix(t, "]") {
			cur = strings.TrimSpace(t[1 : len(t)-1])
			if d.sections[cur] == nil {
				d.sections[cur] = map[string]int{}
			}
			continue
		}
		if cur == "" || t == "" || strings.HasPrefix(t, "#") || strings.HasPrefix(t, ";") {
			continue
		}
		if k, _, ok := strings.Cut(t, "="); ok {
			d.sections[cur][strings.TrimSpace(k)] = i
		}
	}
	return d, nil
}

func valid(s string) error {
	if s == "" || strings.ContainsAny(s, "\r\n\x00") {
		return errors.New("值不能为空或包含换行/NUL")
	}
	return nil
}
func validKey(s string) error {
	if s == "" || strings.ContainsAny(s, "\r\n\x00[]=") {
		return errors.New("键名非法")
	}
	return nil
}

func (d *Document) Get(section, key string) (string, bool) {
	m := d.sections[section]
	if m == nil {
		return "", false
	}
	i, ok := m[key]
	if !ok {
		return "", false
	}
	_, v, _ := strings.Cut(d.lines[i], "=")
	v = strings.TrimSpace(v)
	if j := strings.Index(v, " #"); j >= 0 {
		v = v[:j]
	}
	if j := strings.Index(v, " ;"); j >= 0 {
		v = v[:j]
	}
	return strings.TrimSpace(v), true
}

func (d *Document) Set(section, key, value string) error {
	if e := validKey(key); e != nil {
		return e
	}
	if e := valid(value); e != nil {
		return e
	}
	if d.sections[section] == nil {
		d.sections[section] = map[string]int{}
	}
	if i, ok := d.sections[section][key]; ok {
		old := d.lines[i]
		comment := ""
		_, v, _ := strings.Cut(old, "=")
		if j := strings.Index(v, " #"); j >= 0 {
			comment = v[j:]
		}
		d.lines[i] = key + " = " + value + comment
		return nil
	}
	// 在所属节的最后一个非空行后插入，而不是无差别追加到文件末尾。
	start := -1
	for i, line := range d.lines {
		t := strings.TrimSpace(line)
		if strings.HasPrefix(t, "[") && strings.HasSuffix(t, "]") && strings.TrimSpace(t[1:len(t)-1]) == section {
			start = i
			break
		}
	}
	at := len(d.lines)
	if start >= 0 {
		at = start + 1
		for i := start + 1; i < len(d.lines); i++ {
			t := strings.TrimSpace(d.lines[i])
			if strings.HasPrefix(t, "[") && strings.HasSuffix(t, "]") {
				break
			}
			if t != "" {
				at = i + 1
			}
		}
	} else {
		if len(d.lines) > 0 && strings.TrimSpace(d.lines[len(d.lines)-1]) != "" {
			d.lines = append(d.lines, "")
			at = len(d.lines)
		}
		d.lines = append(d.lines, "["+section+"]")
		at = len(d.lines)
	}
	d.lines = append(d.lines, "")
	copy(d.lines[at+1:], d.lines[at:])
	d.lines[at] = key + " = " + value
	for sec, m := range d.sections {
		for k, i := range m {
			if i >= at {
				m[k] = i + 1
			}
		}
		_ = sec
	}
	d.sections[section][key] = at
	return nil
}

func (d *Document) Bytes() []byte {
	out := strings.Join(d.lines, d.newline)
	if d.finalNewline || len(d.lines) > 0 {
		out += d.newline
	}
	return []byte(out)
}
func (d *Document) Newline() string { return d.newline }
