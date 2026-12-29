package dropzone

import "github.com/mira-lake/mila-ui/internal/uikernel/dropzonecore"

func (s *State) admit(entry *dropzonecore.Entry) {
	s.lastAdmission++
	entry.Added = s.lastAdmission
}

func (s *State) setNormalizedItems(incoming []Item) {
	previousThumbs := s.thumbs
	s.thumbs = thumbnailSelection{}
	gen := s.core.ResetLiveForReplace()
	plan := s.core.ReserveReplaceIDs(len(incoming), gen, func(i int) string {
		return incoming[i].ID
	})
	for _, item := range incoming {
		if s.core.Closed() {
			break
		}
		s.appendRestoredItem(item, previousThumbs, plan)
	}
	previousThumbs.retire(s)
}

func (s *State) appendRestoredItem(item Item, previousThumbs thumbnailSelection, plan *dropzonecore.ReplaceIDPlan) {
	entry := entryFromItem(item)
	entry.NormalizeRestored()
	preview := entryPreview(entry.Preview)
	owner := previousThumbs.uses[preview].owner
	// Restoring a snapshot must not open paths or decode images on the UI thread.
	if entry.Status == dropzonecore.StatusUploading {
		entry.Status = dropzonecore.StatusFailed
		entry.Progress = 0
		entry.Retryable = true
		entry.ErrorKey = "dropzoneFailedDefault"
		entry.Error = s.msg(entry.ErrorKey, nil)
	}
	entry.ID = s.core.ClaimReplaceID(plan, entry.ID)
	s.thumbs.retain(preview)
	if owner != nil {
		s.adoptThumbnail(preview, owner)
	}
	s.admit(&entry)
	s.core.AppendLive(entry)
}
