// Package mdroundtrip provides pure standard-library helpers for preserving
// YAML frontmatter, structural lossy block detection, and CJK-aware word/rune
// counts across Markdown round-trips.
package mdroundtrip

import (
	"strings"
	"unicode"

	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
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
		case kernelbase.IsCJKWordRune(r):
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
	codeFenceCount int
	hasTables      bool
	hasHTMLBlocks  bool
	hasMermaid     bool
}

type htmlBlockState struct {
	kind       htmlBlockKind
	quoteDepth int
}

type indentedCodeState struct {
	active     bool
	quoteDepth int
}

type fenceState struct {
	active     bool
	char       byte
	length     int
	quoteDepth int
}

func scanBlocks(body string) scanResult {
	var res scanResult
	var fence fenceState
	var html htmlBlockState
	var indented indentedCodeState

	inParagraph := false
	prevQuote := -1
	prevHeader := ""

	resetParagraph := func() {
		inParagraph = false
		prevQuote = -1
		prevHeader = ""
	}

	for rem := body; len(rem) > 0; {
		var line string
		if nl := strings.IndexByte(rem, '\n'); nl < 0 {
			line = rem
			rem = ""
		} else {
			line = strings.TrimSuffix(rem[:nl], "\r")
			rem = rem[nl+1:]
		}
		qDepth, rest := stripQuotePrefix(line)

		if fence.active {
			if qDepth < fence.quoteDepth {
				fence = fenceState{}
				resetParagraph()
			} else if isFenceClose(rest, fence.char, fence.length) {
				fence = fenceState{}
				resetParagraph()
				continue
			} else {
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
				indented = indentedCodeState{}
				resetParagraph()
			} else if isBlankLine(rest) || indentColumns(rest) >= 4 {
				continue
			} else {
				indented = indentedCodeState{}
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
			indented = indentedCodeState{active: true, quoteDepth: qDepth}
			resetParagraph()
			continue
		}

		// Fenced code block (CommonMark §4.5): can interrupt a paragraph.
		if f, info, ok := parseFenceOpen(rest, qDepth); ok {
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

	return res
}

func isMermaidInfo(info string) bool {
	fields := strings.Fields(info)
	return len(fields) > 0 && strings.EqualFold(fields[0], "mermaid")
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
	spaces := leadingSpaces(rest, 4)
	if spaces > 3 || spaces >= len(rest) {
		return fenceState{}, "", false
	}
	ch := rest[spaces]
	if ch != '`' && ch != '~' {
		return fenceState{}, "", false
	}
	n := 0
	for spaces+n < len(rest) && rest[spaces+n] == ch {
		n++
	}
	if n < 3 {
		return fenceState{}, "", false
	}
	after := rest[spaces+n:]
	if ch == '`' && strings.IndexByte(after, '`') >= 0 {
		return fenceState{}, "", false
	}
	return fenceState{
		active:     true,
		char:       ch,
		length:     n,
		quoteDepth: quoteDepth,
	}, strings.TrimSpace(after), true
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
