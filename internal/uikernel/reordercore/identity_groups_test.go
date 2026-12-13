package reordercore_test

import (
	"fmt"
	"math"
	"slices"
	"testing"

	"github.com/mira-lake/mila-ui/internal/uikernel/reordercore"
)

type testItems []reordercore.ItemMeta

func (s testItems) Len() int                            { return len(s) }
func (s testItems) ItemMeta(i int) reordercore.ItemMeta { return s[i] }

type testGroup struct {
	ID             string
	Title          string
	Items          []reordercore.ItemMeta
	RejectIncoming bool
	Collapsed      bool
}

type testGroups []testGroup

func (g testGroups) GroupCount() int { return len(g) }

func (g testGroups) GroupMeta(gi int) reordercore.GroupMeta {
	x := g[gi]
	return reordercore.GroupMeta{
		ID:             x.ID,
		Title:          x.Title,
		ItemCount:      len(x.Items),
		RejectIncoming: x.RejectIncoming,
		Collapsed:      x.Collapsed,
	}
}

func (g testGroups) GroupItemMeta(gi, ii int) reordercore.ItemMeta {
	return g[gi].Items[ii]
}

func applyTestGroupMove(groups []testGroup, plan reordercore.GroupMovePlan) []testGroup {
	out := slices.Clone(groups)
	for i := range out {
		out[i].Items = slices.Clone(out[i].Items)
	}
	it := out[plan.FromGroupIdx].Items[plan.FromIdx]
	out[plan.FromGroupIdx].Items = slices.Delete(out[plan.FromGroupIdx].Items, plan.FromIdx, plan.FromIdx+1)
	out[plan.ToGroupIdx].Items = slices.Insert(out[plan.ToGroupIdx].Items, plan.ToIdx, it)
	return out
}

func TestModelMetricsFormattingAndNarrowHysteresis(t *testing.T) {
	if pad, gap := reordercore.SurfaceMetrics(reordercore.SurfaceCards); pad != reordercore.TrayPad || gap != reordercore.RowGap {
		t.Fatalf("SurfaceCards metrics = (%v, %v)", pad, gap)
	}
	for _, s := range []reordercore.SurfaceKind{reordercore.SurfaceInset, reordercore.SurfaceFlush} {
		if pad, gap := reordercore.SurfaceMetrics(s); pad != 0 || gap != 0 {
			t.Fatalf("flat surface %v metrics = (%v, %v)", s, pad, gap)
		}
	}

	if h := reordercore.FallbackRowHeight(false, false); h != reordercore.RowMinHeight {
		t.Fatalf("default fallback height = %v", h)
	}
	if h := reordercore.FallbackRowHeight(true, false); h != reordercore.CompactRowMinHeight {
		t.Fatalf("compact fallback height = %v", h)
	}
	if h := reordercore.FallbackRowHeight(true, true); h != reordercore.GroupHeaderMinHeight {
		t.Fatalf("header fallback height = %v", h)
	}

	if mh, gs := reordercore.RowSizing(false, false); mh != reordercore.RowMinHeight || gs != reordercore.GripSize {
		t.Fatalf("default sizing = (%v, %v)", mh, gs)
	}
	if mh, gs := reordercore.RowSizing(false, true); mh != reordercore.RowMinHeight || gs != reordercore.NarrowGripSize {
		t.Fatalf("narrow sizing = (%v, %v)", mh, gs)
	}
	if mh, gs := reordercore.RowSizing(true, true); mh != reordercore.CompactRowMinHeight || gs != reordercore.CompactGripSize {
		t.Fatalf("compact sizing = (%v, %v)", mh, gs)
	}

	if got := reordercore.FormatOrdinal(-3); got != "01" {
		t.Fatalf("FormatOrdinal(-3) = %q", got)
	}
	if got := reordercore.FormatOrdinal(7); got != "07" {
		t.Fatalf("FormatOrdinal(7) = %q", got)
	}
	if got := reordercore.FormatOrdinal(99); got != "99" {
		t.Fatalf("FormatOrdinal(99) = %q", got)
	}
	if got := reordercore.FormatOrdinal(125); got != "125" {
		t.Fatalf("FormatOrdinal(125) = %q", got)
	}

	if got := reordercore.SanitizeRowKey("plain-id"); got != "plain-id" {
		t.Fatalf("SanitizeRowKey plain = %q", got)
	}
	if got := reordercore.SanitizeRowKey("a%b\x00c"); got != "a%25b%00c" {
		t.Fatalf("SanitizeRowKey special = %q", got)
	}

	// ClampVelocity edge cases.
	nan := float32(math.NaN())
	posInf := float32(math.Inf(1))
	negInf := float32(math.Inf(-1))
	if got := reordercore.ClampVelocity(nan, 1800); got != 0 {
		t.Fatalf("ClampVelocity(NaN) = %v", got)
	}
	if got := reordercore.ClampVelocity(100, nan); got != 0 {
		t.Fatalf("ClampVelocity(NaN max) = %v", got)
	}
	if got := reordercore.ClampVelocity(100, 0); got != 0 {
		t.Fatalf("ClampVelocity(0 max) = %v", got)
	}
	if got := reordercore.ClampVelocity(posInf, 1800); got != 1800 {
		t.Fatalf("ClampVelocity(+Inf) = %v", got)
	}
	if got := reordercore.ClampVelocity(negInf, 1800); got != -1800 {
		t.Fatalf("ClampVelocity(-Inf) = %v", got)
	}
	if got := reordercore.ClampVelocity(250, 1800); got != 250 {
		t.Fatalf("ClampVelocity(250) = %v", got)
	}

	if !reordercore.FinitePositive(1) || reordercore.FinitePositive(0) || reordercore.FinitePositive(-1) ||
		reordercore.FinitePositive(nan) || reordercore.FinitePositive(posInf) {
		t.Fatal("FinitePositive classification failed")
	}

	// NarrowLayout hysteresis.
	var nl *reordercore.NarrowLayout
	if narrow, req := nl.Update(300, 400); narrow || req {
		t.Fatalf("nil NarrowLayout.Update = (%v, %v)", narrow, req)
	}
	var layout reordercore.NarrowLayout
	narrow, req := layout.Update(0, 420)
	if !narrow || !req {
		t.Fatalf("unmeasured narrow fallback = (%v, %v), want (true, true)", narrow, req)
	}
	narrow, req = layout.Update(0, 420)
	if !narrow || req {
		t.Fatalf("second unmeasured frame should not re-request layout: (%v, %v)", narrow, req)
	}
	// Stay narrow inside the hysteresis band [440, 468].
	narrow, req = layout.Update(450, 800)
	if !narrow || req {
		t.Fatalf("inside hysteresis band = (%v, %v), want (true, false)", narrow, req)
	}
	narrow, req = layout.Update(470, 800)
	if narrow || req {
		t.Fatalf("above exit width = (%v, %v), want (false, false)", narrow, req)
	}
	// Stay wide inside the hysteresis band until dropping below 440.
	narrow, _ = layout.Update(445, 800)
	if narrow {
		t.Fatal("entered narrow prematurely at 445")
	}
	narrow, _ = layout.Update(430, 800)
	if !narrow {
		t.Fatal("failed to enter narrow below 440")
	}
	// Non-finite layout width falls back safely without flipping.
	narrow, _ = layout.Update(nan, nan)
	if !narrow {
		t.Fatal("non-finite width unexpectedly flipped narrow state")
	}
}

func TestMoveSliceAndIdentitySync(t *testing.T) {
	orig := []string{"a", "b", "c", "d"}
	if got := reordercore.MoveSlice(orig, 0, 2); !slices.Equal(got, []string{"b", "c", "a", "d"}) {
		t.Fatalf("MoveSlice forward = %v", got)
	}
	if got := reordercore.MoveSlice(orig, 3, 1); !slices.Equal(got, []string{"a", "d", "b", "c"}) {
		t.Fatalf("MoveSlice backward = %v", got)
	}
	for _, tc := range [][2]int{{1, 1}, {-1, 2}, {0, 4}, {4, 0}} {
		if got := reordercore.MoveSlice(orig, tc[0], tc[1]); !slices.Equal(got, orig) {
			t.Fatalf("MoveSlice(%v) = %v, want %v", tc, got, orig)
		}
	}
	if !slices.Equal(orig, []string{"a", "b", "c", "d"}) {
		t.Fatal("MoveSlice mutated input")
	}

	var nilID *reordercore.IdentityState
	if reordercore.SyncItems(nilID, testItems(nil), nil) {
		t.Fatal("nil IdentityState returned valid")
	}
	nilID.ClearIdleGeometry()
	nilID.RecordIdleOrder(reordercore.Rect{W: 100, H: 100}, 0, nil)

	var id reordercore.IdentityState
	pruneCalls := 0
	items := testItems{{ID: "a"}, {ID: "b"}, {ID: "c"}}
	if !reordercore.SyncItems(&id, items, func(present map[string]struct{}, valid bool) {
		pruneCalls++
		if !valid || len(present) != 3 {
			t.Fatalf("unexpected prune callback: valid=%v len=%d", valid, len(present))
		}
	}) {
		t.Fatal("valid unique IDs failed SyncItems")
	}
	// Identical IDs skip resync and prune callback.
	if !reordercore.SyncItems(&id, items, func(map[string]struct{}, bool) { pruneCalls++ }) || pruneCalls != 1 {
		t.Fatalf("unchanged IDs should not trigger prune: calls=%d", pruneCalls)
	}

	// Empty and duplicate IDs mark IDsValid=false.
	if reordercore.SyncItems(&id, testItems{{ID: "a"}, {ID: ""}}, func(_ map[string]struct{}, valid bool) {
		if valid {
			t.Fatal("empty ID reported valid")
		}
	}) {
		t.Fatal("empty ID passed SyncItems")
	}
	if reordercore.SyncItems(&id, testItems{{ID: "a"}, {ID: "a"}}, nil) {
		t.Fatal("duplicate ID passed SyncItems")
	}

	// Restore valid items and test RecordIdleOrder guards.
	if !reordercore.SyncItems(&id, items, nil) {
		t.Fatal("restored items should be valid")
	}
	id.RecordIdleOrder(reordercore.Rect{W: 0, H: 100}, 3, func(int) reordercore.Rect { return reordercore.Rect{W: 100, H: 40} })
	if id.LastIDs != nil {
		t.Fatal("zero list width recorded idle order")
	}
	id.RecordIdleOrder(reordercore.Rect{W: 100, H: 100}, 3, func(i int) reordercore.Rect {
		if i == 2 {
			return reordercore.Rect{W: 100, H: 0}
		}
		return reordercore.Rect{W: 100, H: 40}
	})
	if id.LastIDs != nil {
		t.Fatal("zero row height recorded idle order")
	}
	id.RecordIdleOrder(reordercore.Rect{W: 100, H: 100}, 3, func(int) reordercore.Rect { return reordercore.Rect{W: 100, H: 40} })
	if !slices.Equal(id.LastIDs, []string{"a", "b", "c"}) {
		t.Fatalf("LastIDs = %v", id.LastIDs)
	}
	// Second RecordIdleOrder with same IDs is a no-op.
	id.RecordIdleOrder(reordercore.Rect{W: 100, H: 100}, 3, nil)
	id.ClearIdleGeometry()
	if id.LastIDs != nil {
		t.Fatal("ClearIdleGeometry did not clear LastIDs")
	}

	// SameIDSet for both small (<=24) and large (>24) lists.
	if reordercore.SameIDSet(nil, testItems(nil)) || reordercore.SameIDSet([]string{}, testItems{}) {
		t.Fatal("empty sets should return false")
	}
	if !reordercore.SameIDSet([]string{"c", "a", "b"}, items) {
		t.Fatal("small permutation not detected as SameIDSet")
	}
	if reordercore.SameIDSet([]string{"c", "a", "z"}, items) {
		t.Fatal("mismatched small set reported true")
	}
	large := make(testItems, 30)
	largeIDs := make([]string, 30)
	for i := range large {
		large[i] = reordercore.ItemMeta{ID: fmt.Sprintf("id-%02d", i)}
		largeIDs[29-i] = large[i].ID
	}
	if !reordercore.SameIDSet(largeIDs, large) {
		t.Fatal("large permutation not detected as SameIDSet")
	}
	largeIDs[5] = "missing"
	if reordercore.SameIDSet(largeIDs, large) {
		t.Fatal("mismatched large set reported true")
	}
	if !reordercore.EqualIDs(nil, testItems(nil)) || reordercore.EqualIDs([]string{"a"}, testItems(nil)) {
		t.Fatal("EqualIDs nil handling failed")
	}
	if len(reordercore.SnapshotIDs(testItems(nil))) != 0 || reordercore.ItemIndexByID(testItems(nil), "a") != -1 || reordercore.ItemIndexByID(items, "") != -1 {
		t.Fatal("nil/empty ID helpers failed")
	}
}

func TestPrepareMovableKeyboardTargetsAndFocusState(t *testing.T) {
	items := testItems{
		{ID: "pinned", Disabled: true},
		{ID: "a"},
		{ID: "b"},
		{ID: "c"},
	}

	// Nil eligible and nil canStart fast path.
	if m, anyM := reordercore.PrepareMovable(nil, items, nil, nil); m != nil || !anyM {
		t.Fatalf("fast path PrepareMovable = (%v, %v)", m, anyM)
	}
	if m, anyM := reordercore.PrepareMovable(nil, testItems(nil), []bool{true}, nil); m != nil || anyM {
		t.Fatalf("empty items PrepareMovable = (%v, %v)", m, anyM)
	}

	// Custom policy blocking slot 0 and pinning slot 3.
	allow := func(from, to int) bool {
		return from != 0 && to != 0 && from != 3
	}
	var scratch []bool
	movable, anyMovable := reordercore.PrepareMovable(scratch, items, nil, func(i int) bool {
		return reordercore.HasAnyAllowedSlot(i, len(items), allow)
	})
	if !anyMovable || !slices.Equal(movable, []bool{false, true, true, false}) {
		t.Fatalf("PrepareMovable = (%v, %v)", movable, anyMovable)
	}
	// Reuse scratch on second pass.
	movable2, _ := reordercore.PrepareMovable(movable, items, nil, func(i int) bool {
		return reordercore.HasAnyAllowedSlot(i, len(items), nil)
	})
	if !slices.Equal(movable2, []bool{false, true, true, true}) {
		t.Fatalf("PrepareMovable reused = %v", movable2)
	}
	if reordercore.HasAnyAllowedSlot(-1, 3, nil) || reordercore.HasAnyAllowedSlot(3, 3, nil) || reordercore.HasAnyAllowedSlot(0, 1, nil) {
		t.Fatal("HasAnyAllowedSlot bounds failed")
	}

	// Keyboard target resolution with disallowed slots.
	skipZero := func(from, to int) bool { return to != 0 && to != 2 }
	if got := reordercore.ResolveKeyboardTarget(3, 4, reordercore.KeyMoveUp, skipZero); got != 1 {
		t.Fatalf("KeyMoveUp skipping slot 2 = %d, want 1", got)
	}
	if got := reordercore.ResolveKeyboardTarget(1, 4, reordercore.KeyMoveDown, skipZero); got != 3 {
		t.Fatalf("KeyMoveDown skipping slot 2 = %d, want 3", got)
	}
	if got := reordercore.ResolveKeyboardTarget(3, 4, reordercore.KeyMoveHome, skipZero); got != 1 {
		t.Fatalf("KeyMoveHome skipping slot 0 = %d, want 1", got)
	}
	if got := reordercore.ResolveKeyboardTarget(1, 4, reordercore.KeyMoveEnd, func(_, to int) bool { return to != 3 }); got != 2 {
		t.Fatalf("KeyMoveEnd skipping slot 3 = %d, want 2", got)
	}
	if got := reordercore.ResolveKeyboardTarget(1, 4, reordercore.KeyMoveNone, nil); got != -1 {
		t.Fatalf("KeyMoveNone = %d, want -1", got)
	}
	if got := reordercore.ResolveKeyboardTarget(-1, 4, reordercore.KeyMoveDown, nil); got != -1 {
		t.Fatalf("invalid from = %d, want -1", got)
	}
	if got := reordercore.ResolveKeyboardTarget(1, 4, reordercore.KeyMoveUp, func(int, int) bool { return false }); got != -1 {
		t.Fatalf("all blocked = %d, want -1", got)
	}

	// FocusState transitions.
	var nilFocus *reordercore.FocusState
	nilFocus.RequestReveal("a")
	if nilFocus.RequestFocus("a") {
		t.Fatal("nil RequestFocus returned true")
	}
	if _, ok := reordercore.ConsumePendingFocus(nilFocus, items, true, nil); ok {
		t.Fatal("nil ConsumePendingFocus returned true")
	}
	nilFocus.ReconcileKeyboardFocus(true, true, true, "", "", nil)
	if _, ok := reordercore.ConsumeReveal(nilFocus, items, true); ok {
		t.Fatal("nil ConsumeReveal returned true")
	}

	var fs reordercore.FocusState
	if fs.RequestFocus("") || !fs.RequestFocus("pinned") {
		t.Fatal("RequestFocus validation failed")
	}
	// Disabled item keeps pending focus waiting.
	if _, ok := reordercore.ConsumePendingFocus(&fs, items, true, nil); ok || fs.PendingFocusID != "pinned" {
		t.Fatal("ConsumePendingFocus consumed disabled item")
	}
	fs.RequestFocus("a")
	if got, ok := reordercore.ConsumePendingFocus(&fs, items, true, func(i int) bool { return i == 1 }); !ok || got != "a" || fs.PendingFocusID != "" {
		t.Fatalf("ConsumePendingFocus(a) = (%q, %v)", got, ok)
	}

	fs.KeyboardFocusID = "a"
	fs.ReconcileKeyboardFocus(true, true, true, "a", "", func(string) bool { return false })
	if fs.KeyboardFocusID != "a" {
		t.Fatal("justFocused should keep KeyboardFocusID")
	}
	fs.ReconcileKeyboardFocus(true, true, true, "", "a", func(string) bool { return false })
	if fs.KeyboardFocusID != "a" {
		t.Fatal("in-flight keyboard commit should keep KeyboardFocusID")
	}
	fs.ReconcileKeyboardFocus(true, true, true, "", "", func(id string) bool { return id == "a" })
	if fs.KeyboardFocusID != "a" {
		t.Fatal("focused handle should keep KeyboardFocusID")
	}
	fs.ReconcileKeyboardFocus(true, true, true, "", "", func(string) bool { return false })
	if fs.KeyboardFocusID != "" {
		t.Fatal("unfocused handle did not clear KeyboardFocusID")
	}
	fs.KeyboardFocusID = "a"
	fs.ReconcileKeyboardFocus(false, true, true, "a", "", nil)
	if fs.KeyboardFocusID != "" {
		t.Fatal("unavailable list did not clear KeyboardFocusID")
	}

	fs.RequestReveal("b")
	if idx, ok := reordercore.ConsumeReveal(&fs, items, false); ok || idx != -1 || fs.RevealID != "" {
		t.Fatalf("ConsumeReveal without scroll = (%d, %v, %q)", idx, ok, fs.RevealID)
	}
	fs.RequestReveal("b")
	if idx, ok := reordercore.ConsumeReveal(&fs, items, true); !ok || idx != 2 || fs.RevealID != "" {
		t.Fatalf("ConsumeReveal with scroll = (%d, %v, %q)", idx, ok, fs.RevealID)
	}
}

func TestGroupsLayoutIdentitySnapshotsAndMoveRules(t *testing.T) {
	groups := testGroups{
		{ID: "top", Title: "Locked", RejectIncoming: true, Items: []reordercore.ItemMeta{{ID: "t1"}, {ID: "t2", Disabled: true}}},
		{ID: "mid", Title: "Active", Items: []reordercore.ItemMeta{{ID: "a1"}, {ID: "a2"}}},
		{ID: "closed", Title: "Archived", Collapsed: true, Items: []reordercore.ItemMeta{{ID: "h1"}}},
		{ID: "empty", Title: "Inbox"},
	}

	seen := map[string]bool{}
	if !reordercore.ValidGroupIDs(groups, seen) || len(seen) != 0 {
		t.Fatal("valid groups failed validation or leaked seen map")
	}
	if !reordercore.ValidGroupIDs(groups, nil) {
		t.Fatal("ValidGroupIDs with nil seen failed")
	}

	// Identity rule violations (including separate namespaces and collapsed items).
	invalidCases := []struct {
		name   string
		groups testGroups
		want   bool
	}{
		{"separate namespace NUL in group ID", testGroups{{ID: "g\x001", Items: []reordercore.ItemMeta{{ID: "other"}}}, {ID: "other", Items: []reordercore.ItemMeta{{ID: "item2"}}}}, true},
		{"empty group ID", testGroups{{ID: ""}}, false},
		{"duplicate group ID", testGroups{{ID: "a"}, {ID: "a"}}, false},
		{"empty hidden item ID", testGroups{{ID: "a", Collapsed: true, Items: []reordercore.ItemMeta{{ID: ""}}}}, false},
		{"NUL in item ID", testGroups{{ID: "a", Items: []reordercore.ItemMeta{{ID: "x\x00y"}}}}, false},
		{"duplicate item across groups", testGroups{{ID: "a", Items: []reordercore.ItemMeta{{ID: "dup"}}}, {ID: "b", Collapsed: true, Items: []reordercore.ItemMeta{{ID: "dup"}}}}, false},
	}
	for _, tc := range invalidCases {
		if got := reordercore.ValidGroupIDs(tc.groups, nil); got != tc.want {
			t.Fatalf("%s: ValidGroupIDs = %v, want %v", tc.name, got, tc.want)
		}
	}

	var reusable reordercore.GroupLayout
	layout := reordercore.BuildGroupLayout(&reusable, groups)
	// Visible rows: hdr(top), t1, t2, hdr(mid), a1, a2, hdr(closed), hdr(empty) => 8 rows, 4 visible items.
	if len(layout.Rows) != 8 || layout.TotalVisible != 4 {
		t.Fatalf("layout rows=%d TotalVisible=%d, want 8, 4", len(layout.Rows), layout.TotalVisible)
	}
	// Verify zero-alloc steady-state BuildGroupLayout, snapshot matching, and live intent checks.
	if allocs := testing.AllocsPerRun(200, func() {
		layout = reordercore.BuildGroupLayout(&reusable, &groups)
		if !reordercore.GroupsMatchSnapshot(&groups, layout.FullSnapshot) {
			t.Fatal("snapshot mismatch")
		}
		if _, ok := reordercore.GroupIntentLive(layout, &groups, 4, 5, nil); !ok {
			t.Fatal("same-group intent failed")
		}
	}); allocs != 0 {
		t.Fatalf("steady-state group build/snapshot/intent allocated %.1f times/op, want 0", allocs)
	}
	// Verify shrinking clears stale tail strings in reused backing arrays.
	prevGroupsCap := reusable.Groups[:cap(reusable.Groups)]
	prevRowsCap := reusable.Rows[:cap(reusable.Rows)]
	prevSnapCap := reusable.FullSnapshot[:cap(reusable.FullSnapshot)]
	shrunk := testGroups{{ID: "only", Title: "Only", Items: []reordercore.ItemMeta{{ID: "x"}}}}
	reordercore.BuildGroupLayout(&reusable, shrunk)
	if len(reusable.Groups) != 1 || len(reusable.Rows) != 2 || len(reusable.FullSnapshot) != 2 {
		t.Fatalf("shrunk layout dims = (%d, %d, %d)", len(reusable.Groups), len(reusable.Rows), len(reusable.FullSnapshot))
	}
	for i := len(reusable.Groups); i < len(prevGroupsCap); i++ {
		if prevGroupsCap[i].ID != "" || prevGroupsCap[i].Title != "" {
			t.Fatalf("stale GroupMeta tail at %d: %+v", i, prevGroupsCap[i])
		}
	}
	for i := len(reusable.Rows); i < len(prevRowsCap); i++ {
		if prevRowsCap[i].ID != "" {
			t.Fatalf("stale FlatRow tail at %d: %+v", i, prevRowsCap[i])
		}
	}
	for i := len(reusable.FullSnapshot); i < len(prevSnapCap); i++ {
		if prevSnapCap[i] != "" {
			t.Fatalf("stale FullSnapshot tail at %d: %q", i, prevSnapCap[i])
		}
	}
	// Rebuild full groups layout for the rest of the assertions.
	layout = reordercore.BuildGroupLayout(&reusable, groups)
	if !layout.IsHeader(0) || layout.IsHeader(1) || !layout.IsHeader(6) || !layout.IsHeader(7) {
		t.Fatal("IsHeader mismatch")
	}
	if layout.GroupTitle(1) != "Locked" || layout.GroupTitle(4) != "Active" || layout.GroupTitle(-1) != "" {
		t.Fatalf("GroupTitle mismatch: %q, %q", layout.GroupTitle(1), layout.GroupTitle(4))
	}
	if !reordercore.GroupsMatchSnapshot(groups, layout.FullSnapshot) {
		t.Fatal("GroupsMatchSnapshot failed on identical groups")
	}
	// Mutating a collapsed item or collapsed flag invalidates snapshot.
	mutCollapsed := slices.Clone(groups)
	mutCollapsed[2].Items = []reordercore.ItemMeta{{ID: "h2"}}
	if reordercore.GroupsMatchSnapshot(mutCollapsed, layout.FullSnapshot) {
		t.Fatal("hidden item mutation did not invalidate snapshot")
	}
	mutOpen := slices.Clone(groups)
	mutOpen[2].Collapsed = false
	if reordercore.GroupsMatchSnapshot(mutOpen, layout.FullSnapshot) {
		t.Fatal("collapsed toggle did not invalidate snapshot")
	}
	if reordercore.GroupsMatchSnapshot(groups, layout.FullSnapshot[:len(layout.FullSnapshot)-1]) {
		t.Fatal("truncated snapshot matched")
	}
	if reordercore.GroupsMatchSnapshot(groups, append(slices.Clone(layout.FullSnapshot), "extra")) {
		t.Fatal("extended snapshot matched")
	}

	// NormalizeTarget: upward onto slot 0 -> 1; upward onto collapsed/empty header -> header+1.
	if got := layout.NormalizeTarget(4, 0); got != 1 {
		t.Fatalf("NormalizeTarget(4, 0) = %d, want 1", got)
	}
	if got := layout.NormalizeTarget(7, 6); got != 7 {
		t.Fatalf("NormalizeTarget upward onto collapsed header 6 = %d, want 7", got)
	}
	if got := layout.NormalizeTarget(1, 3); got != 3 {
		t.Fatalf("NormalizeTarget downward onto expanded header 3 = %d, want 3", got)
	}

	// Structural movability: headers false, expanded items true (because accepting receivers exist).
	mov := layout.BuildStructuralMovable(nil)
	if !slices.Equal(mov, []bool{false, true, true, false, true, true, false, false}) {
		t.Fatalf("BuildStructuralMovable = %v", mov)
	}
	// Single-item group with only rejecting other groups -> not structurally movable.
	trapped := reordercore.BuildGroupLayout(nil, testGroups{
		{ID: "a", RejectIncoming: true, Items: []reordercore.ItemMeta{{ID: "x"}}},
		{ID: "b", RejectIncoming: true},
	})
	if got := trapped.BuildStructuralMovable(mov); !slices.Equal(got, []bool{false, false, false}) {
		t.Fatalf("trapped BuildStructuralMovable = %v", got)
	}

	// Production GroupIntentLive table: header source, disabled item, RejectIncoming,
	// cross-group, collapsed/empty header drop, same-group, and custom CanMove.
	intentCases := []struct {
		name    string
		from    int
		to      int
		canMove func(reordercore.GroupMove) bool
		wantOK  bool
		want    reordercore.GroupMove
	}{
		{"header source", 0, 4, nil, false, reordercore.GroupMove{}},
		{"disabled item", 2, 4, nil, false, reordercore.GroupMove{}},
		{"reject incoming destination", 4, 1, nil, false, reordercore.GroupMove{}},
		{"cross-group after a1", 1, 4, nil, true, reordercore.GroupMove{ID: "t1", FromGroup: "top", ToGroup: "mid", From: 0, To: 1}},
		{"collapsed header drop", 4, 6, nil, true, reordercore.GroupMove{ID: "a1", FromGroup: "mid", ToGroup: "closed", From: 0, To: 0}},
		{"empty header drop", 4, 7, nil, true, reordercore.GroupMove{ID: "a1", FromGroup: "mid", ToGroup: "empty", From: 0, To: 0}},
		{"same-group down", 4, 5, nil, true, reordercore.GroupMove{ID: "a1", FromGroup: "mid", ToGroup: "mid", From: 0, To: 1}},
		{"custom CanMove rejected", 4, 5, func(reordercore.GroupMove) bool { return false }, false, reordercore.GroupMove{}},
	}
	for _, tc := range intentCases {
		got, ok := reordercore.GroupIntentLive(layout, groups, tc.from, tc.to, tc.canMove)
		if ok != tc.wantOK || got != tc.want {
			t.Fatalf("%s: GroupIntentLive(%d->%d) = (%+v, %v), want (%+v, %v)", tc.name, tc.from, tc.to, got, ok, tc.want, tc.wantOK)
		}
	}
	// Live permission mutation checks via GroupIntentLive: both RejectIncoming and item lock bit.
	liveMut := slices.Clone(groups)
	liveMut[2].RejectIncoming = true
	if _, ok := reordercore.GroupIntentLive(layout, liveMut, 4, 6, nil); ok {
		t.Fatal("GroupIntentLive ignored live RejectIncoming mutation")
	}
	liveLocked := slices.Clone(groups)
	liveLocked[1].Items = slices.Clone(groups[1].Items)
	liveLocked[1].Items[0].Disabled = true
	if _, ok := reordercore.GroupIntentLive(layout, liveLocked, 4, 5, nil); ok {
		t.Fatal("GroupIntentLive ignored live Disabled mutation on source item")
	}

	// Position, Ordinal, GroupIDAt, and ActiveGroupHighlights.
	if pos, total := layout.Position(4, false, -1, -1); pos != 3 || total != 4 {
		t.Fatalf("Position(4) = (%d, %d), want (3, 4)", pos, total)
	}
	if pos, total := layout.Position(0, false, -1, -1); pos != 0 || total != 4 {
		t.Fatalf("header Position(0) = (%d, %d)", pos, total)
	}
	if ord := layout.Ordinal(4, false, -1, -1); ord != 1 {
		t.Fatalf("Ordinal(4) = %d, want 1", ord)
	}
	if ord := layout.Ordinal(5, false, -1, -1); ord != 2 {
		t.Fatalf("Ordinal(5) = %d, want 2", ord)
	}
	if ord := layout.Ordinal(0, false, -1, -1); ord != 0 {
		t.Fatalf("header Ordinal(0) = %d, want 0", ord)
	}
	// Active preview: moving a1 (4) to closed (6).
	if gid := layout.GroupIDAt(6, true, 4, 6); gid != "closed" {
		t.Fatalf("GroupIDAt(6, preview 4->6) = %q, want closed", gid)
	}
	srcG, dstG, disG := layout.ActiveGroupHighlights(true, 4, 6, false, -1)
	if srcG != "mid" || dstG != "closed" || disG != "" {
		t.Fatalf("ActiveGroupHighlights accepting = (%q, %q, %q)", srcG, dstG, disG)
	}
	srcG, dstG, disG = layout.ActiveGroupHighlights(true, 4, 4, true, 1)
	if srcG != "mid" || dstG != "" || disG != "top" {
		t.Fatalf("ActiveGroupHighlights disallowed = (%q, %q, %q)", srcG, dstG, disG)
	}
	if got := reordercore.MovedRowIndex(4, 1, 5); got != 5 {
		t.Fatalf("MovedRowIndex(4, 1, 5) = %d, want 5", got)
	}
	if got := reordercore.MovedRowIndex(2, 5, 1); got != 1 {
		t.Fatalf("MovedRowIndex(2, 5, 1) = %d, want 1", got)
	}

	// ResolveGroupMove & ResolveMoveToGroup.
	plan, ok := reordercore.ResolveGroupMove(groups, reordercore.GroupMove{ID: "a1", FromGroup: "mid", ToGroup: "empty", From: 0, To: 0}, nil)
	if !ok || plan != (reordercore.GroupMovePlan{FromGroupIdx: 1, ToGroupIdx: 3, FromIdx: 0, ToIdx: 0}) {
		t.Fatalf("ResolveGroupMove = (%+v, %v)", plan, ok)
	}
	applied := applyTestGroupMove(groups, plan)
	if len(applied[1].Items) != 1 || len(applied[3].Items) != 1 || applied[3].Items[0].ID != "a1" {
		t.Fatalf("applied move = %+v", applied)
	}
	if _, ok := reordercore.ResolveGroupMove(groups, reordercore.GroupMove{ID: "a1", FromGroup: "mid", ToGroup: "top", From: 0, To: 0}, nil); ok {
		t.Fatal("ResolveGroupMove allowed RejectIncoming")
	}
	if _, ok := reordercore.ResolveGroupMove(groups, reordercore.GroupMove{ID: "t2", FromGroup: "top", ToGroup: "empty", From: 1, To: 0}, nil); ok {
		t.Fatal("ResolveGroupMove allowed disabled item")
	}
	if _, ok := reordercore.ResolveMoveToGroup(groups, "a1", "mid", -1, nil); !ok {
		t.Fatal("ResolveMoveToGroup same-group append failed")
	}
	if _, ok := reordercore.ResolveMoveToGroup(groups, "a2", "mid", 1, nil); ok {
		t.Fatal("ResolveMoveToGroup same-slot no-op returned ok")
	}
	if _, ok := reordercore.ResolveMoveToGroup(groups, "missing", "empty", 0, nil); ok {
		t.Fatal("ResolveMoveToGroup missing item returned ok")
	}
	if plan, ok := reordercore.ResolveMoveToGroup(groups, "a1", "closed", 99, nil); !ok || plan.ToGroupIdx != 2 || plan.ToIdx != 1 {
		t.Fatalf("ResolveMoveToGroup cross-group append = (%+v, %v)", plan, ok)
	}

	// Nil receiver safety on GroupLayout.
	var nilLayout *reordercore.GroupLayout
	if nilLayout.IsHeader(0) || nilLayout.GroupTitle(0) != "" ||
		nilLayout.GroupIDAt(0, false, 0, 0) != "" || nilLayout.BuildStructuralMovable(nil) != nil {
		t.Fatal("nil GroupLayout safety failed")
	}
	if pos, tot := nilLayout.Position(0, false, 0, 0); pos != 0 || tot != 0 {
		t.Fatal("nil Position failed")
	}
	if ord := nilLayout.Ordinal(0, false, 0, 0); ord != 1 {
		t.Fatal("nil Ordinal failed")
	}
	if _, ok := reordercore.GroupIntentLive(nilLayout, groups, 1, 2, nil); ok {
		t.Fatal("nil GroupIntentLive failed")
	}
}
