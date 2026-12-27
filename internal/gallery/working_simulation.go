package gallery

import (
	"strconv"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
)

// Close can precede unmount. Retire both live slots without changing the
// observation, the selected settings or any directory previews.
func (f *workingBarFamily) close() {
	if !f.initialized {
		return
	}
	for _, d := range []*workingBarDemo{&f.Forms[5], &f.Modules[5]} {
		if d.closed {
			continue
		}
		d.closed = true
		if d.changed != nil {
			d.changed.Notify()
		}
	}
}

func (d *workingBarDemo) simulating() bool {
	return !d.closed && d.Live && !d.Disconnected && !d.Empty && d.Mode < 2
}

// Each visible stage owns its next deadline. A new round, a mode selection or
// a reset starts a full second. Changing the presentation leaves it alone.
func (d *workingBarDemo) bindSimulation(bar ui.Element, current func() bool) {
	bindElapsedClock(bar, func() int {
		d.edits().Get()
		if d.simulating() {
			return int(d.clockEpoch) + 1
		}
		return 0
	}, current, func(steps int) {
		d.Tick += steps
		d.ticked.Notify()
	})
}

// One deadline per visible stage. A positive run identifies an observation.
// Changing it starts a full second, while hidden intervals never accumulate.
func bindElapsedClock(stage ui.Element, run func() int, current func() bool, advance func(int)) {
	c := ui.Current()
	gate := overlay.TrackAvailability(stage, nil, nil)
	active := ui.NewMemo(func() int {
		a := gate.Get()
		if !a.InView || a.Inactive || a.Hidden {
			return 0
		}
		if run == nil {
			return 1
		}
		return run()
	})
	ui.Watch(active.Get, func(epoch, _ int) {
		if epoch == 0 || current != nil && !current() {
			return
		}
		next := c.Now().Add(time.Second)
		var cancel, step func()
		step = func() {
			// Timers due on the frame that changes route run before layout.
			if active.Peek() != epoch || current != nil && !current() {
				return
			}
			now := c.Now()
			steps := int(now.Sub(next)/time.Second) + 1
			next = next.Add(time.Duration(steps) * time.Second)
			cancel = c.After(next.Sub(now), step)
			advance(steps)
		}
		cancel = c.After(time.Second, step)
		ui.OnCleanup(func() { cancel() })
	})
}

func workingSimulatedOutput(ticks int) (tokens, speed int) {
	rates := [...]int{42, 43, 44, 43, 42, 41, 42, 43}
	tokens = ticks / len(rates) * 340
	for _, rate := range rates[:ticks%len(rates)] {
		tokens += rate
	}
	if ticks == 0 {
		return tokens, 42
	}
	return tokens, rates[(ticks-1)%len(rates)]
}

func workingInteger(n int) string {
	text := strconv.Itoa(n)
	for i := len(text) - 3; i > 0; i -= 3 {
		text = text[:i] + "," + text[i:]
	}
	return text
}
