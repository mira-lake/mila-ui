package dropzone

import (
	"bytes"
	"strings"
	"sync"

	"github.com/egoist/mygo/ui"
)

const (
	maxPreparationJobs  = 8
	maxPreparationPaths = 128
	maxPreparationBytes = 64 << 20
)

// Admission covers waiting, running and ready batches across all instances.
// Reserve before copying input or starting a goroutine. The byte budget covers
// input, encoded previews and estimated RGBA pixels, not the host's selection
// or the image decoder's transient allocations.
var preparationBudget struct {
	sync.Mutex
	jobs  int
	bytes int64
}

var prepareWorkerSem = make(chan struct{}, 2)

type preparationLease struct {
	bytes  int64
	cancel <-chan struct{}
}

func admitPreparation(size int64) *preparationLease {
	preparationBudget.Lock()
	defer preparationBudget.Unlock()
	if preparationBudget.jobs >= maxPreparationJobs || size > maxPreparationBytes-preparationBudget.bytes {
		return nil
	}
	preparationBudget.jobs++
	preparationBudget.bytes += size
	return &preparationLease{bytes: size}
}

func (l *preparationLease) reserve(size int64) bool {
	if l == nil {
		return true // Standalone synchronous preparation remains caller-controlled.
	}
	preparationBudget.Lock()
	defer preparationBudget.Unlock()
	if size > maxPreparationBytes-preparationBudget.bytes {
		return false // A preview is optional; preserve the file's metadata instead.
	}
	preparationBudget.bytes += size
	l.bytes += size
	return true
}

func (l *preparationLease) release() {
	preparationBudget.Lock()
	preparationBudget.jobs--
	preparationBudget.bytes -= l.bytes
	preparationBudget.Unlock()
}

func (l *preparationLease) canceled() bool {
	if l != nil {
		select {
		case <-l.cancel:
			return true
		default:
		}
	}
	return false
}

func releasePreparedBatch(batch *asyncPreparedBatch) {
	releasePreparedCandidates(batch.candidates)
	batch.lease.release()
}

func (s *State) enqueueDropPaths(svc ui.Services, paths []string) {
	if s == nil || s.closed || len(paths) == 0 {
		return
	}
	if len(paths) > maxPreparationPaths {
		s.SetError(s.msg("dropzonePreparationBusy", nil))
		return
	}
	size := int64(len(paths)) * 512 // Bounded path and candidate metadata allowance.
	for _, path := range paths {
		size += int64(len(path))
	}
	lease := admitPreparation(size)
	if lease == nil {
		s.SetError(s.msg("dropzonePreparationBusy", nil))
		return
	}
	copied := make([]string, len(paths))
	for i, path := range paths {
		copied[i] = strings.Clone(path)
	}
	locale := s.effectiveLocale()
	rules := Rules{Accept: s.rules.Accept, MaxSize: s.rules.MaxSize}
	s.startPreparation(svc, lease, func() []Candidate {
		return preparePaths(copied, locale, rules, lease)
	})
}

func (s *State) enqueueClipboardPNG(svc ui.Services, pngBytes []byte) {
	if s == nil || s.closed || len(pngBytes) == 0 {
		return
	}
	lease := admitPreparation(int64(len(pngBytes)))
	if lease == nil {
		s.SetError(s.msg("dropzonePreparationBusy", nil))
		return
	}
	copied := bytes.Clone(pngBytes)
	locale := s.effectiveLocale()
	rules := Rules{Accept: s.rules.Accept, MaxSize: s.rules.MaxSize}
	s.startPreparation(svc, lease, func() []Candidate {
		if cand, ok := preparePNGBytes("", copied, locale, rules, lease); ok {
			return []Candidate{cand}
		}
		return nil
	})
}

func (s *State) startPreparation(svc ui.Services, lease *preparationLease, prepare func() []Candidate) {
	s.asyncMu.Lock()
	if s.asyncCancel == nil {
		s.asyncCancel = make(chan struct{})
	}
	lease.cancel = s.asyncCancel
	batch := &asyncPreparedBatch{lease: lease}
	s.asyncBatches = append(s.asyncBatches, batch)
	s.asyncInFlight++
	_ = s.condLocked()
	s.asyncMu.Unlock()

	// Admission bounds waiting and running jobs. Waiting ones exit on cancellation; active
	// work checks cancellation between files and before each costly decode.
	go func() {
		var prepared []Candidate
		select {
		case prepareWorkerSem <- struct{}{}:
			if !lease.canceled() {
				prepared = prepare()
			}
			<-prepareWorkerSem
		case <-lease.cancel:
		}
		s.finishAsyncBatch(svc, batch, prepared)
	}()
}
