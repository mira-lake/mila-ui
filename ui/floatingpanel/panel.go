package floatingpanel

import (
	"math"
	"strconv"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/floatingpanelcore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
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
	// Style configures the trigger button visual variant, size, and padding.
	Style button.Style
	// Icon optionally renders a leading SVG glyph inside the trigger button.
	Icon *ui.SVG
	// Anchor binds this trigger to a caller-retained Anchor; nil binds State.Anchor().
	Anchor *Anchor
	// OnOpen overrides the default State.Open call when the caller needs to initialize draft state before opening.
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
// TextPanel confirmation, programmatic State.Dismiss(), unavailable owner/anchor
// retirement, and Source.ID replacement. It is not invoked when validation
// fails and keeps the panel open.
type PanelOptions struct {
	// Title sets the panel header title and accessible dialog name.
	Title prop.Text
	// Subtitle optionally renders supporting metadata text beneath Title.
	Subtitle prop.Text
	// Icon optionally renders a decorative leading SVG glyph beside Title.
	Icon *ui.SVG
	// Width sets the panel width in DIP when positive; zero defaults to 360 DIP clamped to viewport.
	Width float32
	// Placement requests the preferred side relative to the anchor; zero defaults to PlacementAuto.
	Placement Placement
	// Backdrop selects the modal backdrop treatment; zero defaults to BackdropScrim.
	Backdrop BackdropStyle
	// ShowCloseButton renders a compact dismiss button in the panel header when true.
	ShowCloseButton bool
	// FallbackFocus optionally supplies a mounted Anchor to receive focus on close if the active anchor is gone or disabled.
	FallbackFocus *Anchor
	// Configure optionally customizes the mounted dialog panel element once per open session.
	Configure func(panel ui.Element)
	// OnClose runs at most once per open-to-close transition across all close paths except failed validation.
	OnClose func()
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
	availability := overlay.TrackAvailability(owner, effDis, nil)
	ownerInViewMargin := owner.InView(ui.InViewOptions{
		Margin: s.Edges{Right: shrinkGraceMargin, Bottom: shrinkGraceMargin},
	})
	reducedMemo := motion.Reduced()
	ownerDisabledNow := func() bool {
		return paintutil.DisabledNow(owner, syncProbe)
	}

	owner.Children(func() {
		mountPanelState(panelStateDeps{
			c:                 c,
			owner:             owner,
			availability:      availability,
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
	availability      *overlay.AvailabilityGate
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

	keyToken := d.owner.ID()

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
		d.text.clearSuspendedFocus()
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
	ownerSeenInView := d.availability.Peek().InView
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
				if a.availability != nil {
					aIV = a.availability.Get().InView
				}
				if a.inViewMargin != nil {
					aIVM = a.inViewMargin.Get()
				}
				aSz = aEl.Size().Get()
			}
		}
		availability := d.availability.Get()
		return &lifeEnv{
			open:      st.core.IsOpen(),
			gen:       st.core.OpenGeneration(),
			reduced:   d.reducedMemo.Get(),
			hidden:    availability.Hidden,
			active:    !availability.Inactive,
			ownerDis:  d.effectiveDis.Get(),
			ownerIV:   availability.InView,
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

	// Schedule post-layout availability verification inside one keyed child
	// scope so deferred frame hooks are never created inside a Watch callback
	// and schedule zero work when closed or steady. Initial visibility checks
	// wait one layout frame via AfterFirstLayout; shrink refreshes run once
	// after the shrink frame commits InView via overlay.AfterLayout.
	availCheckSeqSig := ui.NewSignal(uint64(0))
	var availCheckSeq uint64
	var availCheckTargetGen uint64
	var availCheckEnforce bool
	cancelAvailCheck := func() {
		availCheckTargetGen = 0
		availCheckEnforce = false
		if availCheckSeqSig.Peek() != 0 {
			availCheckSeqSig.Set(0)
		}
	}
	scheduleAvailCheck := func(gen uint64, enforceInitial bool) {
		// Reuse a pending mandatory initial check for the same generation so
		// per-frame shrinks do not keep restarting its post-layout timer;
		// upgrading a normal shrink check to an initial check still remounts.
		if availCheckSeqSig.Peek() != 0 && availCheckTargetGen == gen && availCheckEnforce {
			return
		}
		availCheckEnforce = enforceInitial
		availCheckSeq++
		availCheckTargetGen = gen
		availCheckSeqSig.Set(availCheckSeq)
	}
	showAvailCheck := ui.NewMemo(func() bool { return availCheckSeqSig.Get() != 0 })
	ui.Show(showAvailCheck, func() {
		mount.KeyedUint64(availCheckSeqSig.Get, func(seq uint64) {
			targetGen := availCheckTargetGen
			enforce := availCheckEnforce
			run := func() {
				if !alive || availCheckSeqSig.Peek() != seq || !st.core.IsOpen() || st.core.OpenGeneration() != targetGen || winHidden.Peek() {
					return
				}
				availCheckTargetGen = 0
				availCheckEnforce = false
				availCheckSeqSig.Set(0)
				checkAvailability(lifeMemo.Peek(), enforce)
			}
			if enforce {
				mount.AfterFirstLayout(run)
			} else {
				overlay.AfterLayout(c, run)
			}
		})
	})

	// Keep snapshots monotonic on viewport growth without overwriting pre-shrink
	// dimensions before layout and InView commit a shrink frame. When any axis
	// shrinks, refresh visible snapshots after that frame's layout pass.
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
		if next.Width > prev.Width || next.Height > prev.Height {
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
		}
		if (next.Width < prev.Width || next.Height < prev.Height) && !winHidden.Peek() {
			scheduleAvailCheck(st.core.OpenGeneration(), false)
		}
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
					scheduleAvailCheck(next.gen, true)
				}
			}
			return
		}

		// Window hidden suspends native presentation while preserving open/draft.
		if next.hidden {
			if d.text != nil && presentSig.Peek() {
				d.text.captureSuspendedFocus(st, dirReader.Peek() == ui.RightToLeft)
			}
			cancelAvailCheck()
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
			d.text.clearSuspendedFocus()
			cancelAvailCheck()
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
				scheduleAvailCheck(next.gen, true)
			} else if availCheckEnforce {
				cancelAvailCheck()
			}
			return
		}

		// Closed path: release modal layer / unmount (when no exit glide) BEFORE
		// restoring focus so an active modal layer never blocks FallbackFocus or
		// overwrites it on popLayer.
		d.text.clearSuspendedFocus()
		cancelAvailCheck()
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
				requestCloseFocus(st, d.opts.FallbackFocus, firstFocus)
			}
			return
		}
		stopExitTimer()
		if presentSig.Peek() {
			presentSig.Set(false)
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
