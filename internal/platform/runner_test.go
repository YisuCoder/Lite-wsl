package platform

import (
	"bytes"
	"strings"
	"testing"
)

func TestCappedBufferTruncatesWithoutShortWrite(t *testing.T) {
	var b cappedBuffer
	b.limit = 8
	for _, p := range [][]byte{[]byte("12345"), []byte("67890"), []byte("abc")} {
		n, err := b.Write(p)
		if err != nil || n != len(p) {
			t.Fatalf("Write 必须吞掉全部输入以避免管道阻塞: n=%d err=%v", n, err)
		}
	}
	got := b.Bytes()
	if !bytes.HasPrefix(got, []byte("12345678")) {
		t.Fatalf("未保留前缀: %q", got)
	}
	if len(got) != 8+len(outputTruncatedMarker) {
		t.Fatalf("截断长度错误: %d", len(got))
	}
	if !strings.Contains(string(got), "输出已截断") {
		t.Fatalf("缺少截断标记: %q", got)
	}
}

func TestCappedBufferKeepsSmallOutputIntact(t *testing.T) {
	var b cappedBuffer
	b.limit = 8
	_, _ = b.Write([]byte("1234"))
	_, _ = b.Write([]byte("5678"))
	if got := string(b.Bytes()); got != "12345678" {
		t.Fatalf("恰好达到上限不应标记截断: %q", got)
	}
}
