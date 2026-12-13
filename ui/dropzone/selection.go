package dropzone

import "github.com/mira-lake/mila-ui/internal/uikernel/dropzonecore"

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
	if preview == nil && dropzonecore.DecodableBitmapExtension(entry.Name, entry.MIMEType) {
		bmp := decodeCandidateBytes(entry.Path, entry.Data)
		if s.core.Closed() {
			if bmp != nil {
				bmp.ReleasePixels()
			}
			return
		}
		if bmp != nil {
			preview = bmp
			entry.Preview = previewValue(bmp)
			owner = &candidatePreparation{}
		}
	}
	entry.ID = s.core.ClaimReplaceID(plan, entry.ID)
	s.thumbs.retain(preview)
	if owner != nil {
		s.adoptThumbnail(preview, owner)
	}
	s.core.AppendLive(entry)
}
