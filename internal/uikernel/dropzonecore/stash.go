package dropzonecore

type stashedSelection[P any, Aux any] struct {
	items   []Entry[P]
	aux     Aux
	cancels map[string]func()
	epoch   uint64
}

// Stash moves live items, upload cancels, auxiliary state, and epoch into a
// stash entry and resets the live selection. It returns 0, false when the store
// is nil, closed, or completely empty (including hasLiveAux == false).
func (s *Store[P, Aux]) Stash(hasLiveAux bool) (uint64, bool) {
	if s == nil || s.closed {
		return 0, false
	}
	if len(s.items) == 0 && len(s.cancels) == 0 && !hasLiveAux {
		return 0, false
	}
	s.nextStashID++
	id := s.nextStashID
	if s.stashed == nil {
		s.stashed = make(map[uint64]*stashedSelection[P, Aux])
	}
	var zero Aux
	s.stashed[id] = &stashedSelection[P, Aux]{
		items:   s.items,
		aux:     s.aux,
		cancels: s.cancels,
		epoch:   s.epoch,
	}
	s.items = nil
	s.aux = zero
	s.cancels = nil
	s.AdvanceEpoch()
	s.itemsGen++
	s.errText = ""
	s.ClearPendingFocus()
	return id, true
}

// Restore swaps the live selection with the stashed selection identified by id
// and returns the superseded live upload cancels and auxiliary state for cleanup.
func (s *Store[P, Aux]) Restore(id uint64) (oldCancels map[string]func(), oldAux Aux, ok bool) {
	var zero Aux
	if s == nil || s.closed || id == 0 {
		return nil, zero, false
	}
	st, exists := s.stashed[id]
	if !exists {
		return nil, zero, false
	}
	delete(s.stashed, id)
	oldCancels, oldAux = s.cancels, s.aux
	s.items = st.items
	s.aux = st.aux
	s.cancels = st.cancels
	s.epoch = st.epoch
	s.itemsGen++
	s.errText = ""
	s.ClearPendingFocus()
	return oldCancels, oldAux, true
}

// Discard removes the stashed selection identified by id and returns its upload
// cancels and auxiliary state for cleanup.
func (s *Store[P, Aux]) Discard(id uint64) (cancels map[string]func(), aux Aux, ok bool) {
	var zero Aux
	if s == nil || id == 0 {
		return nil, zero, false
	}
	st, exists := s.stashed[id]
	if !exists {
		return nil, zero, false
	}
	delete(s.stashed, id)
	return st.cancels, st.aux, true
}

// HasStash reports whether a stashed selection exists for id.
func (s *Store[P, Aux]) HasStash(id uint64) bool {
	if s == nil || id == 0 {
		return false
	}
	_, ok := s.stashed[id]
	return ok
}

// StashedLen returns the number of items stored in stash id, or 0 if unknown.
func (s *Store[P, Aux]) StashedLen(id uint64) int {
	if s == nil || id == 0 {
		return 0
	}
	if st, ok := s.stashed[id]; ok {
		return len(st.items)
	}
	return 0
}

// DiscardAllStashed detaches every stashed selection and invokes fn for each one.
func (s *Store[P, Aux]) DiscardAllStashed(fn func(Aux, map[string]func())) {
	if s == nil || len(s.stashed) == 0 {
		return
	}
	all := s.stashed
	s.stashed = nil
	if fn == nil {
		return
	}
	for _, st := range all {
		fn(st.aux, st.cancels)
	}
}

// ForEachStashedAux visits a pointer to each stashed selection's auxiliary state.
func (s *Store[P, Aux]) ForEachStashedAux(fn func(*Aux)) {
	if s == nil || fn == nil {
		return
	}
	for _, st := range s.stashed {
		fn(&st.aux)
	}
}
