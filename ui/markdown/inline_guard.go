package markdown

import (
	"strings"

	"github.com/egoist/mygo/ui/markdown/parser"
)

const (
	maxInlineNestingDepth = 64
	// Inlines visits its internal tree recursively before returning the
	// flat nodes. Bound that separate operation even on malformed input.
	maxProbeMarkers = 16 * 1024
)

// A bracket link deactivates its enclosing link openers. An autolink
// can add one more level but contains only text. Every other level costs
// at least one emphasis marker or image opener, even in a healed tail.
func inlineDepthBound(s string) int {
	return 2 + strings.Count(s, "*") + strings.Count(s, "_") + strings.Count(s, "~") + strings.Count(s, "![")
}

// Independent words cannot share a delimiter. Recognize only isolated,
// symmetric runs around plain words, with no syntax that can hide one
// side. This keeps long rows of labels and URLs off the recursive path.
func independentWords(s string) bool {
	const space = " \t\r\n"
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch c {
		case '\\', '`', '<', '$':
			return false
		case '!':
			if i+1 < len(s) && s[i+1] == '[' {
				return false
			}
		case '*', '_', '~':
			if c == '_' && i > 0 && i+1 < len(s) && isASCIIAlnum(s[i-1]) && isASCIIAlnum(s[i+1]) {
				continue
			}
			if i > 0 && strings.IndexByte(space, s[i-1]) < 0 {
				return false
			}
			start := i
			i++
			if i < len(s) && s[i] == c {
				i++
			}
			markers := s[start:i]
			if i == len(s) || !isASCIIAlnum(s[i]) {
				return false
			}
			for i < len(s) && isASCIIAlnum(s[i]) {
				i++
			}
			if !strings.HasPrefix(s[i:], markers) {
				return false
			}
			i += len(markers)
			if i < len(s) && strings.IndexByte(space, s[i]) < 0 {
				return false
			}
		}
	}
	return true
}

// A single code span between plain text runs has no inline children.
// Exclude its payload from the emergency budget even on very long lines.
func plainCodeSpan(s string) bool {
	left, rest, ok := strings.Cut(s, "`")
	if !ok {
		return false
	}
	for i := 0; i < len(left); i++ {
		if left[i] != ' ' && !isASCIIAlnum(left[i]) {
			return false
		}
	}
	code, right, ok := strings.Cut(rest, "`")
	return ok && code != "" && !strings.ContainsAny(code, "\r\n") && !strings.ContainsAny(right, "`_*~[")
}

// Check both interpretations before publishing the source. In particular,
// the final block may gain containers from streaming completion, and a
// reference appended later may change a much earlier block.
func (st *State) guardDepth(source string) string {
	for pass := 0; inlineDepthBound(source) > maxInlineNestingDepth; pass++ {
		if independentWords(source) {
			break
		}
		doc := st.parsePrefix(&st.beforeBreaks, source)
		edits := inlineEdits{source: source}
		for _, stream := range [...]bool{false, true} {
			doc.SetStreaming(stream)
			for i := 1; i < doc.Len(); i++ {
				b := doc.Block(i)
				// Until the separator row arrives, a table header can
				// be a single paragraph rather than independent cells.
				if b.Kind == parser.TableRow && b.Header && inlineDepthBound(source[b.Start:b.End]) > maxInlineNestingDepth {
					st.revealWhole = true
				}
				if b.Kind != parser.Paragraph && b.Kind != parser.Heading && b.Kind != parser.TableCell {
					continue
				}
				text := source[b.Start:b.End]
				bound := inlineDepthBound(text)
				if bound <= maxInlineNestingDepth || independentWords(text) {
					continue
				}
				// Native pacing can present arbitrary prefixes of a checked
				// block. Only publish complete snapshots of dense blocks.
				st.revealWhole = true
				if bound > maxProbeMarkers {
					if !plainCodeSpan(text) {
						edits.literal(b.Start, b.End)
					}
					continue
				}
				if edits.limit(doc.Inlines(i)) && pass > 0 {
					// Removing an opener can pair previously literal markers.
					// Do not repeatedly chase new pairings in the same block.
					edits.literal(b.Start, b.End)
				}
			}
		}
		doc.SetStreaming(false)
		if edits.escape == nil {
			break
		}
		source = edits.apply()
	}
	return source
}

type inlineEdits struct {
	source string
	escape []bool
}

// All container kinds enter through this one stack. Next is the first
// sibling after a subtree, so stepping over an end releases a level.
func (e *inlineEdits) limit(nodes []parser.Inline) bool {
	var stack [maxInlineNestingDepth]int
	depth := 0
	exceeded := false
	for i, n := range nodes {
		// A pending label may be hidden during healing, leaving its
		// enclosing formatting node empty. It still consumes a level.
		if n.Next <= i+1 {
			switch n.Kind {
			case parser.Emphasis, parser.Strong, parser.Strikethrough, parser.Link, parser.Image:
			default:
				continue
			}
		}
		for depth > 0 && nodes[stack[depth-1]].Next <= i {
			depth--
		}
		if depth < len(stack) {
			stack[depth] = i
			depth++
			continue
		}
		exceeded = true
		// An implicit URL has no delimiter to escape. Release its parent.
		if n.Auto {
			n = nodes[stack[depth-1]]
		}
		end := n.Start + 1
		if n.Kind == parser.Image || n.Kind == parser.Strong || n.Kind == parser.Strikethrough && strings.HasPrefix(e.source[n.Start:], "~~") {
			end++
		}
		e.literal(n.Start, min(end, n.End))
	}
	return exceeded
}

func (e *inlineEdits) literal(start, end int) {
	if e.escape == nil {
		e.escape = make([]bool, len(e.source))
	}
	for i := start; i < end; i++ {
		switch e.source[i] {
		case '*', '_', '~', '[':
			e.escape[i] = true
		}
	}
}

// Character references render as the original punctuation but remove
// the marker itself from subsequent parsing, regardless of adjacent escapes.
func (e *inlineEdits) apply() string {
	var out strings.Builder
	out.Grow(len(e.source))
	pos := 0
	for i, escape := range e.escape {
		if !escape {
			continue
		}
		out.WriteString(e.source[pos:i])
		switch e.source[i] {
		case '*':
			out.WriteString("&#42;")
		case '_':
			out.WriteString("&#95;")
		case '~':
			out.WriteString("&#126;")
		case '[':
			out.WriteString("&#91;")
		}
		pos = i + 1
	}
	out.WriteString(e.source[pos:])
	return out.String()
}
