package statuscore

import "sync"

// Request numbers outlive individual fields. Never wrap and reuse a token
// that could still be presented by another window.
var requests struct {
	sync.Mutex
	last uint64
}

func nextRequest() uint64 {
	requests.Lock()
	defer requests.Unlock()
	if requests.last == ^uint64(0) {
		return 0
	}
	requests.last++
	return requests.last
}

// SaveState is the state of a caller-owned draft or its latest receipt.
type SaveState int

const (
	unchanged SaveState = iota
	Unsaved
	saving
	Confirmed
	SaveFailed
	SaveUnknown
)

// PreferenceRef identifies the original preference owner and window incarnation.
type PreferenceRef struct{ Target, Window, Scope, Source string }

// Request binds an attempt to its original owner, operation and draft version.
type Request struct {
	Ref              PreferenceRef
	Field, Operation string
	Version, Request uint64
}

// Saves retains the pending value independently of subsequent draft edits.
// Each field can be permanently closed independently.
type Saves struct {
	closed  bool
	unknown bool
	pending Request
	value   any
}

// Edit returns the next draft state and whether the edit may be applied.
func (s *Saves) Edit(state SaveState) (SaveState, bool) {
	if s.closed {
		return state, false
	}
	if s.unknown || state == SaveUnknown {
		return SaveUnknown, true
	}
	return Unsaved, true
}

// Begin freezes the current draft. Uncertain attempts require reconciliation
// with their original token and cannot be replaced.
func (s *Saves) Begin(ref PreferenceRef, field, op string, version uint64, value any, state SaveState) (Request, bool) {
	if s.closed || s.unknown || state == SaveUnknown {
		return Request{}, false
	}
	id := nextRequest()
	if id == 0 {
		return Request{}, false
	}
	s.pending = Request{Ref: ref, Field: field, Operation: op, Version: version, Request: id}
	s.value = value
	return s.pending, true
}

// Receipt is the effect of an accepted host reply. An earlier confirmed
// value can advance stored evidence without marking the current draft saved.
type Receipt struct {
	State   SaveState
	Current bool
	Value   any
}

// Receive accepts only a matching operation on the current owner and field.
// An unknown outcome leaves the token and value available for reconciliation.
func (s *Saves) Receive(r Request, ref PreferenceRef, field string, version uint64, state SaveState) (Receipt, bool) {
	if s.closed || r.Request == 0 || r != s.pending || r.Ref != ref || r.Field != field {
		return Receipt{}, false
	}
	if state != Confirmed && state != SaveFailed && state != SaveUnknown {
		return Receipt{}, false
	}
	result := Receipt{State: state, Current: r.Version == version}
	if state == Confirmed {
		result.Value = s.value
	}
	s.unknown = state == SaveUnknown
	if !s.unknown {
		s.clearPending()
		if !result.Current {
			result.State = Unsaved
		}
	}
	return result, true
}

func (s *Saves) clearPending() {
	s.unknown = false
	s.pending = Request{}
	s.value = nil
}

// Pending returns the active or unconfirmed token.
func (s *Saves) Pending() Request { return s.pending }

// Close permanently disposes the field and releases its pending value.
func (s *Saves) Close() {
	s.closed = true
	s.clearPending()
}

// Closed reports whether the field has been disposed.
func (s *Saves) Closed() bool { return s.closed }
