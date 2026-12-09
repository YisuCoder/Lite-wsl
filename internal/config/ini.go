package config

import (
	"errors"
	"strings"
)

type iniLine struct{ body, ending string }

// Document 逐行保存原始结束符，未修改的注释、未知字段、混合换行与 BOM 均原样保留。
type Document struct {
	lines        []iniLine
	newline, bom string
}

func Parse(data []byte) (*Document, error) {
	text := string(data)
	d := &Document{newline: "\n"}
	if strings.HasPrefix(text, "\ufeff") {
		d.bom = "\ufeff"
		text = strings.TrimPrefix(text, "\ufeff")
	}
	if strings.ContainsRune(text, '\x00') {
		return nil, errors.New("配置包含 NUL 字节")
	}
	first := true
	for len(text) > 0 {
		i := strings.IndexByte(text, '\n')
		if i < 0 {
			d.lines = append(d.lines, iniLine{body: text})
			break
		}
		body, ending := text[:i], "\n"
		if strings.HasSuffix(body, "\r") {
			body = strings.TrimSuffix(body, "\r")
			ending = "\r\n"
		}
		if first {
			d.newline = ending
			first = false
		}
		d.lines = append(d.lines, iniLine{body, ending})
		text = text[i+1:]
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
	if s == "" || strings.ContainsAny(s, "\r\n\x00[]=;") {
		return errors.New("键名非法")
	}
	return nil
}
func sectionName(line string) (string, bool) {
	t := strings.TrimSpace(line)
	if strings.HasPrefix(t, "[") && strings.HasSuffix(t, "]") {
		return strings.TrimSpace(t[1 : len(t)-1]), true
	}
	return "", false
}
func splitComment(v string) (string, string) {
	at := -1
	for _, mark := range []string{" #", " ;"} {
		if i := strings.Index(v, mark); i >= 0 && (at < 0 || i < at) {
			at = i
		}
	}
	if at >= 0 {
		return v[:at], v[at:]
	}
	return v, ""
}
func (d *Document) find(section, key string) (index, start, end int) {
	index, start, end = -1, -1, len(d.lines)
	current := ""
	for i, line := range d.lines {
		if sec, ok := sectionName(line.body); ok {
			if current == section && start >= 0 {
				end = i
			}
			current = sec
			if sec == section {
				start = i
				end = len(d.lines)
			}
			continue
		}
		t := strings.TrimSpace(line.body)
		if current != section || strings.HasPrefix(t, "#") || strings.HasPrefix(t, ";") {
			continue
		}
		if k, _, ok := strings.Cut(t, "="); ok && strings.TrimSpace(k) == key {
			index = i
		}
	}
	return
}
func (d *Document) Get(section, key string) (string, bool) {
	i, _, _ := d.find(section, key)
	if i < 0 {
		return "", false
	}
	_, v, _ := strings.Cut(d.lines[i].body, "=")
	v, _ = splitComment(v)
	return strings.TrimSpace(v), true
}
func (d *Document) Set(section, key, value string) error {
	if e := validKey(section); e != nil {
		return e
	}
	if e := validKey(key); e != nil {
		return e
	}
	if e := valid(value); e != nil {
		return e
	}
	i, start, end := d.find(section, key)
	if i >= 0 {
		_, v, _ := strings.Cut(d.lines[i].body, "=")
		_, comment := splitComment(v)
		d.lines[i].body = key + " = " + value + comment
		return nil
	}
	final := len(d.lines) == 0 || d.lines[len(d.lines)-1].ending != ""
	if start < 0 {
		if len(d.lines) > 0 {
			d.lines[len(d.lines)-1].ending = d.newline
			if strings.TrimSpace(d.lines[len(d.lines)-1].body) != "" {
				d.lines = append(d.lines, iniLine{"", d.newline})
			}
		}
		d.lines = append(d.lines, iniLine{"[" + section + "]", d.newline})
		ending := ""
		if final {
			ending = d.newline
		}
		d.lines = append(d.lines, iniLine{key + " = " + value, ending})
		return nil
	}
	at := end
	for at > start+1 && strings.TrimSpace(d.lines[at-1].body) == "" {
		at--
	}
	ending := d.newline
	if at == len(d.lines) {
		if at > 0 && d.lines[at-1].ending == "" {
			d.lines[at-1].ending = d.newline
		}
		if !final {
			ending = ""
		}
	}
	d.lines = append(d.lines, iniLine{})
	copy(d.lines[at+1:], d.lines[at:])
	d.lines[at] = iniLine{key + " = " + value, ending}
	return nil
}
func (d *Document) Bytes() []byte {
	var out strings.Builder
	out.WriteString(d.bom)
	for _, line := range d.lines {
		out.WriteString(line.body)
		out.WriteString(line.ending)
	}
	return []byte(out.String())
}
func (d *Document) Newline() string { return d.newline }
