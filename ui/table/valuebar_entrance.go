package table

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/tablecore"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/ui/motion"
)

const (
	valueBarEntranceDuration = 2100 * time.Millisecond
	valueBarStaggerStep      = 200 * time.Millisecond
)

// ValueBarEntranceOptions configures one-shot entrance progress for ValueBarCell
// and custom numeric cells. A Table with a non-nil *ui.ListState synchronizes
// those cells on its shared clock.
type ValueBarEntranceOptions struct {
	// RowIndex optionally staggers the one-shot entrance delay (capped at 8
	// rows). Negative values disable stagger delay.
	RowIndex int
	// EntranceKey identifies the generation. A changed key restarts the table
	// clock when motion is enabled. Locally reduced cells leave it running.
	EntranceKey string
	// Duration optionally overrides the one-shot entrance duration. Nonpositive
	// values use the default (2100ms).
	Duration time.Duration
	// Stagger optionally overrides the per-row entrance stagger delay (capped at
	// 8 rows). Zero uses the default (200ms); negative values disable stagger.
	Stagger time.Duration
	// ReduceMotion snaps only this cell's entrance progress to 1. System
	// Preferences.ReduceMotion, Context.Instant(), and hidden or inactive
	// windows settle the table's clock.
	ReduceMotion bool
	// Static marks a cell whose visual output does not vary during entrance (for
	// example a known zero or unknown value) so it joins the table's entrance
	// generation without scheduling animation frames on its own.
	Static bool
}

type activeTableClockKey struct{}
type valueBarClockKey struct{}

type activeTableClockSlot struct {
	clock *tablecore.EntranceClock
}

func withActiveTableEntranceClock(c *ui.Context, tableEl ui.Element, fn func()) {
	if !tableEl.Valid() {
		fn()
		return
	}
	root := c.Root()
	if !root.Valid() {
		fn()
		return
	}
	clock := ui.Local(tableEl, valueBarClockKey{}, func() tablecore.EntranceClock {
		return tablecore.EntranceClock{}
	})
	slot := ui.Local(root, activeTableClockKey{}, func() activeTableClockSlot {
		return activeTableClockSlot{}
	})
	prev := slot.clock
	slot.clock = clock
	defer func() { slot.clock = prev }()
	fn()
}

func activeTableEntranceClock(c *ui.Context, fallback ui.Element) (clock *tablecore.EntranceClock, shared bool) {
	if root := c.Root(); root.Valid() {
		slot := ui.Local(root, activeTableClockKey{}, func() activeTableClockSlot {
			return activeTableClockSlot{}
		})
		if slot != nil && slot.clock != nil {
			return slot.clock, true
		}
	}
	if fallback.Valid() {
		return ui.Local(fallback, valueBarClockKey{}, func() tablecore.EntranceClock {
			return tablecore.EntranceClock{}
		}), false
	}
	return nil, false
}

// ValueBarEntranceProgress returns the eased entrance progress in [0, 1].
// A Table with a non-nil *ui.ListState shares its generation clock with
// ValueBarCell and other cells in the table. In a Table with nil state or
// outside a Table, the clock belongs to host.
//
// With a shared clock, scrolling rows out of view and back preserves a settled
// entrance. Inside a Hidden(true) container the table remains mounted so
// elapsed time advances while hidden, matching native MyGo Hidden semantics;
// unmounting and remounting the table starts a fresh entrance generation.
// Use the visible readout or its cell as host. A laid-out host with no
// visible area requests no animation frames. Set o.ReduceMotion to skip the
// entrance for this cell independently of Table's row motion option.
func ValueBarEntranceProgress(c *ui.Context, host ui.Element, o ValueBarEntranceOptions) float32 {
	m := valueBarMotionFor(c, host, o.ReduceMotion)
	o.ReduceMotion = m.cellInstant
	progress, delay := valueBarEntrance(c, host, o, m.windowInstant)
	moving := progress < 1 && !o.Static
	if sample := m.observe(c, host, moving); sample != nil {
		// The host can be an inline text span and owns both its paint slots.
		overlay.Owner(c, valueBarProbeKey(host.ID())).AccessHidden(true).Draw(sample)
	}
	if m.inView && moving {
		requestValueBarFrame(c, delay)
	}
	return progress
}

// valueBarEntrance samples the shared clock without scheduling work. A positive
// delay is the time until this row starts moving.
func valueBarEntrance(c *ui.Context, host ui.Element, o ValueBarEntranceOptions, windowInstant bool) (progress float32, delay time.Duration) {
	var cell *tablecore.EntranceCellState
	if host.Valid() {
		cell = ui.Local(host, "mila-value-bar-entrance", func() tablecore.EntranceCellState {
			return tablecore.EntranceCellState{}
		})
	}
	dur := o.Duration
	if dur <= 0 {
		dur = valueBarEntranceDuration
	}
	stagger := o.Stagger
	if stagger == 0 {
		stagger = valueBarStaggerStep
	} else if stagger < 0 {
		stagger = 0
	}
	clock, shared := activeTableEntranceClock(c, host)
	return tablecore.SampleEntrance(clock, shared, cell, c.Now(), tablecore.EntranceSampleInput{
		RowIndex:      o.RowIndex,
		EntranceKey:   o.EntranceKey,
		Duration:      dur,
		Stagger:       stagger,
		ReduceMotion:  o.ReduceMotion,
		WindowInstant: windowInstant,
	})
}

func requestValueBarFrame(c *ui.Context, delay time.Duration) {
	if delay > 0 {
		c.After(delay)
	} else {
		motion.RequestContextFrame(c)
	}
}
