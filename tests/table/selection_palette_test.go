package table_test

import (
	"fmt"
	"image/color"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/table"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/treetable"
)

func TestTableSelectionPalette(t *testing.T) {
	presets := append(theme.PresetsFor(theme.AppearanceLight), theme.PresetsFor(theme.AppearanceDark)...)
	presets = append(presets, theme.PresetInfo{Mode: theme.AppearanceBlack, Name: "OLED"})
	for _, accent := range []s.Color{{}, s.Hex("#00a0e0"), s.Hex("#d97757")} {
		for _, hc := range []bool{false, true} {
			options := func(p theme.PresetInfo) theme.AppearanceOptions {
				return theme.AppearanceOptions{Mode: p.Mode, LightPreset: p.ID, DarkPreset: p.ID, HighContrast: hc, Accent: accent}
			}
			for _, from := range presets {
				t.Run(fmt.Sprintf("%s/hc=%v/%x", from.Name, hc, accent.R), func(t *testing.T) {
					checkSelectionTransitions(t, options(from), presets)
				})
			}
		}
	}
}

func checkSelectionTransitions(t *testing.T, initial theme.AppearanceOptions, presets []theme.PresetInfo) {
	tok := theme.ResolveOptions(initial, false)
	st, err := treetable.NewState([]treetable.Row{{ID: "tree", Label: "Tree MM"}})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(st.Close)
	sel := ui.NewSet[string]()
	key := func(r string) string { return r }
	cols := []ui.TableColumn{{ID: "name", Title: "Name", Width: 250}}
	cell := func(r string, _ int) { ui.Text(r).Style(s.FontWeight(s.Bold)) }
	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill)).Children(func() {
			table.Table([]string{"Flat MM"}, key, cols, cell, table.Options{SubtleSelection: prop.True}).SelectMany(sel).RowLabel(key).Style(s.Height(90))
			tbl := ui.Table([]string{"Direct MM"}, key, cols, cell).Select(ui.NewSignal("Direct MM")).RowLabel(key).Style(s.Height(90))
			tbl.Rows.Style(s.Background(s.Palette.Background))
			table.ApplySelectionStyle(tbl.Rows, *tok, true)
			treetable.TreeTable(st, cols, nil, treetable.Options{Selectable: prop.True}).Style(s.Height(90))
		})
	}, testkit.WithSize(300, 300), testkit.WithAppearanceOptions(initial), testkit.WithReduceMotion(true))
	h.MustClick("Flat MM")
	h.MustClick("Tree MM")
	h.MoveTo(pt(290, 295))

	for _, to := range presets {
		next := initial
		next.Mode, next.LightPreset, next.DarkPreset = to.Mode, to.ID, to.ID
		h.SetAppearanceOptions(next)
		if st.CurrentID() != "tree" || !sel.PeekHas("Flat MM") {
			t.Fatal("lost selection")
		}
		target := theme.ResolveOptions(next, false)
		fill, mark := tok.Selection.Surface, tok.Selection.Mark
		if target.Native.Dark != tok.Native.Dark {
			alpha := float32(.21)
			if target.Native.Dark {
				alpha = .18
			}
			mark = target.Native.Focus
			fill = mark.Alpha(alpha)
		}
		for _, label := range []string{"Flat MM", "Direct MM", "Tree MM"} {
			checkSelectionPixels(t, h, label, to.Name, theme.Composite(fill, target.Surface.Canvas), mark)
		}
	}
}

func checkSelectionPixels(t *testing.T, h *testkit.Harness, label, mode string, wantFill, wantMark s.Color) {
	t.Helper()
	img := h.Image()
	b := h.MustAccessByRole(ui.RoleRow, label).Bounds
	y := int(b.Y + b.H/2)
	fill := img.RGBAAt(220, y)
	mark := img.RGBAAt(int(b.X)+1, y)
	bg := s.RGB(fill.R, fill.G, fill.B)
	contrast := func(px color.RGBA) float64 { return theme.ContrastRatio(s.RGB(px.R, px.G, px.B), bg) }
	r := h.MustAccessByRole(ui.RoleText, label).Bounds
	var best float64
	for y := int(r.Y); y < int(r.Y+r.H); y++ {
		for x := int(r.X); x < int(r.X+r.W); x++ {
			best = max(best, contrast(img.RGBAAt(x, y)))
		}
	}
	if best < theme.ContrastNormalText || contrast(mark) < theme.ContrastNonText ||
		!tablePixelWithinRounding(fill, tableRGBA(wantFill)) || !tablePixelWithinRounding(mark, tableRGBA(wantMark)) {
		t.Errorf("%s to %s: fill %v want %v, mark %v want %v, glyph contrast %.2f, mark contrast %.2f", label, mode, fill, tableRGBA(wantFill), mark, tableRGBA(wantMark), best, contrast(mark))
	}
}

func TestTableOpaqueSelectionOnCard(t *testing.T) {
	h := testkit.New(t, func() {
		tbl := table.Table([]string{"Selected"}, func(r string) string { return r }, []ui.TableColumn{{ID: "name", Title: "Name", Width: 180}}, func(r string, _ int) { ui.Text(r) }, table.Options{SubtleSelection: prop.True, Borderless: true}).Select(ui.NewSignal("Selected")).Style(s.Size(s.Fill))
		motion.ApplyTableRowSurface(tbl, s.RGB(28, 28, 28))
	}, testkit.WithSize(250, 140), testkit.WithMode(theme.AppearanceBlack))
	r := h.MustFind("Selected")
	if got, want := h.Image().RGBAAt(150, int(r.Y+r.H/2)), tableRGBA(theme.Resolve(theme.AppearanceBlack, false).Selection.Surface); got != want {
		t.Fatalf("card selection fill = %v, want %v", got, want)
	}
}
