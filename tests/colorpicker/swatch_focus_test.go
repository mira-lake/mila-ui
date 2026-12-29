package colorpicker_test

import (
	"slices"
	"testing"
	"time"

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

func TestAnimatedSwatchDeletionFocus(t *testing.T) {
	a, b, c := s.Hex("#112233"), s.Hex("#445566"), s.Hex("#778899")
	for _, tc := range []struct {
		name    string
		initial []s.Color
		index   int
		want    string
	}{
		{"middle", []s.Color{a, b, c}, 1, "Select swatch #778899"},
		{"last", []s.Color{a, b}, 1, "Select swatch #112233"},
		{"only", []s.Color{b}, 0, "Save current color"},
		{"duplicate", []s.Color{b, b}, 1, "Select swatch #445566"},
		{"menu", []s.Color{a, b, c}, 1, "Select swatch #778899"},
		{"posted", []s.Color{a, b, c}, 1, "Select swatch #778899"},
		{"redirect", []s.Color{a, b, c}, 1, "Name"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			palette := ui.NewSignalFunc(tc.initial, slices.Equal)
			st := colorpicker.NewState(true, colorpicker.FormatHex)
			h := testkit.New(t, func() {
				ctx := ui.Current()
				ui.Column().Children(func() {
					field := ui.TextInput(ui.NewSignal("Draft")).Label("Name")
					colorpicker.ColorPicker(st, ui.NewSignal(a), colorpicker.Options{
						MaxSwatches: len(tc.initial), Swatches: palette.Get,
						OnSwatchesChange: func(next []s.Color) {
							switch tc.name {
							case "posted", "redirect":
								ctx.Post(func() {
									palette.Set(next)
									if tc.name == "redirect" {
										field.Focus()
									}
								})
							default:
								palette.Set(next)
							}
						},
					})
				})
			}, testkit.WithSize(440, 660), testkit.WithReduceMotion(false))
			h.SetLocale("en")
			h.Advance(time.Second)
			ordinal := 0
			if tc.name == "duplicate" {
				ordinal = 1
			}
			pt := swatchCenter(t, h, tc.initial[tc.index], ordinal)
			if tc.name == "menu" {
				h.RightClickAt(pt)
				h.MustClick("Remove swatch")
			} else {
				h.ClickAt(pt)
				h.Key(0, ui.KeyDelete)
			}
			h.SettleFrames(2)
			if len(palette.Peek()) != len(tc.initial)-1 || !h.Focused(tc.want) {
				t.Fatalf("palette=%v want focus on %q", palette.Peek(), tc.want)
			}
		})
	}
}

func TestSwatchMenuKeepsBackspaceOnPalette(t *testing.T) {
	a, b, c := s.Hex("#112233"), s.Hex("#445566"), s.Hex("#778899")
	for _, tc := range []struct {
		action, focus    string
		order, remaining []s.Color
	}{
		{"Remove swatch", "#778899", []s.Color{a, c}, []s.Color{a}},
		{"Move earlier", "#445566", []s.Color{b, a, c}, []s.Color{a, c}},
		{"Move later", "#445566", []s.Color{a, c, b}, []s.Color{a, c}},
	} {
		t.Run(tc.action, func(t *testing.T) {
			palette := ui.NewSignalFunc([]s.Color{a, b, c}, slices.Equal)
			state := colorpicker.NewState(true, colorpicker.FormatRGB)
			original := s.Hex("#336699")
			color := ui.NewSignal(original)
			calls, changes := 0, 0
			h := testkit.New(t, func() {
				colorpicker.ColorPicker(state, color, colorpicker.Options{
					Swatches:         palette.Get,
					OnChange:         func(s.Color) { changes++ },
					OnSwatchesChange: func(next []s.Color) { calls++; palette.Set(next) },
				})
			}, testkit.WithSize(440, 660), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.SettleFrames(3)
			h.MustClick("Color value")
			h.Key(0, ui.KeyEnd)
			h.Key(0, ui.KeyLeft)
			h.RightClickAt(swatchCenter(t, h, b, 0))
			h.MustClick(tc.action)
			h.SettleFrames(3)
			if calls != 1 || !slices.Equal(palette.Peek(), tc.order) {
				t.Fatal("menu action failed")
			}
			focused := h.Focused("Select swatch " + tc.focus)
			h.Key(0, ui.KeyBackspace)
			h.SettleFrames(2)
			if !focused || calls != 2 || changes != 0 || color.Peek() != original || !slices.Equal(palette.Peek(), tc.remaining) {
				t.Fatalf("tile focused=%t calls=%d OnChange=%d palette=%v", focused, calls, changes, palette.Peek())
			}
		})
	}
}

func TestSwatchKeyboardRemoveOnly(t *testing.T) {
	h := newSwatchHost(t, []s.Color{s.Hex("#112233")})
	tt := h.tt
	tt.MustFocus("Select swatch #112233")
	tt.Key(ui.Shift, ui.KeyF10)
	tt.Key(0, ui.KeyEnd)
	if !tt.Focused("Remove swatch") {
		t.Fatal("menu did not focus removal")
	}
	tt.Key(0, ui.KeyEnter)
	tt.SettleFrames(3)
	const save = "Save current color"
	if h.proposals != 1 || len(h.swatches.Peek()) != 0 || !tt.Focused(save) {
		t.Fatalf("proposals=%d focused=%t", h.proposals, tt.Focused(save))
	}
	// Compare the ring with the same control reached by Tab.
	bounds := tt.MustAccessByRole(ui.RoleButton, save).Bounds
	ring := ui.Rect{X: bounds.X - 4, Y: bounds.Y - 4, W: bounds.W + 8, H: bounds.H + 8}
	before := testkit.CropRGBA(tt.Image(), ring)
	tt.Key(ui.Shift, ui.KeyTab)
	tt.Key(0, ui.KeyTab)
	tt.SettleFrames(2)
	if !tt.Focused(save) || !testkit.ImagesEqual(before, testkit.CropRGBA(tt.Image(), ring)) {
		t.Fatal("keyboard focus did not match Tab")
	}
}
