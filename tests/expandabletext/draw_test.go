package expandabletext_test

import (
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/expandabletext"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestDisclosureAvailabilityAndCapture(t *testing.T) {
	open, disabled := ui.NewSignal(false), ui.NewSignal(true)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(240)).Children(func() {
			ui.Button("Other")
			expandabletext.Text(open, strings.Repeat("A long paragraph. ", 12), expandabletext.Options{
				Lines: 2, MoreLabel: prop.Str("More"), LessLabel: prop.Str("Less"),
			}).Disabled(disabled)
		})
	}, testkit.WithReduceMotion(true))
	h.Frame()
	b := h.MustFind("More").Center()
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
	h.MustFocus("Less")
	h.Key(0, ui.KeyEnter)
	if open.Peek() {
		t.Fatal("subsequent keyboard activation was blocked")
	}
	h.MustFocus("More")
	h.KeyPress(0, ui.KeySpace)
	open.Set(true)
	h.Frame()
	h.KeyRelease(0, ui.KeySpace)
	if !open.Peek() {
		t.Fatal("Space reversed host expansion")
	}
	h.Key(0, ui.KeySpace)
	if open.Peek() {
		t.Fatal("fresh Space did not collapse text")
	}
	h.SettleMotion(0)
	h.Frame()
	if h.FrameRequested() || h.Timers() != 0 {
		t.Fatal("settled disclosure requested more work")
	}
}

func TestDisclosureKeyboardAfterOffButtonRelease(t *testing.T) {
	for _, key := range []ui.Key{ui.KeyEnter, ui.KeySpace} {
		open := ui.NewSignal(false)
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(240)).Children(func() {
				expandabletext.Text(open, strings.Repeat("A long paragraph. ", 12), expandabletext.Options{
					Lines: 2, MoreLabel: prop.Str("More"), LessLabel: prop.Str("Less"),
				})
			})
		}, testkit.WithReduceMotion(true))
		h.Frame()
		h.MustFocus("More")
		more, ok := h.AccessByRole(ui.RoleButton, "More")
		if !ok {
			t.Fatal("missing disclosure")
		}
		p := more.Bounds.Center()
		h.Press(p, 0)
		h.Release(ui.Point{X: 2, Y: 2})
		if open.Peek() {
			t.Fatalf("off-button release unexpectedly opened disclosure")
		}
		h.Key(0, key)
		if !open.Peek() {
			t.Errorf("first activation for %v after off-button release failed", key)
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
				expandabletext.Text(open, func() string {
					reads++
					return "first\nsecond"
				}, expandabletext.Options{
					Lines: 1, MoreLabel: prop.Str("More"),
				}).Disabled(disabled)
			})
		})
	}, testkit.WithReduceMotion(true))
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
