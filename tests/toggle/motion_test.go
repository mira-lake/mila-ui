package toggle_test

import (
	"bytes"
	"fmt"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/toggle"
)

func TestSwitchPressSwellAndSpringSettlePreserveLayout(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(fmt.Sprint(mode), func(t *testing.T) {
			on := ui.NewSignal(false)
			h := testkit.New(t, func() {
				tokens := theme.TokensOf()
				ui.Column().Style(
					s.Width(s.Fill),
					s.Height(s.Fill),
					s.Padding(20),
					s.Dynamic(func() s.Attr { return s.Background(tokens.Get().Surface.Canvas) }),
				).Children(func() {
					toggle.Switch(on, toggle.SwitchOptions{Label: prop.Str("Tactile")})
				})
			}, testkit.WithSize(160, 96), testkit.WithMode(mode))

			rest := switchAccess(t, h, "Tactile")
			restImg := bytes.Clone(h.Image().Pix)

			// Press and hold without dragging: thumb stretches/swells visibly while layout stays fixed.
			pt := ui.Point{X: rest.Bounds.X + 12, Y: rest.Bounds.Y + rest.Bounds.H/2}
			h.Press(pt, 0)
			h.AssertBudget("press swell", testkit.Budget{Made: testkit.Zero, Measured: testkit.Zero}, func() {
				h.Advance(90 * time.Millisecond)
			})

			pressed := switchAccess(t, h, "Tactile")
			if pressed.Bounds != rest.Bounds {
				t.Fatalf("press altered layout bounds: %+v -> %+v", rest.Bounds, pressed.Bounds)
			}
			if bytes.Equal(restImg, h.Image().Pix) {
				t.Fatalf("mode %s press produced no visible thumb swell/stretch", mode)
			}

			// Release on the switch commits toggle cleanly once and settles with zero pending frames.
			h.Release(pt)
			if !on.Peek() {
				t.Fatalf("mode %s press-release did not toggle", mode)
			}
			h.Advance(time.Second)
			if testkit.MotionPending(h) {
				t.Fatalf("mode %s switch kept requesting frames after settle", mode)
			}
		})
	}
}

func TestSwitchDragAcrossMidpointCommitsOnceInsideAndOutside(t *testing.T) {
	for _, releaseOutside := range []bool{false, true} {
		t.Run(fmt.Sprintf("outside=%t", releaseOutside), func(t *testing.T) {
			on := ui.NewSignal(false)
			changes := 0
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24)).Children(func() {
					toggle.Switch(on, toggle.SwitchOptions{Label: prop.Str("Power")}).OnChange(func() { changes++ })
				})
			}, testkit.WithSize(200, 96))

			r := switchAccess(t, h, "Power").Bounds
			startX, y := r.X+12, r.Y+r.H/2
			endX := r.X + 34
			if releaseOutside {
				endX = r.X + r.W + 40
			}

			// Drag OFF -> ON past midpoint.
			h.Press(ui.Point{X: startX, Y: y}, 0)
			h.MoveTo(ui.Point{X: startX + 12, Y: y})
			h.Advance(40 * time.Millisecond)
			if on.Peek() || changes != 0 {
				t.Fatalf("drag mutated or notified before release: on=%v changes=%d", on.Peek(), changes)
			}
			h.MoveTo(ui.Point{X: endX, Y: y})
			h.Release(ui.Point{X: endX, Y: y})
			if !on.Peek() || changes != 1 || !switchAccess(t, h, "Power").Checked {
				t.Fatalf("drag OFF->ON failed: on=%v changes=%d checked=%v", on.Peek(), changes, switchAccess(t, h, "Power").Checked)
			}
			h.Advance(time.Second)

			// Drag ON -> OFF past midpoint.
			onStartX := r.X + 32
			onEndX := r.X + 8
			if releaseOutside {
				onEndX = r.X - 18
			}
			h.Press(ui.Point{X: onStartX, Y: y}, 0)
			h.MoveTo(ui.Point{X: onEndX, Y: y})
			h.Release(ui.Point{X: onEndX, Y: y})
			if on.Peek() || changes != 2 || switchAccess(t, h, "Power").Checked {
				t.Fatalf("drag ON->OFF failed: on=%v changes=%d checked=%v", on.Peek(), changes, switchAccess(t, h, "Power").Checked)
			}
		})
	}
}

func TestSwitchDragBelowMidpointOrReturnedCancelsWithoutChange(t *testing.T) {
	on := ui.NewSignal(false)
	changes := 0
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24)).Children(func() {
			toggle.Switch(on, toggle.SwitchOptions{Label: prop.Str("Cancel")}).OnChange(func() { changes++ })
		})
	}, testkit.WithSize(200, 96))

	r := switchAccess(t, h, "Cancel").Bounds
	x, y := r.X+12, r.Y+r.H/2
	restImg := bytes.Clone(h.Image().Pix)

	// Case 1: drag past 4-DIP deadzone (+7 DIP = 35% < 50%) and release inside.
	h.Press(ui.Point{X: x, Y: y}, 0)
	h.MoveTo(ui.Point{X: x + 7, Y: y})
	h.Advance(40 * time.Millisecond)
	h.Release(ui.Point{X: x + 7, Y: y})
	if on.Peek() || changes != 0 {
		t.Fatalf("sub-midpoint drag toggled or notified: on=%v changes=%d", on.Peek(), changes)
	}
	h.Advance(time.Second)

	// Case 2: drag past midpoint (+18 DIP = 90%), then drag back to +5 DIP (25%) and release inside.
	h.Press(ui.Point{X: x, Y: y}, 0)
	h.MoveTo(ui.Point{X: x + 18, Y: y})
	h.Advance(30 * time.Millisecond)
	h.MoveTo(ui.Point{X: x + 5, Y: y})
	h.Advance(30 * time.Millisecond)
	h.Release(ui.Point{X: x + 5, Y: y})
	if on.Peek() || changes != 0 {
		t.Fatalf("returned drag toggled or notified: on=%v changes=%d", on.Peek(), changes)
	}
	h.MoveTo(ui.Point{X: 180, Y: 80})
	h.Advance(time.Second)
	if !bytes.Equal(restImg, h.Image().Pix) {
		t.Fatal("reverted drag did not spring cleanly back to rest")
	}
}

func TestSwitchDragWorksInRTLAndSwitchRowRestrictsDragToTrack(t *testing.T) {
	// RTL drag: OFF is on the right, ON is on the left.
	rtlOn := ui.NewSignal(false)
	rtlChanges := 0
	hRTL := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24)).Children(func() {
			toggle.Switch(rtlOn, toggle.SwitchOptions{Label: prop.Str("RTL")}).OnChange(func() { rtlChanges++ })
		})
	}, testkit.WithSize(200, 96))
	hRTL.SetDirection(ui.RightToLeft)
	rr := switchAccess(t, hRTL, "RTL").Bounds
	hRTL.Press(ui.Point{X: rr.X + rr.W - 12, Y: rr.Y + rr.H/2}, 0)
	hRTL.MoveTo(ui.Point{X: rr.X + 8, Y: rr.Y + rr.H/2})
	hRTL.Release(ui.Point{X: rr.X + 8, Y: rr.Y + rr.H/2})
	if !rtlOn.Peek() || rtlChanges != 1 {
		t.Fatalf("RTL drag right-to-left did not toggle once: on=%v changes=%d", rtlOn.Peek(), rtlChanges)
	}

	// SwitchRow: dragging across label text does not engage thumb drag; dragging track commits once.
	rowOn := ui.NewSignal(false)
	rowChanges := 0
	hRow := testkit.New(t, func() {
		ui.Column().Style(s.Width(300), s.Padding(16)).Children(func() {
			toggle.SwitchRow(rowOn, toggle.SwitchRowOptions{
				Title:       prop.Str("Sync settings"),
				Description: prop.Str("Keep configuration synchronized."),
			}).OnChange(func() { rowChanges++ })
		})
	}, testkit.WithSize(340, 120))

	row := switchAccess(t, hRow, "Sync settings").Bounds
	hRow.Press(ui.Point{X: row.X + 20, Y: row.Y + 18}, 0)
	hRow.MoveTo(ui.Point{X: row.X + 70, Y: row.Y + 18})
	hRow.Advance(40 * time.Millisecond)
	if rowOn.Peek() || rowChanges != 0 {
		t.Fatalf("dragging over SwitchRow label mutated state: on=%v changes=%d", rowOn.Peek(), rowChanges)
	}
	hRow.MoveTo(ui.Point{X: row.X + 70, Y: row.Y + 90})
	hRow.Release(ui.Point{X: row.X + 70, Y: row.Y + 90})
	if rowOn.Peek() || rowChanges != 0 {
		t.Fatalf("cancelled drag over SwitchRow label toggled switch: on=%v changes=%d", rowOn.Peek(), rowChanges)
	}

	// Dragging across the track at the end of SwitchRow commits once.
	trackStartX := row.X + row.W - 34
	trackEndX := row.X + row.W - 8
	trackY := row.Y + 18
	hRow.Press(ui.Point{X: trackStartX, Y: trackY}, 0)
	hRow.MoveTo(ui.Point{X: trackEndX, Y: trackY})
	hRow.Release(ui.Point{X: trackEndX, Y: trackY})
	if !rowOn.Peek() || rowChanges != 1 {
		t.Fatalf("dragging SwitchRow track did not commit once: on=%v changes=%d", rowOn.Peek(), rowChanges)
	}

	// Dragging SwitchRow track less than half reverts cleanly with zero extra OnChange.
	hRow.Press(ui.Point{X: trackEndX, Y: trackY}, 0)
	hRow.MoveTo(ui.Point{X: trackEndX - 7, Y: trackY})
	hRow.Release(ui.Point{X: trackEndX - 7, Y: trackY})
	if !rowOn.Peek() || rowChanges != 1 {
		t.Fatalf("sub-midpoint SwitchRow track drag changed state: on=%v changes=%d", rowOn.Peek(), rowChanges)
	}
}

func TestSwitchBusyDisabledLockDragAndReduceMotionKeepsDragFunctional(t *testing.T) {
	for _, kind := range []string{"busy", "disabled"} {
		on := ui.NewSignal(false)
		changes := 0
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20)).Children(func() {
				sw := toggle.Switch(on, toggle.SwitchOptions{
					Label: prop.Str("Locked"),
					Busy:  prop.Flag(kind == "busy"),
				}).OnChange(func() { changes++ })
				if kind == "disabled" {
					sw.Disabled(true)
				}
			})
		}, testkit.WithSize(160, 96))
		r := switchAccess(t, h, "Locked").Bounds
		h.Press(ui.Point{X: r.X + 12, Y: r.Y + r.H/2}, 0)
		h.MoveTo(ui.Point{X: r.X + 36, Y: r.Y + r.H/2})
		h.Release(ui.Point{X: r.X + 36, Y: r.Y + r.H/2})
		if on.Peek() || changes != 0 {
			t.Fatalf("%s switch allowed drag commit: on=%v changes=%d", kind, on.Peek(), changes)
		}
	}

	// ReduceMotion preserves drag-to-toggle while snapping with zero lingering frames.
	on := ui.NewSignal(false)
	changes := 0
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20)).Children(func() {
			toggle.Switch(on, toggle.SwitchOptions{Label: prop.Str("Instant")}).OnChange(func() { changes++ })
		})
	}, testkit.WithSize(160, 96), testkit.WithReduceMotion(true))
	r := switchAccess(t, h, "Instant").Bounds
	h.Press(ui.Point{X: r.X + 12, Y: r.Y + r.H/2}, 0)
	h.MoveTo(ui.Point{X: r.X + 34, Y: r.Y + r.H/2})
	h.Release(ui.Point{X: r.X + 34, Y: r.Y + r.H/2})
	if !on.Peek() || changes != 1 || testkit.MotionPending(h) {
		t.Fatalf("ReduceMotion drag: on=%v changes=%d pending=%v", on.Peek(), changes, testkit.MotionPending(h))
	}
}

func TestSwitchDragSourceSwapAndHostMutationAbortUntilRelease(t *testing.T) {
	// Case A: remounting onto a different signal mid-drag aborts the press cleanly.
	a := ui.NewSignal(false)
	b := ui.NewSignal(false)
	target := ui.NewSignal(a)
	changes := 0
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24)).Children(func() {
			ui.DynamicOn(target.Get, func(sig *ui.Signal[bool]) {
				toggle.Switch(sig, toggle.SwitchOptions{
					Label: prop.Str("Swap"),
				}).OnChange(func() { changes++ })
			})
		})
	}, testkit.WithSize(200, 96))

	r := switchAccess(t, h, "Swap").Bounds
	startX, y := r.X+12, r.Y+r.H/2
	h.Press(ui.Point{X: startX, Y: y}, 0)
	h.MoveTo(ui.Point{X: startX + 7, Y: y})
	target.Set(b)
	h.Frame()
	h.MoveTo(ui.Point{X: startX + 27, Y: y})
	h.Release(ui.Point{X: startX + 27, Y: y})
	if a.Peek() || b.Peek() || changes != 0 {
		t.Fatalf("source swap mid-drag mutated target: a=%v b=%v changes=%d", a.Peek(), b.Peek(), changes)
	}

	// A fresh drag after release must work normally on the new binding.
	h.Press(ui.Point{X: startX, Y: y}, 0)
	h.MoveTo(ui.Point{X: startX + 27, Y: y})
	h.Release(ui.Point{X: startX + 27, Y: y})
	if a.Peek() || !b.Peek() || changes != 1 {
		t.Fatalf("fresh drag after swap failed: a=%v b=%v changes=%d", a.Peek(), b.Peek(), changes)
	}

	// Case B: host mutating the bound value mid-drag must not be overwritten on release.
	cVal := ui.NewSignal(false)
	cChanges := 0
	hMut := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24)).Children(func() {
			toggle.Switch(cVal, toggle.SwitchOptions{Label: prop.Str("HostMut")}).OnChange(func() { cChanges++ })
		})
	}, testkit.WithSize(200, 96))
	rm := switchAccess(t, hMut, "HostMut").Bounds
	mx, my := rm.X+12, rm.Y+rm.H/2
	hMut.Press(ui.Point{X: mx, Y: my}, 0)
	hMut.MoveTo(ui.Point{X: mx + 7, Y: my})
	cVal.Set(true)
	hMut.Frame()
	hMut.Release(ui.Point{X: mx + 7, Y: my})
	if !cVal.Peek() || cChanges != 0 {
		t.Fatalf("release overwrote host mid-drag mutation: val=%v changes=%d", cVal.Peek(), cChanges)
	}
}

func TestSwitchDragLateDisabledDoesNotMutateOrNotify(t *testing.T) {
	for _, kind := range []string{"chained", "late ancestor"} {
		t.Run(kind, func(t *testing.T) {
			on := ui.NewSignal(false)
			late := ui.NewSignal(false)
			changes := 0
			h := testkit.New(t, func() {
				box := ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24))
				box.Children(func() {
					sw := toggle.Switch(on, toggle.SwitchOptions{Label: prop.Str("LateDisable")})
					if kind == "chained" {
						sw.Disabled(late)
					}
					sw.OnChange(func() { changes++ })
				})
				if kind == "late ancestor" {
					box.Disabled(late)
				}
			}, testkit.WithSize(200, 96))

			r := switchAccess(t, h, "LateDisable").Bounds
			x, y := r.X+12, r.Y+r.H/2
			h.Press(ui.Point{X: x, Y: y}, 0)
			h.MoveTo(ui.Point{X: x + 28, Y: y})
			late.Set(true)
			h.Release(ui.Point{X: x + 28, Y: y})
			if on.Peek() || changes != 0 {
				t.Fatalf("%s late disabled mutated or notified: on=%v changes=%d", kind, on.Peek(), changes)
			}
			h.Frame()
			h.Advance(200 * time.Millisecond)
			if testkit.MotionPending(h) {
				t.Fatalf("%s late disabled switch kept requesting frames", kind)
			}
		})
	}
}

func TestSwitchDragAbortsWhenMovedOffscreen(t *testing.T) {
	on := ui.NewSignal(false)
	changes := 0
	left := ui.NewSignal[float32](0)
	h := testkit.New(t, func() {
		ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			toggle.Switch(on, toggle.SwitchOptions{Label: prop.Str("Offscreen")}).
				Style(
					s.Position(s.Absolute),
					s.Top(20),
					s.Dynamic(func() s.Attr { return s.Left(left.Get()) }),
				).
				OnChange(func() { changes++ })
		})
	}, testkit.WithSize(200, 96))

	r := switchAccess(t, h, "Offscreen").Bounds
	x, y := r.X+12, r.Y+r.H/2
	h.Press(ui.Point{X: x, Y: y}, 0)
	h.MoveTo(ui.Point{X: x + 28, Y: y})
	left.Set(320)
	h.Frame()
	h.Frame()
	h.Release(ui.Point{X: x + 28, Y: y})
	if on.Peek() || changes != 0 {
		t.Fatalf("offscreen switch committed drag on release: on=%v changes=%d", on.Peek(), changes)
	}
}

func TestSwitchRepeatedRemountStaysFunctionalAndIdle(t *testing.T) {
	on := ui.NewSignal(false)
	changes := 0
	generation := ui.NewSignal(0)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(300), s.Padding(16), s.Gap(8)).Children(func() {
			ui.DynamicOn(generation.Get, func(_ int) {
				toggle.Switch(on, toggle.SwitchOptions{Label: prop.Str("Plain")})
				toggle.SwitchRow(on, toggle.SwitchRowOptions{
					Title: prop.Str("RowSetting"),
				}).OnChange(func() { changes++ })
			})
		})
	}, testkit.WithSize(340, 160))

	for i := 1; i <= 30; i++ {
		generation.Set(i)
		h.Frame()
	}
	row := switchAccess(t, h, "RowSetting").Bounds
	h.Press(ui.Point{X: row.X + row.W - 34, Y: row.Y + 18}, 0)
	h.MoveTo(ui.Point{X: row.X + row.W - 8, Y: row.Y + 18})
	h.Release(ui.Point{X: row.X + row.W - 8, Y: row.Y + 18})
	if !on.Peek() || changes != 1 {
		t.Fatalf("remounted SwitchRow track drag failed: on=%v changes=%d", on.Peek(), changes)
	}
	h.Advance(time.Second)
	if testkit.MotionPending(h) {
		t.Fatal("remounted switches kept requesting frames after settle")
	}
}
