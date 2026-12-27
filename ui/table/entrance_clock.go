package table

import (
	"slices"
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
// for host without touching host's Disabled binding or Draw slot.
func observeTableDisabled(host ui.Element) ui.Reader[bool] {
	if !host.Valid() {
		return paintutil.EffectiveDisabled(host)
	}
	leaf, ok := paintutil.PassiveLeaf(host, disabledLayoutStyle)
	if !ok {
		return paintutil.EffectiveDisabled(host)
	}
	alive := mount.Alive()
	size := leaf.Size()
	return readers.Pair[bool]{
		Read: func() bool {
			sz := size.Get()
			return !*alive || !host.Valid() || !leaf.Valid() || sz.Width > 0
		},
		Sample: func() bool {
			return !*alive || !host.Valid() || !leaf.Valid() || size.Peek().Width > 0
		},
	}
}

type tableEntranceClock struct {
	core      tablecore.EntranceClock
	live      map[string]int
	retired   []string
	evicted   bool
	createdAt time.Time
	reduced   ui.Reader[bool]
	// Keep newly virtualized cells settled until a live key changes.
	skipInitial bool
}

func (tc *tableEntranceClock) sample(shared bool, cell *tablecore.EntranceCellState, now time.Time, in tablecore.EntranceSampleInput) (float32, time.Duration) {
	return tablecore.SampleEntrance(&tc.core, shared, cell, now, in)
}

// Keep mounted keys and a small history across gaps between virtual rows.
// Live key changes can start a fresh generation even when a key is reused.
func (tc *tableEntranceClock) join(key string, replay bool) {
	if tc.live == nil {
		tc.live = make(map[string]int)
	}
	if tc.live[key] == 0 {
		if i := slices.Index(tc.retired, key); i >= 0 {
			tc.retired = slices.Delete(tc.retired, i, i+1)
		}
		if replay {
			delete(tc.core, key)
		}
	}
	tc.live[key]++
}

func (tc *tableEntranceClock) leave(key string) {
	tc.live[key]--
	if tc.live[key] > 0 {
		return
	}
	delete(tc.live, key)
	if _, ok := tc.core[key]; !ok {
		return
	}
	const maxRetiredKeys = 64
	if len(tc.retired) == maxRetiredKeys {
		tc.evicted = true
		delete(tc.core, tc.retired[0])
		tc.retired = slices.Delete(tc.retired, 0, 1)
	}
	tc.retired = append(tc.retired, key)
}

type activeTableCellScope struct {
	clock  *tableEntranceClock
	widths *valueBarWidthRegistry
	colID  string
}

var (
	activeTableClocksMu sync.Mutex
	activeTableClocks   = map[*ui.Context]activeTableCellScope{}
)

func swapActiveTableScope(c *ui.Context, next activeTableCellScope) activeTableCellScope {
	activeTableClocksMu.Lock()
	previous := activeTableClocks[c]
	if next.clock == nil && next.widths == nil {
		delete(activeTableClocks, c)
	} else {
		activeTableClocks[c] = next
	}
	activeTableClocksMu.Unlock()
	return previous
}

func withActiveTableCellScope(c *ui.Context, clock *tableEntranceClock, widths *valueBarWidthRegistry, colID string, fn func()) {
	if c == nil || (clock == nil && widths == nil) {
		fn()
		return
	}
	// Cell builders run synchronously. Keep the enclosing scope on the
	// call stack so virtualized cells need no heap-allocated stack.
	previous := swapActiveTableScope(c, activeTableCellScope{clock: clock, widths: widths, colID: colID})
	defer swapActiveTableScope(c, previous)
	fn()
}

func activeTableScope(c *ui.Context) (*tableEntranceClock, *valueBarColumnWidth, bool) {
	activeTableClocksMu.Lock()
	scope := activeTableClocks[c]
	activeTableClocksMu.Unlock()
	var colWidth *valueBarColumnWidth
	if scope.widths != nil && scope.colID != "" {
		colWidth = scope.widths.column(scope.colID)
	}
	return scope.clock, colWidth, scope.clock != nil
}

func activeTableEntranceClock(c *ui.Context) (*tableEntranceClock, bool) {
	activeTableClocksMu.Lock()
	clock := activeTableClocks[c].clock
	activeTableClocksMu.Unlock()
	return clock, clock != nil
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
	key       string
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
	if shared {
		o.key = key
		clock.join(key, false)
		ui.OnCleanup(func() { clock.leave(o.key) })
	}
	_, known := clock.core[key]
	winInst = winInst || clock.skipInitial
	o.pending = c.Now()
	// Once history rolls over, a newly mounted key may be an old virtual
	// row. Use the table origin for misses. Live key changes stamp separately.
	useTableOrigin := shared && (len(clock.core) == 0 || clock.evicted) && !clock.createdAt.IsZero()
	if useTableOrigin {
		o.pending = clock.createdAt
	}
	o.needStamp = true
	if winInst || cellInst || (shared && known) {
		p, _ := clock.sample(shared, cell, c.Now(), normalizeEntranceInput(rowIndex, key, dur, stagger, cellInst, winInst))
		o.needStamp = false
		return p
	}
	if useTableOrigin && motion.EntranceDelayed(clock.createdAt, c.Now()) {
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
	if shared && key != o.key {
		clock.leave(o.key)
		o.key = key
		clock.join(key, true)
	}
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
