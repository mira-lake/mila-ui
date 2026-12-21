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

func TestApplySelectionStyleClearsOLEDBorderOnThemeSwitchAndSubtleOff(t *testing.T) {
	black := *theme.Resolve(theme.AppearanceBlack, false)
	dark := *theme.Resolve(theme.AppearanceDark, false)
	light := *theme.Resolve(theme.AppearanceLight, false)
	oledBorderRGBA := tableRGBA(black.Selection.Border)

	t.Run("theme-switch-OLED-to-Dark-and-Light", func(t *testing.T) {
		sel := ui.NewSignal("row-0")
		modeSig := ui.NewSignal(theme.AppearanceOptions{Mode: theme.AppearanceBlack})
		h := testkit.New(t, func() {
			theme.AdoptOptions(modeSig)
			table.Table([]string{"row-0", "row-1"}, func(r string) string { return r }, []ui.TableColumn{
				{ID: "name", Title: "Name", Width: 200},
			}, func(r string, _ int) {
				ui.Text(r)
			}, table.Options{
				SubtleSelection: func() bool { return true },
			}).Select(sel).RowLabel(func(r string) string { return r }).Style(s.Size(s.Fill))
		}, testkit.WithSize(260, 140), testkit.WithMode(theme.AppearanceBlack))
		h.Frame()

		row0 := h.MustAccessByRole(ui.RoleRow, "row-0")
		if got := h.Image().RGBAAt(int(row0.Bounds.X+10), int(row0.Bounds.Y)); !tablePixelWithinRounding(got, oledBorderRGBA) {
			t.Fatalf("OLED selected row top edge = %v, want border %v", got, oledBorderRGBA)
		}

		// Switch to Dark and select row-1: OLED inset border must be cleared.
		modeSig.Set(theme.AppearanceOptions{Mode: theme.AppearanceDark})
		h.Frame()
		sel.Set("row-1")
		h.Frame()
		row1 := h.MustAccessByRole(ui.RoleRow, "row-1")
		darkWantFill := tableRGBA(theme.Composite(dark.Selection.Surface, dark.Surface.Canvas))
		if got := h.Image().RGBAAt(int(row1.Bounds.X+10), int(row1.Bounds.Y)); !tablePixelWithinRounding(got, darkWantFill) {
			t.Fatalf("after OLED->Dark switch, selected row top edge = %v, want fill %v (OLED border leaked)", got, darkWantFill)
		}

		// Switch to Light and select row-0: OLED inset border must remain cleared.
		modeSig.Set(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		h.Frame()
		sel.Set("row-0")
		h.Frame()
		row0 = h.MustAccessByRole(ui.RoleRow, "row-0")
		lightWantFill := tableRGBA(theme.Composite(light.Selection.Surface, light.Surface.Canvas))
		if got := h.Image().RGBAAt(int(row0.Bounds.X+10), int(row0.Bounds.Y)); !tablePixelWithinRounding(got, lightWantFill) {
			t.Fatalf("after Dark->Light switch, selected row top edge = %v, want fill %v", got, lightWantFill)
		}
	})

	t.Run("turn-SubtleSelection-off-in-OLED", func(t *testing.T) {
		sel := ui.NewSignal("row-0")
		subtleSig := ui.NewSignal(true)
		h := testkit.New(t, func() {
			table.Table([]string{"row-0", "row-1"}, func(r string) string { return r }, []ui.TableColumn{
				{ID: "name", Title: "Name", Width: 200},
			}, func(r string, _ int) {
				ui.Text(r)
			}, table.Options{
				SubtleSelection: subtleSig.Get,
			}).Select(sel).RowLabel(func(r string) string { return r }).Style(s.Size(s.Fill))
		}, testkit.WithSize(260, 140), testkit.WithMode(theme.AppearanceBlack))
		h.Frame()

		row0 := h.MustAccessByRole(ui.RoleRow, "row-0")
		if got := h.Image().RGBAAt(int(row0.Bounds.X+10), int(row0.Bounds.Y)); !tablePixelWithinRounding(got, oledBorderRGBA) {
			t.Fatalf("OLED subtle selected row top edge = %v, want border %v", got, oledBorderRGBA)
		}

		subtleSig.Set(false)
		h.Frame()
		sel.Set("row-1")
		h.Frame()
		row1 := h.MustAccessByRole(ui.RoleRow, "row-1")
		if got := h.Image().RGBAAt(int(row1.Bounds.X+10), int(row1.Bounds.Y)); tablePixelWithinRounding(got, oledBorderRGBA) {
			t.Fatalf("turning SubtleSelection off in OLED left inset border %v on top edge", got)
		}
	})
}
