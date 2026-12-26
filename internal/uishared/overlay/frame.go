package overlay

import (
	"weak"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
)

// MyGo ties AfterFrame to the registering owner and copies its hook list
// on removal. Only the first live task installs a hook for the window.
// When its owner leaves, the next task takes over.
type frameQueue struct{ first, last *frameTask }

type frameTask struct {
	prev, next *frameTask
	state      *ui.Signal[int]
	run        func()
	once       bool
}

const (
	frameWaiting = iota
	frameLeading
	frameDone
)

func afterLayout(c *ui.Context, once bool, run func()) {
	wp := weak.Make(c)
	winMu.Lock()
	tbl := getOrCreateWinTableLocked(c, wp)
	q := &tbl.frames
	n := &frameTask{prev: q.last, once: once, run: run}
	initial := frameWaiting
	if q.last == nil {
		q.first = n
		initial = frameLeading
	} else {
		q.last.next = n
	}
	q.last = n
	winMu.Unlock()

	n.state = ui.NewSignal(initial)
	readers.Watch(func() bool {
		_ = n.state.Get()
		return false
	}, func() {
		switch n.state.Peek() {
		case frameLeading:
			ui.AfterFrame(func() {
				if q.first == n {
					tbl.runFrame(wp)
				}
			})
		case frameDone:
			// Finish after the frame batch, including InView updates, even if
			// the window installed its first AfterFrame before its first InView.
			n.run()
			n.run = nil
		}
	})
	ui.OnCleanup(func() {
		if n.state.Peek() != frameDone {
			tbl.unlinkFrame(wp, n)
			if n.state.Peek() == frameLeading && q.first != nil {
				q.first.state.Set(frameLeading)
			}
		}
	})
}

func (t *winTable) unlinkFrame(wp weak.Pointer[ui.Context], n *frameTask) {
	winMu.Lock()
	q := &t.frames
	if n.prev != nil {
		n.prev.next = n.next
	} else {
		q.first = n.next
	}
	if n.next != nil {
		n.next.prev = n.prev
	} else {
		q.last = n.prev
	}
	n.prev, n.next = nil, nil
	stop := pruneWinTableLocked(wp, t)
	winMu.Unlock()
	stop.Stop()
}

func (t *winTable) runFrame(wp weak.Pointer[ui.Context]) {
	// Both writers only publish signals. Their consumers run after this batch.
	first := t.frames.first
	for n := first; n != nil; {
		next := n.next
		if n.once {
			t.unlinkFrame(wp, n)
			n.state.Set(frameDone)
		} else {
			n.run()
		}
		n = next
	}
	if next := t.frames.first; next != nil && first != next {
		next.state.Set(frameLeading)
	}
}
