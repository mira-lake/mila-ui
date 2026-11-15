package markdown

import (
	"strings"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown/parser"
)

// FindState belongs to one retained Markdown view and window. Matching is literal,
// case-sensitive, non-overlapping, within rendered paragraphs or code chunks.
// Do not copy it after use. Query may change between builds.
type FindState struct {
	Query                   string
	targetBlock, targetLine int
	current, count, seen    int
	source, query           string
	extensions              parser.Extensions
	cache                   map[[2]int]findText
	reveal, applied         uint64
}
type findText struct {
	text   string
	ranges [][2]int
}

// Count returns the last build's visible-text match count.
func (f *FindState) Count() int { return f.count }

// Current returns the one-based current match, or zero without results.
func (f *FindState) Current() int {
	if f.count == 0 {
		return 0
	}
	return f.current + 1
}

// Move wraps through results and requests one layout-derived reveal.
func (f *FindState) Move(delta int) {
	if f.count > 0 {
		f.current = (f.current + delta%f.count + f.count) % f.count
		f.reveal++
	}
}
func (f *FindState) begin(source string, ext parser.Extensions) {
	if source != f.source || f.Query != f.query || ext != f.extensions {
		f.extensions = ext
		f.source, f.query = source, f.Query
		f.cache = make(map[[2]int]findText)
		f.current = 0
		f.count = 0
		f.reveal++
	}
	f.seen = 0
}
func (f *FindState) finish() {
	f.count = f.seen
	if f.count == 0 {
		f.current = 0
	}
	f.applied = f.reveal
}
func (f *FindState) text(el ui.Element, block, line int, text string, th Theme) {
	if f.Query == "" || text == "" {
		return
	}
	key := [2]int{block, line}
	cached, ok := f.cache[key]
	if !ok || cached.text != text {
		cached = findText{text: text}
		runeAt := 0
		for at := 0; at < len(text); {
			n := strings.Index(text[at:], f.Query)
			if n < 0 {
				break
			}
			a := at + n
			z := a + len(f.Query)
			if !strings.ContainsRune(text[a:z], '\uFFFC') {
				start := runeAt + utf8.RuneCountInString(text[at:a])
				end := start + utf8.RuneCountInString(text[a:z])
				cached.ranges = append(cached.ranges, [2]int{start, end})
			}
			runeAt += utf8.RuneCountInString(text[at:z])
			at = z
		}
		f.cache[key] = cached
	}

	hs := make([]ui.TextDecoration, 0, len(cached.ranges))
	for j, r := range cached.ranges {
		color := th.Link.Alpha(.18)
		if f.seen+j == f.current {
			color = th.Link.Alpha(.38)
		}
		hs = append(hs, ui.TextDecoration{Start: r[0], End: r[1], Color: color})
	}
	if len(hs) == 0 {
		return
	}
	// A custom transform or unsupported paragraph must not create phantom hits.
	if err := ui.DecorateText(el, hs); err != nil {
		return
	}
	if at := f.current - f.seen; at >= 0 && at < len(cached.ranges) {
		f.targetBlock, f.targetLine = block, line
		if f.applied != f.reveal {
			r := cached.ranges[at]
			_ = ui.RevealParagraphRange(el, ui.ParagraphRange{ID: el.ID(), Start: r[0], End: r[1]})
		}
	}
	f.seen += len(cached.ranges)
}

// FocusReading returns keyboard focus to the current hit's native paragraph.
// Without a hit it uses the first source-backed paragraph. Call during build.
func (f *FindState) FocusReading(view ui.Element) {
	p := ui.Local(view, stateKey{}, func() *viewState { return nil })
	if p == nil || *p == nil {
		return
	}
	st := *p
	for _, info := range st.elems {
		if f.count > 0 && f.source == st.doc.Source() && (info.block != f.targetBlock || info.line != f.targetLine) {
			continue
		}
		if el, _, ok := ui.TextParagraph(view, info.id); ok {
			_ = ui.FocusTextParagraph(el)
			return
		}
	}
}
