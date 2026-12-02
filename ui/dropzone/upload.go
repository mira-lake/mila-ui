package dropzone

import (
	"math"
	"strings"
)

// UploadHandler starts a host-owned upload for item and returns an optional cancel callback.
// Report progress, completion, or failure on the owning UI thread through attempt.
type UploadHandler func(item Item, attempt UploadAttempt) (cancel func())

// UploadAttempt binds asynchronous host upload receipts to one exact selection epoch and item attempt.
// Receipts for retired attempts are ignored. Replace and Clear retire live
// attempts while stashed attempts remain active until they finish or are discarded.
type UploadAttempt struct {
	state  *State
	itemID string
	epoch  uint64
	seq    uint64
}

// ItemID returns the unique item ID associated with this upload attempt.
func (a UploadAttempt) ItemID() string { return a.itemID }

// Active reports whether this upload attempt still matches a live or stashed
// item and selection epoch.
func (a UploadAttempt) Active() bool {
	it, _, _ := a.activeTarget()
	return it != nil
}

// SetProgress monotonically updates the item's upload percentage in [0, 100].
// It returns false without mutating state if the attempt is no longer active.
func (a UploadAttempt) SetProgress(percent float32) bool {
	it, _, _ := a.activeTarget()
	if it == nil {
		return false
	}
	it.Progress = max(it.Progress, clampPercent(percent))
	return true
}

// Complete marks the upload as StatusUploaded at 100% if this attempt is still active.
func (a UploadAttempt) Complete() bool {
	it, cancels, live := a.activeTarget()
	if it == nil {
		return false
	}
	delete(*cancels, a.itemID)
	it.Status = StatusUploaded
	it.Progress = 100
	it.Error = ""
	if live {
		s := a.state
		s.setAnnouncement(s.msg("dropzoneAnnounceUploaded", map[string]any{"name": it.Name}))
		s.notifyChange()
	}
	return true
}

// Fail marks the upload as StatusFailed with reason if this attempt is still active.
func (a UploadAttempt) Fail(reason string, retryable bool) bool {
	it, cancels, live := a.activeTarget()
	if it == nil {
		return false
	}
	s := a.state
	delete(*cancels, a.itemID)
	msg := strings.TrimSpace(reason)
	if msg == "" {
		msg = s.msg("dropzoneFailedDefault", nil)
	}
	it.Status = StatusFailed
	it.Error = msg
	it.Retryable = retryable
	it.shakeSeq++
	if live {
		s.setAnnouncement(s.msg("dropzoneAnnounceFailed", map[string]any{"name": it.Name, "reason": msg}))
		s.notifyChange()
	}
	return true
}

// Retry restarts upload for a failed, retryable item with id when OnUpload is configured.
func (s *State) Retry(id string) bool {
	if s == nil || s.closed || s.rules.OnUpload == nil {
		return false
	}
	idx := s.indexOf(id)
	if idx < 0 {
		return false
	}
	it := &s.items[idx]
	if it.Status != StatusFailed || !it.Retryable {
		return false
	}
	s.setAnnouncement(s.msg("dropzoneAnnounceRetrying", map[string]any{"name": it.Name}))
	s.pendingFocusID = id
	s.pendingFocusPrompt = false
	s.beginUpload(s.epoch, id, s.rules.OnUpload, true)
	return true
}

func (s *State) beginUpload(epoch uint64, id string, upload UploadHandler, notifyStart bool) {
	attempt := UploadAttempt{state: s, epoch: epoch, itemID: id}
	it, _, _ := attempt.target()
	if it == nil {
		return
	}
	it.attemptSeq++
	it.Status = StatusUploading
	it.Progress = 0
	it.Error = ""
	attempt.seq = it.attemptSeq
	snapshot := cloneItem(*it)
	if notifyStart {
		s.notifyChange()
	}
	// The host may detach the row before returning its cancel callback.
	// Terminal receipts remove this marker before notifying the host.
	canceled := false
	if !attempt.setCancel(func() { canceled = true }) {
		return
	}
	cancel := upload(snapshot, attempt)
	if !attempt.setCancel(cancel) && canceled && cancel != nil {
		cancel()
	}
}

func (a UploadAttempt) setCancel(cancel func()) bool {
	it, cancels, _ := a.activeTarget()
	if it == nil {
		return false
	}
	if cancel == nil {
		delete(*cancels, a.itemID)
	} else {
		if *cancels == nil {
			*cancels = make(map[string]func())
		}
		(*cancels)[a.itemID] = cancel
	}
	return true
}

func (s *State) detachUploads() map[string]func() {
	old := s.cancels
	s.cancels = nil
	return old
}

// cancelUploads runs callbacks only after their selection has been detached.
func cancelUploads(detached map[string]func()) {
	for _, cancel := range detached {
		cancel()
	}
}

func (a UploadAttempt) activeTarget() (*Item, *map[string]func(), bool) {
	it, cancels, live := a.target()
	if it == nil || it.attemptSeq != a.seq || it.Status != StatusUploading {
		return nil, nil, false
	}
	return it, cancels, live
}

func (a UploadAttempt) target() (*Item, *map[string]func(), bool) {
	s := a.state
	if s == nil || s.closed {
		return nil, nil, false
	}
	if s.epoch == a.epoch {
		if idx := s.indexOf(a.itemID); idx >= 0 {
			return &s.items[idx], &s.cancels, true
		}
		return nil, nil, false
	}
	for _, st := range s.stashed {
		if st.epoch != a.epoch {
			continue
		}
		for i := range st.items {
			if st.items[i].ID == a.itemID {
				return &st.items[i], &st.cancels, false
			}
		}
		return nil, nil, false
	}
	return nil, nil, false
}

func clampPercent(v float32) float32 {
	if math.IsNaN(float64(v)) || v <= 0 {
		return 0
	}
	if v >= 100 {
		return 100
	}
	return v
}
