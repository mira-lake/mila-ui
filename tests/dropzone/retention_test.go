package dropzone_test

import (
	"fmt"
	"image/color"
	"runtime"
	"testing"

	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/dropzone"
)

const retainedPayloadSize = 2 << 20

//go:noinline
func retainedPayloadState() *dropzone.State {
	items := make([]dropzone.Item, 4)
	for i := range items {
		items[i] = dropzone.Item{ID: fmt.Sprint(i), Name: "payload.bin", Data: make([]byte, retainedPayloadSize), Size: retainedPayloadSize}
	}
	return dropzone.NewStateWithItems(items)
}

func attachmentLiveHeap(s *dropzone.State) int64 {
	runtime.GC()
	runtime.GC()
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	runtime.KeepAlive(s)
	return int64(m.HeapAlloc)
}

func TestSelectionReleasesRemovedPayloads(t *testing.T) {
	for _, op := range []string{"clear", "remove-last", "remove-first", "replace-small", "single-file"} {
		t.Run(op, func(t *testing.T) {
			s := retainedPayloadState()
			defer s.Close()
			want := int64(0)
			switch op {
			case "clear":
				s.Clear()
			case "remove-last", "remove-first":
				id := "3"
				if op == "remove-first" {
					id = "0"
				}
				if !s.Remove(id) {
					t.Fatal("remove rejected")
				}
				want = 3 * retainedPayloadSize
			case "replace-small":
				s.Replace([]dropzone.Item{{ID: "small", Name: "small.bin", Data: []byte{1}}})
			case "single-file":
				s.Configure(dropzone.Rules{SingleFile: true})
				s.AddCandidates([]dropzone.Candidate{{Name: "small.bin", Data: []byte{1}}})
			}
			after := attachmentLiveHeap(s)
			s.Close()
			closed := attachmentLiveHeap(s)
			retained := after - closed
			t.Logf("payload bytes retained before Close: %d; expected %d", retained, want)
			// A broad relative margin tolerates lazy localization/runtime setup;
			// every leaked payload is twice that margin. Measure live heap, not RSS
			// or cumulative allocation, while keeping the State alive through GC.
			if retained < want-(1<<20) || retained > want+(1<<20) {
				t.Fatalf("retained %d bytes; expected approximately %d", retained, want)
			}
		})
	}
}

func TestReplaceFromSnapshotPreservesCallerData(t *testing.T) {
	initial := []dropzone.Item{{ID: "first", Name: "first.bin", Data: []byte{1}}, {ID: "second", Name: "second.bin", Data: []byte{2}}}
	s := dropzone.NewStateWithItems(initial)
	defer s.Close()
	snapshot := s.Items()
	s.Replace(snapshot[:1])
	if s.Len() != 1 || s.Items()[0].Data[0] != 1 || initial[0].Data[0] != 1 || snapshot[1].Data[0] != 2 {
		t.Fatal("clearing retained slots corrupted caller input or the replacement")
	}
	snapshot[0].Data[0] = 9
	if s.Items()[0].Data[0] != 1 {
		t.Fatal("replacement retained caller-owned data")
	}
}

func TestRepeatedSnapshotReplacementRetainsManagedPreview(t *testing.T) {
	s := dropzone.NewState()
	defer s.Close()
	data := encodeSamplePNG(t, 2, 2, color.RGBA{R: 90, A: 255})
	item, ok := s.AddPNGBytes("cover.png", data)
	if !ok || item.Thumbnail == nil || s.OwnedThumbnailCount() != 1 {
		t.Fatal("PNG did not produce a managed preview")
	}
	for range 3 {
		snapshot := s.Items()
		snapshot[0].ID = "cover"
		s.Replace(snapshot)
		if s.Items()[0].Thumbnail != item.Thumbnail || s.OwnedThumbnailCount() != 1 {
			t.Fatal("replacing a snapshot lost ownership of the retained preview")
		}
	}
	snapshot := s.Items()
	s.Replace(append(snapshot, snapshot[0]))
	if !s.Remove("cover") || s.Len() != 1 || s.OwnedThumbnailCount() != 1 {
		t.Fatal("removing one row released a preview still used by another row")
	}
	s.Clear()
	if s.OwnedThumbnailCount() != 0 {
		t.Fatal("clearing the last row kept ownership of its preview")
	}
}

func TestRowTurnoverKeepsWindowHandlesBounded(t *testing.T) {
	state := dropzone.NewState()
	defer state.Close()
	setRow := func(id string) { state.Replace([]dropzone.Item{{ID: id, Name: id, Data: []byte{1}}}) }
	setRow("Initial row")
	tt := testkit.New(t, func() {
		dropzone.View(state, dropzone.Options{})
	}, testkit.WithSize(640, 480), testkit.WithReduceMotion(true))
	tt.Frame()
	// Warm up one replacement cycle, then verify repeated replacements stay bounded
	// in binding work and never accumulate stale row bindings across turnover.
	setRow("Warmup")
	tt.Frame()
	baseline := tt.Stats().Bindings
	var firstDelta int
	for i := range 10 {
		before := tt.Stats().Bindings
		id := fmt.Sprintf("Replacement %d", i)
		setRow(id)
		tt.Frame()
		if !tt.HasText(id) {
			t.Fatalf("replacement %q did not render", id)
		}
		delta := tt.Stats().Bindings - before
		if i == 0 {
			firstDelta = delta
		} else if delta > firstDelta*2+16 {
			t.Fatalf("replacement %d ran %d bindings (first cycle %d, baseline %d): binding work grew across turnover", i, delta, firstDelta, baseline)
		}
	}
}
