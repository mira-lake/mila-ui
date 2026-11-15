package dropzone_test

import (
	"fmt"
	"runtime"
	"testing"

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
