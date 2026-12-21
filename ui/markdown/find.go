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
	entryIdx, cellIdx  int // cellIdx >= 0 for table cells
	byteStart, byteEnd int
	runeStart, runeEnd int
}

type findEntryMatch struct {
	match   findMatch
	ordinal int // 1-based global ordinal
}

type findTableCell struct {
	row, col  int
	plain     string
	spans     []ui.Span
	spansHash uint64
	align     parser.Align
	hdr       bool
}

type findTableGeoKey struct {
	rev                           uint64
	font                          string
	size, lineH, padX, padY, maxW float32
	strongW                       s.Weight
	rtl                           bool
}

type findTableGeo struct {
	valid                      bool
	key                        findTableGeoKey
	colW, colX, rowH, rowY     []float32
	totalW, totalH, padX, padY float32
	cells                      []*ui.TextLayout
}

type findBlockEntry struct {
	id                uint64
	doc               *parser.Document
	blockIdx          int
	parserKind        parser.Kind
	kind              findBlockKind
	start, end        int
	srcSlice          string
	blockRev          uint32
	healed, fenced    bool
	sourceLine, level int
	plain             string
	spans             []ui.Span
	spansHash         uint64
	lineStarts        []int
	tableCells        []findTableCell
	tableCols         int
	tableContentRev   uint64
	tableMetaSig      uint64
	tableGeo          findTableGeo
	extractTheme      findThemeKey
	extractNotesSig   uint64
	el, overlayEl     ui.Element

	// Cached layout for highlight painting.
	cachedWidth, cachedSize, cachedLineH float32
	cachedFont, cachedPlain              string
	cachedWeight                         s.Weight
	cachedRTL, cachedWrapCode            bool
	cachedSpansHash                      uint64
	cachedLayout                         *ui.TextLayout
}

type findThemeKey struct {
	has                                                  bool
	fontSize, codeSize, inlineCodeSize, inlineCodeMargin float32
	strongWeight                                         s.Weight
	codeFont                                             string
	headings                                             [6]nativemd.HeadingStyle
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
	notesSig    uint64

	srcLineDoc     *parser.Document
	srcLineSource  string
	srcLineScanned int
	srcLineStarts  []int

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
	f.dirtyPost, f.entriesDirty, f.hasScrolled, f.pendingReturnFocus = false, false, false, false
	f.entries, f.codeBodies, f.sorted = nil, nil, nil
	f.matches, f.matchesByEntry, f.overlayEntries = nil, nil, nil
	f.lastQuery, f.lastSource = "", ""
	f.notesDoc, f.notesSource, f.notesLen, f.notesMap, f.notesSig = nil, "", 0, nil, 0
	f.srcLineDoc, f.srcLineSource, f.srcLineScanned, f.srcLineStarts = nil, "", 0, nil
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
	return findColorPair{
		match:   tok.InlineWash(tok.Accent.Blue),
		current: tok.Accent.Brand.SurfacePressed,
	}
}

type inlineFrame struct {
	from, to                                int
	weight                                  s.Weight
	italic, strike, code, math, sub, inLink bool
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

func computeFootnoteNumbers(d *parser.Document) (map[string]int, uint64) {
	if d == nil {
		return nil, fnvOffset64
	}
	var notes map[string]int
	n := 0
	sig := fnvOffset64
	for i := 1; i < d.Len(); i++ {
		if b := d.Block(i); b.Kind == parser.FootnoteDefinition {
			if notes == nil {
				notes = make(map[string]int)
			}
			key := parser.NormalizeLabel(b.Label())
			if _, ok := notes[key]; !ok {
				n++
				notes[key] = n
				sig = hashMixString(sig, key)
				sig = hashMixUint64(sig, uint64(n))
			}
		}
	}
	return notes, sig
}

func (f *readerFind) footnoteNumbersWithSig(d *parser.Document) (map[string]int, uint64) {
	if d == nil {
		return nil, fnvOffset64
	}
	src := d.Source()
	n := d.Len()
	if f.notesDoc == d && f.notesLen == n && f.notesSource == src {
		return f.notesMap, f.notesSig
	}
	f.notesDoc = d
	f.notesSource = src
	f.notesLen = n
	f.notesMap, f.notesSig = computeFootnoteNumbers(d)
	return f.notesMap, f.notesSig
}

func blockSourceSlice(d *parser.Document, b *parser.Block) string {
	src := d.Source()
	if b.Start >= 0 && b.End >= b.Start && b.End <= len(src) {
		return src[b.Start:b.End]
	}
	return ""
}

func findThemeKeyFor(th *nativemd.Theme) findThemeKey {
	if th == nil {
		return findThemeKey{}
	}
	return findThemeKey{
		has:              true,
		fontSize:         th.FontSize,
		strongWeight:     th.StrongWeight,
		codeSize:         th.CodeSize,
		inlineCodeSize:   th.InlineCodeSize,
		inlineCodeMargin: th.InlineCodeMargin,
		codeFont:         thCodeFont(th),
		headings:         th.Headings,
	}
}

func hashMixBool(h uint64, v bool) uint64 {
	if v {
		return hashMixByte(h, 1)
	}
	return hashMixByte(h, 0)
}

func tableMetaSignature(d *parser.Document, tableIdx int, tb *parser.Block) uint64 {
	cols := len(tb.Align)
	sig := hashMixUint64(hashMixUint64(fnvOffset64, uint64(cols)), uint64(tb.Next))
	for i := range cols {
		sig = hashMixByte(sig, byte(tb.Align[i]))
	}
	for r := tableIdx + 1; r < tb.Next; r = d.Block(r).Next {
		rb := d.Block(r)
		sig = hashMixBool(sig, rb.Header)
		colNum := 0
		for cell := r + 1; cell < rb.Next && colNum < cols; cell = d.Block(cell).Next {
			cb := d.Block(cell)
			sig = hashMixUint64(sig, uint64(cb.Start))
			sig = hashMixUint64(sig, uint64(cb.End))
			sig = hashMixUint64(sig, uint64(cb.Revision()))
			sig = hashMixBool(sig, cb.Healed())
			colNum++
		}
		sig = hashMixUint64(sig, uint64(colNum))
	}
	return sig
}

func (f *readerFind) sourceLineAt(d *parser.Document, start int) int {
	if d == nil || start <= 0 {
		return 1
	}
	src := d.Source()
	if start > len(src) {
		return 1
	}
	if f.srcLineDoc != d || f.srcLineSource != src {
		f.srcLineDoc = d
		f.srcLineSource = src
		f.srcLineScanned = 0
		f.srcLineStarts = f.srcLineStarts[:0]
		f.srcLineStarts = append(f.srcLineStarts, 0)
	}
	if start > f.srcLineScanned {
		for i := f.srcLineScanned; i < start; i++ {
			if src[i] == '\n' {
				f.srcLineStarts = append(f.srcLineStarts, i+1)
			}
		}
		f.srcLineScanned = start
	}
	return lineIndexForByte(f.srcLineStarts, start) + 1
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
	notes, _ := computeFootnoteNumbers(d)
	return extractInlineVisibleWithNotes(d, blockIdx, th, headingLevel, notes)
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

	pushFrame := func(cf inlineFrame, from, to int) {
		if from >= to {
			return
		}
		if len(stack) < maxStack {
			cf.from, cf.to = from, to
			stack = append(stack, cf)
		} else {
			collectFlatLeaves(from, to, cf)
		}
	}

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
			cf := fr
			cf.italic = true
			pushFrame(cf, k+1, next)
		case parser.Strong:
			cf := fr
			cf.weight = strongW
			pushFrame(cf, k+1, next)
		case parser.Strikethrough:
			cf := fr
			cf.strike = true
			pushFrame(cf, k+1, next)
		case parser.Link:
			cf := fr
			cf.inLink = true
			pushFrame(cf, k+1, next)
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
	out := plain.String()
	for i, off := 0, 0; i < len(spans); i++ {
		n := len(spans[i].Text)
		spans[i].Text, off = out[off:off+n], off+n
	}
	return out, spans, sig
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

func findBlockKindFor(k parser.Kind) (findBlockKind, bool) {
	switch k {
	case parser.Paragraph:
		return findBlockProse, true
	case parser.Heading:
		return findBlockHeading, true
	case parser.CodeBlock:
		return findBlockCode, true
	case parser.Table:
		return findBlockTable, true
	case parser.MathBlock, parser.HTMLBlock:
		return findBlockMath, true
	default:
		return 0, false
	}
}

func (f *readerFind) syncEntry(e *findBlockEntry, b *parser.Block, th *nativemd.Theme, themeKey findThemeKey, force bool) {
	startChanged := !force && e.start != b.Start
	if startChanged {
		e.start = b.Start
		f.entriesDirty = true
	}
	srcSlice := blockSourceSlice(e.doc, b)
	sliceSame := !force && !startChanged && e.end == b.End && e.srcSlice == srcSlice
	switch b.Kind {
	case parser.Paragraph, parser.Heading:
		level := 0
		if b.Kind == parser.Heading {
			level = b.Level
		}
		notes, notesSig := f.footnoteNumbersWithSig(e.doc)
		if sliceSame && e.level == level && e.blockRev == b.Revision() && e.healed == b.Healed() &&
			e.extractTheme == themeKey && e.extractNotesSig == notesSig {
			return
		}
		e.level = level
		e.plain, e.spans, e.spansHash = extractInlineVisibleWithNotes(e.doc, e.blockIdx, th, level, notes)
		e.blockRev, e.healed = b.Revision(), b.Healed()
		e.extractTheme, e.extractNotesSig = themeKey, notesSig
	case parser.CodeBlock:
		if force || !sliceSame || e.fenced != b.Fenced {
			nextCode := strings.TrimRight(e.doc.Lines(e.blockIdx), "\n")
			if force || nextCode != e.plain {
				e.plain = nextCode
				f.lineScanCount++
				e.lineStarts = computeLineStarts(nextCode)
			}
			e.fenced = b.Fenced
		}
		e.sourceLine = f.sourceLineAt(e.doc, b.Start)
	case parser.Table:
		notes, notesSig := f.footnoteNumbersWithSig(e.doc)
		if sliceSame && e.tableMetaSig == tableMetaSignature(e.doc, e.blockIdx, b) &&
			e.extractTheme == themeKey && e.extractNotesSig == notesSig {
			return
		}
		cells, cols, tblRev := buildFindTableCells(e.doc, e.blockIdx, th, notes)
		if force || tblRev != e.tableContentRev || cols != e.tableCols {
			e.tableCells, e.tableCols, e.tableContentRev = cells, cols, tblRev
			e.tableGeo.valid = false
		}
		e.tableMetaSig = tableMetaSignature(e.doc, e.blockIdx, b)
		e.extractTheme, e.extractNotesSig = themeKey, notesSig
	case parser.MathBlock, parser.HTMLBlock:
		if sliceSame {
			return
		}
		txt := strings.TrimRight(e.doc.Lines(e.blockIdx), "\n")
		if b.Kind == parser.HTMLBlock && isHTMLCommentText(txt) {
			txt = ""
		}
		e.plain = txt
	}
	e.end = b.End
	if force || e.srcSlice != srcSlice {
		e.srcSlice = strings.Clone(srcSlice)
	}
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
	// Always register every searchable block kind even when initially empty or
	// an HTML comment so equal-length in-place edits become searchable on refresh.
	kind, ok := findBlockKindFor(b.Kind)
	if !ok {
		return
	}
	f.nextEntryID++
	id := f.nextEntryID
	entry := &findBlockEntry{
		id:         id,
		doc:        d,
		blockIdx:   i,
		parserKind: b.Kind,
		kind:       kind,
		start:      b.Start,
	}
	f.syncEntry(entry, b, th, findThemeKeyFor(th), true)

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
	themeKey := findThemeKeyFor(th)
	for _, e := range f.entries {
		if e == nil || e.doc == nil || e.blockIdx <= 0 || e.blockIdx >= e.doc.Len() {
			continue
		}
		if b := e.doc.Block(e.blockIdx); b.Kind == e.parserKind {
			f.syncEntry(e, b, th, themeKey, false)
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
