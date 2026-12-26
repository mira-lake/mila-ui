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

// SplitFrontmatter separates a leading YAML frontmatter block from raw Markdown.
// Frontmatter must begin at byte 0 with "---\n" or "---\r\n" and terminate with
// a line equal to "---" or "..." (ignoring trailing spaces, tabs, and CR). It
// returns the exact frontmatter slice (including the closing delimiter line and
// its trailing newline, when present) and the remaining body. If absent or
// unclosed, it returns ("", raw).
func SplitFrontmatter(raw string) (frontmatter, body string) {
	frontmatter, body, _ = splitFrontmatter(raw)
	return frontmatter, body
}

func splitFrontmatter(raw string) (frontmatter, body string, lines int) {
	var pos int
	switch {
	case strings.HasPrefix(raw, "---\n"):
		pos = 4
	case strings.HasPrefix(raw, "---\r\n"):
		pos = 5
	default:
		return "", raw, 0
	}
	lines = 1
	for pos < len(raw) {
		lines++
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
			return raw[:next], raw[next:], lines
		}
		pos = next
	}
	return "", raw, 0
}

// JoinFrontmatter preserves existing blank lines between frontmatter and body.
// It adds an LF only when both parts are non-empty and neither supplies a
// newline at the boundary.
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
// Beyond 100 nested block quotes and list items, Inspect conservatively sets
// HasTables, HasHTMLBlocks, and HasMermaid to true. CodeFenceCount includes
// only fences recognized within the nesting limit.
func Inspect(raw string) Report {
	_, body, lines := splitFrontmatter(raw)
	r := scanBlocks(body)
	r.HasFrontmatter = lines != 0
	r.FrontmatterLines = lines
	return r
}

// CountWordsAndRunes counts words and Unicode runes in s (ignoring leading and
// trailing whitespace) in a single O(N) pass. Each CJK ideograph, kana
// (including fullwidth and halfwidth prolonged sound marks), or Hangul
// syllable counts as one word. Other letters and numbers form contiguous words.
func CountWordsAndRunes(s string) (words, runes int) {
	s = strings.TrimSpace(s)
	inToken := false
	for _, r := range s {
		runes++
		switch {
		case r > unicode.MaxLatin1 && (kernelbase.IsCJKWordRune(r) || r == 'ー' || r == 'ｰ'):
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

type fenceState struct {
	char   byte
	length int
}

func scanBlocks(body string) Report {
	var res Report
	var parents containers
	var fence fenceState
	var html htmlBlockKind
	inParagraph := false
	header := ""
	hasCR := strings.Contains(body, "\r")
	for len(body) > 0 {
		var line blockLine
		if !hasCR {
			line.text, body, _ = strings.Cut(body, "\n")
		} else if i := strings.IndexAny(body, "\r\n"); i >= 0 {
			line.text = body[:i]
			if body[i] == '\r' && i+1 < len(body) && body[i+1] == '\n' {
				i++
			}
			body = body[i+1:]
		} else {
			line.text, body = body, ""
		}

		if matched := parents.match(&line); matched < parents.depth {
			if inParagraph && line.lazyContinuation() {
				header = strings.TrimSpace(line.text)
				continue
			}
			parents.depth = matched
			fence = fenceState{}
			html = htmlNone
			inParagraph = false
		}
		if fence.length > 0 {
			line.readIndent(4)
			if line.indent < 4 && isFenceClose(line.text, fence.char, fence.length) {
				fence = fenceState{}
			}
			continue
		}
		if html != htmlNone {
			if htmlBlockClosesOnLine(html, line.text) {
				html = htmlNone
			}
			continue
		}

		// A single-dash delimiter can also look like a bullet. Check the
		// previous line in this container before opening another list.
		if inParagraph && header != "" {
			line.readIndent(4)
			if line.indent < 4 {
				if cols, ok := tableDelimiterColumns(strings.TrimSpace(line.text)); ok && tableHeaderMatches(header, cols) {
					res.HasTables = true
					inParagraph, header = false, ""
					continue
				}
			}
		}

		depth := parents.depth
		if overflow := parents.open(&line, inParagraph); overflow {
			res.HasTables, res.HasHTMLBlocks, res.HasMermaid = true, true, true
			inParagraph, header = false, ""
			continue
		}
		paragraph := inParagraph && parents.depth == depth
		inParagraph, header = false, ""
		rest := line.text
		if isBlankLine(rest) {
			continue
		}
		if line.indent >= 4 {
			// Indented code cannot interrupt a paragraph.
			inParagraph = paragraph
			continue
		}
		if f, info, ok := parseFenceOpen(rest); ok {
			fence = f
			res.CodeFenceCount++
			res.HasMermaid = res.HasMermaid || isMermaidInfo(info)
			continue
		}
		if kind := matchHTMLBlockStart(rest, paragraph); kind != htmlNone {
			res.HasHTMLBlocks = true
			if !htmlBlockClosesOnLine(kind, rest) {
				html = kind
			}
			continue
		}
		if isATXHeading(rest) || isThematicBreak(rest) || (paragraph && isSetextUnderline(rest)) {
			continue
		}
		inParagraph, header = true, strings.TrimSpace(rest)
	}
	return res
}

// A missing prefix is allowed for paragraph text, including type 7 tags.
// Setext underlines and table delimiters require matching container prefixes.
func (l *blockLine) lazyContinuation() bool {
	l.readIndent(4)
	s := l.text
	if isBlankLine(s) {
		return false
	}
	if l.indent >= 4 {
		return true
	}
	if s[0] == '>' || listMarker(s, false) != 0 || isATXHeading(s) || isThematicBreak(s) {
		return false
	}
	_, _, fence := parseFenceOpen(s)
	return !fence && matchHTMLBlockStart(s, true) == htmlNone
}

func isMermaidInfo(info string) bool {
	for field := range strings.FieldsSeq(info) {
		return strings.EqualFold(field, "mermaid")
	}
	return false
}

func isSetextUnderline(s string) bool {
	if s[0] != '-' && s[0] != '=' {
		return false
	}
	i := 1
	for i < len(s) && s[i] == s[0] {
		i++
	}
	return isBlankLine(s[i:])
}

func isBlankLine(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] != ' ' && s[i] != '\t' && s[i] != '\r' {
			return false
		}
	}
	return true
}

func isATXHeading(rest string) bool {
	if len(rest) == 0 || rest[0] != '#' {
		return false
	}
	n := 0
	for n < len(rest) && rest[n] == '#' {
		n++
	}
	if n > 6 {
		return false
	}
	if n == len(rest) {
		return true
	}
	ch := rest[n]
	return ch == ' ' || ch == '\t'
}

func isThematicBreak(rest string) bool {
	marker := rest[0]
	if marker != '-' && marker != '*' && marker != '_' {
		return false
	}
	count := 0
	for i := 0; i < len(rest); i++ {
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

func parseFenceOpen(rest string) (fenceState, string, bool) {
	if len(rest) == 0 {
		return fenceState{}, "", false
	}
	ch := rest[0]
	if ch != '`' && ch != '~' {
		return fenceState{}, "", false
	}
	n := 0
	for n < len(rest) && rest[n] == ch {
		n++
	}
	if n < 3 {
		return fenceState{}, "", false
	}
	after := rest[n:]
	if ch == '`' && strings.IndexByte(after, '`') >= 0 {
		return fenceState{}, "", false
	}
	return fenceState{
		char:   ch,
		length: n,
	}, strings.TrimSpace(after), true
}

func isFenceClose(rest string, ch byte, openLen int) bool {
	if len(rest) == 0 || rest[0] != ch {
		return false
	}
	n := 0
	for n < len(rest) && rest[n] == ch {
		n++
	}
	if n < openLen {
		return false
	}
	return strings.Trim(rest[n:], " \t") == ""
}

// tableDelimiterColumns validates a GFM table delimiter row (for example
// "| --- | :---: |" or "--- | ---") and returns its column count.
func tableDelimiterColumns(row string) (int, bool) {
	if !strings.Contains(row, "|") {
		return 0, false
	}
	cols := 0
	row = strings.TrimPrefix(row, "|")
	for row != "" {
		var cell string
		cell, row = nextTableCell(row)
		cell = strings.Trim(cell, " \t")
		cell = strings.TrimPrefix(cell, ":")
		cell = strings.TrimSuffix(cell, ":")
		if cell == "" || strings.TrimLeft(cell, "-") != "" {
			return 0, false
		}
		cols++
	}
	return cols, cols > 0
}

func tableHeaderMatches(row string, cols int) bool {
	if !strings.Contains(row, "|") {
		return false
	}
	row = strings.TrimPrefix(row, "|")
	for row != "" {
		if cols == 0 {
			return false
		}
		_, row = nextTableCell(row)
		cols--
	}
	return cols == 0
}

// nextTableCell consumes one cell and its optional trailing pipe. A backslash
// escapes the following byte, including another backslash.
func nextTableCell(row string) (cell, rest string) {
	for i := 0; i < len(row); i++ {
		switch row[i] {
		case '\\':
			if i+1 < len(row) {
				i++
			}
		case '|':
			return row[:i], row[i+1:]
		}
	}
	return row, ""
}
