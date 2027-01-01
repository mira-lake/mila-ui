package composercore

import (
	"slices"
	"strings"
	"unicode"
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
// Its zero value passes nonnegative offsets through until a draft is projected.
type PillProjection struct {
	Canonical      string
	Display        string
	Spans          []ProjectedSpan
	HasPads        bool
	projected      bool
	canonLen       int
	isPad          []bool
	nonbreaking    []int
	displayToCanon []int
	canonToDisplay []int
}

// ProjectInlinePills builds a reversible visual projection for canonical and
// its non-overlapping highlight spans. Tracked references, paired verbatim
// blocks, and settled leading slash commands (followed by whitespace) receive
// horizontal inner padding and forced outer separation from adjacent
// non-whitespace text; uncommitted manual tokens stay unpadded so live typing
// and arrow navigation never jitter.
func ProjectInlinePills(canonical string, spans []HighlightSpan) PillProjection {
	if len(spans) == 0 {
		return PillProjection{
			projected: true,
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
		if sp.RefIndex >= 0 || sp.Kind == TriggerVerbatim {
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
			projected: true,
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

	var nonbreaking []int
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
	emitText := func(end int) {
		for canonIdx < end {
			setCanonPos(canonIdx, displayRune)
			emit(canonRunes[canonIdx], false, canonIdx+1)
			canonIdx++
		}
	}
	lastEmittedOuter := false

	for i, sp := range spans {
		if sp.RuneStart < canonIdx || sp.RuneEnd > nCanon || sp.RuneStart >= sp.RuneEnd {
			continue
		}
		if canonIdx < sp.RuneStart {
			emitText(sp.RuneStart)
			lastEmittedOuter = false
		}
		if padded[i] && canonIdx > 0 && !lastEmittedOuter && needsPillOuterGap(canonRunes[canonIdx-1]) {
			emit(PillOuterPad, true, canonIdx)
		}

		pillRuneStart, pillByteStart := displayRune, b.Len()
		if padded[i] {
			// The caret belongs outside the pill's inner pads.
			setCanonPos(canonIdx, displayRune)
			emit(PillInnerPad, true, canonIdx)
		}
		tokRuneStart, tokByteStart := displayRune, b.Len()
		// Keep the label together without changing the submitted text or rune offsets.
		if sp.Kind == TriggerAttachment {
			for i := canonIdx; i < sp.RuneEnd; i++ {
				if canonRunes[i] == ' ' {
					nonbreaking = append(nonbreaking, displayRune+i-canonIdx)
					canonRunes[i] = PillInnerPad
				}
			}
		}
		emitText(sp.RuneEnd)
		tokRuneEnd, tokByteEnd := displayRune, b.Len()
		if padded[i] {
			emit(PillInnerPad, true, canonIdx)
			canonToDisplay[canonIdx] = displayRune
		}

		outSpans = append(outSpans, ProjectedSpan{
			HighlightSpan:         sp,
			Padded:                padded[i],
			PillDisplayRuneStart:  pillRuneStart,
			PillDisplayRuneEnd:    displayRune,
			PillDisplayByteStart:  pillByteStart,
			PillDisplayByteEnd:    b.Len(),
			TokenDisplayRuneStart: tokRuneStart,
			TokenDisplayRuneEnd:   tokRuneEnd,
			TokenDisplayByteStart: tokByteStart,
			TokenDisplayByteEnd:   tokByteEnd,
		})
		lastEmittedOuter = padded[i] && canonIdx < nCanon && needsPillOuterGap(canonRunes[canonIdx])
		if lastEmittedOuter {
			emit(PillOuterPad, true, canonIdx)
		}
	}
	emitText(nCanon)
	setCanonPos(nCanon, displayRune)

	return PillProjection{
		projected:      true,
		Canonical:      canonical,
		Display:        b.String(),
		Spans:          outSpans,
		HasPads:        true,
		canonLen:       nCanon,
		isPad:          isPad,
		nonbreaking:    nonbreaking,
		displayToCanon: displayToCanon,
		canonToDisplay: canonToDisplay,
	}
}

func needsPillOuterGap(r rune) bool {
	return !unicode.IsSpace(r) && r != '\n' && r != '\r'
}

// DisplayToCanon maps a display rune boundary into the canonical draft.
func (p PillProjection) DisplayToCanon(d int) int {
	return p.mapOffset(p.displayToCanon, d)
}

// CanonToDisplay maps a canonical rune boundary into the preferred display
// caret position (placing pill boundaries cleanly outside pill borders).
func (p PillProjection) CanonToDisplay(c int) int {
	return p.mapOffset(p.canonToDisplay, c)
}

func (p *PillProjection) mapOffset(offsets []int, pos int) int {
	pos = max(0, pos)
	if p.HasPads && len(offsets) > 0 {
		return offsets[min(pos, len(offsets)-1)]
	}
	if p.projected {
		return min(pos, p.canonLen)
	}
	return pos
}

// DisplaySelectionToCanon converts an ordered display rune range into a
// canonical rune range. Native selections can already refer to new text
// before the projection refreshes. Plain text needs no offset translation.
func (p PillProjection) DisplaySelectionToCanon(start, end int) (int, int) {
	if start > end {
		start, end = end, start
	}
	if !p.HasPads {
		return max(0, start), max(0, end)
	}
	return p.DisplayToCanon(start), p.DisplayToCanon(end)
}

// CanonSelectionToDisplay converts a canonical anchor/caret selection into
// display rune offsets, preserving selection direction and expanding an exact
// single-reference selection across its full padded pill.
func (p PillProjection) CanonSelectionToDisplay(anchor, caret int, refs []TrackedRef) (int, int) {
	if !p.HasPads {
		return p.CanonToDisplay(anchor), p.CanonToDisplay(caret)
	}
	lo, hi := anchor, caret
	reversed := false
	if lo > hi {
		lo, hi = hi, lo
		reversed = true
	}
	if lo < hi {
		for _, sp := range p.Spans {
			if sp.Padded && ((sp.RefIndex >= 0 && sp.RefIndex < len(refs)) || sp.Kind == TriggerVerbatim) &&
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

// IsPadAt reports whether display rune index d is a synthetic inner or outer
// padding rune inserted by ProjectInlinePills.
func (p PillProjection) IsPadAt(d int) bool {
	return p.HasPads && d >= 0 && d < len(p.isPad) && p.isPad[d]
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
	start, end := p.DisplaySelectionToCanon(dStart, dEnd)
	runes := []rune(p.Canonical)
	return string(runes[min(start, len(runes)):min(end, len(runes))])
}

// HasDisplaySpace reports whether the selection includes an attachment space
// projected as a non-breaking space.
func (p PillProjection) HasDisplaySpace(lo, hi int) bool {
	i, _ := slices.BinarySearch(p.nonbreaking, lo)
	return i < len(p.nonbreaking) && p.nonbreaking[i] < hi
}
