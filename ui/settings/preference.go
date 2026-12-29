package settings

import (
	"hash/maphash"
	"reflect"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/statuscore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/status"
)

// PreferenceRef is the original preference owner and window incarnation. Scope
// describes storage, not the session which happened to open settings.
type PreferenceRef struct {
	// Target identifies the owning configuration resource or profile.
	Target string
	// Window identifies the window incarnation that originated the preference session.
	Window string
	// Scope identifies the persistence scope rather than the opening view.
	Scope string
	// Source identifies the host store or backend supplying the preference value.
	Source string
}

// PreferenceRequest is a detached operation identity. Never log secret payloads.
type PreferenceRequest struct {
	// Ref identifies the owning preference target, window, scope, and source.
	Ref PreferenceRef
	// Field identifies the preference field key being saved or reconciled.
	Field string
	// Operation names the host action (such as save or check).
	Operation string
	// Version is the monotonically increasing draft version associated with this request.
	Version uint64
	// Request is the unique in-flight attempt sequence number matched against receipts.
	Request uint64
}

// PreferenceChange is an intent only; the host owns I/O and actual adoption.
type PreferenceChange struct {
	PreferenceRequest
	// Value carries the proposed draft value submitted to the host.
	Value any
}

// PreferenceField retains one field's draft and receipts. Initialize once from
// the responsible host, outside rendering. Unknown is not a default value.
// Replace shared reference values such as slices and maps instead of mutating
// them in place. Automatic equality checks cannot compare non-nil functions
// or values containing them reliably.
type PreferenceField[T comparable] struct {
	// Ref identifies the owning preference target, window, scope, and source.
	Ref PreferenceRef
	// ID uniquely identifies this preference field within Ref.
	ID string
	// Value holds the current local draft value.
	Value T
	// Stored holds the last host-confirmed persisted value when StoredKnown is true.
	Stored T
	// StoredKnown reports whether Stored reflects an authoritative persisted value.
	StoredKnown bool
	// StoredVersion records the draft version that was last confirmed as Stored.
	StoredVersion uint64
	// Known reports whether an initial value has been loaded for this field.
	Known bool
	// ReadOnly prevents local draft edits while keeping the current value readable.
	ReadOnly bool
	// Version tracks the latest local edit generation for correlating host receipts.
	Version uint64
	// State holds the current caller-reported save receipt state.
	State status.SaveState
	// Detail carries optional localized receipt, error, or reconciliation copy.
	Detail string
	// Applied describes the effective value currently applied by the host when distinct from Stored.
	Applied        string
	saves          statuscore.Saves
	pendingValue   T
	pendingSecret  uint64
	earlierReceipt *preferenceReceipt
	rev            *ui.Signal[uint64]
	revNum         uint64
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

func (f *PreferenceField[T]) ensureRev() *ui.Signal[uint64] {
	if f.rev == nil {
		f.rev = ui.NewSignal(f.revNum).OwnedWrite()
	}
	return f.rev
}

func (f *PreferenceField[T]) bump() {
	f.revNum++
	if f.rev != nil {
		f.rev.Set(f.revNum)
	}
}

// Revision returns a monotonically increasing mutation counter and registers a
// reactive dependency when called inside a MyGo reactive scope. Calling
// Revision on a nil receiver returns 0.
func (f *PreferenceField[T]) Revision() uint64 {
	if f == nil {
		return 0
	}
	return f.ensureRev().Get()
}

// Refresh notifies reactive observers after direct mutations to exported fields
// such as Known, Value, ReadOnly, or Detail. Calling Refresh on a nil receiver
// is a no-op.
func (f *PreferenceField[T]) Refresh() {
	if f == nil || f.Closed() {
		return
	}
	f.checkDraft()
	baseline := any(f.Stored)
	// A redacted interface draft keeps its concrete type while storage is nil.
	if _, ok := any(f.Value).(input.SecretEdit); ok && baseline == nil {
		baseline = input.SecretEdit{}
	}
	if f.State == status.Confirmed && f.StoredKnown && !samePreference(f.Value, baseline) {
		if f.Version == f.StoredVersion {
			f.Version++
		}
		f.State = status.Unsaved
		f.Detail = ""
	}
	f.bump()
}

func samePreference(value, baseline any) bool {
	if value != nil && !reflect.ValueOf(value).Comparable() {
		return reflect.DeepEqual(value, baseline)
	}
	return readers.Same(value, baseline)
}

// A pointer comparison misses in-place edits. Keep only a fingerprint so
// replacing the string can release the previous secret immediately.
var secretDraftSeed = maphash.MakeSeed()

func secretDraftFingerprint(value any) uint64 {
	if edit, ok := value.(*input.SecretEdit); ok && edit != nil {
		return maphash.Comparable(secretDraftSeed, *edit)
	}
	return 0
}

// Direct host writes bypass Edit. Advance at most once per pending version,
// including when the host switches back before the receipt arrives.
func (f *PreferenceField[T]) checkDraft() {
	if r := f.saves.Pending(); r.Request == 0 || f.Version != r.Version {
		return
	}
	if !samePreference(f.Value, f.pendingValue) || secretDraftFingerprint(f.Value) != f.pendingSecret {
		f.Version++
	}
}

// Edit invalidates older receipts, including when the user returns to an old value.
func (f *PreferenceField[T]) Edit(v T) {
	if f == nil || f.ReadOnly {
		return
	}
	if state, ok := f.saves.Edit(statuscore.SaveState(f.State)); ok {
		f.Value = v
		f.Version++
		f.State = status.SaveState(state)
		f.bump()
	}
}

// Begin captures this exact draft version; unknown results must be reconciled by
// the host with this original token rather than automatically dispatched again.
func (f *PreferenceField[T]) Begin(op string) PreferenceChange {
	if f == nil || f.ReadOnly {
		return PreferenceChange{}
	}
	r, ok := f.saves.Begin(statuscore.PreferenceRef(f.Ref), f.ID, op, f.Version, f.Value, statuscore.SaveState(f.State))
	if !ok {
		return PreferenceChange{}
	}
	f.pendingValue = f.Value
	f.pendingSecret = secretDraftFingerprint(f.Value)
	f.State = status.Saving
	f.bump()
	return PreferenceChange{fromCoreRequest(r), f.Value}
}

// Receive runs on the original Window.Update. A newer edit or different owner
// cannot be marked saved. Applied is independent evidence supplied by the host.
func (f *PreferenceField[T]) Receive(r PreferenceRequest, state status.SaveState, detail, applied string) bool {
	if f == nil {
		return false
	}
	if r == f.PendingRequest() {
		f.checkDraft()
	}
	receipt, ok := f.saves.Receive(toCoreRequest(r), statuscore.PreferenceRef(f.Ref), f.ID, f.Version, statuscore.SaveState(state))
	if !ok {
		return false
	}
	if state != status.SaveUnknown {
		var zero T
		f.pendingValue = zero
		f.pendingSecret = 0
	}
	f.State, f.Detail, f.Applied = status.SaveState(receipt.State), detail, applied
	f.earlierReceipt = nil
	if state == status.Confirmed {
		f.StoredKnown, f.StoredVersion = true, r.Version
		var zero T
		f.Stored = zero
		switch receipt.Value.(type) {
		case input.SecretEdit:
			if receipt.Current {
				f.Value = any(input.SecretEdit{}).(T)
			}
		case *input.SecretEdit:
			if receipt.Current {
				f.Value = zero
			}
		default:
			f.Stored, _ = receipt.Value.(T)
		}
	}
	if f.State == status.Unsaved {
		f.Detail = i18n.TextFor("", "preferenceEarlierReceipt", nil)
		if detail != "" {
			f.Detail += " · " + detail
		}
		f.earlierReceipt = &preferenceReceipt{original: f.Detail, detail: detail}
		f.Applied = ""
	}
	f.bump()
	return receipt.Current
}

// ReceiptDetail returns the current receipt detail for display using the active
// window's locale (or the library default locale when called outside a window).
// Built-in receipt context follows the window locale and host text remains verbatim.
func (f *PreferenceField[T]) ReceiptDetail() string {
	if f == nil {
		return ""
	}
	if f.earlierReceipt == nil || f.Detail != f.earlierReceipt.original {
		return f.Detail
	}
	message := i18n.TextFor(i18n.ResolveLocaleIn(mount.CurrentOrNil()), "preferenceEarlierReceipt", nil)
	if detail := f.earlierReceipt.detail; detail != "" {
		message += " · " + detail
	}
	return message
}

// Close permanently disposes the preference field, clears secret draft values,
// and rejects late receipts; a closed field cannot be reused. Temporary hiding
// keeps the field open. The host separately owns its original operation. Safe
// on a nil receiver and idempotent.
func (f *PreferenceField[T]) Close() {
	if f == nil {
		return
	}
	wasClosed := f.saves.Closed()
	f.saves.Close()
	var zero T
	f.pendingValue = zero
	f.pendingSecret = 0
	switch any(f.Value).(type) {
	case input.SecretEdit, *input.SecretEdit:
		f.Value = zero
	}
	if !wasClosed {
		f.bump()
	}
}

// Closed reports whether Close has permanently disposed this preference field.
func (f *PreferenceField[T]) Closed() bool {
	if f == nil {
		return false
	}
	return f.saves.Closed()
}

// PendingRequest returns the active in-flight or unconfirmed request metadata.
func (f *PreferenceField[T]) PendingRequest() PreferenceRequest {
	if f == nil {
		return PreferenceRequest{}
	}
	return fromCoreRequest(f.saves.Pending())
}
