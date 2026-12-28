package annotationcore

import (
	"crypto/sha256"
	"errors"
	"io"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
)

const (
	// MaxParagraphs is the maximum number of paragraphs permitted in a Document.
	MaxParagraphs = 512
	// MaxDocumentBytes is the maximum total UTF-8 text byte length permitted in a Document.
	MaxDocumentBytes = 256 << 10
	// MaxHeading is the maximum supported heading level (1–6; 0 denotes body prose).
	MaxHeading        = 6
	defaultFontSize   = float32(16)
	defaultLineHeight = float32(1.7)
)

// SpanSpec supplies one text run within a paragraph input. HasObject rejects
// inline non-text objects that cannot be addressed by rendered rune offsets.
type SpanSpec struct {
	Text      string
	HasObject bool
}

// ParagraphSpec supplies stable identity, heading level (0 or 1–6), and raw
// span texts when constructing an immutable Document.
type ParagraphSpec struct {
	ID      string
	Heading int
	Spans   []SpanSpec
}

// Paragraph holds the immutable text metadata for one prepared paragraph.
type Paragraph struct {
	ID          string
	Heading     int
	Text        string
	runeCount   int
	runeOffsets []int
	spanEnds    []int
}

func (p *Paragraph) sliceText(from, to int) string {
	if len(p.runeOffsets) == 0 {
		return p.Text[from:to]
	}
	return p.Text[p.runeOffsets[from]:p.runeOffsets[to]]
}

// Document is an immutable, prepared rich-text snapshot. Its identity includes
// paragraph IDs and exact text, so reusing a revision with different text
// cannot attach old notes to new content, while formatting changes alone do not
// invalidate textual annotation ranges.
type Document struct {
	id, revision string
	paragraphs   []Paragraph
	index        map[string]int
	fingerprint  [32]byte
}

// NewDocument snapshots paragraphs with unique IDs and valid UTF-8 text, bounded
// to 256 KiB and 512 paragraphs. ID and revision must be nonempty. Formatting
// changes alone do not invalidate textual annotation ranges.
func NewDocument(id, revision string, paragraphs []ParagraphSpec) (*Document, error) {
	if id == "" || revision == "" || len(paragraphs) == 0 || len(paragraphs) > MaxParagraphs {
		return nil, errors.New("annotation: document requires identity, revision and 1–512 paragraphs")
	}
	total := 0
	for _, p := range paragraphs {
		if p.ID == "" || p.Heading < 0 || p.Heading > MaxHeading {
			return nil, errors.New("annotation: paragraph identities must be unique and headings within 0–6")
		}
		for _, span := range p.Spans {
			if len(span.Text) > MaxDocumentBytes-total {
				return nil, errors.New("annotation: document text must be at most 256 KiB")
			}
			if span.HasObject || !utf8.ValidString(span.Text) {
				return nil, errors.New("annotation: paragraph spans must contain valid UTF-8 text without inline objects")
			}
			total += len(span.Text)
		}
	}
	d := &Document{
		id:         id,
		revision:   revision,
		paragraphs: make([]Paragraph, 0, len(paragraphs)),
		index:      make(map[string]int, len(paragraphs)),
	}
	hash := sha256.New()
	var numBuf [32]byte
	for i, p := range paragraphs {
		if _, exists := d.index[p.ID]; exists {
			return nil, errors.New("annotation: paragraph identities must be unique and headings within 0–6")
		}
		var text strings.Builder
		ends := make([]int, 0, len(p.Spans))
		runes := 0
		for _, span := range p.Spans {
			text.WriteString(span.Text)
			runes += utf8.RuneCountInString(span.Text)
			ends = append(ends, runes)
		}
		raw := text.String()
		writeLengthPrefixed(hash, numBuf[:0], p.ID)
		writeLengthPrefixed(hash, numBuf[:0], raw)

		var runeOffsets []int
		if len(raw) != runes {
			runeOffsets = make([]int, runes+1)
			idx := 0
			for byteOff := range raw {
				runeOffsets[idx] = byteOff
				idx++
			}
			runeOffsets[runes] = len(raw)
		}

		d.index[p.ID] = i
		d.paragraphs = append(d.paragraphs, Paragraph{
			ID:          p.ID,
			Heading:     p.Heading,
			Text:        raw,
			runeCount:   runes,
			runeOffsets: runeOffsets,
			spanEnds:    ends,
		})
	}
	copy(d.fingerprint[:], hash.Sum(nil))
	return d, nil
}

func writeLengthPrefixed(w io.Writer, scratch []byte, s string) {
	scratch = strconv.AppendInt(scratch[:0], int64(len(s)), 10)
	scratch = append(scratch, ':')
	_, _ = w.Write(scratch)
	_, _ = io.WriteString(w, s)
}

// ID returns the host's document identity, or empty for a nil document.
func (d *Document) ID() string {
	if d == nil {
		return ""
	}
	return d.id
}

// Revision returns the host's source version, or empty for a nil document.
func (d *Document) Revision() string {
	if d == nil {
		return ""
	}
	return d.revision
}

// ParagraphCount returns the number of prepared paragraphs, or zero for nil.
func (d *Document) ParagraphCount() int {
	if d == nil {
		return 0
	}
	return len(d.paragraphs)
}

// Paragraph returns the immutable metadata for paragraph index, or the zero
// Paragraph when out of bounds.
func (d *Document) Paragraph(index int) Paragraph {
	if d == nil || index < 0 || index >= len(d.paragraphs) {
		return Paragraph{}
	}
	return d.paragraphs[index]
}

// Same reports whether d and other share document identity, revision, and exact
// paragraph-text SHA-256 content anchor.
func (d *Document) Same(other *Document) bool {
	return d != nil && other != nil && d.id == other.id && d.revision == other.revision && d.fingerprint == other.fingerprint
}

// Position is a rune offset within one identified paragraph.
type Position struct {
	Paragraph string
	Offset    int
}

// Range selects text from Start inclusive to End exclusive. Paragraph order is
// the prepared document's order; source formatting contributes no extra offsets.
type Range struct {
	Start, End Position
}

type rangeWindow struct {
	first, last, start, end int
}

func (w rangeWindow) paragraph(i, length int) (int, int) {
	if i < w.first || i > w.last {
		return 0, 0
	}
	start, end := 0, length
	if i == w.first {
		start = w.start
	}
	if i == w.last {
		end = w.end
	}
	return start, end
}

func (d *Document) bounds(r Range) (rangeWindow, bool) {
	if d == nil {
		return rangeWindow{}, false
	}
	a, aok := d.index[r.Start.Paragraph]
	b, bok := d.index[r.End.Paragraph]
	valid := aok && bok && a <= b && r.Start.Offset >= 0 && r.End.Offset >= 0 &&
		r.Start.Offset <= d.paragraphs[a].runeCount && r.End.Offset <= d.paragraphs[b].runeCount &&
		(a != b || r.Start.Offset < r.End.Offset)
	return rangeWindow{first: a, last: b, start: r.Start.Offset, end: r.End.Offset}, valid
}

// validateNonBlank verifies that r is in bounds and covers at least one
// non-whitespace rune without allocating a quote string.
func (d *Document) validateNonBlank(r Range) error {
	window, ok := d.bounds(r)
	if !ok {
		return errors.New("annotation: invalid paragraph/rune range")
	}
	for i := window.first; i <= window.last; i++ {
		p := &d.paragraphs[i]
		start, end := window.paragraph(i, p.runeCount)
		if strings.TrimSpace(p.sliceText(start, end)) != "" {
			return nil
		}
	}
	return errors.New("annotation: select nonblank text")
}

// Quote returns the exact selected paragraph text, joined by two newlines across
// paragraphs. It rejects empty, whitespace-only and out-of-bounds selections.
func (d *Document) Quote(r Range) (string, error) {
	window, ok := d.bounds(r)
	if !ok {
		return "", errors.New("annotation: invalid paragraph/rune range")
	}
	if window.first == window.last {
		p := &d.paragraphs[window.first]
		quote := p.sliceText(window.start, window.end)
		if strings.TrimSpace(quote) == "" {
			return "", errors.New("annotation: select nonblank text")
		}
		return strings.Clone(quote), nil
	}
	var out strings.Builder
	hasNonBlank := false
	for i := window.first; i <= window.last; i++ {
		if i > window.first {
			out.WriteString("\n\n")
		}
		p := &d.paragraphs[i]
		start, end := window.paragraph(i, p.runeCount)
		seg := p.sliceText(start, end)
		if !hasNonBlank && strings.TrimSpace(seg) != "" {
			hasNonBlank = true
		}
		out.WriteString(seg)
	}
	if !hasNonBlank {
		return "", errors.New("annotation: select nonblank text")
	}
	return out.String(), nil
}

// SelectedSpan describes one native selected paragraph fragment mapped back to
// its paragraph identity for selection-to-range projection.
type SelectedSpan struct {
	ParagraphID string
	Found       bool
	Text        string
	Start, End  int
}

// ResolveSelection validates ordered native paragraph selections against d and
// projects them into a single document Range.
func (d *Document) ResolveSelection(parts []SelectedSpan) (Range, bool) {
	if d == nil || len(parts) == 0 {
		return Range{}, false
	}
	last := -1
	for i, part := range parts {
		if !part.Found {
			return Range{}, false
		}
		index, ok := d.index[part.ParagraphID]
		if !ok || index <= last || d.paragraphs[index].Text != part.Text {
			return Range{}, false
		}
		length := d.paragraphs[index].runeCount
		if part.Start < 0 || part.Start > part.End || part.End > length ||
			(i > 0 && part.Start != 0) || (i < len(parts)-1 && part.End != length) {
			return Range{}, false
		}
		if last >= 0 {
			for j := last + 1; j < index; j++ {
				if d.paragraphs[j].runeCount != 0 {
					return Range{}, false
				}
			}
		}
		last = index
	}
	firstIdx := 0
	for firstIdx < len(parts) && parts[firstIdx].Start == parts[firstIdx].End {
		firstIdx++
	}
	lastIdx := len(parts) - 1
	for lastIdx >= firstIdx && parts[lastIdx].Start == parts[lastIdx].End {
		lastIdx--
	}
	if firstIdx > lastIdx {
		return Range{}, false
	}
	firstPart, lastPart := parts[firstIdx], parts[lastIdx]
	return Range{
		Start: Position{Paragraph: firstPart.ParagraphID, Offset: firstPart.Start},
		End:   Position{Paragraph: lastPart.ParagraphID, Offset: lastPart.End},
	}, true
}

// NormalizeTypography resolves positive finite font size and line-height
// overrides, falling back to safe defaults for zero, negative, NaN, or Inf.
func NormalizeTypography(fontSize, lineHeight float32) (float32, float32) {
	return kernelbase.PosFiniteOrDefault32(fontSize, defaultFontSize),
		kernelbase.PosFiniteOrDefault32(lineHeight, defaultLineHeight)
}

// HeadingFontSize computes the scaled font size for heading level 1–6 relative
// to baseSize, returning baseSize unchanged when heading is zero.
func HeadingFontSize(baseSize float32, heading int) float32 {
	if heading > 0 {
		return baseSize + float32(7-heading)*2
	}
	return baseSize
}
