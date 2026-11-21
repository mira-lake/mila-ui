package annotation_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/annotation"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestDocumentOrderKeepsStableIDsAndDetachedFeedback(t *testing.T) {
	d := document(t, "v1")
	var s annotation.State
	s.Reset(d)
	last, _ := s.Add(selected("second", 0, 4), "Last")
	first, _ := s.Add(selected("first", 0, 4), "First")
	middle, _ := s.Add(selected("first", 5, 9), "Middle")
	tie, _ := s.Add(selected("first", 5, 9), "Same range")
	want := []uint64{first.ID, middle.ID, tie.ID, last.ID}
	feedback, err := s.Feedback(d)
	if err != nil {
		t.Fatal(err)
	}
	for i, note := range s.Notes() {
		if note.ID != want[i] || feedback.Notes[i].ID != want[i] {
			t.Fatalf("wrong document order: notes=%v feedback=%v", s.Notes(), feedback)
		}
	}
	s.Remove(middle.ID)
	if s.Notes()[1].ID != tie.ID || feedback.Notes[1].ID != middle.ID {
		t.Fatal("removal renumbered identity or changed an earlier snapshot")
	}
}

func TestCompactEditingRetainsUndoAcrossReorderAndReadMode(t *testing.T) {
	d := document(t, "v1")
	var s annotation.State
	s.Reset(d)
	last, _ := s.Add(selected("second", 0, 4), "Original")
	tt := ui.NewTester(func(c *ui.Context) {
		annotation.Review(c.Key("review"), &s, d, annotation.ReviewOptions{ReduceMotion: true})
	}, 420, 900)
	tt.SetLocale("en")
	if a, ok := tt.Access("Annotation 1"); !ok || a.Role != ui.RoleButton || a.Description != "Original" {
		t.Fatal("collected comment did not start in reading mode")
	}
	if err := tt.Click("Annotation 1"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Ctrl, ui.KeyEnd)
	tt.Type(" edited")
	if !tt.Focused("Annotation 1") || s.Notes()[0].Comment != "Original edited" {
		t.Fatal("opening reading mode did not focus the current editor")
	}
	first, _ := s.Add(selected("first", 0, 4), "Another note")
	tt.Frame()
	if !tt.Focused("Annotation 2") || s.Notes()[1].ID != last.ID || s.Notes()[1].Comment != "Original edited" {
		t.Fatal("inserting an earlier note transferred editor state")
	}
	tt.Key(0, ui.KeyEscape)
	if a, ok := tt.Access("Annotation 2"); !ok || a.Role != ui.RoleButton || !tt.Focused("Annotation 2") {
		t.Fatal("finishing edit did not return to its reading action")
	}
	if err := tt.Click("Annotation 2"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Ctrl, ui.KeyZ)
	if s.Notes()[1].Comment != "Original" || s.Notes()[0].ID != first.ID || s.Notes()[0].Comment != "Another note" {
		t.Fatal("reading mode or reordering discarded native undo or edited a different note")
	}
	tt.Compose("中文", 2)
	tt.Key(ui.Ctrl, ui.KeyEnter)
	if a, _ := tt.Access("Annotation 2"); a.Role != ui.RoleTextField {
		t.Fatal("IME confirmation closed the current editor")
	}
}

func TestMarkerLayoutsKeepSourceWidthAndCopy(t *testing.T) {
	for _, options := range []theme.AppearanceOptions{
		{Mode: theme.AppearanceLight},
		{Mode: theme.AppearanceDark},
		{Mode: theme.AppearanceBlack},
		{Mode: theme.AppearanceBlack, HighContrast: true},
	} {
		t.Run(fmt.Sprintf("%v/highContrast=%t", options.Mode, options.HighContrast), func(t *testing.T) {
			appearance := theme.NewAppearance(options)
			for _, width := range []int{390, 820} {
				d := document(t, "v1")
				var s annotation.State
				tt := ui.NewTester(func(c *ui.Context) {
					c.SetTheme(appearance.Theme)
					ui.Column(c).Width(float32(width - 24)).Children(func() {
						annotation.Reader(c, &s, d, annotation.ReaderOptions{ReduceMotion: true})
					})
				}, width, 900)
				tt.SetLocale("en")
				before, _ := tt.Find("Same text.")
				s.Add(selected("first", 0, 9), "Outer")
				s.Add(selected("first", 5, 9), "Inner")
				tt.Frame()
				after, _ := tt.Find("Same text.")
				one, ok := tt.Find("Open annotation 1")
				two, ok2 := tt.Find("Open annotation 2")
				if !ok || !ok2 || one.Y != two.Y || before.X != after.X || before.W != after.W || before.H != after.H {
					t.Fatalf("markers rewrapped source or stacked: before=%v after=%v markers=%v,%v", before, after, one, two)
				}
				if width == 390 && one.Y < after.Y+after.H {
					t.Fatal("narrow markers covered selectable text")
				}
				if err := tt.Click("Same text."); err != nil {
					t.Fatal(err)
				}
				tt.Key(ui.Ctrl, ui.KeyA)
				tt.Key(ui.Ctrl, ui.KeyC)
				if tt.Clipboard() != "Same text.\nSame text. 中文 e\u0301 👩‍💻\r\n" {
					t.Fatalf("marker layout changed copied source: %q", tt.Clipboard())
				}
			}
		})
	}
}

func TestChangedSourceKeepsQuoteExpansionAndCommentEditing(t *testing.T) {
	d := document(t, "v1")
	var s annotation.State
	s.Reset(d)
	s.Add(annotation.Range{Start: annotation.Position{Paragraph: "first", Offset: 0}, End: annotation.Position{Paragraph: "second", Offset: 14}}, "Still useful")
	tt := ui.NewTester(func(c *ui.Context) {
		annotation.Review(c, &s, d, annotation.ReviewOptions{ReduceMotion: true})
	}, 390, 900)
	tt.SetLocale("en")
	d = document(t, "v2")
	tt.Frame()
	if _, ok := tt.Find("Locate source for annotation 1"); ok {
		t.Fatal("stale quote still exposed a source-location action")
	}
	if a, ok := tt.Access("Original quote"); !ok || a.Disabled {
		t.Fatal("historical quote was dimmed as a disabled control")
	}
	if err := tt.Click("Show full quote"); err != nil {
		t.Fatal(err)
	}
	if _, ok := tt.Find("Collapse quote"); !ok {
		t.Fatal("full historical quote is unreachable")
	}
	tt.Click("Annotation 1")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("Current replacement")
	tt.Key(ui.Ctrl, ui.KeyEnter)
	if s.Notes()[0].Comment != "Current replacement" {
		t.Fatal("changed source blocked explicit comment replacement")
	}
	tt.Advance(time.Second)
	if tt.FramePending() {
		t.Fatal("reduced-motion review continued animating")
	}
}

func TestReviewEditMotionKeepsCardsSeparated(t *testing.T) {
	d := document(t, "v1")
	var s annotation.State
	s.Reset(d)
	s.Add(selected("first", 0, 4), "First comment")
	s.Add(selected("second", 0, 4), "Second comment")
	tt := ui.NewTester(func(c *ui.Context) {
		annotation.Review(c, &s, d, annotation.ReviewOptions{})
	}, 420, 900)
	tt.SetLocale("en")
	separated := func() {
		t.Helper()
		first, ok := tt.Find("Annotation card 1")
		second, ok2 := tt.Find("Annotation card 2")
		if !ok || !ok2 || first.Y+first.H > second.Y {
			t.Fatalf("cards overlap during editing motion: %v, %v", first, second)
		}
	}
	tt.Click("Annotation 1")
	tt.Advance(200 * time.Millisecond)
	tt.Type(" edited")
	tt.Key(0, ui.KeyEscape)
	separated()
	tt.Advance(40 * time.Millisecond)
	separated()
	tt.Advance(time.Second)
	if tt.FramePending() {
		t.Fatal("review motion did not settle")
	}
}

func TestChangedSourceNoticePrecedesRetainedNotes(t *testing.T) {
	original := document(t, "v1")
	var s annotation.State
	s.Reset(original)
	s.Add(selected("first", 0, 4), "Keep the original meaning")
	current := document(t, "v2")
	tt := ui.NewTester(func(c *ui.Context) {
		annotation.Review(c, &s, current, annotation.ReviewOptions{ReduceMotion: true})
	}, 420, 900)
	tt.SetLocale("en")
	notice, ok := tt.Find("The document changed. Notes still belong to their original version.")
	card, ok2 := tt.Find("Annotation card 1")
	if !ok || !ok2 || notice.Y+notice.H > card.Y {
		t.Fatal("source-change explanation follows editable feedback")
	}
}

func TestBusyReviewKeepsEditingAndDetachedSubmission(t *testing.T) {
	d := document(t, "v1")
	var s annotation.State
	s.Reset(d)
	if _, err := s.Add(selected("first", 0, 4), "Original comment"); err != nil {
		t.Fatal(err)
	}
	s.Message = "Overall opinion"
	busy, readOnly := false, false
	var submitted []annotation.Feedback
	tt := ui.NewTester(func(c *ui.Context) {
		annotation.Review(c, &s, d, annotation.ReviewOptions{Busy: busy, ReadOnly: readOnly, ReduceMotion: true, OnSubmit: func(f annotation.Feedback) {
			submitted = append(submitted, f)
			busy = true
		}})
	}, 420, 900)
	tt.SetLocale("en")
	if err := tt.Click("Submit feedback"); err != nil {
		t.Fatal(err)
	}
	tt.Click("Submit feedback")
	if len(submitted) != 1 || len(submitted[0].Notes) != 1 {
		t.Fatal("busy state allowed a duplicate or empty submission")
	}
	if err := tt.Click("Annotation 1"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("Edited while busy")
	tt.Key(ui.Ctrl, ui.KeyEnter)
	if s.Notes()[0].Comment != "Edited while busy" || submitted[0].Notes[0].Comment != "Original comment" || s.Message != "Overall opinion" {
		t.Fatal("busy editing cleared current input or mutated an earlier submission")
	}
	readOnly = true
	tt.Frame()
	if _, ok := tt.Find("Annotation 1"); ok {
		t.Fatal("read-only review retained an editing action")
	}
	if _, ok := tt.Find("Submit feedback"); ok {
		t.Fatal("read-only review retained a submission action")
	}
	if _, ok := tt.Find("Edited while busy"); !ok {
		t.Fatal("read-only review hid the current comment")
	}
}
