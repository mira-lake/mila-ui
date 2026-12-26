package toggle_test

import (
	"bytes"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/toggle"
)

func switchAccess(t *testing.T, h *testkit.Harness, name string) ui.AccessInfo {
	t.Helper()
	return h.MustAccessByRole(ui.RoleSwitch, name)
}

func switchClick(t *testing.T, h *testkit.Harness, name string) {
	t.Helper()
	a := switchAccess(t, h, name)
	h.ClickAt(ui.Point{X: a.Bounds.X + a.Bounds.W/2, Y: a.Bounds.Y + min(float32(16), a.Bounds.H/2)})
}

func TestSwitchNativeRowInputAndNarrowHelp(t *testing.T) {
	for _, width := range []float32{220, 480} {
		on := ui.NewSignal(false)
		disabled := ui.NewSignal(false)
		changes := 0
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(width)).Children(func() {
				toggle.SwitchRow(on, toggle.SwitchRowOptions{
					Title:       prop.Str("Notifications"),
					Description: prop.Str("Receive task updates across your devices."),
					Error:       prop.Str("Choose an option to continue"),
					Card:        true,
				}).Disabled(disabled).OnChange(func() { changes++ })
				ui.Button("Next")
			})
		}, testkit.WithSize(width, 300), testkit.WithMode(theme.AppearanceDark))
		a := switchAccess(t, h, "Notifications")
		if a.Checked || !a.Invalid || !strings.Contains(a.Description, "Receive task updates across your devices.") || !strings.Contains(a.Description, "Choose an option to continue") || a.Bounds.W > width {
			t.Fatalf("initial %+v", a)
		}
		// The title region, away from the track, is the same single native input.
		h.ClickAt(ui.Point{X: a.Bounds.X + 20, Y: a.Bounds.Y + 20})
		if !on.Peek() || changes != 1 {
			t.Fatal("row click did not toggle exactly once")
		}
		h.Key(0, ui.KeySpace)
		if on.Peek() || changes != 2 {
			t.Fatal("Space did not toggle once")
		}
		pt := ui.Point{X: a.Bounds.X + 20, Y: a.Bounds.Y + 20}
		h.Press(pt, 0)
		disabled.Set(true)
		h.Release(pt)
		h.Key(0, ui.KeyTab)
		if !h.Focused("Next") {
			t.Fatal("disabled switch retained Tab focus")
		}
		switchClick(t, h, "Notifications")
		if on.Peek() || changes != 2 {
			t.Fatal("disabled switch changed")
		}
	}
}

func TestSwitchRowLeadingIconStaysInsideSingleInput(t *testing.T) {
	for _, width := range []float32{220, 480} {
		for _, card := range []bool{false, true} {
			for _, rtl := range []bool{false, true} {
				on := ui.NewSignal(false)
				h := testkit.New(t, func() {
					ui.Column().Style(s.Width(width)).Children(func() {
						toggle.SwitchRow(on, toggle.SwitchRowOptions{
							Icon:        icons.Bell,
							Title:       prop.Str("Push notifications"),
							Description: prop.Str("Get notified when something needs your attention."),
							Card:        card,
						})
						ui.Button("Next")
					})
				}, testkit.WithSize(width, 180))
				if rtl {
					h.SetDirection(ui.RightToLeft)
				}
				a := switchAccess(t, h, "Push notifications")
				if a.Bounds.W > width || !strings.Contains(a.Description, "something needs your attention") {
					t.Fatalf("width=%v card=%v rtl=%v %+v", width, card, rtl, a)
				}
				// The leading icon is decoration inside the same native row, not a
				// second click target or focus stop.
				x := a.Bounds.X + 8
				if rtl {
					x = a.Bounds.X + a.Bounds.W - 8
				}
				h.ClickAt(ui.Point{X: x, Y: a.Bounds.Y + 8})
				if !on.Peek() {
					t.Fatalf("width=%v card=%v rtl=%v icon area did not toggle", width, card, rtl)
				}
				h.Key(0, ui.KeyTab)
				if !h.Focused("Next") {
					t.Fatalf("width=%v card=%v rtl=%v leading icon retained focus", width, card, rtl)
				}
			}
		}
	}
}

func TestSwitchTextWidthDirectionAndReducedMotion(t *testing.T) {
	for _, rtl := range []bool{false, true} {
		on := ui.NewSignal(false)
		h := testkit.New(t, func() {
			toggle.Switch(on, toggle.SwitchOptions{
				Label:     prop.Str("Power"),
				OnText:    prop.Str("On"),
				OffText:   prop.Str("Quite long Off"),
				OnIcon:    icons.Check,
				OffIcon:   icons.Minus,
				TrackIcon: true,
			})
		}, testkit.WithSize(240, 80), testkit.WithReduceMotion(true))
		if rtl {
			h.SetDirection(ui.RightToLeft)
		}
		a := switchAccess(t, h, "Power")
		switchClick(t, h, "Power")
		b := switchAccess(t, h, "Power")
		if !on.Peek() || !b.Checked || a.Bounds != b.Bounds || a.Bounds.W >= 200 {
			t.Fatal("state changed the target width")
		}
		before := bytes.Clone(h.Image().Pix)
		h.Advance(200 * time.Millisecond)
		if !bytes.Equal(before, h.Image().Pix) {
			t.Fatal("reduced-motion switch kept animating")
		}
	}
	busy := ui.NewSignal(false)
	on := ui.NewSignal(false)
	h := testkit.New(t, func() {
		toggle.Switch(on, toggle.SwitchOptions{Label: prop.Str("Saving"), Busy: busy.Get})
	}, testkit.WithSize(100, 80))
	a := switchAccess(t, h, "Saving")
	pt := ui.Point{X: a.Bounds.X + a.Bounds.W/2, Y: a.Bounds.Y + a.Bounds.H/2}
	h.Press(pt, 0)
	busy.Set(true)
	h.Release(pt)
	a = switchAccess(t, h, "Saving")
	if !a.Busy || !a.Disabled || a.Checked {
		t.Fatalf("busy %+v", a)
	}
	switchClick(t, h, "Saving")
	if on.Peek() {
		t.Fatal("busy toggled")
	}
	h.SetPreferences(ui.Preferences{ReduceMotion: true})
	before := bytes.Clone(h.Image().Pix)
	h.Advance(time.Second)
	if !bytes.Equal(before, h.Image().Pix) || testkit.MotionPending(h) {
		t.Fatal("reduced busy spinner moved or left timers pending")
	}
}

func TestSwitchLabelTipFollowsAvailability(t *testing.T) {
	on, busy, label := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal("Sync")
	h := testkit.New(t, func() {
		ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			toggle.Switch(on, toggle.SwitchOptions{Label: label.Get, Busy: busy.Get})
		})
	}, testkit.WithSize(240, 160))
	box := switchAccess(t, h, "Sync").Bounds
	h.MoveTo(ui.Point{X: box.X + box.W/2, Y: box.Y + box.H/2})
	h.Advance(time.Second)
	h.MustAccessByRole(ui.RoleTooltip, "Sync")
	label.Set("Retry")
	h.Frame()
	h.MustAccessByRole(ui.RoleTooltip, "Retry")
	busy.Set(true)
	h.Advance(time.Second)
	if _, ok := h.AccessByRole(ui.RoleTooltip, ""); ok {
		t.Fatal("busy switch still exposes a label tip")
	}
	busy.Set(false)
	h.Frame()
	h.Advance(time.Second)
	h.MustAccessByRole(ui.RoleTooltip, "Retry")
	h.Key(0, ui.KeyEscape)
	label.Set("Send")
	h.Advance(time.Second)
	if _, ok := h.AccessByRole(ui.RoleTooltip, ""); ok || on.Peek() {
		t.Fatal("dismissed tip reopened or toggled its switch")
	}
}

func TestSwitchRowPressInvalidatedUntilRelease(t *testing.T) {
	for _, path := range []string{"title", "track", "space"} {
		for _, reason := range []string{"busy", "locked", "disabled", "value"} {
			t.Run(path+"/"+reason, func(t *testing.T) {
				on, blocked := ui.NewSignal(false), ui.NewSignal(false)
				var opts toggle.SwitchOptions
				switch reason {
				case "busy":
					opts.Busy = blocked.Get
				case "locked":
					opts.Locked = blocked.Get
				case "value":
					blocked = on
				}
				changes := 0
				h := testkit.New(t, func() {
					e := toggle.SwitchRow(on, toggle.SwitchRowOptions{
						Title: prop.Str("Notifications"), Switch: opts,
					}).OnChange(func() { changes++ })
					if reason == "disabled" {
						e.Disabled(blocked)
					}
				}, testkit.WithSize(280, 80), testkit.WithReduceMotion(true))
				r := switchAccess(t, h, "Notifications").Bounds
				pt := ui.Point{X: r.X + 12, Y: r.Y + 16}
				if path == "track" {
					pt.X = r.X + r.W - 12
				}
				if path == "space" {
					h.Key(0, ui.KeyTab)
					if !h.Focused("Notifications") {
						t.Fatal("missing focus")
					}
					h.KeyPress(0, ui.KeySpace)
				} else {
					h.Press(pt, 0)
				}
				blocked.Set(true)
				h.Frame()
				blocked.Set(false)
				h.Frame()
				if path == "space" {
					h.KeyRelease(0, ui.KeySpace)
				} else {
					h.Release(pt)
				}
				if on.Peek() || changes != 0 {
					t.Fatalf("stale activation: on=%v changes=%d", on.Peek(), changes)
				}
				if path == "space" {
					if !h.Focused("Notifications") {
						h.Key(0, ui.KeyTab)
					}
					h.Key(0, ui.KeySpace)
				} else {
					h.ClickAt(pt)
				}
				if !on.Peek() || changes != 1 {
					t.Fatalf("fresh activation: on=%v changes=%d", on.Peek(), changes)
				}
			})
		}
	}
}

func TestTrackWidthUsesWidestState(t *testing.T) {
	icon := ui.NewSignal(false)
	h := testkit.New(t, func() {
		toggle.Switch(ui.NewSignal(false), toggle.SwitchOptions{
			Label: prop.Str("Setting"), OnText: prop.Str("Enabled"), TrackIcon: true,
			OffIcon: func() *ui.SVG {
				if icon.Get() {
					return icons.Minus()
				}
				return nil
			},
		})
	}, testkit.WithSize(200, 60))
	width := switchAccess(t, h, "Setting").Bounds.W
	icon.Set(true)
	h.Frame()
	if got := switchAccess(t, h, "Setting").Bounds.W; got != width {
		t.Fatalf("adding an icon to the shorter state changed width from %g to %g", width, got)
	}
}

func TestTrackTextLocaleChangeMatchesFreshMount(t *testing.T) {
	show := ui.NewSignal(false)
	h := testkit.New(t, func() {
		ui.Show(show.Get, func() {
			toggle.Switch(ui.NewSignal(true), toggle.SwitchOptions{
				Label:  prop.Str("Setting"),
				OnText: prop.Str("骨直"),
				// Keep the reserved width stable across shaping changes.
				OffText: prop.Str("Disabled"),
			})
		})
	}, testkit.WithSize(130, 50), testkit.WithReduceMotion(true))
	h.SetLocale("zh-Hans")
	show.Set(true)
	h.Frame()
	before := switchAccess(t, h, "Setting").Bounds
	h.SetLocale("ja")
	if got := switchAccess(t, h, "Setting").Bounds; got != before {
		t.Fatalf("locale change resized the track: %v to %v", before, got)
	}
	switched := h.Image()
	show.Set(false)
	h.Frame()
	show.Set(true)
	h.Frame()
	if !bytes.Equal(switched.Pix, h.Image().Pix) {
		t.Fatal("locale change left stale track text")
	}
}
