package theme

import (
	"encoding/json"
	"os"
	"testing"
)

// 生成表必须与 docs/classic-themes.json 完全一致，避免手改色值后漂移。
func TestGeneratedThemesMatchClassicJSON(t *testing.T) {
	b, err := os.ReadFile("../../docs/classic-themes.json")
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Themes []struct {
			ID, Name, Appearance                                     string
			Page, Sidebar, Surface, Raise, Border                    string
			Text, Muted, Accent, Success, Warning, Danger, Selection string
		} `json:"themes"`
	}
	if err := json.Unmarshal(b, &doc); err != nil {
		t.Fatal(err)
	}
	if len(doc.Themes) != len(Themes) {
		t.Fatalf("主题数量不一致: json=%d go=%d", len(doc.Themes), len(Themes))
	}
	for i, want := range doc.Themes {
		got := Themes[i]
		if got.ID != want.ID || got.Name != want.Name || got.Appearance != want.Appearance ||
			got.Page != want.Page || got.Sidebar != want.Sidebar || got.Surface != want.Surface || got.Raise != want.Raise ||
			got.Border != want.Border || got.Text != want.Text || got.Muted != want.Muted || got.Accent != want.Accent ||
			got.Success != want.Success || got.Warning != want.Warning || got.Danger != want.Danger || got.Selection != want.Selection {
			t.Fatalf("第 %d 套主题与 JSON 不一致: %+v", i, got)
		}
	}
	if len(Classic) != 6 || len(Themes) != 6 {
		t.Fatalf("只允许 6 套经典主题: %d/%d", len(Classic), len(Themes))
	}
}

func TestOneDarkProUsesClassicBlueAccent(t *testing.T) {
	th, ok := Lookup("one-dark-pro")
	if !ok || th.Accent != "#61afef" {
		t.Fatalf("One Dark Pro 强调色应为经典蓝 #61afef: %+v", th)
	}
	if th.Appearance != "dark" || Default != "dark" {
		t.Fatalf("默认主题或外观错误: %+v default=%s", th, Default)
	}
}

func TestNormalizeFallsBackToDefault(t *testing.T) {
	for _, id := range []string{"", "dark-catppuccin", "light-nord", "nonsense", "SYSTEM"} {
		if got := Normalize(id); got != Default {
			t.Fatalf("Normalize(%q)=%q，应为 %q", id, got, Default)
		}
	}
	if Normalize("nord") != "nord" || !Valid("system") || !Valid("dark") {
		t.Fatal("合法主题被拒绝")
	}
}

func TestFixedThemesIgnoreSystemAppearance(t *testing.T) {
	for _, th := range Themes {
		if !IsDark(th.ID, false) || !IsDark(th.ID, true) {
			t.Fatalf("%s 应固定为深色", th.ID)
		}
	}
	if !IsDark("system", true) || IsDark("system", false) || !IsDark("dark", false) || IsDark("light", true) {
		t.Fatal("system/light/dark 外观解析错误")
	}
}
