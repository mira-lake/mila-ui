package dropzone

import "github.com/mira-lake/mila-ui/internal/uikernel/dropzonecore"

// StashSelection moves live attachments, active uploads, and preview bitmaps
// into a stash and clears the live selection. Replace and Clear affect only
// the live selection. Upload completion and failure update stashed items
// without calling OnChange. RestoreSelection consumes the stash and makes its
// latest state visible. DiscardSelection and Close cancel stashed uploads and
// release owned previews. StashSelection returns 0 for an empty live selection
// or a nil or closed State.
func (s *State) StashSelection() uint64 {
	return s.stashSelection(s.activeOwner(), false)
}

func (s *State) stashSelection(owner any, transfer bool) uint64 {
	if s == nil || s.core.Closed() {
		return 0
	}
	hasLiveAux := s.thumbs.owned > 0
	empty := s.core.Len() == 0 && !hasLiveAux && !s.core.HasActiveUploads()
	// A draft switch transfers even an empty selection. An empty host stash is a no-op.
	if transfer || !empty {
		s.owner = owner
	}
	if empty {
		return 0
	}
	s.cancelPreparation()
	var stashedAux any
	if len(s.thumbs.uses) > 0 || s.thumbs.owned > 0 {
		copied := s.thumbs
		stashedAux = &copied
	}
	id, ok := s.core.Stash(stashedAux, hasLiveAux)
	if !ok {
		return 0
	}
	s.thumbs = thumbnailSelection{}
	s.bump()
	s.notifyChange()
	return id
}

// RestoreSelection replaces the current live selection with the previously
// stashed selection identified by id, preserving its in-flight upload attempts,
// completion receipts, and preview bitmaps. Superseded live uploads are
// canceled and superseded owned thumbnails are released.
func (s *State) RestoreSelection(id uint64) bool {
	return s.restoreSelection(id, s.activeOwner())
}

func (s *State) restoreSelection(id uint64, owner any) bool {
	if s == nil || s.core.Closed() || id == 0 {
		return false
	}
	if !s.core.HasStash(id) {
		return false
	}
	s.cancelPreparation()
	oldCancels, restoredAux, ok := s.core.Restore(id)
	if !ok {
		return false
	}
	s.owner = owner
	oldThumbnails := s.thumbs
	if restored, ok := restoredAux.(*thumbnailSelection); ok && restored != nil {
		s.thumbs = *restored
	} else {
		s.thumbs = thumbnailSelection{}
	}
	oldThumbnails.retire(s)
	s.translateRows()
	s.bump()
	dropzonecore.CancelUploads(oldCancels)
	s.notifyChange()
	return true
}

// DiscardSelection cancels any in-flight uploads and releases owned preview
// bitmaps belonging to the stashed selection id.
func (s *State) DiscardSelection(id uint64) {
	if s == nil || s.core.Closed() {
		return
	}
	cancels, aux, ok := s.core.Discard(id)
	if !ok {
		return
	}
	if thumbnails, ok := aux.(*thumbnailSelection); ok && thumbnails != nil {
		thumbnails.retire(s)
	}
	dropzonecore.CancelUploads(cancels)
	s.bump()
}

// StashedLen returns the number of items held by stashed selection id, or 0
// when id is unknown.
func (s *State) StashedLen(id uint64) int {
	if s == nil {
		return 0
	}
	s.observe()
	return s.core.StashedLen(id)
}

// HasItem reports whether the live selection contains an item with itemID.
func (s *State) HasItem(itemID string) bool {
	if s == nil {
		return false
	}
	s.observe()
	return s.core.HasItem(itemID)
}

func (s *State) discardAllStashed() {
	s.core.DiscardAllStashed(func(aux any, cancels map[string]func()) {
		if thumbnails, ok := aux.(*thumbnailSelection); ok && thumbnails != nil {
			thumbnails.retire(nil)
		}
		dropzonecore.CancelUploads(cancels)
	})
}
