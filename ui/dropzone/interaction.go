package dropzone

import (
	"slices"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/uimath"
)

func (v *dropzoneView) availableNow() bool {
	return !v.ownDisabled.Peek() && !v.probe.Peek() && !v.winHidden.Peek() && v.inView.Peek()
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
	st := v.activeState.Peek()
	if st == nil || st.core.Closed() {
		return
	}
	// One extra path is sufficient for EnqueuePaths to report overflow.
	paths := files[:min(len(files), maxPreparationPaths+1)]
	st.EnqueuePaths(v.c, slices.Clone(paths))
}

func (v *dropzoneView) pasteFiles() bool {
	if !v.availableNow() || v.c.FocusTakesText() {
		return false
	}
	st := v.activeState.Peek()
	if st == nil || st.core.Closed() {
		return false
	}
	return st.PasteClipboard(v.c, true)
}

func (v *dropzoneView) activatePicker() {
	if !v.availableNow() {
		return
	}
	st := v.activeState.Peek()
	if st == nil || st.core.Closed() {
		return
	}
	if v.options.OnPickFiles != nil {
		accept := ui.Untrack(v.acceptRead)
		single := ui.Untrack(v.singleRead)
		v.options.OnPickFiles(PickerRequest{
			Title:    v.promptMemo.Peek().heading,
			Accept:   accept,
			Filter:   ParseAccept(accept),
			Multiple: !single,
		})
		return
	}
	msg := ui.Untrack(v.pickerMsgRead)
	if msg == "" {
		msg = i18n.TextFor(i18n.ResolveLocaleIn(v.c), "dropzonePickerUnavailable", nil)
	}
	st.SetError(msg)
}

func (v *dropzoneView) removeItem(itemID string) {
	if !v.availableNow() {
		return
	}
	st := v.activeState.Peek()
	if st == nil || st.core.Closed() {
		return
	}
	if ui.Untrack(v.inner.FocusWithin) {
		v.hadFocus = true
	}
	v.userActivating = true
	removed := st.Remove(itemID)
	v.userActivating = false
	if removed {
		v.userActionRev = st.rev
	}
}

func (v *dropzoneView) retryItem(itemID string) {
	if !v.availableNow() {
		return
	}
	st := v.activeState.Peek()
	if st == nil || st.core.Closed() {
		return
	}
	if ui.Untrack(v.inner.FocusWithin) {
		v.hadFocus = true
	}
	v.userActivating = true
	retried := st.Retry(itemID)
	v.userActivating = false
	if retried {
		v.userActionRev = st.rev
	}
}

func (v *dropzoneView) handleRowKey(itemID string, ev ui.KeyEvent) bool {
	if !v.availableNow() || ev.Mods != 0 {
		return false
	}
	st := v.activeState.Peek()
	if st == nil || st.core.Closed() {
		return false
	}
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
		v.removeItem(itemID)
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

// mountPasteShortcut claims window-level Cmd+V only while hovered (focused
// dropzones handle Cmd+V through inner.OnKey returning handled=false when no
// file attachment exists) and only when the clipboard actually holds an
// importable file or PNG payload, so host window Cmd+V shortcuts are never
// swallowed on plain-text or empty clipboards.
func (v *dropzoneView) mountPasteShortcut() {
	hoverArmed := ui.NewMemo(func() bool {
		avail := v.available.Get()
		zh := v.zoneHovered.Get()
		ph := v.promptHovered.Get()
		return avail && (zh || ph)
	})
	ui.Show(hoverArmed, func() {
		shortcutArmed := ui.NewSignal(false).OwnedWrite()
		ui.Watch(func() bool {
			return v.c.KeyDown(ui.KeyV)
		}, func(vDown, _ bool) {
			if !vDown {
				shortcutArmed.Set(false)
				return
			}
			if !v.availableNow() || v.c.FocusTakesText() || ui.Untrack(v.inner.FocusWithin) {
				shortcutArmed.Set(false)
				return
			}
			st := v.activeState.Peek()
			if st == nil || st.core.Closed() || !st.HasClipboardAttachment(v.c, true) {
				shortcutArmed.Set(false)
				return
			}
			shortcutArmed.Set(true)
		})
		ui.Show(shortcutArmed, func() {
			ui.Shortcut(ui.Cmd, ui.KeyV, func() {
				shortcutArmed.Set(false)
				if v.c.ShortcutRepeated() || !v.availableNow() || v.c.FocusTakesText() {
					return
				}
				v.pasteFiles()
			})
		})
	})
}

type feedbackWatchKey struct {
	state *State
	rev   uint64
}

func (v *dropzoneView) watchLifecycleAndFeedback() {
	// Track whether keyboard focus was inside the dropzone so removing a focused
	// row restores focus to the neighbor or prompt while never stealing focus
	// from outside controls.
	ui.Watch(v.inner.FocusWithin, func(in, _ bool) {
		if in {
			v.hadFocus = true
			return
		}
		// Delay clearing hadFocus until after the current synchronous mutation
		// batch settles so removing a focused row still sees hadFocus == true.
		v.c.Post(func() {
			if v.alive && !ui.Untrack(v.inner.FocusWithin) {
				v.hadFocus = false
			}
		})
	})

	// Clear live alert state immediately whenever the dropzone leaves view or
	// becomes disabled/hidden so returning to an older error keeps it as
	// ordinary text rather than re-alerting. When a freshly mounted target enters
	// view on Frame 1 after paint verified visibility, commit its pending mount
	// feedback outside Measure/Draw before e.tellAccess runs.
	ui.Watch(v.available.Get, func(avail, _ bool) {
		if !avail {
			v.liveErrorSeq.Set(0)
			if v.firstFrameDone {
				v.clearPendingFeedback()
			}
			return
		}
		v.firstFrameDone = true
		if v.pendingVerified {
			v.flushVerifiedFeedback()
		}
	})

	// Observe State swaps and mutations for announcements, error alerts, and
	// pending focus restoration.
	readers.WatchSnapshot(func() feedbackWatchKey {
		st := v.activeState.Get()
		rev := st.version()
		return feedbackWatchKey{state: st, rev: rev}
	}, func(next, _ feedbackWatchKey) {
		st := next.state
		if st == nil {
			return
		}
		if v.owner != st {
			v.owner = st
			v.ownerGen++
			v.seenAnnounceSeq = 0
			v.seenErrorSeq = 0
			v.liveErrorSeq.Set(0)
			v.clearPendingFeedback()
		}
		if st.core.Closed() {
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

		wantFocus := hasFocus && (v.hadFocus || ui.Untrack(v.inner.FocusWithin))

		if newAnnSeq == 0 && newErrSeq == 0 && !wantFocus {
			return
		}

		// User-initiated row remove/retry already runs inside an enabled input event
		// handler outside Measure/Draw, so commit announcement and focus directly.
		fromUserAction := v.userActivating || (v.userActionRev != 0 && next.rev == v.userActionRev)
		if fromUserAction {
			v.userActionRev = 0
		}
		if fromUserAction && v.availableNow() {
			if newErrSeq != 0 && st.core.ErrorSeq() == newErrSeq && st.core.Error() != "" {
				v.liveErrorSeq.Set(newErrSeq)
			}
			if newAnnSeq != 0 && st.core.AnnounceSeq() == newAnnSeq && newAnnText != "" {
				v.c.Announce(newAnnText)
			}
			if wantFocus {
				v.focusRowAction(pendingID, false)
			}
			return
		}

		// If we already know after the initial frame that the target is
		// unavailable (or window/own-disabled right now), discard immediately
		// without scheduling any frame or repaint (zero idle frames offscreen).
		if v.ownDisabled.Peek() || v.winHidden.Peek() || (v.firstFrameDone && !v.availableNow()) {
			return
		}

		v.queuePendingFeedback(st.core.Epoch(), newAnnSeq, newAnnText, newErrSeq, wantFocus, pendingID)
	})
}

func (v *dropzoneView) clearPendingFeedback() {
	v.pendingToken++
	v.pendingGotFrame = false
	v.pendingVerified = false
	v.pendingAnnSeq = 0
	v.pendingAnnText = ""
	v.pendingErrSeq = 0
	v.pendingFocus = false
	v.pendingFocusID = ""
	v.pendingFocusGen = 0
}

func (v *dropzoneView) queuePendingFeedback(
	epoch uint64,
	annSeq uint64,
	annText string,
	errSeq uint64,
	wantFocus bool,
	focusID string,
) {
	if annSeq != 0 {
		v.pendingAnnSeq = annSeq
		v.pendingAnnText = annText
	}
	if errSeq != 0 {
		v.pendingErrSeq = errSeq
	}
	if wantFocus {
		v.pendingFocus = true
		v.pendingFocusID = focusID
		v.pendingFocusGen = epoch
	}
	v.pendingToken++
	tok := v.pendingToken
	v.pendingGotFrame = false
	v.pendingVerified = false
	v.probe.Repaint()
	ui.OnFrame(func(f ui.Frame) bool {
		if !v.alive || v.pendingToken != tok {
			return false
		}
		v.pendingFrameTime = f.Now
		v.pendingGotFrame = true
		// When an already-visible, enabled dropzone records an announcement or
		// refusal without pending focus restoration, publish it at the top of
		// this frame (outside Measure/Draw, before e.tellAccess). If layout/paint
		// later discovers the target was suspended, the probe's c.Post clears it.
		if v.firstFrameDone && v.availableNow() && !v.pendingFocus {
			if st := v.activeState.Peek(); st != nil && !st.core.Closed() {
				if v.pendingErrSeq != 0 && st.core.ErrorSeq() == v.pendingErrSeq && st.core.Error() != "" {
					v.liveErrorSeq.Set(v.pendingErrSeq)
				}
				if v.pendingAnnSeq != 0 && st.core.AnnounceSeq() == v.pendingAnnSeq && v.pendingAnnText != "" {
					v.c.Announce(v.pendingAnnText)
				}
			}
			v.pendingErrSeq = 0
			v.pendingAnnSeq = 0
			v.pendingAnnText = ""
		}
		return false
	})
}

// onProbeSample runs inside probeBox.Draw and ONLY samples plain fields,
// scheduling a deduplicated, generation-gated c.Post for reactive publishing or
// focus restoration outside layout and paint.
func (v *dropzoneView) onProbeSample(pt *ui.Painter, r ui.Rect, inheritedDisabled bool) {
	v.paintSeq++
	if !paintutil.VisibleOverlap(r, pt.Visible()) {
		if v.pendingAnnSeq != 0 || v.pendingErrSeq != 0 || v.pendingFocus {
			v.clearPendingFeedback()
		}
		return
	}
	v.firstFrameDone = true
	if v.pendingAnnSeq == 0 && v.pendingErrSeq == 0 && !v.pendingFocus {
		return
	}
	if !v.pendingGotFrame || pt.Now() != v.pendingFrameTime || inheritedDisabled || v.ownDisabled.Peek() || v.winHidden.Peek() {
		v.clearPendingFeedback()
		return
	}
	v.pendingVerified = true
	if v.pendingFlushScheduled || !v.alive {
		return
	}
	v.pendingFlushScheduled = true
	tok := v.pendingToken
	v.c.Post(func() {
		v.pendingFlushScheduled = false
		if !v.alive || v.pendingToken != tok {
			return
		}
		v.flushVerifiedFeedback()
	})
}

func (v *dropzoneView) flushVerifiedFeedback() {
	if !v.pendingVerified {
		return
	}
	annSeq, annText := v.pendingAnnSeq, v.pendingAnnText
	errSeq := v.pendingErrSeq
	wantFocus, focusID, focusGen := v.pendingFocus, v.pendingFocusID, v.pendingFocusGen
	v.clearPendingFeedback()

	if !v.availableNow() {
		return
	}
	st := v.activeState.Peek()
	if st == nil || st.core.Closed() {
		return
	}
	if errSeq != 0 && st.core.ErrorSeq() == errSeq && st.core.Error() != "" {
		v.liveErrorSeq.Set(errSeq)
	}
	if annSeq != 0 && st.core.AnnounceSeq() == annSeq && annText != "" {
		v.c.Announce(annText)
	}
	if wantFocus && st.core.Epoch() == focusGen {
		v.focusRowAction(focusID, false)
	}
}
