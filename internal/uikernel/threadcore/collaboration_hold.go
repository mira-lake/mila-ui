package threadcore

// CollabOrderHold freezes Section 2 active item order while the pointer hovers
// inside the list region so live status or timestamp updates never reshuffle
// rows under the cursor. Removed IDs drop in place and newly arrived IDs append
// at the tail; leaving hover restores natural snapshot order. Anonymous entries
// (empty ID) are never frozen by slice index so structural shifts cannot
// transfer state across unrelated rows.
type CollabOrderHold struct {
	active        bool
	lastCurrentID string
	rootKeys      []CollabKey
	scratchKeys   []CollabKey
	childKeys     map[CollabKey][]CollabKey
	lastRootKeys  []CollabKey
	lastChildKeys map[CollabKey][]CollabKey

	byKey         map[CollabKey]int
	emitted       []uint32
	emitGen       uint32
	liveParents   map[CollabKey]struct{}
	rootOrderBuf  []CollabTreeNode
	childOrderBuf []CollabTreeNode
	childSpans    []collabChildSpan
}

// Reset discards all hover-hold state and scratch buffers.
func (h *CollabOrderHold) Reset() {
	if h == nil {
		return
	}
	*h = CollabOrderHold{}
}

// Release ends an active hover hold and clears all active reordering buffers
// while keeping retained capacities clean.
func (h *CollabOrderHold) Release() {
	if h == nil {
		return
	}
	h.active = false
	h.rootKeys = clearCollabKeys(h.rootKeys)
	h.scratchKeys = clearCollabKeys(h.scratchKeys)
	clear(h.childKeys)
	clear(h.byKey)
	clear(h.liveParents)
	h.rootOrderBuf = clearCollabNodes(h.rootOrderBuf)
	h.childOrderBuf = clearCollabNodes(h.childOrderBuf)
	h.childSpans = h.childSpans[:0]
}

// ClearLast releases the recorded last-seen order snapshots while keeping
// retained capacities clean (used on empty-plan early returns).
func (h *CollabOrderHold) ClearLast() {
	if h == nil {
		return
	}
	h.lastRootKeys = clearCollabKeys(h.lastRootKeys)
	clear(h.lastChildKeys)
}

func collectNamedNodeKeysInto(dst []CollabKey, nodes []CollabTreeNode) []CollabKey {
	oldLen := len(dst)
	out := dst[:0]
	for _, n := range nodes {
		if !n.Entry.Key.IsAnon {
			out = append(out, n.Entry.Key)
		}
	}
	if len(out) < oldLen {
		clear(dst[len(out):oldLen])
	}
	return out
}

// reorderNodesAppend appends natural reordered by held onto dstNodes and
// returns the updated ordered keys in dstKeys. When aliasSafe is true, held may
// alias dstKeys so keys are staged through h.scratchKeys before copying back.
func (h *CollabOrderHold) reorderNodesAppend(
	natural []CollabTreeNode,
	held []CollabKey,
	dstNodes []CollabTreeNode,
	dstKeys []CollabKey,
	aliasSafe bool,
) ([]CollabTreeNode, []CollabKey) {
	if len(natural) == 0 {
		return dstNodes, clearCollabKeys(dstKeys)
	}
	if len(natural) == 1 || len(held) == 0 {
		dstNodes = append(dstNodes, natural...)
		return dstNodes, collectNamedNodeKeysInto(dstKeys, natural)
	}

	if h.byKey == nil {
		h.byKey = make(map[CollabKey]int, len(natural))
	} else {
		clear(h.byKey)
	}
	for i := range natural {
		if !natural[i].Entry.Key.IsAnon {
			h.byKey[natural[i].Entry.Key] = i
		}
	}
	h.emitted = ensureUint32Slice(h.emitted, len(natural))
	gen := nextEpoch(&h.emitGen, h.emitted)

	oldKeyBuf := dstKeys
	if aliasSafe {
		oldKeyBuf = h.scratchKeys
	}
	oldKeysLen := len(oldKeyBuf)
	nextKeys := oldKeyBuf[:0]

	for _, key := range held {
		if key.IsAnon {
			continue
		}
		if idx, ok := h.byKey[key]; ok && h.emitted[idx] != gen {
			dstNodes = append(dstNodes, natural[idx])
			nextKeys = append(nextKeys, key)
			h.emitted[idx] = gen
		}
	}
	for i := range natural {
		if h.emitted[i] != gen {
			dstNodes = append(dstNodes, natural[i])
			if !natural[i].Entry.Key.IsAnon {
				nextKeys = append(nextKeys, natural[i].Entry.Key)
			}
			h.emitted[i] = gen
		}
	}
	if len(nextKeys) < oldKeysLen {
		clear(oldKeyBuf[len(nextKeys):oldKeysLen])
	}
	if !aliasSafe {
		return dstNodes, nextKeys
	}
	h.scratchKeys = nextKeys
	oldDstLen := len(dstKeys)
	dstKeys = append(dstKeys[:0], nextKeys...)
	if len(dstKeys) < oldDstLen {
		clear(dstKeys[len(dstKeys):oldDstLen])
	}
	return dstNodes, dstKeys
}

// Apply freezes or releases dispatched node ordering according to hovered and
// currentID. Results borrow nodes or hold buffers and are read-only until
// the input expires or the next Apply, Release or Reset. Use serially.
func (h *CollabOrderHold) Apply(hovered bool, currentID string, nodes []CollabTreeNode) []CollabTreeNode {
	if h == nil {
		return nodes
	}
	if h.lastCurrentID != currentID {
		h.Reset()
		h.lastCurrentID = currentID
	}
	if !hovered {
		h.Release()
		h.recordLast(nodes)
		return nodes
	}
	if !h.active {
		h.active = true
		if len(h.lastRootKeys) > 0 {
			oldLen := len(h.rootKeys)
			h.rootKeys = append(h.rootKeys[:0], h.lastRootKeys...)
			if len(h.rootKeys) < oldLen {
				clear(h.rootKeys[len(h.rootKeys):oldLen])
			}
		} else {
			h.rootKeys = collectNamedNodeKeysInto(h.rootKeys, nodes)
		}
		if h.childKeys == nil {
			if len(h.lastChildKeys) > 0 {
				h.childKeys = make(map[CollabKey][]CollabKey, len(h.lastChildKeys))
			}
		} else {
			clear(h.childKeys)
		}
		for k, v := range h.lastChildKeys {
			h.childKeys[k] = append([]CollabKey(nil), v...)
		}
	}

	oldRootBufLen := len(h.rootOrderBuf)
	ordered, nextRootKeys := h.reorderNodesAppend(nodes, h.rootKeys, h.rootOrderBuf[:0], h.scratchKeys, false)
	if len(ordered) < oldRootBufLen {
		clear(h.rootOrderBuf[len(ordered):oldRootBufLen])
	}
	h.rootOrderBuf = ordered
	h.rootKeys, h.scratchKeys = nextRootKeys, h.rootKeys

	oldChildBufLen := len(h.childOrderBuf)
	childBuf := h.childOrderBuf[:0]
	spans := h.childSpans[:0]

	liveParents := 0
	for i := range ordered {
		parentKey := ordered[i].Entry.Key
		if len(ordered[i].Children) == 0 || parentKey.IsAnon {
			delete(h.childKeys, parentKey)
			spans = append(spans, collabChildSpan{start: -1, end: -1})
			continue
		}
		if h.childKeys == nil {
			h.childKeys = make(map[CollabKey][]CollabKey, len(ordered))
		}
		liveParents++
		heldChildren, exists := h.childKeys[parentKey]
		if !exists {
			heldChildren = h.lastChildKeys[parentKey]
		}
		spanStart := len(childBuf)
		reordered, nextKids := h.reorderNodesAppend(ordered[i].Children, heldChildren, childBuf, h.childKeys[parentKey], true)
		childBuf = reordered
		h.childKeys[parentKey] = nextKids
		spans = append(spans, collabChildSpan{start: spanStart, end: len(childBuf)})
	}
	if len(childBuf) < oldChildBufLen {
		clear(h.childOrderBuf[len(childBuf):oldChildBufLen])
	}
	for i := range ordered {
		sp := spans[i]
		if sp.start >= 0 {
			ordered[i].Children = childBuf[sp.start:sp.end:sp.end]
		}
	}
	h.childOrderBuf = childBuf
	h.childSpans = spans

	if len(h.childKeys) > liveParents {
		h.pruneParentMap(h.childKeys, ordered, liveParents)
	}
	h.recordLast(ordered)
	return ordered
}

func (h *CollabOrderHold) pruneParentMap(m map[CollabKey][]CollabKey, nodes []CollabTreeNode, liveParents int) {
	if h.liveParents == nil {
		h.liveParents = make(map[CollabKey]struct{}, liveParents)
	} else {
		clear(h.liveParents)
	}
	for i := range nodes {
		if len(nodes[i].Children) > 0 && !nodes[i].Entry.Key.IsAnon {
			h.liveParents[nodes[i].Entry.Key] = struct{}{}
		}
	}
	for k := range m {
		if _, ok := h.liveParents[k]; !ok {
			delete(m, k)
		}
	}
}

func (h *CollabOrderHold) recordLast(nodes []CollabTreeNode) {
	h.lastRootKeys = collectNamedNodeKeysInto(h.lastRootKeys, nodes)
	if len(nodes) == 0 {
		clear(h.lastChildKeys)
		return
	}
	liveParents := 0
	for _, n := range nodes {
		if len(n.Children) > 0 && !n.Entry.Key.IsAnon {
			if h.lastChildKeys == nil {
				h.lastChildKeys = make(map[CollabKey][]CollabKey, len(nodes))
			}
			h.lastChildKeys[n.Entry.Key] = collectNamedNodeKeysInto(h.lastChildKeys[n.Entry.Key], n.Children)
			liveParents++
		}
	}
	if liveParents == 0 {
		clear(h.lastChildKeys)
		return
	}
	if len(h.lastChildKeys) > liveParents {
		h.pruneParentMap(h.lastChildKeys, nodes, liveParents)
	}
}
