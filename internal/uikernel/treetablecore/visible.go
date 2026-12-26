package treetablecore

import "strings"

const maxLinearOpenKids = 64

// StripTokenPrefix removes an optional volatile snapshot prefix ("v<seq>\x00")
// from a published table item token, returning the underlying Key with zero
// allocations.
func StripTokenPrefix(tok string) Key {
	if len(tok) > 0 && tok[0] == 'v' {
		if i := strings.IndexByte(tok, '\x00'); i >= 0 {
			return tok[i+1:]
		}
	}
	return tok
}

func tokensEqualKeys(tokens []string, keys []Key) bool {
	if len(tokens) != len(keys) {
		return false
	}
	for i := range tokens {
		if StripTokenPrefix(tokens[i]) != keys[i] {
			return false
		}
	}
	return true
}

// VisibleProjection caches the flattened visible preorder keys for a Tree
// alongside per-branch visible descendant counts so single-branch expand,
// collapse, and refresh updates splice in place without traversing unrelated
// expanded subtrees. Three rotating backing slices keep the pinned previously
// published slice untouched across arbitrarily many consecutive ApplyBranch
// calls before the next publish.
type VisibleProjection struct {
	buf           [3][]Key
	active        int
	pinned        int
	valid         bool
	visDesc       map[string]int
	openKids      map[string][]string
	scratch       []Key
	fallbackIndex map[Key]int
}

// Valid reports whether the cached projection is synchronized with the tree.
func (vp *VisibleProjection) Valid() bool {
	return vp != nil && vp.valid
}

func (vp *VisibleProjection) nextSlot() int {
	for i := range len(vp.buf) {
		if i != vp.active && i != vp.pinned {
			return i
		}
	}
	return (vp.active + 1) % len(vp.buf)
}

func (vp *VisibleProjection) activeKeys() []Key {
	if vp == nil || !vp.valid || len(vp.buf[vp.active]) == 0 {
		return nil
	}
	return vp.buf[vp.active]
}

// Keys returns the currently published flattened visible keys, or nil when empty.
// The returned slice is borrowed and read-only. Calling Keys pins the current
// buffer so any number of subsequent ApplyBranch calls before the next Keys or
// Rebuild leave the returned slice untouched.
func (vp *VisibleProjection) Keys() []Key {
	if vp == nil || !vp.valid {
		return nil
	}
	vp.pinned = vp.active
	return vp.activeKeys()
}

// Reset discards cached projections and clears all buffers so removed keys
// cannot pin backing storage after Close or replacement.
func (vp *VisibleProjection) Reset() {
	if vp == nil {
		return
	}
	for i := range vp.buf {
		clear(vp.buf[i])
		vp.buf[i] = vp.buf[i][:0]
	}
	vp.active = 0
	vp.pinned = 0
	clear(vp.visDesc)
	clear(vp.openKids)
	clear(vp.scratch)
	vp.scratch = vp.scratch[:0]
	vp.fallbackIndex = nil
	vp.valid = false
}

func (vp *VisibleProjection) setVisDesc(parentID, id string, count int) {
	if vp.visDesc == nil {
		vp.visDesc = make(map[string]int)
	}
	if vp.openKids == nil {
		vp.openKids = make(map[string][]string)
	}
	_, existed := vp.visDesc[id]
	keyID := id
	if !existed {
		keyID = strings.Clone(id)
		parentKey := parentID
		if parentKey != "" {
			if _, ok := vp.openKids[parentKey]; !ok {
				parentKey = strings.Clone(parentKey)
			}
		}
		vp.openKids[parentKey] = append(vp.openKids[parentKey], keyID)
	}
	vp.visDesc[keyID] = count
}

func (vp *VisibleProjection) removeOpenKid(parentID, id string) {
	kids := vp.openKids[parentID]
	for i, kid := range kids {
		if kid == id {
			last := len(kids) - 1
			kids[i] = kids[last]
			kids[last] = ""
			kids = kids[:last]
			if len(kids) == 0 {
				delete(vp.openKids, parentID)
			} else {
				vp.openKids[parentID] = kids
			}
			return
		}
	}
}

func (vp *VisibleProjection) clearSubtreeDesc(parentID, id string) {
	if _, ok := vp.visDesc[id]; !ok {
		return
	}
	vp.removeOpenKid(parentID, id)
	var purge func(branchID string)
	purge = func(branchID string) {
		delete(vp.visDesc, branchID)
		kids := vp.openKids[branchID]
		delete(vp.openKids, branchID)
		for _, kid := range kids {
			purge(kid)
		}
	}
	purge(id)
}

func (vp *VisibleProjection) appendSubtree(t *Tree, open Set, parentID string, keys []Key, dst []Key) ([]Key, int) {
	added := 0
	for _, key := range keys {
		dst = append(dst, key)
		added++
		if open != nil && !IsNoticeKey(key) && open.Has(key) {
			id := KeyRowID(key)
			if kids := t.order[id]; len(kids) > 0 {
				var sub int
				dst, sub = vp.appendSubtree(t, open, id, kids, dst)
				if sub > 0 {
					vp.setVisDesc(parentID, id, sub)
					added += sub
				}
			}
		}
	}
	return dst, added
}

// Rebuild flattens the entire visible tree into the alternate buffer and
// refreshes all branch descendant counts.
func (vp *VisibleProjection) Rebuild(t *Tree, open Set) []Key {
	return vp.rebuild(t, open, true)
}

func (vp *VisibleProjection) rebuild(t *Tree, open Set, pin bool) []Key {
	if vp == nil {
		return nil
	}
	clear(vp.visDesc)
	clear(vp.openKids)
	vp.fallbackIndex = nil

	nextIdx := vp.nextSlot()
	prevLen := len(vp.buf[nextIdx])
	dst := vp.buf[nextIdx][:0]
	if t != nil && len(t.rootOrder) > 0 {
		dst, _ = vp.appendSubtree(t, open, "", t.rootOrder, dst)
	}
	if len(dst) < prevLen {
		clear(vp.buf[nextIdx][len(dst):prevLen])
	}
	if cap(dst) > 4*len(dst) && cap(dst) > 1024 {
		trimmed := make([]Key, len(dst))
		copy(trimmed, dst)
		dst = trimmed
	}
	vp.buf[nextIdx] = dst
	vp.active = nextIdx
	if pin {
		vp.pinned = nextIdx
	}
	vp.valid = true
	if len(dst) == 0 {
		return nil
	}
	return dst
}

// ApplyBranch updates the flattened slice for a single branch whose disclosure
// state, child order, or trailing load notice changed. It writes into a non-
// pinned scratch buffer so any number of consecutive ApplyBranch calls after
// Keys or Rebuild leave the previously published slice untouched.
func (vp *VisibleProjection) ApplyBranch(t *Tree, open Set, id string) ([]Key, bool) {
	if vp == nil || !vp.valid || t == nil || id == "" {
		return vp.rebuild(t, open, false), true
	}
	old := vp.buf[vp.active]
	oldDelCount := vp.visDesc[id]
	rowKey := RowKey(id)
	wantOpen := open != nil && open.Has(rowKey) && len(t.order[id]) > 0
	if oldDelCount == 0 && !wantOpen {
		return vp.activeKeys(), false
	}
	n := t.nodes[id]
	if n == nil {
		return vp.rebuild(t, open, false), true
	}
	idx := vp.IndexOf(t, rowKey)
	if idx < 0 || idx >= len(old) || StripTokenPrefix(old[idx]) != rowKey {
		// Hidden inside a collapsed ancestor (or out of sync).
		if oldDelCount == 0 {
			return vp.activeKeys(), false
		}
		return vp.rebuild(t, open, false), true
	}
	if oldDelCount < 0 || idx+1+oldDelCount > len(old) {
		return vp.rebuild(t, open, false), true
	}

	vp.clearSubtreeDesc(n.Parent, id)
	inserted := vp.scratch[:0]
	if wantOpen {
		var sub int
		inserted, sub = vp.appendSubtree(t, open, id, t.order[id], inserted)
		if sub > 0 {
			vp.setVisDesc(n.Parent, id, sub)
		}
	}
	delta := len(inserted) - oldDelCount
	if delta == 0 && tokensEqualKeys(old[idx+1:idx+1+oldDelCount], inserted) {
		clear(inserted)
		vp.scratch = inserted[:0]
		return vp.activeKeys(), false
	}

	// Preserve existing volatile snapshot prefixes on unchanged leading
	// siblings in the replaced span so notice-only updates do not spuriously
	// remount mounted sibling rows.
	if oldDelCount > 0 && len(inserted) > 0 {
		oldSpan := old[idx+1 : idx+1+oldDelCount]
		common := min(len(oldSpan), len(inserted))
		for i := range common {
			if oldSpan[i] != inserted[i] && StripTokenPrefix(oldSpan[i]) == inserted[i] {
				inserted[i] = oldSpan[i]
			}
		}
	}

	// Propagate visible descendant count delta up the visible ancestor chain.
	if delta != 0 {
		for p := n.Parent; p != ""; {
			pn := t.nodes[p]
			if pn == nil {
				break
			}
			vp.visDesc[p] += delta
			p = pn.Parent
		}
	}

	newLen := len(old) + delta
	nextIdx := vp.nextSlot()
	prevNextLen := len(vp.buf[nextIdx])
	next := vp.buf[nextIdx]
	if cap(next) < newLen {
		next = make([]Key, newLen)
	} else {
		next = next[:newLen]
	}
	copy(next[:idx+1], old[:idx+1])
	copy(next[idx+1:idx+1+len(inserted)], inserted)
	copy(next[idx+1+len(inserted):], old[idx+1+oldDelCount:])
	if newLen < prevNextLen && cap(next) >= prevNextLen {
		clear(next[:prevNextLen][newLen:prevNextLen])
	}
	clear(inserted)
	vp.scratch = inserted[:0]

	vp.buf[nextIdx] = next
	vp.active = nextIdx
	vp.fallbackIndex = nil
	if len(next) == 0 {
		return nil, true
	}
	return next, true
}

// StampKeys prefixes only the specified visible keys with prefix in the active
// buffer, copying to a non-pinned buffer first when needsCopy is true so any
// slice already held by the caller stays immutable. It returns the resulting
// slice and whether any entry was updated.
func (vp *VisibleProjection) StampKeys(t *Tree, prefix string, keys func(yield func(Key) bool), needsCopy bool) ([]Key, bool) {
	if vp == nil || !vp.valid || t == nil || prefix == "" || keys == nil {
		return vp.activeKeys(), false
	}
	active := vp.buf[vp.active]
	if len(active) == 0 {
		return nil, false
	}
	copied := !needsCopy
	stamped := false
	for k := range keys {
		idx := vp.IndexOf(t, k)
		if idx < 0 || idx >= len(active) {
			continue
		}
		if !copied {
			nextIdx := vp.nextSlot()
			prevNextLen := len(vp.buf[nextIdx])
			next := vp.buf[nextIdx]
			if cap(next) < len(active) {
				next = make([]Key, len(active))
			} else {
				next = next[:len(active)]
			}
			copy(next, active)
			if len(active) < prevNextLen && cap(next) >= prevNextLen {
				clear(next[:prevNextLen][len(active):prevNextLen])
			}
			vp.buf[nextIdx] = next
			vp.active = nextIdx
			active = next
			copied = true
		}
		active[idx] = prefix + k
		stamped = true
	}
	if len(active) == 0 {
		return nil, stamped
	}
	return active, stamped
}

func (vp *VisibleProjection) buildAndLookupFallback(key Key) int {
	if vp.fallbackIndex == nil {
		active := vp.buf[vp.active]
		m := make(map[Key]int, len(active))
		for i, k := range active {
			m[StripTokenPrefix(k)] = i
		}
		vp.fallbackIndex = m
	}
	if i, ok := vp.fallbackIndex[key]; ok {
		return i
	}
	return -1
}

// IndexOf returns the zero-based visible index of key in the published slice,
// or -1 when key is hidden or absent.
func (vp *VisibleProjection) IndexOf(t *Tree, key Key) int {
	if vp == nil || !vp.valid || t == nil || key == "" {
		return -1
	}
	if vp.fallbackIndex != nil {
		if i, ok := vp.fallbackIndex[key]; ok {
			return i
		}
		return -1
	}
	id := KeyRowID(key)
	if id == "" {
		return -1
	}
	n := t.nodes[id]
	if n == nil {
		return -1
	}
	if IsNoticeKey(key) {
		kids := t.order[id]
		if len(kids) == 0 || kids[len(kids)-1] != key {
			return -1
		}
		desc, ok := vp.visDesc[id]
		if !ok || desc <= 0 {
			return -1
		}
		parentIdx := vp.IndexOf(t, RowKey(id))
		if parentIdx < 0 {
			return -1
		}
		return parentIdx + desc
	}

	idx := 0
	for cur := n; cur != nil; {
		if cur.siblingPos <= 0 {
			return -1
		}
		idx += cur.siblingPos - 1
		parentID := cur.Parent
		if kids := vp.openKids[parentID]; len(kids) > 0 {
			if len(kids) > maxLinearOpenKids {
				return vp.buildAndLookupFallback(key)
			}
			for _, kidID := range kids {
				if kn := t.nodes[kidID]; kn != nil && kn.siblingPos > 0 && kn.siblingPos < cur.siblingPos {
					idx += vp.visDesc[kidID]
				}
			}
		}
		if parentID == "" {
			break
		}
		if _, openParent := vp.visDesc[parentID]; !openParent {
			return -1
		}
		idx++
		cur = t.nodes[parentID]
	}
	return idx
}
