package dropzone_test

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"runtime"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/dropzone"
)

func solidPNG(t *testing.T, side int, fill color.RGBA) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, side, side))
	draw.Draw(img, img.Bounds(), image.NewUniform(fill), image.Point{}, draw.Src)
	var buf bytes.Buffer
	enc := png.Encoder{CompressionLevel: png.NoCompression}
	if err := enc.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func checkThumbnailColor(t *testing.T, bmp *ui.Bitmap, want color.RGBA) {
	t.Helper()
	if bmp == nil {
		t.Fatal("missing thumbnail")
	}
	view := testkit.New(t, func() {
		ui.Image(bmp).Fit(ui.Cover).Style(s.Size(24, 24))
	}, testkit.WithSize(24, 24))
	if got := view.Image().RGBAAt(12, 12); got != want {
		t.Fatalf("painted thumbnail center = %v, want %v", got, want)
	}
}

func addMemoryPNG(t *testing.T, s *dropzone.State, source string, original, replacement []byte) dropzone.Item {
	t.Helper()
	input := bytes.Clone(original)
	var item dropzone.Item
	switch source {
	case "prepared":
		cand, ok := dropzone.PreparePNGBytes("image.png", input, "en")
		if !ok {
			t.Fatal("PNG preparation failed")
		}
		copy(input, replacement)
		if !bytes.Equal(cand.Data, original) {
			t.Fatal("preparation retained the input buffer as candidate data")
		}
		added := s.AddCandidates([]dropzone.Candidate{cand})
		if len(added) != 1 || cand.Thumbnail == nil || added[0].Thumbnail != cand.Thumbnail {
			t.Fatal("selection did not adopt the prepared bitmap")
		}
		item = added[0]
		copy(cand.Data, replacement)
	case "raw":
		added := s.AddCandidates([]dropzone.Candidate{{Name: "image.png", Data: input}})
		if len(added) != 1 {
			t.Fatal("raw PNG selection failed")
		}
		item = added[0]
	case "direct":
		var ok bool
		if item, ok = s.AddPNGBytes("image.png", input); !ok {
			t.Fatal("PNG selection failed")
		}
	case "queued":
		if !s.EnqueuePNGBytes(nil, "image.png", input, dropzone.BatchOptions{}) {
			t.Fatal("PNG preparation was not admitted")
		}
		copy(input, replacement)
		if !s.FlushAsync() || s.Len() != 1 {
			t.Fatal("PNG preparation was not applied")
		}
		item = s.Items()[0]
	}
	copy(input, replacement)
	return item
}

func TestPNGThumbnailAfterBufferReuse(t *testing.T) {
	red := color.RGBA{R: 211, G: 33, B: 45, A: 255}
	blue := color.RGBA{R: 31, G: 85, B: 203, A: 255}
	for _, side := range []int{24, 1024} {
		original, replacement := solidPNG(t, side, red), solidPNG(t, side, blue)
		if len(original) != len(replacement) {
			t.Fatal("expected equal-length PNG encodings")
		}
		for _, source := range []string{"prepared", "raw", "direct", "queued"} {
			t.Run(fmt.Sprintf("%dx%d/%s", side, side, source), func(t *testing.T) {
				s := dropzone.NewState()
				t.Cleanup(s.Close)
				var changes, uploads int
				s.Configure(dropzone.Rules{
					OnChange: func(items []dropzone.ItemSummary) {
						changes++
						if len(items) != 1 || !items[0].HasData {
							t.Fatal("missing PNG summary")
						}
						data, ok := s.ItemData(items[0].ID)
						if !ok || !bytes.Equal(data, original) {
							t.Fatal("change snapshot did not contain the original PNG")
						}
						copy(data, replacement)
					},
					OnUpload: func(item dropzone.Item, _ dropzone.UploadAttempt) func() {
						uploads++
						if !bytes.Equal(item.Data, original) {
							t.Fatal("upload snapshot did not contain the original PNG")
						}
						copy(item.Data, replacement)
						return nil
					},
				})

				item := addMemoryPNG(t, s, source, original, replacement)

				if changes != 1 || uploads != 1 || s.OwnedThumbnailCount() != 1 {
					t.Fatalf("changes=%d uploads=%d owned thumbnails=%d, want one each", changes, uploads, s.OwnedThumbnailCount())
				}
				if !bytes.Equal(item.Data, original) {
					t.Fatal("returned item did not contain the original PNG")
				}
				copy(item.Data, replacement)
				copy(s.Items()[0].Data, replacement)
				stored, ok := s.ItemData(item.ID)
				if !ok || !bytes.Equal(stored, original) {
					t.Fatal("stored file changed after the host reused its buffers")
				}
				copy(stored, replacement)
				bmp := s.Summaries()[0].Thumbnail
				checkThumbnailColor(t, bmp, red)
				bmp.ReleasePixels()
				checkThumbnailColor(t, bmp, red)
			})
		}
	}
}

func TestMixedBatchThumbnailOwnership(t *testing.T) {
	red := color.RGBA{R: 201, A: 255}
	blue := color.RGBA{B: 189, A: 255}
	input := solidPNG(t, 24, red)
	prepared, ok := dropzone.PreparePNGBytes("red.png", input, "en")
	if !ok {
		t.Fatal("PNG preparation failed")
	}
	host, err := ui.DecodeBitmap(solidPNG(t, 24, blue))
	if err != nil {
		t.Fatal(err)
	}
	defer host.ReleasePixels()
	s := dropzone.NewState()
	t.Cleanup(s.Close)
	s.Configure(dropzone.Rules{MaxFiles: 2})
	extra, ok := dropzone.PreparePNGBytes("extra.png", input, "en")
	if !ok {
		t.Fatal("extra PNG preparation failed")
	}
	items := s.AddCandidates([]dropzone.Candidate{
		prepared, {Name: "blue.png", Thumbnail: host}, extra,
	})
	if len(items) != 2 || items[0].Thumbnail != prepared.Thumbnail || items[1].Thumbnail != host ||
		s.OwnedThumbnailCount() != 1 || s.Error() == "" {
		t.Fatal("expected one transferred bitmap, one borrowed bitmap and a count refusal")
	}
	if !s.Remove(items[0].ID) || s.OwnedThumbnailCount() != 0 {
		t.Fatal("removing the prepared row retained its bitmap")
	}
	s.Clear()
	if s.Len() != 0 {
		t.Fatal("clear retained the borrowed row")
	}
	checkThumbnailColor(t, host, blue)
}

func TestPreparedPNGWithoutThumbnailKeepsSelectionDataPrivate(t *testing.T) {
	input := encodeSamplePNG(t, 4097, 2, color.RGBA{G: 183, A: 255})
	cand, ok := dropzone.PreparePNGBytes("wide.png", input, "en")
	if !ok || cand.Thumbnail != nil {
		t.Fatal("expected a file without a preview above the dimension limit")
	}
	s := dropzone.NewState()
	t.Cleanup(s.Close)
	items := s.AddCandidates([]dropzone.Candidate{cand})
	if len(items) != 1 || items[0].Thumbnail != nil || s.OwnedThumbnailCount() != 0 {
		t.Fatal("selection did not preserve the preview limit")
	}
	clear(cand.Data)
	stored, ok := s.ItemData(items[0].ID)
	if !ok || !bytes.Equal(stored, input) {
		t.Fatal("selection retained the public candidate's data")
	}
}

func TestPreparedPNGAcceptsUpdatedEncoding(t *testing.T) {
	fill := color.RGBA{B: 137, A: 255}
	cand, ok := dropzone.PreparePNGBytes("image.png", solidPNG(t, 24, fill), "en")
	if !ok {
		t.Fatal("PNG preparation failed")
	}
	compressed := encodeSamplePNG(t, 24, 24, fill)
	if bytes.Equal(compressed, cand.Data) {
		t.Fatal("expected two different encodings of the same pixels")
	}
	cand.Data = append(cand.Data[:0], compressed...)
	s := dropzone.NewState()
	t.Cleanup(s.Close)
	items := s.AddCandidates([]dropzone.Candidate{cand})
	if len(items) != 1 || items[0].Size != int64(len(compressed)) {
		t.Fatal("selection did not accept the updated encoding")
	}
	clear(cand.Data)
	stored, ok := s.ItemData(items[0].ID)
	if !ok || !bytes.Equal(stored, compressed) {
		t.Fatal("selection did not retain the accepted PNG encoding")
	}
}

func TestClosedStateDiscardsPreparedPNGSource(t *testing.T) {
	input := solidPNG(t, 1024, color.RGBA{G: 121, A: 255})
	size := int64(len(input))
	cand, ok := dropzone.PreparePNGBytes("capture.png", input, "en")
	if !ok || cand.Thumbnail == nil {
		t.Fatal("missing prepared PNG")
	}
	batch := []dropzone.Candidate{cand}
	s := dropzone.NewState()
	s.Close()
	if added := s.AddCandidates(batch); len(added) != 0 || batch[0].Thumbnail != nil {
		t.Fatal("closed state did not discard the prepared bitmap")
	}

	// The host drops its payload but keeps the rejected batch for its metadata.
	batch[0].Data = nil
	before := attachmentLiveHeap(s)
	clear(batch)
	retained := before - attachmentLiveHeap(s)
	runtime.KeepAlive(batch)
	if retained > size/2 {
		t.Fatalf("discarded preview retained %d bytes for a %d-byte PNG", retained, size)
	}
}
