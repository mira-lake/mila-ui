package shell_test

import (
	"fmt"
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

func TestShellCompactTitleBarWindowControlsAndTopAlignedConversation(t *testing.T) {
	for _, width := range []float32{720, 390} {
		t.Run(fmt.Sprintf("width=%.0f", width), func(t *testing.T) {
			navW := ui.NewSignal(float32(280))
			toolW := ui.NewSignal(float32(340))
			pane := ui.NewSignal(shell.PaneConversation)
			cardsClosed := ui.NewSignal(true)
			maximized := ui.NewSignal(false)
			var minClicks, maxClicks, closeClicks int
			var convHeaderEl, cardsEl ui.Element

			h := testkit.New(t, func() {
				shell.Layout(shell.Options{
					TitleBarHeight:  34,
					HeaderHeight:    36,
					CardsTopInset:   52,
					NavigationWidth: navW,
					ToolWidth:       toolW,
					CardsClosed:     cardsClosed.Get,
					Pane:            pane.Get,
				}, shell.Slots{
					TitleBar: func() {
						split.TitleBar(split.TitleBarOptions{
							Chrome:    split.ChromeWindows,
							RailWidth: 52,
							Leading: func() {
								ui.ButtonBase().Style(s.Width(24), s.Height(24)).Label("Toggle navigation")
							},
							Center: func() {
								ui.Text("Workbench").Style(s.SingleLine(true))
							},
							WindowControls: &split.WindowControlsOptions{
								Maximized:        maximized.Get,
								MinimizeLabel:    prop.Str("Minimize"),
								MaximizeLabel:    prop.Str("Maximize"),
								RestoreLabel:     prop.Str("Restore"),
								CloseLabel:       prop.Str("Close"),
								OnMinimize:       func() { minClicks++ },
								OnToggleMaximize: func() { maxClicks++; maximized.Set(!maximized.Peek()) },
								OnClose:          func() { closeClicks++ },
							},
						})
					},
					NavigationRail: func() {
						ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill))
					},
					Conversation: func() {
						ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
							ui.Text("Conversation").Ref(&convHeaderEl)
						})
					},
					Cards: func() {
						ui.Box().Style(s.Width(s.Fill), s.Height(160)).Ref(&cardsEl).Children(func() {
							ui.Text("Floating panel")
						})
					},
					ToolSwitch: func() {
						ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(0, 12), s.Align(s.Center)).Children(func() {
							ui.Text("Tools")
						})
					},
				}).Key("compact-shell").Style(s.Height(s.Fill))
			}, testkit.WithSize(width, 520), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
			h.Frame()

			// All three Windows caption buttons stay visible, inside the right edge, and clickable in single-pane modes.
			for _, p := range []shell.Pane{shell.PaneConversation, shell.PaneNavigation, shell.PaneTool} {
				pane.Set(p)
				h.Frame()
				for _, label := range []string{"Minimize", "Maximize", "Close"} {
					btn, ok := h.AccessByRole(ui.RoleButton, label)
					if !ok || btn.Offscreen || btn.Disabled || btn.Bounds.W < 40 || btn.Bounds.X+btn.Bounds.W > width+0.5 {
						t.Fatalf("pane=%v caption button %q missing/clipped: ok=%v %+v", p, label, ok, btn)
					}
				}
			}

			pane.Set(shell.PaneConversation)
			h.Frame()

			// Click off-center inside each caption button hit area.
			minBtn := h.MustAccessByRole(ui.RoleButton, "Minimize")
			maxBtn := h.MustAccessByRole(ui.RoleButton, "Maximize")
			closeBtn := h.MustAccessByRole(ui.RoleButton, "Close")
			h.ClickAt(ui.Point{X: minBtn.Bounds.X + 8, Y: minBtn.Bounds.Y + 6})
			h.ClickAt(ui.Point{X: maxBtn.Bounds.X + maxBtn.Bounds.W - 8, Y: maxBtn.Bounds.Y + maxBtn.Bounds.H - 6})
			h.ClickAt(ui.Point{X: closeBtn.Bounds.X + 10, Y: closeBtn.Bounds.Y + 8})
			h.Frame()
			if minClicks != 1 || maxClicks != 1 || closeClicks != 1 || !maximized.Peek() {
				t.Fatalf("compact caption clicks min=%d max=%d close=%d maximized=%v", minClicks, maxClicks, closeClicks, maximized.Peek())
			}
			if _, ok := h.AccessByRole(ui.RoleButton, "Restore"); !ok {
				t.Fatal("expected Restore caption button after compact maximize click")
			}

			// Conversation content stays top-aligned directly below TitleBar (34) + ToolSwitch (36) + Padding (16) = 86 DIP.
			convBounds := convHeaderEl.Bounds()
			if math.Abs(float64(convBounds.Y-86)) > 1 {
				t.Fatalf("compact conversation text Y = %v, want 86 (top-aligned below TitleBar+ToolSwitch)", convBounds.Y)
			}

			// Opening floating cards clears the top-aligned conversation content without overlapping it.
			cardsClosed.Set(false)
			h.Frame()
			cardsBounds := cardsEl.Bounds()
			if cardsBounds.Y < convBounds.Y+convBounds.H {
				t.Fatalf("compact floating cards overlapped top-aligned conversation: conv=%+v cards=%+v", convBounds, cardsBounds)
			}
		})
	}
}
