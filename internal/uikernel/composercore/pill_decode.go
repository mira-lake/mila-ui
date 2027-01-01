package composercore

import (
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

func runesEqual(a, b []rune) bool {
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

// DecodeDisplayEdit translates a mutated editor display string back into
// canonical text and canonical selection offsets by diffing against p.Display
// and stripping only synthetic padding runes aligned to p.isPad (including when
// a multi-event batch edits both ends of the draft around surviving pills).
func (p PillProjection) DecodeDisplayEdit(newDisplay string, newDisplaySelStart, newDisplaySelEnd int) (string, int, int) {
	return p.decodeDisplayEdit(newDisplay, false, -1, -1, newDisplaySelStart, newDisplaySelEnd)
}

// DecodeDisplayEditWithSelection translates a single replacement over display
// rune range [beforeStart, beforeEnd) when the unchanged flanks match p.Display,
// preserving original pad flags on both flanks and decoding only the inserted
// middle. When the display does not match that single replacement, it falls
// back to DecodeDisplayEdit.
func (p PillProjection) DecodeDisplayEditWithSelection(newDisplay string, beforeStart, beforeEnd, newDisplaySelStart, newDisplaySelEnd int) (string, int, int) {
	// Appending after the last display rune leaves all existing padding
	// untouched. Only the added text needs a new offset.
	if p.HasPads && beforeStart == len(p.isPad) && beforeStart == beforeEnd && newDisplaySelStart == newDisplaySelEnd {
		if tail, ok := strings.CutPrefix(newDisplay, p.Display); ok && utf8.ValidString(tail) && utf8.ValidString(p.Canonical) {
			if n := utf8.RuneCountInString(tail); newDisplaySelEnd == beforeEnd+n {
				return p.Canonical + tail, p.canonLen + n, p.canonLen + n
			}
		}
	}
	return p.decodeDisplayEdit(newDisplay, true, beforeStart, beforeEnd, newDisplaySelStart, newDisplaySelEnd)
}

func (p PillProjection) decodeDisplayEdit(newDisplay string, hasBefore bool, beforeStart, beforeEnd, newDisplaySelStart, newDisplaySelEnd int) (string, int, int) {
	if newDisplay == p.Display {
		cStart, cEnd := newDisplaySelStart, newDisplaySelEnd
		if p.HasPads {
			if cStart >= 0 {
				cStart = p.DisplayToCanon(cStart)
			}
			if cEnd >= 0 {
				cEnd = p.DisplayToCanon(cEnd)
			}
		}
		return p.Canonical, cStart, cEnd
	}
	if !p.HasPads {
		if newDisplaySelStart >= 0 || newDisplaySelEnd >= 0 {
			return newDisplay, newDisplaySelStart, newDisplaySelEnd
		}
		if utf8.ValidString(p.Display) && utf8.ValidString(newDisplay) {
			end := plainEditEnd(p.Display, newDisplay)
			return newDisplay, end, end
		}
	}

	oldRunes := []rune(p.Display)
	newRunes := []rune(newDisplay)
	nOld, nNew := len(oldRunes), len(newRunes)

	if p.HasPads && hasBefore && beforeStart >= 0 && beforeEnd >= 0 {
		lo, hi := min(beforeStart, beforeEnd), max(beforeStart, beforeEnd)
		suffixLen := nOld - hi
		if hi <= nOld && nNew >= lo+suffixLen &&
			runesEqual(oldRunes[:lo], newRunes[:lo]) &&
			runesEqual(oldRunes[hi:], newRunes[nNew-suffixLen:]) {
			return p.compactDecodedEdit(newDisplay, newRunes, nOld, lo, nNew-suffixLen, nil, newDisplaySelStart, newDisplaySelEnd)
		}
	}

	maxPrefix := 0
	for maxPrefix < nOld && maxPrefix < nNew && oldRunes[maxPrefix] == newRunes[maxPrefix] {
		maxPrefix++
	}
	if newDisplaySelEnd >= 0 && newDisplaySelEnd < maxPrefix {
		maxPrefix = newDisplaySelEnd
	}

	maxSuffix := 0
	for maxSuffix < nOld-maxPrefix && maxSuffix < nNew-maxPrefix &&
		oldRunes[nOld-1-maxSuffix] == newRunes[nNew-1-maxSuffix] {
		maxSuffix++
	}

	if p.HasPads && nNew > nOld && maxPrefix+maxSuffix == nOld && newDisplaySelStart == newDisplaySelEnd {
		// When inserted text repeats a pad, prefer the alignment that
		// places the caret just after the insertion.
		at := newDisplaySelEnd - (nNew - nOld)
		if at >= 0 && at < maxPrefix && runesEqual(oldRunes[at:maxPrefix], newRunes[newDisplaySelEnd:nNew-maxSuffix]) {
			maxPrefix, maxSuffix = at, nOld-at
		}
	}
	if p.HasPads && maxPrefix < nOld-maxSuffix && maxPrefix < nNew-maxSuffix && !p.wholePillRange(maxPrefix, nOld-maxSuffix) {
		// Only a replacement can reuse old padding as part of the new prose.
		start, end := maxPrefix, nOld-maxSuffix
		for start > 0 && p.isPad[start-1] {
			start--
		}
		if !(p.pillEndsAt(end) && newDisplaySelStart == newDisplaySelEnd && newDisplaySelEnd == nNew-maxSuffix) {
			for end < nOld && p.isPad[end] {
				end++
			}
		}
		if end > start && nNew-(nOld-end)-start <= maxDecodeEditDPCells/(end-start) {
			maxPrefix, maxSuffix = start, nOld-end
		}
	}

	prefixEnd := maxPrefix
	newMidEnd := nNew - maxSuffix
	oldSuffixStart := nOld - maxSuffix

	var midPadMask []bool
	if p.HasPads && newMidEnd > prefixEnd && slices.Contains(p.isPad[prefixEnd:oldSuffixStart], true) {
		midPadMask = p.alignMiddlePads(oldRunes, newRunes, prefixEnd, oldSuffixStart, newMidEnd)
	}

	return p.compactDecodedEdit(newDisplay, newRunes, nOld, prefixEnd, newMidEnd, midPadMask, newDisplaySelStart, newDisplaySelEnd)
}

func (p PillProjection) compactDecodedEdit(
	newDisplay string,
	newRunes []rune,
	nOld, prefixEnd, newMidEnd int,
	midPadMask []bool,
	newDisplaySelStart, newDisplaySelEnd int,
) (string, int, int) {
	nNew := len(newRunes)
	for _, i := range p.nonbreaking {
		switch {
		case i < prefixEnd:
			newRunes[i] = ' '
		case i >= newMidEnd+nOld-nNew:
			newRunes[i+nNew-nOld] = ' '
		}
	}
	// Compact the edited runes in place. The unchanged flanks still use
	// their original pad flags, with the suffix shifted by the edit.
	out := newRunes[:0]
	cStart, cEnd, editEnd := -1, -1, 0
	for i := 0; i <= nNew; i++ {
		if i == newDisplaySelStart {
			cStart = len(out)
		}
		if i == newDisplaySelEnd {
			cEnd = len(out)
		}
		if i == newMidEnd {
			editEnd = len(out)
		}
		if i == nNew {
			break
		}
		var pad bool
		switch {
		case i < prefixEnd:
			pad = p.HasPads && p.isPad[i]
		case i >= newMidEnd:
			pad = p.HasPads && p.isPad[i+nOld-nNew]
		case midPadMask != nil:
			pad = midPadMask[i-prefixEnd]
		}
		if !pad {
			out = append(out, newRunes[i])
		}
	}
	if newDisplaySelStart < 0 && newDisplaySelEnd < 0 {
		cStart, cEnd = editEnd, editEnd
	}
	if newDisplaySelStart > nNew {
		cStart = len(out)
	}
	if newDisplaySelEnd > nNew {
		cEnd = len(out)
	}
	// A full replacement often removes every pill. Reuse the input when
	// no padding was stripped and decoding replaced no invalid bytes.
	if len(p.nonbreaking) == 0 && len(out) == nNew && utf8.ValidString(newDisplay) {
		return newDisplay, cStart, cEnd
	}
	return string(out), cStart, cEnd
}

func (p PillProjection) pillEndsAt(end int) bool {
	if end <= 0 || !p.isPad[end-1] {
		return false
	}
	for _, sp := range p.Spans {
		if sp.Padded && sp.PillDisplayRuneEnd == end {
			return true
		}
	}
	return false
}

// wholePillRange identifies replacements bounded by full wrappers. The matching outer
// spaces remain in the unchanged flanks and keep their original pad flags.
func (p PillProjection) wholePillRange(start, end int) bool {
	if !p.isPad[start] || !p.isPad[end-1] {
		return false
	}
	opened := false
	for _, sp := range p.Spans {
		if !sp.Padded {
			continue
		}
		if sp.PillDisplayRuneStart == start {
			opened = true
		}
		if sp.PillDisplayRuneEnd >= end {
			return opened && sp.PillDisplayRuneEnd == end
		}
	}
	return false
}

// plainEditEnd finds the caret after an edit to unpadded, valid UTF-8 text.
func plainEditEnd(old, next string) int {
	prefix := 0
	for prefix < min(len(old), len(next)) && old[prefix] == next[prefix] {
		prefix++
	}
	prefix = clampToRuneBoundary(next, prefix)
	i, j := len(old), len(next)
	for i > prefix && j > prefix && old[i-1] == next[j-1] {
		i--
		j--
	}
	// A shared suffix may begin in the trailing bytes of distinct runes.
	for j < len(next) && !utf8.RuneStart(next[j]) {
		j++
	}
	return utf8.RuneCountInString(next[:j])
}

// alignMiddlePads marks runes in newMid that correspond to synthetic pads in
// oldMid (used only when an edit span encompasses synthetic pads, such as a
// multi-event batch touching both sides of surviving pills). User-inserted
// characters, including literal NBSP outside matched pill wrappers, are never
// marked as pads.
func (p PillProjection) alignMiddlePads(oldRunes, newRunes []rune, start, oldEnd, newEnd int) []bool {
	oldMid, oldPads := oldRunes[start:oldEnd], p.isPad[start:oldEnd]
	newMid := newRunes[start:newEnd]
	m, n := len(oldMid), len(newMid)
	if m == 0 || n == 0 || !slices.Contains(newMid, PillInnerPad) {
		return nil
	}
	var match func(int) int
	var wrappers wrapperIndex
	// Bound speculative flank searches across the entire edit. Exact wrapper
	// lookup remains available even after ambiguous edits exhaust the budget.
	budget, exactBudget := 8*n, 8*n
	if n <= maxDecodeEditDPCells/m {
		matches := matchEditRunes(oldMid, newMid, oldPads, start)
		match = func(i int) int {
			if i < start {
				return i
			}
			if i >= oldEnd {
				return newEnd + (i - oldEnd)
			}
			return matches[i-start] - 1
		}
	}
	mask := make([]bool, n)
	mark := func(i int) {
		if i >= start && i < newEnd {
			mask[i-start] = true
		}
	}
	searchFrom, nextSpan := start, 0
	alignedEdges := func(left, right int) (int, int) {
		newLeft, newRight := -1, -1
		if match != nil {
			first, last := match(left+1), match(right-1)
			if first > 0 && newRunes[first-1] == PillInnerPad {
				newLeft = first - 1
			}
			if last >= 0 && last+1 < len(newRunes) && newRunes[last+1] == PillInnerPad {
				newRight = last + 1
			}
			// A draft-edge wrapper has no exterior text to match when a
			// batch also inserts prose there. Its opposite payload edge
			// can still identify the pair.
			if newLeft >= 0 && newRight < 0 && right == len(oldRunes)-1 {
				newRight = match(right)
			}
			if newRight >= 0 && newLeft < 0 && left == 0 {
				newLeft = match(left)
			}
			// Two surviving payload edges can anchor an edited label. A
			// lone edge needs the entire token to retain its identity.
			if newLeft < 0 || newRight < 0 {
				token := oldRunes[left+1 : right]
				if first < 0 || last-first+1 != len(token) || !runesEqual(token, newRunes[first:last+1]) {
					newLeft, newRight = -1, -1
				}
				if match(left) >= 0 && match(right) >= 0 {
					l, r := p.alignChangedPill(oldRunes, newRunes, left, right, searchFrom, start, oldEnd, newEnd)
					if l >= 0 {
						newLeft, newRight = l, r
					}
				}
			}
		}
		// A wrapper already matched by exact lookup cannot also belong to
		// a later label whose delimiters happened to align with it.
		if searchFrom > start && (newLeft >= 0 && newLeft < searchFrom || newRight >= 0 && newRight < searchFrom) {
			return -1, -1
		}
		return newLeft, newRight
	}
	for i, sp := range p.Spans {
		left, right := sp.PillDisplayRuneStart, sp.PillDisplayRuneEnd-1
		if !sp.Padded || right < start || left >= oldEnd {
			continue
		}
		newLeft, newRight := alignedEdges(left, right)
		// Removing one delimiter can leave the rest of an attachment
		// between both matched pads, even when both flanks also changed.
		if match != nil && sp.Kind == TriggerAttachment && newLeft < 0 && newRight < 0 && right-left > 2 {
			l, r := match(left), match(right)
			if l >= searchFrom && r-l == right-left-1 {
				payload := newRunes[l+1 : r]
				if runesEqual(payload, oldRunes[left+1:right-1]) || runesEqual(payload, oldRunes[left+2:right]) {
					newLeft, newRight = l, r
				}
			}
		}
		// A duplicate in plain prose can win the payload alignment even
		// when the original wrapper survived intact.
		if newLeft < 0 && newRight < 0 && left >= start && right < oldEnd {
			if wrappers == nil {
				wrappers = indexWrappers(newMid, start)
			}
			pill := oldRunes[left : right+1]
			// A later aligned pill owns its wrapper and its outer spaces.
			// Keep the lookahead monotonic across consecutive deleted pills.
			limit := newEnd
			if match != nil {
				for nextSpan = max(nextSpan, i+1); nextSpan < len(p.Spans); nextSpan++ {
					next := p.Spans[nextSpan]
					if !next.Padded {
						continue
					}
					l, r := alignedEdges(next.PillDisplayRuneStart, next.PillDisplayRuneEnd-1)
					if l >= 0 && r >= 0 {
						// Shared delimiters alone cannot reserve another label's intact wrapper.
						if r-l+1 == len(pill) && runesEqual(pill, newRunes[l:r+1]) &&
							!runesEqual(pill, oldRunes[next.PillDisplayRuneStart:next.PillDisplayRuneEnd]) {
							continue
						}
						limit = min(limit, l)
						break
					}
				}
			}
			if idx := wrappers.find(newRunes[:limit], pill, searchFrom, &exactBudget); idx >= 0 {
				newLeft = idx
				newRight = newLeft + len(pill) - 1
			}
		}
		if match == nil && newLeft < 0 && budget >= newEnd-searchFrom {
			budget -= newEnd - searchFrom
			newLeft, newRight = p.alignChangedPill(oldRunes, newRunes, left, right, searchFrom, start, oldEnd, newEnd)
		}
		if match == nil && newLeft >= 0 && newRight-newLeft == right-left && sp.Kind == TriggerAttachment {
			for j := left + 1; j < right; j++ {
				k := newLeft + j - left
				if k >= start && k < newEnd && newRunes[k] == PillInnerPad && p.HasDisplaySpace(j, j+1) {
					newRunes[k] = ' '
				}
			}
		}
		if newLeft >= 0 {
			mark(newLeft)
			if left > start && p.isPad[left-1] {
				if newLeft > start && newRunes[newLeft-1] == PillOuterPad {
					mark(newLeft - 1)
				} else if match != nil && left >= 2 {
					// An insertion can leave the outer pad beside the prose.
					outer := match(left - 1)
					if outer >= start && outer > 0 && outer < newLeft && match(left-2) == outer-1 && newRunes[outer] == PillOuterPad {
						mark(outer)
					}
				}
			}
		}
		if newRight >= 0 {
			mark(newRight)
			after := newRight + 1
			if right+1 < oldEnd && p.isPad[right+1] {
				if after < newEnd && newRunes[after] == PillOuterPad {
					mark(after)
					after++
				} else if match != nil && right+2 < len(oldRunes) {
					outer := match(right + 1)
					if outer >= after && outer < newEnd && outer+1 == match(right+2) && newRunes[outer] == PillOuterPad {
						mark(outer)
						after = outer + 1
					}
				}
			}
			searchFrom = min(after, newEnd)
		}
	}
	// Restore matched label spaces only after wrapper lookup, which compares
	// the original display runes even when an edit changes a label's length.
	if match != nil {
		for _, j := range p.nonbreaking {
			if j >= start && j < oldEnd {
				if k := match(j); k >= start && k < newEnd && newRunes[k] == PillInnerPad {
					newRunes[k] = ' '
				}
			}
		}
	}
	return mask
}

// matchEditRunes aligns the changed runs, preferring authored text to pads.
// Matches use one-based display positions, with zero for unmatched runes.
func matchEditRunes(oldMid, newMid []rune, oldPads []bool, start int) []int {
	m, n := len(oldMid), len(newMid)
	cols := n + 1
	dp := make([]int, (m+1)*cols)
	for i := m - 1; i >= 0; i-- {
		weight := 4
		if oldPads[i] {
			weight = 1
		}
		row := i * cols
		nextRow := (i + 1) * cols
		for j := n - 1; j >= 0; j-- {
			best := dp[nextRow+j]
			if right := dp[row+j+1]; right > best {
				best = right
			}
			if oldMid[i] == newMid[j] {
				if diag := dp[nextRow+j+1] + weight; diag > best {
					best = diag
				}
			}
			dp[row+j] = best
		}
	}
	matches := make([]int, m)
	i, j := 0, 0
	for i < m && j < n {
		weight := 4
		if oldPads[i] {
			weight = 1
		}
		cur := dp[i*cols+j]
		if oldMid[i] == newMid[j] && cur == dp[(i+1)*cols+j+1]+weight {
			matches[i] = start + j + 1
			i++
			j++
		} else if dp[(i+1)*cols+j] >= dp[i*cols+j+1] {
			i++
		} else {
			j++
		}
	}
	return matches
}

// alignChangedPill aligns the two wrapper edges, each including its old pads
// and adjoining authored text. A match must be unique and the edges must stay
// within a bounded distance of their old separation. This leaves unanchored
// whitespace alone when a wrapper was replaced or the match is ambiguous.
func (p PillProjection) alignChangedPill(oldRunes, newRunes []rune, left, right, searchFrom, start, oldEnd, newEnd int) (int, int) {
	const contextRunes = 8
	const maxPayloadDelta = 64
	const maxFlankGap = 8
	leftOuter, rightOuter := left, right+1
	if left > 0 && p.isPad[left-1] && oldRunes[left-1] == PillOuterPad {
		leftOuter--
	}
	if rightOuter < len(oldRunes) && p.isPad[rightOuter] && oldRunes[rightOuter] == PillOuterPad {
		rightOuter++
	}
	lo, hi := leftOuter, rightOuter
	leftGap, rightGap := maxFlankGap, maxFlankGap
	// Two touching wrappers share an outer pad. Include the neighbor's
	// inner pad only when backed by its payload edge, and require the whole
	// flank to match without a gap across that shared boundary.
	if leftOuter < left && lo >= 2 && p.isPad[lo-1] && oldRunes[lo-1] == PillInnerPad && !p.isPad[lo-2] {
		lo--
		leftGap = 0
	}
	if rightOuter > right+1 && hi+1 < len(oldRunes) && p.isPad[hi] && oldRunes[hi] == PillInnerPad && !p.isPad[hi+1] {
		hi++
		rightGap = 0
	}
	for lo > 0 && leftOuter-lo < contextRunes && !p.isPad[lo-1] {
		lo--
	}
	for hi < len(oldRunes) && hi-rightOuter < contextRunes && !p.isPad[hi] {
		hi++
	}
	if lo == leftOuter && lo != 0 || hi == rightOuter && hi != len(oldRunes) {
		return -1, -1
	}

	leftMin, leftMax := left, left
	if left >= start && leftOuter > 0 {
		leftMin, leftMax = searchFrom, newEnd-1
	}
	newLeft := findPillEdge(newRunes, oldRunes[lo:leftOuter], leftOuter < left, true, leftMin, leftMax, leftGap)
	if newLeft < 0 {
		return -1, -1
	}

	minRight := newLeft + max(1, right-left-maxPayloadDelta)
	maxRight := newLeft + (right - left) + maxPayloadDelta
	if right >= oldEnd || rightOuter == len(oldRunes) {
		fixedRight := len(newRunes) - (len(oldRunes) - right)
		if fixedRight < minRight || fixedRight > maxRight {
			return -1, -1
		}
		minRight, maxRight = fixedRight, fixedRight
	} else {
		maxRight = min(maxRight, newEnd-1)
	}
	newRight := findPillEdge(newRunes, oldRunes[rightOuter:hi], right+1 < rightOuter, false, minRight, maxRight, rightGap)
	if newRight < 0 {
		return -1, -1
	}
	return newLeft, newRight
}

func findPillEdge(runes, context []rune, outerPad, opening bool, first, last, maxGap int) int {
	match := -1
	bestGap := maxGap + 1
	for i := first; i <= min(last, len(runes)-1); i++ {
		if runes[i] != PillInnerPad {
			continue
		}
		flank := runes[i+1:]
		if opening {
			flank = runes[:i]
		}
		if outerPad {
			if len(flank) == 0 {
				continue
			}
			if opening {
				if flank[len(flank)-1] != PillOuterPad {
					continue
				}
				flank = flank[:len(flank)-1]
			} else {
				if flank[0] != PillOuterPad {
					continue
				}
				flank = flank[1:]
			}
		}
		gap := pillFlankGap(flank, context, opening, min(maxGap, bestGap))
		switch {
		case gap < 0:
			continue
		case gap == bestGap:
			match = -1
		default:
			match, bestGap = i, gap
		}
	}
	return match
}

// pillFlankGap measures newly inserted whitespace between the authored
// context and the projected pads, or returns -1 if the context does not match.
func pillFlankGap(flank, context []rune, opening bool, maxGap int) int {
	for gap := 0; gap <= maxGap && len(flank) >= len(context); gap++ {
		if opening {
			end := len(flank)
			if runesEqual(flank[end-len(context):], context) {
				return gap
			}
			if end == 0 || !unicode.IsSpace(flank[end-1]) {
				break
			}
			flank = flank[:end-1]
		} else {
			if runesEqual(flank[:len(context)], context) {
				return gap
			}
			if len(flank) == 0 || !unicode.IsSpace(flank[0]) {
				break
			}
			flank = flank[1:]
		}
	}
	return -1
}

// wrapperIndex groups possible opening pads by the text up to the next
// NBSP. Indexing consecutive pairs also allows literal NBSP in the payload.
type wrapperIndex map[string][]int

func indexWrappers(mid []rune, start int) wrapperIndex {
	index := make(wrapperIndex)
	prev := -1
	for i, r := range mid {
		if r != PillInnerPad {
			continue
		}
		if prev >= 0 {
			key := string(mid[prev+1 : i])
			index[key] = append(index[key], start+prev)
		}
		prev = i
	}
	return index
}

func (index wrapperIndex) find(text, pill []rune, from int, budget *int) int {
	keyEnd := 1 + slices.Index(pill[1:], PillInnerPad)
	positions := index[string(pill[1:keyEnd])]
	i, _ := slices.BinarySearch(positions, from)
	for _, pos := range positions[i:] {
		if pos+len(pill) > len(text) {
			break
		}
		if keyEnd == len(pill)-1 {
			return pos
		}
		// A payload with embedded NBSP needs a further comparison.
		if *budget < len(pill) {
			break
		}
		*budget -= len(pill)
		if runesEqual(text[pos:pos+len(pill)], pill) {
			return pos
		}
	}
	return -1
}
