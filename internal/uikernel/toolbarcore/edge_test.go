package toolbarcore

import (
	"math"
	"strconv"
	"strings"
	"testing"

	"github.com/mira-lake/mila-ui/internal/uikernel/colorcore"
)

func TestBadgeCountBoundaries(t *testing.T) {
	for _, tc := range [][3]string{{"Queue 12", "2", "Queue 12: 2"}, {"队列2项", "2", "队列2项"}, {"12 and 2", "2", "12 and 2"}, {"199+", "99+", "199+: 99+"}, {"20", "2", "20: 2"}} {
		if got := FormatBadgeSummary(tc[0], tc[1], tc[0]); got != tc[2] {
			t.Errorf("got %q want %q", got, tc[2])
		}
	}
}

func TestToolbarLayoutSpans(t *testing.T) {
	var l Layout
	l.Begin(2, 2)
	for range 2 {
		l.BeginGroup()
		l.AddItem(ItemFitInput{Width: 32})
	}
	for i := range 2 {
		if g := l.Group(i); g.Start != i || g.Count != 1 {
			t.Fatalf("bad span %+v", g)
		}
	}
	l.Partition(80, 32, nil)
	if l.HasOverflow() {
		t.Error("overlapping spans")
	}
}

func TestOverflowLeadingSlots(t *testing.T) {
	if (ItemMeta{HasChildren: true, HasChecked: true}).UsesLeadingSlot() {
		t.Error("submenu claimed check column")
	}
	r := ClassifyOverflowRow(OverflowRowInput{HasAvatar: true, HasIconBadge: true, IconBadgeVisible: true, IsSwitch: true, HasChecked: true, LeadSlot: true})
	if !r.ShowLeading || !r.OverlayLeadingIconBadge {
		t.Error("avatar switch lost badge")
	}
}

func TestOverflowCutoutOverCanvas(t *testing.T) {
	p := OverflowFacePalette{SurfaceOverlay: colorcore.RGBA8{R: 255, A: 128}, SurfaceCanvas: colorcore.RGBA8{A: 255}, SurfaceHover: colorcore.RGBA8{A: 128}}
	got := ResolveOverflowFace(p, OverflowFaceInput{Highlighted: true}).Cutout
	if want := rgbaComposite(p.SurfaceHover, rgbaComposite(p.SurfaceOverlay, p.SurfaceCanvas)); got != want {
		t.Errorf("cutout=%v want %v", got, want)
	}
}

func TestFilterShortBounds(t *testing.T) {
	for _, h := range []float32{-1, 0, 3, 4} {
		_, _, _, _, _, ok := FilterUnderlineGeometry(0, 20, 40, h)
		if ok != (h >= 4) {
			t.Errorf("height %g ok=%v", h, ok)
		}
	}
}

func TestProjectedActionAfterReset(t *testing.T) {
	var p SubmenuActionProjection
	key := p.encode("run", projectedAction{})
	p.Reset()
	if _, _, _, invoke := ResolveProjectedAction(&p, nil, key, true); invoke {
		t.Fatal("retired private key escaped to host")
	}
}

func BenchmarkToolbarLongBadge(b *testing.B) {
	m := SmallBadgeMetrics{Visible: true, Text: strings.Repeat("A", 65536)}
	for b.Loop() {
		SmallBadgeWidth(m)
	}
}

func BenchmarkToolbarIndexReset(b *testing.B) {
	ids := make([]string, 1000)
	for i := range ids {
		ids[i] = strconv.Itoa(i)
	}
	var s SlotIndex
	for b.Loop() {
		for i, id := range ids {
			s.set(id, i+1)
		}
		s.Reset()
	}
}

func TestWideRowsRetainSmallGaps(t *testing.T) {
	var l Layout
	l.Begin(1, 129)
	l.BeginGroup()
	l.AddItem(ItemFitInput{Width: math.Nextafter32(32, 33), Pinned: true})
	for range 128 {
		l.AddItem(ItemFitInput{Width: 1 << 29})
	}
	l.Partition(68, 32, nil)
	if l.Item(0).Kept {
		t.Error("accumulating wide items lost the fractional width")
	}
	l.Begin(1, 2)
	l.BeginGroup()
	l.AddItem(ItemFitInput{Width: math.MaxFloat32})
	l.AddItem(ItemFitInput{Width: 32})
	l.Partition(math.MaxFloat32, 32, nil)
	if !l.HasOverflow() {
		t.Error("gap disappeared next to maximum width")
	}
}

func TestFocusMovesToMore(t *testing.T) {
	st := State{FocusKey: ItemKey{Slot: 1, Label: "Removed"}}
	pass := st.BeginFocusPass(ItemKey{})
	pass.ObserveMore(true, &st)
	if st.FocusKey != (ItemKey{}) {
		t.Error("retained previous focus after More took focus")
	}
}

func TestToolbarIndexRetention(t *testing.T) {
	var s SlotIndex
	var p SubmenuActionProjection
	for _, n := range []int{256, 257, 256} {
		for i := range n {
			id := strconv.Itoa(i)
			s.set(id, i+1)
			p.encode(id, projectedAction{})
		}
		s.Reset()
		p.Reset()
		if (s.overflow == nil) != (n > 256) || (p.bindings == nil) != (n > 256) || (p.plainOcc == nil) != (n > 256) {
			t.Errorf("retention boundary %d", n)
		}
	}
}
