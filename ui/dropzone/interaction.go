package dropzone

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/uimath"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func (v *dropzoneView) flushSignals() {
	ui.Flush()
}

// flushSettled reports whether synchronous signal flushing ran on this view.
// During an active reactive flush, nested ui.Flush calls are no-ops, so
// flushSeen does not advance to the incremented probe sequence.
func (v *dropzoneView) flushSettled() bool {
	if !v.alive || v.flushProbe == nil {
		return true
	}
	want := v.flushProbe.Peek() + 1
	v.flushProbe.Set(want)
	v.flushSignals()
	return !v.alive || v.flushSeen == want
}

func (v *dropzoneView) availableNow() bool {
	if !v.alive || v.state == nil || v.state.core.Closed() {
		return false
	}
	a := v.gate.Peek()
	if a.Hidden || !a.InView || a.Disabled || (v.disReader != nil && v.disReader.Peek()) {
		return false
	}
	v.flushSignals()
	if !v.alive || !v.root.Valid() || v.state.core.Closed() {
		return false
	}
	a = v.gate.Peek()
	if a.Hidden || !a.InView || a.Disabled || (v.disReader != nil && v.disReader.Peek()) {
		return false
	}
	if v.lastShownNonEmpty && v.root.Shown().Empty() {
		return false
	}
	return !paintutil.DisabledNow(v.root, v.disProbe)
}

func (v *dropzoneView) cancelActiveBatches() {
	if v.doneCh != nil {
		close(v.doneCh)
		v.doneCh = nil
	}
}

func (v *dropzoneView) scheduleBatchLayoutCheck() {
	if !v.alive || v.state == nil || v.state.core.Closed() {
		v.cancelActiveBatches()
		return
	}
	if v.batchVerifyQueued {
		return
	}
	v.batchVerifyQueued = true
	if v.zone.Valid() {
		v.zone.Repaint()
	}
	if v.batchCheckReq != nil {
		v.batchCheckReq.Set(v.batchCheckReq.Peek() + 1)
	}
}

func (v *dropzoneView) completeBatchLayoutCheck() {
	v.batchVerifyQueued = false
	if !v.alive || v.state == nil || v.state.core.Closed() {
		return
	}
	if !v.availableNow() {
		v.cancelActiveBatches()
		v.state.discardViewBatches(v)
		return
	}
	// Commit at most one view batch per post-layout check so reactive mutations
	// from OnChange or OnUpload settle before any subsequent batch is verified.
	v.state.drainOneVerifiedViewBatch(v)
	if v.state != nil && v.state.hasReadyBatch() && v.c != nil {
		st := v.state
		v.c.Post(func() {
			st.drainAsyncAuto()
		})
	}
}

func (v *dropzoneView) batchOptions() BatchOptions {
	if !v.alive {
		return BatchOptions{Valid: readers.False}
	}
	if v.doneCh == nil {
		v.doneCh = make(chan struct{})
	}
	return BatchOptions{Done: v.doneCh, Valid: v.availableNow}
}

func (v *dropzoneView) updatePointerNormLocal(lx, ly float32) {
	zb := v.zone.LayoutBounds()
	if zb.W <= 0 || zb.H <= 0 {
		return
	}
	v.pointerNormX.Set(uimath.Clamp[float32](lx/zb.W, 0, 1))
	v.pointerNormY.Set(uimath.Clamp[float32](ly/zb.H, 0, 1))
}

func (v *dropzoneView) handleFileDrop(files []string) {
	if !v.availableNow() || len(files) == 0 {
		return
	}
	st := v.state
	// One extra path is sufficient for EnqueuePaths to report overflow.
	paths := files[:min(len(files), maxPreparationPaths+1)]
	st.enqueuePaths(v.c, paths, v.batchOptions(), v)
}

func (v *dropzoneView) pasteFiles() bool {
	if !v.availableNow() || v.c.FocusTakesText() {
		return false
	}
	st := v.state
	return st.pasteClipboard(v.c, true, v.batchOptions(), v) != PasteNone
}

func (v *dropzoneView) activatePicker() {
	if !v.availableNow() {
		return
	}
	st := v.state
	if v.options.OnPickFiles != nil {
		accept := ui.Untrack(func() string { return prop.ReadText(v.options.Accept) })
		single := ui.Untrack(func() bool { return prop.ReadBool(v.options.SingleFile) })
		v.options.OnPickFiles(PickerRequest{
			Title:    v.promptMemo.Peek().heading,
			Accept:   accept,
			Filter:   ParseAccept(accept),
			Multiple: !single,
		})
		return
	}
	msg := ui.Untrack(func() string { return prop.ReadText(v.options.PickerUnavailableMessage) })
	if msg == "" {
		st.setBuiltinError("dropzonePickerUnavailable", nil)
		return
	}
	st.SetError(msg)
}

type rowAction struct {
	id    string
	retry bool
}

func (v *dropzoneView) activateRow(id string, retry bool) bool {
	if !v.availableNow() {
		return false
	}
	v.userActivating = true
	var changed bool
	if retry {
		changed = v.state.Retry(id)
	} else {
		changed = v.state.Remove(id)
	}
	v.userActivating = false
	if changed {
		v.userActionRev = v.state.rev
	}
	return changed
}

func (v *dropzoneView) handleRowKey(itemID string, ev ui.KeyEvent) bool {
	if !v.availableNow() || ev.Mods != 0 {
		return false
	}
	st := v.state
	items := st.core.LiveItems()
	idx := -1
	for i := range items {
		if items[i].ID == itemID {
			idx = i
			break
		}
	}
	if idx < 0 {
		return false
	}
	switch ev.Key {
	case ui.KeyDelete, ui.KeyBackspace:
		if !ev.Repeat {
			v.activateRow(itemID, false)
		}
		return true
	case ui.KeyUp:
		if idx == 0 {
			return false
		}
		v.focusRowAction(items[idx-1].ID, ui.Untrack(func() bool { return v.retrySlots.Focused(itemID) }))
		return true
	case ui.KeyDown:
		if idx+1 >= len(items) {
			return false
		}
		v.focusRowAction(items[idx+1].ID, ui.Untrack(func() bool { return v.retrySlots.Focused(itemID) }))
		return true
	default:
		return false
	}
}

func (v *dropzoneView) focusRowAction(itemID string, preferRetry bool) {
	if preferRetry {
		if el, ok := v.retrySlots.Get(itemID); ok && el.Valid() {
			el.Focus()
			return
		}
	}
	if el, ok := v.removeSlots.Get(itemID); ok && el.Valid() {
		el.Focus()
		return
	}
	if el := v.triggerSlot.Element(); el.Valid() {
		el.Focus()
	}
}

// Focused controls handle paste first. Hover only claims a window shortcut
// when the chord starts, then holds it through repeats even if the pointer moves.
func (v *dropzoneView) mountPasteShortcut() {
	armed := ui.NewSignal(false).OwnedWrite()
	// KeyDown subscribes to the entire window key set. Only listen while
	// eligible for paste or waiting for a chord we already handled to end.
	ui.Show(func() bool {
		return armed.Get() || v.pasteHeld.Get() || v.inner.FocusWithin() ||
			(v.available.Get() && (v.zoneHovered.Get() || v.promptHovered.Get()))
	}, func() {
		// KeyDown can update before the modifier state. Pointer movement can
		// update modifiers independently, so only releasing V ends ownership.
		type pasteChord struct{ held, command bool }
		var next, prev pasteChord
		readers.Watch(func() bool {
			held := v.c.KeyDown(ui.KeyV)
			next = pasteChord{held, held && v.c.Modifiers() == ui.Cmd}
			return next == prev
		}, func() {
			prev = next
			if !next.held {
				armed.Set(false)
				v.pasteHeld.Set(false)
				return
			}
			if !next.command || armed.Peek() || v.pasteHeld.Peek() {
				return
			}
			hovered := v.zoneHovered.Peek() || v.promptHovered.Peek()
			armed.Set(hovered && !ui.Untrack(v.inner.FocusWithin) && v.availableNow() && !v.c.FocusTakesText() && hasPastePayload(v.c))
		})
	})
	ui.Show(func() bool {
		return armed.Get() && v.available.Get()
	}, func() {
		ui.Shortcut(ui.Cmd, ui.KeyV, func() {
			if !v.c.ShortcutRepeated() {
				v.pasteFiles()
			}
		})
	})
}

func (v *dropzoneView) watchLifecycleAndFeedback() {
	// Allocate one mount-scoped FrameLoop (initially stopped) so
	// queuePendingFeedback only starts/stops it without appending cleanup
	// closures inside watch callbacks.
	pendingLoop := ui.OnFrame(func(f ui.Frame) bool {
		if !v.alive || !v.pending.active {
			return false
		}
		v.pending.frameTime = f.Now
		v.pending.hasFrameTime = true
		return false
	})
	pendingLoop.Stop()
	v.pending.loop = pendingLoop

	// Clear live alert state immediately whenever the dropzone leaves view or
	// becomes disabled/hidden so returning to an older error keeps it as
	// ordinary text rather than re-alerting. When a freshly mounted target
	// enters view on Frame 1 after paint verified visibility, commit its
	// pending mount feedback before accessibility updates run.
	ui.Watch(v.available.Get, func(avail, _ bool) {
		if !avail {
			v.liveErrorSeq.Set(0)
			if v.firstFrameDone {
				v.clearPendingFeedback()
			}
			return
		}
		v.firstFrameDone = true
		if v.pending.verified {
			v.flushVerifiedFeedback()
		}
	})

	// Observe State mutations for announcements, error alerts, and pending
	// focus restoration.
	readers.WatchUint64(func() uint64 { return v.state.version() }, func(rev, _ uint64) {
		st := v.state
		if st == nil || st.core.Closed() {
			v.clearPendingFeedback()
			return
		}

		annSeq := st.core.AnnounceSeq()
		errSeq := st.core.ErrorSeq()
		pendingID, _, hasFocus := st.core.TakePendingFocus()

		var newAnnSeq uint64
		var newAnnText string
		if annSeq != v.seenAnnounceSeq {
			v.seenAnnounceSeq = annSeq
			if ann := st.core.Announcement(); annSeq != 0 && ann != "" {
				newAnnSeq = annSeq
				newAnnText = ann
			}
		}

		var newErrSeq uint64
		if errSeq != v.seenErrorSeq {
			v.seenErrorSeq = errSeq
			if errSeq != 0 && st.core.Error() != "" {
				newErrSeq = errSeq
			}
		}

		wantFocus := hasFocus && v.canRestoreFocus()
		if newAnnSeq == 0 && newErrSeq == 0 && !wantFocus {
			return
		}

		// User-initiated row remove/retry runs inside an enabled input event
		// handler outside Measure/Draw, so its focus can move immediately.
		fromUserAction := v.userActivating || (v.userActionRev != 0 && rev == v.userActionRev)
		if fromUserAction {
			v.userActionRev = 0
		}
		if v.gate.Peek().Hidden || (v.firstFrameDone && !v.availableNow()) {
			return
		}
		if v.firstFrameDone && (fromUserAction || !wantFocus) {
			if newErrSeq != 0 && st.core.ErrorSeq() == newErrSeq && st.core.Error() != "" {
				v.liveErrorSeq.Set(newErrSeq)
			}
			if newAnnSeq != 0 {
				// Allow synchronous replacement or clearing before publishing a message.
				v.c.Post(func() {
					if v.availableNow() && st.core.AnnounceSeq() == newAnnSeq && st.core.Announcement() == newAnnText {
						v.c.Announce(newAnnText)
					}
				})
			}
			if wantFocus && v.canRestoreFocus() {
				v.focusRowAction(pendingID, false)
			}
			return
		}

		v.queuePendingFeedback(st.core.Epoch(), newAnnSeq, newAnnText, newErrSeq, wantFocus, pendingID)
	})
}

func (v *dropzoneView) clearPendingFeedback() {
	loop := v.pending.loop
	if loop != nil {
		loop.Stop()
	}
	v.pendingSeq++
	v.pendingFlushSeq = 0
	v.pending = pendingFeedback{loop: loop}
}

func (v *dropzoneView) queuePendingFeedback(
	epoch uint64,
	annSeq uint64,
	annText string,
	errSeq uint64,
	wantFocus bool,
	focusID string,
) {
	if v.pending.loop != nil {
		v.pending.loop.Stop()
	}
	v.pendingSeq++
	seq := v.pendingSeq
	v.pending.active = true
	v.pending.verified = false
	v.pending.hasFrameTime = false
	v.pending.queuedAt = v.c.Now()
	v.pending.seq = seq
	if annSeq != 0 {
		v.pending.annSeq = annSeq
		v.pending.annText = annText
	}
	if errSeq != 0 {
		v.pending.errSeq = errSeq
	}
	if wantFocus {
		v.pending.wantFocus = true
		v.pending.focusID = focusID
		v.pending.epoch = epoch
	}
	if v.firstFrameDone && v.zone.Valid() {
		v.zone.Repaint()
	}
	if v.pending.loop != nil {
		v.pending.loop.Start()
	}
}

// observeZonePaint runs inside zone.DrawOver to confirm live visibility and
// enabled state before committing deferred host-triggered announcements, alerts,
// or focus restoration outside Measure/Draw.
func (v *dropzoneView) observeZonePaint(pt *ui.Painter, r ui.Rect) {
	if !v.alive {
		return
	}
	v.paintSeq++
	if !paintutil.VisibleOverlap(r, pt.Visible()) {
		v.cancelActiveBatches()
		if v.pending.active {
			v.clearPendingFeedback()
		}
		return
	}
	v.firstFrameDone = true
	if pt.Disabled() || v.state.core.Closed() || v.gate.Peek().Hidden {
		v.cancelActiveBatches()
		if v.pending.active {
			v.clearPendingFeedback()
		}
		return
	}
	if v.root.Valid() {
		v.lastShownNonEmpty = !v.root.Shown().Empty()
	}
	if !v.pending.active {
		return
	}
	sameFrame := (v.pending.hasFrameTime && pt.Now() == v.pending.frameTime) ||
		(!v.pending.hasFrameTime && pt.Now() == v.pending.queuedAt)
	if !sameFrame {
		v.clearPendingFeedback()
		return
	}
	if v.pending.loop != nil {
		v.pending.loop.Stop()
	}
	v.pending.verified = true
	seq := v.pending.seq
	if v.pendingFlushSeq == seq {
		return
	}
	v.pendingFlushSeq = seq
	v.c.Post(func() {
		if v.pendingFlushSeq == seq {
			v.pendingFlushSeq = 0
		}
		if !v.alive || !v.pending.active || v.pending.seq != seq {
			return
		}
		v.flushVerifiedFeedback()
	})
}

func (v *dropzoneView) flushVerifiedFeedback() {
	if !v.pending.active || !v.pending.verified {
		return
	}
	fb := v.pending
	v.clearPendingFeedback()

	if !v.availableNow() {
		return
	}
	st := v.state
	if fb.errSeq != 0 && st.core.ErrorSeq() == fb.errSeq && st.core.Error() != "" {
		v.liveErrorSeq.Set(fb.errSeq)
	}
	if fb.annSeq != 0 && st.core.AnnounceSeq() == fb.annSeq && st.core.Announcement() == fb.annText {
		v.c.Announce(fb.annText)
	}
	if fb.wantFocus && st.core.Epoch() == fb.epoch && v.canRestoreFocus() {
		v.focusRowAction(fb.focusID, false)
	}
}

// Unmounting the old action clears focus. A new focus owner wins even if
// the host moved it synchronously from OnRemove or during deferred feedback.
func (v *dropzoneView) canRestoreFocus() bool {
	if !ui.Untrack(v.c.Root().FocusWithin) && !v.c.FocusInOverlay() {
		return true
	}
	return ui.Untrack(v.state.focusedAction.Focused) && (!v.state.core.HasItem(v.state.focusedID) || v.state.focusedRetry)
}
