package segmented_test

import (
	"fmt"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/segmented"
)

func TestSegmentedPinnedIconClip(t *testing.T) {
	for _, w := range []float32{12, 18, 24, 48} {
		t.Run(fmt.Sprint(w), func(t *testing.T) {
			sel := ui.NewSignal("a")
			var log []string
			draw := func(icon *ui.SVG) *testkit.Harness {
				return testkit.New(t, func() {
					ui.Column().Style(s.Padding(12)).Children(func() {
						segmented.Segmented(sel, []segmented.SegmentOption{
							{ID: "a", Label: "Alpha"},
							{ID: "b", Label: "Beta", Width: w, Icon: icon},
							{ID: "c", Label: "Gamma"},
						}, segmented.Options{OnChange: func(id string) { log = append(log, id) }})
					})
				}, testkit.WithSize(360, 140),
					testkit.WithReduceMotion(true))
			}
			blank := ui.MustParseSVG([]byte(
				`<svg width="24" height="24" viewBox="0 0 24 24">` +
					`<rect width="24" height="24" fill="none" stroke="none"/>` +
					`</svg>`,
			))
			ref := draw(blank)
			bg := ref.SnapshotRGBA()
			h := draw(icons.Grid())
			img := h.SnapshotRGBA()
			b := h.MustAccessByRole(ui.RoleRadio, "Beta").Bounds
			g := h.MustAccessByRole(ui.RoleRadio, "Gamma").Bounds
			if b != ref.MustAccessByRole(ui.RoleRadio, "Beta").Bounds ||
				g != ref.MustAccessByRole(ui.RoleRadio, "Gamma").Bounds ||
				b.X+b.W > g.X {
				t.Fatal("geometry mismatch")
			}
			if n := testkit.DiffPixels(testkit.CropRGBA(img, g), testkit.CropRGBA(bg, g)); n != 0 {
				t.Errorf("icon changed %d pixels in the next segment", n)
			}
			h.ClickAt(b.Center())
			if sel.Peek() != "b" || len(log) != 1 || log[0] != "b" {
				t.Errorf("selected=%s changes=%v", sel.Peek(), log)
			}
		})
	}
}
