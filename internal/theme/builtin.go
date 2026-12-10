package theme

// 内置中性主题 1:1 对齐用户 Tern 视频中的黑曜石深色（Equinox 暖琥珀强调）与浅色令牌。
var Light = Theme{
	ID: "light", Name: "Tern Light", Appearance: "light",
	Page: "#EFEFEC", Sidebar: "#FBFBFA", Surface: "#FFFFFF", Raise: "#F4F4F2",
	Border: "", Text: "#1B1C20", Muted: "#6A6C74", Accent: "#3D6FFF", Selection: "#E6ECFF",
	Success: "#2FAE74", Warning: "#D98A0B", Danger: "#E5484D",
}

var Dark = Theme{
	ID: "dark", Name: "Tern Dark", Appearance: "dark",
	Page: "#0F1115", Sidebar: "#0C0E11", Surface: "#161A20", Raise: "#1B1F26",
	Border: "", Text: "#D7DBE0", Muted: "#8C929D", Accent: "#E9A546", Selection: "#1A1E25",
	Success: "#5CCB89", Warning: "#F1CA47", Danger: "#F17070",
}
