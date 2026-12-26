package searchresults

import (
	"encoding/binary"
	"fmt"
	"path"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Range is a nonempty half-open UTF-8 byte range in a Document's LF-normalized
// text. Boundaries must lie between Unicode scalars, never inside a rune.
type Range struct {
	// Start is the inclusive UTF-8 byte offset where the match begins.
	Start int
	// End is the exclusive UTF-8 byte offset where the match ends.
	End int
}

// Document is an immutable source snapshot. Retain one per original object and
// version; a changed source requires a new Document and a new result batch.
type Document struct {
	id, version, title, path, text string
	iconName                       string
	index                          string
}

// Each 1 KiB block records the line and column of its first UTF-8 boundary.
// A deterministic string of packed pairs keeps equal Document values comparable.
const positionStride = 1024
const checkpointBytes = 16

func indexPositions(text string) string {
	if len(text) <= positionStride {
		return ""
	}
	data := make([]byte, 0, (len(text)/positionStride)*checkpointBytes)
	line, column, next := 1, 1, positionStride
	for offset, ch := range text {
		if offset >= next {
			data = binary.LittleEndian.AppendUint64(data, uint64(line))
			data = binary.LittleEndian.AppendUint64(data, uint64(column))
			next += positionStride
		}
		if ch == '\n' {
			line, column = line+1, 1
		} else {
			column++
		}
	}
	return string(data)
}

func (d *Document) position(offset int) (line, column int) {
	start := offset / positionStride * positionStride
	line, column = 1, 1
	if start > 0 {
		i := (start/positionStride - 1) * checkpointBytes
		line = int(binary.LittleEndian.Uint64([]byte(d.index[i : i+8])))
		column = int(binary.LittleEndian.Uint64([]byte(d.index[i+8 : i+checkpointBytes])))
		for !utf8.RuneStart(d.text[start]) {
			start++
		}
	}
	prefix := d.text[start:offset]
	if end := strings.LastIndexByte(prefix, '\n'); end >= 0 {
		return line + strings.Count(prefix, "\n"), 1 + utf8.RuneCountInString(prefix[end+1:])
	}
	return line, column + utf8.RuneCountInString(prefix)
}

var lineEndings = strings.NewReplacer("\r\n", "\n", "\r", "\n")

func resolveDocumentIconName(title, docPath string) string {
	normalizeBase := func(raw string) string {
		trimmed := strings.TrimSpace(raw)
		if trimmed == "" {
			return ""
		}
		if strings.IndexByte(trimmed, '\\') >= 0 {
			trimmed = strings.ReplaceAll(trimmed, "\\", "/")
		}
		return strings.ToLower(path.Base(trimmed))
	}
	if base := normalizeBase(title); base != "" {
		if path.Ext(base) != "" || base == "dockerfile" || base == "makefile" {
			return base
		}
	}
	if base := normalizeBase(docPath); base != "" {
		return base
	}
	return normalizeBase(title)
}

// NewDocument creates an immutable snapshot with native editor line endings.
// CRLF and lone CR become LF. Identity and version must be nonempty.
func NewDocument(id, version, title, path, text string) *Document {
	if id == "" || version == "" || !utf8.ValidString(text) {
		return nil
	}
	if strings.ContainsRune(text, '\r') {
		text = lineEndings.Replace(text)
	}
	return &Document{
		id:       id,
		version:  version,
		title:    title,
		path:     path,
		text:     text,
		iconName: resolveDocumentIconName(title, path),
		index:    indexPositions(text),
	}
}

// ID returns the original object's identity, independent of individual hits.
func (d *Document) ID() string { return d.id }

// Version returns the host's authoritative source version.
func (d *Document) Version() string { return d.version }

// Title returns the source name.
func (d *Document) Title() string { return d.title }

// Path returns the full host-owned source path.
func (d *Document) Path() string { return d.path }

// Text returns the exact normalized text used by all match coordinates.
func (d *Document) Text() string { return d.text }

// Find returns nonoverlapping literal, Unicode simple-case-folded matches in
// text. It never interprets regular expressions or markup. Empty queries return
// no matches. Normalize source through NewDocument before searching it.
func Find(text, query string) []Range {
	width := utf8.RuneCountInString(query)
	if width > len(text) || strings.TrimSpace(query) == "" || !utf8.ValidString(query) {
		return nil
	}
	pattern := make([]rune, 0, width)
	for _, r := range query {
		pattern = append(pattern, foldRune(r))
	}
	// prefix[i] is the length of the longest proper prefix of pattern[:i+1]
	// that is also its suffix (the KMP prefix table).
	prefix := make([]int, width)
	for i := 1; i < width; i++ {
		prefix[i] = advancePrefix(pattern, prefix, prefix[i-1], pattern[i])
	}
	var out []Range
	matched := 0
	for offset, r := range text {
		matched = advancePrefix(pattern, prefix, matched, foldRune(r))
		if matched != width {
			continue
		}
		// Folded equivalents can have different byte widths. Walk back over
		// the original match only. These walks are disjoint across results.
		start := offset
		for i := 1; i < width; i++ {
			_, size := utf8.DecodeLastRuneInString(text[:start])
			start -= size
		}
		_, size := utf8.DecodeRuneInString(text[offset:])
		out = append(out, Range{Start: start, End: offset + size})
		matched = 0
	}
	return out
}

func advancePrefix(pattern []rune, prefix []int, matched int, r rune) int {
	for matched > 0 && pattern[matched] != r {
		matched = prefix[matched-1]
	}
	if pattern[matched] == r {
		matched++
	}
	return matched
}

// foldRune returns the smallest member of the rune's simple-fold cycle.
func foldRune(r rune) rune {
	if r < utf8.RuneSelf {
		if 'a' <= r && r <= 'z' {
			return r - ('a' - 'A')
		}
		return r
	}
	// SimpleFold visits the members in order, then wraps to the smallest.
	next := unicode.SimpleFold(r)
	for next > r {
		next = unicode.SimpleFold(next)
	}
	return next
}

// Result is an immutable individual hit. Two hits in one document have distinct
// IDs. Its source snapshot and full-text range travel together into host intents.
type Result struct {
	id                      string
	document                *Document
	match                   Range
	snippet                 string
	snippetRange            Range
	line, column            int
	titleRanges, pathRanges []Range
}

// NewResult validates a source range and prepares a bounded, single-line excerpt
// around its first line. The full match is retained even when the excerpt elides
// its end. Invalid IDs, missing snapshots and invalid UTF-8 boundaries fail.
func NewResult(id string, d *Document, match Range) (Result, error) {
	if id == "" || d == nil || match.Start < 0 || match.End <= match.Start || match.End > len(d.text) || !boundary(d.text, match.Start) || !boundary(d.text, match.End) {
		return Result{}, fmt.Errorf("invalid search result range or identity")
	}
	// Walk only the visible excerpt on either side of the match.
	left := match.Start
	for n := 0; n < 36 && left > 0 && d.text[left-1] != '\n'; n++ {
		_, w := utf8.DecodeLastRuneInString(d.text[:left])
		left -= w
	}
	right := match.Start
	// A match starting on a line break still needs a visible first segment.
	for right < match.End && right-match.Start < 100 && d.text[right] == '\n' {
		right++
	}
	breaks := right - match.Start
	for n := breaks; n < 100 && right < len(d.text) && d.text[right] != '\n'; n++ {
		_, w := utf8.DecodeRuneInString(d.text[right:])
		right += w
	}
	prefix, suffix := "", ""
	if left > 0 && d.text[left-1] != '\n' {
		prefix = "…"
	}
	if right < len(d.text) && d.text[right] != '\n' {
		suffix = "…"
	}
	line, column := d.position(match.Start)
	snippet := prefix + d.text[left:right] + suffix
	sr := Range{len(prefix) + match.Start - left, len(prefix) + min(match.End, right) - left}
	if breaks > 0 {
		const marker = "↵"
		snippet = snippet[:sr.Start] + strings.Repeat(marker, breaks) + snippet[sr.Start+breaks:]
		sr.End += breaks * (len(marker) - 1)
	}
	return Result{id: id, document: d, match: match, snippet: snippet, snippetRange: sr,
		line: line, column: column}, nil
}
func boundary(s string, i int) bool { return i == len(s) || utf8.RuneStart(s[i]) }

// ID returns this hit's stable identity.
func (r Result) ID() string { return r.id }

// Document returns the original immutable source snapshot.
func (r Result) Document() *Document { return r.document }

// Match returns the exact full-source byte range.
func (r Result) Match() Range { return r.match }

// Position returns one-based logical line and Unicode scalar column.
func (r Result) Position() (line, column int) { return r.line, r.column }

// Snippet returns the prepared excerpt and its local highlight range. These
// coordinates decorate only the excerpt; use Match for full-source navigation.
func (r Result) Snippet() (string, Range) { return r.snippet, r.snippetRange }
