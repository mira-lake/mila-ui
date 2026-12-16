package toggle_test

import (
	"bytes"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/toggle"
)

func TestSwitchKeyedInstancesSettleAndUnmount(t *testing.T) {
	first := ui.NewSignal(false)
	second := ui.NewSignal(true)
	mounted := ui.NewSignal(true)
	busy := ui.NewSignal(false)
	changes := 0
	h := testkit.New(t, func() {
		ui.Column().Style(s.Padding(12)).Children(func() {
			ui.Show(mounted, func() {
				toggle.Switch(first, toggle.SwitchOptions{Label: prop.Str("First"), Busy: busy.Get}).OnChange(func() { changes++ })
			})
			toggle.Switch(second, toggle.SwitchOptions{Label: prop.Str("Second")}).OnChange(func() { changes++ })
		})
	}, testkit.WithSize(140, 110))
	switchClick(t, h, "First")
	if !first.Peek() || !second.Peek() || changes != 1 {
		t.Fatalf("first activation: values=%v,%v changes=%d", first.Peek(), second.Peek(), changes)
	}
	h.Key(0, ui.KeyTab)
	if !h.Focused("Second") {
		t.Fatal("Tab did not move to the second switch")
	}
	h.Key(ui.Shift, ui.KeyTab)
	if !h.Focused("First") {
		t.Fatal("Shift+Tab did not return to the first switch")
	}
	h.MoveTo(ui.Point{X: 130, Y: 100})
	h.Advance(time.Second)
	assertIdle := func() {
		t.Helper()
		h.AssertBudget("idle", testkit.Budget{Made: testkit.Zero, Measured: testkit.Zero}, func() {
			h.Advance(time.Second)
		})
		if testkit.MotionPending(h) {
			t.Fatalf("view did not settle: frame=%v anim=%v timers=%d", h.FrameRequested(), h.Animating(), h.Timers())
		}
	}
	assertIdle()

	busy.Set(true)
	h.Frame()
	frame := bytes.Clone(h.Image().Pix)
	h.AssertBudget("busy paint", testkit.Budget{Made: testkit.Zero, Measured: testkit.Zero}, func() {
		h.Advance(200 * time.Millisecond)
	})
	if bytes.Equal(frame, h.Image().Pix) {
		t.Fatal("busy switch must animate through paint alone")
	}
	h.SetPreferences(ui.Preferences{ReduceMotion: true})
	frame = bytes.Clone(h.Image().Pix)
	assertIdle()
	if !bytes.Equal(frame, h.Image().Pix) {
		t.Fatal("system reduced-motion preference did not stop the busy face")
	}

	h.SetPreferences(ui.Preferences{})
	mounted.Set(false)
	h.Frame()
	assertIdle()
	if _, ok := h.AccessByRole(ui.RoleSwitch, "First"); ok {
		t.Fatal("unmounted switch is still accessible")
	}
	h.Key(0, ui.KeyTab)
	if !h.Focused("Second") {
		t.Fatal("remaining switch lost its Tab stop")
	}
	h.Key(0, ui.KeySpace)
	if !first.Peek() || second.Peek() || changes != 2 {
		t.Fatalf("second activation: values=%v,%v changes=%d", first.Peek(), second.Peek(), changes)
	}
	busy.Set(false)
	mounted.Set(true)
	h.Frame()
	if !switchAccess(t, h, "First").Checked || switchAccess(t, h, "Second").Checked || changes != 2 {
		t.Fatal("remount changed caller-owned state or published intent")
	}
}

func TestBusySwitchBlocksInputOverAnotherAction(t *testing.T) {
	on := ui.NewSignal(false)
	busy := ui.NewSignal(false)
	var changes, underneath, parent int
	h := testkit.New(t, func() {
		ui.Box().Style(s.Width(140), s.Height(80)).Children(func() {
			ui.Button("Underneath").Style(s.Position(s.Absolute), s.Width(100), s.Height(40)).OnClick(func() { underneath++ })
			ui.Box().Style(s.Position(s.Absolute), s.Width(100), s.Height(40)).OnClick(func() { parent++ }).Children(func() {
				toggle.Switch(on, toggle.SwitchOptions{Label: prop.Str("Setting"), Busy: busy.Get}).
					OnChange(func() { changes++ })
			})
			ui.Button("Next").Style(s.Position(s.Absolute), s.Top(44))
		})
	}, testkit.WithSize(160, 100))
	pt := ui.Point{X: 20, Y: 18}
	h.Press(pt, 0)
	busy.Set(true)
	h.Release(pt)
	info := switchAccess(t, h, "Setting")
	if !info.Busy || !info.Disabled || h.Focused("Setting") {
		t.Fatalf("busy switch focus or semantics: %+v", info)
	}
	frame := bytes.Clone(h.Image().Pix)
	h.Advance(225 * time.Millisecond)
	if bytes.Equal(frame, h.Image().Pix) {
		t.Fatal("release into busy stopped the progress arc")
	}
	h.ClickAt(pt)
	h.Key(0, ui.KeySpace)
	for range 3 {
		h.Key(0, ui.KeyTab)
		if h.Focused("Setting") {
			t.Fatal("busy switch took Tab focus")
		}
	}
	if on.Peek() || changes != 0 || underneath != 0 || parent != 0 {
		t.Fatalf("busy input: on=%t changes=%d underneath=%d parent=%d", on.Peek(), changes, underneath, parent)
	}
	busy.Set(false)
	h.Frame()
	h.ClickAt(pt)
	if !on.Peek() || changes != 1 {
		t.Fatal("editable switch did not resume native toggle and change delivery")
	}
}

func TestInitiallyBusySwitchShieldsItsHost(t *testing.T) {
	on := ui.NewSignal(false)
	var clicked bool
	var sw ui.Element
	h := testkit.New(t, func() {
		ui.Column().Children(func() {
			ui.Box().Style(s.Width(100), s.Height(50)).OnClick(func() { clicked = true }).Children(func() {
				sw = toggle.Switch(on, toggle.SwitchOptions{Busy: prop.True, Label: prop.Str("Setting")}).OnClick(func() { clicked = true })
			})
			ui.Button("Next")
		})
	}, testkit.WithSize(120, 100))
	info := switchAccess(t, h, "Setting")
	if !info.Busy || !info.Disabled {
		t.Fatalf("static busy switch semantics: %+v", info)
	}
	h.Key(0, ui.KeyTab)
	if !h.Focused("Next") {
		t.Fatal("an initially busy switch took a Tab stop")
	}
	sw.Focus()
	h.Frame()
	if h.Focused("Setting") {
		t.Fatal("an initially busy switch accepted programmatic Focus")
	}
	h.ClickRect(info.Bounds)
	h.Key(0, ui.KeySpace)
	if clicked || on.Peek() || h.Focused("Setting") {
		t.Fatal("an initially busy switch accepted or forwarded input")
	}
}

func TestReleaseIntoBusyPreservesAvailabilityAndThumb(t *testing.T) {
	for _, reduced := range []bool{false, true} {
		on := ui.NewSignal(false)
		busy := ui.NewSignal(false)
		var paintedDisabled bool
		h := testkit.New(t, func() {
			ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
				sw := toggle.Switch(on, toggle.SwitchOptions{Busy: busy.Get})
				sw.Children(func() {
					ui.Box().Style(s.Position(s.Absolute), s.Width(1), s.Height(1)).
						PassThrough(true).IgnoreInput(true).AccessHidden(true).
						Draw(func(p *ui.Painter, _ ui.Rect) {
							paintedDisabled = p.Disabled()
						})
				})
			})
		}, testkit.WithSize(100, 56), testkit.WithReduceMotion(reduced))
		pt := ui.Point{X: 20, Y: 18}
		h.Press(pt, 0)
		busy.Set(true)
		on.Set(true)
		h.Release(pt)
		if paintedDisabled || testkit.MotionPending(h) == reduced {
			t.Fatalf("reduced=%t: release into busy left disabled=%t or unexpected motion=%t", reduced, paintedDisabled, testkit.MotionPending(h))
		}
	}
}

func TestNextBusyCycleRetainsThumbTransition(t *testing.T) {
	for _, reduced := range []bool{false, true} {
		on := ui.NewSignal(false)
		late := ui.NewSignal(false)
		busy := ui.NewSignal(true)
		h := testkit.New(t, func() {
			toggle.Switch(on, toggle.SwitchOptions{
				Busy: busy.Get,
			}).Disabled(late)
		}, testkit.WithSize(100, 56))
		late.Set(true)
		h.Frame()
		late.Set(false)
		busy.Set(reduced)
		h.SetPreferences(ui.Preferences{ReduceMotion: reduced})
		h.Frame()
		on.Set(true)
		busy.Set(true)
		h.SetPreferences(ui.Preferences{ReduceMotion: false})
		h.Frame()
		if !testkit.MotionPending(h) {
			t.Fatalf("reduced=%t: a prior disabled busy cycle suppressed the new thumb transition", reduced)
		}
	}
}

func TestEditableThumbSkipsUnavailableTransitions(t *testing.T) {
	for _, reason := range []string{"hidden", "inactive", "clipped", "ancestor", "late"} {
		t.Run(reason, func(t *testing.T) {
			on := ui.NewSignal(false)
			suppress := ui.NewSignal(false)
			h := testkit.New(t, func() {
				scroll := ui.Box().Style(s.Width(80), s.Height(48), s.Overflow(s.ScrollBoth)).Scrollbars(false)
				if reason == "ancestor" {
					scroll.Disabled(suppress)
				}
				scroll.Children(func() {
					e := toggle.Switch(on, toggle.SwitchOptions{}).Style(
						s.Position(s.Absolute),
						s.Dynamic(func() s.Attr {
							if suppress.Get() && reason == "clipped" {
								return s.Left(82)
							}
							return s.Left(0)
						}),
					)
					if reason == "late" {
						e.Disabled(suppress)
					}
				})
			}, testkit.WithSize(110, 60))
			suppress.Set(true)
			h.SetWindowActive(reason != "inactive")
			h.SetWindowHidden(reason == "hidden")
			h.Frame()
			on.Set(true)
			h.Frame()
			if testkit.MotionPending(h) {
				t.Fatalf("%s: unavailable thumb requested a transition", reason)
			}
			suppress.Set(false)
			h.SetWindowActive(true)
			h.SetWindowHidden(false)
			h.Frame()
			on.Set(false)
			h.Frame()
			if !testkit.MotionPending(h) {
				t.Fatalf("%s: available thumb did not resume transitions", reason)
			}
		})
	}
}

func TestBusySwitchKeepsIdentityAndReleasesFocus(t *testing.T) {
	on := ui.NewSignal(false)
	busy := ui.NewSignal(false)
	var sw ui.Element
	h := testkit.New(t, func() {
		sw = toggle.Switch(on, toggle.SwitchOptions{Label: prop.Str("Setting"), Busy: busy.Get})
	}, testkit.WithSize(80, 50))
	h.Key(0, ui.KeyTab)
	if !h.Focused("Setting") {
		t.Fatal("editable switch did not receive focus")
	}
	on.Set(true)
	busy.Set(true)
	h.Frame()
	if h.Focused("Setting") || !testkit.MotionPending(h) {
		t.Fatal("busy switch did not release focus and continue its thumb transition")
	}
	h.Advance(200 * time.Millisecond)
	sw.Focus()
	h.Frame()
	if h.Focused("Setting") {
		t.Fatal("busy switch accepted programmatic Focus")
	}
	busy.Set(false)
	h.Frame()
	h.Key(0, ui.KeyTab)
	if !h.Focused("Setting") {
		t.Fatal("editable switch did not accept focus again")
	}
}

func TestSwitchHostChainedOnPointerDisablesOnDragRelease(t *testing.T) {
	on := ui.NewSignal(false)
	disabled := ui.NewSignal(false)
	changes := 0
	disableOnRelease := true

	h := testkit.New(t, func() {
		ui.Box().Style(s.Padding(16)).Children(func() {
			toggle.Switch(on, toggle.SwitchOptions{Label: prop.Str("Chained")}).
				Disabled(disabled).
				OnChange(func() { changes++ }).
				OnPointer(func(ev ui.PointerEvent) {
					if disableOnRelease && ev.Kind == ui.PointerRelease {
						disabled.Set(true)
					}
				})
		})
	}, testkit.WithSize(160, 80), testkit.WithReduceMotion(true))

	info := switchAccess(t, h, "Chained")
	r := info.Bounds
	start := ui.Point{X: r.X + 8, Y: r.Y + r.H/2}
	end := ui.Point{X: r.X + r.W - 6, Y: r.Y + r.H/2}

	// Drag across the midpoint; the host-chained OnPointer disables on PointerUp
	// in the same event batch before the switch's internal release handler runs.
	h.MoveTo(start)
	h.Press(start, 0)
	h.MoveTo(end)
	h.Release(end)

	if on.Peek() || changes != 0 {
		t.Fatalf("host-chained OnPointer disable on drag release still toggled switch: on=%t changes=%d", on.Peek(), changes)
	}
	if acc := switchAccess(t, h, "Chained"); !acc.Disabled || acc.Checked {
		t.Fatalf("switch access after release disable = %+v, want disabled+unchecked", acc)
	}

	// Re-enabling without host-side disable allows a subsequent drag to toggle normally.
	disableOnRelease = false
	disabled.Set(false)
	h.Frame()
	h.DragBetween(start.X, start.Y, end.X, end.Y, 4)
	if !on.Peek() || changes != 1 {
		t.Fatalf("re-enabled switch drag did not toggle once: on=%t changes=%d", on.Peek(), changes)
	}
}
