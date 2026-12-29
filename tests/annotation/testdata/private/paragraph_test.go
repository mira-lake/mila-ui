package annotation

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/annotationcore"
)

func TestParagraphSnapshotSharesOnlyImmutableIDs(t *testing.T) {
	ids := []uint64{1, 2}
	runs := []annotationcore.TextRun{{Text: "a", Notes: ids}, {Text: "b", Notes: ids}}
	got := cloneTextRuns(runs)
	clear(runs)
	if len(got) != 2 || got[0].Text != "a" || got[1].Text != "b" {
		t.Fatalf("snapshot changed with borrowed runs: %+v", got)
	}
	for _, run := range got {
		if len(run.Notes) != len(ids) || &run.Notes[0] != &ids[0] {
			t.Fatal("snapshot duplicated immutable note IDs")
		}
	}
}

func TestReviewPostedPlacementChecksRequestIdentity(t *testing.T) {
	for _, tc := range []struct {
		name                 string
		repeat, switchTarget bool
	}{{"current", false, false}, {"repeat", true, false}, {"return", true, true}} {
		t.Run(tc.name, func(t *testing.T) {
			doc, err := NewDocument("doc", "v1", []Paragraph{{ID: "p", Spans: []ui.Span{{Text: "ab"}}}})
			if err != nil {
				t.Fatal(err)
			}
			var st State
			st.Reset(doc)
			add := func(i int) uint64 {
				n, err := st.Add(Range{Start: Position{Paragraph: "p", Offset: i}, End: Position{Paragraph: "p", Offset: i + 1}}, "note")
				if err != nil {
					t.Fatal(err)
				}
				return n.ID
			}
			a, b := add(0), add(1)
			tt := ui.NewTester(func() { Review(&st, doc, ReviewOptions{}) }, 480, 800)
			defer tt.Close()
			tt.SetLocale("en")
			tt.Frame()
			tt.Frame()
			// Keep the synchronous reveal watcher idle to isolate DrawOver and its post.
			st.core.LocateNote(a)
			tt.Resize(481, 800)
			if !st.core.MatchesLocation(a, false) {
				t.Fatal("location consumed before post")
			}
			if tc.switchTarget {
				st.core.LocateNote(b)
			}
			if tc.repeat {
				st.core.LocateNote(a)
			}
			tt.Resize(482, 800)
			const target = "Locate source for annotation 1"
			if tc.repeat {
				if !st.core.MatchesLocation(a, false) || tt.Focused(target) {
					t.Fatal("old post consumed the new location")
				}
				tt.Frame()
			}
			if st.core.MatchesLocation(a, false) || !tt.Focused(target) {
				t.Fatal("current post failed to focus the quote")
			}
		})
	}
}

func TestRetiredReaderCannotCollectDraft(t *testing.T) {
	ui.TakeTurn(t)
	doc, err := NewDocument("doc", "v1", []Paragraph{{ID: "p", Spans: []ui.Span{{Text: "Selected"}}}})
	if err != nil {
		t.Fatal(err)
	}
	var st State
	if err := st.Select(doc, Range{Start: Position{Paragraph: "p"}, End: Position{Paragraph: "p", Offset: 4}}); err != nil {
		t.Fatal(err)
	}
	st.SetDraft("draft")
	h := ui.NewTester(func() {
		Reader(&st, doc, ReaderOptions{Embedded: true})
		// Keep this button mounted across the handoff to exercise its own guard.
		renderSelectionInput(st.readers)
	}, 480, 800)
	defer h.Close()
	h.SetLocale("en")
	h.Frame()
	st.draftOwner.Set(0)
	h.Frame()
	if err := h.Click("Add annotation"); err != nil {
		t.Fatal(err)
	}
	if len(st.Notes()) != 0 || st.Draft() != "draft" {
		t.Fatal("former owner collected the draft")
	}
}
