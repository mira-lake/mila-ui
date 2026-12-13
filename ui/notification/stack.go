package notification

import (
	"math"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// NotificationStackMode selects how active notices arrange inside the viewport.
type NotificationStackMode uint8

const (
	// NotificationStackExpanded renders active notices in an always-open column.
	NotificationStackExpanded NotificationStackMode = iota
	// NotificationStackCollapsible tucks older notices behind the newest card and
	// expands the stack on pointer hover or keyboard focus.
	NotificationStackCollapsible
)

// Placement selects which trailing corner anchors the viewport.
type Placement uint8

const (
	// NotificationTopEnd anchors notices at the top trailing corner of the window.
	NotificationTopEnd Placement = iota
	// NotificationBottomEnd anchors notices at the bottom trailing corner of the window.
	NotificationBottomEnd
)

// NotificationInsets describes physical-edge offsets in DIP.
type NotificationInsets struct {
	Top, Right, Bottom, Left float32
}

// NotificationViewportOptions configures the window's single toast viewport.
// The zero value renders an expanded column at the top trailing corner.
// Optional *Func fields override their static counterparts reactively when non-nil.
type NotificationViewportOptions struct {
	Stack     NotificationStackMode
	StackFunc func() NotificationStackMode

	Placement     Placement
	PlacementFunc func() Placement

	// Margin adds positive physical-edge offsets to the default 16 DIP card margin.
	// Zero and negative values add no offset; available width and height shrink accordingly.
	Margin     NotificationInsets
	MarginFunc func() NotificationInsets

	ReduceMotion     bool
	ReduceMotionFunc func() bool

	// StateFunc optionally overrides the state parameter reactively.
	StateFunc func() *State
}

const (
	collapsiblePeekStep  = float32(12)
	collapsibleScaleStep = float32(0.045)
	collapsibleStackGap  = float32(12)
	viewportOuterGutter  = float32(2)
	scrollShadowPadding  = float32(14)
	compactCardWidth     = float32(180)
	maxDormantFirstSeen  = 64
)

var collapsibleStackSpring = ui.Animation{
	Spring: ui.SpringOptions{Duration: theme.DurationSlow},
}

func notificationMargin(v float32) float32 {
	if v > 0 && v <= math.MaxFloat32 {
		return v
	}
	return 0
}

func sanitizeInsets(in NotificationInsets) NotificationInsets {
	return NotificationInsets{
		Top:    notificationMargin(in.Top),
		Right:  notificationMargin(in.Right),
		Bottom: notificationMargin(in.Bottom),
		Left:   notificationMargin(in.Left),
	}
}

type stackMaterialPalette struct {
	mode         theme.AppearanceMode
	highContrast bool
	surface      theme.SurfaceTokens
	border       theme.BorderTokens
}

type mountedCard struct {
	id       string
	seq      uint64
	orderSeq uint64
}

type viewportController struct {
	c             *ui.Context
	viewportEl    ui.Element
	tokens        ui.Reader[*theme.Tokens]
	reduced       ui.Reader[bool]
	winSize       ui.Reader[ui.Size]
	compact       *ui.Memo[bool]
	expanded      *ui.Memo[bool]
	mountedSig    *ui.Signal[bool]
	hoveredSig    *ui.Signal[bool]
	cardsSig      *ui.Signal[[]mountedCard]
	focusPendSig  *ui.Signal[uint64]
	state         *State
	unmounted     bool
	nextSeq       uint64
	firstSeen     map[string]uint64
	cardHovered   map[uint64]bool
	gapHovered    bool
	hoverFlushGen uint64

	readStack     func() NotificationStackMode
	readPlacement func() Placement
	readMargin    func() NotificationInsets
}

func (vp *viewportController) forgetSeq(id string) {
	if vp == nil || id == "" {
		return
	}
	delete(vp.firstSeen, id)
}

func (vp *viewportController) pruneFirstSeen(mounted []mountedCard) {
	if vp == nil || len(vp.firstSeen) <= len(mounted)+maxDormantFirstSeen {
		return
	}
	type dormantEntry struct {
		id       string
		orderSeq uint64
	}
	var dormant []dormantEntry
	for id, orderSeq := range vp.firstSeen {
		if slices.ContainsFunc(mounted, func(c mountedCard) bool { return c.id == id }) {
			continue
		}
		if vp.state != nil && vp.state.clockByNativeID(id) != nil {
			continue
		}
		dormant = append(dormant, dormantEntry{id: id, orderSeq: orderSeq})
	}
	if len(dormant) <= maxDormantFirstSeen {
		return
	}
	slices.SortFunc(dormant, func(a, b dormantEntry) int {
		switch {
		case a.orderSeq < b.orderSeq:
			return -1
		case a.orderSeq > b.orderSeq:
			return 1
		default:
			return 0
		}
	})
	for _, entry := range dormant[:len(dormant)-maxDormantFirstSeen] {
		delete(vp.firstSeen, entry.id)
	}
}

func (vp *viewportController) registerCard(id string) uint64 {
	vp.nextSeq++
	seq := vp.nextSeq
	if vp.firstSeen == nil {
		vp.firstSeen = make(map[string]uint64, 8)
	}
	orderSeq, ok := vp.firstSeen[id]
	if !ok {
		orderSeq = seq
		vp.firstSeen[id] = orderSeq
	}
	cur := slices.Clone(vp.cardsSig.Peek())
	cur = append(cur, mountedCard{id: id, seq: seq, orderSeq: orderSeq})
	slices.SortStableFunc(cur, func(a, b mountedCard) int {
		switch {
		case a.orderSeq < b.orderSeq:
			return -1
		case a.orderSeq > b.orderSeq:
			return 1
		case a.seq < b.seq:
			return -1
		case a.seq > b.seq:
			return 1
		default:
			return 0
		}
	})
	vp.pruneFirstSeen(cur)
	vp.cardsSig.Set(cur)
	return seq
}

func (vp *viewportController) unregisterCard(seq uint64) {
	if vp.cardHovered[seq] {
		delete(vp.cardHovered, seq)
		vp.scheduleHoverFlush()
	}
	cur := vp.cardsSig.Peek()
	idx := slices.IndexFunc(cur, func(c mountedCard) bool { return c.seq == seq })
	if idx < 0 {
		return
	}
	next := slices.Delete(slices.Clone(cur), idx, idx+1)
	if len(next) == 0 {
		clear(vp.firstSeen)
		if vp.gapHovered || len(vp.cardHovered) > 0 {
			vp.gapHovered = false
			clear(vp.cardHovered)
			vp.hoveredSig.Set(false)
		}
	} else {
		vp.pruneFirstSeen(next)
	}
	vp.cardsSig.Set(next)
}

func (vp *viewportController) cardDepthAndCount(seq uint64) (depth, count int) {
	cards := vp.cardsSig.Get()
	n := len(cards)
	if n == 0 {
		return 0, 0
	}
	for i := n - 1; i >= 0; i-- {
		if cards[i].seq == seq {
			return n - 1 - i, n
		}
	}
	return 0, n
}

func (vp *viewportController) isCardMounted(id string) bool {
	if vp == nil || id == "" {
		return false
	}
	return slices.ContainsFunc(vp.cardsSig.Peek(), func(c mountedCard) bool { return c.id == id })
}

func (vp *viewportController) setCardHover(seq uint64, in bool) {
	if vp == nil || vp.unmounted {
		return
	}
	if in {
		if vp.cardHovered == nil {
			vp.cardHovered = make(map[uint64]bool, 4)
		}
		vp.cardHovered[seq] = true
		vp.hoverFlushGen++
		if !vp.hoveredSig.Peek() {
			vp.hoveredSig.Set(true)
		}
		if vp.state != nil {
			vp.state.syncTimers()
		}
		return
	}
	delete(vp.cardHovered, seq)
	vp.scheduleHoverFlush()
}

func (vp *viewportController) setGapHover(in bool) {
	if vp == nil || vp.unmounted {
		return
	}
	if in {
		vp.gapHovered = true
		vp.hoverFlushGen++
		if !vp.hoveredSig.Peek() {
			vp.hoveredSig.Set(true)
		}
		if vp.state != nil {
			vp.state.syncTimers()
		}
		return
	}
	vp.gapHovered = false
	vp.scheduleHoverFlush()
}

func (vp *viewportController) scheduleHoverFlush() {
	if vp == nil || vp.unmounted {
		return
	}
	if vp.gapHovered || len(vp.cardHovered) > 0 {
		return
	}
	vp.hoverFlushGen++
	gen := vp.hoverFlushGen
	vp.c.Post(func() {
		if vp.unmounted || vp.hoverFlushGen != gen {
			return
		}
		if vp.gapHovered || len(vp.cardHovered) > 0 {
			return
		}
		if vp.hoveredSig.Peek() {
			vp.hoveredSig.Set(false)
		}
		if vp.state != nil {
			vp.state.syncTimers()
		}
	})
}

func (vp *viewportController) hasViewportFocus() bool {
	if vp == nil || !vp.viewportEl.Valid() {
		return false
	}
	return ui.Untrack(vp.viewportEl.FocusWithin)
}

func (vp *viewportController) bumpFocusPending() {
	if vp != nil && vp.focusPendSig != nil {
		vp.focusPendSig.Set(vp.focusPendSig.Peek() + 1)
	}
}

func (vp *viewportController) attachState(next *State) {
	prev := vp.state
	if prev == next {
		if next != nil {
			next.ctx = vp.c
			next.vp = vp
		}
		return
	}
	if prev != nil {
		prev.retire()
	}
	vp.state = next
	if next != nil {
		next.ctx = vp.c
		next.vp = vp
		next.reconcileAfterMount()
	}
}

func viewportWidth(winW float32, margin NotificationInsets) float32 {
	return min(384+2*scrollShadowPadding, max(0, winW-2*viewportOuterGutter-margin.Left-margin.Right))
}

func viewportMaxHeight(winH float32, margin NotificationInsets) float32 {
	return max(0, winH-2*viewportOuterGutter-margin.Top-margin.Bottom)
}

// NotificationViewportWithOptions styles the window's one native toast viewport
// with the selected stack presentation, placement and optional appearance.
// Rebinding dismisses the previous state's notices and clears its focus tracking.
// Call once in the window's root view, outside conditional pages.
// A nil state still renders native toasts without host-managed timers or focus tracking.
func NotificationViewportWithOptions(st *State, o NotificationViewportOptions) ui.Element {
	c := ui.Current()
	tokens := theme.TokensOf()
	winSize := c.Size()

	var reduced ui.Reader[bool]
	if o.ReduceMotionFunc != nil {
		reduced = motion.Reduced(o.ReduceMotionFunc)
	} else {
		reduced = motion.Reduced(o.ReduceMotion)
	}

	readStack := func() NotificationStackMode { return o.Stack }
	if o.StackFunc != nil {
		readStack = o.StackFunc
	}
	readPlacement := func() Placement { return o.Placement }
	if o.PlacementFunc != nil {
		readPlacement = o.PlacementFunc
	}
	readMargin := func() NotificationInsets { return sanitizeInsets(o.Margin) }
	if o.MarginFunc != nil {
		fn := o.MarginFunc
		readMargin = func() NotificationInsets { return sanitizeInsets(fn()) }
	}
	readState := func() *State { return st }
	if o.StateFunc != nil {
		readState = o.StateFunc
	}

	vp := &viewportController{
		c:             c,
		tokens:        tokens,
		reduced:       reduced,
		winSize:       winSize,
		mountedSig:    ui.NewSignal(true).OwnedWrite(),
		hoveredSig:    ui.NewSignal(false).OwnedWrite(),
		cardsSig:      ui.NewSignalFunc[[]mountedCard](nil, nil).OwnedWrite(),
		focusPendSig:  ui.NewSignal(uint64(0)).OwnedWrite(),
		readStack:     readStack,
		readPlacement: readPlacement,
		readMargin:    readMargin,
	}

	vp.compact = ui.NewMemo(func() bool {
		w := viewportWidth(winSize.Get().Width, readMargin())
		return w-2*scrollShadowPadding < compactCardWidth
	})

	var initState *State
	readers.Untrack(func() { initState = readState() })
	if initState != nil {
		initState.ctx = c
		initState.vp = vp
		vp.state = initState
	}

	var viewportEl ui.Element
	ui.ToastViewportBase(func(v ui.Element) {
		viewportEl = v
		vp.viewportEl = v

		vp.expanded = ui.NewMemo(func() bool {
			cards := vp.cardsSig.Get()
			hov := vp.hoveredSig.Get()
			foc := v.FocusWithin()
			_ = vp.focusPendSig.Get()
			pending := vp.state != nil && vp.state.focusNext != ""
			return len(cards) > 1 && (hov || foc || pending)
		})

		v.Hidden(func() bool { return !vp.mountedSig.Get() })
		v.PassThrough(func() bool { return len(vp.cardsSig.Get()) == 0 })
		v.IgnoreInput(func() bool { return len(vp.cardsSig.Get()) == 0 })

		v.Style(s.Dynamic(func() s.Attr {
			sz := winSize.Get()
			margin := readMargin()
			stack := readStack()
			bottom := readPlacement() == NotificationBottomEnd
			red := reduced.Get()
			rtl := c.Direction() == ui.RightToLeft
			cards := vp.cardsSig.Get()
			n := len(cards)
			exp := vp.expanded.Get()

			w := viewportWidth(sz.Width, margin)
			maxH := viewportMaxHeight(sz.Height, margin)

			var anchorV s.Attr
			if bottom {
				anchorV = s.Bottom(viewportOuterGutter + margin.Bottom)
			} else {
				anchorV = s.Top(viewportOuterGutter + margin.Top)
			}
			end := margin.Right
			if rtl {
				end = margin.Left
			}
			anchorH := s.InsetEnd(viewportOuterGutter + end)

			if n == 0 {
				return s.Of(
					s.Position(s.Absolute),
					anchorV,
					anchorH,
					s.Width(w),
					s.MaxHeight(maxH),
					s.MinHeight(0),
					s.Overflow(s.Visible),
					s.Padding(0),
					s.Gap(0),
				)
			}

			collapsible := stack == NotificationStackCollapsible
			var padAttr s.Attr
			var gapAttr s.Attr
			var revAttr s.Attr
			var animAttr s.Attr

			if collapsible {
				revAttr = s.Reverse(!bottom)
				if exp {
					padAttr = s.Padding(scrollShadowPadding)
					gapAttr = s.Gap(collapsibleStackGap)
				} else {
					peekSpace := float32(n-1) * collapsiblePeekStep
					gapAttr = s.Gap(0)
					if bottom {
						padAttr = s.Padding(scrollShadowPadding+peekSpace, scrollShadowPadding, scrollShadowPadding, scrollShadowPadding)
					} else {
						padAttr = s.Padding(scrollShadowPadding, scrollShadowPadding, scrollShadowPadding+peekSpace, scrollShadowPadding)
					}
				}
				if bottom && !red {
					animAttr = ui.Animate(&ui.Transition{
						Position:  true,
						Animation: collapsibleStackSpring,
					})
				}
			} else {
				padAttr = s.Padding(scrollShadowPadding)
				gapAttr = s.Gap(12)
				revAttr = s.Reverse(false)
			}

			return s.Of(
				s.Position(s.Absolute),
				anchorV,
				anchorH,
				s.Width(w),
				s.MaxHeight(maxH),
				s.MinHeight(0),
				s.Overflow(s.Scroll),
				padAttr,
				gapAttr,
				revAttr,
				animAttr,
			)
		}))

		// Passive gap hover bridge keeps hover alive across inter-card gaps
		// without overwriting ToastViewportBase's native v.OnHover callback.
		v.Children(func() {
			ui.Box().
				AccessHidden(true).
				Hidden(func() bool { return len(vp.cardsSig.Get()) == 0 }).
				Style(
					s.Position(s.Absolute),
					s.Insets(scrollShadowPadding),
					s.ZIndex(-1),
				).
				OnHover(vp.setGapHover)
		})
	}, func(parts ui.ToastParts) {
		if vp.unmounted {
			return
		}
		seq := vp.registerCard(parts.ID)
		ui.OnCleanup(func() {
			vp.unregisterCard(seq)
		})
		curState := vp.state
		var clock *notificationClock
		if curState != nil {
			clock = curState.clockByNativeID(parts.ID)
		}
		notificationCard(c, vp, curState, parts, clock, seq)
	})

	// Observe reactive StateFunc swaps (always reading mountedSig so static
	// closures never trip StaticEffects).
	if o.StateFunc != nil {
		readers.WatchSnapshot(func() *State {
			if !vp.mountedSig.Get() {
				return nil
			}
			return readState()
		}, func(next, _ *State) {
			if vp.unmounted {
				return
			}
			vp.attachState(next)
		})
	}
	if initState != nil {
		// Reconcile any elapsed time from a previous unmount once mounted.
		c.Post(func() {
			if !vp.unmounted && vp.state == initState {
				initState.reconcileAfterMount()
			}
		})
	}

	// Keep managed countdown timers synced with hover, focus, cards, and window state.
	winHidden := c.WindowHidden()
	winActive := c.WindowActive()
	readers.WatchSnapshot(func() [5]int {
		mounted := vp.mountedSig.Get()
		hov := vp.hoveredSig.Get()
		hid := winHidden.Get()
		act := winActive.Get()
		n := len(vp.cardsSig.Get())
		foc := 0
		if viewportEl.Valid() && viewportEl.FocusWithin() {
			foc = 1
		}
		b := func(v bool) int {
			if v {
				return 1
			}
			return 0
		}
		return [5]int{b(mounted) + b(hov)<<1 + b(hid)<<2 + b(act)<<3, foc, n, 0, 0}
	}, func(_, _ [5]int) {
		if vp.unmounted || vp.state == nil {
			return
		}
		if vp.state.focusNext != "" {
			vp.state.applyFocusNext()
		}
		vp.state.syncTimers()
	})

	ui.OnCleanup(func() {
		vp.unmounted = true
		vp.mountedSig.Set(false)
		vp.gapHovered = false
		clear(vp.cardHovered)
		vp.hoveredSig.Set(false)
		if vp.state != nil && vp.state.vp == vp {
			vp.state.pauseAllForUnmount()
			vp.state.vp = nil
		}
	})

	return viewportEl
}
