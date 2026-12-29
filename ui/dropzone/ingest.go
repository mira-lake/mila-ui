package dropzone

import (
	"bytes"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/dropzonecore"
)

// AddPaths reads metadata (and bounded image thumbnails) from local or virtual dropped paths
// and adds them under the active validation rules. It never modifies or deletes files on disk.
// For off-UI-thread preparation in picker callbacks, call PreparePaths first and pass the slice
// to AddCandidates on the UI thread.
func (s *State) AddPaths(paths []string) []Item {
	if s == nil || s.core.Closed() || len(paths) == 0 {
		return nil
	}
	cands, skippedDirs := preparePathsWithStats(paths, s.effectiveLocale(), s.rules, pathPreparation{admitter: s.batchAdmitter()})
	if len(cands) == 0 && skippedDirs > 0 {
		s.setBuiltinError("dropzoneFoldersUnsupported", nil)
		return nil
	}
	return s.AddCandidates(cands)
}

// AddPNGBytes adds a pasted or captured PNG image from memory, decoding a managed preview bitmap.
func (s *State) AddPNGBytes(name string, pngData []byte) (Item, bool) {
	if s == nil || s.core.Closed() || len(pngData) == 0 {
		return Item{}, false
	}
	if len(pngData) > maxPreparationBytes {
		s.setBuiltinError("dropzoneInvalidClipboardImage", nil)
		return Item{}, false
	}
	cand, ok, invalid := preparePNGBytes(name, bytes.Clone(pngData), s.effectiveLocale(), s.rules, nil, nil)
	if !ok {
		if invalid {
			s.setBuiltinError("dropzoneInvalidClipboardImage", nil)
		}
		return Item{}, false
	}
	added := s.AddCandidates([]Candidate{cand})
	if len(added) == 0 {
		return Item{}, false
	}
	return added[0], true
}

// AddCandidates validates candidates against Accept, SingleFile, MaxFiles, and MaxSize,
// assigns unique item identities, decodes bounded image thumbnails, and starts uploads when configured.
// Call AddCandidates on the State's owning UI thread (or single-threaded headlessly).
func (s *State) AddCandidates(incoming []Candidate) []Item {
	if s == nil || s.core.Closed() || len(incoming) == 0 {
		releasePreparedCandidates(incoming)
		return nil
	}
	offered := make(map[*ui.Bitmap]*candidatePreparation)
	batch := s.stageCandidates(incoming, offered)
	added, _ := s.commitCandidates(batch, offered, nil)
	if len(added) == 0 {
		return nil
	}
	out := make([]Item, len(added))
	for i := range added {
		out[i] = itemFromEntry(added[i].Clone())
	}
	return out
}

// Copy validation rules and disk identities before a batch leaves the UI thread.
func (s *State) batchAdmitter() *dropzonecore.BatchAdmitter {
	existing := s.core.LiveItems()
	return dropzonecore.NewBatchAdmitter(
		dropzonecore.ValidationPolicy{
			Accept:     s.rules.Accept,
			SingleFile: s.rules.SingleFile,
			MaxFiles:   s.rules.MaxFiles,
			MaxSize:    s.rules.MaxSize,
		},
		len(existing),
		func(i int) (dropzonecore.PathIdentity, bool) {
			it := &existing[i]
			if it.Path == "" {
				return dropzonecore.PathIdentity{}, false
			}
			return dropzonecore.PathIdentity{Path: it.Path, Size: it.Size, ModNano: it.ModNano}, true
		},
	)
}

func (cand Candidate) validationInput() dropzonecore.CandidateInput {
	return dropzonecore.CandidateInput{
		Name:      cand.Name,
		Path:      cand.Path,
		MIMEType:  cand.MIMEType,
		Size:      cand.Size,
		DataLen:   int64(len(cand.Data)),
		ModNano:   cand.modNano,
		Source:    dropzonecore.SourceKind(cand.Source),
		ReadError: cand.ReadError,
	}
}

// A decoder can reenter the state. Finish decoding before final admission,
// and keep the original offers even if a decoder edits the caller's slice.
func (s *State) stageCandidates(incoming []Candidate, offered map[*ui.Bitmap]*candidatePreparation) []Candidate {
	batch := make([]Candidate, len(incoming))
	needsDecode := false
	for i, c := range incoming {
		if len(c.Data) > 0 && c.Path != "" {
			if strings.TrimSpace(c.Name) == "" {
				c.Name = filepath.Base(c.Path)
			}
			c.Path, c.modNano, c.Source = "", 0, SourceMemory
		}
		png := c.handoff(offered)
		if bytes.Equal(c.Data, png) {
			c.Data = png
		} else {
			c.borrowed = len(c.Data) > 0
			if c.hasPreparedThumbnail() {
				c.Thumbnail = nil
				c.thumbChecked = false
			}
		}
		batch[i] = c
		if !c.thumbChecked && c.Thumbnail == nil && (c.Path != "" || len(c.Data) > 0) {
			needsDecode = true
		}
	}
	// Prepared paths and images already passed the preview checks.
	if !needsDecode {
		return batch
	}
	plan := s.batchAdmitter()
	for j := range batch {
		if s.core.Closed() {
			break
		}
		item := &batch[j]
		info, decision := plan.Evaluate(item.validationInput())
		if decision != dropzonecore.AdmitOK || info.TooLarge || info.Unreadable {
			continue
		}
		if item.thumbChecked || item.Thumbnail != nil || info.Size > maxThumbnailDecodeBytes || !decodableBitmapExtension(info.Name, info.MIMEType) {
			continue
		}
		item.Data = bytes.Clone(item.Data)
		item.borrowed = false
		item.Thumbnail = decodeCandidateBytes(item.Path, item.Data)
		if item.Thumbnail != nil {
			offered[item.Thumbnail] = &candidatePreparation{}
		}
	}
	return batch
}

// Queued batches own their data and previews. Only public candidates
// need staging to isolate caller edits and track replaced thumbnails.
func (s *State) commitCandidates(candidates []Candidate, offered map[*ui.Bitmap]*candidatePreparation, batch *asyncPreparedBatch) ([]dropzonecore.Entry, uint64) {
	single := s.rules.SingleFile
	upload := s.rules.OnUpload
	admitter := s.batchAdmitter()
	added := make([]dropzonecore.Entry, 0, min(len(candidates), admitter.Room()))
	for _, cand := range candidates {
		if s.core.Closed() {
			break
		}
		admitted, decision := admitter.Evaluate(cand.validationInput())
		if decision != dropzonecore.AdmitOK {
			continue
		}
		if cand.borrowed {
			cand.Data = bytes.Clone(cand.Data)
		}
		thumb := cand.Thumbnail
		errorKey := ""
		status := dropzonecore.StatusNone
		errReason := ""
		retryable := true
		if admitted.Unreadable {
			status = dropzonecore.StatusFailed
			errReason = cand.ReadError
			if cand.readFailure != "" && cand.readFailure == cand.ReadError {
				errorKey = "dropzoneUnreadable"
				errReason = s.msg(errorKey, nil)
			}
			retryable = false
		} else if admitted.TooLarge {
			status = dropzonecore.StatusFailed
			errorKey = "dropzoneTooLarge"
			errReason = s.msg(errorKey, map[string]any{"size": FormatFileSize(s.rules.MaxSize)})
			retryable = false
		} else if upload != nil {
			status = dropzonecore.StatusUploading
		}

		it := dropzonecore.Entry{
			ID:         s.core.AllocateID(),
			Name:       admitted.Name,
			Size:       admitted.Size,
			MIMEType:   admitted.MIMEType,
			Source:     admitted.Source,
			Path:       cand.Path,
			Data:       cand.Data,
			Status:     status,
			Progress:   0,
			Error:      errReason,
			ErrorKey:   errorKey,
			ErrorLimit: s.rules.MaxSize,
			Retryable:  retryable,
			Preview:    previewValue(thumb),
			Category:   admitted.Category,
			ModNano:    cand.modNano,
			Fresh:      true,
		}
		if status == dropzonecore.StatusFailed {
			it.ShakeSeq = 1
		}
		added = append(added, it)
	}

	// A decoder may have cleared or closed the selection. Count the rows
	// being delivered before disposing of any offered previews, including refusals.
	if !s.core.Closed() {
		for _, it := range added {
			s.thumbs.retain(entryPreview(it.Preview))
		}
	}
	if offered == nil {
		for i := range candidates {
			c := &candidates[i]
			if c.Thumbnail != nil && !s.thumbs.adopt(c.Thumbnail, c.prepared) {
				c.prepared.discard(c.Thumbnail)
			}
		}
	} else {
		for bmp, owner := range offered {
			if !s.adoptThumbnail(bmp, owner) {
				owner.discard(bmp)
			}
		}
	}
	if s.core.Closed() {
		return nil, s.core.Epoch()
	}

	switch {
	case admitter.RejectedCount() > 0:
		if admitter.RejectedCount() == 1 && len(candidates) == 1 {
			s.setBuiltinError("dropzoneTypeRejectedSingle", map[string]any{"name": admitter.FirstRejectedName()})
		} else {
			s.setBuiltinError("dropzoneTypeRejectedMany", nil)
		}
	case admitter.Overflow():
		if admitter.MaxFiles() == 1 {
			s.setBuiltinError("dropzoneLimitExceededSingle", nil)
		} else {
			s.setBuiltinError("dropzoneLimitExceeded", map[string]any{"count": admitter.MaxFiles()})
		}
	default:
		s.ClearError()
	}

	if len(added) == 0 {
		return nil, s.core.Epoch()
	}

	var order uint64
	var draftOwner any
	if batch != nil {
		order, draftOwner = batch.order, batch.draftOwner
	} else {
		s.inputRevision++
		order, draftOwner = s.inputRevision, s.activeOwner()
	}
	// A detached direct input must not reclaim a later host selection.
	// Parked draft drops wait for their own binding to resume.
	if single || s.owner != draftOwner {
		s.discardBatches(func(b *asyncPreparedBatch) bool {
			if b.order >= order || draftOwner != nil && b.draft != nil && b.draft != s.draft {
				return false
			}
			return single || b.draft == nil && b.draftOwner != nil && b.draftOwner != draftOwner
		})
	}
	s.owner = draftOwner
	oldCancels, epoch := s.core.CommitAdded(added, single, func(old dropzonecore.Entry) {
		s.removeThumbnail(entryPreview(old.Preview))
	})
	if len(oldCancels) > 0 {
		s.bump()
		dropzonecore.CancelUploads(oldCancels)
	}

	if s.core.Epoch() == epoch {
		var message string
		if len(added) == 1 {
			message = s.msg("dropzoneAnnounceAddedSingle", nil)
		} else {
			message = s.msg("dropzoneAnnounceAddedMany", map[string]any{"count": len(added)})
		}
		var failed []string
		for i := range added {
			it := &added[i]
			if it.Status == dropzonecore.StatusFailed && it.Error != "" {
				failed = append(failed, it.Name+": "+it.Error)
			}
		}
		if len(failed) > 0 {
			message += " " + strings.Join(failed, ". ") + "."
		}
		s.setAnnouncement(message)
		s.bump()
		s.notifyChange()
	}

	for _, it := range added {
		if it.Status == dropzonecore.StatusUploading {
			s.beginUpload(epoch, it.ID, upload, false)
		}
	}
	return added, epoch
}
