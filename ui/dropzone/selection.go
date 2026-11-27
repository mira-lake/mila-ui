package dropzone

import (
	"bytes"
	"strconv"
	"strings"
)

const autoIDPrefix = "dz-"

func (s *State) setNormalizedItems(incoming []Item) {
	previousThumbs := s.thumbnails
	s.thumbnails = thumbnailSelection{}
	clear(s.items)
	s.items = s.items[:0]
	s.itemsGen++
	gen := s.itemsGen

	// Presence reserves an ID. Its value becomes true when a row claims it.
	claimed := make(map[string]bool, len(incoming))
	for i := range incoming {
		id := strings.TrimSpace(incoming[i].ID)
		if id != "" {
			claimed[id] = false
			if n, ok := parseAutoID(id); ok {
				s.nextID = max(s.nextID, n)
			}
		}
	}
	occupied := func(id string) bool {
		if _, reserved := claimed[id]; reserved {
			return true
		}
		// A host image decoder can change the live selection during restoration.
		return s.itemsGen != gen && s.hasItemID(id)
	}
	for _, item := range incoming {
		if s.closed {
			break
		}
		item.ID = strings.TrimSpace(item.ID)
		if item.ID == "" || claimed[item.ID] {
			item.ID = s.allocateID(occupied)
		}
		claimed[item.ID] = true
		s.appendRestoredItem(item, previousThumbs)
	}
	previousThumbs.retire(s)
}

func (s *State) appendRestoredItem(item Item, previousThumbs thumbnailSelection) {
	if item.MIMEType == "" {
		item.MIMEType = InferMIMEType(item.Name)
	}
	item.category = ClassifyFile(item.Name, item.MIMEType)
	item.Progress = clampPercent(item.Progress)
	if item.Status == StatusUploaded {
		item.Progress = 100
	}
	if len(item.Data) > 0 {
		item.Data = bytes.Clone(item.Data)
	}
	owner := previousThumbs.uses[item.Thumbnail].owner
	if item.Thumbnail == nil && decodableBitmapExtension(item.Name, item.MIMEType) {
		bmp := decodeCandidateBytes(item.Path, item.Data)
		if s.closed {
			if bmp != nil {
				bmp.ReleasePixels()
			}
			return
		}
		if bmp != nil {
			item.Thumbnail = bmp
			owner = &candidatePreparation{}
		}
	}
	s.thumbnails.retain(item.Thumbnail)
	if owner != nil {
		s.adoptThumbnail(item.Thumbnail, owner)
	}
	item.fresh = false
	s.items = append(s.items, item)
}

func (s *State) allocateID(occupied func(string) bool) string {
	var buf [len(autoIDPrefix) + 20]byte // A uint64 has at most 20 decimal digits.
	copy(buf[:], autoIDPrefix)
	for {
		s.nextID++
		id := string(strconv.AppendUint(buf[:len(autoIDPrefix)], s.nextID, 10))
		if !s.uploadIDReserved(id) && !occupied(id) {
			return id
		}
	}
}

func (s *State) uploadIDReserved(id string) bool {
	if _, ok := s.cancels[id]; ok {
		return true
	}
	for _, retiring := range s.retiring {
		if _, ok := retiring[id]; ok {
			return true
		}
	}
	return false
}

func (s *State) hasItemID(id string) bool {
	return s.indexOf(id) >= 0
}

func parseAutoID(id string) (uint64, bool) {
	rest, ok := strings.CutPrefix(id, autoIDPrefix)
	if !ok || rest == "" {
		return 0, false
	}
	n, err := strconv.ParseUint(rest, 10, 64)
	if err != nil {
		return 0, false
	}
	return n, true
}
