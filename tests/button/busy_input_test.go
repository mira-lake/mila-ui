package button_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestBusyFaceBlocksInputWithinClickableParent(t *testing.T) {
	for _, kind := range []string{"loading", "pixel", "toggle", "mode", "menu", "undo", "slide", "send"} {
		t.Run(kind, func(t *testing.T) {
			busy := ui.NewSignal(false)
			lateDisabled := ui.NewSignal(false)
			confirmed := ui.NewSignal(false)
			selected := ui.NewSignal(false)
			open := ui.NewSignal(false)
			var undo button.UndoButtonState
			parentCalls, calls := 0, 0
			tt := testkit.New(t, func() {
				ui.Column().Children(func() {
					ui.Row().Style(s.Width(240), s.Height(64)).OnClick(func() { parentCalls++ }).Children(func() {
						var b ui.Element
						o := button.Options{Style: button.Style{Busy: busy.Get}, Progress: true}
						switch kind {
						case "loading":
							b = button.LoadingButton("Action", o)
						case "pixel":
							b = button.PixelButton("Action", button.PixelButtonOptions{Style: o.Style})
						case "toggle":
							b = button.ToggleButton(selected, "Action", o)
						case "mode":
							b = button.ModeButton(selected, [2]button.ButtonMode{
								{Label: prop.Str("A"), Icon: icons.Play},
								{Label: prop.Str("B")},
							}, o.Style).Label("Action")
						case "menu":
							b = button.MenuButton(open, "Action", o).Trigger
						case "undo":
							b = button.UndoButton(&undo, "Action", button.UndoButtonOptions{Style: o.Style, OnCommit: func(uint64) { calls++ }})
						case "slide":
							b = button.SlideConfirm(confirmed, "Action", button.SlideConfirmOptions{
								Busy: busy.Get, BusyLabel: prop.Str("Action"), OnConfirm: func() { calls++ },
							})
						case "send":
							b = button.SendButton(button.SendButtonOptions{
								Status: func() button.SendStatus {
									if busy.Get() {
										return button.SendSubmitting
									}
									return button.SendIdle
								},
								Labels: button.SendButtonLabels{Send: prop.Str("Action"), Submitting: prop.Str("Action")},
								OnSend: func() { calls++ },
							})
						}
						if kind == "loading" || kind == "pixel" {
							b.OnClick(func() { calls++ })
						}
						b.Disabled(lateDisabled)
					})
					ui.Button("Next")
				})
			}, testkit.WithSize(280, 120), testkit.WithMode(theme.AppearanceLight))
			r := tt.MustFind("Action")
			// Change availability between pointer-down and release for every kind.
			x, y := r.X+r.W/2, r.Y+r.H/2
			tt.Press(ui.Point{X: x, Y: y}, 0)
			busy.Set(true)
			tt.Frame()
			tt.Release(ui.Point{X: x, Y: y})
			tt.Key(0, ui.KeySpace)
			tt.Key(0, ui.KeyEnter)
			role := ui.RoleButton
			switch kind {
			case "slide":
				role = ui.RoleSlider
			case "toggle", "mode":
				role = ui.RoleToggleButton
			case "menu":
				role = ui.RoleMenuButton
			}
			info, ok := tt.AccessByRole(role, "Action")
			if !ok || !info.Disabled || !info.Busy {
				t.Fatalf("busy semantics: %+v, found=%t", info, ok)
			}
			for _, px := range []float32{r.X + 2, x, r.X + r.W - 2} {
				tt.ClickAt(ui.Point{X: px, Y: y})
			}
			if calls != 0 || parentCalls != 0 || confirmed.Peek() || selected.Peek() || open.Peek() || undo.Phase() != button.UndoIdle {
				t.Fatalf("busy action took input: calls=%d parent=%d confirmed=%t selected=%t open=%t undo=%v", calls, parentCalls, confirmed.Peek(), selected.Peek(), open.Peek(), undo.Phase())
			}
			if kind != "send" {
				tt.Key(0, ui.KeyTab)
				if !tt.Focused("Next") {
					t.Fatal("busy action took a tab stop")
				}
			}
			lateDisabled.Set(true)
			tt.Frame()
			if info, ok := tt.AccessByRole(role, "Action"); !ok || !info.Disabled || info.Focusable {
				t.Fatalf("explicitly disabled semantics: %+v, found=%t", info, ok)
			}
			tt.Key(0, ui.KeyTab)
			if tt.Focused("Action") {
				t.Fatal("disabled action took keyboard focus")
			}
		})
	}
}

func TestStaticBusyNonFocusable(t *testing.T) {
	tt := testkit.New(t, func() {
		ui.Column().Children(func() {
			button.LoadingButton("Saving", button.Options{
				Style: button.Style{Busy: prop.True},
			})
			ui.Button("Next")
		})
	}, testkit.WithSize(240, 100), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	info := tt.MustAccessByRole(ui.RoleButton, "Saving")
	if !info.Disabled || !info.Busy {
		t.Fatalf("static busy semantics: %+v", info)
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Next") {
		t.Fatal("static busy action took a tab stop")
	}
}

func TestBusyReleaseKeepsReducedMotionFace(t *testing.T) {
	busy := ui.NewSignal(false)
	calls := 0
	tt := testkit.New(t, func() {
		style := button.Style{Busy: busy.Get, Variant: button.Primary}
		button.LoadingButton("Submit", button.Options{Style: style}).OnClick(func() { calls++ })
	}, testkit.WithSize(180, 64), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
	r := tt.MustFind("Submit")
	pt := ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}
	face := func() [3]uint8 {
		px := tt.Image().RGBAAt(int(r.X+5), int(pt.Y))
		return [3]uint8{px.R, px.G, px.B}
	}
	idle := face()
	tt.Press(pt, 0)
	busy.Set(true)
	tt.Release(pt)
	tt.Advance(time.Second)
	if calls != 0 || face() != idle || motionPending(tt) {
		t.Fatalf("busy release: calls=%d face=%v want=%v frame=%t anim=%t timers=%d", calls, face(), idle, tt.FrameRequested(), tt.Animating(), tt.Timers())
	}
}

func TestBusyMenuClosesAndRejectsSecondaryClick(t *testing.T) {
	open := ui.NewSignal(false)
	busy := ui.NewSignal(false)
	tt := testkit.New(t, func() {
		m := button.MenuButton(open, "Actions", button.Options{
			Style:    button.Style{Busy: busy.Get},
			Progress: true,
		})
		m.Popup(func(_ ui.Element) {
			m.Item().Label("Choice").Children(func() { ui.Text("Choice") })
		})
	}, testkit.WithSize(240, 140), testkit.WithMode(theme.AppearanceLight))
	if err := tt.Click("Actions"); err != nil || !open.Peek() || !tt.HasText("Choice") {
		t.Fatalf("menu did not open: %v open=%t", err, open.Peek())
	}
	busy.Set(true)
	tt.Frame()
	if open.Peek() || tt.HasText("Choice") {
		t.Fatal("open menu survived becoming busy")
	}
	r := tt.MustFind("Actions")
	tt.RightClickAt(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	info, ok := tt.AccessByRole(ui.RoleMenuButton, "Actions")
	if !ok || !info.Disabled || info.Expanded || open.Peek() || tt.HasText("Choice") {
		t.Fatalf("busy menu opened: %+v open=%t", info, open.Peek())
	}
	busy.Set(false)
	tt.Frame()
	if err := tt.Click("Actions"); err != nil || !open.Peek() || !tt.HasText("Choice") {
		t.Fatalf("menu did not reopen: %v open=%t", err, open.Peek())
	}
}
