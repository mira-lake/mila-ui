package diffviewer

import (
	"regexp"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

const maxFindScanBytes = 256 * 1024

type findMatcher struct {
	query    string
	regex    bool
	caseSens bool
	re       *regexp.Regexp
	ready    bool
	invalid  bool
}

func (m *findMatcher) prepare(query string, regex, caseSens bool) bool {
	if m.ready && m.query == query && m.regex == regex && m.caseSens == caseSens {
		return !m.invalid
	}
	*m = findMatcher{query: query, regex: regex, caseSens: caseSens, ready: true}
	if query == "" {
		m.invalid = true
		return false
	}
	if !regex && caseSens {
		return true
	}
	pattern := query
	if !regex {
		pattern = regexp.QuoteMeta(pattern)
	}
	if !caseSens {
		pattern = "(?i)" + pattern
	}
	if regex {
		pattern = "(?m)" + pattern
	}
	re, err := regexp.Compile(pattern)
	if err != nil {
		m.invalid = true
		return false
	}
	m.re = re
	return true
}

func (m *findMatcher) countLine(line string, wholeWord bool, limit int) int {
	n := 0
	for at := 0; at <= len(line) && n < limit; {
		var a, b int
		if m.re == nil {
			i := strings.Index(line[at:], m.query)
			if i < 0 {
				break
			}
			a, b = at+i, at+i+len(m.query)
		} else {
			loc := m.re.FindStringIndex(line[at:])
			if loc == nil {
				break
			}
			a, b = at+loc[0], at+loc[1]
			if a == b {
				if b >= len(line) {
					break
				}
				_, sz := utf8.DecodeRuneInString(line[b:])
				at = b + max(1, sz)
				continue
			}
		}
		if !wholeWord || isFindWholeWord(line, a, b) {
			n++
		}
		at = b
	}
	return n
}

func isFindWholeWord(line string, a, b int) bool {
	if a > 0 {
		if r, _ := utf8.DecodeLastRuneInString(line[:a]); r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r) {
			return false
		}
	}
	if b < len(line) {
		if r, _ := utf8.DecodeRuneInString(line[b:]); r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r) {
			return false
		}
	}
	return true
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
	var matcher findMatcher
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
			top, bottom = v.visibleFindBand(&matcher, f, n, current, start, end)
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
func (v *viewer) visibleFindBand(matcher *findMatcher, f *editor.FindBar, total, current int, start, end float64) (float64, float64) {
	if f.InSelection().Peek() || !matcher.prepare(f.Query().Peek(), f.Regexp().Peek(), f.CaseSensitive().Peek()) {
		return 0, 0
	}
	wholeWord := f.WholeWord().Peek()
	d := v.d
	type row struct {
		top, bottom float64
		first, last int
	}
	var rows []row
	var seen, scanned int
	for side, buf := range []*editor.Buffer{d.Old, d.New} {
		side := editor.DiffSide(side)
		count := buf.LineCount()
		i := sort.Search(count, func(i int) bool { return d.LineTop(side, i) >= start })
		for i < count {
			y := d.LineTop(side, i)
			if y >= end {
				break
			}
			if d.LineTop(side, i+1) == y {
				i += sort.Search(count-i, func(k int) bool { return d.LineTop(side, i+k) > y })
				continue
			}
			line := buf.Line(i)
			scanned += len(line)
			if scanned > maxFindScanBytes {
				return 0, 0
			}
			n := matcher.countLine(line, wholeWord, total+1-seen)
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
		if seen <= total && (r.first > current || r.last+total-seen < current) {
			continue
		}
		lo = min(lo, r.top)
		hi = max(hi, r.bottom)
	}
	return lo, hi
}
