package status

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/statuscore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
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
	saves           statuscore.Saves
	earlierReceipt  *preferenceReceipt
}

func toCoreRequest(r PreferenceRequest) statuscore.Request {
	return statuscore.Request{
		Ref:       statuscore.PreferenceRef(r.Ref),
		Field:     r.Field,
		Operation: r.Operation,
		Version:   r.Version,
		Request:   r.Request,
	}
}

func fromCoreRequest(r statuscore.Request) PreferenceRequest {
	return PreferenceRequest{
		Ref:       PreferenceRef(r.Ref),
		Field:     r.Field,
		Operation: r.Operation,
		Version:   r.Version,
		Request:   r.Request,
	}
}

type preferenceReceipt struct {
	original, detail string
}

// Edit invalidates older receipts, including when the user returns to an old value.
func (f *PreferenceField[T]) Edit(v T) {
	if state, ok := f.saves.Edit(statuscore.SaveState(f.State)); ok {
		f.Value = v
		f.Version++
		f.State = SaveState(state)
	}
}

// Begin captures this exact draft version; unknown results must be reconciled by
// the host with this original token rather than automatically dispatched again.
func (f *PreferenceField[T]) Begin(op string) PreferenceChange {
	r, ok := f.saves.Begin(statuscore.PreferenceRef(f.Ref), f.ID, op, f.Version, f.Value, statuscore.SaveState(f.State))
	if !ok {
		return PreferenceChange{}
	}
	f.State = Saving
	return PreferenceChange{fromCoreRequest(r), f.Value}
}

// Receive runs on the original Window.Update. A newer edit or different owner
// cannot be marked saved. Applied is independent evidence supplied by the host.
func (f *PreferenceField[T]) Receive(r PreferenceRequest, state SaveState, detail, applied string) bool {
	receipt, ok := f.saves.Receive(toCoreRequest(r), statuscore.PreferenceRef(f.Ref), f.ID, f.Version, statuscore.SaveState(state))
	if !ok {
		return false
	}
	f.State, f.Detail, f.Applied = SaveState(receipt.State), detail, applied
	f.earlierReceipt = nil
	if state == Confirmed {
		f.StoredKnown, f.StoredVersion = true, r.Version
		if _, secret := receipt.Value.(input.SecretEdit); secret {
			if receipt.Current {
				f.Value = any(input.SecretEdit{}).(T)
			}
		} else if v, ok := receipt.Value.(T); ok {
			f.Stored = v
		} else {
			var zero T
			f.Stored = zero
		}
	}
	if f.State == Unsaved {
		f.Detail = i18n.TextFor("", "preferenceEarlierReceipt", nil)
		if detail != "" {
			f.Detail += " · " + detail
		}
		f.earlierReceipt = &preferenceReceipt{original: f.Detail, detail: detail}
		f.Applied = ""
	}
	return receipt.Current
}

// ReceiptDetail returns the current receipt detail for display using the active
// window's locale (or the library default locale when called outside a window).
// Built-in receipt context follows the window locale and host text remains verbatim.
func (f *PreferenceField[T]) ReceiptDetail() string {
	return f.ReceiptDetailIn(mount.CurrentOrNil())
}

// ReceiptDetailIn returns the current receipt detail for display using the
// locale from c (or the library default locale when c is nil).
func (f *PreferenceField[T]) ReceiptDetailIn(c *ui.Context) string {
	if f.earlierReceipt == nil || f.Detail != f.earlierReceipt.original {
		return f.Detail
	}
	message := i18n.TextFor(i18n.ResolveLocaleIn(c), "preferenceEarlierReceipt", nil)
	if detail := f.earlierReceipt.detail; detail != "" {
		message += " · " + detail
	}
	return message
}

// Close permanently disposes a field and rejects late receipts. Temporary
// hiding keeps the field open. The host separately owns its original operation.
func (f *PreferenceField[T]) Close() {
	f.saves.Close()
	if _, secret := any(f.Value).(input.SecretEdit); secret {
		var zero T
		f.Value = zero
	}
}

// Closed reports whether Close has permanently disposed this preference field.
func (f *PreferenceField[T]) Closed() bool { return f.saves.Closed() }

// PendingRequest returns the active in-flight or unconfirmed request metadata.
func (f *PreferenceField[T]) PendingRequest() PreferenceRequest {
	return fromCoreRequest(f.saves.Pending())
}
