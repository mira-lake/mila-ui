package gallery

import (
	"fmt"
	"math"
	"time"

	"github.com/egoist/mygo/style"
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
	Position     *ui.Signal[float64]
	LastCommit   *ui.Signal[float64]
	Commits      int
	ShowLabels   *ui.Signal[bool]
	DisableFlick *ui.Signal[bool]
	Radius       *ui.Signal[string]
	Edge         *ui.Signal[string]
	Reduced      *ui.Signal[bool]
}

type compareLiveDemo struct {
	Position     *ui.Signal[float64]
	Edge         *ui.Signal[string]
	Reduced      *ui.Signal[bool]
	Tasks        [3]*ui.Signal[bool]
	Runs         *ui.Signal[int]
	BeforeScroll *ui.ScrollState
	AfterScroll  *ui.ScrollState
}

type compareWipeDemo struct {
	Pane         *ui.Signal[string]
	Tempo        *ui.Signal[string]
	Reduced      *ui.Signal[bool]
	Switches     int
	Tasks        [3]*ui.Signal[bool]
	Runs         *ui.Signal[int]
	BeforeScroll *ui.ScrollState
	AfterScroll  *ui.ScrollState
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
	slider := func() compareSliderDemo {
		return compareSliderDemo{
			Position:     ui.NewSignal(0.5),
			LastCommit:   ui.NewSignal(0.5),
			ShowLabels:   ui.NewSignal(true),
			DisableFlick: ui.NewSignal(false),
			Radius:       ui.NewSignal("panel"),
			Edge:         ui.NewSignal("peek"),
			Reduced:      ui.NewSignal(false),
		}
	}
	live := func() compareLiveDemo {
		return compareLiveDemo{
			Position:     ui.NewSignal(0.54),
			Edge:         ui.NewSignal("peek"),
			Reduced:      ui.NewSignal(false),
			Tasks:        [3]*ui.Signal[bool]{ui.NewSignal(true), ui.NewSignal(false), ui.NewSignal(false)},
			Runs:         ui.NewSignal(2),
			BeforeScroll: ui.NewScrollState(),
			AfterScroll:  ui.NewScrollState(),
		}
	}
	wipe := func() compareWipeDemo {
		return compareWipeDemo{
			Pane:         ui.NewSignal("before"),
			Tempo:        ui.NewSignal("standard"),
			Reduced:      ui.NewSignal(false),
			Tasks:        [3]*ui.Signal[bool]{ui.NewSignal(true), ui.NewSignal(true), ui.NewSignal(false)},
			Runs:         ui.NewSignal(3),
			BeforeScroll: ui.NewScrollState(),
			AfterScroll:  ui.NewScrollState(),
		}
	}
	return compareFamily{
		Slider: slider(), SliderModule: slider(), SliderPreview: slider(),
		Live: live(), LiveModule: live(), LivePreview: live(),
		Wipe: wipe(), WipeModule: wipe(), WipePreview: wipe(),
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

func renderCompareSliderDemo(d *compareSliderDemo, compact bool) {
	c := ui.Current()
	tokens := theme.TokensOf()
	height := float32(300)
	if compact {
		height = 104
	}
	label := func(key string) func() string {
		return func() string {
			if d.ShowLabels.Get() && !compact {
				return compareCopy(c.Locale(), key)
			}
			return ""
		}
	}
	ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(10)).Children(func() {
		if !compact {
			ui.Row().Style(style.Width(style.Fill), style.Wrap(true), style.Gap(12), style.Align(style.End)).Children(func() {
				pageTransitionLabel(liveText(compareCopy, "SettingRadius"), func() {
					segmented.Segmented(d.Radius, func() []segmented.SegmentOption {
						return []segmented.SegmentOption{
							{ID: "none", Label: "0"},
							{ID: "panel", Label: fmt.Sprintf("%.0f", tokens.Get().Radius.Panel)},
							{ID: "large", Label: "14"},
						}
					}, segmented.Options{Label: liveText(compareCopy, "SettingRadius"), Size: button.Small})
				})
				pageTransitionLabel(liveText(compareCopy, "SettingEdge"), func() {
					segmented.Segmented(d.Edge, func() []segmented.SegmentOption {
						locale := c.Locale()
						return []segmented.SegmentOption{
							{ID: "peek", Label: compareCopy(locale, "EdgePeek")},
							{ID: "hide", Label: compareCopy(locale, "EdgeHide")},
						}
					}, segmented.Options{Label: liveText(compareCopy, "SettingEdge"), Size: button.Small})
				})
				checkbox.Checkbox(d.ShowLabels, checkbox.Options{Label: liveText(compareCopy, "OptLabels")})
				checkbox.Checkbox(d.DisableFlick, checkbox.Options{Label: liveText(compareCopy, "OptDisableFlick")})
				checkbox.Checkbox(d.Reduced, checkbox.Options{Label: liveText(compareCopy, "OptReduceMotion")})
			})
		}

		radius := func() float32 { return compareRadiusValue(d.Radius.Get(), tokens.Get().Radius.Panel) }

		frame := ui.Box().Style(theme.Style(func(tok *theme.Tokens) style.Attr {
			return style.Of(style.Width(style.Fill), style.Height(height), style.Radius(radius()), style.BorderWidth(theme.BorderWidthBase), style.BorderColor(tok.Border.Subtle), style.Overflow(style.Clip))
		}))
		frame.Children(func() {
			type compareCfg struct {
				edge         compare.EdgeBehavior
				radius       float32
				disableFlick bool
			}
			galleryWithReduced(d.Reduced.Get, func() {
				ui.DynamicOn(func() compareCfg {
					return compareCfg{
						edge:         compareEdgeValue(d.Edge.Get()),
						radius:       radius(),
						disableFlick: d.DisableFlick.Get(),
					}
				}, func(cfg compareCfg) {
					compare.Compare(d.Position, compare.Options{
						Label:        liveText(compareCopy, "SliderAria"),
						BeforeLabel:  label("LabelBefore"),
						AfterLabel:   label("LabelAfter"),
						Interaction:  compare.SurfaceDrag,
						Edge:         cfg.edge,
						Radius:       cfg.radius,
						DisableFlick: cfg.disableFlick,
						OnCommit: func() {
							d.LastCommit.Set(d.Position.Peek())
							d.Commits++
						},
					}, func() {
						renderCompareBlueprintScene(false, compact)
					}, func() {
						renderCompareBlueprintScene(true, compact)
					}).Style(style.Width(style.Fill), style.Height(style.Fill))
				})
			}, style.Width(style.Fill), style.Height(style.Fill))
		})

		if !compact {
			ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Justify(style.SpaceBetween), style.Wrap(true), style.Gap(8)).Children(func() {
				ui.Text(func() string {
					locale := c.Locale()
					return fmt.Sprintf("%s %d%% · %s %d%%",
						compareCopy(locale, "LiveReadout"), int(math.Round(d.Position.Get()*100)),
						compareCopy(locale, "CommitReadout"), int(math.Round(d.LastCommit.Get()*100)),
					)
				}).Style(theme.Style(func(tok *theme.Tokens) style.Attr {
					return style.Of(style.FontSize(tok.Typography.Caption), style.FontFeatures("tnum"), style.TextColor(tok.Text.Muted))
				}))
				ui.Row().Style(style.Gap(6)).Children(func() {
					for _, preset := range []struct {
						key   string
						label string
						val   float64
					}{
						{"p0", "0%", 0},
						{"p50", "50%", 0.5},
						{"p100", "100%", 1},
					} {
						button.Button(preset.label, button.Options{
							Style: button.Style{Variant: button.Quiet, Size: button.Small},
						}).Key(preset.key).OnClick(func() {
							d.Position.Set(preset.val)
						})
					}
				})
			})
		}
	})
}

func renderCompareLiveDemo(d *compareLiveDemo, compact bool) {
	c := ui.Current()
	tokens := theme.TokensOf()
	height := float32(300)
	if compact {
		height = 104
	}
	ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(10)).Children(func() {
		if !compact {
			ui.Row().Style(style.Width(style.Fill), style.Wrap(true), style.Gap(12), style.Align(style.End)).Children(func() {
				pageTransitionLabel(liveText(compareCopy, "SettingEdge"), func() {
					segmented.Segmented(d.Edge, func() []segmented.SegmentOption {
						locale := c.Locale()
						return []segmented.SegmentOption{
							{ID: "peek", Label: compareCopy(locale, "EdgePeek")},
							{ID: "hide", Label: compareCopy(locale, "EdgeHide")},
						}
					}, segmented.Options{Label: liveText(compareCopy, "SettingEdge"), Size: button.Small})
				})
				checkbox.Checkbox(d.Reduced, checkbox.Options{Label: liveText(compareCopy, "OptReduceMotion")})
				ui.Box().Style(style.Grow(1))
				ui.Row().Style(style.MinHeight(theme.ControlHeightMedium), style.Wrap(true), style.Align(style.Center), style.Gap(6)).Children(func() {
					button.Button(liveText(compareCopy, "RevealConsole"), button.Options{
						Style: button.Style{Variant: button.Quiet, Size: button.Small},
					}).Key("l0").OnClick(func() { d.Position.Set(0) })
					button.Button("50%", button.Options{
						Style: button.Style{Variant: button.Quiet, Size: button.Small},
					}).Key("l50").OnClick(func() { d.Position.Set(0.5) })
					button.Button(liveText(compareCopy, "RevealStructured"), button.Options{
						Style: button.Style{Variant: button.Quiet, Size: button.Small},
					}).Key("l100").OnClick(func() { d.Position.Set(1) })
				})
			})
		}

		frame := ui.Box().Style(theme.Style(func(tok *theme.Tokens) style.Attr {
			return style.Of(style.Width(style.Fill), style.Height(height), style.Radius(tok.Radius.Panel), style.BorderWidth(theme.BorderWidthBase), style.BorderColor(tok.Border.Subtle), style.Overflow(style.Clip))
		}))
		frame.Children(func() {
			type liveCfg struct {
				edge   compare.EdgeBehavior
				radius float32
			}
			galleryWithReduced(d.Reduced.Get, func() {
				ui.DynamicOn(func() liveCfg {
					return liveCfg{edge: compareEdgeValue(d.Edge.Get()), radius: tokens.Get().Radius.Panel}
				}, func(cfg liveCfg) {
					compare.Compare(d.Position, compare.Options{
						Label:       liveText(compareCopy, "LiveAria"),
						Interaction: compare.HandleOnly,
						Edge:        cfg.edge,
						Radius:      cfg.radius,
					}, func() {
						renderCompareStructuredPane(d.Tasks, d.Runs, d.BeforeScroll, compact)
					}, func() {
						renderCompareConsolePane(d.AfterScroll, compact)
					}).Style(style.Width(style.Fill), style.Height(style.Fill))
				})
			}, style.Width(style.Fill), style.Height(style.Fill))
		})
	})
}

func renderCompareWipeDemo(d *compareWipeDemo, compact bool) {
	c := ui.Current()
	tokens := theme.TokensOf()
	height := float32(300)
	if compact {
		height = 104
	}
	ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(10)).Children(func() {
		if !compact {
			ui.Row().Style(style.Width(style.Fill), style.Wrap(true), style.Gap(12), style.Align(style.End)).Children(func() {
				pageTransitionLabel(liveText(compareCopy, "SettingPane"), func() {
					segmented.Segmented(d.Pane, func() []segmented.SegmentOption {
						locale := c.Locale()
						return []segmented.SegmentOption{
							{ID: "before", Label: compareCopy(locale, "ShowStructured")},
							{ID: "after", Label: compareCopy(locale, "ShowConsole")},
						}
					}, segmented.Options{Label: liveText(compareCopy, "SettingPane"), Size: button.Small})
				})
				button.Button(liveText(compareCopy, "ToggleSweep"), button.Options{
					Style: button.Style{Variant: button.Primary, Size: button.Medium},
				}).OnClick(func() {
					if d.Pane.Peek() == "before" {
						d.Pane.Set("after")
					} else {
						d.Pane.Set("before")
					}
					d.Switches++
				})
				pageTransitionLabel(liveText(compareCopy, "SettingTempo"), func() {
					segmented.Segmented(d.Tempo, func() []segmented.SegmentOption {
						locale := c.Locale()
						return []segmented.SegmentOption{
							{ID: "fast", Label: compareCopy(locale, "TempoFast")},
							{ID: "standard", Label: compareCopy(locale, "TempoStandard")},
							{ID: "deliberate", Label: compareCopy(locale, "TempoSlow")},
						}
					}, segmented.Options{Label: liveText(compareCopy, "SettingTempo"), Size: button.Small})
				})
				checkbox.Checkbox(d.Reduced, checkbox.Options{Label: liveText(compareCopy, "OptReduceMotion")})
			})
		}

		frame := ui.Box().Style(theme.Style(func(tok *theme.Tokens) style.Attr {
			return style.Of(style.Width(style.Fill), style.Height(height), style.Radius(tok.Radius.Panel), style.BorderWidth(theme.BorderWidthBase), style.BorderColor(tok.Border.Subtle), style.Overflow(style.Clip))
		}))
		frame.Children(func() {
			type wipeCfg struct {
				radius   float32
				duration time.Duration
			}
			galleryWithReduced(d.Reduced.Get, func() {
				ui.DynamicOn(func() wipeCfg {
					return wipeCfg{radius: tokens.Get().Radius.Panel, duration: compareWipeDuration(d.Tempo.Get())}
				}, func(cfg wipeCfg) {
					compare.Wipe(func() compare.Pane { return comparePaneValue(d.Pane.Get()) }, compare.WipeOptions{
						Radius:   cfg.radius,
						Duration: cfg.duration,
					}, func() {
						renderCompareStructuredPane(d.Tasks, d.Runs, d.BeforeScroll, compact)
					}, func() {
						renderCompareConsolePane(d.AfterScroll, compact)
					}).Style(style.Width(style.Fill), style.Height(style.Fill))
				})
			}, style.Width(style.Fill), style.Height(style.Fill))
		})
	})
}

func (s *State) compareSections(kind int) documentDetail {
	switch kind {
	case 0:
		d := &s.Compare.Slider
		if s.Browser.ModuleStageOnly {
			d = &s.Compare.SliderModule
		}
		return documentDetail{
			Stages: []documentStage{{
				ID:      "usage",
				Title:   compareCopy(s.locale, "SectionUsage"),
				Preview: func(_ float32) { renderCompareSliderDemo(d, false) },
			}},
			Code: compiledExample("Compare-01"),
		}
	case 1:
		d := &s.Compare.Live
		if s.Browser.ModuleStageOnly {
			d = &s.Compare.LiveModule
		}
		return documentDetail{
			Stages: []documentStage{{
				ID:      "usage",
				Title:   compareCopy(s.locale, "SectionUsage"),
				Preview: func(_ float32) { renderCompareLiveDemo(d, false) },
			}},
			Code: compiledExample("Compare-02"),
		}
	default:
		d := &s.Compare.Wipe
		if s.Browser.ModuleStageOnly {
			d = &s.Compare.WipeModule
		}
		return documentDetail{
			Stages: []documentStage{{
				ID:      "usage",
				Title:   compareCopy(s.locale, "SectionUsage"),
				Preview: func(_ float32) { renderCompareWipeDemo(d, false) },
			}},
			Code: compiledExample("Compare-03"),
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
		Topic: "compare", Guide: "compare",
		sourceFile: "compare.go", Measure: MeasureWide, LivePreview: true, frame: scrollFrame,
		sections: func(s *State) documentDetail { return s.compareSections(kind) },
	}
}
