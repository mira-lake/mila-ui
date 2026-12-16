package textdiff

import (
	"fmt"
	"slices"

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
	// Kind reports whether this segment is Unchanged, Deleted, or Inserted.
	Kind Kind
	// Text is the exact verbatim substring belonging to this segment.
	Text string
	// OldStart is the inclusive 0-based rune offset in the original string.
	OldStart int
	// OldEnd is the exclusive 0-based rune offset in the original string.
	OldEnd int
	// NewStart is the inclusive 0-based rune offset in the replacement string.
	NewStart int
	// NewEnd is the exclusive 0-based rune offset in the replacement string.
	NewEnd int
}

// Comparison is an immutable plain-text snapshot, safe to share between views.
// Its zero value compares two empty strings. Construct outside the render loop.
type Comparison struct {
	original, replacement string
	segments              []Segment
	coreSegs              []textdiffcore.Segment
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
		c.coreSegs = raw
		c.segments = make([]Segment, len(raw))
		for i, s := range raw {
			c.segments[i] = Segment{Kind: Kind(s.Kind), Text: s.Text, OldStart: s.OldStart, OldEnd: s.OldEnd, NewStart: s.NewStart, NewEnd: s.NewEnd}
		}
	}
	return c, nil
}

// Original returns the original input verbatim, including whitespace.
func (c *Comparison) Original() string { return c.original }

// Replacement returns the replacement input verbatim, including whitespace.
func (c *Comparison) Replacement() string { return c.replacement }

// Segments returns a detached, ordered copy of the comparison's segments.
func (c *Comparison) Segments() []Segment { return slices.Clone(c.segments) }

// Coarse reports whether the changed region exceeded the fine-comparison budget.
func (c *Comparison) Coarse() bool { return c.coarse }
