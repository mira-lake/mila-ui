package annotation

import (
	"crypto/sha256"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
)

// Paragraph supplies stable identity and native rich text. Spans contain only
// document text, without annotation numbers. Heading is zero or a level 1–6.
// The caller adapts its source format to paragraphs; offsets are rendered runes,
// never Markdown bytes or DOM UTF-16 offsets.
type Paragraph struct {
	ID      string
	Spans   []ui.Span
	Heading int
}

type paragraph struct {
	Paragraph
	text  string
	runes []rune
}

// Document is an immutable, prepared rich-text snapshot. Construct it outside
// rendering and retain it until text or presentation changes. Native span styles
// are preserved; its identity includes paragraph IDs and exact text, so reusing
// a revision with different text cannot attach old notes to new content.
type Document struct {
	id, revision string
	paragraphs   []paragraph
	index        map[string]int
	fingerprint  [32]byte
}

// NewDocument snapshots paragraphs with unique IDs and valid UTF-8 text, bounded
// to 256 KiB and 512 paragraphs. It copies span slices. ID and revision must be
// nonempty. Formatting changes alone do not invalidate textual annotation ranges.
func NewDocument(id, revision string, paragraphs []Paragraph) (*Document, error) {
	if id == "" || revision == "" || len(paragraphs) == 0 || len(paragraphs) > 512 {
		return nil, fmt.Errorf("annotation: document requires identity, revision and 1–512 paragraphs")
	}
	d := &Document{id: id, revision: revision, index: make(map[string]int)}
	hash, total := sha256.New(), 0
	for i, p := range paragraphs {
		if _, exists := d.index[p.ID]; p.ID == "" || exists || p.Heading < 0 || p.Heading > 6 {
			return nil, fmt.Errorf("annotation: paragraph identities must be unique and headings within 0–6")
		}
		p.Spans = append([]ui.Span(nil), p.Spans...)
		var text strings.Builder
		for _, span := range p.Spans {
			if !utf8.ValidString(span.Text) || span.ObjectWidth != 0 {
				return nil, fmt.Errorf("annotation: paragraph spans must contain valid UTF-8 text without inline objects")
			}
			total += len(span.Text)
			if total > 256<<10 {
				return nil, fmt.Errorf("annotation: document text must be at most 256 KiB")
			}
			text.WriteString(span.Text)
		}
		raw := text.String()
		fmt.Fprintf(hash, "%d:%s%d:%s", len(p.ID), p.ID, len(raw), raw)
		d.index[p.ID] = i
		d.paragraphs = append(d.paragraphs, paragraph{Paragraph: p, text: raw, runes: []rune(raw)})
	}
	copy(d.fingerprint[:], hash.Sum(nil))
	return d, nil
}

// ID returns the host's document identity.
func (d *Document) ID() string { return d.id }

// Revision returns the host's source version.
func (d *Document) Revision() string { return d.revision }

// Position is a rune offset within one identified paragraph.
type Position struct {
	Paragraph string
	Offset    int
}

// Range selects text from Start inclusive to End exclusive. Paragraph order is
// the prepared document's order; source formatting contributes no extra offsets.
type Range struct{ Start, End Position }

func (d *Document) bounds(r Range) (int, int, bool) {
	if d == nil {
		return 0, 0, false
	}
	a, aok := d.index[r.Start.Paragraph]
	b, bok := d.index[r.End.Paragraph]
	valid := aok && bok && a <= b && r.Start.Offset >= 0 && r.End.Offset >= 0 &&
		r.Start.Offset <= len(d.paragraphs[a].runes) && r.End.Offset <= len(d.paragraphs[b].runes) &&
		(a != b || r.Start.Offset < r.End.Offset)
	return a, b, valid
}

// Quote returns the exact selected paragraph text, joined by two newlines across
// paragraphs. It rejects empty, whitespace-only and out-of-bounds selections.
func (d *Document) Quote(r Range) (string, error) {
	a, b, ok := d.bounds(r)
	if !ok {
		return "", fmt.Errorf("annotation: invalid paragraph/rune range")
	}
	parts := make([]string, 0, b-a+1)
	for i := a; i <= b; i++ {
		start, end := 0, len(d.paragraphs[i].runes)
		if i == a {
			start = r.Start.Offset
		}
		if i == b {
			end = r.End.Offset
		}
		parts = append(parts, string(d.paragraphs[i].runes[start:end]))
	}
	quote := strings.Join(parts, "\n\n")
	if strings.TrimSpace(quote) == "" {
		return "", fmt.Errorf("annotation: select nonblank text")
	}
	return quote, nil
}

func (d *Document) same(other *Document) bool {
	return d != nil && other != nil && d.id == other.id && d.revision == other.revision && d.fingerprint == other.fingerprint
}
