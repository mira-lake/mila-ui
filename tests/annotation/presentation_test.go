package annotation_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/annotation"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestDocumentOrderKeepsStableIDsAndDetachedFeedback(t *testing.T) {
	d := document(t, "v1")
	var st annotation.State
	st.Reset(d)
	last, _ := st.Add(selected("second", 0, 4), "Last")
	first, _ := st.Add(selected("first", 0, 4), "First")
	middle, _ := st.Add(selected("first", 5, 9), "Middle")
	tie, _ := st.Add(selected("first", 5, 9), "Same range")
	want := []uint64{first.ID, middle.ID, tie.ID, last.ID}
	feedback, err := st.Feedback(d)
	if err != nil {
		t.Fatal(err)
	}
	for i, note := range st.Notes() {
		if note.ID != want[i] || feedback.Notes[i].ID != want[i] {
			t.Fatalf("wrong document order: notes=%v feedback=%v", st.Notes(), feedback)
		}
	}
	st.Remove(middle.ID)
	if st.Notes()[1].ID != tie.ID || feedback.Notes[1].ID != middle.ID {
		t.Fatal("removal renumbered identity or changed an earlier snapshot")
	}
}

func TestCompactEditingRetainsUndoAcrossReorderAndReadMode(t *testing.T) {
	d := document(t, "v1")
	var st annotation.State
	st.Reset(d)
	last, _ := st.Add(selected("second", 0, 4), "Original")
	tt := testkit.New(t, func() {
		annotation.Review(&st, d, annotation.ReviewOptions{}).Key("review")
	}, testkit.WithSize(420, 900), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	if a, ok := tt.AccessNamed("Annotation 1"); !ok || a.Role != ui.RoleButton || !strings.Contains(a.Description, "Original") {
		t.Fatalf("collected comment did not start in reading mode: ok=%v a=%+v", ok, a)
	}
	if err := tt.Click("Annotation 1"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Ctrl, ui.KeyEnd)
	tt.Type(" edited")
	if !tt.Focused("Annotation 1") || st.Notes()[0].Comment != "Original edited" {
		t.Fatalf("opening reading mode did not focus the current editor: focused=%v notes=%+v", tt.Focused("Annotation 1"), st.Notes())
	}
	first, _ := st.Add(selected("first", 0, 4), "Another note")
	tt.Frame()
	if !tt.Focused("Annotation 2") || st.Notes()[1].ID != last.ID || st.Notes()[1].Comment != "Original edited" {
		t.Fatal("inserting an earlier note transferred editor state")
	}
	tt.Key(0, ui.KeyEscape)
	if a, ok := tt.AccessNamed("Annotation 2"); !ok || a.Role != ui.RoleButton || !tt.Focused("Annotation 2") {
		t.Fatalf("finishing edit did not return to its reading action: ok=%v role=%v focused=%v", ok, a.Role, tt.Focused("Annotation 2"))
	}
	if err := tt.Click("Annotation 2"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Ctrl, ui.KeyZ)
	if st.Notes()[1].Comment != "Original" || st.Notes()[0].ID != first.ID || st.Notes()[0].Comment != "Another note" {
		t.Fatalf("reading mode or reordering discarded native undo or edited a different note: notes=%+v", st.Notes())
	}
	tt.Compose("中文", 2)
	tt.Key(ui.Ctrl, ui.KeyEnter)
	if a, _ := tt.AccessNamed("Annotation 2"); a.Role != ui.RoleTextField {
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
			for _, width := range []int{390, 820} {
				d := document(t, "v1")
				var st annotation.State
				var testOpts []testkit.Option
				testOpts = append(testOpts, testkit.WithSize(float32(width), 900), testkit.WithMode(options.Mode), testkit.WithReduceMotion(true))
				if options.HighContrast {
					testOpts = append(testOpts, testkit.WithPreferences(ui.Preferences{HighContrast: true}))
				}
				tt := testkit.New(t, func() {
					ui.Column().Style(s.Width(float32(width - 24))).Children(func() {
						annotation.Reader(&st, d, annotation.ReaderOptions{})
					})
				}, testOpts...)
				tt.SetLocale("en")
				before, _ := tt.Find("Same text.")
				_, _ = st.Add(selected("first", 0, 9), "Outer")
				_, _ = st.Add(selected("first", 5, 9), "Inner")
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
	const longFirst = "Start by documenting every rollout milestone, compatibility constraint, and rollback verification step so downstream teams can review the original wording."
	const longSecond = "Keep the existing workflow intact while publishing clear release guidance across every team channel."
	d1, err := annotation.NewDocument("document", "v1", []annotation.Paragraph{
		{ID: "first", Spans: []ui.Span{{Text: longFirst}}},
		{ID: "second", Spans: []ui.Span{{Text: longSecond}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	d2 := document(t, "v2")
	docSig := ui.NewSignal(d1)
	var st annotation.State
	st.Reset(d1)
	_, _ = st.Add(annotation.Range{
		Start: annotation.Position{Paragraph: "first", Offset: 0},
		End:   annotation.Position{Paragraph: "second", Offset: len([]rune(longSecond))},
	}, "Still useful")
	tt := testkit.New(t, func() {
		annotation.Review(&st, docSig.Get, annotation.ReviewOptions{})
	}, testkit.WithSize(390, 900), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	docSig.Set(d2)
	tt.Frame()
	tt.Frame()
	if _, ok := tt.Find("Locate source for annotation 1"); ok {
		t.Fatal("stale quote still exposed a source-location action")
	}
	if a, ok := tt.AccessNamed("Original quote"); !ok || a.Disabled {
		t.Fatal("historical quote was dimmed as a disabled control")
	}
	if err := tt.Click("Show full quote"); err != nil {
		t.Fatal(err)
	}
	if _, ok := tt.Find("Collapse quote"); !ok {
		t.Fatal("full historical quote is unreachable")
	}
	if err := tt.Click("Annotation 1"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("Current replacement")
	tt.Key(ui.Ctrl, ui.KeyEnter)
	if st.Notes()[0].Comment != "Current replacement" {
		t.Fatal("changed source blocked explicit comment replacement")
	}
	tt.Advance(time.Second)
	if tt.FrameRequested() {
		t.Fatal("reduced-motion review continued animating")
	}
}

func TestReviewEditMotionKeepsCardsSeparated(t *testing.T) {
	d := document(t, "v1")
	var st annotation.State
	st.Reset(d)
	_, _ = st.Add(selected("first", 0, 4), "First comment")
	_, _ = st.Add(selected("second", 0, 4), "Second comment")
	tt := testkit.New(t, func() {
		annotation.Review(&st, d, annotation.ReviewOptions{})
	}, testkit.WithSize(420, 900))
	tt.SetLocale("en")
	separated := func() {
		t.Helper()
		first, ok := tt.Find("Annotation card 1")
		second, ok2 := tt.Find("Annotation card 2")
		if !ok || !ok2 || first.Y+first.H > second.Y {
			t.Fatalf("cards overlap during editing motion: %v, %v", first, second)
		}
	}
	if err := tt.Click("Annotation 1"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(200 * time.Millisecond)
	tt.Type(" edited")
	tt.Key(0, ui.KeyEscape)
	separated()
	tt.Advance(40 * time.Millisecond)
	separated()
	tt.Advance(time.Second)
	if tt.FrameRequested() {
		t.Fatal("review motion did not settle")
	}
}

func TestChangedSourceNoticePrecedesRetainedNotes(t *testing.T) {
	original := document(t, "v1")
	var st annotation.State
	st.Reset(original)
	_, _ = st.Add(selected("first", 0, 4), "Keep the original meaning")
	current := document(t, "v2")
	tt := testkit.New(t, func() {
		annotation.Review(&st, current, annotation.ReviewOptions{})
	}, testkit.WithSize(420, 900), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	notice, ok := tt.Find("The document changed. Notes still belong to their original version.")
	card, ok2 := tt.Find("Annotation card 1")
	if !ok || !ok2 || notice.Y+notice.H > card.Y {
		t.Fatal("source-change explanation follows editable feedback")
	}
}

func TestBusyReviewKeepsEditingAndDetachedSubmission(t *testing.T) {
	d := document(t, "v1")
	var st annotation.State
	st.Reset(d)
	if _, err := st.Add(selected("first", 0, 4), "Original comment"); err != nil {
		t.Fatal(err)
	}
	st.SetMessage("Overall opinion")
	busy := ui.NewSignal(false)
	readOnly := ui.NewSignal(false)
	var submitted []annotation.Feedback
	tt := testkit.New(t, func() {
		annotation.Review(&st, d, annotation.ReviewOptions{
			Busy:     busy.Get,
			ReadOnly: readOnly.Get,
			OnSubmit: func(f annotation.Feedback) {
				submitted = append(submitted, f)
				busy.Set(true)
			},
		})
	}, testkit.WithSize(420, 900), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	if err := tt.Click("Submit feedback"); err != nil {
		t.Fatal(err)
	}
	_ = tt.Click("Submit feedback")
	if len(submitted) != 1 || len(submitted[0].Notes) != 1 {
		t.Fatal("busy state allowed a duplicate or empty submission")
	}
	if err := tt.Click("Annotation 1"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("Edited while busy")
	tt.Key(ui.Ctrl, ui.KeyEnter)
	if st.Notes()[0].Comment != "Edited while busy" || submitted[0].Notes[0].Comment != "Original comment" || st.Message() != "Overall opinion" {
		t.Fatal("busy editing cleared current input or mutated an earlier submission")
	}
	readOnly.Set(true)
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

func TestBlackReviewSelectionPreservesContentHorizontalBounds(t *testing.T) {
	for _, dir := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		name := "LTR"
		if dir == ui.RightToLeft {
			name = "RTL"
		}
		t.Run(name, func(t *testing.T) {
			d := document(t, "v1")
			var st annotation.State
			st.Reset(d)
			_, _ = st.Add(selected("first", 0, 10), "First comment")
			_, _ = st.Add(selected("second", 0, 10), "Second comment")

			tt := testkit.New(t, func() {
				ui.Column().Direction(dir).Style(s.Width(s.Fill)).Children(func() {
					annotation.Review(&st, d, annotation.ReviewOptions{})
				})
			}, testkit.WithSize(780, 900), testkit.WithMode(theme.AppearanceBlack), testkit.WithReduceMotion(true))
			tt.SetLocale("en")

			boundsOf := func(quoteLabel, commentLabel string) (ui.Rect, ui.Rect) {
				t.Helper()
				q, ok := tt.AccessByRole(ui.RoleButton, quoteLabel)
				if !ok {
					t.Fatalf("missing quote button %q", quoteLabel)
				}
				c, ok := tt.AccessByRole(ui.RoleButton, commentLabel)
				if !ok {
					t.Fatalf("missing comment button %q", commentLabel)
				}
				return q.Bounds, c.Bounds
			}

			// Initially note 2 is selected and note 1 is unselected.
			q1Before, c1Before := boundsOf("Locate source for annotation 1", "Annotation 1")
			q2Before, c2Before := boundsOf("Locate source for annotation 2", "Annotation 2")

			if err := tt.Click("Locate source for annotation 1"); err != nil {
				t.Fatal(err)
			}

			q1After, c1After := boundsOf("Locate source for annotation 1", "Annotation 1")
			q2After, c2After := boundsOf("Locate source for annotation 2", "Annotation 2")

			if q1Before.X != q1After.X || q1Before.W != q1After.W || c1Before.X != c1After.X || c1Before.W != c1After.W {
				t.Fatalf("%s: selecting note 1 shifted its content: quote %+v->%+v comment %+v->%+v", name, q1Before, q1After, c1Before, c1After)
			}
			if q2Before.X != q2After.X || q2Before.W != q2After.W || c2Before.X != c2After.X || c2Before.W != c2After.W {
				t.Fatalf("%s: deselecting note 2 shifted its content: quote %+v->%+v comment %+v->%+v", name, q2Before, q2After, c2Before, c2After)
			}
		})
	}
}
