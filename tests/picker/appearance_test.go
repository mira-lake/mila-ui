package picker_test

import (
	"image/color"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestOLEDSelectKeepsCurrentMarkWhilePointingAtAnotherChoice(t *testing.T) {
	for _, form := range []struct {
		name    string
		variant picker.SelectVariant
		search  bool
	}{
		{name: "default"},
		{name: "minimal", variant: picker.SelectMinimal},
		{name: "popup search", variant: picker.SelectMinimal, search: true},
	} {
		t.Run(form.name, func(t *testing.T) {
			selected := ui.NewSignal("a")
			query := ui.NewSignal("")
			changes := 0
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(320), s.Padding(20)).Children(func() {
					o := picker.SelectOptions{
						Label:    prop.Str("Channel"),
						Variant:  form.variant,
						OnChange: func() { changes++ },
					}
					if form.search {
						o.Query, o.PopupSearch = query, true
					}
					picker.Select(selected, []picker.SelectOption{
						{ID: "a", Label: "Alpha"},
						{ID: "b", Label: "Beta"},
					}, o)
				})
			}, testkit.WithSize(400, 260), testkit.WithMode(theme.AppearanceBlack))
			tok := h.Tokens().Peek()

			black := color.RGBA{A: 255}
			trigger := h.MustAccessByRole(ui.RolePopUpButton, "Channel")
			r := trigger.Bounds
			if got := h.Image().RGBAAt(int(r.X+r.W-3), int(r.Y+5)); got != black {
				t.Fatalf("idle trigger face = %v", got)
			}
			pickerClickRole(t, h.Tester, ui.RolePopUpButton, "Channel")
			h.Key(0, ui.KeyDown)
			aRow, ok := h.AccessByRole(ui.RoleListItem, "Alpha")
			if !ok || !aRow.Selected {
				t.Fatalf("selected option was lost when the keyboard highlight moved: %+v", aRow)
			}
			bRow, ok := h.AccessByRole(ui.RoleListItem, "Beta")
			if !ok || bRow.Selected {
				t.Fatalf("highlight was mistaken for selection: %+v", bRow)
			}
			checkFaces := func(active, idle ui.Rect, activeFace, idleFace s.Color) {
				t.Helper()
				img := h.Image()
				if got := img.RGBAAt(int(active.X+active.W/2), int(active.Y+active.H/2)); got != pickerPixel(activeFace) {
					t.Fatalf("highlighted face = %v, want %v", got, pickerPixel(activeFace))
				}
				if got := img.RGBAAt(int(idle.X+idle.W/2), int(idle.Y+idle.H/2)); got != pickerPixel(idleFace) {
					t.Fatalf("resting face = %v, want %v", got, pickerPixel(idleFace))
				}
				if got := img.RGBAAt(int(active.X+active.W/2), int(active.Y)); got != pickerPixel(tok.Focus.Ring) {
					t.Fatalf("highlighted edge = %v, want %v", got, pickerPixel(tok.Focus.Ring))
				}
				if got := img.RGBAAt(int(idle.X+idle.W/2), int(idle.Y)); got != pickerPixel(idleFace) {
					t.Fatalf("resting edge = %v, want %v", got, pickerPixel(idleFace))
				}
				r := aRow.Bounds
				for y := int(r.Y + r.H/2 - 8); y < int(r.Y+r.H/2+8); y++ {
					for x := int(r.X + r.W - 27); x < int(r.X+r.W-12); x++ {
						if img.RGBAAt(x, y) == pickerPixel(tok.Selection.Mark) {
							return
						}
					}
				}
				t.Fatal("selected option check mark is missing")
			}
			checkFaces(bRow.Bounds, aRow.Bounds, tok.Surface.Hover, tok.Selection.Surface)
			h.MoveTo(ui.Point{X: aRow.Bounds.X + aRow.Bounds.W/2, Y: aRow.Bounds.Y + aRow.Bounds.H/2})
			checkFaces(aRow.Bounds, bRow.Bounds, tok.Selection.SurfaceHover, tok.Surface.Canvas)
			if selected.Peek() != "a" || changes != 0 {
				t.Fatal("pointing changed the selected value")
			}
			h.Key(0, ui.KeyEscape)
			if !h.Focused("Channel") {
				t.Fatal("Escape did not return focus to the trigger")
			}
		})
	}
}

func TestOLEDTreeSelectShowsKeyboardFocusSeparatelyFromSelection(t *testing.T) {
	selected := ui.NewSignal("a")
	var state picker.TreeSelectState
	h := testkit.New(t, func() {
		theme.WithAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack}), func() {
			picker.TreeSelect(selected, &state, []picker.TreeSelectNode{
				{ID: "a", Label: "Alpha", Selectable: true},
				{ID: "b", Label: "Beta", Selectable: true},
			}, picker.TreeSelectOptions{Label: prop.Str("Project")})
		}).Style(s.Width(320), s.Padding(20))
	}, testkit.WithSize(400, 260), testkit.WithMode(theme.AppearanceBlack))
	tok := h.Tokens().Peek()

	pickerClickRole(t, h.Tester, ui.RolePopUpButton, "Project")
	h.Key(0, ui.KeyDown)
	alpha, ok := h.AccessByRole(ui.RoleTreeItem, "Alpha")
	if !ok || !alpha.Selected || alpha.Focused {
		t.Fatalf("current item lost its separate selection: %+v", alpha)
	}
	beta, ok := h.AccessByRole(ui.RoleTreeItem, "Beta")
	if !ok || beta.Selected || !beta.Focused {
		t.Fatalf("keyboard focus did not reach Beta independently: %+v", beta)
	}
	img := h.Image()
	if r := beta.Bounds; img.RGBAAt(int(r.X+r.W/2), int(r.Y)) != pickerPixel(tok.Focus.Ring) ||
		img.RGBAAt(int(r.X+r.W/2), int(r.Y+r.H/2)) != pickerPixel(tok.Surface.Hover) {
		t.Fatal("keyboard focus lost its semantic ring or hover face")
	}
	selFace := pickerPixel(tok.Selection.Surface)
	if r := alpha.Bounds; img.RGBAAt(int(r.X+r.W/2), int(r.Y+r.H/2)) != selFace ||
		img.RGBAAt(int(r.X+r.W/2), int(r.Y)) != selFace {
		t.Fatalf("selected unfocused tree item expected uniform selection surface %v without outline, got interior=%v edge=%v",
			selFace, img.RGBAAt(int(r.X+r.W/2), int(r.Y+r.H/2)), img.RGBAAt(int(r.X+r.W/2), int(r.Y)))
	}
	h.Key(0, ui.KeyEnter)
	if selected.Peek() != "b" || !h.Focused("Project") {
		t.Fatal("keyboard confirmation did not select Beta and return focus")
	}
}

func pickerPixel(c s.Color) color.RGBA {
	return color.RGBA{R: c.R, G: c.G, B: c.B, A: c.A}
}
