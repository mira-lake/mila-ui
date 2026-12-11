package table

import (
	"sync"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/tablecore"
	"github.com/mira-lake/mila-ui/ui/motion"
)

const (
	valueBarEntranceDuration = 2100 * time.Millisecond
	valueBarStaggerStep      = 200 * time.Millisecond
	// firstFrameOriginSlack distinguishes an immediate first frame after mount
	// or generation change (<= 1 refresh tick) from a host that sat hidden or
	// offscreen for an extended period before its first paint.
	firstFrameOriginSlack = 20 * time.Millisecond
)

// ValueBarEntranceOptions configures one-shot entrance progress for ValueBarCell
// and custom numeric cells. A Table synchronizes cells on its shared clock.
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

// ValueBarEntranceOptionsValue is what ValueBarEntranceProgress accepts: a
// static ValueBarEntranceOptions value, or a function, signal, memo, or async
// value yielding ValueBarEntranceOptions.
type ValueBarEntranceOptionsValue interface {
	ValueBarEntranceOptions |
		func() ValueBarEntranceOptions |
		*ui.Signal[ValueBarEntranceOptions] |
		*ui.Memo[ValueBarEntranceOptions] |
		*ui.Async[ValueBarEntranceOptions]
}

func entranceOptionsSource[V ValueBarEntranceOptionsValue](v V) (read func() ValueBarEntranceOptions, dynamic bool, initial ValueBarEntranceOptions) {
	switch x := any(v).(type) {
	case ValueBarEntranceOptions:
		return func() ValueBarEntranceOptions { return x }, false, x
	case func() ValueBarEntranceOptions:
		if x == nil {
			return func() ValueBarEntranceOptions { return ValueBarEntranceOptions{} }, false, ValueBarEntranceOptions{}
		}
		m := ui.NewMemo(x)
		return m.Get, true, m.Peek()
	case *ui.Signal[ValueBarEntranceOptions]:
		if x == nil {
			return func() ValueBarEntranceOptions { return ValueBarEntranceOptions{} }, false, ValueBarEntranceOptions{}
		}
		return x.Get, true, x.Peek()
	case *ui.Memo[ValueBarEntranceOptions]:
		if x == nil {
			return func() ValueBarEntranceOptions { return ValueBarEntranceOptions{} }, false, ValueBarEntranceOptions{}
		}
		return x.Get, true, x.Peek()
	case *ui.Async[ValueBarEntranceOptions]:
		if x == nil {
			return func() ValueBarEntranceOptions { return ValueBarEntranceOptions{} }, false, ValueBarEntranceOptions{}
		}
		return x.Get, true, x.Peek()
	default:
		return func() ValueBarEntranceOptions { return ValueBarEntranceOptions{} }, false, ValueBarEntranceOptions{}
	}
}

type tableEntranceClock struct {
	core      tablecore.EntranceClock
	started   bool
	key       string
	createdAt time.Time
}

func (tc *tableEntranceClock) sample(shared bool, cell *tablecore.EntranceCellState, now time.Time, in tablecore.EntranceSampleInput) (float32, time.Duration) {
	p, d := tablecore.SampleEntrance(&tc.core, shared, cell, now, in)
	if !tc.started || (!in.ReduceMotion && tc.key != in.EntranceKey) || in.WindowInstant {
		tc.started = true
		tc.key = in.EntranceKey
	}
	return p, d
}

var (
	activeTableClocksMu sync.Mutex
	activeTableClocks   = map[*ui.Context][]*tableEntranceClock{}
)

func withActiveTableEntranceClock(c *ui.Context, clock *tableEntranceClock, fn func()) {
	if c == nil || clock == nil {
		fn()
		return
	}
	activeTableClocksMu.Lock()
	activeTableClocks[c] = append(activeTableClocks[c], clock)
	activeTableClocksMu.Unlock()
	defer func() {
		activeTableClocksMu.Lock()
		stack := activeTableClocks[c]
		if n := len(stack); n > 1 {
			stack[n-1] = nil
			activeTableClocks[c] = stack[:n-1]
		} else {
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
	if n := len(stack); n > 0 {
		clock = stack[n-1]
		shared = true
	}
	activeTableClocksMu.Unlock()
	return clock, shared
}

func normalizeEntranceInput(o ValueBarEntranceOptions, cellInstant, windowInstant bool) tablecore.EntranceSampleInput {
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
	return tablecore.EntranceSampleInput{
		RowIndex:      o.RowIndex,
		EntranceKey:   o.EntranceKey,
		Duration:      dur,
		Stagger:       stagger,
		ReduceMotion:  cellInstant,
		WindowInstant: windowInstant,
	}
}

// entranceProgressReader provides a live Peek value (including synchronous
// disabled snaps and static clock sampling) while subscribing reactive callers
// via the underlying signal.
type entranceProgressReader struct {
	sig  *ui.Signal[float32]
	peek func() float32
}

func (r entranceProgressReader) Get() float32 {
	if r.sig != nil {
		return r.sig.Get()
	}
	if r.peek != nil {
		return r.peek()
	}
	return 1
}

func (r entranceProgressReader) Peek() float32 {
	if r.peek != nil {
		return r.peek()
	}
	if r.sig != nil {
		return r.sig.Peek()
	}
	return 1
}

// entranceHostRecord shares one entrance sampling state per host element when
// ValueBarEntranceProgress is called multiple times on the same host.
type entranceHostKey struct {
	c    *ui.Context
	host ui.Element
}

var (
	entranceHostsMu sync.Mutex
	entranceHosts   = map[entranceHostKey]*entranceProgressReader{}
)

// ValueBarEntranceProgress returns a reactive reader yielding the eased
// entrance progress in [0, 1] for host. Inside a Table, cells share the
// table's generation clock so scrolling rows out of view and back preserves a
// settled entrance; outside a Table, the clock belongs to host.
//
// Offscreen, hidden-ancestor, collapsed zero-width, disabled, static, settled,
// hidden-window, inactive-window, and reduced-motion hosts schedule zero frames
// and zero timers. Wait delays use cancelable window timers cleaned up on
// unmount or interruption.
func ValueBarEntranceProgress[V ValueBarEntranceOptionsValue](host ui.Element, o V) ui.Reader[float32] {
	c := ui.Current()
	readOpts, optsDyn, initOpts := entranceOptionsSource(o)

	if !optsDyn && host.Valid() {
		key := entranceHostKey{c: c, host: host}
		entranceHostsMu.Lock()
		existing := entranceHosts[key]
		entranceHostsMu.Unlock()
		if existing != nil {
			return existing
		}
	}

	clock, shared := activeTableEntranceClock(c)
	if clock == nil {
		clock = &tableEntranceClock{}
	}
	cell := &tablecore.EntranceCellState{}

	winHidden := c.WindowHidden()
	winActive := c.WindowActive()
	sysReduced := motion.Reduced(false)

	windowInstantNow := func(sysRed, hidden, active bool) bool {
		return sysRed || hidden || !active || c.Instant()
	}

	// Static cells join the clock generation and sample on demand without
	// registering InView watchers, frame loops, or timers.
	if !optsDyn && initOpts.Static {
		initWinInst := windowInstantNow(sysReduced.Peek(), winHidden.Peek(), winActive.Peek())
		sampleAt := func(now time.Time) float32 {
			winInst := windowInstantNow(sysReduced.Peek(), winHidden.Peek(), winActive.Peek())
			p, _ := clock.sample(shared, cell, now, normalizeEntranceInput(initOpts, initOpts.ReduceMotion, winInst))
			return p
		}
		if initWinInst || initOpts.ReduceMotion || (shared && clock.started && clock.key == initOpts.EntranceKey) {
			initP := sampleAt(c.Now())
			return &entranceProgressReader{peek: func() float32 {
				if initP >= 1 {
					return 1
				}
				return sampleAt(c.Now())
			}}
		}
		// Defer origin stamp to the first sampled frame (when Frame 1 advances
		// from mount time) so frame 0 reports 0 while later frames advance cleanly.
		pendingAnchor := c.Now()
		stamped := false
		peekStatic := func() float32 {
			now := c.Now()
			if !stamped {
				stamped = true
				if now.Sub(pendingAnchor) > firstFrameOriginSlack {
					_ = sampleAt(pendingAnchor)
				}
			}
			return sampleAt(now)
		}
		return &entranceProgressReader{peek: peekStatic}
	}

	// Static locally-reduced cell outside any reactive options: prime clock if
	// shared and return settled progress 1 with zero watchers or frames.
	if !optsDyn && initOpts.ReduceMotion {
		initWinInst := windowInstantNow(sysReduced.Peek(), winHidden.Peek(), winActive.Peek())
		_, _ = clock.sample(shared, cell, c.Now(), normalizeEntranceInput(initOpts, true, initWinInst))
		return &entranceProgressReader{peek: func() float32 { return 1 }}
	}

	// Check whether a shared clock is already settled for this key at mount.
	initWinInst := windowInstantNow(sysReduced.Peek(), winHidden.Peek(), winActive.Peek())
	initCellInst := initOpts.ReduceMotion
	initP := float32(0)
	pendingOrigin := c.Now()
	if shared && !clock.started && !clock.createdAt.IsZero() {
		pendingOrigin = clock.createdAt
	}
	needOriginStamp := true
	if initWinInst || initCellInst || (shared && clock.started && clock.key == initOpts.EntranceKey) {
		initP, _ = clock.sample(shared, cell, c.Now(), normalizeEntranceInput(initOpts, initCellInst, initWinInst))
		needOriginStamp = false
	} else if shared && !clock.started && !clock.createdAt.IsZero() && c.Now().Sub(clock.createdAt) > firstFrameOriginSlack {
		_, _ = clock.sample(shared, cell, clock.createdAt, normalizeEntranceInput(initOpts, false, false))
		initP, _ = clock.sample(shared, cell, c.Now(), normalizeEntranceInput(initOpts, initCellInst, initWinInst))
		needOriginStamp = false
	}

	// Non-dynamic already-settled host needs zero InView watchers or frames.
	if !optsDyn && initP >= 1 {
		return &entranceProgressReader{peek: func() float32 { return 1 }}
	}

	progSig := ui.NewSignal(initP).OwnedWrite()
	curProgress := initP
	alive := true
	var seenInView bool
	var curDisabled bool
	var cancelTimer func()
	var loop *ui.FrameLoop
	var publishGen uint64
	var postPending bool
	var postStartLoop bool
	var postDelay time.Duration

	stopScheduling := func() {
		postStartLoop = false
		postDelay = 0
		if cancelTimer != nil {
			cancelTimer()
			cancelTimer = nil
		}
		if loop != nil {
			loop.Stop()
			loop = nil
		}
	}

	type snap struct {
		opts      ValueBarEntranceOptions
		sysRed    bool
		winHidden bool
		winActive bool
		inView    bool
	}

	curSnap := snap{
		opts:      initOpts,
		sysRed:    sysReduced.Peek(),
		winHidden: winHidden.Peek(),
		winActive: winActive.Peek(),
	}

	sampleClock := func(now time.Time, cellInst, winInst bool) (float32, time.Duration) {
		if needOriginStamp && !winInst && !cellInst {
			needOriginStamp = false
			if now.Sub(pendingOrigin) > firstFrameOriginSlack {
				_, _ = clock.sample(shared, cell, pendingOrigin, normalizeEntranceInput(curSnap.opts, false, false))
			}
		} else if winInst || cellInst {
			needOriginStamp = false
		}
		return clock.sample(shared, cell, now, normalizeEntranceInput(curSnap.opts, cellInst, winInst))
	}

	var disSentinel ui.Element
	isDisabledNow := func() bool {
		if disSentinel.Valid() {
			curDisabled = sentinelDisabledNow(host, disSentinel)
		}
		return curDisabled
	}

	var step func(now time.Time, fromFrame bool)

	startLoop := func() {
		if !alive {
			return
		}
		if loop != nil && loop.Running() {
			return
		}
		if loop != nil {
			loop.Stop()
			loop = nil
		}
		var l *ui.FrameLoop
		l = ui.OnFrame(func(f ui.Frame) bool {
			if !alive {
				return false
			}
			winInst := windowInstantNow(curSnap.sysRed, curSnap.winHidden, curSnap.winActive)
			offAfterSeen := seenInView && !curSnap.inView
			cellInst := curSnap.opts.ReduceMotion || isDisabledNow() || offAfterSeen
			p, d := sampleClock(f.Now, cellInst, winInst)
			curProgress = p
			progSig.Set(p)
			if p >= 1 || curSnap.opts.Static || winInst || cellInst || !curSnap.inView {
				if loop == l {
					loop = nil
				}
				return false
			}
			if d > 0 {
				if loop == l {
					loop = nil
				}
				if cancelTimer != nil {
					cancelTimer()
				}
				cancelTimer = c.After(d, func() {
					cancelTimer = nil
					if alive {
						step(c.Now(), true)
					}
				})
				return false
			}
			return true
		})
		loop = l
	}

	step = func(now time.Time, fromFrame bool) {
		if !alive {
			stopScheduling()
			return
		}
		publishGen++
		postStartLoop = false
		winInst := windowInstantNow(curSnap.sysRed, curSnap.winHidden, curSnap.winActive)
		if curSnap.inView {
			seenInView = true
		}
		offAfterSeen := seenInView && !curSnap.inView
		cellInst := curSnap.opts.ReduceMotion || isDisabledNow() || offAfterSeen
		p, delay := sampleClock(now, cellInst, winInst)
		curProgress = p
		progSig.Set(p)

		moving := p < 1 && !curSnap.opts.Static && !winInst && !cellInst && curSnap.inView
		if !moving {
			stopScheduling()
			return
		}
		if delay > 0 {
			if loop != nil {
				loop.Stop()
				loop = nil
			}
			if cancelTimer != nil {
				cancelTimer()
			}
			cancelTimer = c.After(delay, func() {
				cancelTimer = nil
				if alive {
					step(c.Now(), true)
				}
			})
			return
		}
		if cancelTimer != nil {
			cancelTimer()
			cancelTimer = nil
		}
		if fromFrame || curSnap.inView {
			startLoop()
		}
	}

	schedulePostPublish := func(wantStart bool, delay time.Duration) {
		if wantStart {
			postStartLoop = true
			postDelay = delay
		}
		if postPending {
			return
		}
		postPending = true
		gen := publishGen
		c.Post(func() {
			postPending = false
			if !alive || gen != publishGen {
				return
			}
			if progSig.Peek() != curProgress {
				progSig.Set(curProgress)
			}
			if postStartLoop {
				delay := postDelay
				postStartLoop = false
				postDelay = 0
				winInst := windowInstantNow(curSnap.sysRed, curSnap.winHidden, curSnap.winActive)
				offAfterSeen := seenInView && !curSnap.inView
				cellInst := curSnap.opts.ReduceMotion || curDisabled || offAfterSeen
				if curProgress < 1 && !curSnap.opts.Static && !winInst && !cellInst && (curSnap.inView || !seenInView) {
					if delay > 0 {
						if loop != nil {
							loop.Stop()
							loop = nil
						}
						if cancelTimer != nil {
							cancelTimer()
						}
						cancelTimer = c.After(delay, func() {
							cancelTimer = nil
							if alive {
								step(c.Now(), true)
							}
						})
					} else {
						startLoop()
					}
				}
			}
		})
	}

	var inView ui.Reader[bool]
	var probeBox ui.Element
	if host.Valid() {
		inView = host.InView(ui.InViewOptions{})
		disSentinel = mountDisabledSentinel(host)
		// Attach a passive paint probe to observe inherited/late Disabled(true),
		// Context.Instant(), and first-paint origin stamping without mutating
		// reactive signals or starting frame loops synchronously inside Draw.
		var ok bool
		probeBox, ok = tryMountPassiveCanvas(host, probeOverlayStyle)
		if ok {
			probeBox.Draw(func(painter *ui.Painter, _ ui.Rect) {
				if !alive {
					return
				}
				d := painter.Disabled()
				inst := c.Instant()
				if d != curDisabled {
					curDisabled = d
					if d {
						winInst := windowInstantNow(curSnap.sysRed, curSnap.winHidden, curSnap.winActive)
						p, _ := sampleClock(painter.Now(), true, winInst)
						curProgress = p
						stopScheduling()
						if progSig.Peek() != curProgress {
							schedulePostPublish(false, 0)
						}
						return
					}
				}
				if inst {
					p, _ := sampleClock(painter.Now(), curSnap.opts.ReduceMotion || curDisabled, true)
					curProgress = p
					stopScheduling()
					if progSig.Peek() != curProgress {
						schedulePostPublish(false, 0)
					}
					return
				}
				if needOriginStamp && !curSnap.opts.ReduceMotion && !curDisabled && !curSnap.opts.Static {
					winInst := windowInstantNow(curSnap.sysRed, curSnap.winHidden, curSnap.winActive)
					p, delay := sampleClock(painter.Now(), false, winInst)
					curProgress = p
					if p < 1 && !winInst {
						if delay > 0 {
							if cancelTimer != nil {
								cancelTimer()
							}
							cancelTimer = c.After(delay, func() {
								cancelTimer = nil
								if alive {
									step(c.Now(), true)
								}
							})
							if progSig.Peek() != curProgress {
								schedulePostPublish(false, 0)
							}
						} else {
							schedulePostPublish(true, 0)
						}
					} else if progSig.Peek() != curProgress {
						schedulePostPublish(false, 0)
					}
				}
			})
		}
	}

	var prevKey = initOpts.EntranceKey
	var prevReduced = initOpts.ReduceMotion
	first := true
	ui.Watch(func() snap {
		s := snap{
			opts:      initOpts,
			sysRed:    sysReduced.Get(),
			winHidden: winHidden.Get(),
			winActive: winActive.Get(),
		}
		if optsDyn {
			s.opts = readOpts()
		}
		if inView != nil {
			s.inView = inView.Get()
		}
		return s
	}, func(next, prev snap) {
		curSnap = next
		if first {
			first = false
			if !next.inView {
				return
			}
		}
		if next.inView {
			seenInView = true
		}
		winInst := windowInstantNow(next.sysRed, next.winHidden, next.winActive)
		offAfterSeen := seenInView && !next.inView
		cellInst := next.opts.ReduceMotion || curDisabled || offAfterSeen

		keyChanged := next.opts.EntranceKey != prevKey
		prevKey = next.opts.EntranceKey
		prevReduced = next.opts.ReduceMotion
		_ = prevReduced
		if keyChanged && probeBox.Valid() {
			// Ensure the probe paints on the upcoming frame so Context.Instant()
			// (DisableAnimations) is observed synchronously on generation switches.
			probeBox.Repaint()
		}

		// When a live generation key changes between frames (outside paint)
		// while motion is active, defer the new clock origin stamp to the
		// upcoming frame so Frame 0 starts cleanly at progress 0 instead of
		// jumping ahead by one refresh tick.
		if keyChanged && !winInst && !cellInst && !next.opts.Static && next.inView {
			publishGen++
			postStartLoop = false
			needOriginStamp = true
			pendingOrigin = c.Now()
			curProgress = 0
			progSig.Set(0)
			if cancelTimer != nil {
				cancelTimer()
				cancelTimer = nil
			}
			// Do not reuse a Watch-disposed FrameLoop; start fresh for the
			// upcoming frame which will stamp origin at f.Now.
			startLoop()
			return
		}

		// When a watch reruns while a loop was previously created inside Watch,
		// reactive cleanup disposes that loop; clear the reference before step.
		if loop != nil && !loop.Running() {
			loop = nil
		}
		// Do not sample before first paint if still waiting for initial frame.
		if needOriginStamp && !winInst && !cellInst && !next.inView {
			return
		}
		step(c.Now(), false)
	})

	reader := &entranceProgressReader{
		sig: progSig,
		peek: func() float32 {
			return curProgress
		},
	}

	if !optsDyn && host.Valid() {
		key := entranceHostKey{c: c, host: host}
		entranceHostsMu.Lock()
		entranceHosts[key] = reader
		entranceHostsMu.Unlock()
		ui.OnCleanup(func() {
			alive = false
			stopScheduling()
			entranceHostsMu.Lock()
			if entranceHosts[key] == reader {
				delete(entranceHosts, key)
			}
			entranceHostsMu.Unlock()
		})
	} else {
		ui.OnCleanup(func() {
			alive = false
			stopScheduling()
		})
	}

	return reader
}
