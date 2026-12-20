package workbench

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/x/working"
)

const (
	sessionPageSize  = 50
	sessionPageLimit = 3
)

// A locally submitted prompt has no external copy. Keep its data, but
// release the live signals and layout when its page leaves the cache.
type sessionSubmission struct {
	sessionExtraMessage
	active *sessionReply
	answer string
	result working.ExecutionState
}

func (m *sessionSubmission) row() sessionRow {
	r := m.active
	if m.result != working.ExecutionUnspecified {
		r = newSessionReply(m.answer, m.result)
	}
	return sessionRow{m.sessionExtraMessage, r}
}

type sessionRow struct {
	sessionExtraMessage
	reply *sessionReply
}

type sessionPage struct {
	start int
	rows  []sessionRow
}

func (t *sessionTranscriptState) count() int {
	return t.saved.count + len(t.extraMsgs)
}

// The list addresses the whole conversation by position. Read only the
// page containing that position, including for a jump from the directory.
// A partial last page can grow without replacing its existing replies.
func (t *sessionTranscriptState) message(i int) sessionRow {
	start := i / sessionPageSize * sessionPageSize
	n := 0
	for n < len(t.pages) && t.pages[n].start != start {
		n++
	}
	var p sessionPage
	if n < len(t.pages) {
		p = t.pages[n]
	} else {
		p = sessionPage{start: start, rows: make([]sessionRow, 0, sessionPageSize)}
		if n < sessionPageLimit {
			t.pages = append(t.pages, sessionPage{})
		} else {
			n--
			if t.paging != nil {
				t.paging.evicted(t.pages[n])
			}
		}
	}
	// Most recently used first. An eviction drops the entire backing
	// array. Mounted rows hold their own values, never the page slice.
	copy(t.pages[1:n+1], t.pages[:n])
	before := len(p.rows)
	if i-start >= before {
		end := min(start+sessionPageSize, t.count())
		p.rows = t.readRange(p.rows, start+before, end)
	}
	t.pages[0] = p
	if t.paging != nil && (n > 0 || before != len(p.rows)) {
		t.paging.observe(t.pages, len(p.rows)-before)
	}
	return p.rows[i-start]
}

// readRange appends [start, end) in transcript order. A page crossing
// the end of saved history may also contain newly submitted prompts.
func (t *sessionTranscriptState) readRange(dst []sessionRow, start, end int) []sessionRow {
	for i := start; i < min(end, t.saved.count); i++ {
		dst = append(dst, t.saved.read(i))
	}
	for i := max(start, t.saved.count); i < end; i++ {
		dst = append(dst, t.extraMsgs[i-t.saved.count].row())
	}
	return dst
}

// Expansion follows the stable message ID even after a page is evicted.
// Only explicit expansions need to outlive the mounted bubble.
func (t *sessionTranscriptState) expansion(id int) *ui.Signal[bool] {
	expanded := ui.NewSignal(t.expanded[id])
	ui.Watch(expanded.Get, func(open, _ bool) {
		if !open || t.retired {
			delete(t.expanded, id)
			return
		}
		if t.expanded == nil {
			t.expanded = make(map[int]bool)
		}
		t.expanded[id] = true
	})
	return expanded
}
