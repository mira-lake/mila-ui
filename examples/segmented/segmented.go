// Package segmentedexamples contains canonical, compilable Mila UI segmented control usage examples.
package segmentedexamples

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/segmented"
)

// Model holds host-owned state for segmented control examples.
type Model struct {
	Selected *ui.Signal[string]
	MenuKind *ui.Signal[string]
	MenuOpen *ui.Signal[bool]
}

// Segmented01 demonstrates a basic text segmented control.
//
//mila:example Segmented-01
func Segmented01(model *Model) {
	// Initialize model.Selected with ui.NewSignal("week") on the owning model.
	options := []segmented.SegmentOption{
		{ID: "day", Label: "Day"},
		{ID: "week", Label: "Week"},
		{ID: "month", Label: "Month"},
	}
	segmented.Segmented(model.Selected, options, segmented.Options{
		Label: prop.Str("Time range"),
	})
}

// Segmented02 demonstrates a segmented control with icons and text labels.
//
//mila:example Segmented-02
func Segmented02(model *Model) {
	// Initialize model.Selected with ui.NewSignal("list") on the owning model.
	options := []segmented.SegmentOption{
		{ID: "list", Label: "List", Icon: icons.List()},
		{ID: "grid", Label: "Grid", Icon: icons.LayoutGrid()},
		{ID: "columns", Label: "Columns", Icon: icons.Columns3()},
	}
	segmented.Segmented(model.Selected, options, segmented.Options{
		Label: prop.Str("View mode"),
	})
}

// Segmented03 demonstrates an icon-only segmented control with accessible labels.
//
//mila:example Segmented-03
func Segmented03(model *Model) {
	// Initialize model.Selected with ui.NewSignal("list") on the owning model.
	options := []segmented.SegmentOption{
		{ID: "list", Label: "List", Icon: icons.List()},
		{ID: "grid", Label: "Grid", Icon: icons.LayoutGrid()},
		{ID: "columns", Label: "Columns", Icon: icons.Columns3()},
	}
	segmented.Segmented(model.Selected, options, segmented.Options{
		Label:    prop.Str("View mode"),
		IconOnly: true,
	})
}

// Segmented04 demonstrates a full-width equal-segment Block segmented control.
//
//mila:example Segmented-04
func Segmented04(model *Model) {
	// Initialize model.Selected with ui.NewSignal("week") on the owning model.
	options := []segmented.SegmentOption{
		{ID: "day", Label: "Day"},
		{ID: "week", Label: "Week"},
		{ID: "month", Label: "Month"},
	}
	segmented.Segmented(model.Selected, options, segmented.Options{
		Label: prop.Str("Time range"),
		Block: true,
	})
}

// Segmented05 demonstrates small, medium, and large segmented control sizes.
//
//mila:example Segmented-05
func Segmented05(model *Model) {
	// Initialize model.Selected with ui.NewSignal("week") on the owning model.
	options := []segmented.SegmentOption{
		{ID: "day", Label: "Day"},
		{ID: "week", Label: "Week"},
		{ID: "month", Label: "Month"},
	}
	for _, size := range []button.Size{button.Small, button.Medium, button.Large} {
		segmented.Segmented(model.Selected, options, segmented.Options{
			Label: prop.Str("Time range"),
			Size:  size,
		})
	}
}

// Segmented06 demonstrates a pill-shaped Round segmented control.
//
//mila:example Segmented-06
func Segmented06(model *Model) {
	// Initialize model.Selected with ui.NewSignal("week") on the owning model.
	options := []segmented.SegmentOption{
		{ID: "day", Label: "Day"},
		{ID: "week", Label: "Week"},
		{ID: "month", Label: "Month"},
	}
	segmented.Segmented(model.Selected, options, segmented.Options{
		Label: prop.Str("Time range"),
		Round: true,
	})
}

// Segmented07 demonstrates a vertical stacked segmented control.
//
//mila:example Segmented-07
func Segmented07(model *Model) {
	// Initialize model.Selected with ui.NewSignal("list") on the owning model.
	options := []segmented.SegmentOption{
		{ID: "list", Label: "List", Icon: icons.List()},
		{ID: "grid", Label: "Grid", Icon: icons.LayoutGrid()},
		{ID: "columns", Label: "Columns", Icon: icons.Columns3()},
	}
	segmented.Segmented(model.Selected, options, segmented.Options{
		Label:    prop.Str("View mode"),
		Vertical: true,
	})
}

// Segmented08 demonstrates a fixed-width segment with an integrated dropdown menu.
//
//mila:example Segmented-08
func Segmented08(model *Model) {
	// Keep model.Selected and model.MenuKind as string signals and model.MenuOpen
	// as a bool signal on the owning model.
	choices := []struct{ id, label string }{
		{"agent", "Agent CLI"},
		{"shell", "Plain shell"},
		{"container", "Interactive container shell"},
	}
	open := model.MenuOpen
	ui.OnCleanup(func() {
		if model.MenuOpen == open {
			open.Set(false)
		}
	})
	options := func() []segmented.SegmentOption {
		label := choices[0].label
		for _, choice := range choices {
			if choice.id == model.MenuKind.Get() {
				label = choice.label
			}
		}
		return []segmented.SegmentOption{
			{ID: "chat", Label: "Chat"},
			{
				ID:        "terminal",
				Label:     label,
				Width:     112,
				MenuOpen:  model.MenuOpen,
				MenuLabel: "Terminal mode menu",
				RenderMenu: func(parts *ui.MenuParts) {
					parts.Popup(func(panel ui.Element) {
						menu.StyleMenuPanel(panel).Style(style.Direction(style.Vertical), style.Gap(2), style.MinWidth(180))
						for _, choice := range choices {
							row := parts.RadioItem(model.MenuKind, choice.id)
							menu.StyleMenuItem(row).Label(choice.label).OnClick(func() {
								model.Selected.Set("terminal")
								model.MenuOpen.Set(false)
							}).Children(func() {
								ui.Text(choice.label).AccessHidden(true)
							})
						}
					}, ui.Placement{Side: ui.SideBottom, Align: style.End})
				},
			},
		}
	}
	segmented.Segmented(model.Selected, options, segmented.Options{
		Label: prop.Str("Launch mode"),
	})
}
