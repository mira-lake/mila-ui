package dropzone_test

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"io"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
	"weak"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/dropzone"
)

const countedImage = "dropzone-counted-preview"

var (
	registerCountedImage sync.Once
	previewDecodes       atomic.Int64
	previewColor         = color.RGBA{R: 31, G: 85, B: 203, A: 255}
)

func countedPreviewData() []byte {
	registerCountedImage.Do(func() {
		image.RegisterFormat("dropzone-preview", countedImage, func(io.Reader) (image.Image, error) {
			previewDecodes.Add(1)
			img := image.NewRGBA(image.Rect(0, 0, 24, 24))
			draw.Draw(img, img.Bounds(), image.NewUniform(previewColor), image.Point{}, draw.Src)
			return img, nil
		}, func(io.Reader) (image.Config, error) {
			return image.Config{ColorModel: color.RGBAModel, Width: 24, Height: 24}, nil
		})
	})
	return []byte(countedImage)
}

func checkPreviewRedraw(t *testing.T, bmp *ui.Bitmap, wantDecodes int64) {
	t.Helper()
	before := previewDecodes.Load()
	checkThumbnailColor(t, bmp, previewColor)
	if got := previewDecodes.Load() - before; got != wantDecodes {
		t.Errorf("redrawing preview decoded it %d times, want %d", got, wantDecodes)
	}
}

func TestDiscardKeepsPreviewSharedWithLiveAndStashedRows(t *testing.T) {
	s := dropzone.NewState()
	defer s.Close()
	path := writeTempFile(t, t.TempDir(), "cover.png", countedPreviewData())
	items := s.AddPaths([]string{path})
	if len(items) != 1 || items[0].Thumbnail == nil {
		t.Fatal("missing owned preview")
	}
	item := items[0]
	owner := s.StashSelection()
	s.Replace([]dropzone.Item{item})
	borrower := s.StashSelection()
	s.Replace([]dropzone.Item{item})
	s.DiscardSelection(owner)
	checkPreviewRedraw(t, item.Thumbnail, 0)
	s.Clear()
	checkPreviewRedraw(t, item.Thumbnail, 0)
	if !s.RestoreSelection(borrower) || s.OwnedThumbnailCount() != 1 {
		t.Fatal("restored row lost preview ownership")
	}
	s.Close()
	checkPreviewRedraw(t, item.Thumbnail, 1)
}

func candidateWithDecoder(t *testing.T, callback func()) dropzone.Candidate {
	t.Helper()
	signature := t.TempDir()
	run := sync.OnceFunc(callback)
	image.RegisterFormat("dropzone-callback", signature, nil, func(io.Reader) (image.Config, error) {
		run()
		return image.Config{}, image.ErrFormat
	})
	return dropzone.Candidate{Name: "next.png", Data: []byte(signature)}
}

func TestCallerThumbnailLifetime(t *testing.T) {
	file := solidPNG(t, 24, color.RGBA{R: 211, A: 255})
	path := writeTempFile(t, t.TempDir(), "photo.png", file)
	for _, source := range []string{"raw", "prepared PNG", "prepared path"} {
		for _, action := range []string{"remove", "clear", "close", "closed", "type", "count", "size", "read error", "duplicate"} {
			if action == "duplicate" && source != "prepared path" {
				continue
			}
			t.Run(source+"/"+action, func(t *testing.T) {
				cand := dropzone.Candidate{Name: "photo.png", Data: bytes.Clone(file)}
				switch source {
				case "prepared PNG":
					var ok bool
					cand, ok = dropzone.PreparePNGBytes(cand.Name, file, "en")
					if !ok || cand.Thumbnail == nil {
						t.Fatal("PNG preparation did not produce a preview")
					}
				case "prepared path":
					cand = dropzone.PreparePaths([]string{path}, "en")[0]
					if cand.Thumbnail == nil {
						t.Fatal("file preparation did not produce a preview")
					}
				}
				host, err := ui.DecodeBitmap(countedPreviewData())
				if err != nil {
					t.Fatal(err)
				}
				defer host.ReleasePixels()
				cand.Thumbnail = host
				checkPreviewRedraw(t, host, 0)

				s := dropzone.NewState()
				defer s.Close()
				switch action {
				case "closed":
					s.Close()
				case "type":
					s.Configure(dropzone.Rules{Accept: ".pdf"})
				case "count":
					s.Configure(dropzone.Rules{MaxFiles: 1})
					s.AddCandidates([]dropzone.Candidate{{Name: "first.txt"}})
				case "duplicate":
					first := cand
					first.Thumbnail = nil
					s.AddCandidates([]dropzone.Candidate{first})
				case "size":
					s.Configure(dropzone.Rules{MaxSize: 1})
				case "read error":
					cand.ReadError = "Unreadable file"
				}

				batch := []dropzone.Candidate{cand}
				items := s.AddCandidates(batch)
				if batch[0].Thumbnail != host || s.OwnedThumbnailCount() != 0 {
					t.Errorf("host preview retained in batch = %t, managed count = %d", batch[0].Thumbnail == host, s.OwnedThumbnailCount())
				}
				checkPreviewRedraw(t, host, 0)
				switch action {
				case "closed", "count", "type", "duplicate":
					if len(items) != 0 {
						t.Fatal("unexpected admission")
					}
				default:
					if len(items) != 1 || items[0].Thumbnail != host {
						t.Fatal("row did not use the supplied preview")
					}
					if (items[0].Status == dropzone.StatusFailed) != (action == "size" || action == "read error") {
						t.Fatalf("unexpected row status %v", items[0].Status)
					}
					clear(cand.Data)
					data, ok := s.ItemData(items[0].ID)
					if source == "prepared path" {
						if ok || items[0].Path != path {
							t.Fatal("lost the file path or retained unexpected file bytes")
						}
					} else if !ok || !bytes.Equal(data, file) {
						t.Fatal("stored file bytes changed with the public candidate")
					}
					switch action {
					case "remove", "size", "read error":
						if !s.Remove(items[0].ID) {
							t.Fatal("could not remove the file row")
						}
					case "clear":
						s.Clear()
					case "close":
						s.Close()
					}
					checkPreviewRedraw(t, host, 0)
				}
			})
		}
	}
}

func TestPreparedThumbnailCopiesShareDelivery(t *testing.T) {
	path := writeTempFile(t, t.TempDir(), "photo.png", countedPreviewData())
	prepared := dropzone.PreparePaths([]string{path}, "en")[0]
	original := prepared.Thumbnail
	checkPreviewRedraw(t, original, 0)
	s := dropzone.NewState()
	defer s.Close()

	// The first row borrows the original before any copy delivers it as a prepared thumbnail.
	first := s.AddCandidates([]dropzone.Candidate{{Name: "first.png", Thumbnail: original}})[0]
	empty := prepared
	empty.Thumbnail = nil
	empty.Path = ""
	custom := empty
	custom.Thumbnail = ui.NewBitmap(image.NewGray(image.Rect(0, 0, 24, 24)))
	items := s.AddCandidates([]dropzone.Candidate{custom, empty})
	if len(items) != 2 || items[0].Thumbnail != custom.Thumbnail || items[1].Thumbnail != nil || s.OwnedThumbnailCount() != 0 {
		t.Fatal("copies did not preserve the replacement and the empty preview")
	}
	checkPreviewRedraw(t, original, 0)

	owned := s.AddCandidates([]dropzone.Candidate{prepared})[0]
	if owned.Thumbnail != original || s.OwnedThumbnailCount() != 1 {
		t.Fatal("the original prepared preview was not transferred")
	}
	if items := s.AddCandidates([]dropzone.Candidate{prepared}); len(items) != 0 {
		t.Fatal("duplicate file path accepted")
	}
	closed := dropzone.NewState()
	closed.Close()
	closed.AddCandidates([]dropzone.Candidate{prepared})
	checkPreviewRedraw(t, original, 0)
	if !s.Remove(owned.ID) || s.OwnedThumbnailCount() != 1 {
		t.Fatal("the first row still uses the transferred preview")
	}
	checkPreviewRedraw(t, original, 0)
	if !s.Remove(first.ID) || s.OwnedThumbnailCount() != 0 {
		t.Fatal("the last row did not release the transferred preview")
	}
	checkPreviewRedraw(t, original, 1)
}

func TestClearedPreparedThumbnailOnSizeFailure(t *testing.T) {
	data := solidPNG(t, 24, previewColor)
	png, ok := dropzone.PreparePNGBytes("photo.png", data, "en")
	if !ok {
		t.Fatal("PNG preparation failed")
	}
	path := writeTempFile(t, t.TempDir(), "photo.png", data)
	for _, cand := range []dropzone.Candidate{png, dropzone.PreparePaths([]string{path}, "en")[0]} {
		if cand.Thumbnail == nil {
			t.Fatal("missing prepared preview")
		}
		cand.Thumbnail = nil
		s := dropzone.NewState()
		s.Configure(dropzone.Rules{MaxSize: 1})
		items := s.AddCandidates([]dropzone.Candidate{cand})
		if len(items) != 1 || items[0].Status != dropzone.StatusFailed || items[0].Thumbnail != nil || s.OwnedThumbnailCount() != 0 {
			t.Fatal("the size failure row retained a cleared preview")
		}
		s.Close()
	}
}

func TestRejectedPreparedThumbnailReleasesPixels(t *testing.T) {
	path := writeTempFile(t, t.TempDir(), "photo.png", countedPreviewData())
	cand := dropzone.PreparePaths([]string{path}, "en")[0]
	checkPreviewRedraw(t, cand.Thumbnail, 0)
	s := dropzone.NewState()
	defer s.Close()
	s.Configure(dropzone.Rules{Accept: ".pdf"})
	if added := s.AddCandidates([]dropzone.Candidate{cand}); len(added) != 0 {
		t.Fatal("unexpected admission")
	}
	checkPreviewRedraw(t, cand.Thumbnail, 1)
}

func TestRefusedOriginalTransfersToItsLiveRows(t *testing.T) {
	path := writeTempFile(t, t.TempDir(), "photo.png", countedPreviewData())
	for _, last := range []string{"remove", "clear", "replace", "close"} {
		t.Run(last, func(t *testing.T) {
			prepared := dropzone.PreparePaths([]string{path}, "en")[0]
			borrow := dropzone.Candidate{Name: "borrowed.png", Thumbnail: prepared.Thumbnail}
			s := dropzone.NewState()
			defer s.Close()
			rows := s.AddCandidates([]dropzone.Candidate{borrow, borrow})
			s.Configure(dropzone.Rules{Accept: ".pdf"})
			if got := s.AddCandidates([]dropzone.Candidate{prepared}); len(got) != 0 {
				t.Fatal("unexpected admission")
			}
			if got := s.OwnedThumbnailCount(); got != 1 {
				t.Errorf("managed thumbnails while borrowed rows remain = %d, want 1", got)
			}
			checkPreviewRedraw(t, prepared.Thumbnail, 0)
			s.Remove(rows[0].ID)
			checkPreviewRedraw(t, prepared.Thumbnail, 0)
			switch last {
			case "remove":
				s.Remove(rows[1].ID)
			case "clear":
				s.Clear()
			case "replace":
				s.Replace([]dropzone.Item{{Name: "next.txt"}})
			case "close":
				s.Close()
			}
			if s.OwnedThumbnailCount() != 0 {
				t.Fatal("the last row retained ownership")
			}
			checkPreviewRedraw(t, prepared.Thumbnail, 1)
		})
	}
}

func TestDecoderCanChangePreviouslyOfferedCandidate(t *testing.T) {
	path := writeTempFile(t, t.TempDir(), "photo.png", countedPreviewData())
	prepared := dropzone.PreparePaths([]string{path}, "en")[0]
	custom := prepared
	custom.Thumbnail = ui.NewBitmap(image.NewGray(image.Rect(0, 0, 24, 24)))
	batch := []dropzone.Candidate{custom}
	batch = append(batch, candidateWithDecoder(t, func() { batch[0] = prepared }))
	s := dropzone.NewState()
	defer s.Close()
	items := s.AddCandidates(batch)
	if len(items) != 2 || items[0].Thumbnail != custom.Thumbnail || s.OwnedThumbnailCount() != 0 {
		t.Fatal("lost the originally offered preview")
	}
	if batch[0].Thumbnail != prepared.Thumbnail {
		t.Fatal("the decoder did not restore the caller's original candidate")
	}
	checkPreviewRedraw(t, prepared.Thumbnail, 0)
}

func TestThumbnailDeliveryDuringDecoderCallback(t *testing.T) {
	path := writeTempFile(t, t.TempDir(), "photo.png", countedPreviewData())
	for _, action := range []string{"clear", "close", "close during restore", "restore borrowed row"} {
		t.Run(action, func(t *testing.T) {
			prepared := dropzone.PreparePaths([]string{path}, "en")[0]
			s := dropzone.NewState()
			defer s.Close()
			switch action {
			case "clear":
				s.AddCandidates([]dropzone.Candidate{prepared, candidateWithDecoder(t, s.Clear)})
			case "close":
				items := s.AddCandidates([]dropzone.Candidate{prepared, candidateWithDecoder(t, s.Close)})
				if len(items) != 0 {
					t.Fatal("delivery returned rows after the decoder closed the selection")
				}
			case "close during restore":
				s.AddCandidates([]dropzone.Candidate{prepared})
				trigger := candidateWithDecoder(t, s.Close)
				s.Replace([]dropzone.Item{{Name: trigger.Name, Data: trigger.Data}, {Name: "tail.png", Thumbnail: prepared.Thumbnail}})
			case "restore borrowed row":
				s.AddCandidates([]dropzone.Candidate{prepared})
				trigger := candidateWithDecoder(t, func() {
					s.AddCandidates([]dropzone.Candidate{{Name: "borrowed.png", Thumbnail: prepared.Thumbnail}})
				})
				s.Replace([]dropzone.Item{{Name: trigger.Name, Data: trigger.Data}})
			}
			if action == "close" || action == "close during restore" {
				if s.Len() != 0 || s.OwnedThumbnailCount() != 0 {
					t.Fatal("the closed selection retained rows or previews")
				}
				checkPreviewRedraw(t, prepared.Thumbnail, 1)
				return
			}
			if s.Len() != 2 || s.Summaries()[0].Thumbnail != prepared.Thumbnail || s.OwnedThumbnailCount() != 1 {
				t.Fatal("the surviving row lost its prepared preview")
			}
			checkPreviewRedraw(t, prepared.Thumbnail, 0)
			s.Clear()
			checkPreviewRedraw(t, prepared.Thumbnail, 1)
		})
	}
}

func TestPreparedCopiesRetainPixelsAcrossSelections(t *testing.T) {
	path := writeTempFile(t, t.TempDir(), "photo.png", countedPreviewData())
	prepared := dropzone.PreparePaths([]string{path}, "en")[0]
	rejected := prepared
	rejected.Name, rejected.MIMEType = "photo.txt", "text/plain"
	a, b := dropzone.NewState(), dropzone.NewState()
	defer a.Close()
	defer b.Close()
	var work sync.WaitGroup
	for _, s := range []*dropzone.State{a, b} {
		s.Configure(dropzone.Rules{Accept: ".png"})
		work.Go(func() {
			s.AddCandidates([]dropzone.Candidate{rejected, prepared})
		})
	}
	work.Wait()
	for _, s := range []*dropzone.State{a, b} {
		if s.Len() != 1 || s.Summaries()[0].Thumbnail != prepared.Thumbnail || s.OwnedThumbnailCount() != 1 {
			t.Fatal("expected only the accepted copy to retain the original")
		}
	}
	checkPreviewRedraw(t, prepared.Thumbnail, 0)
	a.Close()
	checkPreviewRedraw(t, prepared.Thumbnail, 0)
	b.Clear()
	checkPreviewRedraw(t, prepared.Thumbnail, 1)
}

func TestReplacedPreviewRetention(t *testing.T) {
	for _, action := range []string{"accept", "reject", "closed"} {
		t.Run(action, func(t *testing.T) {
			file := solidPNG(t, 1024, color.RGBA{G: 174, A: 255})
			size := int64(len(file))
			cand, ok := dropzone.PreparePNGBytes("photo.png", file, "en")
			if !ok || cand.Thumbnail == nil {
				t.Fatal("PNG preparation did not produce a preview")
			}
			original := weak.Make(cand.Thumbnail)
			host := ui.NewBitmap(image.NewGray(image.Rect(0, 0, 24, 24)))
			cand.Thumbnail = host
			batch := []dropzone.Candidate{cand}
			s := dropzone.NewState()
			defer s.Close()
			switch action {
			case "reject":
				s.Configure(dropzone.Rules{Accept: ".pdf"})
			case "closed":
				s.Close()
			}
			s.AddCandidates(batch)
			s.Clear()

			// Keep both copies for their metadata after dropping the public file data.
			cand.Data, batch[0].Data = nil, nil
			before := attachmentLiveHeap(s)
			if original.Value() != nil {
				t.Error("a candidate with a replacement preview still holds the original bitmap")
			}
			if cand.Thumbnail != host || batch[0].Thumbnail != host {
				t.Fatal("lost a caller-supplied preview")
			}
			runtime.KeepAlive(cand)
			clear(batch)
			delta := before - attachmentLiveHeap(s)
			runtime.KeepAlive(batch)
			t.Logf("metadata retained %d bytes for a %d-byte PNG", delta, size)
			if delta > size/2 {
				t.Fatalf("candidate metadata retained %d bytes for a %d-byte PNG", delta, size)
			}
		})
	}
}
