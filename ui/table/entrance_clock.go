package table

import (
	"sync"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/tablecore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/motion"
)

var disabledLayoutStyle = s.Of(
	s.Position(s.Absolute),
	s.Size(0),
	s.Disabled(s.Width(1)),
)

// observeTableDisabled returns a layout-converging effective-disabled reader
// for host plus a non-flushing synchronous probe and a flushing event-time
// synchronous check. It never touches host's Disabled binding or Draw slot.
func observeTableDisabled(host ui.Element) (reader ui.Reader[bool], nowNoFlush func() bool, syncEvent func() bool) {
	if !host.Valid() {
		r := paintutil.EffectiveDisabled(host)
		return r, func() bool { return true }, func() bool { return true }
	}
	disProbe := paintutil.DisabledProbe(host)
	leaf, ok := paintutil.PassiveLeaf(host, disabledLayoutStyle)
	if !ok {
		r := paintutil.EffectiveDisabled(host)
		check := func() bool {
			if disProbe.Valid() {
				return paintutil.DisabledNow(host, disProbe)
			}
			return r.Peek()
		}
		return r, check, func() bool {
			ui.Flush()
			return check()
		}
	}
	alive := mount.Alive()
	size := leaf.Size()
	r := readers.Pair[bool]{
		Read: func() bool {
			sz := size.Get()
			return !*alive || !host.Valid() || !leaf.Valid() || sz.Width > 0
		},
		Sample: func() bool {
			return !*alive || !host.Valid() || !leaf.Valid() || size.Peek().Width > 0
		},
	}
	check := func() bool {
		if !*alive || !host.Valid() {
			return true
		}
		if disProbe.Valid() {
			return paintutil.DisabledNow(host, disProbe)
		}
		return r.Peek()
	}
	return r, check, func() bool {
		ui.Flush()
		return check()
	}
}

type tableEntranceClock struct {
	core      tablecore.EntranceClock
	started   bool
	key       string
	createdAt time.Time
	reduced   ui.Reader[bool]
}

func (tc *tableEntranceClock) sample(shared bool, cell *tablecore.EntranceCellState, now time.Time, in tablecore.EntranceSampleInput) (float32, time.Duration) {
	p, d := tablecore.SampleEntrance(&tc.core, shared, cell, now, in)
	if !tc.started || (!in.ReduceMotion && tc.key != in.EntranceKey) || in.WindowInstant {
		tc.started = true
		tc.key = in.EntranceKey
	}
	return p, d
}

type entranceStack struct {
	clocks []*tableEntranceClock
}

var (
	activeTableClocksMu sync.Mutex
	activeTableClocks   = map[*ui.Context]*entranceStack{}
)

func withActiveTableEntranceClock(c *ui.Context, clock *tableEntranceClock, fn func()) {
	if c == nil || clock == nil {
		fn()
		return
	}
	activeTableClocksMu.Lock()
	stack := activeTableClocks[c]
	if stack == nil {
		stack = &entranceStack{}
		activeTableClocks[c] = stack
	}
	stack.clocks = append(stack.clocks, clock)
	activeTableClocksMu.Unlock()
	defer func() {
		activeTableClocksMu.Lock()
		top := len(stack.clocks) - 1
		stack.clocks[top] = nil
		stack.clocks = stack.clocks[:top]
		if top == 0 {
			delete(activeTableClocks, c)
		}
		activeTableClocksMu.Unlock()
	}()
	fn()
}

func activeTableEntranceClock(c *ui.Context) (clock *tableEntranceClock, shared bool) {
	if c == nil {
		return nil, false
	}
	activeTableClocksMu.Lock()
	stack := activeTableClocks[c]
	if stack != nil {
		clock = stack.clocks[len(stack.clocks)-1]
		shared = true
	}
	activeTableClocksMu.Unlock()
	return clock, shared
}

func normalizeEntranceInput(rowIndex int, key string, dur, stagger time.Duration, cellInstant, windowInstant bool) tablecore.EntranceSampleInput {
	if dur <= 0 {
		dur = valueBarEntranceDuration
	}
	if stagger == 0 {
		stagger = valueBarStaggerStep
	} else if stagger < 0 {
		stagger = 0
	}
	return tablecore.EntranceSampleInput{
		RowIndex:      rowIndex,
		EntranceKey:   key,
		Duration:      dur,
		Stagger:       stagger,
		ReduceMotion:  cellInstant,
		WindowInstant: windowInstant,
	}
}

// entranceOrigin defers stamping a fresh entrance origin until the first
// painted frame so Frame 0 renders at progress 0 even when mount ran before
// the frame tick, while still advancing elapsed time if the host or its
// enclosing Table sat hidden past the first frame.
type entranceOrigin struct {
	pending   time.Time
	needStamp bool
}

func (o *entranceOrigin) init(
	c *ui.Context,
	clock *tableEntranceClock,
	shared bool,
	cell *tablecore.EntranceCellState,
	rowIndex int,
	key string,
	dur, stagger time.Duration,
	cellInst, winInst bool,
) float32 {
	o.pending = c.Now()
	if shared && !clock.started && !clock.createdAt.IsZero() {
		o.pending = clock.createdAt
	}
	o.needStamp = true
	if winInst || cellInst || (shared && clock.started && clock.key == key) {
		p, _ := clock.sample(shared, cell, c.Now(), normalizeEntranceInput(rowIndex, key, dur, stagger, cellInst, winInst))
		o.needStamp = false
		return p
	}
	if shared && !clock.started && !clock.createdAt.IsZero() && motion.EntranceDelayed(clock.createdAt, c.Now()) {
		_, _ = clock.sample(shared, cell, clock.createdAt, normalizeEntranceInput(rowIndex, key, dur, stagger, false, false))
		p, _ := clock.sample(shared, cell, c.Now(), normalizeEntranceInput(rowIndex, key, dur, stagger, cellInst, winInst))
		o.needStamp = false
		return p
	}
	return 0
}

func (o *entranceOrigin) sample(
	clock *tableEntranceClock,
	shared bool,
	cell *tablecore.EntranceCellState,
	now time.Time,
	rowIndex int,
	key string,
	dur, stagger time.Duration,
	cellInst, winInst bool,
) (float32, time.Duration) {
	if o.needStamp && !winInst && !cellInst {
		o.needStamp = false
		if motion.EntranceDelayed(o.pending, now) {
			_, _ = clock.sample(shared, cell, o.pending, normalizeEntranceInput(rowIndex, key, dur, stagger, false, false))
		}
	} else if winInst || cellInst {
		o.needStamp = false
	}
	return clock.sample(shared, cell, now, normalizeEntranceInput(rowIndex, key, dur, stagger, cellInst, winInst))
}

func (o *entranceOrigin) reset(now time.Time) {
	o.needStamp = true
	o.pending = now
}

// resolveEntranceReduced splits table/window-level reduced motion from
// cell-local scoped theme.WithReducedMotion when inside a shared Table clock.
func resolveEntranceReduced(clock *tableEntranceClock, shared bool, cellReduced ui.Reader[bool]) (winRed, cellRed func() bool, peekWin, peekCell func() bool) {
	if shared && clock != nil && clock.reduced != nil {
		tr := clock.reduced
		return func() bool { return tr.Get() },
			func() bool { return cellReduced.Get() },
			func() bool { return tr.Peek() },
			func() bool { return cellReduced.Peek() }
	}
	return propFalse,
		func() bool { return cellReduced.Get() },
		propFalse,
		func() bool { return cellReduced.Peek() }
}

func propFalse() bool { return false }
