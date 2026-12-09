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

func TestExactRoundtripAndStructuredPreservation(t *testing.T) {
	for _, text := range []string{"\ufeff[wsl2]\r\nunknown=keep ; 原注释", "[boot]\nsystemd=true"} {
		doc, e := Parse([]byte(text))
		if e != nil {
			t.Fatal(e)
		}
		if string(doc.Bytes()) != text {
			t.Fatalf("原文被改变: %q", doc.Bytes())
		}
	}
	text := "; 用户设置\r\n[wsl2]\r\nmemory=4GB ; 保留\r\nunknown=42\r\n"
	updated, e := UpdateField(text, "wsl2", "memory", "8GB")
	if e != nil {
		t.Fatal(e)
	}
	if !strings.Contains(updated, "; 保留") || !strings.Contains(updated, "unknown=42") || !strings.Contains(updated, "\r\n") {
		t.Fatal(updated)
	}
	if _, e := UpdateField(text, "wsl2", "processors", "0"); e == nil {
		t.Fatal("无效 CPU 被接受")
	}
	if _, e := UpdateField(text, "wsl2", "networkingMode", "mirrored\n[boot]"); e == nil {
		t.Fatal("注入被接受")
	}
}

func TestMixedNewlinesPreserved(t *testing.T) {
	text := "\ufeff# first\r\n[wsl2]\nmemory=4GB ; 注释\r\nunknown=x\n[last]\r\nkey=value"
	d, e := Parse([]byte(text))
	if e != nil {
		t.Fatal(e)
	}
	if string(d.Bytes()) != text {
		t.Fatal("混合换行往返被改变")
	}
	d.Set("wsl2", "memory", "8GB")
	expected := strings.Replace(text, "memory=4GB ; 注释", "memory = 8GB ; 注释", 1)
	if string(d.Bytes()) != expected {
		t.Fatalf("%q", d.Bytes())
	}
	d.Set("wsl2", "processors", "4")
	if !strings.Contains(string(d.Bytes()), "unknown=x\n") {
		t.Fatal("未知行换行被改写")
	}
	if e := d.Set("bad\n[boot]", "x", "y"); e == nil {
		t.Fatal("节注入未拒绝")
	}
}
