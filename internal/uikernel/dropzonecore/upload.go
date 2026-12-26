package dropzonecore

import (
	"strings"

	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
)

// AttemptToken binds asynchronous host upload receipts to one exact selection
// epoch, item identity, and retry sequence.
type AttemptToken struct {
	ItemID string
	Epoch  uint64
	Seq    uint64
}

// CancelUploads runs every callback in detached after its selection has been detached.
func CancelUploads(detached map[string]func()) {
	for _, cancel := range detached {
		cancel()
	}
}

// HasActiveUploads reports whether the live selection has any registered upload
// cancellation handles.
func (s *Store) HasActiveUploads() bool {
	return s != nil && len(s.cancels) > 0
}

// DetachUploads removes and returns the live upload cancellation map.
func (s *Store) DetachUploads() map[string]func() {
	if s == nil {
		return nil
	}
	old := s.cancels
	s.cancels = nil
	return old
}

func (s *Store) uploadIDReserved(id string) bool {
	if s == nil || id == "" {
		return false
	}
	if _, ok := s.cancels[id]; ok {
		return true
	}
	for _, retiring := range s.retiring {
		if _, ok := retiring.cancels[id]; ok {
			return true
		}
	}
	return false
}

// CanRetry reports whether the live item with id is in StatusFailed and retryable.
func (s *Store) CanRetry(id string) (name string, ok bool) {
	if s == nil || s.closed || id == "" {
		return "", false
	}
	idx := s.indexOf(id)
	if idx < 0 {
		return "", false
	}
	it := &s.items[idx]
	if it.Status != StatusFailed || !it.Retryable {
		return "", false
	}
	return it.Name, true
}

// StartUpload transitions the live or stashed item matching (epoch, id) into
// StatusUploading with an incremented attempt sequence, returning a cloned item
// snapshot and its AttemptToken.
func (s *Store) StartUpload(epoch uint64, id string) (snapshot Entry, token AttemptToken, ok bool) {
	if s == nil || s.closed || id == "" {
		return snapshot, AttemptToken{}, false
	}
	it, _, _ := s.target(epoch, id)
	if it == nil {
		return snapshot, AttemptToken{}, false
	}
	// Auto IDs can wrap and be reused within an epoch, even when the
	// removed row and its replacement are both on their first attempt.
	s.nextAttempt++
	it.AttemptSeq = s.nextAttempt
	it.Status = StatusUploading
	it.Progress = 0
	it.Error = ""
	it.ErrorKey = ""
	token = AttemptToken{ItemID: id, Epoch: epoch, Seq: it.AttemptSeq}
	return it.Clone(), token, true
}

// SetAttemptCancel binds or clears the cancel callback for an active attempt.
// It returns false without mutating state if token is no longer active.
func (s *Store) SetAttemptCancel(token AttemptToken, cancel func()) bool {
	it, cancels, _ := s.activeTarget(token)
	if it == nil {
		return false
	}
	if cancel == nil {
		delete(*cancels, token.ItemID)
	} else {
		if *cancels == nil {
			*cancels = make(map[string]func())
		}
		(*cancels)[token.ItemID] = cancel
	}
	return true
}

// AttemptActive reports whether token still matches an active StatusUploading
// item in either the live or a stashed selection.
func (s *Store) AttemptActive(token AttemptToken) bool {
	it, _, _ := s.activeTarget(token)
	return it != nil
}

// SetAttemptProgress monotonically updates an active attempt and reports
// a live change separately from accepting a receipt.
func (s *Store) SetAttemptProgress(token AttemptToken, percent float32) (changed, ok bool) {
	it, _, live := s.activeTarget(token)
	if it == nil {
		return false, false
	}
	next := kernelbase.Clamp32(percent, 0, 100)
	if !(next > it.Progress) {
		return false, true
	}
	it.Progress = next
	return live, true
}

// CompleteAttempt marks an active attempt as StatusUploaded at 100% and removes
// its cancel callback, reporting the item name and whether it belongs to the live selection.
func (s *Store) CompleteAttempt(token AttemptToken) (name string, live bool, ok bool) {
	it, cancels, isLive := s.activeTarget(token)
	if it == nil {
		return "", false, false
	}
	delete(*cancels, token.ItemID)
	it.Status = StatusUploaded
	it.Progress = 100
	it.Error = ""
	it.ErrorKey = ""
	return it.Name, isLive, true
}

// FailAttempt marks an active attempt as StatusFailed with reason (or defaultReason
// when reason is blank) and removes its cancel callback.
func (s *Store) FailAttempt(token AttemptToken, reason, defaultReason string, retryable bool) (name, resolvedReason string, live, ok bool) {
	it, cancels, isLive := s.activeTarget(token)
	if it == nil {
		return "", "", false, false
	}
	delete(*cancels, token.ItemID)
	it.ErrorKey = ""
	msg := strings.TrimSpace(reason)
	if msg == "" {
		msg = defaultReason
		it.ErrorKey = "dropzoneFailedDefault"
	}
	it.Status = StatusFailed
	it.Error = msg
	it.Retryable = retryable
	it.ShakeSeq++
	return it.Name, msg, isLive, true
}

func (s *Store) activeTarget(token AttemptToken) (*Entry, *map[string]func(), bool) {
	if s == nil || s.closed || token.ItemID == "" {
		return nil, nil, false
	}
	it, cancels, live := s.target(token.Epoch, token.ItemID)
	if it == nil || it.AttemptSeq != token.Seq || it.Status != StatusUploading {
		return nil, nil, false
	}
	return it, cancels, live
}

func (s *Store) target(epoch uint64, itemID string) (*Entry, *map[string]func(), bool) {
	if s == nil || s.closed || itemID == "" {
		return nil, nil, false
	}
	if s.epoch == epoch {
		if idx := s.indexOf(itemID); idx >= 0 {
			return &s.items[idx], &s.cancels, true
		}
		return nil, nil, false
	}
	for _, st := range s.stashed {
		if st.epoch != epoch {
			continue
		}
		if i := st.positions.find(st.items, itemID); i >= 0 {
			return &st.items[i], &st.cancels, false
		}
		return nil, nil, false
	}
	return nil, nil, false
}
