package gallery

import (
	"fmt"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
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
	canaryColor ui.Color
}

type statusBarDemo struct {
	initialized    bool
	locale         string
	segments       []status.BarSegment
	inspection     status.BarInspection
	BlockStyle     bool
	ShowLegend     bool
	ShowCounts     bool
	Compact        bool
	ReduceMotion   bool
	Disabled       bool
	incidentStep   int
	code           exampleCodeCache[statusBarCodeKey]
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
		d.ShowLegend = true
		d.ShowCounts = true
	}
	d.initialized = true
	d.locale = locale
	d.segments = buildStatusBarFixture(locale, d.incidentStep)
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
		blockStyle:   d.BlockStyle,
		showLegend:   d.ShowLegend,
		showCounts:   d.ShowCounts,
		compact:      d.Compact,
		reduceMotion: d.ReduceMotion,
		disabled:     d.Disabled,
	}
	return d.code.get(key, func() string {
		var b strings.Builder
		b.WriteString("// Retain one status.BarInspection per window or group to share legend spotlighting.\n")
		b.WriteString("status.Bar(c.Key(\"api-history\"), status.BarOptions{\n")
		b.WriteString("    Label:      \"API Gateway\",\n")
		b.WriteString("    Segments:   segments,\n")
		b.WriteString("    StartLabel: \"90d ago\",\n")
		b.WriteString("    EndLabel:   \"Today\",\n")
		if d.BlockStyle {
			b.WriteString("    Style:      status.BarStyleBlock,\n")
		}
		if d.Compact {
			b.WriteString("    Compact:    true,\n")
		}
		if d.ShowLegend {
			b.WriteString("    ShowLegend: true,\n")
		}
		if d.ShowCounts {
			b.WriteString("    ShowCounts: true,\n")
		}
		if d.Disabled {
			b.WriteString("    Disabled:   true,\n")
		}
		if d.ReduceMotion {
			b.WriteString("    ReduceMotion: true,\n")
		}
		b.WriteString("    Inspection: &inspection,\n")
		b.WriteString("    Appearance: appearance,\n")
		b.WriteString("})")
		return b.String()
	})
}

func renderStatusBarPreviewCard(c *ui.Context, d *statusBarDemo) {
	locale := c.Locale()
	d.init(locale)
	ui.Column(c).FillWidth().MinWidth(0).Gap(theme.SpaceMicro).Children(func() {
		status.Bar(c.Key("preview"), status.BarOptions{
			Label:      statusBarCopy(locale, "ServiceTitle"),
			Segments:   d.segments,
			StartLabel: statusBarCopy(locale, "StartLabel"),
			EndLabel:   statusBarCopy(locale, "EndLabel"),
			Compact:    true,
		})
	})
}

func renderStatusBarShowcase(c *ui.Context, d *statusBarDemo, app *theme.Appearance) {
	locale := c.Locale()
	d.init(locale)
	tok := theme.TokensFor(c.Theme())

	panel := ui.Column(c).FillWidth().MinWidth(0).Padding(theme.SpaceGroup).Gap(theme.SpaceControl)
	tok.ApplyPanel(panel).Children(func() {
		ui.Row(c).FillWidth().MinWidth(0).Wrap().Gap(theme.SpaceTight).AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
			ui.Column(c).Grow(1).MinWidth(140).Gap(theme.SpaceHairline).Children(func() {
				ui.Text(c, statusBarCopy(locale, "ServiceTitle")).FontSize(theme.FontBody).FontWeight(600).TextColor(tok.Text.Primary)
				ui.Text(c, statusBarCopy(locale, "ServiceSubtitle")).FontSize(theme.FontCaption).TextColor(tok.Text.Tertiary)
			})
			counts := status.CountBarSegments(d.segments, nil)
			uptimePct := float64(counts[status.BarOperational]) / float64(max(1, len(d.segments))) * 100
			badgeTone := tok.Status.Success
			if counts[status.BarOutage] > 0 {
				badgeTone = tok.Status.Danger
			} else if counts[status.BarDegraded] > 0 {
				badgeTone = tok.Status.Warning
			}
			ui.Row(c).Shrink(0).Padding(theme.SpaceMicro, theme.SpaceTight).Radius(theme.RadiusControl).
				Gap(theme.SpaceInline).AlignItems(ui.Center).
				Background(badgeTone.Surface).Border(theme.BorderWidthBase, badgeTone.Border).Children(func() {
				ui.Box(c).Size(6, 6).Radius(theme.RadiusPill).Background(badgeTone.Mark).Shrink(0).AccessHidden(true)
				ui.Text(c, fmt.Sprintf("%.1f%%", uptimePct)).FontSize(theme.FontCaption).FontWeight(600).FontFeatures("tnum").TextColor(badgeTone.Text).NoWrap()
			})
		})

		barStyle := status.BarStyleStrip
		if d.BlockStyle {
			barStyle = status.BarStyleBlock
		}
		status.Bar(c.Key("main-bar"), status.BarOptions{
			Label:        statusBarCopy(locale, "ServiceTitle"),
			Segments:     d.segments,
			StartLabel:   statusBarCopy(locale, "StartLabel"),
			EndLabel:     statusBarCopy(locale, "EndLabel"),
			Style:        barStyle,
			Compact:      d.Compact,
			ShowLegend:   d.ShowLegend,
			ShowCounts:   d.ShowCounts,
			Inspection:   &d.inspection,
			Appearance:   app,
			Disabled:     d.Disabled,
			ReduceMotion: d.ReduceMotion,
		})
	})
}

func (d *statusBarDemo) customFixture(locale string, canaryColor ui.Color) ([]status.BarSegment, []status.BarStatus) {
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

func renderStatusBarCustomAndModes(c *ui.Context, d *statusBarDemo, app *theme.Appearance) {
	locale := c.Locale()
	tok := theme.TokensFor(c.Theme())
	customSegs, customStatuses := d.customFixture(locale, tok.Accent.Purple.Mark)

	ui.Column(c).FillWidth().MinWidth(0).Gap(theme.SpaceControl).Children(func() {
		stylePanel := ui.Column(c).FillWidth().MinWidth(0).Padding(theme.SpaceGroup).Gap(theme.SpaceControl)
		tok.ApplyPanel(stylePanel).Children(func() {
			ui.Text(c, statusBarCopy(locale, "StyleCompareHeading")).FontSize(theme.FontBody).FontWeight(600).TextColor(tok.Text.Primary)
			ui.Column(c).FillWidth().MinWidth(0).Gap(theme.SpaceTight).Children(func() {
				ui.Text(c, statusBarCopy(locale, "StyleStripLabel")).FontSize(theme.FontCaption).TextColor(tok.Text.Tertiary)
				status.Bar(c.Key("style-strip"), status.BarOptions{
					Label:        statusBarCopy(locale, "StyleStripLabel"),
					Segments:     d.segments,
					StartLabel:   statusBarCopy(locale, "StartLabel"),
					EndLabel:     statusBarCopy(locale, "EndLabel"),
					Style:        status.BarStyleStrip,
					Appearance:   app,
					ReduceMotion: d.ReduceMotion,
				})
			})
			ui.Column(c).FillWidth().MinWidth(0).Gap(theme.SpaceTight).Children(func() {
				ui.Text(c, statusBarCopy(locale, "StyleBlockLabel")).FontSize(theme.FontCaption).TextColor(tok.Text.Tertiary)
				status.Bar(c.Key("style-block"), status.BarOptions{
					Label:        statusBarCopy(locale, "StyleBlockLabel"),
					Segments:     d.segments,
					StartLabel:   statusBarCopy(locale, "StartLabel"),
					EndLabel:     statusBarCopy(locale, "EndLabel"),
					Style:        status.BarStyleBlock,
					Appearance:   app,
					ReduceMotion: d.ReduceMotion,
				})
			})
		})

		panel := ui.Column(c).FillWidth().MinWidth(0).Padding(theme.SpaceGroup).Gap(theme.SpaceControl)
		tok.ApplyPanel(panel).Children(func() {
			ui.Text(c, statusBarCopy(locale, "CustomHeading")).FontSize(theme.FontBody).FontWeight(600).TextColor(tok.Text.Primary)
			status.Bar(c.Key("custom-vocab"), status.BarOptions{
				Label:        statusBarCopy(locale, "CustomHeading"),
				Segments:     customSegs,
				Statuses:     customStatuses,
				StartLabel:   "v2.1",
				EndLabel:     "v2.48",
				ShowLegend:   true,
				ShowCounts:   true,
				Appearance:   app,
				ReduceMotion: d.ReduceMotion,
			})
		})
	})
}

func (s *State) statusBarSections() []documentSection {
	d := &s.StatusBars.Form
	if s.Browser.ModuleStageOnly {
		d = &s.StatusBars.Module
	}
	return []documentSection{
		{
			ID:    "usage",
			Title: statusBarCopy(s.locale, "SectionExample"),
			Body: func(c *ui.Context, _ float32) {
				locale := c.Locale()
				d.init(locale)
				s.documentExample(c, documentExampleOptions{
					ID:      statusBarID,
					Label:   statusBarCopy(locale, "SectionExample"),
					Code:    statusBarUsageCode(d),
					Preview: func() { renderStatusBarShowcase(c, d, s.Appearance) },
					Settings: func() {
						ui.Column(c).FillWidth().MinWidth(0).Gap(theme.SpaceTight).Children(func() {
							ui.Row(c).Wrap().Gap(theme.SpaceTight).AlignItems(ui.Center).Children(func() {
								button.Button(c.Key("sim-incident"), statusBarCopy(locale, "BtnIncident"), button.Options{
									Style: button.Style{Variant: button.Neutral, Size: button.Small},
								}).OnClick(func() {
									d.incidentStep = 1
									d.segments = buildStatusBarFixture(locale, d.incidentStep)
								})
								button.Button(c.Key("sim-recover"), statusBarCopy(locale, "BtnRecover"), button.Options{
									Style: button.Style{Variant: button.Neutral, Size: button.Small},
								}).OnClick(func() {
									d.incidentStep = 2
									d.segments = buildStatusBarFixture(locale, d.incidentStep)
								})
								button.Button(c.Key("sim-reset"), statusBarCopy(locale, "BtnReset"), button.Options{
									Style: button.Style{Variant: button.Quiet, Size: button.Small},
								}).OnClick(func() {
									d.incidentStep = 0
									d.inspection.Clear()
									d.segments = buildStatusBarFixture(locale, d.incidentStep)
								})
							})
							ui.Row(c).Wrap().Gap(theme.SpaceControl).Children(func() {
								checkbox.Checkbox(c, &d.BlockStyle, checkbox.Options{Label: statusBarCopy(locale, "OptBlockStyle")})
								checkbox.Checkbox(c, &d.ShowLegend, checkbox.Options{Label: statusBarCopy(locale, "OptLegend")})
								checkbox.Checkbox(c, &d.ShowCounts, checkbox.Options{Label: statusBarCopy(locale, "OptCounts")})
								checkbox.Checkbox(c, &d.Compact, checkbox.Options{Label: statusBarCopy(locale, "OptCompact")})
								checkbox.Checkbox(c, &d.ReduceMotion, checkbox.Options{Label: statusBarCopy(locale, "OptReduceMotion")})
								checkbox.Checkbox(c, &d.Disabled, checkbox.Options{Label: statusBarCopy(locale, "OptDisabled")})
							})
						})
					},
				})
			},
		},
		{
			ID:    "custom",
			Title: statusBarCopy(s.locale, "SectionCustom"),
			Body: func(c *ui.Context, _ float32) {
				d.init(c.Locale())
				renderStatusBarCustomAndModes(c, d, s.Appearance)
			},
		},
		{
			ID:    "contract",
			Title: statusBarCopy(s.locale, "SectionContract"),
			Body: func(c *ui.Context, _ float32) {
				ui.Text(c, statusBarCopy(c.Locale(), "ContractBody")).FontSize(theme.FontBody).LineHeight(1.7)
			},
		},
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
		sourceFile:       "status_bar.go",
		Measure:          MeasureReading,
		LivePreview:      true,
		frame:            scrollFrame,
		sections:         func(s *State) []documentSection { return s.statusBarSections() },
		render: func(s *State, c *ui.Context, d demoSize) {
			for _, section := range s.statusBarSections() {
				c.Key(section.ID)
				ui.Column(c).FillWidth().Gap(theme.SpaceControl).Children(func() {
					ui.Text(c, section.Title).FontSize(theme.FontSection).FontWeight(600)
					section.Body(c, d.ContentWidth)
				})
			}
		},
	}
}
