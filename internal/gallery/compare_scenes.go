package gallery

import (
	"fmt"
	"math"

	s "github.com/egoist/mygo/style"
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

func renderCompareBlueprintScene(rendered, compact bool) {
	root := ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Overflow(s.Clip), s.Background(theme.Color(func(tok *theme.Tokens) s.Color {
		if tok.Mode == theme.AppearanceBlack {
			return tok.Surface.Canvas
		}
		if rendered {
			return tok.Surface.Base
		}
		return tok.Surface.Inset
	})))
	root.Draw(func(p *ui.Painter, r ui.Rect) {
		if r.W <= 0 || r.H <= 0 {
			return
		}
		tok := theme.TokensPtrFor(p.Theme())
		grid, strokeCol, strokeW := tok.Border.Subtle, tok.Border.Strong, float32(1.5)
		if rendered {
			grid, strokeCol, strokeW = tok.Border.Hairline, tok.Accent.Teal.Mark, 2.5
		}
		// Bound the grid even if layout has not yet supplied a finite extent.
		const step, maxLines = float32(28), 4096
		for i := 1; i <= maxLines && float32(i)*step < r.W; i++ {
			x := r.X + float32(i)*step
			p.Fill(ui.Rect{X: x, Y: r.Y, W: 1, H: r.H}, grid, 0)
		}
		for i := 1; i <= maxLines && float32(i)*step < r.H; i++ {
			y := r.Y + float32(i)*step
			p.Fill(ui.Rect{X: r.X, Y: y, W: r.W, H: 1}, grid, 0)
		}
		// Keep the curve aligned across both surfaces.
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
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(topPad, pad, pad, pad), s.Gap(12)).Children(func() {
			cardStyle := theme.Style(func(tok *theme.Tokens) s.Attr {
				isBlack := tok.Mode == theme.AppearanceBlack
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
				base := s.Of(s.Radius(tok.Radius.Card), s.Background(cardBg), s.BorderWidth(theme.BorderWidthBase), s.BorderColor(cardBorder))
				if rendered && !isBlack {
					return s.Of(base, tok.Shadow.Subtle.Attr())
				}
				return base
			})
			ui.Row().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
				for i, metric := range []struct{ titleKey, value string }{
					{"MetricLatency", "14.2 ms"}, {"MetricThroughput", "99.94%"},
				} {
					card := ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Padding(10, 12), s.Gap(4), cardStyle)
					card.Children(func() {
						ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween)).Children(func() {
							ui.Text(liveText(compareCopy, metric.titleKey)).
								Style(theme.Style(func(tok *theme.Tokens) s.Attr {
									return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Muted), s.SingleLine(true))
								}))
							ui.Box().Style(s.Width(7), s.Height(7), s.Radius(theme.RadiusPill), s.Background(theme.Color(func(tok *theme.Tokens) s.Color {
								if !rendered {
									return tok.Border.Strong
								}
								if i == 0 {
									return tok.Accent.Teal.Mark
								}
								return tok.Accent.Blue.Mark
							})))
						})
						valCol := func(tok *theme.Tokens) s.Color {
							if rendered {
								return tok.Text.Primary
							}
							return tok.Text.Secondary
						}
						ui.Text(metric.value).
							Style(theme.Style(func(tok *theme.Tokens) s.Attr {
								return s.Of(s.FontSize(tok.Typography.Section), s.FontWeight(600), s.FontFeatures("tnum"), s.TextColor(valCol(tok)), s.SingleLine(true))
							}))
					})
				}
			})
			if !compact {
				ui.Box().Style(s.Grow(1))
				ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween)).Children(func() {
					noteKey := "SceneWireframeNote"
					if rendered {
						noteKey = "SceneRenderedNote"
					}
					ui.Text(liveText(compareCopy, noteKey)).
						Style(theme.Style(func(tok *theme.Tokens) s.Attr {
							return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Muted), s.SingleLine(true))
						}))
					badgeKey := "SceneDraft"
					if rendered {
						badgeKey = "SceneFinal"
					}
					badgeBg := func(tok *theme.Tokens) s.Color {
						if rendered {
							return tok.Status.Success.Surface
						}
						return tok.Surface.Subtle
					}
					badgeText := func(tok *theme.Tokens) s.Color {
						if rendered {
							return tok.Status.Success.Text
						}
						return tok.Text.Muted
					}
					ui.Box().Style(theme.Style(func(tok *theme.Tokens) s.Attr {
						return s.Of(s.Padding(3, 8), s.Radius(tok.Radius.Small), s.Background(badgeBg(tok)))
					})).Children(func() {
						ui.Text(liveText(compareCopy, badgeKey)).
							Style(theme.Style(func(tok *theme.Tokens) s.Attr {
								return s.Of(s.FontSize(tok.Typography.Caption), s.FontWeight(500), s.TextColor(badgeText(tok)), s.SingleLine(true))
							}))
					})
				})
			}
		})
	})
}

func renderCompareStructuredPane(tasks [3]*ui.Signal[bool], runs *ui.Signal[int], scroll *ui.ScrollState, compact bool, position *ui.Signal[float64]) {
	c := ui.Current()

	pad := float32(16)
	if compact {
		pad = 10
	}
	var container ui.Element
	if compact {
		container = ui.Column().Style(theme.Style(func(tok *theme.Tokens) s.Attr {
			return s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Background(tok.Surface.Base), s.Padding(pad), s.Gap(8))
		}))
	} else {
		container = ui.ScrollView().Style(theme.Style(func(tok *theme.Tokens) s.Attr {
			return s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Background(tok.Surface.Base), s.Padding(pad), s.Gap(10))
		})).TrackScroll(scroll)
	}
	// ClipInset limits pointer hits but does not remove clipped controls
	// from Tab order. A checkbox starts with its mark, so a clipped
	// label must not disable the visible control.
	bindAction := func(action ui.Element, checkbox bool) {
		if position == nil {
			return
		}
		paneSize, actionSize := container.Size(), action.Size()
		action.IgnoreInput(func() bool {
			width, w := paneSize.Get().Width, actionSize.Get().Width
			shown := float32(position.Get()) * width
			offset := action.LayoutBounds().X - container.LayoutBounds().X
			if c.Direction() == ui.RightToLeft {
				offset = width - offset - w
			}
			if checkbox {
				return w <= 0 || offset >= shown
			}
			return w <= 0 || offset+w > shown
		})
	}
	container.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(8)).Children(func() {
			ui.Row().Style(s.Gap(8), s.Align(s.Center), s.MinWidth(0)).Children(func() {
				ui.Icon(icons.Sparkles()).Style(theme.Style(func(tok *theme.Tokens) s.Attr {
					return s.Of(s.Width(15), s.Height(15), s.TextColor(tok.Accent.Brand.Mark))
				})).AccessHidden(true)
				ui.Text(liveText(compareCopy, "StructuredTitle")).
					Style(theme.Style(func(tok *theme.Tokens) s.Attr {
						return s.Of(s.FontSize(tok.Typography.Body), s.FontWeight(600), s.TextColor(tok.Text.Primary), s.SingleLine(true), s.Ellipsis("…"))
					}))
			})
			if !compact {
				run := button.Button(func() string { return fmt.Sprintf("%s (%d)", compareCopy(c.Locale(), "RunCheck"), runs.Get()) }, button.Options{
					Style: button.Style{Variant: button.Neutral, Size: button.Small},
				}).OnClick(func() { runs.Set(runs.Peek() + 1) })
				bindAction(run, false)
			}
		})
		doneCount := ui.NewMemo(func() int {
			n := 0
			for _, done := range tasks {
				if done.Get() {
					n++
				}
			}
			return n
		})
		ui.Text(func() string {
			return fmt.Sprintf("%d / 3 · %s", doneCount.Get(), compareCopy(c.Locale(), "StructuredSummary"))
		}).
			Style(theme.Style(func(tok *theme.Tokens) s.Attr {
				return s.Of(s.FontSize(tok.Typography.Caption), s.FontFeatures("tnum"), s.TextColor(tok.Text.Muted), s.SingleLine(true))
			}))
		itemKeys := [3]string{"Task1", "Task2", "Task3"}
		limit := 3
		if compact {
			limit = 2
		}
		for i := 0; i < limit; i++ {
			i := i
			rowBg := func(tok *theme.Tokens) s.Color {
				if tok.Mode == theme.AppearanceBlack {
					return tok.Surface.Canvas
				}
				return tok.Surface.Raised
			}
			ui.Row().Style(theme.Style(func(tok *theme.Tokens) s.Attr {
				return s.Of(s.Width(s.Fill), s.Padding(8, 10), s.Gap(10), s.Align(s.Center), s.Radius(tok.Radius.Card), s.Background(rowBg(tok)), s.BorderWidth(theme.BorderWidthBase), s.BorderColor(tok.Border.Subtle))
			})).Children(func() {
				check := checkbox.Checkbox(tasks[i], checkbox.Options{
					Label: liveText(compareCopy, itemKeys[i]),
				})
				bindAction(check, true)
				ui.Box().Style(s.Grow(1))
				tone := func(tok *theme.Tokens) theme.Tone {
					if tasks[i].Get() {
						return tok.Status.Success
					}
					return tok.Status.Neutral
				}
				status := func() string {
					if tasks[i].Get() {
						return compareCopy(c.Locale(), "StatusDone")
					}
					return compareCopy(c.Locale(), "StatusQueued")
				}
				ui.Box().Style(theme.Style(func(tok *theme.Tokens) s.Attr {
					return s.Of(s.Padding(2, 7), s.Radius(tok.Radius.Small), s.Background(tone(tok).Surface))
				})).Children(func() {
					ui.Text(status).
						Style(theme.Style(func(tok *theme.Tokens) s.Attr {
							return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(tone(tok).Text), s.SingleLine(true))
						}))
				})
			})
		}
	})
}

func renderCompareConsolePane(scroll *ui.ScrollState, compact bool) {
	c := ui.Current()

	bg := theme.Color(func(tok *theme.Tokens) s.Color {
		if tok.Mode == theme.AppearanceBlack {
			return tok.Surface.Canvas
		}
		return tok.Surface.Inset
	})
	pad := float32(16)
	if compact {
		pad = 10
	}
	var container ui.Element
	if compact {
		container = ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(bg), s.Padding(pad), s.Gap(6))
	} else {
		container = ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(bg), s.Padding(pad), s.Gap(8)).TrackScroll(scroll)
	}
	container.Children(func() {
		header := ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(8))
		if !compact {
			header.Style(s.MinHeight(theme.ControlHeightSmall))
		}
		header.Children(func() {
			ui.Row().Style(s.Gap(6), s.Align(s.Center), s.MinWidth(0)).Children(func() {
				ui.Icon(icons.Terminal()).Style(theme.Style(func(tok *theme.Tokens) s.Attr {
					return s.Of(s.Width(14), s.Height(14), s.TextColor(tok.Text.Secondary))
				})).AccessHidden(true)
				ui.Text(liveText(compareCopy, "ConsoleTitle")).
					Style(theme.Style(func(tok *theme.Tokens) s.Attr {
						return s.Of(s.Font(tok.Typography.MonoFont), s.FontSize(tok.Typography.Caption), s.FontWeight(600), s.TextColor(tok.Text.Primary), s.SingleLine(true), s.Ellipsis("…"))
					}))
			})
			if !compact {
				liveBadge := ui.Box().Style(theme.Style(func(tok *theme.Tokens) s.Attr {
					return s.Of(s.Padding(2, 8), s.Radius(tok.Radius.Small), s.Background(tok.Status.Success.Surface))
				}))
				liveBadge.Style(theme.Style(func(tok *theme.Tokens) s.Attr {
					if tok.Mode == theme.AppearanceBlack {
						return s.Of(s.BorderWidth(theme.BorderWidthBase), s.BorderColor(tok.Status.Success.Border))
					}
					return s.BorderWidth(0)
				}))
				liveBadge.Children(func() {
					ui.Text(func() string { return fmt.Sprintf("127.0.0.1:8080 · %s", compareCopy(c.Locale(), "ConsoleLive")) }).
						Style(theme.Style(func(tok *theme.Tokens) s.Attr {
							return s.Of(s.Font(tok.Typography.MonoFont), s.FontSize(tok.Typography.Caption), s.FontFeatures("tnum"), s.TextColor(tok.Status.Success.Text), s.SingleLine(true))
						}))
				})
			}
		})
		if !compact {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(8)).Children(func() {
				ui.Text("$ dev-server --port 8080 --watch").
					Style(theme.Style(func(tok *theme.Tokens) s.Attr {
						return s.Of(s.Font(tok.Typography.MonoFont), s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Muted), s.SingleLine(true), s.Ellipsis("…"))
					}))
				ui.Text(liveText(compareCopy, "ConsoleEvents")).
					Style(theme.Style(func(tok *theme.Tokens) s.Attr {
						return s.Of(s.Font(tok.Typography.MonoFont), s.FontSize(tok.Typography.Caption), s.FontFeatures("tnum"), s.TextColor(tok.Text.Muted), s.SingleLine(true))
					}))
			})
		}
		limit := len(compareConsoleEntries)
		rowPadV := float32(6)
		if compact {
			limit = 3
			rowPadV = 4
		}
		rowBg := func(tok *theme.Tokens) s.Color {
			if tok.Mode == theme.AppearanceBlack {
				return tok.Surface.Canvas
			}
			return tok.Surface.Base
		}
		for i := 0; i < limit; i++ {
			entry := compareConsoleEntries[i]
			tone := func(tok *theme.Tokens) theme.Tone {
				if entry.kind == "ok" {
					return tok.Status.Success
				}
				return tok.Status.Neutral
			}
			ui.Row().Style(theme.Style(func(tok *theme.Tokens) s.Attr {
				return s.Of(s.Width(s.Fill), s.Padding(rowPadV, 10), s.Gap(10), s.Align(s.Center), s.Radius(tok.Radius.Small), s.Background(rowBg(tok)), s.BorderWidth(theme.BorderWidthBase), s.BorderColor(tok.Border.Subtle))
			})).Children(func() {
				ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Gap(8), s.Align(s.Center)).Children(func() {
					ui.Text(entry.line).
						Style(theme.Style(func(tok *theme.Tokens) s.Attr {
							return s.Of(s.Font(tok.Typography.MonoFont), s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Primary), s.SingleLine(true), s.Ellipsis("…"))
						}))
				})
				ui.Row().Style(s.Gap(10), s.Align(s.Center), s.NoShrink(true)).Children(func() {
					if !compact {
						ui.Text(entry.target).
							Style(theme.Style(func(tok *theme.Tokens) s.Attr {
								return s.Of(s.Font(tok.Typography.MonoFont), s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Secondary), s.SingleLine(true))
							}))
						ui.Text(entry.metric).
							Style(theme.Style(func(tok *theme.Tokens) s.Attr {
								return s.Of(s.Font(tok.Typography.MonoFont), s.FontSize(tok.Typography.Caption), s.FontFeatures("tnum"), s.TextColor(tok.Text.Muted), s.SingleLine(true))
							}))
					}
					ui.Text(entry.stamp).
						Style(theme.Style(func(tok *theme.Tokens) s.Attr {
							return s.Of(s.Font(tok.Typography.MonoFont), s.FontSize(tok.Typography.Caption), s.FontFeatures("tnum"), s.TextColor(tok.Text.Muted), s.SingleLine(true))
						}))
					tagBox := ui.Box().Style(theme.Style(func(tok *theme.Tokens) s.Attr {
						return s.Of(s.Padding(1, 6), s.Radius(tok.Radius.Small), s.Background(tone(tok).Surface))
					}))
					tagBox.Style(theme.Style(func(tok *theme.Tokens) s.Attr {
						if tok.Mode == theme.AppearanceBlack {
							return s.Of(s.BorderWidth(theme.BorderWidthBase), s.BorderColor(tone(tok).Border))
						}
						return s.BorderWidth(0)
					}))
					tagBox.Children(func() {
						ui.Text(entry.tag).
							Style(theme.Style(func(tok *theme.Tokens) s.Attr {
								return s.Of(s.Font(tok.Typography.MonoFont), s.FontSize(tok.Typography.Caption), s.TextColor(tone(tok).Text), s.SingleLine(true))
							}))
					})
				})
			})
		}
	})
}
