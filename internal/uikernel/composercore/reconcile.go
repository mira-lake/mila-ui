package composercore

import (
	"index/suffixarray"
	"slices"
	"sort"
)

// ReconcileRefs reconciles previously tracked references against the current
// draft text when prior edit provenance is unavailable.
//
// References claim free occurrences in their original byte order, with input
// order breaking ties. Repeated bindings require a unique, ordered placement
// of the entire group. A single binding prefers the nearest free occurrence.
func ReconcileRefs(text string, prev []TrackedRef) []TrackedRef {
	if text == "" || len(prev) == 0 {
		return nil
	}
	order := make([]int, 0, len(prev))
	for i := range prev {
		if prev[i].Token != "" {
			order = append(order, i)
		}
	}
	if len(order) == 0 {
		return nil
	}
	sort.SliceStable(order, func(i, j int) bool { return prev[order[i]].ByteStart < prev[order[j]].ByteStart })
	type tokenKey struct {
		trigger TriggerKind
		token   string
	}
	keyOf := func(i int) tokenKey { return tokenKey{prev[i].Trigger, prev[i].Token} }
	groups := make(map[tokenKey][]int)
	for _, i := range order {
		key := keyOf(i)
		groups[key] = append(groups[key], i)
	}

	index := suffixarray.New([]byte(text))
	claimed := make([]bool, len(text))
	moved := make([]TrackedRef, len(prev))
	for _, i := range order {
		key := keyOf(i)
		ids := groups[key]
		if i == ids[0] {
			starts := refPlacements(text, index, claimed, prev[i], len(ids))
			if len(starts) == 0 {
				continue
			}
			for j, id := range ids {
				moved[id] = prev[id]
				moved[id].ByteStart = starts[j]
				moved[id].ByteEnd = starts[j] + len(key.token)
			}
		}
		r := moved[i]
		if r.Token == "" {
			continue
		}
		if slices.Contains(claimed[r.ByteStart:r.ByteEnd], true) {
			// Another token between two members in the old draft claimed this
			// occurrence. Release earlier members and discard the rest together.
			for _, id := range ids {
				if id == i {
					break
				}
				clear(claimed[moved[id].ByteStart:moved[id].ByteEnd])
			}
			for _, id := range ids {
				moved[id] = TrackedRef{}
			}
			continue
		}
		for j := r.ByteStart; j < r.ByteEnd; j++ {
			claimed[j] = true
		}
	}
	return ValidateRefs(text, moved)
}

// refPlacements advances a single cursor over claimed bytes so overlapping
// matches of the same token never rescan a free run.
func refPlacements(text string, index *suffixarray.Index, claimed []bool, ref TrackedRef, count int) []int {
	starts := index.Lookup([]byte(ref.Token), -1)
	slices.Sort(starts)
	free := starts[:0]
	checked := 0
	for _, start := range starts {
		end := start + len(ref.Token)
		if !isUTF8Boundary(text, start) || !isUTF8Boundary(text, end) || !validRefBoundaries(text, start, end, ref.Trigger) {
			continue
		}
		checked = max(checked, start)
		for checked < end && !claimed[checked] {
			checked++
		}
		if checked == end {
			free = append(free, start)
		}
	}
	if count > 1 {
		return uniquePlacement(free, len(ref.Token), count)
	}
	if len(free) < 2 {
		return free
	}
	anchor := min(len(text), max(0, ref.ByteStart))
	best := free[0]
	for _, pos := range free[1:] {
		if absInt(pos-anchor) < absInt(best-anchor) {
			best = pos
		}
	}
	free[0] = best
	return free[:1]
}

// uniquePlacement compares the earliest and latest maximum sets of disjoint
// equal-width matches. A difference leaves at least one binding ambiguous.
func uniquePlacement(starts []int, width, count int) []int {
	if len(starts) < count {
		return nil
	}
	if len(starts) == count {
		for i := 1; i < count; i++ {
			if starts[i] < starts[i-1]+width {
				return nil
			}
		}
		return starts
	}
	chosen := make([]int, 0, count)
	end := 0
	for _, start := range starts {
		if start < end {
			continue
		}
		if len(chosen) == count {
			return nil
		}
		chosen = append(chosen, start)
		end = start + width
	}
	if len(chosen) < count {
		return nil
	}
	next := starts[len(starts)-1] + width
	for i, j := len(starts)-1, count-1; i >= 0 && j >= 0; i-- {
		start := starts[i]
		if start+width > next {
			continue
		}
		if start != chosen[j] {
			return nil
		}
		next = start
		j--
	}
	return chosen
}

func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}
