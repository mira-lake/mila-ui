package floatingpanel

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/floatingpanelcore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
)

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

func hasLiveFocus(c *ui.Context) bool {
	if c == nil {
		return false
	}
	root := c.Root()
	return (root.Valid() && ui.Untrack(root.FocusWithin)) || c.FocusInOverlay()
}

type panelOverlayHandles struct {
	layer    ui.Element
	modalBox ui.Element
}

type closeFocusPlan struct {
	needFocus         bool
	anchorLost        bool
	fallbackStart     int
	hostMoved         bool
	overrideAnchor    *Anchor
	closedAnchor      *Anchor
	closedAnchorValid bool
	closingGen        uint64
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

// panelFocusCoordinator manages the modal focus-return scope, passive focus
// relay across OnConfirm successor overlays, explicit anchor-swap focus
// retargeting, and post-popLayer OnClose / FallbackFocus delivery.
type panelFocusCoordinator struct {
	c        *ui.Context
	st       *State
	opts     PanelOptions
	alive    *bool
	keyToken uint64

	handles           panelOverlayHandles
	focusScopeSeq     uint64
	focusScopeSeqSig  *ui.Signal[uint64]
	focusScopeMounted bool
	focusHolderEl     ui.Element
	focusScopeModalEl ui.Element

	relayWaiting         bool
	relayWaitingSig      *ui.Signal[bool]
	flushedRelay         bool
	flushedRelaySig      *ui.Signal[bool]
	onFlushedRelayEnd    func()
	relayPlan            closeFocusPlan
	handoffArmedGen      uint64
	flushedRelayArmedGen uint64
	confirmTracking      bool
	confirmLeftToPage    bool
	closedGen            uint64

	currentSessionAnchor   *Anchor
	scopeOverrideAnchor    *Anchor
	nextOpenOverrideAnchor *Anchor

	preOpenHadFocus      bool
	preOpenAnchorFocused bool

	pendingClose         closeFocusPlan
	pendingScopeClose    closeFocusPlan
	hasPendingScopeClose bool
	closeScopeCheckSig   *ui.Signal[uint64]
	closeScopeCheckMemo  *ui.Memo[uint64]
	closeDeliverSeqSig   *ui.Signal[uint64]
	lastCloseSeq         uint64
}

func newPanelFocusCoordinator(
	c *ui.Context,
	st *State,
	opts PanelOptions,
	alive *bool,
	keyToken uint64,
	initOpen bool,
	onFlushedRelayEnd func(),
) *panelFocusCoordinator {
	var initSeq uint64
	var initClosedGen uint64
	if initOpen {
		initSeq = 1
	} else {
		initClosedGen = st.core.OpenGeneration()
	}
	checkSig := ui.NewSignal(uint64(0)).OwnedWrite()
	fc := &panelFocusCoordinator{
		c:                    c,
		st:                   st,
		opts:                 opts,
		alive:                alive,
		keyToken:             keyToken,
		focusScopeSeq:        initSeq,
		focusScopeSeqSig:     ui.NewSignal(initSeq).OwnedWrite(),
		relayWaitingSig:      ui.NewSignal(false).OwnedWrite(),
		flushedRelaySig:      ui.NewSignal(false).OwnedWrite(),
		onFlushedRelayEnd:    onFlushedRelayEnd,
		closedGen:            initClosedGen,
		currentSessionAnchor: st.activeAnchor,
		closeScopeCheckSig:   checkSig,
		closeScopeCheckMemo:  ui.NewMemo(func() uint64 { return checkSig.Get() }),
		closeDeliverSeqSig:   ui.NewSignal(uint64(0)).OwnedWrite(),
		lastCloseSeq:         st.closeSeq,
	}
	if initOpen {
		var initAnchorEl ui.Element
		if a := st.activeAnchor; a != nil {
			initAnchorEl = a.Element()
		}
		fc.capturePreOpenFocus(initAnchorEl)
	}
	st.handoffOwnerID = keyToken
	st.confirmStart = fc.onConfirmStart
	st.confirmHandoff = fc.onConfirmHandoff
	return fc
}

func (fc *panelFocusCoordinator) cleanup() {
	if fc.st.handoffOwnerID == fc.keyToken {
		fc.st.confirmStart = nil
		fc.st.confirmHandoff = nil
		fc.st.handoffOwnerID = 0
	}
}

func (fc *panelFocusCoordinator) capturePreOpenFocus(anchorEl ui.Element) {
	fc.preOpenHadFocus = hasLiveFocus(fc.c)
	fc.preOpenAnchorFocused = anchorEl.Valid() && ui.Untrack(anchorEl.Focused)
}

func (fc *panelFocusCoordinator) onLayerFocusLeave() {
	if fc.confirmTracking && !fc.c.FocusInOverlay() {
		fc.confirmLeftToPage = true
	}
}

func (fc *panelFocusCoordinator) onConfirmStart() bool {
	if !*fc.alive {
		return false
	}
	fc.confirmLeftToPage = false
	had := fc.handles.layer.Valid() && ui.Untrack(fc.handles.layer.FocusWithin)
	fc.confirmTracking = had
	return had
}

func (fc *panelFocusCoordinator) onConfirmHandoff(hadPanelFocus, closedSameGen bool) {
	leftToPage := fc.confirmLeftToPage
	fc.confirmTracking = false
	fc.confirmLeftToPage = false
	if !*fc.alive || !closedSameGen {
		return
	}
	inPanel := fc.handles.layer.Valid() && ui.Untrack(fc.handles.layer.FocusWithin)
	if inPanel && fc.focusHolderEl.Valid() {
		fc.focusHolderEl.Focus(ui.FocusOptions{PreventScroll: true})
		fc.handoffArmedGen = fc.st.core.OpenGeneration()
		fc.flushedRelayArmedGen = 0
		return
	}
	// If OnConfirm synchronously flushed a successor overlay before returning,
	// that overlay captured a control inside handles.layer as its native return
	// target. Park handles.layer immediately in zero-size pass-through relay
	// mode before batch flush unmounts it or marks it inert.
	if hadPanelFocus && !leftToPage && !inPanel && fc.c.FocusInOverlay() &&
		fc.handles.layer.Valid() && fc.focusHolderEl.Valid() {
		fc.flushedRelayArmedGen = fc.st.core.OpenGeneration()
		fc.setFlushedRelay(true)
	}
}

func (fc *panelFocusCoordinator) setRelayWaiting(waiting bool) {
	fc.relayWaiting = waiting
	if fc.relayWaitingSig.Peek() != waiting {
		fc.relayWaitingSig.Set(waiting)
	}
}

func (fc *panelFocusCoordinator) setFlushedRelay(active bool) {
	was := fc.flushedRelay
	fc.flushedRelay = active
	if fc.flushedRelaySig.Peek() != active {
		fc.flushedRelaySig.Set(active)
	}
	if was && !active && fc.onFlushedRelayEnd != nil {
		fc.onFlushedRelayEnd()
	}
}

func (fc *panelFocusCoordinator) cancelRelayForHostFocus() {
	if !fc.relayWaiting {
		return
	}
	fc.setRelayWaiting(false)
	fc.setFlushedRelay(false)
	fc.relayPlan = closeFocusPlan{}
	fc.scopeOverrideAnchor = nil
	fc.handoffArmedGen = 0
	fc.flushedRelayArmedGen = 0
	fc.pendingClose = closeFocusPlan{}
	if fc.focusScopeSeqSig.Peek() != 0 {
		fc.focusScopeSeqSig.Set(0)
	}
}

func (fc *panelFocusCoordinator) finishRelay() {
	if !fc.relayWaiting {
		return
	}
	fc.setRelayWaiting(false)
	fc.setFlushedRelay(false)
	plan := fc.relayPlan
	fc.relayPlan = closeFocusPlan{}
	fc.scopeOverrideAnchor = nil
	// Re-check whether the originally live anchor (or swapped override anchor)
	// became unmounted or disabled while the successor overlay held focus. If
	// so, promote to anchorLost so FallbackFocus takes over even when native
	// popLayer restores a still-live KeepFocus pre-open target.
	target := plan.closedAnchor
	hadLiveTarget := plan.closedAnchorValid
	if plan.overrideAnchor != nil {
		target = plan.overrideAnchor
		hadLiveTarget = true
	}
	if hadLiveTarget && (target == nil || !target.Valid() || target.disabledNow()) {
		plan.anchorLost = true
		if plan.fallbackStart < 1 {
			plan.fallbackStart = 1
		}
	}
	fc.pendingClose = plan
	fc.focusScopeSeqSig.Set(0)
}

func (fc *panelFocusCoordinator) scheduleCloseDelivery(nextCloseSeq uint64, force bool) {
	if nextCloseSeq != fc.lastCloseSeq || force {
		fc.lastCloseSeq = nextCloseSeq
		fc.closeDeliverSeqSig.Set(fc.closeDeliverSeqSig.Peek() + 1)
	}
}

func (fc *panelFocusCoordinator) suspendHidden(nextCloseSeq uint64) {
	fc.pendingClose = closeFocusPlan{}
	fc.pendingScopeClose = closeFocusPlan{}
	fc.hasPendingScopeClose = false
	fc.setRelayWaiting(false)
	fc.setFlushedRelay(false)
	fc.relayPlan = closeFocusPlan{}
	fc.scopeOverrideAnchor = nil
	fc.nextOpenOverrideAnchor = nil
	fc.handoffArmedGen = 0
	fc.flushedRelayArmedGen = 0
	fc.confirmTracking = false
	fc.confirmLeftToPage = false
	if fc.st.core.IsOpen() {
		fc.closedGen = 0
	}
	if fc.handles.modalBox.Valid() {
		fc.handles.modalBox.Hidden(true)
	}
	if fc.focusScopeModalEl.Valid() {
		fc.focusScopeModalEl.Hidden(true)
	}
	if fc.focusScopeSeqSig.Peek() != 0 {
		fc.focusScopeSeqSig.Set(0)
	}
	fc.scheduleCloseDelivery(nextCloseSeq, false)
}

func (fc *panelFocusCoordinator) onGenerationChange(open bool, _ uint64, anchor *Anchor) {
	prevAnchor := fc.currentSessionAnchor
	fc.currentSessionAnchor = anchor
	if open && fc.focusScopeSeqSig.Peek() != 0 && !fc.relayWaiting && anchor != prevAnchor {
		// Host synchronously swapped anchors while this focus scope remained
		// active (for example inside OnConfirm); carry the retargeted anchor
		// for the rest of this focus scope across same-anchor reopens and relay.
		if anchor != nil && anchor.Valid() {
			fc.scopeOverrideAnchor = anchor
		} else {
			fc.scopeOverrideAnchor = nil
		}
	}
}

func (fc *panelFocusCoordinator) beginOpen(anchorEl ui.Element) {
	fc.pendingClose = closeFocusPlan{}
	fc.pendingScopeClose = closeFocusPlan{}
	fc.hasPendingScopeClose = false
	fc.closedGen = 0
	fc.handoffArmedGen = 0
	fc.flushedRelayArmedGen = 0
	fc.setFlushedRelay(false)
	// Mount the focus-return modal scope strictly below the visual overlay
	// layer so popLayer restores pre-open focus immediately when close begins,
	// even while the visual layer glides out.
	if fc.focusScopeSeqSig.Peek() == 0 || fc.relayWaiting {
		fc.setRelayWaiting(false)
		fc.relayPlan = closeFocusPlan{}
		fc.scopeOverrideAnchor = fc.nextOpenOverrideAnchor
		fc.nextOpenOverrideAnchor = nil
		fc.capturePreOpenFocus(anchorEl)
		fc.focusScopeSeq++
		fc.focusScopeSeqSig.Set(fc.focusScopeSeq)
		return
	}
	fc.nextOpenOverrideAnchor = nil
}

func (fc *panelFocusCoordinator) beginClose(noMotion bool, gen uint64) {
	st := fc.st
	needFocus := st.core.NeedsReturnFocus()
	// Ignore duplicate lifecycle refreshes (such as window activation toggles
	// or trigger unmounts while a successor overlay is relaying) for a
	// generation whose close has already begun.
	if fc.closedGen == gen && !needFocus {
		return
	}
	fc.closedGen = gen

	rawFirst := 0
	anchorLost := false
	fallbackStart := 0
	if needFocus {
		rawFirst = st.core.BeginClose(noMotion, fc.c.Now(), exitMotionDuration)
		anchorLost = rawFirst >= 1
		fallbackStart = rawFirst
		if fc.preOpenHadFocus && !fc.preOpenAnchorFocused && fallbackStart < 1 {
			fallbackStart = 1
		}
	}

	inPanelLayer := fc.handles.layer.Valid() && ui.Untrack(fc.handles.layer.FocusWithin)
	inFocusScope := fc.focusHolderEl.Valid() && ui.Untrack(fc.focusHolderEl.Focused)
	if inPanelLayer && fc.focusHolderEl.Valid() {
		fc.focusHolderEl.Focus(ui.FocusOptions{PreventScroll: true})
		inFocusScope = fc.focusHolderEl.Valid() && ui.Untrack(fc.focusHolderEl.Focused)
	}
	hostMovedToPage := !inPanelLayer && !inFocusScope && fc.c.Root().Valid() && ui.Untrack(fc.c.Root().FocusWithin)

	if fc.handles.modalBox.Valid() {
		fc.handles.modalBox.Hidden(true)
	}

	closedAnchorValid := st.activeAnchor != nil && st.activeAnchor.Valid() && !st.activeAnchor.disabledNow()

	// Defer the focus-scope teardown check behind one memo hop so any successor
	// overlay (such as another floatingpanel or surface.Dialog) opened inside
	// OnConfirm mounts first and claims focusHolderEl before we decide between
	// immediate popLayer vs passive relay mode.
	fc.pendingScopeClose = closeFocusPlan{
		needFocus:         needFocus,
		anchorLost:        anchorLost,
		fallbackStart:     fallbackStart,
		hostMoved:         hostMovedToPage,
		overrideAnchor:    fc.scopeOverrideAnchor,
		closedAnchor:      st.activeAnchor,
		closedAnchorValid: closedAnchorValid,
		closingGen:        gen,
	}
	fc.hasPendingScopeClose = true
	fc.closeScopeCheckSig.Set(fc.closeScopeCheckSig.Peek() + 1)
}

func (fc *panelFocusCoordinator) mountScopeCheck() {
	ui.Watch(fc.closeScopeCheckMemo.Get, func(_, _ uint64) {
		if !*fc.alive || !fc.hasPendingScopeClose {
			return
		}
		plan := fc.pendingScopeClose
		fc.pendingScopeClose = closeFocusPlan{}
		fc.hasPendingScopeClose = false
		if fc.st.core.IsOpen() || !fc.st.core.MatchesGeneration(plan.closingGen) {
			return
		}

		handoffArmed := fc.handoffArmedGen == plan.closingGen
		fc.handoffArmedGen = 0
		flushedRelayArmed := fc.flushedRelayArmedGen == plan.closingGen
		fc.flushedRelayArmedGen = 0

		inPanelLayer := fc.handles.layer.Valid() && ui.Untrack(fc.handles.layer.FocusWithin)
		inFocusScope := fc.focusHolderEl.Valid() && ui.Untrack(fc.focusHolderEl.Focused)
		otherOverlayTookFocus := !inPanelLayer && !inFocusScope && fc.c.FocusInOverlay()

		// If OnConfirm synchronously opened a successor overlay (either batched
		// after handoff to focusHolderEl, or flushed directly from handles.layer),
		// keep the focus scope (and parked handles.layer when flushed) mounted
		// non-modally as a passive relay until the successor overlay closes or
		// the host moves focus to page controls.
		if plan.needFocus && !plan.anchorLost && !plan.hostMoved && (handoffArmed || flushedRelayArmed) &&
			otherOverlayTookFocus && fc.focusScopeSeqSig.Peek() != 0 && fc.focusHolderEl.Valid() {
			if fc.focusScopeModalEl.Valid() {
				fc.focusScopeModalEl.Hidden(true)
			}
			fc.relayPlan = plan
			fc.relayPlan.needFocus = true
			if !flushedRelayArmed {
				fc.setFlushedRelay(false)
			}
			fc.setRelayWaiting(true)
			fc.pendingClose = closeFocusPlan{
				closedAnchor: plan.closedAnchor,
				closingGen:   plan.closingGen,
			}
			fc.scheduleCloseDelivery(fc.st.closeSeq, false)
			return
		}

		fc.setFlushedRelay(false)
		fc.setRelayWaiting(false)
		fc.relayPlan = closeFocusPlan{}
		fc.scopeOverrideAnchor = nil
		scopeWasOpen := fc.focusScopeSeqSig.Peek() != 0
		fc.pendingClose = plan
		if scopeWasOpen {
			fc.focusScopeSeqSig.Set(0)
		} else {
			fc.scheduleCloseDelivery(fc.st.closeSeq, plan.needFocus)
		}
	})
}

func (fc *panelFocusCoordinator) mountScope() {
	// While passively relaying focus for a successor overlay, watch for focus
	// returning directly to page controls (zero overhead outside relay mode) so
	// the hidden scope layer (and any parked overlay layer) unmounts immediately.
	ui.Show(fc.relayWaitingSig.Get, func() {
		if root := fc.c.Root(); root.Valid() {
			readers.WatchBool(root.FocusWithin, func(inPage, _ bool) {
				if inPage && *fc.alive && fc.relayWaiting {
					fc.cancelRelayForHostFocus()
				}
			})
		}
		if fc.flushedRelay && fc.handles.layer.Valid() {
			layer := fc.handles.layer
			readers.WatchBool(layer.FocusWithin, func(inLayer, _ bool) {
				if !inLayer || !*fc.alive || !fc.relayWaiting || !fc.flushedRelay {
					return
				}
				// Transfer returned focus from the parked overlay into
				// focusHolderEl so scopeLayer's popLayer observes had == true
				// and restores the original pre-open target.
				if fc.focusHolderEl.Valid() {
					fc.focusHolderEl.Focus(ui.FocusOptions{PreventScroll: true})
				}
				if fc.relayWaiting {
					fc.finishRelay()
				}
			})
		}
	})

	// Dedicated modal focus-return scope mounted strictly below the visual
	// overlay while open. Unmounting it at close start restores the native
	// pre-open focus immediately while the visual layer remains mounted for its
	// pure-paint exit glide; transitioning to sequence 0 runs strictly after
	// popLayer completes to trigger OnClose and optional fallback focus.
	mount.KeyedUint64(fc.focusScopeSeqSig.Get, func(seq uint64) {
		if seq == 0 {
			if !*fc.alive || !fc.focusScopeMounted {
				return
			}
			fc.focusScopeMounted = false
			fc.scheduleCloseDelivery(fc.st.closeSeq, fc.pendingClose.needFocus)
			return
		}
		fc.focusScopeMounted = true
		overlay.Owner(nil, func(scopeLayer ui.Element) {
			scopeLayer.AccessHidden(true)
			holder := ui.Box().
				Style(s.Position(s.Absolute), s.Width(0), s.Height(0)).
				PassThrough(true).
				AccessHidden(true).
				FocusRing(false).
				TabStop(false)
			scopeModal := ui.Box().
				Style(s.Position(s.Absolute), s.Width(0), s.Height(0)).
				PassThrough(true).
				IgnoreInput(true).
				AccessHidden(true).
				Modal()
			holder.OnFocus(func(focused bool) {
				if !focused || !*fc.alive || !fc.relayWaiting || fc.focusScopeSeqSig.Peek() != seq {
					return
				}
				fc.finishRelay()
			})
			fc.focusHolderEl = holder
			fc.focusScopeModalEl = scopeModal
			ui.OnCleanup(func() {
				if fc.focusHolderEl == holder {
					fc.focusHolderEl = ui.Element{}
				}
				if fc.focusScopeModalEl == scopeModal {
					fc.focusScopeModalEl = ui.Element{}
				}
			})
		})
	})
}

func (fc *panelFocusCoordinator) mountCloseDelivery() {
	// Deliver OnClose notifications strictly after the modal focus scope (and
	// visual overlay under reduced motion) has popped, so host focus changes or
	// dialogs opened inside OnClose are never clobbered by close focus return.
	ui.Watch(fc.closeDeliverSeqSig.Get, func(_, _ uint64) {
		if !*fc.alive {
			return
		}
		plan := fc.pendingClose
		fc.pendingClose = closeFocusPlan{}

		// Apply anchor-loss fallback or explicit anchor-swap focus before
		// OnClose so the host can still override focus inside OnClose.
		if plan.needFocus && !plan.hostMoved && !fc.st.core.IsOpen() && fc.st.core.MatchesGeneration(plan.closingGen) {
			if plan.anchorLost {
				requestCloseFocus(fc.st, fc.opts.FallbackFocus, plan.fallbackStart)
			} else if plan.overrideAnchor != nil {
				if plan.overrideAnchor.Valid() && !plan.overrideAnchor.disabledNow() {
					plan.overrideAnchor.Focus()
				} else {
					requestCloseFocus(fc.st, fc.opts.FallbackFocus, 1)
				}
			}
		}

		deliverCloses(fc.st, fc.opts.OnClose)
		if !*fc.alive {
			return
		}

		// Record explicit anchor swaps performed synchronously inside OnClose.
		if fc.st.core.IsOpen() && plan.closingGen != 0 && fc.st.core.OpenGeneration() != plan.closingGen {
			if fc.st.activeAnchor != nil && fc.st.activeAnchor != plan.closedAnchor && fc.st.activeAnchor.Valid() {
				if fc.focusScopeSeqSig.Peek() != 0 && !fc.relayWaiting {
					fc.scopeOverrideAnchor = fc.st.activeAnchor
				} else {
					fc.nextOpenOverrideAnchor = fc.st.activeAnchor
				}
			}
			return
		}

		if !plan.needFocus || fc.st.core.IsOpen() || !fc.st.core.MatchesGeneration(plan.closingGen) {
			return
		}
		if !hasLiveFocus(fc.c) {
			requestCloseFocus(fc.st, fc.opts.FallbackFocus, plan.fallbackStart)
		}
	})
}
