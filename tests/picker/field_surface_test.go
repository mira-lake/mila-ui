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

func TestPickerAndSelectTriggersEditableWhiteAcrossModes(t *testing.T) {
	white := color.RGBA{R: 255, G: 255, B: 255, A: 255}
	opts := []picker.SelectOption{{ID: "a", Label: "Alpha"}, {ID: "b", Label: "Beta"}}
	searchOpts := []picker.SearchOption{{ID: "a", Label: "Alpha"}}

	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			sel := ui.NewSignal("")
			minSel := ui.NewSignal("")
			disSel := ui.NewSignal("")
			query := ui.NewSignal("")

			var selFrame, minFrame, disFrame ui.Element
			h := testkit.New(t, func() {
				toks := theme.TokensOf()
				ui.Column().Style(
					s.Size(s.Fill),
					s.Padding(16),
					s.Gap(10),
					s.Dynamic(func() s.Attr { return s.Background(toks.Get().Surface.Canvas) }),
				).Children(func() {
					selFrame = picker.Select(sel, opts, picker.SelectOptions{Label: prop.Str("EditSelect")})
					minFrame = picker.Select(minSel, opts, picker.SelectOptions{Label: prop.Str("MinimalSelect"), Variant: picker.SelectMinimal})
					disFrame = picker.Select(disSel, opts, picker.SelectOptions{Label: prop.Str("DisSelect")}).Disabled(true)
					picker.SearchSelect(query, "", searchOpts, picker.SearchOptions{Label: prop.Str("SearchCombo")})
				})
			}, testkit.WithSize(340, 260), testkit.WithMode(mode), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.Frame()

			tok := h.Tokens().Peek()
			img := h.Image()
			inset := testkit.ColorFromStyle(tok.Surface.Inset)
			dis := testkit.ColorFromStyle(tok.Disabled.Surface)
			canvas := testkit.ColorFromStyle(tok.Surface.Canvas)
			wantEdit := inset
			if mode == theme.AppearanceLight {
				wantEdit = white
			}

			sampleBox := func(el ui.Element) color.RGBA {
				b := el.Bounds()
				return img.RGBAAt(int(b.X+b.W-40), int(b.Y+4))
			}

			if got := sampleBox(selFrame); got != wantEdit {
				t.Errorf("%s editable Select trigger = %v, want %v", mode, got, wantEdit)
			}
			if got := sampleBox(minFrame); got != canvas {
				t.Errorf("%s minimal Select trigger = %v, want canvas %v", mode, got, canvas)
			}
			if got := sampleBox(disFrame); got != dis {
				t.Errorf("%s disabled Select trigger = %v, want Disabled.Surface %v", mode, got, dis)
			}
			combo := h.MustAccessByRole(ui.RoleComboBox, "SearchCombo")
			if got := img.RGBAAt(int(combo.Bounds.X+combo.Bounds.W-12), int(combo.Bounds.Y+4)); got != wantEdit {
				t.Errorf("%s SearchSelect combobox = %v, want %v", mode, got, wantEdit)
			}
		})
	}
}
