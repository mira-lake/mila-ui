// Package shellexamples contains canonical, compilable Mila UI workbench shell layout examples.
package shellexamples

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/split"
)

// Model holds host-owned workbench shell signals.
type Model struct {
	NavigationWidth  *ui.Signal[float32]
	ToolWidth        *ui.Signal[float32]
	DragCollapse     *ui.Signal[bool]
	NavigationClosed *ui.Signal[bool]
	ToolClosed       *ui.Signal[bool]
	CardsClosed      *ui.Signal[bool]
	Pane             *ui.Signal[split.WorkbenchPane]
}

// NewModel initializes host-owned workbench shell signals with desktop defaults.
func NewModel() *Model {
	return &Model{
		NavigationWidth:  ui.NewSignal(float32(280)),
		ToolWidth:        ui.NewSignal(float32(340)),
		DragCollapse:     ui.NewSignal(false),
		NavigationClosed: ui.NewSignal(false),
		ToolClosed:       ui.NewSignal(false),
		CardsClosed:      ui.NewSignal(false),
		Pane:             ui.NewSignal(split.WorkbenchAll),
	}
}

// ShellLayout01 demonstrates the Windows / Linux desktop workbench shell with a full-width 34-DIP TitleBar.
//
//mila:example ShellLayout-01
func ShellLayout01(model *Model, buildWindowsTitleBar, buildA1, buildA2, buildB1, buildB2, buildC1 func()) {
	// Windows / Linux desktop shell: 34-DIP full-width TitleBar above A1 | A2 | B1 | C1.
	// Retain signals on the window model. Start the widths at 280 and 340 DIPs.
	split.ShellLayout(split.ShellLayoutOptions{
		CardsTopInset:        52, // clears inner 36-DIP B1 header + 16-DIP gap
		NavigationWidth:      model.NavigationWidth,
		ToolWidth:            model.ToolWidth,
		DragCollapse:         model.DragCollapse.Get,
		OnNavigationCollapse: func() { model.NavigationClosed.Set(true) },
		OnToolCollapse:       func() { model.ToolClosed.Set(true) },
		NavigationClosed:     model.NavigationClosed.Get,
		ToolClosed:           model.ToolClosed.Get,
		CardsClosed:          model.CardsClosed.Get,
		Pane:                 model.Pane.Get,
	}, split.ShellLayoutSlots{
		TitleBar: func() {
			// Left: sidebar toggle; middle: .DragWindow(); right: split.WindowControls(...)
			buildWindowsTitleBar()
		},
		NavigationRail: buildA1,
		Navigation:     buildA2,
		Conversation:   buildB1,
		Cards:          buildB2,
		Tool:           buildC1,
	}).Style(style.Grow(1), style.MinHeight(0))
	// Leave ToolSwitch nil on desktop so B1 and C1 own their own aligned 36-DIP header/tab bars.
}

// ShellLayout02 demonstrates the macOS desktop workbench shell reserving top-left traffic-light safe area.
//
//mila:example ShellLayout-02
func ShellLayout02(model *Model, buildMacTitleBar, buildA1, buildA2, buildB1, buildB2, buildC1 func()) {
	// macOS desktop shell: 34-DIP full-width TitleBar reserving top-left traffic lights.
	// All vertical seams start beneath TitleBar so X=52 never crosses macOS window controls.
	// Retain signals on the window model. Start the widths at 280 and 340 DIPs.
	split.ShellLayout(split.ShellLayoutOptions{
		CardsTopInset:        52, // clears inner 36-DIP B1 header + 16-DIP gap
		NavigationWidth:      model.NavigationWidth,
		ToolWidth:            model.ToolWidth,
		DragCollapse:         model.DragCollapse.Get,
		OnNavigationCollapse: func() { model.NavigationClosed.Set(true) },
		OnToolCollapse:       func() { model.ToolClosed.Set(true) },
		NavigationClosed:     model.NavigationClosed.Get,
		ToolClosed:           model.ToolClosed.Get,
		CardsClosed:          model.CardsClosed.Get,
		Pane:                 model.Pane.Get,
	}, split.ShellLayoutSlots{
		TitleBar: func() {
			// Reserve ui.Current().TitleBar().Get().Left for native traffic lights, then place sidebar toggle + .DragWindow().
			buildMacTitleBar()
		},
		NavigationRail: buildA1,
		Navigation:     buildA2,
		Conversation:   buildB1,
		Cards:          buildB2,
		Tool:           buildC1,
	}).Style(style.Grow(1), style.MinHeight(0))
	// Omit right-side Windows caption buttons on macOS.
}

// ShellLayout03 demonstrates the web workbench shell with no custom TitleBar and sidebar toggle inside A1.
//
//mila:example ShellLayout-03
func ShellLayout03(model *Model, buildA1WithSidebarToggle, buildA2, buildB1, buildB2, buildC1 func()) {
	// Web shell: leave TitleBar nil so the browser owns the outer frame and A1 | A2 | B1 | C1 start at Top=0.
	// Place the sidebar toggle inside A1; B1 and C1 own their own aligned 36-DIP header/tab bars.
	// Retain signals on the window model. Start the widths at 280 and 340 DIPs.
	split.ShellLayout(split.ShellLayoutOptions{
		CardsTopInset:        52, // clears inner 36-DIP B1 header + 16-DIP gap
		NavigationWidth:      model.NavigationWidth,
		ToolWidth:            model.ToolWidth,
		DragCollapse:         model.DragCollapse.Get,
		OnNavigationCollapse: func() { model.NavigationClosed.Set(true) },
		OnToolCollapse:       func() { model.ToolClosed.Set(true) },
		NavigationClosed:     model.NavigationClosed.Get,
		ToolClosed:           model.ToolClosed.Get,
		CardsClosed:          model.CardsClosed.Get,
		Pane:                 model.Pane.Get,
	}, split.ShellLayoutSlots{
		NavigationRail: buildA1WithSidebarToggle,
		Navigation:     buildA2,
		Conversation:   buildB1,
		Cards:          buildB2,
		Tool:           buildC1,
	}).Style(style.Grow(1), style.MinHeight(0))
}
