package gallery

import (
	"fmt"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/machineview"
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
	machines      []machineview.Machine
	state         machineview.State
	embeddedState machineview.State
	BlockStyle    bool
	Flat          bool
	HideHeader    bool
	HideLegend    bool
	ReduceMotion  bool
	edgeIncident  bool
	code          exampleCodeCache[machineViewCodeKey]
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
	d.machines = buildMachineViewFixture(locale, d.edgeIncident)
	if firstInit {
		// Start with Node Alpha expanded, and Node Beta / Edge Gamma collapsed so
		// operators can immediately compare expanded service rows against collapsed
		// worst-case rollup bars (including an all-green healthy node).
		d.state.SetExpanded("node-alpha", true)
		d.state.SetExpanded("node-beta", false)
		d.state.SetExpanded("edge-gamma", false)
		d.embeddedState.CollapseAll(d.machines)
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
		blockStyle:   d.BlockStyle,
		flat:         d.Flat,
		hideHeader:   d.HideHeader,
		hideLegend:   d.HideLegend,
		reduceMotion: d.ReduceMotion,
	}
	return d.code.get(key, func() string {
		var b strings.Builder
		b.WriteString("// Retain one machineview.State per view to preserve collapse state and shared legend pinning.\n")
		b.WriteString("machineview.View(c.Key(\"fleet\"), &fleetState, machineview.Options{\n")
		b.WriteString("    Title:      \"Compute Fleet\",\n")
		b.WriteString("    Subtitle:   \"Last 90 days\",\n")
		b.WriteString("    Machines:   machines,\n")
		b.WriteString("    StartLabel: \"90d ago\",\n")
		b.WriteString("    EndLabel:   \"Today\",\n")
		if d.BlockStyle {
			b.WriteString("    BarStyle:   status.BarStyleBlock,\n")
		}
		if d.Flat {
			b.WriteString("    Flat:       true,\n")
		}
		if d.HideHeader {
			b.WriteString("    HideHeader: true,\n")
		}
		if d.HideLegend {
			b.WriteString("    HideLegend: true,\n")
		}
		if d.ReduceMotion {
			b.WriteString("    ReduceMotion: true,\n")
		}
		b.WriteString("    Appearance: appearance,\n")
		b.WriteString("})")
		return b.String()
	})
}

func renderMachineViewPreviewCard(c *ui.Context, d *machineViewDemo) {
	locale := c.Locale()
	d.init(locale)
	previewMachines := d.machines[:2]
	machineview.View(c.Key("machine-view-preview"), &d.embeddedState, machineview.Options{
		Machines:         previewMachines,
		DefaultCollapsed: true,
		HideHeader:       true,
		HideLegend:       true,
		Flat:             true,
	})
}

func renderMachineViewShowcase(c *ui.Context, d *machineViewDemo, app *theme.Appearance) {
	locale := c.Locale()
	d.init(locale)
	barStyle := status.BarStyleStrip
	if d.BlockStyle {
		barStyle = status.BarStyleBlock
	}
	machineview.View(c.Key("machine-view-main"), &d.state, machineview.Options{
		Title:        machineViewCopy(locale, "FleetTitle"),
		Subtitle:     machineViewCopy(locale, "FleetSubtitle"),
		Machines:     d.machines,
		StartLabel:   machineViewCopy(locale, "StartLabel"),
		EndLabel:     machineViewCopy(locale, "EndLabel"),
		BarStyle:     barStyle,
		Flat:         d.Flat,
		HideHeader:   d.HideHeader,
		HideLegend:   d.HideLegend,
		ReduceMotion: d.ReduceMotion,
		Appearance:   app,
		HeaderActions: func() {
			button.Button(c.Key("fold-healthy"), machineViewCopy(locale, "BtnCollapseHealthy"), button.Options{
				Style: button.Style{Variant: button.Quiet, Size: button.Small},
			}).OnClick(func() {
				d.state.CollapseHealthy(d.machines, nil)
			})
			button.Button(c.Key("expand-all"), machineViewCopy(locale, "BtnExpandAll"), button.Options{
				Style: button.Style{Variant: button.Quiet, Size: button.Small},
			}).OnClick(func() {
				d.state.ExpandAll(d.machines)
			})
		},
	})
}

func renderMachineViewEmbeddedTab(c *ui.Context, d *machineViewDemo, app *theme.Appearance) {
	locale := c.Locale()
	d.init(locale)
	tok := theme.TokensFor(c.Theme())
	frame := ui.Column(c).FillWidth().MinWidth(0).Padding(theme.SpaceGroup).Gap(theme.SpaceTight)
	tok.ApplyPanel(frame).Children(func() {
		ui.Text(c, machineViewCopy(locale, "EmbeddedDesc")).FontSize(theme.FontCaption).TextColor(tok.Text.Tertiary)
		barStyle := status.BarStyleStrip
		if d.BlockStyle {
			barStyle = status.BarStyleBlock
		}
		machineview.View(c.Key("machine-view-embedded"), &d.embeddedState, machineview.Options{
			Machines:         d.machines,
			StartLabel:       machineViewCopy(locale, "StartLabel"),
			EndLabel:         machineViewCopy(locale, "EndLabel"),
			BarStyle:         barStyle,
			DefaultCollapsed: true,
			Flat:             true,
			HideHeader:       true,
			ReduceMotion:     d.ReduceMotion,
			Appearance:       app,
		})
	})
}

func (s *State) machineViewSections() []documentSection {
	d := &s.MachineViews.Form
	if s.Browser.ModuleStageOnly {
		d = &s.MachineViews.Module
	}
	return []documentSection{
		{
			ID:    "usage",
			Title: machineViewCopy(s.locale, "SectionExample"),
			Body: func(c *ui.Context, _ float32) {
				locale := c.Locale()
				d.init(locale)
				s.documentExample(c, documentExampleOptions{
					ID:      machineViewID,
					Label:   machineViewCopy(locale, "SectionExample"),
					Code:    machineViewUsageCode(d),
					Preview: func() { renderMachineViewShowcase(c, d, s.Appearance) },
					Settings: func() {
						ui.Column(c).FillWidth().MinWidth(0).Gap(theme.SpaceTight).Children(func() {
							ui.Row(c).Wrap().Gap(theme.SpaceTight).AlignItems(ui.Center).Children(func() {
								button.Button(c.Key("mv-collapse-all"), machineViewCopy(locale, "BtnCollapseAll"), button.Options{
									Style: button.Style{Variant: button.Neutral, Size: button.Small},
								}).OnClick(func() {
									d.state.CollapseAll(d.machines)
								})
								button.Button(c.Key("mv-collapse-healthy"), machineViewCopy(locale, "BtnCollapseHealthy"), button.Options{
									Style: button.Style{Variant: button.Neutral, Size: button.Small},
								}).OnClick(func() {
									d.state.CollapseHealthy(d.machines, nil)
								})
								button.Button(c.Key("mv-expand-all"), machineViewCopy(locale, "BtnExpandAll"), button.Options{
									Style: button.Style{Variant: button.Neutral, Size: button.Small},
								}).OnClick(func() {
									d.state.ExpandAll(d.machines)
								})
								edgeBtnLabel := machineViewCopy(locale, "BtnEdgeIncident")
								if d.edgeIncident {
									edgeBtnLabel = machineViewCopy(locale, "BtnEdgeRecover")
								}
								button.Button(c.Key("mv-edge-toggle"), edgeBtnLabel, button.Options{
									Style: button.Style{Variant: button.Quiet, Size: button.Small},
								}).OnClick(func() {
									d.edgeIncident = !d.edgeIncident
									d.machines = buildMachineViewFixture(locale, d.edgeIncident)
								})
							})
							ui.Row(c).Wrap().Gap(theme.SpaceControl).Children(func() {
								checkbox.Checkbox(c, &d.BlockStyle, checkbox.Options{Label: machineViewCopy(locale, "OptBlockStyle")})
								checkbox.Checkbox(c, &d.Flat, checkbox.Options{Label: machineViewCopy(locale, "OptFlat")})
								checkbox.Checkbox(c, &d.HideHeader, checkbox.Options{Label: machineViewCopy(locale, "OptHideHeader")})
								checkbox.Checkbox(c, &d.HideLegend, checkbox.Options{Label: machineViewCopy(locale, "OptHideLegend")})
								checkbox.Checkbox(c, &d.ReduceMotion, checkbox.Options{Label: machineViewCopy(locale, "OptReduceMotion")})
							})
						})
					},
				})
			},
		},
		{
			ID:    "embedded",
			Title: machineViewCopy(s.locale, "SectionEmbedded"),
			Body: func(c *ui.Context, _ float32) {
				d.init(c.Locale())
				renderMachineViewEmbeddedTab(c, d, s.Appearance)
			},
		},
		{
			ID:    "contract",
			Title: machineViewCopy(s.locale, "SectionContract"),
			Body: func(c *ui.Context, _ float32) {
				ui.Text(c, machineViewCopy(c.Locale(), "ContractBody")).FontSize(theme.FontBody).LineHeight(1.7)
			},
		},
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
		sourceFile:       "machine_view.go",
		Measure:          MeasureWide,
		LivePreview:      true,
		frame:            scrollFrame,
		sections:         func(s *State) []documentSection { return s.machineViewSections() },
		render: func(s *State, c *ui.Context, d demoSize) {
			for _, section := range s.machineViewSections() {
				c.Key(section.ID)
				ui.Column(c).FillWidth().Gap(theme.SpaceControl).Children(func() {
					ui.Text(c, section.Title).FontSize(theme.FontSection).FontWeight(600)
					section.Body(c, d.ContentWidth)
				})
			}
		},
	}
}
