package colorpicker_test

import (
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/colorpicker"
)

func TestSwatchMutationRespectsHostFocus(t *testing.T) {
	for _, action := range []string{"save", "delete", "move", "drag"} {
		for _, when := range []string{"callback", "flush", "posted", "reject"} {
			t.Run(action+"/"+when, func(t *testing.T) {
				st := colorpicker.NewState(true, colorpicker.FormatHex)
				a, b, c := s.Hex("#445566"), s.Hex("#778899"), s.Hex("#112233")
				color := ui.NewSignal(c)
				name := ui.NewSignal("Draft1")
				palette := ui.NewSignalFunc([]s.Color{a, b}, slices.Equal)
				calls := 0
				h := testkit.New(t, func() {
					ctx := ui.Current()
					ui.Column().Children(func() {
						field := ui.TextInput(name)
						field.Label("Name")
						redirect := func() { field.Focus(); field.SetTextSelection(6, 6) }
						if when == "flush" {
							ui.WatchFunc(palette.Get, func(_, prev []s.Color) {
								if prev != nil {
									redirect()
								}
							}, slices.Equal)
						}
						colorpicker.ColorPicker(st, color, colorpicker.Options{
							MaxSwatches: 3, Swatches: palette.Get,
							OnSwatchesChange: func(next []s.Color) {
								calls++
								switch when {
								case "callback":
									palette.Set(next)
									redirect()
								case "flush":
									palette.Set(next)
								case "posted":
									ctx.Post(func() { redirect(); palette.Set(next) })
								case "reject":
									redirect()
								}
							},
						})
					})
				}, testkit.WithSize(440, 660), testkit.WithReduceMotion(true))
				h.SetLocale("en")
				h.Frame()
				switch action {
				case "save":
					h.MustClick("Save current color")
				case "delete":
					h.MustFocus("Select swatch #445566")
					h.Key(0, ui.KeyDelete)
				case "move":
					h.MustFocus("Select swatch #445566")
					h.Key(ui.Alt, ui.KeyRight)
				case "drag":
					p, q := swatchCenter(t, h, a, 0), swatchCenter(t, h, b, 0)
					h.Press(p, 0)
					h.MoveTo(q)
					h.Release(q)
				}
				h.SettleFrames(3)
				focused := h.Focused("Name")
				h.Key(0, ui.KeyBackspace)
				want := []s.Color{a, b}
				if when != "reject" {
					switch action {
					case "save":
						want = append(want, c)
					case "delete":
						want = want[1:]
					default:
						want = []s.Color{b, a}
					}
				}
				if !focused || calls != 1 || name.Peek() != "Draft" || !slices.Equal(palette.Peek(), want) {
					t.Fatalf("focused=%t calls=%d name=%q palette=%v", focused, calls, name.Peek(), palette.Peek())
				}
			})
		}
	}
}

func TestSwatchDeletionFocusesNeighbor(t *testing.T) {
	h := newSwatchHost(t, []s.Color{s.Hex("#112233"), s.Hex("#445566"), s.Hex("#778899")})
	h.tt.MustFocus("Select swatch #445566")
	h.tt.Key(0, ui.KeyDelete)
	h.tt.SettleFrames(2)
	if !h.tt.Focused("Select swatch #778899") {
		t.Fatal("focus did not move to next swatch")
	}
	h.tt.Key(0, ui.KeyDelete)
	h.tt.SettleFrames(2)
	if !h.tt.Focused("Select swatch #112233") {
		t.Fatal("focus did not move to previous swatch")
	}
}
