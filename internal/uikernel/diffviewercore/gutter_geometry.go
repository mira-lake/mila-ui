package diffviewercore

import (
	"math"
	"sort"
)

// GutterDigits returns the minimum decimal digit column count reserved for
// lineCount lines in the diff gutter (at least 3 digits).
func GutterDigits(lineCount int) int {
	digits := 3
	for n := lineCount; n >= 1000; n /= 10 {
		digits++
	}
	return digits
}

// GutterWidth returns the diff-editor gutter width in DIPs for the given
// monospace digit width, buffer line counts, and line-number visibility.
func GutterWidth(charW float32, oldLines, newLines int, noLineNumbers bool) float32 {
	if noLineNumbers {
		return 6
	}
	if !(charW > 0) || !isFinite32(charW) {
		return 0
	}
	digits := GutterDigits(max(oldLines, newLines))
	w := float32(digits)*charW + charW*1.5 + 4 + 6
	if !isFinite32(w) {
		return 0
	}
	return float32(math.Ceil(float64(w)))
}

// VisibleLocalRange clips the painter's visible vertical span into the
// element's local [0, rH] coordinate range.
func VisibleLocalRange(rY, rH, visY, visH float32) (localTop, localBottom float32, ok bool) {
	if !isFinite32(rY) || !isFinite32(rH) || !isFinite32(visY) || !isFinite32(visH) || rH <= 0 || visH <= 0 {
		return 0, 0, false
	}
	localTop = max(float32(0), visY-rY)
	localBottom = min(rH, visY+visH-rY)
	if !isFinite32(localTop) || !isFinite32(localBottom) || localBottom <= localTop {
		return 0, 0, false
	}
	return localTop, localBottom, true
}

// TrackWidth returns the vertical scrollbar track width in DIPs reserved by a
// diff pane.
func TrackWidth(noScrollbars, fitContent bool, themeTrackW float32) float32 {
	if noScrollbars || fitContent {
		return 0
	}
	if themeTrackW > 0 && isFinite32(themeTrackW) {
		return themeTrackW
	}
	return 10
}

// SplitLeftWidth computes the width of the left (old) pane in split layout,
// respecting minimum column room and the configured split percentage.
func SplitLeftWidth(
	totalW, gutterW, charW, splitPercent, minBaseSpace, trackW float32,
	classicIndicators bool,
) float32 {
	if !isFinite32(totalW) || totalW <= 0 {
		return 0
	}
	room := max(totalW-1, float32(0))
	if !(splitPercent > 0) {
		return room / 2
	}
	gw := sanitizeNonNeg32(gutterW)
	cw := sanitizeNonNeg32(charW)
	tw := sanitizeNonNeg32(trackW)
	base := sanitizeNonNeg32(minBaseSpace)
	textX := gw + 4
	if classicIndicators {
		textX += 2 * cw
	}
	minSide := max(base, textX+12*cw+tw+4)
	if !isFinite32(minSide) || room < 2*minSide {
		return room / 2
	}
	share := min(splitPercent, 100) / 100
	return max(minSide, min(share*room, room-minSide))
}

// PaneLayout describes the horizontal bounds of the old and new diff panes.
type PaneLayout struct {
	OldX float32
	OldW float32
	NewX float32
	NewW float32
}

// ComputePaneLayout computes the old and new pane horizontal spans for unified
// or split diff layouts.
func ComputePaneLayout(
	rX, rW, gutterW, charW, splitPercent, minBaseSpace, trackW float32,
	unified, classicIndicators bool,
) PaneLayout {
	if !isFinite32(rX) || !isFinite32(rW) || rW <= 0 {
		return PaneLayout{OldX: sanitizeFinite32(rX), NewX: sanitizeFinite32(rX)}
	}
	if unified {
		return PaneLayout{OldX: rX, OldW: rW, NewX: rX, NewW: rW}
	}
	leftW := SplitLeftWidth(rW, gutterW, charW, splitPercent, minBaseSpace, trackW, classicIndicators)
	return PaneLayout{
		OldX: rX,
		OldW: leftW,
		NewX: rX + leftW + 1,
		NewW: max(float32(0), rW-leftW-1),
	}
}

// SideWrapWidth computes the available text wrapping width in DIPs inside one
// diff pane.
func SideWrapWidth(paneW, gutterW, charW, trackW float32, classicIndicators bool) float32 {
	pw := sanitizeNonNeg32(paneW)
	gw := sanitizeNonNeg32(gutterW)
	cw := sanitizeNonNeg32(charW)
	tw := sanitizeNonNeg32(trackW)
	textX := gw + 4
	if classicIndicators {
		textX += 2 * cw
	}
	ww := pw - textX - tw - 4
	return max(ww, cw*8)
}

// WrappedRowCount converts a measured wrapped text height and single-line
// height into a positive visual row count.
func WrappedRowCount(measuredH, oneLineH float32) int {
	if !(oneLineH > 0) || !isFinite32(oneLineH) || !isFinite32(measuredH) || measuredH <= 0 {
		return 1
	}
	rows := math.Round(float64(measuredH / oneLineH))
	if !isFinite64(rows) || rows < 1 {
		return 1
	}
	if rows > float64(math.MaxInt32) {
		return math.MaxInt32
	}
	return max(1, int(rows))
}

// FirstVisibleHunk binary-searches hunks for the index near the first
// potentially visible hunk at visTop, backing up by one predecessor so a
// tall hunk whose top precedes visTop is never skipped.
func FirstVisibleHunk(hunks []Hunk, layout Layout, visTop float64, lineTop func(Side, int) float64) int {
	if len(hunks) == 0 || lineTop == nil || !isFinite64(visTop) {
		return 0
	}
	// Jump near the first potentially visible hunk via binary search.
	first := sort.Search(len(hunks), func(i int) bool {
		_, bottom, ok := HunkVerticalBand(layout, hunks[i], lineTop)
		return ok && bottom > visTop
	})
	if first > 0 {
		first--
	}
	return first
}

// FirstVisibleLine binary-searches [start, end) for the first potentially
// visible line at visTop, keeping one predecessor in case its wrapped rows
// cross visTop.
func FirstVisibleLine(start, end int, visTop float64, lineTop func(int) float64) int {
	if end <= start || lineTop == nil || !isFinite64(visTop) {
		return start
	}
	// Binary-search the first potentially visible line inside large hunks,
	// keeping one predecessor in case its wrapped rows cross visTop.
	firstLine := start + sort.Search(end-start, func(i int) bool {
		return lineTop(start+i) >= visTop
	})
	if firstLine > start {
		firstLine--
	}
	return firstLine
}

func sanitizeNonNeg32(v float32) float32 {
	if !isFinite32(v) || v < 0 {
		return 0
	}
	return v
}

func sanitizeFinite32(v float32) float32 {
	if !isFinite32(v) {
		return 0
	}
	return v
}
