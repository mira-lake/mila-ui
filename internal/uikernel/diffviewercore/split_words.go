package diffviewercore

import (
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
	"github.com/mira-lake/mila-ui/internal/uikernel/textdiffcore"
)

const (
	maxDisplayBytes = 256 << 10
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
		return min(stateTabSize, 16)
	}
	if langTabSize > 0 {
		return min(langTabSize, 16)
	}
	return 4
}

// ExpandTabs matches the native editor's rune-column tab stop expansion and
// returns a byte-offset mapping from source bytes to expanded display bytes.
// With no tabs, pos is nil. Tab expansion beyond the comparison input
// budget returns an empty display and no mapping.
func ExpandTabs(line string, tabSize int) (string, []int) {
	tabSize = SideTabSize(tabSize, 0)
	if strings.IndexByte(line, '\t') < 0 {
		return line, nil
	}
	if len(line) > maxDisplayBytes {
		return "", nil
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
			if w > maxDisplayBytes-out.Len()-(len(line)-i-1) {
				return "", nil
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
	if len(pos) == 0 {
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
	tooWide  bool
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
	OldVer                uint64
	NewVer                uint64
	Inline                InlineMode
	FontFamily            string
	FontSize              float32
	FontWeight            int
	FontItalic            bool
	OldTabSize            int
	NewTabSize            int
	Scale                 float32
	NoInvisibleCharacters bool
}

// Shape the entire line once. Highlight boundaries are rune offsets in
// that layout, so kerning, ligatures and bidi runs keep their advances.
type projectSpan = func([]SplitWordSpan, int, int) []SplitWordSpan
type shapeLine = func(string) (float32, projectSpan)

// A changed run can contain unchanged words with different trailing
// spacing. Trim whole fields only, preserving the original byte offsets.
func trimMatchingFields(a, b string) (int, string) {
	const spaces = " \t\r\v\f"
	original := len(a)
	for a != "" && b != "" {
		i, j := strings.IndexAny(a, spaces), strings.IndexAny(b, spaces)
		if i < 0 {
			i = len(a)
		}
		if j < 0 {
			j = len(b)
		}
		if a[:i] != b[:j] {
			break
		}
		a, b = strings.TrimLeft(a[i:], spaces), strings.TrimLeft(b[j:], spaces)
	}
	skip := original - len(a)
	for a != "" && b != "" {
		i, j := strings.LastIndexAny(a, spaces)+1, strings.LastIndexAny(b, spaces)+1
		if a[i:] != b[j:] {
			break
		}
		a, b = strings.TrimRight(a[:i], spaces), strings.TrimRight(b[:j], spaces)
	}
	return skip, a
}

func wordSpans(text string, pos []int, segments []textdiffcore.Segment, kind textdiffcore.Kind, mode InlineMode, ignoreSpace bool, project projectSpan) []SplitWordSpan {
	var spans []SplitWordSpan
	cursor, runes := 0, 0
	offset := func(i int) int {
		next := DisplayOffset(pos, i)
		runes += utf8.RuneCountInString(text[cursor:next])
		cursor = next
		return runes
	}
	start, end, sourceEnd := -1, 0, 0
	at := 0
	for i, seg := range segments {
		if seg.Kind == textdiffcore.Equal {
			at += len(seg.Text)
			continue
		}
		if seg.Kind != kind {
			continue
		}
		lo := at
		at += len(seg.Text)
		change := seg.Text
		if ignoreSpace {
			const spaces = " \t\r\v\f"
			change = strings.TrimLeft(change, spaces)
			lo = at - len(change)
			change = strings.TrimRight(change, spaces)
			// Word tokens include following spaces. A replacement can
			// therefore reduce to the same word on both sides.
			peer := i + 1
			if kind == textdiffcore.Insert {
				peer = i - 1
			}
			if peer >= 0 && peer < len(segments) && segments[peer].Kind != textdiffcore.Equal && segments[peer].Kind != kind {
				other := strings.Trim(segments[peer].Text, spaces)
				if change == other {
					continue
				}
				if mode != InlineChar {
					skip, rest := trimMatchingFields(change, other)
					lo += skip
					change = rest
				}
			}
			if change == "" {
				continue
			}
		}
		sourceStart := seg.OldStart
		if kind == textdiffcore.Insert {
			sourceStart = seg.NewStart
		}
		sourceStart += utf8.RuneCountInString(seg.Text[:lo-(at-len(seg.Text))])
		left, right := offset(lo), offset(lo+len(change))
		if start < 0 {
			start = left
		} else if mode != inlineWordLine && !(mode == inlineWordAlt && sourceStart-sourceEnd <= 1) {
			spans = project(spans, start, end)
			start = left
		}
		end = right
		sourceEnd = sourceStart + utf8.RuneCountInString(change)
	}
	if start >= 0 {
		spans = project(spans, start, end)
	}
	return spans
}

func computePair(old, new string, key SplitWordCacheKey, ignoreSpace bool, oldAvail, newAvail float32, shape shapeLine) SplitWordLineCache {
	var entry SplitWordLineCache
	if old == new || len(old) > maxDisplayBytes || len(new) > maxDisplayBytes || !utf8.ValidString(old) || !utf8.ValidString(new) {
		return entry
	}
	a, ap := ExpandTabs(old, key.OldTabSize)
	b, bp := ExpandTabs(new, key.NewTabSize)
	displayA, displayB := a, b
	if !key.NoInvisibleCharacters {
		displayA, displayB = boxedText(a), boxedText(b)
	}
	aw, projectOld := shape(displayA)
	bw, projectNew := shape(displayB)
	entry.OldFullW, entry.NewFullW = aw, bw
	if aw > oldAvail && bw > newAvail {
		entry.tooWide = true
		return entry
	}
	res, err := textdiffcore.Compare(old, new, key.Inline != InlineChar)
	if err != nil {
		return entry
	}
	if a != "" {
		entry.OldSpans = wordSpans(a, ap, res.Segments, textdiffcore.Delete, key.Inline, ignoreSpace, projectOld)
	}
	if b != "" {
		entry.NewSpans = wordSpans(b, bp, res.Segments, textdiffcore.Insert, key.Inline, ignoreSpace, projectNew)
	}
	return entry
}

// SplitWordCache memoizes per-line intraline word spans keyed by
// SplitWordCacheKey and bounded to MaxSplitWordCachePairs entries.
type SplitWordCache struct {
	ignoreSpace bool
	valid       bool
	key         SplitWordCacheKey
	bases       map[Hunk]SplitWordPairKey
	pairs       map[SplitWordPairKey]SplitWordLineCache
}

// Reset invalidates the split-word cache and clears stored entries.
func (c *SplitWordCache) Reset() {
	c.valid = false
	clear(c.pairs)
	clear(c.bases)
}

// SyncKey prepares the cache for key, clearing previously cached pairs whenever
// any cache key component changes.
func (c *SplitWordCache) SyncKey(key SplitWordCacheKey) {
	if !c.valid || c.key != key {
		clear(c.bases)
		c.key = key
		c.valid = true
		if c.pairs == nil {
			c.pairs = make(map[SplitWordPairKey]SplitWordLineCache)
		} else {
			clear(c.pairs)
		}
	}
}

// getOrCompute returns borrowed spans, valid until the next cache update.
func (c *SplitWordCache) getOrCompute(pair SplitWordPairKey, read func(Side, int) string, oldAvail, newAvail float32, shape shapeLine) SplitWordLineCache {
	if e, ok := c.pairs[pair]; ok && (!e.tooWide || e.OldFullW > oldAvail && e.NewFullW > newAvail) {
		return e
	}
	if len(c.pairs) >= MaxSplitWordCachePairs {
		clear(c.pairs)
	}
	e := computePair(read(SideOld, pair.OldLine), read(SideNew, pair.NewLine), c.key, c.ignoreSpace, oldAvail, newAvail, shape)
	c.pairs[pair] = e
	return e
}

// ClassicSplitWordLayout computes the text start offset and available
// non-scrolling text widths on the old and new panes for classic split-view
// intraline word overlays.
func ClassicSplitWordLayout(
	gutterW, charW, oldW, newW, trackW float32,
	classicIndicators bool,
) (textOffset, oldAvail, newAvail float32) {
	gw := kernelbase.NonNegFinite32(gutterW)
	cw := kernelbase.NonNegFinite32(charW)
	ow := kernelbase.NonNegFinite32(oldW)
	nw := kernelbase.NonNegFinite32(newW)
	tw := kernelbase.NonNegFinite32(trackW)
	pad := float32(4)
	if gw == 0 {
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
	shape shapeLine, ignoreSpace bool,
) []SplitWordHighlight {
	dst = dst[:0]
	if cache == nil || lineTop == nil || lineText == nil || shape == nil ||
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
		p.ClassicIndicators,
	)
	oldScrollX := kernelbase.NonNegFinite32(p.OldScrollX)
	newScrollX := kernelbase.NonNegFinite32(p.NewScrollX)
	oldClipMin := p.Pane.OldX + textOffset
	oldClipMax := p.Pane.OldX + p.Pane.OldW
	newClipMin := p.Pane.NewX + textOffset
	newClipMax := p.Pane.NewX + max(float32(0), p.Pane.NewW-kernelbase.NonNegFinite32(p.TrackW))
	visTop := p.ScrollY + float64(p.LocalTop)
	visBottom := p.ScrollY + float64(p.LocalBottom)
	if !kernelbase.IsFinite64(visTop) || !kernelbase.IsFinite64(visBottom) {
		return dst
	}
	if cache.ignoreSpace != ignoreSpace {
		cache.Reset()
		cache.ignoreSpace = ignoreSpace
	}
	cache.SyncKey(p.CacheKey)
	// Each pane has its own monotone coordinates. Seek and project only its
	// visible rows. A shared pair hits the cache on the second side.
	for _, side := range [...]Side{SideOld, SideNew} {
		want, avail, scroll, clipMin, clipMax := p.WantOld, oldAvail, oldScrollX, oldClipMin, oldClipMax
		if side == SideNew {
			want, avail, scroll, clipMin, clipMax = p.WantNew, newAvail, newScrollX, newClipMin, newClipMax
		}
		if !want || !(avail > 0) || !kernelbase.IsFinite32(clipMin) || !kernelbase.IsFinite32(clipMax) {
			continue
		}
		first := FirstVisibleHunk(hunks, side, visTop, lineTop)
		for i, h := range hunks[first:] {
			if h.OldStart < 0 || h.NewStart < 0 {
				continue
			}
			start, end := h.lines(side)
			if lineTop(side, start) >= visBottom {
				break
			}
			if h.OldEnd <= h.OldStart || h.NewEnd <= h.NewStart {
				continue
			}
			oldN, newN := h.OldEnd-h.OldStart, h.NewEnd-h.NewStart
			// Only the predecessor retained by FirstVisibleHunk can be
			// above the viewport. Equal lengths need no alignment reads.
			if i == 0 && oldN != newN && lineTop(side, end-1)+float64(p.LineHeight) <= visTop {
				continue
			}
			pairs := min(oldN, newN)
			base := cache.pairBase(h, lineText)
			start = base.OldLine
			if side == SideNew {
				start = base.NewLine
			}
			k := sort.Search(pairs, func(k int) bool { return lineTop(side, start+k)+float64(p.LineHeight) > visTop })
			for ; k < pairs; k++ {
				top := lineTop(side, start+k)
				if top >= visBottom {
					break
				}
				y := p.StageY + float32(top-p.ScrollY)
				if !kernelbase.IsFinite32(y) {
					continue
				}
				pair := SplitWordPairKey{base.OldLine + k, base.NewLine + k}
				entry := cache.getOrCompute(pair, lineText, oldAvail, newAvail, shape)
				width, spans := entry.OldFullW, entry.OldSpans
				if side == SideNew {
					width, spans = entry.NewFullW, entry.NewSpans
				}
				if width > avail {
					continue
				}
				for _, sp := range spans {
					x0 := max(clipMin, clipMin+sp.X0-scroll)
					x1 := min(clipMax, clipMin+sp.X1-scroll)
					if kernelbase.PosFinite32(x1 - x0) {
						dst = append(dst, SplitWordHighlight{side, Rect{X: x0, Y: y, W: x1 - x0, H: p.LineHeight}})
					}
				}
			}
		}
	}
	return dst
}
