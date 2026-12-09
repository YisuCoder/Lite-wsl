package theme

// 内置中性主题沿用 TERN-DESIGN.md 的默认令牌，不作为第 85 套收藏主题。
var Light = Theme{
	ID: "light", Appearance: "light",
	Page: "#EFEFEC", Sidebar: "#FBFBFA", Surface: "#FFFFFF", Raise: "#F4F4F2",
	Border: "", Text: "#1B1C20", Muted: "#6A6C74", Accent: "#3D6FFF", Selection: "#E6ECFF",
	Success: "#2FAE74", Warning: "#D98A0B", Danger: "#E5484D",
}

var Dark = Theme{
	ID: "dark", Appearance: "dark",
	Page: "#08080A", Sidebar: "#0F0F12", Surface: "#161619", Raise: "#1D1D21",
	Border: "", Text: "#EDEDED", Muted: "#8A8A92", Accent: "#5A8CFF", Selection: "#1B2A4D",
	Success: "#3ECF8E", Warning: "#F5A524", Danger: "#FF6166",
}
