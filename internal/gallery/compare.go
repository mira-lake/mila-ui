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

func compareRadiusValue(name string, panelRadius float32) float32 {
	switch name {
	case "none":
		return 0
	case "large":
		return 14
	default:
		return panelRadius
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

		radius := compareRadiusValue(d.Radius, tok.Radius.Panel)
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
				)).FontSize(theme.TokensOf(c).Typography.Caption).FontFeatures("tnum").TextColor(tok.Text.Muted)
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

		frame := ui.Box(c).FillWidth().Height(height).Radius(theme.TokensOf(c).Radius.Panel).Border(theme.BorderWidthBase, tok.Border.Subtle).Clip()
		frame.Children(func() {
			compare.Compare(c.Key("live-demo"), &d.Position, compare.Options{
				Label:        compareCopy(locale, "LiveAria"),
				Interaction:  compare.HandleOnly,
				Edge:         compareEdgeValue(d.Edge),
				Radius:       theme.TokensOf(c).Radius.Panel,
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

		frame := ui.Box(c).FillWidth().Height(height).Radius(theme.TokensOf(c).Radius.Panel).Border(theme.BorderWidthBase, tok.Border.Subtle).Clip()
		frame.Children(func() {
			compare.Wipe(c.Key("wipe-demo"), comparePaneValue(d.Pane), compare.WipeOptions{
				Radius:       theme.TokensOf(c).Radius.Panel,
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
			b.WriteString("    Radius: theme.TokensOf(c).Radius.Panel,\n")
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
		b.WriteString("    Radius:      theme.TokensOf(c).Radius.Panel,\n")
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
		b.WriteString("    Radius: theme.TokensOf(c).Radius.Panel,\n")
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
				ui.Text(c, compareCopy(c.Locale(), "SliderContract")).FontSize(theme.TokensOf(c).Typography.Body).LineHeight(1.7)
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
				ui.Text(c, compareCopy(c.Locale(), "LiveContract")).FontSize(theme.TokensOf(c).Typography.Body).LineHeight(1.7)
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
				ui.Text(c, compareCopy(c.Locale(), "WipeContract")).FontSize(theme.TokensOf(c).Typography.Body).LineHeight(1.7)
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
					ui.Text(c, section.Title).FontSize(theme.TokensOf(c).Typography.Section).FontWeight(600)
					section.Body(c, d.ContentWidth)
				})
			}
		},
	}
}
