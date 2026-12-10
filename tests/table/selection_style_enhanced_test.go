//go:build mila_enhanced

package table_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/table"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestApplySelectionStyleHandlesMutatedAndManualTokens(t *testing.T) {
	border := ui.RGB(200, 210, 220)
	light := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight}).Tokens()
	lightHC := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight, HighContrast: true}).Tokens()
	black := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack}).Tokens()

	mutatedToBlack := light
	mutatedToBlack.Mode = theme.AppearanceBlack
	mutatedToBlack.Selection.Border = border

	mutatedToDark := black
	mutatedToDark.Mode = theme.AppearanceDark

	manualBlack := theme.Tokens{
		Mode:      theme.AppearanceBlack,
		Selection: theme.SelectionTokens{Border: border, Surface: ui.RGB(32, 32, 32), Text: ui.RGB(255, 255, 255)},
	}

	cases := []struct {
		name      string
		tok       theme.Tokens
		subtle    bool
		wantColor ui.Color
		wantWidth float32
	}{
		{"resolved-black", black, true, black.Selection.Border, 1},
		{"mutated-light-to-black", mutatedToBlack, true, border, 1},
		{"manual-black", manualBlack, true, border, 1},
		{"mutated-black-to-dark", mutatedToDark, true, ui.Transparent, 0},
		{"light-high-contrast", lightHC, true, ui.Transparent, 0},
		{"non-subtle-black", black, false, ui.Transparent, 0},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var state ui.ListState
			gotSubtle := table.ApplySelectionStyle(&state, tc.tok, tc.subtle)
			if gotSubtle != tc.subtle {
				t.Fatalf("ApplySelectionStyle subtle=%v, want %v", gotSubtle, tc.subtle)
			}
			if state.SelectedBorder != tc.wantColor || state.SelectedBorderWidth != tc.wantWidth {
				t.Fatalf("got border (%v, %v), want (%v, %v)", state.SelectedBorder, state.SelectedBorderWidth, tc.wantColor, tc.wantWidth)
			}
		})
	}

	if !table.ApplySelectionStyle(nil, black, true) {
		t.Fatal("ApplySelectionStyle(nil, black, true) reported unsupported on enhanced track")
	}
}
