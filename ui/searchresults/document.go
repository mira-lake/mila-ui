package searchresults

import (
	"encoding/binary"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/egoist/mygo/ui/editor"
)

// Range is a nonempty half-open UTF-8 byte range in a Document's LF-normalized
// text. Boundaries must lie between Unicode scalars, never inside a rune.
type Range struct{ Start, End int }

// Document is an immutable source snapshot. Retain one per original object and
// version; a changed source requires a new Document and a new result batch.
type Document struct {
	id, version, title, path, text string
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

// NewDocument creates an immutable snapshot with native editor line endings.
// CRLF and lone CR become LF. Identity and version must be nonempty.
func NewDocument(id, version, title, path, text string) *Document {
	if id == "" || version == "" || !utf8.ValidString(text) {
		return nil
	}
	if strings.ContainsRune(text, '\r') {
		text = editor.NewBuffer(text).String()
	}
	return &Document{id: id, version: version, title: title, path: path, text: text, index: indexPositions(text)}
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
	if strings.TrimSpace(query) == "" || !utf8.ValidString(query) {
		return nil
	}
	// Advance a window with the query's scalar count. EqualFold can match
	// scalars of different UTF-8 widths, so byte length alone cannot delimit it.
	end := 0
	for range query {
		if end == len(text) {
			return nil
		}
		_, size := utf8.DecodeRuneInString(text[end:])
		end += size
	}
	var out []Range
	nextStart := 0
	for start := range text {
		if start >= nextStart && strings.EqualFold(text[start:end], query) {
			out = append(out, Range{start, end})
			nextStart = end
		}
		if end == len(text) {
			break
		}
		_, size := utf8.DecodeRuneInString(text[end:])
		end += size
	}
	return out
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
	for n := 0; n < 100 && right < len(d.text) && d.text[right] != '\n'; n++ {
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
