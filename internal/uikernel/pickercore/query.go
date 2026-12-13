package pickercore

import "github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"

// HighlightSpan describes one contiguous UTF-8 byte range [Start, End) within
// a matched text string.
type HighlightSpan = kernelbase.HighlightSpan

// Query holds a pre-parsed, canonically case-folded substring search query
// reusable across option filtering and highlight span generation. Its zero
// value represents an empty query.
type Query struct {
	inner kernelbase.FoldQuery
}

// QueryCache retains one compiled Query keyed by its raw search text so
// repeated frames with unchanged input reuse a single compiled matcher for both
// filtering and highlight spans. Call Clear when search closes or empties.
type QueryCache struct {
	raw      string
	compiled Query
	valid    bool
}

// Compile returns the compiled Query for raw, reusing the cached query when raw
// is unchanged. Empty or whitespace-only queries clear the cache and return the
// zero Query without heap allocations.
func (c *QueryCache) Compile(raw string) Query {
	if raw == "" {
		if c != nil && c.valid {
			c.Clear()
		}
		return Query{}
	}
	if c != nil && c.valid && c.raw == raw {
		return c.compiled
	}
	q := CompileQuery(raw)
	if c == nil {
		return q
	}
	if q.Empty() {
		c.Clear()
		return Query{}
	}
	c.raw = raw
	c.compiled = q
	c.valid = true
	return q
}

// Clear drops any cached raw text and compiled query tables.
func (c *QueryCache) Clear() {
	if c == nil {
		return
	}
	c.raw = ""
	c.compiled = Query{}
	c.valid = false
}

// CompileQuery trims surrounding whitespace and canonically case-folds raw
// into a reusable KMP substring query. Blank queries return the zero Query
// with zero allocations.
func CompileQuery(raw string) Query {
	return Query{inner: kernelbase.CompileFoldQuery(raw)}
}

// Empty reports whether q contains no searchable runes.
func (q Query) Empty() bool {
	return q.inner.Empty()
}

// Equal reports whether both queries match and highlight the same text.
func (q Query) Equal(other Query) bool {
	return q.inner.Equal(other.inner)
}

func (q Query) matchText(text string) bool {
	return q.inner.Match(text)
}

// MatchOption reports whether q matches opt across its ID, label, group,
// description, and optional meta fields using case-insensitive substring
// matching identical to space-joined field concatenation without allocating.
func (q Query) MatchOption(opt Option) bool {
	if q.inner.Empty() {
		return true
	}
	j := 0
	var matched bool
	if j, matched = q.inner.FeedString(j, opt.ID); matched {
		return true
	}
	if j, matched = q.inner.FeedRune(j, ' '); matched {
		return true
	}
	if j, matched = q.inner.FeedString(j, opt.Label); matched {
		return true
	}
	if j, matched = q.inner.FeedRune(j, ' '); matched {
		return true
	}
	if j, matched = q.inner.FeedString(j, opt.Group); matched {
		return true
	}
	if j, matched = q.inner.FeedRune(j, ' '); matched {
		return true
	}
	if j, matched = q.inner.FeedString(j, opt.Description); matched {
		return true
	}
	if opt.Meta != "" {
		if j, matched = q.inner.FeedRune(j, ' '); matched {
			return true
		}
		if _, matched = q.inner.FeedString(j, opt.Meta); matched {
			return true
		}
	}
	return false
}

// HighlightSpans partitions text into contiguous, non-overlapping UTF-8 byte
// spans marking all case-insensitive occurrences of q. Adjacent or overlapping
// matched ranges are coalesced. An empty text returns nil; an empty or
// non-matching query returns one unmatched span covering all of text. Results
// append into dst[:0] so callers can reuse backing storage.
func (q Query) HighlightSpans(text string, dst []HighlightSpan) []HighlightSpan {
	return q.inner.HighlightSpans(text, dst)
}

// FilterOptions returns the subset of unique catalog indices matching q in
// original catalog order. When q is empty, it returns unique directly without
// allocating.
func FilterOptions(catalog OptionCatalog, unique []int, q Query, scratch *IndexScratch) []int {
	if catalog == nil || len(unique) == 0 {
		return nil
	}
	if q.Empty() {
		return unique
	}
	var out []int
	if scratch != nil {
		out = scratch.filtered[:0]
	}
	for _, idx := range unique {
		if q.MatchOption(catalog.OptionAt(idx)) {
			out = append(out, idx)
		}
	}
	if scratch != nil {
		scratch.filtered = out
	}
	return out
}
