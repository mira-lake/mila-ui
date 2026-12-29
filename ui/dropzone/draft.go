package dropzone

import "github.com/mira-lake/mila-ui/internal/uikernel/dropzonecore"

func init() {
	dropzonecore.BindDraft = func(source any, done <-chan struct{}) {
		source.(*State).draft = done
	}
	dropzonecore.ActiveDraft = func(source any) <-chan struct{} { return source.(*State).draft }
	dropzonecore.DiscardDraft = func(source any, done <-chan struct{}) {
		s := source.(*State)
		// Workers release canceled results themselves. Ready results may be
		// parked indefinitely if the draft is discarded while unmounted.
		s.asyncMu.Lock()
		kept := s.asyncBatches[:0]
		for _, batch := range s.asyncBatches {
			if batch.ready && batch.options.Done == done {
				releasePreparedBatch(batch)
				continue
			}
			kept = append(kept, batch)
		}
		clear(s.asyncBatches[len(kept):])
		s.asyncBatches = kept
		s.asyncMu.Unlock()
	}
}

// A shared source can serve another draft while the first is detached.
// Keep admission order within each draft without blocking its successor.
func (s *State) nextBatch() int {
	for i, batch := range s.asyncBatches {
		if !batch.draft || batch.options.Done == s.draft {
			return i
		}
	}
	return -1
}
