package main

import (
	_ "embed"
	"strconv"
	"strings"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"
)

//go:embed logo.png
var logoPNG []byte

// viewState is what the view reads and calls.
type viewState struct {
	started       *core.Signal[bool]
	recording     *core.Signal[bool]
	busy          *core.Signal[bool]
	status        *core.Signal[string]
	transcript    *core.Signal[string]
	elapsed       *core.Signal[int]
	phase         *core.Signal[int]
	levels        *core.Signal[[]float32]
	lang          *core.Signal[string]
	history       *core.Signal[[]historyEntry]
	toast         *core.Signal[string]
	enter         func()
	leave         func()
	toggle        func()
	copyText      func()
	clear         func()
	loadWAV       func()
	toggleTheme   func()
	selectHistory func(historyEntry)
	setLang       func(string)
}

// buildView lays out Batu as the offline STT demo does: the recorder and
// transcript on the left, the engine and local history on the right.
func buildView(cx *core.Scope, s viewState) core.Node {
	return core.View{
		Class: "flex-1 flex flex-col bg-zinc-50 dark:bg-obsidian-950 text-zinc-900 dark:text-zinc-100",
		StyleFunc: func() core.Style {
			var pad core.Points = 20
			if cx.Env().Window().Width < 520 {
				pad = 12
			}
			return core.Style{
				Padding:    core.All(pad),
				PaddingEnv: core.EnvAll(core.EnvSafeArea),
				Gap:        20,
			}
		},
		Children: []core.Node{
			header(cx, s),
			core.Dynamic(func(cx *core.Scope) core.Node {
				if !s.started.Get() {
					return welcomeView(cx, s)
				}
				if scrollablePage(cx) {
					return core.Scroll{
						Style:    core.Style{FlexGrow: 1},
						Children: []core.Node{content(cx, s)},
					}
				}
				return content(cx, s)
			}),
		},
	}
}

func wide(cx *core.Scope) bool { return cx.Env().Window().Width >= 900 }

func scrollablePage(cx *core.Scope) bool {
	w := cx.Env().Window()
	return w.Width < 900 || w.Height < 620
}

func header(cx *core.Scope, s viewState) core.Node {
	colors := ui.ColorsOf(cx)
	return core.View{
		Class: "flex flex-wrap items-center justify-between gap-3 pb-5 border-b border-zinc-200 dark:border-obsidian-700",
		Children: []core.Node{
			core.View{
				Class: "flex items-center gap-3",
				OnPress: func(core.PressEvent) {
					if s.started.Get() {
						s.leave()
					}
				},
				Children: []core.Node{
					core.Image{
						Source:     core.ImageSource{Data: logoPNG},
						ResizeMode: core.Cover,
						Label:      "Batu logo",
						Style:      core.Style{Width: core.Pt(40), Height: core.Pt(40), CornerRadius: 12, FlexShrink: core.Shrink(0)},
					},
					core.View{
						Style: core.Style{FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)},
						Children: []core.Node{
							core.Text{Content: "Batu", Style: core.Style{FontSize: 18, FontWeight: core.FontWeightSemibold, LetterSpacingEm: -0.02}},
							core.Text{Content: "Offline speech to text",
								Class: "text-xs text-zinc-500 dark:text-zinc-400"},
						},
					},
				},
			},
			core.View{
				Class: "flex items-center gap-2",
				Children: []core.Node{
					core.Show{
						When: s.started.Get,
						Then: func(*core.Scope) core.Node {
							return base.Button{
								TestID:  "back-welcome",
								Label:   "Welcome",
								OnPress: func(core.PressEvent) { s.leave() },
								StyleFunc: func() core.Style {
									return core.Style{
										Direction: core.Row, AlignItems: core.AlignCenter, Gap: 6,
										Padding: core.Symmetric(7, 12), CornerRadius: 999,
										Background: colors.Raised(), BorderWidth: 1, BorderColor: colors.Border(),
										Hover: &core.Style{Background: colors.Hover()},
									}
								},
								Children: []core.Node{
									ui.IconOf(lucide.ArrowLeft, 14, colors.Muted),
									core.Text{Content: "Welcome", Style: core.Style{FontSize: 12, FontWeight: core.FontWeightMedium}},
								},
							}
						},
					},
					themeButton(cx, s),
				},
			},
		},
	}
}

func content(cx *core.Scope, s viewState) core.Node {
	return core.View{
		StyleFunc: func() core.Style {
			if wide(cx) {
				return core.Style{Direction: core.Row, AlignItems: core.AlignStretch, Gap: 20, FlexGrow: 1}
			}
			return core.Style{Direction: core.Column, Gap: 20, FlexGrow: 1}
		},
		Children: []core.Node{
			core.View{
				StyleFunc: func() core.Style {
					if wide(cx) {
						return core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), MinWidth: core.Pt(0), Gap: 20}
					}
					return core.Style{Width: core.Pct(100), Gap: 20}
				},
				Children: []core.Node{
					recorderCard(cx, s),
					transcriptCard(cx, s),
				},
			},
			core.View{
				StyleFunc: func() core.Style {
					if wide(cx) {
						return core.Style{Width: core.Pt(320), FlexShrink: core.Shrink(0), Gap: 20}
					}
					return core.Style{Width: core.Pct(100), Gap: 20}
				},
				Children: []core.Node{historyCard(cx, s)},
			},
		},
	}
}

// card is a rounded panel on the page.
func card(children ...core.Node) core.Node {
	return core.View{
		Class:    "rounded-2xl bg-white dark:bg-obsidian-900 border border-zinc-200 dark:border-obsidian-700 p-5",
		Style:    core.Style{Gap: 16, FlexShrink: core.Shrink(0)},
		Children: children,
	}
}

func recorderCard(cx *core.Scope, s viewState) core.Node {
	return card(statusRow(cx, s), waveform(cx, s), recorderButtons(cx, s))
}

func statusRow(cx *core.Scope, s viewState) core.Node {
	colors := ui.ColorsOf(cx)
	dot := core.View{StyleFunc: func() core.Style {
		st := core.Style{Width: core.Pt(10), Height: core.Pt(10), CornerRadius: 9999, Background: colors.AccentFill(), FlexShrink: core.Shrink(0)}
		switch {
		case s.recording.Get():
			st.Background = colors.Danger()
			st.Animation = core.KeyframeAnimation{Keyframes: core.KeyframesPulse, Duration: 1600}
		case s.busy.Get():
			st.Background = colors.Warn()
		}
		return st
	}}
	timer := core.Text{TestID: "timer", ContentFunc: func() string { return formatDuration(s.elapsed.Get()) },
		Class: "font-mono text-xs text-zinc-500 dark:text-zinc-400"}
	return core.View{
		Class: "flex flex-wrap items-center justify-between gap-3",
		Children: []core.Node{
			core.View{
				Class: "flex items-center gap-2.5",
				Style: core.Style{FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)},
				Children: []core.Node{
					dot,
					core.Text{TestID: "status", ContentFunc: s.status.Get,
						Style: core.Style{FontSize: 13, FontWeight: core.FontWeightMedium, FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)}},
					core.View{
						Class:    "px-2 py-0.5 rounded-md bg-zinc-100 dark:bg-obsidian-800",
						Style:    core.Style{FlexShrink: core.Shrink(0)},
						Children: []core.Node{timer},
					},
				},
			},
			ui.Select[string]{
				Options:  languageOptions(),
				Value:    s.lang.Get,
				OnChange: s.setLang,
				Label:    "Language",
				TestID:   "language",
				Style:    core.Style{Width: core.Pt(150)},
			},
		},
	}
}

func languageOptions() []ui.Option[string] {
	return []ui.Option[string]{
		{Value: "en", Label: "English (en)"},
		{Value: "de", Label: "German (de)"},
		{Value: "fr", Label: "French (fr)"},
		{Value: "es", Label: "Spanish (es)"},
		{Value: "it", Label: "Italian (it)"},
		{Value: "nl", Label: "Dutch (nl)"},
		{Value: "pl", Label: "Polish (pl)"},
	}
}

func waveform(cx *core.Scope, s viewState) core.Node {
	return core.View{
		Class: "relative w-full rounded-xl bg-zinc-100 dark:bg-obsidian-950 border border-zinc-200 dark:border-obsidian-700 overflow-hidden",
		Style: core.Style{Height: core.Pt(120)},
		Children: []core.Node{
			core.Canvas{
				Style: core.Style{Width: core.Pct(100), Height: core.Pt(120)},
				Draw:  waveformDraw(cx, s),
				Label: "Microphone waveform",
			},
		},
	}
}

// waveformDraw mirrors the recent input levels as centered bars, newest
// on the left.
func waveformDraw(cx *core.Scope, s viewState) func(*core.Drawing, core.Size) {
	colors := ui.ColorsOf(cx)
	return func(d *core.Drawing, size core.Size) {
		p := colors.Now()
		w, h := float32(size.Width), float32(size.Height)
		levels := s.levels.Get()
		const bars = 56
		barW := w / bars
		d.BeginPath().SetFillColor(p.Accent)
		for i := range bars {
			var v float32
			if j := len(levels) - bars + i; j >= 0 {
				v = levels[j]
			}
			if v > 1 {
				v = 1
			}
			if v < 0.04 {
				v = 0.04
			}
			bh := v * h * 0.8
			x := float32(i)*barW + barW*0.2
			d.RoundRect(x, (h-bh)/2, barW*0.6, bh, barW*0.3)
		}
		d.Fill()
	}
}

func recorderButtons(cx *core.Scope, s viewState) core.Node {
	return core.View{
		Class: "flex flex-wrap items-center justify-between gap-3",
		Children: []core.Node{
			core.View{Class: "flex flex-wrap items-center gap-3", Children: []core.Node{
				recordButton(cx, s),
				actionButton(cx, "load", "Load WAV", lucide.FileUp, s.loadWAV),
			}},
			core.View{Class: "flex items-center gap-2", Children: []core.Node{
				actionButton(cx, "copy", "Copy", lucide.Copy, s.copyText),
				actionButton(cx, "clear", "Clear", lucide.Trash, s.clear),
			}},
		},
	}
}

func transcriptCard(cx *core.Scope, s viewState) core.Node {
	text := func() string {
		if t := strings.TrimSpace(s.transcript.Get()); t != "" {
			return t
		}
		return "Press Start Recording or load a WAV file to begin."
	}
	return core.View{
		Class: "rounded-2xl bg-white dark:bg-obsidian-900 border border-zinc-200 dark:border-obsidian-700 p-5 flex-1",
		Style: core.Style{Gap: 12, FlexGrow: 1},
		Children: []core.Node{
			core.View{Class: "flex items-center justify-between", Children: []core.Node{
				core.Text{Content: "Transcript", Style: core.Style{FontSize: 13, FontWeight: core.FontWeightSemibold}},
				core.Text{TestID: "words", ContentFunc: func() string { return strconv.Itoa(wordCount(s.transcript.Get())) + " words" },
					Class: "font-mono text-xs text-zinc-500 dark:text-zinc-400"},
			}},
			core.Scroll{
				Class: "rounded-xl p-4 bg-zinc-50 dark:bg-obsidian-950 border border-zinc-200 dark:border-obsidian-700",
				Style: core.Style{FlexGrow: 1, MinHeight: core.Pt(140)},
				Children: []core.Node{
					core.Text{TestID: "transcript", ContentFunc: text, Selectable: core.SelectableOn,
						Style: core.Style{FontSize: 13, LineHeight: 20}},
				},
			},
			toastBanner(s),
		},
	}
}

func toastBanner(s viewState) core.Node {
	return core.Show{
		When: func() bool { return s.toast.Get() != "" },
		Then: func(*core.Scope) core.Node {
			return core.View{
				Class: "flex items-center gap-2 px-3 py-2 rounded-lg border border-cactus-500/25 bg-cactus-500/10",
				Children: []core.Node{
					core.View{Class: "w-1.5 h-1.5 rounded-full bg-cactus-500"},
					core.Text{ContentFunc: s.toast.Get, Class: "text-xs font-medium text-cactus-700 dark:text-cactus-400"},
				},
			}
		},
	}
}

func historyCard(cx *core.Scope, s viewState) core.Node {
	return core.View{
		Class: "rounded-2xl bg-white dark:bg-obsidian-900 border border-zinc-200 dark:border-obsidian-700 p-5",
		StyleFunc: func() core.Style {
			if wide(cx) {
				return core.Style{Gap: 16, FlexGrow: 1}
			}
			return core.Style{Gap: 16, FlexShrink: core.Shrink(0)}
		},
		Children: []core.Node{
			core.Text{Content: "History", Style: core.Style{FontSize: 13, FontWeight: core.FontWeightSemibold}},
			core.Scroll{
				StyleFunc: func() core.Style {
					if wide(cx) {
						return core.Style{FlexGrow: 1, MinHeight: core.Pt(160)}
					}
					return core.Style{MaxHeight: core.Pt(280)}
				},
				Children: []core.Node{
					core.Dynamic(func(cx *core.Scope) core.Node {
						entries := s.history.Get()
						if len(entries) == 0 {
							return core.Text{Content: "Transcripts you record appear here.",
								Class: "text-xs text-zinc-500 dark:text-zinc-400"}
						}
						rows := make([]core.Node, 0, len(entries))
						for _, e := range entries {
							rows = append(rows, historyRow(cx, s, e))
						}
						return core.View{Style: core.Style{Gap: 8}, Children: rows}
					}),
				},
			},
		},
	}
}

func historyRow(cx *core.Scope, s viewState, e historyEntry) core.Node {
	return core.View{
		Class: "rounded-lg border border-zinc-200 dark:border-obsidian-800 bg-zinc-50 dark:bg-obsidian-950 p-3 hover:bg-zinc-100 dark:hover:bg-obsidian-850",
		Style: core.Style{Gap: 2},
		OnPress: func(core.PressEvent) {
			s.selectHistory(e)
		},
		Children: []core.Node{
			core.Text{Content: e.Time + " · " + e.Duration + " · " + e.Lang,
				Class: "font-mono text-zinc-500 dark:text-zinc-400", Style: core.Style{FontSize: 10}},
			core.Text{Content: e.Text, MaxLines: 2,
				Style: core.Style{FontSize: 12, LineHeight: 17}},
		},
	}
}
