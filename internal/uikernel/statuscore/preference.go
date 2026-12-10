package statuscore

// SaveState is the state of a caller-owned draft or its latest receipt.
type SaveState int

const (
	Unchanged SaveState = iota
	Unsaved
	Saving
	Confirmed
	SaveFailed
	SaveUnknown
)

// Request binds an attempt to its original owner, operation and draft version.
type Request[R comparable] struct {
	Ref              R
	Field, Operation string
	Version, Request uint64
}

// Saves retains the pending value independently of subsequent draft edits.
// Each field owns its own sequence and can be permanently closed.
type Saves[R comparable, T comparable] struct {
	closed   bool
	sequence uint64
	pending  Request[R]
	value    T
}

// Edit returns the next draft state and whether the edit may be applied.
func (s *Saves[R, T]) Edit(state SaveState) (SaveState, bool) {
	if s.closed {
		return state, false
	}
	if state == SaveUnknown {
		return SaveUnknown, true
	}
	return Unsaved, true
}

// Begin freezes the current draft. Uncertain attempts require reconciliation
// with their original token and cannot be replaced.
func (s *Saves[R, T]) Begin(ref R, field, op string, version uint64, value T, state SaveState) (Request[R], bool) {
	if s.closed || state == SaveUnknown {
		return Request[R]{}, false
	}
	s.sequence++
	s.pending = Request[R]{Ref: ref, Field: field, Operation: op, Version: version, Request: s.sequence}
	s.value = value
	return s.pending, true
}

// Receipt is the effect of an accepted host reply. An earlier confirmed
// value can advance stored evidence without marking the current draft saved.
type Receipt[T comparable] struct {
	State   SaveState
	Current bool
	Value   T
}

// Receive accepts only a matching operation on the current owner and field.
// An unknown outcome leaves the token and value available for reconciliation.
func (s *Saves[R, T]) Receive(r Request[R], ref R, field string, version uint64, state SaveState) (Receipt[T], bool) {
	if s.closed || r.Request == 0 || r != s.pending || r.Ref != ref || r.Field != field {
		return Receipt[T]{}, false
	}
	if state != Confirmed && state != SaveFailed && state != SaveUnknown {
		return Receipt[T]{}, false
	}
	result := Receipt[T]{State: state, Current: r.Version == version}
	if state == Confirmed {
		result.Value = s.value
	}
	if state != SaveUnknown {
		s.clearPending()
		if !result.Current {
			result.State = Unsaved
		}
	}
	return result, true
}

func (s *Saves[R, T]) clearPending() {
	s.pending = Request[R]{}
	var zero T
	s.value = zero
}

// Pending returns the active or unconfirmed token.
func (s *Saves[R, T]) Pending() Request[R] { return s.pending }

// Close permanently disposes the field and releases its pending value.
func (s *Saves[R, T]) Close() {
	s.closed = true
	s.clearPending()
}

// Closed reports whether the field has been disposed.
func (s *Saves[R, T]) Closed() bool { return s.closed }
