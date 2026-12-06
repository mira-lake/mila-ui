// Package mdroundtrip provides pure standard-library helpers for preserving
// YAML frontmatter, fenced code-block language info strings, structural lossy
// block detection, and CJK-aware word/rune counts across Markdown round-trips.
package mdroundtrip

import (
	"strings"
	"unicode"
)

// Report summarizes structural Markdown features in a document that affect
// round-trip fidelity between raw Markdown source and rich-text editing.
type Report struct {
	HasFrontmatter   bool
	FrontmatterLines int
	CodeFenceCount   int
	HasTables        bool
	HasHTMLBlocks    bool
	HasMermaid       bool
}

// HasLossyBlocks reports whether the document contains blocks (GFM pipe tables,
// standalone HTML blocks, or Mermaid code fences) that cannot be losslessly
// represented by rich-text serialization alone.
func (r Report) HasLossyBlocks() bool {
	return r.HasTables || r.HasHTMLBlocks || r.HasMermaid
}

// CodeBlockDesc describes one CommonMark code block (fenced or indented) found
// in document order. LineCount is the number of rich-text paragraphs emitted
// for the block (at least 1, since an empty fenced block emits one empty line).
type CodeBlockDesc struct {
	Fenced    bool
	Language  string
	LineCount int
}

// SplitFrontmatter separates a leading YAML frontmatter block from raw Markdown.
// Frontmatter must begin at byte 0 with "---\n" or "---\r\n" and terminate with
// a line equal to "---" or "..." (ignoring trailing spaces, tabs, and CR). It
// returns the exact frontmatter slice (including the closing delimiter line and
// its trailing newline, when present) and the remaining body. If absent or
// unclosed, it returns ("", raw).
func SplitFrontmatter(raw string) (frontmatter, body string) {
	var pos int
	switch {
	case strings.HasPrefix(raw, "---\n"):
		pos = 4
	case strings.HasPrefix(raw, "---\r\n"):
		pos = 5
	default:
		return "", raw
	}
	for pos < len(raw) {
		rel := strings.IndexByte(raw[pos:], '\n')
		var line string
		var next int
		if rel < 0 {
			line = raw[pos:]
			next = len(raw)
		} else {
			line = raw[pos : pos+rel]
			next = pos + rel + 1
		}
		trimmed := strings.TrimRight(line, " \t\r")
		if trimmed == "---" || trimmed == "..." {
			return raw[:next], raw[next:]
		}
		pos = next
	}
	return "", raw
}

// JoinFrontmatter rejoins a frontmatter block and Markdown body, ensuring a
// single newline boundary when both are non-empty.
func JoinFrontmatter(frontmatter, body string) string {
	if frontmatter == "" {
		return body
	}
	if body == "" {
		return frontmatter
	}
	if strings.HasSuffix(frontmatter, "\n") || strings.HasPrefix(body, "\n") || strings.HasPrefix(body, "\r\n") {
		return frontmatter + body
	}
	return frontmatter + "\n" + body
}

// ExtractCodeBlocks scans CommonMark fenced and indented code blocks in
// document order while skipping raw HTML blocks (types 1-7).
func ExtractCodeBlocks(body string) []CodeBlockDesc {
	return scanBlocks(body).codeBlocks
}

// ExtractFenceLanguages scans CommonMark fenced code blocks (backtick or tilde
// fences of length >= 3, allowing optional blockquote ">" prefixes and up to 3
// leading spaces, while ignoring fences inside raw HTML blocks or indented code
// blocks) and returns the trimmed info string for each fenced block in document
// order.
func ExtractFenceLanguages(body string) []string {
	blocks := scanBlocks(body).codeBlocks
	var langs []string
	for _, b := range blocks {
		if b.Fenced {
			langs = append(langs, b.Language)
		}
	}
	return langs
}

// InjectFenceLanguages walks fenced code blocks emitted by rich-text Markdown
// serialization (bare opening fences, allowing optional blockquote ">" prefixes
// and up to 3 leading spaces) and injects the corresponding langs[i] when
// non-empty, leaving closing fences and existing info strings untouched.
func InjectFenceLanguages(exported string, langs []string) string {
	if len(langs) == 0 || exported == "" {
		return exported
	}
	var b strings.Builder
	b.Grow(len(exported) + 32)
	var open fenceState
	idx := 0
	for line, ending := range eachLine(exported) {
		qDepth, rest := stripQuotePrefix(line)
		if open.active {
			if qDepth < open.quoteDepth {
				open = fenceState{}
			} else if isFenceClose(rest, open.char, open.length) {
				open = fenceState{}
				b.WriteString(line)
				b.WriteString(ending)
				continue
			} else {
				b.WriteString(line)
				b.WriteString(ending)
				continue
			}
		}
		if f, info, fenceEnd, ok := parseFenceOpenSpan(rest, qDepth); ok {
			open = f
			lang := ""
			if idx < len(langs) {
				lang = sanitizeFenceLang(langs[idx], f.char)
			}
			idx++
			if info == "" && lang != "" {
				prefixLen := len(line) - len(rest)
				b.WriteString(line[:prefixLen+fenceEnd])
				b.WriteString(lang)
				b.WriteString(ending)
				continue
			}
		}
		b.WriteString(line)
		b.WriteString(ending)
	}
	return b.String()
}

// Inspect analyzes raw Markdown and reports frontmatter metadata, fenced code
// block counts, and whether GFM tables, CommonMark HTML blocks (types 1-7), or
// Mermaid code fences are present outside ordinary code blocks and raw HTML.
func Inspect(raw string) Report {
	var r Report
	fm, body := SplitFrontmatter(raw)
	if fm != "" {
		r.HasFrontmatter = true
		r.FrontmatterLines = countLines(fm)
	}
	res := scanBlocks(body)
	r.CodeFenceCount = res.codeFenceCount
	r.HasTables = res.hasTables
	r.HasHTMLBlocks = res.hasHTMLBlocks
	r.HasMermaid = res.hasMermaid
	return r
}

// CountWordsAndRunes counts words and Unicode runes in s (ignoring leading and
// trailing whitespace) in a single O(N) pass. Each CJK ideograph, kana, or
// Hangul syllable counts as one word, and each contiguous run of other letters
// or numbers counts as one word.
func CountWordsAndRunes(s string) (words, runes int) {
	s = strings.TrimSpace(s)
	inToken := false
	for _, r := range s {
		runes++
		switch {
		case isCJKWordRune(r):
			inToken = false
			words++
		case unicode.IsLetter(r) || unicode.IsNumber(r):
			if !inToken {
				words++
				inToken = true
			}
		default:
			inToken = false
		}
	}
	return words, runes
}

type scanResult struct {
	codeBlocks     []CodeBlockDesc
	codeFenceCount int
	hasTables      bool
	hasHTMLBlocks  bool
	hasMermaid     bool
}

type htmlBlockKind uint8

const (
	htmlNone htmlBlockKind = iota
	htmlType1
	htmlType2
	htmlType3
	htmlType4
	htmlType5
	htmlType6
	htmlType7
)

type htmlBlockState struct {
	kind       htmlBlockKind
	quoteDepth int
}

type indentedCodeState struct {
	active        bool
	quoteDepth    int
	lines         int
	pendingBlanks int
}

type fenceState struct {
	active     bool
	char       byte
	length     int
	quoteDepth int
	lang       string
	lines      int
}

func scanBlocks(body string) scanResult {
	var res scanResult
	var fence fenceState
	var html htmlBlockState
	var indented indentedCodeState

	inParagraph := false
	prevQuote := -1
	prevHeader := ""

	flushFence := func() {
		if !fence.active {
			return
		}
		res.codeBlocks = append(res.codeBlocks, CodeBlockDesc{
			Fenced:    true,
			Language:  fence.lang,
			LineCount: max(1, fence.lines),
		})
		fence = fenceState{}
	}
	flushIndented := func() {
		if !indented.active {
			return
		}
		if indented.lines > 0 {
			res.codeBlocks = append(res.codeBlocks, CodeBlockDesc{
				Fenced:    false,
				LineCount: indented.lines,
			})
		}
		indented = indentedCodeState{}
	}
	resetParagraph := func() {
		inParagraph = false
		prevQuote = -1
		prevHeader = ""
	}

	for line, _ := range eachLine(body) {
		qDepth, rest := stripQuotePrefix(line)

		if fence.active {
			if qDepth < fence.quoteDepth {
				flushFence()
				resetParagraph()
			} else if isFenceClose(rest, fence.char, fence.length) {
				flushFence()
				resetParagraph()
				continue
			} else {
				fence.lines++
				continue
			}
		}

		if html.kind != htmlNone {
			if qDepth < html.quoteDepth {
				html = htmlBlockState{}
				resetParagraph()
			} else if html.kind == htmlType6 || html.kind == htmlType7 {
				if isBlankLine(rest) {
					html = htmlBlockState{}
					resetParagraph()
					continue
				}
				continue
			} else {
				if htmlBlockClosesOnLine(html.kind, rest) {
					html = htmlBlockState{}
					resetParagraph()
				}
				continue
			}
		}

		if indented.active {
			if qDepth < indented.quoteDepth {
				flushIndented()
				resetParagraph()
			} else if isBlankLine(rest) {
				indented.pendingBlanks++
				continue
			} else if indentColumns(rest) >= 4 {
				indented.lines += indented.pendingBlanks + 1
				indented.pendingBlanks = 0
				continue
			} else {
				flushIndented()
				resetParagraph()
			}
		}

		if isBlankLine(rest) {
			resetParagraph()
			continue
		}

		if qDepth != prevQuote {
			resetParagraph()
		}

		// Indented code block (CommonMark §4.4): cannot interrupt a paragraph.
		if !inParagraph && indentColumns(rest) >= 4 {
			indented = indentedCodeState{
				active:     true,
				quoteDepth: qDepth,
				lines:      1,
			}
			resetParagraph()
			continue
		}

		// Fenced code block (CommonMark §4.5): can interrupt a paragraph.
		if f, info, ok := parseFenceOpen(rest, qDepth); ok {
			f.lang = info
			fence = f
			res.codeFenceCount++
			if isMermaidInfo(info) {
				res.hasMermaid = true
			}
			resetParagraph()
			continue
		}

		// HTML block (CommonMark §4.6): types 1-6 can interrupt a paragraph; type 7 cannot.
		if kind := matchHTMLBlockStart(rest, inParagraph); kind != htmlNone {
			res.hasHTMLBlocks = true
			resetParagraph()
			if kind >= htmlType1 && kind <= htmlType5 && htmlBlockClosesOnLine(kind, rest) {
				continue
			}
			html = htmlBlockState{kind: kind, quoteDepth: qDepth}
			continue
		}

		// ATX heading or thematic break interrupts/ends paragraphs.
		if isATXHeading(rest) || isThematicBreak(rest) {
			resetParagraph()
			continue
		}

		// GFM pipe table delimiter check (only with <= 3 leading columns).
		trimmed := strings.TrimSpace(rest)
		if !res.hasTables && indentColumns(rest) < 4 && prevQuote == qDepth && prevHeader != "" {
			if cols, ok := tableDelimiterColumns(trimmed); ok && tableHeaderMatches(prevHeader, cols) {
				res.hasTables = true
				resetParagraph()
				continue
			}
		}

		inParagraph = true
		prevQuote = qDepth
		if indentColumns(rest) < 4 {
			prevHeader = trimmed
		} else {
			prevHeader = ""
		}
	}

	flushFence()
	flushIndented()
	return res
}

func isMermaidInfo(info string) bool {
	fields := strings.Fields(info)
	return len(fields) > 0 && strings.EqualFold(fields[0], "mermaid")
}

// eachLine yields every line in s without its line ending, paired with the
// exact line ending ("\n", "\r\n", or "" at EOF).
func eachLine(s string) func(yield func(line, ending string) bool) {
	return func(yield func(line, ending string) bool) {
		for len(s) > 0 {
			i := strings.IndexByte(s, '\n')
			if i < 0 {
				yield(s, "")
				return
			}
			line := s[:i]
			ending := "\n"
			if strings.HasSuffix(line, "\r") {
				line = line[:len(line)-1]
				ending = "\r\n"
			}
			if !yield(line, ending) {
				return
			}
			s = s[i+1:]
		}
	}
}

func countLines(s string) int {
	if s == "" {
		return 0
	}
	s = strings.TrimSuffix(s, "\n")
	return strings.Count(s, "\n") + 1
}

func isBlankLine(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] != ' ' && s[i] != '\t' && s[i] != '\r' {
			return false
		}
	}
	return true
}

// indentColumns returns the leading visual indentation width in columns with
// CommonMark 4-column tab stops.
func indentColumns(s string) int {
	col := 0
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case ' ':
			col++
		case '\t':
			col += 4 - col%4
		default:
			return col
		}
	}
	return col
}

// stripQuotePrefix removes leading CommonMark blockquote markers (each with
// 0..3 leading spaces, '>', and one optional space or tab) and returns the
// nesting depth alongside the remaining line slice.
func stripQuotePrefix(line string) (depth int, rest string) {
	rest = line
	for {
		spaces := leadingSpaces(rest, 4)
		if spaces > 3 || spaces >= len(rest) || rest[spaces] != '>' {
			return depth, rest
		}
		depth++
		rest = rest[spaces+1:]
		if len(rest) > 0 && (rest[0] == ' ' || rest[0] == '\t') {
			rest = rest[1:]
		}
	}
}

func leadingSpaces(s string, limit int) int {
	n := 0
	for n < len(s) && n < limit && s[n] == ' ' {
		n++
	}
	return n
}

func isATXHeading(rest string) bool {
	spaces := leadingSpaces(rest, 4)
	if spaces > 3 || spaces >= len(rest) || rest[spaces] != '#' {
		return false
	}
	n := 0
	for spaces+n < len(rest) && rest[spaces+n] == '#' {
		n++
	}
	if n == 0 || n > 6 {
		return false
	}
	if spaces+n == len(rest) {
		return true
	}
	ch := rest[spaces+n]
	return ch == ' ' || ch == '\t'
}

func isThematicBreak(rest string) bool {
	spaces := leadingSpaces(rest, 4)
	if spaces > 3 || spaces >= len(rest) {
		return false
	}
	marker := rest[spaces]
	if marker != '-' && marker != '*' && marker != '_' {
		return false
	}
	count := 0
	for i := spaces; i < len(rest); i++ {
		switch rest[i] {
		case marker:
			count++
		case ' ', '\t':
		default:
			return false
		}
	}
	return count >= 3
}

func parseFenceOpen(rest string, quoteDepth int) (fenceState, string, bool) {
	f, info, _, ok := parseFenceOpenSpan(rest, quoteDepth)
	return f, info, ok
}

func parseFenceOpenSpan(rest string, quoteDepth int) (fenceState, string, int, bool) {
	spaces := leadingSpaces(rest, 4)
	if spaces > 3 || spaces >= len(rest) {
		return fenceState{}, "", 0, false
	}
	ch := rest[spaces]
	if ch != '`' && ch != '~' {
		return fenceState{}, "", 0, false
	}
	n := 0
	for spaces+n < len(rest) && rest[spaces+n] == ch {
		n++
	}
	if n < 3 {
		return fenceState{}, "", 0, false
	}
	after := rest[spaces+n:]
	if ch == '`' && strings.IndexByte(after, '`') >= 0 {
		return fenceState{}, "", 0, false
	}
	return fenceState{
		active:     true,
		char:       ch,
		length:     n,
		quoteDepth: quoteDepth,
	}, strings.TrimSpace(after), spaces + n, true
}

func isFenceClose(rest string, ch byte, openLen int) bool {
	spaces := leadingSpaces(rest, 4)
	if spaces > 3 || spaces >= len(rest) || rest[spaces] != ch {
		return false
	}
	n := 0
	for spaces+n < len(rest) && rest[spaces+n] == ch {
		n++
	}
	if n < openLen {
		return false
	}
	return strings.Trim(rest[spaces+n:], " \t") == ""
}

func sanitizeFenceLang(lang string, ch byte) string {
	lang = strings.TrimSpace(lang)
	if lang == "" || strings.ContainsAny(lang, "\r\n") {
		return ""
	}
	if ch == '`' && strings.IndexByte(lang, '`') >= 0 {
		return ""
	}
	return lang
}

// tableDelimiterColumns validates a GFM table delimiter row (for example
// "| --- | :---: |" or "--- | ---") and returns its column count.
func tableDelimiterColumns(trimmed string) (int, bool) {
	if !strings.ContainsRune(trimmed, '|') || !strings.ContainsRune(trimmed, '-') {
		return 0, false
	}
	hasLead := strings.HasPrefix(trimmed, "|")
	hasTrail := hasUnescapedTrailingPipe(trimmed)
	cells := splitUnescapedPipes(trimmed, hasLead, hasTrail)
	if len(cells) == 0 || (!hasLead && !hasTrail && len(cells) < 2) {
		return 0, false
	}
	for _, cell := range cells {
		c := strings.Trim(cell, " \t")
		if len(c) == 0 {
			return 0, false
		}
		c = strings.TrimPrefix(c, ":")
		c = strings.TrimSuffix(c, ":")
		if len(c) == 0 {
			return 0, false
		}
		for i := 0; i < len(c); i++ {
			if c[i] != '-' {
				return 0, false
			}
		}
	}
	return len(cells), true
}

func tableHeaderMatches(prevTrimmed string, delimCols int) bool {
	if !strings.ContainsRune(prevTrimmed, '|') {
		return false
	}
	hasLead := strings.HasPrefix(prevTrimmed, "|")
	hasTrail := hasUnescapedTrailingPipe(prevTrimmed)
	cells := splitUnescapedPipes(prevTrimmed, hasLead, hasTrail)
	if len(cells) != delimCols {
		return false
	}
	for _, cell := range cells {
		if strings.TrimSpace(cell) != "" {
			return true
		}
	}
	return false
}

func hasUnescapedTrailingPipe(s string) bool {
	if !strings.HasSuffix(s, "|") {
		return false
	}
	slashes := 0
	for i := len(s) - 2; i >= 0 && s[i] == '\\'; i-- {
		slashes++
	}
	return slashes%2 == 0
}

func splitUnescapedPipes(s string, stripLead, stripTrail bool) []string {
	if stripLead && len(s) > 0 && s[0] == '|' {
		s = s[1:]
	}
	if stripTrail && len(s) > 0 && s[len(s)-1] == '|' {
		s = s[:len(s)-1]
	}
	var out []string
	start := 0
	for i := 0; i < len(s); i++ {
		if s[i] == '\\' && i+1 < len(s) {
			i++
			continue
		}
		if s[i] == '|' {
			out = append(out, s[start:i])
			start = i + 1
		}
	}
	out = append(out, s[start:])
	return out
}

// CommonMark §4.6 type 1 raw HTML block tags.
var htmlType1Tags = map[string]bool{
	"pre": true, "script": true, "style": true, "textarea": true,
}

// CommonMark §4.6 type 6 block-level HTML tags.
var htmlType6Tags = map[string]bool{
	"address": true, "article": true, "aside": true, "base": true,
	"basefont": true, "blockquote": true, "body": true, "caption": true,
	"center": true, "col": true, "colgroup": true, "dd": true,
	"details": true, "dialog": true, "dir": true, "div": true,
	"dl": true, "dt": true, "fieldset": true, "figcaption": true,
	"figure": true, "footer": true, "form": true, "frame": true,
	"frameset": true, "h1": true, "h2": true, "h3": true,
	"h4": true, "h5": true, "h6": true, "head": true,
	"header": true, "hr": true, "html": true, "iframe": true,
	"legend": true, "li": true, "link": true, "main": true,
	"menu": true, "menuitem": true, "nav": true, "noframes": true,
	"ol": true, "optgroup": true, "option": true, "p": true,
	"param": true, "search": true, "section": true, "summary": true,
	"table": true, "tbody": true, "td": true, "tfoot": true,
	"th": true, "thead": true, "title": true, "tr": true,
	"track": true, "ul": true,
}

// matchHTMLBlockStart checks CommonMark §4.6 start conditions (types 1-7).
func matchHTMLBlockStart(rest string, inParagraph bool) htmlBlockKind {
	spaces := leadingSpaces(rest, 4)
	if spaces > 3 || spaces >= len(rest) || rest[spaces] != '<' {
		return htmlNone
	}
	s := rest[spaces:]
	if strings.HasPrefix(s, "<!--") {
		return htmlType2
	}
	if strings.HasPrefix(s, "<?") {
		return htmlType3
	}
	if strings.HasPrefix(s, "<![CDATA[") {
		return htmlType5
	}
	if len(s) >= 3 && s[1] == '!' && isASCIIAlpha(s[2]) {
		return htmlType4
	}

	closing := len(s) > 1 && s[1] == '/'
	nameStart := 1
	if closing {
		nameStart = 2
	}
	if nameStart >= len(s) || !isASCIIAlpha(s[nameStart]) {
		return htmlNone
	}
	i := nameStart + 1
	for i < len(s) && (isASCIIAlphaNum(s[i]) || s[i] == '-') {
		i++
	}
	tag := strings.ToLower(s[nameStart:i])

	// Type 1: opening <pre>, <script>, <style>, <textarea> followed by space, tab, '>', or EOL.
	if !closing && htmlType1Tags[tag] {
		if i == len(s) || s[i] == ' ' || s[i] == '\t' || s[i] == '>' {
			return htmlType1
		}
	}

	// Type 6: standard block tag (open or close) followed by space, tab, EOL, '>', or '/>'.
	if htmlType6Tags[tag] {
		if i == len(s) || s[i] == ' ' || s[i] == '\t' || s[i] == '>' || (s[i] == '/' && i+1 < len(s) && s[i+1] == '>') {
			return htmlType6
		}
	}

	// Type 7: complete standalone open or closing tag (excluding type 1 tags),
	// followed only by optional spaces/tabs. Cannot interrupt a paragraph.
	if !inParagraph && !htmlType1Tags[tag] && isStandaloneCompleteTag(s, closing, i) {
		return htmlType7
	}
	return htmlNone
}

func htmlBlockClosesOnLine(kind htmlBlockKind, rest string) bool {
	switch kind {
	case htmlType1:
		lower := strings.ToLower(rest)
		return strings.Contains(lower, "</pre>") ||
			strings.Contains(lower, "</script>") ||
			strings.Contains(lower, "</style>") ||
			strings.Contains(lower, "</textarea>")
	case htmlType2:
		return strings.Contains(rest, "-->")
	case htmlType3:
		return strings.Contains(rest, "?>")
	case htmlType4:
		return strings.IndexByte(rest, '>') >= 0
	case htmlType5:
		return strings.Contains(rest, "]]>")
	default:
		return false
	}
}

// isStandaloneCompleteTag matches the remainder of a CommonMark §6.6 open or
// closing HTML tag after the tag name at index i, followed only by horizontal
// whitespace to end of line.
func isStandaloneCompleteTag(s string, closing bool, i int) bool {
	if closing {
		for i < len(s) && (s[i] == ' ' || s[i] == '\t') {
			i++
		}
		if i >= len(s) || s[i] != '>' {
			return false
		}
		return isBlankLine(s[i+1:])
	}
	for {
		wsStart := i
		for i < len(s) && (s[i] == ' ' || s[i] == '\t') {
			i++
		}
		if i >= len(s) {
			return false
		}
		if s[i] == '>' {
			return isBlankLine(s[i+1:])
		}
		if s[i] == '/' {
			if i+1 < len(s) && s[i+1] == '>' {
				return isBlankLine(s[i+2:])
			}
			return false
		}
		// Each attribute must be separated by whitespace.
		if i == wsStart || !isAttrNameStart(s[i]) {
			return false
		}
		i++
		for i < len(s) && isAttrNameChar(s[i]) {
			i++
		}
		eqPos := i
		for eqPos < len(s) && (s[eqPos] == ' ' || s[eqPos] == '\t') {
			eqPos++
		}
		if eqPos < len(s) && s[eqPos] == '=' {
			i = eqPos + 1
			for i < len(s) && (s[i] == ' ' || s[i] == '\t') {
				i++
			}
			if i >= len(s) {
				return false
			}
			switch s[i] {
			case '\'', '"':
				quote := s[i]
				i++
				closeIdx := strings.IndexByte(s[i:], quote)
				if closeIdx < 0 {
					return false
				}
				i += closeIdx + 1
			default:
				valStart := i
				for i < len(s) && !isUnquotedAttrStop(s[i]) {
					i++
				}
				if i == valStart {
					return false
				}
			}
		}
	}
}

func isASCIIAlpha(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z')
}

func isASCIIAlphaNum(b byte) bool {
	return isASCIIAlpha(b) || (b >= '0' && b <= '9')
}

func isAttrNameStart(b byte) bool {
	return isASCIIAlpha(b) || b == '_' || b == ':'
}

func isAttrNameChar(b byte) bool {
	return isASCIIAlphaNum(b) || b == '_' || b == '.' || b == ':' || b == '-'
}

func isUnquotedAttrStop(b byte) bool {
	switch b {
	case ' ', '\t', '"', '\'', '=', '<', '>', '`':
		return true
	}
	return false
}

func isCJKWordRune(r rune) bool {
	return unicode.Is(unicode.Han, r) ||
		unicode.Is(unicode.Hiragana, r) ||
		unicode.Is(unicode.Katakana, r) ||
		unicode.Is(unicode.Hangul, r)
}
