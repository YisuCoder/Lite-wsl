package app

import "github.com/egoist/mygo/ui"

// 自有线形图标统一采用 24 × 24 视口与 1.7 线宽，不依赖字体或 emoji。
var icons = func() map[string]*ui.SVG {
	paths := map[string]string{
		"terminal":     `<rect x="3" y="4" width="18" height="16" rx="3"/><path d="m7 9 3 3-3 3m6 0h4"/>`,
		"distros":      `<rect x="3" y="3" width="7" height="7" rx="2"/><rect x="14" y="3" width="7" height="7" rx="2"/><rect x="3" y="14" width="7" height="7" rx="2"/><rect x="14" y="14" width="7" height="7" rx="2"/>`,
		"install":      `<path d="M12 3v12m-4-4 4 4 4-4M4 16v3a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2v-3"/>`,
		"backup":       `<rect x="3" y="6" width="18" height="15" rx="2"/><path d="M3 11h18M9 15h6M7 3h10"/>`,
		"settings":     `<path d="M4 7h16M4 17h16"/><circle cx="9" cy="7" r="3"/><circle cx="15" cy="17" r="3"/>`,
		"actions":      `<path d="m13 2-9 12h7l-1 8 10-12h-7z"/>`,
		"refresh":      `<path d="M20 10a8 8 0 0 0-14-5L3 8m0-5v5h5M4 14a8 8 0 0 0 14 5l3-3m0 5v-5h-5"/>`,
		"plus":         `<path d="M12 5v14M5 12h14"/>`,
		"search":       `<circle cx="10.5" cy="10.5" r="6.5"/><path d="m16 16 5 5"/>`,
		"play":         `<path d="m8 4 12 8-12 8z"/>`,
		"stop":         `<rect x="6" y="6" width="12" height="12" rx="2"/>`,
		"more":         `<circle cx="5" cy="12" r="1"/><circle cx="12" cy="12" r="1"/><circle cx="19" cy="12" r="1"/>`,
		"folder":       `<path d="M3 7a2 2 0 0 1 2-2h5l2 3h7a2 2 0 0 1 2 2v8a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2z"/>`,
		"code":         `<path d="m8 6-6 6 6 6m8-12 6 6-6 6m-3-16-2 20"/>`,
		"star":         `<path d="m12 3 2.8 5.7 6.2.9-4.5 4.4 1.1 6.2-5.6-3-5.6 3 1.1-6.2L3 9.6l6.2-.9z"/>`,
		"trash":        `<path d="M3 6h18M9 6V3h6v3M6 6l1 15h10l1-15M10 10v7m4-7v7"/>`,
		"power":        `<path d="M12 2v10m-6-7a9 9 0 1 0 12 0"/>`,
		"chevron":      `<path d="m9 5 7 7-7 7"/>`,
		"chevron-down": `<path d="m6 9 6 6 6-6"/>`,
		"arrow-left":   `<path d="M19 12H5m6-6-6 6 6 6"/>`,
		"edit":         `<path d="M12 20h9M16.5 3.5a2.1 2.1 0 0 1 3 3L7 19l-4 1 1-4z"/>`,
		"check":        `<path d="m5 12 4 4L19 6"/>`,
		"close":        `<path d="m6 6 12 12M6 18 18 6"/>`,
		"memory":       `<rect x="5" y="5" width="14" height="14" rx="3"/><path d="M9 9h6v6H9zM9 2v3m6-3v3M9 19v3m6-3v3M2 9h3m-3 6h3m14-6h3m-3 6h3"/>`,
		"disk":         `<path d="M5 4h14l3 12v4H2v-4zM2 16h20m-5 2h2"/>`,
		"load":         `<path d="M3 12h4l3-8 4 16 3-8h4"/>`,
		"info":         `<circle cx="12" cy="12" r="9"/><path d="M12 11v6m0-10v1"/>`,
		"alert":        `<path d="m12 3 10 18H2zM12 9v5m0 3v1"/>`,
		"moon":         `<path d="M21 13a9 9 0 0 1-10-10 9 9 0 1 0 10 10z"/>`,
		"sun":          `<circle cx="12" cy="12" r="4"/><path d="M12 2v2m0 16v2M2 12h2m16 0h2M5 5l1.5 1.5m11 11L19 19M5 19l1.5-1.5m11-11L19 5"/>`,
		"system":       `<rect x="3" y="3" width="18" height="13" rx="2"/><path d="M8 21h8m-4-5v5"/>`,
	}
	out := make(map[string]*ui.SVG, len(paths))
	for name, path := range paths {
		out[name] = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round">` + path + `</svg>`))
	}
	return out
}()
