package floatingpanel

import (
	"slices"
	"strconv"
	"time"

	"github.com/egoist/mygo/plugins/glass"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/floatingpanelcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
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
//
// Optional *Func fields reactively override their static counterparts when
// non-nil. When StateFunc returns nil, Trigger renders disabled and does not
// fall back to the static state parameter.
type TriggerOptions struct {
	StateFunc    func() *State
	Style        button.Style
	Icon         *ui.SVG
	IconFunc     func() *ui.SVG
	Anchor       *Anchor
	AnchorFunc   func() *Anchor
	Disabled     bool
	DisabledFunc func() bool
	OnOpen       func()
	OnOpenFunc   func() func()
}

// PanelOptions configures an anchored floating panel surface.
// Width defaults to 360 DIP and clamps to the viewport with 12 DIP edge margins.
// Backdrop defaults to BackdropScrim. ReduceMotion disables entrance/exit
// motion in addition to the system preference.
// Floating surfaces inherit the current appearance.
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
//
// Optional *Func fields reactively override their static counterparts when
// non-nil. When StateFunc returns nil, any previously mounted State is retired
// and no replacement panel is shown.
type PanelOptions struct {
	StateFunc           func() *State
	Title               string
	TitleFunc           func() string
	Subtitle            string
	SubtitleFunc        func() string
	Icon                *ui.SVG
	IconFunc            func() *ui.SVG
	Width               float32
	WidthFunc           func() float32
	Placement           Placement
	PlacementFunc       func() Placement
	Backdrop            BackdropStyle
	BackdropFunc        func() BackdropStyle
	ShowCloseButton     bool
	ShowCloseButtonFunc func() bool
	ReduceMotion        bool
	ReduceMotionFunc    func() bool
	Disabled            bool
	DisabledFunc        func() bool
	FallbackFocus       *Anchor
	FallbackFocusFunc   func() *Anchor
	Configure           func(panel ui.Element)
	OnClose             func()
	OnCloseFunc         func() func()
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

func readOptString(static string, fn func() string) func() string {
	if fn != nil {
		m := ui.NewMemo(fn)
		return m.Get
	}
	return func() string { return static }
}

func readOptBool(static bool, fn func() bool) func() bool {
	if fn != nil {
		m := ui.NewMemo(fn)
		return m.Get
	}
	return func() bool { return static }
}

func readOptFloat32(static float32, fn func() float32) func() float32 {
	if fn != nil {
		m := ui.NewMemo(fn)
		return m.Get
	}
	return func() float32 { return static }
}

func readOptSVG(static *ui.SVG, fn func() *ui.SVG) func() *ui.SVG {
	if fn != nil {
		m := ui.NewMemo(fn)
		return m.Get
	}
	return func() *ui.SVG { return static }
}

func readOptAnchor(static *Anchor, fn func() *Anchor) func() *Anchor {
	if fn != nil {
		m := ui.NewMemo(fn)
		return m.Get
	}
	return func() *Anchor { return static }
}

func readOptInt(static int, fn func() int) func() int {
	if fn != nil {
		m := ui.NewMemo(fn)
		return m.Get
	}
	return func() int { return static }
}

// Trigger renders a button bound to o.Anchor when non-nil, or to state.Anchor()
// otherwise. Because each Anchor tracks one mounted control at a time, mount at
// most one default Trigger (o.Anchor == nil) per State, or pass a distinct
// caller-retained *Anchor for each trigger sharing state. Clicking it invokes
// o.OnOpen when supplied, or opens state anchored to this button. Passing a nil
// state without StateFunc returns an empty element.
func Trigger[S ui.StringValue](state *State, label S, o TriggerOptions) ui.Element {
	if state == nil && o.StateFunc == nil {
		return ui.Element{}
	}
	c := ui.Current()
	readState := func() *State { return state }
	if o.StateFunc != nil {
		m := ui.NewMemo(o.StateFunc)
		readState = m.Get
	}
	readAnchor := readOptAnchor(o.Anchor, o.AnchorFunc)
	readOwnDis := readOptBool(o.Disabled, o.DisabledFunc)
	readStyleDis := readOptBool(o.Style.Disabled, o.Style.DisabledFunc)
	readOnOpen := func() func() {
		if o.OnOpenFunc != nil {
			return o.OnOpenFunc()
		}
		return o.OnOpen
	}

	// Keep caller-chained .Disabled(true) on outer host independent from Trigger's
	// internal Disabled/DisabledFunc/nil-State disable layer on the inner button.
	host := ui.Row().Style(s.Shrink(0))
	hostSentinel := mountDisabledSentinel(host)

	internalDis := ui.NewMemo(func() bool {
		return readState() == nil || readOwnDis() || readStyleDis()
	})
	btnStyle := o.Style
	btnStyle.Disabled = false
	btnStyle.DisabledFunc = internalDis.Get

	var btn ui.Element
	host.Children(func() {
		btn = button.Button(label, button.Options{
			Style:    btnStyle,
			Icon:     o.Icon,
			IconFunc: o.IconFunc,
		}).Style(s.Grow(1), s.MinWidth(0))
	})
	if !btn.Valid() {
		return host
	}

	type triggerTarget struct {
		st         *State
		anchor     *Anchor
		generation uint64
	}
	resolveAnchor := func(st *State, opt *Anchor) *Anchor {
		if opt != nil {
			return opt
		}
		if st != nil {
			return st.Anchor()
		}
		return nil
	}
	targetMemo := ui.NewMemo(func() triggerTarget {
		st := readState()
		a := resolveAnchor(st, readAnchor())
		var gen uint64
		if st != nil {
			gen = st.snapSignal().Get().gen
		}
		return triggerTarget{st: st, anchor: a, generation: gen}
	})

	// Maintain live anchor attachment on the stable mounted button without
	// remounting across StateFunc/AnchorFunc swaps.
	initTarget := ui.Untrack(targetMemo.Get)
	var curBound *Anchor
	if initTarget.anchor != nil {
		curBound = initTarget.anchor
		curBound.attach(c, btn, true)
	}
	alive := true
	ui.OnCleanup(func() {
		alive = false
		if curBound != nil {
			curBound.detach(btn)
			curBound = nil
		}
	})

	var (
		binding         floatingpanelcore.TriggerBinding[triggerTarget]
		pressed         bool
		secondaryStolen bool
		hasPressBindGen bool
		pressBindGen    uint64
	)
	binding.Sync(initTarget, false, ui.Untrack(internalDis.Get))

	ui.Watch(targetMemo.Get, func(next, _ triggerTarget) {
		if !alive {
			return
		}
		if next.anchor != curBound {
			if curBound != nil {
				curBound.detach(btn)
			}
			curBound = next.anchor
			if curBound != nil {
				curBound.attach(c, btn, false)
			}
		}
		binding.Sync(next, pressed, internalDis.Peek())
	})
	ui.Watch(internalDis.Get, func(dis, _ bool) {
		if !alive {
			return
		}
		binding.Sync(targetMemo.Peek(), pressed, dis)
	})

	btn.ObserveInput(func(ev ui.InputEvent) {
		switch ev.Kind {
		case ui.InputPointerDown:
			if ev.Button == 0 {
				secondaryStolen = false
				pressed = true
				cur := targetMemo.Peek()
				if cur.anchor != nil {
					pressBindGen = cur.anchor.bindGen
					hasPressBindGen = true
				} else {
					hasPressBindGen = false
				}
				binding.Sync(cur, false, internalDis.Peek())
			} else {
				secondaryStolen = true
				pressed = false
				hasPressBindGen = false
			}
		case ui.InputPointerUp:
			if ev.Canceled {
				secondaryStolen = false
				pressed = false
				hasPressBindGen = false
				binding.Sync(targetMemo.Peek(), false, internalDis.Peek())
			}
		case ui.InputKeyDown:
			if ev.Key == ui.KeyEnter || ev.Key == ui.KeySpace {
				secondaryStolen = false
				pressed = true
				cur := targetMemo.Peek()
				if cur.anchor != nil {
					pressBindGen = cur.anchor.bindGen
					hasPressBindGen = true
				} else {
					hasPressBindGen = false
				}
				binding.Sync(cur, false, internalDis.Peek())
			}
		}
	})

	btn.OnClick(func() {
		stolen := secondaryStolen
		hadGen := hasPressBindGen
		wantGen := pressBindGen
		secondaryStolen = false
		hasPressBindGen = false
		cur := targetMemo.Peek()
		dis := internalDis.Peek()
		accept := binding.Sync(cur, false, dis)
		pressed = false
		if stolen || !accept || cur.st == nil {
			return
		}
		if cur.anchor != nil && (cur.anchor.Element() != btn || (hadGen && cur.anchor.bindGen != wantGen)) {
			return
		}
		if sentinelDisabledNow(host, hostSentinel) || (cur.anchor != nil && cur.anchor.disabledNow()) {
			return
		}
		if !cur.st.core.MatchesGeneration(cur.generation) {
			return
		}
		if fn := ui.Untrack(readOnOpen); fn != nil {
			fn()
			return
		}
		cur.st.Open(cur.anchor)
	})

	return host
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
// Passing a nil state without StateFunc returns an empty element.
func Panel(state *State, o PanelOptions, body, footer func()) ui.Element {
	return buildPanel(state, o, body, footer, nil)
}

type panelOwnerSlot struct {
	st  *State
	gen uint64
}

func buildPanel(state *State, o PanelOptions, body, footer func(), text *textPanelHooks) ui.Element {
	if state == nil && o.StateFunc == nil {
		return ui.Element{}
	}
	c := ui.Current()

	// Owner lives in the caller's tree to detect ancestor hide/disable/unmount
	// and enclosing theme/direction scopes. Never bind internal Disabled here so
	// caller-chained .Disabled(true) on the returned element is preserved.
	owner := ui.Box().
		Style(
			s.Position(s.Absolute),
			s.Left(0),
			s.Top(0),
			s.Width(1),
			s.Height(1),
		).
		PassThrough(true).
		IgnoreInput(true).
		AccessHidden(true).
		DimDisabled(false)

	ownerSentinel := mountDisabledSentinel(owner)
	probe := attachHostProbe(c, owner)
	tokens := probe.tokens(c)
	ownerInView := owner.InView(ui.InViewOptions{})
	ownerInViewMargin := owner.InView(ui.InViewOptions{
		Margin: s.Edges{Right: shrinkGraceMargin, Bottom: shrinkGraceMargin},
	})

	readTitle := readOptString(o.Title, o.TitleFunc)
	readSubtitle := readOptString(o.Subtitle, o.SubtitleFunc)
	readIcon := readOptSVG(o.Icon, o.IconFunc)
	readWidth := readOptFloat32(o.Width, o.WidthFunc)
	readPlacement := func() Placement { return o.Placement }
	if o.PlacementFunc != nil {
		m := ui.NewMemo(o.PlacementFunc)
		readPlacement = m.Get
	}
	readBackdrop := func() BackdropStyle { return o.Backdrop }
	if o.BackdropFunc != nil {
		m := ui.NewMemo(o.BackdropFunc)
		readBackdrop = m.Get
	}
	readShowClose := readOptBool(o.ShowCloseButton, o.ShowCloseButtonFunc)
	readOwnReduce := readOptBool(o.ReduceMotion, o.ReduceMotionFunc)
	readOwnDis := readOptBool(o.Disabled, o.DisabledFunc)
	readFallback := readOptAnchor(o.FallbackFocus, o.FallbackFocusFunc)
	readOnClose := func() func() {
		if o.OnCloseFunc != nil {
			return o.OnCloseFunc()
		}
		return o.OnClose
	}

	reducedReader := motion.Reduced(readOwnReduce)
	reducedMemo := ui.NewMemo(func() bool {
		return reducedReader.Get()
	})
	effectiveDis := ui.NewMemo(func() bool {
		return readOwnDis() || probe.disSig.Get()
	})
	ownerDisabledNow := func() bool {
		return ui.Untrack(readOwnDis) || probe.disSig.Peek() || sentinelDisabledNow(owner, ownerSentinel)
	}

	mountForState := func(st *State) {
		if st == nil {
			return
		}
		mountPanelState(panelStateDeps{
			c:                 c,
			owner:             owner,
			ownerInView:       ownerInView,
			ownerInViewMargin: ownerInViewMargin,
			ownerDisabledNow:  ownerDisabledNow,
			effectiveDis:      effectiveDis,
			tokens:            tokens,
			reducedMemo:       reducedMemo,
			st:                st,
			readTitle:         readTitle,
			readSubtitle:      readSubtitle,
			readIcon:          readIcon,
			readWidth:         readWidth,
			readPlacement:     readPlacement,
			readBackdrop:      readBackdrop,
			readShowClose:     readShowClose,
			readFallback:      readFallback,
			readOnClose:       readOnClose,
			configure:         o.Configure,
			body:              body,
			footer:            footer,
			text:              text,
		})
	}

	if o.StateFunc != nil {
		var (
			curSlot panelOwnerSlot
			hasSlot bool
		)
		ownerMemo := ui.NewMemo(func() panelOwnerSlot {
			next := o.StateFunc()
			if !hasSlot || curSlot.st != next {
				curSlot = panelOwnerSlot{st: next, gen: curSlot.gen + 1}
				hasSlot = true
			}
			return curSlot
		})
		ownerList := ui.NewMemoFunc(func() []panelOwnerSlot {
			return []panelOwnerSlot{ownerMemo.Get()}
		}, slices.Equal)
		owner.Children(func() {
			ui.For(ownerList, func(slot panelOwnerSlot) uint64 { return slot.gen }, func(slot panelOwnerSlot) {
				mountForState(slot.st)
			})
		})
	} else {
		owner.Children(func() {
			mountForState(state)
		})
	}

	return owner
}

type panelStateDeps struct {
	c                 *ui.Context
	owner             ui.Element
	ownerInView       ui.Reader[bool]
	ownerInViewMargin ui.Reader[bool]
	ownerDisabledNow  func() bool
	effectiveDis      *ui.Memo[bool]
	tokens            ui.Reader[*theme.Tokens]
	reducedMemo       *ui.Memo[bool]
	st                *State

	readTitle     func() string
	readSubtitle  func() string
	readIcon      func() *ui.SVG
	readWidth     func() float32
	readPlacement func() Placement
	readBackdrop  func() BackdropStyle
	readShowClose func() bool
	readFallback  func() *Anchor
	readOnClose   func() func()
	configure     func(ui.Element)

	body   func()
	footer func()
	text   *textPanelHooks
}

type overlaySessionKey struct {
	keyToken uint64
	openGen  uint64
}

// String returns the compact key shown in the automation tree.
func (k overlaySessionKey) String() string {
	return "fp-session-" + strconv.FormatUint(k.keyToken, 10) + "-" + strconv.FormatUint(k.openGen, 10)
}

func deliverCloses(st *State, readOnClose func() func()) {
	if st == nil {
		return
	}
	n := st.core.DrainPendingCloses()
	for range n {
		if fn := ui.Untrack(readOnClose); fn != nil {
			fn()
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
		dup := slices.Contains(anchors[:i], a)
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

	// Seed initial source sync synchronously before reading signals so initial
	// draft/epoch/open state is ready; if snapSig already existed from an
	// off-window read, the source Watch below flushes snapSig synchronously in
	// its unowned apply pass with zero OwnedWrites.
	if d.text != nil {
		initSrc := ui.Untrack(d.text.readSource)
		st.core.SyncSource(toCoreSource(initSrc))
	}

	st.anchor.ensureSig()
	if a := st.activeAnchor; a != nil {
		a.ensureSig()
	}
	snapSig := st.snapSignal()
	openMemo := ui.NewMemo(func() bool { return snapSig.Get().open })
	epochMemo := ui.NewMemo(func() uint64 { return snapSig.Get().epoch })
	anchorMemo := ui.NewMemo(func() *Anchor { return snapSig.Get().activeAnchor })
	closeSeqMemo := ui.NewMemo(func() uint64 { return snapSig.Get().closeSeq })
	bodyScroll := st.scrollState()
	winSize := c.Size()
	winHidden := c.WindowHidden()
	dirReader := ui.NewMemo(func() ui.Direction {
		dir := c.Direction()
		if d.owner.Valid() {
			d.owner.Children(func() {
				dir = ui.Untrack(c.Direction)
			})
		}
		return dir
	})

	keyToken := st.core.EnsureKeyToken()

	// Retire this state cleanly on unmount or StateFunc swap unless superseded.
	mount.Bind(st, func(old *State) {
		old.markOwnerUnavailable()
		deliverCloses(old, d.readOnClose)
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
		srcMemo := ui.NewMemo(func() Source {
			return d.text.readSource()
		})
		ui.Watch(srcMemo.Get, func(next, _ Source) {
			if !alive {
				return
			}
			if !srcInit {
				srcInit = true
				st.syncSignals()
				return
			}
			st.syncSource(next)
		})
	}

	// Deliver OnClose notifications once per open-to-close transition, including
	// close+reopen pairs that occurred before mount or between frames.
	ui.Watch(closeSeqMemo.Get, func(_, _ uint64) {
		if !alive {
			return
		}
		deliverCloses(st, d.readOnClose)
	})

	// Track whether the overlay is currently mounted (either open or gliding out).
	initSnap := snapSig.Peek()
	initOpen := initSnap.open && !winHidden.Peek() && !d.ownerDisabledNow()
	presentSig := ui.NewSignal(initOpen)
	if !initOpen && initSnap.open {
		if winHidden.Peek() {
			st.core.SuspendHidden()
			st.cancelFocusSlots()
		} else if d.ownerDisabledNow() {
			st.markOwnerUnavailable()
			deliverCloses(st, d.readOnClose)
		}
	}

	// Track active overlay session key so reopening on a new generation tears
	// down any exiting visual cleanly and mounts the fresh session.
	sessionKeySig := ui.NewSignal(overlaySessionKey{keyToken: keyToken, openGen: initSnap.gen})

	// Track committed anchor bounds & measured panel height for live layout.
	var initAnchorRect ui.Rect
	if a := initSnap.activeAnchor; a != nil && a.Valid() {
		initAnchorRect = a.Bounds()
	}
	anchorRectSig := ui.NewSignal(initAnchorRect)
	panelHeightSig := ui.NewSignal(st.core.LastPanelHeight())

	// Track owner/anchor visibility after initial layout.
	ownerSeenInView := d.ownerInView.Peek()
	var anchorSeenInView bool
	var anchorSeenValid bool
	if a := initSnap.activeAnchor; a != nil && a.Valid() {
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

	// Shared exit-finish hook invoked by the mounted overlay when its exit glide
	// completes or snaps under ReduceMotion.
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

	// Coordinate open/close lifecycle, modal/focus release, hidden suspension,
	// and exit timer. Window size is intentionally read via Peek inside
	// checkAvailability (not tracked here) so resize updates bounds and InView
	// before snapshots are compared.
	type lifeEnv struct {
		open      bool
		gen       uint64
		reduced   bool
		hidden    bool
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

	lifeMemo := ui.NewMemo(func() lifeEnv {
		snap := snapSig.Get()
		a := snap.activeAnchor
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
		return lifeEnv{
			open:      snap.open,
			gen:       snap.gen,
			reduced:   d.reducedMemo.Get(),
			hidden:    winHidden.Get(),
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
	})

	lastGen := initSnap.gen
	var (
		firstCheckCancel func()
		firstCheckGen    uint64
	)
	cancelFirstCheck := func() {
		if firstCheckCancel != nil {
			firstCheckCancel()
			firstCheckCancel = nil
		}
	}
	ui.OnCleanup(cancelFirstCheck)

	checkAvailability := func(env lifeEnv, enforceInitial bool) bool {
		if !st.core.IsOpen() {
			return false
		}
		curWinSz := winSize.Peek()
		if env.ownerDis || d.ownerDisabledNow() {
			st.markOwnerUnavailable()
			return false
		}
		if env.ownerIV {
			ownerSeenInView = true
		}
		if ownerSeenInView || enforceInitial {
			oSnap, oOK := evalAnchorElement(curWinSz, d.owner, env.ownerDis || d.ownerDisabledNow(), env.ownerIV, env.ownerIVM, false, st.core.LastOwner())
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
		if env.anchorEl.Valid() && (env.anchorDis || env.anchor.disabledNow()) {
			st.markAnchorLost()
			return false
		}
		if anchorSeenValid && !env.anchorEl.Valid() {
			// Anchor was previously mounted during this session and unmounted.
			st.markAnchorLost()
			return false
		}
		if env.anchorEl.Valid() && (anchorSeenInView || enforceInitial) {
			aSnap, aOK := evalAnchorElement(curWinSz, env.anchorEl, env.anchorDis || env.anchor.disabledNow(), env.anchorIV, env.anchorIVM, true, st.core.LastAnchor())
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
	ui.Watch(winSize.Get, func(next, prev ui.Size) {
		if !alive {
			return
		}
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

	scheduleFirstAvailabilityCheck := func(gen uint64) {
		cancelFirstCheck()
		firstCheckGen++
		chk := firstCheckGen
		var step int
		var loop *ui.FrameLoop
		loop = ui.OnFrame(func(_ ui.Frame) bool {
			if !alive || chk != firstCheckGen || !st.core.IsOpen() || st.core.OpenGeneration() != gen {
				if firstCheckCancel != nil {
					firstCheckCancel = nil
				}
				return false
			}
			if step == 0 {
				step = 1
				return true
			}
			firstCheckCancel = nil
			checkAvailability(lifeMemo.Peek(), true)
			return false
		})
		firstCheckCancel = loop.Stop
	}

	lifeWatchInit := false
	ui.Watch(lifeMemo.Get, func(next, prev lifeEnv) {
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
				st.syncSource(ui.Untrack(d.text.readSource))
			}
			if next.anchorEl.Valid() {
				anchorRectSig.Set(next.anchorEl.Bounds())
			} else {
				anchorRectSig.Set(ui.Rect{})
			}
			panelHeightSig.Set(st.core.LastPanelHeight())
			sessionKeySig.Set(overlaySessionKey{keyToken: keyToken, openGen: next.gen})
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
		needFocus := st.core.NeedsReturnFocus()
		firstFocus := 0
		if needFocus {
			firstFocus = st.core.BeginClose(next.reduced, c.Now(), exitMotionDuration)
		}
		if remaining, closing := st.core.ClosingRemaining(next.reduced, c.Now()); closing && presentSig.Peek() {
			stopExitTimer()
			closingGen := next.gen
			cancelExitTimer = c.After(remaining, func() {
				cancelExitTimer = nil
				finishExit(closingGen)
			})
			if needFocus {
				ui.Flush()
				requestCloseFocus(st, ui.Untrack(d.readFallback), firstFocus)
			}
			return
		}
		stopExitTimer()
		if presentSig.Peek() {
			presentSig.Set(false)
			ui.Flush()
		}
		if needFocus {
			requestCloseFocus(st, ui.Untrack(d.readFallback), firstFocus)
		}
	})

	// Track active anchor movement (including pure vertical Y movement and scroll
	// containers) via an inert anchored tracker layer while open.
	type anchorTrackKey struct {
		el ui.Element
	}
	trackList := ui.NewMemoFunc(func() []anchorTrackKey {
		if !openMemo.Get() || winHidden.Get() {
			return nil
		}
		a := anchorMemo.Get()
		if a == nil {
			return nil
		}
		el := a.elementGet()
		if !el.Valid() {
			return nil
		}
		return []anchorTrackKey{{el: el}}
	}, slices.Equal)

	ui.For(trackList, func(k anchorTrackKey) uint64 { return k.el.ID() }, func(k anchorTrackKey) {
		var postGen uint64
		var pending bool
		var pendingRect ui.Rect
		var trackAlive = true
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
						if !trackAlive || !alive || gen != postGen || !st.core.IsOpen() {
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

	// Mount the overlay keyed by (keyToken, openGen) whenever presentSig is true.
	activeSessions := ui.NewMemoFunc(func() []overlaySessionKey {
		if !presentSig.Get() {
			return nil
		}
		return []overlaySessionKey{sessionKeySig.Get()}
	}, slices.Equal)

	ui.For(activeSessions, func(k overlaySessionKey) overlaySessionKey { return k }, func(k overlaySessionKey) {
		mountPanelOverlay(d, k, openMemo, epochMemo, anchorMemo, anchorRectSig, panelHeightSig, winSize, dirReader, bodyScroll, &paintedGen, &paintedEpoch, finishExit)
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

	layoutMemo := ui.NewMemo(func() floatingpanelcore.PanelLayout {
		sz := winSize.Get()
		measuredAnchor := anchorRectSig.Get()
		anchorRect := st.core.EffectiveAnchor(toCoreRect(measuredAnchor))
		rtl := dirReader.Get() == ui.RightToLeft
		return floatingpanelcore.ResolveLayout(floatingpanelcore.LayoutInput{
			WindowW:        sz.Width,
			WindowH:        sz.Height,
			RequestedWidth: d.readWidth(),
			MeasuredHeight: panelHeightSig.Get(),
			Anchor:         anchorRect,
			Placement:      toCorePlacement(d.readPlacement()),
			RTL:            rtl,
		})
	})

	initLayout := ui.Untrack(layoutMemo.Get)
	firstOpenFrame := st.core.MarkEntered()
	st.core.RecordMorphOffset(initLayout.MorphDX, initLayout.MorphDY)
	initReduced := d.reducedMemo.Peek()

	initProgress := float32(1)
	if firstOpenFrame && !initReduced && ui.Untrack(openForSession.Get) {
		initProgress = 0
	}
	backAnim := ui.NewAnimated(initProgress, backdropEnterAnim)
	cardAnim := ui.NewAnimated(initProgress, cardEnterAnim)
	exitingSig := ui.NewSignal(!ui.Untrack(openForSession.Get))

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
	ui.Watch(layoutMemo.Get, func(l, _ floatingpanelcore.PanelLayout) {
		if alive && st.core.IsOpen() && st.core.MatchesGeneration(session.openGen) {
			st.core.RecordMorphOffset(l.MorphDX, l.MorphDY)
		}
	})

	// Drive entrance/exit pure-paint animations and ReduceMotion snaps.
	type motionEnv struct {
		open    bool
		reduced bool
	}
	motionInit := false
	ui.Watch(func() motionEnv {
		return motionEnv{
			open:    openForSession.Get(),
			reduced: d.reducedMemo.Get(),
		}
	}, func(next, prev motionEnv) {
		if !alive {
			return
		}
		if !motionInit {
			motionInit = true
			return
		}
		if next.open {
			exitingSig.Set(false)
			if next.reduced {
				backAnim.Stop()
				backAnim.Jump(1)
				cardAnim.Stop()
				cardAnim.Jump(1)
			}
			// Never replay entrance when ReduceMotion toggles false while already open.
			return
		}
		// Close started: snap immediately under ReduceMotion, else glide out inertly.
		exitingSig.Set(true)
		if next.reduced {
			backAnim.Stop()
			backAnim.Jump(0)
			cardAnim.Stop()
			cardAnim.Jump(0)
			finishExit(session.openGen)
			return
		}
		if prev.open {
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
			busy = ui.Untrack(d.text.readBusy)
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
		// before any overlay input reaches built-in or host-supplied controls
		// (body, footer, or TextPanel.Actions). If the session is no longer
		// valid, immediately retire and flush the overlay subtree so released
		// clicks or Enter/Space activations cannot run stale host callbacks.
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
					s.Dynamic(func() s.Attr {
						if d.readBackdrop() != BackdropScrim {
							return s.Background(s.Transparent)
						}
						tok := d.tokens.Get()
						scrim := tok.Surface.Scrim
						if layoutMemo.Get().HasAnchor {
							scrim = tok.Surface.ScrimSubtle
						}
						return s.Background(scrim)
					}),
					ui.LiveOpacity(backAnim),
				).
				IgnoreInput(closedForSession.Get).
				AccessHidden(closedForSession.Get)

			back.MaterialFunc(func() ui.Material {
				if d.readBackdrop() != BackdropBlur {
					return nil
				}
				tok := d.tokens.Get()
				scrim := tok.Surface.Scrim
				if layoutMemo.Get().HasAnchor {
					scrim = tok.Surface.ScrimSubtle
				}
				return backdropBlurMaterial{radius: backdropBlurRadius, tint: scrim}
			})

			// Guarded backdrop click dismisses without leaking presses across draft
			// replacements or zero-frame ancestor disable.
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
						Label(d.readTitle).
						Description(d.readSubtitle).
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
					// Absorb clicks on the card surface so they do not bubble to backdrop.
					dlg.OnClick(func() {})
					st.panelSlot.Bind(dlg)

					// Observe committed dialog height reactively so body height changes
					// flip placement without extra user input.
					dlgSize := dlg.Size()
					ui.Watch(dlgSize.Get, func(sz ui.Size, _ ui.Size) {
						if !alive || !st.core.IsOpen() || !st.core.MatchesGeneration(session.openGen) {
							return
						}
						if sz.Height > 0 {
							st.core.RecordPanelHeight(sz.Height)
							if panelHeightSig.Peek() != sz.Height {
								panelHeightSig.Set(sz.Height)
							}
						}
					})

					// Passive paint marker recording the visible painted (gen, epoch).
					var paintMarker ui.Element
					dlg.Children(func() {
						paintMarker = ui.Box().
							Style(probeOverlayStyle).
							PassThrough(true).
							IgnoreInput(true).
							AccessHidden(true).
							DimDisabled(false)
					})
					if paintMarker.Valid() {
						paintMarker.Draw(func(_ *ui.Painter, _ ui.Rect) {
							if alive && st.core.IsOpen() && st.core.MatchesGeneration(session.openGen) {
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
							if alive && paintMarker.Valid() {
								paintMarker.Repaint()
							}
						})
					}

					if d.configure != nil {
						d.configure(dlg)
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

			if !dlg.Valid() {
				return
			}

			chromeMemo := ui.NewMemo(func() floatingpanelcore.ChromeLayout {
				return floatingpanelcore.ResolveChromeLayout(floatingpanelcore.ChromeInput{
					HasTitle:        d.readTitle() != "",
					HasSubtitle:     d.readSubtitle() != "",
					HasIcon:         d.readIcon() != nil,
					ShowCloseButton: d.readShowClose(),
					HasFooter:       d.footer != nil || d.text != nil,
					PanelWidth:      layoutMemo.Get().PanelW,
				})
			})
			hasHeaderMemo := ui.NewMemo(func() bool { return chromeMemo.Get().HasHeader })

			dlg.Children(func() {
				ui.Show(hasHeaderMemo.Get, func() {
					renderPanelHeader(d, chromeMemo, bodyScroll, isUnavailableNow, currentSession, dismiss)
				})

				if d.text != nil {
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
						Children(func() {
							renderTextPanelBody(d, session, openForSession, epochMemo, paintedGen, paintedEpoch, isUnavailableNow, currentSession)
						})
				} else if d.body != nil {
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
						Children(d.body)
				}

				if d.text != nil {
					ui.Row().
						Key("fp-footer").
						Style(
							s.Width(s.Fill),
							s.MinWidth(0),
							s.Shrink(0),
							s.Wrap(true),
							s.Gap(8),
							s.Align(s.Center),
							s.Justify(s.End),
							s.BorderWidth(1, 0, 0, 0),
							s.Dynamic(func() s.Attr {
								tok := d.tokens.Get()
								ch := chromeMemo.Get()
								divider := tok.Border.Hairline
								if tok.Traits.StrongBorders || tok.HighContrast || c.Preferences().HighContrast {
									divider = tok.Border.Base
								}
								return s.Of(
									s.Padding(10, ch.FooterPaddingHoriz),
									s.BorderColor(divider),
									s.Background(tok.Surface.Subtle),
								)
							}),
						).
						Children(func() {
							renderTextPanelFooter(d, session, isUnavailableNow, currentSession)
						})
				} else if d.footer != nil {
					ui.Row().
						Key("fp-footer").
						Style(
							s.Width(s.Fill),
							s.MinWidth(0),
							s.Shrink(0),
							s.Wrap(true),
							s.Gap(8),
							s.Align(s.Center),
							s.Justify(s.End),
							s.BorderWidth(1, 0, 0, 0),
							s.Dynamic(func() s.Attr {
								tok := d.tokens.Get()
								ch := chromeMemo.Get()
								divider := tok.Border.Hairline
								if tok.Traits.StrongBorders || tok.HighContrast || c.Preferences().HighContrast {
									divider = tok.Border.Base
								}
								return s.Of(
									s.Padding(10, ch.FooterPaddingHoriz),
									s.BorderColor(divider),
									s.Background(tok.Surface.Subtle),
								)
							}),
						).
						Children(d.footer)
				}
			})
		}).Style(s.Position(s.Absolute), s.Insets(0), s.Background(s.Transparent))
	})
}

func renderPanelHeader(
	d panelStateDeps,
	chromeMemo *ui.Memo[floatingpanelcore.ChromeLayout],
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
	scrolledMemo := ui.NewMemo(func() bool {
		return bodyScroll.Y() > 0
	})
	var dividerCanvas ui.Element
	row.Children(func() {
		dividerCanvas = ui.Box().
			Style(probeOverlayStyle).
			PassThrough(true).
			IgnoreInput(true).
			AccessHidden(true).
			DimDisabled(false)
	})
	if dividerCanvas.Valid() {
		ui.Watch(scrolledMemo.Get, func(_, _ bool) {
			if dividerCanvas.Valid() {
				dividerCanvas.Repaint()
			}
		})
		dividerCanvas.Draw(func(p *ui.Painter, r ui.Rect) {
			if !scrolledMemo.Peek() {
				return
			}
			tok := d.tokens.Peek()
			if pt := p.Theme(); pt != nil && (tok == nil || tok.Native == nil || *pt != *tok.Native) {
				tok = theme.TokensPtrFor(pt)
			}
			div := tok.Border.Hairline
			if tok.Traits.StrongBorders || tok.HighContrast || p.Preferences().HighContrast {
				div = tok.Border.Base
			}
			if pt := p.Theme(); pt != nil && div.Themed() {
				div = pt.Resolve(div)
			}
			p.Line(r.X, r.Y+r.H-0.5, r.X+r.W, r.Y+r.H-0.5, 1, div)
		})
	}

	row.Children(func() {
		hasIcon := ui.NewMemo(func() bool { return d.readIcon() != nil })
		ui.Show(hasIcon.Get, func() {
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
				ui.DynamicOn(d.readIcon, func(svg *ui.SVG) {
					if svg == nil {
						return
					}
					ui.Icon(svg).Style(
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
			})
		})

		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
			hasTitle := ui.NewMemo(func() bool { return d.readTitle() != "" })
			ui.Show(hasTitle.Get, func() {
				ui.Text(d.readTitle).Style(
					s.FontWeight(600),
					s.LineHeight(1.3),
					s.SingleLine(true),
					s.MinWidth(0),
					s.Dynamic(func() s.Attr {
						return s.FontSize(d.tokens.Get().Typography.Subheading - 1)
					}),
				)
			})
			hasSub := ui.NewMemo(func() bool { return d.readSubtitle() != "" })
			ui.Show(hasSub.Get, func() {
				ui.Text(d.readSubtitle).Style(
					s.LineHeight(1.35),
					s.SingleLine(true),
					s.MinWidth(0),
					s.Dynamic(func() s.Attr {
						tok := d.tokens.Get()
						return s.Of(
							s.FontSize(tok.Typography.Caption),
							s.TextColor(tok.Text.Muted),
						)
					}),
				)
			})
		})

		showClose := ui.NewMemo(d.readShowClose)
		ui.Show(showClose.Get, func() {
			closeLabel := func() string {
				return i18n.TextFor(i18n.ResolveLocaleIn(c), "floatingPanelClose", nil)
			}
			b := button.IconButton(closeLabel, icons.X(), button.Style{
				Variant:          button.Quiet,
				Size:             button.Small,
				ReduceMotionFunc: d.reducedMemo.Get,
			}).Key("fp-header-close").Style(
				s.Width(28),
				s.Height(28),
				s.Dynamic(func() s.Attr {
					return s.Radius(d.tokens.Get().Radius.Control)
				}),
			)
			attachGuardedClick(b, isUnavailableNow, currentSession, false, nil, dismiss)
		})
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
