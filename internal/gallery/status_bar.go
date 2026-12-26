package gallery

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/statusbar"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	statusBarPage = 806
	statusBarID   = "status-bar"
)

type statusBarCustomCacheKey struct {
	locale      string
	canaryColor style.Color
}

type statusBarDemo struct {
	initialized    bool
	locale         string
	cachedStep     int
	cachedSegments []statusbar.Segment
	incidentSig    *ui.Signal[int]
	inspection     statusbar.Inspection
	BlockStyle     *ui.Signal[bool]
	ShowLegend     *ui.Signal[bool]
	ShowCounts     *ui.Signal[bool]
	Compact        *ui.Signal[bool]
	ReduceMotion   *ui.Signal[bool]
	Disabled       *ui.Signal[bool]
	incidentStep   int
	customKey      statusBarCustomCacheKey
	customReady    bool
	customSegs     []statusbar.Segment
	customStatuses []statusbar.Status
}

type statusBarFamily struct {
	Form, Module, Preview statusBarDemo
}

func statusBarCopy(locale, key string) string {
	return galleryText(locale, "statusBarDemo"+key)
}

func (d *statusBarDemo) ensure() {
	if d.initialized {
		return
	}
	d.BlockStyle = ui.NewSignal(false)
	d.ShowCounts = ui.NewSignal(true)
	d.ShowLegend = ui.NewSignal(true)
	d.Compact = ui.NewSignal(false)
	d.ReduceMotion = ui.NewSignal(false)
	d.Disabled = ui.NewSignal(false)
	d.incidentSig = ui.NewSignal(d.incidentStep)
	d.initialized = true
}

func (d *statusBarDemo) segmentsFor(locale string, step int) []statusbar.Segment {
	if d.locale == locale && d.cachedStep == step && len(d.cachedSegments) > 0 {
		return d.cachedSegments
	}
	d.locale = locale
	d.cachedStep = step
	d.cachedSegments = buildStatusBarFixture(locale, step)
	return d.cachedSegments
}

func (d *statusBarDemo) liveSegments(c *ui.Context) func() []statusbar.Segment {
	return func() []statusbar.Segment {
		return d.segmentsFor(c.Locale(), d.incidentSig.Get())
	}
}

func (d *statusBarDemo) init(locale string) {
	d.ensure()
	if locale != "" {
		d.segmentsFor(locale, d.incidentStep)
	}
}

func buildStatusBarFixture(locale string, incidentStep int) []statusbar.Segment {
	const total = 90
	startDay := time.Date(2026, time.September, 1, 0, 0, 0, 0, time.UTC)
	segs := make([]statusbar.Segment, total)
	for i := 0; i < total; i++ {
		lbl := startDay.AddDate(0, 0, i).Format("01-02")
		st := statusbar.Operational
		desc := ""
		switch i {
		case 14, 15:
			st = statusbar.Maintenance
			desc = statusBarCopy(locale, "DescMaintenance")
		case 31:
			st = statusbar.Unknown
			desc = statusBarCopy(locale, "DescUnknown")
		case 49, 50, 72:
			st = statusbar.Degraded
			desc = statusBarCopy(locale, "DescDegraded")
		case 64:
			st = statusbar.Outage
			desc = statusBarCopy(locale, "DescOutage")
		case 65:
			st = statusbar.Degraded
			desc = statusBarCopy(locale, "DescRecovery")
		}
		segs[i] = statusbar.Segment{
			ID:          fmt.Sprintf("day-%02d", i),
			Label:       lbl,
			Status:      st,
			Description: desc,
		}
	}
	if incidentStep == 1 {
		segs[87].Status = statusbar.Degraded
		segs[87].Description = statusBarCopy(locale, "DescLiveDegraded")
		segs[88].Status = statusbar.Outage
		segs[88].Description = statusBarCopy(locale, "DescLiveOutage")
		segs[89].Status = statusbar.Outage
		segs[89].Description = statusBarCopy(locale, "DescLiveOutage")
	} else if incidentStep == 2 {
		for i := range segs {
			segs[i].Status = statusbar.Operational
			segs[i].Description = ""
		}
	}
	return segs
}

func renderStatusBarPreviewCard(d *statusBarDemo) {
	c := ui.Current()
	d.ensure()
	readSegs := d.liveSegments(c)
	ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(theme.SpaceMicro)).Children(func() {
		statusbar.Bar(readSegs, statusbar.Options{
			Label:      liveText(statusBarCopy, "ServiceTitle"),
			StartLabel: liveText(statusBarCopy, "StartLabel"),
			EndLabel:   liveText(statusBarCopy, "EndLabel"),
			Compact:    true,
		})
	})
}

func demoBarStyle(block bool) statusbar.Style {
	if block {
		return statusbar.StyleBlock
	}
	return statusbar.StyleStrip
}

func renderStatusBarShowcase(d *statusBarDemo) {
	c := ui.Current()
	d.ensure()
	readSegs := d.liveSegments(c)
	tok := theme.TokensOf()

	// Allow a two-line incident description above the strip, below the
	// section heading. Without a legend the readout opens below instead.
	panel := ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.MarginTop(theme.SpacePage),
		style.Padding(theme.SpaceGroup), style.Gap(theme.SpaceControl), paintutil.Panel(tok))
	panel.Children(func() {
		barKey := func() uint64 {
			var k uint64
			if d.BlockStyle.Get() {
				k |= 1 << 3
			}
			if d.Compact.Get() {
				k |= 1 << 2
			}
			if d.ShowLegend.Get() {
				k |= 1 << 1
			}
			if d.ShowCounts.Get() {
				k |= 1
			}
			return k
		}
		galleryWithReduced(d.ReduceMotion, func() {
			ui.DynamicOn(barKey, func(k uint64) {
				statusbar.Bar(readSegs, statusbar.Options{
					Label:      liveText(statusBarCopy, "ServiceTitle"),
					StartLabel: liveText(statusBarCopy, "StartLabel"),
					EndLabel:   liveText(statusBarCopy, "EndLabel"),
					Style:      demoBarStyle(k&(1<<3) != 0),
					Compact:    k&(1<<2) != 0,
					ShowLegend: k&(1<<1) != 0,
					ShowCounts: k&1 != 0,
					Inspection: &d.inspection,
				}).Disabled(d.Disabled.Get)
			})
		}, style.Width(style.Fill), style.MinWidth(0), style.MinHeight(3*theme.SpacePage+theme.SpaceControl))

		ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Wrap(true), style.Gap(theme.SpaceTight), style.Align(style.Center), style.Justify(style.SpaceBetween)).Children(func() {
			ui.Column().Style(style.Grow(1), style.MinWidth(140), style.Gap(theme.SpaceHairline)).Children(func() {
				ui.Text(liveText(statusBarCopy, "ServiceTitle")).Style(paintutil.BodySize(tok), style.FontWeight(600), paintutil.PrimaryText(tok))
				ui.Text(liveText(statusBarCopy, "ServiceSubtitle")).Style(paintutil.Caption(tok))
			})
			var curCounts map[statusbar.StatusID]int
			countsVer := memoVersion(func() bool {
				curCounts = statusbar.CountSegments(readSegs(), nil)
				return true
			})
			counts := func() map[statusbar.StatusID]int { countsVer.Get(); return curCounts }
			var curTone theme.Tone
			var hasTone bool
			toneVer := memoVersion(func() bool {
				palette := tok.Get().Status
				next := palette.Success
				if counts()[statusbar.Outage] > 0 {
					next = palette.Danger
				} else if counts()[statusbar.Degraded] > 0 {
					next = palette.Warning
				}
				if !hasTone || next != curTone {
					curTone, hasTone = next, true
					return true
				}
				return false
			})
			badgeTone := func() theme.Tone { toneVer.Get(); return curTone }
			ui.Row().Style(
				style.NoShrink(true), style.Padding(theme.SpaceMicro, theme.SpaceTight), style.Gap(theme.SpaceInline), style.Align(style.Center),
				style.Dynamic(func() style.Attr {
					tone := badgeTone()
					return style.Of(style.Radius(tok.Get().Radius.Control), style.Background(tone.Surface), style.BorderWidth(theme.BorderWidthBase), style.BorderColor(tone.Border))
				}),
			).Children(func() {
				ui.Box().Style(style.Width(6), style.Height(6), style.Radius(theme.RadiusPill), style.Background(func() style.Color { return badgeTone().Mark }), style.NoShrink(true)).AccessHidden(true)
				ui.Text(func() string {
					uptimePct := float64(counts()[statusbar.Operational]) / float64(max(1, len(readSegs()))) * 100
					return galleryText(c.Locale(), "statusBarDemoUptimeBadge", map[string]any{"pct": fmt.Sprintf("%.1f%%", uptimePct)})
				}).Style(paintutil.CaptionSize(tok), style.FontWeight(600), style.FontFeatures("tnum"), style.TextColor(func() style.Color { return badgeTone().Text }), style.NoWrap(true))
			})
		})
	})
}

func (d *statusBarDemo) customFixture(locale string, canaryColor style.Color) ([]statusbar.Segment, []statusbar.Status) {
	key := statusBarCustomCacheKey{locale: locale, canaryColor: canaryColor}
	if d.customReady && d.customKey == key {
		return d.customSegs, d.customStatuses
	}
	customStatuses := []statusbar.Status{
		{ID: "stable", Label: statusBarCopy(locale, "CustomStable"), Tone: statusbar.ToneSuccess, Severity: 0},
		{ID: "canary", Label: statusBarCopy(locale, "CustomCanary"), Color: canaryColor, Severity: 15},
		{ID: "rollback", Label: statusBarCopy(locale, "CustomRollback"), Tone: statusbar.ToneDanger, Severity: 35},
	}
	customSegs := d.customSegs
	if !d.customReady || d.customKey.locale != locale {
		customSegs = make([]statusbar.Segment, 48)
		for i := range customSegs {
			st := statusbar.StatusID("stable")
			desc := ""
			switch i {
			case 22, 23, 24:
				st = "canary"
				desc = statusBarCopy(locale, "CustomCanaryDesc")
			case 25:
				st = "rollback"
				desc = statusBarCopy(locale, "CustomRollbackDesc")
			}
			customSegs[i] = statusbar.Segment{
				ID:          fmt.Sprintf("rel-%02d", i),
				Label:       fmt.Sprintf("v2.%d", i+1),
				Status:      st,
				Description: desc,
			}
		}
	}
	d.customKey = key
	d.customReady = true
	d.customSegs = customSegs
	d.customStatuses = customStatuses
	return d.customSegs, d.customStatuses
}

func renderStatusBarCustomAndModes(d *statusBarDemo) {
	c := ui.Current()
	tok := theme.TokensOf()
	d.ensure()
	readSegs := d.liveSegments(c)
	customSegs := func() []statusbar.Segment {
		segs, _ := d.customFixture(c.Locale(), tok.Get().Accent.Purple.Mark)
		return segs
	}
	customStatuses := func() []statusbar.Status {
		_, labels := d.customFixture(c.Locale(), tok.Get().Accent.Purple.Mark)
		return labels
	}
	galleryWithReduced(d.ReduceMotion, func() {
		ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(theme.SpaceControl)).Children(func() {
			stylePanel := ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Padding(theme.SpaceGroup), style.Gap(theme.SpaceControl), paintutil.Panel(tok))
			stylePanel.Children(func() {
				ui.Text(liveText(statusBarCopy, "StyleCompareHeading")).Style(paintutil.BodySize(tok), style.FontWeight(600), paintutil.PrimaryText(tok))
				ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(theme.SpaceTight)).Children(func() {
					ui.Text(liveText(statusBarCopy, "StyleStripLabel")).Style(paintutil.Caption(tok))
					statusbar.Bar(readSegs, statusbar.Options{
						Label:      liveText(statusBarCopy, "StyleStripLabel"),
						StartLabel: liveText(statusBarCopy, "StartLabel"),
						EndLabel:   liveText(statusBarCopy, "EndLabel"),
						Style:      statusbar.StyleStrip,
					})
				})
				ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(theme.SpaceTight)).Children(func() {
					ui.Text(liveText(statusBarCopy, "StyleBlockLabel")).Style(paintutil.Caption(tok))
					statusbar.Bar(readSegs, statusbar.Options{
						Label:      liveText(statusBarCopy, "StyleBlockLabel"),
						StartLabel: liveText(statusBarCopy, "StartLabel"),
						EndLabel:   liveText(statusBarCopy, "EndLabel"),
						Style:      statusbar.StyleBlock,
					})
				})
			})

			panel := ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Padding(theme.SpaceGroup), style.Gap(theme.SpaceControl), paintutil.Panel(tok))
			panel.Children(func() {
				ui.Text(liveText(statusBarCopy, "CustomHeading")).Style(paintutil.BodySize(tok), style.FontWeight(600), paintutil.PrimaryText(tok))
				statusbar.Bar(customSegs, statusbar.Options{
					Label:      liveText(statusBarCopy, "CustomHeading"),
					Statuses:   customStatuses,
					StartLabel: prop.Str("v2.1"),
					EndLabel:   prop.Str("v2.48"),
					ShowLegend: true,
					ShowCounts: true,
				})
			})
		})
	}, style.Width(style.Fill), style.MinWidth(0))
}

func (d *statusBarDemo) settings() {
	d.ensure()
	ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(theme.SpaceTight)).Children(func() {
		ui.Row().Style(style.Wrap(true), style.Gap(theme.SpaceTight), style.Align(style.Center)).Children(func() {
			button.Button(liveText(statusBarCopy, "BtnIncident"), button.Options{
				Style: button.Style{Variant: button.Neutral, Size: button.Small},
			}).OnClick(func() {
				d.incidentStep = 1
				d.incidentSig.Set(1)
			})
			button.Button(liveText(statusBarCopy, "BtnRecover"), button.Options{
				Style: button.Style{Variant: button.Neutral, Size: button.Small},
			}).OnClick(func() {
				d.incidentStep = 2
				d.incidentSig.Set(2)
			})
			button.Button(liveText(statusBarCopy, "BtnReset"), button.Options{
				Style: button.Style{Variant: button.Quiet, Size: button.Small},
			}).OnClick(func() {
				d.incidentStep = 0
				d.inspection.Clear()
				d.incidentSig.Set(0)
			})
		})
		ui.Row().Style(style.Wrap(true), style.Gap(theme.SpaceControl)).Children(func() {
			checkbox.Checkbox(d.BlockStyle, checkbox.Options{Label: liveText(statusBarCopy, "OptBlockStyle")})
			checkbox.Checkbox(d.ShowLegend, checkbox.Options{Label: liveText(statusBarCopy, "OptLegend")})
			checkbox.Checkbox(d.ShowCounts, checkbox.Options{Label: liveText(statusBarCopy, "OptCounts")})
			checkbox.Checkbox(d.Compact, checkbox.Options{Label: liveText(statusBarCopy, "OptCompact")})
			checkbox.Checkbox(d.ReduceMotion, checkbox.Options{Label: liveText(statusBarCopy, "OptReduceMotion")})
			checkbox.Checkbox(d.Disabled, checkbox.Options{Label: liveText(statusBarCopy, "OptDisabled")})
		})
	})
}

func (s *State) statusBarSections() documentDetail {
	d := &s.StatusBars.Form
	if s.Browser.ModuleStageOnly {
		d = &s.StatusBars.Module
	}
	d.init(s.locale)
	stages := []documentStage{{
		ID:    "usage",
		Title: statusBarCopy(s.locale, "SectionExample"),
		Preview: func(_ float32) {
			renderStatusBarShowcase(d)
		},
		Settings: d.settings,
	}}
	if !s.Browser.ModuleStageOnly {
		stages = append(stages, documentStage{
			ID:          "custom",
			Title:       statusBarCopy(s.locale, "SectionCustom"),
			DirectStage: true,
			Preview: func(_ float32) {
				renderStatusBarCustomAndModes(d)
			},
		})
	}
	return documentDetail{
		Stages: stages,
		Code:   compiledExample("StatusBar-01"),
	}
}

func statusBarCatalogEntry() CatalogEntry {
	return CatalogEntry{
		Index:            statusBarPage,
		ID:               statusBarID,
		Name:             galleryText("zh-Hans", "catalog_status_bar_name"),
		ShortName:        galleryText("zh-Hans", "catalog_status_bar_short"),
		Purpose:          galleryText("zh-Hans", "catalog_status_bar_purpose"),
		NavigationGroup:  "专业组件",
		NavigationModule: "服务状态条",
		Category:         "数据展示",
		Topic:            "status-bar",
		Guide:            "status-bar",
		sourceFile:       "status_bar.go",
		Measure:          MeasureReading,
		LivePreview:      true,
		frame:            scrollFrame,
		sections:         func(s *State) documentDetail { return s.statusBarSections() },
	}
}
