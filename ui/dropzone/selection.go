package dropzone

import (
	"bytes"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"
)

const autoIDPrefix = "dz-"

func (s *State) setNormalizedItems(incoming []Item) {
	previousThumbs := s.ownedThumbs
	s.ownedThumbs = nil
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
		item.ID = strings.TrimSpace(item.ID)
		if item.ID == "" || claimed[item.ID] {
			item.ID = s.allocateID(occupied)
		}
		claimed[item.ID] = true
		s.appendRestoredItem(item, previousThumbs)
	}
	for bmp := range previousThumbs {
		if s.ownedThumbs[bmp] == 0 {
			bmp.ReleasePixels()
		}
	}
}

func (s *State) appendRestoredItem(item Item, previousThumbs map[*ui.Bitmap]int) {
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
	if item.Thumbnail == nil && decodableBitmapExtension(item.Name, item.MIMEType) {
		if bmp := decodeCandidateBytes(item.Path, item.Data); bmp != nil {
			item.Thumbnail = bmp
			s.retainThumbnail(bmp)
		}
	} else if previousThumbs[item.Thumbnail] > 0 {
		s.retainThumbnail(item.Thumbnail)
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
		if _, pending := s.cancels[id]; !pending && !occupied(id) {
			return id
		}
	}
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
