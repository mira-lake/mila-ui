package gallery

import (
	"strconv"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
)

// Close can precede unmount. Retire both live slots without changing the
// observation, the selected settings or any directory previews.
func (f *workingBarFamily) close() {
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
	c := ui.Current()
	visible := bar.InView(ui.InViewOptions{})
	type run struct {
		active bool
		epoch  uint64
	}
	readers.WatchAny(func() any {
		d.edits().Get()
		active := d.simulating() && visible.Get() && c.WindowActive().Get() && !c.WindowHidden().Get()
		if !active {
			return nil
		}
		return run{active, d.clockEpoch}
	}, func(raw, _ any) {
		r, _ := raw.(run)
		if !r.active || !current() {
			return
		}
		next := c.Now().Add(time.Second)
		var cancel, step func()
		step = func() {
			// Timers due on the frame that changes route run before layout.
			if !d.simulating() || r.epoch != d.clockEpoch || !current() ||
				!bar.Valid() || !visible.Peek() || !c.WindowActive().Peek() || c.WindowHidden().Peek() {
				return
			}
			now := c.Now()
			steps := int(now.Sub(next)/time.Second) + 1
			d.Tick += steps
			next = next.Add(time.Duration(steps) * time.Second)
			cancel = c.After(next.Sub(now), step)
			d.ticked.Notify()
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
