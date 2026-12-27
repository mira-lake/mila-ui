package threadcore

import "github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"

type collabChildSpan struct {
	start int
	end   int
}

func clearCollabEntries(old []CollabEntry) []CollabEntry {
	if len(old) > 0 {
		clear(old)
	}
	return old[:0]
}

func clearCollabNodes(old []CollabTreeNode) []CollabTreeNode {
	if len(old) > 0 {
		clear(old)
	}
	return old[:0]
}

func clearCollabKeys(old []CollabKey) []CollabKey {
	if len(old) > 0 {
		clear(old)
	}
	return old[:0]
}

func ensureIntSlice(buf []int, n, fill int) []int {
	if cap(buf) < n {
		buf = make([]int, n, max(n, cap(buf)+cap(buf)/2))
	} else {
		buf = buf[:n]
	}
	for i := range buf {
		buf[i] = fill
	}
	return buf
}

func ensureUint32Slice(buf []uint32, n int) []uint32 {
	if cap(buf) < n {
		return make([]uint32, n, max(n, cap(buf)+cap(buf)/2))
	}
	return buf[:n]
}

func nextEpoch(gen *uint32, marks []uint32) uint32 {
	*gen++
	if *gen == 0 {
		clear(marks[:cap(marks)])
		*gen = 1
	}
	return *gen
}

// SplitCollabDispatchedInto partitions Layer-2 dispatched nodes into child
// sessions and subagents using caller-provided scratch slices, clearing shrunk
// tails to release references. Destinations must be disjoint from each other
// and the input. Child slices still alias nodes.
func SplitCollabDispatchedInto(nodes, dstChild, dstSub []CollabTreeNode) (childSessions, subagents []CollabTreeNode) {
	oldChildLen := len(dstChild)
	oldSubLen := len(dstSub)
	childSessions = dstChild[:0]
	subagents = dstSub[:0]
	for _, n := range nodes {
		if n.Entry.Relation == CollabRelationSubagent {
			subagents = append(subagents, n)
		} else {
			childSessions = append(childSessions, n)
		}
	}
	if len(childSessions) < oldChildLen {
		clear(dstChild[len(childSessions):oldChildLen])
	}
	if len(subagents) < oldSubLen {
		clear(dstSub[len(subagents):oldSubLen])
	}
	return childSessions, subagents
}

// CollabPlanner builds and filters 3-layer-capped collaboration plans while
// reusing internal scratch buffers for zero steady-state heap allocations. Its
// zero value is ready to use; do not share across goroutines.
type CollabPlanner struct {
	filterText       string
	filterQuery      kernelbase.LowerQuery
	entries          []CollabEntry
	byID             map[string]int
	parents          []int
	currents         []int
	siblings         []int
	rootDisp         []int
	promoted         []int
	promotedChildren []int
	allRoots         []int
	childrenHead     []int
	childrenTail     []int
	childrenNext     []int
	walkMarks        []uint32
	walkGen          uint32
	completedMark    []uint32
	completedGen     uint32
	activeMarks      []uint32
	activeGen        uint32
	hiddenAll        []uint32
	hiddenActive     []uint32
	hiddenGen        uint32

	contextBuf         []CollabEntry
	dispatchedBuf      []CollabTreeNode
	childNodesBuf      []CollabTreeNode
	childSpans         []collabChildSpan
	completedBuf       []CollabEntry
	filteredContext    []CollabEntry
	filteredDispatched []CollabTreeNode
	filteredChildren   []CollabTreeNode
	filteredSpans      []collabChildSpan
	filteredCompleted  []CollabEntry
	splitChildBuf      []CollabTreeNode
	splitSubBuf        []CollabTreeNode
}

// Reset discards retained scratch slices and maps.
func (p *CollabPlanner) Reset() {
	if p == nil {
		return
	}
	*p = CollabPlanner{}
}

// Build constructs a 3-layer-capped CollabPlan from count members read via
// metaAt. The slices inside the returned CollabPlan alias internal buffers of p
// and remain valid until the next Build or Reset call.
func (p *CollabPlanner) Build(count int, currentID string, metaAt func(int) CollabMemberMeta) CollabPlan {
	if p == nil {
		var tmp CollabPlanner
		return tmp.Build(count, currentID, metaAt)
	}
	oldEntriesLen := len(p.entries)
	entries := p.entries[:0]
	if p.byID == nil && count > 0 {
		p.byID = make(map[string]int, count)
	} else {
		clear(p.byID)
	}
	for i := range count {
		m := metaAt(i)
		var key CollabKey
		if m.ID != "" {
			if _, dup := p.byID[m.ID]; dup {
				continue
			}
			if currentID == "" && m.Relation == CollabRelationCurrent {
				currentID = m.ID
			}
			key = CollabKey{ID: m.ID}
		} else {
			key = CollabKey{AnonIdx: i, IsAnon: true}
		}
		rel := NormalizeCollabRelation(m.Relation, m.ID, currentID)
		sub := EffectiveCollabSubscription(rel, m.Subscription)
		idx := len(entries)
		entries = append(entries, CollabEntry{
			Index:        i,
			Key:          key,
			Meta:         m,
			Relation:     rel,
			Subscription: sub,
		})
		if m.ID != "" {
			p.byID[m.ID] = idx
		}
	}
	if len(entries) < oldEntriesLen {
		clear(p.entries[len(entries):oldEntriesLen])
	}
	p.entries = entries

	n := len(entries)
	if n == 0 {
		p.ClearSplit()
	}
	p.parents = p.parents[:0]
	p.currents = p.currents[:0]
	p.siblings = p.siblings[:0]
	p.rootDisp = p.rootDisp[:0]
	p.promoted = p.promoted[:0]
	p.allRoots = p.allRoots[:0]

	p.childrenHead = ensureIntSlice(p.childrenHead, n, -1)
	p.childrenTail = ensureIntSlice(p.childrenTail, n, -1)
	p.childrenNext = ensureIntSlice(p.childrenNext, n, -1)

	for i := range n {
		entry := &entries[i]
		if IsCollabContextRelation(entry.Relation) {
			switch entry.Relation {
			case CollabRelationParent:
				p.parents = append(p.parents, i)
			case CollabRelationCurrent:
				p.currents = append(p.currents, i)
			default:
				p.siblings = append(p.siblings, i)
			}
			continue
		}

		pid := entry.Meta.ParentID
		if pid == "" || (currentID != "" && pid == currentID) {
			p.rootDisp = append(p.rootDisp, i)
			continue
		}
		parentIdx, exists := p.byID[pid]
		if !exists {
			p.rootDisp = append(p.rootDisp, i)
			continue
		}
		parentRel := entries[parentIdx].Relation
		if parentRel == CollabRelationCurrent {
			p.rootDisp = append(p.rootDisp, i)
			continue
		}
		if IsCollabContextRelation(parentRel) {
			// Parent and Sibling rows stay strictly flat; never expand their
			// descendants or promote them into the current session's tree.
			continue
		}
		if p.childrenHead[parentIdx] < 0 {
			p.childrenHead[parentIdx] = i
		} else {
			p.childrenNext[p.childrenTail[parentIdx]] = i
		}
		p.childrenTail[parentIdx] = i
	}

	oldCtxLen := len(p.contextBuf)
	ctx := p.contextBuf[:0]
	for _, idx := range p.parents {
		ctx = append(ctx, entries[idx])
	}
	for _, idx := range p.currents {
		ctx = append(ctx, entries[idx])
	}
	for _, idx := range p.siblings {
		ctx = append(ctx, entries[idx])
	}
	if len(ctx) < oldCtxLen {
		clear(p.contextBuf[len(ctx):oldCtxLen])
	}
	p.contextBuf = ctx

	p.walkMarks = ensureUint32Slice(p.walkMarks, n)
	p.completedMark = ensureUint32Slice(p.completedMark, n)
	p.activeMarks = ensureUint32Slice(p.activeMarks, n)
	p.hiddenAll = ensureUint32Slice(p.hiddenAll, n)
	p.hiddenActive = ensureUint32Slice(p.hiddenActive, n)

	walkGen := nextEpoch(&p.walkGen, p.walkMarks)
	compGen := nextEpoch(&p.completedGen, p.completedMark)
	actGen := nextEpoch(&p.activeGen, p.activeMarks)

	var collectFromCompleted func(idx int)
	collectFromCompleted = func(idx int) {
		if p.walkMarks[idx] == walkGen {
			return
		}
		p.walkMarks[idx] = walkGen
		entry := &entries[idx]
		if entry.Meta.Completed {
			p.completedMark[idx] = compGen
		}
		if entry.Meta.ID == "" || entry.Relation != CollabRelationChildSession || entry.Subscription != CollabSubscriptionSubscribed {
			return
		}
		for ch := p.childrenHead[idx]; ch >= 0; ch = p.childrenNext[ch] {
			if p.walkMarks[ch] == walkGen {
				continue
			}
			if entries[ch].Meta.Completed {
				collectFromCompleted(ch)
			} else {
				p.promoted = append(p.promoted, ch)
			}
		}
	}

	for _, rootIdx := range p.rootDisp {
		if entries[rootIdx].Meta.Completed {
			collectFromCompleted(rootIdx)
		}
	}
	for _, rootIdx := range p.rootDisp {
		if !entries[rootIdx].Meta.Completed {
			p.allRoots = append(p.allRoots, rootIdx)
		}
	}
	p.allRoots = append(p.allRoots, p.promoted...)

	var collectHidden func(parentIdx int, hGen uint32, root, layer3 *CollabTreeNode) int
	collectHidden = func(parentIdx int, hGen uint32, root, layer3 *CollabTreeNode) int {
		if parentIdx < 0 || entries[parentIdx].Meta.ID == "" {
			return 0
		}
		total := 0
		for ch := p.childrenHead[parentIdx]; ch >= 0; ch = p.childrenNext[ch] {
			if p.hiddenAll[ch] == hGen {
				continue
			}
			p.hiddenAll[ch] = hGen
			child := &entries[ch]
			if child.Meta.Completed {
				p.completedMark[ch] = compGen
				if child.Subscription == CollabSubscriptionSubscribed {
					total += collectHidden(ch, hGen, root, layer3)
				}
				continue
			}
			if p.hiddenActive[ch] != hGen {
				p.hiddenActive[ch] = hGen
				total++
			}
			if child.Subscription == CollabSubscriptionSubscribed {
				root.Alerts.add(child)
				layer3.Alerts.add(child)
				layer3.BubbledStatus = MergeCollabStatus(layer3.BubbledStatus, OwnCollabStatus(child.Meta.Tone, child.Meta.QueuePaused))
				total += collectHidden(ch, hGen, root, layer3)
			}
		}
		return total
	}

	var collectLayer3 func(parentIdx int, wGen uint32)
	collectLayer3 = func(parentIdx int, wGen uint32) {
		for ch := p.childrenHead[parentIdx]; ch >= 0; ch = p.childrenNext[ch] {
			if p.walkMarks[ch] == wGen {
				continue
			}
			p.walkMarks[ch] = wGen
			child := &entries[ch]
			if child.Meta.Completed {
				p.completedMark[ch] = compGen
				if child.Meta.ID != "" && child.Relation == CollabRelationChildSession && child.Subscription == CollabSubscriptionSubscribed {
					collectLayer3(ch, wGen)
				}
				continue
			}
			p.promotedChildren = append(p.promotedChildren, ch)
		}
	}

	oldDispLen := len(p.dispatchedBuf)
	oldChildLen := len(p.childNodesBuf)
	dispatched := p.dispatchedBuf[:0]
	childNodes := p.childNodesBuf[:0]
	spans := p.childSpans[:0]

	activeCount := 0
	for _, rootIdx := range p.allRoots {
		if p.activeMarks[rootIdx] == actGen || entries[rootIdx].Meta.Completed {
			continue
		}
		p.activeMarks[rootIdx] = actGen
		activeCount++

		root := entries[rootIdx]
		own := OwnCollabStatus(root.Meta.Tone, root.Meta.QueuePaused)
		node := CollabTreeNode{
			Entry:         root,
			OwnStatus:     own,
			BubbledStatus: own,
		}
		spanStart := len(childNodes)

		// Strictly expand ONLY Layer-2 Subscribed ChildSession nodes.
		if root.Relation == CollabRelationChildSession && root.Subscription == CollabSubscriptionSubscribed && root.Meta.ID != "" {
			p.promotedChildren = p.promotedChildren[:0]
			wGen := nextEpoch(&p.walkGen, p.walkMarks)
			p.walkMarks[rootIdx] = wGen
			collectLayer3(rootIdx, wGen)

			for _, ch := range p.promotedChildren {
				if ch == rootIdx || p.activeMarks[ch] == actGen {
					continue
				}
				child := entries[ch]
				p.activeMarks[ch] = actGen
				activeCount++

				childOwn := OwnCollabStatus(child.Meta.Tone, child.Meta.QueuePaused)
				kid := CollabTreeNode{Entry: child, OwnStatus: childOwn, BubbledStatus: childOwn}
				if child.Subscription == CollabSubscriptionSubscribed {
					node.Alerts.add(&child)
				}
				if child.Subscription == CollabSubscriptionSubscribed && child.Meta.ID != "" {
					hGen := nextEpoch(&p.hiddenGen, p.hiddenAll)
					if hGen == 1 {
						clear(p.hiddenActive[:cap(p.hiddenActive)])
					}
					p.hiddenAll[rootIdx] = hGen
					p.hiddenAll[ch] = hGen
					p.hiddenActive[rootIdx] = hGen
					p.hiddenActive[ch] = hGen
					kid.HiddenDescendants = collectHidden(ch, hGen, &node, &kid)
				}
				childNodes = append(childNodes, kid)
				if child.Subscription == CollabSubscriptionSubscribed {
					node.BubbledStatus = MergeCollabStatus(node.BubbledStatus, kid.BubbledStatus)
				}
			}
		}

		spans = append(spans, collabChildSpan{start: spanStart, end: len(childNodes)})
		dispatched = append(dispatched, node)
	}

	if len(childNodes) < oldChildLen {
		clear(p.childNodesBuf[len(childNodes):oldChildLen])
	}
	for i := range dispatched {
		sp := spans[i]
		if sp.end > sp.start {
			dispatched[i].Children = childNodes[sp.start:sp.end:sp.end]
		}
	}
	if len(dispatched) < oldDispLen {
		clear(p.dispatchedBuf[len(dispatched):oldDispLen])
	}
	p.childNodesBuf = childNodes
	p.childSpans = spans
	p.dispatchedBuf = dispatched

	oldCompLen := len(p.completedBuf)
	completed := p.completedBuf[:0]
	for i := range n {
		if p.completedMark[i] == compGen {
			completed = append(completed, entries[i])
		}
	}
	if len(completed) < oldCompLen {
		clear(p.completedBuf[len(completed):oldCompLen])
	}
	p.completedBuf = completed

	return CollabPlan{
		CurrentID:   currentID,
		TotalRaw:    n,
		ActiveCount: activeCount,
		Context:     p.contextBuf,
		Dispatched:  p.dispatchedBuf,
		Completed:   p.completedBuf,
	}
}

// ClearFiltered clears retained filter scratch buffers while preserving
// capacity so clearing a search query releases previous snapshot references.
func (p *CollabPlanner) ClearFiltered() {
	if p == nil {
		return
	}
	p.filterText = ""
	p.filterQuery = kernelbase.LowerQuery{}
	p.filteredContext = clearCollabEntries(p.filteredContext)
	p.filteredDispatched = clearCollabNodes(p.filteredDispatched)
	p.filteredChildren = clearCollabNodes(p.filteredChildren)
	p.filteredSpans = p.filteredSpans[:0]
	p.filteredCompleted = clearCollabEntries(p.filteredCompleted)
}

// ClearSplit clears retained dispatched-split scratch buffers while preserving
// capacity so empty-plan early returns do not pin previous tree nodes.
func (p *CollabPlanner) ClearSplit() {
	if p == nil {
		return
	}
	p.splitChildBuf = clearCollabNodes(p.splitChildBuf)
	p.splitSubBuf = clearCollabNodes(p.splitSubBuf)
}

// Filter filters plan by case-insensitive substring query across Title,
// Worktree, and Summary. Repeated queries reuse compiled text and scratch.
// Always pass the original plan. Results are read-only until the source
// expires or the next Filter, ClearFiltered or Reset, whichever comes first.
func (p *CollabPlanner) Filter(plan CollabPlan, query string) (CollabPlan, bool) {
	if p == nil {
		var tmp CollabPlanner
		return tmp.Filter(plan, query)
	}
	if query != p.filterText {
		p.filterText = query
		p.filterQuery = kernelbase.CompileLowerQuery(query)
	}
	if p.filterQuery.Empty() {
		p.ClearFiltered()
		return plan, false
	}
	matches := func(m *CollabMemberMeta) bool {
		return p.filterQuery.Match(m.Title) || p.filterQuery.Match(m.Worktree) || p.filterQuery.Match(m.Summary)
	}

	oldCtxLen := len(p.filteredContext)
	fCtx := p.filteredContext[:0]
	for _, item := range plan.Context {
		if matches(&item.Meta) {
			fCtx = append(fCtx, item)
		}
	}
	if len(fCtx) < oldCtxLen {
		clear(p.filteredContext[len(fCtx):oldCtxLen])
	}
	p.filteredContext = fCtx

	oldDispLen := len(p.filteredDispatched)
	oldKidLen := len(p.filteredChildren)
	fDisp := p.filteredDispatched[:0]
	fKids := p.filteredChildren[:0]
	fSpans := p.filteredSpans[:0]

	for _, node := range plan.Dispatched {
		parentMatch := matches(&node.Entry.Meta)
		spanStart := len(fKids)
		for _, child := range node.Children {
			if matches(&child.Entry.Meta) {
				fKids = append(fKids, child)
			}
		}
		spanEnd := len(fKids)
		if spanEnd > spanStart {
			copyNode := node
			copyNode.Children = nil
			copyNode.MatchedChildren = true
			fDisp = append(fDisp, copyNode)
			fSpans = append(fSpans, collabChildSpan{start: spanStart, end: spanEnd})
		} else if parentMatch {
			fDisp = append(fDisp, node)
			fSpans = append(fSpans, collabChildSpan{start: -1, end: -1})
		}
	}
	if len(fKids) < oldKidLen {
		clear(p.filteredChildren[len(fKids):oldKidLen])
	}
	for i := range fDisp {
		sp := fSpans[i]
		if sp.start >= 0 {
			fDisp[i].Children = fKids[sp.start:sp.end:sp.end]
		}
	}
	if len(fDisp) < oldDispLen {
		clear(p.filteredDispatched[len(fDisp):oldDispLen])
	}
	p.filteredChildren = fKids
	p.filteredSpans = fSpans
	p.filteredDispatched = fDisp

	oldCompLen := len(p.filteredCompleted)
	fComp := p.filteredCompleted[:0]
	for _, item := range plan.Completed {
		if matches(&item.Meta) {
			fComp = append(fComp, item)
		}
	}
	if len(fComp) < oldCompLen {
		clear(p.filteredCompleted[len(fComp):oldCompLen])
	}
	p.filteredCompleted = fComp

	return CollabPlan{
		CurrentID:   plan.CurrentID,
		TotalRaw:    plan.TotalRaw,
		ActiveCount: plan.ActiveCount,
		Context:     p.filteredContext,
		Dispatched:  p.filteredDispatched,
		Completed:   p.filteredCompleted,
	}, true
}

// SplitDispatched partitions nodes into child sessions and subagents using p's
// reusable scratch buffers. Read-only results expire with nodes or on the
// next SplitDispatched, ClearSplit or Reset. Do not feed them back into p.
func (p *CollabPlanner) SplitDispatched(nodes []CollabTreeNode) (childSessions, subagents []CollabTreeNode) {
	if p == nil {
		return SplitCollabDispatchedInto(nodes, nil, nil)
	}
	childSessions, subagents = SplitCollabDispatchedInto(nodes, p.splitChildBuf, p.splitSubBuf)
	p.splitChildBuf = childSessions
	p.splitSubBuf = subagents
	return childSessions, subagents
}
