package keybindingscore

import "strings"

// Group defines a section header for organizing related keybinding items.
type Group struct {
	ID          string
	Title       string
	SearchTerms []string
}

// ScopeOption describes one selectable "When" context expression.
type ScopeOption struct {
	ID          string
	Label       string
	Description string
}

// RowSlotKey uniquely identifies a per-row slot even when an item has an empty
// or duplicate ID (which falls back to its slice index).
type RowSlotKey struct {
	ID          string
	FallbackIdx int
}

// ResolveRowSlots assigns stable RowSlotKeys and flags empty or duplicate-ID
// rows as invalid so callers can render them read-only without key collisions.
func ResolveRowSlots(n int, idAt func(int) string) ([]RowSlotKey, []bool) {
	slotKeys := make([]RowSlotKey, n)
	invalidRow := make([]bool, n)
	seen := make(map[string]struct{}, n)
	for i := range n {
		id := idAt(i)
		if id == "" {
			slotKeys[i] = RowSlotKey{FallbackIdx: i}
			invalidRow[i] = true
			continue
		}
		if _, dup := seen[id]; dup {
			slotKeys[i] = RowSlotKey{FallbackIdx: i}
			invalidRow[i] = true
			continue
		}
		seen[id] = struct{}{}
		slotKeys[i] = RowSlotKey{ID: id, FallbackIdx: -1}
	}
	return slotKeys, invalidRow
}

// EffectiveDefault returns raw when non-empty, otherwise fallback.
func EffectiveDefault(raw, fallback string) string {
	if raw != "" {
		return raw
	}
	return fallback
}

// EffectiveGroup resolves raw against groups, defaulting to the first group's ID.
func EffectiveGroup(raw string, groups []Group) string {
	if raw != "" {
		return raw
	}
	if len(groups) > 0 {
		return groups[0].ID
	}
	return ""
}

// EffectiveScope resolves raw against scopes, defaulting to the first scope's ID.
func EffectiveScope(raw string, scopes []ScopeOption) string {
	if raw != "" {
		return raw
	}
	if len(scopes) > 0 {
		return scopes[0].ID
	}
	return ""
}

var compactQueryReplacer = strings.NewReplacer(" ", "", "+", "")

// NormalizeQuery lowercases, trims, and produces a compact (space/plus stripped)
// form of query for flexible shortcut search matching.
func NormalizeQuery(query string) (string, string) {
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return "", ""
	}
	return q, compactQueryReplacer.Replace(q)
}

// MatchesCandidate reports whether candidate contains q directly or after
// stripping spaces and "+" separators.
func MatchesCandidate(candidate, q, compactQ string) bool {
	if candidate == "" {
		return false
	}
	low := strings.ToLower(candidate)
	if strings.Contains(low, q) {
		return true
	}
	return compactQ != "" && strings.Contains(compactQueryReplacer.Replace(low), compactQ)
}

// MatchesQueryNormalized matches item metadata, extra search terms, and chord
// labels against pre-normalized query forms produced by NormalizeQuery.
func MatchesQueryNormalized(id, scope, title, groupTitle string, itemTerms, groupTerms, chordLabels []string, q, compactQ string) bool {
	if q == "" {
		return true
	}
	if MatchesCandidate(id, q, compactQ) ||
		MatchesCandidate(scope, q, compactQ) ||
		MatchesCandidate(title, q, compactQ) ||
		MatchesCandidate(groupTitle, q, compactQ) {
		return true
	}
	for _, term := range itemTerms {
		if MatchesCandidate(term, q, compactQ) {
			return true
		}
	}
	for _, term := range groupTerms {
		if MatchesCandidate(term, q, compactQ) {
			return true
		}
	}
	for _, label := range chordLabels {
		if MatchesCandidate(label, q, compactQ) {
			return true
		}
	}
	return false
}

// MatchesQuery reports whether item matches query across its ID, scope, title,
// group title, search terms, canonical chord string, and any extra chord labels.
func MatchesQuery(item Item, groupTitle string, groupSearchTerms, extraChordLabels []string, query string) bool {
	q, compactQ := NormalizeQuery(query)
	if q == "" {
		return true
	}
	var chordLabels []string
	if canon := item.Chord.String(); canon != "" {
		if len(extraChordLabels) == 0 {
			chordLabels = []string{canon}
		} else {
			chordLabels = make([]string, 0, 1+len(extraChordLabels))
			chordLabels = append(chordLabels, canon)
			chordLabels = append(chordLabels, extraChordLabels...)
		}
	} else {
		chordLabels = extraChordLabels
	}
	return MatchesQueryNormalized(item.ID, item.Scope, item.Title, groupTitle, item.SearchTerms, groupSearchTerms, chordLabels, q, compactQ)
}

// GroupIndex reuses per-group matched-item index slices across filter passes.
type GroupIndex struct {
	grouped map[string][]int
}

// Indices returns the matched item indices for groupID from the latest pass.
func (g *GroupIndex) Indices(groupID string) []int {
	if g == nil {
		return nil
	}
	return g.grouped[groupID]
}

// Clear releases retained group buckets.
func (g *GroupIndex) Clear() {
	if g == nil {
		return
	}
	clear(g.grouped)
	g.grouped = nil
}

// GroupFiltered groups items matching query under their groups, preserving
// declared group order and appending any undeclared item groups in encounter order.
func (g *GroupIndex) GroupFiltered(groups []Group, items []Item, query string) ([]string, map[string]Group, int) {
	q, compactQ := NormalizeQuery(query)
	return GroupFilteredFunc(
		g,
		groups,
		func(gr Group) (string, string, []string) { return gr.ID, gr.Title, gr.SearchTerms },
		len(items),
		func(i int) string { return items[i].Group },
		func(i int, groupTitle string, groupTerms []string) bool {
			it := items[i]
			var labels [1]string
			chordLabels := labels[:0]
			if s := it.Chord.String(); s != "" {
				chordLabels = append(chordLabels, s)
			}
			return MatchesQueryNormalized(it.ID, it.Scope, it.Title, groupTitle, it.SearchTerms, groupTerms, chordLabels, q, compactQ)
		},
	)
}

// GroupFilteredFunc groups caller-typed groups and items while reusing g's
// internal per-group index slices.
func GroupFilteredFunc[G any](
	g *GroupIndex,
	groups []G,
	groupInfo func(G) (id, title string, terms []string),
	itemCount int,
	itemGroup func(int) string,
	match func(idx int, groupTitle string, groupTerms []string) bool,
) ([]string, map[string]G, int) {
	groupMap := make(map[string]G, len(groups))
	order := make([]string, 0, len(groups))
	seen := make(map[string]struct{}, len(groups))
	for _, gr := range groups {
		id, _, _ := groupInfo(gr)
		if _, dup := seen[id]; dup {
			continue
		}
		seen[id] = struct{}{}
		groupMap[id] = gr
		order = append(order, id)
	}
	if g.grouped == nil {
		g.grouped = make(map[string][]int, len(order))
	} else {
		for k, v := range g.grouped {
			g.grouped[k] = v[:0]
		}
	}
	matchedTotal := 0
	for i := range itemCount {
		gid := itemGroup(i)
		gr, declared := groupMap[gid]
		groupTitle := gid
		var groupTerms []string
		if declared {
			_, title, terms := groupInfo(gr)
			if title != "" {
				groupTitle = title
			}
			groupTerms = terms
		}
		if match(i, groupTitle, groupTerms) {
			if _, ok := seen[gid]; !ok {
				seen[gid] = struct{}{}
				order = append(order, gid)
			}
			g.grouped[gid] = append(g.grouped[gid], i)
			matchedTotal++
		}
	}
	for k := range g.grouped {
		if _, keep := seen[k]; !keep {
			delete(g.grouped, k)
		}
	}
	return order, groupMap, matchedTotal
}
