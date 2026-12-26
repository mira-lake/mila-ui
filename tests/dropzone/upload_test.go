package dropzone_test

import (
	"slices"
	"testing"

	"github.com/mira-lake/mila-ui/ui/dropzone"
)

func TestRestoreSelectionDetachesSupersededUploadsBeforeCancel(t *testing.T) {
	s := dropzone.NewState()
	defer s.Close()
	var restored dropzone.UploadAttempt
	var stash, epoch uint64
	var cancels int
	var changes []string
	s.Configure(dropzone.Rules{
		OnUpload: func(item dropzone.Item, attempt dropzone.UploadAttempt) func() {
			if item.Name == "kept.txt" {
				restored = attempt
				return nil
			}
			return func() {
				cancels++
				if s.Epoch() != epoch || s.StashedLen(stash) != 0 || !s.HasItem(restored.ItemID()) || s.HasItem(item.ID) {
					t.Error("cancel observed the superseded selection")
				}
				if attempt.Active() || attempt.SetProgress(90) || attempt.Fail("stopped", true) || attempt.Complete() {
					t.Error("cancel delivered a receipt to the superseded selection")
				}
				if !restored.SetProgress(65) {
					t.Error("restored attempt was unavailable during cancellation")
				}
			}
		},
		OnChange: func(items []dropzone.ItemSummary) {
			if len(items) > 0 {
				changes = append(changes, items[0].Name)
			}
		},
	})
	s.AddCandidates([]dropzone.Candidate{{Name: "kept.txt"}})
	epoch = s.Epoch()
	stash = s.StashSelection()
	s.AddCandidates([]dropzone.Candidate{{Name: "discarded.txt"}, {Name: "other.txt"}})
	changes = nil
	if !s.RestoreSelection(stash) || cancels != 2 || !slices.Equal(changes, []string{"kept.txt"}) {
		t.Fatalf("restoration canceled %d uploads and published %q", cancels, changes)
	}
	if got := s.Items(); len(got) != 1 || got[0].Progress != 65 || got[0].Status != dropzone.StatusUploading || !restored.Complete() {
		t.Fatalf("restored upload lost its progress or completion: %+v", got)
	}
}

func TestUploadStashedDuringStartKeepsItsCancel(t *testing.T) {
	for _, during := range []string{"upload", "retry notification"} {
		t.Run(during, func(t *testing.T) {
			s := dropzone.NewStateWithItems([]dropzone.Item{{ID: "retry", Name: "draft.txt", Status: dropzone.StatusFailed, Retryable: true}})
			defer s.Close()
			var stash uint64
			var attempt dropzone.UploadAttempt
			var cancels int
			s.Configure(dropzone.Rules{
				OnChange: func(items []dropzone.ItemSummary) {
					if during == "retry notification" && len(items) == 1 {
						stash = s.StashSelection()
					}
				},
				OnUpload: func(_ dropzone.Item, a dropzone.UploadAttempt) func() {
					attempt = a
					if during == "upload" {
						stash = s.StashSelection()
					}
					return func() { cancels++ }
				},
			})
			if !s.Retry("retry") || !attempt.Active() || s.StashedLen(stash) != 1 {
				t.Fatal("upload did not start in the stashed selection")
			}
			s.Clear()
			if cancels != 0 || !attempt.SetProgress(35) {
				t.Fatal("clearing the live selection canceled the stashed attempt")
			}
			s.DiscardSelection(stash)
			if cancels != 1 || attempt.Active() {
				t.Fatalf("discard left an active attempt or lost its cancel: cancels = %d", cancels)
			}
		})
	}
}

func TestReplaceCancelsOnlyUploadsFromPreviousSelection(t *testing.T) {
	s := dropzone.NewState()
	defer s.Close()
	var canceled []string
	var fresh dropzone.UploadAttempt
	s.Configure(dropzone.Rules{OnUpload: func(item dropzone.Item, attempt dropzone.UploadAttempt) func() {
		if item.Name == "new.txt" {
			fresh = attempt
		}
		return func() {
			canceled = append(canceled, item.Name)
			if item.Name == "old.txt" {
				s.AddCandidates([]dropzone.Candidate{{Name: "new.txt"}})
			}
			if attempt.Fail("stopped", true) {
				t.Error("canceled upload was still active")
			}
		}
	}})
	s.AddCandidates([]dropzone.Candidate{{Name: "old.txt"}})
	s.Replace([]dropzone.Item{{Name: "cover.png"}})
	if !slices.Equal(canceled, []string{"old.txt"}) || !fresh.Active() {
		t.Fatalf("replacement canceled %q, new upload active = %t", canceled, fresh.Active())
	}
	s.Close()
	if !slices.Equal(canceled, []string{"old.txt", "new.txt"}) || fresh.Active() {
		t.Fatalf("close canceled %q, new upload active = %t", canceled, fresh.Active())
	}
}

func TestRetrySummarySurvivesReentrantCancellation(t *testing.T) {
	for _, action := range []string{"clear", "close"} {
		t.Run(action, func(t *testing.T) {
			s := dropzone.NewStateWithItems([]dropzone.Item{{ID: "retry", Name: "notes.txt", Data: []byte("notes"), Status: dropzone.StatusFailed, Retryable: true}})
			defer s.Close()
			var saved []dropzone.ItemSummary
			s.Configure(dropzone.Rules{
				OnChange: func(items []dropzone.ItemSummary) {
					if len(items) == 0 {
						if items != nil {
							t.Error("empty selection has non-nil summary")
						}
						return
					}
					saved = items
					if action == "clear" {
						s.Clear()
					} else {
						s.Close()
					}
				},
				OnUpload: func(dropzone.Item, dropzone.UploadAttempt) func() {
					t.Fatal("canceled retry started upload")
					return nil
				},
			})
			if !s.Retry("retry") || s.Len() != 0 || len(saved) != 1 || saved[0].ID != "retry" || saved[0].Name != "notes.txt" || !saved[0].HasData || saved[0].Status != dropzone.StatusUploading {
				t.Fatalf("retry snapshot after %s: %+v", action, saved)
			}
		})
	}
}

func TestBatchUploadFollowsSelectionAcrossCallbacks(t *testing.T) {
	for _, during := range []string{"change", "upload"} {
		for _, action := range []string{"restore", "discard", "clear", "discard immediately", "close"} {
			t.Run(during+"/"+action, func(t *testing.T) {
				s := dropzone.NewState()
				defer s.Close()
				var stash uint64
				var started []string
				var attempts []dropzone.UploadAttempt
				cancels := map[string]int{}
				changed := false
				detach := func() {
					if changed {
						return
					}
					changed = true
					switch action {
					case "clear":
						s.Clear()
					case "close":
						s.Close()
					default:
						stash = s.StashSelection()
						if action == "discard immediately" {
							s.DiscardSelection(stash)
						}
					}
				}
				s.Configure(dropzone.Rules{OnChange: func(items []dropzone.ItemSummary) {
					if during == "change" && len(items) > 0 {
						detach()
					}
				}, OnUpload: func(it dropzone.Item, a dropzone.UploadAttempt) func() {
					started = append(started, it.Name)
					attempts = append(attempts, a)
					if during == "upload" {
						detach()
					}
					return func() { cancels[it.Name]++ }
				}})
				s.AddCandidates([]dropzone.Candidate{{Name: "a"}, {Name: "b"}})
				switch action {
				case "restore", "discard":
					if !slices.Equal(started, []string{"a", "b"}) {
						t.Fatalf("started %v", started)
					}
					if action == "discard" {
						s.DiscardSelection(stash)
						if cancels["a"] != 1 || cancels["b"] != 1 {
							t.Fatalf("cancels %v", cancels)
						}
						return
					}
					for _, a := range attempts {
						if !a.Complete() {
							t.Fatal("stashed upload rejected completion")
						}
					}
					if !s.RestoreSelection(stash) || len(s.Items()) != 2 {
						t.Fatal("restore lost selection")
					}
					for _, it := range s.Items() {
						if it.Status != dropzone.StatusUploaded {
							t.Fatalf("status %v", it.Status)
						}
					}
				default:
					want := 0
					if during == "upload" {
						want = 1
					}
					if len(started) != want || cancels["a"] != want || cancels["b"] != 0 {
						t.Fatalf("started %v cancels %v", started, cancels)
					}
				}
			})
		}
	}
}

func TestBatchUploadCanRestoreAndRestashInHandler(t *testing.T) {
	s := dropzone.NewState()
	defer s.Close()
	var stash uint64
	var starts, cancels []string
	s.Configure(dropzone.Rules{
		OnChange: func(items []dropzone.ItemSummary) {
			if len(items) > 0 && stash == 0 {
				stash = s.StashSelection()
			}
		},
		OnUpload: func(it dropzone.Item, a dropzone.UploadAttempt) func() {
			starts = append(starts, it.Name)
			if !s.RestoreSelection(stash) || !a.Active() {
				t.Fatal("restored upload is inactive")
			}
			stash = s.StashSelection()
			return func() { cancels = append(cancels, it.Name) }
		},
	})
	s.AddCandidates([]dropzone.Candidate{{Name: "one"}, {Name: "two"}})
	s.DiscardSelection(stash)
	slices.Sort(cancels)
	if !slices.Equal(starts, []string{"one", "two"}) || !slices.Equal(starts, cancels) {
		t.Fatalf("started %v canceled %v", starts, cancels)
	}
}

func TestUploadReceiptsAfterAutoIDWrap(t *testing.T) {
	st := dropzone.NewStateWithItems([]dropzone.Item{{ID: maxAutoID}, {ID: "dz-0", Name: "old", Status: dropzone.StatusFailed, Retryable: true}})
	defer st.Close()
	var latest dropzone.UploadAttempt
	var canceled []string
	st.Configure(dropzone.Rules{OnUpload: func(it dropzone.Item, a dropzone.UploadAttempt) func() {
		latest = a
		return func() { canceled = append(canceled, it.Name) }
	}})
	if !st.Retry("dz-0") {
		t.Fatal("retry")
	}
	old := latest
	st.Remove("dz-0")
	st.AddCandidates([]dropzone.Candidate{{Name: "new"}})
	if latest.ItemID() != old.ItemID() {
		t.Fatal("expected reused ID")
	}
	if old.Active() {
		t.Error("old token revived")
	}
	if old.SetProgress(75) {
		t.Error("old progress accepted")
	}
	if old.Complete() {
		t.Error("old completion accepted")
	}
	if old.Fail("late", true) {
		t.Error("old failure accepted")
	}
	if !latest.Active() || st.Items()[1].Progress != 0 {
		t.Error("new upload overwritten")
	}
	st.Clear()
	if !slices.Equal(canceled, []string{"old", "new"}) {
		t.Errorf("canceled %v", canceled)
	}
}
