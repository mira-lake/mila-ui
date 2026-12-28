package dropzone_test

import (
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"hash/crc32"
	"runtime"
	"testing"

	"github.com/mira-lake/mila-ui/ui/dropzone"
)

func pngChunk(tag string, payload []byte) []byte {
	out := binary.BigEndian.AppendUint32(nil, uint32(len(payload)))
	out = append(out, tag...)
	out = append(out, payload...)
	return binary.BigEndian.AppendUint32(out, crc32.ChecksumIEEE(out[4:]))
}

// Encode constant grayscale rows without allocating a source image.
func grayPNG(t *testing.T, w, h int, interlace bool, rows int, filter byte) []byte {
	t.Helper()
	header := binary.BigEndian.AppendUint32(nil, uint32(w))
	header = binary.BigEndian.AppendUint32(header, uint32(h))
	header = append(header, 8, 0, 0, 0, 0)
	if interlace {
		header[12] = 1
	}
	var z bytes.Buffer
	writer := zlib.NewWriter(&z)
	data := make([]byte, w+1)
	data[0] = filter
	for range rows {
		if _, err := writer.Write(data); err != nil {
			t.Fatal(err)
		}
	}
	// Eight rows in the interlaced fixture occupy fifteen pass rows,
	// adding seven more filter bytes to the all-zero scanlines.
	if interlace {
		if _, err := writer.Write(make([]byte, 7)); err != nil {
			t.Fatal(err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	out := append([]byte("\x89PNG\r\n\x1a\n"), pngChunk("IHDR", header)...)
	out = append(out, pngChunk("IDAT", z.Bytes()[:1])...)
	out = append(out, pngChunk("IDAT", z.Bytes()[1:])...)
	return append(out, pngChunk("IEND", nil)...)
}

func TestLargePNGWithoutPreview(t *testing.T) {
	data := grayPNG(t, 5000, 4000, false, 4000, 0)
	cand, ok := dropzone.PreparePNGBytes("photo.png", data, "en")
	if !ok || cand.Thumbnail != nil || !bytes.Equal(cand.Data, data) {
		t.Error("lost prepared image")
	}
	st := dropzone.NewState()
	defer st.Close()
	if it, ok := st.AddPNGBytes("", data); !ok || it.Thumbnail != nil || !bytes.Equal(it.Data, data) {
		t.Error("lost immediate image")
	}
	if !st.EnqueuePNGBytes(nil, "", data, dropzone.BatchOptions{}) || !st.FlushAsync() || st.Len() != 2 || st.OwnedThumbnailCount() != 0 {
		t.Error("lost queued image")
	}
}

func TestUnpreviewedPNGIntegrity(t *testing.T) {
	valid := grayPNG(t, 5000, 2, false, 2, 0)
	if _, ok := dropzone.PreparePNGBytes("", grayPNG(t, 5000, 8, true, 8, 0), "en"); !ok {
		t.Error("rejected interlaced image")
	}
	badChecksum := bytes.Clone(valid)
	last := len(valid) - 12
	badChecksum[last-5] ^= 1
	binary.BigEndian.PutUint32(badChecksum[last-4:], crc32.ChecksumIEEE(badChecksum[50:last-4]))
	badCRC := bytes.Clone(valid)
	badCRC[len(valid)-13] ^= 1
	critical := append(bytes.Clone(valid[:33]), pngChunk("ABCD", nil)...)
	critical = append(critical, valid[33:]...)
	for name, data := range map[string][]byte{
		"critical": critical, "checksum": badChecksum, "crc": badCRC, "missing end": valid[:len(valid)-12],
		"short": grayPNG(t, 5000, 2, false, 1, 0), "extra": grayPNG(t, 5000, 2, false, 3, 0),
		"filter": grayPNG(t, 5000, 2, false, 2, 5),
	} {
		if _, ok := dropzone.PreparePNGBytes("", data, "en"); ok {
			t.Errorf("accepted %s", name)
		}
	}
}

func TestPNGWithoutPreviewAvoidsPixelAllocation(t *testing.T) {
	data := grayPNG(t, 4096, 4096, false, 4096, 0)
	for _, rules := range []dropzone.Rules{{}, {Accept: ".pdf"}, {MaxSize: 1}} {
		st := dropzone.NewState()
		st.Configure(rules)
		var before, after runtime.MemStats
		runtime.ReadMemStats(&before)
		if !st.EnqueuePNGBytes(nil, "", data, dropzone.BatchOptions{}) || !st.FlushAsync() {
			t.Fatal("queue failed")
		}
		runtime.ReadMemStats(&after)
		n := after.TotalAlloc - before.TotalAlloc
		t.Logf("accept=%q maxSize=%d allocated %d bytes", rules.Accept, rules.MaxSize, n)
		if n >= 8<<20 || st.OwnedThumbnailCount() != 0 {
			t.Error("allocated a full image without a preview")
		}
		if rules.Accept != "" {
			if st.Len() != 0 || st.Error() == "" {
				t.Error("missing type refusal")
			}
		} else if st.Len() != 1 || (rules.MaxSize > 0 && st.Items()[0].Status != dropzone.StatusFailed) {
			t.Error("wrong selection")
		}
		st.Close()
	}
}
