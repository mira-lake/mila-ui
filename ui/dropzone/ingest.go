package dropzone

import (
	"bytes"
	"fmt"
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
	cands, skippedDirs := preparePathsWithStats(paths, s.effectiveLocale(), s.rules, pathPreparation{})
	if len(cands) == 0 && skippedDirs > 0 {
		s.SetError(s.msg("dropzoneFoldersUnsupported", nil))
		return nil
	}
	return s.AddCandidates(cands)
}

// AddPNGBytes adds a pasted or captured PNG image from memory, decoding a managed preview bitmap.
func (s *State) AddPNGBytes(name string, pngData []byte) (Item, bool) {
	if s == nil || s.core.Closed() || len(pngData) == 0 {
		return Item{}, false
	}
	cand, ok, invalid := preparePNGBytes(name, bytes.Clone(pngData), s.effectiveLocale(), s.rules, nil)
	if !ok {
		if invalid {
			s.SetError(s.msg("dropzoneInvalidClipboardImage", nil))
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
	out, _ := s.addCandidates(incoming, false)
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

func (s *State) addCandidates(incoming []Candidate, fromPreparationQueue bool) ([]Item, int) {
	if s == nil || s.core.Closed() || len(incoming) == 0 {
		releasePreparedCandidates(incoming)
		return nil, 0
	}
	single := s.rules.SingleFile
	upload := s.rules.OnUpload
	admitter := s.batchAdmitter()
	added := make([]dropzonecore.Entry[*ui.Bitmap], 0, min(len(incoming), admitter.Room()))
	offered := make(map[*ui.Bitmap]*candidatePreparation)
	for _, cand := range incoming {
		png := cand.handoff(offered)
		if s.core.Closed() {
			continue
		}
		admitted, decision := admitter.Evaluate(cand.validationInput())
		if decision != dropzonecore.AdmitOK {
			continue
		}
		cand.Name = admitted.Name
		cand.MIMEType = admitted.MIMEType
		cand.Size = admitted.Size

		switch {
		case len(cand.Data) == 0:
			cand.Data = nil
		case bytes.Equal(cand.Data, png):
			cand.Data = png
		default:
			cand.Data = bytes.Clone(cand.Data)
		}
		thumb := cand.Thumbnail
		if thumb == nil && !admitted.TooLarge && !admitted.Unreadable {
			thumb = cand.decodeThumbnail()
			if thumb != nil {
				offered[thumb] = &candidatePreparation{}
			}
		}

		status := dropzonecore.StatusNone
		errReason := ""
		retryable := true
		if admitted.Unreadable {
			status = dropzonecore.StatusFailed
			errReason = cand.ReadError
			retryable = false
		} else if admitted.TooLarge {
			status = dropzonecore.StatusFailed
			errReason = s.msg("dropzoneTooLarge", map[string]any{"size": FormatFileSize(s.rules.MaxSize)})
			retryable = false
		} else if upload != nil {
			status = dropzonecore.StatusUploading
		}

		it := dropzonecore.Entry[*ui.Bitmap]{
			ID:        s.core.AllocateID(s.core.HasItem),
			Name:      admitted.Name,
			Size:      admitted.Size,
			MIMEType:  admitted.MIMEType,
			Source:    admitted.Source,
			Path:      cand.Path,
			Data:      cand.Data,
			Status:    status,
			Progress:  0,
			Error:     errReason,
			Retryable: retryable,
			Preview:   thumb,
			Category:  admitted.Category,
			ModNano:   cand.modNano,
			Fresh:     true,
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
			s.core.Aux().retain(it.Preview)
		}
	}
	for bmp, owner := range offered {
		if !s.adoptThumbnail(bmp, owner) {
			owner.discard(bmp)
		}
	}
	if s.core.Closed() {
		return nil, 0
	}

	switch {
	case admitter.RejectedCount() > 0:
		if admitter.RejectedCount() == 1 && len(incoming) == 1 {
			s.SetError(s.msg("dropzoneTypeRejectedSingle", map[string]any{"name": admitter.FirstRejectedName()}))
		} else {
			s.SetError(s.msg("dropzoneTypeRejectedMany", nil))
		}
	case admitter.Overflow():
		if admitter.MaxFiles() == 1 {
			s.SetError(s.msg("dropzoneLimitExceededSingle", nil))
		} else {
			s.SetError(s.msg("dropzoneLimitExceeded", map[string]any{"count": admitter.MaxFiles()}))
		}
	default:
		s.ClearError()
	}

	if len(added) == 0 {
		return nil, 0
	}

	if single && !fromPreparationQueue {
		// Ordered preparation may still contain newer selections. An imperative
		// replacement supersedes all preparation already queued by the view.
		s.cancelPreparation()
	}
	oldCancels, epoch := s.core.CommitAdded(added, single, func(old dropzonecore.Entry[*ui.Bitmap]) {
		s.removeThumbnail(old.Preview)
	})
	if single {
		dropzonecore.CancelUploads(oldCancels)
	}

	var failedParts []string
	for _, it := range added {
		if it.Status == dropzonecore.StatusFailed && it.Error != "" {
			failedParts = append(failedParts, fmt.Sprintf("%s: %s", it.Name, it.Error))
		}
	}
	baseAnnounce := s.msg("dropzoneAnnounceAddedMany", map[string]any{"count": len(added)})
	if len(added) == 1 {
		baseAnnounce = s.msg("dropzoneAnnounceAddedSingle", nil)
	}
	if len(failedParts) > 0 {
		baseAnnounce += " " + strings.Join(failedParts, ". ") + "."
	}
	if s.core.Epoch() == epoch {
		s.setAnnouncement(baseAnnounce)
		s.notifyChange()
	}

	for _, it := range added {
		if it.Status == dropzonecore.StatusUploading {
			s.beginUpload(epoch, it.ID, upload, false)
		}
	}
	s.bump()
	if fromPreparationQueue {
		return nil, len(added) // Report the accepted count without cloning payloads.
	}

	out := make([]Item, len(added))
	for i := range added {
		out[i] = itemFromEntry(added[i].Clone())
	}
	return out, len(added)
}
