package i18n

import (
	"strings"
	"testing"
)

func TestCatalogComplete(t *testing.T) {
	if len(messages) < 60 {
		t.Fatalf("词条过少: %d", len(messages))
	}
	for k, v := range messages {
		if strings.TrimSpace(v[0]) == "" || strings.TrimSpace(v[1]) == "" {
			t.Errorf("%s 缺少翻译", k)
		}
		if v[0] == v[1] && !strings.Contains(k, "app.title") {
			t.Errorf("%s 中英相同: %q", k, v[0])
		}
	}
	if T("zh", "nav.distros") != "发行版" || T("en", "nav.distros") != "Distributions" {
		t.Fatal("lookup")
	}
	if got := T("en", "distro.version", 2); got != "Version 2" {
		t.Fatal(got)
	}
	if T("en", "missing.key") == "missing.key" {
		t.Fatal("缺失 key 应显式标记")
	}
}
