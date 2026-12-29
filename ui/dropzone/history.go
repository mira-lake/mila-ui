package dropzone

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/dropzonecore"
)

func init() {
	dropzonecore.SelectionInputRevision = func(source any) uint64 { return source.(*State).inputRevision }
	dropzonecore.PreparedFrom = func(source any, epoch uint64) bool {
		s := source.(*State)
		return s.preparationInput != 0 && s.preparationInput == s.inputRevision && s.preparationEpoch == epoch
	}
	dropzonecore.CaptureHistoryItem = func(source any, id string) (dropzonecore.HistoryItem, bool) {
		return source.(*State).core.HistoryItem(id)
	}
	dropzonecore.ApplyHistoryItems = func(source any, remove []string, items []dropzonecore.HistoryItem) func() {
		return source.(*State).applyHistoryItems(remove, items)
	}
}

// Detach before admission so a replacement can reuse the departing row's
// capacity. Leave all host callbacks until the draft has settled too.
func (s *State) applyHistoryItems(remove []string, items []dropzonecore.HistoryItem) func() {
	if s.core.Closed() {
		return nil
	}
	epoch := s.core.Epoch()
	onRemove, upload := s.rules.OnRemove, s.rules.OnUpload
	var removed []dropzonecore.Entry
	var cancels []func()
	for _, id := range remove {
		if e, cancel, ok := s.detachItem(id); ok {
			removed = append(removed, e)
			if cancel != nil {
				cancels = append(cancels, cancel)
			}
		}
	}
	admission := s.batchAdmitter()
	var retry []string
	changed := len(removed) > 0
	for _, item := range items {
		e := &item.Entry
		if s.core.HasItem(e.ID) || s.core.Len() >= admission.MaxFiles() {
			continue
		}
		input := Candidate{Name: e.Name, Path: e.Path, Size: e.Size, Data: e.Data, MIMEType: e.MIMEType, modNano: e.ModNano}
		info, decision := admission.Evaluate(input.validationInput())
		if decision != dropzonecore.AdmitOK || info.TooLarge || info.Unreadable {
			continue
		}
		if e.Status == dropzonecore.StatusUploading {
			e.Progress = 0
			if upload != nil {
				retry = append(retry, e.ID)
			} else {
				e.Status, e.Retryable = dropzonecore.StatusFailed, true
				e.ErrorKey = "dropzoneFailedDefault"
			}
		}
		s.translateRow(e)
		s.core.InsertHistoryItem(item)
		s.inputRevision++
		changed = true
		if item.Preview || e.Category == dropzonecore.CategoryImage {
			s.prepareHistoryPreview(*e)
		}
	}
	if !changed {
		return nil
	}
	s.bump()
	return func() {
		for _, cancel := range cancels {
			cancel()
		}
		if s.core.Epoch() == epoch && !s.core.Closed() {
			s.notifyChange()
		}
		if onRemove != nil {
			for _, e := range removed {
				onRemove(itemFromEntry(e.Clone()))
			}
		}
		for _, id := range retry {
			if s.core.Closed() || s.core.Epoch() != epoch {
				return
			}
			s.beginUpload(epoch, id, upload, false)
		}
	}
}

// The previous selection may already have released the preview pixels.
func (s *State) prepareHistoryPreview(e dropzonecore.Entry) {
	if len(e.Data) == 0 && e.Path == "" || len(e.Data) > maxThumbnailDecodeBytes || e.Size > maxThumbnailDecodeBytes || !decodableBitmapExtension(e.Name, e.MIMEType) {
		return
	}
	lease := admitPreparation(int64(len(e.Data)))
	if lease == nil {
		return
	}
	plan := pathPreparation{lease: lease}
	s.startPreparation(ui.Current(), lease, BatchOptions{}, e.ID, func() ([]Candidate, string) {
		var bmp *ui.Bitmap
		if len(e.Data) > 0 {
			bmp = plan.decodeBytes(e.Data)
		} else {
			bmp = plan.decodeFile(e.Path)
		}
		if bmp == nil {
			return nil, ""
		}
		return []Candidate{{Thumbnail: bmp, prepared: newCandidatePreparation(bmp, nil)}}, ""
	})
}

func (s *State) applyHistoryPreview(batch *asyncPreparedBatch) bool {
	if len(batch.candidates) == 0 {
		return false
	}
	c := batch.candidates[0]
	for i := range s.core.LiveItems() {
		e := &s.core.LiveItems()[i]
		if e.ID == batch.previewID && e.Preview == nil {
			e.Preview = c.Thumbnail
			s.thumbs.retain(c.Thumbnail)
			s.adoptThumbnail(c.Thumbnail, c.prepared)
			s.bump()
			return true
		}
	}
	return false
}
