package shell_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/split"
	"github.com/mira-lake/mila-ui/x/shell"
)

func TestShellZeroIdleRepaintsAndCleanUnmount(t *testing.T) {
	mounted := ui.NewSignal(true)
	navWidth := ui.NewSignal[float32](220)
	toolWidth := ui.NewSignal[float32](260)
	navClosed := ui.NewSignal(false)
	toolClosed := ui.NewSignal(false)
	cardsClosed := ui.NewSignal(false)
	maximized := ui.NewSignal(false)

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			ui.Show(mounted, func() {
				shell.Layout(shell.Options{
					Width:            1080,
					NavigationWidth:  navWidth,
					ToolWidth:        toolWidth,
					NavigationClosed: navClosed.Get,
					ToolClosed:       toolClosed.Get,
					CardsClosed:      cardsClosed.Get,
					Pane:             func() shell.Pane { return shell.PaneAll },
				}, shell.Slots{
					TitleBar: func() {
						split.TitleBar(split.TitleBarOptions{
							Chrome: split.ChromeWindows,
							Label:  prop.Str("Window title bar"),
							Center: func() { ui.Text("Workspace") },
							WindowControls: &split.WindowControlsOptions{
								Maximized:        maximized.Get,
								OnMinimize:       func() {},
								OnToggleMaximize: func() { maximized.Set(!maximized.Peek()) },
								OnClose:          func() {},
							},
						})
					},
					NavigationRail: func() { ui.Box().Style(s.Size(s.Fill)).Children(func() { ui.Text("Rail") }) },
					Navigation:     func() { ui.Box().Style(s.Size(s.Fill)).Children(func() { ui.Text("Navigation") }) },
					Conversation:   func() { ui.Box().Style(s.Size(s.Fill)).Children(func() { ui.Text("Conversation") }) },
					Cards:          func() { ui.Box().Style(s.Padding(8)).Children(func() { ui.Text("Floating card") }) },
					Tool:           func() { ui.Box().Style(s.Size(s.Fill)).Children(func() { ui.Text("Tool pane") }) },
				}).Key("shell-layout-idle")
			})
		})
	}, testkit.WithSize(1080, 640))

	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)

	// Toggle navigation/tool drawers and maximize state, then verify zero idle repaints.
	navClosed.Set(true)
	toolClosed.Set(true)
	maximized.Set(true)
	h.Frame()
	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)

	navClosed.Set(false)
	toolClosed.Set(false)
	h.Frame()
	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)
	testkit.AssertCleanUnmount(t, h, mounted)
}
