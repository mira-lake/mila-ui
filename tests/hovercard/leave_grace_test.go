package hovercard_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/hovercard"
	"github.com/mira-lake/mila-ui/ui/prop"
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
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Percent(100)), s.Height(s.Percent(100)), s.Padding(24)).Children(func() {
				b := ui.Button("corridor")
				hovercard.HoverCard(b, hovercard.Options{
					ID: "corridor",
				}, func() {
					hovercard.Summary(hovercard.SummaryOptions{Title: prop.Str("Corridor card")})
				})
			})
		}, testkit.WithSize(640, 420), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))

		btn := h.MustAccessByRole(ui.RoleButton, "corridor")
		bx, by := btn.Bounds.X+btn.Bounds.W/2, btn.Bounds.Y+btn.Bounds.H/2
		h.MoveTo(ui.Point{X: bx, Y: by})
		h.Advance(hovercard.DefaultOpenDelay + 10*time.Millisecond)
		tip, ok := h.AccessByRole(ui.RoleTooltip, "")
		if !ok {
			t.Fatal("card did not open")
		}

		// Spend 125ms crossing the gap (Advance(109ms) + trailing 16ms frame = 125ms inside 150ms grace).
		gapY := (btn.Bounds.Y + btn.Bounds.H + tip.Bounds.Y) / 2
		h.MoveTo(ui.Point{X: bx, Y: gapY})
		h.Advance(109 * time.Millisecond)
		if _, ok := h.AccessByRole(ui.RoleTooltip, ""); !ok {
			t.Fatal("card closed at 125ms inside unified 150ms panel leave grace")
		}
		h.MoveTo(ui.Point{X: tip.Bounds.X + tip.Bounds.W/2, Y: tip.Bounds.Y + tip.Bounds.H/2})
		h.Advance(300 * time.Millisecond)
		if _, ok := h.AccessByRole(ui.RoleTooltip, ""); !ok {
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
			{name: "custom-60ms", closeDelay: 60 * time.Millisecond, stayAt: 25 * time.Millisecond, closeBy: 75 * time.Millisecond},
			{name: "immediate-negative", closeDelay: -1, stayAt: 0, closeBy: 0},
		} {
			t.Run(tc.name, func(t *testing.T) {
				h := testkit.New(t, func() {
					ui.Column().Style(s.Width(s.Percent(100)), s.Height(s.Percent(100)), s.Padding(24)).Children(func() {
						b := ui.Button("override")
						hovercard.HoverCard(b, hovercard.Options{
							ID:         "override",
							CloseDelay: tc.closeDelay,
						}, func() {
							hovercard.Summary(hovercard.SummaryOptions{Title: prop.Str("Override card")})
						})
					})
				}, testkit.WithSize(640, 420), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))

				btn := h.MustAccessByRole(ui.RoleButton, "override")
				h.MoveTo(ui.Point{X: btn.Bounds.X + btn.Bounds.W/2, Y: btn.Bounds.Y + btn.Bounds.H/2})
				h.Advance(hovercard.DefaultOpenDelay + 10*time.Millisecond)
				if _, ok := h.AccessByRole(ui.RoleTooltip, ""); !ok {
					t.Fatal("card did not open")
				}

				h.MoveTo(ui.Point{X: 600, Y: 380})
				if tc.stayAt > 0 {
					h.Advance(tc.stayAt)
					if _, ok := h.AccessByRole(ui.RoleTooltip, ""); !ok {
						t.Fatalf("custom CloseDelay=%v closed too early at %v", tc.closeDelay, tc.stayAt)
					}
					h.Advance(tc.closeBy - tc.stayAt)
				}
				if _, ok := h.AccessByRole(ui.RoleTooltip, ""); ok {
					t.Fatalf("custom CloseDelay=%v remained open at %v", tc.closeDelay, tc.closeBy)
				}
				if h.FrameRequested() {
					t.Fatal("closed hover card left pending frames")
				}
			})
		}
	})
}

func TestHoverCardScopeSwapResetsPendingDwell(t *testing.T) {
	var scopeA, scopeB hovercard.Scope
	activeScope := ui.NewSignal(&scopeA)
	hovered := ui.NewSignal(false)
	events := 0
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Percent(100)), s.Height(s.Percent(100)), s.Padding(24)).Children(func() {
			b := ui.Button("Swap target").Key("trigger")
			ui.DynamicOn(activeScope.Get, func(sc *hovercard.Scope) {
				hovercard.HoverCard(b, hovercard.Options{
					ID:      "swap",
					Scope:   sc,
					Hovered: hovered.Get,
					OnOpenChange: func(open bool) {
						if open {
							events++
						}
					},
				}, func() {
					hovercard.Summary(hovercard.SummaryOptions{Title: prop.Str("Swapped card")})
				})
			})
		})
	}, testkit.WithSize(520, 320), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))

	btn := h.MustAccessByRole(ui.RoleButton, "Swap target")
	hovered.Set(true)
	h.MoveTo(ui.Point{X: btn.Bounds.X + btn.Bounds.W/2, Y: btn.Bounds.Y + btn.Bounds.H/2})
	h.Advance(84 * time.Millisecond)
	if scopeA.IsOpen() || events != 0 {
		t.Fatal("card opened before cold dwell")
	}

	// Remount with fresh Scope B 100ms into dwell: countdown must reset to full 160ms.
	activeScope.Set(&scopeB)
	h.Frame()
	h.Advance(70 * time.Millisecond)
	if scopeA.IsOpen() || scopeB.IsOpen() || events != 0 {
		t.Fatalf("dwell carried across Scope A -> B swap: openA=%v openB=%v events=%d", scopeA.IsOpen(), scopeB.IsOpen(), events)
	}

	// Remount with nil mid-dwell: countdown must reset again.
	activeScope.Set(nil)
	h.Frame()
	h.Advance(84 * time.Millisecond)
	if events != 0 {
		t.Fatalf("dwell carried across Scope B -> nil swap: events=%d", events)
	}

	// Remount with Scope B mid-dwell: countdown resets again, then opens after full 160ms.
	activeScope.Set(&scopeB)
	h.Frame()
	h.Advance(70 * time.Millisecond)
	if scopeB.IsOpen() || events != 0 {
		t.Fatalf("dwell carried across nil -> Scope B swap: openB=%v events=%d", scopeB.IsOpen(), events)
	}
	h.Advance(hovercard.DefaultOpenDelay - 70*time.Millisecond + 20*time.Millisecond)
	if !scopeB.IsOpen() || events != 1 {
		t.Fatalf("fresh Scope B dwell did not open after full delay: openB=%v events=%d", scopeB.IsOpen(), events)
	}
}

func TestHoverCardSameBuildRouteHideAtDwellDeadlineNeverOpens(t *testing.T) {
	var scope hovercard.Scope
	hidden := ui.NewSignal(false)
	opens := 0
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Percent(100)), s.Height(s.Percent(100)), s.Padding(24)).Hidden(hidden).Children(func() {
			b := ui.Button("Route trigger").Key("trigger")
			hovercard.HoverCard(b, hovercard.Options{
				ID:    "route",
				Scope: &scope,
				OnOpenChange: func(open bool) {
					if open {
						opens++
					}
				},
			}, func() {
				hovercard.Summary(hovercard.SummaryOptions{Title: prop.Str("Hidden route card")})
			})
		})
	}, testkit.WithSize(520, 320), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))

	btn := h.MustAccessByRole(ui.RoleButton, "Route trigger")
	h.MoveTo(ui.Point{X: btn.Bounds.X + btn.Bounds.W/2, Y: btn.Bounds.Y + btn.Bounds.H/2})
	h.Advance(hovercard.DefaultOpenDelay - 48*time.Millisecond)
	if scope.IsOpen() || opens != 0 {
		t.Fatal("opened early before dwell deadline")
	}

	// Hide route before the 160ms deadline completes.
	hidden.Set(true)
	h.Advance(50 * time.Millisecond)
	if scope.IsOpen() || opens != 0 || h.HasText("Hidden route card") || h.FrameRequested() {
		t.Fatalf("same-build route hide at deadline leaked open: scopeOpen=%v opens=%d text=%v pending=%v",
			scope.IsOpen(), opens, h.HasText("Hidden route card"), h.FrameRequested())
	}
}
