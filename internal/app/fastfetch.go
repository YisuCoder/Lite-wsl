package app

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"
	"lite-wsl/internal/wsl"
)

type distroArt struct {
	color ui.Color
	lines []string
}

// distroEmblem 返回发行版卡片用的极简首字母徽记与柔和品牌强调色。
func distroEmblem(name string, d designTokens) (string, ui.Color) {
	art := distroASCII(name, "", d)
	trimmed := strings.TrimSpace(name)
	letter := "L"
	if trimmed != "" {
		letter = strings.ToUpper(string([]rune(trimmed)[0]))
	}
	return letter, art.color
}

// distroASCII 根据发行版名称或 /etc/os-release ID 匹配对应 Linux 发行版 ASCII Logo 与品牌色。
func distroASCII(name, osID string, d designTokens) distroArt {
	key := strings.ToLower(osID + " " + name)
	switch {
	case strings.Contains(key, "arch"):
		return distroArt{
			color: ui.Hex("#36C1DD"),
			lines: []string{
				"                   -`",
				"                  .o+`",
				"                 `ooo/",
				"                `+oooo:",
				"               `+oooooo:",
				"               -+oooooo+:",
				"             `/:-:++oooo+:",
				"            `/++++/+++++++:",
				"           `/++++++++++++++:",
				"          `/+++ooooooooooooo/`",
				"         ./ooosssso++osssssso+`",
				"        .oossssso-````/ossssss+`",
				"       -osssssso.      :ssssssso.",
				"      :osssssss/        osssso+++.",
				"     /ossssssss/        +ssssooo/-",
				"   `/ossssso+/:-        -:/+osssso+-",
				"  `+sso+:-`                 `.-/+oso:",
				" `++:.                           `-/+/",
				" .`                                 `/",
			},
		}
	case strings.Contains(key, "ubuntu"):
		return distroArt{
			color: ui.Hex("#E97343"),
			lines: []string{
				`         _        `,
				`     ---(_)       `,
				` _/  ---  \       `,
				`(_) |   |         `,
				`  \  --- _/       `,
				`     ---(_)       `,
				`                  `,
			},
		}
	case strings.Contains(key, "debian"):
		return distroArt{
			color: ui.Hex("#E05A6D"),
			lines: []string{
				`     ,g$P""       `,
				`   ,g$P'          `,
				`  i$P'   ,s$$s.   `,
				` :$P    $$P' '$$  `,
				` '$P    $$.   '   `,
				`  '$b    '$$s.    `,
				`    '$$.          `,
			},
		}
	case strings.Contains(key, "alpine"):
		return distroArt{
			color: ui.Hex("#58A6FF"),
			lines: []string{
				`    /\   /\       `,
				`   // \ /  \      `,
				`  //   \    \     `,
				` //  /\ \    \    `,
				`//  /  \ \    \   `,
				`   /    \ \       `,
				`  /      \        `,
			},
		}
	case strings.Contains(key, "fedora"):
		return distroArt{
			color: ui.Hex("#5A8CFF"),
			lines: []string{
				`      _____       `,
				`     /   __)      `,
				`     |  /  \      `,
				`  ___|  |__/      `,
				` / __   |         `,
				` \__/   |         `,
				`                  `,
			},
		}
	case strings.Contains(key, "kali"):
		return distroArt{
			color: ui.Hex("#36C1DD"),
			lines: []string{
				`    ,..           `,
				`  ,'   '.   _     `,
				` /  .-.  \ / \    `,
				` | (   )  V  /    `,
				`  \ '-'  /| /     `,
				`   '---'  |/      `,
				`                  `,
			},
		}
	case strings.Contains(key, "suse"):
		return distroArt{
			color: ui.Hex("#5CCB89"),
			lines: []string{
				`    _______       `,
				`  _/  ___  \_     `,
				` /  /  o  \  \    `,
				`|  |  ___  |  |   `,
				` \  \_____/  /    `,
				`  '---------'     `,
				`                  `,
			},
		}
	case strings.Contains(key, "nix"):
		return distroArt{
			color: ui.Hex("#B58EED"),
			lines: []string{
				`   \\  \\ //      `,
				`  ==\\__\\/ //    `,
				`    //   \\//     `,
				` ==//     //==    `,
				`  //\\___//       `,
				` // /\\  \\==     `,
				`   // \\  \\      `,
			},
		}
	default:
		return distroArt{
			color: d.Accent,
			lines: []string{
				`     .---.        `,
				`    / o o \       `,
				`   |   v   |      `,
				`   |  \_/  |      `,
				`  /|       |\     `,
				` /_|_______|_\    `,
				`                  `,
			},
		}
	}
}

// parseWSLVersionSummary 从多行 wsl --version 中提炼干净的 WSL 版本与内核版本，避免原始多行倾倒。
func parseWSLVersionSummary(raw string) (wslVer, kernelVer, winVer string) {
	for _, line := range strings.Split(raw, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		var k, v string
		if idx := strings.IndexAny(line, ":："); idx >= 0 {
			k = strings.ToLower(strings.TrimSpace(line[:idx]))
			v = strings.TrimSpace(line[idx+1:])
		}
		if v == "" {
			continue
		}
		switch {
		case strings.Contains(k, "wsl") && !strings.Contains(k, "wslg") && wslVer == "":
			wslVer = v
		case (strings.Contains(k, "kernel") || strings.Contains(k, "内核")) && kernelVer == "":
			kernelVer = v
		case strings.Contains(k, "windows") && winVer == "":
			winVer = v
		}
	}
	return
}

// viewFastfetchShowcase 复刻 Tern 终端面板质感的 Fastfetch 系统展示卡：
// 左侧彩色 ASCII 发行版 Logo + 右侧等宽系统信息 + 底部 2×8 16 色 ANSI 色块条。
func (a *App) viewFastfetchShowcase(c *ui.Context, x wsl.Distro, wide bool) {
	d := design(c)
	info := a.DetailInfo
	ff := info.Fetch
	mem, disk, load := a.resourceMetrics(x)
	wslVer, wslKernel, winVer := parseWSLVersionSummary(info.WSLVersion)

	art := distroASCII(x.Name, ff.OSID, d)
	if !d.Dark {
		art.color = ensureContrast(art.color, d.Surface, false)
	}

	user := ff.User
	if user == "" {
		user = "wsl"
	}
	host := ff.Host
	if host == "" {
		host = x.Name
	}

	osText := ff.OS
	if osText == "" {
		if info.LinuxOS != "" && !strings.Contains(info.LinuxOS, "\n") {
			osText = info.LinuxOS
		} else {
			osText = fmt.Sprintf("%s (WSL %d)", x.Name, x.Version)
		}
	}

	kernel := ff.Kernel
	if kernel == "" {
		kernel = wslKernel
	}

	hostLine := fmt.Sprintf("WSL %d", x.Version)
	if wslVer != "" {
		hostLine += " · " + wslVer
	}
	if winVer != "" {
		hostLine += " · Win " + winVer
	}

	uptime := ff.Uptime
	if uptime == "" {
		if x.State == wsl.Running {
			uptime = a.t("distro.running")
		} else {
			uptime = a.t("distro.stopped")
		}
	}

	vhdStr := ""
	if info.VHDKnown {
		vhdStr = fmt.Sprintf("%.2f GiB", float64(info.VHDBytes)/(1<<30))
		if info.VHDCapacityKnown {
			vhdStr += fmt.Sprintf(" / %.0f GiB", float64(info.VHDCapacity)/(1<<30))
		}
	}

	type ffRow struct{ key, val string }
	rows := []ffRow{
		{"OS", osText},
		{"Host", hostLine},
	}
	if kernel != "" {
		rows = append(rows, ffRow{"Kernel", kernel})
	}
	rows = append(rows, ffRow{"Uptime", uptime})
	if ff.Packages != "" {
		rows = append(rows, ffRow{"Packages", ff.Packages})
	}
	if ff.Shell != "" {
		rows = append(rows, ffRow{"Shell", ff.Shell})
	}
	if ff.CPU != "" {
		rows = append(rows, ffRow{"CPU", ff.CPU})
	}
	if x.State == wsl.Running && mem.Value != "" && mem.Value != "—" {
		v := mem.Value
		if mem.Percent != "" {
			v += " (" + mem.Percent + ")"
		}
		rows = append(rows, ffRow{"Memory", v})
	}
	if x.State == wsl.Running && disk.Value != "" && disk.Value != "—" {
		v := disk.Value
		if disk.Percent != "" {
			v += " (" + disk.Percent + ")"
		}
		rows = append(rows, ffRow{"Disk (/)", v})
	}
	if x.State == wsl.Running && load.Value != "" && load.Value != "—" {
		rows = append(rows, ffRow{"Load", load.Value})
	}
	if vhdStr != "" {
		rows = append(rows, ffRow{"VHD", vhdStr})
	}
	if ff.LocalIP != "" {
		rows = append(rows, ffRow{"Local IP", ff.LocalIP})
	}
	if p := strings.TrimSpace(x.Path); p != "" {
		rows = append(rows, ffRow{"Path", p})
	}

	// 无框直接绘制在 Tern 终端工作区画布上，采用清晰舒适的 13px / 20px 等宽终端排版。
	ui.Column(c.Key("fastfetch-" + identity(x))).FillWidth().Gap(16).Children(func() {
		ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Center).Children(func() {
			ui.Text(c, "❯").Font(monoFont).FontSize(13).Bold().TextColor(d.Success).Shrink(0)
			ui.Text(c, "fastfetch").Font(monoFont).FontSize(13).FontWeight(600).TextColor(d.Text).Shrink(0)
			ui.Text(c, "--distro "+x.Name).Font(monoFont).FontSize(13).TextColor(d.Text3).SingleLine().Grow(1).MinWidth(0)
			if x.State == wsl.Running {
				iconButton(c.Key("ff-refresh"), a.t("detail.readOS"), "refresh").OnClick(func() {
					a.LoadDetails()
					a.invalidate()
				})
			}
		})

		body := ui.Row(c).FillWidth().Gap(28).AlignItems(ui.Start)
		if !wide {
			body.Wrap()
		}
		body.Children(func() {
			trimmed := make([]string, len(art.lines))
			for i, l := range art.lines {
				trimmed[i] = strings.TrimRight(l, " ")
			}
			ui.Box(c).Shrink(0).MinWidth(176).Padding(2, 6, 0, 0).Children(func() {
				ui.Text(c, strings.Join(trimmed, "\n")).Font(monoFont).FontSize(12).FontWeight(600).FixedLineHeight(17).TextColor(art.color)
			})

			ui.Column(c).Grow(1).MinWidth(280).Gap(2).Children(func() {
				ui.Row(c).Gap(0).AlignItems(ui.Center).Children(func() {
					ui.Text(c, user).Font(monoFont).FontSize(14).Bold().TextColor(art.color).SingleLine()
					ui.Text(c, "@").Font(monoFont).FontSize(14).TextColor(d.Text3).SingleLine()
					ui.Text(c, host).Font(monoFont).FontSize(14).Bold().TextColor(art.color).SingleLine()
				})
				ui.Box(c).Width(196).Height(1).Margin(4, 0, 6, 0).Background(d.Line2)

				for _, r := range rows {
					ui.Row(c).FillWidth().Gap(10).AlignItems(ui.Baseline).Children(func() {
						ui.Text(c, r.key+":").Width(84).Shrink(0).Font(monoFont).FontSize(13).FontWeight(600).
							FixedLineHeight(20).TextColor(art.color).SingleLine()
						ui.Text(c, r.val).Grow(1).MinWidth(0).Font(monoFont).FontSize(13).
							FixedLineHeight(20).TextColor(d.Text).FontFeatures("tnum").Selectable()
					})
				}

				ansiNormal := []string{"#2A2E36", "#F17070", "#5CCB89", "#F1CA47", "#77A4F6", "#B58EED", "#36C1DD", "#B9BEC6"}
				ansiBright := []string{"#565C68", "#FF9A97", "#83E7A8", "#FCE076", "#9FC1FF", "#CFAFFF", "#78DFF4", "#F0F2F5"}
				ui.Column(c).Padding(12, 0, 0, 0).Gap(0).Children(func() {
					ui.Row(c).Gap(0).Radius(4).Clip().Children(func() {
						for _, hex := range ansiNormal {
							ui.Box(c).Size(22, 12).Background(ui.Hex(hex))
						}
					})
					ui.Row(c).Gap(0).Radius(4).Clip().Children(func() {
						for _, hex := range ansiBright {
							ui.Box(c).Size(22, 12).Background(ui.Hex(hex))
						}
					})
				})
			})
		})
	})
}
