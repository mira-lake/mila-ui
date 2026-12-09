package table_test

import (
	"fmt"
	"image/color"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/table"
	"github.com/mira-lake/mila-ui/ui/tag"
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
			t.Run(fmt.Sprintf("%s/hc=%v/cells=%v", options.Mode, options.HighContrast, cells), func(t *testing.T) {
				app := theme.NewAppearance(options)
				palette := app.Theme
				tok := app.Tokens()
				var selection ui.Selection[int]
				sort := ui.SortOrder{Column: "name"}
				state := ui.ListState{
					Selection: &selection, Sort: &sort, CellSelect: cells,
					Label: func(row int) string { return fmt.Sprintf("Record %d", row) },
				}
				enhanced := motion.SetRowMotion(&state, true)
				subtle := true
				tt := ui.NewTester(func(c *ui.Context) {
					c.SetTheme(palette)
					table.Table(c, &state, []ui.TableColumn{
						{ID: "name", Title: "Name", Width: 180, Sortable: true},
						{ID: "score", Title: "Score", Width: 160, Sortable: true},
					}, 2, func(row, col int) {
						ui.Text(c, fmt.Sprintf("row%d/col%d", row, col)).Height(30)
					}, table.Options{Label: "Records", ReduceMotion: true, SubtleSelection: subtle}).Height(220)
				}, 400, 300)
				// The sorted surface follows stable column ID; official builds
				// keep upstream appearance rather than depending on enhancements.
				for _, active := range []string{"name", "score"} {
					sort.Column = active
					tt.Frame()
					for col, title := range []string{"Name", "Score"} {
						header, ok := tt.AccessByRole(ui.RoleColumnHeader, title)
						row, rowOK := tt.Find(fmt.Sprintf("row0/col%d", col))
						if !ok || !rowOK {
							t.Fatal("missing native header or cell")
						}
						want := palette.Background
						if enhanced && (col == 0 && active == "name" || col == 1 && active == "score") {
							want = palette.Surface
						}
						for _, y := range []float32{header.Bounds.Y + header.Bounds.H/2, row.Y + row.H/2} {
							got := tt.Image().RGBAAt(int(header.Bounds.X+4), int(y))
							if got != tableRGBA(want) {
								t.Fatalf("sorted surface at %s/%v=%v, want %v", title, y, got, want)
							}
						}
					}
				}
				if err := tt.Click("row0/col1"); err != nil {
					t.Fatal(err)
				}
				tt.Move(390, 290)
				before, _ := tt.Find("row0/col1")
				for _, quiet := range []bool{true, false} {
					subtle = quiet
					tt.Frame()
					if selection.Len() != 1 || !selection.Has(0) {
						t.Fatal("presentation option changed selected IDs")
					}
					header, _ := tt.AccessByRole(ui.RoleColumnHeader, "Score")
					row, _ := tt.Find("row0/col1")
					if row != before {
						t.Fatalf("selection styling moved the cell from %v to %v", before, row)
					}
					want := palette.Accent
					if quiet && !cells {
						want = theme.Composite(tok.Selection.Surface, tok.Surface.Canvas)
					}
					img := tt.Image()
					x := int(header.Bounds.X + 4)
					got := img.RGBAAt(x, int(row.Y+row.H/2))
					if !tablePixelWithinRounding(got, tableRGBA(want)) {
						t.Fatalf("chosen row/cell fill=%v, want %v (quiet=%v)", got, want, quiet)
					}
					if quiet && !cells && options.Mode == theme.AppearanceBlack {
						black := ui.RGB(0, 0, 0)
						if want == black || theme.ContrastRatio(tok.Selection.Border, want) < 3 || theme.ContrastRatio(tok.Selection.Text, want) < 4.5 {
							t.Fatalf("OLED selection fill=%v, border=%v, text=%v", got, tok.Selection.Border, tok.Selection.Text)
						}
					}
					chosen, ok := tt.AccessByRole(ui.RoleRow, "Record 0")
					if !ok {
						t.Fatal("missing native selected row")
					}
					b := chosen.Bounds
					if cells {
						unselected, ok := tt.AccessByRole(ui.RoleColumnHeader, "Name")
						if !ok {
							t.Fatal("missing header for unselected cell")
						}
						if got := img.RGBAAt(int(unselected.Bounds.X+4), int(b.Y)); got != tableRGBA(palette.Background) {
							t.Errorf("cell selection painted a row edge in the unselected column: %v", got)
						}
						continue
					}
					edge := want
					if enhanced && quiet && options.Mode == theme.AppearanceBlack {
						edge = tok.Selection.Border
					}
					for _, y := range []int{int(b.Y), int(b.Y+b.H) - 1} {
						if got := img.RGBAAt(x, y); !tablePixelWithinRounding(got, tableRGBA(edge)) {
							t.Errorf("selected row edge at (%d,%d)=%v, want %v (quiet=%v)", x, y, got, edge, quiet)
						}
					}
				}
			})
		}
	}
}

func tableRGBA(c ui.Color) color.RGBA {
	return color.RGBA{R: c.R, G: c.G, B: c.B, A: c.A}
}

// Allow one level of channel rounding when the selection wash is composited.
func tablePixelWithinRounding(got, want color.RGBA) bool {
	return got.A == want.A &&
		int(max(got.R, want.R))-int(min(got.R, want.R)) <= 1 &&
		int(max(got.G, want.G))-int(min(got.G, want.G)) <= 1 &&
		int(max(got.B, want.B))-int(min(got.B, want.B)) <= 1
}

func TestTableSubtleSelectionPreservesInlineTagAndCheckboxColors(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
			tok := app.Tokens()
			var sel ui.Selection[string]
			sel.Add("aurora")
			list := ui.ListState{
				Selection: &sel,
				Key:       func(i int) any { return []string{"aurora", "billing"}[i] },
				Label:     func(i int) string { return []string{"Aurora redesign", "Billing migration"}[i] },
			}
			tt := ui.NewTester(func(c *ui.Context) {
				theme.Adopt(c, app)
				ui.Column(c).Fill().Padding(16).Children(func() {
					table.Table(c, &list, []ui.TableColumn{
						{ID: "sel", Width: 48, Fixed: true},
						{ID: "name", Title: "Project", Width: 200},
						{ID: "status", Title: "Status", Width: 120},
					}, 2, func(row, col int) {
						id := []string{"aurora", "billing"}[row]
						switch col {
						case 0:
							v := ui.CheckOff
							if sel.Has(id) {
								v = ui.CheckOn
							}
							checkbox.CheckboxState(c, &v, checkbox.Options{Label: "Select " + id, HideLabel: true})
						case 1:
							ui.Text(c, []string{"Aurora redesign", "Billing migration"}[row]).Height(30)
						case 2:
							tag.Tag(c, []string{"In review", "Active"}[row], tag.Options{Tone: tag.TagProcessing, Borderless: true})
						}
					}, table.Options{Label: "Projects", ReduceMotion: true, SubtleSelection: true}).Height(180)
				})
			}, 440, 240)
			tt.Move(2, 2)
			tt.Frame()
			img := tt.Image()

			// Selected row fill must be subtle Selection.Surface over Canvas, never saturated Action.Primary.
			selectedRow, ok := tt.AccessByRole(ui.RoleRow, "Aurora redesign")
			if !ok {
				t.Fatal("missing selected row")
			}
			wantRow := theme.Composite(tok.Selection.Surface, tok.Surface.Canvas)
			gotRow := img.RGBAAt(int(selectedRow.Bounds.X+selectedRow.Bounds.W-6), int(selectedRow.Bounds.Y+selectedRow.Bounds.H/2))
			if !tablePixelWithinRounding(gotRow, tableRGBA(wantRow)) {
				t.Fatalf("subtle selected row fill = %v, want %v (primary=%v)", gotRow, wantRow, tok.Action.Primary)
			}

			// Inline checked checkbox must keep its crisp checked fill rather than inheriting subtle row accent.
			cb, ok := tt.AccessByRole(ui.RoleCheckBox, "Select aurora")
			if !ok {
				t.Fatal("missing inline row checkbox")
			}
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

			// Inline processing tag text must remain clearly legible on the subtle selected row.
			badgeBox, ok := tt.Find("In review")
			if !ok {
				t.Fatal("missing inline status tag")
			}
			tagBgPx := img.RGBAAt(int(badgeBox.X), int(badgeBox.Y))
			tagBg := ui.RGB(tagBgPx.R, tagBgPx.G, tagBgPx.B)
			bestOnTag, bestOnRow := 1.0, 1.0
			for y := int(badgeBox.Y); y < int(badgeBox.Y+badgeBox.H); y++ {
				for x := int(badgeBox.X); x < int(badgeBox.X+badgeBox.W); x++ {
					px := img.RGBAAt(x, y)
					c := ui.RGB(px.R, px.G, px.B)
					bestOnTag = max(bestOnTag, theme.ContrastRatio(c, tagBg))
					bestOnRow = max(bestOnRow, theme.ContrastRatio(c, wantRow))
				}
			}
			if bestOnTag < 4.2 || bestOnRow < 4.2 {
				t.Fatalf("inline status tag contrast too low: onTag=%.2f onRow=%.2f (tagBg=%v row=%v)", bestOnTag, bestOnRow, tagBg, wantRow)
			}
		})
	}
}

func TestTableSubtleSelectionPreservesResizeGripAccent(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, subtle := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/subtle=%t", mode, subtle), func(t *testing.T) {
				app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
				var sel ui.Selection[string]
				sel.Add("row-0")
				list := ui.ListState{
					Selection: &sel,
					Key:       func(i int) any { return fmt.Sprintf("row-%d", i) },
					Label:     func(i int) string { return fmt.Sprintf("Row %d", i) },
				}
				tt := ui.NewTester(func(c *ui.Context) {
					theme.Adopt(c, app)
					ui.Column(c).Fill().Padding(16).Children(func() {
						table.Table(c, &list, []ui.TableColumn{
							{ID: "name", Title: "Name", Width: 180},
							{ID: "owner", Title: "Owner", Width: 160},
						}, 2, func(row, col int) {
							ui.Text(c, fmt.Sprintf("r%dc%d", row, col)).Height(28)
						}, table.Options{Label: "Projects", ReduceMotion: true, SubtleSelection: subtle}).Height(180)
					})
				}, 440, 240)
				tt.Move(2, 2)
				tt.Frame()

				header, ok := tt.AccessByRole(ui.RoleColumnHeader, "Name")
				if !ok {
					t.Fatal("missing Name column header")
				}
				gripX := header.Bounds.X + header.Bounds.W - 2
				gripY := header.Bounds.Y + header.Bounds.H/2
				wantAccent := tableRGBA(app.Theme.Accent)
				hasAccentGrip := func() bool {
					img := tt.Image()
					pxX := int(header.Bounds.X + header.Bounds.W - 1)
					for dx := -1; dx <= 0; dx++ {
						if tablePixelWithinRounding(img.RGBAAt(pxX+dx, int(gripY)), wantAccent) {
							return true
						}
					}
					return false
				}

				// Hover over the column resize grip must highlight with the original Accent.
				tt.Move(gripX, gripY)
				tt.Frame()
				if !hasAccentGrip() {
					t.Fatalf("resize grip hover did not paint original Accent %v (subtle=%t)", wantAccent, subtle)
				}

				// Pressing and dragging the resize grip must keep the original Accent visible.
				tt.Press(gripX, gripY)
				tt.Move(gripX+20, gripY)
				tt.Frame()
				headerAfter, ok := tt.AccessByRole(ui.RoleColumnHeader, "Name")
				if !ok {
					t.Fatal("missing Name column header during drag")
				}
				img := tt.Image()
				pxX := int(headerAfter.Bounds.X + headerAfter.Bounds.W - 1)
				pressedAccent := false
				for dx := -1; dx <= 0; dx++ {
					if tablePixelWithinRounding(img.RGBAAt(pxX+dx, int(gripY)), wantAccent) {
						pressedAccent = true
						break
					}
				}
				tt.Release(gripX+20, gripY)
				if !pressedAccent {
					t.Fatalf("resize grip drag did not paint original Accent %v (subtle=%t)", wantAccent, subtle)
				}
			})
		}
	}
}

func TestTableSubtleSelectionReusesStableAppearanceSlotAcrossFrames(t *testing.T) {
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
	tok := app.Tokens()
	var sel ui.Selection[string]
	sel.Add("r0")
	list := ui.ListState{
		Selection: &sel,
		Key:       func(i int) any { return fmt.Sprintf("r%d", i) },
		Label:     func(i int) string { return fmt.Sprintf("Row %d", i) },
	}
	var seenCellThemes []*ui.Theme
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Adopt(c, app)
		ui.Column(c).Fill().Padding(16).Children(func() {
			table.Table(c, &list, []ui.TableColumn{
				{ID: "name", Title: "Name", Width: 200},
			}, 1, func(row, col int) {
				seenCellThemes = append(seenCellThemes, c.Theme())
				ui.Text(c, "Alpha").Height(28)
			}, table.Options{Label: "Records", ReduceMotion: true, SubtleSelection: true}).Height(140)
		})
	}, 320, 200)
	// Warm up before measuring repeated frames on the same root.
	for range 10 {
		tt.Frame()
	}
	seenCellThemes = seenCellThemes[:0]
	// Run 120 frames; if SubtleSelection allocated a fresh *ui.Theme each frame,
	// appearanceScope.overflow would grow linearly with every build pass.
	allocs := testing.AllocsPerRun(120, func() {
		tt.Frame()
	})
	if len(seenCellThemes) == 0 {
		t.Fatal("table cell builder did not run across repeated frames")
	}
	for i, th := range seenCellThemes {
		if th != app.Theme {
			t.Fatalf("frame %d cell theme pointer %p != adopted %p", i, th, app.Theme)
		}
	}
	// Verify subtle selection fill remains accurate after >120 frames on the same root.
	row, ok := tt.AccessByRole(ui.RoleRow, "Row 0")
	if !ok {
		t.Fatal("missing selected row after 120 frames")
	}
	wantRow := theme.Composite(tok.Selection.Surface, tok.Surface.Canvas)
	gotRow := tt.Image().RGBAAt(int(row.Bounds.X+row.Bounds.W-6), int(row.Bounds.Y+row.Bounds.H/2))
	if !tablePixelWithinRounding(gotRow, tableRGBA(wantRow)) {
		t.Fatalf("selected row fill after 120 frames = %v, want %v", gotRow, wantRow)
	}
	// Measure a second batch of 120 frames: allocations per frame must not grow
	// relative to the first batch (which would happen if overflow grew linearly).
	allocsLater := testing.AllocsPerRun(120, func() {
		tt.Frame()
	})
	if allocsLater > allocs+25 {
		t.Fatalf("allocations per frame grew across repeated builds: first=%.1f later=%.1f", allocs, allocsLater)
	}
}

func TestTableWithoutAdoptPreservesOverlayFallback(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
			wantOverlay := theme.TokensFor(app.Theme).Surface.Overlay
			var sel ui.Selection[int]
			sel.Add(0)
			list := ui.ListState{Selection: &sel}
			var cellOverlay ui.Color
			var seen bool
			tt := ui.NewTester(func(c *ui.Context) {
				// Intentionally set theme without theme.Adopt so Table constructs fallbackApp.
				c.SetTheme(app.Theme)
				ui.Column(c).Fill().Padding(12).Children(func() {
					table.Table(c, &list, []ui.TableColumn{
						{ID: "name", Title: "Name", Width: 180},
					}, 1, func(row, col int) {
						cellOverlay = theme.TokensOf(c).Surface.Overlay
						seen = true
						ui.Text(c, "Alpha").Height(28)
					}, table.Options{Label: "Records", ReduceMotion: true, SubtleSelection: true}).Height(140)
				})
			}, 300, 200)
			tt.Frame()
			if !seen {
				t.Fatal("table cell builder did not run")
			}
			if cellOverlay.A == 0 || cellOverlay != wantOverlay {
				t.Fatalf("%s cell Surface.Overlay = %+v, want non-transparent %+v", mode, cellOverlay, wantOverlay)
			}
		})
	}
}
