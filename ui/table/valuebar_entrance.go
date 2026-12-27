package table

import (
	"sync"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/tablecore"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
)

const (
	valueBarEntranceDuration = 2100 * time.Millisecond
	valueBarStaggerStep      = 200 * time.Millisecond
)

// ValueBarEntranceOptions configures one-shot entrance progress for ValueBarCell
// and custom numeric cells. A Table synchronizes cells on its shared clock.
// Reduced motion is inherited from theme.WithReducedMotion, motion.Adopt, and
// system preferences.
type ValueBarEntranceOptions struct {
	// RowIndex optionally staggers the one-shot entrance delay (capped at 8
	// rows). Negative values disable stagger delay.
	RowIndex int
	// EntranceKey identifies the generation. A changed key restarts the table
	// clock when motion is enabled. Locally reduced cells leave it running.
	EntranceKey prop.Text
	// Duration optionally overrides the one-shot entrance duration. Nonpositive
	// values use the default (2100ms).
	Duration time.Duration
	// Stagger optionally overrides the per-row entrance stagger delay (capped at
	// 8 rows). Zero uses the default (200ms); negative values disable stagger.
	Stagger time.Duration
	// Static marks a cell whose visual output does not vary during entrance (for
	// example a known zero or unknown value) so it joins the table's entrance
	// generation without scheduling animation frames on its own.
	Static bool
}

// entranceProgressReader provides a live Peek value (including synchronous
// disabled snaps and static clock sampling) while subscribing reactive callers
// via the underlying signal or live getter.
type entranceProgressReader struct {
	sig  *ui.Signal[float32]
	get  func() float32
	peek func() float32
}

// Get reads the current entrance progress and tracks dependencies.
func (r entranceProgressReader) Get() float32 {
	if r.sig != nil {
		return r.sig.Get()
	}
	if r.get != nil {
		return r.get()
	}
	if r.peek != nil {
		return r.peek()
	}
	return 1
}

// Peek reads the current entrance progress without subscribing.
func (r entranceProgressReader) Peek() float32 {
	if r.peek != nil {
		return r.peek()
	}
	if r.sig != nil {
		return r.sig.Peek()
	}
	return 1
}

// entranceHostKey shares one entrance sampling state per host element when
// ValueBarEntranceProgress is called multiple times on the same host with
// equivalent timing and scheduling options.
type entranceHostKey struct {
	c        *ui.Context
	host     ui.Element
	duration time.Duration
	stagger  time.Duration
	rowIndex int
	static   bool
}

func makeEntranceHostKey(c *ui.Context, host ui.Element, o ValueBarEntranceOptions) entranceHostKey {
	norm := normalizeEntranceInput(o.RowIndex, "", o.Duration, o.Stagger, false, false)
	rowIdx := 0
	if norm.Stagger > 0 && o.RowIndex > 0 {
		rowIdx = min(o.RowIndex, 8)
	}
	return entranceHostKey{
		c:        c,
		host:     host,
		duration: norm.Duration,
		stagger:  norm.Stagger,
		rowIndex: rowIdx,
		static:   o.Static,
	}
}

var (
	entranceHostsMu sync.Mutex
	entranceHosts   map[entranceHostKey]*entranceProgressReader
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
func ValueBarEntranceProgress(host ui.Element, o ValueBarEntranceOptions) ui.Reader[float32] {
	return mountValueBarEntranceProgress(host, o)
}

func mountValueBarEntranceProgress(host ui.Element, o ValueBarEntranceOptions) ui.Reader[float32] {
	c := ui.Current()
	keyDyn := o.EntranceKey != nil

	var hostKey entranceHostKey
	cacheable := !keyDyn && host.Valid()
	if cacheable {
		hostKey = makeEntranceHostKey(c, host, o)
		entranceHostsMu.Lock()
		existing := entranceHosts[hostKey]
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
	cellReduced := motion.Reduced()
	readWinRed, readCellRed, peekWinRed, peekCellRed := resolveEntranceReduced(clock, shared, cellReduced)

	windowInstantNow := func(winRed, hidden, active bool) bool {
		return winRed || hidden || !active || c.Instant()
	}

	initKey := readers.PeekText(o.EntranceKey)
	initWinInst := windowInstantNow(peekWinRed(), winHidden.Peek(), winActive.Peek())
	initCellInst := !initWinInst && peekCellRed()

	var origin entranceOrigin
	initP := origin.init(
		c, clock, shared, cell,
		o.RowIndex, initKey, o.Duration, o.Stagger,
		initCellInst, initWinInst,
	)

	cacheReader := func(reader *entranceProgressReader, onCleanup func()) *entranceProgressReader {
		if cacheable {
			entranceHostsMu.Lock()
			if entranceHosts == nil {
				entranceHosts = make(map[entranceHostKey]*entranceProgressReader)
			}
			entranceHosts[hostKey] = reader
			entranceHostsMu.Unlock()
			ui.OnCleanup(func() {
				if onCleanup != nil {
					onCleanup()
				}
				entranceHostsMu.Lock()
				if entranceHosts[hostKey] == reader {
					delete(entranceHosts, hostKey)
				}
				entranceHostsMu.Unlock()
			})
		} else if onCleanup != nil {
			ui.OnCleanup(onCleanup)
		}
		return reader
	}

	var curDisabled bool
	var disSentinel ui.Element
	isDisabledNow := func() bool {
		if disSentinel.Valid() {
			curDisabled = paintutil.DisabledNow(host, disSentinel)
		}
		return curDisabled
	}

	// Static cells join the clock generation and sample on demand without
	// registering InView watchers, frame loops, or timers.
	if o.Static {
		if host.Valid() {
			disSentinel = paintutil.DisabledProbe(host)
		}
		lastKey := initKey
		settledStatic := !keyDyn && initP >= 1
		sampleStatic := func(track bool) float32 {
			var key string
			var winRed, cellRed, hidden, active bool
			if track {
				key = prop.ReadText(o.EntranceKey)
				winRed = readWinRed()
				cellRed = readCellRed()
				hidden = winHidden.Get()
				active = winActive.Get()
			} else {
				key = readers.PeekText(o.EntranceKey)
				winRed = peekWinRed()
				cellRed = peekCellRed()
				hidden = winHidden.Peek()
				active = winActive.Peek()
			}
			if key != lastKey {
				lastKey = key
				clock.skipInitial = false
				settledStatic = false
				origin.reset(c.Now())
			}
			if settledStatic || clock.skipInitial {
				return 1
			}
			winInst := windowInstantNow(winRed, hidden, active)
			cellInst := (!winInst && cellRed) || isDisabledNow()
			p, _ := origin.sample(
				clock, shared, cell, c.Now(),
				o.RowIndex, key, o.Duration, o.Stagger,
				cellInst, winInst,
			)
			if !keyDyn && p >= 1 {
				settledStatic = true
			}
			return p
		}
		reader := &entranceProgressReader{
			get:  func() float32 { return sampleStatic(true) },
			peek: func() float32 { return sampleStatic(false) },
		}
		return cacheReader(reader, nil)
	}

	// Non-dynamic already-settled host needs zero InView watchers or frames.
	if !keyDyn && initP >= 1 {
		return cacheReader(&entranceProgressReader{peek: func() float32 { return 1 }}, nil)
	}

	progSig := ui.NewSignal(initP).OwnedWrite()
	curProgress := initP
	alive := true
	var gate *overlay.AvailabilityGate
	if host.Valid() {
		gate = overlay.TrackAvailability(host, nil, nil)
	}
	peekInView := func() bool { return gate != nil && gate.Peek().InView }
	var cancelTimer func()
	var loop *ui.FrameLoop
	var publishGen uint64
	var postPending bool
	var postStartLoop bool

	stopScheduling := func() {
		postStartLoop = false
		if cancelTimer != nil {
			cancelTimer()
			cancelTimer = nil
		}
		if loop != nil {
			loop.Stop()
		}
	}

	type snap struct {
		key       string
		winRed    bool
		cellRed   bool
		winHidden bool
		winActive bool
		inView    bool
	}

	curSnap := snap{
		key:       initKey,
		winRed:    peekWinRed(),
		cellRed:   peekCellRed(),
		winHidden: winHidden.Peek(),
		winActive: winActive.Peek(),
	}

	sampleClock := func(now time.Time, cellInst, winInst bool) (float32, time.Duration) {
		return origin.sample(
			clock, shared, cell, now,
			o.RowIndex, curSnap.key, o.Duration, o.Stagger,
			cellInst, winInst,
		)
	}

	var step func(now time.Time, leftView bool)

	scheduleDelay := func(d time.Duration) {
		if loop != nil {
			loop.Stop()
		}
		if cancelTimer != nil {
			cancelTimer()
		}
		cancelTimer = c.After(d, func() {
			cancelTimer = nil
			if alive {
				step(c.Now(), false)
			}
		})
	}

	// Allocate one mount-scoped FrameLoop (initially stopped) so Watch and
	// c.After callbacks only start/stop it without appending cleanup closures.
	loop = ui.OnFrame(func(f ui.Frame) bool {
		if !alive {
			return false
		}
		winInst := windowInstantNow(curSnap.winRed, curSnap.winHidden, curSnap.winActive)
		inView := peekInView()
		leftView := curSnap.inView && !inView
		cellInst := (!winInst && curSnap.cellRed) || isDisabledNow() || leftView
		p, d := sampleClock(f.Now, cellInst, winInst)
		curProgress = p
		progSig.Set(p)
		if p >= 1 || winInst || cellInst || !inView {
			return false
		}
		if d > 0 {
			scheduleDelay(d)
			return false
		}
		return true
	})
	loop.Stop()

	startLoop := func() {
		if !alive || loop == nil || loop.Running() {
			return
		}
		loop.Start()
	}

	step = func(now time.Time, leftView bool) {
		if !alive {
			stopScheduling()
			return
		}
		publishGen++
		postStartLoop = false
		winInst := windowInstantNow(curSnap.winRed, curSnap.winHidden, curSnap.winActive)
		inView := peekInView()
		leftView = leftView || (curSnap.inView && !inView)
		cellInst := (!winInst && curSnap.cellRed) || isDisabledNow() || leftView
		p, delay := sampleClock(now, cellInst, winInst)
		curProgress = p
		progSig.Set(p)

		moving := p < 1 && !winInst && !cellInst && inView
		if !moving {
			stopScheduling()
			return
		}
		if delay > 0 {
			scheduleDelay(delay)
			return
		}
		if cancelTimer != nil {
			cancelTimer()
			cancelTimer = nil
		}
		startLoop()
	}

	schedulePostPublish := func(wantStart bool) {
		if wantStart {
			postStartLoop = true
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
				postStartLoop = false
				winInst := windowInstantNow(curSnap.winRed, curSnap.winHidden, curSnap.winActive)
				leftView := curSnap.inView && !peekInView()
				cellInst := (!winInst && curSnap.cellRed) || curDisabled || leftView
				if curProgress < 1 && !winInst && !cellInst {
					startLoop()
				}
			}
		})
	}

	var probeBox ui.Element
	if host.Valid() {
		disSentinel = paintutil.DisabledProbe(host)
		// Attach a passive paint probe to observe inherited/late Disabled(true),
		// Context.Instant(), and first-paint origin stamping without mutating
		// reactive signals or starting frame loops synchronously inside Draw.
		var ok bool
		probeBox, ok = paintutil.PassiveCanvas(host, paintutil.ProbeStyle)
		if ok {
			probeBox.Draw(func(painter *ui.Painter, _ ui.Rect) {
				if !alive {
					return
				}
				d := painter.Disabled()
				inst := c.Instant()
				if d != curDisabled {
					curDisabled = d
				}
				if d {
					if origin.needStamp || curProgress < 1 {
						winInst := windowInstantNow(curSnap.winRed, curSnap.winHidden, curSnap.winActive)
						p, _ := sampleClock(painter.Now(), true, winInst)
						curProgress = p
						stopScheduling()
						if progSig.Peek() != curProgress {
							schedulePostPublish(false)
						}
					}
					return
				}
				if inst {
					p, _ := sampleClock(painter.Now(), curSnap.cellRed || curDisabled, true)
					curProgress = p
					stopScheduling()
					if progSig.Peek() != curProgress {
						schedulePostPublish(false)
					}
					return
				}
				if origin.needStamp && !curSnap.cellRed && !curDisabled {
					winInst := windowInstantNow(curSnap.winRed, curSnap.winHidden, curSnap.winActive)
					p, delay := sampleClock(painter.Now(), false, winInst)
					curProgress = p
					if p < 1 && !winInst {
						if delay > 0 {
							scheduleDelay(delay)
							if progSig.Peek() != curProgress {
								schedulePostPublish(false)
							}
						} else {
							schedulePostPublish(true)
						}
					} else if progSig.Peek() != curProgress {
						schedulePostPublish(false)
					}
				}
			})
		}
	}

	prevKey := initKey
	first := true
	readers.WatchAny(func() any {
		s := snap{
			key:       prop.ReadText(o.EntranceKey),
			winRed:    readWinRed(),
			cellRed:   readCellRed(),
			winHidden: winHidden.Get(),
			winActive: winActive.Get(),
		}
		s.inView = gate != nil && gate.Get().InView
		return s
	}, func(raw, _ any) {
		next := raw.(snap)
		// An unpainted or zero-width host may never have entered the view.
		// Only an actual exit settles its pending generation.
		leftView := curSnap.inView && !next.inView
		curSnap = next
		if first {
			first = false
			if !next.inView {
				return
			}
		}
		winInst := windowInstantNow(next.winRed, next.winHidden, next.winActive)
		disNow := isDisabledNow()
		cellInst := (!winInst && next.cellRed) || disNow || leftView

		keyChanged := next.key != prevKey
		prevKey = next.key
		if keyChanged {
			clock.skipInitial = false
		}
		if keyChanged && probeBox.Valid() {
			// Ensure the probe paints on the upcoming frame so Context.Instant()
			// and any same-batch Disabled changes are observed cleanly.
			probeBox.Repaint()
		}

		// When a live generation key changes between frames while visible and
		// motion is not globally suppressed, defer stamping the new origin to
		// the upcoming frame so Frame 0 starts cleanly at 0 and same-batch
		// enable+key updates resolve against the final Disabled state.
		if keyChanged && !winInst && !next.cellRed && next.inView {
			publishGen++
			postStartLoop = false
			origin.reset(c.Now())
			if cancelTimer != nil {
				cancelTimer()
				cancelTimer = nil
			}
			if !disNow {
				curProgress = 0
				progSig.Set(0)
				startLoop()
			} else if !probeBox.Valid() {
				step(c.Now(), false)
			}
			return
		}

		// Do not sample before first paint if still waiting for initial frame.
		if origin.needStamp && !winInst && !cellInst && !next.inView {
			return
		}
		step(c.Now(), leftView)
	})

	reader := &entranceProgressReader{
		sig: progSig,
		peek: func() float32 {
			return curProgress
		},
	}

	return cacheReader(reader, func() {
		alive = false
		stopScheduling()
	})
}
