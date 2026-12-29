package button_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestMenuDispatch(t *testing.T) {
	for _, kind := range []string{"split", "menu"} {
		for _, input := range []string{"keyboard", "mouse", "touch"} {
			for _, mode := range []string{"direct", "parent", "check", "busy", "enabled"} {
				t.Run(kind+"/"+mode+"/"+input, func(t *testing.T) {
					open, off, checked := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
					calls := 0
					h := testkit.New(t, func() {
						ui.Column().Disabled(func() bool { return mode == "parent" && off.Get() }).Children(func() {
							var p *ui.MenuParts
							o := button.Options{}
							if mode == "busy" {
								o.Style.Busy = off.Get
							}
							if kind == "split" {
								_, p = button.SplitButton(open, "Run", button.SplitOptions{Button: o, MenuLabel: prop.Str("Actions")})
							} else {
								p = button.MenuButton(open, "Actions", o)
							}
							if mode != "parent" && mode != "busy" {
								p.Trigger.Disabled(off)
							}
							p.Popup(func(ui.Element) {
								var item ui.Element
								if mode == "check" {
									item = p.CheckItem(checked)
								} else {
									item = p.Item()
								}
								item.Label("PDF").Children(func() { ui.Text("PDF") }).OnClick(func() { calls++ })
							})
						})
					}, testkit.WithSize(380, 240))
					h.MustFocus("Actions")
					h.Key(0, ui.KeyDown)
					if !open.Peek() || !h.Focused("PDF") {
						t.Fatal("menu not open")
					}
					at := h.MustFind("PDF").Center()
					off.Set(mode != "enabled")
					switch input {
					case "keyboard":
						h.Key(0, ui.KeyEnter)
					case "mouse":
						h.ClickAt(at)
					case "touch":
						h.FingerDown(at)
						h.FingerUp(at)
					}
					want := 0
					if mode == "enabled" {
						want = 1
					}
					if calls != want || checked.Peek() {
						t.Errorf("calls=%d want=%d checked=%v", calls, want, checked.Peek())
					}
				})
			}
		}
	}
}
