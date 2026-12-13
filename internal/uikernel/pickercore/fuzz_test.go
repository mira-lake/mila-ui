package pickercore

import (
	"slices"
	"strconv"
	"strings"
	"testing"
	"unicode/utf8"
)

func FuzzOptionIndexingAndSummary(f *testing.F) {
	f.Add([]byte{0, 1, 2, 1, 0, 3, 4, 5, 6, 7, 8, 9, 10, 11}, uint8(3))
	f.Add([]byte{255, 0, 128, 64, 32, 16, 8, 4, 2, 1}, uint8(12))
	f.Add([]byte{}, uint8(0))

	f.Fuzz(func(t *testing.T, data []byte, selCount uint8) {
		n := len(data)
		if n > 300 {
			n = 300
		}
		opts := make(OptionSlice, n)
		for i := range n {
			b := data[i]
			id := ""
			if b%7 != 0 {
				id = "id-" + strconv.Itoa(int(b%19))
			}
			group := ""
			if b%3 != 0 {
				group = "G-" + strconv.Itoa(int((b/3)%4))
			}
			label := ""
			if b%5 != 0 {
				label = "Label " + strconv.Itoa(int(b))
			}
			opts[i] = Option{
				ID:       id,
				Label:    label,
				Group:    group,
				Disabled: b&1 == 1,
			}
		}

		missing := map[string]string{"id-0": "Missing Zero", "absent": "Archived", "": "Empty Selection"}
		var scratch IndexScratch
		index := IndexOptions(opts)
		unique := index.UniqueIndices(&scratch)

		// Verify uniqueness, non-empty IDs, and first-occurrence order.
		seen := make(map[string]bool, len(unique))
		prevIdx := -1
		for _, idx := range unique {
			if idx <= prevIdx || idx >= len(opts) {
				t.Fatalf("non-monotonic unique index %d after %d", idx, prevIdx)
			}
			prevIdx = idx
			id := opts[idx].ID
			if id == "" || seen[id] {
				t.Fatalf("invalid or duplicate unique ID %q", id)
			}
			seen[id] = true
			if FirstOptionIndex(opts, id) != idx {
				t.Fatalf("unique index %d != FirstOptionIndex %d for %q", idx, FirstOptionIndex(opts, id), id)
			}
		}

		// Build selected IDs (including duplicates, empty, missing, disabled).
		k := int(selCount) % 24
		ids := make([]string, 0, k)
		for i := range k {
			if len(data) > 0 {
				b := data[i%len(data)]
				switch b % 5 {
				case 0:
					ids = append(ids, "absent")
				case 1:
					ids = append(ids, "")
				default:
					ids = append(ids, "id-"+strconv.Itoa(int(b%19)))
				}
			} else {
				ids = append(ids, "absent")
			}
		}

		// Search the original options independently of the index under test.
		text, items := index.Summary(ids, missing, true, true)
		var wantVisible []string
		wantParts := make([]string, len(ids))
		for i, id := range ids {
			fi := FirstOptionIndex(opts, id)
			lbl := ""
			if id == "" {
				fi = -1
			} else if fi >= 0 {
				lbl = opts[fi].Label
			}
			wantParts[i] = ResolveLabel(id, fi >= 0, lbl, missing)
			if wantParts[i] != "" {
				wantVisible = append(wantVisible, id)
			}
		}
		if text != strings.Join(wantParts, ", ") || !slices.Equal(items, wantVisible) {
			t.Fatalf("summary mismatch: got %q (%d), want %q", text, len(items), strings.Join(wantParts, ", "))
		}

		unavail := index.UnavailableSelected(ids, &scratch)
		unavailSeen := make(map[string]bool, len(unavail))
		for _, u := range unavail {
			if unavailSeen[u] {
				t.Fatalf("duplicate unavailable ID %q", u)
			}
			unavailSeen[u] = true
			if fi := FirstOptionIndex(opts, u); u != "" && fi >= 0 && !opts[fi].Disabled {
				t.Fatalf("enabled addressable option %q emitted in unavailable list", u)
			}
		}

		// Verify GroupTracker never emits empty headings or adjacent duplicates.
		var groups GroupTracker
		prevHeading := ""
		prevGroup := ""
		for _, idx := range unique {
			g := opts[idx].Group
			heading, emitted := groups.Heading(g)
			if emitted {
				if heading == "" || heading != g || (g == prevGroup && heading == prevHeading) {
					t.Fatalf("invalid emitted heading %q for group %q (prevGroup=%q)", heading, g, prevGroup)
				}
				prevHeading = heading
			}
			prevGroup = g
		}

		// Verify NavigateHighlight never lands on a disabled option.
		pos := -1
		for _, action := range []NavAction{NavFirst, NavNext, NavPageDown, NavLast, NavPrev, NavPageUp} {
			pos = NavigateHighlight(opts, unique, pos, action, 3)
			if pos >= 0 {
				if pos >= len(unique) || opts[unique[pos]].Disabled {
					t.Fatalf("NavigateHighlight landed on invalid index %d", pos)
				}
			}
		}
	})
}

func FuzzUnicodeQueryMatchingAndSpans(f *testing.F) {
	f.Add("beta", "id-1", "Beta Pro", "Group", "Desc", "Large")
	f.Add("İNDEX", "idx", "index", "", "Türkçe İ", "")
	f.Add("中文", "zh-1", "中文搜索", "区域", "多语言", "v2")
	f.Add("  a b ", "a", "b", "c", "d", "e")
	f.Add("\xff\xfe", "bad\xff", "val\xfe", "", "", "")

	f.Fuzz(func(t *testing.T, rawQuery, id, label, group, desc, meta string) {
		var cache QueryCache
		q := cache.Compile(rawQuery)
		qDirect := CompileQuery(rawQuery)
		if q.Empty() != qDirect.Empty() || !slices.Equal(q.runes, qDirect.runes) {
			t.Fatalf("QueryCache diverged from CompileQuery for %q", rawQuery)
		}
		opt := Option{ID: id, Label: label, Group: group, Description: desc, Meta: meta}

		// Streamed MatchOption must exactly match concatenated text oracle.
		joined := id + " " + label + " " + group + " " + desc
		if meta != "" {
			joined += " " + meta
		}
		gotOpt := q.MatchOption(opt)
		gotJoined := q.matchText(joined)
		if gotOpt != gotJoined {
			t.Fatalf("MatchOption(%q)=%v != matchText(%q)=%v for query %q", opt.ID, gotOpt, joined, gotJoined, rawQuery)
		}

		// HighlightSpans invariants on label.
		spans := q.HighlightSpans(label, nil)
		if label == "" {
			if len(spans) != 0 {
				t.Fatalf("non-empty spans on empty label: %+v", spans)
			}
			return
		}
		cursor := 0
		anyMatched := false
		for i, sp := range spans {
			if sp.Start != cursor || sp.End <= sp.Start || sp.End > len(label) {
				t.Fatalf("invalid span[%d]=%+v for len=%d", i, sp, len(label))
			}
			if i > 0 && spans[i-1].Matched == sp.Matched {
				t.Fatalf("adjacent spans with same Matched state: %+v", spans)
			}
			if utf8.ValidString(label) && !utf8.ValidString(label[sp.Start:sp.End]) {
				t.Fatalf("span[%d]=%+v broke valid UTF-8 string", i, sp)
			}
			if sp.Matched {
				anyMatched = true
			}
			cursor = sp.End
		}
		if cursor != len(label) {
			t.Fatalf("spans ended at %d != len(%d)", cursor, len(label))
		}
		wantMatched := !q.Empty() && q.matchText(label)
		if anyMatched != wantMatched {
			t.Fatalf("anyMatched=%v != wantMatched=%v for query=%q label=%q", anyMatched, wantMatched, rawQuery, label)
		}
	})
}

func FuzzTreeCyclicDeepAndRollup(f *testing.F) {
	f.Add([]byte{1, 2, 3, 4, 5, 6, 7, 8}, true)
	f.Add([]byte{0, 128, 65, 193, 2, 130, 66, 194}, false)
	f.Add([]byte{255, 255, 255, 255}, true)

	f.Fuzz(func(t *testing.T, data []byte, cascade bool) {
		n := len(data)
		if n > 80 {
			n = 80
		}
		var roots []testTreeNode
		for i := range n {
			b := data[i]
			id := ""
			if b%9 != 0 {
				id = "n-" + strconv.Itoa(int(b%17))
			}
			node := testTreeNode{
				ID:          id,
				Label:       "Node " + strconv.Itoa(int(b)),
				Description: "D" + strconv.Itoa(i),
				Selectable:  b&2 != 0,
				Disabled:    b&4 != 0,
			}
			if len(roots) == 0 || b&8 == 0 {
				roots = append(roots, node)
			} else {
				dst := &roots[len(roots)-1]
				for depth := 0; depth < 6 && len(dst.Children) > 0 && b&16 != 0; depth++ {
					dst = &dst.Children[len(dst.Children)-1]
				}
				dst.Children = append(dst.Children, node)
			}
		}
		// Inject an explicit cyclic slice reference when triggered by fuzz byte.
		if len(roots) > 0 && len(data) > 0 && data[0]&32 != 0 {
			roots[0].Children = append(roots[0].Children, roots[0])
			roots[0].Children = roots
		}

		var idx TreeIndex
		BuildTreeIndex(&idx, roots, inspectTestTree, nil)

		// Verify structural invariants of TreeIndex.
		for i := range idx.Nodes {
			node := &idx.Nodes[i]
			if node.ID == "" {
				t.Fatal("empty ID retained in TreeIndex")
			}
			if idx.ByID[node.ID] != i {
				t.Fatalf("ByID[%q]=%d != %d", node.ID, idx.ByID[node.ID], i)
			}
			if node.SubtreeEnd <= i || node.SubtreeEnd > len(idx.Nodes) {
				t.Fatalf("invalid SubtreeEnd %d for index %d (len=%d)", node.SubtreeEnd, i, len(idx.Nodes))
			}
			if node.Parent >= 0 {
				if node.Parent >= i {
					t.Fatalf("parent %d >= child %d", node.Parent, i)
				}
				if idx.Nodes[node.Parent].Blocked && !node.Blocked {
					t.Fatalf("child %d did not inherit Blocked from parent %d", i, node.Parent)
				}
			}
			if node.HasChildren != (node.FirstChild >= 0) {
				t.Fatalf("HasChildren mismatch at %d", i)
			}
		}

		// Verify FindRawTreeLabel terminates on potentially cyclic raw tree.
		_, _ = FindRawTreeLabel(roots, "absent-id", nil, inspectTestTree)

		// Build initial unique selection including an out-of-tree ID.
		sel := []string{"external-keep"}
		for i := range idx.Nodes {
			if i%3 == 0 {
				sel = append(sel, idx.Nodes[i].ID)
			}
		}

		counts := idx.ComputeCounts(sel, cascade)
		if len(counts) != len(idx.Nodes) {
			t.Fatalf("len(counts)=%d != len(Nodes)=%d", len(counts), len(idx.Nodes))
		}
		for i, c := range counts {
			if c.Checked < 0 || c.Total < 0 || c.Checked > c.Total {
				t.Fatalf("invalid counts[%d] = %+v", i, c)
			}
			if idx.Nodes[i].Blocked && c.Total != 0 {
				t.Fatalf("blocked node %d reported total=%d", i, c.Total)
			}
		}

		// Verify LookupLiveTreeNode and ToggleLiveTree agree with TreeIndex.
		for i := range min(len(idx.Nodes), 10) {
			node := &idx.Nodes[i]
			info := LookupLiveTreeNode(roots, node.ID, inspectTestTree)
			if !info.Found || info.Blocked != node.Blocked || info.Selectable != node.Selectable || info.HasChildren != node.HasChildren {
				t.Fatalf("LookupLiveTreeNode(%q) = %+v != indexed %+v", node.ID, info, node)
			}
			next, ch := ToggleLiveTree(roots, slices.Clone(sel), node.ID, cascade, inspectTestTree)
			if node.Blocked && ch {
				t.Fatalf("blocked node %q toggled", node.ID)
			}
			if !node.Blocked && (counts[i].Total > 0) != ch {
				t.Fatalf("ToggleLiveTree(%q) changed=%v != (Total=%d > 0)", node.ID, ch, counts[i].Total)
			}
			if !slices.Contains(next, "external-keep") {
				t.Fatal("ToggleLiveTree dropped external ID")
			}
		}

		// Verify ResolveFocus returns "" or an enabled visible node.
		expanded := make(map[string]bool, len(idx.Nodes))
		for i := range idx.Nodes {
			if i%2 == 0 {
				expanded[idx.Nodes[i].ID] = true
			}
		}
		target, _ := idx.ResolveFocus(func(id string) bool { return expanded[id] }, "n-1", "n-2")
		if target != "" {
			ti, ok := idx.ByID[target]
			if !ok || idx.Nodes[ti].Blocked {
				t.Fatalf("ResolveFocus returned invalid or blocked target %q", target)
			}
		}
	})
}

func FuzzComboSubmitAndClearSequences(f *testing.F) {
	f.Add([]byte{0, 1, 1, 2, 2, 3, 3, 4, 4, 5, 5, 6, 6, 7, 7, 8, 8, 9}, "alpha")
	f.Add([]byte{3, 9, 1, 0, 5, 7, 2, 4, 6, 1, 7, 2, 8, 3}, "Be")

	f.Fuzz(func(t *testing.T, ops []byte, seedQuery string) {
		opts := OptionSlice{
			{ID: "alpha", Label: "Alpha"},
			{ID: "locked", Label: "Locked", Disabled: true},
			{ID: "beta", Label: "Beta"},
			{ID: "gamma", Label: "Gamma"},
		}
		unique := []int{0, 1, 2, 3}
		var st ComboState
		query := seedQuery
		open := true

		// Consume independent (op, flags) byte pairs so operation selection and
		// boolean flag bits are decoupled.
		for i := 0; i+1 < len(ops) && i < 256; i += 2 {
			op := ops[i]
			flags := ops[i+1]
			keepOpen := flags&1 != 0
			composing := flags&2 != 0
			switch op % 9 {
			case 0:
				st.HandleEnterKey(composing, query+"x", query, keepOpen, open)
			case 1:
				st.HandleEnterKey(composing, query, query, keepOpen, open)
			case 2:
				delta := 1
				if flags&4 != 0 {
					delta = -1
				}
				st.RecordPinnedArrow(keepOpen, open, composing, delta)
			case 3:
				nativeChosen := flags&8 != 0
				submitted := flags&16 != 0
				dec := st.BeginFrame(query, open, query != "", nativeChosen, submitted)
				if dec.Reopen {
					open = true
				}
				steps := st.TakePinnedStep()
				st.SyncPin(opts, unique, query != "", true, true, float32(i*5), 0, steps)
				if pid := st.PinnedID(); pid != "" {
					if IndexByEnabledID(opts, unique, pid) < 0 {
						t.Fatalf("SyncPin left invalid pinned ID %q", pid)
					}
				}
				res := ResolveComboSubmit(dec.Mode, st.PinnedID(), "alpha", "beta", nativeChosen, query != "", keepOpen)
				if res.ShouldClose {
					open = false
				}
			case 4:
				st.PinAfterToggle(opts[int(flags)%len(opts)].ID, flags&4 != 0, float32(i), float32(i))
			case 5:
				query = ""
				st.ClearPin()
			case 6:
				query = seedQuery
			case 7:
				id := opts[int(flags)%len(opts)].ID
				st.SetConfirmed(id)
				got, ok := st.TakeConfirmed()
				if !ok || got != id {
					t.Fatalf("SetConfirmed/TakeConfirmed mismatch: got %q %v, want %q true", got, ok, id)
				}
			case 8:
				st.SetConfirmed("alpha")
				st.Reset()
				if got, ok := st.TakeConfirmed(); ok || got != "" {
					t.Fatalf("confirmed %q survived Reset", got)
				}
				if st.PinnedID() != "" {
					t.Fatalf("pinnedID %q survived Reset", st.PinnedID())
				}
			}
		}
	})
}

func FuzzPopupSearchSyncAndNavigation(f *testing.F) {
	f.Add([]byte{0, 1, 1, 2, 2, 3, 3, 4, 4, 5, 5, 6, 6, 7, 7, 0}, "a")
	f.Add([]byte{0, 0, 7, 1, 7, 2, 7, 4, 4, 3, 1, 0, 7, 0}, "locked")

	f.Fuzz(func(t *testing.T, ops []byte, qSeed string) {
		opts := OptionSlice{
			{ID: "a", Label: "Alpha", Group: "G1"},
			{ID: "locked", Label: "Locked", Group: "G1", Disabled: true},
			{ID: "b", Label: "Beta", Group: "G2"},
			{ID: "c", Label: "Gamma", Group: "G2"},
		}
		var scratch IndexScratch
		index := IndexOptions(opts)
		unique := index.UniqueIndices(&scratch)
		var st PopupSearchState
		query := ""
		hadFocus := false

		// Consume independent (op, flags) byte pairs so op selection and
		// focus/press/action flags vary independently.
		for i := 0; i+1 < len(ops) && i < 256; i += 2 {
			op := ops[i]
			flags := ops[i+1]
			switch op % 8 {
			case 0:
				st.Open(opts, unique, opts[int(flags)%len(opts)].ID, query, flags&1 != 0, float32(i), 0)
			case 1:
				st.Close()
				hadFocus = false
				query = ""
				if st.IsOpen() || st.ActiveID() != "" {
					t.Fatal("Close left open or active state")
				}
			case 2:
				query = qSeed
			case 3:
				query = ""
				st.ResetAfterClearQuery(opts, unique)
			case 4:
				st.TrackPointer(flags&1 != 0, flags&2 != 0, float32(i*2), float32(flags))
				if st.IsOpen() {
					filtered := FilterOptions(opts, unique, CompileQuery(query), &scratch)
					hl := st.SyncFilter(opts, filtered, query)
					action := NavAction(flags % 6)
					hl = st.Step(opts, filtered, hl, action, 2)
					if aid := st.ActiveID(); aid != "" {
						if IndexByEnabledID(opts, filtered, aid) < 0 {
							t.Fatalf("activeID %q not enabled in filtered=%v (hl=%d)", aid, filtered, hl)
						}
					}
				}
			case 5:
				if st.IsOpen() {
					st.ConfirmMulti("b")
					query = ""
				}
			case 6:
				st.Hover("c")
			case 7:
				hadFocus = flags&1 != 0
				popupFocus := flags&2 != 0
				framePressed := flags&4 != 0
				st.SetHadPopupFocus(hadFocus)
				got := st.ShouldDismissOnBlur(popupFocus, framePressed)
				want := hadFocus && !popupFocus && !framePressed
				if got != want {
					t.Fatalf("ShouldDismissOnBlur(had=%v popup=%v pressed=%v) = %v, want %v", hadFocus, popupFocus, framePressed, got, want)
				}
			}
		}
	})
}
