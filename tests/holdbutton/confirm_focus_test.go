package holdbutton_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/holdbutton"
)

func TestConfirmedControlKeepsKeyboardFocus(t *testing.T) {
	for _, tc := range []struct {
		key  ui.Key
		mods ui.Modifiers
		next string
	}{
		{ui.KeyEnter, 0, "After"},
		{ui.KeySpace, ui.Shift, "Before"},
	} {
		t.Run(tc.next, func(t *testing.T) {
			done := ui.NewSignal(false)
			var control ui.Element
			calls, submits := 0, 0
			h := testkit.New(t, func() {
				ui.Shortcut(0, tc.key, func() { submits++ })
				ui.Column().Children(func() {
					ui.Button("Before")
					control = holdbutton.Button(done, "Confirm", holdbutton.Options{OnConfirm: func() { calls++ }})
					ui.Button("After")
				})
			}, testkit.WithReduceMotion(true))
			h.Key(0, ui.KeyTab)
			h.Key(0, ui.KeyTab)
			for i := 1; i <= 2; i++ {
				h.KeyPress(0, tc.key)
				h.Advance(700 * time.Millisecond)
				if !done.Peek() || calls != i || !control.FocusVisible() {
					t.Fatalf("hold %d: calls=%d focused=%t visible=%t", i, calls, control.Focused(), control.FocusVisible())
				}
				h.KeyRepeat(0, tc.key)
				if i == 1 {
					done.Set(false)
					h.Frame()
					h.KeyRepeat(0, tc.key)
					h.Advance(700 * time.Millisecond)
					if done.Peek() {
						t.Fatal("reset restarted the hold before release")
					}
				}
				h.KeyRelease(0, tc.key)
				if calls != i || submits != 0 {
					t.Fatalf("calls=%d submits=%d", calls, submits)
				}
			}
			h.Key(tc.mods, ui.KeyTab)
			if !h.Focused(tc.next) {
				t.Fatal("Tab did not reach", tc.next)
			}
		})
	}
}

func TestPointerConfirmationKeepsRingHidden(t *testing.T) {
	done, busy := ui.NewSignal(false), ui.NewSignal(false)
	var b, before ui.Element
	h := testkit.New(t, func() {
		ui.Column().Children(func() {
			before = ui.Button("Before")
			b = holdbutton.Button(done, "Confirm", holdbutton.Options{Style: button.Style{NoTabStop: true, Busy: busy.Get}})
			ui.Button("After")
		})
	})
	h.MustFocus("Confirm")
	busy.Set(true)
	h.Frame()
	if b.Focused() {
		t.Fatal("busy button kept focus")
	}
	busy.Set(false)
	h.Frame()
	for _, touch := range []bool{false, true} {
		at := b.Bounds().Center()
		if touch {
			h.FingerDown(at)
		} else {
			h.Press(at, 0)
		}
		h.Advance(700 * time.Millisecond)
		if !done.Peek() || b.FocusVisible() {
			t.Fatalf("touch=%t confirmed=%t visible=%t", touch, done.Peek(), b.FocusVisible())
		}
		done.Set(false)
		h.Frame()
		h.Advance(700 * time.Millisecond)
		if touch {
			h.FingerUp(at)
		} else {
			h.Release(at)
		}
		if done.Peek() {
			t.Fatal("unreleased press confirmed twice")
		}
		before.Focus()
		h.Key(0, ui.KeyTab)
		if !h.Focused("After") {
			t.Fatal("reset made a NoTabStop button tabbable")
		}
	}
}
