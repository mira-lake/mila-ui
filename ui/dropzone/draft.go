package dropzone

import "github.com/mira-lake/mila-ui/internal/uikernel/dropzonecore"

func init() {
	dropzonecore.StashDraftFiles = func(source, owner any) uint64 {
		return source.(*State).stashSelection(owner, true)
	}
	dropzonecore.RestoreDraftStash = func(source, owner any, id uint64) bool {
		return source.(*State).restoreSelection(id, owner)
	}
	dropzonecore.RestoreDraftFiles = func(source, items, owner any, transfer bool) {
		source.(*State).replace(items.([]Item), owner, transfer)
	}
	dropzonecore.DraftOwnsSelection = func(source, owner any) bool {
		s := source.(*State)
		s.observe()
		return s.owner == owner
	}
	dropzonecore.BindDraft = func(source, rules any, done <-chan struct{}, actor func() (any, bool), releaseEmpty bool) {
		s := source.(*State)
		if r, _ := rules.(*Rules); r != nil {
			s.configure(*r)
		}
		if actor != nil && s.owner == nil {
			s.owner, _ = actor()
		} else if releaseEmpty && s.core.Len() == 0 {
			s.owner = nil
		}
		s.bindDraft(done, actor)
	}
	dropzonecore.ActiveDraft = func(source any) <-chan struct{} { return source.(*State).draft }
	dropzonecore.ActionRevision = func(source any) uint64 { return source.(*State).actionRevision }
	dropzonecore.DraftPending = func(source any, done <-chan struct{}) bool {
		return source.(*State).pending(done, done == nil)
	}
	dropzonecore.DiscardDraft = func(source any, done <-chan struct{}) {
		source.(*State).discardDraft(done)
	}
}

func (s *State) discardDraft(done <-chan struct{}) {
	s.discardBatches(func(batch *asyncPreparedBatch) bool { return batch.draft == done })
}

func (s *State) bindDraft(done <-chan struct{}, actor func() (any, bool)) {
	s.asyncMu.Lock()
	defer s.asyncMu.Unlock()
	if s.draft != nil && s.draft != done {
		// Parked results belong to the detached draft, outside the live queue.
		for _, batch := range s.asyncBatches {
			if batch.ready && batch.draft == s.draft {
				batch.lease.Release()
			}
		}
	}
	s.draft, s.actor = done, actor
}

func (s *State) activeOwner() any {
	if s == nil || s.actor == nil {
		return nil
	}
	owner, _ := s.actor()
	return owner
}

// A detached draft still owns its batches. Standalone input belongs to
// the source and must be reconciled before transferring its selection.
func (s *State) pending(draft <-chan struct{}, hostOnly bool) bool {
	if s == nil {
		return false
	}
	s.asyncMu.Lock()
	defer s.asyncMu.Unlock()
	for _, batch := range s.asyncBatches {
		if hostOnly && batch.draftOwner != nil {
			continue
		}
		if (batch.draft == draft || batch.draft == nil) && !batchCanceled(batch.options.Done) {
			return true
		}
	}
	return false
}

func (s *State) discardBatches(discard func(*asyncPreparedBatch) bool) {
	s.asyncMu.Lock()
	defer s.asyncMu.Unlock()
	kept := s.asyncBatches[:0]
	for _, batch := range s.asyncBatches {
		if !discard(batch) {
			kept = append(kept, batch)
			continue
		}
		close(batch.cancel)
		if batch.ready {
			releasePreparedCandidates(batch.candidates)
			batch.lease.Release()
		}
	}
	clear(s.asyncBatches[len(kept):])
	s.asyncBatches = kept
}

// Keep admission order within a draft without blocking its successor.
func (s *State) nextBatch(draft <-chan struct{}) int {
	for i, batch := range s.asyncBatches {
		if batch.draft == nil || batch.draft == draft {
			return i
		}
	}
	return -1
}
