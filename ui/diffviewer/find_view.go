package diffviewer

import (
	"context"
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
	whole    bool
	extra    string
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

// scan counts up to limit kept matches. For a regular expression it
// also returns the start of the requested match when that rank is reached.
func (m *findMatcher) scan(ctx context.Context, s *editor.Snapshot, start, end, limit int) (count, offset int) {
	keep := func(a, b int) bool {
		if m.whole {
			if a > start {
				r, _ := utf8.DecodeLastRuneInString(s.Slice(max(start, a-utf8.UTFMax), a))
				if findWordRune(r, m.extra) {
					return true
				}
			}
			if b < end {
				r, _ := utf8.DecodeRuneInString(s.Slice(b, min(end, b+utf8.UTFMax)))
				if findWordRune(r, m.extra) {
					return true
				}
			}
		}
		count++
		return count < limit
	}
	if m.re != nil {
		// Empty and non-word matches can precede the requested rank. Grow
		// the prefix only when filtering actually discarded a candidate.
		text := s.Slice(start, end)
		for skip, size := 0, min(limit, maxFindResults); ; {
			if ctx.Err() != nil {
				return 0, 0
			}
			matches := m.re.FindAllStringIndex(text, size)
			for _, loc := range matches[skip:] {
				if loc[0] != loc[1] && !keep(start+loc[0], start+loc[1]) {
					return count, start + loc[0]
				}
			}
			if len(matches) < size || size == maxFindResults {
				return count, 0
			}
			skip, size = size, min(size*2, maxFindResults)
		}
	}
	if end-start < len(m.literal) {
		return 0, 0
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
	return count, 0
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
	var inset float32
	var anchored bool
	var search peerSearch
	stop := func() {
		if search.cancel != nil {
			search.cancel()
			search.cancel = nil
		}
	}
	ui.OnCleanup(stop)
	ui.AfterFrame(func() {
		if !strip.Valid() || v.panels.stripID != strip.ID() || mounted[d] != v {
			return
		}
		if search.cancel != nil && (d.FitContent || scroll != d.ScrollY() || height != d.ViewportHeight() ||
			query != f.Query().Peek() || status != f.Status().Peek() || cursor != d.Cursor() || side != d.ActiveSide()) {
			stop()
		}
		if d.FitContent {
			// The outer scroller owns the view. Its content height is
			// not a viewport to carry over to a fixed-height revision.
			height, query = 0, ""
			return
		}
		previous, y, prevInset := height, scroll, inset
		inset = v.panels.findInset.Peek()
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
		if inset <= prevInset || height >= previous || height <= 0 || scroll != y || q == "" || !v.live() || d.Comparing() {
			return
		}
		n, current := f.Matches()
		if current < 0 || current >= n {
			return
		}
		reveal := func(top, bottom float64) {
			if bottom > top && top >= y && bottom <= y+previous && bottom > y+height && bottom-top <= height {
				d.SetScrollY(bottom - height)
				scroll = d.ScrollY()
			}
		}
		if anchored || d.Layout == editor.DiffUnified {
			reveal(v.rowBand(side, d.CursorPos().Line))
			return
		}
		var matcher findMatcher
		if !matcher.prepare(q, f.Regexp().Peek(), f.CaseSensitive().Peek()) {
			return
		}
		matcher.whole = f.WholeWord().Peek()
		if matcher.re == nil {
			reveal(v.visibleFindBand(f, &matcher, n, current, start, end))
			return
		}
		stop()
		search.start(v, f, matcher, current, func(side editor.DiffSide, line int) {
			if strip.Valid() && v.panels.stripID == strip.ID() && v.live() && !d.Comparing() &&
				d.ScrollY() == y && d.ViewportHeight() == height && d.Cursor() == pos && d.ActiveSide() == owner &&
				f.Query().Peek() == q && f.Status().Peek() == s {
				reveal(v.rowBand(side, line))
			}
		})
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

// shownEnd returns the next fold boundary. A run of hidden lines
// shares one row top even after a separator has partly expanded.
func (v *viewer) shownEnd(side editor.DiffSide, i, count int, y float64) int {
	if v.d.ExpandUnchanged {
		return count
	}
	for i < count {
		next := v.d.LineTop(side, i+1)
		if next == y {
			break
		}
		y = next
		i++
	}
	return i
}

// Matches counts the old side first, but exposes no peer selection.
// For literals keep the possible rows in the original viewport together.
func (v *viewer) visibleFindBand(f *editor.FindBar, matcher *findMatcher, total, current int, start, end float64) (float64, float64) {
	d := v.d
	type row struct {
		top, bottom float64
		first, last int
	}
	var rows []row
	seen := 0
	for side, buf := range []*editor.Buffer{d.Old, d.New} {
		side := editor.DiffSide(side)
		// Only the new side is restricted to the native selection. Its
		// extent is private, so use the known old-side ranks alone.
		if seen == total || side == editor.DiffNew && f.InSelection().Peek() {
			break
		}
		snapshot := buf.Snapshot()
		matcher.extra = ""
		if lang := buf.Language(); lang != nil {
			matcher.extra = lang.WordChars
		}
		count := snapshot.LineCount()
		i := sort.Search(count, func(i int) bool { return d.LineTop(side, i) >= start })
		for i < count && seen < total {
			y := d.LineTop(side, i)
			if y >= end {
				break
			}
			next := d.LineTop(side, i+1)
			if next == y {
				i += sort.Search(count-i, func(k int) bool { return d.LineTop(side, i+k) > y })
				continue
			}
			first := i
			i++
			from, to := snapshot.LineStart(first), snapshot.LineStart(i)
			n, _ := matcher.scan(context.Background(), &snapshot, from, to, total-seen)
			if n > 0 {
				_, z := v.rowBand(side, first)
				rows = append(rows, row{y, z, seen, seen + n - 1})
			}
			seen += n
		}
	}
	lo, hi := end, start
	for _, r := range rows {
		if r.first <= current && r.last+total-seen >= current {
			lo = min(lo, r.top)
			hi = max(hi, r.bottom)
		}
	}
	if lo >= hi {
		return 0, 0
	}
	return lo, hi
}
