package diffviewer

import (
	"context"
	"sort"

	"github.com/egoist/mygo/ui/editor"
)

// The native bar exposes the combined match rank, but not the peer
// selection. Anchors and multiline patterns require whole unfolded runs.
type findPane struct {
	buffer *editor.Buffer
	text   editor.Snapshot
	extra  string
	runs   [][2]int
}

type peerSearch struct {
	cancel context.CancelFunc
	slot   chan struct{}
}

func wordChars(buf *editor.Buffer) string {
	if lang := buf.Language(); lang != nil {
		return lang.WordChars
	}
	return ""
}

func (pane *findPane) collect(v *viewer, side editor.DiffSide, buf *editor.Buffer) int {
	d := v.d
	var bytes int
	pane.buffer, pane.text = buf, buf.Snapshot()
	pane.extra = wordChars(buf)

	count := pane.text.LineCount()
	for line := 0; line < count; {
		y := d.LineTop(side, line)
		next := d.LineTop(side, line+1)
		if next == y {
			line += sort.Search(count-line, func(k int) bool { return d.LineTop(side, line+k) > y })
			continue
		}
		end := v.shownEnd(side, line+1, count, next)
		from, to := pane.text.LineStart(line), pane.text.LineStart(end)
		pane.runs = append(pane.runs, [2]int{from, to})
		bytes += to - from
		line = end
	}
	return bytes
}

// The native bar counts old matches first, even when the new search
// is limited to a private selection. Count only up to the requested
// rank on the old side, which has no such restriction.
func (v *viewer) newMatch(f *editor.FindBar, currentOnly bool) bool {
	n, rank := f.Matches()
	if rank < 0 || rank >= n || f.Invalid().Peek() {
		return false
	}
	if !currentOnly {
		rank = n - 1
	}
	if v.d.Layout != editor.DiffSplit || rank >= maxFindResults {
		return true
	}
	var matcher findMatcher
	if !matcher.prepare(f.Query().Peek(), f.Regexp().Peek(), f.CaseSensitive().Peek()) {
		return false
	}
	matcher.whole = f.WholeWord().Peek()
	var old findPane
	old.collect(v, editor.DiffOld, v.d.Old)
	matcher.extra = old.extra
	for _, run := range old.runs {
		count, _ := matcher.scan(context.Background(), &old.text, run[0], run[1], rank+1)
		rank -= count
		if rank < 0 {
			return false
		}
	}
	return true
}

func (s *peerSearch) start(v *viewer, f *editor.FindBar, matcher findMatcher, current int, reveal func(editor.DiffSide, int)) {
	d := v.d
	inSelection, regex := f.InSelection().Peek(), f.Regexp().Peek()
	cfg, expansion := v.config.Peek(), v.expansion.Peek()
	var panes [2]findPane
	var bytes int
	for i, buf := range []*editor.Buffer{d.Old, d.New} {
		// The new pane's selection bounds are private.
		if i == 1 && inSelection {
			break
		}
		bytes += panes[i].collect(v, editor.DiffSide(i), buf)
	}

	search := func(ctx context.Context) (editor.DiffSide, int) {
		seen := 0
		for i := range panes {
			pane := &panes[i]
			matcher.extra = pane.extra
			limit := min(current+1, seen+maxFindResults)
			for _, run := range pane.runs {
				if ctx.Err() != nil || seen >= limit {
					break
				}
				n, at := matcher.scan(ctx, &pane.text, run[0], run[1], limit-seen)
				seen += n
				if seen > current {
					return editor.DiffSide(i), pane.text.LineOf(at)
				}
			}
		}
		return 0, -1
	}

	// Keep small comparisons in the resize frame. Larger searches only
	// touch immutable snapshots until their result returns to the window.
	const inlineBytes = 512
	if bytes <= inlineBytes {
		if side, line := search(context.Background()); line >= 0 {
			reveal(side, line)
		}
		return
	}
	// A running regexp call cannot be interrupted. Serialize searches for
	// this strip so toggling the replacement row cannot multiply that work.
	if s.slot == nil {
		s.slot = make(chan struct{}, 1)
	}
	ctx, cancel := context.WithCancel(context.Background())
	s.cancel = cancel
	go func() {
		select {
		case s.slot <- struct{}{}:
			defer func() { <-s.slot }()
		case <-ctx.Done():
			return
		}
		side, line := search(ctx)
		if ctx.Err() != nil {
			return
		}
		v.c.Post(func() {
			if ctx.Err() != nil {
				return
			}
			cancel()
			s.cancel = nil
			now := v.config.Peek()
			if line < 0 || cfg.paneGen != now.paneGen || expansion != v.expansion.Peek() ||
				cfg.wrap != now.wrap || cfg.fit != now.fit ||
				cfg.expanded != now.expanded || cfg.ignoreWhitespace != now.ignoreWhitespace || cfg.comparesEditable() != now.comparesEditable() ||
				inSelection != f.InSelection().Peek() || matcher.whole != f.WholeWord().Peek() ||
				matcher.caseSens != f.CaseSensitive().Peek() || regex != f.Regexp().Peek() {
				return
			}
			for i, buf := range []*editor.Buffer{d.Old, d.New} {
				if p := &panes[i]; p.buffer != nil && (buf != p.buffer || buf.Version() != p.text.Version() ||
					matcher.whole && wordChars(buf) != p.extra) {
					return
				}
			}
			reveal(side, line)
		})
	}()
}
