package diffviewercore

import (
	"strings"

	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
	"github.com/mira-lake/mila-ui/internal/uikernel/textdiffcore"
)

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

// ClearExpanded clears the expanded-gap suppression flag so HintForGap
// re-verifies interior gaps after all collapsed regions are restored.
func (c *ScopeHintCache) ClearExpanded() {
	if !c.anyGapExpanded {
		return
	}
	c.anyGapExpanded = false
	c.allGapsCheckedAt = 0
	c.allGapsUnexp = false
	c.checkedLineCount = 0
}

// NeedsRebuild reports whether the cached scope hints are stale for the given
// buffer versions and normalized context-line count.
func (c *ScopeHintCache) NeedsRebuild(oldVer, newVer uint64, ctx int) bool {
	return !c.cached || c.oldVer != oldVer || c.newVer != newVer || c.ctx != ctx
}

const (
	maxRetainedScopeLines = 4096
	// maxScopeScanLines bounds the prefix scanned for optional separator scope
	// hints so very large files omit distant hints instead of rescanning the
	// whole prefix on every edit.
	maxScopeScanLines = 16384
)

// RebuildPrefix recomputes the unique gap-size-to-scope-hint map from a single
// prefix slice read up to the furthest gap within maxScopeScanLines, avoiding
// per-line string allocations while leaving no reference to the prefix after
// returning.
func (c *ScopeHintCache) RebuildPrefix(
	oldVer, newVer uint64,
	ctx int,
	hunks []Hunk,
	newLineCount int,
	readPrefix func(maxLine int) string,
) {
	if readPrefix == nil {
		c.rebuildWith(oldVer, newVer, ctx, hunks, newLineCount, maxScopeScanLines, nil)
		return
	}
	c.rebuildWith(oldVer, newVer, ctx, hunks, newLineCount, maxScopeScanLines, func(dst []string) {
		prefix := readPrefix(len(dst))
		for i := range dst {
			if prefix == "" {
				dst[i] = ""
				continue
			}
			nl := strings.IndexByte(prefix, '\n')
			var line string
			if nl < 0 {
				line, prefix = prefix, ""
			} else {
				line, prefix = prefix[:nl], prefix[nl+1:]
			}
			if n := len(line); n > 0 && line[n-1] == '\r' {
				line = line[:n-1]
			}
			dst[i] = line
		}
	})
}

func (c *ScopeHintCache) rebuildWith(
	oldVer, newVer uint64,
	ctx int,
	hunks []Hunk,
	newLineCount int,
	maxScanLines int,
	fillLines func(dst []string),
) {
	needed := 0
	defer func() {
		clear(c.lineScratch)
		if needed <= maxRetainedScopeLines && cap(c.lineScratch) > maxRetainedScopeLines {
			c.lineScratch = nil
		} else {
			c.lineScratch = c.lineScratch[:0]
		}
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
	if len(hunks) < 2 || fillLines == nil {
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
		bl := min(m.beforeLine, newLineCount)
		if maxScanLines > 0 && bl > maxScanLines {
			delete(c.matchScratch, hidden)
			continue
		}
		if bl > maxLine {
			maxLine = bl
		}
	}
	if len(c.matchScratch) == 0 || maxLine == 0 {
		return
	}
	needed = maxLine
	if cap(c.lineScratch) < maxLine {
		c.lineScratch = make([]string, maxLine)
	} else {
		c.lineScratch = c.lineScratch[:maxLine]
	}
	fillLines(c.lineScratch)
	if c.hints == nil {
		c.hints = make(map[int]ScopeGapHint, len(c.matchScratch))
	}
	scopes := textdiffcore.IndexScopes(c.lineScratch)
	for hidden, m := range c.matchScratch {
		if scope := scopes.Enclosing(m.beforeLine); scope != "" {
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
	if !kernelbase.IsFinite64(t0) || !kernelbase.IsFinite64(t1) || t0 < 0 || t1 < 0 {
		return false
	}
	return t0 == t1
}
