package reorderlist_test

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/reorderlist"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestSelectedCustomAccentRowTextAndEdgeContrast(t *testing.T) {
	for _, opts := range contrastAppearances() {
		app := theme.NewAppearance(opts)
		tok := app.Tokens()
		t.Run(fmt.Sprintf("%s/%s", opts.Mode, opts.LightPreset), func(t *testing.T) {
			var state reorderlist.State
			items := []reorderlist.Item{{ID: "a", Title: "Alpha", Detail: "Balanced default"}, {ID: "b", Title: "Beta"}}
			tt := ui.NewTester(func(c *ui.Context) {
				theme.Adopt(c, app)
				ui.Column(c).Fill().Background(tok.Surface.Canvas).Padding(16).Children(func() {
					reorderlist.List(c, &state, items, reorderlist.Options{
						SelectedID: "a", Accent: ui.Hex("#B88CFF"), ReduceMotion: true,
						OnReorder: func(reorderlist.Move) {},
					})
				})
			}, 360, 190)
			tt.SetScale(3)
			r, ok := tt.AccessByRole(ui.RoleListItem, "")
			if !ok {
				t.Fatal("missing selected item")
			}
			tt.Move(r.Bounds.X+r.Bounds.W/2, r.Bounds.Y+r.Bounds.H/2)
			img := tt.Image()
			x, y := int(3*(r.Bounds.X+r.Bounds.W/2)), int(3*r.Bounds.Y)
			fill := img.RGBAAt(x, y+9)
			bg := ui.RGB(fill.R, fill.G, fill.B)
			checkTextContrast(t, tt, "Balanced default", bg)
			peak := 1.0
			for dy := 0; dy < 4; dy++ {
				p := img.RGBAAt(x, y+dy)
				peak = max(peak, theme.ContrastRatio(ui.RGB(p.R, p.G, p.B), bg))
			}
			if peak < theme.ContrastNonText {
				t.Errorf("custom row boundary contrast %.4f", peak)
			}
		})
	}
}

func TestDropTargetHeaderSupportingTextContrast(t *testing.T) {
	for _, opts := range contrastAppearances() {
		app := theme.NewAppearance(opts)
		tok := app.Tokens()
		t.Run(fmt.Sprintf("%s/%s", opts.Mode, opts.LightPreset), func(t *testing.T) {
			var state reorderlist.State
			groups := []reorderlist.Group{
				{ID: "a", Title: "Favorites", Items: []reorderlist.Item{{ID: "a1", Title: "Alpha"}}},
				{ID: "b", Title: "Available", Description: "New entries", EmptyMessage: "Drop an item"},
			}
			tt := ui.NewTester(func(c *ui.Context) {
				theme.Adopt(c, app)
				ui.Column(c).Fill().Background(tok.Surface.Canvas).Padding(16).Children(func() {
					reorderlist.Groups(c, &state, groups, reorderlist.GroupOptions{
						List:   reorderlist.Options{ReduceMotion: true, Accent: ui.Hex("#B88CFF")},
						OnMove: func(reorderlist.GroupMove) { t.Fatal("preview committed a move") },
					})
				})
			}, 360, 230)
			tt.SetScale(3)
			tt.SetLocale("en")
			x, y, _ := gripCenter(t, tt, "Alpha", 1, 1)
			header, ok := tt.AccessByRole(ui.RoleHeading, "Available · 0")
			if !ok {
				t.Fatal("missing destination header")
			}
			r := header.Bounds
			sx, sy := int(3*(r.X+r.W*.75)), int(3*(r.Y+r.H/2))
			resting := tt.Image().RGBAAt(sx, sy)
			tt.Press(x, y)
			tt.Move(x, r.Y+20)
			target := tt.Image().RGBAAt(sx, sy)
			if !state.Dragging() || target == resting {
				t.Fatalf("destination was not highlighted: resting %v, dragging %v", resting, target)
			}
			checkTextContrast(t, tt, "New entries", ui.RGB(target.R, target.G, target.B))
			tt.Key(0, ui.KeyEscape)
			tt.Release(x, y)
		})
	}
}

func contrastAppearances() []theme.AppearanceOptions {
	options := []theme.AppearanceOptions{{Mode: theme.AppearanceBlack}}
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark} {
		for _, preset := range theme.PresetsFor(mode) {
			options = append(options, theme.AppearanceOptions{Mode: mode, LightPreset: preset.ID, DarkPreset: preset.ID})
		}
	}
	return options
}

func checkTextContrast(t *testing.T, tt *ui.Tester, label string, bg ui.Color) {
	t.Helper()
	r, ok := tt.Find(label)
	if !ok || r.W <= 0 || r.H <= 0 {
		t.Fatalf("missing text %q", label)
	}
	img := tt.Image()
	peak := 1.0
	for y := int(3*r.Y) + 1; y < int(3*(r.Y+r.H))-1; y++ {
		for x := int(3*r.X) + 1; x < int(3*(r.X+r.W))-1; x++ {
			p := img.RGBAAt(x, y)
			peak = max(peak, theme.ContrastRatio(ui.RGB(p.R, p.G, p.B), bg))
		}
	}
	if peak < theme.ContrastNormalText {
		t.Errorf("%q strongest text pixel contrast = %.4f, want at least %.1f (background %v)", label, peak, theme.ContrastNormalText, bg)
	}
}
