package textdiff

import (
	"fmt"
	"slices"
	"strings"

	"github.com/mira-lake/mila-ui/internal/uikernel/textdiffcore"
)

// Granularity chooses the units used to compare text.
type Granularity int

const (
	// Words compares non-CJK letter/number runs as words, keeps punctuation
	// and whitespace tokens distinct so trailing spaces do not invalidate
	// unchanged words or punctuation, and compares CJK by grapheme.
	Words Granularity = iota
	// Characters compares Unicode grapheme clusters, keeping emoji intact.
	Characters
)

// Kind describes a segment's relationship to the two source strings.
type Kind int

const (
	// Unchanged appears in both source strings.
	Unchanged Kind = iota
	// Deleted appears only in the original string.
	Deleted
	// Inserted appears only in the replacement string.
	Inserted
)

// Segment contains exact text and half-open rune offsets into both inputs.
// A deleted segment has an empty replacement range; an inserted segment has
// an empty original range. These are rune offsets, not UTF-8 bytes or UTF-16.
type Segment struct {
	Kind                               Kind
	Text                               string
	OldStart, OldEnd, NewStart, NewEnd int
}

// Comparison is an immutable plain-text snapshot, safe to share between views.
// Its zero value compares two empty strings. Construct outside the render loop.
type Comparison struct {
	original, replacement string
	segments              []Segment
	wsText                []string
	coarse                bool
}

// Compare creates a comparison without normalizing whitespace or line endings.
// It rejects invalid UTF-8, unknown granularity and inputs above 256 KiB each.
// Large changed regions use a coarse replacement with common edges preserved;
// Coarse reports that choice. Input strings are never truncated. Compute large
// comparisons off the UI thread and publish to the original document owner.
func Compare(original, replacement string, granularity Granularity) (*Comparison, error) {
	if granularity != Words && granularity != Characters {
		return nil, fmt.Errorf("textdiff: unknown granularity %d", granularity)
	}
	r, err := textdiffcore.Compare(original, replacement, granularity == Words)
	if err != nil {
		return nil, err
	}
	c := &Comparison{original: original, replacement: replacement, coarse: r.Coarse}
	if len(r.Segments) > 0 {
		raw := r.Segments
		if granularity == Words && !r.Coarse {
			refined := textdiffcore.RefineWordSegments(raw)
			raw = refined.Segments
			c.coarse = r.Coarse || refined.Coarse
		}
		c.segments = make([]Segment, len(raw))
		for i, s := range raw {
			c.segments[i] = Segment{Kind: Kind(s.Kind), Text: s.Text, OldStart: s.OldStart, OldEnd: s.OldEnd, NewStart: s.NewStart, NewEnd: s.NewEnd}
		}
		c.initWhitespaceDisplay()
	}
	return c, nil
}

func (c *Comparison) initWhitespaceDisplay() {
	for i, s := range c.segments {
		if s.Kind == Unchanged || !isWhitespaceOnly(s.Text) {
			continue
		}
		if c.wsText == nil {
			c.wsText = make([]string, len(c.segments))
		}
		c.wsText[i] = formatWhitespaceMarkers(s.Text, s.Kind)
	}
}

func (c *Comparison) whitespaceDisplay(i int) string {
	if c != nil && i >= 0 && i < len(c.wsText) && c.wsText[i] != "" {
		return c.wsText[i]
	}
	if c != nil && i >= 0 && i < len(c.segments) {
		return formatWhitespaceMarkers(c.segments[i].Text, c.segments[i].Kind)
	}
	return ""
}

// formatWhitespaceMarkers turns pure ASCII whitespace/line-break runs into
// visible symbols (· space, → tab, ⏎ line break). Inserted line breaks retain
// a real trailing LF so subsequent text wraps to the next line.
func formatWhitespaceMarkers(text string, kind Kind) string {
	var b strings.Builder
	b.Grow(len(text) * 4)
	for i := 0; i < len(text); {
		switch text[i] {
		case ' ':
			b.WriteRune('·')
			i++
		case '\t':
			b.WriteRune('→')
			i++
		case '\r':
			if i+1 < len(text) && text[i+1] == '\n' {
				i += 2
			} else {
				i++
			}
			b.WriteRune('⏎')
			if kind == Inserted {
				b.WriteByte('\n')
			}
		case '\n':
			i++
			b.WriteRune('⏎')
			if kind == Inserted {
				b.WriteByte('\n')
			}
		default:
			b.WriteByte(text[i])
			i++
		}
	}
	return b.String()
}

func isWhitespaceOnly(s string) bool {
	return strings.Trim(s, " \t\r\n") == ""
}

// Original returns the original input verbatim, including whitespace.
func (c *Comparison) Original() string { return c.original }

// Replacement returns the replacement input verbatim, including whitespace.
func (c *Comparison) Replacement() string { return c.replacement }

// Segments returns a detached, ordered copy of the comparison's segments.
func (c *Comparison) Segments() []Segment { return slices.Clone(c.segments) }

// Coarse reports whether the changed region exceeded the fine-comparison budget.
func (c *Comparison) Coarse() bool { return c.coarse }
