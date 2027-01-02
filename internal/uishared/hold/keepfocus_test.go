package hold

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/internaltest"
)

func TestKeepFocusPointerHoldConfirmsWithoutStealingFocus(t *testing.T) {
	ui.TakeTurn(t)
	const duration = 300 * time.Millisecond
	text := ui.NewSignal("draft")
	ancDis := ui.NewSignal(false)
	fired := 0
	var editor ui.Element
	var btn ui.Element
	var binding *Binding

	tt := ui.NewTester(func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12), s.Gap(12)).Children(func() {
			editor = ui.TextInputBase(text).Label("Editor").Style(s.Width(160), s.Height(32))
			ui.Row().KeepFocus().Disabled(ancDis).Children(func() {
				btn = ui.ButtonBase().Style(s.Width(80), s.Height(36))
				binding = Bind(btn, Options{
					Duration:  func() time.Duration { return duration },
					OnConfirm: func() { fired++ },
				})
			})
		})
	}, 220, 140)
	t.Cleanup(func() {
		internaltest.AssertClean(t, tt)
		tt.Close()
	})

	editor.Focus()
	tt.Frame()
	if !editor.Focused() {
		t.Fatal("editor did not take initial focus")
	}

	pt := btn.Bounds().Center()
	tt.Press(pt, 0)
	tt.Advance(duration + 50*time.Millisecond)
	tt.Release(pt)

	if fired != 1 {
		t.Fatalf("KeepFocus pointer hold fired %d times, want 1", fired)
	}
	if !editor.Focused() || btn.Focused() {
		t.Fatalf("KeepFocus pointer hold disturbed focus: editorFocused=%v btnFocused=%v", editor.Focused(), btn.Focused())
	}

	// Ancestor disable mid-hold without an intervening frame must still block confirmation.
	tt.Press(pt, 0)
	tt.Advance(duration / 2)
	if binding.Start().Peek().IsZero() {
		t.Fatal("second KeepFocus pointer hold did not start")
	}
	ancDis.Set(true)
	tt.Advance(duration)
	tt.Release(pt)
	if fired != 1 || !binding.Start().Peek().IsZero() {
		t.Fatalf("disabled KeepFocus hold confirmed: fired=%d start=%v", fired, binding.Start().Peek())
	}
	if !editor.Focused() {
		t.Fatal("disabled KeepFocus hold disturbed editor focus")
	}
}

func TestKeepFocusPointerHoldEscapeCancelsAndRearms(t *testing.T) {
	ui.TakeTurn(t)
	const duration = 300 * time.Millisecond
	text := ui.NewSignal("draft")
	fired := 0
	var editor, btn ui.Element

	tt := ui.NewTester(func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12), s.Gap(12)).Children(func() {
			editor = ui.TextInputBase(text).Label("Editor").Style(s.Width(160), s.Height(32))
			ui.Row().KeepFocus().Children(func() {
				btn = ui.ButtonBase().Style(s.Width(80), s.Height(36))
				Bind(btn, Options{
					Duration:  func() time.Duration { return duration },
					OnConfirm: func() { fired++ },
				})
			})
		})
	}, 220, 140)
	t.Cleanup(func() {
		internaltest.AssertClean(t, tt)
		tt.Close()
	})

	editor.Focus()
	tt.Frame()

	pt := btn.Bounds().Center()
	tt.Press(pt, 0)
	tt.Advance(100 * time.Millisecond)
	tt.Key(0, ui.KeyEscape)
	tt.Advance(duration + 50*time.Millisecond)
	tt.Release(pt)

	if fired != 0 {
		t.Fatalf("Escape did not cancel KeepFocus pointer hold: fired=%d", fired)
	}
	if !editor.Focused() {
		t.Fatal("Escape during KeepFocus pointer hold disturbed editor focus")
	}

	// Next fresh hold must confirm normally.
	tt.Press(pt, 0)
	tt.Advance(duration + 50*time.Millisecond)
	tt.Release(pt)
	if fired != 1 || !editor.Focused() {
		t.Fatalf("fresh KeepFocus hold after Escape: fired=%d editorFocused=%v", fired, editor.Focused())
	}
}

func TestNormalFocusRedirectOnPressDoesNotStartHold(t *testing.T) {
	for _, mode := range []string{"redirect", "blur"} {
		t.Run(mode, func(t *testing.T) {
			ui.TakeTurn(t)
			const duration = 300 * time.Millisecond
			fired := 0
			var dest, btn ui.Element
			var ctx *ui.Context

			tt := ui.NewTester(func() {
				ctx = ui.Current()
				ui.Row().Style(s.Padding(12), s.Gap(12)).Children(func() {
					dest = ui.Button("Dest")
					btn = ui.ButtonBase().Style(s.Width(80), s.Height(36))
					Bind(btn, Options{
						Duration:  func() time.Duration { return duration },
						OnConfirm: func() { fired++ },
					})
					btn.OnFocus(func(on bool) {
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
			}, 260, 100)
			t.Cleanup(func() {
				internaltest.AssertClean(t, tt)
				tt.Close()
			})

			pt := btn.Bounds().Center()
			tt.Press(pt, 0)
			tt.Advance(duration + 50*time.Millisecond)
			tt.Release(pt)
			if fired != 0 {
				t.Fatalf("mode=%s: synchronous focus loss on press still confirmed hold (fired=%d)", mode, fired)
			}
		})
	}
}
