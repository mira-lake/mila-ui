package dropzone

import (
	"bytes"
	"slices"
	"strings"
	"sync"

	"github.com/egoist/mygo/transfer"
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

// EnqueuePaths admits paths into the bounded off-UI-thread preparation queue,
// reading metadata and decoding bounded image previews before invalidating svc
// so the next Sync or DrainAsync pass applies the batch in input order.
// It reports whether the batch was admitted; busy or oversized batches surface
// a localized error on State and return false.
func (s *State) EnqueuePaths(svc ui.Services, paths []string) bool {
	if s == nil || s.closed || len(paths) == 0 {
		return false
	}
	if len(paths) > maxPreparationPaths {
		s.SetError(s.msg("dropzonePreparationBusy", nil))
		return false
	}
	size := int64(len(paths)) * 512 // Bounded path and candidate metadata allowance.
	for _, path := range paths {
		size += int64(len(path))
	}
	lease := admitPreparation(size)
	if lease == nil {
		s.SetError(s.msg("dropzonePreparationBusy", nil))
		return false
	}
	copied := make([]string, len(paths))
	for i, path := range paths {
		copied[i] = strings.Clone(path)
	}
	locale := s.effectiveLocale()
	rules := Rules{Accept: s.rules.Accept, MaxSize: s.rules.MaxSize}
	s.startPreparation(svc, lease, func() ([]Candidate, string) {
		cands, skippedDirs := preparePathsWithStats(copied, locale, rules, lease)
		if len(cands) == 0 && skippedDirs > 0 {
			return cands, "dropzoneFoldersUnsupported"
		}
		return cands, ""
	})
	return true
}

// EnqueuePNGBytes admits pngBytes into the bounded off-UI-thread preparation queue,
// cloning the payload and decoding a bounded preview bitmap before invalidating svc
// so the next Sync or DrainAsync pass applies the item in input order.
// An empty name falls back to the localized clipboard screenshot filename.
// It reports whether the batch was admitted; busy or oversized payloads surface
// a localized error on State and return false.
func (s *State) EnqueuePNGBytes(svc ui.Services, name string, pngBytes []byte) bool {
	if s == nil || s.closed || len(pngBytes) == 0 {
		return false
	}
	lease := admitPreparation(int64(len(pngBytes)))
	if lease == nil {
		s.SetError(s.msg("dropzonePreparationBusy", nil))
		return false
	}
	copiedName := strings.Clone(name)
	copied := bytes.Clone(pngBytes)
	locale := s.effectiveLocale()
	rules := Rules{Accept: s.rules.Accept, MaxSize: s.rules.MaxSize}
	s.startPreparation(svc, lease, func() ([]Candidate, string) {
		cand, ok, invalid := preparePNGBytes(copiedName, copied, locale, rules, lease)
		if ok {
			return []Candidate{cand}, ""
		}
		if invalid {
			return nil, "dropzoneInvalidClipboardImage"
		}
		return nil, ""
	})
	return true
}

// HasClipboardAttachment reports whether the clipboard currently offers attachable
// files or PNG image data without reading payload bytes or consuming plain-text paste.
// When allowWithText is false and plain text is also offered alongside PNG data,
// it returns false so text-editing controls keep ordinary text paste.
func (s *State) HasClipboardAttachment(svc ui.Services, allowWithText bool) bool {
	if s == nil || s.closed {
		return false
	}
	formats := svc.ClipboardFormats()
	if slices.Contains(formats, transfer.FileList) || slices.Contains(formats, transfer.URIList) {
		return true
	}
	if !slices.Contains(formats, transfer.PNG) {
		return false
	}
	if !allowWithText && slices.Contains(formats, transfer.Text) {
		return false
	}
	return true
}

// PasteClipboard inspects clipboard formats and enqueues attachable files or PNG
// bytes off the UI thread without consuming plain-text-only paste.
// File lists (transfer.FileList or transfer.URIList) always enqueue and return true.
// PNG data enqueues unless allowWithText is false and transfer.Text is also present,
// in which case PasteClipboard returns false so text editors receive normal paste.
func (s *State) PasteClipboard(svc ui.Services, allowWithText bool) bool {
	if s == nil || s.closed {
		return false
	}
	formats := svc.ClipboardFormats()
	hasFiles := slices.Contains(formats, transfer.FileList) || slices.Contains(formats, transfer.URIList)
	hasPNG := slices.Contains(formats, transfer.PNG)
	hasText := slices.Contains(formats, transfer.Text)
	if !hasFiles && !hasPNG {
		return false
	}
	if hasFiles {
		data := svc.ReadClipboardData(transfer.FileList, transfer.URIList)
		if paths, err := data.Files(); err == nil && len(paths) > 0 {
			s.EnqueuePaths(svc, paths)
			return true
		}
	}
	if hasPNG && (allowWithText || !hasText) {
		data := svc.ReadClipboardData(transfer.PNG)
		if pngBytes, err := data.Read(transfer.PNG); err == nil && len(pngBytes) > 0 {
			s.EnqueuePNGBytes(svc, "", pngBytes)
			return true
		}
	}
	return false
}

func (s *State) startPreparation(svc ui.Services, lease *preparationLease, prepare func() ([]Candidate, string)) {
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
		var errorKey string
		select {
		case prepareWorkerSem <- struct{}{}:
			if !lease.canceled() {
				prepared, errorKey = prepare()
			}
			<-prepareWorkerSem
		case <-lease.cancel:
		}
		s.finishAsyncBatch(svc, batch, prepared, errorKey)
	}()
}

type asyncPreparedBatch struct {
	candidates []Candidate
	lease      *preparationLease
	ready      bool
	errorKey   string
}

// DrainAsync applies any ready background preparation batches in admission order
// on the calling UI thread without blocking on in-flight workers.
func (s *State) DrainAsync() bool {
	return s.drainAsync()
}

// PendingAsync reports whether background file or image preparation work is in flight
// or waiting to be drained onto the UI thread. Automatic batches apply in input order.
func (s *State) PendingAsync() bool {
	if s == nil {
		return false
	}
	s.asyncMu.Lock()
	defer s.asyncMu.Unlock()
	return s.asyncInFlight > 0 || len(s.asyncBatches) > 0
}

// FlushAsync waits for any in-flight background file or image preparation jobs
// to complete and applies their results on the calling UI thread.
func (s *State) FlushAsync() bool {
	if s == nil {
		return false
	}
	s.asyncMu.Lock()
	cond := s.condLocked()
	for s.asyncInFlight > 0 {
		cond.Wait()
	}
	s.asyncMu.Unlock()
	return s.drainAsync()
}

func (s *State) condLocked() *sync.Cond {
	if s.asyncCond == nil {
		s.asyncCond = sync.NewCond(&s.asyncMu)
	}
	return s.asyncCond
}

func (s *State) cancelPreparation() {
	s.inputGen++
	s.asyncMu.Lock()
	if s.asyncCancel != nil {
		close(s.asyncCancel)
		s.asyncCancel = nil
	}
	stale := s.asyncBatches
	s.asyncBatches = nil
	s.asyncMu.Unlock()
	for _, batch := range stale {
		// Workers from the superseded epoch no longer write to these slots.
		if batch.ready {
			releasePreparedBatch(batch)
		}
	}
}

func (s *State) finishAsyncBatch(svc ui.Services, batch *asyncPreparedBatch, prepared []Candidate, errorKey string) {
	s.asyncMu.Lock()
	current := !batch.lease.canceled()
	if current {
		batch.candidates = prepared
		batch.errorKey = errorKey
		batch.ready = true
	} else {
		s.asyncMu.Unlock()
		releasePreparedCandidates(prepared)
		batch.lease.release()
		s.asyncMu.Lock()
	}
	s.asyncInFlight--
	s.condLocked().Broadcast()
	s.asyncMu.Unlock()
	if current {
		svc.Invalidate()
	}
}

func (s *State) drainAsync() bool {
	if s == nil || s.closed || s.asyncDraining {
		return false
	}
	s.asyncDraining = true
	defer func() { s.asyncDraining = false }()

	applied := false
	for {
		s.asyncMu.Lock()
		if len(s.asyncBatches) == 0 || !s.asyncBatches[0].ready {
			s.asyncMu.Unlock()
			return applied
		}
		batch := s.asyncBatches[0]
		s.asyncBatches[0] = nil
		s.asyncBatches = s.asyncBatches[1:]
		if len(s.asyncBatches) == 0 {
			s.asyncBatches = nil
		}
		s.asyncMu.Unlock()

		if len(batch.candidates) > 0 {
			s.addCandidates(batch.candidates, true)
			applied = true
		} else if batch.errorKey != "" {
			s.SetError(s.msg(batch.errorKey, nil))
			applied = true
		}
		batch.lease.release()
	}
}
