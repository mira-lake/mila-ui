package annotation

import (
	"errors"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/annotationcore"
)

// Paragraph supplies stable identity and native rich text. Spans contain only
// document text, without annotation numbers. Heading is zero or a level 1–6.
// The caller adapts its source format to paragraphs; offsets are rendered runes,
// never Markdown bytes or DOM UTF-16 offsets.
type Paragraph struct {
	// ID uniquely identifies the paragraph within a Document.
	ID string
	// Spans holds the native rich-text spans rendered for this paragraph.
	Spans []ui.Span
	// Heading sets the optional heading level (1 through 6); zero renders body prose.
	Heading int
}

// Document is an immutable, prepared rich-text snapshot. Construct it outside
// rendering and retain it until text or presentation changes. Native span styles
// are preserved; its identity includes paragraph IDs and exact text, so reusing
// a revision with different text cannot attach old notes to new content.
type Document struct {
	core  *annotationcore.Document
	spans [][]ui.Span
}

// DocumentValue accepts a static *Document or a reactive reader returning the
// active *Document.
type DocumentValue interface {
	*Document | func() *Document
}

func docReader[D DocumentValue](doc D) func() *Document {
	switch v := any(doc).(type) {
	case *Document:
		return func() *Document { return v }
	case func() *Document:
		if v == nil {
			return func() *Document { return nil }
		}
		return v
	default:
		return func() *Document { return nil }
	}
}

// NewDocument snapshots paragraphs with unique IDs and valid UTF-8 text, bounded
// to 256 KiB and 512 paragraphs. It copies span slices. ID and revision must be
// nonempty. Formatting changes alone do not invalidate textual annotation ranges.
func NewDocument(id, revision string, paragraphs []Paragraph) (*Document, error) {
	if id == "" || revision == "" || len(paragraphs) == 0 || len(paragraphs) > annotationcore.MaxParagraphs {
		return nil, errors.New("annotation: document requires identity, revision and 1–512 paragraphs")
	}
	totalBytes := 0
	totalSpans := 0
	for _, p := range paragraphs {
		if p.ID == "" || p.Heading < 0 || p.Heading > annotationcore.MaxHeading {
			return nil, errors.New("annotation: paragraph identities must be unique and headings within 0–6")
		}
		for _, span := range p.Spans {
			if span.ObjectWidth != 0 || !utf8.ValidString(span.Text) {
				return nil, errors.New("annotation: paragraph spans must contain valid UTF-8 text without inline objects")
			}
			if span.Text == "" {
				continue
			}
			totalBytes += len(span.Text)
			if totalBytes > annotationcore.MaxDocumentBytes {
				return nil, errors.New("annotation: document text must be at most 256 KiB")
			}
			totalSpans++
		}
	}
	specs := make([]annotationcore.ParagraphSpec, len(paragraphs))
	spanSpecs := make([]annotationcore.SpanSpec, 0, totalSpans)
	spanBuf := make([]ui.Span, 0, totalSpans)
	spans := make([][]ui.Span, len(paragraphs))
	for i, p := range paragraphs {
		start := len(spanSpecs)
		for _, span := range p.Spans {
			if span.Text == "" {
				continue
			}
			spanSpecs = append(spanSpecs, annotationcore.SpanSpec{Text: span.Text})
			spanBuf = append(spanBuf, span)
		}
		end := len(spanSpecs)
		specs[i] = annotationcore.ParagraphSpec{
			ID:      p.ID,
			Heading: p.Heading,
			Spans:   spanSpecs[start:end:end],
		}
		if end > start {
			spans[i] = spanBuf[start:end:end]
		}
	}
	core, err := annotationcore.NewDocument(id, revision, specs)
	if err != nil {
		return nil, err
	}
	return &Document{core: core, spans: spans}, nil
}

func (d *Document) valid() bool {
	return d != nil && d.core != nil
}

func (d *Document) coreDoc() *annotationcore.Document {
	if d == nil {
		return nil
	}
	return d.core
}

// ID returns the host's document identity.
func (d *Document) ID() string { return d.coreDoc().ID() }

// Revision returns the host's source version.
func (d *Document) Revision() string { return d.coreDoc().Revision() }

// Position is a rune offset within one identified paragraph.
type Position struct {
	// Paragraph is the stable Paragraph.ID containing this offset.
	Paragraph string
	// Offset is the 0-based rendered rune offset within Paragraph.
	Offset int
}

// Range selects text from Start inclusive to End exclusive. Paragraph order is
// the prepared document's order; source formatting contributes no extra offsets.
type Range struct {
	// Start is the inclusive beginning Position of the selected text.
	Start Position
	// End is the exclusive ending Position of the selected text.
	End Position
}

func toCoreRange(r Range) annotationcore.Range {
	return annotationcore.Range{
		Start: annotationcore.Position(r.Start),
		End:   annotationcore.Position(r.End),
	}
}

func fromCoreRange(r annotationcore.Range) Range {
	return Range{
		Start: Position(r.Start),
		End:   Position(r.End),
	}
}

// Quote returns the exact selected paragraph text, joined by two newlines across
// paragraphs. It rejects empty, whitespace-only and out-of-bounds selections.
func (d *Document) Quote(r Range) (string, error) {
	return d.coreDoc().Quote(toCoreRange(r))
}

func (d *Document) same(other *Document) bool {
	return d.coreDoc().Same(other.coreDoc())
}
