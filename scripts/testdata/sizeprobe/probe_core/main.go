// Command probe_core measures the Wasm footprint of a realistic everyday Mila UI
// application consuming only public core widgets.
package main

import (
	"log"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/divider"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/tabs"
	"github.com/mira-lake/mila-ui/ui/textarea"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/toggle"
)

type coreModel struct {
	name      *ui.Signal[string]
	notes     *ui.Signal[string]
	checked   *ui.Signal[bool]
	enabled   *ui.Signal[bool]
	choice    *ui.Signal[string]
	menuOpen  *ui.Signal[bool]
	popOpen   *ui.Signal[bool]
	activeTab *ui.Signal[string]
	expanded  *ui.Signal[bool]
	count     *ui.Signal[int]
}

func newCoreModel() *coreModel {
	return &coreModel{
		name:      ui.NewSignal("Sample item"),
		notes:     ui.NewSignal("Draft summary"),
		checked:   ui.NewSignal(true),
		enabled:   ui.NewSignal(true),
		choice:    ui.NewSignal("standard"),
		menuOpen:  ui.NewSignal(false),
		popOpen:   ui.NewSignal(false),
		activeTab: ui.NewSignal("overview"),
		expanded:  ui.NewSignal(true),
		count:     ui.NewSignal(3),
	}
}

func (m *coreModel) view() {
	theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
	choices := []picker.SelectOption{
		{ID: "standard", Label: "Standard"},
		{ID: "compact", Label: "Compact"},
	}
	menuGroups := []menu.MenuGroup{
		{
			ID:    "actions",
			Label: "Actions",
			Items: []menu.Entry{
				{ID: "refresh", Label: "Refresh"},
				{ID: "archive", Label: "Archive", Disabled: true},
			},
		},
	}
	tabItems := []tabs.Item{
		{
			ID:    "overview",
			Label: "Overview",
			Content: func() {
				ui.Column().Style(s.Gap(theme.SpaceControl)).Children(func() {
					input.Input(m.name, input.Options{Label: prop.Str("Name"), Placeholder: prop.Str("Enter name")})
					textarea.TextArea(m.notes, textarea.Options{Label: prop.Str("Notes"), Placeholder: prop.Str("Add notes")})
					ui.Row().Style(s.Gap(theme.SpaceControl), s.Align(s.Center)).Children(func() {
						checkbox.Checkbox(m.checked, checkbox.Options{
							Label: prop.Str("Include metadata"),
						})
						toggle.Switch(m.enabled, toggle.SwitchOptions{Label: prop.Str("Active")})
						badge.Count(m.count.Peek(), badge.Options{Label: prop.Str("Pending")})
					})
					picker.Select(m.choice, choices, picker.SelectOptions{Label: prop.Str("Density")})
				})
			},
		},
		{
			ID:    "details",
			Label: "Details",
			Content: func() {
				card.ExpandableCard(m.expanded, card.ExpandableCardOptions{
					Title:       prop.Str("Details"),
					Description: prop.Str("Additional configuration"),
				}, func() {
					ui.Text("Panel details")
				})
			},
		},
	}

	ui.Column().Style(s.Size(s.Fill), s.Padding(theme.SpaceGroup), s.Gap(theme.SpaceControl)).Children(func() {
		ui.Row().Style(s.Gap(theme.SpaceControl), s.Align(s.Center)).Children(func() {
			anchor := button.Button("Inspect", button.Options{}).OnClick(func() {
				m.popOpen.Set(!m.popOpen.Peek())
			})
			surface.Popover(anchor, m.popOpen, func() {
				ui.Text("Quick inspection")
			})
			menu.DropdownMenu(m.menuOpen, menuGroups, menu.Options{Label: prop.Str("More")})
		})
		divider.Divider(divider.Options{})
		tabs.Tabs(m.activeTab, tabItems, tabs.Options{Label: prop.Str("Sections")})
	})
}

func main() {
	mygo.App.SetName("Mila UI Core Probe")
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:   "Core Probe",
			Width:   960,
			Height:  640,
			Content: ui.View(newCoreModel().view),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
