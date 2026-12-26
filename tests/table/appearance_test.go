package table_test

import (
	"fmt"
	"image/color"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/table"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestTableNativeSelectionAndSortSurfaces(t *testing.T) {
	for _, options := range []theme.AppearanceOptions{
		{Mode: theme.AppearanceLight},
		{Mode: theme.AppearanceLight, HighContrast: true},
		{Mode: theme.AppearanceDark},
		{Mode: theme.AppearanceDark, HighContrast: true},
		{Mode: theme.AppearanceBlack},
		{Mode: theme.AppearanceBlack, HighContrast: true},
	} {
		for _, cells := range []bool{false, true} {
			for _, quiet := range []bool{true, false} {
				t.Run(fmt.Sprintf("%s/hc=%v/cells=%v/quiet=%v", options.Mode, options.HighContrast, cells, quiet), func(t *testing.T) {
					tok := theme.ResolveOptions(options, false)
					palette := tok.Native
					selection := ui.NewSet[string]()
					colRange := ui.NewSignal(ui.ColumnRange{})
					sort := ui.NewSignal(ui.SortOrder{Column: "name"})
					items := []int{0, 1}

					h := testkit.New(t, func() {
						tbl := table.Table(items, func(r int) string { return fmt.Sprint(r) }, []ui.TableColumn{
							{ID: "name", Title: "Name", Width: 180, Sortable: true},
							{ID: "score", Title: "Score", Width: 160, Sortable: true},
						}, func(row, col int) {
							ui.Text(fmt.Sprintf("row%d/col%d", row, col)).Style(s.Height(30))
						}, table.Options{
							Label:           prop.Str("Records"),
							SubtleSelection: prop.Flag(quiet),
							Sort:            sort,
							CellSelect:      cells,
						}).SelectMany(selection).RowLabel(func(row int) string {
							return fmt.Sprintf("Record %d", row)
						}).Style(s.Height(220))
						if cells {
							tbl.CellSelect(colRange)
						}
					}, testkit.WithSize(400, 300), testkit.WithAppearanceOptions(options), testkit.WithReduceMotion(true))

					// Sorted surface follows stable column ID reactively.
					for _, active := range []string{"name", "score"} {
						sort.Set(ui.SortOrder{Column: active})
						h.Frame()
						for col, title := range []string{"Name", "Score"} {
							header := h.MustAccessByRole(ui.RoleColumnHeader, title)
							row := h.MustFind(fmt.Sprintf("row0/col%d", col))
							want := palette.Background
							if col == 0 && active == "name" || col == 1 && active == "score" {
								want = tok.Surface.Base
							}
							for _, y := range []float32{header.Bounds.Y + header.Bounds.H/2, row.Y + row.H/2} {
								got := h.Image().RGBAAt(int(header.Bounds.X+4), int(y))
								if !tablePixelWithinRounding(got, tableRGBA(want)) {
									t.Fatalf("sorted surface at %s/%v=%v, want %v", title, y, got, want)
								}
							}
						}
					}

					h.MustClick("row0/col1")
					h.MoveTo(pt(390, 290))
					h.Frame()
					if selection.PeekLen() != 1 || !selection.PeekHas("0") {
						t.Fatal("click did not select row 0")
					}

					header := h.MustAccessByRole(ui.RoleColumnHeader, "Score")
					row := h.MustFind("row0/col1")
					want := palette.Accent
					if quiet && !cells {
						want = theme.Composite(tok.Selection.Surface, tok.Surface.Canvas)
					}
					img := h.Image()
					x := int(header.Bounds.X + 4)
					got := img.RGBAAt(x, int(row.Y+row.H/2))
					if !tablePixelWithinRounding(got, tableRGBA(want)) {
						t.Fatalf("chosen row/cell fill=%v, want %v (quiet=%v)", got, want, quiet)
					}
					if quiet && !cells && options.Mode == theme.AppearanceBlack {
						black := s.RGB(0, 0, 0)
						if want == black || theme.ContrastRatio(tok.Selection.Border, want) < 3 || theme.ContrastRatio(tok.Selection.Text, want) < 4.5 {
							t.Fatalf("OLED selection fill=%v, border=%v, text=%v", got, tok.Selection.Border, tok.Selection.Text)
						}
					}
					chosen := h.MustAccessByRole(ui.RoleRow, "Record 0")
					b := chosen.Bounds
					if cells {
						unselected := h.MustAccessByRole(ui.RoleColumnHeader, "Name")
						if got := img.RGBAAt(int(unselected.Bounds.X+4), int(b.Y)); !tablePixelWithinRounding(got, tableRGBA(palette.Background)) {
							t.Errorf("cell selection painted a row edge in the unselected column: %v", got)
						}
						return
					}
					// Subtle selection keeps top/bottom edges flush with the row fill
					// and paints a leading vertical Selection.Mark bar instead of a full perimeter box.
					for _, y := range []int{int(b.Y), int(b.Y+b.H) - 1} {
						if got := img.RGBAAt(x, y); !tablePixelWithinRounding(got, tableRGBA(want)) {
							t.Errorf("selected row edge at (%d,%d)=%v, want %v (quiet=%v)", x, y, got, want, quiet)
						}
					}
					if quiet && tok.Selection.Mark.A > 0 {
						gotMark := img.RGBAAt(int(b.X+1), int(b.Y+b.H/2))
						if !tablePixelWithinRounding(gotMark, tableRGBA(tok.Selection.Mark)) {
							t.Errorf("selected row leading mark at (%d,%d)=%v, want %v", int(b.X+1), int(b.Y+b.H/2), gotMark, tok.Selection.Mark)
						}
					}
					// Hovering an unselected row paints Surface.Hover across all appearances.
					row1 := h.MustAccessByRole(ui.RoleRow, "Record 1").Bounds
					h.MoveTo(pt(row1.X+row1.W/2, row1.Y+row1.H/2))
					h.Frame()
					gotHover := h.Image().RGBAAt(int(row1.X+row1.W-8), int(row1.Y+row1.H/2))
					if !tablePixelWithinRounding(gotHover, tableRGBA(tok.Surface.Hover)) {
						t.Errorf("unselected row hover fill=%v, want Surface.Hover %v", gotHover, tok.Surface.Hover)
					}
				})
			}
		}
	}
}

func tableRGBA(c s.Color) color.RGBA {
	return color.RGBA{R: c.R, G: c.G, B: c.B, A: c.A}
}

func tablePixelWithinRounding(got, want color.RGBA) bool {
	return got.A == want.A &&
		int(max(got.R, want.R))-int(min(got.R, want.R)) <= 1 &&
		int(max(got.G, want.G))-int(min(got.G, want.G)) <= 1 &&
		int(max(got.B, want.B))-int(min(got.B, want.B)) <= 1
}

func TestTableSubtleSelectionPreservesInlineBadgeAndCheckboxColors(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			tok := theme.Resolve(mode, false)
			sel := ui.NewSet("aurora")
			items := []struct{ id, name, status string }{
				{"aurora", "Aurora redesign", "In review"},
				{"billing", "Billing migration", "Active"},
			}
			h := testkit.New(t, func() {
				ui.Column().Style(s.Size(s.Fill), s.Padding(16)).Children(func() {
					table.Table(items, func(r struct{ id, name, status string }) string { return r.id }, []ui.TableColumn{
						{ID: "sel", Width: 48, Fixed: true},
						{ID: "name", Title: "Project", Width: 200},
						{ID: "status", Title: "Status", Width: 120},
					}, func(r struct{ id, name, status string }, col int) {
						switch col {
						case 0:
							checked := ui.NewSignal(ui.Untrack(func() bool { return sel.Has(r.id) }))
							ui.Watch(func() bool { return sel.Has(r.id) }, func(v, _ bool) { checked.Set(v) })
							checkbox.Checkbox(checked, checkbox.Options{Label: prop.Str("Select " + r.id), HideLabel: true})
						case 1:
							ui.Text(r.name).Style(s.Height(30))
						case 2:
							badge.StatusBadge(r.status, badge.Options{Tone: func() badge.Tone { return badge.Accent }})
						}
					}, table.Options{
						Label:           prop.Str("Projects"),
						SubtleSelection: prop.True,
					}).SelectMany(sel).RowLabel(func(r struct{ id, name, status string }) string {
						return r.name
					}).Style(s.Height(180))
				})
			}, testkit.WithSize(440, 240), testkit.WithMode(mode), testkit.WithReduceMotion(true))
			h.MoveTo(pt(2, 2))
			h.Frame()
			img := h.Image()

			selectedRow := h.MustAccessByRole(ui.RoleRow, "Aurora redesign")
			wantRow := theme.Composite(tok.Selection.Surface, tok.Surface.Canvas)
			gotRow := img.RGBAAt(int(selectedRow.Bounds.X+selectedRow.Bounds.W-6), int(selectedRow.Bounds.Y+selectedRow.Bounds.H/2))
			if !tablePixelWithinRounding(gotRow, tableRGBA(wantRow)) {
				t.Fatalf("subtle selected row fill = %v, want %v (primary=%v)", gotRow, wantRow, tok.Action.Primary)
			}

			cb := h.MustAccessByRole(ui.RoleCheckBox, "Select aurora")
			foundPrimary := false
			wantFill := tok.Action.Primary
			if mode == theme.AppearanceBlack {
				wantFill = tok.Text.Primary
			}
			wantPrimary := tableRGBA(wantFill)
			for y := int(cb.Bounds.Y); y < int(cb.Bounds.Y+cb.Bounds.H); y++ {
				for x := int(cb.Bounds.X); x < int(cb.Bounds.X+cb.Bounds.W); x++ {
					if tablePixelWithinRounding(img.RGBAAt(x, y), wantPrimary) {
						foundPrimary = true
						break
					}
				}
			}
			if !foundPrimary {
				t.Fatalf("inline checked checkbox lost expected fill (%v) inside subtle selected row", wantPrimary)
			}

			badgeBox := h.MustFind("In review")
			bestOnRow := 1.0
			for y := int(badgeBox.Y); y < int(badgeBox.Y+badgeBox.H); y++ {
				for x := int(badgeBox.X); x < int(badgeBox.X+badgeBox.W); x++ {
					px := img.RGBAAt(x, y)
					c := s.RGB(px.R, px.G, px.B)
					bestOnRow = max(bestOnRow, theme.ContrastRatio(c, wantRow))
				}
			}
			if bestOnRow < 4.2 {
				t.Fatalf("inline status badge contrast too low: onRow=%.2f (row=%v)", bestOnRow, wantRow)
			}
		})
	}
}

func TestTableSubtleSelectionPreservesResizeGripAccent(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, subtle := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/subtle=%t", mode, subtle), func(t *testing.T) {
				tok := theme.Resolve(mode, false)
				sel := ui.NewSet("row-0")
				items := []string{"row-0", "row-1"}
				h := testkit.New(t, func() {
					ui.Column().Style(s.Size(s.Fill), s.Padding(16)).Children(func() {
						table.Table(items, func(r string) string { return r }, []ui.TableColumn{
							{ID: "name", Title: "Name", Width: 180},
							{ID: "owner", Title: "Owner", Width: 160},
						}, func(r string, col int) {
							ui.Text(fmt.Sprintf("%s-c%d", r, col)).Style(s.Height(28))
						}, table.Options{
							Label:           prop.Str("Projects"),
							SubtleSelection: prop.Flag(subtle),
						}).SelectMany(sel).Style(s.Height(180))
					})
				}, testkit.WithSize(440, 240), testkit.WithMode(mode), testkit.WithReduceMotion(true))
				h.MoveTo(pt(2, 2))
				h.Frame()

				header := h.MustAccessByRole(ui.RoleColumnHeader, "Name")
				gripX := header.Bounds.X + header.Bounds.W - 2
				gripY := header.Bounds.Y + header.Bounds.H/2
				wantAccent := tableRGBA(tok.Native.Accent)
				hasAccentGrip := func(b ui.Rect) bool {
					img := h.Image()
					pxX := int(b.X + b.W - 1)
					for dx := -1; dx <= 0; dx++ {
						if tablePixelWithinRounding(img.RGBAAt(pxX+dx, int(gripY)), wantAccent) {
							return true
						}
					}
					return false
				}

				h.MoveTo(pt(gripX, gripY))
				h.Frame()
				if !hasAccentGrip(header.Bounds) {
					t.Fatalf("resize grip hover did not paint original Accent %v (subtle=%t)", wantAccent, subtle)
				}

				h.Press(pt(gripX, gripY), 0)
				h.MoveTo(pt(gripX+20, gripY))
				h.Frame()
				headerAfter := h.MustAccessByRole(ui.RoleColumnHeader, "Name")
				pressedAccent := hasAccentGrip(headerAfter.Bounds)
				h.Release(pt(gripX+20, gripY))
				if !pressedAccent {
					t.Fatalf("resize grip drag did not paint original Accent %v (subtle=%t)", wantAccent, subtle)
				}
			})
		}
	}
}

func TestTableLiveThemeSwitchUpdatesCanvasAndBorder(t *testing.T) {
	items := []string{"Alpha", "Beta"}
	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(12)).Children(func() {
			table.Table(items, func(r string) string { return r }, []ui.TableColumn{
				{ID: "name", Title: "Name", Width: 200},
			}, func(r string, _ int) {
				ui.Text(r).Style(s.Height(28))
			}, table.Options{Label: prop.Str("Records")}).Style(s.Height(160))
		})
	}, testkit.WithSize(300, 200), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))

	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		h.SetMode(mode)
		h.Frame()
		tok := theme.Resolve(mode, false)
		tblRect := h.MustAccessByRole(ui.RoleTable, "Records").Bounds
		got := h.Image().RGBAAt(int(tblRect.X+tblRect.W-10), int(tblRect.Y+tblRect.H-10))
		if !tablePixelWithinRounding(got, tableRGBA(tok.Surface.Canvas)) {
			t.Fatalf("mode %s canvas pixel = %v, want %v", mode, got, tok.Surface.Canvas)
		}
	}
}
