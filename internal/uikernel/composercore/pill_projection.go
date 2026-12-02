package composercore

import (
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	// PillInnerPad is the universal non-breaking space inserted at the leading
	// and trailing edges inside each rendered inline pill so glyphs keep crisp
	// horizontal breathing room without ever splitting across line wraps.
	PillInnerPad rune = '\u00A0'

	// PillOuterPad is the standard space inserted outside a pill edge only when
	// the canonical draft places a non-whitespace rune directly adjacent to the
	// pill, ensuring pills never crowd surrounding prose or adjacent pills.
	PillOuterPad rune = ' '

	maxDecodeEditDPCells = 65536
)

// ProjectedSpan maps a canonical HighlightSpan onto both the padded pill bounds
// (including synthetic inner padding) and the raw token bounds inside Display.
type ProjectedSpan struct {
	HighlightSpan
	Padded                bool
	PillDisplayRuneStart  int
	PillDisplayRuneEnd    int
	PillDisplayByteStart  int
	PillDisplayByteEnd    int
	TokenDisplayRuneStart int
	TokenDisplayRuneEnd   int
	TokenDisplayByteStart int
	TokenDisplayByteEnd   int
}

// PillProjection stores a reversible mapping between the canonical plain-text
// draft (State.Text) and the visually padded editor string bound to TextArea.
type PillProjection struct {
	Canonical      string
	Display        string
	Spans          []ProjectedSpan
	HasPads        bool
	canonLen       int
	isPad          []bool
	displayToCanon []int
	canonToDisplay []int
}

// ProjectInlinePills builds a reversible visual projection for canonical and
// its non-overlapping highlight spans. Tracked references and settled leading
// slash commands (followed by whitespace) receive horizontal inner padding and
// forced outer separation from adjacent non-whitespace text; uncommitted manual
// tokens stay unpadded so live typing and arrow navigation never jitter.
func ProjectInlinePills(canonical string, spans []HighlightSpan) PillProjection {
	if len(spans) == 0 {
		return PillProjection{
			Canonical: canonical,
			Display:   canonical,
			canonLen:  len([]rune(canonical)),
		}
	}

	canonRunes := []rune(canonical)
	nCanon := len(canonRunes)
	padded := make([]bool, len(spans))
	anyPadded := false
	for i, sp := range spans {
		if sp.RuneStart < 0 || sp.RuneEnd > nCanon || sp.RuneStart >= sp.RuneEnd {
			continue
		}
		if sp.RefIndex >= 0 {
			padded[i] = true
			anyPadded = true
			continue
		}
		if sp.Kind == TriggerCommand && sp.RuneEnd < nCanon && unicode.IsSpace(canonRunes[sp.RuneEnd]) {
			padded[i] = true
			anyPadded = true
		}
	}

	if !anyPadded {
		outSpans := make([]ProjectedSpan, len(spans))
		for i, sp := range spans {
			outSpans[i] = ProjectedSpan{
				HighlightSpan:         sp,
				PillDisplayRuneStart:  sp.RuneStart,
				PillDisplayRuneEnd:    sp.RuneEnd,
				PillDisplayByteStart:  sp.ByteStart,
				PillDisplayByteEnd:    sp.ByteEnd,
				TokenDisplayRuneStart: sp.RuneStart,
				TokenDisplayRuneEnd:   sp.RuneEnd,
				TokenDisplayByteStart: sp.ByteStart,
				TokenDisplayByteEnd:   sp.ByteEnd,
			}
		}
		return PillProjection{
			Canonical: canonical,
			Display:   canonical,
			Spans:     outSpans,
			canonLen:  nCanon,
		}
	}

	var b strings.Builder
	b.Grow(len(canonical) + len(spans)*6)
	isPad := make([]bool, 0, nCanon+len(spans)*4)
	displayToCanon := make([]int, 0, nCanon+len(spans)*4+1)
	canonToDisplay := make([]int, nCanon+1)
	for i := range canonToDisplay {
		canonToDisplay[i] = -1
	}

	displayRune := 0
	displayToCanon = append(displayToCanon, 0)
	emit := func(r rune, pad bool, canonAfter int) {
		b.WriteRune(r)
		isPad = append(isPad, pad)
		displayRune++
		displayToCanon = append(displayToCanon, canonAfter)
	}
	setCanonPos := func(c, d int) {
		if c >= 0 && c <= nCanon && canonToDisplay[c] < 0 {
			canonToDisplay[c] = d
		}
	}

	outSpans := make([]ProjectedSpan, 0, len(spans))
	canonIdx := 0
	lastEmittedOuter := false

	for i, sp := range spans {
		if sp.RuneStart < canonIdx || sp.RuneEnd > nCanon || sp.RuneStart >= sp.RuneEnd {
			continue
		}
		for canonIdx < sp.RuneStart {
			setCanonPos(canonIdx, displayRune)
			emit(canonRunes[canonIdx], false, canonIdx+1)
			canonIdx++
			lastEmittedOuter = false
		}

		if !padded[i] {
			tokRuneStart := displayRune
			tokByteStart := b.Len()
			for canonIdx < sp.RuneEnd {
				setCanonPos(canonIdx, displayRune)
				emit(canonRunes[canonIdx], false, canonIdx+1)
				canonIdx++
			}
			outSpans = append(outSpans, ProjectedSpan{
				HighlightSpan:         sp,
				Padded:                false,
				PillDisplayRuneStart:  tokRuneStart,
				PillDisplayRuneEnd:    displayRune,
				PillDisplayByteStart:  tokByteStart,
				PillDisplayByteEnd:    b.Len(),
				TokenDisplayRuneStart: tokRuneStart,
				TokenDisplayRuneEnd:   displayRune,
				TokenDisplayByteStart: tokByteStart,
				TokenDisplayByteEnd:   b.Len(),
			})
			lastEmittedOuter = false
			continue
		}

		// Force outer separation before the pill when directly touching non-whitespace.
		if sp.RuneStart > 0 && !lastEmittedOuter && needsPillOuterGap(canonRunes[sp.RuneStart-1]) {
			emit(PillOuterPad, true, sp.RuneStart)
		}

		pillRuneStart := displayRune
		pillByteStart := b.Len()
		// Caret at pill start sits cleanly outside the pill's left border.
		setCanonPos(sp.RuneStart, pillRuneStart)
		emit(PillInnerPad, true, sp.RuneStart)

		tokRuneStart := displayRune
		tokByteStart := b.Len()
		for canonIdx < sp.RuneEnd {
			if canonIdx > sp.RuneStart {
				setCanonPos(canonIdx, displayRune)
			}
			emit(canonRunes[canonIdx], false, canonIdx+1)
			canonIdx++
		}
		tokRuneEnd := displayRune
		tokByteEnd := b.Len()

		emit(PillInnerPad, true, sp.RuneEnd)
		pillRuneEnd := displayRune
		pillByteEnd := b.Len()
		// Caret at pill end sits cleanly outside the pill's right border.
		canonToDisplay[sp.RuneEnd] = pillRuneEnd

		lastEmittedOuter = false
		if sp.RuneEnd < nCanon && needsPillOuterGap(canonRunes[sp.RuneEnd]) {
			emit(PillOuterPad, true, sp.RuneEnd)
			lastEmittedOuter = true
		}

		outSpans = append(outSpans, ProjectedSpan{
			HighlightSpan:         sp,
			Padded:                true,
			PillDisplayRuneStart:  pillRuneStart,
			PillDisplayRuneEnd:    pillRuneEnd,
			PillDisplayByteStart:  pillByteStart,
			PillDisplayByteEnd:    pillByteEnd,
			TokenDisplayRuneStart: tokRuneStart,
			TokenDisplayRuneEnd:   tokRuneEnd,
			TokenDisplayByteStart: tokByteStart,
			TokenDisplayByteEnd:   tokByteEnd,
		})
	}

	for canonIdx < nCanon {
		setCanonPos(canonIdx, displayRune)
		emit(canonRunes[canonIdx], false, canonIdx+1)
		canonIdx++
	}
	setCanonPos(nCanon, displayRune)

	return PillProjection{
		Canonical:      canonical,
		Display:        b.String(),
		Spans:          outSpans,
		HasPads:        true,
		canonLen:       nCanon,
		isPad:          isPad,
		displayToCanon: displayToCanon,
		canonToDisplay: canonToDisplay,
	}
}

func needsPillOuterGap(r rune) bool {
	return !unicode.IsSpace(r) && r != '\n' && r != '\r'
}

// DisplayToCanon maps a display rune boundary into the canonical draft.
func (p PillProjection) DisplayToCanon(d int) int {
	if !p.HasPads || len(p.displayToCanon) == 0 {
		if d < 0 {
			return 0
		}
		if p.canonLen > 0 && d > p.canonLen {
			return p.canonLen
		}
		return d
	}
	if d <= 0 {
		return 0
	}
	if d >= len(p.displayToCanon) {
		return p.displayToCanon[len(p.displayToCanon)-1]
	}
	return p.displayToCanon[d]
}

// CanonToDisplay maps a canonical rune boundary into the preferred display
// caret position (placing pill boundaries cleanly outside pill borders).
func (p PillProjection) CanonToDisplay(c int) int {
	if !p.HasPads || len(p.canonToDisplay) == 0 {
		if c < 0 {
			return 0
		}
		if p.canonLen > 0 && c > p.canonLen {
			return p.canonLen
		}
		return c
	}
	if c <= 0 {
		return p.canonToDisplay[0]
	}
	if c >= len(p.canonToDisplay) {
		return p.canonToDisplay[len(p.canonToDisplay)-1]
	}
	return p.canonToDisplay[c]
}

// DisplaySelectionToCanon converts an ordered display rune range into a
// canonical rune range.
func (p PillProjection) DisplaySelectionToCanon(start, end int) (int, int) {
	if start > end {
		start, end = end, start
	}
	return p.DisplayToCanon(start), p.DisplayToCanon(end)
}

// CanonSelectionToDisplay converts a canonical anchor/caret selection into
// display rune offsets, preserving selection direction and expanding an exact
// single-reference selection across its full padded pill.
func (p PillProjection) CanonSelectionToDisplay(anchor, caret int, refs []TrackedRef) (int, int) {
	if !p.HasPads {
		return anchor, caret
	}
	lo, hi := anchor, caret
	reversed := false
	if lo > hi {
		lo, hi = hi, lo
		reversed = true
	}
	if lo < hi {
		for _, sp := range p.Spans {
			if sp.Padded && sp.RefIndex >= 0 && sp.RefIndex < len(refs) &&
				sp.RuneStart == lo && sp.RuneEnd == hi {
				if reversed {
					return sp.PillDisplayRuneEnd, sp.PillDisplayRuneStart
				}
				return sp.PillDisplayRuneStart, sp.PillDisplayRuneEnd
			}
		}
	}
	return p.CanonToDisplay(anchor), p.CanonToDisplay(caret)
}

// IsSyntheticStop reports whether display rune index d sits on a synthetic
// padding boundary rather than a canonical caret stop (for example between a
// pill's inner padding NBSP and its first or last character).
func (p PillProjection) IsSyntheticStop(d int) bool {
	if !p.HasPads || d < 0 || d >= len(p.displayToCanon) {
		return false
	}
	c := p.displayToCanon[d]
	return p.CanonToDisplay(c) != d
}

// StepOverSyntheticStop resolves a caret landing on a synthetic padding stop
// in movement direction dir (<0 left, >0 right, 0 click/neutral). Non-synthetic
// stops are returned unchanged.
func (p PillProjection) StepOverSyntheticStop(d, dir int) int {
	if !p.IsSyntheticStop(d) {
		return d
	}
	if dir < 0 {
		for i := d - 1; i >= 0; i-- {
			if !p.IsSyntheticStop(i) {
				return i
			}
		}
		return 0
	}
	if dir > 0 {
		last := len(p.displayToCanon) - 1
		for i := d + 1; i <= last; i++ {
			if !p.IsSyntheticStop(i) {
				return i
			}
		}
		return last
	}
	return p.CanonToDisplay(p.DisplayToCanon(d))
}

// SliceCanonical returns the canonical plain text covered by display rune range
// [dStart, dEnd), omitting synthetic padding runes.
func (p PillProjection) SliceCanonical(dStart, dEnd int) string {
	if dStart > dEnd {
		dStart, dEnd = dEnd, dStart
	}
	if dEnd <= 0 {
		return ""
	}
	if dStart < 0 {
		dStart = 0
	}
	if !p.HasPads {
		runes := []rune(p.Canonical)
		if dStart >= len(runes) {
			return ""
		}
		if dEnd > len(runes) {
			dEnd = len(runes)
		}
		return string(runes[dStart:dEnd])
	}
	dispRunes := []rune(p.Display)
	if dStart >= len(dispRunes) {
		return ""
	}
	if dEnd > len(dispRunes) {
		dEnd = len(dispRunes)
	}
	var b strings.Builder
	for i := dStart; i < dEnd; i++ {
		if i < len(p.isPad) && p.isPad[i] {
			continue
		}
		b.WriteRune(dispRunes[i])
	}
	return b.String()
}

// DecodeDisplayEdit translates a mutated editor display string back into
// canonical text and canonical selection offsets by diffing against p.Display
// and stripping only synthetic padding runes aligned to p.isPad (including when
// a multi-event batch edits both ends of the draft around surviving pills).
func (p PillProjection) DecodeDisplayEdit(newDisplay string, newDisplaySelStart, newDisplaySelEnd int) (string, int, int) {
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
		if at >= 0 && at < maxPrefix && slices.Equal(oldRunes[at:maxPrefix], newRunes[newDisplaySelEnd:nNew-maxSuffix]) {
			maxPrefix, maxSuffix = at, nOld-at
		}
	}
	if p.HasPads && maxPrefix < nOld-maxSuffix && maxPrefix < nNew-maxSuffix {
		// Only a replacement can reuse old padding as part of the new prose.
		start, end := maxPrefix, nOld-maxSuffix
		for start > 0 && p.isPad[start-1] {
			start--
		}
		for end < nOld && p.isPad[end] {
			end++
		}
		if end > start && nNew-(nOld-end)-start <= maxDecodeEditDPCells/(end-start) {
			maxPrefix, maxSuffix = start, nOld-end
		}
	}

	prefixEnd := maxPrefix
	newMidEnd := nNew - maxSuffix
	oldSuffixStart := nOld - maxSuffix

	var midPadMask []bool
	if p.HasPads && newMidEnd > prefixEnd && hasPadInRange(p.isPad, prefixEnd, oldSuffixStart) {
		midPadMask = p.alignMiddlePads(oldRunes, newRunes, prefixEnd, oldSuffixStart, newMidEnd)
	}

	var b strings.Builder
	b.Grow(len(newDisplay))
	canonOut := 0
	cStart, cEnd := -1, -1
	recordSel := func(dispIdx int) {
		if dispIdx == newDisplaySelStart {
			cStart = canonOut
		}
		if dispIdx == newDisplaySelEnd {
			cEnd = canonOut
		}
	}

	for i := 0; i < prefixEnd; i++ {
		recordSel(i)
		if i < len(p.isPad) && p.isPad[i] {
			continue
		}
		b.WriteRune(oldRunes[i])
		canonOut++
	}
	for i := prefixEnd; i < newMidEnd; i++ {
		recordSel(i)
		if midPadMask != nil && midPadMask[i-prefixEnd] {
			continue
		}
		b.WriteRune(newRunes[i])
		canonOut++
	}
	editEndCanon := canonOut
	for j := 0; j < maxSuffix; j++ {
		newIdx := newMidEnd + j
		oldIdx := oldSuffixStart + j
		recordSel(newIdx)
		if oldIdx < len(p.isPad) && p.isPad[oldIdx] {
			continue
		}
		b.WriteRune(oldRunes[oldIdx])
		canonOut++
	}
	recordSel(nNew)

	if newDisplaySelStart < 0 && newDisplaySelEnd < 0 {
		return b.String(), editEndCanon, editEndCanon
	}
	if newDisplaySelStart >= 0 && cStart < 0 {
		cStart = canonOut
	}
	if newDisplaySelEnd >= 0 && cEnd < 0 {
		cEnd = canonOut
	}
	return b.String(), cStart, cEnd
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

func hasPadInRange(isPad []bool, start, end int) bool {
	if start < 0 {
		start = 0
	}
	if end > len(isPad) {
		end = len(isPad)
	}
	for i := start; i < end; i++ {
		if isPad[i] {
			return true
		}
	}
	return false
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
	if m == 0 || n == 0 {
		return nil
	}
	var match func(int) int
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
	searchFrom := start
	for _, sp := range p.Spans {
		left, right := sp.PillDisplayRuneStart, sp.PillDisplayRuneEnd-1
		if !sp.Padded || right < start || left >= oldEnd {
			continue
		}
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
				if first < 0 || last-first+1 != len(token) || !slices.Equal(token, newRunes[first:last+1]) {
					newLeft, newRight = -1, -1
				}
				if match(left) >= 0 && match(right) >= 0 {
					l, r := p.alignChangedPill(oldRunes, newRunes, left, right, searchFrom, start, oldEnd, newEnd)
					if l >= 0 {
						newLeft, newRight = l, r
					}
				}
			}
		} else {
			// Above the alignment budget, use exact wrappers or paired flanks.
			if left >= start && right < oldEnd {
				pill := oldRunes[left : right+1]
				if idx := indexRunes(newRunes[searchFrom:newEnd], pill); idx >= 0 {
					newLeft = searchFrom + idx
					newRight = newLeft + len(pill) - 1
				}
			}
			if newLeft < 0 {
				newLeft, newRight = p.alignChangedPill(oldRunes, newRunes, left, right, searchFrom, start, oldEnd, newEnd)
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
			if slices.Equal(flank[end-len(context):], context) {
				return gap
			}
			if end == 0 || !unicode.IsSpace(flank[end-1]) {
				break
			}
			flank = flank[:end-1]
		} else {
			if slices.Equal(flank[:len(context)], context) {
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

func indexRunes(haystack, needle []rune) int {
	if len(needle) == 0 || len(needle) > len(haystack) {
		return -1
	}
	limit := len(haystack) - len(needle)
	for i := 0; i <= limit; i++ {
		if haystack[i] != needle[0] {
			continue
		}
		match := true
		for j := 1; j < len(needle); j++ {
			if haystack[i+j] != needle[j] {
				match = false
				break
			}
		}
		if match {
			return i
		}
	}
	return -1
}
