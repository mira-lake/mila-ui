package expandabletext_test

import (
	"image"
	"math"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/expandabletext"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestDisclosureLabelDuringMotion(t *testing.T) {
	for _, tc := range []struct {
		name, more, less string
	}{
		{"english", "Read more", "Show less"},
		{"chinese", "展开更多", "收起"},
		{"same", "Details", "Details"},
		{"longer-open", "More", "Hide full deployment notes"},
		{"longer-closed", "Read full deployment notes", "Less"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			open := ui.NewSignal(false)
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(s.Fill), s.Padding(16)).Children(func() {
					expandabletext.Text(open, "one\ntwo\nthree\nfour\nfive", expandabletext.Options{
						Lines: 1, Ease: ui.Linear, LineHeight: 1.5,
						MoreLabel: prop.Str(tc.more), LessLabel: prop.Str(tc.less),
					})
				})
			}, testkit.WithSize(360, 200), testkit.WithMode(theme.AppearanceDark))
			h.Key(0, ui.KeyTab)
			h.SettleMotion(0)
			initial := h.MustAccessByRole(ui.RoleButton, tc.more)
			if !initial.Focused || initial.ID == 0 {
				t.Fatal("missing initial disclosure focus")
			}
			btn := initial.Bounds

			// Sample only the label slot, excluding focus borders and the rotating icon.
			label := func(name string, expanded bool) *image.RGBA {
				t.Helper()
				info := h.MustAccessByRole(ui.RoleButton, name)
				if !info.Focused || info.ID != initial.ID || info.Expanded != expanded || info.Bounds.W != btn.W {
					t.Fatalf("disclosure changed identity, state or width: %+v", info)
				}
				r := info.Bounds
				r.X += 4
				r.Y = float32(math.Round(float64(r.Y))) + 4
				r.H -= 8
				r.W -= 25
				return testkit.CropRGBA(h.Image(), r)
			}
			closed := label(tc.more, false)
			press := func(key ui.Key) {
				t.Helper()
				before := h.Stats().Layers
				h.Key(0, key)
				if layers := h.Stats().Layers - before; layers != 0 {
					t.Errorf("disclosure painted %d extra layers on activation", layers)
				}
			}
			press(ui.KeySpace)
			first := label(tc.less, true)
			delta := h.AssertBudget("moving disclosure", testkit.Budget{Made: testkit.Zero, Shaped: testkit.Zero}, func() {
				h.Advance(104 * time.Millisecond)
			})
			if delta.Layers != 0 {
				t.Errorf("moving label painted %d extra layers", delta.Layers)
			}
			if !h.Animating() || h.MustAccessByRole(ui.RoleButton, tc.less).Bounds.Y <= btn.Y {
				t.Fatal("expected the disclosure to be moving down")
			}
			mid := label(tc.less, true)
			press(ui.KeyEnter)
			h.Advance(48 * time.Millisecond)
			reversed := label(tc.more, false)
			press(ui.KeySpace)
			h.SettleMotion(0)
			opened := label(tc.less, true)
			press(ui.KeyEnter)
			h.Advance(104 * time.Millisecond)
			closing := label(tc.more, false)

			// Compare the glyphs to the same button at rest. Allow a slight
			// opacity change, but never a second imprint or a blank frame.
			for _, frame := range []struct {
				phase     string
				got, want *image.RGBA
			}{
				{"first", first, opened}, {"opening", mid, opened},
				{"reversed", reversed, closed}, {"closing", closing, closed},
			} {
				var ink, delta int
				bg := frame.want.RGBAAt(0, 0)
				// The moving baseline and button can round to adjacent pixels.
				gotR, ok := testkit.PaintedBounds(frame.got, frame.got.RGBAAt(0, 0), 4)
				wantR, _ := testkit.PaintedBounds(frame.want, bg, 4)
				dy := gotR.Min.Y - wantR.Min.Y
				if !ok || dy < -1 || dy > 1 {
					t.Fatalf("%s: label bounds %v, want %v", frame.phase, gotR, wantR)
				}
				for y := max(0, -dy); y < frame.want.Bounds().Dy()-max(0, dy); y++ {
					for x := range frame.want.Bounds().Dx() {
						want := frame.want.RGBAAt(x, y)
						ink += testkit.ColorDist(want, bg)
						delta += testkit.ColorDist(frame.got.RGBAAt(x, y+dy), want)
					}
				}
				if ink == 0 || delta*5 > ink {
					t.Errorf("%s: label differs from resting glyphs by %d (total ink %d)", frame.phase, delta, ink)
				}
			}
		})
	}
}
