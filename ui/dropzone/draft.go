package dropzone

import "github.com/mira-lake/mila-ui/internal/uikernel/dropzonecore"

func init() {
	dropzonecore.BindDraft = func(source any, done <-chan struct{}, enabled func() bool) {
		s := source.(*State)
		s.draft, s.draftEnabled = done, enabled
	}
	dropzonecore.ActiveDraft = func(source any) <-chan struct{} { return source.(*State).draft }
	dropzonecore.ActionRevision = func(source any) uint64 { return source.(*State).actionRevision }
	dropzonecore.ConfigVersion = func(source any) uint64 { return source.(*State).configVersion }
	dropzonecore.DraftPending = func(source any, done <-chan struct{}) bool {
		return source.(*State).pending(done)
	}
	dropzonecore.DiscardDraft = func(source any, done <-chan struct{}) {
		source.(*State).discardBatches(func(batch *asyncPreparedBatch) bool { return batch.draft == done })
	}
}

// A detached draft still owns its batches. Standalone input belongs to
// the source and must be reconciled before transferring its selection.
func (s *State) pending(draft <-chan struct{}) bool {
	if s == nil {
		return false
	}
	s.asyncMu.Lock()
	defer s.asyncMu.Unlock()
	for _, batch := range s.asyncBatches {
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
