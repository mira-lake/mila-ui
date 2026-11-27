package toggle_test

import (
	"bytes"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/toggle"
)

func TestSwitchKeyedInstancesSettleAndUnmount(t *testing.T) {
	first, second := false, true
	mounted, busy := true, false
	builds, changes := 0, 0
	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		ui.Column(c).Padding(12).Children(func() {
			if mounted {
				c.Key("first")
				toggle.Switch(c, &first, toggle.SwitchOptions{Label: "First", Busy: busy}).OnChange(func() { changes++ })
			}
			c.Key("second")
			toggle.Switch(c, &second, toggle.SwitchOptions{Label: "Second"}).OnChange(func() { changes++ })
		})
	}, 140, 110)
	switchClick(t, tt, "First")
	if !first || !second || changes != 1 {
		t.Fatalf("first activation: values=%v,%v changes=%d", first, second, changes)
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Second") {
		t.Fatal("Tab did not move to the second switch")
	}
	tt.Key(ui.Shift, ui.KeyTab)
	if !tt.Focused("First") {
		t.Fatal("Shift+Tab did not return to the first switch")
	}
	tt.Move(130, 100)
	tt.Advance(time.Second)
	assertIdle := func() {
		t.Helper()
		before := builds
		tt.Advance(time.Second)
		if builds != before || tt.FramePending() {
			t.Fatalf("view did not settle: builds %d -> %d, pending=%v", before, builds, tt.FramePending())
		}
	}
	assertIdle()

	busy = true
	tt.Frame()
	frame := bytes.Clone(tt.Image().Pix)
	before := builds
	tt.Advance(200 * time.Millisecond)
	if before != builds || bytes.Equal(frame, tt.Image().Pix) {
		t.Fatal("busy switch must animate through paint alone")
	}
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	frame = bytes.Clone(tt.Image().Pix)
	assertIdle()
	if !bytes.Equal(frame, tt.Image().Pix) {
		t.Fatal("system reduced-motion preference did not stop the busy face")
	}

	tt.SetPreferences(ui.Preferences{})
	mounted = false
	tt.Frame()
	assertIdle()
	if _, ok := tt.AccessByRole(ui.RoleSwitch, "First"); ok {
		t.Fatal("unmounted switch is still accessible")
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Second") {
		t.Fatal("remaining switch lost its Tab stop")
	}
	tt.Key(0, ui.KeySpace)
	if !first || second || changes != 2 {
		t.Fatalf("second activation: values=%v,%v changes=%d", first, second, changes)
	}
	busy, mounted = false, true
	tt.Frame()
	if !switchAccess(t, tt, "First").Checked || switchAccess(t, tt, "Second").Checked || changes != 2 {
		t.Fatal("remount changed caller-owned state or published intent")
	}
}

func TestBusySwitchBlocksInputOverAnotherAction(t *testing.T) {
	on, busy := false, false
	var clicks, changes, underneath, parent int
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Box(c).Size(140, 80).Children(func() {
			ui.Button(c, "Underneath").Absolute().Size(100, 40).OnClick(func() { underneath++ })
			ui.Box(c).Absolute().Size(100, 40).OnClick(func() { parent++ }).Children(func() {
				toggle.Switch(c.Key("setting"), &on, toggle.SwitchOptions{Label: "Setting", Busy: busy}).
					OnClick(func() { clicks++ }).OnChange(func() { changes++ })
			})
			ui.Button(c, "Next").Absolute().Top(44)
		})
	}, 160, 100)
	tt.Press(20, 18)
	busy = true
	tt.Release(20, 18)
	info := switchAccess(t, tt, "Setting")
	if !info.Busy || !info.Disabled || info.Focusable || tt.Focused("Setting") {
		t.Fatalf("busy switch focus or semantics: %+v", info)
	}
	frame := bytes.Clone(tt.Image().Pix)
	tt.Advance(225 * time.Millisecond)
	if bytes.Equal(frame, tt.Image().Pix) {
		t.Fatal("release into busy stopped the progress arc")
	}
	tt.ClickAt(20, 18)
	tt.Key(0, ui.KeySpace)
	for range 3 {
		tt.Key(0, ui.KeyTab)
		if tt.Focused("Setting") {
			t.Fatal("busy switch took Tab focus")
		}
	}
	if on || clicks != 0 || changes != 0 || underneath != 0 || parent != 0 {
		t.Fatalf("busy input: on=%t clicks=%d changes=%d underneath=%d parent=%d", on, clicks, changes, underneath, parent)
	}
	busy = false
	tt.Frame()
	tt.ClickAt(20, 18)
	if !on || changes != 1 || clicks != 1 {
		t.Fatal("editable switch did not resume native click and change delivery")
	}
}

func TestInitiallyBusySwitchShieldsItsHost(t *testing.T) {
	var on, clicked bool
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Box(c).Size(100, 50).OnClick(func() { clicked = true }).Children(func() {
			toggle.Switch(c, &on, toggle.SwitchOptions{Busy: true, Label: "Setting"}).OnClick(func() { clicked = true })
		})
	}, 120, 60)
	tt.ClickAt(20, 18)
	tt.Key(0, ui.KeySpace)
	if clicked || on || tt.Focused("Setting") {
		t.Fatal("an initially busy switch accepted or forwarded input")
	}
}

func TestReleaseIntoBusyPreservesAvailabilityAndThumb(t *testing.T) {
	for _, reduced := range []bool{false, true} {
		var on, busy, nativeDisabled bool
		var handle ui.Handle
		tt := ui.NewTester(func(c *ui.Context) {
			ui.Box(c).Fill().DrawOver(func(_ *ui.Painter, _ ui.Rect) {
				nativeDisabled = c.Resolve(handle).IsDisabled()
			}).Children(func() {
				toggle.Switch(c, &on, toggle.SwitchOptions{Busy: busy, ReduceMotion: reduced}).Bind(&handle)
			})
		}, 100, 56)
		tt.Press(20, 18)
		busy, on = true, true
		tt.Release(20, 18)
		if nativeDisabled || tt.FramePending() == reduced {
			t.Fatalf("reduced=%t: release into busy left disabled=%t or unexpected motion=%t", reduced, nativeDisabled, tt.FramePending())
		}
	}
}

func TestNextBusyCycleRetainsThumbTransition(t *testing.T) {
	for _, reduced := range []bool{false, true} {
		var on, late, reduce bool
		busy := true
		tt := ui.NewTester(func(c *ui.Context) {
			e := toggle.Switch(c, &on, toggle.SwitchOptions{Busy: busy, ReduceMotion: reduce})
			if late {
				e.Disabled(true)
			}
		}, 100, 56)
		late = true
		tt.Frame()
		late, busy, reduce = false, reduced, reduced
		tt.Frame()
		on, busy, reduce = true, true, false
		tt.Frame()
		if !tt.FramePending() {
			t.Fatalf("reduced=%t: a prior disabled busy cycle suppressed the new thumb transition", reduced)
		}
	}
}

func TestEditableThumbSkipsUnavailableTransitions(t *testing.T) {
	for _, reason := range []string{"hidden", "inactive", "clipped", "disabled", "late"} {
		t.Run(reason, func(t *testing.T) {
			var on, suppress bool
			tt := ui.NewTester(func(c *ui.Context) {
				ui.ScrollBoth(c).Size(80, 48).Scrollbars(false).Children(func() {
					e := toggle.Switch(c, &on, toggle.SwitchOptions{Disabled: suppress && reason == "disabled"}).Absolute()
					if suppress && reason == "clipped" {
						e.Left(82)
					}
					if suppress && reason == "late" {
						e.Disabled(true)
					}
				})
			}, 110, 60)
			suppress = true
			tt.SetWindowActive(reason != "inactive")
			tt.SetWindowHidden(reason == "hidden")
			on = true
			tt.Frame()
			if tt.FramePending() {
				t.Fatal("unavailable thumb requested a transition")
			}
			suppress = false
			tt.SetWindowActive(true)
			tt.SetWindowHidden(false)
			tt.Frame()
			on = false
			tt.Frame()
			if !tt.FramePending() {
				t.Fatal("available thumb did not resume transitions")
			}
		})
	}
}

func TestBusySwitchKeepsKeyedStateAndReleasesFocus(t *testing.T) {
	var on, busy bool
	var handle ui.Handle
	var saved *int
	tt := ui.NewTester(func(c *ui.Context) {
		e := toggle.Switch(c.Key("setting"), &on, toggle.SwitchOptions{Label: "Setting", Busy: busy}).Bind(&handle)
		local := ui.Local(e, "setting-state", func() int { return 0 })
		if saved != nil && local != saved {
			t.Fatal("busy change replaced the caller's keyed state")
		}
		saved = local
	}, 80, 50)
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Setting") {
		t.Fatal("editable switch did not receive focus")
	}
	on, busy = true, true
	tt.Frame()
	if tt.Focused("Setting") || !tt.FramePending() {
		t.Fatal("busy switch did not release focus and continue its thumb transition")
	}
	tt.Advance(200 * time.Millisecond)
	handle.Focus()
	tt.Frame()
	if tt.Focused("Setting") || switchAccess(t, tt, "Setting").Focusable || tt.FramePending() {
		t.Fatal("busy switch retained a focus request or restarted its thumb transition")
	}
	busy = false
	tt.Frame()
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Setting") {
		t.Fatal("editable switch did not accept focus again")
	}
}
