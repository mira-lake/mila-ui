package diffviewer

import (
	"regexp"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
)

// Match the native cap for unfiltered regular expression results. Empty
// matches and failed word boundaries can precede the first kept result.
const maxFindResults = 100000

type findMatcher struct {
	caseSens bool
	re       *regexp.Regexp
	literal  string
	fallback []int
}

func (m *findMatcher) prepare(query string, regex, caseSens bool) bool {
	m.caseSens = caseSens
	if regex || !caseSens && !kernelbase.IsASCII(query) {
		pattern := query
		if !regex {
			pattern = regexp.QuoteMeta(query)
		}
		if !caseSens {
			pattern = "(?i)" + pattern
		}
		if regex {
			pattern = "(?m)" + pattern
		}
		m.re, _ = regexp.Compile(pattern)
		return m.re != nil
	}

	// Carry the matched prefix across rope chunks, even when a literal
	// spans more than two chunks. No line-sized copy or folded buffer.
	m.literal = query
	if !caseSens {
		m.literal = strings.ToLower(query)
	}
	m.fallback = make([]int, len(query))
	for i, n := 1, 0; i < len(query); i++ {
		n = m.advance(n, m.literal[i])
		m.fallback[i] = n
	}
	return true
}

func (m *findMatcher) advance(n int, b byte) int {
	if !m.caseSens && 'A' <= b && b <= 'Z' {
		b += 'a' - 'A'
	}
	for n > 0 && m.literal[n] != b {
		n = m.fallback[n-1]
	}
	if m.literal[n] == b {
		n++
	}
	return n
}

func findWordRune(r rune, extra string) bool {
	return r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r) || strings.ContainsRune(extra, r)
}

func (m *findMatcher) countLine(s *editor.Snapshot, line int, whole bool, extra string, limit int) int {
	start, end := s.LineStart(line), s.LineEnd(line)
	count := 0
	keep := func(a, b int) bool {
		if whole {
			if a > start {
				r, _ := utf8.DecodeLastRuneInString(s.Slice(max(start, a-utf8.UTFMax), a))
				if findWordRune(r, extra) {
					return true
				}
			}
			if b < end {
				r, _ := utf8.DecodeRuneInString(s.Slice(b, min(end, b+utf8.UTFMax)))
				if findWordRune(r, extra) {
					return true
				}
			}
		}
		count++
		return count < limit
	}
	if m.re != nil {
		for _, loc := range m.re.FindAllStringIndex(s.Slice(start, end), maxFindResults) {
			if loc[0] != loc[1] && !keep(start+loc[0], start+loc[1]) {
				break
			}
		}
		return count
	}
	if end-start < len(m.literal) {
		return 0
	}
	at, n := start, 0
	s.Chunks(start, end, func(chunk string) bool {
		for i := 0; i < len(chunk); i++ {
			n = m.advance(n, chunk[i])
			if n == len(m.literal) {
				b := at + i + 1
				if !keep(b-n, b) {
					return false
				}
				n = 0
			}
		}
		at += len(chunk)
		return true
	})
	return count
}

// The native search reveals a match on selection, but a taller toolbar
// can subsequently shrink the viewport without changing the selection.
// Keep the current line only when it was visible before that change.
func (v *viewer) keepFindLine(strip ui.Element, f *editor.FindBar) {
	d := v.d
	height, scroll := d.ViewportHeight(), d.ScrollY()
	cursor, side := d.Cursor(), d.ActiveSide()
	var query, status string
	var start, end float64
	var anchored bool
	ui.AfterFrame(func() {
		if !strip.Valid() || v.panels.stripID != strip.ID() || mounted[d] != v {
			return
		}
		if d.FitContent {
			// The outer scroller owns the view. Its content height is
			// not a viewport to carry over to a fixed-height revision.
			height, query = 0, ""
			return
		}
		previous, y := height, scroll
		height, scroll = d.ViewportHeight(), d.ScrollY()
		// A change of selection in the keyboard side is observable. A
		// match in its peer need not move that caret at all.
		q, s := f.Query().Peek(), f.Status().Peek()
		pos, owner := d.Cursor(), d.ActiveSide()
		if s != status || q != query {
			anchored = owner == side && pos != cursor
			// Remember where the selection was made. A manual scroll
			// can later bring a different occurrence into the same row.
			start, end = scroll, scroll+max(height, previous)
		} else if pos != cursor || owner != side {
			anchored = false
		}
		cursor, side, query, status = pos, owner, q, s
		if height >= previous || height <= 0 || scroll != y || q == "" || !v.live() || d.Comparing() {
			return
		}
		n, current := f.Matches()
		if current < 0 || current >= n {
			return
		}
		var top, bottom float64
		if anchored || d.Layout == editor.DiffUnified {
			top, bottom = v.rowBand(side, d.CursorPos().Line)
		} else {
			top, bottom = v.visibleFindBand(f, q, n, current, start, end)
		}
		if top >= y && bottom <= y+previous && bottom > y+height && bottom-top <= height {
			d.SetScrollY(bottom - height)
			scroll = d.ScrollY()
		}
	})
}

func (v *viewer) rowBand(side editor.DiffSide, line int) (float64, float64) {
	d := v.d
	y := d.LineTop(side, line)
	if d.Wrap {
		return y, d.LineTop(side, line+1)
	}
	return y, y + float64(v.panelLineHeight())
}

// Matches counts the old side first, but exposes no peer selection.
// Limit the possible rows by that rank within the previously visible
// lines. Keep them together when unseen matches leave the rank ambiguous.
// Walk only the viewport, skipping folded runs even in very large files.
func (v *viewer) visibleFindBand(f *editor.FindBar, query string, total, current int, start, end float64) (float64, float64) {
	var matcher findMatcher
	if !matcher.prepare(query, f.Regexp().Peek(), f.CaseSensitive().Peek()) {
		return 0, 0
	}
	wholeWord := f.WholeWord().Peek()
	d := v.d
	type row struct {
		top, bottom float64
		first, last int
	}
	var rows []row
	var seen int
	for side, buf := range []*editor.Buffer{d.Old, d.New} {
		side := editor.DiffSide(side)
		// Only the new side is restricted to the native selection. Its
		// extent is private, so use the known old-side ranks alone.
		if seen == total || side == editor.DiffNew && f.InSelection().Peek() {
			break
		}
		snapshot := buf.Snapshot()
		extra := ""
		if lang := buf.Language(); lang != nil {
			extra = lang.WordChars
		}
		count := snapshot.LineCount()
		i := sort.Search(count, func(i int) bool { return d.LineTop(side, i) >= start })
		for i < count && seen < total {
			y := d.LineTop(side, i)
			if y >= end {
				break
			}
			if d.LineTop(side, i+1) == y {
				i += sort.Search(count-i, func(k int) bool { return d.LineTop(side, i+k) > y })
				continue
			}
			n := matcher.countLine(&snapshot, i, wholeWord, extra, total-seen)
			if n > 0 {
				_, z := v.rowBand(side, i)
				rows = append(rows, row{y, z, seen, seen + n - 1})
				seen += n
			}
			i++
		}
	}
	lo, hi := end, start
	for _, r := range rows {
		if r.first > current || r.last+total-seen < current {
			continue
		}
		lo = min(lo, r.top)
		hi = max(hi, r.bottom)
	}
	return lo, hi
}
