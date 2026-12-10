package wsl

import (
	"bytes"
	"encoding/binary"
	"strings"
	"unicode/utf16"
	"unicode/utf8"
)

func Decode(b []byte) string {
	if bytes.HasPrefix(b, []byte{0xef, 0xbb, 0xbf}) {
		return string(b[3:])
	}
	bom := bytes.HasPrefix(b, []byte{0xff, 0xfe})
	if bom {
		b = b[2:]
	}
	odd, all := 0, 0
	for i, v := range b {
		if v == 0 {
			all++
			if i%2 == 1 {
				odd++
			}
		}
	}
	if bom || (len(b)%2 == 0 && ((all > 0 && odd*10 >= all*9) || !utf8.Valid(b))) {
		u := make([]uint16, len(b)/2)
		for i := range u {
			u[i] = binary.LittleEndian.Uint16(b[i*2:])
		}
		return string(utf16.Decode(u))
	}
	return strings.ToValidUTF8(string(b), "�")
}
