package searchresults

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

// Range is a nonempty half-open UTF-8 byte range in a Document's LF-normalized
// text. Boundaries must lie between Unicode scalars, never inside a rune.
type Range struct{ Start, End int }

// Document is an immutable source snapshot. Retain one per original object and
// version; a changed source requires a new Document and a new result batch.
type Document struct{ id, version, title, path, text string }

// NewDocument creates an immutable snapshot with LF line endings. It also
// collapses repeated CRs before an LF so passing Text to a native editor buffer
// cannot change the byte offsets. Identity and version must be nonempty.
func NewDocument(id, version, title, path, text string) *Document {
	if id == "" || version == "" || !utf8.ValidString(text) {
		return nil
	}
	if strings.Contains(text, "\r\n") {
		var normalized strings.Builder
		normalized.Grow(len(text))
		for {
			before, rest, found := strings.Cut(text, "\r\n")
			if !found {
				normalized.WriteString(before)
				break
			}
			normalized.WriteString(strings.TrimRight(before, "\r"))
			normalized.WriteByte('\n')
			text = rest
		}
		text = normalized.String()
	}
	return &Document{id, version, title, path, text}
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
	count := utf8.RuneCountInString(query)
	offsets := make([]int, 0, utf8.RuneCountInString(text)+1)
	for i := range text {
		offsets = append(offsets, i)
	}
	offsets = append(offsets, len(text))
	var out []Range
	for i := 0; i+count < len(offsets); {
		end := i + count
		if strings.EqualFold(text[offsets[i]:offsets[end]], query) {
			out = append(out, Range{offsets[i], offsets[end]})
			i = end
		} else {
			i++
		}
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
	start := strings.LastIndex(d.text[:match.Start], "\n") + 1
	end := len(d.text)
	if i := strings.IndexByte(d.text[match.Start:], '\n'); i >= 0 {
		end = match.Start + i
	}
	// Keep at most 36 preceding and 100 following scalars. Excerpt indices never
	// participate in source navigation.
	left := match.Start
	for n := 0; n < 36 && left > start; n++ {
		_, w := utf8.DecodeLastRuneInString(d.text[:left])
		left -= w
	}
	right := match.Start
	for n := 0; n < 100 && right < end; n++ {
		_, w := utf8.DecodeRuneInString(d.text[right:])
		right += w
	}
	prefix, suffix := "", ""
	if left > start {
		prefix = "…"
	}
	if right < end {
		suffix = "…"
	}
	snippet := prefix + d.text[left:right] + suffix
	sr := Range{len(prefix) + match.Start - left, len(prefix) + min(match.End, right) - left}
	return Result{id: id, document: d, match: match, snippet: snippet, snippetRange: sr,
		line: strings.Count(d.text[:match.Start], "\n") + 1, column: utf8.RuneCountInString(d.text[start:match.Start]) + 1}, nil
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
