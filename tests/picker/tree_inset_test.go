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

func TestDisabledMultiChipFrame(t *testing.T) {
	testkit.ForEachMode(t, func(t *testing.T, mode theme.AppearanceMode) {
		ids := ui.NewSignalFunc([]string{"a"}, slices.Equal)
		var tree picker.TreeSelectState
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(300), s.Padding(16), s.Gap(16)).Children(func() {
				picker.MultiSelect(ids, []picker.SelectOption{{ID: "a", Label: "Alpha"}}, picker.MultiSelectOptions{SelectOptions: picker.SelectOptions{Label: prop.Str("Choices")}, Removable: true}).Disabled(true)
				picker.TreeMultiSelect(ids, &tree, []picker.TreeSelectNode{{ID: "a", Label: "Beta", Selectable: true}}, picker.TreeMultiSelectOptions{TreeSelectOptions: picker.TreeSelectOptions{Label: prop.Str("Tree")}}).Disabled(true)
			})
		}, testkit.WithSize(340, 180), testkit.WithMode(mode), testkit.WithReduceMotion(true))
		h.SettleFrames(3)
		tok := h.Tokens().Peek()
		label := h.MustFind("Alpha")
		trigger := h.MustAccessByRole(ui.RolePopUpButton, "Tree").Bounds
		img := h.Image()
		for _, pt := range []ui.Point{{X: label.X - 9, Y: label.Center().Y}, {X: trigger.X + 4, Y: trigger.Center().Y}} {
			for dx, want := range map[int]s.Color{0: theme.Composite(tok.Disabled.Border, tok.Disabled.Surface), 3: tok.Disabled.Surface} {
				if got := img.RGBAAt(int(pt.X)+dx, int(pt.Y)); !testkit.RGBANear(got, testkit.ColorFromStyle(want), 1) {
					t.Errorf("disabled chip at %v offset %d = %v, want %v", pt, dx, got, want)
				}
			}
		}
	})
}

func TestPopupChipRemoveInk(t *testing.T) {
	for _, tree := range []bool{false, true} {
		name := "missing"
		if tree {
			name = "tree"
		}
		t.Run(name, func(t *testing.T) {
			ids := ui.NewSignalFunc([]string{"a"}, slices.Equal)

			var st picker.TreeSelectState
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(300), s.Padding(16)).Children(func() {
					if tree {
						picker.TreeMultiSelect(ids, &st, []picker.TreeSelectNode{{ID: "a", Label: "Alpha", Selectable: true}}, picker.TreeMultiSelectOptions{
							TreeSelectOptions: picker.TreeSelectOptions{Label: prop.Str("Options")},
						})
						return
					}
					picker.MultiSelect(ids, []picker.SelectOption{{ID: "b", Label: "Beta"}}, picker.MultiSelectOptions{
						SelectOptions: picker.SelectOptions{
							Label:         prop.Str("Options"),
							MissingLabels: func() map[string]string { return map[string]string{"a": "Alpha"} },
						},
						Removable: true,
					})
				})
			}, testkit.WithSize(340, 360), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.SetScale(3)
			h.SettleFrames(3)
			role := ui.RoleComboBox
			if tree {
				role = ui.RolePopUpButton
			}
			pickerClickRole(t, h.Tester, role, "Options")
			h.MoveTo(ui.Point{})
			tok := h.Tokens().Peek()
			check := func(ink s.Color) ui.Rect {
				t.Helper()
				h.SettleFrames(2)
				r := h.MustAccessByRole(ui.RoleButton, "Remove Alpha").Bounds
				if !h.AreaHasColor(r, ink, 2) {
					t.Errorf("missing remove ink %v at %v", ink, r)
				}
				return r
			}
			r := check(tok.Text.Muted)
			h.MoveTo(r.Center())
			check(tok.Text.Primary)
		})
	}
}
