package picker_test

import (
	"image/color"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/picker"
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
			a := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack})
			tok := theme.TokensForAppearance(a)
			selected, query, changes := "a", "", 0
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(a.Theme)
				ui.Column(c).Width(320).Padding(20).Children(func() {
					o := picker.SelectOptions{Label: "Channel", Variant: form.variant, Appearance: a, OnChange: func() { changes++ }}
					if form.search {
						o.Query, o.PopupSearch = &query, true
					}
					picker.Select(c, &selected, []picker.SelectOption{{ID: "a", Label: "Alpha"}, {ID: "b", Label: "Beta"}}, o)
				})
			}, 400, 260)
			black := color.RGBA{A: 255}
			trigger, ok := tt.AccessByRole(ui.RolePopUpButton, "Channel")
			if !ok {
				t.Fatal("missing channel trigger")
			}
			r := trigger.Bounds
			if got := tt.Image().RGBAAt(int(r.X+r.W-3), int(r.Y+5)); got != black {
				t.Fatalf("idle trigger face = %v", got)
			}
			pickerClickRole(t, tt, ui.RolePopUpButton, "Channel")
			tt.Key(0, ui.KeyDown)
			aRow, ok := tt.AccessByRole(ui.RoleOption, "Alpha")
			if !ok || !aRow.Selected {
				t.Fatal("selected option was lost when the keyboard highlight moved")
			}
			bRow, ok := tt.AccessByRole(ui.RoleOption, "Beta")
			if !ok || bRow.Selected {
				t.Fatal("highlight was mistaken for selection")
			}
			checkFaces := func(active, idle ui.Rect, activeFace, idleFace ui.Color) {
				t.Helper()
				img := tt.Image()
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
			tt.Move(aRow.Bounds.X+aRow.Bounds.W/2, aRow.Bounds.Y+aRow.Bounds.H/2)
			checkFaces(aRow.Bounds, bRow.Bounds, tok.Selection.SurfaceHover, tok.Surface.Canvas)
			if selected != "a" || changes != 0 {
				t.Fatal("pointing changed the selected value")
			}
			tt.Key(0, ui.KeyEscape)
			if !tt.Focused("Channel") {
				t.Fatal("Escape did not return focus to the trigger")
			}
		})
	}
}

func TestOLEDTreeSelectShowsKeyboardFocusSeparatelyFromSelection(t *testing.T) {
	a := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack})
	tok := theme.TokensForAppearance(a)
	selected := "a"
	var state picker.TreeSelectState
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(a.Theme)
		ui.Column(c).Width(320).Padding(20).Children(func() {
			picker.TreeSelect(c, &selected, &state, []picker.TreeSelectNode{
				{ID: "a", Label: "Alpha", Selectable: true},
				{ID: "b", Label: "Beta", Selectable: true},
			}, picker.TreeSelectOptions{Label: "Project", Appearance: a})
		})
	}, 400, 260)
	pickerClickRole(t, tt, ui.RolePopUpButton, "Project")
	tt.Key(0, ui.KeyDown)
	alpha, ok := tt.AccessByRole(ui.RoleTreeItem, "Alpha")
	if !ok || !alpha.Selected || alpha.Focused {
		t.Fatalf("current item lost its separate selection: %+v", alpha)
	}
	beta, ok := tt.AccessByRole(ui.RoleTreeItem, "Beta")
	if !ok || beta.Selected || !beta.Focused {
		t.Fatalf("keyboard focus did not reach Beta independently: %+v", beta)
	}
	img := tt.Image()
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
	tt.Key(0, ui.KeyEnter)
	if selected != "b" || !tt.Focused("Project") {
		t.Fatal("keyboard confirmation did not select Beta and return focus")
	}
}

func pickerPixel(c ui.Color) color.RGBA {
	return color.RGBA{R: c.R, G: c.G, B: c.B, A: c.A}
}
