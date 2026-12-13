package menucore

import "github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"

// IdentityKey uniquely identifies a menu group, entry, footer action, or row
// action by caller ID and 1-based duplicate occurrence so live lookups remain
// stable across in-place reorders and distinguish duplicate or empty IDs.
type IdentityKey = kernelbase.IdentityKey

// OccurrenceTracker assigns 1-based IdentityKeys in O(1) amortized time.
// Small menus stay allocation-free in an inline table; larger menus promote to
// a map that is cleared on Reset (releasing all host strings) and dropped if
// peak cardinality exceeds 256 entries.
type OccurrenceTracker = kernelbase.OccurrenceTracker

// GroupList provides read-only indexed access to one menu level's groups and
// nested submenu groups without copying host slices.
type GroupList interface {
	GroupCount() int
	GroupID(gi int) string
	EntryCount(gi int) int
	EntryID(gi, ii int) string
	EntryDisabled(gi, ii int) bool
	EntryChildren(gi, ii int) GroupList
	SliceKey() any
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

func findSectionActionIndex(list ActionList, section int, key IdentityKey) int {
	if list == nil || !ValidActionSection(section) || !key.Valid() {
		return -1
	}
	n := list.Len()
	occ := 0
	for i := range n {
		meta := list.ActionMetaAt(i)
		if meta.Section != section {
			continue
		}
		if meta.ID == key.ID {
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
// group level. It returns (nil, -1) when any hop or targetGroup is absent.
func ResolveGroupPath(groups GroupList, ancestorSteps []PathStep, targetGroup IdentityKey) (GroupList, int) {
	if groups == nil {
		return nil, -1
	}
	curGroups := groups
	for _, step := range ancestorSteps {
		gi := FindOccurrenceIndex(curGroups.GroupCount(), step.Group, curGroups.GroupID)
		if gi < 0 {
			return nil, -1
		}
		ii := FindOccurrenceIndex(curGroups.EntryCount(gi), step.Entry, func(i int) string {
			return curGroups.EntryID(gi, i)
		})
		if ii < 0 || curGroups.EntryDisabled(gi, ii) {
			return nil, -1
		}
		children := curGroups.EntryChildren(gi, ii)
		if children == nil || children.GroupCount() == 0 {
			return nil, -1
		}
		curGroups = children
	}
	gi := FindOccurrenceIndex(curGroups.GroupCount(), targetGroup, curGroups.GroupID)
	if gi < 0 {
		return nil, -1
	}
	return curGroups, gi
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
// immutable IdentityKeys. It returns the containing GroupList and (groupIdx,
// entryIdx) of the live target entry (or (nil, -1, -1) when any hop vanished)
// along with whether any ancestor along the path is disabled.
func ResolveEntryPath(groups GroupList, path EntryPath) (level GroupList, groupIdx, entryIdx int, ancestorDisabled bool) {
	if groups == nil {
		return nil, -1, -1, false
	}
	resolveStep := func(gs GroupList, step PathStep) (int, int) {
		gi := FindOccurrenceIndex(gs.GroupCount(), step.Group, gs.GroupID)
		if gi < 0 {
			return -1, -1
		}
		ii := FindOccurrenceIndex(gs.EntryCount(gi), step.Entry, func(i int) string {
			return gs.EntryID(gi, i)
		})
		if ii < 0 {
			return -1, -1
		}
		return gi, ii
	}
	cur := groups
	gi, ii := resolveStep(cur, path.Root)
	if gi < 0 {
		return nil, -1, -1, false
	}
	for _, step := range path.Deep {
		if cur.EntryDisabled(gi, ii) {
			ancestorDisabled = true
		}
		children := cur.EntryChildren(gi, ii)
		if children == nil || children.GroupCount() == 0 {
			return nil, -1, -1, ancestorDisabled
		}
		cur = children
		gi, ii = resolveStep(cur, step)
		if gi < 0 {
			return nil, -1, -1, ancestorDisabled
		}
	}
	return cur, gi, ii, ancestorDisabled
}

// ResolveActionPath walks path through live ActionItems by section and
// immutable IdentityKey. Any missing, disabled, non-submenu, or out-of-section
// ancestor aborts resolution and returns (nil, -1).
func ResolveActionPath(actions ActionList, path ActionPath) (ActionList, int) {
	if actions == nil {
		return nil, -1
	}
	cur := actions
	idx := findSectionActionIndex(cur, path.Root.Section, path.Root.Key)
	if idx < 0 {
		return nil, -1
	}
	for _, step := range path.Deep {
		meta := cur.ActionMetaAt(idx)
		if meta.Disabled || !ValidActionSection(meta.Section) || !meta.HasChildren {
			return nil, -1
		}
		children := cur.ActionChildrenAt(idx)
		if children == nil || children.Len() == 0 {
			return nil, -1
		}
		cur = children
		idx = findSectionActionIndex(cur, step.Section, step.Key)
		if idx < 0 {
			return nil, -1
		}
	}
	return cur, idx
}
