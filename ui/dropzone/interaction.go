package dropzone

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
)

type actionKind uint8

const (
	pasteFiles actionKind = iota
	dropFiles
	pickFiles
	removeFile
	retryFile
	focusRow
	showFeedback
)

type viewAction struct {
	kind        actionKind
	generation  uint64
	itemID      string
	paths       []string
	preferRetry bool
	announceSeq uint64
	errorSeq    uint64
}

// New input follows the preparation queue across single-file deliveries.
// Row actions and feedback belong to one exact selection.
func (s *State) actionGeneration(kind actionKind) uint64 {
	switch kind {
	case pasteFiles, dropFiles, pickFiles:
		return s.inputGen
	default:
		return s.epoch
	}
}

func (v *view) queue(action viewAction) {
	action.generation = v.state.actionGeneration(action.kind)
	v.local.pending = append(v.local.pending, action)
}

func (v *view) collectFeedback(hadFocus bool) {
	s, l := v.state, v.local
	feedback := viewAction{kind: showFeedback}
	if l.seenAnnounceSeq != s.announceSeq {
		l.seenAnnounceSeq = s.announceSeq
		feedback.announceSeq = s.announceSeq
	}
	if l.seenErrorSeq != s.shakeSeq {
		l.seenErrorSeq = s.shakeSeq
		feedback.errorSeq = s.shakeSeq
	}
	if feedback.announceSeq != 0 || feedback.errorSeq != 0 {
		// A first mount has no previous layout to determine visibility.
		v.queue(feedback)
	}
	if s.pendingFocusID != "" || s.pendingFocusPrompt {
		if v.available && hadFocus {
			v.queue(viewAction{kind: focusRow, itemID: s.pendingFocusID})
		}
		s.pendingFocusID = ""
		s.pendingFocusPrompt = false
	}
}

type actionLayerKey uint64

// Hosts may set Disabled after building their children. Once the tree is
// complete, repaint the prompt with the same palette as an explicit disable.
func (v *view) watchInheritedDisable(c *ui.Context, zone ui.Element) {
	l, services := v.local, c.Services()
	zone.Draw(func(_ *ui.Painter, _ ui.Rect) {
		disabled := c.Resolve(l.scope).IsDisabled()
		if disabled != l.lateDisabled {
			l.lateDisabled = disabled
			services.Invalidate()
		}
	})
}

func targetAvailable(c *ui.Context, target ui.Element, disabled bool) bool {
	return !disabled && target.Valid() && !c.WindowHidden() && target.InView()
}

func (v *view) dispatch(c *ui.Context, root ui.Element) {
	l := v.local
	if !v.available {
		l.ready = nil
		l.liveAnnounceSeq = 0
		l.liveErrorSeq = 0
		if v.options.Disabled || c.WindowHidden() {
			l.pending = nil
			return
		}
	}
	if len(l.ready) > 0 {
		ready := l.ready
		l.ready = nil
		for _, action := range ready {
			if !v.state.closed && action.generation == v.state.actionGeneration(action.kind) {
				v.apply(c, root, action)
			}
		}
		c.Invalidate()
	}
	if len(l.pending) == 0 {
		return
	}
	// Input queries see the previous layout. Drawing runs on the UI thread
	// after layout, even when the host hides the target's route. Only the
	// next build invokes host callbacks against the confirmed target.
	services := c.Services()
	overlay.Owner(c, actionLayerKey(root.ID())).AccessHidden(true).Draw(func(_ *ui.Painter, _ ui.Rect) {
		if len(l.pending) == 0 {
			return
		}
		target := c.Resolve(l.scope)
		if targetAvailable(c, target, target.IsDisabled()) {
			l.ready = l.pending
			services.Invalidate()
		}
		l.pending = nil
	})
}

func (v *view) apply(c *ui.Context, root ui.Element, action viewAction) {
	s, l := v.state, v.local
	switch action.kind {
	case pasteFiles:
		if (l.hovered || l.focusInside) && !c.FocusTakesText() {
			s.PasteClipboard(c.Services(), true)
		}
	case dropFiles:
		s.EnqueuePaths(c.Services(), action.paths)
	case pickFiles:
		o := v.options
		if o.OnPickFiles != nil {
			o.OnPickFiles(PickerRequest{
				Title: v.prompt.heading, Accept: o.Accept, Filter: ParseAccept(o.Accept), Multiple: !o.SingleFile,
			})
		} else {
			msg := o.PickerUnavailableMessage
			if msg == "" {
				msg = i18n.Text(c, "dropzonePickerUnavailable", nil)
			}
			s.SetError(msg)
		}
	case removeFile:
		s.Remove(action.itemID)
	case retryFile:
		s.Retry(action.itemID)
	case focusRow:
		if c.Root().FocusWithin() && !root.FocusWithin() {
			return
		}
		handle := l.trigger
		if row := l.rows[action.itemID]; row != nil {
			handle = row.remove
			if action.preferRetry && row.hasRetry {
				handle = row.retry
			}
		}
		if target := c.Resolve(handle); target.Valid() && !target.IsDisabled() {
			target.Focus()
		}
	case showFeedback:
		if action.errorSeq != 0 && s.shakeSeq == action.errorSeq && s.errText != "" {
			l.liveErrorSeq = action.errorSeq
		}
		if action.announceSeq != 0 && s.announceSeq == action.announceSeq && s.announcement != "" {
			l.liveAnnounceSeq = action.announceSeq
			c.Announce(s.announcement)
		}
	}
}
