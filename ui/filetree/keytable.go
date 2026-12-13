package filetree

import (
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"
)

// itemKeyTable maps Item values bijectively onto compact string keys for
// filetreecore and ui.TreeBase[string, string].
//
// Fast path: before any key eviction (epoch == 0), when an item belongs to
// singleRef, has a non-empty ID without NUL bytes, and no distinct path has
// already claimed that ID, its key is item.ID directly (zero string
// allocations). Multi-ref origins, same-ID/distinct-path siblings, in-place
// path renames, IDs containing NUL, and any post-eviction intern use an
// epoch- and origin-tagged encoding so previously published row keys are never
// reassigned to a different Item.
type itemKeyTable struct {
	singleRef FileRef
	nextRefID uint64
	epoch     uint64
	refID     map[FileRef]uint64
	byKey     map[string]Item
	keyOf     map[Item]string
}

func (t *itemKeyTable) init(singleRef FileRef) {
	t.singleRef = fileTreeSource(singleRef)
	t.nextRefID = 0
	t.epoch = 0
	t.refID = nil
	t.byKey = make(map[string]Item)
	t.keyOf = make(map[Item]string)
}

func (t *itemKeyTable) originIndex(origin FileRef) uint64 {
	if origin == t.singleRef {
		return 0
	}
	if t.refID == nil {
		t.refID = make(map[FileRef]uint64, 4)
	}
	if idx, ok := t.refID[origin]; ok {
		return idx
	}
	t.nextRefID++
	t.refID[origin] = t.nextRefID
	return t.nextRefID
}

func (t *itemKeyTable) intern(item Item) string {
	if item == (Item{}) || item.ID == "" {
		return ""
	}
	if k, ok := t.keyOf[item]; ok {
		return k
	}
	if t.byKey == nil {
		t.byKey = make(map[string]Item)
		t.keyOf = make(map[Item]string)
	}
	orig := fileTreeSource(item.Ref)
	if t.epoch == 0 && orig == t.singleRef && strings.IndexByte(item.ID, '\x00') < 0 {
		if _, taken := t.byKey[item.ID]; !taken {
			k := item.ID
			t.keyOf[item] = k
			t.byKey[k] = item
			return k
		}
	}
	idx := t.originIndex(orig)
	k := "\x00" + strconv.FormatUint(t.epoch, 36) + ":" + strconv.FormatUint(idx, 36) + ":" + strconv.Itoa(len(item.ID)) + ":" + item.ID + ":" + item.Ref.Path
	t.keyOf[item] = k
	t.byKey[k] = item
	return k
}

func (t *itemKeyTable) lookup(item Item) (string, bool) {
	if t == nil || item == (Item{}) || len(t.keyOf) == 0 {
		return "", false
	}
	k, ok := t.keyOf[item]
	return k, ok
}

func (t *itemKeyTable) item(key string) Item {
	if t == nil || key == "" || len(t.byKey) == 0 {
		return Item{}
	}
	return t.byKey[key]
}

func (t *itemKeyTable) stable(key string) string {
	it, ok := t.byKey[key]
	if !ok || it.ID == "" {
		return ""
	}
	orig := fileTreeSource(it.Ref)
	if orig == t.singleRef && strings.IndexByte(it.ID, '\x00') < 0 {
		return it.ID
	}
	return "\x00" + strconv.FormatUint(t.originIndex(orig), 36) + ":" + it.ID
}

func (t *itemKeyTable) prune(keep func(string) bool) {
	if t == nil || len(t.byKey) <= 64 {
		return
	}
	evicted := false
	for k, it := range t.byKey {
		if !keep(k) {
			delete(t.byKey, k)
			delete(t.keyOf, it)
			evicted = true
		}
	}
	if !evicted {
		return
	}
	t.epoch++
	if len(t.refID) == 0 {
		return
	}
	liveOrigins := make(map[FileRef]struct{}, len(t.refID))
	for _, it := range t.byKey {
		orig := fileTreeSource(it.Ref)
		if orig != t.singleRef {
			liveOrigins[orig] = struct{}{}
		}
	}
	for orig := range t.refID {
		if _, ok := liveOrigins[orig]; !ok {
			delete(t.refID, orig)
		}
	}
}

// stringSet is a plain Go set implementing filetreecore.Set without touching
// reactive sets inside owned scopes or outside windows.
type stringSet struct {
	items map[string]struct{}
}

// Has reports whether k is present in the set.
func (set *stringSet) Has(k string) bool {
	if set == nil || len(set.items) == 0 {
		return false
	}
	_, ok := set.items[k]
	return ok
}

// Len returns the number of entries in the set.
func (set *stringSet) Len() int {
	if set == nil {
		return 0
	}
	return len(set.items)
}

// ForEach visits every key in the set until fn returns false.
func (set *stringSet) ForEach(fn func(string) bool) {
	if set == nil || len(set.items) == 0 || fn == nil {
		return
	}
	for k := range set.items {
		if !fn(k) {
			return
		}
	}
}

// Add inserts a non-empty key into the set.
func (set *stringSet) Add(k string) {
	if k == "" {
		return
	}
	if set.items == nil {
		set.items = make(map[string]struct{})
	}
	set.items[k] = struct{}{}
}

// Remove deletes k from the set.
func (set *stringSet) Remove(k string) {
	if set != nil && set.items != nil {
		delete(set.items, k)
	}
}

// Clear removes all keys from the set.
func (set *stringSet) Clear() {
	if set != nil && set.items != nil {
		clear(set.items)
	}
}

// Slice returns all keys currently stored in the set.
func (set *stringSet) Slice() []string {
	if set == nil || len(set.items) == 0 {
		return nil
	}
	out := make([]string, 0, len(set.items))
	for k := range set.items {
		out = append(out, k)
	}
	return out
}

// EqualSet reports whether set contains the exact same keys as other.
func (set *stringSet) EqualSet(other *ui.Set[string]) bool {
	if other == nil {
		return set.Len() == 0
	}
	if set.Len() != other.PeekLen() {
		return false
	}
	for k := range set.items {
		if !other.PeekHas(k) {
			return false
		}
	}
	return true
}

// CopyFromReactive replaces set with a snapshot of src without subscribing.
func (set *stringSet) CopyFromReactive(src *ui.Set[string]) {
	set.Clear()
	if src == nil || src.PeekLen() == 0 {
		return
	}
	if set.items == nil {
		set.items = make(map[string]struct{}, src.PeekLen())
	}
	for _, k := range src.PeekKeys() {
		set.items[k] = struct{}{}
	}
}

func syncReactiveSet(dst *ui.Set[string], src *stringSet) {
	if dst == nil {
		return
	}
	if src.EqualSet(dst) {
		return
	}
	if src == nil || src.Len() == 0 {
		dst.Clear()
		return
	}
	keys := make([]string, 0, src.Len())
	for k := range src.items {
		keys = append(keys, k)
	}
	dst.Replace(keys...)
}

func equalStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func cloneStrings(src []string) []string {
	if src == nil {
		return nil
	}
	out := make([]string, len(src))
	copy(out, src)
	return out
}

func equalItems(a, b []Item) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func cloneItems(src []Item) []Item {
	if src == nil {
		return nil
	}
	out := make([]Item, len(src))
	copy(out, src)
	return out
}

func equalNodePtrs(a, b []*FileNode) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
