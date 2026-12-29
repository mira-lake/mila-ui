package taskcard

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type resolvedLabels struct {
	from, to, copy, instruction, unread, waiting                                  string
	unknown, dispatched, queued, running, returned, failed, interrupted, canceled string
}

func cardLabels(c *ui.Context, l Labels) *ui.Memo[*resolvedLabels] {
	return ui.NewMemoFunc(func() *resolvedLabels {
		return new(resolveLabels(c, l))
	}, func(a, b *resolvedLabels) bool { return *a == *b })
}

func cardObservation(read func() Observation) func() Observation {
	if read == nil {
		return zeroObservation
	}
	m := ui.NewMemoFunc(func() *Observation {
		return new(read())
	}, func(a, b *Observation) bool { return *a == *b })
	return func() Observation { return *m.Get() }
}

func zeroObservation() Observation { return Observation{} }

type cardHost struct {
	gate         *overlay.AvailabilityGate
	disabled     ui.Reader[bool]
	syncDisabled func() bool
}

func observeCardHost(root ui.Element) *cardHost {
	disabled, syncDisabled := mount.ObserveHostDisabled(root)
	return &cardHost{
		gate:         overlay.TrackAvailability(root, disabled, nil),
		disabled:     disabled,
		syncDisabled: syncDisabled,
	}
}

func (h *cardHost) disabledNow() bool {
	// Apply inherited changes made during the same input event.
	ui.Flush()
	return h.syncDisabled()
}

func (h *cardHost) unavailable() bool {
	a := h.gate.Get()
	return a.Disabled || a.Hidden || a.Inactive
}

func (h *cardHost) blocked() bool {
	if h.disabledNow() {
		return true
	}
	a := h.gate.Peek()
	return a.Hidden || a.Inactive
}

func bindTokenRepaint(el ui.Element, alive *bool, tokens ui.Reader[*theme.Tokens]) {
	initialized := false
	readers.WatchUint64(func() uint64 {
		return paintutil.TokenStamp(tokens.Get())
	}, func(_, _ uint64) {
		if initialized && *alive && el.Valid() {
			el.Repaint()
		}
		initialized = true
	})
	ui.OnCleanup(func() { el = ui.Element{} })
}

func windowUnavailable() func() bool {
	c := ui.Current()
	hidden, active := c.WindowHidden(), c.WindowActive()
	return func() bool { return hidden.Get() || !active.Get() }
}
