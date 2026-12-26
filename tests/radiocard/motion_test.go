package radiocard_test

import (
	"bytes"
	"fmt"
	"math"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/radiocard"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func radioScheduled(h *testkit.Harness) bool {
	return h.Animating() || h.FrameRequested() || h.Timers() > 0
}

// The ring occupies the existing top edge; dots and focus outlines are outside
// this narrow band. Read the actual software rendering, not an animation model.
func radioRingCenter(t *testing.T, h *testkit.Harness, card ui.Rect) float64 {
	t.Helper()
	img := h.Image()
	sum, count := 0.0, 0
	for y := int(card.Y); y < int(card.Y)+5; y++ {
		for x := 0; x < img.Bounds().Dx(); x++ {
			p := img.RGBAAt(x, y)
			if int(p.B) > int(p.R)+45 && int(p.B) > int(p.G)+30 {
				sum += float64(x)
				count++
			}
		}
	}
	if count == 0 {
		t.Fatal("no selection ring on the card's top edge")
	}
	return sum / float64(count)
}

func radioMotionBounds(t *testing.T, h *testkit.Harness, label string) ui.Rect {
	t.Helper()
	return h.MustAccessByRole(ui.RoleRadio, label).Bounds
}

func TestRadioCardsSharedRingTravelInterruptionResizeAndRest(t *testing.T) {
	selected := ui.NewSignal("a")
	reduced := ui.NewSignal(false)
	hidden := ui.NewSignal(false)
	options := []radiocard.Option{
		{ID: "a", Label: "Alpha"},
		{ID: "b", Label: "Beta"},
		{ID: "c", Label: "Gamma", Description: "A taller option with a useful explanation."},
	}

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
			ui.Column().Style(s.Width(s.Fill)).Hidden(hidden).Children(func() {
				theme.WithReducedMotion(reduced, func() {
					radiocard.RadioCards(selected, options, radiocard.Options{
						Label: prop.Str("Motion"),
					})
				})
			})
		})
	}, testkit.WithSize(716, 350))

	a, b, c := radioMotionBounds(t, h, "Alpha"), radioMotionBounds(t, h, "Beta"), radioMotionBounds(t, h, "Gamma")
	start := radioRingCenter(t, h, a)
	if math.Abs(start-float64(a.X+a.W/2)) > 2 {
		t.Fatalf("settled ring is not on the accepted edge: %.1f %+v", start, a)
	}
	if radioScheduled(h) {
		t.Fatal("initial selection animated on mount")
	}

	h.MustClick("Beta")
	if selected.Peek() != "b" {
		t.Fatal("decoration intercepted selection")
	}
	atZero := radioRingCenter(t, h, a)
	if math.Abs(atZero-start) > 2 {
		t.Fatalf("ring jumped to new card instead of starting at the old: %.1f -> %.1f", start, atZero)
	}
	// Step one tick past matchStart's size-track check, then assert steady
	// travel frames perform zero rebuilds, zero measurement, zero shaping, and
	// zero reactive bindings.
	h.Frame()
	h.AssertBudget("radiocard ring travel paint-only", testkit.Budget{
		Made:     testkit.Zero,
		Measured: testkit.Zero,
		Shaped:   testkit.Zero,
		Bindings: testkit.Zero,
	}, func() {
		h.Advance(64 * time.Millisecond)
	})
	middle := radioRingCenter(t, h, a)
	if middle <= start+5 || middle >= float64(b.X+b.W/2)-5 {
		t.Fatalf("no visible in-between ring: start %.1f middle %.1f target %+v", start, middle, b)
	}

	// Mid-flight retarget to Gamma must continue smoothly without jumping
	// directly to Gamma or snapping back to Beta.
	h.MustClick("Gamma")
	redirected := radioRingCenter(t, h, a)
	if math.Abs(redirected-middle) > 3 {
		t.Fatalf("rapid retarget jumped: %.1f -> %.1f", middle, redirected)
	}
	h.Advance(80 * time.Millisecond)
	towardGamma := radioRingCenter(t, h, a)
	if towardGamma <= redirected+5 || towardGamma >= float64(c.X+c.W/2)-5 {
		t.Fatalf("retarget did not travel smoothly toward Gamma: %.1f -> %.1f (Gamma=%+v)", redirected, towardGamma, c)
	}
	h.Advance(2 * time.Second)
	end := radioRingCenter(t, h, c)
	if math.Abs(end-float64(c.X+c.W/2)) > 2 || radioScheduled(h) {
		t.Fatalf("spring failed to settle: %.1f target %+v scheduled %v", end, c, radioScheduled(h))
	}

	// Traveling back to an earlier sibling must remain over later siblings.
	h.MustClick("Alpha")
	h.Advance(80 * time.Millisecond)
	back := radioRingCenter(t, h, a)
	if back <= start+5 || back >= end-5 {
		t.Fatalf("reverse ring is occluded or jumped: %.1f", back)
	}
	h.Advance(2 * time.Second)

	h.MustClick("Gamma")
	h.Advance(2 * time.Second)

	h.Resize(390, 350)
	c = radioMotionBounds(t, h, "Gamma")
	if math.Abs(radioRingCenter(t, h, c)-float64(c.X+c.W/2)) > 2 || radioScheduled(h) {
		t.Fatal("window resize replayed selection motion")
	}

	// Explicit reduction jumps, retaining native input and checked semantics.
	reduced.Set(true)
	h.Frame()
	h.MustClick("Alpha")
	a = radioMotionBounds(t, h, "Alpha")
	if math.Abs(radioRingCenter(t, h, a)-float64(a.X+a.W/2)) > 2 || radioScheduled(h) {
		t.Fatal("explicit reduced motion did not jump to the target")
	}

	reduced.Set(false)
	h.Frame()
	h.SetReduceMotion(true)
	h.Frame()
	h.MustClick("Beta")
	b = radioMotionBounds(t, h, "Beta")
	if math.Abs(radioRingCenter(t, h, b)-float64(b.X+b.W/2)) > 2 || radioScheduled(h) {
		t.Fatal("system reduced motion did not jump")
	}

	hidden.Set(true)
	h.Frame()
	h.Advance(2 * time.Second)
	if radioScheduled(h) {
		t.Fatal("hidden cards kept requesting frames")
	}
}

func TestRadioCardsRingIsScopedPerNativeGroup(t *testing.T) {
	selected := ui.NewSignal("a")
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16), s.Gap(24)).Children(func() {
			for i := range 2 {
				radiocard.RadioCards(selected, []radiocard.Option{
					{ID: "a", Label: fmt.Sprintf("Alpha %d", i)},
					{ID: "b", Label: fmt.Sprintf("Beta %d", i)},
				}, radiocard.Options{Label: prop.Str(fmt.Sprintf("Group %d", i))})
			}
		})
	}, testkit.WithSize(600, 350))

	h.MustClick("Beta 0")
	h.Advance(80 * time.Millisecond)
	a := radioMotionBounds(t, h, "Alpha 0")
	b := radioMotionBounds(t, h, "Alpha 1")
	if math.Abs(radioRingCenter(t, h, a)-radioRingCenter(t, h, b)) > 2 {
		t.Fatal("groups binding the same value shared one ring identity")
	}
	h.Advance(2 * time.Second)
	if radioScheduled(h) {
		t.Fatal("two-group animation failed to rest")
	}
}

func TestRadioCardsListRingInterpolatesUnequalHeights(t *testing.T) {
	selected := ui.NewSignal("a")
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
			radiocard.RadioCards(selected, []radiocard.Option{
				{ID: "a", Label: "Short"},
				{ID: "b", Label: "Tall", Description: "First line\nSecond line\nThird line"},
			}, radiocard.Options{Label: prop.Str("List"), Layout: radiocard.List})
		})
	}, testkit.WithSize(450, 400))

	a, b := radioMotionBounds(t, h, "Short"), radioMotionBounds(t, h, "Tall")
	span := func() (int, int) {
		t.Helper()
		img := h.Image()
		lo, hi := img.Bounds().Dy(), -1
		for x := int(a.X+a.W) - 3; x < int(a.X+a.W); x++ {
			for y := 0; y < img.Bounds().Dy(); y++ {
				p := img.RGBAAt(x, y)
				if int(p.B) > int(p.R)+45 && int(p.B) > int(p.G)+30 {
					lo = min(lo, y)
					hi = max(hi, y)
				}
			}
		}
		if hi < lo {
			t.Fatal("list ring is missing")
		}
		return lo, hi
	}
	firstLo, firstHi := span()
	h.MustClick("Tall")
	h.Advance(80 * time.Millisecond)
	middleLo, middleHi := span()
	h.Advance(2 * time.Second)
	finalLo, finalHi := span()
	if !(firstLo < middleLo && middleLo < finalLo && firstHi-firstLo < middleHi-middleLo && middleHi-middleLo < finalHi-finalLo) {
		t.Fatalf("ring did not move and resize between unequal list cards: %d..%d -> %d..%d -> %d..%d; cards %+v %+v",
			firstLo, firstHi, middleLo, middleHi, finalLo, finalHi, a, b)
	}
	if radioScheduled(h) {
		t.Fatal("list motion never settled")
	}
}

func TestRadioCardsSettledSelectionRingMatchesCardRadius(t *testing.T) {
	selected := ui.NewSignal("a")
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
			radiocard.RadioCards(selected, []radiocard.Option{
				{ID: "a", Label: "Alpha", Description: "First"},
				{ID: "b", Label: "Beta", Description: "Second"},
			}, radiocard.Options{Label: prop.Str("Radius check")})
		})
	}, testkit.WithSize(480, 200))

	h.MustClick("Beta")
	h.Advance(2 * time.Second)
	if radioScheduled(h) {
		t.Fatal("selection ring failed to settle")
	}
	card := radioMotionBounds(t, h, "Beta")
	img := h.Image()
	isRing := func(x, y int) bool {
		p := img.RGBAAt(x, y)
		return int(p.B) > int(p.R)+40 && int(p.B) > int(p.G)+25
	}
	midX, midY := int(card.X+card.W/2), int(card.Y+card.H/2)
	for _, pt := range [][2]int{
		{midX, int(card.Y)},
		{midX, int(card.Y+card.H) - 1},
		{int(card.X), midY},
		{int(card.X+card.W) - 1, midY},
	} {
		if !isRing(pt[0], pt[1]) {
			t.Fatalf("missing settled ring on card perimeter at (%d,%d): %v (card=%+v)", pt[0], pt[1], img.RGBAAt(pt[0], pt[1]), card)
		}
	}
	x0, y0 := int(card.X), int(card.Y)
	x1, y1 := int(card.X+card.W)-1, int(card.Y+card.H)-1
	for _, pt := range [][2]int{
		{x0 + 4, y0},
		{x1 - 4, y0},
		{x0 + 4, y1},
		{x1 - 4, y1},
	} {
		if !isRing(pt[0], pt[1]) {
			t.Errorf("corner (%d,%d) misses RadiusCard ring alignment: got %v (card=%+v)", pt[0], pt[1], img.RGBAAt(pt[0], pt[1]), card)
		}
	}
}

func TestRadioCardsProgrammaticSelectionWhileDisabledSnapsWithoutMotion(t *testing.T) {
	for _, ancestor := range []bool{false, true} {
		t.Run(fmt.Sprintf("ancestor=%t", ancestor), func(t *testing.T) {
			selected := ui.NewSignal("a")
			disabled := ui.NewSignal(false)
			h := testkit.New(t, func() {
				col := ui.Column().Style(s.Width(s.Fill), s.Padding(16)).Children(func() {
					el := radiocard.RadioCards(selected, []radiocard.Option{
						{ID: "a", Label: "Alpha"},
						{ID: "b", Label: "Beta"},
					}, radiocard.Options{Label: prop.Str("Plan")})
					if !ancestor {
						el.Disabled(disabled)
					}
				})
				if ancestor {
					col.Disabled(disabled)
				}
			}, testkit.WithSize(460, 160))

			disabled.Set(true)
			h.Frame()
			h.Frame()

			// Programmatic host selection change inside a disabled group/ancestor
			// must snap immediately with zero Match ring or dot spring motion.
			selected.Set("b")
			h.Frame()
			if radioScheduled(h) {
				t.Fatalf("ancestor=%t: programmatic selection while disabled started motion", ancestor)
			}
			info := h.MustAccessByRole(ui.RoleRadio, "Beta")
			if !info.Checked || !info.Disabled {
				t.Fatalf("ancestor=%t: expected Beta checked & disabled, got %+v", ancestor, info)
			}
		})
	}
}

func TestDisableAndSelectInOneFrame(t *testing.T) {
	for _, ancestor := range []bool{true, false} {
		selected := ui.NewSignal("a")
		disabled := ui.NewSignal(false)
		h := testkit.New(t, func() {
			parent := ui.Column().Style(s.Width(s.Fill)).Children(func() {
				group := radiocard.RadioCards(selected, []radiocard.Option{{ID: "a", Label: "A"}, {ID: "b", Label: "B"}}, radiocard.Options{})
				if !ancestor {
					group.Disabled(disabled)
				}
			})
			if ancestor {
				parent.Disabled(disabled)
			}
		}, testkit.WithSize(460, 160))
		disabled.Set(true)
		selected.Set("b")
		h.Frame()
		moving := h.Animating()
		first := bytes.Clone(h.Image().Pix)
		h.Frame()
		if moving || !bytes.Equal(first, h.Image().Pix) {
			t.Errorf("ancestor=%t: selection did not settle in first frame, animating=%t", ancestor, moving)
		}
	}
}
