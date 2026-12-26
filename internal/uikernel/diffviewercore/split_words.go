package diffviewercore

import (
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
	"github.com/mira-lake/mila-ui/internal/uikernel/textdiffcore"
)

const (
	// MaxTabColumn caps rune-column tab stop expansion to match the native editor.
	MaxTabColumn = 256
	// MaxSplitWordCachePairs bounds the number of cached split-view line pairs
	// before clearing the cache on scroll through large diffs.
	MaxSplitWordCachePairs = 4096
)

// SideTabSize resolves the effective tab stop width for one side of a diff,
// preferring an explicit state tab size, then the language default, then 4.
func SideTabSize(stateTabSize, langTabSize int) int {
	if stateTabSize > 0 {
		return stateTabSize
	}
	if langTabSize > 0 {
		return langTabSize
	}
	return 4
}

// ExpandTabs matches the native editor's rune-column tab stop expansion and
// returns a byte-offset mapping from source bytes to expanded display bytes.
// When line contains no tabs, pos is nil to indicate an identity mapping.
func ExpandTabs(line string, tabSize int) (string, []int) {
	if tabSize <= 0 {
		tabSize = 4
	}
	if strings.IndexByte(line, '\t') < 0 {
		return line, nil
	}
	pos := make([]int, len(line)+1)
	var out strings.Builder
	out.Grow(len(line) + 8)
	col := 0
	for i := 0; i < len(line); {
		r, size := utf8.DecodeRuneInString(line[i:])
		dispStart := out.Len()
		for b := 0; b < size; b++ {
			pos[i+b] = dispStart
		}
		if r == '\t' {
			w := tabSize - col%tabSize
			if col >= MaxTabColumn {
				w = 1
			}
			for range w {
				out.WriteByte(' ')
			}
			col += w
		} else {
			out.WriteString(line[i : i+size])
			col++
		}
		i += size
	}
	pos[len(line)] = out.Len()
	return out.String(), pos
}

// DisplayOffset maps a source byte offset through the slice returned by
// ExpandTabs, treating a nil pos slice as an identity mapping.
func DisplayOffset(pos []int, byteOff int) int {
	if byteOff <= 0 {
		return 0
	}
	if pos == nil {
		return byteOff
	}
	if byteOff >= len(pos) {
		return pos[len(pos)-1]
	}
	return pos[byteOff]
}

// SplitWordSpan records one intraline highlight horizontal span [X0, X1] in DIPs.
type SplitWordSpan struct {
	X0 float32
	X1 float32
}

// SplitWordLineCache holds cached measured intraline word spans and full-line
// widths for one paired (oldLine, newLine) row.
type SplitWordLineCache struct {
	OldFullW float32
	NewFullW float32
	OldSpans []SplitWordSpan
	NewSpans []SplitWordSpan
}

// SplitWordPairKey identifies one paired row in a split diff hunk.
type SplitWordPairKey struct {
	OldLine int
	NewLine int
}

// SplitWordCacheKey captures every input that affects cached intraline word
// highlight measurements so any version, font, tab-size, inline-mode, or scale
// change invalidates the cache.
type SplitWordCacheKey struct {
	OldVer     uint64
	NewVer     uint64
	Inline     InlineMode
	FontFamily string
	FontSize   float32
	FontWeight int
	FontItalic bool
	OldTabSize int
	NewTabSize int
	Scale      float32
}

type linearTextMeasurer struct {
	measure func(string) float32
	disp    string
	cursor  int
	x       float32
}

func (m *linearTextMeasurer) advanceTo(offset int) float32 {
	if offset <= m.cursor {
		return m.x
	}
	if offset > len(m.disp) {
		offset = len(m.disp)
	}
	if m.measure != nil {
		w := m.measure(m.disp[m.cursor:offset])
		if kernelbase.PosFinite32(w) {
			m.x += w
		}
	}
	m.cursor = offset
	return m.x
}

// ComputeSplitWordLineCache compares oldText and newText via textdiffcore,
// expands tabs per side, and measures deleted and inserted horizontal spans in
// a single linear pass per side.
func ComputeSplitWordLineCache(
	oldText, newText string,
	wordsMode bool,
	oldTabSize, newTabSize int,
	measureWidth func(string) float32,
) SplitWordLineCache {
	if measureWidth == nil {
		return SplitWordLineCache{}
	}
	res, err := textdiffcore.Compare(oldText, newText, wordsMode)
	if err != nil {
		return SplitWordLineCache{}
	}
	hasDel, hasIns := false, false
	for _, seg := range res.Segments {
		switch seg.Kind {
		case textdiffcore.Delete:
			hasDel = true
		case textdiffcore.Insert:
			hasIns = true
		}
	}
	if !hasDel && !hasIns {
		return SplitWordLineCache{}
	}
	var entry SplitWordLineCache
	var oldPos, newPos []int
	var oldMeas, newMeas linearTextMeasurer
	if hasDel {
		oldDisp, pos := ExpandTabs(oldText, oldTabSize)
		oldPos = pos
		oldMeas = linearTextMeasurer{measure: measureWidth, disp: oldDisp}
	}
	if hasIns {
		newDisp, pos := ExpandTabs(newText, newTabSize)
		newPos = pos
		newMeas = linearTextMeasurer{measure: measureWidth, disp: newDisp}
	}
	oldByte, newByte := 0, 0
	for _, seg := range res.Segments {
		switch seg.Kind {
		case textdiffcore.Equal:
			oldByte += len(seg.Text)
			newByte += len(seg.Text)
		case textdiffcore.Delete:
			start, end := oldByte, oldByte+len(seg.Text)
			oldByte = end
			x0 := oldMeas.advanceTo(DisplayOffset(oldPos, start))
			x1 := oldMeas.advanceTo(DisplayOffset(oldPos, end))
			if x1 > x0 {
				entry.OldSpans = append(entry.OldSpans, SplitWordSpan{X0: x0, X1: x1})
			}
		case textdiffcore.Insert:
			start, end := newByte, newByte+len(seg.Text)
			newByte = end
			x0 := newMeas.advanceTo(DisplayOffset(newPos, start))
			x1 := newMeas.advanceTo(DisplayOffset(newPos, end))
			if x1 > x0 {
				entry.NewSpans = append(entry.NewSpans, SplitWordSpan{X0: x0, X1: x1})
			}
		}
	}
	if hasDel {
		entry.OldFullW = oldMeas.advanceTo(len(oldMeas.disp))
	}
	if hasIns {
		entry.NewFullW = newMeas.advanceTo(len(newMeas.disp))
	}
	return entry
}

// SplitWordCache memoizes per-line intraline word spans keyed by
// SplitWordCacheKey and bounded to MaxSplitWordCachePairs entries.
type SplitWordCache struct {
	valid bool
	key   SplitWordCacheKey
	pairs map[SplitWordPairKey]SplitWordLineCache
}

// Reset invalidates the split-word cache and clears stored entries.
func (c *SplitWordCache) Reset() {
	c.valid = false
	clear(c.pairs)
}

// SyncKey prepares the cache for key, clearing previously cached pairs whenever
// any cache key component changes.
func (c *SplitWordCache) SyncKey(key SplitWordCacheKey) {
	if !c.valid || c.key != key {
		c.key = key
		c.valid = true
		if c.pairs == nil {
			c.pairs = make(map[SplitWordPairKey]SplitWordLineCache)
		} else {
			clear(c.pairs)
		}
	}
}

// GetOrCompute returns the cached SplitWordLineCache for (oldLine, newLine) or
// computes and stores it via ComputeSplitWordLineCache.
func (c *SplitWordCache) GetOrCompute(
	oldLine, newLine int,
	oldText, newText func() string,
	wordsMode bool,
	oldTabSize, newTabSize int,
	measureWidth func(string) float32,
) SplitWordLineCache {
	pairKey := SplitWordPairKey{OldLine: oldLine, NewLine: newLine}
	if entry, ok := c.pairs[pairKey]; ok {
		return entry
	}
	if c.pairs == nil {
		c.pairs = make(map[SplitWordPairKey]SplitWordLineCache)
	} else if len(c.pairs) >= MaxSplitWordCachePairs {
		clear(c.pairs)
	}
	var oldStr, newStr string
	if oldText != nil {
		oldStr = oldText()
	}
	if newText != nil {
		newStr = newText()
	}
	entry := ComputeSplitWordLineCache(oldStr, newStr, wordsMode, oldTabSize, newTabSize, measureWidth)
	c.pairs[pairKey] = entry
	return entry
}

// ClassicSplitWordLayout computes the text start offset and available
// non-scrolling text widths on the old and new panes for classic split-view
// intraline word overlays.
func ClassicSplitWordLayout(
	gutterW, charW, oldW, newW, trackW float32,
	noLineNumbers, classicIndicators bool,
) (textOffset, oldAvail, newAvail float32) {
	gw := kernelbase.NonNegFinite32(gutterW)
	cw := kernelbase.NonNegFinite32(charW)
	ow := kernelbase.NonNegFinite32(oldW)
	nw := kernelbase.NonNegFinite32(newW)
	tw := kernelbase.NonNegFinite32(trackW)
	pad := float32(4)
	if noLineNumbers {
		gw = 0
		pad = 8
	}
	textOffset = gw + pad
	if classicIndicators {
		textOffset += 2 * cw
	}
	oldAvail = max(float32(0), ow-textOffset-4)
	newAvail = max(float32(0), nw-textOffset-tw-4)
	return textOffset, oldAvail, newAvail
}

// SplitWordHighlight represents one intraline word overlay rectangle to fill.
type SplitWordHighlight struct {
	Side Side
	Rect Rect
}

// SplitWordProjectParams configures classic split-view intraline word overlay
// projection for one paint pass.
type SplitWordProjectParams struct {
	StageY            float32
	LocalTop          float32
	LocalBottom       float32
	ScrollY           float64
	OldScrollX        float32
	NewScrollX        float32
	LineHeight        float32
	GutterW           float32
	CharW             float32
	TrackW            float32
	NoLineNumbers     bool
	ClassicIndicators bool
	Pane              PaneLayout
	CacheKey          SplitWordCacheKey
	WantOld           bool
	WantNew           bool
}

// ProjectSplitWordHighlights projects visible classic split-view intraline
// word overlay rectangles into dst[:0], updating cache for any uncached pairs.
func ProjectSplitWordHighlights(
	dst []SplitWordHighlight,
	cache *SplitWordCache,
	p SplitWordProjectParams,
	hunks []Hunk,
	lineTop func(Side, int) float64,
	lineText func(Side, int) string,
	measureWidth func(string) float32,
) []SplitWordHighlight {
	dst = dst[:0]
	if cache == nil || lineTop == nil || lineText == nil || measureWidth == nil ||
		len(hunks) == 0 || (!p.WantOld && !p.WantNew) || p.CacheKey.Inline == InlineNone {
		return dst
	}
	if !kernelbase.IsFinite64(p.ScrollY) || !kernelbase.PosFinite32(p.LineHeight) ||
		!kernelbase.IsFinite32(p.StageY) || !kernelbase.IsFinite32(p.LocalTop) || !kernelbase.IsFinite32(p.LocalBottom) ||
		p.LocalBottom <= p.LocalTop {
		return dst
	}
	textOffset, oldAvail, newAvail := ClassicSplitWordLayout(
		p.GutterW, p.CharW, p.Pane.OldW, p.Pane.NewW, p.TrackW,
		p.NoLineNumbers, p.ClassicIndicators,
	)
	oldScrollX := kernelbase.NonNegFinite32(p.OldScrollX)
	newScrollX := kernelbase.NonNegFinite32(p.NewScrollX)
	oldClipMin := p.Pane.OldX + textOffset
	oldClipMax := p.Pane.OldX + p.Pane.OldW
	newClipMin := p.Pane.NewX + textOffset
	newClipMax := p.Pane.NewX + max(float32(0), p.Pane.NewW-p.TrackW)
	visTop := p.ScrollY + float64(p.LocalTop)
	visBottom := p.ScrollY + float64(p.LocalBottom)
	if !kernelbase.IsFinite64(visTop) || !kernelbase.IsFinite64(visBottom) {
		return dst
	}
	cache.SyncKey(p.CacheKey)
	wordsMode := p.CacheKey.Inline != InlineChar

	first := FirstVisibleHunk(hunks, LayoutSplit, visTop, lineTop)
	for i := first; i < len(hunks); i++ {
		h := hunks[i]
		bandTop, bandBottom, ok := HunkVerticalBand(LayoutSplit, h, lineTop)
		if !ok {
			continue
		}
		if bandTop >= visBottom {
			break
		}
		if bandBottom <= visTop {
			continue
		}
		if h.OldStart < 0 || h.NewStart < 0 {
			continue
		}
		pairs := min(h.OldEnd-h.OldStart, h.NewEnd-h.NewStart)
		if pairs <= 0 {
			continue
		}
		firstPair := sort.Search(pairs, func(k int) bool {
			return lineTop(SideOld, h.OldStart+k)+float64(p.LineHeight) > visTop ||
				lineTop(SideNew, h.NewStart+k)+float64(p.LineHeight) > visTop
		})
		for k := firstPair; k < pairs; k++ {
			oldLine, newLine := h.OldStart+k, h.NewStart+k
			oldTop := lineTop(SideOld, oldLine)
			newTop := lineTop(SideNew, newLine)
			if !kernelbase.IsFinite64(oldTop) || !kernelbase.IsFinite64(newTop) {
				continue
			}
			if oldTop >= visBottom && newTop >= visBottom {
				break
			}
			oldVisible := p.WantOld && oldTop+float64(p.LineHeight) > visTop && oldTop < visBottom
			newVisible := p.WantNew && newTop+float64(p.LineHeight) > visTop && newTop < visBottom
			if !oldVisible && !newVisible {
				continue
			}
			entry := cache.GetOrCompute(
				oldLine, newLine,
				func() string { return lineText(SideOld, oldLine) },
				func() string { return lineText(SideNew, newLine) },
				wordsMode,
				p.CacheKey.OldTabSize,
				p.CacheKey.NewTabSize,
				measureWidth,
			)
			if oldVisible && len(entry.OldSpans) > 0 && entry.OldFullW <= oldAvail {
				y := p.StageY + float32(oldTop-p.ScrollY)
				if kernelbase.IsFinite32(y) {
					for _, sp := range entry.OldSpans {
						x0 := max(oldClipMin, p.Pane.OldX+textOffset+sp.X0-oldScrollX)
						x1 := min(oldClipMax, p.Pane.OldX+textOffset+sp.X1-oldScrollX)
						if x1 > x0 {
							dst = append(dst, SplitWordHighlight{
								Side: SideOld,
								Rect: Rect{X: x0, Y: y, W: x1 - x0, H: p.LineHeight},
							})
						}
					}
				}
			}
			if newVisible && len(entry.NewSpans) > 0 && entry.NewFullW <= newAvail {
				y := p.StageY + float32(newTop-p.ScrollY)
				if kernelbase.IsFinite32(y) {
					for _, sp := range entry.NewSpans {
						x0 := max(newClipMin, p.Pane.NewX+textOffset+sp.X0-newScrollX)
						x1 := min(newClipMax, p.Pane.NewX+textOffset+sp.X1-newScrollX)
						if x1 > x0 {
							dst = append(dst, SplitWordHighlight{
								Side: SideNew,
								Rect: Rect{X: x0, Y: y, W: x1 - x0, H: p.LineHeight},
							})
						}
					}
				}
			}
		}
	}
	return dst
}
