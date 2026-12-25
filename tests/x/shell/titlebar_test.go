package shell_test

import (
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/split"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/shell"
)

func TestTitleBarAlignsWithShellRail(t *testing.T) {
	navW := ui.NewSignal(float32(220))
	toolW := ui.NewSignal(float32(300))
	var leadingEl, railEl, barEl ui.Element

	h := testkit.New(t, func() {
		shell.Layout(shell.Options{
			TitleBarHeight:  34,
			RailWidth:       44,
			NavigationWidth: navW,
			ToolWidth:       toolW,
		}, shell.Slots{
			TitleBar: func() {
				split.TitleBar(split.TitleBarOptions{
					Chrome:    split.ChromeWindows,
					RailWidth: 44,
					Leading: func() {
						ui.ButtonBase().Style(s.Width(24), s.Height(24)).Label("Sidebar").Ref(&leadingEl)
					},
					WindowControls: &split.WindowControlsOptions{
						MinimizeLabel: prop.Str("Minimize"),
						MaximizeLabel: prop.Str("Maximize"),
						CloseLabel:    prop.Str("Close"),
						OnClose:       func() {},
					},
				}).Ref(&barEl)
			},
			NavigationRail: func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center)).Children(func() {
					ui.Box().Style(s.Width(24), s.Height(24)).Ref(&railEl)
				})
			},
		}).Key("shell").Style(s.Height(s.Fill))
	}, testkit.WithSize(1000, 600), testkit.WithMode(theme.AppearanceDark))
	h.Frame()

	barBounds := barEl.Bounds()
	leadingBounds := leadingEl.Bounds()
	railBounds := railEl.Bounds()

	// Inside shell.Layout's 34-DIP bordered TitleBar slot, TitleBar fits the 33-DIP
	// content height above the 1-DIP bottom seam without overflowing.
	if barBounds.W != 1000 || barBounds.H != 33 {
		t.Fatalf("bar bounds inside shell.Layout = %+v, want W=1000 H=33", barBounds)
	}
	// Leading center aligns with the A1 rail icon center (within 1 DIP of the 1-DIP A1 right seam).
	leadCenter := leadingBounds.X + leadingBounds.W/2
	railCenter := railBounds.X + railBounds.W/2
	if math.Abs(float64(leadCenter-railCenter)) > 1 {
		t.Fatalf("leading center %v misaligned with A1 rail center %v", leadCenter, railCenter)
	}
}
