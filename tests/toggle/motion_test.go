package toggle_test

import (
	"bytes"
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/toggle"
)

func TestSwitchPressSwellAndSpringSettlePreserveLayout(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(fmt.Sprint(mode), func(t *testing.T) {
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
			tok := app.Tokens()
			on := false
			tt := ui.NewTester(func(c *ui.Context) {
				theme.Adopt(c, app)
				ui.Column(c).Fill().Padding(20).Background(tok.Surface.Canvas).Children(func() {
					toggle.Switch(c.Key("sw"), &on, toggle.SwitchOptions{Label: "Tactile"})
				})
			}, 160, 96)

			rest := switchAccess(t, tt, "Tactile")
			restImg := bytes.Clone(tt.Image().Pix)

			// Press and hold without dragging: thumb stretches/swells visibly while layout stays fixed.
			x, y := rest.Bounds.X+12, rest.Bounds.Y+rest.Bounds.H/2
			tt.Press(x, y)
			tt.Advance(90 * time.Millisecond)

			pressed := switchAccess(t, tt, "Tactile")
			if pressed.Bounds != rest.Bounds {
				t.Fatalf("press altered layout bounds: %+v -> %+v", rest.Bounds, pressed.Bounds)
			}
			if bytes.Equal(restImg, tt.Image().Pix) {
				t.Fatalf("mode %s press produced no visible thumb swell/stretch", mode)
			}

			// Release on the switch commits toggle cleanly once and settles with zero pending frames.
			tt.Release(x, y)
			if !on {
				t.Fatalf("mode %s press-release did not toggle", mode)
			}
			tt.Advance(time.Second)
			if tt.FramePending() {
				t.Fatalf("mode %s switch kept requesting frames after settle", mode)
			}
		})
	}
}

func TestSwitchDragAcrossMidpointCommitsOnceInsideAndOutside(t *testing.T) {
	for _, releaseOutside := range []bool{false, true} {
		t.Run(fmt.Sprintf("outside=%t", releaseOutside), func(t *testing.T) {
			on := false
			changes := 0
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Column(c).Fill().Padding(24).Children(func() {
					toggle.Switch(c.Key("sw"), &on, toggle.SwitchOptions{Label: "Power"}).OnChange(func() { changes++ })
				})
			}, 200, 96)

			r := switchAccess(t, tt, "Power").Bounds
			startX, y := r.X+12, r.Y+r.H/2
			endX := r.X + 34
			if releaseOutside {
				endX = r.X + r.W + 40
			}

			// Drag OFF -> ON past midpoint.
			tt.Press(startX, y)
			tt.Move(startX+12, y)
			tt.Advance(40 * time.Millisecond)
			if on || changes != 0 {
				t.Fatalf("drag mutated or notified before release: on=%v changes=%d", on, changes)
			}
			tt.Move(endX, y)
			tt.Release(endX, y)
			if !on || changes != 1 || !switchAccess(t, tt, "Power").Checked {
				t.Fatalf("drag OFF->ON failed: on=%v changes=%d checked=%v", on, changes, switchAccess(t, tt, "Power").Checked)
			}
			tt.Advance(time.Second)

			// Drag ON -> OFF past midpoint.
			onStartX := r.X + 32
			onEndX := r.X + 8
			if releaseOutside {
				onEndX = r.X - 18
			}
			tt.Press(onStartX, y)
			tt.Move(onEndX, y)
			tt.Release(onEndX, y)
			if on || changes != 2 || switchAccess(t, tt, "Power").Checked {
				t.Fatalf("drag ON->OFF failed: on=%v changes=%d checked=%v", on, changes, switchAccess(t, tt, "Power").Checked)
			}
		})
	}
}

func TestSwitchDragBelowMidpointOrReturnedCancelsWithoutChange(t *testing.T) {
	on := false
	changes := 0
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Padding(24).Children(func() {
			toggle.Switch(c.Key("sw"), &on, toggle.SwitchOptions{Label: "Cancel"}).OnChange(func() { changes++ })
		})
	}, 200, 96)

	r := switchAccess(t, tt, "Cancel").Bounds
	x, y := r.X+12, r.Y+r.H/2
	restImg := bytes.Clone(tt.Image().Pix)

	// Case 1: drag past 4-DIP deadzone (+7 DIP = 35% < 50%) and release inside.
	tt.Press(x, y)
	tt.Move(x+7, y)
	tt.Advance(40 * time.Millisecond)
	tt.Release(x+7, y)
	if on || changes != 0 {
		t.Fatalf("sub-midpoint drag toggled or notified: on=%v changes=%d", on, changes)
	}
	tt.Advance(time.Second)

	// Case 2: drag past midpoint (+18 DIP = 90%), then drag back to +5 DIP (25%) and release inside.
	tt.Press(x, y)
	tt.Move(x+18, y)
	tt.Advance(30 * time.Millisecond)
	tt.Move(x+5, y)
	tt.Advance(30 * time.Millisecond)
	tt.Release(x+5, y)
	if on || changes != 0 {
		t.Fatalf("returned drag toggled or notified: on=%v changes=%d", on, changes)
	}
	tt.Move(180, 80)
	tt.Advance(time.Second)
	if !bytes.Equal(restImg, tt.Image().Pix) {
		t.Fatal("reverted drag did not spring cleanly back to rest")
	}
}

func TestSwitchDragWorksInRTLAndSwitchRowRestrictsDragToTrack(t *testing.T) {
	// RTL drag: OFF is on the right, ON is on the left.
	rtlOn := false
	rtlChanges := 0
	ttRTL := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Padding(24).Children(func() {
			toggle.Switch(c.Key("rtl"), &rtlOn, toggle.SwitchOptions{Label: "RTL"}).OnChange(func() { rtlChanges++ })
		})
	}, 200, 96)
	ttRTL.SetDirection(ui.RightToLeft)
	rr := switchAccess(t, ttRTL, "RTL").Bounds
	ttRTL.Press(rr.X+rr.W-12, rr.Y+rr.H/2)
	ttRTL.Move(rr.X+8, rr.Y+rr.H/2)
	ttRTL.Release(rr.X+8, rr.Y+rr.H/2)
	if !rtlOn || rtlChanges != 1 {
		t.Fatalf("RTL drag right-to-left did not toggle once: on=%v changes=%d", rtlOn, rtlChanges)
	}

	// SwitchRow: dragging across label text does not engage thumb drag; dragging track commits once.
	rowOn := false
	rowChanges := 0
	ttRow := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Width(300).Padding(16).Children(func() {
			toggle.SwitchRow(c.Key("row"), &rowOn, toggle.SwitchRowOptions{
				Title:       "Sync settings",
				Description: "Keep configuration synchronized.",
			}).OnChange(func() { rowChanges++ })
		})
	}, 340, 120)

	row := switchAccess(t, ttRow, "Sync settings").Bounds
	// Dragging across the SwitchRow label must NOT drag the thumb across the track,
	// and releasing off the label cancels cleanly without toggling.
	ttRow.Press(row.X+20, row.Y+18)
	ttRow.Move(row.X+70, row.Y+18)
	ttRow.Advance(40 * time.Millisecond)
	if rowOn || rowChanges != 0 {
		t.Fatalf("dragging over SwitchRow label mutated state: on=%v changes=%d", rowOn, rowChanges)
	}
	ttRow.Move(row.X+70, row.Y+90)
	ttRow.Release(row.X+70, row.Y+90)
	if rowOn || rowChanges != 0 {
		t.Fatalf("cancelled drag over SwitchRow label toggled switch: on=%v changes=%d", rowOn, rowChanges)
	}

	// Dragging across the track at the end of SwitchRow commits once.
	trackStartX := row.X + row.W - 34
	trackEndX := row.X + row.W - 8
	trackY := row.Y + 18
	ttRow.Press(trackStartX, trackY)
	ttRow.Move(trackEndX, trackY)
	ttRow.Release(trackEndX, trackY)
	if !rowOn || rowChanges != 1 {
		t.Fatalf("dragging SwitchRow track did not commit once: on=%v changes=%d", rowOn, rowChanges)
	}

	// Dragging SwitchRow track less than half reverts cleanly with zero extra OnChange.
	ttRow.Press(trackEndX, trackY)
	ttRow.Move(trackEndX-7, trackY)
	ttRow.Release(trackEndX-7, trackY)
	if !rowOn || rowChanges != 1 {
		t.Fatalf("sub-midpoint SwitchRow track drag changed state: on=%v changes=%d", rowOn, rowChanges)
	}
}

func TestSwitchBusyDisabledLockDragAndReduceMotionKeepsDragFunctional(t *testing.T) {
	// Busy / Disabled lock drag completely.
	for _, kind := range []string{"busy", "disabled"} {
		on := false
		changes := 0
		tt := ui.NewTester(func(c *ui.Context) {
			ui.Column(c).Fill().Padding(20).Children(func() {
				toggle.Switch(c.Key("sw"), &on, toggle.SwitchOptions{
					Label:    "Locked",
					Busy:     kind == "busy",
					Disabled: kind == "disabled",
				}).OnChange(func() { changes++ })
			})
		}, 160, 96)
		r := switchAccess(t, tt, "Locked").Bounds
		tt.Press(r.X+12, r.Y+r.H/2)
		tt.Move(r.X+36, r.Y+r.H/2)
		tt.Release(r.X+36, r.Y+r.H/2)
		if on || changes != 0 {
			t.Fatalf("%s switch allowed drag commit: on=%v changes=%d", kind, on, changes)
		}
	}

	// ReduceMotion preserves drag-to-toggle while snapping with zero lingering frames.
	on := false
	changes := 0
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Padding(20).Children(func() {
			toggle.Switch(c.Key("rm"), &on, toggle.SwitchOptions{Label: "Instant", ReduceMotion: true}).OnChange(func() { changes++ })
		})
	}, 160, 96)
	r := switchAccess(t, tt, "Instant").Bounds
	tt.Press(r.X+12, r.Y+r.H/2)
	tt.Move(r.X+34, r.Y+r.H/2)
	tt.Release(r.X+34, r.Y+r.H/2)
	if !on || changes != 1 || tt.FramePending() {
		t.Fatalf("ReduceMotion drag: on=%v changes=%d pending=%v", on, changes, tt.FramePending())
	}
}

func TestSwitchDragSourceSwapAndHostMutationAbortUntilRelease(t *testing.T) {
	// Case A: swapping the bound pointer mid-drag must abort the entire press
	// until release so continuing to drag cannot mutate the new binding.
	a, b := false, false
	target := &a
	changes := 0
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Padding(24).Children(func() {
			toggle.Switch(c.Key("sw"), target, toggle.SwitchOptions{Label: "Swap"}).OnChange(func() { changes++ })
		})
	}, 200, 96)

	r := switchAccess(t, tt, "Swap").Bounds
	startX, y := r.X+12, r.Y+r.H/2
	tt.Press(startX, y)
	tt.Move(startX+7, y)
	target = &b
	tt.Frame()
	tt.Move(startX+27, y)
	tt.Release(startX+27, y)
	if a || b || changes != 0 {
		t.Fatalf("source swap mid-drag mutated target: a=%v b=%v changes=%d", a, b, changes)
	}

	// A fresh drag after release must work normally on the new binding.
	tt.Press(startX, y)
	tt.Move(startX+27, y)
	tt.Release(startX+27, y)
	if a || !b || changes != 1 {
		t.Fatalf("fresh drag after swap failed: a=%v b=%v changes=%d", a, b, changes)
	}

	// Case B: host mutating the bound value mid-drag must not be overwritten on release.
	cVal := false
	cChanges := 0
	ttMut := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Padding(24).Children(func() {
			toggle.Switch(c.Key("sw"), &cVal, toggle.SwitchOptions{Label: "HostMut"}).OnChange(func() { cChanges++ })
		})
	}, 200, 96)
	rm := switchAccess(t, ttMut, "HostMut").Bounds
	mx, my := rm.X+12, rm.Y+rm.H/2
	ttMut.Press(mx, my)
	ttMut.Move(mx+7, my)
	cVal = true
	ttMut.Frame()
	ttMut.Release(mx+7, my)
	if !cVal || cChanges != 0 {
		t.Fatalf("release overwrote host mid-drag mutation: val=%v changes=%d", cVal, cChanges)
	}
}

func TestSwitchDragLateDisabledDoesNotMutateOrNotify(t *testing.T) {
	for _, kind := range []string{"chained", "late ancestor"} {
		t.Run(kind, func(t *testing.T) {
			on := false
			late := false
			changes := 0
			tt := ui.NewTester(func(c *ui.Context) {
				box := ui.Column(c).Fill().Padding(24)
				box.Children(func() {
					sw := toggle.Switch(c.Key("sw"), &on, toggle.SwitchOptions{Label: "LateDisable"})
					if kind == "chained" {
						sw.Disabled(late)
					}
					sw.OnChange(func() { changes++ })
				})
				if kind == "late ancestor" {
					box.Disabled(late)
				}
			}, 200, 96)

			r := switchAccess(t, tt, "LateDisable").Bounds
			x, y := r.X+12, r.Y+r.H/2
			tt.Press(x, y)
			tt.Move(x+28, y)
			late = true
			tt.Release(x+28, y)
			if on || changes != 0 {
				t.Fatalf("%s late disabled mutated or notified: on=%v changes=%d", kind, on, changes)
			}
			tt.Frame()
			tt.Advance(200 * time.Millisecond)
			if tt.FramePending() {
				t.Fatalf("%s late disabled switch kept requesting frames", kind)
			}
		})
	}
}

func TestSwitchDragAbortsWhenMovedOffscreen(t *testing.T) {
	on := false
	changes := 0
	var left float32
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Box(c).Fill().Children(func() {
			toggle.Switch(c.Key("sw"), &on, toggle.SwitchOptions{Label: "Offscreen"}).
				Absolute().Left(left).Top(20).
				OnChange(func() { changes++ })
		})
	}, 200, 96)

	r := switchAccess(t, tt, "Offscreen").Bounds
	x, y := r.X+12, r.Y+r.H/2
	tt.Press(x, y)
	tt.Move(x+28, y)
	left = 320
	tt.Frame()
	tt.Frame()
	tt.Release(x+28, y)
	if on || changes != 0 {
		t.Fatalf("offscreen switch committed drag on release: on=%v changes=%d", on, changes)
	}
}

func TestSwitchRepeatedRemountStaysFunctionalAndIdle(t *testing.T) {
	on := false
	changes := 0
	generation := 0
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Width(300).Padding(16).Gap(8).Children(func() {
			toggle.Switch(c.Key(fmt.Sprintf("sw-%d", generation)), &on, toggle.SwitchOptions{Label: "Plain"})
			toggle.SwitchRow(c.Key(fmt.Sprintf("row-%d", generation)), &on, toggle.SwitchRowOptions{
				Title: "RowSetting",
			}).OnChange(func() { changes++ })
		})
	}, 340, 160)

	for i := 1; i <= 30; i++ {
		generation = i
		tt.Frame()
	}
	row := switchAccess(t, tt, "RowSetting").Bounds
	tt.Press(row.X+row.W-34, row.Y+18)
	tt.Move(row.X+row.W-8, row.Y+18)
	tt.Release(row.X+row.W-8, row.Y+18)
	if !on || changes != 1 {
		t.Fatalf("remounted SwitchRow track drag failed: on=%v changes=%d", on, changes)
	}
	tt.Advance(time.Second)
	if tt.FramePending() {
		t.Fatal("remounted switches kept requesting frames after settle")
	}
}
