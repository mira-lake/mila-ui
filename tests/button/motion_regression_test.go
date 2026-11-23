package button_test

import (
	"bytes"
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestHoldButtonDangerRetractNoFlashAndConfirmSettle(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, reduced := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/reduced=%t", mode, reduced), func(t *testing.T) {
				a := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
				tok := theme.TokensForAppearance(a)
				confirmed, calls, builds := false, 0, 0
				tt := ui.NewTester(func(c *ui.Context) {
					builds++
					c.SetTheme(a.Theme)
					ui.Column(c).Fill().Padding(20).Background(tok.Surface.Canvas).Children(func() {
						button.HoldButton(c, &confirmed, "Hold to delete", button.HoldButtonOptions{
							Duration: 600 * time.Millisecond,
							Style:    button.Style{Variant: button.Danger, ReduceMotion: reduced},
							OnConfirm: func() {
								calls++
							},
						})
					})
				}, 400, 140)
				r, ok := tt.Find("Hold to delete")
				if !ok {
					t.Fatal("missing hold button")
				}
				x, y := r.X+r.W/2, r.Y+r.H/2
				// Hover first to capture exact resting hover surface on the
				// unfilled right side of the button.
				tt.Move(x, y)
				tt.Advance(250 * time.Millisecond)
				sampleAt := func(px, py int) ui.Color {
					p := tt.Image().RGBAAt(px, py)
					return ui.RGB(p.R, p.G, p.B)
				}
				rightX, topY := int(r.X+r.W-10), int(r.Y+4)
				hoverLum := theme.RelativeLuminance(sampleAt(rightX, topY))

				// Hold to ~50%, capture unfilled hold-base luminance, then release early.
				tt.Press(x, y)
				tt.Advance(300 * time.Millisecond)
				holdBaseLum := theme.RelativeLuminance(sampleAt(rightX, topY))
				loLum, hiLum := min(hoverLum, holdBaseLum)-0.015, max(hoverLum, holdBaseLum)+0.015

				tt.Release(x, y)
				releaseLum := theme.RelativeLuminance(sampleAt(rightX, topY))
				if releaseLum < loLum || releaseLum > hiLum {
					t.Fatalf("%s early-release flashed unfilled face: lum=%.4f outside [%.4f, %.4f]", mode, releaseLum, loLum, hiLum)
				}
				tt.Advance(400 * time.Millisecond)
				if tt.FramePending() || confirmed || calls != 0 {
					t.Fatalf("early release did not settle cleanly: pending=%v confirmed=%v calls=%d", tt.FramePending(), confirmed, calls)
				}

				// Confirm via pointer hold: verifies immediate confirmed state,
				// smooth release-spring + exhale settle, and zero idle frames.
				tt.Press(x, y)
				tt.Advance(600 * time.Millisecond)
				if !confirmed || calls != 1 {
					t.Fatalf("600ms hold did not confirm: confirmed=%v calls=%d", confirmed, calls)
				}
				info, ok := tt.AccessByRole(ui.RoleButton, "已确认")
				if !ok || !info.Disabled {
					t.Fatalf("confirmation frame did not immediately latch disabled state: %+v", info)
				}
				if reduced {
					if tt.FramePending() {
						t.Fatal("reduced-motion confirmation kept scheduling settle frames")
					}
					tt.Release(x, y)
					return
				}
				prev := bytes.Clone(tt.Image().Pix)
				changes := 0
				for range 6 {
					tt.Advance(time.Second / 60)
					if !bytes.Equal(prev, tt.Image().Pix) {
						changes++
						copy(prev, tt.Image().Pix)
					}
				}
				if changes < 3 {
					t.Fatalf("pointer confirm settle painted only %d changing frames, want smooth exhale", changes)
				}
				tt.Release(x, y)
				tt.Advance(350 * time.Millisecond)
				if tt.FramePending() {
					t.Fatal("pointer confirm settle did not stop scheduling frames")
				}

				// Rearm and confirm via keyboard (no pointer press-scale spring):
				// verify confirm settle paints strictly via repaintParts with zero
				// view rebuilds and stops scheduling frames cleanly.
				confirmed = false
				tt.Move(0, 0)
				tt.Frame()
				tt.Key(0, ui.KeyTab)
				tt.KeyDown(ui.KeySpace)
				tt.Advance(600 * time.Millisecond)
				if !confirmed || calls != 2 {
					t.Fatalf("keyboard confirm failed: confirmed=%v calls=%d", confirmed, calls)
				}
				settleBuilds := builds
				prev = bytes.Clone(tt.Image().Pix)
				changes = 0
				for range 6 {
					tt.Advance(time.Second / 60)
					if !bytes.Equal(prev, tt.Image().Pix) {
						changes++
						copy(prev, tt.Image().Pix)
					}
				}
				if changes < 3 {
					t.Fatalf("keyboard confirm settle painted only %d changing frames, want smooth exhale", changes)
				}
				if builds != settleBuilds {
					t.Fatalf("keyboard confirm settle rebuilt view: %d -> %d", settleBuilds, builds)
				}
				tt.KeyUp(ui.KeySpace)
				tt.Advance(350 * time.Millisecond)
				if tt.FramePending() {
					t.Fatal("keyboard confirm settle did not stop scheduling frames")
				}
			})
		}
	}
}

func TestUndoButtonSmoothstepMeniscusContinuityAcrossThemes(t *testing.T) {
	configs := []struct {
		name     string
		size     button.Size
		variant  button.Variant
		iconOnly bool
	}{
		{"small-quiet-icon", button.Small, button.Quiet, true},
		{"medium-neutral-text", button.Medium, button.Neutral, false},
	}
	for _, cfg := range configs {
		for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
			t.Run(fmt.Sprintf("%s/%s", cfg.name, mode), func(t *testing.T) {
				a := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
				tok := theme.TokensForAppearance(a)
				var state button.UndoButtonState
				tt := ui.NewTester(func(c *ui.Context) {
					c.SetTheme(a.Theme)
					ui.Column(c).Fill().Padding(20).Background(tok.Surface.Canvas).Children(func() {
						button.UndoButton(c, &state, "Archive", button.UndoButtonOptions{
							Style:    button.Style{Size: cfg.size, Variant: cfg.variant, IconOnly: cfg.iconOnly},
							Icon:     icons.Archive(),
							OnCommit: func(uint64) { t.Fatal("canceled undo committed") },
						})
					})
				}, 320, 120)
				tt.SetLocale("en")
				r, ok := tt.Find("Archive")
				if !ok {
					t.Fatal("missing undo button")
				}
				if err := tt.Click("Archive"); err != nil {
					t.Fatal(err)
				}
				// Move pointer off so hover does not perturb reservoir colors,
				// and advance to exact 50% (1250ms of 2500ms).
				tt.Move(0, 0)
				tt.Advance(1250 * time.Millisecond)

				img := tt.Image()
				// Sample a vertical column inside the button well clear of the
				// centered icon and rounded corners.
				probeX := int(r.X + 4)
				yStart, yEnd := int(r.Y+3), int(r.Y+r.H-4)
				topPx := img.RGBAAt(probeX, yStart)
				botPx := img.RGBAAt(probeX, yEnd)
				topLum := theme.RelativeLuminance(ui.RGB(topPx.R, topPx.G, topPx.B))
				botLum := theme.RelativeLuminance(ui.RGB(botPx.R, botPx.G, botPx.B))
				if topPx == botPx {
					t.Fatalf("undo reservoir showed no vertical fill difference at 50%% (%v)", topPx)
				}
				increasing := botLum > topLum
				distinctMid := map[ui.Color]struct{}{}
				prevLum := topLum
				const eps = 0.002
				for y := yStart; y <= yEnd; y++ {
					p := img.RGBAAt(probeX, y)
					c := ui.RGB(p.R, p.G, p.B)
					lum := theme.RelativeLuminance(c)
					if increasing && lum < prevLum-eps {
						t.Fatalf("non-monotonic meniscus luminance dip at y=%d: %.4f -> %.4f (seam artifact)", y, prevLum, lum)
					}
					if !increasing && lum > prevLum+eps {
						t.Fatalf("non-monotonic meniscus luminance spike at y=%d: %.4f -> %.4f (seam artifact)", y, prevLum, lum)
					}
					prevLum = lum
					if p != topPx && p != botPx {
						distinctMid[c] = struct{}{}
					}
				}
				if len(distinctMid) < 3 {
					t.Fatalf("smoothstep meniscus had only %d intermediate rows between top (%v) and bottom (%v), want >= 3", len(distinctMid), topPx, botPx)
				}

				// Cancel and move pointer away: drain + well fade must settle cleanly.
				if err := tt.Click("Undo Archive"); err != nil {
					t.Fatal(err)
				}
				tt.Move(0, 0)
				tt.Advance(450 * time.Millisecond)
				if state.Phase() != button.UndoIdle || tt.FramePending() {
					t.Fatalf("unhovered cancel drain did not settle cleanly: phase=%v pending=%v", state.Phase(), tt.FramePending())
				}
			})
		}
	}
}
