package config

import (
	"bytes"
	"strings"
	"testing"
)

func TestRoundTripPreservesUnknownAndComments(t *testing.T) {
	src := "# 顶部注释\r\n[wsl2]\r\nmemory=4GB # 保留 # 行内\r\nunknown.key = keep\r\n\r\n[boot]\r\ncommand=old\r\n"
	d, e := Parse([]byte(src))
	if e != nil {
		t.Fatal(e)
	}
	if v, _ := d.Get("wsl2", "memory"); v != "4GB" {
		t.Fatalf("memory=%q", v)
	}
	if e := d.Set("wsl2", "memory", "8GB"); e != nil {
		t.Fatal(e)
	}
	if e := d.Set("boot", "command", ""); e == nil {
		t.Fatal("空值应被拒绝")
	}
	if e := d.Set("boot", "systemd", "true"); e != nil {
		t.Fatal(e)
	}
	out := string(d.Bytes())
	for _, want := range []string{"# 顶部注释", "unknown.key = keep", "memory = 8GB # 保留 # 行内", "systemd = true", "\r\n"} {
		if !strings.Contains(out, want) {
			t.Fatalf("缺少 %q:\n%s", want, out)
		}
	}
	d2, _ := Parse(d.Bytes())
	if v, _ := d2.Get("boot", "systemd"); v != "true" {
		t.Fatalf("roundtrip %q", v)
	}
	if bytes.Contains(d.Bytes(), []byte("\n\n\n")) {
		t.Fatal("空行被破坏")
	}
	if e := d.Set("wsl2", "bad\nkey", "x"); e == nil {
		t.Fatal("键注入应被拒绝")
	}
}
func TestMissingSectionAndEmpty(t *testing.T) {
	d, _ := Parse(nil)
	if e := d.Set("wsl2", "swap", "0"); e != nil {
		t.Fatal(e)
	}
	if string(d.Bytes()) != "[wsl2]\nswap = 0\n" {
		t.Fatalf("%q", d.Bytes())
	}
	if _, ok := d.Get("wsl2", "none"); ok {
		t.Fatal("不存在的键")
	}
}
