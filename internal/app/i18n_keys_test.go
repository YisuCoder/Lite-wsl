package app

import (
	"os"
	"regexp"
	"strings"
	"testing"

	"lite-wsl/internal/i18n"
)

// 静态扫描 View 中的字面量词条，避免再次出现界面直接显示占位符。
func TestViewI18nKeysExist(t *testing.T) {
	files, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	re := regexp.MustCompile(`a\.t\("([^"]+)"`)
	checked := 0
	for _, f := range files {
		name := f.Name()
		if f.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		body, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range re.FindAllStringSubmatch(string(body), -1) {
			key := m[1]
			// "page."/"nav." 等是动态拼接前缀，具体词条由调用处提供。
			if strings.HasSuffix(key, ".") {
				continue
			}
			checked++
			for _, lang := range []string{"zh", "en"} {
				if strings.Contains(i18n.T(lang, key), "需要添加词条") {
					t.Errorf("%s 引用了缺失词条 %q", name, key)
				}
			}
		}
	}
	if checked < 100 {
		t.Fatalf("扫描到的词条过少: %d", checked)
	}
}
