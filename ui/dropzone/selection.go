package dropzone

import "github.com/mira-lake/mila-ui/internal/uikernel/dropzonecore"

func (s *State) setNormalizedItems(incoming []Item) {
	previousThumbs, gen := s.core.ResetLiveForReplace()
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
	owner := previousThumbs.uses[entry.Preview].owner
	if entry.Preview == nil && dropzonecore.DecodableBitmapExtension(entry.Name, entry.MIMEType) {
		bmp := decodeCandidateBytes(entry.Path, entry.Data)
		if s.core.Closed() {
			if bmp != nil {
				bmp.ReleasePixels()
			}
			return
		}
		if bmp != nil {
			entry.Preview = bmp
			owner = &candidatePreparation{}
		}
	}
	entry.ID = s.core.ClaimReplaceID(plan, entry.ID)
	s.core.Aux().retain(entry.Preview)
	if owner != nil {
		s.adoptThumbnail(entry.Preview, owner)
	}
	s.core.AppendLive(entry)
}
