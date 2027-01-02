package dropzonecore

import "slices"

// HistoryItem retains immutable selection data, never a live preview or upload.
type HistoryItem struct {
	Entry   Entry
	Index   int
	Preview bool
}

// Dropzone installs these operations to keep selection history internal.
var (
	// SelectionInputRevision excludes completion of previously admitted batches.
	SelectionInputRevision func(source any) uint64
	CaptureHistoryItem     func(source any, id string) (HistoryItem, bool)
	ApplyHistoryItems      func(source, owner any, remove []string, items []HistoryItem) func()
)

func (s *Store) HistoryItem(id string) (HistoryItem, bool) {
	i := s.indexOf(id)
	if i < 0 {
		return HistoryItem{}, false
	}
	e := s.items[i].Clone()
	hadPreview := e.Preview != nil
	e.Preview = nil
	e.Fresh = false
	return HistoryItem{Entry: e, Index: i, Preview: hadPreview}, true
}

func (s *Store) InsertHistoryItem(item HistoryItem) {
	if s == nil || s.closed {
		return
	}
	idx := min(max(item.Index, 0), len(s.items))
	s.items = slices.Insert(s.items, idx, item.Entry.Clone())
	s.positions = nil
	s.itemsGen++
}
