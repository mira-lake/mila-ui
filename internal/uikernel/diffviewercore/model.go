package diffviewercore

import "math"

// Side identifies which side of a diff comparison a line or range belongs to.
type Side uint8

const (
	// SideOld identifies the original (left/before) buffer.
	SideOld Side = iota
	// SideNew identifies the updated (right/after) buffer.
	SideNew
)

// Layout selects how old and new buffers are arranged in a diff viewer.
type Layout uint8

const (
	// LayoutSplit places old and new panes side by side.
	LayoutSplit Layout = iota
	// LayoutUnified interleaves deleted and inserted lines in one stream.
	LayoutUnified
)

// Indicators selects how changed lines are marked in the gutter and text area.
type Indicators uint8

const (
	// IndicatorsClassic uses +/- markers and line washes.
	IndicatorsClassic Indicators = iota
	// IndicatorsBars uses compact change bars in the gutter.
	IndicatorsBars
)

// InlineMode selects intraline diff granularity.
type InlineMode uint8

const (
	// InlineWord highlights word-level intraline edits.
	InlineWord InlineMode = iota
	// InlineChar highlights character-level intraline edits.
	InlineChar
	// InlineNone disables intraline diff highlights.
	InlineNone
)

// Hunk describes a half-open changed line range in the old and new buffers.
type Hunk struct {
	OldStart int
	OldEnd   int
	NewStart int
	NewEnd   int
}

// LineRange identifies an inclusive line selection on one side of a diff.
type LineRange struct {
	Side  Side
	Start int
	End   int
}

// Contains reports whether line on side lies within the inclusive selection.
func (r LineRange) Contains(side Side, line int) bool {
	return r.Side == side && line >= r.Start && line <= r.End
}

// Rect is a plain UI-independent rectangle in DIPs.
type Rect struct {
	X float32
	Y float32
	W float32
	H float32
}

// AnnotationKey identifies the line where review annotations attach.
type AnnotationKey struct {
	Side Side
	Line int
}

// DefaultViewerHeight is the fallback height in DIPs when a caller does not
// provide a valid positive finite height for DiffViewer.
const DefaultViewerHeight float32 = 340

// ResolveViewerHeight clamps non-positive, NaN, or +Inf viewer heights to
// DefaultViewerHeight.
func ResolveViewerHeight(h float32) float32 {
	if !(h > 0) || math.IsInf(float64(h), 1) {
		return DefaultViewerHeight
	}
	return h
}

// ContextLines normalizes the configured context-line count around hunks:
// negative values collapse to 0, zero uses the default of 3, and positive
// values are preserved.
func ContextLines(configured int) int {
	switch {
	case configured < 0:
		return 0
	case configured == 0:
		return 3
	default:
		return configured
	}
}

// NeedUnifiedWordTint reports whether classic unified mode needs a custom
// added-word occurrence wash instead of the editor's flat occurrence fill.
func NeedUnifiedWordTint(layout Layout, indicators Indicators) bool {
	return layout == LayoutUnified && indicators != IndicatorsBars
}

// FormatVersionCaption formats the comparison subtitle when at least one title
// is present.
func FormatVersionCaption(oldTitle, newTitle string) (string, bool) {
	if oldTitle == "" && newTitle == "" {
		return "", false
	}
	return oldTitle + " → " + newTitle, true
}

// RenderFlags describes which optional diff viewer overlays and statistics
// passes are required for the current frame.
type RenderFlags struct {
	NeedGutter            bool
	NeedEmptyOldFiller    bool
	NeedClassicSplitWords bool
	NeedStats             bool
	EmptyDiff             bool
}

// EvaluateRenderFlags computes the active rendering passes for a diff viewer
// frame from its pure configuration and buffer lengths.
func EvaluateRenderFlags(
	layout Layout,
	indicators Indicators,
	inline InlineMode,
	noBackground, noLineNumbers, wrap, controls, hideStatus, comparing bool,
	oldLen, newLen int,
) RenderFlags {
	needGutter := !noBackground && !noLineNumbers
	needEmptyOld := !noBackground && layout == LayoutSplit && oldLen == 0 && newLen > 0
	needClassicSplit := !noBackground && !wrap && layout == LayoutSplit && indicators != IndicatorsBars && inline != InlineNone
	return RenderFlags{
		NeedGutter:            needGutter,
		NeedEmptyOldFiller:    needEmptyOld,
		NeedClassicSplitWords: needClassicSplit,
		NeedStats:             controls || !hideStatus || needGutter || needEmptyOld || needClassicSplit,
		EmptyDiff:             oldLen == 0 && newLen == 0 && !comparing,
	}
}

// StatsCache retains the last observed hunk list and line counts keyed by
// buffer versions and editability so warm frames avoid recomputing diff stats.
type StatsCache struct {
	OldVersion uint64
	NewVersion uint64
	Editable   bool
	Cached     bool
	Attached   bool
	Comparing  bool
	Hunks      []Hunk
	Count      int
	Added      int
	Deleted    int
}

// Reset clears cached statistics and attachment flags when the diff owner or
// either backing buffer changes.
func (c *StatsCache) Reset() {
	c.Cached = false
	c.Attached = false
	c.Comparing = false
	c.Hunks = c.Hunks[:0]
	c.Count, c.Added, c.Deleted = 0, 0, 0
}

// MarkComparing records that an asynchronous comparison is in progress and
// clears previously cached hunk counts.
func (c *StatsCache) MarkComparing() {
	c.Comparing = true
	c.Cached = false
	c.Hunks = c.Hunks[:0]
	c.Count, c.Added, c.Deleted = 0, 0, 0
}

// NeedsUpdate reports whether the cached hunks and line statistics must be
// refreshed for the current buffer versions and editability.
func (c *StatsCache) NeedsUpdate(oldVer, newVer uint64, editable bool) bool {
	return !(c.Cached && !c.Comparing && c.OldVersion == oldVer && c.NewVersion == newVer && c.Editable == editable)
}

// Commit stores freshly loaded hunks and line counts for the given buffer
// versions and editability.
func (c *StatsCache) Commit(oldVer, newVer uint64, editable bool, hunks []Hunk, added, deleted int) {
	c.Hunks = hunks
	c.Count = len(hunks)
	c.Added = max(0, added)
	c.Deleted = max(0, deleted)
	c.OldVersion = oldVer
	c.NewVersion = newVer
	c.Editable = editable
	c.Cached = true
	c.Comparing = false
}

// ShouldInvalidateToolbar reports whether toolbar navigation controls need a
// follow-up frame because attachment, hunk count, or comparison status changed.
func (c *StatsCache) ShouldInvalidateToolbar(wasAttached bool, prevCount int, prevComparing bool) bool {
	return (!wasAttached && (c.Count > 0 || c.Comparing)) || c.Count != prevCount || c.Comparing != prevComparing
}

func isFinite32(v float32) bool {
	f := float64(v)
	return !math.IsNaN(f) && !math.IsInf(f, 0)
}

func isFinite64(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}

func clamp01(v float32) float32 {
	if !isFinite32(v) || v <= 0 {
		return 0
	}
	if v >= 1 {
		return 1
	}
	return v
}
