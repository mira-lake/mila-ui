package composercore

import (
	"slices"
	"strconv"
	"strings"
	"testing"
	"unicode/utf8"
)

func FuzzOrchestrationQueueStateMachine(f *testing.F) {
	f.Add([]byte{0, 1, 0, 2, 1, 0, 2, 3, 3, 0, 4, 1, 5, 0, 6, 1, 7, 0, 8, 2, 9, 1, 10, 0, 11, 1})
	f.Add([]byte{0, 5, 0, 6, 0, 7, 5, 0, 6, 1, 8, 0, 3, 1, 4, 0, 9, 0, 12, 0, 13, 1, 14, 0})
	f.Add([]byte{0, 9, 1, 0, 0, 11, 0, 2, 0, 13, 14, 0})
	f.Add([]byte{2, 0, 0, 1, 0, 2, 3, 0, 15, 0, 16, 0})

	f.Fuzz(func(t *testing.T, ops []byte) {
		var q OrchestrationQueue

		checkInvariants := func(step int) {
			t.Helper()
			if q.Len() != len(q.Blocks) {
				t.Fatalf("step %d: Len()=%d != len(Blocks)=%d", step, q.Len(), len(q.Blocks))
			}
			// Shared unique-ID check catches collisions across blocks and messages alike.
			requireUniqueQueueIDs(t, q)

			wantTurns, wantMsgs, wantBatches := 0, 0, 0
			for i, blk := range q.Blocks {
				if q.IndexOf(blk.ID) != i {
					t.Fatalf("step %d: IndexOf(%q)=%d want %d", step, blk.ID, q.IndexOf(blk.ID), i)
				}
				switch blk.Kind {
				case TurnBlockMessage:
					wantTurns++
					wantMsgs += len(blk.Messages)
				case TurnBlockBatch:
					wantBatches++
					if blk.Batch != nil {
						bp := blk.Batch
						if bp.Total < 0 || bp.Completed < 0 || bp.Failed < 0 || bp.PendingAsk < 0 {
							t.Fatalf("step %d: negative BatchProgress %+v", step, bp)
						}
						if bp.Total > 0 && bp.Completed > bp.Total {
							t.Fatalf("step %d: Completed %d > Total %d", step, bp.Completed, bp.Total)
						}
					}
				}
				for _, lim := range []int{1, 4, 16} {
					lbl := blk.ShortLabel(lim)
					if !utf8.ValidString(lbl) {
						t.Fatalf("step %d: ShortLabel(%d) produced invalid UTF-8: %q", step, lim, lbl)
					}
					if blk.Kind != TurnBlockBarrier && utf8.RuneCountInString(lbl) > lim {
						t.Fatalf("step %d: ShortLabel(%d) = %q exceeded %d runes", step, lim, lbl, lim)
					}
				}
			}
			if q.TurnCount() != wantTurns || q.MessageCount() != wantMsgs || q.BatchCount() != wantBatches {
				t.Fatalf("step %d: counts=(%d,%d,%d) want (%d,%d,%d)",
					step, q.TurnCount(), q.MessageCount(), q.BatchCount(), wantTurns, wantMsgs, wantBatches)
			}

			// Checkout session pointer and bounds integrity.
			if q.Checkout != nil {
				idx := q.IndexOf(q.Checkout.BlockID)
				if idx < 0 {
					t.Fatalf("step %d: dangling Checkout BlockID %q", step, q.Checkout.BlockID)
				}
				blk := q.Blocks[idx]
				if blk.Kind != TurnBlockMessage || blk.Source == TurnSourceAgentCallback {
					t.Fatalf("step %d: checked-out non-user block %+v", step, blk)
				}
				if q.Checkout.MessageIndex < 0 || q.Checkout.MessageIndex >= len(q.Checkout.Original.Messages) {
					t.Fatalf("step %d: Checkout.MessageIndex=%d out of range [0,%d)",
						step, q.Checkout.MessageIndex, len(q.Checkout.Original.Messages))
				}
			}

			// Independent preorder scan oracle for NextDispatchable.
			wantDispIdx := -1
			for i, blk := range q.Blocks {
				if blk.Kind == TurnBlockBatch && (blk.Batch == nil || blk.Batch.Status == BatchSilent) {
					continue
				}
				if q.IsCheckedOut(blk.ID) {
					wantDispIdx = -1
				} else {
					wantDispIdx = i
				}
				break
			}
			disp, ok := q.NextDispatchable()
			if (wantDispIdx >= 0) != ok {
				t.Fatalf("step %d: NextDispatchable ok=%v want %v", step, ok, wantDispIdx >= 0)
			}
			if ok && disp.ID != q.Blocks[wantDispIdx].ID {
				t.Fatalf("step %d: NextDispatchable ID=%q want %q", step, disp.ID, q.Blocks[wantDispIdx].ID)
			}
		}

		texts := []string{
			"hello world",
			"中文消息🚀测试标题截断",
			"  \nsecond line\nthird line",
			"short",
			"   ",
		}

		for i := 0; i+1 < len(ops) && i < 160; i += 2 {
			op, arg := ops[i], ops[i+1]
			switch op % 17 {
			case 0: // EnqueueMessageWithPolicy with independent placement & auto-merge oracle
				src := TurnSourceUser
				if arg&1 != 0 {
					src = TurnSourceAgentCallback
				}
				prio := QueuePriority((arg >> 1) % 3)
				autoMerge := arg&8 != 0
				msg := QueuedMessage{
					Text: texts[int(arg>>4)%len(texts)],
					Attachments: []QueuedAttachment{
						{ID: "att-" + strconv.Itoa(int(arg)), Name: "doc.txt"},
					},
				}

				prevBlocks := cloneTurnBlocks(q.Blocks)
				prevMsgs := q.MessageCount()
				barrierFloor := 0
				for bi, blk := range prevBlocks {
					if blk.Kind == TurnBlockBarrier || q.IsCheckedOut(blk.ID) {
						barrierFloor = bi + 1
					}
				}
				wantIdx := len(prevBlocks)
				mergeFloor := barrierFloor
				switch prio {
				case QueuePriorityAgentFirst:
					if src == TurnSourceAgentCallback {
						front := 0
						for front < len(prevBlocks) && (q.IsCheckedOut(prevBlocks[front].ID) ||
							(prevBlocks[front].Kind == TurnBlockMessage && prevBlocks[front].Source == TurnSourceAgentCallback)) {
							front++
						}
						wantIdx = front
						mergeFloor = 0
					}
				case QueuePriorityUserFirst:
					if src == TurnSourceUser {
						for wantIdx > barrierFloor {
							prev := prevBlocks[wantIdx-1]
							if prev.Kind != TurnBlockMessage || prev.Source != TurnSourceAgentCallback {
								break
							}
							wantIdx--
						}
					}
				}
				wantMerge := autoMerge && src == TurnSourceAgentCallback && wantIdx > mergeFloor &&
					prevBlocks[wantIdx-1].Kind == TurnBlockMessage &&
					prevBlocks[wantIdx-1].Source == TurnSourceAgentCallback &&
					!q.IsCheckedOut(prevBlocks[wantIdx-1].ID)

				ret := q.EnqueueMessageWithPolicy(msg, src, prio, autoMerge)
				if q.MessageCount() != prevMsgs+1 {
					t.Fatalf("step %d: Enqueue MessageCount=%d want %d", i, q.MessageCount(), prevMsgs+1)
				}
				if wantMerge {
					if q.Len() != len(prevBlocks) || q.Blocks[wantIdx-1].ID != prevBlocks[wantIdx-1].ID ||
						ret.ID != prevBlocks[wantIdx-1].ID ||
						len(q.Blocks[wantIdx-1].Messages) != len(prevBlocks[wantIdx-1].Messages)+1 {
						t.Fatalf("step %d: expected callback auto-merge at %d, got len=%d/%d ret=%q",
							i, wantIdx-1, q.Len(), len(prevBlocks), ret.ID)
					}
				} else {
					if q.Len() != len(prevBlocks)+1 || q.Blocks[wantIdx].ID != ret.ID || len(q.Blocks[wantIdx].Messages) != 1 {
						t.Fatalf("step %d: expected insert at %d (prio=%v src=%v), got len=%d/%d idx=%d",
							i, wantIdx, prio, src, q.Len(), len(prevBlocks)+1, q.IndexOf(ret.ID))
					}
				}

				if len(ret.Messages) > 0 {
					ret.Messages[0].Text = "mutated"
					if idx := q.IndexOf(ret.ID); idx >= 0 && q.Blocks[idx].Messages[0].Text == "mutated" {
						t.Fatalf("step %d: EnqueueMessageWithPolicy aliased Messages slice", i)
					}
				}
			case 1: // EnqueueBarrier
				lbl := ""
				if arg&1 != 0 {
					lbl = "/barrier-" + strconv.Itoa(int(arg))
				}
				q.EnqueueBarrier(lbl)
			case 2: // EnqueueBatch
				q.EnqueueBatch("Batch "+strconv.Itoa(int(arg)), BatchProgress{
					Completed:  int(arg%7) - 1,
					Total:      int((arg>>3)%5) - 1,
					Failed:     int((arg>>6)%3) - 1,
					PendingAsk: int(arg%3) - 1,
					Status:     BatchStatus(arg % 3),
					Items:      []string{"w1", "w2"},
				})
			case 3: // UpdateBatch
				if q.Len() == 0 {
					continue
				}
				id := q.Blocks[int(arg)%q.Len()].ID
				q.UpdateBatch(id, BatchProgress{
					Completed: int(arg % 6),
					Total:     4,
					Status:    BatchStatus((arg >> 2) % 3),
				})
			case 4: // BeginCheckout
				if q.Len() == 0 {
					continue
				}
				id := q.Blocks[int(arg)%q.Len()].ID
				draft := DraftSnapshot{
					Text: texts[int(arg)%len(texts)],
					Attachments: []QueuedAttachment{
						{ID: "d-att", Name: "draft.png"},
					},
				}
				q.BeginCheckout(id, draft)
			case 5: // SelectMessage & MessagePreview
				if q.Checkout == nil {
					continue
				}
				nMsgs := len(q.Checkout.Original.Messages)
				target := int(arg) % (nMsgs + 2)
				_ = q.Checkout.MessagePreview(target)
				q.Checkout.SelectMessage(target, DraftSnapshot{
					Text:                  texts[int(arg>>2)%len(texts)],
					ExcludedAttachmentIDs: []string{"att-" + strconv.Itoa(int(arg))},
				})
			case 6: // CommitCheckout
				q.CommitCheckout(DraftSnapshot{
					Text:                  texts[int(arg)%len(texts)],
					ExcludedAttachmentIDs: []string{"att-" + strconv.Itoa(int(arg>>1))},
				})
			case 7: // CancelCheckout
				q.CancelCheckout()
			case 8: // CanMerge + Merge oracle
				if q.Len() < 2 {
					continue
				}
				srcIdx := int(arg) % q.Len()
				dstIdx := int(arg>>3) % q.Len()
				srcID, dstID := q.Blocks[srcIdx].ID, q.Blocks[dstIdx].ID
				can, _ := q.CanMerge(srcID, dstID)
				wantCan := srcIdx != dstIdx &&
					q.Blocks[srcIdx].Kind == TurnBlockMessage &&
					q.Blocks[dstIdx].Kind == TurnBlockMessage &&
					!q.Blocks[srcIdx].IsSystemManaged() &&
					!q.Blocks[dstIdx].IsSystemManaged() &&
					!q.IsCheckedOut(srcID) && !q.IsCheckedOut(dstID)
				if wantCan {
					for k := min(srcIdx, dstIdx) + 1; k < max(srcIdx, dstIdx); k++ {
						if q.Blocks[k].Kind == TurnBlockBarrier {
							wantCan = false
							break
						}
					}
				}
				if can != wantCan {
					t.Fatalf("step %d: CanMerge(%q,%q)=%v want %v", i, srcID, dstID, can, wantCan)
				}
				merged := q.Merge(srcID, dstID)
				if merged != can {
					t.Fatalf("step %d: Merge(%q,%q)=%v != CanMerge=%v", i, srcID, dstID, merged, can)
				}
			case 9: // MergeRange
				if q.Len() < 2 {
					continue
				}
				var ids []string
				for j := 0; j < q.Len() && len(ids) < 4; j++ {
					if (arg>>uint(j%8))&1 != 0 {
						ids = append(ids, q.Blocks[j].ID)
					}
				}
				q.MergeRange(ids)
			case 10: // Split
				if q.Len() == 0 {
					continue
				}
				id := q.Blocks[int(arg)%q.Len()].ID
				q.Split(id)
			case 11: // Reorder
				if q.Len() == 0 {
					continue
				}
				id := q.Blocks[int(arg)%q.Len()].ID
				dest := int(arg>>2)%(q.Len()+3) - 1
				q.Reorder(id, dest)
			case 12: // Remove
				if q.Len() == 0 {
					continue
				}
				id := q.Blocks[int(arg)%q.Len()].ID
				q.Remove(id)
			case 13: // SteerNow
				if q.Len() == 0 {
					continue
				}
				id := q.Blocks[int(arg)%q.Len()].ID
				idx := q.IndexOf(id)
				blk := q.Blocks[idx]
				wantSteer := !q.IsCheckedOut(id) &&
					!(blk.Kind == TurnBlockBatch && (blk.Batch == nil || blk.Batch.Status == BatchSilent))
				_, ok := q.SteerNow(id)
				if ok != wantSteer {
					t.Fatalf("step %d: SteerNow(%q)=%v want %v", i, id, ok, wantSteer)
				}
			case 14: // PopNext compared against independent preorder scan
				wantNext, wantOK := q.NextDispatchable()
				gotNext, gotOK := q.PopNext()
				if gotOK != wantOK || (gotOK && gotNext.ID != wantNext.ID) {
					t.Fatalf("step %d: PopNext=(%q,%v) want (%q,%v)", i, gotNext.ID, gotOK, wantNext.ID, wantOK)
				}
			case 15: // ClearUserBlocks
				if arg%4 == 0 {
					q.ClearUserBlocks()
					for _, blk := range q.Blocks {
						if !blk.IsSystemManaged() {
							t.Fatalf("step %d: ClearUserBlocks left non-system block %+v", i, blk)
						}
					}
				}
			case 16: // Clear
				if arg == 0 {
					q.Clear()
					if q.Len() != 0 || q.Checkout != nil {
						t.Fatalf("step %d: Clear left state non-empty", i)
					}
				}
			}
			checkInvariants(i)
		}
	})
}

func oracleExecutionStep(models []ExecutionModelView, visible []int, from string, delta int) (string, bool) {
	if delta == 0 || len(visible) == 0 {
		return "", false
	}
	var enabled []string
	cur := -1
	for _, idx := range visible {
		m := models[idx]
		if from != "" && m.ID == from {
			cur = len(enabled)
			if m.Disabled && delta > 0 {
				cur--
			}
		}
		if !m.Disabled {
			enabled = append(enabled, m.ID)
		}
	}
	n := len(enabled)
	if n == 0 {
		return "", false
	}
	if cur < 0 {
		if delta > 0 {
			cur = n - 1
		} else {
			cur = 0
		}
	}
	step := delta % n
	if step < 0 {
		step += n
	}
	// cur may equal n when from was a trailing disabled row with delta < 0.
	pos := (cur + step) % n
	return enabled[pos], true
}

func FuzzExecutionCatalogAndScope(f *testing.F) {
	f.Add([]byte{4, 6, 1, 32, 2, 0, 3, 32, 4, 16, 5, 0, 6, 32}, []byte{0, 1, 2, 3, 4, 5, 6, 7}, "pro")
	f.Add([]byte{8, 6, 0, 0, 1, 1, 2, 2, 3, 3, 4, 4, 5, 5, 6, 6, 7, 7}, []byte{1, 0, 2, 1, 3, 2, 4, 3, 5, 4}, "")
	f.Add([]byte{0}, []byte{0, 0, 1, 1}, "128k context")
	f.Add([]byte{6, 15, 31, 47, 63, 79, 95, 111, 127}, []byte{2, 255, 3, 128, 4, 64, 5, 1}, "İ")

	f.Fuzz(func(t *testing.T, modelBytes, ops []byte, query string) {
		if len(query) > 64 {
			query = query[:64]
		}

		provCount := 0
		if len(modelBytes) > 0 {
			provCount = int(modelBytes[0] % 6)
		}
		providers := make([]ExecutionProviderView, provCount)
		for i := range provCount {
			b := modelBytes[(i+1)%len(modelBytes)]
			providers[i] = ExecutionProviderView{
				ID:       "p" + strconv.Itoa(i),
				Label:    "Provider " + strconv.Itoa(i),
				Badge:    []string{"", "P" + strconv.Itoa(i), "  "}[int(b)%3],
				Disabled: b&4 != 0,
			}
		}
		modelCount := 0
		if len(modelBytes) > 1 {
			modelCount = int(modelBytes[1] % 20)
		}
		labels := []string{"Model A", "model a", "Model B", "Pro 128k", "", "İnst", "inst", "模型一"}
		models := make([]ExecutionModelView, modelCount)
		for i := range modelCount {
			b1 := modelBytes[(i*2+2)%len(modelBytes)]
			b2 := modelBytes[(i*2+3)%len(modelBytes)]
			pid := ""
			if provCount > 0 {
				pid = providers[int(b1)%provCount].ID
			}
			models[i] = ExecutionModelView{
				ID:         "m" + strconv.Itoa(i),
				Label:      labels[int(b1>>2)%len(labels)],
				ShortLabel: "s" + strconv.Itoa(i%4),
				Provider:   "prov-" + strconv.Itoa(int(b2%3)),
				ProviderID: pid,
				Meta:       []string{"128k context", "64k ctx", "fast", ""}[int(b2>>2)%4],
				Favorite:   b2&16 != 0,
				Disabled:   b2&32 != 0,
			}
		}
		provAt := func(i int) ExecutionProviderView { return providers[i] }
		modelAt := func(i int) ExecutionModelView { return models[i] }

		var cat ExecutionCatalog
		cat.SyncProviders(len(providers), func(i int) string { return providers[i].ID })

		verifyProjection := func(step int, scope ExecutionScope) {
			t.Helper()
			rows := cat.Project(len(models), modelAt, scope)

			// Independent non-cached oracle for Project.
			var wantIndices []int
			folded := strings.ToLower(scope.Query)
			for i, m := range models {
				switch {
				case scope.Query != "":
					full := strings.ToLower(m.Label + " " + m.ShortLabel + " " + m.Provider + " " + m.ProviderID + " " + m.Meta + " " + m.ID)
					if !strings.Contains(full, folded) {
						continue
					}
				case scope.Favorites():
					if !m.Favorite {
						continue
					}
				case scope.ProviderID != "" && m.ProviderID != scope.ProviderID:
					continue
				}
				wantIndices = append(wantIndices, i)
			}
			if rows.Count() != len(wantIndices) {
				t.Fatalf("step %d: rows.Count()=%d want %d (scope=%+v)", step, rows.Count(), len(wantIndices), scope)
			}
			for pos, wantIdx := range wantIndices {
				if gotIdx := rows.ModelIndex(pos); gotIdx != wantIdx {
					t.Fatalf("step %d: rows.ModelIndex(%d)=%d want %d", step, pos, gotIdx, wantIdx)
				}
			}

			// Independent oracle for Ambiguous in cross-provider mode.
			if scope.CrossProvider() && len(wantIndices) >= 2 {
				sourcesByGroup := make(map[string]map[string]bool)
				for _, idx := range wantIndices {
					m := models[idx]
					g := strings.ToLower(strings.TrimSpace(m.Label))
					if g == "" {
						continue
					}
					if sourcesByGroup[g] == nil {
						sourcesByGroup[g] = make(map[string]bool)
					}
					sourcesByGroup[g][m.sourceID()] = true
				}
				for pos, idx := range wantIndices {
					g := strings.ToLower(strings.TrimSpace(models[idx].Label))
					wantAmb := g != "" && len(sourcesByGroup[g]) > 1
					if gotAmb := rows.Ambiguous(pos); gotAmb != wantAmb {
						t.Fatalf("step %d: rows.Ambiguous(%d)=%v want %v (label=%q)", step, pos, gotAmb, wantAmb, models[idx].Label)
					}
				}
			} else {
				for pos := range rows.Count() {
					if rows.Ambiguous(pos) {
						t.Fatalf("step %d: rows.Ambiguous(%d) true outside cross-provider multi-row mode", step, pos)
					}
				}
			}

			// SourceBadge with synced catalog must match unindexed nil catalog.
			var nilCat *ExecutionCatalog
			for _, idx := range wantIndices {
				for _, disamb := range []bool{false, true} {
					got := cat.SourceBadge(models[idx], len(providers), provAt, disamb)
					want := nilCat.SourceBadge(models[idx], len(providers), provAt, disamb)
					if got != want {
						t.Fatalf("step %d: SourceBadge(%q, disamb=%v)=%q want %q", step, models[idx].ID, disamb, got, want)
					}
				}
			}

			// StepProvider oracle.
			var enabledTargets []string
			if scope.ShowFavorites {
				enabledTargets = append(enabledTargets, ExecutionProviderFavorites)
			}
			for _, p := range providers {
				if !p.Disabled {
					enabledTargets = append(enabledTargets, p.ID)
				}
			}
			for _, delta := range []int{-3, -1, 0, 1, 2} {
				from := scope.ProviderID
				got := scope.StepProvider(len(providers), provAt, from, delta)
				want := ""
				if delta != 0 && len(enabledTargets) >= 2 {
					cur := slices.Index(enabledTargets, from)
					if cur < 0 {
						cur = 0
					}
					n := len(enabledTargets)
					tgt := ((cur+delta)%n + n) % n
					want = enabledTargets[tgt]
				}
				if got != want {
					t.Fatalf("step %d: StepProvider(from=%q, delta=%d)=%q want %q (targets=%v)", step, from, delta, got, want, enabledTargets)
				}
			}

			// Highlight & exact Step target-ID oracle (covering enabled, disabled, missing, and wrap-around).
			var enabledIDs []string
			var disabledID string
			for _, idx := range wantIndices {
				if models[idx].Disabled {
					if disabledID == "" {
						disabledID = models[idx].ID
					}
				} else {
					enabledIDs = append(enabledIDs, models[idx].ID)
				}
			}
			curID := ""
			prefID := ""
			if len(models) > 0 {
				curID = models[step%len(models)].ID
				prefID = models[(step+1)%len(models)].ID
			}
			for _, qChanged := range []bool{false, true} {
				gotHL := rows.Highlight(modelAt, curID, prefID, qChanged)
				wantHL := ""
				if len(enabledIDs) > 0 {
					effCur := curID
					if qChanged {
						effCur = ""
					}
					if effCur != "" && slices.Contains(enabledIDs, effCur) {
						wantHL = effCur
					} else if prefID != "" && slices.Contains(enabledIDs, prefID) {
						wantHL = prefID
					} else {
						wantHL = enabledIDs[0]
					}
				}
				if gotHL != wantHL {
					t.Fatalf("step %d: Highlight(cur=%q, pref=%q, qChanged=%v)=%q want %q", step, curID, prefID, qChanged, gotHL, wantHL)
				}
			}
			stepStarts := []string{curID, "", "missing-id"}
			if disabledID != "" {
				stepStarts = append(stepStarts, disabledID)
			}
			for _, from := range stepStarts {
				for _, delta := range []int{-5, -1, 0, 1, 2, 5} {
					gotID, gotOK := rows.Step(modelAt, from, delta)
					wantID, wantOK := oracleExecutionStep(models, wantIndices, from, delta)
					if gotID != wantID || gotOK != wantOK {
						t.Fatalf("step %d: Step(from=%q, delta=%d)=(%q,%v) want (%q,%v)", step, from, delta, gotID, gotOK, wantID, wantOK)
					}
				}
			}
		}

		// Verify AmbiguousSource matches strings.ToLower oracle on every model.
		for _, m := range models {
			got := m.AmbiguousSource(len(models), modelAt)
			want := false
			lbl := strings.ToLower(strings.TrimSpace(m.Label))
			if m.ID != "" && lbl != "" {
				src := m.sourceID()
				for _, other := range models {
					if other.ID != m.ID && strings.ToLower(strings.TrimSpace(other.Label)) == lbl && other.sourceID() != src {
						want = true
						break
					}
				}
			}
			if got != want {
				t.Fatalf("AmbiguousSource(%q, label=%q)=%v want %v", m.ID, m.Label, got, want)
			}
		}

		// Multi-frame mutation sequence including ProviderID switches on the same model ID.
		queries := []string{"", query, "model", "pro", "  "}
		for i := 0; i+1 < len(ops) && i < 60; i += 2 {
			op, arg := ops[i], ops[i+1]
			in := ExecutionScopeInput{
				HasToggleFavorite: arg&1 != 0,
				Query:             queries[int(arg>>1)%len(queries)],
			}
			if len(providers) > 0 && arg&8 != 0 {
				in.ExplicitProviderID = providers[int(arg>>4)%len(providers)].ID
			}
			if len(models) > 0 && arg&16 != 0 {
				in.ModelID = models[int(arg>>4)%len(models)].ID
			}
			switch op % 5 {
			case 0: // Mutate a model's label and favorite flag between frames
				if len(models) > 0 {
					idx := int(arg) % len(models)
					models[idx].Label = labels[int(arg>>2)%len(labels)]
					models[idx].Favorite = !models[idx].Favorite
				}
			case 1: // Switch an existing model's ProviderID while keeping ID unchanged
				if len(models) > 0 && len(providers) > 0 {
					idx := int(arg) % len(models)
					models[idx].ProviderID = providers[int(arg>>2)%len(providers)].ID
				}
			case 2: // Shrink or grow model slice
				if len(models) > 1 && arg&1 != 0 {
					models = models[:len(models)-1]
				} else if len(models) < 20 {
					pid := ""
					if len(providers) > 0 {
						pid = providers[int(arg)%len(providers)].ID
					}
					models = append(models, ExecutionModelView{
						ID:         "m-extra-" + strconv.Itoa(i),
						Label:      labels[int(arg)%len(labels)],
						ProviderID: pid,
						Favorite:   arg&2 != 0,
					})
				}
			case 3: // Reorder providers & re-sync
				if len(providers) >= 2 {
					providers[0], providers[len(providers)-1] = providers[len(providers)-1], providers[0]
					cat.SyncProviders(len(providers), func(k int) string { return providers[k].ID })
				}
			case 4: // FormatExecutionCompactMeta smoke
				_ = FormatExecutionCompactMeta(query)
			}
			scope := ResolveExecutionScope(len(providers), provAt, len(models), modelAt, in)
			verifyProjection(i, scope)
		}
	})
}
