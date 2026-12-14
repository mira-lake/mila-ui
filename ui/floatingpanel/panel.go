package floatingpanel

import (
	"math"
	"strconv"
	"time"

	"github.com/egoist/mygo/plugins/glass"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/floatingpanelcore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/overlaychrome"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	backdropBlurRadius float32 = 3
	exitMotionDuration         = overlay.ExitDuration
)

var (
	backdropEnterAnim = ui.Animation{Duration: 150 * time.Millisecond, Ease: ui.EaseOut}
	cardEnterAnim     = ui.Animation{Spring: ui.SpringOptions{Duration: 230 * time.Millisecond, Bounce: 0.04}}
	panelExitAnim     = ui.Animation{Duration: exitMotionDuration, Ease: ui.EaseIn}
)

// TriggerOptions configures a Trigger button for a floating panel.
// Style controls the button appearance; Icon is optional. Anchor optionally
// supplies a caller-retained *Anchor to bind to this trigger: when nil, Trigger
// binds state.Anchor(), which supports at most one mounted default Trigger per
// State. Pass distinct *Anchor instances when mounting multiple triggers that
// share one State. OnOpen overrides the default state.Open call when the caller
// needs to initialize draft state first.
type TriggerOptions struct {
	Style  button.Style
	Icon   *ui.SVG
	Anchor *Anchor
	OnOpen func()
}

// PanelOptions configures an anchored floating panel surface.
// Width defaults to 360 DIP and clamps to the viewport with 12 DIP edge margins.
// Backdrop defaults to BackdropScrim. Floating surfaces inherit the current
// appearance and ambient reduced-motion preference.
//
// FallbackFocus optionally supplies a mounted *Anchor to receive focus on close
// if the active anchor is unmounted or disabled (otherwise Panel falls back to
// State.Anchor() when distinct and mounted, or leaves focus unforced without
// queueing a pending request on an absent anchor).
//
// Configure optionally customizes the mounted dialog element once per open
// session without retaining it across unmounts.
//
// OnClose is invoked at most once per open-to-close transition on every close
// path: Cancel, header close, Escape, backdrop click, accepted or unchanged
// TextPanel confirmation, programmatic State.Close(), unavailable owner/anchor
// retirement, and Source.ID replacement. It is not invoked when validation
// fails and keeps the panel open.
type PanelOptions struct {
	Title           prop.Text
	Subtitle        prop.Text
	Icon            *ui.SVG
	Width           float32
	Placement       Placement
	Backdrop        BackdropStyle
	ShowCloseButton bool
	FallbackFocus   *Anchor
	Configure       func(panel ui.Element)
	OnClose         func()
}

func toCorePlacement(p Placement) floatingpanelcore.Placement {
	switch p {
	case PlacementBelow:
		return floatingpanelcore.PlacementBelow
	case PlacementAbove:
		return floatingpanelcore.PlacementAbove
	case PlacementEnd:
		return floatingpanelcore.PlacementEnd
	default:
		return floatingpanelcore.PlacementAuto
	}
}

// Trigger renders a button bound to o.Anchor when non-nil, or to state.Anchor()
// otherwise. Because each Anchor tracks one mounted control at a time, mount at
// most one default Trigger (o.Anchor == nil) per State, or pass a distinct
// caller-retained *Anchor for each trigger sharing state. Clicking it invokes
// o.OnOpen when supplied, or opens state anchored to this button. Passing a nil
// state returns an empty element.
func Trigger[S ui.StringValue](state *State, label S, o TriggerOptions) ui.Element {
	return mountTrigger(state, readers.StringGetter(label), o)
}

func mountTrigger(state *State, label func() string, o TriggerOptions) ui.Element {
	if state == nil {
		return ui.Element{}
	}
	var iconFn func() *ui.SVG
	if o.Icon != nil {
		icon := o.Icon
		iconFn = func() *ui.SVG { return icon }
	}
	btn := button.Button(label, button.Options{
		Style: o.Style,
		Icon:  iconFn,
	})
	if !btn.Valid() {
		return btn
	}

	anchor := o.Anchor
	if anchor == nil {
		anchor = state.Anchor()
	}
	anchor.Bind(btn)

	attachGuardedClick(
		btn,
		func() bool {
			return anchor.Element() != btn || anchor.disabledNow()
		},
		func() (uint64, uint64, bool) {
			return state.core.OpenGeneration(), 0, false
		},
		false,
		nil,
		func() {
			if o.OnOpen != nil {
				o.OnOpen()
				return
			}
			state.Open(anchor)
		},
	)
	return btn
}

// Panel renders an anchored, position-aware floating panel while state is open
// or finishing its inert paint-only closing glide. Mount once in the view so
// exit motion, OnClose notification, and focus return run cleanly.
//
// While open, Panel establishes a modal overlay scope with Escape and
// outside-click dismissal, keeps header and footer stationary around a
// scrolling body, and clamps to the viewport using current layout height.
// A hidden, disabled, removed or scrolled-away anchor dismisses the panel.
// An edit stays open when shrinking the window puts its anchor outside the
// viewport. The moment close begins, Panel releases the modal scope and
// restores focus immediately while the visual copy glides out inertly via
// paint-only LivePose and LiveOpacity without rebuilding the surrounding tree.
// Passing a nil state returns an empty element.
func Panel(state *State, o PanelOptions, body, footer func()) ui.Element {
	return buildPanel(state, o, body, footer, nil)
}

func buildPanel(state *State, o PanelOptions, body, footer func(), text *textPanelHooks) ui.Element {
	if state == nil {
		return ui.Element{}
	}
	c := ui.Current()

	// Owner lives in the caller's tree to detect ancestor hide/disable/unmount
	// and enclosing theme/direction scopes. Never bind internal Disabled here so
	// caller-chained .Disabled(true) on the returned element is preserved.
	owner := paintutil.InertOwner()
	effDis := paintutil.EffectiveDisabled(owner)
	syncProbe := paintutil.DisabledProbe(owner)
	tokens := paintutil.ObserveTheme(owner)
	if sc, ok := tokens.(paintutil.ScopedTokens); ok {
		tokens = sc.WithPreferences(c)
	}
	ownerInView := owner.InView(ui.InViewOptions{})
	ownerInViewMargin := owner.InView(ui.InViewOptions{
		Margin: s.Edges{Right: shrinkGraceMargin, Bottom: shrinkGraceMargin},
	})
	reducedMemo := motion.Reduced(false)
	ownerDisabledNow := func() bool {
		return paintutil.DisabledNow(owner, syncProbe)
	}

	owner.Children(func() {
		mountPanelState(panelStateDeps{
			c:                 c,
			owner:             owner,
			ownerInView:       ownerInView,
			ownerInViewMargin: ownerInViewMargin,
			ownerDisabledNow:  ownerDisabledNow,
			effectiveDis:      effDis,
			tokens:            tokens,
			reducedMemo:       reducedMemo,
			st:                state,
			opts:              o,
			body:              body,
			footer:            footer,
			text:              text,
		})
	})

	return owner
}

type panelStateDeps struct {
	c                 *ui.Context
	owner             ui.Element
	ownerInView       ui.Reader[bool]
	ownerInViewMargin ui.Reader[bool]
	ownerDisabledNow  func() bool
	effectiveDis      ui.Reader[bool]
	tokens            ui.Reader[*theme.Tokens]
	reducedMemo       ui.Reader[bool]
	st                *State
	opts              PanelOptions
	body              func()
	footer            func()
	text              *textPanelHooks
}

type overlaySessionKey struct {
	keyToken uint64
	openGen  uint64
}

// String returns the compact key shown in the automation tree.
func (k overlaySessionKey) String() string {
	return "fp-session-" + strconv.FormatUint(k.keyToken, 10) + "-" + strconv.FormatUint(k.openGen, 10)
}

func deliverCloses(st *State, onClose func()) {
	if st == nil {
		return
	}
	n := st.core.DrainPendingCloses()
	for range n {
		if onClose != nil {
			onClose()
		}
	}
}

func requestCloseFocus(st *State, fallback *Anchor, first int) {
	if st == nil {
		return
	}
	anchors := [3]*Anchor{st.activeAnchor, fallback, &st.anchor}
	var candidates [3]floatingpanelcore.FocusCandidate
	for i, a := range anchors {
		if a == nil {
			continue
		}
		dup := false
		for j := range i {
			if anchors[j] == a {
				dup = true
				break
			}
		}
		cand := floatingpanelcore.FocusCandidate{Present: true, Duplicate: dup}
		if !dup {
			if el := a.Element(); el.Valid() {
				cand.Resolved = true
				cand.Disabled = a.disabledNow()
			} else {
				cand.Bounds = toCoreRect(a.Bounds())
			}
		}
		candidates[i] = cand
	}
	if idx, ok := st.core.SelectFocusCandidate(candidates, first); ok {
		a := anchors[idx]
		if a.Focus() {
			st.pendingFocus = nil
			return
		}
		// Focus did not take immediately (for example target disabled or not
		// focusable); try remaining fallback candidates right away.
		if nextIdx, ok2 := st.core.SelectFocusCandidate(candidates, st.core.FocusReturnNext()); ok2 {
			anchors[nextIdx].Focus()
		}
	}
}

func mountPanelState(d panelStateDeps) {
	c := d.c
	st := d.st
	alive := true

	if d.text != nil {
		initSrc := *d.text.source.Peek()
		st.core.SyncSource(toCoreSource(initSrc))
	}

	st.anchor.ensureSig()
	if a := st.activeAnchor; a != nil {
		a.ensureSig()
	}
	verSig := st.verSignal()
	openMemo := ui.NewMemo(func() bool {
		_ = verSig.Get()
		return st.core.IsOpen()
	})
	epochMemo := ui.NewMemo(func() uint64 {
		_ = verSig.Get()
		return st.core.Epoch()
	})
	anchorMemo := ui.NewMemo(func() *Anchor {
		_ = verSig.Get()
		return st.activeAnchor
	})
	closeSeqMemo := ui.NewMemo(func() uint64 {
		_ = verSig.Get()
		return st.closeSeq
	})
	bodyScroll := st.scrollState()
	winSize := c.Size()
	winHidden := c.WindowHidden()
	winActive := c.WindowActive()
	dirReader := mount.WatchDirection(c, d.owner)

	keyToken := st.core.EnsureKeyToken()

	// Retire this state cleanly on unmount unless superseded.
	mount.Bind(st, func(old *State) {
		old.markOwnerUnavailable()
		deliverCloses(old, d.opts.OnClose)
	})

	var cancelExitTimer func()
	stopExitTimer := func() {
		if cancelExitTimer != nil {
			cancelExitTimer()
			cancelExitTimer = nil
		}
	}

	ui.OnCleanup(func() {
		alive = false
		stopExitTimer()
	})

	// Reactive source sync for TextPanel.
	if d.text != nil {
		srcInit := false
		readers.WatchSnapshot(d.text.source.Get, func(next, _ *Source) {
			if !alive {
				return
			}
			if !srcInit {
				srcInit = true
				st.syncSignals()
				return
			}
			st.syncSource(*next)
		})
	}

	// Deliver OnClose notifications once per open-to-close transition, including
	// close+reopen pairs that occurred before mount or between frames.
	ui.Watch(closeSeqMemo.Get, func(_, _ uint64) {
		if !alive {
			return
		}
		deliverCloses(st, d.opts.OnClose)
	})

	// Track whether the overlay is currently mounted (either open or gliding out).
	initOpen := st.core.IsOpen() && !winHidden.Peek() && !d.ownerDisabledNow()
	presentSig := ui.NewSignal(initOpen)
	if !initOpen && st.core.IsOpen() {
		if winHidden.Peek() {
			st.core.SuspendHidden()
			st.cancelFocusSlots()
		} else if d.ownerDisabledNow() {
			st.markOwnerUnavailable()
			deliverCloses(st, d.opts.OnClose)
		}
	}

	initGen := st.core.OpenGeneration()
	openGenSig := ui.NewSignal(initGen)

	// Track committed anchor bounds & measured panel height for live layout.
	var initAnchorRect ui.Rect
	if a := st.activeAnchor; a != nil && a.Valid() {
		initAnchorRect = a.Bounds()
	}
	anchorRectSig := ui.NewSignal(initAnchorRect)
	panelHeightSig := ui.NewSignal(st.core.LastPanelHeight())

	// Track owner/anchor visibility after initial layout.
	ownerSeenInView := d.ownerInView.Peek()
	var anchorSeenInView bool
	var anchorSeenValid bool
	if a := st.activeAnchor; a != nil && a.Valid() {
		anchorSeenValid = true
		anchorSeenInView = a.inViewNow()
	}

	// Painted session gate: keyboard Escape / Enter are only accepted once the
	// current (gen, epoch) has painted at least once so stale input from a
	// previous session or draft cannot act on a freshly swapped one.
	var (
		paintedGen   uint64
		paintedEpoch uint64
	)

	finishExit := func(gen uint64) {
		stopExitTimer()
		if !alive {
			return
		}
		if !st.core.IsOpen() && st.core.OpenGeneration() == gen {
			st.core.ClosingRemaining(true, c.Now())
			if presentSig.Peek() {
				presentSig.Set(false)
			}
		}
	}

	type lifeEnv struct {
		open      bool
		gen       uint64
		reduced   bool
		hidden    bool
		active    bool
		ownerDis  bool
		ownerIV   bool
		ownerIVM  bool
		anchor    *Anchor
		anchorEl  ui.Element
		anchorDis bool
		anchorIV  bool
		anchorIVM bool
		anchorSz  ui.Size
	}

	lifeMemo := ui.NewMemoFunc(func() *lifeEnv {
		_ = verSig.Get()
		a := st.activeAnchor
		var aEl ui.Element
		var aDis, aIV, aIVM bool
		var aSz ui.Size
		if a != nil {
			aEl = a.elementGet()
			if aEl.Valid() {
				aDis = a.disabledGet()
				if a.inView != nil {
					aIV = a.inView.Get()
				}
				if a.inViewMargin != nil {
					aIVM = a.inViewMargin.Get()
				}
				aSz = aEl.Size().Get()
			}
		}
		return &lifeEnv{
			open:      st.core.IsOpen(),
			gen:       st.core.OpenGeneration(),
			reduced:   d.reducedMemo.Get(),
			hidden:    winHidden.Get(),
			active:    winActive.Get(),
			ownerDis:  d.effectiveDis.Get(),
			ownerIV:   d.ownerInView.Get(),
			ownerIVM:  d.ownerInViewMargin.Get(),
			anchor:    a,
			anchorEl:  aEl,
			anchorDis: aDis,
			anchorIV:  aIV,
			anchorIVM: aIVM,
			anchorSz:  aSz,
		}
	}, func(a, b *lifeEnv) bool { return *a == *b })

	checkAvailability := func(env *lifeEnv, enforceInitial bool) bool {
		if !st.core.IsOpen() {
			return false
		}
		curWinSz := winSize.Peek()
		ownerDis := d.ownerDisabledNow()
		if ownerDis {
			st.markOwnerUnavailable()
			return false
		}
		if env.ownerIV {
			ownerSeenInView = true
		}
		if ownerSeenInView || enforceInitial {
			oSnap, oOK := evalAnchorElement(curWinSz, d.owner, ownerDis, env.ownerIV, env.ownerIVM, false, st.core.LastOwner())
			if !oOK {
				st.markOwnerUnavailable()
				return false
			}
			st.core.SetLastOwner(oSnap)
		}
		if env.anchor == nil {
			return true
		}
		if env.anchorEl.Valid() {
			anchorSeenValid = true
			if env.anchorIV {
				anchorSeenInView = true
			}
		}
		anchorDis := env.anchorEl.Valid() && env.anchor.disabledNow()
		if anchorDis {
			st.markAnchorLost()
			return false
		}
		if anchorSeenValid && !env.anchorEl.Valid() {
			st.markAnchorLost()
			return false
		}
		if env.anchorEl.Valid() && (anchorSeenInView || enforceInitial) {
			aSnap, aOK := evalAnchorElement(curWinSz, env.anchorEl, anchorDis, env.anchorIV, env.anchorIVM, true, st.core.LastAnchor())
			if !aOK {
				st.markAnchorLost()
				return false
			}
			st.core.SetLastAnchor(aSnap)
			if r := env.anchorEl.Bounds(); r != anchorRectSig.Peek() {
				anchorRectSig.Set(r)
			}
		}
		return true
	}

	// Keep snapshots monotonic on viewport growth without overwriting pre-shrink
	// dimensions before layout and InView commit a shrink frame.
	resizeInit := false
	prevWinSz := winSize.Peek()
	readers.WatchUint64(func() uint64 {
		sz := winSize.Get()
		return uint64(math.Float32bits(sz.Width))<<32 | uint64(math.Float32bits(sz.Height))
	}, func(_, _ uint64) {
		if !alive {
			return
		}
		next := winSize.Peek()
		prev := prevWinSz
		prevWinSz = next
		if !resizeInit {
			resizeInit = true
			return
		}
		if !st.core.IsOpen() {
			return
		}
		if next.Width <= prev.Width && next.Height <= prev.Height {
			return
		}
		if lo := st.core.LastOwner(); lo != (floatingpanelcore.AnchorSnapshot{}) {
			lo.WindowW = max(lo.WindowW, next.Width)
			lo.WindowH = max(lo.WindowH, next.Height)
			st.core.SetLastOwner(lo)
		}
		if la := st.core.LastAnchor(); la != (floatingpanelcore.AnchorSnapshot{}) {
			la.WindowW = max(la.WindowW, next.Width)
			la.WindowH = max(la.WindowH, next.Height)
			st.core.SetLastAnchor(la)
		}
	})

	// Schedule first-layout availability verification inside a keyed child mount
	// scope so AfterFirstLayout is never created inside a Watch callback and
	// schedules zero frames when closed or already visible.
	firstCheckSeqSig := ui.NewSignal(uint64(0))
	var firstCheckSeq uint64
	var firstCheckTargetGen uint64
	cancelFirstCheck := func() {
		firstCheckTargetGen = 0
		if firstCheckSeqSig.Peek() != 0 {
			firstCheckSeqSig.Set(0)
		}
	}
	scheduleFirstAvailabilityCheck := func(gen uint64) {
		firstCheckSeq++
		firstCheckTargetGen = gen
		firstCheckSeqSig.Set(firstCheckSeq)
	}
	showFirstCheck := ui.NewMemo(func() bool { return firstCheckSeqSig.Get() != 0 })
	ui.Show(showFirstCheck, func() {
		mount.KeyedUint64(firstCheckSeqSig.Get, func(seq uint64) {
			targetGen := firstCheckTargetGen
			mount.AfterFirstLayout(func() {
				if !alive || firstCheckSeqSig.Peek() != seq || !st.core.IsOpen() || st.core.OpenGeneration() != targetGen {
					return
				}
				firstCheckTargetGen = 0
				firstCheckSeqSig.Set(0)
				checkAvailability(lifeMemo.Peek(), true)
			})
		})
	})

	lastGen := initGen
	lifeWatchInit := false
	readers.WatchSnapshot(lifeMemo.Get, func(next, _ *lifeEnv) {
		if !alive {
			return
		}
		if !lifeWatchInit {
			lifeWatchInit = true
			if next.open && !next.hidden {
				if checkAvailability(next, false) && (!ownerSeenInView || (next.anchor != nil && next.anchorEl.Valid() && !anchorSeenInView)) {
					scheduleFirstAvailabilityCheck(next.gen)
				}
			}
			return
		}

		// Window hidden suspends native presentation while preserving open/draft.
		if next.hidden {
			cancelFirstCheck()
			stopExitTimer()
			st.core.SuspendHidden()
			st.cancelFocusSlots()
			if presentSig.Peek() {
				presentSig.Set(false)
			}
			return
		}

		// Cancel any pending focus from a prior close when reopening.
		if st.cancelFocus != nil {
			st.cancelFocus.cancelFocus()
			st.cancelFocus = nil
		}

		// New open generation resets anchor-seen trackers, binds fresh TextPanel
		// source/draft before overlay mount, and updates layout snapshots.
		if next.gen != lastGen {
			lastGen = next.gen
			cancelFirstCheck()
			stopExitTimer()
			ownerSeenInView = next.ownerIV
			anchorSeenValid = next.anchorEl.Valid()
			anchorSeenInView = next.anchorIV
			if next.open && d.text != nil {
				st.syncSource(*d.text.source.Peek())
			}
			if next.anchorEl.Valid() {
				anchorRectSig.Set(next.anchorEl.Bounds())
			} else {
				anchorRectSig.Set(ui.Rect{})
			}
			panelHeightSig.Set(st.core.LastPanelHeight())
			openGenSig.Set(next.gen)
		}

		if next.open {
			stopExitTimer()
			if !checkAvailability(next, false) {
				return
			}
			if !presentSig.Peek() {
				presentSig.Set(true)
			}
			if !ownerSeenInView || (next.anchor != nil && next.anchorEl.Valid() && !anchorSeenInView) {
				scheduleFirstAvailabilityCheck(next.gen)
			}
			return
		}

		// Closed path: release modal layer / unmount (when no exit glide) BEFORE
		// restoring focus so an active modal layer never blocks FallbackFocus or
		// overwrites it on popLayer.
		cancelFirstCheck()
		noMotion := next.reduced || !next.active
		needFocus := st.core.NeedsReturnFocus()
		firstFocus := 0
		if needFocus {
			firstFocus = st.core.BeginClose(noMotion, c.Now(), exitMotionDuration)
		}
		if remaining, closing := st.core.ClosingRemaining(noMotion, c.Now()); closing && presentSig.Peek() {
			stopExitTimer()
			closingGen := next.gen
			cancelExitTimer = c.After(remaining, func() {
				cancelExitTimer = nil
				finishExit(closingGen)
			})
			if needFocus {
				ui.Flush()
				requestCloseFocus(st, d.opts.FallbackFocus, firstFocus)
			}
			return
		}
		stopExitTimer()
		if presentSig.Peek() {
			presentSig.Set(false)
			ui.Flush()
		}
		if needFocus {
			requestCloseFocus(st, d.opts.FallbackFocus, firstFocus)
		}
	})

	mountAnchorTracker(c, st, &alive, openMemo, winHidden, anchorMemo, anchorRectSig)

	// Mount the overlay keyed by (keyToken, openGen) whenever presentSig is true.
	var curSession overlaySessionKey
	mount.KeyedString(func() string {
		if !presentSig.Get() {
			curSession = overlaySessionKey{}
			return ""
		}
		curSession = overlaySessionKey{keyToken: keyToken, openGen: openGenSig.Get()}
		return curSession.String()
	}, func(key string) {
		if key == "" {
			return
		}
		mountPanelOverlay(d, curSession, openMemo, epochMemo, anchorMemo, anchorRectSig, panelHeightSig, winSize, winActive, dirReader, bodyScroll, &paintedGen, &paintedEpoch, finishExit)
	})
}

// mountAnchorTracker follows active anchor movement (including pure vertical Y
// movement and scroll containers) via an inert anchored tracker layer while open.
func mountAnchorTracker(
	c *ui.Context,
	st *State,
	alive *bool,
	openMemo *ui.Memo[bool],
	winHidden ui.Reader[bool],
	anchorMemo *ui.Memo[*Anchor],
	anchorRectSig *ui.Signal[ui.Rect],
) {
	type anchorTrack struct {
		el   ui.Element
		keys []string
	}
	tracked := ui.NewMemoFunc(func() *anchorTrack {
		if openMemo.Get() && !winHidden.Get() {
			if el := anchorMemo.Get().elementGet(); el.Valid() {
				return &anchorTrack{el: el, keys: []string{strconv.FormatUint(el.ID(), 10)}}
			}
		}
		return &anchorTrack{}
	}, func(a, b *anchorTrack) bool { return a.el == b.el })

	ui.For(func() []string { return tracked.Get().keys }, func(k string) string { return k }, func(string) {
		k := tracked.Peek()
		var postGen uint64
		var pending bool
		var pendingRect ui.Rect
		trackAlive := true
		ui.OnCleanup(func() {
			trackAlive = false
			pending = false
			postGen++
		})
		ui.AttachTo(k.el, ui.Placement{Side: ui.SideBottom, Offset: 0}, func(tracker ui.Element) {
			// A slight non-identity Pose on tracker ensures copyMoved does not skip
			// its probe child when k.el translates by whole device pixels, while
			// idle frames still hit paint reuse cleanly.
			tracker.Style(
				s.Width(1),
				s.Height(1),
				s.Pose(s.Transform{ScaleX: 0.999}),
			).PassThrough(true).IgnoreInput(true).AccessHidden(true)
			var probeChild ui.Element
			tracker.Children(func() {
				probeChild = ui.Box().
					Style(s.Width(1), s.Height(1)).
					PassThrough(true).
					IgnoreInput(true).
					AccessHidden(true)
			})
			if probeChild.Valid() {
				probeChild.Draw(func(_ *ui.Painter, _ ui.Rect) {
					if !trackAlive || !st.core.IsOpen() || !k.el.Valid() {
						return
					}
					b := k.el.Bounds()
					if b == anchorRectSig.Peek() {
						if pending {
							pending = false
							postGen++
						}
						return
					}
					if pending && pendingRect == b {
						return
					}
					postGen++
					gen := postGen
					pending = true
					pendingRect = b
					c.Post(func() {
						if !trackAlive || !*alive || gen != postGen || !st.core.IsOpen() {
							return
						}
						pending = false
						if k.el.Valid() {
							cur := k.el.Bounds()
							if cur != anchorRectSig.Peek() {
								anchorRectSig.Set(cur)
							}
						}
					})
				})
			}
		})
	})
}

func mountPanelOverlay(
	d panelStateDeps,
	session overlaySessionKey,
	openMemo *ui.Memo[bool],
	epochMemo *ui.Memo[uint64],
	anchorMemo *ui.Memo[*Anchor],
	anchorRectSig *ui.Signal[ui.Rect],
	panelHeightSig *ui.Signal[float32],
	winSize ui.Reader[ui.Size],
	winActive ui.Reader[bool],
	dirReader ui.Reader[ui.Direction],
	bodyScroll *ui.ScrollState,
	paintedGen *uint64,
	paintedEpoch *uint64,
	finishExit func(gen uint64),
) {
	c := d.c
	st := d.st
	alive := true

	openForSession := ui.NewMemo(func() bool {
		return openMemo.Get() && st.core.MatchesGeneration(session.openGen)
	})
	closedForSession := ui.NewMemo(func() bool {
		return !openForSession.Get()
	})

	layoutMemo := ui.NewMemoFunc(func() *floatingpanelcore.PanelLayout {
		sz := winSize.Get()
		measuredAnchor := anchorRectSig.Get()
		anchorRect := st.core.EffectiveAnchor(toCoreRect(measuredAnchor))
		rtl := dirReader.Get() == ui.RightToLeft
		return new(floatingpanelcore.ResolveLayout(floatingpanelcore.LayoutInput{
			WindowW:        sz.Width,
			WindowH:        sz.Height,
			RequestedWidth: d.opts.Width,
			MeasuredHeight: panelHeightSig.Get(),
			Anchor:         anchorRect,
			Placement:      toCorePlacement(d.opts.Placement),
			RTL:            rtl,
		}))
	}, func(a, b *floatingpanelcore.PanelLayout) bool { return *a == *b })

	initLayout := layoutMemo.Peek()
	firstOpenFrame := st.core.MarkEntered()
	st.core.RecordMorphOffset(initLayout.MorphDX, initLayout.MorphDY)
	initNoMotion := d.reducedMemo.Peek() || !winActive.Peek()

	initProgress := float32(1)
	if firstOpenFrame && !initNoMotion && openForSession.Peek() {
		initProgress = 0
	}
	backAnim := ui.NewAnimated(initProgress, backdropEnterAnim)
	cardAnim := ui.NewAnimated(initProgress, cardEnterAnim)
	exitingSig := ui.NewSignal(!openForSession.Peek())

	if initProgress == 0 {
		backAnim.Animate(1, backdropEnterAnim)
		cardAnim.Animate(1, cardEnterAnim)
	}

	ui.OnCleanup(func() {
		alive = false
		backAnim.Stop()
		cardAnim.Stop()
	})

	// Keep morph offsets updated while open so exit glides cleanly back toward
	// the latest anchor position.
	readers.WatchSnapshot(layoutMemo.Get, func(l, _ *floatingpanelcore.PanelLayout) {
		if alive && st.core.IsOpen() && st.core.MatchesGeneration(session.openGen) {
			st.core.RecordMorphOffset(l.MorphDX, l.MorphDY)
		}
	})

	// Drive entrance/exit pure-paint animations and reduced-motion/inactive snaps.
	motionInit := false
	readers.WatchInt(func() int {
		bits := 0
		if openForSession.Get() {
			bits |= 1
		}
		if d.reducedMemo.Get() || !winActive.Get() {
			bits |= 2
		}
		return bits
	}, func(next, prev int) {
		if !alive {
			return
		}
		if !motionInit {
			motionInit = true
			return
		}
		open := next&1 != 0
		prevOpen := prev&1 != 0
		noMotion := next&2 != 0
		if open {
			exitingSig.Set(false)
			if noMotion {
				paintutil.Snap(backAnim, 1)
				paintutil.Snap(cardAnim, 1)
			}
			// Never replay entrance when reduced motion toggles off while already open.
			return
		}
		// Close started: snap immediately under reduced motion / inactive window, else glide out inertly.
		exitingSig.Set(true)
		if noMotion {
			paintutil.Snap(backAnim, 0)
			paintutil.Snap(cardAnim, 0)
			finishExit(session.openGen)
			return
		}
		if prevOpen {
			backAnim.Animate(0, panelExitAnim)
			cardAnim.Animate(0, panelExitAnim)
		}
	})

	isUnavailableNow := func() bool {
		if !alive || !st.core.IsOpen() || !st.core.MatchesGeneration(session.openGen) {
			return true
		}
		if d.ownerDisabledNow() {
			st.markOwnerUnavailable()
			return true
		}
		if a := anchorMemo.Peek(); a != nil && a.Valid() && a.disabledNow() {
			st.markAnchorLost()
			return true
		}
		return false
	}

	currentSession := func() (uint64, uint64, bool) {
		busy := false
		if d.text != nil {
			busy = readers.PeekBool(d.text.opts.Busy)
		}
		return st.core.OpenGeneration(), st.core.Epoch(), busy
	}

	dismiss := func() {
		if isUnavailableNow() {
			return
		}
		st.Close()
	}

	overlayKey := "fp-overlay-" + strconv.FormatUint(session.keyToken, 10) + "-" + strconv.FormatUint(session.openGen, 10)
	overlay.Owner(overlayKey, func(layer ui.Element) {
		// Re-verify owner, active anchor zero-frame availability, and session
		// before any overlay input reaches built-in or host-supplied controls.
		layer.ObserveInput(func(ev ui.InputEvent) {
			switch ev.Kind {
			case ui.InputKeyDown:
				// Let layer.OnKey handle Escape so it consumes the key and
				// prevents the engine's Escape fallback from blurring FallbackFocus.
				if ev.Key == ui.KeyEscape {
					return
				}
				if isUnavailableNow() {
					if !st.core.IsOpen() || !st.core.MatchesGeneration(session.openGen) {
						finishExit(session.openGen)
					}
					ui.Flush()
				}
			case ui.InputPointerDown, ui.InputPointerUp, ui.InputText, ui.InputCommand:
				if isUnavailableNow() {
					if !st.core.IsOpen() || !st.core.MatchesGeneration(session.openGen) {
						finishExit(session.openGen)
					}
					ui.Flush()
				}
			}
		})

		// Mirror owner's scoped appearance into the overlay layer so buttons,
		// inputs, textareas, and spinners inside the panel inherit the exact tokens.
		theme.WithTokens(d.tokens, func() {
			// Separate modal marker whose Hidden binding flips layerModal off the
			// exact instant close begins, keeping dlg mounted for its inert exit.
			ui.Box().
				Style(s.Position(s.Absolute), s.Width(0), s.Height(0)).
				PassThrough(true).
				IgnoreInput(true).
				AccessHidden(true).
				Hidden(closedForSession.Get).
				Modal()

			back := ui.Box().
				Style(
					s.Position(s.Absolute),
					s.Insets(0),
					s.Justify(s.Start),
					s.Align(s.Start),
					s.Background(func() s.Color {
						if d.opts.Backdrop != BackdropScrim {
							return s.Transparent
						}
						tok := d.tokens.Get()
						if layoutMemo.Get().HasAnchor {
							return tok.Surface.ScrimSubtle
						}
						return tok.Surface.Scrim
					}),
					ui.LiveOpacity(backAnim),
				).
				IgnoreInput(closedForSession.Get).
				AccessHidden(closedForSession.Get)

			if d.opts.Backdrop == BackdropBlur {
				back.MaterialFunc(func() ui.Material {
					tok := d.tokens.Get()
					scrim := tok.Surface.Scrim
					if layoutMemo.Get().HasAnchor {
						scrim = tok.Surface.ScrimSubtle
					}
					return backdropBlurMaterial{radius: backdropBlurRadius, tint: scrim}
				})
			}

			attachGuardedClick(back, isUnavailableNow, currentSession, false, nil, dismiss)

			// Escape key handler on the overlay layer (fires when focus is on a
			// helper/button or Panel body; inside TextPanel's editor, OnTextKey
			// intercepts Escape first to respect IME composition).
			layer.OnKey(func(k ui.KeyEvent) bool {
				if k.Key != ui.KeyEscape {
					return false
				}
				if !alive || !st.core.IsOpen() || !st.core.MatchesGeneration(session.openGen) {
					return false
				}
				if d.ownerDisabledNow() {
					st.markOwnerUnavailable()
					return true
				}
				if a := anchorMemo.Peek(); a != nil && a.Valid() && a.disabledNow() {
					st.markAnchorLost()
					return true
				}
				if k.Mods != 0 {
					return false
				}
				if *paintedGen != session.openGen {
					return true
				}
				if d.text != nil && *paintedEpoch != st.core.Epoch() {
					return true
				}
				st.Close()
				return true
			})

			dlg := buildPanelDialog(c, d, session, &alive, closedForSession, layoutMemo, cardAnim, exitingSig, panelHeightSig, epochMemo, paintedGen, paintedEpoch, back)
			if !dlg.Valid() {
				return
			}

			chromeMemo := ui.NewMemoFunc(func() *floatingpanelcore.ChromeLayout {
				return new(floatingpanelcore.ResolveChromeLayout(floatingpanelcore.ChromeInput{
					HasTitle:        prop.ReadText(d.opts.Title) != "",
					HasSubtitle:     prop.ReadText(d.opts.Subtitle) != "",
					HasIcon:         d.opts.Icon != nil,
					ShowCloseButton: d.opts.ShowCloseButton,
					HasFooter:       d.footer != nil || d.text != nil,
					PanelWidth:      layoutMemo.Get().PanelW,
				}))
			}, func(a, b *floatingpanelcore.ChromeLayout) bool { return *a == *b })
			hasHeaderMemo := ui.NewMemo(func() bool { return chromeMemo.Get().HasHeader })

			bodyContent := d.body
			if d.text != nil {
				bodyContent = func() {
					renderTextPanelBody(d, session, openForSession, epochMemo, paintedGen, paintedEpoch, isUnavailableNow)
				}
			}
			footerContent := d.footer
			if d.text != nil {
				footerContent = func() {
					renderTextPanelFooter(d, session, isUnavailableNow, currentSession)
				}
			}

			dlg.Children(func() {
				ui.Show(hasHeaderMemo, func() {
					renderPanelHeader(d, chromeMemo, bodyScroll, isUnavailableNow, currentSession, dismiss)
				})

				if bodyContent != nil {
					ui.ScrollView().
						Key("fp-body").
						TrackScroll(bodyScroll).
						Style(
							s.Width(s.Fill),
							s.MinWidth(0),
							s.MinHeight(0),
							s.Shrink(1),
							s.Gap(12),
							s.Dynamic(func() s.Attr {
								ch := chromeMemo.Get()
								return s.Padding(ch.BodyPaddingTop, 16, ch.BodyPaddingBottom, 16)
							}),
						).
						Children(bodyContent)
				}

				if footerContent != nil {
					overlaychrome.ActionFooter(
						d.tokens,
						func() float32 { return chromeMemo.Get().FooterPaddingHoriz },
						footerContent,
					).Key("fp-footer")
				}
			})
		}).Style(s.Position(s.Absolute), s.Insets(0), s.Background(s.Transparent))
	})
}

func buildPanelDialog(
	c *ui.Context,
	d panelStateDeps,
	session overlaySessionKey,
	alive *bool,
	closedForSession *ui.Memo[bool],
	layoutMemo *ui.Memo[*floatingpanelcore.PanelLayout],
	cardAnim *ui.Animated,
	exitingSig *ui.Signal[bool],
	panelHeightSig *ui.Signal[float32],
	epochMemo *ui.Memo[uint64],
	paintedGen *uint64,
	paintedEpoch *uint64,
	back ui.Element,
) ui.Element {
	st := d.st
	var dlg ui.Element
	back.Children(func() {
		slot := ui.Column().
			Key("fp-position").
			PassThrough(true).
			IgnoreInput(closedForSession.Get).
			AccessHidden(closedForSession.Get).
			Style(
				// ResolveLayout already places the panel in window coordinates.
				s.Attach(s.AnchorTopLeft, s.AnchorTopLeft),
				s.Dynamic(func() s.Attr {
					l := layoutMemo.Get()
					return s.Of(
						s.Margin(l.EdgeMarginY, 0, 0, l.PanelX),
						s.Width(l.PanelW),
						s.Height(l.MaxAvailH),
					)
				}),
			)

		slot.Children(func() {
			// Top spacer adapts reactively between centered, above, and below.
			ui.Box().
				PassThrough(true).
				Style(
					s.Shrink(1),
					s.MinHeight(0),
					s.Dynamic(func() s.Attr {
						l := layoutMemo.Get()
						switch {
						case !l.HasAnchor:
							return s.Grow(36)
						case l.PlaceAbove:
							return s.Grow(1)
						default:
							return s.Of(s.Grow(0), s.Height(l.TopGap))
						}
					}),
				)

			dlg = ui.Column().
				Role(ui.RoleDialog).
				IgnoreInput(closedForSession.Get).
				AccessHidden(closedForSession.Get).
				MaterialFunc(func() ui.Material {
					return d.tokens.Get().FloatingMaterial()
				}).
				Style(
					s.MinWidth(0),
					s.Shrink(0),
					s.Overflow(s.Clip),
					s.Dynamic(func() s.Attr {
						l := layoutMemo.Get()
						tok := d.tokens.Get()
						hc := tok.HighContrast || c.Preferences().HighContrast
						var borderOverride s.Attr
						if hc {
							borderOverride = s.BorderColor(tok.Border.Base)
						}
						return s.Of(
							tok.FloatingStyle(),
							borderOverride,
							s.Width(l.PanelW),
							s.MaxHeight(l.MaxAvailH),
						)
					}),
					ui.LivePose(func() s.Transform {
						p := cardAnim.Get()
						t := 1 - p
						if t <= 0 {
							return s.Transform{}
						}
						if exitingSig.Get() {
							ex, ey := st.core.ExitMorph()
							sc := 1 - 0.03*t
							return s.Transform{X: ex * t, Y: ey * t, ScaleX: sc, ScaleY: sc}
						}
						l := layoutMemo.Peek()
						sc := 1 - 0.04*t
						return s.Transform{X: l.MorphDX * t, Y: l.MorphDY * t, ScaleX: sc, ScaleY: sc}
					}),
					ui.LiveOpacity(cardAnim),
				)
			mount.BindLabel(dlg, d.opts.Title)
			mount.BindDescription(dlg, d.opts.Subtitle)
			// Absorb clicks on the card surface so they do not bubble to backdrop.
			dlg.OnClick(func() {})
			st.panelSlot.Bind(dlg)

			// Observe committed dialog height reactively so body height changes
			// flip placement without extra user input.
			dlgSize := dlg.Size()
			readers.WatchFloat32(func() float32 { return dlgSize.Get().Height }, func(h, _ float32) {
				if !*alive || !st.core.IsOpen() || !st.core.MatchesGeneration(session.openGen) {
					return
				}
				if h > 0 {
					st.core.RecordPanelHeight(h)
					if panelHeightSig.Peek() != h {
						panelHeightSig.Set(h)
					}
				}
			})

			// Passive paint marker recording the visible painted (gen, epoch).
			if paintMarker, ok := paintutil.PassiveCanvas(dlg, paintutil.ProbeStyle); ok {
				paintMarker.Draw(func(_ *ui.Painter, _ ui.Rect) {
					if *alive && st.core.IsOpen() && st.core.MatchesGeneration(session.openGen) {
						*paintedGen = session.openGen
						*paintedEpoch = st.core.Epoch()
					}
				})
				epochInit := false
				ui.Watch(epochMemo.Get, func(_, _ uint64) {
					if !epochInit {
						epochInit = true
						return
					}
					if *alive && paintMarker.Valid() {
						paintMarker.Repaint()
					}
				})
			}

			if d.opts.Configure != nil {
				d.opts.Configure(dlg)
			}

			// Bottom spacer for centered / above placement.
			ui.Box().
				PassThrough(true).
				Style(
					s.Shrink(1),
					s.MinHeight(0),
					s.Dynamic(func() s.Attr {
						l := layoutMemo.Get()
						switch {
						case !l.HasAnchor:
							return s.Grow(64)
						case l.PlaceAbove:
							return s.Of(s.Grow(0), s.Height(l.BottomGap))
						default:
							return s.Of(s.Grow(0), s.Height(0))
						}
					}),
				)
		})
	})
	return dlg
}

func renderPanelHeader(
	d panelStateDeps,
	chromeMemo *ui.Memo[*floatingpanelcore.ChromeLayout],
	bodyScroll *ui.ScrollState,
	isUnavailableNow func() bool,
	currentSession func() (uint64, uint64, bool),
	dismiss func(),
) {
	c := d.c
	row := ui.Row().Style(
		s.Width(s.Fill),
		s.Shrink(0),
		s.Padding(14, 16, 10, 16),
		s.Gap(10),
		s.Dynamic(func() s.Attr {
			if chromeMemo.Get().AlignHeaderStart {
				return s.Align(s.Start)
			}
			return s.Align(s.Center)
		}),
	)

	// Draw subtle scroll divider under header only while body is scrolled.
	overlaychrome.ScrolledHairline(row, bodyScroll, d.tokens)

	row.Children(func() {
		if d.opts.Icon != nil {
			badge := ui.Box().
				Style(
					s.Shrink(0),
					s.Align(s.Center),
					s.Justify(s.Center),
					s.Dynamic(func() s.Attr {
						tok := d.tokens.Get()
						ch := chromeMemo.Get()
						boxRadius := tok.Radius.Control
						if ch.IconUseCardRadius {
							boxRadius = tok.Radius.Card
						}
						var marginAttr s.Attr
						if ch.IconTopMargin > 0 {
							marginAttr = s.Margin(ch.IconTopMargin, 0, 0, 0)
						}
						return s.Of(
							tok.InsetStyle(),
							s.Width(ch.IconBoxSize),
							s.Height(ch.IconBoxSize),
							s.Radius(boxRadius),
							marginAttr,
						)
					}),
				).
				AccessHidden(true)
			badge.Children(func() {
				ui.Icon(d.opts.Icon).Style(
					s.Dynamic(func() s.Attr {
						ch := chromeMemo.Get()
						tok := d.tokens.Get()
						return s.Of(
							s.Width(ch.IconSize),
							s.Height(ch.IconSize),
							s.TextColor(tok.Text.Secondary),
						)
					}),
				)
			})
		}

		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
			if d.opts.Title != nil {
				hasTitle := ui.NewMemo(func() bool { return d.opts.Title() != "" })
				ui.Show(hasTitle, func() {
					ui.Text(d.opts.Title).Style(
						s.FontWeight(600),
						s.LineHeight(1.3),
						s.SingleLine(true),
						s.MinWidth(0),
						s.FontSize(func() float32 { return d.tokens.Get().Typography.Subheading - 1 }),
					)
				})
			}
			if d.opts.Subtitle != nil {
				hasSub := ui.NewMemo(func() bool { return d.opts.Subtitle() != "" })
				ui.Show(hasSub, func() {
					ui.Text(d.opts.Subtitle).Style(
						s.LineHeight(1.35),
						s.SingleLine(true),
						s.MinWidth(0),
						paintutil.Caption(d.tokens),
					)
				})
			}
		})

		if d.opts.ShowCloseButton {
			b := overlaychrome.CloseButton(c, "floatingPanelClose", nil).
				Key("fp-header-close").
				Style(
					s.Width(28),
					s.Height(28),
					paintutil.ControlRadius(d.tokens),
				)
			attachGuardedClick(b, isUnavailableNow, currentSession, false, nil, dismiss)
		}
	})
}

type backdropBlurMaterial struct {
	radius float32
	tint   s.Color
}

// PaintMaterial paints the backdrop blur and composites the scrim tint over box.
func (m backdropBlurMaterial) PaintMaterial(p *ui.Painter, box ui.Rect, radii [4]float32) {
	if !p.Preferences().ReduceTransparency {
		glass.Blur{Radius: m.radius}.PaintMaterial(p, box, radii)
	}
	tint := m.tint
	if pt := p.Theme(); pt != nil && tint.Themed() {
		tint = pt.Resolve(tint)
	}
	if tint.A > 0 {
		p.FillRadii(box, radii, tint)
	}
}
