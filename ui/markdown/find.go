package markdown

import (
	"cmp"
	"fmt"
	"slices"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	nativemd "github.com/egoist/mygo/ui/markdown"
	"github.com/egoist/mygo/ui/markdown/parser"
	"github.com/mira-lake/mila-ui/internal/uishared/codechrome"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type findBlockKind uint8

const (
	findBlockProse findBlockKind = iota
	findBlockHeading
	findBlockCode
	findBlockTable
	findBlockMath
)

type findMatch struct {
	entryIdx  int
	cellIdx   int // >= 0 for table cells
	byteStart int
	byteEnd   int
	runeStart int
	runeEnd   int
}

type findEntryMatch struct {
	match   findMatch
	ordinal int // 1-based global ordinal
}

type findTableCell struct {
	row       int
	col       int
	plain     string
	spans     []ui.Span
	spansHash uint64
	align     parser.Align
	hdr       bool
}

type findTableGeoKey struct {
	rev   uint64
	font  string
	size  float32
	lineH float32
	padX  float32
	padY  float32
	maxW  float32
	rtl   bool
}

type findTableGeo struct {
	valid  bool
	key    findTableGeoKey
	colW   []float32
	colX   []float32
	rowH   []float32
	rowY   []float32
	totalW float32
	totalH float32
	padX   float32
	padY   float32
	cells  []findShapedLayout
}

type findBlockEntry struct {
	id         uint64
	doc        *parser.Document
	blockIdx   int
	parserKind parser.Kind
	kind       findBlockKind
	start      int
	sourceLine int
	level      int
	plain      string
	spans      []ui.Span
	spansHash  uint64
	lineStarts []int

	tableCells      []findTableCell
	tableCols       int
	tableContentRev uint64
	tableGeo        findTableGeo

	el        ui.Element
	overlayEl ui.Element

	// Cached layout for highlight painting.
	cachedWidth     float32
	cachedFont      string
	cachedSize      float32
	cachedLineH     float32
	cachedRTL       bool
	cachedPlain     string
	cachedSpansHash uint64
	cachedWrapCode  bool
	cachedLayout    findShapedLayout
}

type findShapedLayout struct {
	valid  bool
	width  float32
	height float32
	rects  func(runeStart, runeEnd int) []ui.Rect
}

type readerFind struct {
	entries        map[uint64]*findBlockEntry
	codeBodies     map[int]ui.Element
	sorted         []*findBlockEntry
	entriesDirty   bool
	nextEntryID    uint64
	entriesRev     *ui.Signal[uint64]
	sessionGen     uint64
	matches        []findMatch
	matchesByEntry map[uint64][]findEntryMatch
	overlayEntries []*findBlockEntry
	lastQuery      string
	lastSource     string
	lastScrolled   findScrollKey
	hasScrolled    bool

	pendingReturnFocus bool
	dirtyPost          bool
	postGen            uint64

	// Internal performance counters verified by tests.
	sortCount     int
	lineScanCount int
}

type findScrollKey struct {
	query     string
	ordinal   int
	entryID   uint64
	byteStart int
}

func (f *readerFind) revSignal() *ui.Signal[uint64] {
	if f.entriesRev == nil {
		f.entriesRev = ui.NewSignal[uint64](0)
	}
	return f.entriesRev
}

func (f *readerFind) retire(st *State) {
	f.postGen++
	f.dirtyPost = false
	f.entries = nil
	f.codeBodies = nil
	f.sorted = nil
	f.entriesDirty = false
	f.matches = nil
	f.matchesByEntry = nil
	f.overlayEntries = nil
	f.lastQuery = ""
	f.lastSource = ""
	f.hasScrolled = false
	f.pendingReturnFocus = false
	if st != nil {
		if st.findOpenSig != nil && st.findOpenSig.Peek() {
			st.findOpenSig.Set(false)
		}
		if st.findCountSig != nil && st.findCountSig.Peek() != 0 {
			st.findCountSig.Set(0)
		}
		if st.findCurrentSig != nil && st.findCurrentSig.Peek() != 0 {
			st.findCurrentSig.Set(0)
		}
	}
}

func (f *readerFind) registerCodeBody(sourceLine int, el ui.Element) {
	if sourceLine <= 0 || !el.Valid() {
		return
	}
	if f.codeBodies == nil {
		f.codeBodies = make(map[int]ui.Element)
	}
	f.codeBodies[sourceLine] = el
	ui.OnCleanup(func() {
		if cur, ok := f.codeBodies[sourceLine]; ok && cur == el {
			delete(f.codeBodies, sourceLine)
		}
	})
}

func findColorsFor(tok *theme.Tokens) findColorPair {
	if tok == nil {
		tok = theme.TokensPtrFor(nil)
	}
	matchColor := tok.Accent.Blue.Surface
	active := tok.Accent.Brand.Border
	if tok.Traits.FlatRestingSurfaces {
		// Pure-black surfaces use SurfacePressed so non-current matches
		// remain visibly distinct while preserving AA text contrast.
		matchColor = tok.Accent.Blue.SurfacePressed
		// Black-mode accent borders use elevated opacity for 1px strokes;
		// blend toward SurfacePressed so inline find fills preserve AA text contrast.
		active = active.Mix(tok.Accent.Brand.SurfacePressed, 0.45)
	}
	return findColorPair{match: matchColor, current: active}
}

type inlineFrame struct {
	from, to int
	italic   bool
	weight   s.Weight
	strike   bool
	code     bool
	sub      bool
	inLink   bool
}

const (
	fnvOffset64 uint64 = 14695981039346656037
	fnvPrime64  uint64 = 1099511628211
)

func hashMixByte(h uint64, b byte) uint64 {
	return (h ^ uint64(b)) * fnvPrime64
}

func hashMixUint64(h, v uint64) uint64 {
	for shift := 0; shift < 64; shift += 8 {
		h = (h ^ ((v >> shift) & 0xff)) * fnvPrime64
	}
	return h
}

func hashMixString(h uint64, str string) uint64 {
	h = hashMixUint64(h, uint64(len(str)))
	for i := 0; i < len(str); i++ {
		h = (h ^ uint64(str[i])) * fnvPrime64
	}
	return h
}

// extractInlineVisible walks inlines iteratively (bounded stack, no recursion)
// to collect the exact rendered visible text, spans, and style signature hash
// for find matching and highlight shaping, ignoring link URLs, raw Markdown
// markers, and HTML comments. If nesting exceeds the internal stack bound,
// leaf visible text inside the subtree is still collected linearly.
func extractInlineVisible(d *parser.Document, blockIdx int, th *nativemd.Theme, headingLevel int) (string, []ui.Span, uint64) {
	inlines := d.Inlines(blockIdx)
	if len(inlines) == 0 {
		return "", nil, fnvOffset64
	}
	var (
		plain strings.Builder
		spans []ui.Span
		sig   = fnvOffset64
	)
	baseSize := float32(14)
	if th != nil && th.FontSize > 0 {
		baseSize = th.FontSize
	}
	if headingLevel >= 1 && headingLevel <= 6 && th != nil && th.Headings[headingLevel-1].Size > 0 {
		baseSize *= th.Headings[headingLevel-1].Size
	}
	strongW := s.Semibold
	if th != nil && th.StrongWeight > 0 {
		strongW = th.StrongWeight
	}
	inlineCodeRatio := float32(0.875)
	if th != nil {
		if th.InlineCodeSize > 0 {
			inlineCodeRatio = th.InlineCodeSize
		} else if th.CodeSize > 0 {
			inlineCodeRatio = th.CodeSize
		}
	}
	codeFont := thCodeFont(th)

	addSpan := func(txt string, fr inlineFrame) {
		if txt == "" {
			return
		}
		plain.WriteString(txt)
		var flags byte
		if fr.italic {
			flags |= 1
		}
		if fr.code {
			flags |= 2
		}
		if fr.sub {
			flags |= 4
		}
		if fr.strike {
			flags |= 8
		}
		if fr.inLink {
			flags |= 16
		}
		sig = hashMixByte(sig, flags)
		sig = hashMixUint64(sig, uint64(fr.weight))
		sig = hashMixString(sig, txt)

		var attrs []s.Attr
		if fr.weight != 0 {
			attrs = append(attrs, s.FontWeight(fr.weight))
		}
		if fr.italic {
			attrs = append(attrs, s.Italic(true))
		}
		if fr.code {
			sig = hashMixString(sig, codeFont)
			attrs = append(attrs, s.Font(codeFont), s.FontSize(baseSize*inlineCodeRatio))
		} else if fr.sub {
			attrs = append(attrs, s.FontSize(baseSize*0.75))
		}
		var attr s.Attr
		if len(attrs) > 0 {
			attr = s.Of(attrs...)
		}
		spans = append(spans, ui.Span{Text: txt, Style: attr})
	}

	collectFlatLeaves := func(from, to int, fr inlineFrame) {
		for j := from; j < to && j < len(inlines); j++ {
			leaf := &inlines[j]
			switch leaf.Kind {
			case parser.Text, parser.Mention, parser.Reference:
				addSpan(leaf.Text, fr)
			case parser.SoftBreak:
				addSpan(" ", fr)
			case parser.LineBreak:
				addSpan("\n", fr)
			case parser.Code, parser.Math:
				cf := fr
				cf.code = true
				addSpan(leaf.Text, cf)
			case parser.FootnoteRef:
				cf := fr
				cf.sub = true
				addSpan("["+leaf.Text+"]", cf)
			case parser.HTML:
				tag := strings.TrimSpace(leaf.Text)
				if strings.HasPrefix(tag, "<!--") && strings.HasSuffix(tag, "-->") {
					continue
				}
				lower := strings.ToLower(tag)
				switch lower {
				case "<br>", "<br/>", "<br />":
					addSpan("\n", fr)
				case "<b>", "<strong>", "<i>", "<em>", "<code>", "<mark>", "<sub>", "<sup>", "<del>", "<s>", "<u>",
					"</b>", "</strong>", "</i>", "</em>", "</code>", "</mark>", "</sub>", "</sup>", "</del>", "</s>", "</u>":
				default:
					addSpan(leaf.Text, fr)
				}
			}
		}
	}

	// Explicit iterative stack handles arbitrary inline nesting without recursion.
	const maxStack = 256
	stack := make([]inlineFrame, 1, 16)
	stack[0] = inlineFrame{from: 0, to: len(inlines)}

	for len(stack) > 0 {
		top := &stack[len(stack)-1]
		if top.from >= top.to {
			stack = stack[:len(stack)-1]
			continue
		}
		k := top.from
		n := &inlines[k]
		next := n.Next
		if next <= k {
			next = k + 1
		}
		top.from = next
		fr := *top

		switch n.Kind {
		case parser.Text, parser.Mention, parser.Reference:
			addSpan(n.Text, fr)
		case parser.SoftBreak:
			addSpan(" ", fr)
		case parser.LineBreak:
			addSpan("\n", fr)
		case parser.Code:
			cf := fr
			cf.code = true
			addSpan(n.Text, cf)
		case parser.Emphasis:
			if k+1 < next {
				cf := fr
				cf.italic = true
				if len(stack) < maxStack {
					cf.from, cf.to = k+1, next
					stack = append(stack, cf)
				} else {
					collectFlatLeaves(k+1, next, cf)
				}
			}
		case parser.Strong:
			if k+1 < next {
				cf := fr
				cf.weight = strongW
				if len(stack) < maxStack {
					cf.from, cf.to = k+1, next
					stack = append(stack, cf)
				} else {
					collectFlatLeaves(k+1, next, cf)
				}
			}
		case parser.Strikethrough:
			if k+1 < next {
				cf := fr
				cf.strike = true
				if len(stack) < maxStack {
					cf.from, cf.to = k+1, next
					stack = append(stack, cf)
				} else {
					collectFlatLeaves(k+1, next, cf)
				}
			}
		case parser.Link:
			if k+1 < next {
				cf := fr
				cf.inLink = true
				if len(stack) < maxStack {
					cf.from, cf.to = k+1, next
					stack = append(stack, cf)
				} else {
					collectFlatLeaves(k+1, next, cf)
				}
			}
		case parser.Image:
			alt := ""
			if k+1 < next {
				alt = parser.PlainText(inlines[k+1 : next])
			}
			if alt == "" {
				alt = "image"
			}
			addSpan("["+alt+"]", fr)
		case parser.HTML:
			tag := strings.TrimSpace(n.Text)
			if strings.HasPrefix(tag, "<!--") && strings.HasSuffix(tag, "-->") {
				continue
			}
			lower := strings.ToLower(tag)
			switch lower {
			case "<br>", "<br/>", "<br />":
				addSpan("\n", fr)
			case "<b>", "<strong>", "<i>", "<em>", "<code>", "<mark>", "<sub>", "<sup>", "<del>", "<s>", "<u>",
				"</b>", "</strong>", "</i>", "</em>", "</code>", "</mark>", "</sub>", "</sup>", "</del>", "</s>", "</u>":
			default:
				addSpan(n.Text, fr)
			}
		case parser.Math:
			cf := fr
			cf.code = true
			addSpan(n.Text, cf)
		case parser.FootnoteRef:
			cf := fr
			cf.sub = true
			addSpan("["+n.Text+"]", cf)
		}
	}
	return plain.String(), spans, sig
}

func isHTMLCommentText(text string) bool {
	trimmed := strings.TrimSpace(text)
	return strings.HasPrefix(trimmed, "<!--") && strings.HasSuffix(trimmed, "-->")
}

func buildFindTableCells(d *parser.Document, tableIdx int, th *nativemd.Theme) ([]findTableCell, int, uint64) {
	tb := d.Block(tableIdx)
	cols := len(tb.Align)
	if cols == 0 {
		return nil, 0, fnvOffset64
	}
	var cells []findTableCell
	rowNum := 0
	sig := hashMixUint64(fnvOffset64, uint64(cols))
	for r := tableIdx + 1; r < tb.Next; r = d.Block(r).Next {
		rb := d.Block(r)
		colNum := 0
		for cell := r + 1; cell < rb.Next && colNum < cols; cell = d.Block(cell).Next {
			plain, spans, spHash := extractInlineVisible(d, cell, th, 0)
			align := tb.Align[colNum]
			sig = hashMixUint64(sig, uint64(rowNum))
			sig = hashMixUint64(sig, uint64(colNum))
			sig = hashMixUint64(sig, spHash)
			sig = hashMixByte(sig, byte(align))
			if rb.Header {
				sig = hashMixByte(sig, 1)
			}
			cells = append(cells, findTableCell{
				row:       rowNum,
				col:       colNum,
				plain:     plain,
				spans:     spans,
				spansHash: spHash,
				align:     align,
				hdr:       rb.Header,
			})
			colNum++
		}
		rowNum++
	}
	return cells, cols, sig
}

func computeLineStarts(text string) []int {
	starts := []int{0}
	for i := 0; i < len(text); i++ {
		if text[i] == '\n' {
			starts = append(starts, i+1)
		}
	}
	return starts
}

func lineIndexForByte(starts []int, byteOff int) int {
	if len(starts) <= 1 || byteOff <= 0 {
		return 0
	}
	idx := sort.Search(len(starts), func(i int) bool {
		return starts[i] > byteOff
	}) - 1
	if idx < 0 {
		return 0
	}
	return idx
}

func (f *readerFind) registerBlock(
	d *parser.Document,
	i int,
	th *nativemd.Theme,
	isFindActive func() bool,
	getCurrentOrdinal func() int,
	getTheme func() *nativemd.Theme,
	getRTL func() bool,
	getWrapCode func() bool,
	getWinActive func() bool,
	getTokens func() *theme.Tokens,
	onChange func(),
) {
	b := d.Block(i)
	var entry *findBlockEntry

	// Always register every searchable block kind even when initially empty or
	// an HTML comment so equal-length in-place edits become searchable on refresh.
	switch b.Kind {
	case parser.Paragraph:
		plain, spans, spHash := extractInlineVisible(d, i, th, 0)
		entry = &findBlockEntry{kind: findBlockProse, start: b.Start, plain: plain, spans: spans, spansHash: spHash}
	case parser.Heading:
		plain, spans, spHash := extractInlineVisible(d, i, th, b.Level)
		entry = &findBlockEntry{kind: findBlockHeading, start: b.Start, level: b.Level, plain: plain, spans: spans, spansHash: spHash}
	case parser.CodeBlock:
		codeText := strings.TrimRight(d.Lines(i), "\n")
		src := d.Source()
		srcLine := 1
		if b.Start > 0 && b.Start <= len(src) {
			srcLine += strings.Count(src[:b.Start], "\n")
		}
		f.lineScanCount++
		entry = &findBlockEntry{
			kind:       findBlockCode,
			start:      b.Start,
			sourceLine: srcLine,
			plain:      codeText,
			lineStarts: computeLineStarts(codeText),
		}
	case parser.Table:
		cells, cols, tblRev := buildFindTableCells(d, i, th)
		entry = &findBlockEntry{
			kind:            findBlockTable,
			start:           b.Start,
			tableCells:      cells,
			tableCols:       cols,
			tableContentRev: tblRev,
		}
	case parser.MathBlock:
		txt := strings.TrimRight(d.Lines(i), "\n")
		entry = &findBlockEntry{kind: findBlockMath, start: b.Start, plain: txt}
	case parser.HTMLBlock:
		txt := strings.TrimRight(d.Lines(i), "\n")
		if isHTMLCommentText(txt) {
			txt = ""
		}
		entry = &findBlockEntry{kind: findBlockMath, start: b.Start, plain: txt}
	default:
		return
	}

	f.nextEntryID++
	id := f.nextEntryID
	entry.id = id
	entry.doc = d
	entry.blockIdx = i
	entry.parserKind = b.Kind

	overlayEl := ui.Box().
		Style(paintutil.CanvasStyle).
		PassThrough(true).
		IgnoreInput(true).
		AccessHidden(true)
	entry.el = overlayEl
	entry.overlayEl = overlayEl

	// Prose, headings, and HTML/math blocks paint highlight fills behind their
	// sibling text in O(matches in this block) via pre-grouped matchesByEntry.
	if entry.kind == findBlockProse || entry.kind == findBlockHeading || entry.kind == findBlockMath {
		overlayEl.Draw(func(p *ui.Painter, rect ui.Rect) {
			if !isFindActive() || !isFiniteRect(rect) || rect.W <= 0 || rect.H <= 0 {
				return
			}
			blockMatches := f.matchesByEntry[id]
			if len(blockMatches) == 0 {
				return
			}
			tok := paintutil.WindowTokens(p, getTokens(), getWinActive())
			colors := findColorsFor(tok)
			curTh := getTheme()
			rtl := getRTL()
			entry.paintBlockMatches(p, rect, blockMatches, getCurrentOrdinal(), colors, curTh, rtl, getWrapCode())
		})
	}

	if f.entries == nil {
		f.entries = make(map[uint64]*findBlockEntry)
	}
	f.entries[id] = entry
	f.entriesDirty = true
	if onChange != nil {
		onChange()
	}
	ui.OnCleanup(func() {
		if _, ok := f.entries[id]; ok {
			delete(f.entries, id)
			delete(f.matchesByEntry, id)
			f.entriesDirty = true
			if onChange != nil {
				onChange()
			}
		}
	})
}

func (f *readerFind) refreshEntries(th *nativemd.Theme) {
	for _, e := range f.entries {
		if e == nil || e.doc == nil || e.blockIdx <= 0 || e.blockIdx >= e.doc.Len() {
			continue
		}
		b := e.doc.Block(e.blockIdx)
		if b.Kind != e.parserKind {
			continue
		}
		if e.start != b.Start {
			e.start = b.Start
			f.entriesDirty = true
		}
		switch b.Kind {
		case parser.Paragraph:
			e.plain, e.spans, e.spansHash = extractInlineVisible(e.doc, e.blockIdx, th, 0)
		case parser.Heading:
			e.level = b.Level
			e.plain, e.spans, e.spansHash = extractInlineVisible(e.doc, e.blockIdx, th, b.Level)
		case parser.CodeBlock:
			nextCode := strings.TrimRight(e.doc.Lines(e.blockIdx), "\n")
			if nextCode != e.plain {
				e.plain = nextCode
				f.lineScanCount++
				e.lineStarts = computeLineStarts(nextCode)
			}
			src := e.doc.Source()
			srcLine := 1
			if b.Start > 0 && b.Start <= len(src) {
				srcLine += strings.Count(src[:b.Start], "\n")
			}
			e.sourceLine = srcLine
		case parser.Table:
			cells, cols, tblRev := buildFindTableCells(e.doc, e.blockIdx, th)
			if tblRev != e.tableContentRev || cols != e.tableCols {
				e.tableCells = cells
				e.tableCols = cols
				e.tableContentRev = tblRev
				e.tableGeo.valid = false
			}
		case parser.MathBlock:
			e.plain = strings.TrimRight(e.doc.Lines(e.blockIdx), "\n")
		case parser.HTMLBlock:
			txt := strings.TrimRight(e.doc.Lines(e.blockIdx), "\n")
			if isHTMLCommentText(txt) {
				e.plain = ""
			} else {
				e.plain = txt
			}
		}
	}
}

func (f *readerFind) ensureSortedEntries() []*findBlockEntry {
	if !f.entriesDirty {
		return f.sorted
	}
	f.sortCount++
	if cap(f.sorted) < len(f.entries) {
		f.sorted = make([]*findBlockEntry, 0, len(f.entries))
	} else {
		f.sorted = f.sorted[:0]
	}
	for _, e := range f.entries {
		if e != nil && e.el.Valid() {
			f.sorted = append(f.sorted, e)
		}
	}
	slices.SortFunc(f.sorted, func(a, b *findBlockEntry) int {
		if c := cmp.Compare(a.start, b.start); c != 0 {
			return c
		}
		return cmp.Compare(a.id, b.id)
	})
	f.entriesDirty = false
	return f.sorted
}

func (f *readerFind) commitMatches(query string) ([]*findBlockEntry, []findMatch) {
	entries := f.ensureSortedEntries()
	matches := computeFindMatches(entries, query)
	f.matches = matches
	if f.matchesByEntry == nil {
		f.matchesByEntry = make(map[uint64][]findEntryMatch)
	} else {
		clear(f.matchesByEntry)
	}
	f.overlayEntries = f.overlayEntries[:0]
	if len(matches) == 0 {
		return entries, nil
	}
	var seenOverlay map[uint64]struct{}
	for i, m := range matches {
		if m.entryIdx < 0 || m.entryIdx >= len(entries) {
			continue
		}
		e := entries[m.entryIdx]
		if e == nil {
			continue
		}
		f.matchesByEntry[e.id] = append(f.matchesByEntry[e.id], findEntryMatch{
			match:   m,
			ordinal: i + 1,
		})
		if e.kind == findBlockCode || e.kind == findBlockTable {
			if seenOverlay == nil {
				seenOverlay = make(map[uint64]struct{})
			}
			if _, ok := seenOverlay[e.id]; !ok {
				seenOverlay[e.id] = struct{}{}
				f.overlayEntries = append(f.overlayEntries, e)
			}
		}
	}
	return entries, matches
}

func thCodeFont(th *nativemd.Theme) string {
	if th != nil && th.CodeFont != "" {
		return th.CodeFont
	}
	return theme.DefaultMonoFont
}

func thFontSize(th *nativemd.Theme) float32 {
	if th != nil && th.FontSize > 0 {
		return th.FontSize
	}
	return 14
}

func thLineHeight(th *nativemd.Theme) float32 {
	if th != nil && th.LineHeight > 0 {
		return th.LineHeight
	}
	return 1.5
}

func thCodeBlockPad(th *nativemd.Theme) float32 {
	base := thFontSize(th)
	if th != nil && th.CodeBlockPadding > 0 {
		return base * th.CodeBlockPadding
	}
	return base * 0.85
}

func (e *findBlockEntry) ensureLayout(width float32, th *nativemd.Theme, rtl, wrapCode bool) findShapedLayout {
	font := ""
	size := thFontSize(th)
	lineH := thLineHeight(th)
	if th != nil && th.Font != "" {
		font = th.Font
	}
	var baseStyle s.Attr
	switch e.kind {
	case findBlockHeading:
		hSize := size
		var hWeight s.Weight = 600
		if th != nil && e.level >= 1 && e.level <= 6 {
			hs := th.Headings[e.level-1]
			if hs.Size > 0 {
				hSize = size * hs.Size
			}
			if hs.Weight > 0 {
				hWeight = hs.Weight
			}
		}
		size = hSize
		baseStyle = s.Of(s.Font(font), s.FontSize(size), s.LineHeight(lineH), s.FontWeight(hWeight))
	case findBlockCode, findBlockMath:
		font = thCodeFont(th)
		if th != nil && th.CodeSize > 0 {
			size = size * th.CodeSize
		} else {
			size = size * 0.875
		}
		if th != nil && th.CodeLineHeight > 0 {
			lineH = th.CodeLineHeight
		} else {
			lineH = 1.4
		}
		if e.kind == findBlockCode {
			baseStyle = s.Of(s.Font(font), s.FontSize(size), s.LineHeight(lineH), s.TabSize(4))
		} else {
			baseStyle = s.Of(s.Font(font), s.FontSize(size), s.LineHeight(lineH))
		}
	default:
		baseStyle = s.Of(s.Font(font), s.FontSize(size), s.LineHeight(lineH))
	}

	shapeW := width
	if e.kind == findBlockCode && !wrapCode {
		shapeW = 0
	}
	if e.cachedLayout.valid &&
		e.cachedWidth == shapeW &&
		e.cachedFont == font &&
		e.cachedSize == size &&
		e.cachedLineH == lineH &&
		e.cachedRTL == rtl &&
		e.cachedPlain == e.plain &&
		e.cachedSpansHash == e.spansHash &&
		e.cachedWrapCode == wrapCode {
		return e.cachedLayout
	}
	spans := e.spans
	if len(spans) == 0 {
		spans = []ui.Span{{Text: e.plain}}
	}
	layout := ui.ShapeRichTextWith(spans, baseStyle, ui.TextShape{Width: shapeW, RTL: rtl})
	res := findShapedLayout{
		valid: layout != nil,
	}
	if layout != nil {
		res.width = layout.Width
		res.height = layout.Height
		res.rects = func(rs, re int) []ui.Rect {
			raw := layout.Selection(rs, re)
			if len(raw) == 0 {
				return nil
			}
			out := make([]ui.Rect, len(raw))
			for idx, rr := range raw {
				out[idx] = ui.Rect{X: rr.X, Y: rr.Y, W: rr.W, H: rr.H}
			}
			return out
		}
	}
	e.cachedWidth = shapeW
	e.cachedFont = font
	e.cachedSize = size
	e.cachedLineH = lineH
	e.cachedRTL = rtl
	e.cachedPlain = e.plain
	e.cachedSpansHash = e.spansHash
	e.cachedWrapCode = wrapCode
	e.cachedLayout = res
	return res
}

func (e *findBlockEntry) ensureTableGeo(th *nativemd.Theme, rtl bool) *findTableGeo {
	if e.tableCols <= 0 || len(e.tableCells) == 0 {
		return nil
	}
	font := ""
	if th != nil && th.Font != "" {
		font = th.Font
	}
	size := thFontSize(th)
	lineH := thLineHeight(th)
	padXEm := float32(0.6)
	padYEm := float32(0.35)
	maxColEm := float32(24)
	strongW := s.Semibold
	if th != nil {
		if th.TableCellPadding[0] > 0 {
			padXEm = th.TableCellPadding[0]
		}
		if th.TableCellPadding[1] > 0 {
			padYEm = th.TableCellPadding[1]
		}
		if th.TableMaxColumn > 0 {
			maxColEm = th.TableMaxColumn
		}
		if th.StrongWeight > 0 {
			strongW = th.StrongWeight
		}
	}
	padX := size * padXEm
	padY := size * padYEm
	maxW := size * maxColEm

	key := findTableGeoKey{
		rev:   e.tableContentRev,
		font:  font,
		size:  size,
		lineH: lineH,
		padX:  padX,
		padY:  padY,
		maxW:  maxW,
		rtl:   rtl,
	}
	if e.tableGeo.valid && e.tableGeo.key == key {
		return &e.tableGeo
	}

	cols := e.tableCols
	colW := make([]float32, cols)
	numRows := 0
	for i := range e.tableCells {
		cell := &e.tableCells[i]
		if cell.row+1 > numRows {
			numRows = cell.row + 1
		}
		if cell.col < 0 || cell.col >= cols {
			continue
		}
		spans := cell.spans
		if len(spans) == 0 {
			spans = []ui.Span{{Text: cell.plain}}
		}
		base := s.Of(s.Font(font), s.FontSize(size), s.LineHeight(lineH))
		if cell.hdr {
			base = s.Of(base, s.FontWeight(strongW))
		}
		lay := ui.ShapeRichTextWith(spans, base, ui.TextShape{Width: 0, RTL: rtl})
		cw := float32(0)
		if lay != nil {
			cw = lay.Width
		}
		colW[cell.col] = max(colW[cell.col], min(cw, maxW)+2*padX+1)
	}
	colX := make([]float32, cols)
	totalW := float32(2) // 1px left + 1px right border
	if !rtl {
		var x float32
		for c := 0; c < cols; c++ {
			colX[c] = x
			x += colW[c]
		}
		totalW += x
	} else {
		var x float32
		for c := cols - 1; c >= 0; c-- {
			colX[c] = x
			x += colW[c]
		}
		totalW += x
	}

	rowH := make([]float32, max(1, numRows))
	cellLayouts := make([]findShapedLayout, len(e.tableCells))
	for i := range e.tableCells {
		cell := &e.tableCells[i]
		if cell.col < 0 || cell.col >= cols || cell.row < 0 || cell.row >= len(rowH) {
			continue
		}
		textW := max(float32(1), colW[cell.col]-2*padX)
		spans := cell.spans
		if len(spans) == 0 {
			spans = []ui.Span{{Text: cell.plain}}
		}
		align := s.Start
		switch cell.align {
		case parser.AlignCenter:
			align = s.Center
		case parser.AlignRight:
			align = s.End
		}
		base := s.Of(s.Font(font), s.FontSize(size), s.LineHeight(lineH), s.TextAlign(align))
		if cell.hdr {
			base = s.Of(base, s.FontWeight(strongW))
		}
		lay := ui.ShapeRichTextWith(spans, base, ui.TextShape{Width: textW, RTL: rtl})
		var sh findShapedLayout
		if lay != nil {
			sh.valid = true
			sh.width = lay.Width
			sh.height = lay.Height
			sh.rects = func(rs, re int) []ui.Rect {
				raw := lay.Selection(rs, re)
				if len(raw) == 0 {
					return nil
				}
				out := make([]ui.Rect, len(raw))
				for idx, rr := range raw {
					out[idx] = ui.Rect{X: rr.X, Y: rr.Y, W: rr.W, H: rr.H}
				}
				return out
			}
			rowH[cell.row] = max(rowH[cell.row], lay.Height+2*padY)
		} else {
			rowH[cell.row] = max(rowH[cell.row], size*lineH+2*padY)
		}
		cellLayouts[i] = sh
	}

	rowY := make([]float32, len(rowH))
	var y float32
	for r := range rowH {
		rowY[r] = y
		y += rowH[r]
	}

	e.tableGeo = findTableGeo{
		valid:  true,
		key:    key,
		colW:   colW,
		colX:   colX,
		rowH:   rowH,
		rowY:   rowY,
		totalW: totalW,
		totalH: y + 2,
		padX:   padX,
		padY:   padY,
		cells:  cellLayouts,
	}
	return &e.tableGeo
}

func (e *findBlockEntry) contentOriginY(rect ui.Rect, layoutH float32, th *nativemd.Theme) float32 {
	extra := float32(0)
	if e.kind == findBlockHeading && th != nil && e.level >= 1 && e.level <= 6 && th.Headings[e.level-1].Rule {
		extra = thFontSize(th)*0.3 + 1
	}
	topPad := max(float32(0), rect.H-layoutH-extra)
	return rect.Y + topPad
}

func (e *findBlockEntry) paintBlockMatches(
	p *ui.Painter,
	rect ui.Rect,
	matches []findEntryMatch,
	currentOrdinal int,
	colors findColorPair,
	th *nativemd.Theme,
	rtl, wrapCode bool,
) {
	sh := e.ensureLayout(rect.W, th, rtl, wrapCode)
	if !sh.valid || sh.rects == nil {
		return
	}
	originY := e.contentOriginY(rect, sh.height, th)
	otherCol := resolvePaintColor(p, colors.match)
	curCol := resolvePaintColor(p, colors.current)
	for _, em := range matches {
		col := otherCol
		if em.ordinal == currentOrdinal {
			col = curCol
		}
		for _, rr := range sh.rects(em.match.runeStart, em.match.runeEnd) {
			if rr.W <= 0 || rr.H <= 0 {
				continue
			}
			p.Fill(ui.Rect{X: rect.X + rr.X, Y: originY + rr.Y, W: rr.W, H: rr.H}, col, 2)
		}
	}
}

func clipRect(r, bounds ui.Rect) ui.Rect {
	x0 := max(r.X, bounds.X)
	y0 := max(r.Y, bounds.Y)
	x1 := min(r.X+r.W, bounds.X+bounds.W)
	y1 := min(r.Y+r.H, bounds.Y+bounds.H)
	if x1 <= x0 || y1 <= y0 {
		return ui.Rect{}
	}
	return ui.Rect{X: x0, Y: y0, W: x1 - x0, H: y1 - y0}
}

func (f *readerFind) codeMatchRects(e *findBlockEntry, m findMatch, th *nativemd.Theme, wrapCode bool) ([]ui.Rect, ui.Rect, bool) {
	baseFS := thFontSize(th)
	if bodyEl, ok := f.codeBodies[e.sourceLine]; ok && bodyEl.Valid() {
		br := bodyEl.Bounds()
		if isFiniteRect(br) && br.W > 0 && br.H > 0 {
			pad := thCodeBlockPad(th)
			padTop := baseFS * 0.25
			contentW := max(float32(1), br.W-2*pad)
			sh := e.ensureLayout(contentW, th, false, wrapCode)
			if sh.valid && sh.rects != nil {
				raw := sh.rects(m.runeStart, m.runeEnd)
				if len(raw) > 0 {
					out := make([]ui.Rect, 0, len(raw))
					for _, rr := range raw {
						if rr.W <= 0 || rr.H <= 0 {
							continue
						}
						cr := clipRect(ui.Rect{
							X: br.X + pad + rr.X,
							Y: br.Y + padTop + rr.Y,
							W: rr.W,
							H: rr.H,
						}, br)
						if cr.W > 0 && cr.H > 0 {
							out = append(out, cr)
						}
					}
					if len(out) > 0 {
						return out, br, true
					}
				}
			}
			// Fallback to O(log L) line offset inside the code body.
			totalLines := max(1, len(e.lineStarts))
			lineIdx := lineIndexForByte(e.lineStarts, min(m.byteStart, len(e.plain)))
			lineH := br.H / float32(totalLines)
			band := ui.Rect{X: br.X + 4, Y: br.Y + float32(lineIdx)*lineH + 1, W: max(0, br.W-8), H: max(2, lineH-2)}
			return []ui.Rect{band}, br, band.W > 0 && band.H > 0
		}
	}
	if !e.el.Valid() {
		return nil, ui.Rect{}, false
	}
	r := e.el.Bounds()
	if !isFiniteRect(r) || r.W <= 0 || r.H <= 0 {
		return nil, ui.Rect{}, false
	}
	sh := e.ensureLayout(r.W, th, false, wrapCode)
	if sh.valid && sh.rects != nil {
		raw := sh.rects(m.runeStart, m.runeEnd)
		if len(raw) > 0 {
			originY := e.contentOriginY(r, sh.height, th)
			out := make([]ui.Rect, 0, len(raw))
			for _, rr := range raw {
				cr := clipRect(ui.Rect{X: r.X + rr.X, Y: originY + rr.Y, W: rr.W, H: rr.H}, r)
				if cr.W > 0 && cr.H > 0 {
					out = append(out, cr)
				}
			}
			if len(out) > 0 {
				return out, r, true
			}
		}
	}
	totalLines := max(1, len(e.lineStarts))
	lineIdx := lineIndexForByte(e.lineStarts, min(m.byteStart, len(e.plain)))
	lineH := r.H / float32(totalLines)
	band := ui.Rect{X: r.X + 4, Y: r.Y + float32(lineIdx)*lineH + 1, W: max(0, r.W-8), H: max(2, lineH-2)}
	return []ui.Rect{band}, r, band.W > 0 && band.H > 0
}

func (e *findBlockEntry) tableMatchRects(m findMatch, th *nativemd.Theme, rtl bool) ([]ui.Rect, bool) {
	if !e.el.Valid() {
		return nil, false
	}
	r := e.el.Bounds()
	if !isFiniteRect(r) || r.W <= 0 || r.H <= 0 {
		return nil, false
	}
	geo := e.ensureTableGeo(th, rtl)
	if geo != nil && m.cellIdx >= 0 && m.cellIdx < len(e.tableCells) && m.cellIdx < len(geo.cells) {
		cell := &e.tableCells[m.cellIdx]
		if cell.row >= 0 && cell.row < len(geo.rowY) && cell.col >= 0 && cell.col < len(geo.colX) {
			gridX := r.X + 1
			if rtl && r.W > geo.totalW {
				gridX = r.X + (r.W - geo.totalW) + 1
			}
			gridY := r.Y + max(float32(0), r.H-geo.totalH) + 1
			cellX := gridX + geo.colX[cell.col]
			cellY := gridY + geo.rowY[cell.row]
			cg := geo.cells[m.cellIdx]
			if cg.valid && cg.rects != nil {
				raw := cg.rects(m.runeStart, m.runeEnd)
				if len(raw) > 0 {
					out := make([]ui.Rect, 0, len(raw))
					for _, rr := range raw {
						cr := clipRect(ui.Rect{
							X: cellX + geo.padX + rr.X,
							Y: cellY + geo.padY + rr.Y,
							W: rr.W,
							H: rr.H,
						}, r)
						if cr.W > 0 && cr.H > 0 {
							out = append(out, cr)
						}
					}
					if len(out) > 0 {
						return out, true
					}
				}
			}
			band := clipRect(ui.Rect{
				X: cellX + 2,
				Y: cellY + 1,
				W: max(0, geo.colW[cell.col]-4),
				H: max(2, geo.rowH[cell.row]-2),
			}, r)
			if band.W > 0 && band.H > 0 {
				return []ui.Rect{band}, true
			}
		}
	}
	return nil, false
}

func (f *readerFind) matchTopY(e *findBlockEntry, m findMatch, viewTopY float32, th *nativemd.Theme, rtl, wrapCode bool) (topY, height float32, ok bool) {
	if e == nil || !e.el.Valid() {
		return 0, 0, false
	}
	if e.kind == findBlockTable {
		if rects, rok := e.tableMatchRects(m, th, rtl); rok && len(rects) > 0 {
			return rects[0].Y - viewTopY, rects[0].H, true
		}
		rect := e.el.Bounds()
		if !isFiniteRect(rect) || rect.H <= 0 {
			return 0, 0, false
		}
		return rect.Y - viewTopY, rect.H, true
	}
	if e.kind == findBlockCode {
		if rects, _, rok := f.codeMatchRects(e, m, th, wrapCode); rok && len(rects) > 0 {
			return rects[0].Y - viewTopY, rects[0].H, true
		}
		rect := e.el.Bounds()
		if !isFiniteRect(rect) || rect.H <= 0 {
			return 0, 0, false
		}
		return rect.Y - viewTopY, rect.H, true
	}
	rect := e.el.Bounds()
	if !isFiniteRect(rect) || rect.H <= 0 {
		return 0, 0, false
	}
	sh := e.ensureLayout(rect.W, th, rtl, wrapCode)
	if sh.valid && sh.rects != nil {
		if rects := sh.rects(m.runeStart, m.runeEnd); len(rects) > 0 {
			originY := e.contentOriginY(rect, sh.height, th)
			return (originY - viewTopY) + rects[0].Y, rects[0].H, true
		}
	}
	return rect.Y - viewTopY, rect.H, true
}

func appendLiteralMatches(dst []findMatch, text, query string, entryIdx, cellIdx int) []findMatch {
	if text == "" || query == "" {
		return dst
	}
	qRunes := utf8.RuneCountInString(query)
	off := 0
	runeOff := 0
	for off < len(text) {
		rel := strings.Index(text[off:], query)
		if rel < 0 {
			break
		}
		matchStart := off + rel
		runeOff += utf8.RuneCountInString(text[off:matchStart])
		matchEnd := matchStart + len(query)
		dst = append(dst, findMatch{
			entryIdx:  entryIdx,
			cellIdx:   cellIdx,
			byteStart: matchStart,
			byteEnd:   matchEnd,
			runeStart: runeOff,
			runeEnd:   runeOff + qRunes,
		})
		off = matchEnd
		runeOff += qRunes
	}
	return dst
}

func computeFindMatches(entries []*findBlockEntry, query string) []findMatch {
	if query == "" || len(entries) == 0 {
		return nil
	}
	var matches []findMatch
	for idx, e := range entries {
		if e.kind == findBlockTable {
			for ci := range e.tableCells {
				matches = appendLiteralMatches(matches, e.tableCells[ci].plain, query, idx, ci)
			}
			continue
		}
		matches = appendLiteralMatches(matches, e.plain, query, idx, -1)
	}
	return matches
}

func (f *readerFind) paintOverlayBlocks(
	p *ui.Painter,
	viewRect ui.Rect,
	currentOrdinal int,
	colors findColorPair,
	th *nativemd.Theme,
	rtl, wrapCode bool,
) {
	if len(f.overlayEntries) == 0 || !isFiniteRect(viewRect) {
		return
	}
	otherCol := resolvePaintColor(p, colors.match)
	curCol := resolvePaintColor(p, colors.current)
	for _, e := range f.overlayEntries {
		if e == nil || !e.el.Valid() {
			continue
		}
		blockMatches := f.matchesByEntry[e.id]
		if len(blockMatches) == 0 {
			continue
		}
		if e.kind == findBlockTable {
			for _, em := range blockMatches {
				col := otherCol
				if em.ordinal == currentOrdinal {
					col = curCol
				}
				rects, ok := e.tableMatchRects(em.match, th, rtl)
				if !ok {
					continue
				}
				for _, rr := range rects {
					p.Fill(rr, col, 2)
				}
			}
		} else if e.kind == findBlockCode {
			for _, em := range blockMatches {
				col := otherCol
				if em.ordinal == currentOrdinal {
					col = curCol
				}
				rects, _, ok := f.codeMatchRects(e, em.match, th, wrapCode)
				if !ok {
					continue
				}
				for _, rr := range rects {
					p.Fill(rr, col, 2)
				}
			}
		}
	}
}

func (f *readerFind) repaintEntries(viewEl ui.Element) {
	for _, e := range f.entries {
		if e != nil && e.overlayEl.Valid() {
			e.overlayEl.Repaint()
		}
	}
	if viewEl.Valid() {
		viewEl.Repaint()
	}
}

type findBarDeps struct {
	c              *ui.Context
	st             *State
	ownerGen       uint64
	sessionGen     uint64
	querySig       *ui.Signal[string]
	countSig       *ui.Signal[int]
	currentSig     *ui.Signal[int]
	tokens         ui.Reader[*theme.Tokens]
	reduced        ui.Reader[bool]
	isDisabledNow  func() bool
	isCurrentOwner func() bool
	navToken       func() any
	closeToken     func() any
	onMove         func(delta int)
	onClose        func(restoreFocus bool)
	onFieldMount   func(field *ui.TextInputElement)
}

func buildReaderFindBar(d findBarDeps) {
	c := d.c
	inputHub := overlay.NewInputHub()
	barAlive := true
	var field *ui.TextInputElement

	ui.OnCleanup(func() {
		barAlive = false
		if field != nil && field.Valid() {
			field.SetTextSelection(0, 0)
		}
	})

	localQuery := ui.NewSignal(d.querySig.Peek())
	ui.Watch(localQuery.Get, func(next, _ string) {
		if !barAlive {
			return
		}
		if d.isCurrentOwner != nil && !d.isCurrentOwner() {
			if field != nil && field.Valid() {
				field.SetTextSelection(0, 0)
			}
			return
		}
		if d.querySig.Peek() != next {
			d.querySig.Set(next)
		}
	})
	ui.Watch(d.querySig.Get, func(next, _ string) {
		if !barAlive {
			return
		}
		if d.isCurrentOwner != nil && !d.isCurrentOwner() {
			return
		}
		if localQuery.Peek() != next {
			localQuery.Set(next)
		}
	})

	slot := ui.Column().
		Key("md-find-bar-"+strconv.FormatUint(d.ownerGen, 16)+"-"+strconv.FormatUint(d.sessionGen, 16)).
		Style(s.Width(s.Fill), s.MinWidth(0), s.Padding(0, 0, 8, 0))
	slot.Children(func() {
		codechrome.FindSurface(ui.Column()).Style(s.Width(s.Fill)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(4), s.Align(s.Center)).Children(func() {
				querySlot := ui.Column().Style(s.Grow(1), s.MinWidth(0))
				querySlot.ObserveInput(inputHub.Dispatch)
				querySlot.Children(func() {
					field = input.Input(localQuery, input.Options{
						Size: theme.ControlSmall,
						LabelFunc: func() string {
							return i18n.TextFor(i18n.ResolveLocaleIn(c), "codeBlockQuery", nil)
						},
					})
					field.Style(
						s.Grow(1),
						s.Padding(0, 6),
						s.Dynamic(func() s.Attr {
							return s.FontSize(d.tokens.Get().Typography.Label)
						}),
					)
				})
				preedit := overlay.TrackPreedit(field, inputHub)
				if d.onFieldMount != nil {
					d.onFieldMount(field)
				}
				field.Focus()

				field.OnKey(func(k ui.KeyEvent) bool {
					if !barAlive || (d.isCurrentOwner != nil && !d.isCurrentOwner()) {
						return false
					}
					composing := preedit.Marked() || ui.Untrack(field.Composing)
					if k.Key == ui.KeyEscape && k.Mods == 0 {
						if composing {
							return true
						}
						d.onClose(true)
						return true
					}
					if k.Key == ui.KeyEnter && (k.Mods == 0 || k.Mods == ui.Shift) {
						if composing {
							return true
						}
						delta := 1
						if k.Mods == ui.Shift {
							delta = -1
						}
						d.onMove(delta)
						return true
					}
					return false
				})

				closeBtn := button.IconButton(
					func() string { return i18n.TextFor(i18n.ResolveLocaleIn(c), "codeBlockCloseFind", nil) },
					icons.X(),
					button.Style{Variant: button.Quiet, Size: button.Small, ReduceMotionFunc: d.reduced.Get},
				).Style(s.Width(24), s.Height(24)).KeepFocus()
				attachClickGuard(closeBtn, d.isDisabledNow, d.closeToken, func() {
					d.onClose(true)
				})
			})

			ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(2), s.Align(s.Center)).Children(func() {
				statusText := ui.NewMemo(func() string {
					return fmt.Sprintf("%d/%d", d.currentSig.Get(), d.countSig.Get())
				})
				ui.Text(statusText).
					Role(ui.RoleStatus).
					Label(statusText).
					Style(
						s.Grow(1),
						s.Dynamic(func() s.Attr {
							tok := d.tokens.Get()
							return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Muted))
						}),
					)

				noHits := func() bool { return d.countSig.Get() == 0 }
				prevHost := ui.Box().Style(s.Shrink(0)).DimDisabled(false).Disabled(noHits)
				prevHost.Children(func() {
					prevBtn := button.IconButton(
						func() string { return i18n.TextFor(i18n.ResolveLocaleIn(c), "codeBlockPrevious", nil) },
						icons.ArrowUp(),
						button.Style{Variant: button.Quiet, Size: button.Small, ReduceMotionFunc: d.reduced.Get},
					).Style(s.Width(24), s.Height(24)).KeepFocus()
					attachClickGuard(prevBtn, func() bool {
						return d.countSig.Peek() == 0 || (d.isDisabledNow != nil && d.isDisabledNow())
					}, d.navToken, func() {
						d.onMove(-1)
					})
				})

				nextHost := ui.Box().Style(s.Shrink(0)).DimDisabled(false).Disabled(noHits)
				nextHost.Children(func() {
					nextBtn := button.IconButton(
						func() string { return i18n.TextFor(i18n.ResolveLocaleIn(c), "codeBlockNext", nil) },
						icons.ArrowDown(),
						button.Style{Variant: button.Quiet, Size: button.Small, ReduceMotionFunc: d.reduced.Get},
					).Style(s.Width(24), s.Height(24)).KeepFocus()
					attachClickGuard(nextBtn, func() bool {
						return d.countSig.Peek() == 0 || (d.isDisabledNow != nil && d.isDisabledNow())
					}, d.navToken, func() {
						d.onMove(1)
					})
				})
			})
		})
	})
}
