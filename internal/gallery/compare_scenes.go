package gallery

import (
	"fmt"
	"math"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type compareConsoleEntry struct {
	kind   string
	tag    string
	line   string
	target string
	metric string
	stamp  string
}

var compareConsoleEntries = [...]compareConsoleEntry{
	{"ok", "READY", "listening on http://127.0.0.1:8080", "http/server", "12ms", "09:41:02"},
	{"info", "INFO", "watching ./src and ./assets", "fs/watch", "2 dirs", "09:41:02"},
	{"ok", "OK", "bundled workspace modules", "bundle/app", "48ms", "09:41:03"},
	{"info", "INFO", "hot reload channel attached", "ws/client#2", "active", "09:41:05"},
	{"ok", "OK", "rebuilt theme stylesheet tokens", "css/tokens", "6ms", "09:41:09"},
	{"info", "INFO", "saved local workspace snapshot", "state/snap#4", "18 KB", "09:41:14"},
	{"ok", "OK", "synced preview route manifest", "route/index", "9ms", "09:41:18"},
	{"ok", "OK", "verified live asset checksums", "assets/hash", "14ms", "09:41:21"},
}

func renderCompareBlueprintScene(c *ui.Context, rendered, compact bool) {
	locale := c.Locale()
	tok := theme.TokensFor(c.Theme())
	isBlack := tok.Mode == theme.AppearanceBlack

	bg := tok.Surface.Inset
	if rendered {
		bg = tok.Surface.Base
	}
	if isBlack {
		bg = tok.Surface.Canvas
	}

	grid := tok.Border.Hairline
	if !rendered {
		grid = tok.Border.Subtle
	}
	strokeCol := tok.Border.Strong
	strokeW := float32(1.5)
	if rendered {
		strokeCol = tok.Accent.Teal.Mark
		strokeW = 2.5
	}
	root := ui.Box(c).Fill().Background(bg).Clip()
	root.Draw(func(p *ui.Painter, r ui.Rect) {
		if r.W <= 0 || r.H <= 0 {
			return
		}
		step := float32(28)
		for x := r.X + step; x < r.X+r.W; x += step {
			p.Fill(ui.Rect{X: x, Y: r.Y, W: 1, H: r.H}, grid, 0)
		}
		for y := r.Y + step; y < r.Y+r.H; y += step {
			p.Fill(ui.Rect{X: r.X, Y: y, W: r.W, H: 1}, grid, 0)
		}

		// Aligned geometric telemetry curve drawn identically in wireframe vs rendered mode.
		baseY := r.Y + r.H*0.74
		amp := r.H * 0.22
		if compact {
			baseY = r.Y + r.H*0.72
			amp = r.H * 0.18
		}
		var curve ui.Path
		const samples = 24
		for i := 0; i <= samples; i++ {
			t := float32(i) / samples
			x := r.X + 24 + t*(r.W-48)
			wave := float32(math.Sin(float64(t)*math.Pi*2.4)*0.55 + math.Cos(float64(t)*math.Pi*1.1)*0.45)
			y := baseY - wave*amp
			if i == 0 {
				curve.MoveTo(x, y)
			} else {
				curve.LineTo(x, y)
			}
		}
		p.StrokePath(&curve, strokeW, strokeCol)
	})

	pad := float32(20)
	topPad := float32(46)
	if compact {
		pad = 12
		topPad = 14
	}
	root.Children(func() {
		ui.Column(c).Fill().Padding(topPad, pad, pad, pad).Gap(12).Children(func() {
			cardBg := tok.Surface.Canvas
			cardBorder := tok.Border.Control
			if rendered {
				cardBg = tok.Surface.Raised
				cardBorder = tok.Border.Subtle
			}
			if isBlack {
				cardBg = tok.Surface.Canvas
				cardBorder = tok.Border.Hairline
				if rendered {
					cardBg = tok.Surface.Canvas.Mix(tok.Accent.Teal.Mark, 0.08)
					cardBorder = tok.Border.Control
				}
			}

			ui.Row(c).FillWidth().Gap(12).Children(func() {
				for i, metric := range []struct {
					titleKey string
					value    string
					accent   theme.Tone
				}{
					{"MetricLatency", "14.2 ms", tok.Accent.Teal},
					{"MetricThroughput", "99.94%", tok.Accent.Blue},
				} {
					c.Key(i)
					card := ui.Column(c).Grow(1).MinWidth(0).Padding(10, 12).Gap(4).
						Radius(theme.TokensOf(c).Radius.Card).Background(cardBg).Border(theme.BorderWidthBase, cardBorder)
					if rendered && !isBlack {
						tok.Shadow.Subtle.Apply(card)
					}
					card.Children(func() {
						ui.Row(c).FillWidth().AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
							ui.Text(c, compareCopy(locale, metric.titleKey)).
								FontSize(theme.TokensOf(c).Typography.Caption).TextColor(tok.Text.Muted).SingleLine()
							dotCol := tok.Border.Strong
							if rendered {
								dotCol = metric.accent.Mark
							}
							ui.Box(c).Size(7, 7).Radius(theme.RadiusPill).Background(dotCol)
						})
						valCol := tok.Text.Secondary
						if rendered {
							valCol = tok.Text.Primary
						}
						ui.Text(c, metric.value).
							FontSize(theme.TokensOf(c).Typography.Section).FontWeight(600).
							FontFeatures("tnum").TextColor(valCol).SingleLine()
					})
				}
			})

			if !compact {
				ui.Box(c).Grow(1)
				ui.Row(c).FillWidth().AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
					noteKey := "SceneWireframeNote"
					if rendered {
						noteKey = "SceneRenderedNote"
					}
					ui.Text(c, compareCopy(locale, noteKey)).
						FontSize(theme.TokensOf(c).Typography.Caption).TextColor(tok.Text.Muted).SingleLine()
					badgeBg := tok.Surface.Subtle
					badgeText := tok.Text.Muted
					badgeKey := "SceneDraft"
					if rendered {
						badgeBg = tok.Status.Success.Surface
						badgeText = tok.Status.Success.Text
						badgeKey = "SceneFinal"
					}
					ui.Box(c).Padding(3, 8).Radius(theme.TokensOf(c).Radius.Small).Background(badgeBg).Children(func() {
						ui.Text(c, compareCopy(locale, badgeKey)).
							FontSize(theme.TokensOf(c).Typography.Caption).FontWeight(500).TextColor(badgeText).SingleLine()
					})
				})
			}
		})
	})
}

func renderCompareStructuredPane(c *ui.Context, tasks *[3]bool, runs *int, scroll *ui.ScrollState, compact bool) {
	locale := c.Locale()
	tok := theme.TokensFor(c.Theme())
	pad := float32(16)
	if compact {
		pad = 10
	}
	var container ui.Element
	if compact {
		container = ui.Column(c).Fill().Background(tok.Surface.Base).Padding(pad).Gap(8)
	} else {
		container = ui.Scroll(c).Fill().TrackScroll(scroll).Background(tok.Surface.Base).Padding(pad).Gap(10)
	}
	container.Children(func() {
		ui.Row(c).FillWidth().AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(8).Children(func() {
			ui.Row(c).Gap(8).AlignItems(ui.Center).MinWidth(0).Children(func() {
				ui.Icon(c, icons.Sparkles()).Size(15, 15).TextColor(tok.Accent.Brand.Mark).AccessHidden(true)
				ui.Text(c, compareCopy(locale, "StructuredTitle")).
					FontSize(theme.TokensOf(c).Typography.Body).FontWeight(600).TextColor(tok.Text.Primary).SingleLine().Ellipsis("…")
			})
			if !compact {
				button.Button(c.Key("run-check"), fmt.Sprintf("%s (%d)", compareCopy(locale, "RunCheck"), *runs), button.Options{
					Style: button.Style{Variant: button.Neutral, Size: button.Small},
				}).OnClick(func() { *runs++ })
			}
		})

		doneCount := 0
		for _, done := range *tasks {
			if done {
				doneCount++
			}
		}
		ui.Text(c, fmt.Sprintf("%d / 3 · %s", doneCount, compareCopy(locale, "StructuredSummary"))).
			FontSize(theme.TokensOf(c).Typography.Caption).FontFeatures("tnum").TextColor(tok.Text.Muted).SingleLine()

		itemKeys := [3]string{"Task1", "Task2", "Task3"}
		limit := 3
		if compact {
			limit = 2
		}
		for i := 0; i < limit; i++ {
			c.Key(i)
			rowBg := tok.Surface.Raised
			if tok.Mode == theme.AppearanceBlack {
				rowBg = tok.Surface.Canvas
			}
			ui.Row(c).FillWidth().Padding(8, 10).Gap(10).AlignItems(ui.Center).
				Radius(theme.TokensOf(c).Radius.Card).Background(rowBg).Border(theme.BorderWidthBase, tok.Border.Subtle).Children(func() {
				checkbox.Checkbox(c.Key("chk"), &tasks[i], checkbox.Options{
					Label: compareCopy(locale, itemKeys[i]),
				})
				ui.Box(c).Grow(1)
				statusKey := "StatusQueued"
				tone := tok.Status.Neutral
				if tasks[i] {
					statusKey = "StatusDone"
					tone = tok.Status.Success
				}
				ui.Box(c).Padding(2, 7).Radius(theme.TokensOf(c).Radius.Small).Background(tone.Surface).Children(func() {
					ui.Text(c, compareCopy(locale, statusKey)).
						FontSize(theme.TokensOf(c).Typography.Caption).TextColor(tone.Text).SingleLine()
				})
			})
		}
	})
}

func renderCompareConsolePane(c *ui.Context, scroll *ui.ScrollState, compact bool) {
	locale := c.Locale()
	tok := theme.TokensFor(c.Theme())
	bg := tok.Surface.Inset
	if tok.Mode == theme.AppearanceBlack {
		bg = tok.Surface.Canvas
	}
	pad := float32(16)
	if compact {
		pad = 10
	}
	var container ui.Element
	if compact {
		container = ui.Column(c).Fill().Background(bg).Padding(pad).Gap(6)
	} else {
		container = ui.Scroll(c).Fill().TrackScroll(scroll).Background(bg).Padding(pad).Gap(8)
	}
	container.Children(func() {
		header := ui.Row(c).FillWidth().AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(8)
		if !compact {
			header.MinHeight(theme.ControlHeightSmall)
		}
		header.Children(func() {
			ui.Row(c).Gap(6).AlignItems(ui.Center).MinWidth(0).Children(func() {
				ui.Icon(c, icons.Terminal()).Size(14, 14).TextColor(tok.Text.Secondary).AccessHidden(true)
				ui.Text(c, compareCopy(locale, "ConsoleTitle")).
					Font(theme.TokensOf(c).Typography.MonoFont).FontSize(theme.TokensOf(c).Typography.Caption).FontWeight(600).
					TextColor(tok.Text.Primary).SingleLine().Ellipsis("…")
			})
			if !compact {
				liveBadge := ui.Box(c).Padding(2, 8).Radius(theme.TokensOf(c).Radius.Small).Background(tok.Status.Success.Surface)
				if tok.Mode == theme.AppearanceBlack {
					liveBadge.Border(theme.BorderWidthBase, tok.Status.Success.Border)
				}
				liveBadge.Children(func() {
					ui.Text(c, fmt.Sprintf("127.0.0.1:8080 · %s", compareCopy(locale, "ConsoleLive"))).
						Font(theme.TokensOf(c).Typography.MonoFont).FontSize(theme.TokensOf(c).Typography.Caption).FontFeatures("tnum").
						TextColor(tok.Status.Success.Text).SingleLine()
				})
			}
		})

		if !compact {
			ui.Row(c).FillWidth().AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(8).Children(func() {
				ui.Text(c, "$ dev-server --port 8080 --watch").
					Font(theme.TokensOf(c).Typography.MonoFont).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(tok.Text.Muted).SingleLine().Ellipsis("…")
				ui.Text(c, compareCopy(locale, "ConsoleEvents")).
					Font(theme.TokensOf(c).Typography.MonoFont).FontSize(theme.TokensOf(c).Typography.Caption).FontFeatures("tnum").
					TextColor(tok.Text.Muted).SingleLine()
			})
		}

		limit := len(compareConsoleEntries)
		rowPadV := float32(6)
		if compact {
			limit = 3
			rowPadV = 4
		}
		rowBg := tok.Surface.Base
		if tok.Mode == theme.AppearanceBlack {
			rowBg = tok.Surface.Canvas
		}
		for i := 0; i < limit; i++ {
			entry := compareConsoleEntries[i]
			c.Key(i)
			tone := tok.Status.Neutral
			if entry.kind == "ok" {
				tone = tok.Status.Success
			}
			ui.Row(c).FillWidth().Padding(rowPadV, 10).Gap(10).AlignItems(ui.Center).
				Radius(theme.TokensOf(c).Radius.Small).Background(rowBg).Border(theme.BorderWidthBase, tok.Border.Subtle).Children(func() {
				ui.Row(c).Grow(1).MinWidth(0).Gap(8).AlignItems(ui.Center).Children(func() {
					ui.Text(c, entry.line).
						Font(theme.TokensOf(c).Typography.MonoFont).FontSize(theme.TokensOf(c).Typography.Caption).
						TextColor(tok.Text.Primary).SingleLine().Ellipsis("…")
				})
				ui.Row(c).Gap(10).AlignItems(ui.Center).Shrink(0).Children(func() {
					if !compact {
						ui.Text(c, entry.target).
							Font(theme.TokensOf(c).Typography.MonoFont).FontSize(theme.TokensOf(c).Typography.Caption).
							TextColor(tok.Text.Secondary).SingleLine()
						ui.Text(c, entry.metric).
							Font(theme.TokensOf(c).Typography.MonoFont).FontSize(theme.TokensOf(c).Typography.Caption).FontFeatures("tnum").
							TextColor(tok.Text.Muted).SingleLine()
					}
					ui.Text(c, entry.stamp).
						Font(theme.TokensOf(c).Typography.MonoFont).FontSize(theme.TokensOf(c).Typography.Caption).FontFeatures("tnum").
						TextColor(tok.Text.Muted).SingleLine()
					tagBox := ui.Box(c).Padding(1, 6).Radius(theme.TokensOf(c).Radius.Small).Background(tone.Surface)
					if tok.Mode == theme.AppearanceBlack {
						tagBox.Border(theme.BorderWidthBase, tone.Border)
					}
					tagBox.Children(func() {
						ui.Text(c, entry.tag).
							Font(theme.TokensOf(c).Typography.MonoFont).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(tone.Text).SingleLine()
					})
				})
			})
		}
	})
}
