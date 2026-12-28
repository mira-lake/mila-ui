package toolbarcore

import (
	"math"
	"strconv"
	"strings"
	"testing"

	"github.com/mira-lake/mila-ui/internal/uikernel/colorcore"
)

func TestEncodeScopedKeyDisjointFromElementKeys(t *testing.T) {
	for _, id := range []string{"item:x", "itemg:1:x", "items:0:1:1:x:X"} {
		groupKey := EncodeScopedKey("ovf-grp", IdentityKey{ID: id, Occurrence: 1})
		if groupKey == id {
			t.Fatalf("EncodeScopedKey(%q) collided with element key %q", id, groupKey)
		}
		if escaped := EncodeScopedKey("ovf-grp", IdentityKey{ID: groupKey, Occurrence: 1}); escaped == groupKey {
			t.Fatalf("EncodeScopedKey(%q) collided with escaped form %q", groupKey, escaped)
		}
	}
	if got := EncodeScopedKey("ovf-grp", IdentityKey{ID: "edit", Occurrence: 1}); got != "edit" {
		t.Fatalf("ordinary group ID = %q, want edit", got)
	}
}

func TestBadgeCountBoundariesNonASCII(t *testing.T) {
	for _, tc := range [][3]string{
		{"队列１２", "２", "队列１２: ２"},
		{"队列２项", "２", "队列２项"},
		{"صف ١٢", "٢", "صف ١٢: ٢"},
		{"صف ٢ بند", "٢", "صف ٢ بند"},
		{"Queue 122", "2", "Queue 122: 2"},
	} {
		if got := FormatBadgeSummary(tc[0], tc[1], tc[0]); got != tc[2] {
			t.Errorf("FormatBadgeSummary(%q, %q) = %q, want %q", tc[0], tc[1], got, tc[2])
		}
	}
}

func TestSubmenuProjectionEvictsReplacedBranchBindings(t *testing.T) {
	var proj SubmenuActionProjection
	root := []testMenuGroup{{
		id: "root",
		items: []testMenuEntry{{
			id: "branch",
			children: []testMenuGroup{{
				id:    "sub",
				items: []testMenuEntry{{id: "leaf"}},
			}},
		}},
	}}
	rootLvl := &testMenuLevel{groups: root}
	_, branches, _ := ProjectSubmenuLevel(&proj, 0, rootLvl, rootLvl, MenuPath{}, false, true, nil)
	step, ok := branches.Lookup(0, 0)
	if !ok {
		t.Fatal("missing branch step")
	}
	prefix := AppendMenuPath(MenuPath{}, step)
	childLevelID := proj.ChildLevel(0, step)

	var firstKey string
	var lastFlag *bool
	var lastKey string
	for i := range 32 {
		flag := new(bool)
		child := []testMenuGroup{{
			id:    "sub",
			items: []testMenuEntry{{id: "leaf", checked: flag}},
		}}
		root[0].items[0].children = child
		projectedLvl, _, _ := ProjectSubmenuLevel(&proj, childLevelID, rootLvl, &testMenuLevel{groups: child}, prefix, true, true, nil)
		key := projectedLvl.EntryID(0, 0)
		if i == 0 {
			firstKey = key
		}
		lastFlag = flag
		lastKey = key
	}
	if len(proj.bindings) != 1 {
		t.Fatalf("retained %d bindings across branch replacements, want 1", len(proj.bindings))
	}
	if _, tog, _, inv := ResolveProjectedAction(&proj, rootLvl, firstKey, true); tog || inv {
		t.Fatalf("evicted binding key %q still resolved", firstKey)
	}
	if id, tog, ptr, inv := ResolveProjectedAction(&proj, rootLvl, lastKey, true); id != "leaf" || !tog || ptr != lastFlag || !inv {
		t.Fatalf("active binding resolution failed: id=%q tog=%v ptr=%v inv=%v", id, tog, ptr == lastFlag, inv)
	}
}

func TestAncestorChainDeepAndForked(t *testing.T) {
	const depth = 64
	keys := make([]*int, depth)
	chain := (*AncestorChain)(nil)
	for i := range depth {
		keys[i] = new(int)
		if HasAncestor(chain, keys[i]) {
			t.Fatalf("depth %d: fresh key reported as ancestor", i)
		}
		chain = PushAncestor(chain, keys[i])
		if !HasAncestor(chain, keys[i]) || !HasAncestor(chain, keys[0]) {
			t.Fatalf("depth %d: active ancestor missing", i)
		}
	}
	// Fork from an intermediate ancestor after the main chain extended deeper.
	mid := chain
	for range 20 {
		mid = mid.prev
	}
	forkKey := new(int)
	fork := PushAncestor(mid, forkKey)
	if HasAncestor(fork, keys[depth-1]) {
		t.Fatal("fork inherited deeper sibling ancestor")
	}
	if !HasAncestor(fork, forkKey) || !HasAncestor(fork, keys[0]) {
		t.Fatal("fork lost own or shared ancestor")
	}
	if HasAncestor(chain, forkKey) {
		t.Fatal("main chain inherited forked sibling ancestor")
	}
}

func BenchmarkAncestorChainDeep(b *testing.B) {
	const depth = 1000
	keys := make([]*int, depth)
	for i := range depth {
		keys[i] = new(int)
	}
	b.ReportAllocs()
	for b.Loop() {
		var chain *AncestorChain
		for i := range depth {
			if HasAncestor(chain, keys[i]) {
				b.Fatal("unexpected cycle")
			}
			chain = PushAncestor(chain, keys[i])
		}
	}
}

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

func TestIconOnlyBadgeClassification(t *testing.T) {
	pureIcon := ItemMeta{HasIcon: true, HasBadge: true, BadgeVisible: true, BadgeHasIcon: true}
	slots := pureIcon.ClassifyBadges()
	if slots.Corner != BadgeNone || slots.Trailing != BadgeFromTrailing || pureIcon.IsInlineIconOnly() {
		t.Fatalf("pure-icon badge promoted to corner: %+v", slots)
	}
	dotOverIcon := ItemMeta{HasIcon: true, HasBadge: true, BadgeVisible: true, BadgeHasIcon: true, BadgeDot: true}
	slots = dotOverIcon.ClassifyBadges()
	if slots.Corner != BadgeFromTrailing || slots.Trailing != BadgeNone || !dotOverIcon.IsInlineIconOnly() {
		t.Fatalf("dot-over-icon badge lost corner promotion: %+v", slots)
	}
	presenceOnly := ItemMeta{HasIcon: true, HasBadge: true, BadgeVisible: true}
	slots = presenceOnly.ClassifyBadges()
	if slots.Corner != BadgeFromTrailing || slots.Trailing != BadgeNone || !presenceOnly.IsInlineIconOnly() {
		t.Fatalf("presence-only badge lost corner promotion: %+v", slots)
	}
}

func TestProjectedActionAfterReset(t *testing.T) {
	var p SubmenuActionProjection
	lvl := p.ensureLevel(0)
	key := p.encodeLeaf(lvl, leafSlotKey{entry: IdentityKey{ID: "run", Occurrence: 1}}, "run", projectedAction{}, 1)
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
		lvl := p.ensureLevel(0)
		for i := range n {
			id := strconv.Itoa(i)
			s.set(id, i+1)
			p.encodeLeaf(lvl, leafSlotKey{entry: IdentityKey{ID: id, Occurrence: 1}}, id, projectedAction{}, 1)
		}
		s.Reset()
		p.Reset()
		if (s.overflow == nil) != (n > 256) || (p.bindings == nil) != (n > 256) || (p.byLeaf == nil) != (n > 256) {
			t.Errorf("retention boundary %d", n)
		}
	}
}
