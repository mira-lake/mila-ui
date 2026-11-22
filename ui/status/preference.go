package status

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/input"
)

// PreferenceRef is the original preference owner and window incarnation. Scope
// describes storage, not the session which happened to open settings.
type PreferenceRef struct{ Target, Window, Scope, Source string }

// PreferenceRequest is a detached operation identity. Never log secret payloads.
type PreferenceRequest struct {
	Ref              PreferenceRef
	Field, Operation string
	Version, Request uint64
}

// PreferenceChange is an intent only; the host owns I/O and actual adoption.
type PreferenceChange struct {
	PreferenceRequest
	Value any
}

// PreferenceField retains one field's draft and receipts. Initialize once from
// the responsible host, outside rendering. Unknown is not a default value.
type PreferenceField[T comparable] struct {
	closed          bool
	Ref             PreferenceRef
	ID              string
	Value           T
	Stored          T
	StoredKnown     bool
	StoredVersion   uint64
	Known, ReadOnly bool
	Version         uint64
	State           SaveState
	Detail, Applied string
	request         uint64
	secretEpoch     uint64
	pending         PreferenceRequest
	pendingValue    T
	earlierReceipt  *string
}

const earlierReceiptPrefix = "原版本回执已核对；当前稿未保存 · "

// Edit invalidates older receipts, including when the user returns to an old value.
func (f *PreferenceField[T]) Edit(v T) {
	if f.closed {
		return
	}
	uncertain := f.State == SaveUnknown
	f.Value = v
	f.Version++
	f.State = Unsaved
	if uncertain {
		f.State = SaveUnknown
	}
}

// Begin captures this exact draft version; unknown results must be reconciled by
// the host with this original token rather than automatically dispatched again.
func (f *PreferenceField[T]) Begin(op string) PreferenceChange {
	if f.closed || f.State == SaveUnknown {
		return PreferenceChange{}
	}
	f.request++
	f.pending = PreferenceRequest{f.Ref, f.ID, op, f.Version, f.request}
	f.pendingValue = f.Value
	f.State = Saving
	return PreferenceChange{f.pending, f.Value}
}

// Receive runs on the original Window.Update. A newer edit or different owner
// cannot be marked saved. Applied is independent evidence supplied by the host.
func (f *PreferenceField[T]) Receive(r PreferenceRequest, state SaveState, detail, applied string) bool {
	if f.closed || r != f.pending || r.Ref != f.Ref || r.Field != f.ID || r.Request == 0 {
		return false
	}
	if state != Confirmed && state != SaveFailed && state != SaveUnknown {
		return false
	}
	current := r.Version == f.Version
	f.State, f.Detail, f.Applied = state, detail, applied
	f.earlierReceipt = nil
	if state == Confirmed {
		f.StoredKnown = true
		f.StoredVersion = r.Version
		if _, secret := any(f.pendingValue).(input.SecretEdit); secret {
			if current {
				f.Value = any(input.SecretEdit{}).(T)
				f.secretEpoch++
			}
		} else {
			f.Stored = f.pendingValue
		}
	}
	if state == Confirmed || state == SaveFailed {
		f.pending = PreferenceRequest{}
		var empty T
		f.pendingValue = empty
		if !current {
			f.State = Unsaved
			f.Detail = earlierReceiptPrefix + detail
			f.earlierReceipt = &detail
			f.Applied = ""
		}
	}
	return current
}

// ReceiptDetail returns the current receipt detail for display. Built-in
// receipt context follows the window locale and host text remains verbatim.
func (f *PreferenceField[T]) ReceiptDetail(c *ui.Context) string {
	if f.earlierReceipt == nil || f.Detail != earlierReceiptPrefix+*f.earlierReceipt {
		return f.Detail
	}
	message := i18n.Text(c, "preferenceEarlierReceipt", nil)
	if detail := *f.earlierReceipt; detail != "" {
		message += " · " + detail
	}
	return message
}

// Close performs the Close operation on this status state.
// PreferencePageOptions carries no persistence engine. OnAction expresses reads,
// resets and navigation separately from individual field write intents.
// Close permanently disposes a field and rejects late receipts. Temporary
// hiding keeps the field open. The host separately owns its original operation.
func (f *PreferenceField[T]) Close() {
	f.closed = true
	f.pending = PreferenceRequest{}
	var zero T
	f.pendingValue = zero
	if _, secret := any(f.Value).(input.SecretEdit); secret {
		f.Value = zero
		f.secretEpoch++
	}
}

// Closed reports whether Close has permanently disposed this preference field.
func (f *PreferenceField[T]) Closed() bool { return f.closed }

// PendingRequest returns the active in-flight or unconfirmed request metadata.
func (f *PreferenceField[T]) PendingRequest() PreferenceRequest { return f.pending }
