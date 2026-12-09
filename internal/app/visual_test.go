package app

import (
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"
	"lite-wsl/internal/wsl"
)

func previewApp(t *testing.T) *App {
	t.Helper()
	fb := &fakeBackend{distros: []wsl.Distro{
		{Name: "Ubuntu", State: wsl.Running, Version: 2, Default: true},
		{Name: "Debian", State: wsl.Stopped, Version: 2},
		{Name: "Ubuntu-Work", State: wsl.Running, Version: 2},
	}}
	a, _ := newTestApp(t, fb)
	// 预览只注入测试夹具，应用正式运行不生成这些数据。
	a.Resources = map[string]wsl.Resources{
		"Ubuntu":      {Memory: "MemTotal:  8388608 kB\nMemAvailable:  6291456 kB", Disk: "Filesystem Size Used Avail Use% Mounted on\n/dev/sdc 256G 18G 238G 8% /", Load: "0.12 0.08 0.04 1/120 2048"},
		"Ubuntu-Work": {Memory: "MemTotal:  8388608 kB\nMemAvailable:  6291456 kB", Disk: "Filesystem Size Used Avail Use% Mounted on\n/dev/sdd 128G 12G 116G 10% /", Load: "0.04 0.06 0.02 1/96 1024"},
	}
	a.RebuildResourceLabels()
	return a
}

// TestExportPreviews 使用应用同一个 View 渲染，只有显式指定目录才写预览产物。
func TestExportPreviews(t *testing.T) {
	dir := os.Getenv("LITE_WSL_PREVIEW_DIR")
	if dir == "" {
		t.Skip("设置 LITE_WSL_PREVIEW_DIR 可导出真实 View PNG")
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	for _, scene := range []struct {
		name, page    string
		dark          bool
		width, height float32
	}{
		{"distros-light", "distros", false, 1440, 1000},
		{"distros-dark", "distros", true, 1440, 1000},
		{"settings-light", "settings", false, 1440, 1180},
		{"settings-dark", "settings", true, 1440, 1180},
		{"distros-narrow", "distros", false, 1000, 900},
		{"backup-light", "backup", false, 1440, 1000},
		{"install-dark", "install", true, 1440, 1000},
		{"actions-light", "actions", false, 1440, 1000},
		{"confirm-dark", "distros", true, 1440, 1000},
	} {
		t.Run(scene.name, func(t *testing.T) {
			a := previewApp(t)
			a.Page = scene.page
			if scene.page == "distros" && scene.name != "confirm-dark" {
				a.Select("Ubuntu")
				a.DetailOpen = true
			}
			if scene.name == "install-dark" {
				a.Online = []wsl.Online{{Name: "Ubuntu-24.04", Description: "Ubuntu 24.04 LTS"}, {Name: "Debian", Description: "Debian GNU/Linux"}}
			}
			if scene.name == "confirm-dark" {
				a.AskLifecycle("unregister", a.Distros[1])
			}
			tt := ui.NewTesterWith(a.View, int(scene.width), int(scene.height), ui.TesterOptions{Dark: scene.dark})
			tt.SetTitleBar(ui.TitleBar{Height: 36, Right: 138, Bottom: 36})
			if !tt.HasText("Lite WSL") {
				t.Fatal("应用未渲染")
			}
			f, err := os.Create(filepath.Join(dir, scene.name+".png"))
			if err != nil {
				t.Fatal(err)
			}
			if err = png.Encode(f, tt.Image()); err != nil {
				f.Close()
				t.Fatal(err)
			}
			if err = f.Close(); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestFilterEmptyAndDetailsAreSeparate(t *testing.T) {
	a := previewApp(t)
	tt := ui.NewTester(a.View, 1280, 1000)
	if tt.HasText("读取 wsl.conf") {
		t.Fatal("配置编辑器不应出现在默认卡片中")
	}
	click(t, tt, "已停止")
	if tt.HasText("Ubuntu") || !tt.HasText("Debian") {
		t.Fatal("停止筛选失效")
	}
	click(t, tt, "搜索发行版")
	tt.Type("不存在的名称")
	if !tt.HasText("没有匹配的发行版") {
		t.Fatal("缺少搜索空态")
	}
	click(t, tt, "清除筛选")
	if !tt.HasText("Ubuntu") {
		t.Fatal("清除筛选失效")
	}
	click(t, tt, "更多操作 Debian")
	click(t, tt, "发行版详情")
	click(t, tt, "配置")
	if !tt.HasText("读取 wsl.conf") {
		t.Fatal("详情弹层缺少配置入口")
	}
	click(t, tt, "关闭")
	if a.DetailOpen {
		t.Fatal("详情未关闭")
	}
}

func TestConfirmationBlocksBackgroundAndRestoresFocus(t *testing.T) {
	a := previewApp(t)
	tt := ui.NewTester(a.View, 1280, 1000)
	click(t, tt, "关闭 WSL")
	if _, ok := tt.AccessByRole(ui.RoleDialog, ""); !ok {
		t.Fatal("确认应为原生无障碍对话框")
	}
	// 确认期间不允许从背景直接触发新操作。
	if err := tt.Click("更多操作 Ubuntu"); err == nil {
		t.Fatal("确认框未阻隔背景")
	}
	click(t, tt, "取消")
	if a.Confirm != nil {
		t.Fatal("确认未取消")
	}
	if !tt.Focused("关闭 WSL") {
		t.Fatal("取消后焦点未回到触发控件")
	}
}

func TestPrimaryActionsAndThemeSwitch(t *testing.T) {
	a := previewApp(t)
	fb := a.Backend.(*fakeBackend)
	tt := ui.NewTester(a.View, 1280, 1000)
	click(t, tt, "终端 Ubuntu")
	if got := fb.callsOf("launch:terminal"); len(got) != 1 || got[0].target != "Ubuntu" {
		t.Fatalf("终端目标错误: %+v", got)
	}
	click(t, tt, "设置")
	before := tt.Image().RGBAAt(0, 0)
	click(t, tt, "深色")
	if a.Settings.Theme != "dark" {
		t.Fatal("主题选项未生效")
	}
	if after := tt.Image().RGBAAt(0, 0); after == before {
		t.Fatal("实际渲染未切换深色")
	}
	click(t, tt, "English")
	if !tt.HasText("General & appearance") {
		t.Fatal("设置页面没有即时切换英文")
	}
	click(t, tt, "Distributions")
	click(t, tt, "Import distribution")
	if a.Page != "backup" || a.BackupTab != 0 {
		t.Fatal("页头导入入口未接线")
	}
	click(t, tt, "Distributions")
	click(t, tt, "Install distribution")
	if a.Page != "install" {
		t.Fatal("页头安装入口未接线")
	}
}

func TestNarrowWindowKeepsPrimaryActionsReachable(t *testing.T) {
	a := previewApp(t)
	tt := ui.NewTester(a.View, 800, 900)
	click(t, tt, "终端 Ubuntu")
	click(t, tt, "更多操作 Ubuntu")
	click(t, tt, "发行版详情")
	click(t, tt, "配置")
	if !tt.HasText("读取 wsl.conf") {
		t.Fatal("窄窗详情不可达")
	}
	click(t, tt, "关闭")
}

func TestFilterKeepsSelectionValid(t *testing.T) {
	a := previewApp(t)
	a.Select("Ubuntu")
	a.DetailOpen = true
	a.FilterIdx = 2 // 仅已停止
	indices := a.filteredDistros()
	if len(indices) == 0 {
		t.Fatal("测试夹具无停止态")
	}
	a.ListIndex = 0
	selected := a.Distros[indices[0]].Name
	tt := ui.NewTester(a.View, 1200, 840)
	tt.Frame()
	if a.Selected != selected {
		t.Fatalf("筛选后选择仍为 %q，但第一行是 %q", a.Selected, selected)
	}
}
