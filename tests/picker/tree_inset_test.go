package picker_test

import (
	"image/color"
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestTreeMultiChipInsetFromFrameAndPopupRowInset(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			ids := ui.NewSignalFunc([]string{"a"}, slices.Equal)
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
			var frameEl ui.Element
			h := testkit.New(t, func() {
				ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(20)).Children(func() {
					frameEl = picker.TreeMultiSelect(ids, &st, nodes, picker.TreeMultiSelectOptions{
						TreeSelectOptions: picker.TreeSelectOptions{
							Label:     prop.Str("Scope"),
							Clearable: true,
						},
						Cascade: true,
					})
				})
			}, testkit.WithSize(340, 360), testkit.WithMode(mode))
			tok := h.Tokens().Peek()
			h.Frame()
			frameBounds := frameEl.Bounds()
			img := h.Image()

			frameInteriorY := int(frameBounds.Y + 2)
			probeX := int(frameBounds.X + 20)
			gotTopGap := img.RGBAAt(probeX, frameInteriorY)
			wantSurface := color.RGBA{R: tok.Surface.Canvas.R, G: tok.Surface.Canvas.G, B: tok.Surface.Canvas.B, A: 255}
			if mode != theme.AppearanceBlack {
				face := tok.FieldSurface()
				wantSurface = color.RGBA{R: face.R, G: face.G, B: face.B, A: 255}
			}
			if gotTopGap != wantSurface {
				t.Fatalf("mode=%s top gap between outer frame border and value chip = %v, want frame interior %v (chip collided with frame)", mode, gotTopGap, wantSurface)
			}

			pickerClickRole(t, h.Tester, ui.RolePopUpButton, "Scope")
			popup := h.MustAccessByRole(ui.RolePopup, "")
			row := h.MustAccessByRole(ui.RoleTreeItem, "Category")
			lastRow := h.MustAccessByRole(ui.RoleTreeItem, "Beta")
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
	nodes := []picker.TreeSelectNode{{ID: "a", Label: "Alpha", Selectable: true}}
	ids := ui.NewSignalFunc([]string{"a"}, slices.Equal)
	var st picker.TreeSelectState
	var frameEl ui.Element

	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(20)).Children(func() {
			frameEl = picker.TreeMultiSelect(ids, &st, nodes, picker.TreeMultiSelectOptions{
				TreeSelectOptions: picker.TreeSelectOptions{Label: prop.Str("Scope")},
			}).Direction(ui.RightToLeft)
		})
	}, testkit.WithSize(340, 120), testkit.WithMode(theme.AppearanceLight))
	tok := h.Tokens().Peek()
	h.Frame()
	h.Frame()

	trigger := h.MustAccessByRole(ui.RolePopUpButton, "Scope")
	img := h.Image()
	midY := int(trigger.Bounds.Y + trigger.Bounds.H/2)
	// The shadow reaches into the gap. Locate the stroke itself, four
	// pixels from the logical start, to distinguish it from the 2px end.
	right := int(trigger.Bounds.X + trigger.Bounds.W)
	want := pickerPixel(theme.Composite(tok.Border.Subtle, tok.Surface.Raised))
	if got := img.RGBAAt(right-5, midY); got != want {
		t.Fatalf("chained RTL start inset inside trigger %+v (frame=%+v): got=%v want border=%v", trigger.Bounds, frameEl.Bounds(), got, want)
	}
}
