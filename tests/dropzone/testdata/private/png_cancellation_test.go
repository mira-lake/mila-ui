package dropzone

import (
	"bytes"
	"image"
	"image/png"
	"testing"
)

func TestCanceledPNGReleasesAdmissionBeforeDrain(t *testing.T) {
	st := NewState()
	defer st.Close()
	// Keep both decoders occupied so only Done can wake this batch.
	for range cap(prepareWorkerSem) {
		prepareWorkerSem <- struct{}{}
		defer func() { <-prepareWorkerSem }()
	}
	done := make(chan struct{})
	if !st.EnqueuePNGBytes(nil, "", []byte("queued"), BatchOptions{Done: done}) {
		t.Fatal("queue refused PNG")
	}
	close(done)
	st.asyncMu.Lock()
	for st.asyncInFlight != 0 {
		st.condLocked().Wait()
	}
	st.asyncMu.Unlock()
	lease := admitPreparation(maxPreparationBytes)
	if lease == nil {
		t.Fatal("canceled PNG still occupies the preparation budget before drain")
	}
	lease.Release()
	if st.PendingAsync() || st.DrainAsync() || st.Error() != "" {
		t.Fatal("canceled PNG still awaiting delivery")
	}
}

func TestCanceledPNGSkipsPreviewAndScanlines(t *testing.T) {
	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewGray(image.Rect(0, 0, 256, 256))); err != nil {
		t.Fatal(err)
	}
	data := buf.Bytes()
	cfg, err := png.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	chunks := pngImageData(data)
	if !validPNGScanlines(chunks, cfg, data, nil, nil) {
		t.Fatal("invalid scanline fixture")
	}
	done := make(chan struct{})
	close(done)
	if bmp, err := previewBitmap(data, cfg, nil, done); bmp != nil || err != nil {
		t.Fatal("canceled preview entered the bitmap decoder")
	}
	if validPNGScanlines(chunks, cfg, data, nil, done) {
		t.Fatal("scanline validation ignored cancellation")
	}
}
