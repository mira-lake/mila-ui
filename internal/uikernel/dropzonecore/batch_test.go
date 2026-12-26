package dropzonecore

import (
	"strconv"
	"strings"
	"testing"
)

func TestBatchMemorySourceAndMIME(t *testing.T) {
	batch := NewBatchAdmitter(ValidationPolicy{MaxSize: 1}, 0, nil)
	for _, tc := range []struct{ raw, want string }{{" IMAGE/PNG ", "image/png"}, {"  ", "image/png"}, {" TEXT/PLAIN; title=Case ", "text/plain; title=Case"}} {
		got, decision := batch.Evaluate(CandidateInput{Path: "x.png", Source: SourcePath, MIMEType: tc.raw, Size: 1, DataLen: 10})
		if got.Size != 10 || !got.TooLarge || got.Source != SourceMemory || decision != AdmitOK {
			t.Errorf("memory input %+v decision %d", got, decision)
		}
		if got.MIMEType != tc.want {
			t.Errorf("MIME = %q, want %q", got.MIMEType, tc.want)
		}
		entry := Entry{Name: "x.png", MIMEType: tc.raw}
		entry.NormalizeRestored()
		if entry.MIMEType != tc.want {
			t.Errorf("restored MIME = %q", entry.MIMEType)
		}
	}
}

func TestOverflowOnlyTracksAdmittedPaths(t *testing.T) {
	batch := NewBatchAdmitter(ValidationPolicy{MaxFiles: 1}, 0, nil)
	batch.Evaluate(CandidateInput{Path: "first"})
	for i := range 1000 {
		batch.Evaluate(CandidateInput{Path: strconv.Itoa(i)})
	}
	if got := len(batch.diskFiles); got != 1 {
		t.Errorf("tracked paths = %d", got)
	}
	if _, d := batch.Evaluate(CandidateInput{Path: "2"}); d != AdmitOverflow {
		t.Errorf("repeated overflow = %d", d)
	}
	if _, d := batch.Evaluate(CandidateInput{Path: "first"}); d != AdmitDuplicate {
		t.Errorf("admitted duplicate = %d", d)
	}
}

func TestBatchReusesAcceptRule(t *testing.T) {
	batch := NewBatchAdmitter(ValidationPolicy{Accept: strings.Repeat(".PNG,", 64)}, 0, nil)
	allocations := testing.AllocsPerRun(30, func() {
		if _, d := batch.Evaluate(CandidateInput{Name: "other.txt"}); d != AdmitRejectedType {
			t.Fatal("unexpected admission")
		}
	})
	if allocations > 1 {
		t.Fatalf("repeated filter evaluation allocated %.0f times", allocations)
	}
}

func TestUploadLookupAcrossStructuralChanges(t *testing.T) {
	var s Store
	for i := range 100 {
		s.AppendLive(Entry{ID: strconv.Itoa(i)})
	}
	_, a, ok := s.StartUpload(s.Epoch(), "99")
	if !ok {
		t.Fatal("upload did not start")
	}
	s.AppendLive(Entry{ID: "tail"})
	if !s.HasItem("tail") {
		t.Fatal("append not indexed")
	}
	s.Remove("10")
	stash, _ := s.Stash(nil, false)
	s.CommitAdded([]Entry{{ID: "99", Name: "other"}}, false, nil)
	if changed, ok := s.SetAttemptProgress(a, 60); changed || !ok {
		t.Fatal("stashed upload")
	}
	s.Restore(stash)
	if !s.AttemptActive(a) || s.LiveItems()[98].Progress != 60 || s.HasItem("10") {
		t.Fatal("stale restored index")
	}
	s.ResetLiveForReplace()
	if s.HasItem("tail") {
		t.Fatal("stale replaced index")
	}
}

func BenchmarkBatchUploadLookup(b *testing.B) {
	for _, n := range []int{1000, 4000} {
		b.Run(strconv.Itoa(n), func(b *testing.B) {
			rows := make([]Entry, n)
			for i := range rows {
				rows[i].ID = strconv.Itoa(i)
			}
			b.ResetTimer()
			for range b.N {
				var s Store
				s.CommitAdded(rows, false, nil)
				for _, row := range rows {
					_, token, ok := s.StartUpload(s.Epoch(), row.ID)
					if !ok || !s.SetAttemptCancel(token, nil) {
						b.Fatal("missing row")
					}
					s.SetAttemptProgress(token, 10)
				}
			}
		})
	}
}

func TestAcceptRulesAcrossBatchAndDialog(t *testing.T) {
	const many = ".a,.b,.c,.d,.e,.f,.g,.h,.Tar.Gz,.A,IMAGE/*,image/*"
	spec := ParseAccept(many)
	if len(spec.Extensions) != 9 || spec.Extensions[8] != "tar.gz" || len(spec.MIMETypes) != 1 {
		t.Fatalf("filter: %+v", spec)
	}
	for _, tc := range []struct {
		rule string
		want bool
	}{
		{many, true}, {"invalid", false}, {"*.gz", false}, {" , ", true}, {"invalid, */*", true},
	} {
		batch := NewBatchAdmitter(ValidationPolicy{Accept: tc.rule}, 0, nil)
		_, d := batch.Evaluate(CandidateInput{Name: "notes.tar.gz"})
		if (d == AdmitOK) != tc.want || MatchesAccept(tc.rule, "notes.tar.gz", "") != tc.want {
			t.Errorf("unexpected match for %q", tc.rule)
		}
	}
}

func TestAppendBatchExtendsIndex(t *testing.T) {
	var s Store
	for i := range 12 {
		s.AppendLive(Entry{ID: strconv.Itoa(i)})
	}
	if !s.HasItem("10") {
		t.Fatal("missing item")
	}
	s.CommitAdded([]Entry{{ID: "a"}, {ID: "b"}}, false, nil)
	if s.positions["a"] != 12 || s.positions["b"] != 13 || s.positions["10"] != 10 {
		t.Fatalf("append discarded positions: %v", s.positions)
	}
	s.CommitAdded([]Entry{{ID: "only"}}, true, nil)
	if s.positions != nil || s.HasItem("a") {
		t.Fatal("replacement kept stale index")
	}
}

func TestEmptyIDAndTranslationGuards(t *testing.T) {
	var s Store
	s.AppendLive(Entry{})
	if s.HasItem("") {
		t.Error("matched an empty ID")
	}
	for i := range 10 {
		s.AppendLive(Entry{ID: strconv.Itoa(i)})
	}
	if s.HasItem("") || s.positions != nil {
		t.Error("indexed empty ID")
	}
	s.SetError("original")
	s.MarkClosed()
	s.TranslateError("translated")
	if s.Error() != "original" {
		t.Error("translated a closed store")
	}
	var empty *Store
	empty.TranslateError("ignored")
}

func BenchmarkAppendAndLookup(b *testing.B) {
	rows := make([]Entry, 1000)
	for i := range rows {
		rows[i].ID = strconv.Itoa(i)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		var s Store
		for i := range rows {
			s.CommitAdded(rows[i:i+1], false, nil)
			if !s.HasItem(rows[i].ID) {
				b.Fatal("missing item")
			}
		}
	}
}
