package markdown

import (
	"math"
	"sort"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	nativemd "github.com/egoist/mygo/ui/markdown"
	"github.com/egoist/mygo/ui/markdown/parser"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/textmeasure"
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
	cells  []textmeasure.RichSelection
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
	cachedLayout    textmeasure.RichSelection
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

	notesDoc    *parser.Document
	notesSource string
	notesLen    int
	notesMap    map[string]int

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
	f.notesDoc = nil
	f.notesSource = ""
	f.notesLen = 0
	f.notesMap = nil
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
	math     bool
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

var defaultHeadingStyles = nativemd.DefaultTheme(&ui.Theme{}).Headings

func resolveHeadingStyle(th *nativemd.Theme, level int) (float32, s.Weight) {
	if level < 1 || level > len(defaultHeadingStyles) {
		return 1, s.Semibold
	}
	def := defaultHeadingStyles[level-1]
	size, weight := def.Size, def.Weight
	if th != nil {
		if h := th.Headings[level-1]; h.Size > 0 {
			size = h.Size
		}
		if h := th.Headings[level-1]; h.Weight != 0 {
			weight = h.Weight
		}
	}
	return size, weight
}

func computeFootnoteNumbers(d *parser.Document) map[string]int {
	if d == nil {
		return nil
	}
	var notes map[string]int
	n := 0
	for i := 1; i < d.Len(); i++ {
		if b := d.Block(i); b.Kind == parser.FootnoteDefinition {
			if notes == nil {
				notes = make(map[string]int)
			}
			key := parser.NormalizeLabel(b.Label())
			if _, ok := notes[key]; !ok {
				n++
				notes[key] = n
			}
		}
	}
	return notes
}

func (f *readerFind) footnoteNumbers(d *parser.Document) map[string]int {
	if d == nil {
		return nil
	}
	src := d.Source()
	n := d.Len()
	if f.notesDoc == d && f.notesLen == n && f.notesSource == src {
		return f.notesMap
	}
	f.notesDoc = d
	f.notesSource = src
	f.notesLen = n
	f.notesMap = computeFootnoteNumbers(d)
	return f.notesMap
}

func formatFootnoteRef(label string, notes map[string]int) string {
	if len(notes) > 0 {
		if num := notes[parser.NormalizeLabel(label)]; num > 0 {
			return "[" + strconv.Itoa(num) + "]"
		}
	}
	return "[" + label + "]"
}

type inlineHTMLState struct {
	open []string
}

func (h *inlineHTMLState) apply(raw string) (handled, newline bool) {
	trimmed := strings.TrimSpace(raw)
	if strings.HasPrefix(trimmed, "<!--") && strings.HasSuffix(trimmed, "-->") {
		return true, false
	}
	t := strings.ToLower(strings.Trim(raw, "<>/ \t\n"))
	if i := strings.IndexAny(t, " \t\n"); i >= 0 {
		t = t[:i]
	}
	closing := strings.HasPrefix(raw, "</")
	switch t {
	case "br":
		return true, true
	case "b", "strong", "i", "em", "u", "ins", "s", "del", "strike", "code", "kbd", "samp", "mark", "sub", "sup", "small":
	default:
		return false, false
	}
	if closing {
		for i := len(h.open) - 1; i >= 0; i-- {
			if h.open[i] == t {
				h.open = append(h.open[:i], h.open[i+1:]...)
				break
			}
		}
	} else if !strings.HasSuffix(raw, "/>") {
		h.open = append(h.open, t)
	}
	return true, false
}

func (h *inlineHTMLState) applyStyle(fr inlineFrame, strongW s.Weight) inlineFrame {
	for _, t := range h.open {
		switch t {
		case "b", "strong":
			fr.weight = strongW
		case "i", "em":
			fr.italic = true
		case "s", "del", "strike":
			fr.strike = true
		case "code", "kbd", "samp":
			fr.code = true
		case "sub", "sup", "small":
			fr.sub = true
		}
	}
	return fr
}

// extractInlineVisible walks inlines iteratively (bounded stack, no recursion)
// to collect the exact rendered visible text, spans, and style signature hash
// for find matching and highlight shaping, ignoring link URLs, raw Markdown
// markers, and HTML comments. If nesting exceeds the internal stack bound,
// leaf visible text inside the subtree is still collected linearly.
func extractInlineVisible(d *parser.Document, blockIdx int, th *nativemd.Theme, headingLevel int) (string, []ui.Span, uint64) {
	return extractInlineVisibleWithNotes(d, blockIdx, th, headingLevel, computeFootnoteNumbers(d))
}

func extractInlineVisibleWithNotes(d *parser.Document, blockIdx int, th *nativemd.Theme, headingLevel int, notes map[string]int) (string, []ui.Span, uint64) {
	inlines := d.Inlines(blockIdx)
	if len(inlines) == 0 {
		return "", nil, fnvOffset64
	}
	var (
		plain strings.Builder
		spans []ui.Span
		sig   = fnvOffset64
		html  inlineHTMLState
	)
	const inlineCodeHug = 0.22
	bodySize := float32(14)
	if th != nil && th.FontSize > 0 {
		bodySize = th.FontSize
	}
	baseSize := bodySize
	if headingLevel >= 1 && headingLevel <= 6 {
		hRatio, _ := resolveHeadingStyle(th, headingLevel)
		baseSize *= hRatio
	}
	strongW := s.Semibold
	if th != nil && th.StrongWeight > 0 {
		strongW = th.StrongWeight
	}
	codeRatio := float32(0.875)
	if th != nil && th.CodeSize > 0 {
		codeRatio = th.CodeSize
	}
	inlineCodeRatio := codeRatio
	if th != nil && th.InlineCodeSize > 0 {
		inlineCodeRatio = th.InlineCodeSize
	}
	inlineCodeMargin := float32(0.125)
	if th != nil && th.InlineCodeMargin != 0 {
		inlineCodeMargin = th.InlineCodeMargin
	}
	sig = hashMixUint64(sig, uint64(math.Float32bits(inlineCodeMargin)))
	codeFont := thCodeFont(th)

	var codeEnd float32
	codeRoom := func(r rune, codeSize float32) float32 {
		switch {
		case unicode.IsSpace(r):
			return 0
		case unicode.IsPunct(r):
			return codeSize * inlineCodeHug
		}
		return codeSize*inlineCodeHug + bodySize*inlineCodeMargin
	}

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
		if fr.math {
			flags |= 32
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
			codeSize := baseSize * inlineCodeRatio
			if fr.sub {
				codeSize *= 0.75
			}
			sig = hashMixUint64(sig, uint64(math.Float32bits(codeSize)))
			attrs = append(attrs, s.Font(codeFont), s.FontSize(codeSize))
			if inlineCodeMargin > 0 {
				if codeEnd == 0 && len(spans) > 0 {
					r, _ := utf8.DecodeLastRuneInString(spans[len(spans)-1].Text)
					if m := codeRoom(r, codeSize); m > 0 {
						attrs = append(attrs, s.MarginStart(m))
					}
				}
				codeEnd = codeSize
			}
		} else {
			if codeEnd != 0 {
				r, _ := utf8.DecodeRuneInString(txt)
				if m := codeRoom(r, codeEnd); m > 0 && len(spans) > 0 {
					sp := &spans[len(spans)-1]
					sp.Style = s.Of(sp.Style, s.MarginEnd(m))
				}
				codeEnd = 0
			}
			if fr.math {
				sig = hashMixString(sig, codeFont)
				attrs = append(attrs, s.Font(codeFont))
				if !fr.italic {
					mathSize := bodySize * codeRatio
					sig = hashMixUint64(sig, uint64(math.Float32bits(mathSize)))
					attrs = append(attrs, s.FontSize(mathSize))
				}
			} else if fr.sub {
				subSize := baseSize * 0.75
				sig = hashMixUint64(sig, uint64(math.Float32bits(subSize)))
				attrs = append(attrs, s.FontSize(subSize))
			}
		}
		var attr s.Attr
		if len(attrs) > 0 {
			attr = s.Of(attrs...)
		}
		spans = append(spans, ui.Span{Text: txt, Style: attr})
	}

	handleHTML := func(raw string, fr inlineFrame) {
		handled, nl := html.apply(raw)
		if nl {
			addSpan("\n", inlineFrame{})
		} else if !handled {
			addSpan(raw, fr)
		}
	}

	collectFlatLeaves := func(from, to int, fr inlineFrame) {
		for j := from; j < to && j < len(inlines); j++ {
			leaf := &inlines[j]
			switch leaf.Kind {
			case parser.Text, parser.Mention, parser.Reference:
				addSpan(leaf.Text, html.applyStyle(fr, strongW))
			case parser.SoftBreak:
				addSpan(" ", fr)
			case parser.LineBreak:
				addSpan("\n", fr)
			case parser.Code:
				cf := html.applyStyle(fr, strongW)
				cf.code = true
				addSpan(leaf.Text, cf)
			case parser.Math:
				cf := fr
				cf.math = true
				addSpan(leaf.Text, cf)
			case parser.FootnoteRef:
				cf := fr
				cf.sub = true
				addSpan(formatFootnoteRef(leaf.Text, notes), cf)
			case parser.HTML:
				handleHTML(leaf.Text, fr)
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
			addSpan(n.Text, html.applyStyle(fr, strongW))
		case parser.SoftBreak:
			addSpan(" ", fr)
		case parser.LineBreak:
			addSpan("\n", fr)
		case parser.Code:
			cf := html.applyStyle(fr, strongW)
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
			handleHTML(n.Text, fr)
		case parser.Math:
			cf := fr
			cf.math = true
			addSpan(n.Text, cf)
		case parser.FootnoteRef:
			cf := fr
			cf.sub = true
			addSpan(formatFootnoteRef(n.Text, notes), cf)
		}
	}
	return plain.String(), spans, sig
}

func isHTMLCommentText(text string) bool {
	trimmed := strings.TrimSpace(text)
	return strings.HasPrefix(trimmed, "<!--") && strings.HasSuffix(trimmed, "-->")
}

func buildFindTableCells(d *parser.Document, tableIdx int, th *nativemd.Theme, notes map[string]int) ([]findTableCell, int, uint64) {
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
			plain, spans, spHash := extractInlineVisibleWithNotes(d, cell, th, 0, notes)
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
		plain, spans, spHash := extractInlineVisibleWithNotes(d, i, th, 0, f.footnoteNumbers(d))
		entry = &findBlockEntry{kind: findBlockProse, start: b.Start, plain: plain, spans: spans, spansHash: spHash}
	case parser.Heading:
		plain, spans, spHash := extractInlineVisibleWithNotes(d, i, th, b.Level, f.footnoteNumbers(d))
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
		cells, cols, tblRev := buildFindTableCells(d, i, th, f.footnoteNumbers(d))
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
			e.plain, e.spans, e.spansHash = extractInlineVisibleWithNotes(e.doc, e.blockIdx, th, 0, f.footnoteNumbers(e.doc))
		case parser.Heading:
			e.level = b.Level
			e.plain, e.spans, e.spansHash = extractInlineVisibleWithNotes(e.doc, e.blockIdx, th, b.Level, f.footnoteNumbers(e.doc))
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
			cells, cols, tblRev := buildFindTableCells(e.doc, e.blockIdx, th, f.footnoteNumbers(e.doc))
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
	sort.Slice(f.sorted, func(i, j int) bool {
		a, b := f.sorted[i], f.sorted[j]
		if a.start != b.start {
			return a.start < b.start
		}
		return a.id < b.id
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
