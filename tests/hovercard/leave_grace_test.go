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
