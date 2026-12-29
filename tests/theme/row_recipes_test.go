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
				{"tree", tok.Recipes.TreeRow, false},
				{"quiet", tok.Recipes.QuietInteractive, false},
				{"menu", tok.Recipes.MenuItem, true},
			} {
				t.Run(fmt.Sprintf("%s/contrast=%t/%s", mode, hc, row.name), func(t *testing.T) {
					checkRowStates(t, opts, tok, row, inkSample)
				})
			}
		}
	}
}

type rowCase struct {
	name   string
	recipe s.Attr
	menu   bool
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
	if row.menu && opts.Mode == theme.AppearanceDark {
		hover = tok.MenuRowSurface(false, true, false)
		pressed = tok.MenuRowSurface(false, true, true)
	}
	check("rest", 20, rest)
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

func TestMenuRowSurface(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		tok := theme.Resolve(mode, false)
		for _, sel := range []bool{false, true} {
			for _, hi := range []bool{false, true} {
				for _, press := range []bool{false, true} {
					if mode == theme.AppearanceDark && !sel && (hi || press) {
						continue
					}
					if got, want := tok.MenuRowSurface(sel, hi, press), tok.InteractiveSurface(sel, hi, press); got != want {
						t.Errorf("%s selected=%t highlighted=%t pressed=%t: got %v want %v", mode, sel, hi, press, got, want)
					}
				}
			}
		}
	}
	custom := *theme.Resolve(theme.AppearanceDark, false)
	custom.Surface.OverlayOpaque = s.RGB(25, 42, 57)
	hover := custom.MenuRowSurface(false, true, false)
	press := custom.MenuRowSurface(false, false, true)
	panel := custom.Surface.OverlayOpaque
	if hover.B <= hover.R || theme.ContrastRatio(hover, panel) < 1.24 || theme.ContrastRatio(press, panel) <= theme.ContrastRatio(hover, panel) || press != custom.MenuRowSurface(false, true, true) {
		t.Errorf("panel %v: hover %v press %v", panel, hover, press)
	}
}

func TestDarkMenuRowHierarchy(t *testing.T) {
	for _, tc := range testkit.DarkMenuAppearances() {
		t.Run(tc.Name, func(t *testing.T) {
			tok := theme.ResolveOptions(tc.Opts, false)
			panel := tok.Surface.OverlayOpaque
			selected := theme.Composite(tok.Selection.Surface, panel)
			limit := theme.ContrastRatio(selected, panel)
			last := 1.0
			for _, pressed := range []bool{false, true} {
				fill := tok.MenuRowSurface(false, true, pressed)
				r := theme.ContrastRatio(fill, panel)
				want := 1.28
				if pressed {
					want = 1.38
				}
				want = min(want, limit)
				if r < want-.025 || r > want+.015 || r > limit || r <= last {
					t.Errorf("press=%t fill=%v contrast %.4f, target %.3f, selection %.4f", pressed, fill, r, want, limit)
				}
				if ratio := theme.ContrastRatio(tok.Text.Primary, fill); ratio < theme.ContrastNormalText {
					t.Errorf("primary contrast %.3f", ratio)
				}
				last = r
			}
		})
	}
}
