package main

import "github.com/nsgo-dev/nsgo/core"

const batuTailwind = `
colors:
  cactus:
    50: "#ecfdf5"
    100: "#d1fae5"
    200: "#a7f3d0"
    400: "#34d399"
    500: "#10b981"
    600: "#059669"
    700: "#047857"
    900: "#064e3b"
    950: "#022c22"
  obsidian:
    950: "#090b0a"
    900: "#0f1311"
    850: "#141a17"
    800: "#1a221e"
    700: "#25302a"
`

// batuTheme gives Batu the dark emerald palette of stt_offline_ui_demo.html,
// with a matching light palette for the theme toggle.
func batuTheme() *core.Theme {
	t := core.DefaultTheme().Clone()
	if tw, err := core.ParseTailwind([]byte(batuTailwind)); err == nil {
		t.Tailwind = tw
	}
	lightText, darkText := core.RGB(0x18181b), core.RGB(0xf4f4f5)
	t.Light = core.Palette{
		Background: core.RGB(0xfafafa), Surface: core.RGB(0xffffff),
		SurfaceHover: core.RGB(0xf4f4f5), SurfacePressed: core.RGB(0xe4e4e7),
		Border: core.RGB(0xe4e4e7), Text: lightText, TextMuted: core.RGB(0x71717b),
		Accent: core.RGB(0x059669), AccentHover: core.RGB(0x10b981), AccentPressed: core.RGB(0x047857), AccentText: core.RGB(0xffffff),
		Danger: core.RGB(0xdc2626), Warning: core.RGB(0xd97706), Success: core.RGB(0x059669),
		Selection: core.RGBA(0x10b981, 0.22), Focus: core.RGBA(0x10b981, 0.55), Scrollbar: lightText.Faded(0.25),
		Colors: map[string]core.Color{
			"inset": core.RGB(0xf4f4f5), "raised": core.RGB(0xffffff), "field": core.RGB(0xfafafa), "fieldBorder": core.RGB(0xe4e4e7),
			"line": lightText.Faded(0.10), "faint": core.RGB(0xa1a1aa), "accentFill": core.RGB(0x059669),
			"light": core.RGB(0x18181b), "onLight": core.RGB(0xffffff), "track": lightText.Faded(0.25), "knob": core.RGB(0xffffff),
			"code": core.RGB(0x064e3b), "info": core.RGB(0x0284c7), "down": core.RGB(0xdc2626),
		},
	}
	t.Dark = core.Palette{
		Background: core.RGB(0x090b0a), Surface: core.RGB(0x0f1311),
		SurfaceHover: core.RGB(0x141a17), SurfacePressed: core.RGB(0x1a221e),
		Border: core.RGB(0x25302a), Text: darkText, TextMuted: core.RGB(0xa1a1aa),
		Accent: core.RGB(0x10b981), AccentHover: core.RGB(0x34d399), AccentPressed: core.RGB(0x059669), AccentText: core.RGB(0xffffff),
		Danger: core.RGB(0xf87171), Warning: core.RGB(0xfbbf24), Success: core.RGB(0x34d399),
		Selection: core.RGBA(0x10b981, 0.28), Focus: core.RGBA(0x10b981, 0.8), Scrollbar: darkText.Faded(0.30),
		Colors: map[string]core.Color{
			"inset": core.RGB(0x090b0a), "raised": core.RGB(0x141a17), "field": core.RGB(0x141a17), "fieldBorder": core.RGB(0x25302a),
			"line": darkText.Faded(0.10), "faint": core.RGB(0x71717b), "accentFill": core.RGB(0x10b981),
			"light": core.RGB(0xf4f4f5), "onLight": core.RGB(0x090b0a), "track": darkText.Faded(0.28), "knob": core.RGB(0xf4f4f5),
			"code": core.RGB(0xa7f3d0), "info": core.RGB(0x38bdf8), "down": core.RGB(0xf87171),
		},
	}
	return t
}
