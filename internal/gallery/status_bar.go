package gallery

import (
	"fmt"
	"strings"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	statusBarPage = 806
	statusBarID   = "status-bar"
)

type statusBarCodeKey struct {
	locale       string
	blockStyle   bool
	showLegend   bool
	showCounts   bool
	compact      bool
	reduceMotion bool
	disabled     bool
}

type statusBarCustomCacheKey struct {
	locale      string
	canaryColor style.Color
}

type statusBarDemo struct {
	initialized    bool
	locale         string
	segments       *ui.Signal[*[]status.BarSegment]
	inspection     status.BarInspection
	BlockStyle     *ui.Signal[bool]
	ShowLegend     *ui.Signal[bool]
	ShowCounts     *ui.Signal[bool]
	Compact        *ui.Signal[bool]
	ReduceMotion   *ui.Signal[bool]
	Disabled       *ui.Signal[bool]
	incidentStep   int
	code           exampleCodeCache
	customKey      statusBarCustomCacheKey
	customReady    bool
	customSegs     []status.BarSegment
	customStatuses []status.BarStatus
}

type statusBarFamily struct {
	Form, Module, Preview statusBarDemo
}

func statusBarCopy(locale, key string) string {
	return galleryText(locale, "statusBarDemo"+key)
}

func (d *statusBarDemo) init(locale string) {
	if d.initialized && d.locale == locale {
		return
	}
	if !d.initialized {
		d.BlockStyle = ui.NewSignal(false)
		d.ShowCounts = ui.NewSignal(true)
		d.ShowLegend = ui.NewSignal(true)
		d.Compact = ui.NewSignal(false)
		d.ReduceMotion = ui.NewSignal(false)
		d.Disabled = ui.NewSignal(false)
	}
	d.initialized = true
	d.locale = locale
	d.segments = ui.NewSignal(new(buildStatusBarFixture(locale, d.incidentStep)))
}

func buildStatusBarFixture(locale string, incidentStep int) []status.BarSegment {
	const total = 90
	startDay := time.Date(2026, time.September, 1, 0, 0, 0, 0, time.UTC)
	segs := make([]status.BarSegment, total)
	for i := 0; i < total; i++ {
		lbl := startDay.AddDate(0, 0, i).Format("01-02")
		st := status.BarOperational
		desc := ""
		switch i {
		case 14, 15:
			st = status.BarMaintenance
			desc = statusBarCopy(locale, "DescMaintenance")
		case 31:
			st = status.BarUnknown
			desc = statusBarCopy(locale, "DescUnknown")
		case 49, 50, 72:
			st = status.BarDegraded
			desc = statusBarCopy(locale, "DescDegraded")
		case 64:
			st = status.BarOutage
			desc = statusBarCopy(locale, "DescOutage")
		case 65:
			st = status.BarDegraded
			desc = statusBarCopy(locale, "DescRecovery")
		}
		segs[i] = status.BarSegment{
			ID:          fmt.Sprintf("day-%02d", i),
			Label:       lbl,
			Status:      st,
			Description: desc,
		}
	}
	if incidentStep == 1 {
		segs[87].Status = status.BarDegraded
		segs[87].Description = statusBarCopy(locale, "DescLiveDegraded")
		segs[88].Status = status.BarOutage
		segs[88].Description = statusBarCopy(locale, "DescLiveOutage")
		segs[89].Status = status.BarOutage
		segs[89].Description = statusBarCopy(locale, "DescLiveOutage")
	} else if incidentStep == 2 {
		for i := range segs {
			segs[i].Status = status.BarOperational
			segs[i].Description = ""
		}
	}
	return segs
}

func statusBarUsageCode(d *statusBarDemo) string {
	key := statusBarCodeKey{
		locale:       d.locale,
		blockStyle:   d.BlockStyle.Get(),
		showLegend:   d.ShowLegend.Get(),
		showCounts:   d.ShowCounts.Get(),
		compact:      d.Compact.Get(),
		reduceMotion: d.ReduceMotion.Get(),
		disabled:     d.Disabled.Get(),
	}
	if d.code.matches(key) {
		return d.code.text
	}
	return d.code.build(key, func() string {
		var b strings.Builder
		b.WriteString("// Retain one status.BarInspection per window or group to share legend spotlighting.\n")
		b.WriteString("counts := status.CountBarSegments(segments, nil)\n")
		b.WriteString("uptimePct := float64(counts[status.BarOperational]) / float64(max(1, len(segments))) * 100\n")
		uptimeFmt := galleryText(d.locale, "statusBarDemoUptimeBadge", map[string]any{"pct": "%.1f%%"})
		fmt.Fprintf(&b, "ui.Text(fmt.Sprintf(%q, uptimePct)).Style(style.FontFeatures(\"tnum\"))\n", uptimeFmt)
		if key.reduceMotion {
			b.WriteString("theme.WithReducedMotion(ui.NewSignal(true), func() {\n")
		}
		b.WriteString("status.Bar(segments, status.BarOptions{\n")
		b.WriteString("    Label:      prop.Str(\"API Gateway\"),\n")
		b.WriteString("    StartLabel: prop.Str(\"90d ago\"),\n")
		b.WriteString("    EndLabel:   prop.Str(\"Today\"),\n")
		if key.blockStyle {
			b.WriteString("    Style:      status.BarStyleBlock,\n")
		}
		if key.compact {
			b.WriteString("    Compact:    true,\n")
		}
		if key.showLegend {
			b.WriteString("    ShowLegend: true,\n")
		}
		if key.showCounts {
			b.WriteString("    ShowCounts: true,\n")
		}
		b.WriteString("    Inspection: &inspection,\n")
		b.WriteString("})")
		if key.disabled {
			b.WriteString(".Disabled(true)")
		}
		if key.reduceMotion {
			b.WriteString("\n})")
		}
		return b.String()
	})
}

func renderStatusBarPreviewCard(d *statusBarDemo) {
	c := ui.Current()
	locale := c.Locale()
	d.init(locale)
	ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(theme.SpaceMicro)).Children(func() {
		status.Bar(func() []status.BarSegment { return *d.segments.Get() }, status.BarOptions{
			Label:      prop.Str(statusBarCopy(locale, "ServiceTitle")),
			StartLabel: prop.Str(statusBarCopy(locale, "StartLabel")),
			EndLabel:   prop.Str(statusBarCopy(locale, "EndLabel")),
			Compact:    true,
		})
	})
}

func demoBarStyle(block bool) status.BarStyle {
	if block {
		return status.BarStyleBlock
	}
	return status.BarStyleStrip
}

func renderStatusBarShowcase(d *statusBarDemo) {
	c := ui.Current()
	locale := c.Locale()
	d.init(locale)
	tok := theme.TokensOf()

	panel := ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Padding(theme.SpaceGroup), style.Gap(theme.SpaceControl))
	panel.Style(style.Dynamic(func() style.Attr { return tok.Get().PanelStyle() })).Children(func() {
		ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Wrap(true), style.Gap(theme.SpaceTight), style.Align(style.Center), style.Justify(style.SpaceBetween)).Children(func() {
			ui.Column().Style(style.Grow(1), style.MinWidth(140), style.Gap(theme.SpaceHairline)).Children(func() {
				ui.Text(statusBarCopy(locale, "ServiceTitle")).Style(paintutil.BodySize(tok), style.FontWeight(600), paintutil.PrimaryText(tok))
				ui.Text(statusBarCopy(locale, "ServiceSubtitle")).Style(paintutil.Caption(tok))
			})
			counts := readers.MemoFunc(func() map[status.BarStatusID]int {
				return status.CountBarSegments(*d.segments.Get(), nil)
			}, nil)
			badgeTone := readers.Memo(func() theme.Tone {
				palette := tok.Get().Status
				if counts.Get()[status.BarOutage] > 0 {
					return palette.Danger
				}
				if counts.Get()[status.BarDegraded] > 0 {
					return palette.Warning
				}
				return palette.Success
			})
			ui.Row().Style(
				style.NoShrink(true), style.Padding(theme.SpaceMicro, theme.SpaceTight), style.Gap(theme.SpaceInline), style.Align(style.Center),
				style.Dynamic(func() style.Attr {
					tone := badgeTone.Get()
					return style.Of(style.Radius(tok.Get().Radius.Control), style.Background(tone.Surface), style.BorderWidth(theme.BorderWidthBase), style.BorderColor(tone.Border))
				}),
			).Children(func() {
				ui.Box().Style(style.Width(6), style.Height(6), style.Radius(theme.RadiusPill), style.Background(func() style.Color { return badgeTone.Get().Mark }), style.NoShrink(true)).AccessHidden(true)
				ui.Text(func() string {
					uptimePct := float64(counts.Get()[status.BarOperational]) / float64(max(1, len(*d.segments.Get()))) * 100
					return galleryText(locale, "statusBarDemoUptimeBadge", map[string]any{"pct": fmt.Sprintf("%.1f%%", uptimePct)})
				}).Style(paintutil.CaptionSize(tok), style.FontWeight(600), style.FontFeatures("tnum"), style.TextColor(func() style.Color { return badgeTone.Get().Text }), style.NoWrap(true))
			})
		})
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
				status.Bar(func() []status.BarSegment { return *d.segments.Get() }, status.BarOptions{
					Label:      prop.Str(statusBarCopy(locale, "ServiceTitle")),
					StartLabel: prop.Str(statusBarCopy(locale, "StartLabel")),
					EndLabel:   prop.Str(statusBarCopy(locale, "EndLabel")),
					Style:      demoBarStyle(k&(1<<3) != 0),
					Compact:    k&(1<<2) != 0,
					ShowLegend: k&(1<<1) != 0,
					ShowCounts: k&1 != 0,
					Inspection: &d.inspection,
				}).Disabled(d.Disabled.Get)
			})
		}, style.Width(style.Fill), style.MinWidth(0))
	})
}

func (d *statusBarDemo) customFixture(locale string, canaryColor style.Color) ([]status.BarSegment, []status.BarStatus) {
	key := statusBarCustomCacheKey{locale: locale, canaryColor: canaryColor}
	if d.customReady && d.customKey == key {
		return d.customSegs, d.customStatuses
	}
	customStatuses := []status.BarStatus{
		{ID: "stable", Label: statusBarCopy(locale, "CustomStable"), Tone: status.BarToneSuccess, Severity: 0},
		{ID: "canary", Label: statusBarCopy(locale, "CustomCanary"), Color: canaryColor, Severity: 15},
		{ID: "rollback", Label: statusBarCopy(locale, "CustomRollback"), Tone: status.BarToneDanger, Severity: 35},
	}
	customSegs := d.customSegs
	if !d.customReady || d.customKey.locale != locale {
		customSegs = make([]status.BarSegment, 48)
		for i := range customSegs {
			st := status.BarStatusID("stable")
			desc := ""
			switch i {
			case 22, 23, 24:
				st = "canary"
				desc = statusBarCopy(locale, "CustomCanaryDesc")
			case 25:
				st = "rollback"
				desc = statusBarCopy(locale, "CustomRollbackDesc")
			}
			customSegs[i] = status.BarSegment{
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
	locale := c.Locale()
	tok := theme.TokensOf()
	d.init(locale)
	customSegs, _ := d.customFixture(locale, tok.Peek().Accent.Purple.Mark)
	customStatuses := func() []status.BarStatus {
		_, labels := d.customFixture(locale, tok.Get().Accent.Purple.Mark)
		return labels
	}
	galleryWithReduced(d.ReduceMotion, func() {
		ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(theme.SpaceControl)).Children(func() {
			stylePanel := ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Padding(theme.SpaceGroup), style.Gap(theme.SpaceControl))
			stylePanel.Style(style.Dynamic(func() style.Attr { return tok.Get().PanelStyle() })).Children(func() {
				ui.Text(statusBarCopy(locale, "StyleCompareHeading")).Style(paintutil.BodySize(tok), style.FontWeight(600), paintutil.PrimaryText(tok))
				ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(theme.SpaceTight)).Children(func() {
					ui.Text(statusBarCopy(locale, "StyleStripLabel")).Style(paintutil.Caption(tok))
					status.Bar(func() []status.BarSegment { return *d.segments.Get() }, status.BarOptions{
						Label:      prop.Str(statusBarCopy(locale, "StyleStripLabel")),
						StartLabel: prop.Str(statusBarCopy(locale, "StartLabel")),
						EndLabel:   prop.Str(statusBarCopy(locale, "EndLabel")),
						Style:      status.BarStyleStrip,
					})
				})
				ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(theme.SpaceTight)).Children(func() {
					ui.Text(statusBarCopy(locale, "StyleBlockLabel")).Style(paintutil.Caption(tok))
					status.Bar(func() []status.BarSegment { return *d.segments.Get() }, status.BarOptions{
						Label:      prop.Str(statusBarCopy(locale, "StyleBlockLabel")),
						StartLabel: prop.Str(statusBarCopy(locale, "StartLabel")),
						EndLabel:   prop.Str(statusBarCopy(locale, "EndLabel")),
						Style:      status.BarStyleBlock,
					})
				})
			})

			panel := ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Padding(theme.SpaceGroup), style.Gap(theme.SpaceControl))
			panel.Style(style.Dynamic(func() style.Attr { return tok.Get().PanelStyle() })).Children(func() {
				ui.Text(statusBarCopy(locale, "CustomHeading")).Style(paintutil.BodySize(tok), style.FontWeight(600), paintutil.PrimaryText(tok))
				status.Bar(customSegs, status.BarOptions{
					Label:      prop.Str(statusBarCopy(locale, "CustomHeading")),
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
	locale := ui.Current().Locale()
	ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(theme.SpaceTight)).Children(func() {
		ui.Row().Style(style.Wrap(true), style.Gap(theme.SpaceTight), style.Align(style.Center)).Children(func() {
			button.Button(statusBarCopy(locale, "BtnIncident"), button.Options{
				Style: button.Style{Variant: button.Neutral, Size: button.Small},
			}).OnClick(func() {
				d.incidentStep = 1
				d.segments.Set(new(buildStatusBarFixture(locale, d.incidentStep)))
			})
			button.Button(statusBarCopy(locale, "BtnRecover"), button.Options{
				Style: button.Style{Variant: button.Neutral, Size: button.Small},
			}).OnClick(func() {
				d.incidentStep = 2
				d.segments.Set(new(buildStatusBarFixture(locale, d.incidentStep)))
			})
			button.Button(statusBarCopy(locale, "BtnReset"), button.Options{
				Style: button.Style{Variant: button.Quiet, Size: button.Small},
			}).OnClick(func() {
				d.incidentStep = 0
				d.inspection.Clear()
				d.segments.Set(new(buildStatusBarFixture(locale, d.incidentStep)))
			})
		})
		ui.Row().Style(style.Wrap(true), style.Gap(theme.SpaceControl)).Children(func() {
			checkbox.Checkbox(d.BlockStyle, checkbox.Options{Label: prop.Str(statusBarCopy(locale, "OptBlockStyle"))})
			checkbox.Checkbox(d.ShowLegend, checkbox.Options{Label: prop.Str(statusBarCopy(locale, "OptLegend"))})
			checkbox.Checkbox(d.ShowCounts, checkbox.Options{Label: prop.Str(statusBarCopy(locale, "OptCounts"))})
			checkbox.Checkbox(d.Compact, checkbox.Options{Label: prop.Str(statusBarCopy(locale, "OptCompact"))})
			checkbox.Checkbox(d.ReduceMotion, checkbox.Options{Label: prop.Str(statusBarCopy(locale, "OptReduceMotion"))})
			checkbox.Checkbox(d.Disabled, checkbox.Options{Label: prop.Str(statusBarCopy(locale, "OptDisabled"))})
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
		Stages:    stages,
		BuildCode: func() string { return statusBarUsageCode(d) },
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
		render: func(s *State, d demoSize) {
			s.renderDocumentDetail(s.statusBarSections(), d.ContentWidth)
		},
	}
}
