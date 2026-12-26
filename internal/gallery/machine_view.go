package gallery

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/statusbar"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/machineview"
)

const (
	machineViewPage = 807
	machineViewID   = "machine-view"
)

type machineViewDemo struct {
	initialized    bool
	locale         string
	cachedIncident bool
	cachedMachines []machineview.Machine
	incident       *ui.Signal[bool]
	state          machineview.State
	embeddedState  machineview.State
	BlockStyle     *ui.Signal[bool]
	Flat           *ui.Signal[bool]
	HideHeader     *ui.Signal[bool]
	HideLegend     *ui.Signal[bool]
	ReduceMotion   *ui.Signal[bool]
}

func (d *machineViewDemo) machinesFor(locale string, incident bool) []machineview.Machine {
	if d.locale == locale && d.cachedIncident == incident && len(d.cachedMachines) > 0 {
		return d.cachedMachines
	}
	d.locale = locale
	d.cachedIncident = incident
	d.cachedMachines = buildMachineViewFixture(locale, incident)
	return d.cachedMachines
}

func (d *machineViewDemo) liveMachines(c *ui.Context) func() []machineview.Machine {
	return func() []machineview.Machine {
		return d.machinesFor(c.Locale(), d.incident.Get())
	}
}

func (d *machineViewDemo) currentMachines(c *ui.Context) []machineview.Machine {
	return d.machinesFor(c.Locale(), d.incident.Peek())
}

type machineViewFamily struct {
	Form, Module, Preview machineViewDemo
}

func machineViewCopy(locale, key string) string {
	return galleryText(locale, "machineViewDemo"+key)
}

func (d *machineViewDemo) ensure() {
	if d.initialized {
		return
	}
	d.initialized = true
	d.incident = ui.NewSignal(false)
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
	d.embeddedState.CollapseAll(buildMachineViewFixture("en", false))
}

func (d *machineViewDemo) init(locale string) {
	d.ensure()
	if locale != "" {
		d.machinesFor(locale, d.incident.Peek())
	}
}

func makeUniformSlots(n int, baseStatus statusbar.StatusID) []statusbar.Segment {
	startDay := time.Date(2026, time.September, 1, 0, 0, 0, 0, time.UTC)
	segs := make([]statusbar.Segment, n)
	for i := 0; i < n; i++ {
		segs[i] = statusbar.Segment{
			ID:     fmt.Sprintf("d-%02d", i),
			Label:  startDay.AddDate(0, 0, i).Format("01-02"),
			Status: baseStatus,
		}
	}
	return segs
}

func buildMachineViewFixture(locale string, edgeIncident bool) []machineview.Machine {
	const slots = 90

	alphaCoord := makeUniformSlots(slots, statusbar.Operational)
	alphaSup := makeUniformSlots(slots, statusbar.Operational)
	alphaSup[42].Status = statusbar.Degraded
	alphaSup[42].Description = machineViewCopy(locale, "DescLatency")
	alphaSup[43].Status = statusbar.Degraded
	alphaSup[43].Description = machineViewCopy(locale, "DescLatency")
	alphaSup[71].Status = statusbar.Degraded
	alphaSup[71].Description = machineViewCopy(locale, "DescLatency")

	alphaPTY := makeUniformSlots(slots, statusbar.Operational)
	alphaPTY[58].Status = statusbar.Outage
	alphaPTY[58].Description = machineViewCopy(locale, "DescPTYOutage")
	alphaPTY[59].Status = statusbar.Outage
	alphaPTY[59].Description = machineViewCopy(locale, "DescPTYOutage")
	alphaPTY[60].Status = statusbar.Degraded
	alphaPTY[60].Description = machineViewCopy(locale, "DescPTYRecover")

	betaSup := makeUniformSlots(slots, statusbar.Operational)
	betaPTY := makeUniformSlots(slots, statusbar.Operational)
	betaPTY[24].Status = statusbar.Maintenance
	betaPTY[24].Description = machineViewCopy(locale, "DescMaint")
	betaPTY[25].Status = statusbar.Maintenance
	betaPTY[25].Description = machineViewCopy(locale, "DescMaint")
	betaPTY[68].Status = statusbar.Unknown
	betaPTY[68].Description = machineViewCopy(locale, "DescUnknown")

	gammaProxy := makeUniformSlots(slots, statusbar.Operational)
	gammaWorker := makeUniformSlots(slots, statusbar.Operational)
	gammaDetail := "100%"
	gammaWorkerUptime := "100%"
	if edgeIncident {
		gammaWorker[87].Status = statusbar.Outage
		gammaWorker[87].Description = machineViewCopy(locale, "DescEdgeOutage")
		gammaWorker[88].Status = statusbar.Outage
		gammaWorker[88].Description = machineViewCopy(locale, "DescEdgeOutage")
		gammaWorker[89].Status = statusbar.Degraded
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
				{ID: "alpha-pty", Name: machineViewCopy(locale, "SvcTerminalPool"), Role: machineViewCopy(locale, "RoleContainer"), Uptime: "97.8%", Current: statusbar.Degraded, Segments: alphaPTY},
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

func renderMachineViewPreviewCard(d *machineViewDemo) {
	c := ui.Current()
	d.ensure()
	readMachines := d.liveMachines(c)

	machineview.View(&d.embeddedState, func() []machineview.Machine {
		m := readMachines()
		return m[:min(2, len(m))]
	}, machineview.Options{
		DefaultCollapsed: true,
		HideHeader:       true,
		HideLegend:       true,
		Flat:             true,
	})
}

func renderMachineViewShowcase(d *machineViewDemo) {
	c := ui.Current()
	d.ensure()
	readMachines := d.liveMachines(c)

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
			machineview.View(&d.state, readMachines, machineview.Options{
				Title:      liveText(machineViewCopy, "FleetTitle"),
				Subtitle:   liveText(machineViewCopy, "FleetSubtitle"),
				StartLabel: liveText(machineViewCopy, "StartLabel"),
				EndLabel:   liveText(machineViewCopy, "EndLabel"),
				BarStyle:   demoBarStyle(cfg.blockStyle),
				Flat:       cfg.flat,
				HideHeader: cfg.hideHeader,
				HideLegend: cfg.hideLegend,

				HeaderActions: func() {
					button.Button(liveText(machineViewCopy, "BtnCollapseHealthy"), button.Options{
						Style: button.Style{Variant: button.Quiet, Size: button.Small},
					}).OnClick(func() {
						d.state.CollapseHealthy(d.currentMachines(c), nil)
					})
					button.Button(liveText(machineViewCopy, "BtnExpandAll"), button.Options{
						Style: button.Style{Variant: button.Quiet, Size: button.Small},
					}).OnClick(func() {
						d.state.ExpandAll(d.currentMachines(c))
					})
				},
			})
		})
	}, style.Width(style.Fill), style.MinWidth(0))
}

func renderMachineViewEmbeddedTab(d *machineViewDemo) {
	c := ui.Current()
	d.ensure()
	readMachines := d.liveMachines(c)
	tok := theme.TokensOf()
	frame := ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Padding(theme.SpaceGroup), style.Gap(theme.SpaceTight), paintutil.Panel(tok))
	frame.Children(func() {
		ui.Text(liveText(machineViewCopy, "EmbeddedDesc")).Style(paintutil.Caption(tok))

		galleryWithReduced(d.ReduceMotion, func() {
			ui.DynamicOn(d.BlockStyle.Get, func(blockStyle bool) {
				machineview.View(&d.embeddedState, readMachines, machineview.Options{
					StartLabel:       liveText(machineViewCopy, "StartLabel"),
					EndLabel:         liveText(machineViewCopy, "EndLabel"),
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
	c := ui.Current()
	d.ensure()
	ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(theme.SpaceTight)).Children(func() {
		ui.Row().Style(style.Wrap(true), style.Gap(theme.SpaceTight), style.Align(style.Center)).Children(func() {
			button.Button(liveText(machineViewCopy, "BtnCollapseAll"), button.Options{
				Style: button.Style{Variant: button.Neutral, Size: button.Small},
			}).OnClick(func() {
				d.state.CollapseAll(d.currentMachines(c))
			})
			button.Button(liveText(machineViewCopy, "BtnCollapseHealthy"), button.Options{
				Style: button.Style{Variant: button.Neutral, Size: button.Small},
			}).OnClick(func() {
				d.state.CollapseHealthy(d.currentMachines(c), nil)
			})
			button.Button(liveText(machineViewCopy, "BtnExpandAll"), button.Options{
				Style: button.Style{Variant: button.Neutral, Size: button.Small},
			}).OnClick(func() {
				d.state.ExpandAll(d.currentMachines(c))
			})
			button.Button(func() string {
				if d.incident.Get() {
					return machineViewCopy(c.Locale(), "BtnEdgeRecover")
				}
				return machineViewCopy(c.Locale(), "BtnEdgeIncident")
			}, button.Options{Style: button.Style{Variant: button.Quiet, Size: button.Small}}).OnClick(func() {
				d.incident.Set(!d.incident.Peek())
			})
		})
		ui.Row().Style(style.Wrap(true), style.Gap(theme.SpaceControl)).Children(func() {
			checkbox.Checkbox(d.BlockStyle, checkbox.Options{Label: liveText(machineViewCopy, "OptBlockStyle")})
			checkbox.Checkbox(d.Flat, checkbox.Options{Label: liveText(machineViewCopy, "OptFlat")})
			checkbox.Checkbox(d.HideHeader, checkbox.Options{Label: liveText(machineViewCopy, "OptHideHeader")})
			checkbox.Checkbox(d.HideLegend, checkbox.Options{Label: liveText(machineViewCopy, "OptHideLegend")})
			checkbox.Checkbox(d.ReduceMotion, checkbox.Options{Label: liveText(machineViewCopy, "OptReduceMotion")})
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
		Stages: stages,
		Code:   compiledExample("MachineView-01"),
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
	}
}
