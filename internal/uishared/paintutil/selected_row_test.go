package paintutil

import (
	"fmt"
	"image/color"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestSelectedRow(t *testing.T) {
	var row SelectedRow
	icon := ui.MustParseSVG([]byte(`<svg viewBox="0 0 8 8"><rect width="8" height="8" fill="currentColor"/></svg>`))
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, hc := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/contrast=%t", mode, hc), func(t *testing.T) {
				ui.TakeTurn(t)
				tok := theme.Resolve(mode, hc)
				if n := testing.AllocsPerRun(100, func() { row.Style(tok) }); n != 0 {
					t.Errorf("cached style allocated %g times", n)
				}
				disabled := ui.NewSignal(false)
				h := ui.NewTester(func() {
					theme.AdoptTokens(ui.NewSignal(tok))
					ui.Box().Style(s.Size(s.Fill), s.Background(tok.Surface.Canvas)).Children(func() {
						el := ui.ButtonBase().Label("Row").Style(s.Size(80, 40), row.Style(tok))
						el.Checked(true).DimDisabled(false).Disabled(disabled).OnClick(func() {})
						el.Children(func() { ui.Icon(icon).Style(s.Size(8)) })
					})
				}, 96, 64)
				t.Cleanup(h.Close)
				check := func(state string, x, y int, want s.Color) {
					t.Helper()
					w := theme.Composite(want, tok.Surface.Canvas)
					got := h.Image().RGBAAt(x, y)
					near := func(a, b uint8) bool { return max(a, b)-min(a, b) <= 1 }
					if !near(got.R, w.R) || !near(got.G, w.G) || !near(got.B, w.B) || got.A != 255 {
						t.Errorf("%s = %v, want %v", state, got, color.RGBA{R: w.R, G: w.G, B: w.B, A: 255})
					}
				}
				check("rest", 24, 20, tok.Selection.Surface)
				check("ink", 40, 20, tok.Selection.Text)
				if hc {
					check("selected edge", 24, 0, tok.SelectionOutline())
				}
				h.Key(0, ui.KeyTab)
				check("focus", 24, 20, tok.Selection.Surface)
				check("focus edge", 24, 0, tok.Focus.Ring)
				h.KeyPress(0, ui.KeySpace)
				check("space", 24, 20, tok.Selection.SurfacePressed)
				check("pressed edge", 24, 0, tok.Focus.Ring)
				h.KeyRelease(0, ui.KeySpace)
				h.MoveTo(ui.Point{X: 30, Y: 10})
				check("hover", 24, 20, tok.Selection.SurfaceHover)
				disabled.Set(true)
				h.Frame()
				check("disabled", 24, 20, tok.Surface.Canvas)
				check("disabled edge", 24, 0, tok.Surface.Canvas)
				check("disabled ink", 40, 20, tok.Disabled.Text)
			})
		}
	}
}

func BenchmarkSelectedRow(b *testing.B) {
	tok := theme.Resolve(theme.AppearanceLight, false)
	var selectedRow SelectedRow
	selectedRow.Style(tok)
	b.ReportAllocs()
	for b.Loop() {
		_ = selectedRow.Style(tok)
	}
}

func TestSelectedRowCopiedTokens(t *testing.T) {
	var row SelectedRow
	tok := theme.Resolve(theme.AppearanceLight, false)
	before := row.Style(tok)
	focused := *tok
	focused.Focus.Ring = s.Transparent
	after := row.Style(&focused)
	if before == after {
		t.Error("stale focus ring")
	}
	disabled := focused
	disabled.Disabled.Text = s.Transparent
	if row.Style(&disabled) == after {
		t.Error("stale disabled ink")
	}
}

func TestTransparentSelectionMark(t *testing.T) {
	ui.TakeTurn(t)
	tok := theme.Resolve(theme.AppearanceLight, false)
	tt := ui.NewTester(func() {
		ui.Box().Style(s.Size(40), s.Background(tok.Surface.Canvas)).Draw(func(p *ui.Painter, r ui.Rect) {
			PaintSelectionMark(p, r, tok, false, SelectionMark{})
			PaintSelectionMark(p, r, tok, true, SelectionMark{Color: s.Transparent})
		})
	}, 60, 60)
	defer tt.Close()
	img := tt.Image()
	bg := img.RGBAAt(20, 20)
	if img.RGBAAt(1, 20) == bg || img.RGBAAt(38, 20) != bg {
		t.Error("default and transparent marks must differ")
	}
}
