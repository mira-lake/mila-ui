package slideconfirm_test

import (
	"bytes"
	"fmt"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/slideconfirm"
)

func TestSlideConfirmReturnedSliderFocus(t *testing.T) {
	done, busy := ui.NewSignal(false), ui.NewSignal(false)
	var slider, next ui.Element
	var enters, leaves, hovers, inputs, draws int
	tt := testkit.New(t, func() {
		ui.Column().Children(func() {
			slider = slideconfirm.Confirm(done, "Deploy", slideconfirm.Options{
				Busy: busy.Get,
			}).Style(s.Width(260), s.Translate(8, 0)).OnFocus(func(in bool) {
				if in {
					enters++
				} else {
					leaves++
				}
			}).OnHover(func(bool) { hovers++ }).ObserveInput(func(ui.InputEvent) {
				inputs++
			}).Draw(func(*ui.Painter, ui.Rect) { draws++ })
			next = ui.Button("Other")
		})
	}, testkit.WithSize(360, 140))
	check := func(phase string, focused bool) {
		t.Helper()
		info := tt.MustAccessByRole(ui.RoleSlider, "Deploy")
		if info.Bounds.W != 260 || info.Bounds.X != 8 || slider.Bounds() != info.Bounds {
			t.Fatalf("%s: returned element bounds %+v, slider bounds %+v", phase, slider.Bounds(), info.Bounds)
		}
		if ui.Untrack(slider.Focused) != focused || info.Focused != focused {
			t.Fatalf("%s: returned element focused=%t, slider focused=%t", phase, ui.Untrack(slider.Focused), info.Focused)
		}
	}
	tt.Key(0, ui.KeyTab)
	check("Tab", true)
	tt.Key(0, ui.KeyEnd)
	next.Focus()
	tt.Frame()
	check("blur", false)
	slider.Focus()
	tt.Frame()
	check("Focus", true)
	tt.Key(0, ui.KeyEnter)
	if done.Peek() || enters != 2 || leaves != 1 {
		t.Fatalf("focus cycle committed=%t enters=%d leaves=%d", done.Peek(), enters, leaves)
	}
	busy.Set(true)
	tt.Frame()
	busy.Set(false)
	tt.Frame()
	check("unlocked", false)
	start := slideHandleCenter(slider.Bounds(), false)
	tt.Press(start, 0)
	check("pointer", true)
	tt.Release(start)
	if enters != 3 || leaves != 2 || hovers == 0 || inputs == 0 || draws == 0 {
		t.Fatalf("caller hooks: enters=%d leaves=%d hovers=%d inputs=%d draws=%d", enters, leaves, hovers, inputs, draws)
	}
}

func TestSlideConfirmCallerTabStop(t *testing.T) {
	busy, done := ui.NewSignal(false), ui.NewSignal(false)
	var slider, before ui.Element
	tt := testkit.New(t, func() {
		ui.Column().Children(func() {
			before = ui.Button("Before")
			slider = slideconfirm.Confirm(done, "Deploy", slideconfirm.Options{
				Busy: busy.Get,
			}).TabStop(false)
			ui.Button("After")
		})
	}, testkit.WithSize(360, 170))
	for _, stop := range []bool{false, true} {
		slider.TabStop(stop)
		before.Focus()
		busy.Set(true)
		tt.Frame()
		busy.Set(false)
		tt.Frame()
		tt.Key(0, ui.KeyTab)
		if stop {
			if !ui.Untrack(slider.Focused) {
				t.Fatal("Tab skipped the returned slider")
			}
			tt.Key(0, ui.KeyTab)
		}
		if !tt.Focused("After") {
			t.Fatalf("TabStop(%t) left an unexpected stop", stop)
		}
		slider.Focus()
		tt.Frame()
		if !ui.Untrack(slider.Focused) {
			t.Fatalf("TabStop(%t) broke explicit focus", stop)
		}
	}
}

func TestSlideConfirmLockedFootprint(t *testing.T) {
	busy, parentDisabled, hidden := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
	clicks := 0
	var slider ui.Element
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Width(320), s.Height(110), s.Padding(12)).
			Disabled(parentDisabled).OnClick(func() { clicks++ }).Children(func() {
			slider = slideconfirm.Confirm(ui.NewSignal(false), "Save", slideconfirm.Options{
				Busy: busy.Get, BusyLabel: prop.Str("Saving"),
			}).Style(s.Width(s.Percent(50)), s.Translate(40, 0), s.Scale(.8)).Hidden(hidden)
		})
	}, testkit.WithSize(360, 140))
	parentDisabled.Set(true)
	tt.Frame()
	if info := tt.MustAccessByRole(ui.RoleSlider, "Save"); !info.Disabled || info.Focusable {
		t.Error("ancestor-disabled slider is still available")
	}
	parentDisabled.Set(false)
	busy.Set(true)
	tt.Frame()
	r := tt.MustAccessByRole(ui.RoleSlider, "Saving").Bounds
	tt.ClickAt(r.Center())
	if clicks != 0 {
		t.Fatal("a press on the locked slider reached its parent")
	}
	tt.ClickAt(ui.Point{X: r.X - 8, Y: r.Center().Y})
	if clicks != 1 {
		t.Fatal("locked slider blocked its parent outside the transformed bounds")
	}
	hidden.Set(true)
	tt.Frame()
	tt.ClickAt(r.Center())
	if clicks != 2 {
		t.Fatal("hidden slider blocked a press on its parent")
	}
	hidden.Set(false)
	tt.Frame()
	slider.Remove()
	tt.Frame()
	tt.ClickAt(r.Center())
	if clicks != 3 {
		t.Fatal("removed slider blocked a press on its parent")
	}
}

func TestSlideConfirmMovingGripCursor(t *testing.T) {
	for _, rtl := range []bool{false, true} {
		t.Run(fmt.Sprintf("rtl=%t", rtl), func(t *testing.T) {
			done := ui.NewSignal(false)
			tt := testkit.New(t, func() {
				slideconfirm.Confirm(done, "Publish", slideconfirm.Options{}).OnHover(func(bool) {})
			}, testkit.WithSize(360, 100))
			forward := ui.KeyRight
			if rtl {
				tt.SetDirection(ui.RightToLeft)
				tt.Frame()
				forward = ui.KeyLeft
			}
			r := tt.MustAccessByRole(ui.RoleSlider, "Publish").Bounds
			start, mid := slideHandleCenter(r, rtl), r.Center()
			outside := ui.Point{X: mid.X, Y: r.Y + r.H + 8}
			check := func(phase string, want s.CursorShape) {
				t.Helper()
				if got := tt.Cursor(); got != want {
					t.Fatalf("%s: cursor=%v, want %v", phase, got, want)
				}
			}
			tt.Press(start, 0)
			tt.MoveTo(mid)
			check("drag", s.CursorGrabbing)
			tt.Release(mid)
			check("release", s.CursorGrab)
			tt.MoveTo(outside)
			check("away", s.CursorDefault)
			// Each pointer event advances the tester by one frame. Catch
			// the grip on its way back, between the midpoint and home.
			catch := ui.Point{X: mid.X + (start.X-mid.X)/3, Y: mid.Y}
			tt.MoveTo(catch)
			check("returning grip", s.CursorGrab)
			tt.Advance(time.Second)
			check("grip left pointer", s.CursorDefault)
			tt.MoveTo(mid)
			tt.Key(0, forward)
			tt.Key(0, forward)
			tt.Advance(time.Second)
			check("grip reached pointer", s.CursorGrab)
			tt.MoveTo(start)
			check("vacated start", s.CursorDefault)
			tt.MoveTo(mid)
			check("keyboard grip", s.CursorGrab)
			tt.Press(mid, 0)
			check("grab keyboard grip", s.CursorGrabbing)
			tt.Release(start)
			if done.Peek() {
				t.Fatal("a retreat committed")
			}
		})
	}
}

func TestSlideConfirmResizeClipsBusyArc(t *testing.T) {
	width := ui.NewSignal(float32(56))
	tt := testkit.New(t, func() {
		ui.Box().Style(s.Width(100), s.Height(64), s.Overflow(s.Clip)).Children(func() {
			slideconfirm.Confirm(ui.NewSignal(false), "Send", slideconfirm.Options{
				Busy: prop.True,
			}).Style(s.Width(width.Get), s.Translate(43, 0))
		})
	}, testkit.WithSize(180, 80))
	tt.Advance(time.Second)
	if tt.Timers() == 0 {
		t.Fatal("initially visible busy arc did not move")
	}
	width.Set(100)
	tt.Frame()
	if tt.Timers() != 0 {
		t.Fatal("resizing a busy arc out of view left a timer")
	}
}

func TestSlideConfirmNarrowBusyClip(t *testing.T) {
	for _, rtl := range []bool{false, true} {
		for _, width := range []float32{20, 100} {
			t.Run(fmt.Sprintf("rtl=%t/width=%.0f", rtl, width), func(t *testing.T) {
				shift := ui.NewSignal(float32(0))
				tt := testkit.New(t, func() {
					ui.Box().Style(s.Width(width), s.Height(64), s.Overflow(s.Clip)).Children(func() {
						slideconfirm.Confirm(ui.NewSignal(false), "Send", slideconfirm.Options{
							Busy: prop.True, BusyLabel: prop.Str("Sending"),
						}).Style(s.Width(width), s.Dynamic(func() s.Attr {
							return s.Translate(shift.Get(), 0)
						}))
					})
				}, testkit.WithSize(180, 80))
				if rtl {
					tt.SetDirection(ui.RightToLeft)
				}
				tt.Advance(time.Second)
				if got := tt.MustAccessByRole(ui.RoleSlider, "Sending").Bounds.W; got != width {
					t.Fatalf("width=%v, want %v", got, width)
				}
				assertMoving := func() {
					t.Helper()
					before := tt.Image().Pix
					tt.Advance(180 * time.Millisecond)
					if bytes.Equal(before, tt.Image().Pix) || tt.Timers() == 0 {
						t.Fatal("visible busy arc stopped")
					}
				}
				assertMoving()
				// Leave the beginning of the rail in view, just short of
				// the actual arc. The opposite edge mirrors in RTL.
				dx := float32(43)
				if width == 20 {
					dx = 17
				}
				if rtl {
					dx = -dx
				}
				shift.Set(dx)
				tt.Frame()
				if tt.Timers() != 0 {
					t.Fatalf("clipped arc retained %d timers", tt.Timers())
				}
				shift.Set(0)
				tt.Frame()
				assertMoving()
			})
		}
	}
}

func TestSlideConfirmLockedAboveAction(t *testing.T) {
	calls := 0
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Size(320, 96)).Children(func() {
			ui.Button("Behind").Style(s.Position(s.Absolute), s.Insets(0)).OnClick(func() { calls++ })
			slideconfirm.Confirm(ui.NewSignal(false), "Save", slideconfirm.Options{Busy: prop.True, BusyLabel: prop.Str("Save")}).Style(s.Width(180))
		})
	}, testkit.WithSize(360, 140))
	r := tt.MustAccessByRole(ui.RoleSlider, "Save").Bounds
	tt.ClickAt(r.Center())
	if calls != 0 {
		t.Fatal("locked slider let a press through to the action behind it")
	}
	tt.ClickAt(ui.Point{X: r.X + r.W + 16, Y: r.Center().Y})
	if calls != 1 {
		t.Fatal("locked slider blocked a press outside its bounds")
	}
}

func TestArmedSliderPhysicalTap(t *testing.T) {
	for _, offset := range []float32{-4, 2} {
		done := ui.NewSignal(false)
		var track ui.Element
		h := testkit.New(t, func() {
			ui.Column().Style(s.Padding(16)).Children(func() {
				track = slideconfirm.Confirm(done, "Deploy", slideconfirm.Options{}).Style(s.BorderWidth(4), s.HitSlop(8))
			})
		}, testkit.WithSize(400, 120))
		h.Key(0, ui.KeyTab)
		h.Key(0, ui.KeyEnd)
		r := track.Bounds()
		p := ui.Point{X: r.X + offset, Y: r.Center().Y}
		h.ClickAt(p)
		if done.Peek() {
			t.Errorf("click at offset %v confirmed", offset)
			continue
		}
		h.Key(0, ui.KeyEnd)
		h.FingerDown(p)
		h.FingerUp(p)
		if done.Peek() {
			t.Errorf("tap at offset %v confirmed", offset)
		}
	}
}

func TestSlideReleaseMatchesPrompt(t *testing.T) {
	for _, retreat := range []bool{false, true} {
		done := ui.NewSignal(false)
		var track ui.Element
		h := testkit.New(t, func() {
			track = slideconfirm.Confirm(done, "Deploy", slideconfirm.Options{Threshold: .76, ArmedLabel: prop.Str("Release")})
		}, testkit.WithSize(400, 120), testkit.WithReduceMotion(true))
		h.Key(0, ui.KeyTab)
		for range 3 {
			h.Key(0, ui.KeyRight)
		}
		p := track.Bounds().Center()
		p.X += 68
		h.Press(p, 0)
		if retreat {
			h.MoveTo(ui.Point{X: p.X + 18, Y: p.Y})
		}
		p.X += 3
		h.MoveTo(p)
		armed := h.HasText("Release")
		h.Release(p)
		if armed != retreat || done.Peek() != armed {
			t.Errorf("retreat=%t prompt=%t confirmed=%t", retreat, armed, done.Peek())
		}
	}
}
