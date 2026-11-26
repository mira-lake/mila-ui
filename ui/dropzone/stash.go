package dropzone

import "github.com/egoist/mygo/ui"

type stashedSelection struct {
	items      []Item
	thumbnails thumbnailSelection
	cancels    map[string]func()
	epoch      uint64
}

func (s *State) advanceEpoch() uint64 {
	s.nextEpoch++
	if s.nextEpoch <= s.epoch {
		s.nextEpoch = s.epoch + 1
	}
	s.epoch = s.nextEpoch
	return s.epoch
}

// StashSelection moves the active attachment selection—including live in-flight
// upload attempts and preview bitmaps—into an internal stash slot and clears the
// live selection without canceling uploads or releasing bitmaps. It returns 0
// when the live selection is empty or State is nil/closed.
func (s *State) StashSelection() uint64 {
	if s == nil || s.closed {
		return 0
	}
	if len(s.items) == 0 && len(s.cancels) == 0 && s.thumbnails.owned == 0 {
		return 0
	}
	s.cancelPreparation()
	s.nextStashID++
	id := s.nextStashID
	if s.stashed == nil {
		s.stashed = make(map[uint64]*stashedSelection)
	}
	s.stashed[id] = &stashedSelection{
		items:      s.items,
		thumbnails: s.thumbnails,
		cancels:    s.cancels,
		epoch:      s.epoch,
	}
	s.items = nil
	s.thumbnails = thumbnailSelection{}
	s.cancels = make(map[string]func())
	s.advanceEpoch()
	s.itemsGen++
	s.errText = ""
	s.pendingFocusID = ""
	s.pendingFocusPrompt = false
	s.notifyChange()
	return id
}

// RestoreSelection replaces the current live selection with the previously
// stashed selection identified by id, preserving its in-flight upload attempts,
// completion receipts, and preview bitmaps. Superseded live uploads are
// canceled and superseded owned thumbnails are released.
func (s *State) RestoreSelection(id uint64) bool {
	if s == nil || s.closed || id == 0 {
		return false
	}
	st, ok := s.stashed[id]
	if !ok {
		return false
	}
	delete(s.stashed, id)
	s.cancelPreparation()
	s.thumbnails.retire(nil)
	s.cancelAllUploads()
	s.items = st.items
	s.thumbnails = st.thumbnails
	s.cancels = st.cancels
	if s.cancels == nil {
		s.cancels = make(map[string]func())
	}
	s.epoch = st.epoch
	if s.nextEpoch < st.epoch {
		s.nextEpoch = st.epoch
	}
	s.itemsGen++
	s.errText = ""
	s.pendingFocusID = ""
	s.pendingFocusPrompt = false
	s.notifyChange()
	return true
}

// DiscardSelection cancels any in-flight uploads and releases owned preview
// bitmaps belonging to the stashed selection id.
func (s *State) DiscardSelection(id uint64) {
	if s == nil || id == 0 {
		return
	}
	st, ok := s.stashed[id]
	if !ok {
		return
	}
	delete(s.stashed, id)
	st.thumbnails.retire(nil)
	cancelUploadMap(st.cancels)
}

// StashedLen returns the number of items held by stashed selection id, or 0
// when id is unknown.
func (s *State) StashedLen(id uint64) int {
	if s == nil || id == 0 {
		return 0
	}
	if st, ok := s.stashed[id]; ok {
		return len(st.items)
	}
	return 0
}

// StashedHasItem reports whether stashed selection id contains an item with
// itemID.
func (s *State) StashedHasItem(id uint64, itemID string) bool {
	if s == nil || id == 0 || itemID == "" {
		return false
	}
	st, ok := s.stashed[id]
	if !ok {
		return false
	}
	for i := range st.items {
		if st.items[i].ID == itemID {
			return true
		}
	}
	return false
}

// HasItem reports whether the live selection contains an item with itemID.
func (s *State) HasItem(itemID string) bool {
	if s == nil || itemID == "" {
		return false
	}
	return s.indexOf(itemID) >= 0
}

func (s *State) discardAllStashed() {
	if len(s.stashed) == 0 {
		return
	}
	all := make([]*stashedSelection, 0, len(s.stashed))
	for id, st := range s.stashed {
		delete(s.stashed, id)
		all = append(all, st)
	}
	s.stashed = nil
	for _, st := range all {
		st.thumbnails.retire(nil)
		cancelUploadMap(st.cancels)
	}
}

func cancelUploadMap(cancels map[string]func()) {
	if len(cancels) == 0 {
		return
	}
	pending := make([]func(), 0, len(cancels))
	for id, fn := range cancels {
		delete(cancels, id)
		if fn != nil {
			pending = append(pending, fn)
		}
	}
	for _, fn := range pending {
		fn()
	}
}

func (a UploadAttempt) activeTarget() (item *Item, cancels map[string]func(), live bool) {
	s := a.state
	if s == nil || s.closed {
		return nil, nil, false
	}
	if s.epoch == a.epoch {
		if idx := s.indexOf(a.itemID); idx >= 0 {
			it := &s.items[idx]
			if it.attemptSeq == a.seq && it.Status == StatusUploading {
				return it, s.cancels, true
			}
		}
		return nil, nil, false
	}
	for _, st := range s.stashed {
		if st.epoch != a.epoch {
			continue
		}
		for i := range st.items {
			if st.items[i].ID == a.itemID {
				it := &st.items[i]
				if it.attemptSeq == a.seq && it.Status == StatusUploading {
					return it, st.cancels, false
				}
				return nil, nil, false
			}
		}
		return nil, nil, false
	}
	return nil, nil, false
}

// ensure ui import is used when referencing thumbnailSelection (indirect)
var _ *ui.Bitmap
