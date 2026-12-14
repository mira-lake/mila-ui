package gallery

import (
	"fmt"
	"strings"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/machineview"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	machineViewPage = 807
	machineViewID   = "machine-view"
)

type machineViewCodeKey struct {
	locale       string
	blockStyle   bool
	flat         bool
	hideHeader   bool
	hideLegend   bool
	reduceMotion bool
}

type machineViewDemo struct {
	initialized   bool
	locale        string
	fleet         *ui.Signal[*machineViewFleet]
	state         machineview.State
	embeddedState machineview.State
	BlockStyle    *ui.Signal[bool]
	Flat          *ui.Signal[bool]
	HideHeader    *ui.Signal[bool]
	HideLegend    *ui.Signal[bool]
	ReduceMotion  *ui.Signal[bool]
	code          exampleCodeCache
}

type machineViewFleet struct {
	incident bool
	machines []machineview.Machine
}

func (d *machineViewDemo) machines() []machineview.Machine {
	return d.fleet.Get().machines
}

type machineViewFamily struct {
	Form, Module, Preview machineViewDemo
}

func machineViewCopy(locale, key string) string {
	return galleryText(locale, "machineViewDemo"+key)
}

func (d *machineViewDemo) init(locale string) {
	if d.initialized && d.locale == locale {
		return
	}
	firstInit := !d.initialized
	d.initialized = true
	d.locale = locale
	incident := !firstInit && d.fleet.Peek().incident
	d.fleet = ui.NewSignal(&machineViewFleet{incident, buildMachineViewFixture(locale, incident)})
	if firstInit {
		d.BlockStyle = ui.NewSignal(false)
		d.Flat = ui.NewSignal(false)
		d.HideHeader = ui.NewSignal(false)
		d.HideLegend = ui.NewSignal(false)
		d.ReduceMotion = ui.NewSignal(false)

		// Start with Node Alpha expanded, and Node Beta / Edge Gamma collapsed so
		// operators can immediately compare expanded service rows against collapsed
		// worst-case rollup bars (including an all-green healthy node).
		d.state.SetExpanded("node-alpha", true)
		d.state.SetExpanded("node-beta", false)
		d.state.SetExpanded("edge-gamma", false)
		d.embeddedState.CollapseAll(d.fleet.Peek().machines)
	}
}

func makeUniformSlots(n int, baseStatus status.BarStatusID) []status.BarSegment {
	startDay := time.Date(2026, time.September, 1, 0, 0, 0, 0, time.UTC)
	segs := make([]status.BarSegment, n)
	for i := 0; i < n; i++ {
		segs[i] = status.BarSegment{
			ID:     fmt.Sprintf("d-%02d", i),
			Label:  startDay.AddDate(0, 0, i).Format("01-02"),
			Status: baseStatus,
		}
	}
	return segs
}

func buildMachineViewFixture(locale string, edgeIncident bool) []machineview.Machine {
	const slots = 90

	alphaCoord := makeUniformSlots(slots, status.BarOperational)
	alphaSup := makeUniformSlots(slots, status.BarOperational)
	alphaSup[42].Status = status.BarDegraded
	alphaSup[42].Description = machineViewCopy(locale, "DescLatency")
	alphaSup[43].Status = status.BarDegraded
	alphaSup[43].Description = machineViewCopy(locale, "DescLatency")
	alphaSup[71].Status = status.BarDegraded
	alphaSup[71].Description = machineViewCopy(locale, "DescLatency")

	alphaPTY := makeUniformSlots(slots, status.BarOperational)
	alphaPTY[58].Status = status.BarOutage
	alphaPTY[58].Description = machineViewCopy(locale, "DescPTYOutage")
	alphaPTY[59].Status = status.BarOutage
	alphaPTY[59].Description = machineViewCopy(locale, "DescPTYOutage")
	alphaPTY[60].Status = status.BarDegraded
	alphaPTY[60].Description = machineViewCopy(locale, "DescPTYRecover")

	betaSup := makeUniformSlots(slots, status.BarOperational)
	betaPTY := makeUniformSlots(slots, status.BarOperational)
	betaPTY[24].Status = status.BarMaintenance
	betaPTY[24].Description = machineViewCopy(locale, "DescMaint")
	betaPTY[25].Status = status.BarMaintenance
	betaPTY[25].Description = machineViewCopy(locale, "DescMaint")
	betaPTY[68].Status = status.BarUnknown
	betaPTY[68].Description = machineViewCopy(locale, "DescUnknown")

	gammaProxy := makeUniformSlots(slots, status.BarOperational)
	gammaWorker := makeUniformSlots(slots, status.BarOperational)
	gammaDetail := "100%"
	gammaWorkerUptime := "100%"
	if edgeIncident {
		gammaWorker[87].Status = status.BarOutage
		gammaWorker[87].Description = machineViewCopy(locale, "DescEdgeOutage")
		gammaWorker[88].Status = status.BarOutage
		gammaWorker[88].Description = machineViewCopy(locale, "DescEdgeOutage")
		gammaWorker[89].Status = status.BarDegraded
		gammaWorker[89].Description = machineViewCopy(locale, "DescEdgeDegraded")
		gammaWorkerUptime = "96.7%"
		gammaDetail = "98.3%"
	}

	return []machineview.Machine{
		{
			ID:     "node-alpha",
			Name:   machineViewCopy(locale, "NodeAlpha"),
			Role:   machineViewCopy(locale, "RolePrimary"),
			Detail: "99.1%",
			Services: []machineview.Service{
				{ID: "alpha-coord", Name: machineViewCopy(locale, "SvcCoordinator"), Role: machineViewCopy(locale, "RoleOrchestrator"), Uptime: "100%", Segments: alphaCoord},
				{ID: "alpha-sup", Name: machineViewCopy(locale, "SvcSupervisor"), Role: machineViewCopy(locale, "RoleDaemon"), Uptime: "98.9%", Segments: alphaSup},
				{ID: "alpha-pty", Name: machineViewCopy(locale, "SvcTerminalPool"), Role: machineViewCopy(locale, "RoleContainer"), Uptime: "97.8%", Current: status.BarDegraded, Segments: alphaPTY},
			},
		},
		{
			ID:     "node-beta",
			Name:   machineViewCopy(locale, "NodeBeta"),
			Role:   machineViewCopy(locale, "RoleWorker"),
			Detail: "99.4%",
			Services: []machineview.Service{
				{ID: "beta-sup", Name: machineViewCopy(locale, "SvcSupervisor"), Role: machineViewCopy(locale, "RoleDaemon"), Uptime: "100%", Segments: betaSup},
				{ID: "beta-pty", Name: machineViewCopy(locale, "SvcTerminalPool"), Role: machineViewCopy(locale, "RoleContainer"), Uptime: "98.9%", Segments: betaPTY},
			},
		},
		{
			ID:     "edge-gamma",
			Name:   machineViewCopy(locale, "NodeGamma"),
			Role:   machineViewCopy(locale, "RoleEdge"),
			Detail: gammaDetail,
			Services: []machineview.Service{
				{ID: "gamma-proxy", Name: machineViewCopy(locale, "SvcProxy"), Role: machineViewCopy(locale, "RoleIngress"), Uptime: "100%", Segments: gammaProxy},
				{ID: "gamma-worker", Name: machineViewCopy(locale, "SvcWorkerPool"), Role: machineViewCopy(locale, "RoleCompute"), Uptime: gammaWorkerUptime, Segments: gammaWorker},
			},
		},
	}
}

func machineViewUsageCode(d *machineViewDemo) string {
	key := machineViewCodeKey{
		locale:       d.locale,
		blockStyle:   d.BlockStyle.Get(),
		flat:         d.Flat.Get(),
		hideHeader:   d.HideHeader.Get(),
		hideLegend:   d.HideLegend.Get(),
		reduceMotion: d.ReduceMotion.Get(),
	}
	if d.code.matches(key) {
		return d.code.text
	}
	return d.code.build(key, func() string {
		var b strings.Builder
		b.WriteString("// Retain one machineview.State per view to preserve collapse state and shared legend pinning.\n")
		var call strings.Builder
		call.WriteString("machineview.View(&fleetState, machines, machineview.Options{\n")
		call.WriteString("    Title:      prop.Str(\"Compute Fleet\"),\n")
		call.WriteString("    Subtitle:   prop.Str(\"Last 90 days\"),\n")
		call.WriteString("    StartLabel: prop.Str(\"90d ago\"),\n")
		call.WriteString("    EndLabel:   prop.Str(\"Today\"),\n")
		if key.blockStyle {
			call.WriteString("    BarStyle:   status.BarStyleBlock,\n")
		}
		if key.flat {
			call.WriteString("    Flat:       true,\n")
		}
		if key.hideHeader {
			call.WriteString("    HideHeader: true,\n")
		}
		if key.hideLegend {
			call.WriteString("    HideLegend: true,\n")
		}
		call.WriteString("})")
		if key.reduceMotion {
			b.WriteString("theme.WithReducedMotion(ui.NewSignal(true), func() {\n    " + strings.ReplaceAll(call.String(), "\n", "\n    ") + "\n})")
		} else {
			b.WriteString(call.String())
		}
		return b.String()
	})
}

func renderMachineViewPreviewCard(d *machineViewDemo) {
	c := ui.Current()
	locale := c.Locale()
	d.init(locale)
	previewMachines := d.fleet.Peek().machines[:2]

	machineview.View(&d.embeddedState, previewMachines, machineview.Options{
		DefaultCollapsed: true,
		HideHeader:       true,
		HideLegend:       true,
		Flat:             true,
	})
}

func renderMachineViewShowcase(d *machineViewDemo) {
	c := ui.Current()
	locale := c.Locale()
	d.init(locale)

	type viewCfg struct {
		blockStyle bool
		flat       bool
		hideHeader bool
		hideLegend bool
	}
	readCfg := func() viewCfg {
		return viewCfg{
			blockStyle: d.BlockStyle.Get(),
			flat:       d.Flat.Get(),
			hideHeader: d.HideHeader.Get(),
			hideLegend: d.HideLegend.Get(),
		}
	}
	galleryWithReduced(d.ReduceMotion, func() {
		ui.DynamicOn(readCfg, func(cfg viewCfg) {
			machineview.View(&d.state, d.machines, machineview.Options{
				Title:      prop.Str(machineViewCopy(locale, "FleetTitle")),
				Subtitle:   prop.Str(machineViewCopy(locale, "FleetSubtitle")),
				StartLabel: prop.Str(machineViewCopy(locale, "StartLabel")),
				EndLabel:   prop.Str(machineViewCopy(locale, "EndLabel")),
				BarStyle:   demoBarStyle(cfg.blockStyle),
				Flat:       cfg.flat,
				HideHeader: cfg.hideHeader,
				HideLegend: cfg.hideLegend,

				HeaderActions: func() {
					button.Button(machineViewCopy(locale, "BtnCollapseHealthy"), button.Options{
						Style: button.Style{Variant: button.Quiet, Size: button.Small},
					}).OnClick(func() {
						d.state.CollapseHealthy(d.machines(), nil)
					})
					button.Button(machineViewCopy(locale, "BtnExpandAll"), button.Options{
						Style: button.Style{Variant: button.Quiet, Size: button.Small},
					}).OnClick(func() {
						d.state.ExpandAll(d.machines())
					})
				},
			})
		})
	}, style.Width(style.Fill), style.MinWidth(0))
}

func renderMachineViewEmbeddedTab(d *machineViewDemo) {
	c := ui.Current()
	locale := c.Locale()
	d.init(locale)
	tok := theme.TokensOf()
	frame := ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Padding(theme.SpaceGroup), style.Gap(theme.SpaceTight))
	frame.Style(style.Dynamic(func() style.Attr { return tok.Get().PanelStyle() })).Children(func() {
		ui.Text(machineViewCopy(locale, "EmbeddedDesc")).Style(paintutil.Caption(tok))

		galleryWithReduced(d.ReduceMotion, func() {
			ui.DynamicOn(d.BlockStyle.Get, func(blockStyle bool) {
				machineview.View(&d.embeddedState, d.machines, machineview.Options{
					StartLabel:       prop.Str(machineViewCopy(locale, "StartLabel")),
					EndLabel:         prop.Str(machineViewCopy(locale, "EndLabel")),
					BarStyle:         demoBarStyle(blockStyle),
					DefaultCollapsed: true,
					Flat:             true,
					HideHeader:       true,
				})
			})
		}, style.Width(style.Fill), style.MinWidth(0))
	})
}

func (d *machineViewDemo) settings() {
	locale := ui.Current().Locale()
	ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(theme.SpaceTight)).Children(func() {
		ui.Row().Style(style.Wrap(true), style.Gap(theme.SpaceTight), style.Align(style.Center)).Children(func() {
			button.Button(machineViewCopy(locale, "BtnCollapseAll"), button.Options{
				Style: button.Style{Variant: button.Neutral, Size: button.Small},
			}).OnClick(func() {
				d.state.CollapseAll(d.machines())
			})
			button.Button(machineViewCopy(locale, "BtnCollapseHealthy"), button.Options{
				Style: button.Style{Variant: button.Neutral, Size: button.Small},
			}).OnClick(func() {
				d.state.CollapseHealthy(d.machines(), nil)
			})
			button.Button(machineViewCopy(locale, "BtnExpandAll"), button.Options{
				Style: button.Style{Variant: button.Neutral, Size: button.Small},
			}).OnClick(func() {
				d.state.ExpandAll(d.machines())
			})
			button.Button(func() string {
				if d.fleet.Get().incident {
					return machineViewCopy(locale, "BtnEdgeRecover")
				}
				return machineViewCopy(locale, "BtnEdgeIncident")
			}, button.Options{Style: button.Style{Variant: button.Quiet, Size: button.Small}}).OnClick(func() {
				incident := !d.fleet.Peek().incident
				d.fleet.Set(&machineViewFleet{incident, buildMachineViewFixture(locale, incident)})
			})
		})
		ui.Row().Style(style.Wrap(true), style.Gap(theme.SpaceControl)).Children(func() {
			checkbox.Checkbox(d.BlockStyle, checkbox.Options{Label: prop.Str(machineViewCopy(locale, "OptBlockStyle"))})
			checkbox.Checkbox(d.Flat, checkbox.Options{Label: prop.Str(machineViewCopy(locale, "OptFlat"))})
			checkbox.Checkbox(d.HideHeader, checkbox.Options{Label: prop.Str(machineViewCopy(locale, "OptHideHeader"))})
			checkbox.Checkbox(d.HideLegend, checkbox.Options{Label: prop.Str(machineViewCopy(locale, "OptHideLegend"))})
			checkbox.Checkbox(d.ReduceMotion, checkbox.Options{Label: prop.Str(machineViewCopy(locale, "OptReduceMotion"))})
		})
	})
}

func (s *State) machineViewSections() documentDetail {
	d := &s.MachineViews.Form
	if s.Browser.ModuleStageOnly {
		d = &s.MachineViews.Module
	}
	d.init(s.locale)
	stages := []documentStage{{
		ID:    "usage",
		Title: machineViewCopy(s.locale, "SectionExample"),
		Preview: func(_ float32) {
			renderMachineViewShowcase(d)
		},
		Settings: d.settings,
	}}
	if !s.Browser.ModuleStageOnly {
		stages = append(stages, documentStage{
			ID:          "embedded",
			Title:       machineViewCopy(s.locale, "SectionEmbedded"),
			DirectStage: true,
			Preview: func(_ float32) {
				renderMachineViewEmbeddedTab(d)
			},
		})
	}
	return documentDetail{
		Stages:    stages,
		BuildCode: func() string { return machineViewUsageCode(d) },
	}
}

func machineViewCatalogEntry() CatalogEntry {
	return CatalogEntry{
		Index:            machineViewPage,
		ID:               machineViewID,
		Name:             galleryText("zh-Hans", "catalog_machine_view_name"),
		ShortName:        galleryText("zh-Hans", "catalog_machine_view_short"),
		Purpose:          galleryText("zh-Hans", "catalog_machine_view_purpose"),
		NavigationGroup:  "AI 组件",
		NavigationModule: "机器视图",
		Category:         "反馈与状态",
		Topic:            "machine-view",
		Guide:            "machine-view",
		sourceFile:       "machine_view.go",
		Measure:          MeasureWide,
		LivePreview:      true,
		frame:            scrollFrame,
		sections:         func(s *State) documentDetail { return s.machineViewSections() },
		render: func(s *State, d demoSize) {
			s.renderDocumentDetail(s.machineViewSections(), d.ContentWidth)
		},
	}
}
