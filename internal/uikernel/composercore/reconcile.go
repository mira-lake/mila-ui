package composercore

import (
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

	claimed := make([]bool, len(text))
	moved := make([]TrackedRef, len(prev))
	for _, i := range order {
		key := keyOf(i)
		ids := groups[key]
		if i == ids[0] {
			starts := refPlacements(text, claimed, prev[i], len(ids))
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

// refPlacements scans bytes in order, including overlaps. Both the match
// cursor and the check for claimed bytes advance linearly per distinct token.
func refPlacements(text string, claimed []bool, ref TrackedRef, count int) []int {
	token := ref.Token
	if len(token) > len(text) {
		return nil
	}
	prefix := make([]int, len(token))
	for i, j := 1, 0; i < len(token); i++ {
		j = advanceByte(token, prefix, j, token[i])
		prefix[i] = j
	}
	starts := make([]int, 0, count)
	anchor := min(len(text), max(0, ref.ByteStart))
	checked, matched, alternative := 0, 0, 0
	commandPrefix := 0
	for end := 1; end <= len(text); end++ {
		matched = advanceByte(token, prefix, matched, text[end-1])
		if matched != len(token) {
			continue
		}
		start := end - matched
		matched = prefix[matched-1]
		if !isUTF8Boundary(text, start) || !isUTF8Boundary(text, end) {
			continue
		}
		if ref.Trigger == TriggerCommand {
			// Only indentation can precede a command. Check each prefix byte once.
			if !isStartOfDraft(text[commandPrefix:start]) {
				break
			}
			commandPrefix = start
			if !validTrailingBoundary(text, end) {
				continue
			}
		} else if !validRefBoundaries(text, start, end, ref.Trigger) {
			continue
		}
		checked = max(checked, start)
		for checked < end && !claimed[checked] {
			checked++
		}
		if checked < end {
			continue
		}
		if count == 1 && len(starts) > 0 {
			if absInt(start-anchor) < absInt(starts[0]-anchor) {
				starts[0] = start
			}
			continue
		}
		// Choose the earliest disjoint matches. If the first skipped match
		// can replace the previous choice without touching the next one,
		// there is more than one ordered placement.
		if len(starts) > 0 && start < starts[len(starts)-1]+len(token) {
			if alternative == 0 {
				alternative = end
			}
			continue
		}
		if len(starts) == count || alternative != 0 && alternative <= start {
			return nil
		}
		alternative = 0
		starts = append(starts, start)
	}
	if len(starts) != count || alternative != 0 {
		return nil
	}
	return starts
}

func advanceByte(token string, prefix []int, matched int, ch byte) int {
	for matched > 0 && token[matched] != ch {
		matched = prefix[matched-1]
	}
	if token[matched] == ch {
		matched++
	}
	return matched
}

func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}
