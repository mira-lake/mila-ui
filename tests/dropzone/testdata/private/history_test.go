package dropzone

import (
	"bytes"
	"image"
	"image/png"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/dropzonecore"
)

func TestHistoryPreview(t *testing.T) {
	ui.TakeTurn(t)
	var data bytes.Buffer
	if err := png.Encode(&data, image.NewGray(image.Rect(0, 0, 4, 4))); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"image.svg", "large.png", "view.png"} {
		s := NewState()
		defer s.Close()
		raw := data.Bytes()
		if name == "large.png" {
			raw = make([]byte, maxThumbnailDecodeBytes+1)
		}
		s.Configure(Rules{MaxSize: 64 << 20})
		s.Replace([]Item{{ID: "a", Name: name, Data: raw}})
		item, _ := s.core.HistoryItem("a")
		s.Remove("a")
		tt := ui.NewTester(func() {
			if !s.HasItem("a") {
				if publish := s.applyHistoryItems(nil, nil, []dropzonecore.HistoryItem{item}); publish != nil {
					publish()
				}
				if !s.HasItem("a") {
					t.Errorf("rejected %s", name)
				}
				if name == "view.png" {
					if !s.FlushAsync() || s.OwnedThumbnailCount() != 1 {
						t.Error("decoded preview not reported")
					}
				} else if s.PendingAsync() {
					t.Errorf("unnecessary preview job for %s", name)
				}
			}
		}, 300, 200)
		tt.Frame()
		tt.Close()
	}
}

func TestHistoryUpload(t *testing.T) {
	s := NewState()
	defer s.Close()
	var events []string
	s.Configure(Rules{OnChange: func(items []ItemSummary) {
		if len(items) == 1 {
			if items[0].Status == StatusUploading {
				events = append(events, "start")
			} else {
				events = append(events, "result")
			}
		}
	}, OnUpload: func(_ Item, a UploadAttempt) func() { events = append(events, "upload"); a.Complete(); return nil }})
	it := dropzonecore.HistoryItem{Entry: dropzonecore.Entry{ID: "a", Name: "a.txt", Status: dropzonecore.StatusUploading}}
	if publish := s.applyHistoryItems(nil, nil, []dropzonecore.HistoryItem{it}); publish != nil {
		publish()
	}
	if len(events) != 3 || events[0] != "start" || events[1] != "upload" || events[2] != "result" {
		t.Fatalf("events %q", events)
	}
}
