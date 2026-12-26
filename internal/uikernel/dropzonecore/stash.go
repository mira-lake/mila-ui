package dropzonecore

type stashedSelection struct {
	items     []Entry
	positions itemIndex
	aux       any
	cancels   map[string]func()
	epoch     uint64
}

// Stash moves live items, upload cancels, caller-supplied auxiliary state, and
// epoch into a stash entry and resets the live selection. It returns 0, false
// when the store is nil, closed, or completely empty (including hasLiveAux == false).
func (s *Store) Stash(aux any, hasLiveAux bool) (uint64, bool) {
	if s == nil || s.closed {
		return 0, false
	}
	if len(s.items) == 0 && len(s.cancels) == 0 && !hasLiveAux {
		return 0, false
	}
	s.nextStashID++
	id := s.nextStashID
	if s.stashed == nil {
		s.stashed = make(map[uint64]*stashedSelection)
	}
	s.stashed[id] = &stashedSelection{
		items:     s.items,
		positions: s.positions,
		aux:       aux,
		cancels:   s.cancels,
		epoch:     s.epoch,
	}
	s.items = nil
	s.positions = nil
	s.cancels = nil
	s.advanceEpoch()
	s.itemsGen++
	s.errText = ""
	s.clearPendingFocus()
	return id, true
}

// Restore swaps the live selection with the stashed selection identified by id
// and returns the superseded live upload cancels and the restored stashed
// auxiliary payload.
func (s *Store) Restore(id uint64) (oldCancels map[string]func(), restoredAux any, ok bool) {
	if s == nil || s.closed || id == 0 {
		return nil, nil, false
	}
	st, exists := s.stashed[id]
	if !exists {
		return nil, nil, false
	}
	delete(s.stashed, id)
	oldCancels = s.cancels
	s.items = st.items
	s.positions = st.positions
	s.cancels = st.cancels
	s.epoch = st.epoch
	s.announcement = ""
	s.itemsGen++
	s.errText = ""
	s.clearPendingFocus()
	return oldCancels, st.aux, true
}

// Discard removes the stashed selection identified by id and returns its upload
// cancels and auxiliary payload for cleanup.
func (s *Store) Discard(id uint64) (cancels map[string]func(), aux any, ok bool) {
	if s == nil || id == 0 {
		return nil, nil, false
	}
	st, exists := s.stashed[id]
	if !exists {
		return nil, nil, false
	}
	delete(s.stashed, id)
	return st.cancels, st.aux, true
}

// HasStash reports whether a stashed selection exists for id.
func (s *Store) HasStash(id uint64) bool {
	if s == nil || id == 0 {
		return false
	}
	_, ok := s.stashed[id]
	return ok
}

// StashedLen returns the number of items stored in stash id, or 0 if unknown.
func (s *Store) StashedLen(id uint64) int {
	if s == nil || id == 0 {
		return 0
	}
	if st, ok := s.stashed[id]; ok {
		return len(st.items)
	}
	return 0
}

// DiscardAllStashed detaches every stashed selection and invokes fn for each one.
func (s *Store) DiscardAllStashed(fn func(any, map[string]func())) {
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

// ForEachStashedAux visits each stashed selection's auxiliary payload.
func (s *Store) ForEachStashedAux(fn func(any)) {
	if s == nil || fn == nil {
		return
	}
	for _, st := range s.stashed {
		fn(st.aux)
	}
}
