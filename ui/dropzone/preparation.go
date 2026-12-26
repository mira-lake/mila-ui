package dropzone

import (
	"bytes"
	"strings"
	"sync"

	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/dropzonecore"
)

const (
	maxPreparationJobs  = 8
	maxPreparationPaths = 128
	maxPreparationBytes = 64 << 20
)

// Admission covers waiting, running and ready batches across all instances.
// Reserve before copying input or starting a goroutine. The byte budget covers
// input, encoded previews, estimated decoded pixels and RGBA conversions.
// Decoder scratch space and the host's selection are separate.
var preparationBudget = dropzonecore.NewPreparationBudget(maxPreparationJobs, maxPreparationBytes)

var prepareWorkerSem = make(chan struct{}, 2)

type preparationLease = dropzonecore.PreparationLease

func admitPreparation(size int64) *preparationLease {
	return preparationBudget.Admit(size)
}

func releasePreparedBatch(batch *asyncPreparedBatch) {
	releasePreparedCandidates(batch.candidates)
	batch.lease.Release()
}

// EnqueuePaths admits paths into the bounded off-UI-thread preparation queue,
// reading metadata and decoding bounded image previews before waking c (when
// non-nil) so the UI thread applies ready batches in input order.
// It reports whether the batch was admitted; busy or oversized batches surface
// a localized error on State and return false.
func (s *State) EnqueuePaths(c *ui.Context, paths []string) bool {
	return s.EnqueuePickedPaths(c, paths, nil, nil, nil)
}

// EnqueuePickedPaths queues a file dialog result with the same admission and
// ordering guarantees as EnqueuePaths. Preview decoding is limited by the
// available slots at admission. Delivery validates metadata against live rules.
//
// Close done to cancel just this request. A pure valid predicate runs on the UI
// thread before admission and again before delivery. After delivery applied
// receives the number of rows added, including zero for a refused selection.
// Requests canceled or refused at admission skip applied. The done, valid and
// applied arguments are optional. With nil c, call DrainAsync or FlushAsync
// on the owning thread for delivery.
func (s *State) EnqueuePickedPaths(c *ui.Context, paths []string, done <-chan struct{}, valid func() bool, applied func(int)) bool {
	pick := pickerGuard{done: done, valid: valid, applied: applied}
	if s == nil || s.core.Closed() || len(paths) == 0 || !pick.current() {
		return false
	}
	if len(paths) > maxPreparationPaths {
		s.setBuiltinError("dropzonePreparationBusy", nil)
		return false
	}
	size := int64(len(paths)) * 512 // Bounded path and candidate metadata allowance.
	for _, path := range paths {
		size += int64(len(path))
	}
	lease := admitPreparation(size)
	if lease == nil {
		s.setBuiltinError("dropzonePreparationBusy", nil)
		return false
	}
	copied := make([]string, len(paths))
	for i, path := range paths {
		copied[i] = strings.Clone(path)
	}
	locale := s.effectiveLocale()
	plan := pathPreparation{lease: lease, done: done, admitter: s.batchAdmitter()}
	s.startPreparation(c, lease, pick, func() ([]Candidate, string) {
		cands, skippedDirs := preparePathsWithStats(copied, locale, Rules{}, plan)
		if len(cands) == 0 && skippedDirs > 0 {
			return cands, "dropzoneFoldersUnsupported"
		}
		return cands, ""
	})
	return true
}

// EnqueuePNGBytes admits pngBytes into the bounded off-UI-thread preparation queue,
// cloning the payload and decoding a bounded preview bitmap before waking c (when
// non-nil) so the UI thread applies ready items in input order.
// An empty name falls back to the localized clipboard screenshot filename.
// It reports whether the batch was admitted; busy or oversized payloads surface
// a localized error on State and return false.
func (s *State) EnqueuePNGBytes(c *ui.Context, name string, pngBytes []byte) bool {
	if s == nil || s.core.Closed() || len(pngBytes) == 0 {
		return false
	}
	lease := admitPreparation(int64(len(pngBytes)))
	if lease == nil {
		s.setBuiltinError("dropzonePreparationBusy", nil)
		return false
	}
	copiedName := strings.Clone(name)
	copied := bytes.Clone(pngBytes)
	locale := s.effectiveLocale()
	rules := Rules{Accept: s.rules.Accept, MaxSize: s.rules.MaxSize}
	s.startPreparation(c, lease, pickerGuard{}, func() ([]Candidate, string) {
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

func hasMIME(formats []transfer.Format, target transfer.Format) bool {
	for _, f := range formats {
		if f == target {
			return true
		}
	}
	return false
}

// HasClipboardAttachment reports whether the clipboard currently offers attachable
// files or PNG image data without reading payload bytes or consuming plain-text paste.
// When allowWithText is false and plain text is also offered alongside PNG data,
// it returns false so text-editing controls keep ordinary text paste.
func (s *State) HasClipboardAttachment(c *ui.Context, allowWithText bool) bool {
	if s == nil || s.core.Closed() || c == nil {
		return false
	}
	formats := c.Clipboard().Formats()
	if hasMIME(formats, transfer.FileList) || hasMIME(formats, transfer.URIList) {
		return true
	}
	if !hasMIME(formats, transfer.PNG) {
		return false
	}
	if !allowWithText && hasMIME(formats, transfer.Text) {
		return false
	}
	return true
}

// Only claim a window shortcut for local paths. A URI list can also be
// plain web links, which must remain available to the host.
func hasPastePayload(c *ui.Context) bool {
	cb := c.Clipboard()
	formats := cb.Formats()
	if hasMIME(formats, transfer.PNG) {
		return true
	}
	if !hasMIME(formats, transfer.FileList) && !hasMIME(formats, transfer.URIList) {
		return false
	}
	paths, err := cb.Data(transfer.FileList, transfer.URIList).Files()
	return err == nil && len(paths) > 0
}

// PasteClipboard reads files or PNG bytes for off-thread preparation. It
// returns true after a successful nonempty file list or PNG read, even if the
// preparation queue refuses the payload. It prefers files and only reads PNG
// when allowWithText is true or the clipboard does not also offer plain text.
func (s *State) PasteClipboard(c *ui.Context, allowWithText bool) bool {
	if s == nil || s.core.Closed() || c == nil {
		return false
	}
	cb := c.Clipboard()
	formats := cb.Formats()
	hasFiles := hasMIME(formats, transfer.FileList) || hasMIME(formats, transfer.URIList)
	hasPNG := hasMIME(formats, transfer.PNG)
	hasText := hasMIME(formats, transfer.Text)
	if !hasFiles && !hasPNG {
		return false
	}
	if hasFiles {
		data := cb.Data(transfer.FileList, transfer.URIList)
		if paths, err := data.Files(); err == nil && len(paths) > 0 {
			s.EnqueuePaths(c, paths)
			return true
		}
	}
	if hasPNG && (allowWithText || !hasText) {
		data := cb.Data(transfer.PNG)
		if pngBytes, err := data.Read(transfer.PNG); err == nil && len(pngBytes) > 0 {
			s.EnqueuePNGBytes(c, "", pngBytes)
			return true
		}
	}
	return false
}

type pickerGuard struct {
	done    <-chan struct{}
	valid   func() bool
	applied func(int)
}

func pickerCanceled(done <-chan struct{}) bool {
	select {
	case <-done:
		return true
	default:
		return false
	}
}

func (p pickerGuard) current() bool {
	return !pickerCanceled(p.done) && (p.valid == nil || p.valid())
}

func (s *State) startPreparation(c *ui.Context, lease *preparationLease, pick pickerGuard, prepare func() ([]Candidate, string)) {
	s.asyncMu.Lock()
	if s.asyncCancel == nil {
		s.asyncCancel = make(chan struct{})
	}
	lease.SetCancel(s.asyncCancel)
	batch := &asyncPreparedBatch{lease: lease, pick: pick}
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
			if !lease.Canceled() && !pickerCanceled(pick.done) {
				prepared, errorKey = prepare()
			}
			<-prepareWorkerSem
		case <-lease.CancelChannel():
		case <-pick.done:
		}
		s.finishAsyncBatch(c, batch, prepared, errorKey)
	}()
}

type asyncPreparedBatch struct {
	pick       pickerGuard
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

func (s *State) finishAsyncBatch(c *ui.Context, batch *asyncPreparedBatch, prepared []Candidate, errorKey string) {
	s.asyncMu.Lock()
	current := !batch.lease.Canceled()
	if current {
		batch.candidates = prepared
		batch.errorKey = errorKey
		batch.ready = true
	} else {
		s.asyncMu.Unlock()
		releasePreparedCandidates(prepared)
		batch.lease.Release()
		s.asyncMu.Lock()
	}
	s.asyncInFlight--
	s.condLocked().Broadcast()
	s.asyncMu.Unlock()
	if current && c != nil {
		c.Post(func() {
			s.drainAsync()
		})
	}
}

func (s *State) drainAsync() bool {
	if s == nil || s.core.Closed() || s.asyncDraining {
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

		if !batch.pick.current() || batch.lease.Canceled() {
			releasePreparedBatch(batch)
			continue
		}
		var count int
		if len(batch.candidates) > 0 {
			count = len(s.commitCandidates(batch.candidates, nil))
			applied = true
		} else if batch.errorKey != "" {
			s.setBuiltinError(batch.errorKey, nil)
			applied = true
		}
		batch.lease.Release()
		if batch.pick.applied != nil && !batch.lease.Canceled() && !pickerCanceled(batch.pick.done) {
			batch.pick.applied(count)
		}
	}
}
