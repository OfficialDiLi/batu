package main

import (
	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"
)

// welcomeView renders the landing screen shown before entering the recorder workspace.
func welcomeView(cx *core.Scope, s viewState) core.Node {
	body := core.View{
		StyleFunc: func() core.Style {
			align := core.JustifyCenter
			if scrollablePage(cx) {
				align = core.JustifyStart
			}
			return core.Style{
				FlexGrow:       1,
				AlignItems:     core.AlignCenter,
				JustifyContent: align,
				Padding:        core.Symmetric(12, 0),
			}
		},
		Children: []core.Node{
			core.View{
				Style: core.Style{Width: core.Pct(100), MaxWidth: core.Pt(820), Gap: 20},
				Children: []core.Node{
					welcomeHero(cx, s),
					welcomeFeatures(cx),
				},
			},
		},
	}
	if scrollablePage(cx) {
		return core.Scroll{
			Style:    core.Style{FlexGrow: 1},
			Children: []core.Node{body},
		}
	}
	return body
}

func welcomeHero(cx *core.Scope, s viewState) core.Node {
	return card(
		core.View{
			Style: core.Style{Gap: 10},
			Children: []core.Node{
				core.Text{
					Content: "Private speech-to-text, completely offline.",
					StyleFunc: func() core.Style {
						size := core.Points(28)
						lh := core.Points(34)
						if cx.Env().Window().Width < 520 {
							size = 22
							lh = 28
						}
						return core.Style{
							FontSize:        size,
							LineHeight:      lh,
							FontWeight:      core.FontWeightBold,
							LetterSpacingEm: -0.02,
						}
					},
				},
				core.Text{
					Content: "Record with your microphone or open a WAV file. Everything stays on your device.",
					Class:   "text-sm text-zinc-600 dark:text-zinc-400",
					Style:   core.Style{LineHeight: 21},
				},
			},
		},
		core.View{
			Class: "flex flex-wrap items-center gap-3",
			Style: core.Style{Padding: core.Edges{Top: 4}},
			Children: []core.Node{
				getStartedButton(cx, s),
				actionButton(cx, "welcome-load", "Load WAV", lucide.FileUp, s.loadWAV),
			},
		},
	)
}

func getStartedButton(cx *core.Scope, s viewState) core.Node {
	colors := ui.ColorsOf(cx)
	return base.Button{
		TestID:  "get-started",
		Label:   "Get Started",
		OnPress: func(core.PressEvent) { s.enter() },
		StyleFunc: func() core.Style {
			return core.Style{
				Direction: core.Row, AlignItems: core.AlignCenter, Gap: 10,
				Padding: core.Symmetric(10, 18), CornerRadius: 12,
				Background: colors.AccentFill(), Color: core.RGB(white),
				Hover:  &core.Style{Opacity: core.Alpha(0.9)},
				Active: &core.Style{Opacity: core.Alpha(0.8)},
			}
		},
		Children: []core.Node{
			core.Text{Content: "Get Started", Style: core.Style{FontSize: 14, FontWeight: core.FontWeightSemibold, Color: core.RGB(white)}},
			ui.IconOf(lucide.ArrowRight, 16, whiteText()),
		},
	}
}

func welcomeFeatures(cx *core.Scope) core.Node {
	return core.View{
		StyleFunc: func() core.Style {
			if cx.Env().Window().Width >= 720 {
				return core.Style{Direction: core.Row, AlignItems: core.AlignStretch, Gap: 16}
			}
			return core.Style{Direction: core.Column, Gap: 16}
		},
		Children: []core.Node{
			featureCard(cx, lucide.ShieldCheck, "100% Offline", "Audio is processed locally and never leaves your device."),
			featureCard(cx, lucide.Mic, "Live Mic & WAV", "Capture speech live with a waveform view or import a WAV file."),
			featureCard(cx, lucide.Languages, "7 Languages", "Transcribe in 7 languages with instant local history."),
		},
	}
}

func featureCard(cx *core.Scope, icon func() *core.SVG, title, desc string) core.Node {
	colors := ui.ColorsOf(cx)
	return core.View{
		Class: "rounded-2xl bg-white dark:bg-obsidian-900 border border-zinc-200 dark:border-obsidian-700 p-4",
		StyleFunc: func() core.Style {
			if cx.Env().Window().Width >= 720 {
				return core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), MinWidth: core.Pt(0), Gap: 8}
			}
			return core.Style{Width: core.Pct(100), Gap: 8}
		},
		Children: []core.Node{
			core.View{
				Class:    "w-8 h-8 rounded-lg bg-cactus-500/15 border border-cactus-500/30 flex items-center justify-center",
				Children: []core.Node{ui.IconOf(icon, 16, colors.Accent)},
			},
			core.Text{Content: title, Style: core.Style{FontSize: 13, FontWeight: core.FontWeightSemibold}},
			core.Text{Content: desc, Class: "text-xs text-zinc-500 dark:text-zinc-400", Style: core.Style{LineHeight: 18}},
		},
	}
}
