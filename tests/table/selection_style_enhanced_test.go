package table_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/table"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestApplySelectionStyleHandlesMutatedAndManualTokens(t *testing.T) {
	border := s.RGB(200, 210, 220)
	light := *theme.Resolve(theme.AppearanceLight, false)
	lightHC := *theme.Resolve(theme.AppearanceLight, true)
	black := *theme.Resolve(theme.AppearanceBlack, false)

	mutatedToBlack := light
	mutatedToBlack.Mode = theme.AppearanceBlack
	mutatedToBlack.Selection.Border = border

	mutatedToDark := black
	mutatedToDark.Mode = theme.AppearanceDark

	manualBlack := theme.Tokens{
		Mode:      theme.AppearanceBlack,
		Selection: theme.SelectionTokens{Border: border, Surface: s.RGB(32, 32, 32), Text: s.RGB(255, 255, 255)},
	}

	cases := []struct {
		name         string
		tok          theme.Tokens
		subtle       bool
		wantBorder   bool
		wantBorderPx s.Color
	}{
		{"resolved-black", black, true, true, black.Selection.Border},
		{"mutated-light-to-black", mutatedToBlack, true, true, border},
		{"manual-black", manualBlack, true, true, border},
		{"mutated-black-to-dark", mutatedToDark, true, false, s.Color{}},
		{"light-high-contrast", lightHC, true, false, s.Color{}},
		{"non-subtle-black", black, false, false, s.Color{}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			sel := ui.NewSignal(0)
			var gotSubtle bool
			h := testkit.New(t, func() {
				tbl := ui.Table([]int{0}, func(r int) int { return r }, []ui.TableColumn{
					{ID: "name", Title: "Name", Width: 200},
				}, func(_ int, _ int) {
					ui.Text("Row 0")
				}).Select(sel).RowLabel(func(int) string { return "Row 0" }).Style(s.Size(s.Fill))
				gotSubtle = table.ApplySelectionStyle(tbl.Rows, tc.tok, tc.subtle)
			}, testkit.WithSize(260, 120), testkit.WithMode(theme.AppearanceBlack))
			if gotSubtle != tc.subtle {
				t.Fatalf("ApplySelectionStyle subtle=%v, want %v", gotSubtle, tc.subtle)
			}
			row := h.MustAccessByRole(ui.RoleRow, "Row 0")
			gotEdge := h.Image().RGBAAt(int(row.Bounds.X+10), int(row.Bounds.Y))
			if tc.wantBorder {
				if !tablePixelWithinRounding(gotEdge, tableRGBA(tc.wantBorderPx)) {
					t.Fatalf("OLED selected row top edge = %v, want %v", gotEdge, tc.wantBorderPx)
				}
			} else if tc.subtle {
				wantFill := theme.Composite(tc.tok.Selection.Surface, s.RGB(0, 0, 0))
				if !tablePixelWithinRounding(gotEdge, tableRGBA(wantFill)) {
					t.Fatalf("non-OLED subtle selected row top edge = %v, want fill %v", gotEdge, wantFill)
				}
			}
		})
	}

	if !table.ApplySelectionStyle[int, int](nil, black, true) {
		t.Fatal("ApplySelectionStyle(nil, black, true) returned false")
	}
	if table.ApplySelectionStyle[int, int](nil, black, false) {
		t.Fatal("ApplySelectionStyle(nil, black, false) returned true")
	}
}
