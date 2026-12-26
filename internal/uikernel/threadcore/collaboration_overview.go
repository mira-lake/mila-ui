package threadcore

// OverviewCollabMeta holds the UI-free identity and hierarchy fields of an
// overview collaborator row.
type OverviewCollabMeta struct {
	ID       string
	ParentID string
	Title    string
}

// OverviewCollabIndex stores indexed parent-child adjacency and cycle-safe
// descendant counts for Overview's collaboration tree.
type OverviewCollabIndex struct {
	IndexByID   map[string]int
	Children    map[string][]string
	Descendants map[string]int
}

// BuildOverviewCollabIndex indexes collaborators by non-empty unique ID (first
// occurrence wins) and computes cycle-safe descendant counts. Counts for
// unreachable cycles omit back edges and depend on traversal order.
func BuildOverviewCollabIndex(count int, metaAt func(int) OverviewCollabMeta) OverviewCollabIndex {
	idx := OverviewCollabIndex{
		IndexByID:   make(map[string]int, count),
		Children:    make(map[string][]string, count+1),
		Descendants: make(map[string]int, count),
	}
	orderedIDs := make([]string, 0, count)
	for i := range count {
		m := metaAt(i)
		if m.ID == "" {
			continue
		}
		if _, exists := idx.IndexByID[m.ID]; exists {
			continue
		}
		idx.IndexByID[m.ID] = i
		orderedIDs = append(orderedIDs, m.ID)
		idx.Children[m.ParentID] = append(idx.Children[m.ParentID], m.ID)
	}
	state := make(map[string]uint8, len(orderedIDs)) // 1=visiting, 2=done
	var countDesc func(id string) int
	countDesc = func(id string) int {
		if state[id] == 2 {
			return idx.Descendants[id]
		}
		if state[id] == 1 {
			return 0
		}
		state[id] = 1
		total := 0
		for _, child := range idx.Children[id] {
			if state[child] == 1 {
				continue
			}
			total += 1 + countDesc(child)
		}
		state[id] = 2
		idx.Descendants[id] = total
		return total
	}
	for _, id := range orderedIDs {
		countDesc(id)
	}
	return idx
}

// CountVisibleOverviewCollabs returns the number of expanded rows visible in
// idx starting from the root bucket (""), guarding against cycles.
func CountVisibleOverviewCollabs(idx OverviewCollabIndex, isOpen func(id string) bool) int {
	visiting := make(map[string]bool)
	var count func(parent string) int
	count = func(parent string) int {
		total := 0
		for _, id := range idx.Children[parent] {
			if visiting[id] {
				continue
			}
			visiting[id] = true
			total++
			if isOpen != nil && isOpen(id) {
				total += count(id)
			}
			delete(visiting, id)
		}
		return total
	}
	return count("")
}

// ProjectOverviewCollab filters idx by case-insensitive substring query on
// titles, returning matching root IDs and a child-projection map preserving
// ancestor chains for matched descendants. Treat results as read-only. An
// empty query borrows the index's child map and slices.
func ProjectOverviewCollab(idx OverviewCollabIndex, query string, titleByID func(id string) string) (roots []string, children map[string][]string) {
	needle := NormalizeQuery(query)
	if needle == "" {
		return idx.Children[""], idx.Children
	}
	projection := make(map[string][]string)
	visiting := make(map[string]bool)
	var project func(string) bool
	project = func(id string) bool {
		if visiting[id] {
			return false
		}
		visiting[id] = true
		defer delete(visiting, id)
		for _, child := range idx.Children[id] {
			if project(child) {
				projection[id] = append(projection[id], child)
			}
		}
		return ContainsFold(titleByID(id), needle) || len(projection[id]) > 0
	}
	for _, root := range idx.Children[""] {
		if project(root) {
			roots = append(roots, root)
		}
	}
	return roots, projection
}

// OverviewCollabAncestors returns the cycle-safe ancestor ID chain of targetID
// (excluding targetID itself) from immediate parent outward in O(count + depth).
func OverviewCollabAncestors(count int, metaAt func(int) OverviewCollabMeta, targetID string) []string {
	if targetID == "" || count == 0 {
		return nil
	}
	parentByID := make(map[string]string, count)
	for i := range count {
		m := metaAt(i)
		if m.ID == "" {
			continue
		}
		if _, exists := parentByID[m.ID]; !exists {
			parentByID[m.ID] = m.ParentID
		}
	}
	var ancestors []string
	visited := map[string]bool{targetID: true}
	for parent := parentByID[targetID]; parent != "" && !visited[parent]; parent = parentByID[parent] {
		visited[parent] = true
		ancestors = append(ancestors, parent)
	}
	return ancestors
}

// FindOverviewCollaboratorIndex locates ref first by exact ID match, then by
// exact Title match, returning -1 when absent or ref is empty.
func FindOverviewCollaboratorIndex(count int, metaAt func(int) OverviewCollabMeta, ref string) int {
	if ref == "" {
		return -1
	}
	titleMatch := -1
	for i := range count {
		m := metaAt(i)
		if m.ID == ref {
			return i
		}
		if titleMatch < 0 && m.Title == ref {
			titleMatch = i
		}
	}
	return titleMatch
}
