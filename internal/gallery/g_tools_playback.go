package gallery

import (
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/card"
)

// A stage owns virtual time. Its individual replays own their deadlines,
// so folding a reader cannot stop the stream that feeds it.
type toolReplayClock struct {
	stageClock
	mounted *int
}

type toolReplayFrame struct {
	clock   *stageClock
	active  *ui.Memo[bool]
	nowReal func() time.Time
}

func (clock *toolReplayClock) toolFrame(active bool) toolReplayFrame {
	return clock.frameWhen(active, nil)
}

// The clock and its deadlines must pause and resume together. Interactive
// stages keep running when visible, while effects also require focus.
func (clock *toolReplayClock) frameWhen(active bool, focused ui.Reader[bool]) toolReplayFrame {
	c := ui.Current()
	hidden := c.WindowHidden()
	running := ui.NewMemo(func() bool { return !hidden.Get() && active && (focused == nil || focused.Get()) })
	frame := toolReplayFrame{clock: &clock.stageClock, active: running, nowReal: c.Now}
	// Multiple sections share a clock. A retired section must never pause
	// its successor when a source changes during the same update.
	if clock.mounted == nil {
		clock.mounted = new(int)
	}
	mounted := clock.mounted
	*mounted++
	ui.Watch(running.Get, func(on, _ bool) {
		if mounted == clock.mounted {
			clock.now(c.Now(), on)
		}
	})
	ui.OnCleanup(func() {
		*mounted--
		if mounted == clock.mounted && *mounted == 0 {
			clock.now(c.Now(), false)
		}
	})
	return frame
}

func (f toolReplayFrame) now() time.Time {
	if f.clock == nil {
		return ui.Current().Now()
	}
	return f.clock.now(f.nowReal(), f.active.Peek())
}

// drive arms only the next recorded change. An input can advance the
// same state machine immediately, replacing its previous deadline.
func (f toolReplayFrame) drive(step func(time.Time, bool) time.Duration) func() {
	c := ui.Current()
	var cancel, tick func()
	alive := true
	stop := func() {
		if cancel != nil {
			cancel()
			cancel = nil
		}
	}
	tick = func() {
		if !alive {
			return
		}
		stop()
		active := f.active.Peek()
		if delay := step(f.now(), active); alive && active && delay > 0 {
			cancel = c.After(delay, tick)
		}
	}
	ui.Watch(f.active.Get, func(_, _ bool) { tick() })
	ui.OnCleanup(func() { alive = false; stop() })
	return tick
}

func toolOpen(open **ui.Signal[bool]) *ui.Signal[bool] {
	if *open == nil {
		*open = ui.NewSignal(false)
	}
	return *open
}

// Live receipts update the existing header. The caller owns the lifetime
// of the reader, actions and any optional file targets.
func toolReceipt(read func() card.ToolCallOptions) card.ToolCallOptions {
	h := readers.MemoFunc(read, nil)
	o := h.Peek()
	o.SummaryFunc = func() string { return h.Get().Summary }
	o.ExpandedSummaryFunc = func() string { return h.Get().ExpandedSummary }
	o.ElapsedFunc = func() string { return h.Get().Elapsed }
	o.StatusFunc = func() string { return h.Get().Status }
	o.CompactStatusFunc = func() string { return h.Get().CompactStatus }
	o.StatusIconFunc = func() *ui.SVG { return h.Get().StatusIcon }
	o.StatusColorFunc = func() style.Color {
		v := h.Get()
		if v.StatusColorFunc != nil {
			return v.StatusColorFunc()
		}
		return v.StatusColor
	}
	o.BusyFunc = func() bool { return h.Get().Busy }
	o.AttentionFunc = func() bool { return h.Get().Attention }
	o.SoftAttentionFunc = func() bool { return h.Get().SoftAttention }
	o.ActivityMarkerOnlyFunc = func() bool {
		v := h.Get()
		if v.ActivityMarkerOnlyFunc != nil {
			return v.ActivityMarkerOnlyFunc()
		}
		return v.ActivityMarkerOnly
	}
	o.FailedFunc = func() bool { return h.Get().Failed }
	o.SucceededFunc = func() bool { return h.Get().Succeeded }
	o.HideStatusTextFunc = func() bool { return h.Get().HideStatusText }
	return o
}
