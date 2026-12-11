package diffviewercore

import "github.com/mira-lake/mila-ui/internal/uikernel/textdiffcore"

// SeparatorState tracks diff separator fold/expand transition frames so
// clicked or bulk-expanded separators hide immediately while the native layout
// catches up on the next frame.
type SeparatorState struct {
	Initialized       bool
	Layout            Layout
	ExpandAll         bool
	ContextLines      int
	Transition        bool
	ExpandedThisBuild bool
	SyncRequested     bool
}

// Reset clears separator transition state when the diff owner or buffers change.
func (s *SeparatorState) Reset() {
	s.Initialized = false
	s.Transition = false
	s.ExpandedThisBuild = false
	s.SyncRequested = false
}

// BeginFrame updates transition detection for layout, expand-all, or
// context-line changes and reports whether a follow-up layout frame should be
// requested.
func (s *SeparatorState) BeginFrame(layout Layout, expandUnchanged bool, contextLines int) (requestLayoutFrame bool) {
	s.ExpandedThisBuild = false
	s.Transition = s.Initialized && (s.Layout != layout || s.ExpandAll != expandUnchanged || s.ContextLines != contextLines)
	if s.Transition {
		s.SyncRequested = false
		requestLayoutFrame = true
	} else if !expandUnchanged {
		s.SyncRequested = false
	}
	s.Initialized = true
	s.Layout = layout
	s.ExpandAll = expandUnchanged
	s.ContextLines = contextLines
	return requestLayoutFrame
}

// MarkTransition marks the separator state as mid-transition after a toolbar
// layout or expand-all toggle.
func (s *SeparatorState) MarkTransition() {
	s.Transition = true
}

// MarkExpandedThisBuild records that a separator expand action fired during
// the current build frame.
func (s *SeparatorState) MarkExpandedThisBuild() {
	s.ExpandedThisBuild = true
}

// ShouldHide reports whether a separator with lines hidden rows must be hidden
// on the current transition frame and whether a follow-up layout frame should
// be requested.
func (s *SeparatorState) ShouldHide(expandUnchanged bool, lines int) (hide, requestLayoutFrame bool) {
	if !(s.Transition || s.ExpandedThisBuild || (expandUnchanged && lines > 0)) {
		return false, false
	}
	if s.Transition || s.ExpandedThisBuild {
		return true, true
	}
	if !s.SyncRequested {
		s.SyncRequested = true
		return true, true
	}
	return true, false
}

// SeparatorActionKind identifies an unmodified-lines separator expand action.
type SeparatorActionKind uint8

const (
	// SeparatorExpandUp expands lines upward from the bottom of the gap.
	SeparatorExpandUp SeparatorActionKind = iota
	// SeparatorExpandDown expands lines downward from the top of the gap.
	SeparatorExpandDown
	// SeparatorExpandAll reveals every hidden line in the gap.
	SeparatorExpandAll
)

// SeparatorChevronKind classifies which direction buttons a separator displays.
type SeparatorChevronKind uint8

const (
	// SeparatorChevronUp displays a single upward chevron (first gap).
	SeparatorChevronUp SeparatorChevronKind = iota
	// SeparatorChevronDown displays a single downward chevron (last gap).
	SeparatorChevronDown
	// SeparatorChevronAll displays a single unfold button when lines <= step.
	SeparatorChevronAll
	// SeparatorChevronBoth displays both downward and upward chevrons.
	SeparatorChevronBoth
)

// ClassifySeparatorChevrons determines which chevron controls a collapsed gap
// separator should present.
func ClassifySeparatorChevrons(first, last bool, lines, step int) SeparatorChevronKind {
	switch {
	case first:
		return SeparatorChevronUp
	case last:
		return SeparatorChevronDown
	case lines <= step:
		return SeparatorChevronAll
	default:
		return SeparatorChevronBoth
	}
}

// ResolveSeparatorAction upgrades any directional expand action to
// SeparatorExpandAll when Shift is held.
func ResolveSeparatorAction(base SeparatorActionKind, shiftHeld bool) SeparatorActionKind {
	if shiftHeld {
		return SeparatorExpandAll
	}
	return base
}

// ScopeHintReserve calculates the leading width reserved for separator
// chevrons and label text plus the trailing inset for the scope-context hint.
func ScopeHintReserve(
	pad, spaceHalf, spaceOne, spaceOneHalf, labelW float32,
	first, last bool,
	lines, step int,
) (leftReserve, rightInset float32) {
	chevrons := float32(20)
	if !first && !last && lines > step {
		chevrons = 40 + spaceHalf
	}
	leftReserve = pad + spaceOneHalf + chevrons + spaceHalf + labelW + 2*spaceOne + 12
	rightInset = pad + spaceOneHalf
	return leftReserve, rightInset
}

// ScopeGapSpan records the inclusive hidden line indices in the new buffer for
// an interior gap between two consecutive hunks.
type ScopeGapSpan struct {
	FirstHidden int
	LastHidden  int
}

// ScopeGapHint associates a uniquely matched gap size with its enclosing scope
// header and hidden line span.
type ScopeGapHint struct {
	Hint        string
	FirstHidden int
	LastHidden  int
}

// ScopeGapTracker tracks the initial line count observed for one separator
// element so partial expansion can be detected without mutating host state.
type ScopeGapTracker struct {
	OldVer       uint64
	NewVer       uint64
	Ctx          int
	InitialLines int
	Initialized  bool
}

// Observe updates the tracked baseline for (oldVer, newVer, ctx) and reports
// whether the separator's hidden line count has changed from its initial value.
func (t *ScopeGapTracker) Observe(oldVer, newVer uint64, ctx, lines int) (expanded bool) {
	if !t.Initialized || t.OldVer != oldVer || t.NewVer != newVer || t.Ctx != ctx {
		t.OldVer = oldVer
		t.NewVer = newVer
		t.Ctx = ctx
		t.InitialLines = lines
		t.Initialized = true
		return false
	}
	return lines != t.InitialLines
}

type scopeGapMatch struct {
	firstHidden int
	lastHidden  int
	beforeLine  int
	count       int
}

// ScopeHintCache indexes unexpanded interior gaps between hunks and resolves
// enclosing scope headers from the new buffer via textdiffcore.
type ScopeHintCache struct {
	oldVer           uint64
	newVer           uint64
	ctx              int
	cached           bool
	anyGapExpanded   bool
	buildGen         uint64
	allGapsCheckedAt uint64
	allGapsUnexp     bool
	checkedLineCount int
	allGaps          []ScopeGapSpan
	hints            map[int]ScopeGapHint
	lineScratch      []string
	matchScratch     map[int]scopeGapMatch
}

// BeginFrame advances the per-build generation so HintForGap verifies allGaps
// at most once per rendered frame instead of rescanning on every separator.
func (c *ScopeHintCache) BeginFrame() {
	c.buildGen++
	if c.buildGen == 0 {
		c.allGapsCheckedAt = 0
		c.allGapsUnexp = false
		c.buildGen = 1
	}
}

// Reset clears cached scope hints and expansion tracking when the diff owner
// or either buffer changes.
func (c *ScopeHintCache) Reset() {
	c.cached = false
	c.anyGapExpanded = false
	c.allGapsCheckedAt = 0
	c.allGapsUnexp = false
	c.checkedLineCount = 0
	c.allGaps = c.allGaps[:0]
	clear(c.hints)
	clear(c.lineScratch)
	c.lineScratch = nil
	clear(c.matchScratch)
}

// MarkAnyGapExpanded disables inferred scope hints for the current buffer
// versions once any separator gap has been partially expanded.
func (c *ScopeHintCache) MarkAnyGapExpanded() {
	c.anyGapExpanded = true
	c.allGapsUnexp = false
	c.allGapsCheckedAt = c.buildGen
}

// NeedsRebuild reports whether the cached scope hints are stale for the given
// buffer versions and normalized context-line count.
func (c *ScopeHintCache) NeedsRebuild(oldVer, newVer uint64, ctx int) bool {
	return !c.cached || c.oldVer != oldVer || c.newVer != newVer || c.ctx != ctx
}

// Rebuild recomputes the unique gap-size-to-scope-hint map for hunks and the
// new buffer while reusing internal scratch containers.
func (c *ScopeHintCache) Rebuild(
	oldVer, newVer uint64,
	ctx int,
	hunks []Hunk,
	newLineCount int,
	newLine func(int) string,
) {
	defer func() {
		clear(c.lineScratch)
		c.lineScratch = c.lineScratch[:0]
	}()
	if ctx < 0 {
		ctx = 0
	}
	c.oldVer, c.newVer, c.ctx = oldVer, newVer, ctx
	c.cached = true
	c.anyGapExpanded = false
	c.allGapsCheckedAt = 0
	c.allGapsUnexp = false
	c.checkedLineCount = 0
	c.allGaps = c.allGaps[:0]
	clear(c.hints)
	if newLineCount <= 0 {
		clear(c.lineScratch)
		c.lineScratch = nil
		return
	}
	if len(hunks) < 2 || newLine == nil {
		return
	}
	if c.matchScratch == nil {
		c.matchScratch = make(map[int]scopeGapMatch, len(hunks)-1)
	} else {
		clear(c.matchScratch)
	}
	for i := 1; i < len(hunks); i++ {
		prev, cur := hunks[i-1], hunks[i]
		if prev.OldEnd < 0 || prev.NewEnd < 0 || cur.OldStart < prev.OldEnd || cur.NewStart < prev.NewEnd {
			continue
		}
		n := min(cur.OldStart-prev.OldEnd, cur.NewStart-prev.NewEnd)
		// Guard against 2*ctx overflow on extreme inputs while checking hidden > 1.
		if n <= 1 || ctx > (n-2)/2 {
			continue
		}
		hidden := n - 2*ctx
		if hidden <= 1 {
			continue
		}
		firstHidden := max(0, prev.NewEnd+ctx)
		beforeLine := max(0, prev.NewEnd+n-ctx)
		lastHidden := beforeLine - 1
		c.allGaps = append(c.allGaps, ScopeGapSpan{
			FirstHidden: firstHidden,
			LastHidden:  lastHidden,
		})
		m := c.matchScratch[hidden]
		m.count++
		if m.count == 1 {
			m.firstHidden = firstHidden
			m.lastHidden = lastHidden
			m.beforeLine = beforeLine
		}
		c.matchScratch[hidden] = m
	}
	maxLine := 0
	for hidden, m := range c.matchScratch {
		if m.count != 1 {
			delete(c.matchScratch, hidden)
			continue
		}
		if bl := min(m.beforeLine, newLineCount); bl > maxLine {
			maxLine = bl
		}
	}
	if len(c.matchScratch) == 0 || maxLine == 0 {
		return
	}
	if cap(c.lineScratch) < maxLine {
		c.lineScratch = make([]string, maxLine)
	} else {
		c.lineScratch = c.lineScratch[:maxLine]
	}
	for i := range maxLine {
		c.lineScratch[i] = newLine(i)
	}
	if c.hints == nil {
		c.hints = make(map[int]ScopeGapHint, len(c.matchScratch))
	}
	for hidden, m := range c.matchScratch {
		if scope := textdiffcore.FindEnclosingScope(c.lineScratch, m.beforeLine); scope != "" {
			c.hints[hidden] = ScopeGapHint{
				Hint:        scope,
				FirstHidden: m.firstHidden,
				LastHidden:  m.lastHidden,
			}
		}
	}
}

// HintForGap returns the enclosing scope hint for an interior gap of lines
// hidden rows when it uniquely matches an unexpanded gap and no sibling gap
// has been expanded. When BeginFrame is called once per build, allGaps is
// scanned at most once per frame so evaluating all separators stays O(G).
func (c *ScopeHintCache) HintForGap(lines, newLineCount int, lineTop func(int) float64) string {
	if lines <= 1 || c.anyGapExpanded || newLineCount <= 0 || lineTop == nil {
		return ""
	}
	gap, ok := c.hints[lines]
	if !ok {
		return ""
	}
	if c.buildGen != 0 && c.allGapsCheckedAt == c.buildGen && c.checkedLineCount == newLineCount {
		if !c.allGapsUnexp {
			return ""
		}
		return gap.Hint
	}
	if !gapSpanUnexpanded(gap.FirstHidden, gap.LastHidden, newLineCount, lineTop) {
		c.anyGapExpanded = true
		c.allGapsUnexp = false
		c.allGapsCheckedAt = c.buildGen
		c.checkedLineCount = newLineCount
		return ""
	}
	for _, span := range c.allGaps {
		if span.FirstHidden == gap.FirstHidden && span.LastHidden == gap.LastHidden {
			continue
		}
		if !gapSpanUnexpanded(span.FirstHidden, span.LastHidden, newLineCount, lineTop) {
			c.anyGapExpanded = true
			c.allGapsUnexp = false
			c.allGapsCheckedAt = c.buildGen
			c.checkedLineCount = newLineCount
			return ""
		}
	}
	if c.buildGen != 0 {
		c.allGapsCheckedAt = c.buildGen
		c.allGapsUnexp = true
		c.checkedLineCount = newLineCount
	}
	return gap.Hint
}

func gapSpanUnexpanded(firstHidden, lastHidden, newLineCount int, lineTop func(int) float64) bool {
	if firstHidden < 0 || lastHidden <= firstHidden || lastHidden >= newLineCount {
		return false
	}
	t0 := lineTop(firstHidden)
	t1 := lineTop(lastHidden)
	if !isFinite64(t0) || !isFinite64(t1) || t0 < 0 || t1 < 0 {
		return false
	}
	return t0 == t1
}
