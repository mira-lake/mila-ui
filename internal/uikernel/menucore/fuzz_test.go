package menucore

import (
	"math"
	"slices"
	"strings"
	"testing"
)

// FuzzIdentityDisambiguation tests OccurrenceTracker, EncodeWidgetKey,
// ActionItemKey, and FindOccurrenceIndex against an independent counting map
// oracle across arbitrary empty, duplicate, NUL-prefixed, and colon-heavy IDs.
func FuzzIdentityDisambiguation(f *testing.F) {
	f.Add([]byte{0, 1, 2, 0, 1, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17}, "obj:1")
	f.Add([]byte{0, 0, 0, 0, 1, 1, 2, 2}, "")
	f.Add([]byte{}, "cancel")

	vocab := []string{"", "a", "b", "dup", "\x00", "\x001:a", "\x001:", "1:a", "a:1", "am-cancel", "cancel-confirmation", "x", "y", "z", "p", "q", "r", "s", "t", "u"}

	f.Fuzz(func(t *testing.T, data []byte, objectID string) {
		n := min(len(data), 300)
		ids := make([]string, n)
		for i := range n {
			b := data[i]
			if int(b) < len(vocab) {
				ids[i] = vocab[b]
			} else {
				ids[i] = string([]byte{b, byte(i)})
			}
		}

		// Independent oracle.
		oracleCounts := make(map[string]int, n)
		wantKeys := make([]IdentityKey, n)
		for i, id := range ids {
			oracleCounts[id]++
			wantKeys[i] = IdentityKey{ID: id, Occurrence: oracleCounts[id]}
		}

		var tracker OccurrenceTracker
		widgetSeen := make(map[string]int, n)
		actionSeen := make(map[string]int, n)
		idAt := func(i int) string { return ids[i] }

		for i, id := range ids {
			got := tracker.Next(id)
			if got != wantKeys[i] || !got.Valid() {
				t.Fatalf("idx %d: tracker.Next(%q) = %+v, want %+v", i, id, got, wantKeys[i])
			}
			wk := EncodeWidgetKey(got)
			if prev, dup := widgetSeen[wk]; dup {
				t.Fatalf("EncodeWidgetKey collision between %d (%+v) and %d (%+v): %q", prev, wantKeys[prev], i, got, wk)
			}
			widgetSeen[wk] = i

			ak := ActionItemKey(objectID, got)
			if ak == "am-cancel" {
				t.Fatalf("ActionItemKey collided with am-cancel for (%q, %+v)", objectID, got)
			}
			if prev, dup := actionSeen[ak]; dup {
				t.Fatalf("ActionItemKey collision between %d and %d: %q", prev, i, ak)
			}
			actionSeen[ak] = i

			if resolved := FindOccurrenceIndex(len(ids), got, idAt); resolved != i {
				t.Fatalf("FindOccurrenceIndex(%+v) = %d, want %d", got, resolved, i)
			}
		}

		// After Reset, running the same sequence again must match identically.
		tracker.Reset()
		for i, id := range ids {
			if got := tracker.Next(id); got != wantKeys[i] {
				t.Fatalf("post-Reset idx %d: got %+v, want %+v", i, got, wantKeys[i])
			}
		}
	})
}

// FuzzSubmenuSearchAndFilter compares SearchScratch + FilterGroups against an
// independent reference recursive DFS oracle and verifies exact EntryPath
// target-pointer round-trip resolution and scratch reuse equivalence.
func FuzzSubmenuSearchAndFilter(f *testing.F) {
	f.Add([]byte{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}, "core")
	f.Add([]byte{0, 128, 64, 32, 16, 8, 4, 2, 1}, "É")
	f.Add([]byte{255, 254, 253, 0, 1, 2}, "  ")

	type fEntry struct {
		meta     SearchEntryMeta
		children []struct {
			id    string
			items []fEntry
		}
	}
	type fGroup = struct {
		id    string
		items []fEntry
	}

	labels := []string{"", "Core", "Workspace", "Éclair", "Filter", "Status", "Agent", "Ask", "中文"}

	f.Fuzz(func(t *testing.T, data []byte, query string) {
		pos := 0
		nextByte := func() byte {
			if len(data) == 0 {
				return 0
			}
			b := data[pos%len(data)]
			pos++
			return b
		}
		var buildGroups func(depth int) []fGroup
		buildGroups = func(depth int) []fGroup {
			if depth > 3 {
				return nil
			}
			gc := int(nextByte()%3) + 1
			gs := make([]fGroup, gc)
			for gi := range gc {
				gb := nextByte()
				gid := ""
				if gb%3 != 0 {
					gid = "g" + string('a'+gb%4)
				}
				ic := int(nextByte() % 4)
				items := make([]fEntry, ic)
				for ii := range ic {
					eb := nextByte()
					id := ""
					if eb%3 != 0 {
						id = "e" + string('a'+eb%4)
					}
					lbl := labels[int(eb)%len(labels)]
					val := labels[int(nextByte())%len(labels)]
					desc := labels[int(nextByte())%len(labels)]
					dis := eb&0x40 != 0
					var ch []fGroup
					if depth < 3 && eb&0x80 != 0 {
						ch = buildGroups(depth + 1)
					}
					items[ii] = fEntry{
						meta: SearchEntryMeta{
							ID: id, Label: lbl, Value: val, Description: desc,
							Disabled: dis, HasChildren: len(ch) > 0,
						},
						children: ch,
					}
				}
				gs[gi] = fGroup{id: gid, items: items}
			}
			return gs
		}

		root := buildGroups(0)
		q := strings.ToLower(strings.TrimSpace(query))

		// Independent DFS reference oracle recording exact target item pointers.
		type oracleHit struct {
			target   *fEntry
			id       string
			disabled bool
			category string
			promoted bool
		}
		var want []oracleHit
		refMatch := func(m SearchEntryMeta) bool {
			return strings.Contains(strings.ToLower(m.Label), q) ||
				strings.Contains(strings.ToLower(m.Value), q) ||
				strings.Contains(strings.ToLower(m.Description), q)
		}
		var walkLeaves func(gs []fGroup, cat string, ancDis bool)
		walkLeaves = func(gs []fGroup, cat string, ancDis bool) {
			for gi := range gs {
				for ii := range gs[gi].items {
					e := &gs[gi].items[ii]
					dis := ancDis || e.meta.Disabled
					if len(e.children) > 0 {
						nc := cat
						if e.meta.Label != "" {
							nc = e.meta.Label
						}
						walkLeaves(e.children, nc, dis)
						continue
					}
					if refMatch(e.meta) {
						want = append(want, oracleHit{target: e, id: e.meta.ID, disabled: dis, category: cat, promoted: true})
					}
				}
			}
		}
		if q != "" {
			for gi := range root {
				for ii := range root[gi].items {
					e := &root[gi].items[ii]
					if refMatch(e.meta) {
						want = append(want, oracleHit{target: e, id: e.meta.ID, disabled: e.meta.Disabled, promoted: false})
					}
					if len(e.children) > 0 {
						walkLeaves(e.children, e.meta.Label, e.meta.Disabled)
					}
				}
			}
		}

		var scratch SearchScratch
		run := func(sc *SearchScratch) ([]oracleHit, []FilteredEntry) {
			levels := [][]fGroup{root}
			fg := FilterGroups(
				sc, query,
				func(lvl int) int { return len(levels[lvl]) },
				func(lvl, gi int) (string, int) { return levels[lvl][gi].id, len(levels[lvl][gi].items) },
				func(lvl, gi, ii int) SearchEntryMeta { return levels[lvl][gi].items[ii].meta },
				func(lvl int) any {
					gs := levels[lvl]
					if len(gs) == 0 {
						return nil
					}
					return &gs[0]
				},
				func(lvl, gi, ii int, _ PathStep) (int, bool) {
					ch := levels[lvl][gi].items[ii].children
					if len(ch) == 0 {
						return 0, false
					}
					idx := len(levels)
					levels = append(levels, ch)
					return idx, true
				},
			)
			var hits []oracleHit
			var entries []FilteredEntry
			for _, g := range fg {
				for _, fe := range sc.Items(g) {
					ent := &levels[fe.LevelIdx][fe.GroupIdx].items[fe.ItemIdx]
					dis := ent.meta.Disabled
					if fe.Promoted {
						dis = fe.AncestorDisabled
					}
					hits = append(hits, oracleHit{target: ent, id: ent.meta.ID, disabled: dis, category: fe.Category, promoted: fe.Promoted})
					entries = append(entries, fe)
				}
			}
			return hits, entries
		}

		// Run twice on the same scratch to ensure Reset/reuse invariance.
		got1, entries := run(&scratch)
		if !slices.Equal(got1, want) {
			t.Fatalf("FilterGroups mismatch for query=%q:\ngot:  %+v\nwant: %+v", query, got1, want)
		}
		for idx, fe := range entries {
			cloned := CloneEntryPath(fe.Path)
			resolved, ancDis := ResolveEntryPath(
				root, cloned,
				func(g *fGroup) string { return g.id },
				func(g *fGroup) []fEntry { return g.items },
				func(e *fEntry) string { return e.meta.ID },
				func(e *fEntry) bool { return e.meta.Disabled },
				func(e *fEntry) []fGroup { return e.children },
			)
			if resolved != want[idx].target {
				t.Fatalf("idx %d: ResolveEntryPath resolved %p, want exact target %p for path %+v", idx, resolved, want[idx].target, cloned)
			}
			if fe.Promoted && (ancDis || resolved.meta.Disabled) != fe.AncestorDisabled {
				t.Fatalf("ancestor disabled mismatch: got %v, want %v", ancDis || resolved.meta.Disabled, fe.AncestorDisabled)
			}
		}
		got2, _ := run(&scratch)
		if !slices.Equal(got2, want) {
			t.Fatalf("reused scratch mismatch: %+v != %+v", got2, want)
		}
	})
}

// FuzzPopupPlacementAndGeometry fuzzes viewport dimensions, trigger bounds,
// placement/anchors, and non-finite/extreme/zero float32 values to guarantee
// finite, non-negative, viewport-bounded geometry, saturation, and flip-invariant AnchorMemory.
func FuzzPopupPlacementAndGeometry(f *testing.F) {
	f.Add(float32(640), float32(480), float32(20), float32(40), float32(100), float32(32), float32(280), float32(0), float32(360), uint8(0), true)
	f.Add(float32(0), float32(0), float32(0), float32(0), float32(0), float32(0), float32(math.NaN()), float32(math.Inf(1)), float32(math.Inf(-1)), uint8(4), true)
	f.Add(float32(math.NaN()), float32(math.Inf(1)), float32(math.NaN()), float32(-50), float32(math.MaxFloat32), float32(10), float32(-10), float32(500), float32(math.NaN()), uint8(2), false)
	f.Add(float32(math.MaxFloat32), float32(math.MaxFloat32), float32(-math.MaxFloat32), float32(-math.MaxFloat32), float32(math.MaxFloat32), float32(math.MaxFloat32), float32(math.MaxFloat32), float32(math.MaxFloat32), float32(math.MaxFloat32), uint8(4), true)
	f.Add(float32(math.MaxFloat32), float32(400), float32(0), float32(180), float32(40), float32(32), float32(math.MaxFloat32), float32(math.MaxFloat32), float32(0), uint8(5), true)

	f.Fuzz(func(t *testing.T, vw, vh, rx, ry, rw, rh, width, minFloor, reqH float32, pByte uint8, nested bool) {
		p := Placement(pByte % 6)
		r := Rect{X: rx, Y: ry, W: rw, H: rh}

		checkFiniteNonNeg := func(name string, v float32) {
			if math.IsNaN(float64(v)) || math.IsInf(float64(v), 0) || v < 0 {
				t.Fatalf("%s = %v (must be finite >= 0)", name, v)
			}
		}

		maxVW := max(float32(0), nonNegFinite(vw)-24)
		maxVH := max(float32(0), nonNegFinite(vh)-24)

		pw := PanelWidthWithFloor(vw, width, minFloor, nested)
		checkFiniteNonNeg("PanelWidthWithFloor", pw)
		if pw > maxVW+1e-4 {
			t.Fatalf("PanelWidthWithFloor=%v exceeded viewport budget %v", pw, maxVW)
		}

		minW, maxW := StylePanelWidthLimits(vw)
		checkFiniteNonNeg("StylePanelWidthLimits.minW", minW)
		checkFiniteNonNeg("StylePanelWidthLimits.maxW", maxW)
		if minW > maxW {
			t.Fatalf("minW %v > maxW %v", minW, maxW)
		}

		cw, cMinW, cMaxH := ClampPopupBounds(vw, vh, width, reqH)
		checkFiniteNonNeg("ClampPopupBounds.w", cw)
		checkFiniteNonNeg("ClampPopupBounds.minW", cMinW)
		checkFiniteNonNeg("ClampPopupBounds.maxH", cMaxH)
		if cw > maxVW+1e-4 || cMinW > cw+1e-4 || cMaxH > maxVH+1e-4 {
			t.Fatalf("ClampPopupBounds out of budget: (%v,%v,%v) vs (%v,%v)", cw, cMinW, cMaxH, maxVW, maxVH)
		}

		mh := PopupMaxHeight(vh, r, nested, p, reqH)
		checkFiniteNonNeg("PopupMaxHeight", mh)
		if mh > maxVH+1e-4 {
			t.Fatalf("PopupMaxHeight=%v exceeded viewport budget %v", mh, maxVH)
		}

		spec := MenuAttachment(p, width)
		checkFiniteNonNeg("MenuAttachment.Top", spec.Margins.Top)
		checkFiniteNonNeg("MenuAttachment.Bottom", spec.Margins.Bottom)
		checkFiniteNonNeg("MenuAttachment.Start", spec.Margins.Start)
		checkFiniteNonNeg("MenuAttachment.End", spec.Margins.End)

		sub := SubmenuAttachment(width, minFloor)
		checkFiniteNonNeg("SubmenuAttachment.Start", sub.Margins.Start)

		// PopupTrack must stabilize on identical repeated inputs (including NaN/Inf).
		var track PopupTrack
		_ = track.Update(vw, vh, r)
		if track.Update(vw, vh, r) {
			t.Fatalf("PopupTrack failed to stabilize on repeated input (%v,%v,%+v)", vw, vh, r)
		}

		// AnchorMemory must stay invariant across a vertical native flip.
		var mem AnchorMemory
		askedAt, askedSelf := AnchorBottomStart, AnchorTopStart
		if pByte&1 != 0 {
			askedAt, askedSelf = AnchorTopStart, AnchorBottomStart
		}
		a1, s1 := mem.Resolve(askedAt, askedSelf)
		if a1 != askedAt || s1 != askedSelf {
			t.Fatalf("initial AnchorMemory resolve altered anchors")
		}
		mem.RecordPlaced(askedSelf, askedAt)
		a2, s2 := mem.Resolve(askedSelf, askedAt)
		if a2 != askedAt || s2 != askedSelf {
			t.Fatalf("AnchorMemory did not preserve asked anchors across flip")
		}

		// ActionMenu height & lateral attach-after oracle.
		amH := ActionMenuMaxHeight(vh, reqH)
		checkFiniteNonNeg("ActionMenuMaxHeight", amH)
		estH := ActionMenuEstimatedHeight(pByte&1 != 0, pByte&2 != 0, pByte&4 != 0, pByte&8 != 0, pByte, int(pByte%10), int(pByte%5))
		checkFiniteNonNeg("ActionMenuEstimatedHeight", estH)

		gotAfter := ShouldAttachActionMenuAfter(vh, r, reqH, estH)
		wantAfter := false
		if isFiniteRect(r) && (r.W > 0 || r.H > 0) {
			vhClean := nonNegFinite(vh)
			maxPanel := max(float32(0), vhClean-24)
			capH := min(amH, maxPanel)
			up := saturateFloat32(float64(r.Y) - 12 - 4)
			down := saturateFloat32(float64(vhClean) - float64(r.Y) - float64(r.H) - 12 - 4)
			wantAfter = min(nonNegFinite(estH), capH) > max(up, down)
		}
		if gotAfter != wantAfter {
			t.Fatalf("ShouldAttachActionMenuAfter(%v, %+v, %v, %v) = %v, want %v", vh, r, reqH, estH, gotAfter, wantAfter)
		}
	})
}

// FuzzLayoutAndTrailingAlignment verifies monotonicity, finite saturation,
// trailing-mode slot rules, and accessible summary deduplication.
func FuzzLayoutAndTrailingAlignment(f *testing.F) {
	f.Add(float32(64), float32(32), float32(120), float32(28), float32(18), float32(24), uint16(0xFFFF), "v1", "Online", "New", "New", "Cat")
	f.Add(float32(math.NaN()), float32(math.Inf(-1)), float32(math.Inf(1)), float32(-5), float32(0), float32(0), uint16(0), "", "", "", "", "")
	f.Add(float32(math.MaxFloat32), float32(math.MaxFloat32), float32(math.MaxFloat32), float32(math.MaxFloat32), float32(math.MaxFloat32), float32(math.MaxFloat32), uint16(0xFFFF), "v1", "v2", "v3", "v4", "v5")

	f.Fuzz(func(t *testing.T, labelW, prefixW, descW, badgeTextW, valW, scW float32, flags uint16, v1, v2, v3, v4, v5 string) {
		mode := TrailingIconMode(flags % 3)
		ctrl := Control((flags >> 2) % 4)
		bm := BadgeMetrics{
			Visible:       flags&(1<<4) != 0,
			Dot:           flags&(1<<5) != 0,
			HasIcon:       flags&(1<<6) != 0,
			Subtle:        flags&(1<<7) != 0,
			Text:          v3,
			MeasuredTextW: badgeTextW,
		}
		bw := BadgeWidth(bm)
		if math.IsNaN(float64(bw)) || math.IsInf(float64(bw), 0) || bw < 0 {
			t.Fatalf("BadgeWidth invalid: %v", bw)
		}
		if bm.Visible && !bm.Dot && (bm.Text != "" || bm.HasIcon) && bw < 15 {
			t.Fatalf("non-dot visible BadgeWidth = %v < 15", bw)
		}

		in := RowWidthInput{
			MeasuredLabelW:      labelW,
			PrefixWidth:         prefixW,
			MeasuredInlineDescW: descW,
			BadgeW:              bw,
			MeasuredValueW:      valW,
			MeasuredShortcutW:   scW,
			LeadingSlot:         flags&(1<<8) != 0,
			HasAvatar:           flags&(1<<9) != 0,
			HasPrefix:           flags&(1<<10) != 0,
			HasInlineDesc:       flags&(1<<11) != 0,
			HasValue:            flags&(1<<12) != 0,
			HasShortcut:         flags&(1<<13) != 0,
			HasChildren:         flags&(1<<14) != 0,
			HasTrailingIcon:     flags&(1<<15) != 0,
			HasChecked:          flags&1 != 0,
			HasSelected:         flags&2 != 0,
			Control:             ctrl,
			TrailingMode:        mode,
		}
		w := CommandRowWidth(in)
		if math.IsNaN(float64(w)) || math.IsInf(float64(w), 0) || w < 44 {
			t.Fatalf("CommandRowWidth invalid: %v", w)
		}

		// TrailingOff without submenu must match no-trailing-icon width.
		if !in.HasChildren && in.HasTrailingIcon {
			offIn := in
			offIn.TrailingMode = TrailingOff
			noIconIn := in
			noIconIn.HasTrailingIcon = false
			if CommandRowWidth(offIn) != CommandRowWidth(noIconIn) {
				t.Fatalf("TrailingOff reserved width: %v vs %v", CommandRowWidth(offIn), CommandRowWidth(noIconIn))
			}
		}

		// AccessibleMetaSummary matches independent deduplicating join oracle.
		var parts []string
		for _, s := range []string{v1, v2, v3} {
			if s != "" {
				parts = append(parts, s)
			}
		}
		for _, s := range []string{v4, v5} {
			if s != "" && (len(parts) == 0 || parts[len(parts)-1] != s) {
				parts = append(parts, s)
			}
		}
		want := strings.Join(parts, " · ")
		if got := AccessibleMetaSummary(v1, v2, v3, v4, v5); got != want {
			t.Fatalf("AccessibleMetaSummary = %q, want %q", got, want)
		}
	})
}

// FuzzStateAndHoldColorLifecycle drives ActionState, ConfirmRepeat,
// HoverSession, SubmenuSearchState, and WCAG hold/switch/entry color resolution
// through arbitrary operation streams and verifies safety and independent WCAG contrast invariants.
func FuzzStateAndHoldColorLifecycle(f *testing.F) {
	f.Add([]byte{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15}, uint8(120), uint8(80), uint8(160), uint8(180))
	f.Add([]byte{5, 5, 3, 2, 8, 9, 1, 0, 4, 7, 6, 11}, uint8(0), uint8(0), uint8(0), uint8(255))
	f.Add([]byte{255, 128, 64, 32, 16, 8, 4, 2}, uint8(255), uint8(255), uint8(255), uint8(100))

	f.Fuzz(func(t *testing.T, ops []byte, r, g, b, a uint8) {
		var act ActionState
		var rep ConfirmRepeat
		var hov HoverSession
		var sub SubmenuSearchState
		open, ctxOpen := false, false
		objID := "obj-0"
		targetID := uint64(1)

		// Independent shadow model for SubmenuSearchState focus ownership.
		var shadowAnchor uint64
		var shadowAutoFocused bool
		var shadowReleaseToPanel bool

		for i := 0; i+1 < len(ops) && i < 200; i += 2 {
			op, arg := ops[i], ops[i+1]
			switch op % 10 {
			case 0:
				plan := act.BeginFrame(&open, &ctxOpen, objID, targetID, arg&1 != 0, arg&2 != 0, arg&4 != 0, arg&8 != 0)
				if arg&16 != 0 {
					open = !open
				}
				if arg&32 != 0 {
					ctxOpen = !ctxOpen
				}
				act.ReconcileOpen(&open, &ctxOpen, plan, arg&64 != 0)
				if open && ctxOpen {
					t.Fatal("ReconcileOpen allowed both Open and ContextOpen simultaneously")
				}
				if !open && !ctxOpen && (act.ArmedID() != "" || act.DispatchedID() != "" || act.ArmedPath().Root.Key.Valid()) {
					t.Fatalf("closed ActionState retained armed=%q dispatched=%q", act.ArmedID(), act.DispatchedID())
				}
			case 1:
				id := "act-" + string('0'+arg%3)
				needsConfirm := arg&4 != 0
				path := ActionPath{Root: ActionStep{Section: int(arg % ActionSectionCount), Key: IdentityKey{ID: id, Occurrence: 1}}}
				wasArmed := act.ArmedID()
				if rep.ConsumeRepeat(rep.BeginBuild()) {
					if act.ArmedID() != wasArmed {
						t.Fatal("suppressed repeat mutated ArmedID")
					}
					continue
				}
				res := act.Activate(id, path, needsConfirm)
				if needsConfirm && wasArmed != id {
					if res != ActionArm || act.ArmedID() != id || act.ArmedPath().Root != path.Root {
						t.Fatalf("unarmed confirmable item did not arm: res=%v armed=%q", res, act.ArmedID())
					}
				} else if res != ActionInvoke || act.ArmedID() != "" {
					t.Fatalf("expected ActionInvoke and cleared armed state: res=%v armed=%q", res, act.ArmedID())
				}
			case 2:
				rep.OnPointerUp(arg&1 != 0, arg&2 != 0, act.ArmedID() != "", int(arg%4))
			case 3:
				rep.OnPanelKeyDown(arg&1 != 0, arg&2 != 0, arg&4 != 0)
			case 4:
				act.CompleteHold(&open, &ctxOpen, "hold-id")
				if open || ctxOpen || act.ArmedID() != "" || act.ArmedPath().Root.Key.Valid() {
					t.Fatal("CompleteHold left menu open or armed")
				}
			case 5:
				if arg&1 != 0 {
					objID = "obj-" + string('0'+arg%3)
				} else {
					targetID = uint64(arg%4) + 1
				}
			case 6:
				over := hov.ApplySuppression(arg&1 != 0, arg&2 != 0, arg&4 != 0)
				if hov.Before(arg&1 != 0, over, open, arg&8 != 0, arg&16 != 0, arg&32 != 0) == HoverCheckDwell {
					hov.MarkOpened()
				}
				_ = hov.After(arg&1 != 0, open, arg&64 != 0)
			case 7:
				k := NavKey(arg % 12)
				nonShift := arg&16 != 0
				if hov.SessionActive() && !nonShift && k != KeyOther {
					if !hov.ObserveKeyDown(k, false) || hov.SessionActive() {
						t.Fatalf("HoverSession failed to yield on nav/typeahead key %v", k)
					}
				} else {
					hov.ObserveKeyDown(k, nonShift)
				}
			case 8:
				anchorID := uint64(arg % 4)
				sub.SyncAnchor(anchorID)
				if shadowAnchor != anchorID {
					shadowAnchor = anchorID
					shadowAutoFocused = false
					shadowReleaseToPanel = false
				}
				if arg&4 != 0 {
					sub.Query = "q"
				}
				nk := NavKey(arg % 12)
				modsZero := arg&8 != 0
				sub.OnPanelNavKey(nk, modsZero)
				if modsZero && (nk == KeyDown || nk == KeyUp || nk == KeyTab) {
					shadowReleaseToPanel = true
				}
				inputValid := arg&16 != 0
				inputFocused := arg&32 != 0
				anchorValid := arg&64 != 0
				anchorHovered := arg&128 != 0
				panelHovered := op&1 != 0
				gotFocus := sub.ShouldFocusInput(inputValid, inputFocused, anchorValid, anchorHovered, panelHovered)
				var wantFocus bool
				if !shadowAutoFocused {
					shadowAutoFocused = true
					shadowReleaseToPanel = false
					wantFocus = inputValid
				} else {
					wantFocus = inputValid && inputFocused && anchorValid && anchorHovered && !panelHovered && !shadowReleaseToPanel
				}
				if gotFocus != wantFocus {
					t.Fatalf("ShouldFocusInput(%v,%v,%v,%v,%v) = %v, want %v", inputValid, inputFocused, anchorValid, anchorHovered, panelHovered, gotFocus, wantFocus)
				}
			case 9:
				act.CancelArmed()
				if act.ArmedID() != "" || act.ArmedPath().Root.Key.Valid() {
					t.Fatal("CancelArmed failed")
				}
			}
		}

		// Independent WCAG 2.1 contrast & non-panic invariants for arbitrary highlight & switch travel.
		opsSRGB := testColorOps()
		pal := sampleHoldPalette(a&1 != 0, a&2 != 0, a&4 != 0)
		customBg := testRGBA{r, g, b, a}
		customFg := testRGBA{255 - r, 255 - g, 255 - b, 255}
		danger := a&8 != 0
		pbCalls := 0
		hc := ResolveHoldColors(opsSRGB, &pal, HoldColorSpec[testRGBA]{
			Danger:        danger,
			Pressed:       a&16 != 0,
			HasHighlight:  true,
			HighlightBg:   customBg,
			HighlightText: customFg,
		}, func() testRGBA {
			pbCalls++
			return testRGBA{0, 0, 0, 255}
		}, nil)
		if pal.FlatRestingSurface && !danger && pbCalls != 0 {
			t.Fatalf("plain OLED hold evaluated pureBlackFn %d times, want 0", pbCalls)
		}
		if pbCalls > 1 {
			t.Fatalf("ResolveHoldColors evaluated pureBlackFn %d times, want <= 1", pbCalls)
		}
		if hc.Edge == (testRGBA{}) {
			t.Fatalf("ResolveHoldColors returned empty edge for bg=%+v fg=%+v", customBg, customFg)
		}
		if hc.EdgeBack != (testRGBA{}) {
			if hc.Edge == hc.EdgeBack {
				t.Fatalf("dual-tone translucent edge stripes collapsed: %+v", hc.Edge)
			}
		}

		pos := float32(a) / 255
		track, thumb := ResolveSwitchColors(opsSRGB, pal.SurfaceInset, pal.SurfaceCanvas, pal.StatusInfoFill, pal.TextPrimary, pal.TextSecondary, pal.TextMuted, pal.StatusDangerOnFill, pal.SurfaceOverlay, pal.FlatRestingSurface, pos)
		backdrop := wcag21Composite(track, pal.SurfaceOverlay)
		if cr := wcag21ContrastRatio(thumb, backdrop); cr < contrastNonText-0.05 {
			t.Fatalf("ResolveSwitchColors independent WCAG contrast %.2f < 3.0 at pos=%.2f (flat=%v)", cr, pos, pal.FlatRestingSurface)
		}
	})
}
