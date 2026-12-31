package notification

import (
	"math"
	"slices"
	"sort"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// StackMode selects how active notices arrange inside the viewport.
type StackMode uint8

const (
	// StackExpanded renders active notices in an always-open column.
	StackExpanded StackMode = iota
	// StackCollapsible tucks older notices behind the newest card and
	// expands the stack on pointer hover or keyboard focus.
	StackCollapsible
)

// Placement selects which trailing corner anchors the viewport.
type Placement uint8

const (
	// TopEnd anchors notices at the top trailing corner of the window.
	TopEnd Placement = iota
	// BottomEnd anchors notices at the bottom trailing corner of the window.
	BottomEnd
)

// Insets describes physical-edge offsets in DIP.
type Insets struct {
	// Top adds positive offset in DIP from the top window edge.
	Top float32
	// Right adds positive offset in DIP from the right window edge.
	Right float32
	// Bottom adds positive offset in DIP from the bottom window edge.
	Bottom float32
	// Left adds positive offset in DIP from the left window edge.
	Left float32
}

// ViewportOptions configures the window's single toast viewport.
// The zero value renders an expanded column at the top trailing corner.
type ViewportOptions struct {
	// Stack selects expanded column or collapsible tucked-card stacking; zero defaults to StackExpanded.
	Stack StackMode
	// Placement selects which trailing window corner anchors the toast stack; zero defaults to TopEnd.
	Placement Placement

	// Margin adds positive physical-edge offsets to the default 16 DIP card margin.
	// Zero and negative values add no offset; available width and height shrink accordingly.
	Margin Insets
}

const (
	collapsiblePeekStep  = float32(12)
	collapsibleScaleStep = float32(0.045)
	stackGap             = float32(12)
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

func sanitizeInsets(in Insets) Insets {
	return Insets{
		Top:    notificationMargin(in.Top),
		Right:  notificationMargin(in.Right),
		Bottom: notificationMargin(in.Bottom),
		Left:   notificationMargin(in.Left),
	}
}

type mountedCard struct {
	id          string
	seq         uint64
	orderSeq    uint64
	root        ui.Element
	size        ui.Reader[ui.Size]
	actionSpace *ui.Animated
	resizing    *ui.Signal[bool]
	holdSpace   *ui.Animated
	sliding     *ui.Signal[bool]
}

func (card mountedCard) stopAction() {
	if card.actionSpace != nil {
		card.actionSpace.Stop()
		card.resizing.Set(false)
	}
}

func (card mountedCard) stopHold() {
	if card.holdSpace != nil {
		card.holdSpace.Stop()
		card.sliding.Set(false)
	}
}

type pendingTuckedAnnounce struct {
	clock     *notificationClock
	gen       uint64
	baseTitle string
	baseDesc  string
}

type viewportController struct {
	rtl                      ui.Reader[bool]
	c                        *ui.Context
	viewportEl               ui.Element
	scroll                   *ui.ScrollState
	pressed                  ui.Element
	tokens                   ui.Reader[*theme.Tokens]
	reduced                  ui.Reader[bool]
	availability             *overlay.AvailabilityGate
	compact                  *ui.Memo[bool]
	expanded                 *ui.Memo[bool]
	mountedSig               *ui.Signal[bool]
	hoveredSig               *ui.Signal[bool]
	shrinking                *ui.Signal[bool]
	cardsSig                 *ui.Signal[[]mountedCard]
	focusPendSig             *ui.Signal[uint64]
	state                    *State
	unmounted                bool
	nextSeq                  uint64
	firstSeen                map[string]uint64
	cardHovered              map[uint64]bool
	cardHasExit              map[uint64]bool
	presentedSeq             map[uint64]bool
	pendingAnnounces         map[uint64]pendingTuckedAnnounce
	recentHolds              map[string]recentHold
	holdBatchGen             uint64
	hoverSlot                float32
	gapHovered               bool
	hoverFlushGen            uint64
	pendingRemovalHoverFlush bool
	keyboardClosing          bool
	keyCloseGen              uint64

	stack     StackMode
	placement Placement
	margin    Insets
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
	sort.Slice(dormant, func(i, j int) bool { return dormant[i].orderSeq < dormant[j].orderSeq })
	for _, entry := range dormant[:len(dormant)-maxDormantFirstSeen] {
		delete(vp.firstSeen, entry.id)
	}
}

// Action and reflow-hold spaces already move cards and the viewport each frame.
// Applying their position and height springs again would lag behind the edge.
func (vp *viewportController) movingAction() bool {
	cards := vp.cardsSig.Get()
	if len(cards) > 1 && !vp.expanded.Get() {
		cards = cards[len(cards)-1:]
	}
	for _, card := range cards {
		if card.resizing != nil && card.resizing.Get() {
			return true
		}
	}
	return false
}

func actionHeight(present bool) float32 {
	if present {
		return cardActionSpace
	}
	return 0
}

func (vp *viewportController) trackAction(card mountedCard, clock *notificationClock) {
	const (
		current uint64 = 1 << iota
		present
		instant
	)

	space := card.actionSpace
	readers.WatchUint64(func() uint64 {
		if !vp.mountedSig.Get() || !clock.active || clock.cardSeq != card.seq {
			return 0
		}
		flags := current
		if clock.noticeSig.Get().Action != "" {
			flags |= present
		}
		depth, _ := vp.cardDepthAndCount(card.seq)
		if (depth > 0 && !vp.expanded.Get()) || vp.reduced.Get() || vp.availability.Get().Hidden {
			flags |= instant
		}
		return flags
	}, func(flags, _ uint64) {
		if flags&current == 0 {
			return
		}
		height := actionHeight(flags&present != 0)
		if flags&instant != 0 {
			if space.Peek() != height {
				card.resizing.Set(true)
			}
			paintutil.Snap(space, height)
		} else if space.Target() != height {
			card.resizing.Set(true)
			space.Set(height)
		}
	})

	// Settled changes before layout. Keep the springs off through the frame
	// that commits the last height, including a snap when the window hides.
	ui.AfterFrame(func() {
		if card.resizing.Peek() && ui.Untrack(space.Settled) {
			card.resizing.Set(false)
		}
	})
}

func (vp *viewportController) registerCard(parts ui.ToastParts, clock *notificationClock) mountedCard {
	id := parts.ID
	if vp.firstSeen == nil {
		vp.firstSeen = make(map[string]uint64, 8)
	}
	orderSeq, seen := vp.firstSeen[id]
	if !seen {
		vp.nextSeq++
		orderSeq = vp.nextSeq
		vp.firstSeen[id] = orderSeq
	}
	// A new viewport can still share a clock with an exiting row.
	card := mountedCard{
		id:        id,
		seq:       parts.Root.ID(),
		orderSeq:  orderSeq,
		root:      parts.Root,
		size:      parts.Root.Size(),
		sliding:   ui.NewSignal(false).OwnedWrite(),
		holdSpace: ui.NewAnimated(0, reflowMoveAnimation),
	}
	if clock != nil && vp.stack == StackCollapsible {
		card.resizing = ui.NewSignal(false).OwnedWrite()
		card.actionSpace = ui.NewAnimated(actionHeight(clock.noticeSig.Peek().Action != ""), ui.Animation{
			Duration: theme.DurationNormal, Ease: ui.EaseOut,
		})
	}
	cards := vp.cardsSig.Peek()
	cur := make([]mountedCard, len(cards), len(cards)+1)
	copy(cur, cards)
	if oldIdx := slices.IndexFunc(cur, func(c mountedCard) bool { return c.id == id }); oldIdx >= 0 {
		// Same-ID replacement while the previous row is still registered:
		// swap in place and carry over any held space without counting as a close.
		old := cur[oldIdx]
		delete(vp.recentHolds, id)
		vp.transferHold(old, card)
		old.stopAction()
		old.stopHold()
		delete(vp.cardHasExit, old.seq)
		delete(vp.presentedSeq, old.seq)
		delete(vp.pendingAnnounces, old.seq)
		if vp.cardHovered[old.seq] {
			delete(vp.cardHovered, old.seq)
			if !vp.gapHovered && len(vp.cardHovered) == 0 {
				vp.pendingRemovalHoverFlush = true
			}
		}
		for k, rec := range vp.recentHolds {
			if rec.neighborSeq == old.seq {
				rec.neighborSeq = card.seq
				vp.recentHolds[k] = rec
			}
		}
		cur[oldIdx] = card
	} else {
		// Same-ID re-mount after an unregister in the same update batch:
		// cancel the placeholder hold space added for the outgoing row.
		if rec, ok := vp.recentHolds[id]; ok {
			delete(vp.recentHolds, id)
			vp.undoRecentHold(cur, card, rec)
		}
		i := len(cur)
		for i > 0 && cur[i-1].orderSeq > orderSeq {
			i--
		}
		cur = slices.Insert(cur, i, card)
	}
	vp.pruneFirstSeen(cur)
	if vp.shrinking != nil {
		vp.shrinking.Set(false)
	}
	vp.cardsSig.Set(cur)
	if !seen && vp.hoverSlot > 0 {
		vp.trimHolds(cur, vp.hoverSlot)
	}
	if !seen && len(cur) > 1 && vp.followingTail() {
		vp.scroll.ScrollTo(0, math.MaxFloat32)
	}
	return card
}

func (vp *viewportController) cleanupCard(seq uint64) { vp.removeCard(seq, vp.cardHasExit[seq]) }

func (vp *viewportController) removeCard(seq uint64, quiet bool) {
	if vp == nil || vp.unmounted {
		return
	}
	wasCardHovered := vp.cardHovered[seq]
	wasHovered := vp.hoveredSig.Peek()
	wasExpanded := vp.expanded != nil && vp.expanded.Peek()
	if wasCardHovered {
		delete(vp.cardHovered, seq)
	}
	delete(vp.cardHasExit, seq)
	delete(vp.presentedSeq, seq)
	delete(vp.pendingAnnounces, seq)
	cur := vp.cardsSig.Peek()
	idx := slices.IndexFunc(cur, func(c mountedCard) bool { return c.seq == seq })
	if idx < 0 {
		if wasCardHovered {
			vp.scheduleHoverFlush()
		}
		return
	}
	removed := cur[idx]
	removedHold := float32(0)
	if removed.holdSpace != nil {
		removedHold = max(0, removed.holdSpace.Peek())
	}
	removedHeight := vp.cardHeight(removed)
	// The row can still paint its Exit after the notice closes.
	removed.stopAction()
	removed.stopHold()
	next := slices.Delete(slices.Clone(cur), idx, idx+1)
	if len(next) == 0 {
		vp.clearEmptyViewport(next)
		if removedHold > 0 && !vp.keyboardClosing {
			vp.recordRecentHold(removed.id, recentHold{
				removedHold: removedHold,
				wasHovered:  wasHovered,
			})
		}
		return
	}

	vp.pruneFirstSeen(next)
	deferReflow := wasHovered && !vp.keyboardClosing
	absorbed := false

	if !quiet && vp.keyboardClosing {
		vp.collapseHeldSpaces(next)
	}

	if !quiet && (vp.stack == StackExpanded || wasExpanded) {
		delta := removedHold
		if removedHeight > 0 {
			delta += removedHeight + stackGap
		}
		if delta > 0 {
			if deferReflow {
				vp.hoverSlot = removedHeight + stackGap
			}
			if neighborIdx, ok := vp.reflowNeighborIndex(idx, len(cur)); ok {
				if neighborIdx > idx {
					neighborIdx--
				}
				neighbor := next[neighborIdx]
				if neighbor.holdSpace != nil {
					prevSliding := neighbor.sliding.Peek()
					prevHold := max(0, neighbor.holdSpace.Peek())
					total := prevHold + delta
					if deferReflow {
						paintutil.Snap(neighbor.holdSpace, total)
						neighbor.sliding.Set(false)
						absorbed = total > 0
					} else if !vp.reduced.Peek() && !vp.availability.Peek().Hidden {
						paintutil.Snap(neighbor.holdSpace, total)
						neighbor.sliding.Set(true)
						neighbor.holdSpace.Animate(0, reflowMoveAnimation)
						absorbed = true
					} else {
						paintutil.Snap(neighbor.holdSpace, 0)
						neighbor.sliding.Set(false)
					}
					if absorbed {
						vp.recordRecentHold(removed.id, recentHold{
							neighborSeq: neighbor.seq,
							addedDelta:  max(0, total-prevHold),
							prevSliding: prevSliding,
							removedHold: removedHold,
							wasHovered:  wasHovered,
							hadNeighbor: total > prevHold,
						})
					}
				}
			}
		}
	}
	if !absorbed && removedHold > 0 && !vp.keyboardClosing {
		vp.recordRecentHold(removed.id, recentHold{
			removedHold: removedHold,
			wasHovered:  wasHovered,
		})
	}

	if !quiet && vp.shrinking != nil && vp.stack == StackExpanded {
		vp.shrinking.Set(!absorbed && !vp.reduced.Peek())
	}
	vp.cardsSig.Set(next)

	if wasCardHovered && !vp.gapHovered && len(vp.cardHovered) == 0 {
		vp.pendingRemovalHoverFlush = true
	}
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

func formatNoticeAnnouncement(n Notice) string {
	switch {
	case n.Title != "" && n.Description != "":
		return n.Title + ". " + n.Description
	case n.Title != "":
		return n.Title
	default:
		return n.Description
	}
}

func tuckedUpdateAnnouncement(prevTitle, prevDesc string, next Notice) string {
	// Tucked cards hide inner text via AccessHidden; live regions only observe Title changes.
	if next.Title != prevTitle {
		if next.Description != "" && next.Description != prevDesc {
			return next.Description
		}
		return ""
	}
	if next.Description != "" && next.Description != prevDesc {
		return formatNoticeAnnouncement(next)
	}
	return ""
}

func (vp *viewportController) announceInPlaceUpdate(c *ui.Context, clock *notificationClock, prev, next Notice) {
	if vp == nil || vp.unmounted || clock == nil {
		if say := formatNoticeAnnouncement(next); say != "" && c != nil {
			c.Announce(say)
		}
		return
	}
	cards := vp.cardsSig.Peek()
	idx := slices.IndexFunc(cards, func(card mountedCard) bool { return card.id == clock.nativeID })
	if idx < 0 || !vp.presentedSeq[cards[idx].seq] {
		if say := formatNoticeAnnouncement(next); say != "" && c != nil {
			c.Announce(say)
		}
		return
	}
	if vp.stack != StackCollapsible {
		return
	}
	seq := cards[idx].seq
	if vp.pendingAnnounces == nil {
		vp.pendingAnnounces = make(map[uint64]pendingTuckedAnnounce, 4)
	}
	entry, exists := vp.pendingAnnounces[seq]
	if !exists || entry.clock != clock {
		entry = pendingTuckedAnnounce{
			clock:     clock,
			baseTitle: prev.Title,
			baseDesc:  prev.Description,
		}
	}
	entry.gen = clock.gen
	vp.pendingAnnounces[seq] = entry
}

func (vp *viewportController) enterHover() {
	vp.pendingRemovalHoverFlush = false
	vp.hoverFlushGen++
	vp.freezeHeldSpaces()
	if !vp.hoveredSig.Peek() {
		vp.hoveredSig.Set(true)
		if vp.state != nil {
			vp.state.syncTimers()
		}
	}
}

func (vp *viewportController) setCardHover(seq uint64, in bool) {
	if vp == nil || vp.unmounted {
		return
	}
	if in {
		if !vp.isCardSeqMounted(seq) {
			return
		}
		if vp.cardHovered == nil {
			vp.cardHovered = make(map[uint64]bool, 4)
		}
		vp.cardHovered[seq] = true
		vp.enterHover()
		return
	}
	if !vp.cardHovered[seq] {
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
		vp.enterHover()
		return
	}
	if !vp.gapHovered {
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
		vp.hoverSlot = 0
		vp.collapseHeldSpaces(vp.cardsSig.Peek())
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

func viewportWidth(winW float32, margin Insets) float32 {
	return min(384+2*scrollShadowPadding, max(0, winW-2*viewportOuterGutter-margin.Left-margin.Right))
}

func viewportMaxHeight(winH float32, margin Insets) float32 {
	return max(0, winH-2*viewportOuterGutter-margin.Top-margin.Bottom)
}

// ToastViewportBase disposes the previous native layer synchronously.
// Its cleanup needs the incoming owner only during this handoff.
// View construction is confined to the UI thread. Restore the enclosing
// installation if a callback builds another window.
var installing *ui.Context

func (vp *viewportController) releaseLayer(c *ui.Context) {
	clear(vp.pendingAnnounces)
	st := vp.state
	if installing == c {
		// A same-state remount has already bound its new controller.
		if st.vp == nil || st.vp == vp {
			st.retiring = true
			defer func() { st.retiring = false }()
			st.DismissAll()
		}
		return
	}
	// A native viewport will use its own copy of each notice.
	for _, cl := range st.clocks {
		if cl.nativeDirty && cl.nativeBind != 0 {
			st.attachNative(c, cl, *cl.noticeSig.Peek())
		}
	}
}

// Viewport styles the window's one native toast viewport with the
// selected stack presentation, placement and optional margin offsets.
// Call once in the window's root view, outside conditional pages. It does not
// steal focus or block the rest of the window. A nil state still renders native
// toasts without host-managed timers or focus tracking.
// Reusing a native toast ID in the same frame or while all three slots
// stay occupied may preserve the previous toast's stack position.
func Viewport(st *State, o ViewportOptions) ui.Element {
	c := ui.Current()
	// The native toast layer has its own owner. Keep its bindings on the
	// last values published by this scope when the host unmounts.
	scopeTokens, scopeReduced := theme.TokensOf(), motion.Reduced()
	tokens := ui.NewSignal(scopeTokens.Peek()).OwnedWrite()
	reduced := ui.NewSignal(scopeReduced.Peek()).OwnedWrite()
	readers.WatchSnapshot(scopeTokens.Get, func(next, _ *theme.Tokens) { tokens.Set(next) })
	readers.WatchBool(scopeReduced.Get, func(next, _ bool) { reduced.Set(next) })
	winSize := c.Size()
	margin := sanitizeInsets(o.Margin)

	// Native toasts live in a window layer with no link to the mounting subtree.
	direction := mount.WatchDirection(c, paintutil.InertOwner())
	vp := &viewportController{
		c:            c,
		tokens:       tokens,
		reduced:      reduced,
		mountedSig:   ui.NewSignal(true).OwnedWrite(),
		hoveredSig:   ui.NewSignal(false).OwnedWrite(),
		shrinking:    ui.NewSignal(false).OwnedWrite(),
		cardsSig:     ui.NewSignalFunc[[]mountedCard](nil, nil).OwnedWrite(),
		focusPendSig: ui.NewSignal(uint64(0)).OwnedWrite(),
		stack:        o.Stack,
		placement:    o.Placement,
		margin:       margin,
	}

	previous := installing
	installing = c
	defer func() { installing = previous }()
	if st != nil {
		st.setContext(c)
		st.vp = vp
		vp.state = st
	}

	var viewportEl ui.Element
	ui.ToastViewportBase(func(v ui.Element) {
		viewportEl = v
		vp.viewportEl = v
		if vp.stack == StackExpanded {
			if st != nil && st.scroll != nil {
				vp.scroll = st.scroll
			} else {
				vp.scroll = ui.NewScrollState()
				if st != nil {
					st.scroll = vp.scroll
				}
			}
			v.TrackScroll(vp.scroll)
		}
		mount.MirrorDirection(v, direction)
		// A direction set on the returned viewport also applies to its cards.
		vp.rtl = ui.NewMemo(func() bool { return mount.Direction(c, v) == ui.RightToLeft })
		vp.availability = overlay.TrackAvailability(v, nil, nil)
		if st != nil {
			st.stopUnmountedHiddenWatch()
			ui.OnCleanup(func() { vp.releaseLayer(c) })
		}

		vp.compact = ui.NewMemo(func() bool {
			w := viewportWidth(winSize.Get().Width, vp.margin)
			return w-2*scrollShadowPadding < compactCardWidth
		})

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
		mount.ObserveInput(v, func(ev ui.InputEvent) {
			switch ev.Kind {
			case ui.InputKeyDown:
				if ev.Mods == 0 && (ev.Key == ui.KeyEscape || ev.Key == ui.KeyEnter) {
					vp.markKeyboardClose()
				}
			case ui.InputKeyUp:
				if ev.Mods == 0 && ev.Key == ui.KeySpace {
					vp.markKeyboardClose()
				}
			case ui.InputPointerDown, ui.InputPointerUp:
				vp.clearKeyboardClose()
			}
		})
		ui.AfterFrame(func() {
			if vp.unmounted {
				return
			}
			cards := vp.cardsSig.Peek()
			vp.fitHolds(cards)
			if len(vp.pendingAnnounces) > 0 {
				tuckedEligible := vp.stack == StackCollapsible && (vp.expanded == nil || !vp.expanded.Peek())
				for i, card := range cards {
					p, ok := vp.pendingAnnounces[card.seq]
					if !ok {
						continue
					}
					delete(vp.pendingAnnounces, card.seq)
					if !tuckedEligible || len(cards)-1-i == 0 {
						continue
					}
					if p.clock == nil || !p.clock.active || p.clock.gen != p.gen {
						continue
					}
					if say := tuckedUpdateAnnouncement(p.baseTitle, p.baseDesc, clockNoticePeek(p.clock)); say != "" && vp.c != nil {
						vp.c.Announce(say)
					}
				}
				clear(vp.pendingAnnounces)
			}
			if len(cards) > 0 {
				if vp.presentedSeq == nil {
					vp.presentedSeq = make(map[uint64]bool, 4)
				}
				for _, card := range cards {
					vp.presentedSeq[card.seq] = true
				}
			}
			// With fewer than three rows no native toast can be waiting offscreen.
			// Forget closed IDs only once replacements in this batch have mounted.
			if len(cards) < notificationLimit && len(vp.firstSeen) > len(cards) {
				for id := range vp.firstSeen {
					if !vp.isCardMounted(id) {
						vp.forgetSeq(id)
					}
				}
			}
			if !vp.pendingRemovalHoverFlush {
				return
			}
			vp.pendingRemovalHoverFlush = false
			vp.scheduleHoverFlush()
		})

		position := &ui.Transition{Position: true, Animation: collapsibleStackSpring}
		shrink := &ui.Transition{Height: true, Animation: ui.Animation{Duration: theme.DurationNormal, Ease: ui.EaseIn}}
		v.Style(s.Dynamic(func() s.Attr {
			sz := winSize.Get()
			bottom := vp.placement == BottomEnd
			red := reduced.Get()
			rtl := vp.rtl.Get()
			cards := vp.cardsSig.Get()
			n := len(cards)
			exp := vp.expanded.Get()

			w := viewportWidth(sz.Width, vp.margin)
			maxH := viewportMaxHeight(sz.Height, vp.margin)

			var anchorV s.Attr
			if bottom {
				anchorV = s.Bottom(viewportOuterGutter + vp.margin.Bottom)
			} else {
				anchorV = s.Top(viewportOuterGutter + vp.margin.Top)
			}
			end := vp.margin.Right
			if rtl {
				end = vp.margin.Left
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

			collapsible := vp.stack == StackCollapsible
			var padAttr s.Attr
			var gapAttr s.Attr
			var revAttr s.Attr
			var animAttr s.Attr
			overflow := s.Overflow(s.Scroll)

			if collapsible {
				revAttr = s.Reverse(!bottom)
				if exp {
					padAttr = s.Padding(scrollShadowPadding)
					gapAttr = s.Gap(stackGap)
				} else {
					peekSpace := float32(n-1) * collapsiblePeekStep
					gapAttr = s.Gap(0)
					if bottom {
						// The clip shrinks before the viewport slides down. Keep
						// the anchored front card visible while the stack folds.
						if !red && cards[n-1].size.Get().Height+peekSpace+2*scrollShadowPadding <= maxH {
							overflow = s.Overflow(s.Visible)
						}
						padAttr = s.Padding(scrollShadowPadding+peekSpace, scrollShadowPadding, scrollShadowPadding, scrollShadowPadding)
					} else {
						padAttr = s.Padding(scrollShadowPadding, scrollShadowPadding, scrollShadowPadding+peekSpace, scrollShadowPadding)
					}
				}
				if bottom && !red && !vp.movingLayout() {
					animAttr = ui.Animate(position)
				}
			} else {
				padAttr = s.Padding(scrollShadowPadding)
				gapAttr = s.Gap(stackGap)
				revAttr = s.Reverse(false)
				// Ease-in height keeps the scroll clip ahead of ease-out reflow and
				// exiting cards while a notice leaves, without clipping arriving cards.
				if !red && vp.shrinking.Get() && !vp.movingHold() {
					animAttr = ui.Animate(shrink)
				}
			}

			return s.Of(
				s.Position(s.Absolute),
				anchorV,
				anchorH,
				s.Width(w),
				s.MaxHeight(maxH),
				s.MinHeight(0),
				overflow,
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
				KeepFocus().
				AccessHidden(true).
				Hidden(func() bool { return len(vp.cardsSig.Get()) == 0 }).
				Style(
					s.Position(s.Absolute),
					s.Insets(scrollShadowPadding),
					s.ZIndex(-1),
				).
				OnHover(func(in bool) { vp.setGapHover(in) })
		})
	}, func(parts ui.ToastParts) {
		if vp.unmounted {
			return
		}
		curState := vp.state
		var clock *notificationClock
		if curState != nil {
			clock = curState.clockByNativeID(parts.ID)
		}
		card := vp.registerCard(parts, clock)
		ui.OnCleanup(func() {
			// Native rows can leave the visible three without a dismissal.
			// Only explicit dismissals should hold their place under the pointer.
			if (clock == nil && vp.hoveredSig.Peek()) || (clock != nil && clock.evicted) {
				vp.removeCard(card.seq, true)
				return
			}
			vp.cleanupCard(card.seq)
		})
		notificationCard(c, vp, curState, parts, clock, card)
	})

	if st != nil {
		// Flush deferred notices and reconcile elapsed unmount time outside
		// the viewport's owned reactive scope.
		c.Post(func() {
			if !vp.unmounted && vp.state == st {
				st.flushDeferredNative(c)
				st.syncTimers()
			}
		})
	}

	// Keep managed countdown timers synced with focus, cards, and window hidden state.
	readers.WatchUint64(func() uint64 {
		var bits uint64
		if vp.availability.Get().Hidden {
			bits |= 1 << 0
		}
		if viewportEl.Valid() && viewportEl.FocusWithin() {
			bits |= 1 << 2
		}
		return bits | (uint64(len(vp.cardsSig.Get())) << 8)
	}, func(_, _ uint64) {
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
		for _, card := range vp.cardsSig.Peek() {
			card.stopAction()
			card.stopHold()
		}
		vp.cardsSig.Set(nil)
		vp.mountedSig.Set(false)
		vp.shrinking.Set(false)
		vp.gapHovered = false
		vp.pendingRemovalHoverFlush = false
		vp.keyboardClosing = false
		clear(vp.cardHovered)
		clear(vp.cardHasExit)
		clear(vp.presentedSeq)
		clear(vp.pendingAnnounces)
		clear(vp.recentHolds)
		vp.hoverSlot = 0
		vp.holdBatchGen++
		vp.hoveredSig.Set(false)
		if vp.state != nil && vp.state.vp == vp {
			vp.state.detachTimers()
			vp.state.vp = nil
		}
		vp.viewportEl = ui.Element{}
		vp.c = nil
	})

	return viewportEl
}
