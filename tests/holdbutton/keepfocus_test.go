package holdbutton_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/holdbutton"
)

func TestHoldButtonKeepFocusToolbar(t *testing.T) {
	done := ui.NewSignal(false)
	text := ui.NewSignal("draft")
	ancDis := ui.NewSignal(false)
	calls := 0
	var editor ui.Element
	var btn ui.Element

	h := testkit.New(t, func() {
		ui.Column().Style(s.Padding(16), s.Gap(12)).Children(func() {
			editor = ui.TextInputBase(text).Label("Editor").Style(s.Width(240), s.Height(36))
			ui.Row().KeepFocus().Disabled(ancDis).Children(func() {
				btn = holdbutton.Button(done, "Delete", holdbutton.Options{
					Duration:  300 * time.Millisecond,
					OnConfirm: func() { calls++ },
				})
			})
		})
	}, testkit.WithSize(400, 200), testkit.WithReduceMotion(true))
	h.Frame()

	editor.Focus()
	h.Frame()
	if !editor.Focused() {
		t.Fatal("editor did not take initial focus")
	}

	center := btn.Bounds().Center()
	h.Press(center, 0)
	h.Advance(400 * time.Millisecond)
	h.Release(center)
	h.Frame()

	if !done.Peek() || calls != 1 {
		t.Fatalf("HoldButton in KeepFocus toolbar did not confirm: done=%v calls=%d", done.Peek(), calls)
	}
	if !editor.Focused() || ui.Untrack(btn.Focused) {
		t.Fatalf("HoldButton in KeepFocus toolbar stole focus: editorFocused=%v btnFocused=%v",
			editor.Focused(), ui.Untrack(btn.Focused))
	}

	// Early release must cancel cleanly.
	done.Set(false)
	h.Frame()
	h.Press(center, 0)
	h.Advance(120 * time.Millisecond)
	h.Release(center)
	h.Advance(400 * time.Millisecond)
	if done.Peek() || calls != 1 || !editor.Focused() {
		t.Fatalf("early release in KeepFocus toolbar confirmed or lost focus: done=%v calls=%d editorFocused=%v",
			done.Peek(), calls, editor.Focused())
	}

	// Moving off button mid-hold must cancel.
	h.Press(center, 0)
	h.Advance(120 * time.Millisecond)
	h.MoveTo(ui.Point{X: 4, Y: 4})
	h.Advance(400 * time.Millisecond)
	h.Release(ui.Point{X: 4, Y: 4})
	if done.Peek() || calls != 1 || !editor.Focused() {
		t.Fatalf("leaving KeepFocus HoldButton mid-hold confirmed: done=%v calls=%d", done.Peek(), calls)
	}

	// Synchronous ancestor disable mid-hold without Frame before deadline must cancel.
	h.Press(center, 0)
	h.Advance(150 * time.Millisecond)
	ancDis.Set(true)
	h.Advance(300 * time.Millisecond)
	h.Release(center)
	if done.Peek() || calls != 1 || !editor.Focused() {
		t.Fatalf("disabled ancestor KeepFocus HoldButton confirmed: done=%v calls=%d editorFocused=%v",
			done.Peek(), calls, editor.Focused())
	}
}

func TestHoldButtonKeepFocusEscapeCancelsAndRearms(t *testing.T) {
	done := ui.NewSignal(false)
	text := ui.NewSignal("draft")
	calls, hostEsc := 0, 0
	var editor, btn ui.Element

	h := testkit.New(t, func() {
		ui.Shortcut(0, ui.KeyEscape, func() { hostEsc++ })
		ui.Column().Style(s.Padding(16), s.Gap(12)).Children(func() {
			editor = ui.TextInputBase(text).Label("Editor").Style(s.Width(240), s.Height(36))
			ui.Row().KeepFocus().Children(func() {
				btn = holdbutton.Button(done, "Delete", holdbutton.Options{
					Duration:  300 * time.Millisecond,
					OnConfirm: func() { calls++ },
				})
			})
		})
	}, testkit.WithSize(400, 200), testkit.WithReduceMotion(true))
	h.Frame()

	editor.Focus()
	h.Frame()
	center := btn.Bounds().Center()

	h.Press(center, 0)
	h.Advance(100 * time.Millisecond)
	h.Key(0, ui.KeyEscape)
	h.Advance(350 * time.Millisecond)
	h.Release(center)
	h.Frame()

	if done.Peek() || calls != 0 {
		t.Fatalf("Escape did not cancel KeepFocus HoldButton: done=%v calls=%d", done.Peek(), calls)
	}
	if !editor.Focused() {
		t.Fatal("Escape during KeepFocus HoldButton disturbed editor focus")
	}
	if hostEsc != 1 {
		t.Fatalf("KeepFocus Escape was consumed instead of reaching host: hostEsc=%d", hostEsc)
	}

	// Next fresh press must confirm cleanly.
	h.Press(center, 0)
	h.Advance(350 * time.Millisecond)
	h.Release(center)
	h.Frame()
	if !done.Peek() || calls != 1 || !editor.Focused() {
		t.Fatalf("fresh KeepFocus HoldButton after Escape: done=%v calls=%d editorFocused=%v",
			done.Peek(), calls, editor.Focused())
	}
}

func TestHoldButtonOnFocusRedirectDoesNotConfirm(t *testing.T) {
	for _, mode := range []string{"redirect", "blur"} {
		t.Run(mode, func(t *testing.T) {
			done := ui.NewSignal(false)
			calls := 0
			var dest, btn ui.Element
			var ctx *ui.Context

			h := testkit.New(t, func() {
				ctx = ui.Current()
				ui.Row().Style(s.Padding(16), s.Gap(12)).Children(func() {
					dest = ui.Button("Dest")
					btn = holdbutton.Button(done, "Delete", holdbutton.Options{
						Duration:  300 * time.Millisecond,
						OnConfirm: func() { calls++ },
					}).OnFocus(func(on bool) {
						if !on {
							return
						}
						if mode == "redirect" {
							dest.Focus()
						} else {
							ctx.Blur()
						}
					})
				})
			}, testkit.WithSize(400, 140), testkit.WithReduceMotion(true))
			h.Frame()

			center := btn.Bounds().Center()
			h.Press(center, 0)
			h.Advance(400 * time.Millisecond)
			h.Release(center)
			h.Frame()

			if done.Peek() || calls != 0 {
				t.Fatalf("mode=%s: synchronous focus loss on press confirmed HoldButton: done=%v calls=%d",
					mode, done.Peek(), calls)
			}
		})
	}
}

func TestHoldButtonCallerObserveInputPreservesFocusRedirectGuard(t *testing.T) {
	for _, mode := range []string{"redirect", "blur"} {
		t.Run(mode, func(t *testing.T) {
			done := ui.NewSignal(false)
			calls := 0
			downs := 0
			var dest, btn ui.Element
			var ctx *ui.Context

			h := testkit.New(t, func() {
				ctx = ui.Current()
				ui.Row().Style(s.Padding(16), s.Gap(12)).Children(func() {
					dest = ui.Button("Dest")
					btn = holdbutton.Button(done, "Delete", holdbutton.Options{
						Duration:  300 * time.Millisecond,
						OnConfirm: func() { calls++ },
					}).ObserveInput(func(ev ui.InputEvent) {
						if ev.Kind == ui.InputPointerDown {
							downs++
						}
					}).OnFocus(func(on bool) {
						if !on {
							return
						}
						if mode == "redirect" {
							dest.Focus()
						} else {
							ctx.Blur()
						}
					})
				})
			}, testkit.WithSize(400, 140), testkit.WithReduceMotion(true))
			h.Frame()

			center := btn.Bounds().Center()
			h.Press(center, 0)
			h.Advance(400 * time.Millisecond)
			h.Release(center)
			h.Frame()

			if downs != 1 {
				t.Fatalf("mode=%s: caller ObserveInput saw %d pointer downs, want 1", mode, downs)
			}
			if done.Peek() || calls != 0 {
				t.Fatalf("mode=%s: caller ObserveInput bypassed focus-redirect guard: done=%v calls=%d",
					mode, done.Peek(), calls)
			}
		})
	}
}
