package table

import (
	"slices"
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

// entranceHostEntry holds shared timing, progress, and active-driver handoff
// state for all mounted subscribers referencing the same host and options.
type entranceHostEntry struct {
	key           entranceHostKey
	cacheable     bool
	settledConst  bool
	c             *ui.Context
	host          ui.Element
	clock         *tableEntranceClock
	shared        bool
	cell          *tablecore.EntranceCellState
	origin        entranceOrigin
	progSig       *ui.Signal[float32]
	curProgress   float32
	curDisabled   bool
	settledStatic bool
	seenInView    bool
	reader        *entranceProgressReader

	subs   []*entranceSub
	active *entranceSub
}

// entranceSub binds one caller's reactive owner (probes, availability gate,
// watcher, frame loop, and timer) to a shared entranceHostEntry. Only the
// entry's active subscriber drives animation; when it unmounts, ownership
// transfers to the next live subscriber without freezing progress.
type entranceSub struct {
	alive       bool
	disSentinel ui.Element
	probeBox    ui.Element
	onActivate  func()
}

func (e *entranceHostEntry) addSub(sub *entranceSub) {
	e.subs = append(e.subs, sub)
	if e.active == nil {
		e.active = sub
	}
}

func (e *entranceHostEntry) isDisabledNow() bool {
	var sentinel ui.Element
	if e.active != nil && e.active.alive && e.active.disSentinel.Valid() {
		sentinel = e.active.disSentinel
	} else {
		for _, sub := range e.subs {
			if sub.alive && sub.disSentinel.Valid() {
				sentinel = sub.disSentinel
				break
			}
		}
	}
	if sentinel.Valid() {
		e.curDisabled = paintutil.DisabledNow(e.host, sentinel)
	}
	return e.curDisabled
}

func (e *entranceHostEntry) removeSub(sub *entranceSub) {
	sub.alive = false
	if sub.probeBox.Valid() {
		sub.probeBox.Remove()
	}
	if sub.disSentinel.Valid() {
		sub.disSentinel.Remove()
	}
	for i, candidate := range e.subs {
		if candidate == sub {
			e.subs = slices.Delete(e.subs, i, i+1)
			break
		}
	}
	if len(e.subs) == 0 {
		e.active = nil
		if e.cacheable {
			entranceHostsMu.Lock()
			if entranceHosts[e.key] == e {
				delete(entranceHosts, e.key)
			}
			entranceHostsMu.Unlock()
		}
		return
	}
	if e.active != sub {
		return
	}
	var next *entranceSub
	for _, candidate := range e.subs {
		if candidate.alive {
			next = candidate
			break
		}
	}
	e.active = next
	if next == nil || next.onActivate == nil {
		return
	}
	needsSync := e.origin.needStamp || e.curProgress < 1 || (e.progSig != nil && e.progSig.Peek() != e.curProgress)
	if !needsSync {
		return
	}
	e.c.Post(func() {
		if next.alive && e.active == next {
			next.onActivate()
		}
	})
}

var (
	entranceHostsMu sync.Mutex
	entranceHosts   map[entranceHostKey]*entranceHostEntry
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
	var entry *entranceHostEntry
	if cacheable {
		hostKey = makeEntranceHostKey(c, host, o)
		entranceHostsMu.Lock()
		entry = entranceHosts[hostKey]
		entranceHostsMu.Unlock()
	}

	var clock *tableEntranceClock
	var shared bool
	if entry != nil {
		clock, shared = entry.clock, entry.shared
	} else {
		clock, shared = activeTableEntranceClock(c)
		if clock == nil {
			clock = &tableEntranceClock{}
		}
	}

	winHidden := c.WindowHidden()
	winActive := c.WindowActive()
	cellReduced := motion.Reduced()
	readWinRed, readCellRed, peekWinRed, peekCellRed := resolveEntranceReduced(clock, shared, cellReduced)

	windowInstantNow := func(winRed, hidden, active bool) bool {
		return winRed || hidden || !active || c.Instant()
	}

	initKey := readers.PeekText(o.EntranceKey)
	if entry == nil {
		cell := &tablecore.EntranceCellState{}
		initWinInst := windowInstantNow(peekWinRed(), winHidden.Peek(), winActive.Peek())
		initCellInst := !initWinInst && peekCellRed()

		entry = &entranceHostEntry{
			key:       hostKey,
			cacheable: cacheable,
			c:         c,
			host:      host,
			clock:     clock,
			shared:    shared,
			cell:      cell,
		}
		initP := entry.origin.init(
			c, clock, shared, cell,
			o.RowIndex, initKey, o.Duration, o.Stagger,
			initCellInst, initWinInst,
		)
		entry.curProgress = initP
		if o.Static {
			entry.settledStatic = !keyDyn && initP >= 1
		} else if !keyDyn && initP >= 1 {
			entry.settledConst = true
			entry.reader = &entranceProgressReader{peek: func() float32 { return 1 }}
		} else {
			entry.progSig = ui.NewSignal(initP).OwnedWrite()
			entry.reader = &entranceProgressReader{
				sig: entry.progSig,
				peek: func() float32 {
					return entry.curProgress
				},
			}
		}
		if cacheable {
			entranceHostsMu.Lock()
			if entranceHosts == nil {
				entranceHosts = make(map[entranceHostKey]*entranceHostEntry)
			}
			entranceHosts[hostKey] = entry
			entranceHostsMu.Unlock()
		}
	} else if entry.shared {
		// Balance origin.init's join/leave so the shared table clock stays live
		// until the final subscriber on this host unmounts.
		joinedKey := entry.origin.key
		entry.clock.join(joinedKey, false)
		ui.OnCleanup(func() { entry.clock.leave(joinedKey) })
	}

	sub := &entranceSub{
		alive: true,
	}
	entry.addSub(sub)

	// Static cells join the clock generation and sample on demand without
	// registering InView watchers, frame loops, or timers. Each caller gets a
	// lightweight reader bound to its own reactive reduced-motion scope while
	// sharing the host entry's clock, origin, and live disabled probes.
	if o.Static {
		if host.Valid() {
			sub.disSentinel = paintutil.DisabledProbe(host)
		}
		lastKey := initKey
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
				entry.clock.skipInitial = false
				entry.settledStatic = false
				entry.origin.reset(c.Now())
			}
			if entry.settledStatic || entry.clock.skipInitial {
				return 1
			}
			winInst := windowInstantNow(winRed, hidden, active)
			cellInst := (!winInst && cellRed) || entry.isDisabledNow()
			p, _ := entry.origin.sample(
				entry.clock, entry.shared, entry.cell, c.Now(),
				o.RowIndex, key, o.Duration, o.Stagger,
				cellInst, winInst,
			)
			if !keyDyn && p >= 1 {
				entry.settledStatic = true
			}
			return p
		}
		reader := &entranceProgressReader{
			get:  func() float32 { return sampleStatic(true) },
			peek: func() float32 { return sampleStatic(false) },
		}
		ui.OnCleanup(func() {
			entry.removeSub(sub)
		})
		return reader
	}

	// Non-dynamic already-settled host needs zero InView watchers or frames.
	if entry.settledConst {
		ui.OnCleanup(func() {
			entry.removeSub(sub)
		})
		return entry.reader
	}

	isActive := func() bool {
		return sub.alive && entry.active == sub
	}

	var gate *overlay.AvailabilityGate
	if host.Valid() {
		gate = overlay.TrackAvailability(host, nil, nil)
	}
	peekAvailability := func() overlay.Availability {
		if gate == nil {
			return overlay.Availability{}
		}
		return gate.Peek()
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
		return entry.origin.sample(
			entry.clock, entry.shared, entry.cell, now,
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
			if isActive() {
				step(c.Now(), false)
			}
		})
	}

	// Allocate one mount-scoped FrameLoop (initially stopped) so Watch and
	// c.After callbacks only start/stop it without appending cleanup closures.
	loop = ui.OnFrame(func(f ui.Frame) bool {
		if !isActive() {
			return false
		}
		winInst := windowInstantNow(curSnap.winRed, curSnap.winHidden, curSnap.winActive)
		inView := peekInView()
		if inView {
			entry.seenInView = true
		}
		leftView := curSnap.inView && !inView
		cellInst := (!winInst && curSnap.cellRed) || entry.isDisabledNow() || leftView
		p, d := sampleClock(f.Now, cellInst, winInst)
		entry.curProgress = p
		entry.progSig.Set(p)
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
		if !isActive() || loop == nil || loop.Running() {
			return
		}
		loop.Start()
	}

	step = func(now time.Time, leftView bool) {
		if !isActive() {
			stopScheduling()
			return
		}
		publishGen++
		postStartLoop = false
		winInst := windowInstantNow(curSnap.winRed, curSnap.winHidden, curSnap.winActive)
		inView := peekInView()
		if inView {
			entry.seenInView = true
		}
		leftView = leftView || (curSnap.inView && !inView)
		cellInst := (!winInst && curSnap.cellRed) || entry.isDisabledNow() || leftView
		p, delay := sampleClock(now, cellInst, winInst)
		entry.curProgress = p
		entry.progSig.Set(p)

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
			if !isActive() || gen != publishGen {
				return
			}
			if entry.progSig.Peek() != entry.curProgress {
				entry.progSig.Set(entry.curProgress)
			}
			if postStartLoop {
				postStartLoop = false
				winInst := windowInstantNow(curSnap.winRed, curSnap.winHidden, curSnap.winActive)
				leftView := curSnap.inView && !peekInView()
				cellInst := (!winInst && curSnap.cellRed) || entry.curDisabled || leftView
				if entry.curProgress < 1 && !winInst && !cellInst {
					startLoop()
				}
			}
		})
	}

	if host.Valid() {
		sub.disSentinel = paintutil.DisabledProbe(host)
		// Attach a passive paint probe to observe inherited/late Disabled(true),
		// Context.Instant(), and first-paint origin stamping without mutating
		// reactive signals or starting frame loops synchronously inside Draw.
		var ok bool
		sub.probeBox, ok = paintutil.PassiveCanvas(host, paintutil.ProbeStyle)
		if ok {
			sub.probeBox.Draw(func(painter *ui.Painter, _ ui.Rect) {
				if !isActive() {
					return
				}
				d := painter.Disabled()
				inst := c.Instant()
				if d != entry.curDisabled {
					entry.curDisabled = d
				}
				if d {
					if entry.origin.needStamp || entry.curProgress < 1 {
						winInst := windowInstantNow(curSnap.winRed, curSnap.winHidden, curSnap.winActive)
						p, _ := sampleClock(painter.Now(), true, winInst)
						entry.curProgress = p
						stopScheduling()
						if entry.progSig.Peek() != entry.curProgress {
							schedulePostPublish(false)
						}
					}
					return
				}
				if inst {
					p, _ := sampleClock(painter.Now(), curSnap.cellRed || entry.curDisabled, true)
					entry.curProgress = p
					stopScheduling()
					if entry.progSig.Peek() != entry.curProgress {
						schedulePostPublish(false)
					}
					return
				}
				if entry.origin.needStamp && !curSnap.cellRed && !entry.curDisabled {
					winInst := windowInstantNow(curSnap.winRed, curSnap.winHidden, curSnap.winActive)
					p, delay := sampleClock(painter.Now(), false, winInst)
					entry.curProgress = p
					if p < 1 && !winInst {
						if delay > 0 {
							scheduleDelay(delay)
							if entry.progSig.Peek() != entry.curProgress {
								schedulePostPublish(false)
							}
						} else {
							schedulePostPublish(true)
						}
					} else if entry.progSig.Peek() != entry.curProgress {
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
		if next.inView {
			entry.seenInView = true
		}
		curSnap = next
		if first {
			first = false
			if !next.inView {
				return
			}
		}
		if !isActive() {
			prevKey = next.key
			return
		}
		winInst := windowInstantNow(next.winRed, next.winHidden, next.winActive)
		disNow := entry.isDisabledNow()
		cellInst := (!winInst && next.cellRed) || disNow || leftView

		keyChanged := next.key != prevKey
		prevKey = next.key
		if keyChanged {
			entry.clock.skipInitial = false
			entry.seenInView = next.inView
		}
		if keyChanged && sub.probeBox.Valid() {
			// Ensure the probe paints on the upcoming frame so Context.Instant()
			// and any same-batch Disabled changes are observed cleanly.
			sub.probeBox.Repaint()
		}

		// When a live generation key changes between frames while visible and
		// motion is not globally suppressed, defer stamping the new origin to
		// the upcoming frame so Frame 0 starts cleanly at 0 and same-batch
		// enable+key updates resolve against the final Disabled state.
		if keyChanged && !winInst && !next.cellRed && next.inView {
			publishGen++
			postStartLoop = false
			entry.origin.reset(c.Now())
			if cancelTimer != nil {
				cancelTimer()
				cancelTimer = nil
			}
			if !disNow {
				entry.curProgress = 0
				entry.progSig.Set(0)
				startLoop()
			} else if !sub.probeBox.Valid() {
				step(c.Now(), false)
			}
			return
		}

		// Do not sample before first paint if still waiting for initial frame.
		if entry.origin.needStamp && !winInst && !cellInst && !next.inView {
			return
		}
		step(c.Now(), leftView)
	})

	sub.onActivate = func() {
		if !isActive() {
			return
		}
		curSnap.winRed = peekWinRed()
		curSnap.cellRed = peekCellRed()
		curSnap.winHidden = winHidden.Peek()
		curSnap.winActive = winActive.Peek()
		avail := peekAvailability()
		inView := avail.InView
		if inView {
			entry.seenInView = true
			curSnap.inView = true
		}
		if !inView && avail.BeforeLayout {
			return
		}
		winInst := windowInstantNow(curSnap.winRed, curSnap.winHidden, curSnap.winActive)
		leftView := entry.seenInView && !inView
		disNow := entry.isDisabledNow()
		cellInst := (!winInst && curSnap.cellRed) || disNow || leftView
		if entry.origin.needStamp && !winInst && !cellInst {
			if !inView {
				return
			}
			if sub.probeBox.Valid() {
				sub.probeBox.Repaint()
				return
			}
		}
		step(c.Now(), leftView)
	}

	ui.OnCleanup(func() {
		stopScheduling()
		entry.removeSub(sub)
	})

	return entry.reader
}
