package treetablecore

import (
	"errors"
	"fmt"
	"runtime"
	"strings"
	"testing"
	"unsafe"
	"weak"
)

type row struct {
	ID, Label             string
	Children              []row
	HasChildren, Disabled bool
}

type rowSlice []row

func (s rowSlice) Len() int { return len(s) }

func (s rowSlice) At(i int) (RowMeta, RowSource) {
	r := s[i]
	meta := RowMeta{
		ID:          r.ID,
		Label:       r.Label,
		HasChildren: r.HasChildren,
		Disabled:    r.Disabled,
	}
	if r.Children == nil {
		return meta, nil
	}
	return meta, rowSlice(r.Children)
}

func newTree(rows []row) (*Tree, error) {
	t := &Tree{generation: 1}
	if err := t.ReplaceRows(rowSlice(rows)); err != nil {
		return nil, err
	}
	return t, nil
}

func receiveChildren(tr *Tree, req Request, rows []row, loadErr error) error {
	_, err := tr.ReceiveChildren(req, rowSlice(rows), loadErr)
	return err
}

func sampleRows() []row {
	return []row{
		{
			ID:    "platform",
			Label: "Platform",
			Children: []row{
				{
					ID:    "api",
					Label: "API",
					Children: []row{
						{ID: "prod", Label: "Production"},
						{ID: "stage", Label: "Staging"},
					},
				},
				{ID: "locked", Label: "Locked", Disabled: true},
			},
		},
		{ID: "legacy", Label: "Legacy", HasChildren: true},
	}
}

func TestNilTreeSafeQueriesAndErrors(t *testing.T) {
	var tr *Tree
	if !tr.Closed() || tr.Node("a") != nil {
		t.Fatal("nil tree returned unexpected state")
	}
	if tr.Generation() != 0 || tr.Branch("a") || tr.Label("a") != "" ||
		tr.HasChildren("a") || tr.LoadState("a") != LoadReady || tr.LoadError("a") != "" ||
		tr.HasAncestor("a", "b") {
		t.Fatal("nil tree returned unexpected metadata")
	}
	if err := tr.ReplaceRows(nil); !errors.Is(err, ErrClosed) {
		t.Fatalf("nil ReplaceRows = %v, want ErrClosed", err)
	}
	if _, ok := tr.RequestChildren("a"); ok {
		t.Fatal("nil RequestChildren should return false")
	}
	if err := receiveChildren(tr, Request{}, nil, nil); !errors.Is(err, ErrStaleRequest) {
		t.Fatalf("nil ReceiveChildren = %v, want ErrStaleRequest", err)
	}
	if tr.CheckState("a") != CheckOff || tr.AllCheckState() != CheckOff ||
		tr.CheckedLeafIDs() != nil || tr.CheckedLeafCount() != 0 || tr.PendingBranchCount() != 0 ||
		tr.PendingBranchIDs() != nil || tr.CanSelect("a") || tr.HasSelectableRows() ||
		tr.SetChecked("a", true) || tr.SetAllChecked(true) {
		t.Fatal("nil tree check queries/mutations failed")
	}
	pos, size := tr.SiblingPlace(RowKey("a"))
	if tr.OrderDirty(SortOrder{}) || tr.PrepareOrder(SortOrder{}, nil, nil) ||
		pos != 0 || size != 0 || tr.ChildrenOrder("") != nil ||
		tr.VisibleIndex("", nil) != -1 || tr.AppendVisibleKeys(nil, nil) != nil {
		t.Fatal("nil tree order queries failed")
	}
	tr.ForEachLoadedBranch(func(string) { t.Fatal("unexpected callback on nil tree") })
	tr.PruneOpen(nil, nil, nil, false)
	tr.Close()
	if (*Node)(nil).DisplayLabel() != "" {
		t.Fatal("nil Node.DisplayLabel should be empty")
	}
}

func TestNewAndReplaceRowsValidationAndAtomicity(t *testing.T) {
	if _, err := newTree([]row{{ID: ""}}); err == nil {
		t.Fatal("accepted empty row ID")
	}
	if _, err := newTree([]row{{ID: "dup"}, {ID: "dup"}}); err == nil {
		t.Fatal("accepted duplicate root ID")
	}
	cycle := make([]row, 1)
	cycle[0] = row{ID: "cycle", Children: cycle}
	if _, err := newTree(cycle); err == nil {
		t.Fatal("accepted cyclic snapshot")
	}

	tr, err := newTree(sampleRows())
	if err != nil {
		t.Fatal(err)
	}
	if tr.Label("prod") != "Production" || tr.Label("missing") != "" {
		t.Fatalf("unexpected labels: prod=%q missing=%q", tr.Label("prod"), tr.Label("missing"))
	}
	if !tr.HasChildren("platform") || !tr.HasChildren("legacy") || tr.HasChildren("prod") {
		t.Fatal("HasChildren mismatch")
	}
	if tr.LoadState("legacy") != LoadUnloaded || tr.LoadState("platform") != LoadReady {
		t.Fatal("LoadState mismatch")
	}
	if !tr.HasAncestor("prod", "platform") || !tr.HasAncestor("prod", "prod") || tr.HasAncestor("legacy", "platform") || tr.HasAncestor("missing", "platform") {
		t.Fatal("HasAncestor mismatch")
	}

	// Default label falls back to ID and DisplayLabel detaches once.
	if err := tr.ReplaceRows(rowSlice{{ID: "id-only"}}); err != nil {
		t.Fatal(err)
	}
	if got := tr.Label("id-only"); got != "id-only" {
		t.Fatalf("fallback label = %q, want id-only", got)
	}
	n := tr.Node("id-only")
	if n.DisplayLabel() != "id-only" || !n.LabelDetached || n.DisplayLabel() != "id-only" {
		t.Fatal("DisplayLabel failed to detach")
	}
	if got := RowKey(n.ID); got != "row:id-only" || IsNoticeKey(got) || KeyRowID(got) != "id-only" {
		t.Fatalf("row key encoding = %q", got)
	}
	if got := NoticeKey(n.ID); got != "notice:id-only" || !IsNoticeKey(got) || KeyRowID(got) != "id-only" {
		t.Fatalf("notice key encoding = %q", got)
	}
	if got := RowKey("notice:colon"); IsNoticeKey(got) || KeyRowID(got) != "notice:colon" {
		t.Fatalf("collision-free row key encoding failed: %q", got)
	}
	if got := NoticeKey("row:colon"); !IsNoticeKey(got) || KeyRowID(got) != "row:colon" {
		t.Fatalf("collision-free notice key encoding failed: %q", got)
	}
	if RowKey("") != "" || NoticeKey("") != "" || KeyRowID("") != "" {
		t.Fatal("empty key encoding failed")
	}

	// Invalid replacement preserves previous snapshot.
	if err := tr.ReplaceRows(rowSlice{{ID: "ok", Children: []row{{ID: "ok"}}}}); err == nil {
		t.Fatal("accepted duplicate nested ID")
	}
	if tr.Label("id-only") != "id-only" {
		t.Fatal("rejected snapshot mutated live tree")
	}
}

func TestRequestAndReceiveChildrenLifecycle(t *testing.T) {
	tr, err := newTree(sampleRows())
	if err != nil {
		t.Fatal(err)
	}
	other, err := newTree(sampleRows())
	if err != nil {
		t.Fatal(err)
	}

	if _, ok := tr.RequestChildren("prod"); ok {
		t.Fatal("leaf should reject child request")
	}
	if _, ok := tr.RequestChildren("missing"); ok {
		t.Fatal("missing node should reject child request")
	}

	req, ok := tr.RequestChildren("legacy")
	if !ok || req.ID != "legacy" || req.Token == 0 {
		t.Fatalf("RequestChildren failed: %+v ok=%v", req, ok)
	}
	if tr.LoadState("legacy") != LoadLoading {
		t.Fatal("branch not marked loading")
	}
	if _, again := tr.RequestChildren("legacy"); again {
		t.Fatal("duplicate request while in flight succeeded")
	}
	// Foreign owner must reject request.
	if err := receiveChildren(other, req, nil, nil); !errors.Is(err, ErrStaleRequest) {
		t.Fatalf("foreign ReceiveChildren = %v, want ErrStaleRequest", err)
	}

	// Load error transitions to LoadFailed and records message.
	if err := receiveChildren(tr, req, nil, errors.New("network timeout")); err != nil {
		t.Fatalf("loadErr reply returned error: %v", err)
	}
	if tr.LoadState("legacy") != LoadFailed || tr.LoadError("legacy") != "network timeout" {
		t.Fatalf("failed state mismatch: state=%v err=%q", tr.LoadState("legacy"), tr.LoadError("legacy"))
	}

	// Retry clears message and adopts children.
	retry, ok := tr.RequestChildren("legacy")
	if !ok || tr.LoadError("legacy") != "" {
		t.Fatal("retry did not start cleanly")
	}
	if err := receiveChildren(tr, req, nil, nil); !errors.Is(err, ErrStaleRequest) {
		t.Fatalf("superseded request returned %v", err)
	}
	// Duplicate ID colliding with another branch fails visibly and preserves tree.
	if err := receiveChildren(tr, retry, []row{{ID: "platform"}}, nil); err == nil {
		t.Fatal("accepted colliding child ID")
	}
	if tr.LoadState("legacy") != LoadFailed || tr.LoadError("legacy") == "" || tr.Label("platform") != "Platform" {
		t.Fatal("failed validation corrupted tree")
	}

	// Successful adoption.
	retry2, ok := tr.RequestChildren("legacy")
	if !ok {
		t.Fatal("second retry failed")
	}
	if err := receiveChildren(tr, retry2, []row{{ID: "l1", Label: "Legacy 1"}, {ID: "l2", Label: "Legacy 2"}}, nil); err != nil {
		t.Fatal(err)
	}
	if tr.LoadState("legacy") != LoadReady || tr.Label("l1") != "Legacy 1" || tr.Node("l1").Depth != 1 || tr.Node("l1").Parent != "legacy" {
		t.Fatal("adopted children metadata mismatch")
	}

	// Refresh failure retains existing children.
	refresh, ok := tr.RequestChildren("legacy")
	if !ok {
		t.Fatal("refresh failed")
	}
	if err := receiveChildren(tr, refresh, nil, errors.New("offline")); err != nil {
		t.Fatal(err)
	}
	if tr.Label("l1") != "Legacy 1" || tr.LoadState("legacy") != LoadFailed {
		t.Fatal("failed refresh dropped existing children")
	}

	// ReplaceRows supersedes in-flight request.
	inflight, ok := tr.RequestChildren("legacy")
	if !ok {
		t.Fatal("could not start in-flight refresh")
	}
	if err := tr.ReplaceRows(rowSlice(sampleRows())); err != nil {
		t.Fatal(err)
	}
	if err := receiveChildren(tr, inflight, nil, nil); !errors.Is(err, ErrStaleRequest) {
		t.Fatalf("ReplaceRows did not supersede request: %v", err)
	}

	// Close blocks new requests, replacements, and replies.
	finalReq, _ := tr.RequestChildren("legacy")
	tr.Close()
	tr.Close() // idempotent
	if !tr.Closed() {
		t.Fatal("Close did not mark closed")
	}
	if _, ok := tr.RequestChildren("api"); ok {
		t.Fatal("RequestChildren succeeded after Close")
	}
	if err := tr.ReplaceRows(rowSlice(sampleRows())); !errors.Is(err, ErrClosed) {
		t.Fatalf("ReplaceRows after Close = %v", err)
	}
	if err := receiveChildren(tr, finalReq, nil, nil); !errors.Is(err, ErrStaleRequest) {
		t.Fatalf("ReceiveChildren after Close = %v", err)
	}
}

func TestPointerPreservationAndStorageRelease(t *testing.T) {
	children := make([]row, 32)
	oldStrings := make([]weak.Pointer[byte], len(children))
	for i := range children {
		name := fmt.Sprintf("r-%02d", i)
		backing := name + strings.Repeat("x", 4096)
		children[i] = row{ID: backing[:len(name)], HasChildren: i == 2}
		oldStrings[i] = weak.Make(unsafe.StringData(backing))
	}
	tr, err := newTree([]row{
		{ID: "root", Children: children},
		{ID: "big", Children: make([]row, 80)},
	})
	if err == nil {
		t.Fatal("expected error for empty child IDs in big")
	}
	bigKids := make([]row, 80)
	for i := range bigKids {
		bigKids[i] = row{ID: fmt.Sprintf("b-%02d", i)}
	}
	tr, err = newTree([]row{
		{ID: "root", Children: children},
		{ID: "big", Children: bigKids},
	})
	if err != nil {
		t.Fatal(err)
	}
	keptNode := tr.Node("r-00")
	removedNode := tr.Node("r-01")
	tr.SetAllChecked(true)
	// Publish order so removed branch r-02 also tests t.order key detachment.
	tr.PrepareOrder(SortOrder{}, nil, nil)

	// Small branch reply keeps surviving node address, zeroes removed node, and drops old string storage.
	req, ok := tr.RequestChildren("root")
	if !ok {
		t.Fatal("could not refresh root")
	}
	if err := receiveChildren(tr, req, []row{{ID: "r-00"}, {ID: "fresh"}}, nil); err != nil {
		t.Fatal(err)
	}
	if tr.Node("r-00") != keptNode {
		t.Fatal("surviving node pointer changed across small branch reply")
	}
	if removedNode.ID != "" || removedNode.Label != "" {
		t.Fatal("removed node was not zeroed")
	}
	runtime.GC()
	for i, wp := range oldStrings {
		if wp.Value() != nil {
			t.Errorf("old backing storage retained for child %d", i)
		}
	}

	// Large branch reply triggers index rebuild while preserving surviving node pointers.
	bigNode := tr.Node("big")
	req2, _ := tr.RequestChildren("big")
	if err := receiveChildren(tr, req2, nil, nil); err != nil {
		t.Fatal(err)
	}
	if tr.Node("big") != bigNode || tr.Node("r-00") != keptNode {
		t.Fatal("large rebuild failed to preserve surviving node pointers")
	}
}
