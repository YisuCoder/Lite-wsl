package wsl

import (
	"fmt"
	"strings"
	"testing"
)

func BenchmarkParseVerbose(b *testing.B) {
	var text strings.Builder
	text.WriteString("NAME STATE VERSION\n")
	for i := 0; i < 200; i++ {
		fmt.Fprintf(&text, " Work Distro %03d     Running    2\n", i)
	}
	data := text.String()
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		_ = ParseVerbose(data)
	}
}
func BenchmarkDecodeUTF16(b *testing.B) {
	data := utf16le(strings.Repeat("发行版 Ubuntu 运行中 2\r\n", 200))
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		_ = Decode(data)
	}
}
