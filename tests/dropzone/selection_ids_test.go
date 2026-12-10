package dropzone_test

import (
	"image"
	"io"
	"slices"
	"strconv"
	"sync"
	"testing"

	"github.com/mira-lake/mila-ui/ui/dropzone"
)

const maxAutoID = "dz-18446744073709551615"

func checkSelectionIDs(t *testing.T, s *dropzone.State, want ...string) {
	t.Helper()
	var got []string
	s.ForEach(func(item dropzone.ItemSummary) bool {
		got = append(got, item.ID)
		return true
	})
	if !slices.Equal(got, want) {
		t.Fatalf("selection IDs = %q, want %q", got, want)
	}
}

func TestInitialAndReplacedSelectionIDs(t *testing.T) {
	s := dropzone.NewStateWithItems([]dropzone.Item{
		{ID: "\t"}, {ID: " memo ", Data: []byte("first")}, {ID: "memo", Data: []byte("second")},
		{ID: " dz-00007 "}, {ID: "dz-1"},
	})
	defer s.Close()
	checkSelectionIDs(t, s, "dz-8", "memo", "dz-9", "dz-00007", "dz-1")
	if data, ok := s.ItemData("memo"); !ok || string(data) != "first" {
		t.Fatalf("memo data = %q, %t, want first owner's data", data, ok)
	}

	s.Replace([]dropzone.Item{{ID: "dz-2"}, {ID: "\u2003"}, {ID: " memo"}, {ID: "memo "}})
	s.AddCandidates([]dropzone.Candidate{{Name: "next.txt"}})
	checkSelectionIDs(t, s, "dz-2", "dz-10", "memo", "dz-11", "dz-12")
	s.Clear()
	s.AddCandidates([]dropzone.Candidate{{Name: "next.txt"}})
	checkSelectionIDs(t, s, "dz-13")
}

func TestSelectionIDsAfterCounterWrap(t *testing.T) {
	s := dropzone.NewState()
	defer s.Close()
	const aboveMax = "dz-18446744073709551616"
	s.Replace([]dropzone.Item{{ID: aboveMax}, {}})
	checkSelectionIDs(t, s, aboveMax, "dz-1")

	s.Replace([]dropzone.Item{
		{}, {ID: " dz-0 "}, {ID: "dz-0"}, {ID: maxAutoID}, {ID: "dz-2"},
	})
	checkSelectionIDs(t, s, "dz-1", "dz-0", "dz-3", maxAutoID, "dz-2")

	s.Replace([]dropzone.Item{{ID: maxAutoID}, {ID: "dz-0"}, {ID: "dz-1"}})
	s.AddCandidates([]dropzone.Candidate{{Name: "one.txt"}, {Name: "two.txt"}})
	checkSelectionIDs(t, s, maxAutoID, "dz-0", "dz-1", "dz-2", "dz-3")
}

func TestReplaceSkipsIDAwaitingUploadCancellation(t *testing.T) {
	s := dropzone.NewStateWithItems([]dropzone.Item{{ID: "dz-0", Status: dropzone.StatusFailed, Retryable: true}})
	defer s.Close()
	var cancels int
	var changes []int
	var added dropzone.UploadAttempt
	s.Configure(dropzone.Rules{
		OnChange: func(items []dropzone.ItemSummary) { changes = append(changes, len(items)) },
		OnUpload: func(item dropzone.Item, attempt dropzone.UploadAttempt) func() {
			if item.ID != "dz-0" {
				added = attempt
				return nil
			}
			return func() {
				cancels++
				if attempt.Complete() {
					t.Error("superseded upload completed during cancellation")
				}
				checkSelectionIDs(t, s, "dz-1", maxAutoID)
				s.AddCandidates([]dropzone.Candidate{{Name: "next.txt"}})
			}
		},
	})
	if !s.Retry("dz-0") {
		t.Fatal("retry did not start")
	}
	s.Replace([]dropzone.Item{{}, {ID: maxAutoID}})
	checkSelectionIDs(t, s, "dz-1", maxAutoID, "dz-2")
	if cancels != 1 || added.ItemID() != "dz-2" || !added.Active() {
		t.Fatalf("cancels = %d, appended upload = %q, active = %t", cancels, added.ItemID(), added.Active())
	}
	if !slices.Equal(changes, []int{1, 3, 3}) {
		t.Fatalf("notified selection sizes = %v, want [1 3 3]", changes)
	}
}

func TestReplaceUsesLiveIDsAfterImageDecoderChangesSelection(t *testing.T) {
	s := dropzone.NewState()
	defer s.Close()
	replace := sync.OnceFunc(func() {
		s.Replace([]dropzone.Item{{ID: "dz-0"}, {ID: maxAutoID}})
	})
	// Registered formats live for the process, so give each run its own signature.
	magic := t.TempDir()
	image.RegisterFormat("selection-test", magic, nil, func(io.Reader) (image.Config, error) {
		replace()
		return image.Config{}, image.ErrFormat
	})
	s.Replace([]dropzone.Item{{ID: "cover", Name: "cover.png", Data: []byte(magic)}, {Name: "notes.txt"}})
	checkSelectionIDs(t, s, "dz-0", maxAutoID, "cover", "dz-1")
}

func TestReplaceReentrantSameExplicitIDStaysUnique(t *testing.T) {
	s := dropzone.NewState()
	defer s.Close()
	replace := sync.OnceFunc(func() {
		s.Replace([]dropzone.Item{{ID: "cover", Name: "inner.txt"}})
	})
	magic := t.TempDir()
	image.RegisterFormat("selection-same-id-test", magic, nil, func(io.Reader) (image.Config, error) {
		replace()
		return image.Config{}, image.ErrFormat
	})
	s.Replace([]dropzone.Item{{ID: "cover", Name: "cover.png", Data: []byte(magic)}})
	items := s.Items()
	if len(items) != 2 {
		t.Fatalf("items count = %d, want 2: %+v", len(items), items)
	}
	if items[0].ID != "cover" || items[1].ID == "" || items[1].ID == "cover" {
		t.Fatalf("re-entrant same explicit ID produced duplicate or empty IDs: %+v", items)
	}
}

func TestDecoderSkipsIDAwaitingUploadCancellation(t *testing.T) {
	s := dropzone.NewStateWithItems([]dropzone.Item{{ID: "dz-0", Status: dropzone.StatusFailed, Retryable: true}})
	defer s.Close()
	s.Configure(dropzone.Rules{OnUpload: func(dropzone.Item, dropzone.UploadAttempt) func() {
		return func() {}
	}})
	if !s.Retry("dz-0") {
		t.Fatal("retry did not start")
	}
	trigger := candidateWithDecoder(t, func() {
		s.AddCandidates([]dropzone.Candidate{{Name: "added.txt"}})
	})
	s.Replace([]dropzone.Item{{ID: maxAutoID, Name: trigger.Name, Data: trigger.Data}})
	checkSelectionIDs(t, s, "dz-1", maxAutoID)
}

func BenchmarkReplaceMixedSelectionIDs(b *testing.B) {
	for _, size := range []int{5, 4096} {
		b.Run(strconv.Itoa(size), func(b *testing.B) {
			items := make([]dropzone.Item, size)
			for i := range items {
				items[i].Name = "notes.txt"
				if i%3 != 0 {
					items[i].ID = "shared"
				}
			}
			items[size-2].ID = "dz-0"
			items[size-1].ID = maxAutoID
			s := dropzone.NewStateWithItems(items)
			defer s.Close()
			b.ReportAllocs()
			for b.Loop() {
				s.Replace(items)
			}
		})
	}
}
