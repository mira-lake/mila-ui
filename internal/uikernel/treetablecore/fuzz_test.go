package treetablecore

import (
	"errors"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func buildFuzzRows(data []byte, prefix string, maxNodes int) []row {
	if len(data) == 0 {
		return nil
	}
	n := int(data[0]) % (maxNodes + 1)
	if n == 0 {
		return nil
	}
	type builder struct {
		r        row
		children []*builder
	}
	all := make([]*builder, 0, n)
	var roots []*builder
	labels := []string{"Alpha", "Beta", "Gamma", "Delta", "Epsilon", "Zeta", "", "alpha", "beta"}
	for i := range n {
		b1 := data[(i*3+1)%len(data)]
		b2 := data[(i*3+2)%len(data)]
		b3 := data[(i*3+3)%len(data)]
		id := prefix + "n" + strconv.Itoa(i)
		// Independent bits for disabled, unloaded-children hint, and root/parent placement
		// so enabled plain leaves attach freely under non-root parents.
		nd := &builder{
			r: row{
				ID:          id,
				Label:       labels[int(b1)%len(labels)],
				Disabled:    b2&1 != 0,
				HasChildren: b2&2 != 0,
			},
		}
		all = append(all, nd)
		if len(all) == 1 || b3&3 == 0 {
			roots = append(roots, nd)
		} else {
			parent := all[int(b3>>2)%(len(all)-1)]
			parent.children = append(parent.children, nd)
		}
	}
	var materialize func([]*builder) []row
	materialize = func(list []*builder) []row {
		out := make([]row, len(list))
		for i, b := range list {
			r := b.r
			if len(b.children) > 0 {
				r.Children = materialize(b.children)
				r.HasChildren = true
			}
			out[i] = r
		}
		return out
	}
	return materialize(roots)
}

type leafCheckSnap struct {
	check    CheckState
	eligible bool
}

func snapshotLeafChecks(tr *Tree) map[string]leafCheckSnap {
	out := make(map[string]leafCheckSnap, len(tr.nodes))
	for id, n := range tr.nodes {
		if len(n.Children) == 0 {
			out[id] = leafCheckSnap{check: n.Check, eligible: n.Eligible > 0}
		}
	}
	return out
}

func collectSubtreeLeafIDs(tr *Tree, rootID string) map[string]bool {
	inSub := make(map[string]bool)
	var walk func(string)
	walk = func(id string) {
		n := tr.Node(id)
		if n == nil {
			return
		}
		if len(n.Children) == 0 {
			inSub[id] = true
			return
		}
		for _, kid := range n.Children {
			walk(kid)
		}
	}
	walk(rootID)
	return inSub
}

// verifyCheckOracle traverses the tree independently from roots and verifies
// every tri-state checkbox invariant against Tree's maintained counts and states.
func verifyCheckOracle(t *testing.T, tr *Tree, step string) {
	t.Helper()
	var wantLeaves, wantPending []string
	var totalEligible, totalChecked int

	var walk func(id string, parentDisabled bool, depth int) (eL, eP, cL, cP int)
	walk = func(id string, parentDisabled bool, depth int) (eL, eP, cL, cP int) {
		n := tr.Node(id)
		if n == nil {
			t.Fatalf("%s: missing node %q in tree", step, id)
		}
		if n.Depth != depth {
			t.Fatalf("%s: node %q Depth=%d want %d", step, id, n.Depth, depth)
		}
		effDisabled := n.Disabled || parentDisabled
		if effDisabled && !n.Disabled {
			t.Fatalf("%s: node %q did not inherit parent Disabled", step, id)
		}
		if len(n.Children) == 0 {
			if effDisabled {
				if n.Eligible != 0 {
					t.Fatalf("%s: disabled leaf %q Eligible=%d want 0", step, id, n.Eligible)
				}
				return 0, 0, 0, 0
			}
			if n.Eligible != 1 {
				t.Fatalf("%s: enabled leaf/pending %q Eligible=%d want 1", step, id, n.Eligible)
			}
			if n.Check == CheckMixed {
				t.Fatalf("%s: leaf/pending %q has CheckMixed", step, id)
			}
			if n.UnknownChildren {
				if n.Check == CheckOn {
					wantPending = append(wantPending, id)
					return 0, 1, 0, 1
				}
				return 0, 1, 0, 0
			}
			if n.Check == CheckOn {
				wantLeaves = append(wantLeaves, id)
				return 1, 0, 1, 0
			}
			return 1, 0, 0, 0
		}

		for _, kid := range n.Children {
			kn := tr.Node(kid)
			if kn == nil || kn.Parent != id {
				t.Fatalf("%s: child %q has bad parent %v want %q", step, kid, kn, id)
			}
			keL, keP, kcL, kcP := walk(kid, effDisabled, depth+1)
			eL += keL
			eP += keP
			cL += kcL
			cP += kcP
		}
		if effDisabled {
			if n.Eligible != 0 || n.Check != CheckOff {
				t.Fatalf("%s: disabled branch %q Eligible=%d Check=%v want 0/CheckOff", step, id, n.Eligible, n.Check)
			}
			return 0, 0, 0, 0
		}
		wantElig := eL + eP
		if n.Eligible != wantElig {
			t.Fatalf("%s: branch %q Eligible=%d want %d", step, id, n.Eligible, wantElig)
		}
		wantState := CheckOff
		if cL+cP == 0 {
			wantState = CheckOff
		} else if cL+cP == wantElig {
			wantState = CheckOn
		} else {
			wantState = CheckMixed
		}
		if n.Check != wantState {
			t.Fatalf("%s: branch %q Check=%v want %v (checked=%d/%d)", step, id, n.Check, wantState, cL+cP, wantElig)
		}
		return eL, eP, cL, cP
	}

	for _, rid := range tr.roots {
		rn := tr.Node(rid)
		if rn == nil || rn.Parent != "" {
			t.Fatalf("%s: root %q has bad parent", step, rid)
		}
		eL, eP, cL, cP := walk(rid, false, 0)
		totalEligible += eL + eP
		totalChecked += cL + cP
	}

	wantAll := CheckOff
	if totalChecked > 0 {
		if totalChecked == totalEligible {
			wantAll = CheckOn
		} else {
			wantAll = CheckMixed
		}
	}
	if tr.AllCheckState() != wantAll {
		t.Fatalf("%s: AllCheckState=%v want %v (%d/%d)", step, tr.AllCheckState(), wantAll, totalChecked, totalEligible)
	}
	if tr.CheckedLeafCount() != len(wantLeaves) {
		t.Fatalf("%s: CheckedLeafCount=%d want %d", step, tr.CheckedLeafCount(), len(wantLeaves))
	}
	if tr.PendingBranchCount() != len(wantPending) {
		t.Fatalf("%s: PendingBranchCount=%d want %d", step, tr.PendingBranchCount(), len(wantPending))
	}
	gotLeaves := tr.CheckedLeafIDs()
	if !slices.Equal(gotLeaves, wantLeaves) {
		t.Fatalf("%s: CheckedLeafIDs=%v want %v", step, gotLeaves, wantLeaves)
	}
	if len(gotLeaves) > 0 {
		gotLeaves[0] = "tampered"
		if !slices.Equal(tr.CheckedLeafIDs(), wantLeaves) {
			t.Fatalf("%s: CheckedLeafIDs aliased internal cache", step)
		}
	}
	gotPending := tr.PendingBranchIDs()
	if !slices.Equal(gotPending, wantPending) {
		t.Fatalf("%s: PendingBranchIDs=%v want %v", step, gotPending, wantPending)
	}
	if len(gotPending) > 0 {
		gotPending[0] = "tampered"
		if !slices.Equal(tr.PendingBranchIDs(), wantPending) {
			t.Fatalf("%s: PendingBranchIDs aliased internal cache", step)
		}
	}
	if tr.HasSelectableRows() != (!tr.Closed() && totalEligible > 0) {
		t.Fatalf("%s: HasSelectableRows=%v want %v", step, tr.HasSelectableRows(), !tr.Closed() && totalEligible > 0)
	}
}

// verifyOrderAndProjectionOracle checks sorted sibling order, no duplicate/orphan keys,
// SiblingPlace, and exact VisibleProjection equivalence to brute-force preorder.
func verifyOrderAndProjectionOracle(t *testing.T, tr *Tree, open *KeySet, vp *VisibleProjection, sortOrder SortOrder, cmp func(string, string, string) int, step string) {
	t.Helper()
	checkSiblings := func(parentID string, childIDs []string, status LoadState, keys []Key) {
		wantLen := len(childIDs)
		if parentID != "" && status != LoadReady {
			wantLen++
		}
		if len(keys) != wantLen {
			t.Fatalf("%s: parent %q published %d keys want %d", step, parentID, len(keys), wantLen)
		}
		seen := make(map[Key]bool, len(keys))
		rowCount := len(childIDs)
		for i := range rowCount {
			k := keys[i]
			if IsNoticeKey(k) || seen[k] {
				t.Fatalf("%s: parent %q bad/duplicate child key %q at %d", step, parentID, k, i)
			}
			seen[k] = true
			id := KeyRowID(k)
			if tr.Node(id) == nil || tr.Node(id).Parent != parentID {
				t.Fatalf("%s: parent %q orphan child %q", step, parentID, id)
			}
			if pos, sz := tr.SiblingPlace(k); pos != i+1 || sz != len(keys) {
				t.Fatalf("%s: SiblingPlace(%q) = (%d,%d) want (%d,%d)", step, k, pos, sz, i+1, len(keys))
			}
			if sortOrder.Column != "" && cmp != nil && i > 0 {
				c := cmp(sortOrder.Column, KeyRowID(keys[i-1]), id)
				if (!sortOrder.Descending && c > 0) || (sortOrder.Descending && c < 0) {
					t.Fatalf("%s: parent %q out of sort order (%+v): %q before %q (cmp=%d)",
						step, parentID, sortOrder, KeyRowID(keys[i-1]), id, c)
				}
			}
		}
		if parentID != "" && status != LoadReady {
			nk := NoticeKey(parentID)
			if keys[rowCount] != nk {
				t.Fatalf("%s: parent %q trailing key %q want %q", step, parentID, keys[rowCount], nk)
			}
			if pos, sz := tr.SiblingPlace(nk); pos != len(keys) || sz != len(keys) {
				t.Fatalf("%s: SiblingPlace(%q) = (%d,%d) want (%d,%d)", step, nk, pos, sz, len(keys), len(keys))
			}
		}
	}

	checkSiblings("", tr.roots, LoadReady, tr.rootOrder)
	for id, n := range tr.nodes {
		keys := tr.ChildrenOrder(RowKey(id))
		if len(n.Children) == 0 && n.Status == LoadReady {
			if len(keys) != 0 {
				t.Fatalf("%s: ready leaf %q has published children %v", step, id, keys)
			}
			continue
		}
		checkSiblings(id, n.Children, n.Status, keys)
	}

	// Independent brute-force visible projection oracle.
	var wantVis []Key
	seenVis := make(map[Key]bool)
	var walkVis func([]Key)
	walkVis = func(keys []Key) {
		for _, k := range keys {
			if seenVis[k] {
				t.Fatalf("%s: duplicate visible key %q", step, k)
			}
			seenVis[k] = true
			wantVis = append(wantVis, k)
			if !IsNoticeKey(k) && open.Has(k) {
				walkVis(tr.ChildrenOrder(k))
			}
		}
	}
	walkVis(tr.rootOrder)

	gotVis := vp.Keys()
	if len(gotVis) != len(wantVis) {
		t.Fatalf("%s: VisibleProjection len=%d want %d (got=%v want=%v)", step, len(gotVis), len(wantVis), gotVis, wantVis)
	}
	for i := range wantVis {
		if StripTokenPrefix(gotVis[i]) != wantVis[i] {
			t.Fatalf("%s: VisibleProjection[%d]=%q want %q", step, i, gotVis[i], wantVis[i])
		}
		if idx := vp.IndexOf(tr, wantVis[i]); idx != i {
			t.Fatalf("%s: IndexOf(%q)=%d want %d", step, wantVis[i], idx, i)
		}
		if idx := tr.VisibleIndex(wantVis[i], open); idx != i {
			t.Fatalf("%s: VisibleIndex(%q)=%d want %d", step, wantVis[i], idx, i)
		}
	}
	for id := range tr.nodes {
		for _, k := range []Key{RowKey(id), NoticeKey(id)} {
			if !seenVis[k] {
				if idx := vp.IndexOf(tr, k); idx != -1 {
					t.Fatalf("%s: hidden key %q has IndexOf=%d want -1", step, k, idx)
				}
				if idx := tr.VisibleIndex(k, open); idx != -1 {
					t.Fatalf("%s: hidden key %q has VisibleIndex=%d want -1", step, k, idx)
				}
			}
		}
	}
}

func FuzzTreeChecksOrderAndProjection(f *testing.F) {
	// Seed with enabled sibling leaves under a parent + toggle sequences (on and off).
	f.Add([]byte{6, 0, 0, 0, 1, 0, 1, 2, 0, 1, 3, 2, 1, 4, 1, 1, 5, 0, 5},
		[]byte{0, 1, 0, 129, 0, 2, 0, 130, 1, 128, 1, 0, 3, 3, 4, 12, 3, 3, 4, 8, 7, 0},
		[]byte{5, 0, 0, 0, 1, 0, 1, 2, 2, 1, 3, 0, 5, 4, 1, 1})
	f.Add([]byte{10, 0, 2, 0, 1, 0, 1, 2, 6, 5, 3, 1, 9, 4, 2, 13, 5, 4, 1, 6, 2, 5, 7, 8, 9, 8, 0, 13, 9, 0, 1},
		[]byte{0, 1, 1, 128, 2, 3, 3, 4, 4, 8, 5, 6, 6, 7, 7, 8, 8, 9, 9, 1},
		[]byte{6, 2, 0, 0, 3, 2, 1, 4, 1, 5, 5, 4, 1, 6, 2, 9, 7, 0, 1})
	f.Add([]byte{0}, []byte{0, 0, 1, 128, 2, 0}, []byte{3, 0, 2, 0, 1, 0, 1, 2, 0, 1})

	f.Fuzz(func(t *testing.T, initData, ops, replData []byte) {
		rows := buildFuzzRows(initData, "a_", 36)
		tr, err := newTree(rows)
		if err != nil {
			t.Fatalf("newTree failed on valid unique rows: %v", err)
		}
		var open KeySet
		var vp VisibleProjection
		sortOrder := SortOrder{}
		cmp := func(col, a, b string) int {
			switch col {
			case "label":
				return strings.Compare(tr.Label(a), tr.Label(b))
			case "id":
				return strings.Compare(a, b)
			default:
				return 0
			}
		}
		tr.PrepareOrder(sortOrder, nil, cmp)
		vp.Rebuild(tr, &open)
		verifyCheckOracle(t, tr, "init")
		verifyOrderAndProjectionOracle(t, tr, &open, &vp, sortOrder, cmp, "init")

		var pendingReqs []Request
		replySeq := 0
		allIDs := func() []string {
			out := make([]string, 0, len(tr.nodes))
			for id := range tr.nodes {
				out = append(out, id)
			}
			slices.Sort(out)
			return out
		}

		for i := 0; i+1 < len(ops) && i < 120; i += 2 {
			op, arg := ops[i], ops[i+1]
			curIDs := allIDs()
			step := "step-" + strconv.Itoa(i)
			switch op % 10 {
			case 0: // SetChecked with independent direction bit + exact pre/post leaf verification
				if len(curIDs) == 0 {
					continue
				}
				id := curIDs[int(arg&0x7f)%len(curIDs)]
				on := arg&0x80 != 0
				wantVal := checkValue(on)
				before := snapshotLeafChecks(tr)
				inSub := collectSubtreeLeafIDs(tr, id)
				wantChanged := false
				for lid, snap := range before {
					if inSub[lid] && snap.eligible && snap.check != wantVal {
						wantChanged = true
						break
					}
				}
				gotChanged := tr.SetChecked(id, on)
				if gotChanged != wantChanged {
					t.Fatalf("%s: SetChecked(%q, %v)=%v want %v", step, id, on, gotChanged, wantChanged)
				}
				for lid, snap := range before {
					got := tr.CheckState(lid)
					want := snap.check
					if inSub[lid] && snap.eligible {
						want = wantVal
					}
					if got != want {
						t.Fatalf("%s: SetChecked(%q, %v) leaf %q Check=%v want %v (inSub=%v eligible=%v)",
							step, id, on, lid, got, want, inSub[lid], snap.eligible)
					}
				}
				verifyCheckOracle(t, tr, step+":SetChecked")
			case 1: // SetAllChecked with independent pre/post leaf verification
				on := arg&0x80 != 0
				wantVal := checkValue(on)
				before := snapshotLeafChecks(tr)
				wantChanged := false
				for _, snap := range before {
					if snap.eligible && snap.check != wantVal {
						wantChanged = true
						break
					}
				}
				gotChanged := tr.SetAllChecked(on)
				if gotChanged != wantChanged {
					t.Fatalf("%s: SetAllChecked(%v)=%v want %v", step, on, gotChanged, wantChanged)
				}
				for lid, snap := range before {
					got := tr.CheckState(lid)
					want := snap.check
					if snap.eligible {
						want = wantVal
					}
					if got != want {
						t.Fatalf("%s: SetAllChecked(%v) leaf %q Check=%v want %v", step, on, lid, got, want)
					}
				}
				verifyCheckOracle(t, tr, step+":SetAllChecked")
			case 2: // Toggle open + ApplyBranch + verify pinned Keys immutability
				if len(curIDs) == 0 {
					continue
				}
				id := curIDs[int(arg)%len(curIDs)]
				pinned := vp.Keys()
				pinnedCopy := slices.Clone(pinned)
				rk := RowKey(id)
				if open.Has(rk) {
					open.Remove(rk)
				} else if tr.Branch(id) {
					open.Add(rk)
				}
				vp.ApplyBranch(tr, &open, id)
				if !slices.Equal(pinned, pinnedCopy) {
					t.Fatalf("%s: ApplyBranch mutated previously pinned Keys slice", step)
				}
				verifyOrderAndProjectionOracle(t, tr, &open, &vp, sortOrder, cmp, step+":ToggleOpen")
			case 3: // RequestChildren
				if len(curIDs) == 0 {
					continue
				}
				id := curIDs[int(arg)%len(curIDs)]
				if req, ok := tr.RequestChildren(id); ok {
					pendingReqs = append(pendingReqs, req)
					fullNeeded := tr.OrderAllDirty()
					tr.PrepareOrder(sortOrder, nil, cmp)
					if fullNeeded {
						vp.Rebuild(tr, &open)
					} else if tr.LastOrderIncremental() {
						vp.ApplyBranch(tr, &open, id)
					} else {
						vp.Rebuild(tr, &open)
					}
					verifyOrderAndProjectionOracle(t, tr, &open, &vp, sortOrder, cmp, step+":RequestChildren")
				}
			case 4: // ReceiveChildren with strict outcome, parent status, and child-list assertions
				if len(pendingReqs) == 0 {
					continue
				}
				idx := int(arg) % len(pendingReqs)
				req := pendingReqs[idx]
				pendingReqs = slices.Delete(pendingReqs, idx, idx+1)
				parentBefore := tr.Node(req.ID)
				liveReq := parentBefore != nil && parentBefore.Request == req.Token && parentBefore.Status == LoadLoading
				var prevChildren []string
				if parentBefore != nil {
					prevChildren = slices.Clone(parentBefore.Children)
				}

				kind := (arg >> 2) % 4
				var loadErr error
				var childRows []row
				switch kind {
				case 0: // load error
					loadErr = errors.New("load failed")
				case 1: // empty reply
					childRows = nil
				case 2: // fresh subtree
					replySeq++
					childRows = buildFuzzRows(replData, "r"+strconv.Itoa(replySeq)+"_", 10)
				case 3: // invalid duplicate ID inside reply (must be rejected atomically)
					childRows = []row{{ID: "dup_x"}, {ID: "dup_x"}}
				}
				adopted, rErr := tr.ReceiveChildren(req, rowSlice(childRows), loadErr)
				if !liveReq {
					if adopted || !errors.Is(rErr, ErrStaleRequest) {
						t.Fatalf("%s: stale ReceiveChildren = (%v, %v), want (false, ErrStaleRequest)", step, adopted, rErr)
					}
				} else {
					switch kind {
					case 0:
						if adopted || rErr != nil || tr.LoadState(req.ID) != LoadFailed {
							t.Fatalf("%s: error reply = (%v, %v, %v), want (false, nil, LoadFailed)", step, adopted, rErr, tr.LoadState(req.ID))
						}
						if !slices.Equal(tr.Node(req.ID).Children, prevChildren) {
							t.Fatalf("%s: error reply altered existing children", step)
						}
					case 1:
						if !adopted || rErr != nil || tr.LoadState(req.ID) != LoadReady || len(tr.Node(req.ID).Children) != 0 {
							t.Fatalf("%s: empty reply = (%v, %v, %v, len=%d)", step, adopted, rErr, tr.LoadState(req.ID), len(tr.Node(req.ID).Children))
						}
					case 2:
						if !adopted || rErr != nil || tr.LoadState(req.ID) != LoadReady {
							t.Fatalf("%s: valid subtree reply = (%v, %v, %v)", step, adopted, rErr, tr.LoadState(req.ID))
						}
						wantKids := make([]string, len(childRows))
						for k, r := range childRows {
							wantKids[k] = r.ID
						}
						if !slices.Equal(tr.Node(req.ID).Children, wantKids) {
							t.Fatalf("%s: adopted children=%v want %v", step, tr.Node(req.ID).Children, wantKids)
						}
					case 3:
						if adopted || rErr == nil || tr.LoadState(req.ID) != LoadFailed {
							t.Fatalf("%s: duplicate-ID reply = (%v, %v, %v), want (false, err, LoadFailed)", step, adopted, rErr, tr.LoadState(req.ID))
						}
						if tr.Node("dup_x") != nil || !slices.Equal(tr.Node(req.ID).Children, prevChildren) {
							t.Fatalf("%s: duplicate-ID reply leaked dup_x or mutated old subtree", step)
						}
					}
				}
				var pruned KeySet
				tr.PruneOpen(&open, &pruned, nil, false)
				open = pruned
				tr.PrepareOrder(sortOrder, nil, cmp)
				if tr.LastOrderIncremental() && tr.Node(req.ID) != nil {
					vp.ApplyBranch(tr, &open, req.ID)
				} else {
					vp.Rebuild(tr, &open)
				}
				verifyCheckOracle(t, tr, step+":ReceiveChildren")
				verifyOrderAndProjectionOracle(t, tr, &open, &vp, sortOrder, cmp, step+":ReceiveChildren")
			case 5: // Change SortOrder
				cols := []string{"", "label", "id"}
				sortOrder = SortOrder{
					Column:     cols[int(arg)%len(cols)],
					Descending: arg&4 != 0,
				}
				tr.PrepareOrder(sortOrder, nil, cmp)
				vp.Rebuild(tr, &open)
				verifyOrderAndProjectionOracle(t, tr, &open, &vp, sortOrder, cmp, step+":Sort")
			case 6: // StampKeys with pinned protection
				if len(curIDs) == 0 {
					continue
				}
				pinned := vp.Keys()
				pinnedCopy := slices.Clone(pinned)
				target := RowKey(curIDs[int(arg)%len(curIDs)])
				vp.StampKeys(tr, "v"+strconv.Itoa(i)+"\x00", func(yield func(Key) bool) {
					yield(target)
				}, true)
				if !slices.Equal(pinned, pinnedCopy) {
					t.Fatalf("%s: StampKeys(needsCopy=true) mutated pinned Keys", step)
				}
				verifyOrderAndProjectionOracle(t, tr, &open, &vp, sortOrder, cmp, step+":StampKeys")
			case 7: // ReplaceRows preserving surviving checks + stale pre-replace request rejection
				var staleReq Request
				hasStale := len(pendingReqs) > 0
				if hasStale {
					staleReq = pendingReqs[0]
				}
				nextRows := buildFuzzRows(replData, "a_", 28)
				if err := tr.ReplaceRows(rowSlice(nextRows)); err != nil {
					t.Fatalf("%s: ReplaceRows failed: %v", step, err)
				}
				pendingReqs = nil
				if hasStale {
					if adopted, sErr := tr.ReceiveChildren(staleReq, rowSlice([]row{{ID: "stale_child"}}), nil); adopted || !errors.Is(sErr, ErrStaleRequest) {
						t.Fatalf("%s: pre-ReplaceRows request = (%v, %v), want (false, ErrStaleRequest)", step, adopted, sErr)
					}
					if tr.Node("stale_child") != nil {
						t.Fatalf("%s: stale request inserted child after ReplaceRows", step)
					}
				}
				var pruned KeySet
				tr.PruneOpen(&open, &pruned, nil, false)
				open = pruned
				tr.PrepareOrder(sortOrder, nil, cmp)
				vp.Rebuild(tr, &open)
				verifyCheckOracle(t, tr, step+":ReplaceRows")
				verifyOrderAndProjectionOracle(t, tr, &open, &vp, sortOrder, cmp, step+":ReplaceRows")
			case 8: // InvalidateOrder + PrepareOrder
				tr.InvalidateOrder()
				if !tr.OrderAllDirty() {
					t.Fatalf("%s: InvalidateOrder did not mark OrderAllDirty", step)
				}
				tr.PrepareOrder(sortOrder, nil, cmp)
				vp.Rebuild(tr, &open)
				verifyOrderAndProjectionOracle(t, tr, &open, &vp, sortOrder, cmp, step+":InvalidateOrder")
			case 9: // Close on rare trigger & verify read-only stability
				if arg == 0 {
					tr.Close()
					if tr.SetAllChecked(true) {
						t.Fatalf("%s: SetAllChecked succeeded after Close", step)
					}
					if err := tr.ReplaceRows(rowSlice(rows)); err != ErrClosed {
						t.Fatalf("%s: ReplaceRows after Close returned %v want ErrClosed", step, err)
					}
					verifyCheckOracle(t, tr, step+":Close")
					return
				}
			}
		}
	})
}
