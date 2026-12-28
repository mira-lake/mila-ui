package overlay

import (
	"weak"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
)

// A window owns one hook. Component cleanup only unlinks its own task,
// including when owners disappear in registration order during shutdown.
type frameQueue struct {
	tasks, pending, finished frameTask
	done                     *ui.Signal[bool]
}

type frameTask struct {
	prev, next *frameTask
	run        func()
	once       bool
}

func (n *frameTask) appendTo(head *frameTask) {
	n.prev, n.next = head.prev, head
	head.prev.next, head.prev = n, n
}

func (n *frameTask) remove() {
	if n.prev != nil {
		n.prev.next, n.next.prev = n.next, n.prev
		n.prev, n.next = nil, nil
	}
}

// AfterLayout runs once after the next layout publishes InView, unless
// its owning scope has already been disposed.
func AfterLayout(c *ui.Context, run func()) { afterLayout(c, true, run) }

func afterLayout(c *ui.Context, once bool, run func()) {
	if c == nil || run == nil {
		return
	}
	winMu.Lock()
	q := &getOrCreateWinTableLocked(c, weak.Make(c)).frames
	first := q.done == nil
	if first {
		q.done = ui.NewSignal(false)
	}
	winMu.Unlock()
	if first {
		q.tasks.prev, q.tasks.next = &q.tasks, &q.tasks
		q.finished.prev, q.finished.next = &q.finished, &q.finished
		// Renderers may present before processing posts. Cover that first
		// frame locally, then transfer both registrations to the window.
		posted := ui.NewSignal(false)
		transferred := false
		ui.OnCleanup(func() {
			// The first scope may disappear before the window drains posts.
			// Cleanup runs outside the retiring owner.
			if !transferred && currentWindow() == c {
				transferred = true
				q.install()
			}
		})
		readers.WatchBool(posted.Get, func(ready, _ bool) {
			if !ready {
				q.install()
			}
		})
		c.Post(func() {
			if !transferred {
				transferred = true
				posted.Set(true)
				q.install()
			}
		})
	}
	n := &frameTask{run: run, once: once}
	n.appendTo(&q.tasks)
	ui.OnCleanup(func() { n.remove() })
}

// Window shutdown can dispose the first scope outside any current window.
func currentWindow() (c *ui.Context) {
	defer func() { _ = recover() }()
	return ui.Current()
}

func (q *frameQueue) install() {
	ui.AfterFrame(func() {
		// Detach the current batch. A callback can dispose itself or its
		// neighbors, and newly mounted tasks must wait for their own frame.
		if q.tasks.next == &q.tasks {
			return
		}
		q.pending = q.tasks
		q.pending.prev.next, q.pending.next.prev = &q.pending, &q.pending
		q.tasks.prev, q.tasks.next = &q.tasks, &q.tasks
		for q.pending.next != &q.pending {
			n := q.pending.next
			n.remove()
			if n.once {
				n.appendTo(&q.finished)
			} else {
				n.appendTo(&q.tasks)
				n.run()
			}
		}
		if q.finished.next != &q.finished {
			q.done.Set(!q.done.Peek())
		}
	})
	// InView may be published after the hook. Finish the captured batch
	// after presentation so a task mounted during flush waits its own frame.
	readers.WatchBool(q.done.Get, func(bool, bool) {
		for q.finished.next != &q.finished {
			n := q.finished.next
			n.remove()
			n.run()
			n.run = nil
		}
	})
}
