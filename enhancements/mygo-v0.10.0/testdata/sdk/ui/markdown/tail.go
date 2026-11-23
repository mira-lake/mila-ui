package markdown

import (
	"github.com/go-text/typesetting/segmenter"
	"strings"
	"time"
	"unicode/utf8"
)

// AcceptedTail is evidence of an accepted source event, not a text comparison
// used to infer live activity. Event must change for each accepted append.
// History, restore, revision, stop/flush and reduced motion paint directly.
type AcceptedTail struct {
	Event                     string
	Append, Historical, Flush bool
}
type tailMark struct {
	start, end int
	at         time.Time
}
type tailState struct {
	source, event string
	last          int
	marks         []tailMark
}

// step retains at most 64 active graphemes. Bursts paint their earlier part
// directly; no semantic text is withheld from layout, selection or copying.
func (s *tailState) step(now time.Time, src string, e AcceptedTail, reduced bool) func(int) float32 {
	direct := reduced || e.Historical || e.Flush || !e.Append
	if e.Event != s.event || src != s.source {
		old := len(s.source)
		appendOK := len(src) > old && strings.HasPrefix(src, s.source) && e.Event != s.event
		start := 0
		if appendOK {
			start = s.last
		}
		s.marks = pruneTail(s.marks, now)
		if direct || !appendOK {
			s.marks = s.marks[:0]
		}
		// Bound the segmentation input too. Unusually large unfinished clusters
		// and oversized chunks take the immediate path rather than retaining work.
		if len(src)-start > 16384 {
			s.marks = s.marks[:0]
			s.last = lastGrapheme(src)
		} else {
			var seg segmenter.Segmenter
			seg.Init([]rune(src[start:]))
			it := seg.GraphemeIterator()
			off := start
			index := 0
			for it.Next() {
				g := it.Grapheme()
				end := off
				for _, r := range g.Text {
					end += utf8.RuneLen(r)
				}
				if appendOK && !direct && off >= old {
					if len(s.marks) == 64 {
						copy(s.marks, s.marks[1:])
						s.marks = s.marks[:63]
					}
					s.marks = append(s.marks, tailMark{off, end, now.Add(time.Duration(index) * 30 * time.Millisecond)})
					index++
				} else if off < old && end > old {
					// A combining/ZWJ continuation revises a previously accepted cluster.
					// Paint the entire extended cluster directly, never split its glyph.
					for len(s.marks) > 0 && s.marks[len(s.marks)-1].end > off {
						s.marks = s.marks[:len(s.marks)-1]
					}
				}
				s.last = off
				off = end
			}
			if index > 64 {
				for i := range s.marks {
					s.marks[i].at = now.Add(time.Duration(i) * 30 * time.Millisecond)
				}
			}
		}
		// A giant unbroken paragraph would rebuild its span conversion each frame.
		// Paint it directly; ordinary multi-paragraph histories keep their native cache.
		if len(src)-strings.LastIndex(src, "\n\n") > 16384 {
			s.marks = s.marks[:0]
		}

		s.source, s.event = src, e.Event
	}
	if direct {
		s.marks = s.marks[:0]
	}
	s.marks = pruneTail(s.marks, now)
	if len(s.marks) == 0 {
		return nil
	}
	marks := s.marks
	return func(at int) float32 {
		for _, m := range marks {
			if at >= m.start && at < m.end {
				return min(1, max(0, float32(now.Sub(m.at))/float32(90*time.Millisecond)))
			}
		}
		return 1
	}
}
func pruneTail(m []tailMark, now time.Time) []tailMark {
	n := 0
	for _, v := range m {
		if now.Sub(v.at) < 90*time.Millisecond {
			m[n] = v
			n++
		}
	}
	return m[:n]
}

// Only an accepted oversized snapshot needs this scan, never an animation frame.
func lastGrapheme(src string) int {
	var seg segmenter.Segmenter
	seg.Init([]rune(src))
	it := seg.GraphemeIterator()
	offset, last := 0, 0
	for it.Next() {
		last = offset
		for _, r := range it.Grapheme().Text {
			offset += utf8.RuneLen(r)
		}
	}
	return last
}
