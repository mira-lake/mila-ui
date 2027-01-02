package dropzone

import (
	"bytes"
	"slices"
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

// Admission covers waiting, running and ready jobs across all instances.
// Reserve before copying input or starting a goroutine. The byte budget covers
// input, encoded previews, estimated decoded pixels and RGBA conversions.
// Decoder scratch space and the host's selection are separate.
var preparationBudget = dropzonecore.NewPreparationBudget(maxPreparationJobs, maxPreparationBytes)

var prepareWorkerSem = make(chan struct{}, 2)

type preparationLease = dropzonecore.PreparationLease

func admitPreparation(size int64) *preparationLease {
	return preparationBudget.Admit(size)
}

// BatchOptions controls one batch submitted to EnqueuePaths, EnqueuePNGBytes,
// or PasteClipboard. The zero value needs no cancellation or receipt.
type BatchOptions struct {
	// Done cancels this batch when closed.
	Done <-chan struct{}
	// Valid is a read-only UI-thread check before admission and delivery.
	// PasteClipboard also checks it before reading the clipboard.
	Valid func() bool
	// OnApplied runs once on the UI thread in admission order. It receives
	// independent metadata for rows added by this batch, including failed
	// rows, or an empty slice if none passed validation. State owns
	// the thumbnails. Refused, canceled, invalidated or superseded
	// batches receive no callback.
	OnApplied func(added []ItemSummary)
}

// PasteOutcome reports whether clipboard input was consumed and queued.
type PasteOutcome uint8

const (
	// PasteNone leaves ordinary text paste available.
	PasteNone PasteOutcome = iota
	// PasteAdmitted consumes the payload and queues it for validation.
	PasteAdmitted
	// PasteRejected consumes the payload without queueing it or calling OnApplied.
	PasteRejected
)

// EnqueuePaths queues dropped or selected paths for off-thread preparation.
// It reports admission. Busy or oversized batches set a localized error.
// Delivery checks the live rules and runs in input order via c.Post.
// With nil c, call DrainAsync or FlushAsync on the owning thread.
func (s *State) EnqueuePaths(c *ui.Context, paths []string, o BatchOptions) bool {
	if s == nil || s.core.Closed() || len(paths) == 0 || !o.current() {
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
	plan := pathPreparation{lease: lease, done: o.Done, admitter: s.batchAdmitter()}
	s.startPreparation(c, lease, o, "", func() ([]Candidate, string) {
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
func (s *State) EnqueuePNGBytes(c *ui.Context, name string, pngBytes []byte, o BatchOptions) bool {
	if s == nil || s.core.Closed() || len(pngBytes) == 0 || !o.current() {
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
	s.startPreparation(c, lease, o, "", func() ([]Candidate, string) {
		cand, ok, invalid := preparePNGBytes(copiedName, copied, locale, rules, lease, o.Done)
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

// PasteClipboard prefers files and reads PNG only if allowWithText is true
// or plain text is absent. Only PasteNone allows text fallback. Once a nonempty
// payload is read, even a refused admission consumes the paste. If reading a
// selected PNG representation fails while State, its selection epoch, and o
// remain active, it records a localized error and returns PasteRejected when
// plain text is absent or PasteNone when allowWithText is true alongside plain
// text.
func (s *State) PasteClipboard(c *ui.Context, allowWithText bool, o BatchOptions) PasteOutcome {
	if s == nil || s.core.Closed() || c == nil || !o.current() {
		return PasteNone
	}
	epoch := s.core.Epoch()
	cb := c.Clipboard()
	formats := cb.Formats()
	if hasMIME(formats, transfer.FileList) || hasMIME(formats, transfer.URIList) {
		data := cb.Data(transfer.FileList, transfer.URIList)
		if paths, err := data.Files(); err == nil && len(paths) > 0 {
			return pasteResult(s.EnqueuePaths(c, paths, o))
		}
	}
	hasText := hasMIME(formats, transfer.Text)
	if hasMIME(formats, transfer.PNG) && (allowWithText || !hasText) {
		data := cb.Data(transfer.PNG)
		pngBytes, err := data.Read(transfer.PNG)
		if err != nil {
			if !s.core.Closed() && o.current() && s.core.Epoch() == epoch {
				s.setBuiltinError("dropzoneClipboardImageReadFailed", nil)
			}
			if hasText {
				return PasteNone
			}
			return PasteRejected
		}
		if len(pngBytes) > 0 {
			return pasteResult(s.EnqueuePNGBytes(c, "", pngBytes, o))
		}
	}
	return PasteNone
}

func pasteResult(admitted bool) PasteOutcome {
	if admitted {
		return PasteAdmitted
	}
	return PasteRejected
}

func batchCanceled(done <-chan struct{}) bool {
	select {
	case <-done:
		return true
	default:
		return false
	}
}

func (o BatchOptions) current() bool {
	return !batchCanceled(o.Done) && (o.Valid == nil || o.Valid())
}

func (s *State) startPreparation(c *ui.Context, lease *preparationLease, o BatchOptions, previewID string, prepare func() ([]Candidate, string)) {
	s.inputRevision++
	draftOwner := s.activeOwner()
	s.asyncMu.Lock()
	batch := &asyncPreparedBatch{order: s.inputRevision, draftOwner: draftOwner, cancel: make(chan struct{}), lease: lease, options: o, previewID: previewID}
	if o.Done == s.draft {
		batch.draft = o.Done
	}
	lease.SetCancel(batch.cancel)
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
			if !lease.Canceled() && !batchCanceled(o.Done) {
				prepared, errorKey = prepare()
			}
			<-prepareWorkerSem
		case <-lease.CancelChannel():
		case <-o.Done:
		}
		s.finishAsyncBatch(c, batch, prepared, errorKey)
	}()
}

type asyncPreparedBatch struct {
	draftOwner any
	order      uint64
	draft      <-chan struct{}
	cancel     chan struct{}
	previewID  string
	options    BatchOptions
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
	return s.pending(s.draft, false)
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

// The queue holds all batches admitted to this live selection, including
// results parked for a detached draft. Replacement retires the entire queue
// before any callback can enqueue work for the new selection.
func (s *State) retireSelection() {
	s.inputRevision++
	s.discardBatches(func(*asyncPreparedBatch) bool { return true })
}

// Temporary selection transfers leave other drafts parked.
func (s *State) cancelPreparation() {
	s.inputRevision++
	s.discardBatches(func(batch *asyncPreparedBatch) bool {
		return batch.draft == nil || batch.draft == s.draft
	})
}

func (s *State) finishAsyncBatch(c *ui.Context, batch *asyncPreparedBatch, prepared []Candidate, errorKey string) {
	s.asyncMu.Lock()
	current := !batch.lease.Canceled()
	if current && !batchCanceled(batch.options.Done) {
		batch.candidates = prepared
		batch.errorKey = errorKey
		if batch.draft != nil && batch.draft != s.draft {
			batch.lease.Release()
		}
		batch.ready = true
	} else {
		// A locally canceled batch can release its reservation without
		// waiting for earlier batches to drain. Superseded queues are gone.
		if current {
			i := slices.Index(s.asyncBatches, batch)
			s.asyncBatches = slices.Delete(s.asyncBatches, i, i+1)
		}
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
		draft := s.draft
		if s.actor != nil {
			if _, enabled := s.actor(); !enabled {
				draft = nil
			}
		}
		s.asyncMu.Lock()
		i := s.nextBatch(draft)
		if i < 0 || !s.asyncBatches[i].ready {
			s.asyncMu.Unlock()
			return applied
		}
		batch := s.asyncBatches[i]
		s.asyncBatches = slices.Delete(s.asyncBatches, i, i+1)
		if len(s.asyncBatches) == 0 {
			s.asyncBatches = nil
		}
		s.asyncMu.Unlock()

		batch.lease.Release()
		if !batch.options.current() || batch.lease.Canceled() {
			releasePreparedCandidates(batch.candidates)
			continue
		}
		if batch.previewID != "" {
			applied = s.applyHistoryPreview(batch) || applied
			releasePreparedCandidates(batch.candidates)
			continue
		}
		var added []dropzonecore.Entry
		epoch := s.core.Epoch()
		if len(batch.candidates) > 0 {
			added, epoch = s.commitCandidates(batch.candidates, nil, batch)
			applied = true
		} else if batch.errorKey != "" {
			s.setBuiltinError(batch.errorKey, nil)
			applied = true
		}
		o := batch.options
		if o.OnApplied == nil || batch.lease.Canceled() || batchCanceled(o.Done) || s.core.Epoch() != epoch {
			continue
		}
		rows := entrySummaries(added)
		for i := range rows {
			// A synchronous change or upload hook may have retired the preview.
			if rows[i].Thumbnail != nil && !s.core.HasItem(rows[i].ID) {
				rows[i].Thumbnail = nil
			}
		}
		o.OnApplied(rows)
	}
}
