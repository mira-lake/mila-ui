package picker_test

import (
	"image/color"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestTreeMultiChipInsetFromFrameAndPopupRowInset(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
			tok := app.Tokens()
			ids := []string{"a"}
			var st picker.TreeSelectState
			st.SetExpanded("group", true)
			nodes := []picker.TreeSelectNode{
				{
					ID: "group", Label: "Category",
					Children: []picker.TreeSelectNode{
						{ID: "a", Label: "Alpha", Selectable: true},
						{ID: "b", Label: "Beta", Selectable: true},
					},
				},
			}
			var frameBounds ui.Rect
			tt := ui.NewTester(func(c *ui.Context) {
				theme.Adopt(c, app)
				ui.Column(c).Fill().Padding(20).Children(func() {
					frameBounds = picker.TreeMultiSelect(c, &ids, &st, nodes, picker.TreeMultiSelectOptions{
						TreeSelectOptions: picker.TreeSelectOptions{
							Label:     "Scope",
							Clearable: true,
						},
						Cascade: true,
					}).Bounds()
				})
			}, 340, 360)
			tt.Frame()
			img := tt.Image()

			// The summary chip must sit inset inside the frame (at least 2px breathing room below top frame border),
			// never touching or colliding with the outer frame's border line.
			frameInteriorY := int(frameBounds.Y + 2)
			probeX := int(frameBounds.X + 20)
			gotTopGap := img.RGBAAt(probeX, frameInteriorY)
			wantSurface := color.RGBA{R: tok.Surface.Canvas.R, G: tok.Surface.Canvas.G, B: tok.Surface.Canvas.B, A: 255}
			if mode != theme.AppearanceBlack {
				wantSurface = color.RGBA{R: tok.Surface.Inset.R, G: tok.Surface.Inset.G, B: tok.Surface.Inset.B, A: 255}
			}
			if gotTopGap != wantSurface {
				t.Fatalf("mode=%s top gap between outer frame border and value chip = %v, want frame interior %v (chip collided with frame)", mode, gotTopGap, wantSurface)
			}

			// Open popup and confirm tree rows are inset horizontally inside the popup panel and padded at the bottom.
			pickerClickRole(t, tt, ui.RolePopUpButton, "Scope")
			popup, ok := tt.AccessByRole(ui.RolePopup, "")
			if !ok {
				t.Fatal("missing tree popup")
			}
			row, ok := tt.AccessByRole(ui.RoleTreeItem, "Category")
			if !ok {
				t.Fatal("missing Category row")
			}
			lastRow, ok := tt.AccessByRole(ui.RoleTreeItem, "Beta")
			if !ok {
				t.Fatal("missing Beta row")
			}
			if leftInset := row.Bounds.X - popup.Bounds.X; leftInset < 8 {
				t.Fatalf("tree row left inset too tight for focus ring: %.1f (row=%+v popup=%+v)", leftInset, row.Bounds, popup.Bounds)
			}
			if bottomGap := (popup.Bounds.Y + popup.Bounds.H) - (lastRow.Bounds.Y + lastRow.Bounds.H); bottomGap < 8 {
				t.Fatalf("tree popup bottom padding too tight: %.1f (lastRow=%+v popup=%+v)", bottomGap, lastRow.Bounds, popup.Bounds)
			}
		})
	}
}

func TestTreeMultiSelectChipUsesLogicalPaddingUnderChainedRTL(t *testing.T) {
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	tok := app.Tokens()
	wantSurface := color.RGBA{R: tok.Surface.Inset.R, G: tok.Surface.Inset.G, B: tok.Surface.Inset.B, A: 255}
	nodes := []picker.TreeSelectNode{{ID: "a", Label: "Alpha", Selectable: true}}
	ids := []string{"a"}
	var st picker.TreeSelectState
	var frameBounds ui.Rect

	tt := ui.NewTester(func(c *ui.Context) {
		theme.Adopt(c, app)
		ui.Column(c).Fill().Padding(20).Children(func() {
			frame := picker.TreeMultiSelect(c, &ids, &st, nodes, picker.TreeMultiSelectOptions{
				TreeSelectOptions: picker.TreeSelectOptions{Label: "Scope"},
			}).Direction(ui.RightToLeft)
			frameBounds = frame.Bounds()
		})
	}, 340, 120)
	tt.Frame()
	tt.Frame()

	// Under chained RTL, logical PaddingStart(4) moves to the right edge of the trigger
	// so the chip sits inset from the right frame border (at least 4 DIP inside).
	trigger, ok := tt.AccessByRole(ui.RolePopUpButton, "Scope")
	if !ok {
		t.Fatal("missing Scope trigger")
	}
	img := tt.Image()
	midY := int(trigger.Bounds.Y + trigger.Bounds.H/2)
	// Probe 2px inside the right (logical start) edge of the trigger: must be frame surface, not chip.
	if got := img.RGBAAt(int(trigger.Bounds.X+trigger.Bounds.W)-2, midY); got != wantSurface {
		t.Fatalf("chained RTL start-edge gap missing inside trigger %+v (frame=%+v): got=%v want=%v", trigger.Bounds, frameBounds, got, wantSurface)
	}
}
