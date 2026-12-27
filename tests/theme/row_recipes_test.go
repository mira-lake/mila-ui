package theme_test

import (
	"fmt"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestRowRecipeStates(t *testing.T) {
	inkSample := ui.MustParseSVG([]byte(`<svg viewBox="0 0 8 8"><rect width="8" height="8" fill="currentColor"/></svg>`))
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, hc := range []bool{false, true} {
			opts := theme.AppearanceOptions{Mode: mode, HighContrast: hc}
			tok := theme.ResolveOptions(opts, false)
			for _, row := range []rowCase{
				{"tree", tok.Recipes.TreeRow, false, false},
				{"quiet", tok.Recipes.QuietInteractive, false, false},
				{"selected", tok.Recipes.SelectedRow, true, false},
				{"menu", tok.Recipes.MenuItem, false, true},
			} {
				t.Run(fmt.Sprintf("%s/contrast=%t/%s", mode, hc, row.name), func(t *testing.T) {
					checkRowStates(t, opts, tok, row, inkSample)
				})
			}
		}
	}
}

type rowCase struct {
	name           string
	recipe         s.Attr
	selected, menu bool
}

func checkRowStates(t *testing.T, opts theme.AppearanceOptions, tok *theme.Tokens, row rowCase, inkSample *ui.SVG) {
	disabled := ui.NewSignal(false)
	h := testkit.NewCanvas(t, func() {
		// Checked alone must never change the chosen base or mask disabled styling.
		el := ui.ButtonBase().Label("Row").Style(s.Size(80, 40), row.recipe)
		el.Checked(!row.menu).DimDisabled(false).Disabled(disabled).OnClick(func() {})
		el.Children(func() {
			ui.Icon(inkSample).Style(s.Size(8))
		})
	}, testkit.WithSize(96, 64), testkit.WithAppearanceOptions(opts))
	check := func(state string, y int, want s.Color) {
		t.Helper()
		want = theme.Composite(want, tok.Surface.Canvas)
		if got := h.Image().RGBAAt(24, y); !testkit.RGBANear(got, rgbaOf(want), 1) {
			t.Errorf("%s = %v, want %v", state, got, rgbaOf(want))
		}
	}
	rest, hover, pressed := tok.Surface.Canvas, tok.Surface.Hover, tok.Surface.Pressed
	if row.selected {
		rest, hover, pressed = tok.Selection.Surface, tok.Selection.SurfaceHover, tok.Selection.SurfacePressed
	}
	check("rest", 20, rest)
	if row.selected {
		if got := h.Image().RGBAAt(40, 20); got != rgbaOf(tok.Selection.Text) {
			t.Errorf("selected ink = %v, want %v", got, rgbaOf(tok.Selection.Text))
		}
		if opts.HighContrast {
			check("selected edge", 0, tok.SelectionOutline())
		}
	}
	h.Key(0, ui.KeyTab)
	if row.menu {
		rest = hover
	}
	check("focus", 20, rest)
	check("focus edge", 0, tok.Focus.Ring)
	h.KeyPress(0, ui.KeySpace)
	check("space", 20, pressed)
	check("pressed edge", 0, tok.Focus.Ring)
	h.KeyRelease(0, ui.KeySpace)
	h.MoveTo(ui.Point{X: 30, Y: 10})
	check("hover", 20, hover)
	disabled.Set(true)
	h.Frame()
	check("disabled", 20, tok.Surface.Canvas)
	if got := h.Image().RGBAAt(40, 20); got != rgbaOf(tok.Disabled.Text) {
		t.Errorf("disabled ink = %v, want %v", got, rgbaOf(tok.Disabled.Text))
	}
}
