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
	mark := s.RGB(200, 210, 220)
	light := *theme.Resolve(theme.AppearanceLight, false)
	lightHC := *theme.Resolve(theme.AppearanceLight, true)
	dark := *theme.Resolve(theme.AppearanceDark, false)
	black := *theme.Resolve(theme.AppearanceBlack, false)

	mutatedToBlack := light
	mutatedToBlack.Mode = theme.AppearanceBlack
	mutatedToBlack.Selection.Mark = mark

	mutatedToDark := black
	mutatedToDark.Mode = theme.AppearanceDark

	manualBlack := theme.Tokens{
		Mode:      theme.AppearanceBlack,
		Selection: theme.SelectionTokens{Mark: mark, Surface: s.RGB(32, 32, 32), Text: s.RGB(255, 255, 255)},
	}

	cases := []struct {
		name       string
		tok        theme.Tokens
		subtle     bool
		wantMark   bool
		wantMarkPx s.Color
	}{
		{"resolved-black", black, true, true, black.Selection.Mark},
		{"resolved-dark", dark, true, true, dark.Selection.Mark},
		{"mutated-light-to-black", mutatedToBlack, true, true, mark},
		{"manual-black", manualBlack, true, true, mark},
		{"mutated-black-to-dark", mutatedToDark, true, true, mutatedToDark.Selection.Mark},
		{"light-high-contrast", lightHC, true, true, lightHC.Selection.Mark},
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
			}, testkit.WithSize(260, 120), testkit.WithMode(tc.tok.Mode))
			if gotSubtle != tc.subtle {
				t.Fatalf("ApplySelectionStyle subtle=%v, want %v", gotSubtle, tc.subtle)
			}
			row := h.MustAccessByRole(ui.RoleRow, "Row 0")
			gotTopEdge := h.Image().RGBAAt(int(row.Bounds.X+10), int(row.Bounds.Y))
			gotLeading := h.Image().RGBAAt(int(row.Bounds.X+1), int(row.Bounds.Y+row.Bounds.H/2))
			if tc.subtle {
				canvas := tc.tok.Surface.Canvas
				if tc.tok.Mode == theme.AppearanceBlack {
					canvas = s.RGB(0, 0, 0)
				}
				wantFill := theme.Composite(tc.tok.Selection.Surface, canvas)
				if !tablePixelWithinRounding(gotTopEdge, tableRGBA(wantFill)) {
					t.Fatalf("subtle selected row top edge = %v, want fill %v (no full-perimeter box)", gotTopEdge, wantFill)
				}
				if tc.wantMark && !tablePixelWithinRounding(gotLeading, tableRGBA(tc.wantMarkPx)) {
					t.Fatalf("subtle selected row leading mark = %v, want %v", gotLeading, tc.wantMarkPx)
				}
			} else if tablePixelWithinRounding(gotLeading, tableRGBA(black.Selection.Mark)) {
				t.Fatalf("non-subtle selected row unexpectedly painted leading mark %v", gotLeading)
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

func TestApplySelectionStyleUpdatesMarkOnThemeSwitchAndSubtleOff(t *testing.T) {
	black := *theme.Resolve(theme.AppearanceBlack, false)
	dark := *theme.Resolve(theme.AppearanceDark, false)
	light := *theme.Resolve(theme.AppearanceLight, false)
	blackMarkRGBA := tableRGBA(black.Selection.Mark)
	darkMarkRGBA := tableRGBA(dark.Selection.Mark)
	lightMarkRGBA := tableRGBA(light.Selection.Mark)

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
		if got := h.Image().RGBAAt(int(row0.Bounds.X+1), int(row0.Bounds.Y+row0.Bounds.H/2)); !tablePixelWithinRounding(got, blackMarkRGBA) {
			t.Fatalf("OLED selected row leading mark = %v, want %v", got, blackMarkRGBA)
		}

		// Switch to Dark and select row-1: leading mark updates to Dark Selection.Mark and top edge stays fill.
		modeSig.Set(theme.AppearanceOptions{Mode: theme.AppearanceDark})
		h.Frame()
		sel.Set("row-1")
		h.Frame()
		row1 := h.MustAccessByRole(ui.RoleRow, "row-1")
		darkWantFill := tableRGBA(theme.Composite(dark.Selection.Surface, dark.Surface.Canvas))
		if got := h.Image().RGBAAt(int(row1.Bounds.X+10), int(row1.Bounds.Y)); !tablePixelWithinRounding(got, darkWantFill) {
			t.Fatalf("after OLED->Dark switch, selected row top edge = %v, want fill %v", got, darkWantFill)
		}
		if got := h.Image().RGBAAt(int(row1.Bounds.X+1), int(row1.Bounds.Y+row1.Bounds.H/2)); !tablePixelWithinRounding(got, darkMarkRGBA) {
			t.Fatalf("after OLED->Dark switch, selected row leading mark = %v, want %v", got, darkMarkRGBA)
		}

		// Switch to Light and select row-0: leading mark updates to Light Selection.Mark.
		modeSig.Set(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		h.Frame()
		sel.Set("row-0")
		h.Frame()
		row0 = h.MustAccessByRole(ui.RoleRow, "row-0")
		lightWantFill := tableRGBA(theme.Composite(light.Selection.Surface, light.Surface.Canvas))
		if got := h.Image().RGBAAt(int(row0.Bounds.X+10), int(row0.Bounds.Y)); !tablePixelWithinRounding(got, lightWantFill) {
			t.Fatalf("after Dark->Light switch, selected row top edge = %v, want fill %v", got, lightWantFill)
		}
		if got := h.Image().RGBAAt(int(row0.Bounds.X+1), int(row0.Bounds.Y+row0.Bounds.H/2)); !tablePixelWithinRounding(got, lightMarkRGBA) {
			t.Fatalf("after Dark->Light switch, selected row leading mark = %v, want %v", got, lightMarkRGBA)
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
		if got := h.Image().RGBAAt(int(row0.Bounds.X+1), int(row0.Bounds.Y+row0.Bounds.H/2)); !tablePixelWithinRounding(got, blackMarkRGBA) {
			t.Fatalf("OLED subtle selected row leading mark = %v, want %v", got, blackMarkRGBA)
		}

		subtleSig.Set(false)
		h.Frame()
		sel.Set("row-1")
		h.Frame()
		row1 := h.MustAccessByRole(ui.RoleRow, "row-1")
		if got := h.Image().RGBAAt(int(row1.Bounds.X+1), int(row1.Bounds.Y+row1.Bounds.H/2)); tablePixelWithinRounding(got, blackMarkRGBA) {
			t.Fatalf("turning SubtleSelection off in OLED left leading mark %v", got)
		}
	})
}
