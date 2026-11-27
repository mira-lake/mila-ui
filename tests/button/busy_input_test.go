package button_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestBusyFaceBlocksInputWithinClickableParent(t *testing.T) {
	for _, kind := range []string{"loading", "pixel", "toggle", "mode", "menu", "undo", "slide", "send"} {
		t.Run(kind, func(t *testing.T) {
			var busy, lateDisabled, confirmed, selected, open bool
			var undo button.UndoButtonState
			parentCalls, calls := 0, 0
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Column(c).Children(func() {
					ui.Row(c).Size(240, 64).OnClick(func() { parentCalls++ }).Children(func() {
						var b ui.Element
						o := button.Options{Style: button.Style{Busy: busy}, Progress: true}
						switch kind {
						case "loading":
							b = button.LoadingButton(c, "Action", o)
						case "pixel":
							b = button.PixelButton(c, "Action", button.PixelButtonOptions{Style: o.Style})
						case "toggle":
							b = button.ToggleButton(c, &selected, "Action", o)
						case "mode":
							b = button.ModeButton(c, &selected, button.ButtonMode{Label: "A", Icon: icons.Play()}, button.ButtonMode{Label: "B"}, o.Style).Label("Action")
						case "menu":
							b = button.MenuButton(c, &open, "Action", o).Trigger
						case "undo":
							b = button.UndoButton(c, &undo, "Action", button.UndoButtonOptions{Style: o.Style, OnCommit: func(uint64) { calls++ }})
						case "slide":
							b = button.SlideConfirm(c, &confirmed, "Action", button.SlideConfirmOptions{
								Busy: busy, BusyLabel: "Action", OnConfirm: func() { calls++ },
							})
						case "send":
							status := button.SendIdle
							if busy {
								status = button.SendSubmitting
							}
							b = button.SendButton(c, button.SendButtonOptions{
								Status: status, Labels: button.SendButtonLabels{Send: "Action", Submitting: "Action"},
								OnSend: func() { calls++ },
							})
						}
						if kind == "loading" || kind == "pixel" {
							b.OnClick(func() { calls++ })
						}
						if lateDisabled {
							b.Disabled(true)
						}
					})
					ui.Button(c, "Next")
				})
			}, 280, 120)
			r, ok := tt.Find("Action")
			if !ok {
				t.Fatal("missing action")
			}
			// Change availability between pointer-down and release.
			x, y := r.X+r.W/2, r.Y+r.H/2
			tt.Press(x, y)
			busy = true
			tt.Frame()
			tt.Release(x, y)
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
			if !ok || !info.Disabled || !info.Busy || info.Focusable != (kind == "send") {
				t.Fatalf("busy semantics: %+v, found=%t", info, ok)
			}
			for _, px := range []float32{r.X + 2, x, r.X + r.W - 2} {
				tt.ClickAt(px, y)
			}
			if calls != 0 || parentCalls != 0 || confirmed || selected || open || undo.Phase() != button.UndoIdle {
				t.Fatalf("busy action took input: calls=%d parent=%d confirmed=%t selected=%t open=%t undo=%v", calls, parentCalls, confirmed, selected, open, undo.Phase())
			}
			lateDisabled = true
			tt.Frame()
			if info, ok := tt.AccessByRole(role, "Action"); !ok || !info.Disabled || info.Focusable {
				t.Fatalf("explicitly disabled semantics: %+v, found=%t", info, ok)
			}
			tt.Key(0, ui.KeyTab)
			if !tt.Focused("Next") {
				t.Fatal("disabled action took a tab stop")
			}
		})
	}
}

func TestBusyReleaseKeepsReducedMotionFace(t *testing.T) {
	var busy, nativeDisabled bool
	calls := 0
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		style := button.Style{Busy: busy, ReduceMotion: true, Variant: button.Primary}
		b := button.LoadingButton(c, "Submit", button.Options{Style: style})
		nativeDisabled = b.IsDisabled()
		if b.Clicked() {
			calls++
		}
		b.OnClick(func() { calls++ })
	}, 180, 64)
	r, ok := tt.Find("Submit")
	if !ok {
		t.Fatal("missing button")
	}
	x, y := r.X+r.W/2, r.Y+r.H/2
	face := func() [3]uint8 {
		px := tt.Image().RGBAAt(int(r.X+5), int(y))
		return [3]uint8{px.R, px.G, px.B}
	}
	idle := face()
	tt.Press(x, y)
	busy = true
	tt.Release(x, y)
	tt.Advance(time.Second)
	if calls != 0 || nativeDisabled || face() != idle || tt.FramePending() {
		t.Fatalf("busy release: calls=%d disabled=%t face=%v want=%v pending=%t", calls, nativeDisabled, face(), idle, tt.FramePending())
	}
}

func TestBusyMenuClosesAndRejectsSecondaryClick(t *testing.T) {
	var open, busy bool
	tt := ui.NewTester(func(c *ui.Context) {
		m := button.MenuButton(c, &open, "Actions", button.Options{Style: button.Style{Busy: busy}, Progress: true})
		m.Popup(func(panel ui.Element) {
			m.Item().Label("Choice").Children(func() { ui.Text(c, "Choice") })
		})
	}, 240, 140)
	if err := tt.Click("Actions"); err != nil || !open || !tt.HasText("Choice") {
		t.Fatalf("menu did not open: %v", err)
	}
	busy = true
	tt.Frame()
	if open || tt.HasText("Choice") {
		t.Fatal("open menu survived becoming busy")
	}
	r, ok := tt.Find("Actions")
	if !ok {
		t.Fatal("missing menu button")
	}
	tt.RightClickAt(r.X+r.W/2, r.Y+r.H/2)
	info, ok := tt.AccessByRole(ui.RoleMenuButton, "Actions")
	if !ok || !info.Disabled || info.Expanded || open || tt.HasText("Choice") {
		t.Fatalf("busy menu opened: %+v open=%t", info, open)
	}
	busy = false
	tt.Frame()
	if err := tt.Click("Actions"); err != nil || !open || !tt.HasText("Choice") {
		t.Fatalf("menu did not reopen: %v", err)
	}
}
