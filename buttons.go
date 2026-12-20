package main

import (
	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"
)

const white = 0xffffffff

func whiteText() func() core.Color { return func() core.Color { return core.RGB(white) } }

// recordButton is the main microphone control: it starts and stops a
// recording and says which it does.
func recordButton(cx *core.Scope, s viewState) core.Node {
	colors := ui.ColorsOf(cx)
	label := func() string {
		if s.recording.Get() {
			return "Stop Recording"
		}
		return "Start Recording"
	}
	icon := func() *core.SVG {
		if s.recording.Get() {
			return lucide.Square()
		}
		return lucide.Mic()
	}
	fill := func() core.Color {
		if s.recording.Get() {
			return colors.Danger()
		}
		return colors.AccentFill()
	}
	return base.Button{
		TestID:    "record",
		LabelFunc: label,
		Disabled:  s.busy.Get,
		OnPress:   func(core.PressEvent) { s.toggle() },
		StyleFunc: func() core.Style {
			return core.Style{
				Direction: core.Row, AlignItems: core.AlignCenter, Gap: 10,
				Padding: core.Symmetric(10, 18), CornerRadius: 12,
				Background: fill(), Color: core.RGB(white),
				Hover:    &core.Style{Opacity: core.Alpha(0.9)},
				Active:   &core.Style{Opacity: core.Alpha(0.8)},
				Disabled: &core.Style{Opacity: core.Alpha(0.5)},
			}
		},
		Children: []core.Node{
			ui.IconOf(icon, 16, whiteText()),
			core.Text{ContentFunc: label, Style: core.Style{FontSize: 14, FontWeight: core.FontWeightSemibold, Color: core.RGB(white)}},
		},
	}
}

// actionButton is a quiet secondary control with an optional icon.
func actionButton(cx *core.Scope, testID, label string, icon func() *core.SVG, onPress func()) core.Node {
	colors := ui.ColorsOf(cx)
	children := []core.Node{}
	if icon != nil {
		children = append(children, ui.IconOf(icon, 14, colors.Muted))
	}
	children = append(children, core.Text{Content: label, Style: core.Style{FontSize: 12, FontWeight: core.FontWeightMedium}})
	return base.Button{
		TestID:  testID,
		Label:   label,
		OnPress: func(core.PressEvent) { onPress() },
		StyleFunc: func() core.Style {
			return core.Style{
				Direction: core.Row, AlignItems: core.AlignCenter, Gap: 6,
				Padding: core.Symmetric(8, 12), CornerRadius: 8,
				Background: colors.Raised(), BorderWidth: 1, BorderColor: colors.Border(),
				Hover: &core.Style{Background: colors.Hover()},
			}
		},
		Children: children,
	}
}

// themeButton switches between the dark and light appearance.
func themeButton(cx *core.Scope, s viewState) core.Node {
	colors := ui.ColorsOf(cx)
	icon := func() *core.SVG {
		if cx.Dark() {
			return lucide.Sun()
		}
		return lucide.Moon()
	}
	return base.Button{
		TestID: "theme",
		Label:  "Toggle theme",
		OnPress: func(core.PressEvent) {
			s.toggleTheme()
		},
		StyleFunc: func() core.Style {
			return core.Style{
				Direction: core.Row, AlignItems: core.AlignCenter, Gap: 8,
				Padding: core.Symmetric(7, 12), CornerRadius: 999,
				Background: colors.Raised(), BorderWidth: 1, BorderColor: colors.Border(),
				Hover: &core.Style{Background: colors.Hover()},
			}
		},
		Children: []core.Node{
			ui.IconOf(icon, 14, colors.Text),
			core.Text{ContentFunc: func() string {
				if cx.Dark() {
					return "Light"
				}
				return "Dark"
			}, Style: core.Style{FontSize: 12, FontWeight: core.FontWeightMedium}},
		},
	}
}
