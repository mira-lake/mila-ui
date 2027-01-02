package dropzone

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/dropzonecore"
	"github.com/mira-lake/mila-ui/ui/prop"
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

func encodeSolidTestPNG(t *testing.T, side int, fill color.RGBA) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, side, side))
	for y := range side {
		for x := range side {
			img.SetRGBA(x, y, fill)
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func availableBudgetSlots() int {
	var leases []*preparationLease
	for range maxPreparationJobs {
		l := admitPreparation(1)
		if l == nil {
			break
		}
		leases = append(leases, l)
	}
	for _, l := range leases {
		l.Release()
	}
	return len(leases)
}

func TestHeadlessHistoryPreviewDoesNotPanicOrLeakBudget(t *testing.T) {
	ui.TakeTurn(t)
	raw := encodeSolidTestPNG(t, 8, color.RGBA{R: 220, G: 30, B: 30, A: 255})
	s := NewState()
	defer func() {
		s.Close()
		s.FlushAsync()
	}()
	s.Replace([]Item{{ID: "img-1", Name: "photo.png", Data: raw}})
	item, ok := s.core.HistoryItem("img-1")
	if !ok {
		t.Fatal("failed to capture history item")
	}
	s.Remove("img-1")

	slotsBefore := availableBudgetSlots()
	if slotsBefore != maxPreparationJobs {
		t.Fatalf("expected all %d budget slots free before test, got %d", maxPreparationJobs, slotsBefore)
	}

	var panicked any
	func() {
		defer func() { panicked = recover() }()
		if publish := s.applyHistoryItems(nil, nil, []dropzonecore.HistoryItem{item}); publish != nil {
			publish()
		}
	}()
	if panicked != nil {
		slotsAfter := availableBudgetSlots()
		t.Fatalf("headless applyHistoryItems panicked (%v); budget slots %d -> %d", panicked, slotsBefore, slotsAfter)
	}

	if !s.FlushAsync() {
		t.Fatal("expected FlushAsync to apply headless history preview")
	}
	if s.OwnedThumbnailCount() != 1 {
		t.Fatalf("expected decoded history thumbnail to be retained, got %d", s.OwnedThumbnailCount())
	}
	if slotsAfter := availableBudgetSlots(); slotsAfter != maxPreparationJobs {
		t.Fatalf("budget slots leaked: got %d want %d", slotsAfter, maxPreparationJobs)
	}
}

func TestHistoryPreviewRefreshesMountedRowThumbnail(t *testing.T) {
	ui.TakeTurn(t)
	red := color.RGBA{R: 230, G: 20, B: 20, A: 255}
	raw := encodeSolidTestPNG(t, 24, red)

	s := NewState()
	defer func() {
		s.Close()
		s.FlushAsync()
	}()
	s.Replace([]Item{{ID: "img-row", Name: "cover.png", Data: raw}})
	item, ok := s.core.HistoryItem("img-row")
	if !ok {
		t.Fatal("failed to capture history item")
	}
	s.Remove("img-row")

	// Hold all preparation worker slots so the mounted row renders first without a preview.
	held := 0
	for range cap(prepareWorkerSem) {
		prepareWorkerSem <- struct{}{}
		held++
	}
	releaseWorkers := func() {
		for held > 0 {
			<-prepareWorkerSem
			held--
		}
	}
	defer releaseWorkers()

	var ctx *ui.Context
	tt := ui.NewTester(func() {
		ctx = ui.Current()
		ctx.DisableAnimations()
		View(s, Options{Label: prop.Str("Attachments")})
	}, 480, 320)
	defer tt.Close()
	tt.SetLocale("en")
	tt.Frame()

	ctx.Post(func() {
		if publish := s.applyHistoryItems(nil, nil, []dropzonecore.HistoryItem{item}); publish != nil {
			publish()
		}
	})
	tt.Frame()

	countRed := func() int {
		img := tt.Image()
		b := img.Bounds()
		n := 0
		for y := b.Min.Y; y < b.Max.Y; y++ {
			for x := b.Min.X; x < b.Max.X; x++ {
				px := img.RGBAAt(x, y)
				if px.R > 190 && px.G < 60 && px.B < 60 {
					n++
				}
			}
		}
		return n
	}
	if before := countRed(); before != 0 {
		t.Fatalf("expected 0 red thumbnail pixels before preview decode, got %d", before)
	}

	releaseWorkers()
	if !s.FlushAsync() {
		t.Fatal("expected FlushAsync to apply decoded history preview")
	}
	tt.Frame()

	if after := countRed(); after < 100 {
		t.Fatalf("mounted dropzone row did not refresh thumbnail after applyHistoryPreview: red pixels=%d", after)
	}
}
