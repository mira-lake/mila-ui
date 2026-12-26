package notification

import (
	"slices"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var reflowMoveAnimation = ui.Animation{
	Duration: theme.DurationNormal,
	Ease:     motion.EaseOutExpo,
}

type recentHold struct {
	neighborSeq uint64
	addedDelta  float32
	prevSliding bool
	removedHold float32
	wasHovered  bool
	hadNeighbor bool
}

func (vp *viewportController) movingHold() bool {
	for _, card := range vp.cardsSig.Get() {
		if card.sliding != nil && card.sliding.Get() {
			return true
		}
	}
	return false
}

func (vp *viewportController) movingLayout() bool {
	return vp.movingAction() || vp.movingHold()
}

func (vp *viewportController) trackHold(card mountedCard) {
	if card.holdSpace == nil || card.sliding == nil {
		return
	}
	hidden := vp.c.WindowHidden()
	readers.WatchBool(func() bool {
		return vp.reduced.Get() || hidden.Get()
	}, func(instant, _ bool) {
		if !instant || !card.sliding.Peek() {
			return
		}
		paintutil.Snap(card.holdSpace, 0)
		card.sliding.Set(false)
	})
	ui.AfterFrame(func() {
		if card.sliding.Peek() && ui.Untrack(card.holdSpace.Settled) {
			card.sliding.Set(false)
		}
	})
}

func (vp *viewportController) cardHeight(card mountedCard) float32 {
	if card.root.Valid() {
		if h := card.root.LayoutBounds().H; h > 0 {
			return h
		}
	}
	if card.size != nil {
		if h := card.size.Peek().Height; h > 0 {
			return h
		}
	}
	return 0
}

// reflowNeighborIndex returns the index in cur (ordered oldest -> newest) of the
// surviving card that would shift into cur[idx]'s visual coordinates when cur[idx]
// closes. Expanded TopEnd stacks top-to-bottom from the top edge (next card moves up);
// all other combinations shift cur[idx-1] toward the anchor edge.
func (vp *viewportController) reflowNeighborIndex(idx, n int) (int, bool) {
	if vp.stack == StackExpanded && vp.placement == TopEnd {
		if idx+1 < n {
			return idx + 1, true
		}
		return -1, false
	}
	if idx > 0 {
		return idx - 1, true
	}
	return -1, false
}

func (vp *viewportController) freezeHeldSpaces() {
	if vp == nil || vp.unmounted {
		return
	}
	for _, card := range vp.cardsSig.Peek() {
		if card.holdSpace == nil {
			continue
		}
		if (card.sliding != nil && card.sliding.Peek()) || !ui.Untrack(card.holdSpace.Settled) {
			card.holdSpace.Stop()
			if card.sliding != nil && card.sliding.Peek() {
				card.sliding.Set(false)
			}
		}
	}
}

func (vp *viewportController) collapseHeldSpaces(cards []mountedCard) {
	if vp == nil || vp.unmounted || len(cards) == 0 {
		return
	}
	instant := vp.reduced.Peek() || vp.c.WindowHidden().Peek()
	if vp.stack == StackCollapsible && len(cards) > 1 {
		stillExpanded := vp.hoveredSig.Peek() || vp.hasViewportFocus() || (vp.state != nil && vp.state.focusNext != "")
		if !stillExpanded {
			// Tucked absolute-positioned cards must not inherit an expanded height while refolding.
			instant = true
		}
	}
	for _, card := range cards {
		if card.holdSpace == nil {
			continue
		}
		cur := max(0, card.holdSpace.Peek())
		if cur <= 0 {
			if card.sliding.Peek() {
				paintutil.Snap(card.holdSpace, 0)
				card.sliding.Set(false)
			}
			continue
		}
		if instant {
			paintutil.Snap(card.holdSpace, 0)
			card.sliding.Set(false)
		} else {
			card.sliding.Set(true)
			card.holdSpace.Animate(0, reflowMoveAnimation)
		}
	}
}

func (vp *viewportController) markKeyboardClose() {
	if vp == nil || vp.unmounted {
		return
	}
	vp.keyboardClosing = true
	vp.keyCloseGen++
	gen := vp.keyCloseGen
	vp.c.Post(func() {
		if !vp.unmounted && vp.keyCloseGen == gen {
			vp.keyboardClosing = false
		}
	})
}

func (vp *viewportController) clearKeyboardClose() {
	if vp == nil {
		return
	}
	vp.keyboardClosing = false
	vp.keyCloseGen++
}

func (vp *viewportController) setCardHasExit(seq uint64, hasExit bool) {
	if vp == nil || vp.unmounted {
		return
	}
	if !hasExit || !vp.isCardSeqMounted(seq) {
		delete(vp.cardHasExit, seq)
		return
	}
	if vp.cardHasExit == nil {
		vp.cardHasExit = make(map[uint64]bool, 4)
	}
	vp.cardHasExit[seq] = true
}

func (vp *viewportController) isCardSeqMounted(seq uint64) bool {
	if vp == nil {
		return false
	}
	return slices.ContainsFunc(vp.cardsSig.Peek(), func(c mountedCard) bool { return c.seq == seq })
}

func (vp *viewportController) scheduleRecentHoldClear() {
	if vp == nil || vp.unmounted {
		return
	}
	vp.holdBatchGen++
	gen := vp.holdBatchGen
	vp.c.Post(func() {
		if !vp.unmounted && vp.holdBatchGen == gen {
			clear(vp.recentHolds)
		}
	})
}

func (vp *viewportController) recordRecentHold(id string, rec recentHold) {
	if vp == nil || vp.unmounted || id == "" {
		return
	}
	if vp.recentHolds == nil {
		vp.recentHolds = make(map[string]recentHold, 4)
	}
	vp.recentHolds[id] = rec
	vp.scheduleRecentHoldClear()
}

func (vp *viewportController) applyTransferredHold(card mountedCard, hold float32, wasHovered bool) {
	if hold <= 0 || card.holdSpace == nil {
		return
	}
	if (vp.hoveredSig.Peek() || wasHovered) && !vp.keyboardClosing {
		paintutil.Snap(card.holdSpace, hold)
		card.sliding.Set(false)
		vp.hoverFlushGen++
		if wasHovered && !vp.hoveredSig.Peek() {
			vp.hoveredSig.Set(true)
			vp.pendingRemovalHoverFlush = true
		}
		return
	}
	if !vp.reduced.Peek() && !vp.c.WindowHidden().Peek() {
		paintutil.Snap(card.holdSpace, hold)
		card.sliding.Set(true)
		card.holdSpace.Animate(0, reflowMoveAnimation)
	}
}

func (vp *viewportController) transferHold(old, next mountedCard) {
	if old.holdSpace == nil {
		return
	}
	vp.applyTransferredHold(next, max(0, old.holdSpace.Peek()), vp.hoveredSig.Peek())
}

func (vp *viewportController) undoRecentHold(cur []mountedCard, card mountedCard, rec recentHold) {
	if rec.hadNeighbor && rec.addedDelta > 0 {
		if idx := slices.IndexFunc(cur, func(c mountedCard) bool { return c.seq == rec.neighborSeq }); idx >= 0 {
			neighbor := cur[idx]
			if neighbor.holdSpace != nil {
				remaining := max(0, neighbor.holdSpace.Peek()-rec.addedDelta)
				if remaining <= 0 {
					paintutil.Snap(neighbor.holdSpace, 0)
					neighbor.sliding.Set(false)
				} else if (vp.hoveredSig.Peek() || rec.wasHovered) && !vp.keyboardClosing {
					paintutil.Snap(neighbor.holdSpace, remaining)
					neighbor.sliding.Set(false)
				} else if rec.prevSliding && !vp.reduced.Peek() && !vp.c.WindowHidden().Peek() {
					paintutil.Snap(neighbor.holdSpace, remaining)
					neighbor.sliding.Set(true)
					neighbor.holdSpace.Animate(0, reflowMoveAnimation)
				} else {
					paintutil.Snap(neighbor.holdSpace, remaining)
					neighbor.sliding.Set(false)
				}
			}
		}
	}
	if rec.removedHold > 0 {
		vp.applyTransferredHold(card, rec.removedHold, rec.wasHovered)
	}
}

func (vp *viewportController) clearEmptyViewport(next []mountedCard) {
	clear(vp.firstSeen)
	clear(vp.recentHolds)
	vp.pendingRemovalHoverFlush = false
	vp.hoverFlushGen++
	if vp.shrinking != nil {
		vp.shrinking.Set(false)
	}
	if vp.gapHovered || len(vp.cardHovered) > 0 || vp.hoveredSig.Peek() {
		vp.gapHovered = false
		clear(vp.cardHovered)
		vp.hoveredSig.Set(false)
	}
	vp.cardsSig.Set(next)
}

func (vp *viewportController) cleanupCard(seq uint64) {
	if vp == nil || vp.unmounted {
		return
	}
	if vp.cardHasExit[seq] {
		delete(vp.cardHasExit, seq)
		vp.removeCardQuietly(seq)
		return
	}
	vp.unregisterCard(seq)
}

func (vp *viewportController) removeCardQuietly(seq uint64) {
	if vp == nil || vp.unmounted {
		return
	}
	wasCardHovered := vp.cardHovered[seq]
	wasHovered := vp.hoveredSig.Peek()
	if wasCardHovered {
		delete(vp.cardHovered, seq)
	}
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
	removed.stopAction()
	removed.stopHold()
	next := slices.Delete(slices.Clone(cur), idx, idx+1)
	if len(next) == 0 {
		vp.clearEmptyViewport(next)
		if removedHold > 0 {
			vp.recordRecentHold(removed.id, recentHold{
				removedHold: removedHold,
				wasHovered:  wasHovered,
			})
		}
		return
	}
	vp.pruneFirstSeen(next)
	if removedHold > 0 {
		vp.recordRecentHold(removed.id, recentHold{
			removedHold: removedHold,
			wasHovered:  wasHovered,
		})
	}
	vp.cardsSig.Set(next)
	if wasCardHovered && !vp.gapHovered && len(vp.cardHovered) == 0 {
		vp.pendingRemovalHoverFlush = true
	}
}
