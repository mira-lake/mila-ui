package hovercard_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/hovercard"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestHoverCardCloseDelayOverrideAndUnifiedPanelGrace(t *testing.T) {
	if hovercard.DefaultOpenDelay != 160*time.Millisecond {
		t.Fatalf("DefaultOpenDelay = %v, want 160ms", hovercard.DefaultOpenDelay)
	}
	if hovercard.DefaultCloseDelay != 150*time.Millisecond {
		t.Fatalf("DefaultCloseDelay = %v, want 150ms", hovercard.DefaultCloseDelay)
	}
	if hovercard.DefaultWarmWindow != 320*time.Millisecond {
		t.Fatalf("DefaultWarmWindow = %v, want 320ms", hovercard.DefaultWarmWindow)
	}

	t.Run("default-150ms-grace-survives-125ms-gap-transit", func(t *testing.T) {
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(false))
			ui.Column(c).Fill().Padding(24).Children(func() {
				b := button.Button(c, "corridor", button.Options{})
				hovercard.HoverCard(c, b, hovercard.Options{
					ID:           "corridor",
					ReduceMotion: true,
				}, func() {
					hovercard.Summary(c, hovercard.SummaryOptions{Title: "Corridor card"})
				})
			})
		}, 640, 420)

		btn, _ := tt.AccessByRole(ui.RoleButton, "corridor")
		bx, by := btn.Bounds.X+btn.Bounds.W/2, btn.Bounds.Y+btn.Bounds.H/2
		tt.Move(bx, by)
		tt.Advance(hovercard.DefaultOpenDelay + 10*time.Millisecond)
		tip, ok := tt.AccessByRole(ui.RoleTooltip, "")
		if !ok {
			t.Fatal("card did not open")
		}

		// Spend 125ms crossing the gap (previously failed at 100ms, now succeeds under 150ms unified grace).
		gapY := (btn.Bounds.Y + btn.Bounds.H + tip.Bounds.Y) / 2
		tt.Move(bx, gapY)
		tt.Advance(125 * time.Millisecond)
		if _, ok := tt.AccessByRole(ui.RoleTooltip, ""); !ok {
			t.Fatal("card closed at 125ms inside unified 150ms panel leave grace")
		}
		tt.Move(tip.Bounds.X+tip.Bounds.W/2, tip.Bounds.Y+tip.Bounds.H/2)
		tt.Advance(300 * time.Millisecond)
		if _, ok := tt.AccessByRole(ui.RoleTooltip, ""); !ok {
			t.Fatal("card did not stay open after entering panel")
		}
	})

	t.Run("explicit-positive-and-negative-close-delay-overrides", func(t *testing.T) {
		for _, tc := range []struct {
			name       string
			closeDelay time.Duration
			stayAt     time.Duration
			closeBy    time.Duration
		}{
			{name: "custom-60ms", closeDelay: 60 * time.Millisecond, stayAt: 35 * time.Millisecond, closeBy: 75 * time.Millisecond},
			{name: "immediate-negative", closeDelay: -1, stayAt: 0, closeBy: 0},
		} {
			t.Run(tc.name, func(t *testing.T) {
				tt := ui.NewTester(func(c *ui.Context) {
					c.SetTheme(theme.Theme(false))
					ui.Column(c).Fill().Padding(24).Children(func() {
						b := button.Button(c, "override", button.Options{})
						hovercard.HoverCard(c, b, hovercard.Options{
							ID:           "override",
							CloseDelay:   tc.closeDelay,
							ReduceMotion: true,
						}, func() {
							hovercard.Summary(c, hovercard.SummaryOptions{Title: "Override card"})
						})
					})
				}, 640, 420)

				btn, _ := tt.AccessByRole(ui.RoleButton, "override")
				tt.Move(btn.Bounds.X+btn.Bounds.W/2, btn.Bounds.Y+btn.Bounds.H/2)
				tt.Advance(hovercard.DefaultOpenDelay + 10*time.Millisecond)
				if _, ok := tt.AccessByRole(ui.RoleTooltip, ""); !ok {
					t.Fatal("card did not open")
				}

				tt.Move(600, 380)
				if tc.stayAt > 0 {
					tt.Advance(tc.stayAt)
					if _, ok := tt.AccessByRole(ui.RoleTooltip, ""); !ok {
						t.Fatalf("custom CloseDelay=%v closed too early at %v", tc.closeDelay, tc.stayAt)
					}
					tt.Advance(tc.closeBy - tc.stayAt)
				}
				if _, ok := tt.AccessByRole(ui.RoleTooltip, ""); ok {
					t.Fatalf("custom CloseDelay=%v remained open at %v", tc.closeDelay, tc.closeBy)
				}
				if tt.FramePending() {
					t.Fatal("closed hover card left pending frames")
				}
			})
		}
	})
}

func TestHoverCardScopeSwapResetsPendingDwell(t *testing.T) {
	var scopeA, scopeB hovercard.Scope
	activeScope := &scopeA
	events := 0
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Fill().Padding(24).Children(func() {
			c.Key("trigger")
			b := button.Button(c, "Swap target", button.Options{Style: button.Style{ReduceMotion: true}})
			hovercard.HoverCard(c, b, hovercard.Options{
				ID:           "swap",
				Scope:        activeScope,
				ReduceMotion: true,
				OnOpenChange: func(open bool) {
					if open {
						events++
					}
				},
			}, func() {
				hovercard.Summary(c, hovercard.SummaryOptions{Title: "Swapped card"})
			})
		})
	}, 520, 320)

	btn, _ := tt.AccessByRole(ui.RoleButton, "Swap target")
	tt.Move(btn.Bounds.X+btn.Bounds.W/2, btn.Bounds.Y+btn.Bounds.H/2)
	tt.Advance(100 * time.Millisecond)
	if scopeA.IsOpen() || events != 0 {
		t.Fatal("card opened before cold dwell")
	}

	// Swap to fresh Scope B 100ms into dwell: countdown must reset to full 160ms.
	activeScope = &scopeB
	tt.Frame()
	tt.Advance(70 * time.Millisecond)
	if scopeA.IsOpen() || scopeB.IsOpen() || events != 0 {
		t.Fatalf("dwell carried across Scope A -> B swap: openA=%v openB=%v events=%d", scopeA.IsOpen(), scopeB.IsOpen(), events)
	}

	// Swap to nil mid-dwell: countdown must reset again.
	activeScope = nil
	tt.Frame()
	tt.Advance(100 * time.Millisecond)
	if events != 0 {
		t.Fatalf("dwell carried across Scope B -> nil swap: events=%d", events)
	}

	// Swap back to Scope B mid-dwell: countdown resets again, then opens after full 160ms.
	activeScope = &scopeB
	tt.Frame()
	tt.Advance(70 * time.Millisecond)
	if scopeB.IsOpen() || events != 0 {
		t.Fatalf("dwell carried across nil -> Scope B swap: openB=%v events=%d", scopeB.IsOpen(), events)
	}
	tt.Advance(hovercard.DefaultOpenDelay - 70*time.Millisecond + 2*time.Millisecond)
	if !scopeB.IsOpen() || events != 1 {
		t.Fatalf("fresh Scope B dwell did not open after full delay: openB=%v events=%d", scopeB.IsOpen(), events)
	}
}

func TestHoverCardSameBuildRouteHideAtDwellDeadlineNeverOpens(t *testing.T) {
	var scope hovercard.Scope
	hidden := false
	opens := 0
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Fill().Padding(24).Hidden(hidden).Children(func() {
			c.Key("trigger")
			b := button.Button(c, "Route trigger", button.Options{Style: button.Style{ReduceMotion: true}})
			hovercard.HoverCard(c, b, hovercard.Options{
				ID:           "route",
				Scope:        &scope,
				ReduceMotion: true,
				OnOpenChange: func(open bool) {
					if open {
						opens++
					}
				},
			}, func() {
				hovercard.Summary(c, hovercard.SummaryOptions{Title: "Hidden route card"})
			})
		})
	}, 520, 320)

	btn, _ := tt.AccessByRole(ui.RoleButton, "Route trigger")
	tt.Move(btn.Bounds.X+btn.Bounds.W/2, btn.Bounds.Y+btn.Bounds.H/2)
	tt.Advance(hovercard.DefaultOpenDelay - 10*time.Millisecond)
	if scope.IsOpen() || opens != 0 {
		t.Fatal("opened early before dwell deadline")
	}

	// Hide route so the very build that reaches the 160ms deadline is hidden.
	hidden = true
	tt.Advance(30 * time.Millisecond)
	if scope.IsOpen() || opens != 0 || tt.HasText("Hidden route card") || tt.FramePending() {
		t.Fatalf("same-build route hide at deadline leaked open: scopeOpen=%v opens=%d text=%v pending=%v",
			scope.IsOpen(), opens, tt.HasText("Hidden route card"), tt.FramePending())
	}
}
