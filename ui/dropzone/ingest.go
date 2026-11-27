package dropzone

import (
	"bytes"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo/ui"
)

type pathIdentity struct {
	path    string
	size    int64
	modNano int64
}

// AddPaths reads metadata (and bounded image thumbnails) from local or virtual dropped paths
// and adds them under the active validation rules. It never modifies or deletes files on disk.
// For off-UI-thread preparation in picker callbacks, call PreparePaths first and pass the slice
// to AddCandidates on the UI thread.
func (s *State) AddPaths(paths []string) []Item {
	if s == nil || s.closed || len(paths) == 0 {
		return nil
	}
	cands, skippedDirs := preparePathsWithStats(paths, s.effectiveLocale(), s.rules, nil)
	if len(cands) == 0 && skippedDirs > 0 {
		s.SetError(s.msg("dropzoneFoldersUnsupported", nil))
		return nil
	}
	return s.AddCandidates(cands)
}

// AddPNGBytes adds a pasted or captured PNG image from memory, decoding a managed preview bitmap.
func (s *State) AddPNGBytes(name string, pngData []byte) (Item, bool) {
	if s == nil || s.closed || len(pngData) == 0 {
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
func (s *State) AddCandidates(incoming []Candidate) []Item {
	return s.addCandidates(incoming, false)
}

func (s *State) addCandidates(incoming []Candidate, fromPreparationQueue bool) []Item {
	if s == nil || s.closed || len(incoming) == 0 {
		releasePreparedCandidates(incoming)
		return nil
	}
	single := s.rules.SingleFile
	upload := s.rules.OnUpload
	maxFiles := s.effectiveMaxFiles()
	room := maxFiles
	// Distinct paths or disk revisions stay distinct, as do in-memory items.
	var diskFiles map[pathIdentity]struct{}
	if !single {
		room = max(0, maxFiles-len(s.items))
		for _, it := range s.items {
			if it.Path != "" {
				if diskFiles == nil {
					diskFiles = make(map[pathIdentity]struct{})
				}
				diskFiles[pathIdentity{it.Path, it.Size, it.modNano}] = struct{}{}
			}
		}
	}
	rejectedCount := 0
	firstRejectedName := ""
	overflow := false
	added := make([]Item, 0, min(len(incoming), room))
	offered := make(map[*ui.Bitmap]*candidatePreparation)
	for _, cand := range incoming {
		png := cand.handoff(offered)
		if s.closed {
			continue
		}
		name := strings.TrimSpace(cand.Name)
		if name == "" && cand.Path != "" {
			name = filepath.Base(cand.Path)
		}
		if name == "" {
			name = "attachment"
		}
		cand.Name = name
		if cand.MIMEType == "" {
			cand.MIMEType = InferMIMEType(name)
		}
		if !MatchesAccept(s.rules.Accept, cand.Name, cand.MIMEType) {
			rejectedCount++
			if rejectedCount == 1 {
				firstRejectedName = cand.Name
			}
			continue
		}
		if len(cand.Data) > 0 && cand.Path == "" {
			cand.Size = int64(len(cand.Data))
		}
		cand.Size = max(0, cand.Size)
		if cand.Path != "" {
			key := pathIdentity{cand.Path, cand.Size, cand.modNano}
			if _, duplicate := diskFiles[key]; duplicate {
				continue
			}
			if diskFiles == nil {
				diskFiles = make(map[pathIdentity]struct{})
			}
			diskFiles[key] = struct{}{}
		}
		if len(added) == room {
			overflow = true
			continue
		}

		source := cand.Source
		if source == SourceInitial {
			if cand.Path != "" {
				source = SourcePath
			} else {
				source = SourceMemory
			}
		}

		switch {
		case len(cand.Data) == 0:
			cand.Data = nil
		case bytes.Equal(cand.Data, png):
			cand.Data = png
		default:
			cand.Data = bytes.Clone(cand.Data)
		}
		tooLarge := s.rules.MaxSize > 0 && cand.Size > s.rules.MaxSize
		unreadable := cand.ReadError != ""
		thumb := cand.Thumbnail
		if thumb == nil && !tooLarge && !unreadable {
			thumb = cand.decodeThumbnail()
			if thumb != nil {
				offered[thumb] = &candidatePreparation{}
			}
		}

		status := StatusNone
		errReason := ""
		retryable := true
		if unreadable {
			status = StatusFailed
			errReason = cand.ReadError
			retryable = false
		} else if tooLarge {
			status = StatusFailed
			errReason = s.msg("dropzoneTooLarge", map[string]any{"size": FormatFileSize(s.rules.MaxSize)})
			retryable = false
		} else if upload != nil {
			status = StatusUploading
		}

		it := Item{
			ID:        s.allocateID(s.hasItemID),
			Name:      cand.Name,
			Size:      cand.Size,
			MIMEType:  cand.MIMEType,
			Source:    source,
			Path:      cand.Path,
			Data:      cand.Data,
			Status:    status,
			Progress:  0,
			Error:     errReason,
			Retryable: retryable,
			Thumbnail: thumb,
			category:  ClassifyFile(cand.Name, cand.MIMEType),
			modNano:   cand.modNano,
			fresh:     true,
		}
		if status == StatusFailed {
			it.shakeSeq = 1
		}
		added = append(added, it)
	}

	// A decoder may have cleared or closed the selection. Count the rows
	// being delivered before disposing of any offered previews, including refusals.
	if !s.closed {
		for _, it := range added {
			s.thumbnails.retain(it.Thumbnail)
		}
	}
	for bmp, owner := range offered {
		if !s.adoptThumbnail(bmp, owner) {
			owner.discard(bmp)
		}
	}
	if s.closed {
		return nil
	}

	switch {
	case rejectedCount > 0:
		if rejectedCount == 1 && len(incoming) == 1 {
			s.SetError(s.msg("dropzoneTypeRejectedSingle", map[string]any{"name": firstRejectedName}))
		} else {
			s.SetError(s.msg("dropzoneTypeRejectedMany", nil))
		}
	case overflow:
		if maxFiles == 1 {
			s.SetError(s.msg("dropzoneLimitExceededSingle", nil))
		} else {
			s.SetError(s.msg("dropzoneLimitExceeded", map[string]any{"count": maxFiles}))
		}
	default:
		s.ClearError()
	}

	if len(added) == 0 {
		return nil
	}

	if single {
		s.advanceEpoch()
		// Ordered preparation may still contain newer selections. An imperative
		// replacement supersedes all preparation already queued by the view.
		if !fromPreparationQueue {
			s.cancelPreparation()
		}
		for _, old := range s.items {
			s.removeThumbnail(old.Thumbnail)
		}
		clear(s.items)
		s.items = append(s.items[:0], added...)
	} else {
		s.items = append(s.items, added...)
	}
	s.itemsGen++
	epoch := s.epoch
	if single {
		cancelUploads(s.detachUploads())
	}

	var failedParts []string
	for _, it := range added {
		if it.Status == StatusFailed && it.Error != "" {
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
	if s.epoch == epoch {
		s.setAnnouncement(baseAnnounce)
		s.notifyChange()
	}

	for _, it := range added {
		if s.epoch != epoch {
			break // A host callback may have replaced the selection with reused IDs.
		}
		if it.Status == StatusUploading {
			s.beginUpload(it.ID, upload, false)
		}
	}
	if fromPreparationQueue {
		return nil // The view observes State directly and needs no extra data copies.
	}

	out := make([]Item, len(added))
	for i, it := range added {
		out[i] = cloneItem(it)
	}
	return out
}
