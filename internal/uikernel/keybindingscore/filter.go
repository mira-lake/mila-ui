package keybindingscore

import (
	"strings"

	"github.com/mira-lake/mila-ui/internal/uikernel/shortcutcore"
)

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
	if canon := item.Chord.String(shortcutcore.HostEnv{}); canon != "" {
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

// GroupFiltered groups matching items under their groups while reusing g's
// internal per-group index slices. Declared groups appear first in order
// (deduplicated by ID), followed by any undeclared item groups in encounter
// order. It returns the ordered group IDs, a map from declared group ID to its
// index in [0, groupCount), and the total count of matched items.
func (g *GroupIndex) GroupFiltered(
	groupCount int,
	groupAt func(i int) (id, title string, terms []string),
	itemCount int,
	itemGroup func(i int) string,
	match func(itemIdx int, groupTitle string, groupTerms []string) bool,
) (order []string, groupIndex map[string]int, matchedTotal int) {
	if g == nil {
		return nil, nil, 0
	}
	groupIndex = make(map[string]int, groupCount)
	order = make([]string, 0, groupCount)
	seen := make(map[string]struct{}, groupCount)
	for i := range groupCount {
		id, _, _ := groupAt(i)
		if _, dup := seen[id]; dup {
			continue
		}
		seen[id] = struct{}{}
		groupIndex[id] = i
		order = append(order, id)
	}
	if g.grouped == nil {
		g.grouped = make(map[string][]int, len(order))
	} else {
		for k, v := range g.grouped {
			g.grouped[k] = v[:0]
		}
	}
	for i := range itemCount {
		gid := itemGroup(i)
		groupTitle := gid
		var groupTerms []string
		if idx, declared := groupIndex[gid]; declared {
			_, title, terms := groupAt(idx)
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
	return order, groupIndex, matchedTotal
}
