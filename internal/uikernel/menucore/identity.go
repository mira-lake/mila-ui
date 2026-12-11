package menucore

import "strconv"

const (
	// smallTrackLimit uses an inline stack-resident array before promoting to a
	// map so small menus avoid heap allocations while large menus stay O(N).
	smallTrackLimit = 16
	// maxRetainedTrackEntries caps map capacity retained across resets so a
	// single oversized menu never pins a large backing table indefinitely.
	maxRetainedTrackEntries = 256
)

// IdentityKey uniquely identifies a menu group, entry, footer action, or row
// action by caller ID and 1-based duplicate occurrence so live lookups remain
// stable across in-place reorders and distinguish duplicate or empty IDs.
type IdentityKey struct {
	ID         string
	Occurrence int
}

// Valid reports whether k represents a concrete 1-based identity occurrence.
func (k IdentityKey) Valid() bool {
	return k.Occurrence > 0
}

// EncodeWidgetKey maps any (ID, Occurrence) pair injectively to a stable widget
// key. Non-empty unique IDs that do not start with a NUL sentinel return k.ID
// directly with zero allocations; duplicate, empty, or sentinel-prefixed IDs
// receive a NUL-prefixed occurrence encoding that cannot collide with Set A.
func EncodeWidgetKey(k IdentityKey) string {
	if k.Occurrence == 1 && k.ID != "" && k.ID[0] != '\x00' {
		return k.ID
	}
	return "\x00" + strconv.Itoa(k.Occurrence) + ":" + k.ID
}

// ActionItemKey encodes an action item's object ID, occurrence, and action ID
// into a collision-free widget key. Prefixing len(objectID) prevents collisions
// with the reserved "am-cancel" key (whose fourth byte is not a digit) and
// between arbitrary object/action IDs containing colons.
func ActionItemKey(objectID string, k IdentityKey) string {
	return "am-" + strconv.Itoa(len(objectID)) + ":" + objectID + ":" + strconv.Itoa(k.Occurrence) + ":" + k.ID
}

type occurrenceEntry struct {
	id    string
	count int
}

// OccurrenceTracker assigns 1-based IdentityKeys in O(1) amortized time.
// Small menus stay allocation-free in an inline table; larger menus promote to
// a map that is cleared on Reset (releasing all host strings) and dropped if
// peak cardinality exceeds maxRetainedTrackEntries.
type OccurrenceTracker struct {
	small     [smallTrackLimit]occurrenceEntry
	smallLen  int
	overflow  map[string]int
	peakCount int
}

// Next records one occurrence of id and returns its 1-based IdentityKey.
func (t *OccurrenceTracker) Next(id string) IdentityKey {
	if t.overflow == nil {
		for i := range t.smallLen {
			if t.small[i].id == id {
				t.small[i].count++
				return IdentityKey{ID: id, Occurrence: t.small[i].count}
			}
		}
		if t.smallLen < smallTrackLimit {
			t.small[t.smallLen] = occurrenceEntry{id: id, count: 1}
			t.smallLen++
			return IdentityKey{ID: id, Occurrence: 1}
		}
		t.overflow = make(map[string]int, smallTrackLimit*2)
		for i := range t.smallLen {
			t.overflow[t.small[i].id] = t.small[i].count
		}
		clear(t.small[:t.smallLen])
		t.smallLen = 0
	}
	occ := t.overflow[id] + 1
	t.overflow[id] = occ
	if len(t.overflow) > t.peakCount {
		t.peakCount = len(t.overflow)
	}
	return IdentityKey{ID: id, Occurrence: occ}
}

// Reset clears all tracked IDs so no host strings stay pinned in the inline
// buffer or map buckets, and drops oversized maps to bound retained memory.
func (t *OccurrenceTracker) Reset() {
	if t.smallLen > 0 {
		clear(t.small[:t.smallLen])
		t.smallLen = 0
	}
	if t.overflow != nil {
		clear(t.overflow)
		if t.peakCount > maxRetainedTrackEntries {
			t.overflow = nil
		}
	}
	t.peakCount = 0
}

// PathStep addresses one entry inside one group at a single menu level by
// immutable IdentityKeys rather than mutable slice indices.
type PathStep struct {
	Group IdentityKey
	Entry IdentityKey
}

// EntryPath addresses a menu entry from its panel root. Direct entries populate
// only Root with zero heap allocations; search-promoted descendant leaves store
// additional hops in Deep.
type EntryPath struct {
	Root PathStep
	Deep []PathStep
}

// ActionStep addresses one ActionItem inside a specific section (0..3) at one
// action-menu level by immutable IdentityKey.
type ActionStep struct {
	Section int
	Key     IdentityKey
}

// ActionPath addresses an ActionItem from its action-menu root. Root actions
// populate only Root with zero heap allocations; submenu actions append hops
// in Deep.
type ActionPath struct {
	Root ActionStep
	Deep []ActionStep
}

// FindOccurrenceIndex resolves key in a sequence of count elements using idAt,
// returning the matching index or -1 when absent.
func FindOccurrenceIndex(count int, key IdentityKey, idAt func(int) string) int {
	if count <= 0 || !key.Valid() || idAt == nil {
		return -1
	}
	occ := 0
	for i := range count {
		if idAt(i) == key.ID {
			occ++
			if occ == key.Occurrence {
				return i
			}
		}
	}
	return -1
}

func findSectionActionIndex(count, section int, key IdentityKey, infoAt func(int) (int, string)) int {
	if count <= 0 || !ValidActionSection(section) || !key.Valid() || infoAt == nil {
		return -1
	}
	occ := 0
	for i := range count {
		sec, id := infoAt(i)
		if sec != section {
			continue
		}
		if id == key.ID {
			occ++
			if occ == key.Occurrence {
				return i
			}
		}
	}
	return -1
}

// PrependEntryPath prepends ancestorSteps from the menu root onto path. When
// ancestorSteps is empty, path is returned unchanged with zero allocations.
func PrependEntryPath(ancestorSteps []PathStep, path EntryPath) EntryPath {
	if len(ancestorSteps) == 0 {
		return path
	}
	deep := make([]PathStep, 0, len(ancestorSteps)+len(path.Deep))
	deep = append(deep, ancestorSteps[1:]...)
	deep = append(deep, path.Root)
	deep = append(deep, path.Deep...)
	return EntryPath{Root: ancestorSteps[0], Deep: deep}
}

// ResolveGroupPath walks ancestorSteps from root groups through live Children
// slices by immutable IdentityKeys, verifying every ancestor exists, is not
// disabled, and still has children, then resolves targetGroup in the final
// group slice.
func ResolveGroupPath[G, E any](
	groups []G,
	ancestorSteps []PathStep,
	targetGroup IdentityKey,
	groupID func(*G) string,
	groupItems func(*G) []E,
	entryID func(*E) string,
	entryDisabled func(*E) bool,
	entryChildren func(*E) []G,
) *G {
	if groupID == nil {
		return nil
	}
	curGroups := groups
	if len(ancestorSteps) > 0 {
		if groupItems == nil || entryID == nil || entryChildren == nil {
			return nil
		}
		for _, step := range ancestorSteps {
			gi := FindOccurrenceIndex(len(curGroups), step.Group, func(i int) string { return groupID(&curGroups[i]) })
			if gi < 0 {
				return nil
			}
			items := groupItems(&curGroups[gi])
			ii := FindOccurrenceIndex(len(items), step.Entry, func(i int) string { return entryID(&items[i]) })
			if ii < 0 {
				return nil
			}
			ent := &items[ii]
			if entryDisabled != nil && entryDisabled(ent) {
				return nil
			}
			children := entryChildren(ent)
			if len(children) == 0 {
				return nil
			}
			curGroups = children
		}
	}
	gi := FindOccurrenceIndex(len(curGroups), targetGroup, func(i int) string { return groupID(&curGroups[i]) })
	if gi < 0 {
		return nil
	}
	return &curGroups[gi]
}

// AppendActionPath constructs an immutable ActionPath for step under parent.
// Root actions (len(parent) == 0) allocate zero heap memory.
func AppendActionPath(parent []ActionStep, step ActionStep) ActionPath {
	if len(parent) == 0 {
		return ActionPath{Root: step}
	}
	deep := make([]ActionStep, len(parent))
	copy(deep, parent[1:])
	deep[len(parent)-1] = step
	return ActionPath{Root: parent[0], Deep: deep}
}

// ResolveEntryPath walks path through live groups and nested Children slices by
// immutable IdentityKeys. It returns a pointer to the live target entry (or nil
// when any hop vanished) and whether any ancestor along the path is disabled.
func ResolveEntryPath[G, E any](
	groups []G,
	path EntryPath,
	groupID func(*G) string,
	groupItems func(*G) []E,
	entryID func(*E) string,
	entryDisabled func(*E) bool,
	entryChildren func(*E) []G,
) (entry *E, ancestorDisabled bool) {
	if groupID == nil || groupItems == nil || entryID == nil {
		return nil, false
	}
	resolveStep := func(gs []G, step PathStep) *E {
		gi := FindOccurrenceIndex(len(gs), step.Group, func(i int) string { return groupID(&gs[i]) })
		if gi < 0 {
			return nil
		}
		items := groupItems(&gs[gi])
		ii := FindOccurrenceIndex(len(items), step.Entry, func(i int) string { return entryID(&items[i]) })
		if ii < 0 {
			return nil
		}
		return &items[ii]
	}
	cur := resolveStep(groups, path.Root)
	if cur == nil {
		return nil, false
	}
	for _, step := range path.Deep {
		if entryDisabled != nil && entryDisabled(cur) {
			ancestorDisabled = true
		}
		if entryChildren == nil {
			return nil, ancestorDisabled
		}
		children := entryChildren(cur)
		if len(children) == 0 {
			return nil, ancestorDisabled
		}
		cur = resolveStep(children, step)
		if cur == nil {
			return nil, ancestorDisabled
		}
	}
	return cur, ancestorDisabled
}

// ResolveActionPath walks path through live ActionItems by section and
// immutable IdentityKey. Any missing, disabled, non-submenu, or out-of-section
// ancestor aborts resolution and returns nil.
func ResolveActionPath[A any](
	actions []A,
	path ActionPath,
	info func(*A) (section int, id string, disabled bool, children []A),
) *A {
	if info == nil {
		return nil
	}
	resolveStep := func(list []A, step ActionStep) *A {
		idx := findSectionActionIndex(len(list), step.Section, step.Key, func(i int) (int, string) {
			sec, id, _, _ := info(&list[i])
			return sec, id
		})
		if idx < 0 {
			return nil
		}
		return &list[idx]
	}
	cur := resolveStep(actions, path.Root)
	if cur == nil {
		return nil
	}
	for _, step := range path.Deep {
		sec, _, disabled, children := info(cur)
		if disabled || len(children) == 0 || !ValidActionSection(sec) {
			return nil
		}
		cur = resolveStep(children, step)
		if cur == nil {
			return nil
		}
	}
	return cur
}
