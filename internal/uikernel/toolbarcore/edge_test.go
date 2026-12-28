package toolbarcore

import (
	"math"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"weak"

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
	step, _, ok := branches.Lookup(0, 0)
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

func TestSubmenuProjectionShrinkClearsTailAndDropsOversizedMaps(t *testing.T) {
	for _, tc := range []struct {
		name     string
		peak     int
		wantDrop bool
	}{
		{"in-place-8-to-1", 8, false},
		{"at-limit-256", 256, false},
		{"over-limit-257", 257, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var proj SubmenuActionProjection
			peakItems := make([]testMenuEntry, tc.peak)
			for i := range tc.peak {
				peakItems[i] = testMenuEntry{id: "leaf-" + strconv.Itoa(i), checked: new(bool)}
			}
			peakRoot := []testMenuGroup{{id: "g", items: peakItems}}
			peakLvl := &testMenuLevel{groups: peakRoot}
			ProjectSubmenuLevel(&proj, 0, peakLvl, peakLvl, MenuPath{}, true, true, nil)

			// The last slot must move to the front without changing identity.
			last := proj.levelAt(0).slots[tc.peak-1]
			shrunkRoot := []testMenuGroup{{id: "g", items: peakItems[tc.peak-1:]}}
			shrunkLvl := &testMenuLevel{groups: shrunkRoot}
			ProjectSubmenuLevel(&proj, 0, shrunkLvl, shrunkLvl, MenuPath{}, true, true, nil)
			if len(proj.bindings) != 1 {
				t.Fatalf("after shrink len(bindings) = %d, want 1", len(proj.bindings))
			}

			// Verify cleared tail slots do not retain removed host IDs in backing array,
			// small post-shrink levels release their map index, and oversized slices drop cap.
			lvl := proj.levelAt(0)
			if lvl == nil {
				t.Fatal("missing projected root level")
			}
			if len(lvl.slots) != 1 || lvl.slots[0].key != last.key || lvl.slots[0].encoded != last.encoded || proj.bindings[last.encoded].binding != peakItems[tc.peak-1].checked {
				t.Fatal("lost surviving projection during compaction")
			}
			if cap(lvl.slots) > maxRetainedTrackEntries {
				t.Fatalf("shrunk slot slice retained oversized cap %d", cap(lvl.slots))
			}
			if lvl.index != nil {
				t.Fatal("shrunk small level retained hash index")
			}
			if tc.peak == 8 && cap(lvl.slots) <= len(lvl.slots) {
				t.Fatalf("expected retained backing array with tail for peak=%d (len=%d cap=%d)", tc.peak, len(lvl.slots), cap(lvl.slots))
			}
			if cap(lvl.slots) > len(lvl.slots) {
				tail := lvl.slots[len(lvl.slots):cap(lvl.slots)]
				for i, stale := range tail {
					if stale != (levelSlot{}) {
						t.Fatalf("shrunk slot slice tail[%d] retained %+v", i, stale)
					}
				}
			}

			proj.Reset()
			if (proj.bindings == nil) != tc.wantDrop {
				t.Fatalf("peak=%d after shrink+Reset: bindings==nil is %v, want %v", tc.peak, proj.bindings == nil, tc.wantDrop)
			}
		})
	}
}

func TestSubmenuProjectionPruneLevelAndReuse(t *testing.T) {
	var proj SubmenuActionProjection
	flag := new(bool)
	leaf := []testMenuGroup{{id: "sub", items: []testMenuEntry{{id: "child-leaf", checked: flag}}}}
	root := []testMenuGroup{{
		id: "root",
		items: []testMenuEntry{
			{id: "leaf", checked: new(bool)},
			{id: "branch", children: leaf},
		},
	}}
	rootLvl := &testMenuLevel{groups: root}
	_, branches, _ := ProjectSubmenuLevel(&proj, 0, rootLvl, rootLvl, MenuPath{}, false, true, nil)
	step, _, ok := branches.Lookup(0, 1)
	if !ok {
		t.Fatal("missing branch step")
	}
	childID := proj.ChildLevel(0, step)
	childProj, _, _ := ProjectSubmenuLevel(&proj, childID, rootLvl, &testMenuLevel{groups: leaf}, AppendMenuPath(MenuPath{}, step), true, true, nil)
	childKey := childProj.EntryID(0, 0)
	if len(proj.bindings) != 2 {
		t.Fatalf("len(bindings) = %d, want 2", len(proj.bindings))
	}

	// Switch root to plain unprojected leaves so root prunes all leaves and nested child levels.
	plain := []testMenuGroup{{id: "root", items: []testMenuEntry{{id: "plain"}}}}
	plainLvl := &testMenuLevel{groups: plain}
	ProjectSubmenuLevel(&proj, 0, plainLvl, plainLvl, MenuPath{}, false, true, nil)
	if len(proj.bindings) != 0 {
		t.Fatalf("after full prune len(bindings) = %d, want 0", len(proj.bindings))
	}
	if _, tog, _, inv := ResolveProjectedAction(&proj, rootLvl, childKey, true); tog || inv {
		t.Fatalf("pruned child key %q still resolved", childKey)
	}
	if len(proj.freeLevels) == 0 {
		t.Fatal("pruned child level ID was not returned to freeLevels")
	}

	// Re-project root with a branch and verify the freed child level ID is cleanly reused.
	_, branches2, _ := ProjectSubmenuLevel(&proj, 0, rootLvl, rootLvl, MenuPath{}, false, true, nil)
	step2, _, ok := branches2.Lookup(0, 1)
	if !ok {
		t.Fatal("missing branch step on reuse")
	}
	reusedID := proj.ChildLevel(0, step2)
	if reusedID != childID {
		t.Fatalf("reused child level ID = %d, want %d", reusedID, childID)
	}
	childProj2, _, _ := ProjectSubmenuLevel(&proj, reusedID, rootLvl, &testMenuLevel{groups: leaf}, AppendMenuPath(MenuPath{}, step2), true, true, nil)
	if childProj2.EntryID(0, 0) == childKey {
		t.Fatalf("reused level repeated retired dispatch key %q", childKey)
	}
}

func TestAncestorChainDoesNotPinReplacedDescendants(t *testing.T) {
	type gcKey struct {
		id  int
		buf [4096]byte
	}
	// Build a chain past smallTrackLimit, hold a mid-chain prefix, extend deeper,
	// then drop the deeper chain and verify the descendant key can be collected.
	var prefix *AncestorChain
	for i := range 20 {
		prefix = PushAncestor(prefix, &gcKey{id: i})
	}
	var weakDesc weak.Pointer[gcKey]
	func() {
		deep := prefix
		for i := range 44 {
			k := &gcKey{id: 100 + i}
			weakDesc = weak.Make(k)
			deep = PushAncestor(deep, k)
		}
		if !HasAncestor(deep, weakDesc.Value()) {
			t.Fatal("deepest ancestor missing")
		}
	}()
	for range 8 {
		runtime.GC()
		if weakDesc.Value() == nil {
			break
		}
	}
	leaked := weakDesc.Value() != nil
	runtime.KeepAlive(prefix)
	if leaked {
		t.Fatal("retained prefix AncestorChain still pins replaced descendant key")
	}
}

func BenchmarkSubmenuProjectionWideLevel(b *testing.B) {
	const width = 256
	leafChild := []testMenuGroup{{id: "c", items: []testMenuEntry{{id: "l"}}}}
	items := make([]testMenuEntry, width)
	for i := range width {
		if i%2 == 0 {
			items[i] = testMenuEntry{id: "cmd-" + strconv.Itoa(i), checked: new(bool)}
		} else {
			items[i] = testMenuEntry{id: "sub-" + strconv.Itoa(i), children: leafChild}
		}
	}
	root := []testMenuGroup{{id: "wide", items: items}}
	rootLvl := &testMenuLevel{groups: root}
	var proj SubmenuActionProjection
	b.ReportAllocs()
	for b.Loop() {
		ProjectSubmenuLevel(&proj, 0, rootLvl, rootLvl, MenuPath{}, false, true, nil)
	}
}

func BenchmarkSubmenuProjectionReorderDupDAG(b *testing.B) {
	b.Run("ReorderDupIDs64", func(b *testing.B) {
		items := make([]testMenuEntry, 64)
		for i := range items {
			items[i] = testMenuEntry{id: "dup-" + strconv.Itoa(i%8), checked: new(bool)}
		}
		root := []testMenuGroup{{id: "g", items: items}}
		rootLvl := &testMenuLevel{groups: root}
		var proj SubmenuActionProjection
		b.ReportAllocs()
		for b.Loop() {
			items[0], items[len(items)-1] = items[len(items)-1], items[0]
			ProjectSubmenuLevel(&proj, 0, rootLvl, rootLvl, MenuPath{}, false, true, nil)
		}
	})
	b.Run("SharedDAG64", func(b *testing.B) {
		sharedLeaf := []testMenuGroup{{id: "shared", items: []testMenuEntry{{id: "leaf", checked: new(bool)}}}}
		items := make([]testMenuEntry, 64)
		for i := range items {
			items[i] = testMenuEntry{id: "br-" + strconv.Itoa(i), children: sharedLeaf}
		}
		root := []testMenuGroup{{id: "dag", items: items}}
		rootLvl := &testMenuLevel{groups: root}
		var proj SubmenuActionProjection
		b.ReportAllocs()
		for b.Loop() {
			_, branches, _ := ProjectSubmenuLevel(&proj, 0, rootLvl, rootLvl, MenuPath{}, false, true, nil)
			anc := PushAncestor(nil, testGroupKey(root))
			for i := range items {
				step, _, ok := branches.Lookup(0, i)
				if !ok || HasAncestor(anc, testGroupKey(sharedLeaf)) {
					b.Fatal("unexpected lookup or cycle failure")
				}
				cid := proj.ChildLevel(0, step)
				ProjectSubmenuLevel(&proj, cid, rootLvl, &testMenuLevel{groups: sharedLeaf}, AppendMenuPath(MenuPath{}, step), true, true, nil)
			}
		}
	})
}

func BenchmarkSubmenuProjectionDropFirst(b *testing.B) {
	const width = 256
	all := make([]testMenuEntry, 2*width)
	for i := range width {
		all[i] = testMenuEntry{id: "cmd-" + strconv.Itoa(i), checked: new(bool)}
	}
	copy(all[width:], all[:width])
	start := 0
	fullLvl := &testMenuLevel{groups: []testMenuGroup{{id: "wide", items: all[:width]}}}
	tailLvl := &testMenuLevel{groups: []testMenuGroup{{id: "wide", items: all[1:width]}}}
	var proj SubmenuActionProjection
	ProjectSubmenuLevel(&proj, 0, fullLvl, fullLvl, MenuPath{}, true, true, nil)
	b.ReportAllocs()
	for b.Loop() {
		if proj.levelAt(0).slots[0].key.entry.ID != fullLvl.groups[0].items[0].id {
			b.Fatal("dropping a non-leading slot")
		}
		// Reinsert the removed key at the physical tail.
		tailLvl.groups[0].items = all[start+1 : start+width]
		start = (start + 1) % width
		fullLvl.groups[0].items = all[start : start+width]
		ProjectSubmenuLevel(&proj, 0, tailLvl, tailLvl, MenuPath{}, true, true, nil)
		ProjectSubmenuLevel(&proj, 0, fullLvl, fullLvl, MenuPath{}, true, true, nil)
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
	key := p.encodeLeaf(lvl, levelSlotKey{entry: IdentityKey{ID: "run", Occurrence: 1}}, "run", projectedAction{}, 1)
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
			p.encodeLeaf(lvl, levelSlotKey{entry: IdentityKey{ID: id, Occurrence: 1}}, id, projectedAction{}, 1)
		}
		s.Reset()
		p.Reset()
		if (s.overflow == nil) != (n > 256) || (p.bindings == nil) != (n > 256) || len(p.levels) != 0 {
			t.Errorf("retention boundary %d", n)
		}
	}
}
