package overlay_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/colorpicker"
	"github.com/mira-lake/mila-ui/ui/helptip"
	"github.com/mira-lake/mila-ui/ui/notificationcenter"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestPopoverEscapePress(t *testing.T) {
	for _, kind := range []string{"help", "center", "color"} {
		t.Run(kind, func(t *testing.T) {
			ui.TakeTurn(t)
			parent, help := ui.NewSignal(true), ui.NewSignal(false)
			center := notificationcenter.NewState()
			color := colorpicker.NewState(false, colorpicker.FormatHex)
			var opened func() bool
			var trigger ui.Element
			var presses, repeats int
			checkClosed := false
			tt := ui.NewTester(func() {
				ui.Current().SetTheme(theme.Theme(false))
				ui.Dialog(parent, func(ui.Element) {
					ui.Column().OnKey(func(k ui.KeyEvent) bool {
						if k.Key != ui.KeyEscape || opened() {
							return false
						}
						if k.Repeat {
							repeats++
						} else {
							presses++
						}
						return checkClosed
					}).Children(func() {
						switch kind {
						case "help":
							opened = help.Peek
							trigger = helptip.HelpTip(helptip.Options{Label: prop.Str("Help"), Title: prop.Str("Details"), Open: help, Footer: &helptip.Action{Label: "More", OnClick: func() {}}})
						case "center":
							opened = center.Open.Peek
							trigger = notificationcenter.Center(center, notificationcenter.Options{})
						case "color":
							opened = color.Open
							trigger = colorpicker.ColorPicker(color, ui.NewSignal(s.Hex("#123456")), colorpicker.Options{Label: prop.Str("Accent")})
						}
					})
				})
			}, 820, 840)
			defer tt.Close()
			tt.Advance(time.Second)
			for _, panel := range []bool{false, true} {
				tt.Key(0, ui.KeyEnter)
				tt.Advance(time.Second)
				if !opened() {
					t.Fatal("did not open")
				}
				if panel {
					tt.Key(0, ui.KeyTab)
					if kind == "center" { // Skip the close button, whose tooltip takes the first Escape.
						tt.Key(0, ui.KeyTab)
					}
				}
				if trigger.FocusWithin() == panel {
					t.Fatalf("wrong focus before Escape, panel=%t", panel)
				}
				tt.KeyPress(0, ui.KeyEscape)
				tt.Advance(200 * time.Millisecond)
				if opened() || !parent.Peek() {
					t.Fatalf("first Escape panel=%t open=%t parent=%t", panel, opened(), parent.Peek())
				}
				tt.KeyRepeat(0, ui.KeyEscape)
				tt.KeyRelease(0, ui.KeyEscape)
				if !parent.Peek() || repeats != 0 {
					t.Errorf("repeat reached parent, panel=%t", panel)
					return
				}
			}
			checkClosed = true
			tt.KeyPress(0, ui.KeyEscape)
			tt.KeyRepeat(0, ui.KeyEscape)
			tt.KeyRelease(0, ui.KeyEscape)
			if presses != 1 || repeats != 1 {
				t.Fatalf("closed control intercepted host keys: presses=%d repeats=%d", presses, repeats)
			}
			checkClosed = false
			// Returning keyboard focus to the bell can show its own tooltip.
			if _, tip := tt.AccessByRole(ui.RoleTooltip, ""); tip {
				tt.Key(0, ui.KeyEscape)
				if !parent.Peek() || presses != 2 {
					t.Fatal("Escape should dismiss just the returned tooltip")
				}
			}
			presses = 0
			tt.Key(0, ui.KeyEscape)
			if parent.Peek() || presses != 1 {
				t.Fatalf("fresh Escape did not reach dialog: presses=%d", presses)
			}
		})
	}
}
