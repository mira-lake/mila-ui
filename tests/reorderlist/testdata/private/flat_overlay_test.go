package reorderlist

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestFlatInsetSelectedRowOverlayAllocFreeInDefaultThemes(t *testing.T) {
	ui.TakeTurn(t)
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark} {
		t.Run(string(mode), func(t *testing.T) {
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
			var state State
			items := []Item{
				{ID: "a", Title: "Alpha", Detail: "Selected inset row"},
				{ID: "b", Title: "Beta"},
			}
			tt := ui.NewTester(func() {
				theme.WithAppearance(app, func() {
					ui.Column().Style(s.Size(s.Fill), s.Padding(12)).Children(func() {
						List(&state, items, Options{
							Surface:    SurfaceInset,
							SelectedID: prop.Str("a"),
							Accent:     s.Hex("#B88CFF"),
							OnReorder:  func(Move) {},
						})
					})
				})
			}, 320, 160)
			defer tt.Close()

			tt.Frame()
			tt.Frame()
			if state.owner == nil {
				t.Fatal("missing mounted list controller")
			}
			rec := state.owner.rows[state.owner.rowKeyAt(0)]
			if rec == nil || !rec.rowEl.Valid() || !rec.snap.selectedRow {
				t.Fatalf("missing selected row element: rec=%v", rec)
			}
			if n := testing.AllocsPerRun(32, func() {
				rec.rowEl.Repaint()
				tt.Frame()
			}); n != 0 {
				t.Fatalf("mode %s selected inset row repaint allocated %v times, want 0", mode, n)
			}
		})
	}
}

func TestFlatInsetSelectedRowOLEDCustomAccentEdge(t *testing.T) {
	ui.TakeTurn(t)
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack})
	var state State
	items := []Item{
		{ID: "a", Title: "Alpha", Detail: "Selected inset row"},
		{ID: "b", Title: "Beta"},
	}
	tt := ui.NewTester(func() {
		theme.WithAppearance(app, func() {
			ui.Column().Style(s.Size(s.Fill), s.Padding(12), s.Background(app.Tokens().Surface.Canvas)).Children(func() {
				List(&state, items, Options{
					Surface:    SurfaceInset,
					SelectedID: prop.Str("a"),
					Accent:     s.Hex("#B88CFF"),
					OnReorder:  func(Move) {},
				})
			})
		})
	}, 320, 160)
	defer tt.Close()

	tt.Frame()
	r, ok := tt.AccessByRole(ui.RoleListItem, "")
	if !ok {
		t.Fatal("missing selected list item")
	}
	img := tt.Image()
	x, y := int(r.Bounds.X+r.Bounds.W/2), int(r.Bounds.Y)
	fill := img.RGBAAt(x, y+4)
	bg := s.RGB(fill.R, fill.G, fill.B)
	peak := 1.0
	for dy := 0; dy < 3; dy++ {
		p := img.RGBAAt(x, y+dy)
		peak = max(peak, theme.ContrastRatio(s.RGB(p.R, p.G, p.B), bg))
	}
	if peak < theme.ContrastNonText {
		t.Fatalf("OLED inset selected row border contrast = %.4f, want >= %.2f", peak, theme.ContrastNonText)
	}
}
