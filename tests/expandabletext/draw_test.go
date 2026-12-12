package expandabletext_test

import (
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/expandabletext"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestDisclosureAvailabilityAndCapture(t *testing.T) {
	open, disabled := ui.NewSignal(false), ui.NewSignal(true)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(240)).Children(func() {
			ui.Button("Other")
			expandabletext.Text(open, strings.Repeat("A long paragraph. ", 12), expandabletext.Options{
				Lines: 2, MoreLabel: "More", LessLabel: "Less", ReduceMotion: true,
			}).Disabled(disabled)
		})
	})
	h.Frame()
	a, b := h.MustFind("Other").Center(), h.MustFind("More").Center()
	h.ClickAt(b)
	if open.Peek() {
		t.Fatal("disabled disclosure opened")
	}
	disabled.Set(false)
	h.Frame()
	h.ClickAt(b)
	if !open.Peek() {
		t.Fatal("first enabled click was lost")
	}
	h.SettleMotion(0)
	b = h.MustFind("Less").Center()
	for _, button := range []int{1, 2} {
		h.Press(a, 0)
		h.PressButton(b, button, 1)
		h.ReleaseButton(b, 0)
		h.ReleaseButton(b, button)
		if !open.Peek() {
			t.Fatalf("button %d transferred the disclosure press", button)
		}
	}
	h.MustFocus("Less")
	h.Key(0, ui.KeyEnter)
	if open.Peek() {
		t.Fatal("subsequent keyboard activation was blocked")
	}
	h.SettleMotion(0)
	h.Frame()
	if h.FrameRequested() || h.Timers() != 0 {
		t.Fatal("settled disclosure requested more work")
	}
}

func TestDisclosureKeyboardBeforeReleaseCleanup(t *testing.T) {
	for _, key := range []ui.Key{ui.KeyEnter, ui.KeySpace} {
		for _, button := range []int{1, 2} {
			for _, inside := range []bool{true, false} {
				open := ui.NewSignal(false)
				var c *ui.Context
				h := testkit.New(t, func() {
					c = ui.Current()
					ui.Column().Style(s.Width(240)).Children(func() {
						expandabletext.Text(open, strings.Repeat("A long paragraph. ", 12), expandabletext.Options{
							Lines: 2, MoreLabel: "More", LessLabel: "Less", ReduceMotion: true,
						})
					})
				})
				h.Frame()
				h.MustFocus("More")
				more, ok := h.AccessByRole(ui.RoleButton, "More")
				if !ok {
					t.Fatal("missing disclosure")
				}
				p := more.Bounds.Center()
				h.Press(p, 0)
				h.PressButton(p, button, 1)
				if key == ui.KeySpace {
					h.KeyPress(0, key)
				}
				release := ui.Point{X: 2, Y: 2}
				if inside {
					release = p
				}
				// ReleaseButton pumps the next frame. Queue the activation ahead of
				// anything the pointer release handler will post to that frame.
				c.Post(func() {
					if open.Peek() || !h.Focused("More") {
						t.Fatalf("button %d inside=%v before key %v, open=%v focused=%v", button, inside, key, open.Peek(), h.Focused("More"))
					}
					if key == ui.KeySpace {
						h.KeyRelease(0, key)
					} else {
						h.Key(0, key)
					}
				})
				h.ReleaseButton(release, 0)
				h.ReleaseButton(release, button)
				if !open.Peek() {
					t.Errorf("button %d, inside=%v: first activation for %v was swallowed", button, inside, key)
				}
			}
		}
	}
}

func TestDisclosureScopeReversalBeforeDelivery(t *testing.T) {
	light, dark := theme.Theme(false), theme.Theme(true)
	native := ui.NewSignal(light)
	show, disabled := ui.NewSignal(true), ui.NewSignal(false)
	open := ui.NewSignal(false)
	reads := 0
	h := testkit.New(t, func() {
		ui.Themed(native).Style(s.Width(240)).Children(func() {
			ui.Show(show, func() {
				expandabletext.Text(open, "first\nsecond", expandabletext.Options{
					Lines: 1, MoreLabel: "More", ReduceMotion: true,
					FontSizeFunc: func() float32 {
						reads++
						return 0
					},
				}).Disabled(disabled)
			})
		})
	})
	h.SettleMotion(0)
	native.Set(dark)
	h.Frame()
	native.Set(light)
	reads = 0
	h.Frame()
	if reads != 0 {
		t.Fatalf("reversed theme reached text measurement %d times", reads)
	}
	native.Set(dark)
	disabled.Set(true)
	h.Frame()
	show.Set(false)
	h.Frame()
	native.Set(light)
	disabled.Set(false)
	show.Set(true)
	h.Frame()
	h.SettleMotion(0)
	h.MustClick("More")
	if !open.Peek() {
		t.Fatal("replacement inherited a retired probe's state")
	}
}
