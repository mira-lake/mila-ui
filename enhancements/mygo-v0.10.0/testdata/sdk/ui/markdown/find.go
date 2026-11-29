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
	MatchColor              ui.Color
	CurrentColor            ui.Color
	targetBlock, targetLine int
	current, count, seen    int
	source, query           string
	extensions              parser.Extensions
	cache                   map[[2]int]*findText
	reveal, applied         uint64
}
type findText struct {
	text        string
	ranges      [][2]int
	decorations []ui.TextDecoration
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
		f.cache = make(map[[2]int]*findText)
		f.current = 0
		f.count = 0
		f.reveal++
	}
	f.seen = 0
}

// findPass and its paragraph references exist only during one native build.
// The view clears its temporary pass pointer before returning; FindState stores
// only text, ranges and reusable decoration values across builds.
type findPass struct {
	state *FindState
	first findRecord
}
type findRecord struct {
	element     ui.Element
	block, line int
	text        *findText
}

func (f *FindState) index(block, line int, text string) *findText {
	key := [2]int{block, line}
	cached, ok := f.cache[key]
	if !ok || cached.text != text {
		cached = &findText{text: text}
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
		cached.decorations = make([]ui.TextDecoration, len(cached.ranges))
		f.cache[key] = cached
	}

	return cached
}

func (r findRecord) decorate(current int, th Theme, matchColor, currentColor ui.Color) bool {
	if matchColor == (ui.Color{}) {
		matchColor = th.Link.Alpha(.18)
	}
	if currentColor == (ui.Color{}) {
		currentColor = th.Link.Alpha(.38)
	}
	for j, hit := range r.text.ranges {
		color := matchColor
		if j == current {
			color = currentColor
		}
		r.text.decorations[j] = ui.TextDecoration{Start: hit[0], End: hit[1], Color: color}
	}
	// Native copies the values for this build, so cache storage can be reused.
	return ui.DecorateText(r.element, r.text.decorations) == nil
}

func (f *FindState) selectRecord(r findRecord, at int) {
	f.targetBlock, f.targetLine = r.block, r.line
	if f.applied != f.reveal {
		hit := r.text.ranges[at]
		_ = ui.RevealParagraphRange(r.element, ui.ParagraphRange{ID: r.element.ID(), Start: hit[0], End: hit[1]})
	}
}

func (p *findPass) text(el ui.Element, block, line int, text string, th Theme) {
	f := p.state
	if f.Query == "" || text == "" {
		return
	}
	cached := f.index(block, line, text)
	if len(cached.ranges) == 0 {
		return
	}
	record := findRecord{element: el, block: block, line: line, text: cached}
	at := f.current - f.seen
	// A custom transform or unsupported paragraph must not create phantom hits.
	if !record.decorate(at, th, f.MatchColor, f.CurrentColor) {
		return
	}
	if f.seen == 0 {
		p.first = record
	}
	if at >= 0 && at < len(cached.ranges) {
		f.selectRecord(record, at)
	}
	f.seen += len(cached.ranges)
}

func (p *findPass) finish(th Theme) {
	f := p.state
	f.count = f.seen
	if f.count == 0 {
		f.current = 0
	} else if f.current >= f.count {
		// The selected record disappeared. Reset to the first remaining hit and
		// repair its decoration and target in this build, without a redraw loop.
		f.current = 0
		f.reveal++
		if p.first.decorate(0, th, f.MatchColor, f.CurrentColor) {
			f.selectRecord(p.first, 0)
		}
	}
	f.applied = f.reveal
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
		if f.count > 0 && f.source == st.reveal.src && (info.block != f.targetBlock || info.line != f.targetLine) {
			continue
		}
		if el, _, ok := ui.TextParagraph(view, info.id); ok {
			_ = ui.FocusTextParagraph(el)
			return
		}
	}
}
