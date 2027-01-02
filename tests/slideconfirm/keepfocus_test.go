package slideconfirm_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/slideconfirm"
)

func TestSlideConfirmKeepFocusToolbar(t *testing.T) {
	done := ui.NewSignal(false)
	text := ui.NewSignal("draft")
	ancDis := ui.NewSignal(false)
	calls := 0
	var editor ui.Element
	var slider ui.Element

	h := testkit.New(t, func() {
		ui.Column().Style(s.Padding(16), s.Gap(12)).Children(func() {
			editor = ui.TextInputBase(text).Label("Editor").Style(s.Width(240), s.Height(36))
			ui.Row().KeepFocus().Disabled(ancDis).Children(func() {
				slider = slideconfirm.Confirm(done, "Deploy", slideconfirm.Options{
					OnConfirm: func() { calls++ },
				})
			})
		})
	}, testkit.WithSize(420, 220), testkit.WithReduceMotion(true))
	h.Frame()

	editor.Focus()
	h.Frame()
	if !editor.Focused() {
		t.Fatal("editor did not take initial focus")
	}

	r := slider.Bounds()
	start := slideHandleCenter(r, false)
	end := ui.Point{X: r.X + r.W - 8, Y: start.Y}

	h.Press(start, 0)
	h.MoveTo(end)
	h.Release(end)
	h.Frame()

	if !done.Peek() || calls != 1 {
		t.Fatalf("SlideConfirm in KeepFocus toolbar did not confirm: done=%v calls=%d", done.Peek(), calls)
	}
	if !editor.Focused() || ui.Untrack(slider.Focused) {
		t.Fatalf("SlideConfirm in KeepFocus toolbar stole focus: editorFocused=%v sliderFocused=%v",
			editor.Focused(), ui.Untrack(slider.Focused))
	}

	// Sub-threshold drag must not confirm and must preserve external editor focus.
	done.Set(false)
	h.Frame()
	mid := ui.Point{X: r.X + r.W*0.4, Y: start.Y}
	h.Press(start, 0)
	h.MoveTo(mid)
	h.Release(mid)
	h.Advance(200 * time.Millisecond)
	if done.Peek() || calls != 1 || !editor.Focused() {
		t.Fatalf("sub-threshold drag in KeepFocus toolbar confirmed: done=%v calls=%d editorFocused=%v",
			done.Peek(), calls, editor.Focused())
	}

	// Vertical excursion beyond one track height must cancel.
	h.Press(start, 0)
	h.MoveTo(ui.Point{X: end.X, Y: start.Y + r.H*2})
	h.Release(ui.Point{X: end.X, Y: start.Y + r.H*2})
	h.Frame()
	if done.Peek() || calls != 1 || !editor.Focused() {
		t.Fatalf("off-axis drag in KeepFocus toolbar confirmed: done=%v calls=%d", done.Peek(), calls)
	}

	// Synchronous ancestor disable right before release (no Frame) must block confirmation.
	h.Press(start, 0)
	h.MoveTo(end)
	ancDis.Set(true)
	h.Release(end)
	h.Frame()
	if done.Peek() || calls != 1 || !editor.Focused() {
		t.Fatalf("disabled KeepFocus SlideConfirm confirmed: done=%v calls=%d editorFocused=%v",
			done.Peek(), calls, editor.Focused())
	}
}

func TestSlideConfirmKeepFocusEscapeCancelsAndRearms(t *testing.T) {
	done := ui.NewSignal(false)
	text := ui.NewSignal("draft")
	calls, hostEsc := 0, 0
	var editor, slider ui.Element

	h := testkit.New(t, func() {
		ui.Shortcut(0, ui.KeyEscape, func() { hostEsc++ })
		ui.Column().Style(s.Padding(16), s.Gap(12)).Children(func() {
			editor = ui.TextInputBase(text).Label("Editor").Style(s.Width(240), s.Height(36))
			ui.Row().KeepFocus().Children(func() {
				slider = slideconfirm.Confirm(done, "Deploy", slideconfirm.Options{
					OnConfirm: func() { calls++ },
				})
			})
		})
	}, testkit.WithSize(420, 220), testkit.WithReduceMotion(true))
	h.Frame()

	editor.Focus()
	h.Frame()
	r := slider.Bounds()
	start := slideHandleCenter(r, false)
	end := ui.Point{X: r.X + r.W - 8, Y: start.Y}

	h.Press(start, 0)
	h.MoveTo(end)
	h.Key(0, ui.KeyEscape)
	h.Release(end)
	h.Frame()

	if done.Peek() || calls != 0 {
		t.Fatalf("Escape did not cancel KeepFocus SlideConfirm: done=%v calls=%d", done.Peek(), calls)
	}
	if !editor.Focused() {
		t.Fatal("Escape during KeepFocus SlideConfirm disturbed editor focus")
	}
	if hostEsc != 1 {
		t.Fatalf("KeepFocus Escape was consumed instead of reaching host: hostEsc=%d", hostEsc)
	}

	// Next fresh drag must confirm normally.
	h.Press(start, 0)
	h.MoveTo(end)
	h.Release(end)
	h.Frame()
	if !done.Peek() || calls != 1 || !editor.Focused() {
		t.Fatalf("fresh KeepFocus SlideConfirm after Escape: done=%v calls=%d editorFocused=%v",
			done.Peek(), calls, editor.Focused())
	}
}

func TestSlideConfirmOnFocusRedirectDoesNotConfirm(t *testing.T) {
	for _, mode := range []string{"redirect", "blur"} {
		t.Run(mode, func(t *testing.T) {
			done := ui.NewSignal(false)
			calls := 0
			var dest, slider ui.Element
			var ctx *ui.Context

			h := testkit.New(t, func() {
				ctx = ui.Current()
				ui.Column().Style(s.Padding(16), s.Gap(12)).Children(func() {
					dest = ui.Button("Dest")
					slider = slideconfirm.Confirm(done, "Deploy", slideconfirm.Options{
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
			}, testkit.WithSize(420, 220), testkit.WithReduceMotion(true))
			h.Frame()

			r := slider.Bounds()
			start := slideHandleCenter(r, false)
			end := ui.Point{X: r.X + r.W - 8, Y: start.Y}
			h.Press(start, 0)
			h.MoveTo(end)
			h.Release(end)
			h.Frame()

			if done.Peek() || calls != 0 {
				t.Fatalf("mode=%s: synchronous focus loss on press confirmed SlideConfirm: done=%v calls=%d",
					mode, done.Peek(), calls)
			}
		})
	}
}

func TestSlideConfirmKeepFocusZeroFrameHiddenAndNormalIgnoreInput(t *testing.T) {
	for _, target := range []string{"ancestor-hidden", "track-hidden"} {
		t.Run(target, func(t *testing.T) {
			done := ui.NewSignal(false)
			hidden := ui.NewSignal(false)
			text := ui.NewSignal("draft")
			calls := 0
			var editor, slider ui.Element

			h := testkit.New(t, func() {
				ui.Column().Style(s.Padding(16), s.Gap(12)).Children(func() {
					editor = ui.TextInputBase(text).Label("Editor").Style(s.Width(240), s.Height(36))
					row := ui.Row().KeepFocus()
					if target == "ancestor-hidden" {
						row.Hidden(hidden)
					}
					row.Children(func() {
						slider = slideconfirm.Confirm(done, "Deploy", slideconfirm.Options{
							OnConfirm: func() { calls++ },
						})
						if target == "track-hidden" {
							slider.Hidden(hidden)
						}
					})
				})
			}, testkit.WithSize(420, 220), testkit.WithReduceMotion(true))
			h.Frame()

			editor.Focus()
			h.Frame()
			r := slider.Bounds()
			start := slideHandleCenter(r, false)
			end := ui.Point{X: r.X + r.W - 8, Y: start.Y}

			h.Press(start, 0)
			h.MoveTo(end)
			hidden.Set(true)
			h.Release(end)
			h.Frame()
			h.Frame()

			if done.Peek() || calls != 0 {
				t.Fatalf("%s: zero-frame hidden KeepFocus SlideConfirm still confirmed: done=%v calls=%d",
					target, done.Peek(), calls)
			}
			if !editor.Focused() {
				t.Fatalf("%s: disturbed editor focus", target)
			}
		})
	}

	t.Run("normal-container-ignore-input-blocks", func(t *testing.T) {
		done := ui.NewSignal(false)
		ignore := ui.NewSignal(false)
		calls := 0
		var slider ui.Element

		h := testkit.New(t, func() {
			ui.Row().IgnoreInput(ignore).Style(s.Padding(16)).Children(func() {
				slider = slideconfirm.Confirm(done, "Deploy", slideconfirm.Options{
					OnConfirm: func() { calls++ },
				})
			})
		}, testkit.WithSize(420, 140), testkit.WithReduceMotion(true))
		h.Frame()

		r := slider.Bounds()
		start := slideHandleCenter(r, false)
		end := ui.Point{X: r.X + r.W - 8, Y: start.Y}
		h.Press(start, 0)
		h.MoveTo(end)
		ignore.Set(true)
		h.Release(end)
		h.Frame()

		if done.Peek() || calls != 0 {
			t.Fatalf("normal container IgnoreInput(true) still confirmed SlideConfirm: done=%v calls=%d",
				done.Peek(), calls)
		}
	})
}
