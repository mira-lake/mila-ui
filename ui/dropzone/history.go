package dropzone

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/dropzonecore"
)

func init() {
	dropzonecore.CaptureHistoryItem = func(source any, id string) (dropzonecore.HistoryItem, bool) {
		return source.(*State).core.HistoryItem(id)
	}
	dropzonecore.RestoreHistoryItems = func(source any, items []dropzonecore.HistoryItem) {
		source.(*State).restoreHistoryItems(items)
	}
}

func (s *State) restoreHistoryItems(items []dropzonecore.HistoryItem) {
	if s.core.Closed() {
		return
	}
	epoch := s.core.Epoch()
	admission := s.batchAdmitter()
	var retry []string
	changed := false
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
			e.Status, e.Progress, e.Retryable = dropzonecore.StatusFailed, 0, true
			e.ErrorKey = "dropzoneFailedDefault"
			e.Error = s.msg(e.ErrorKey, nil)
			if s.rules.OnUpload != nil {
				retry = append(retry, e.ID)
			}
		}
		s.core.InsertHistoryItem(item)
		changed = true
		if item.Preview || e.Category == dropzonecore.CategoryImage {
			s.prepareHistoryPreview(*e)
		}
	}
	if !changed {
		return
	}
	s.bump()
	for _, id := range retry {
		if s.core.Epoch() != epoch || s.core.Closed() {
			return
		}
		if _, ok := s.core.CanRetry(id); ok && s.rules.OnUpload != nil {
			s.beginUpload(epoch, id, s.rules.OnUpload, false)
		}
	}
	if s.core.Epoch() == epoch && !s.core.Closed() {
		s.notifyChange()
	}
}

// The previous selection may already have released the preview pixels.
func (s *State) prepareHistoryPreview(e dropzonecore.Entry) {
	if len(e.Data) == 0 && e.Path == "" {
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

func (s *State) applyHistoryPreview(batch *asyncPreparedBatch) {
	if len(batch.candidates) == 0 {
		return
	}
	c := batch.candidates[0]
	for i := range s.core.LiveItems() {
		e := &s.core.LiveItems()[i]
		if e.ID == batch.previewID && e.Preview == nil {
			e.Preview = c.Thumbnail
			s.thumbs.retain(c.Thumbnail)
			s.adoptThumbnail(c.Thumbnail, c.prepared)
			s.bump()
			return
		}
	}
}
