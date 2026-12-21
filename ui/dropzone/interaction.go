package dropzone

import (
	"slices"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/uimath"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func (v *dropzoneView) availableNow() bool {
	if !v.alive || v.state == nil || v.state.core.Closed() || v.winHidden.Peek() || !v.inView.Peek() {
		return false
	}
	ui.Flush()
	if !v.root.Valid() {
		return false
	}
	return !paintutil.DisabledNow(v.root, v.disProbe)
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
	st := v.state
	if st == nil || st.core.Closed() {
		return false
	}
	return st.PasteClipboard(v.c, true)
}

func (v *dropzoneView) activatePicker() {
	if !v.availableNow() {
		return
	}
	st := v.state
	if st == nil || st.core.Closed() {
		return
	}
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
		msg = i18n.TextFor(i18n.ResolveLocaleIn(v.c), "dropzonePickerUnavailable", nil)
	}
	st.SetError(msg)
}

func (v *dropzoneView) removeItem(itemID string) {
	if !v.availableNow() {
		return
	}
	st := v.state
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
	st := v.state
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
	st := v.state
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
	ui.Show(func() bool {
		avail := v.available.Get()
		zh := v.zoneHovered.Get()
		ph := v.promptHovered.Get()
		return avail && (zh || ph)
	}, func() {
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
			st := v.state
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

		wantFocus := hasFocus && (v.hadFocus || ui.Untrack(v.inner.FocusWithin))
		if newAnnSeq == 0 && newErrSeq == 0 && !wantFocus {
			return
		}

		// User-initiated row remove/retry runs inside an enabled input event
		// handler outside Measure/Draw, so commit announcement and focus directly.
		fromUserAction := v.userActivating || (v.userActionRev != 0 && rev == v.userActionRev)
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

		// Discard immediately when known unavailable so offscreen or hidden targets
		// schedule zero frames or repaints.
		if v.winHidden.Peek() || (v.firstFrameDone && !v.availableNow()) {
			return
		}

		// When already mounted and available without post-layout focus restoration,
		// commit alert role and announcement directly during Flush (before tellAccess)
		// without requesting an extra repaint frame.
		if v.firstFrameDone && !wantFocus && v.availableNow() {
			if newErrSeq != 0 && st.core.ErrorSeq() == newErrSeq && st.core.Error() != "" {
				v.liveErrorSeq.Set(newErrSeq)
			}
			if newAnnSeq != 0 && st.core.AnnounceSeq() == newAnnSeq && newAnnText != "" {
				v.c.Announce(newAnnText)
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
		if v.pending.active {
			v.clearPendingFeedback()
		}
		return
	}
	v.firstFrameDone = true
	if !v.pending.active {
		return
	}
	sameFrame := (v.pending.hasFrameTime && pt.Now() == v.pending.frameTime) ||
		(!v.pending.hasFrameTime && pt.Now() == v.pending.queuedAt)
	if !sameFrame || pt.Disabled() || v.state.core.Closed() || v.winHidden.Peek() {
		v.clearPendingFeedback()
		return
	}
	if v.pending.loop != nil {
		v.pending.loop.Stop()
	}
	v.pending.verified = true
	if v.pendingFlushScheduled {
		return
	}
	v.pendingFlushScheduled = true
	seq := v.pending.seq
	v.c.Post(func() {
		v.pendingFlushScheduled = false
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
	if st == nil || st.core.Closed() {
		return
	}
	if fb.errSeq != 0 && st.core.ErrorSeq() == fb.errSeq && st.core.Error() != "" {
		v.liveErrorSeq.Set(fb.errSeq)
	}
	if fb.annSeq != 0 && st.core.AnnounceSeq() == fb.annSeq && fb.annText != "" {
		v.c.Announce(fb.annText)
	}
	if fb.wantFocus && st.core.Epoch() == fb.epoch {
		v.focusRowAction(fb.focusID, false)
	}
}
