package dropzone

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/dropzonecore"
)

// UploadHandler starts a host-owned upload for item and returns an optional cancel callback.
// Report progress, completion, or failure on the owning UI thread through attempt.
type UploadHandler func(item Item, attempt UploadAttempt) (cancel func())

// UploadAttempt binds asynchronous host upload receipts to one exact selection epoch and item attempt.
// Receipts for retired attempts are ignored. Replace and Clear retire live
// attempts while stashed attempts remain active until they finish or are discarded.
type UploadAttempt struct {
	state *State
	token dropzonecore.AttemptToken
}

// ItemID returns the unique item ID associated with this upload attempt.
func (a UploadAttempt) ItemID() string { return a.token.ItemID }

// Active reports whether this upload attempt still matches a live or stashed
// item and selection epoch.
func (a UploadAttempt) Active() bool {
	if a.state == nil {
		return false
	}
	return a.state.core.AttemptActive(a.token)
}

// SetProgress monotonically updates the item's upload percentage in [0, 100].
// It returns false without mutating state if the attempt is no longer active.
func (a UploadAttempt) SetProgress(percent float32) bool {
	if a.state == nil {
		return false
	}
	changed, ok := a.state.core.SetAttemptProgress(a.token, percent)
	if changed {
		a.state.publishRow(a.token.ItemID)
	}
	return ok
}

// Complete marks the upload as StatusUploaded at 100% if this attempt is still active.
func (a UploadAttempt) Complete() bool {
	if a.state == nil {
		return false
	}
	name, live, ok := a.state.core.CompleteAttempt(a.token)
	if !ok {
		return false
	}
	if live {
		s := a.state
		s.setAnnouncement(s.msg("dropzoneAnnounceUploaded", map[string]any{"name": name}))
		s.bumpRow(a.token.ItemID)
		s.notifyChange()
	}
	return true
}

// Fail marks the upload as StatusFailed with reason if this attempt is still active.
func (a UploadAttempt) Fail(reason string, retryable bool) bool {
	if a.state == nil {
		return false
	}
	s := a.state
	name, msg, live, ok := s.core.FailAttempt(a.token, reason, s.msg("dropzoneFailedDefault", nil), retryable)
	if !ok {
		return false
	}
	if live {
		s.setAnnouncement(s.msg("dropzoneAnnounceFailed", map[string]any{"name": name, "reason": msg}))
		s.bumpRow(a.token.ItemID)
		s.notifyChange()
	}
	return true
}

// Retry restarts upload for a failed, retryable item with id when OnUpload is configured.
func (s *State) Retry(id string) bool {
	if s == nil || s.core.Closed() || s.rules.OnUpload == nil {
		return false
	}
	name, ok := s.core.CanRetry(id)
	if !ok {
		return false
	}
	s.setAnnouncement(s.msg("dropzoneAnnounceRetrying", map[string]any{"name": name}))
	if s.focusedID == id && s.focusedRetry && ui.Untrack(s.focusedAction.Focused) {
		s.core.SetPendingFocus(id, false)
	}
	s.beginUpload(s.core.Epoch(), id, s.rules.OnUpload, true)
	return true
}

func (s *State) beginUpload(epoch uint64, id string, upload UploadHandler, notifyStart bool) {
	snapshot, token, ok := s.core.StartUpload(epoch, id)
	if !ok {
		return
	}
	if notifyStart {
		s.bumpRow(id)
		s.notifyChange()
	}
	s.dispatchUpload(snapshot, token, upload)
}

func (s *State) dispatchUpload(snapshot dropzonecore.Entry, token dropzonecore.AttemptToken, upload UploadHandler) {
	attempt := UploadAttempt{state: s, token: token}
	// The host may detach the row before returning its cancel callback.
	// Terminal receipts remove this marker before notifying the host.
	canceled := false
	if !s.core.SetAttemptCancel(token, func() { canceled = true }) {
		return
	}
	cancel := upload(itemFromEntry(snapshot), attempt)
	if !s.core.SetAttemptCancel(token, cancel) && canceled && cancel != nil {
		cancel()
	}
}
