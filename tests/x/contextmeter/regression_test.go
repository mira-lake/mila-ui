package contextmeter_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/contextmeter"
)

func TestContextWindowCategoriesChevronInRTL(t *testing.T) {
	renderChevron := func(dir ui.Direction) []byte {
		v := windowSnapshot(false)
		v.Threshold = 0
		st := contextmeter.NewContextCapacityState(v)
		st.SetWindowExpanded(true)
		st.SetCategoriesExpanded(false)
		h := testkit.New(t, func() {
			ui.Column().Direction(dir).Style(s.Width(320), s.Padding(8)).Children(func() {
				contextmeter.ContextWindow(st, contextmeter.ContextWindowOptions{})
			})
		}, testkit.WithSize(360, 420), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.SettleFrames(2)

		trig, ok := h.AccessByRole(ui.RoleDisclosure, "Context categories")
		if !ok {
			t.Fatalf("missing Context categories disclosure in dir=%v; access=%v", dir, h.AccessAll())
		}
		if trig.Expanded {
			t.Fatalf("dir=%v categories disclosure stayed expanded", dir)
		}
		b := trig.Bounds
		x0 := int(b.X + b.W - 12)
		if dir == ui.RightToLeft {
			x0 = int(b.X)
		}
		y0 := int(b.Y + (b.H-12)/2)
		img := h.Image()
		out := make([]byte, 12*12)
		minV, maxV := byte(255), byte(0)
		for dy := range 12 {
			for dx := range 12 {
				p := img.RGBAAt(x0+dx, y0+dy)
				v := uint8((int(p.R) + int(p.G) + int(p.B)) / 3)
				out[dy*12+dx] = v
				if v < minV {
					minV = v
				}
				if v > maxV {
					maxV = v
				}
			}
		}
		if maxV-minV < 15 {
			t.Fatalf("dir=%v chevron crop at (%d,%d) has no visible glyph (min=%d max=%d bounds=%+v)", dir, x0, y0, minV, maxV, b)
		}
		return out
	}

	ltr := renderChevron(ui.LeftToRight)
	rtl := renderChevron(ui.RightToLeft)
	sameDiff, mirrorDiff := 0, 0
	for y := range 12 {
		for x := range 12 {
			a := int(ltr[y*12+x])
			bSame := int(rtl[y*12+x])
			bMir := int(rtl[y*12+(11-x)])
			if a > bSame {
				sameDiff += a - bSame
			} else {
				sameDiff += bSame - a
			}
			if a > bMir {
				mirrorDiff += a - bMir
			} else {
				mirrorDiff += bMir - a
			}
		}
	}
	t.Logf("chevron diffs: sameDiff=%d mirrorDiff=%d", sameDiff, mirrorDiff)
	if mirrorDiff >= sameDiff/2 {
		t.Fatalf("Categories chevron in RTL is not horizontally mirrored (mirrorDiff=%d, sameDiff=%d)", mirrorDiff, sameDiff)
	}
}

func TestContextCapacityTrackKeepsNodesOnUnrelatedUpdates(t *testing.T) {
	t.Run("UnrelatedSnapshotFieldUpdate", func(t *testing.T) {
		pctSig := ui.NewSignal("40%")
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(320), s.Padding(8)).Children(func() {
				contextmeter.ContextCapacityTrack(func() contextmeter.ContextSnapshot {
					return contextmeter.ContextSnapshot{
						Used:    contextmeter.ContextAmount{Known: true, Amount: 40000},
						Window:  contextmeter.ContextAmount{Known: true, Amount: 100000},
						Percent: pctSig.Get(),
					}
				})
			})
		}, testkit.WithSize(360, 120), testkit.WithReduceMotion(true))
		h.SettleFrames(2)

		before := h.Stats()
		pctSig.Set("40.0%")
		h.Frame()
		after := h.Stats()
		if made := after.Made - before.Made; made != 0 {
			t.Fatalf("ContextCapacityTrack rebuilt %d nodes on unrelated Percent update (want 0)", made)
		}
	})

	t.Run("UnknownTrackThemeSwitch", func(t *testing.T) {
		optsSig := ui.NewSignal(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		h := testkit.New(t, func() {
			theme.WithOptions(optsSig, func() {
				ui.Column().Style(s.Width(320), s.Padding(8)).Children(func() {
					contextmeter.ContextCapacityTrack(func() contextmeter.ContextSnapshot {
						return contextmeter.ContextSnapshot{}
					})
				})
			})
		}, testkit.WithSize(360, 120), testkit.WithReduceMotion(true))
		h.SettleFrames(2)

		before := h.Stats()
		optsSig.Set(theme.AppearanceOptions{Mode: theme.AppearanceDark})
		h.Frame()
		after := h.Stats()
		if made := after.Made - before.Made; made != 0 {
			t.Fatalf("ContextCapacityTrack unknown track rebuilt %d nodes on theme switch (want 0)", made)
		}
	})
}
