package gallery

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/compare"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	compareSliderPage = 808

	compareSliderID = "compare-slider"
	compareLiveID   = "compare-live"
	compareWipeID   = "compare-wipe"
)

type compareSliderDemo struct {
	Position     float64
	LastCommit   float64
	Commits      int
	ShowLabels   bool
	DisableFlick bool
	Radius       string
	Edge         string
	Reduced      bool
	code         exampleCodeCache[compareSliderCodeKey]
}

type compareSliderCodeKey struct {
	ShowLabels   bool
	DisableFlick bool
	Radius       string
	Edge         string
	Reduced      bool
}

type compareLiveDemo struct {
	Position     float64
	Edge         string
	Reduced      bool
	Tasks        [3]bool
	Runs         int
	BeforeScroll ui.ScrollState
	AfterScroll  ui.ScrollState
	code         exampleCodeCache[compareLiveCodeKey]
}

type compareLiveCodeKey struct {
	Edge    string
	Reduced bool
}

type compareWipeDemo struct {
	Pane         string
	Tempo        string
	Reduced      bool
	Switches     int
	Tasks        [3]bool
	Runs         int
	BeforeScroll ui.ScrollState
	AfterScroll  ui.ScrollState
	code         exampleCodeCache[compareWipeCodeKey]
}

type compareWipeCodeKey struct {
	Pane    string
	Tempo   string
	Reduced bool
}

type compareFamily struct {
	Slider        compareSliderDemo
	SliderModule  compareSliderDemo
	SliderPreview compareSliderDemo
	Live          compareLiveDemo
	LiveModule    compareLiveDemo
	LivePreview   compareLiveDemo
	Wipe          compareWipeDemo
	WipeModule    compareWipeDemo
	WipePreview   compareWipeDemo
}

func newCompareFamily() compareFamily {
	slider := compareSliderDemo{
		Position:   0.52,
		LastCommit: 0.52,
		ShowLabels: true,
		Radius:     "panel",
		Edge:       "peek",
	}
	live := compareLiveDemo{
		Position: 0.54,
		Edge:     "peek",
		Tasks:    [3]bool{true, false, false},
		Runs:     2,
	}
	wipe := compareWipeDemo{
		Pane:  "before",
		Tempo: "standard",
		Tasks: [3]bool{true, true, false},
		Runs:  3,
	}
	return compareFamily{
		Slider:        slider,
		SliderModule:  slider,
		SliderPreview: slider,
		Live:          live,
		LiveModule:    live,
		LivePreview:   live,
		Wipe:          wipe,
		WipeModule:    wipe,
		WipePreview:   wipe,
	}
}

func compareCopy(locale, key string) string {
	return galleryText(locale, "compare"+key)
}

func compareRadiusValue(name string) float32 {
	switch name {
	case "none":
		return 0
	case "large":
		return 14
	default:
		return theme.RadiusPanel
	}
}

func compareEdgeValue(name string) compare.EdgeBehavior {
	if name == "hide" {
		return compare.EdgeHide
	}
	return compare.EdgePeek
}

func compareWipeDuration(tempo string) time.Duration {
	switch tempo {
	case "fast":
		return theme.DurationSlow
	case "deliberate":
		return 640 * time.Millisecond
	default:
		return theme.DurationRelease
	}
}

func comparePaneValue(name string) compare.Pane {
	if name == "after" {
		return compare.After
	}
	return compare.Before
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

	root := ui.Box(c).Fill().Background(bg).Clip()
	root.Draw(func(p *ui.Painter, r ui.Rect) {
		if r.W <= 0 || r.H <= 0 {
			return
		}
		grid := tok.Border.Hairline
		if !rendered {
			grid = tok.Border.Subtle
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
		strokeCol := tok.Border.Strong
		strokeW := float32(1.5)
		if rendered {
			strokeCol = tok.Accent.Teal.Mark
			strokeW = 2.5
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
				cardBorder = tok.Border.Control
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
						Radius(theme.RadiusCard).Background(cardBg).Border(theme.BorderWidthBase, cardBorder)
					if rendered && !isBlack {
						tok.Shadow.Subtle.Apply(card)
					}
					card.Children(func() {
						ui.Row(c).FillWidth().AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
							ui.Text(c, compareCopy(locale, metric.titleKey)).
								FontSize(theme.FontCaption).TextColor(tok.Text.Muted).SingleLine()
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
							FontSize(theme.FontSection).FontWeight(600).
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
						FontSize(theme.FontCaption).TextColor(tok.Text.Muted).SingleLine()
					badgeBg := tok.Surface.Subtle
					badgeText := tok.Text.Muted
					badgeKey := "SceneDraft"
					if rendered {
						badgeBg = tok.Status.Success.Surface
						badgeText = tok.Status.Success.Text
						badgeKey = "SceneFinal"
					}
					ui.Box(c).Padding(3, 8).Radius(theme.RadiusSmall).Background(badgeBg).Children(func() {
						ui.Text(c, compareCopy(locale, badgeKey)).
							FontSize(theme.FontCaption).FontWeight(500).TextColor(badgeText).SingleLine()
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
					FontSize(theme.FontBody).FontWeight(600).TextColor(tok.Text.Primary).SingleLine().Ellipsis("…")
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
			FontSize(theme.FontCaption).FontFeatures("tnum").TextColor(tok.Text.Muted).SingleLine()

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
				Radius(theme.RadiusCard).Background(rowBg).Border(theme.BorderWidthBase, tok.Border.Subtle).Children(func() {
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
				ui.Box(c).Padding(2, 7).Radius(theme.RadiusSmall).Background(tone.Surface).Children(func() {
					ui.Text(c, compareCopy(locale, statusKey)).
						FontSize(theme.FontCaption).TextColor(tone.Text).SingleLine()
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
					Font("monospace").FontSize(theme.FontCaption).FontWeight(600).
					TextColor(tok.Text.Primary).SingleLine().Ellipsis("…")
			})
			if !compact {
				ui.Box(c).Padding(2, 8).Radius(theme.RadiusSmall).Background(tok.Status.Success.Surface).Children(func() {
					ui.Text(c, fmt.Sprintf("127.0.0.1:8080 · %s", compareCopy(locale, "ConsoleLive"))).
						Font("monospace").FontSize(theme.FontCaption).FontFeatures("tnum").
						TextColor(tok.Status.Success.Text).SingleLine()
				})
			}
		})

		if !compact {
			ui.Row(c).FillWidth().AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(8).Children(func() {
				ui.Text(c, "$ dev-server --port 8080 --watch").
					Font("monospace").FontSize(theme.FontCaption).TextColor(tok.Text.Muted).SingleLine().Ellipsis("…")
				ui.Text(c, compareCopy(locale, "ConsoleEvents")).
					Font("monospace").FontSize(theme.FontCaption).FontFeatures("tnum").
					TextColor(tok.Text.Muted).SingleLine()
			})
		}

		entries := []struct {
			kind   string
			tag    string
			line   string
			target string
			metric string
			stamp  string
		}{
			{"ok", "READY", "listening on http://127.0.0.1:8080", "http/server", "12ms", "09:41:02"},
			{"info", "INFO", "watching ./src and ./assets", "fs/watch", "2 dirs", "09:41:02"},
			{"ok", "OK", "bundled workspace modules", "bundle/app", "48ms", "09:41:03"},
			{"info", "INFO", "hot reload channel attached", "ws/client#2", "active", "09:41:05"},
			{"ok", "OK", "rebuilt theme stylesheet tokens", "css/tokens", "6ms", "09:41:09"},
			{"info", "INFO", "saved local workspace snapshot", "state/snap#4", "18 KB", "09:41:14"},
			{"ok", "OK", "synced preview route manifest", "route/index", "9ms", "09:41:18"},
			{"ok", "OK", "verified live asset checksums", "assets/hash", "14ms", "09:41:21"},
		}
		limit := len(entries)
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
			entry := entries[i]
			c.Key(i)
			tone := tok.Status.Neutral
			if entry.kind == "ok" {
				tone = tok.Status.Success
			}
			ui.Row(c).FillWidth().Padding(rowPadV, 10).Gap(10).AlignItems(ui.Center).
				Radius(theme.RadiusSmall).Background(rowBg).Border(theme.BorderWidthBase, tok.Border.Subtle).Children(func() {
				ui.Row(c).Grow(1).MinWidth(0).Gap(8).AlignItems(ui.Center).Children(func() {
					ui.Text(c, entry.tag).
						Font("monospace").FontSize(theme.FontCaption).FontWeight(600).
						TextColor(tone.Text).SingleLine()
					ui.Text(c, entry.line).
						Font("monospace").FontSize(theme.FontCaption).
						TextColor(tok.Text.Primary).SingleLine().Ellipsis("…")
				})
				ui.Row(c).Gap(10).AlignItems(ui.Center).Shrink(0).Children(func() {
					if !compact {
						ui.Text(c, entry.target).
							Font("monospace").FontSize(theme.FontCaption).
							TextColor(tok.Text.Secondary).SingleLine()
						ui.Text(c, entry.metric).
							Font("monospace").FontSize(theme.FontCaption).FontFeatures("tnum").
							TextColor(tok.Text.Muted).SingleLine()
					}
					ui.Text(c, entry.stamp).
						Font("monospace").FontSize(theme.FontCaption).FontFeatures("tnum").
						TextColor(tok.Text.Muted).SingleLine()
					ui.Box(c).Padding(1, 6).Radius(theme.RadiusSmall).Background(tone.Surface).Children(func() {
						ui.Text(c, entry.tag).
							Font("monospace").FontSize(theme.FontCaption).TextColor(tone.Text).SingleLine()
					})
				})
			})
		}
	})
}

func renderCompareSliderDemo(c *ui.Context, d *compareSliderDemo, compact bool) {
	locale := c.Locale()
	tok := theme.TokensFor(c.Theme())
	height := float32(300)
	if compact {
		height = 104
	}
	var beforeLabel, afterLabel string
	if d.ShowLabels && !compact {
		beforeLabel = compareCopy(locale, "LabelBefore")
		afterLabel = compareCopy(locale, "LabelAfter")
	}

	ui.Column(c).FillWidth().MinWidth(0).Gap(10).Children(func() {
		if !compact {
			ui.Row(c).FillWidth().Wrap().Gap(12).AlignItems(ui.End).Children(func() {
				pageTransitionLabel(c, compareCopy(locale, "SettingRadius"), func() {
					segmented.Segmented(c.Key("radius"), &d.Radius, []segmented.SegmentOption{
						{ID: "none", Label: "0"},
						{ID: "panel", Label: "6"},
						{ID: "large", Label: "14"},
					}, segmented.Options{Label: compareCopy(locale, "SettingRadius"), Size: button.Small})
				})
				pageTransitionLabel(c, compareCopy(locale, "SettingEdge"), func() {
					segmented.Segmented(c.Key("edge"), &d.Edge, []segmented.SegmentOption{
						{ID: "peek", Label: compareCopy(locale, "EdgePeek")},
						{ID: "hide", Label: compareCopy(locale, "EdgeHide")},
					}, segmented.Options{Label: compareCopy(locale, "SettingEdge"), Size: button.Small})
				})
				checkbox.Checkbox(c.Key("labels"), &d.ShowLabels, checkbox.Options{Label: compareCopy(locale, "OptLabels")})
				checkbox.Checkbox(c.Key("no-flick"), &d.DisableFlick, checkbox.Options{Label: compareCopy(locale, "OptDisableFlick")})
				checkbox.Checkbox(c.Key("reduced"), &d.Reduced, checkbox.Options{Label: compareCopy(locale, "OptReduceMotion")})
			})
		}

		radius := compareRadiusValue(d.Radius)
		frame := ui.Box(c).FillWidth().Height(height).Radius(radius).Border(theme.BorderWidthBase, tok.Border.Subtle).Clip()
		frame.Children(func() {
			compare.Compare(c.Key("slider-demo"), &d.Position, compare.Options{
				Label:        compareCopy(locale, "SliderAria"),
				BeforeLabel:  beforeLabel,
				AfterLabel:   afterLabel,
				Interaction:  compare.SurfaceDrag,
				Edge:         compareEdgeValue(d.Edge),
				Radius:       radius,
				DisableFlick: d.DisableFlick,
				ReduceMotion: d.Reduced,
				OnCommit: func() {
					d.LastCommit = d.Position
					d.Commits++
				},
			}, func() {
				renderCompareBlueprintScene(c, false, compact)
			}, func() {
				renderCompareBlueprintScene(c, true, compact)
			}).Fill()
		})

		if !compact {
			ui.Row(c).FillWidth().AlignItems(ui.Center).Justify(ui.SpaceBetween).Wrap().Gap(8).Children(func() {
				ui.Text(c, fmt.Sprintf("%s %d%% · %s %d%%",
					compareCopy(locale, "LiveReadout"), int(math.Round(d.Position*100)),
					compareCopy(locale, "CommitReadout"), int(math.Round(d.LastCommit*100)),
				)).FontSize(theme.FontCaption).FontFeatures("tnum").TextColor(tok.Text.Muted)
				ui.Row(c).Gap(6).Children(func() {
					for _, preset := range []struct {
						key   string
						label string
						val   float64
					}{
						{"p0", "0%", 0},
						{"p50", "50%", 0.5},
						{"p100", "100%", 1},
					} {
						button.Button(c.Key(preset.key), preset.label, button.Options{
							Style: button.Style{Variant: button.Quiet, Size: button.Small},
						}).OnClick(func() {
							d.Position = preset.val
						})
					}
				})
			})
		}
	})
}

func renderCompareLiveDemo(c *ui.Context, d *compareLiveDemo, compact bool) {
	locale := c.Locale()
	tok := theme.TokensFor(c.Theme())
	height := float32(300)
	if compact {
		height = 104
	}
	ui.Column(c).FillWidth().MinWidth(0).Gap(10).Children(func() {
		if !compact {
			ui.Row(c).FillWidth().Wrap().Gap(12).AlignItems(ui.End).Children(func() {
				pageTransitionLabel(c, compareCopy(locale, "SettingEdge"), func() {
					segmented.Segmented(c.Key("live-edge"), &d.Edge, []segmented.SegmentOption{
						{ID: "peek", Label: compareCopy(locale, "EdgePeek")},
						{ID: "hide", Label: compareCopy(locale, "EdgeHide")},
					}, segmented.Options{Label: compareCopy(locale, "SettingEdge"), Size: button.Small})
				})
				checkbox.Checkbox(c.Key("live-reduced"), &d.Reduced, checkbox.Options{Label: compareCopy(locale, "OptReduceMotion")})
				ui.Box(c).Grow(1)
				ui.Row(c).MinHeight(theme.ControlHeightMedium).AlignItems(ui.Center).Gap(6).Children(func() {
					for _, preset := range []struct {
						key   string
						label string
						val   float64
					}{
						{"l0", compareCopy(locale, "ShowConsole"), 0},
						{"l50", "50%", 0.5},
						{"l100", compareCopy(locale, "ShowStructured"), 1},
					} {
						button.Button(c.Key(preset.key), preset.label, button.Options{
							Style: button.Style{Variant: button.Quiet, Size: button.Small},
						}).OnClick(func() {
							d.Position = preset.val
						})
					}
				})
			})
		}

		frame := ui.Box(c).FillWidth().Height(height).Radius(theme.RadiusPanel).Border(theme.BorderWidthBase, tok.Border.Subtle).Clip()
		frame.Children(func() {
			compare.Compare(c.Key("live-demo"), &d.Position, compare.Options{
				Label:        compareCopy(locale, "LiveAria"),
				Interaction:  compare.HandleOnly,
				Edge:         compareEdgeValue(d.Edge),
				Radius:       theme.RadiusPanel,
				ReduceMotion: d.Reduced,
			}, func() {
				renderCompareStructuredPane(c, &d.Tasks, &d.Runs, &d.BeforeScroll, compact)
			}, func() {
				renderCompareConsolePane(c, &d.AfterScroll, compact)
			}).Fill()
		})
	})
}

func renderCompareWipeDemo(c *ui.Context, d *compareWipeDemo, compact bool) {
	locale := c.Locale()
	tok := theme.TokensFor(c.Theme())
	height := float32(300)
	if compact {
		height = 104
	}
	ui.Column(c).FillWidth().MinWidth(0).Gap(10).Children(func() {
		if !compact {
			ui.Row(c).FillWidth().Wrap().Gap(12).AlignItems(ui.End).Children(func() {
				pageTransitionLabel(c, compareCopy(locale, "SettingPane"), func() {
					segmented.Segmented(c.Key("wipe-pane"), &d.Pane, []segmented.SegmentOption{
						{ID: "before", Label: compareCopy(locale, "ShowStructured")},
						{ID: "after", Label: compareCopy(locale, "ShowConsole")},
					}, segmented.Options{Label: compareCopy(locale, "SettingPane"), Size: button.Small})
				})
				button.Button(c.Key("wipe-toggle"), compareCopy(locale, "ToggleSweep"), button.Options{
					Style: button.Style{Variant: button.Primary, Size: button.Medium},
				}).OnClick(func() {
					if d.Pane == "before" {
						d.Pane = "after"
					} else {
						d.Pane = "before"
					}
					d.Switches++
				})
				pageTransitionLabel(c, compareCopy(locale, "SettingTempo"), func() {
					segmented.Segmented(c.Key("wipe-tempo"), &d.Tempo, []segmented.SegmentOption{
						{ID: "fast", Label: compareCopy(locale, "TempoFast")},
						{ID: "standard", Label: compareCopy(locale, "TempoStandard")},
						{ID: "deliberate", Label: compareCopy(locale, "TempoSlow")},
					}, segmented.Options{Label: compareCopy(locale, "SettingTempo"), Size: button.Small})
				})
				checkbox.Checkbox(c.Key("wipe-reduced"), &d.Reduced, checkbox.Options{Label: compareCopy(locale, "OptReduceMotion")})
			})
		}

		frame := ui.Box(c).FillWidth().Height(height).Radius(theme.RadiusPanel).Border(theme.BorderWidthBase, tok.Border.Subtle).Clip()
		frame.Children(func() {
			compare.Wipe(c.Key("wipe-demo"), comparePaneValue(d.Pane), compare.WipeOptions{
				Radius:       theme.RadiusPanel,
				Duration:     compareWipeDuration(d.Tempo),
				ReduceMotion: d.Reduced,
			}, func() {
				renderCompareStructuredPane(c, &d.Tasks, &d.Runs, &d.BeforeScroll, compact)
			}, func() {
				renderCompareConsolePane(c, &d.AfterScroll, compact)
			}).Fill()
		})
	})
}

func compareSliderCode(d *compareSliderDemo) string {
	key := compareSliderCodeKey{d.ShowLabels, d.DisableFlick, d.Radius, d.Edge, d.Reduced}
	return d.code.get(key, func() string {
		var b strings.Builder
		b.WriteString("c.Key(\"scene-compare\")\n")
		b.WriteString("compare.Compare(c, &model.Position, compare.Options{\n")
		b.WriteString("    Label: \"Scene comparison\",\n")
		if d.ShowLabels {
			b.WriteString("    BeforeLabel: \"Wireframe\",\n")
			b.WriteString("    AfterLabel:  \"Rendered\",\n")
		}
		if d.Edge == "hide" {
			b.WriteString("    Edge: compare.EdgeHide,\n")
		}
		switch d.Radius {
		case "panel":
			b.WriteString("    Radius: theme.RadiusPanel,\n")
		case "large":
			b.WriteString("    Radius: 14,\n")
		}
		if d.DisableFlick {
			b.WriteString("    DisableFlick: true,\n")
		}
		if d.Reduced {
			b.WriteString("    ReduceMotion: true,\n")
		}
		b.WriteString("}, func() {\n    wireframeView(c)\n}, func() {\n    renderedView(c)\n}).Height(300)")
		return b.String()
	})
}

func compareLiveCode(d *compareLiveDemo) string {
	key := compareLiveCodeKey{d.Edge, d.Reduced}
	return d.code.get(key, func() string {
		var b strings.Builder
		b.WriteString("c.Key(\"dual-viewport\")\n")
		b.WriteString("compare.Compare(c, &model.Split, compare.Options{\n")
		b.WriteString("    Label:       \"Workspace comparison\",\n")
		b.WriteString("    Interaction: compare.HandleOnly,\n")
		if d.Edge == "hide" {
			b.WriteString("    Edge:        compare.EdgeHide,\n")
		}
		b.WriteString("    Radius:      theme.RadiusPanel,\n")
		if d.Reduced {
			b.WriteString("    ReduceMotion: true,\n")
		}
		b.WriteString("}, func() {\n    structuredView(c)\n}, func() {\n    consoleView(c)\n}).Height(300)")
		return b.String()
	})
}

func compareWipeCode(d *compareWipeDemo) string {
	key := compareWipeCodeKey{d.Pane, d.Tempo, d.Reduced}
	return d.code.get(key, func() string {
		var b strings.Builder
		initial := "compare.Before"
		if d.Pane == "after" {
			initial = "compare.After"
		}
		fmt.Fprintf(&b, "// Retain model.Pane (initialized to %s) and toggle it from any button or shortcut.\n", initial)
		b.WriteString("c.Key(\"viewport-wipe\")\n")
		b.WriteString("compare.Wipe(c, model.Pane, compare.WipeOptions{\n")
		b.WriteString("    Radius: theme.RadiusPanel,\n")
		switch d.Tempo {
		case "fast":
			b.WriteString("    Duration: theme.DurationSlow,\n")
		case "deliberate":
			b.WriteString("    Duration: 640 * time.Millisecond,\n")
		}
		if d.Reduced {
			b.WriteString("    ReduceMotion: true,\n")
		}
		b.WriteString("}, func() {\n    structuredView(c)\n}, func() {\n    consoleView(c)\n}).Height(300)")
		return b.String()
	})
}

func (s *State) compareSections(kind int) []documentSection {
	switch kind {
	case 0:
		d := &s.Compare.Slider
		if s.Browser.ModuleStageOnly {
			d = &s.Compare.SliderModule
		}
		return []documentSection{
			{ID: "usage", Title: compareCopy(s.locale, "SectionUsage"), Body: func(c *ui.Context, _ float32) {
				s.documentExample(c, documentExampleOptions{
					ID: "usage", Label: compareCopy(c.Locale(), "SectionUsage"),
					Code:    compareSliderCode(d),
					Preview: func() { renderCompareSliderDemo(c, d, false) },
				})
			}},
			{ID: "contract", Title: compareCopy(s.locale, "SectionContract"), Body: func(c *ui.Context, _ float32) {
				ui.Text(c, compareCopy(c.Locale(), "SliderContract")).FontSize(theme.FontBody).LineHeight(1.7)
			}},
		}
	case 1:
		d := &s.Compare.Live
		if s.Browser.ModuleStageOnly {
			d = &s.Compare.LiveModule
		}
		return []documentSection{
			{ID: "usage", Title: compareCopy(s.locale, "SectionUsage"), Body: func(c *ui.Context, _ float32) {
				s.documentExample(c, documentExampleOptions{
					ID: "usage", Label: compareCopy(c.Locale(), "SectionUsage"),
					Code:    compareLiveCode(d),
					Preview: func() { renderCompareLiveDemo(c, d, false) },
				})
			}},
			{ID: "contract", Title: compareCopy(s.locale, "SectionContract"), Body: func(c *ui.Context, _ float32) {
				ui.Text(c, compareCopy(c.Locale(), "LiveContract")).FontSize(theme.FontBody).LineHeight(1.7)
			}},
		}
	default:
		d := &s.Compare.Wipe
		if s.Browser.ModuleStageOnly {
			d = &s.Compare.WipeModule
		}
		return []documentSection{
			{ID: "usage", Title: compareCopy(s.locale, "SectionUsage"), Body: func(c *ui.Context, _ float32) {
				s.documentExample(c, documentExampleOptions{
					ID: "usage", Label: compareCopy(c.Locale(), "SectionUsage"),
					Code:    compareWipeCode(d),
					Preview: func() { renderCompareWipeDemo(c, d, false) },
				})
			}},
			{ID: "contract", Title: compareCopy(s.locale, "SectionContract"), Body: func(c *ui.Context, _ float32) {
				ui.Text(c, compareCopy(c.Locale(), "WipeContract")).FontSize(theme.FontBody).LineHeight(1.7)
			}},
		}
	}
}

func compareCatalogEntry(kind int) CatalogEntry {
	id := []string{compareSliderID, compareLiveID, compareWipeID}[kind]
	nameKey := []string{"catalog_compare_slider_name", "catalog_compare_live_name", "catalog_compare_wipe_name"}[kind]
	purposeKey := []string{"catalog_compare_slider_purpose", "catalog_compare_live_purpose", "catalog_compare_wipe_purpose"}[kind]
	name := galleryText("zh-Hans", nameKey)
	return CatalogEntry{
		Index: compareSliderPage + kind, ID: id,
		Name: name, ShortName: name,
		Purpose:         galleryText("zh-Hans", purposeKey),
		NavigationGroup: "基础控件", NavigationModule: "视图对比", Category: "布局与容器",
		Topic:      "compare",
		sourceFile: "compare.go", Measure: MeasureWide, LivePreview: true, frame: scrollFrame,
		sections: func(s *State) []documentSection { return s.compareSections(kind) },
		render: func(s *State, c *ui.Context, d demoSize) {
			for _, section := range s.compareSections(kind) {
				c.Key(section.ID)
				ui.Column(c).FillWidth().Gap(14).Children(func() {
					ui.Text(c, section.Title).FontSize(theme.FontSection).FontWeight(600)
					section.Body(c, d.ContentWidth)
				})
			}
		},
	}
}
