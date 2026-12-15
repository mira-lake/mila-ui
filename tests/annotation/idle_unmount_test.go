package annotation_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/annotation"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestAnnotationZeroIdleRepaintsAndCleanUnmount(t *testing.T) {
	doc, err := annotation.NewDocument("release-plan", "v1", []annotation.Paragraph{
		{ID: "p1", Heading: 2, Spans: []ui.Span{{Text: "Release Summary"}}},
		{ID: "p2", Spans: []ui.Span{{Text: "Verify startup latency and teardown stability before tagging."}}},
		{ID: "p3", Spans: []ui.Span{{Text: "Record any follow-up items in the review panel."}}},
	})
	if err != nil {
		t.Fatal(err)
	}

	mounted := ui.NewSignal(true)
	var st annotation.State
	st.Reset(doc)
	if _, err := st.Add(annotation.Range{
		Start: annotation.Position{Paragraph: "p2", Offset: 0},
		End:   annotation.Position{Paragraph: "p2", Offset: 14},
	}, "Confirm benchmark baseline."); err != nil {
		t.Fatal(err)
	}

	h := testkit.New(t, func() {
		ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Gap(12), s.Padding(12)).Children(func() {
			ui.Show(mounted, func() {
				ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Gap(12)).Children(func() {
					annotation.Reader(&st, doc, annotation.ReaderOptions{
						Label: prop.Str("Document reader"),
					}).Style(s.Grow(1)).Key("annotation-reader-idle")
					annotation.Review(&st, doc, annotation.ReviewOptions{
						Title:    prop.Str("Review notes"),
						OnSubmit: func(annotation.Feedback) {},
					}).Style(s.Width(280)).Key("annotation-review-idle")
				})
			})
		})
	}, testkit.WithSize(820, 480))

	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)

	// Select a range, draft and collect a note, and locate it in review.
	if err := st.Select(doc, annotation.Range{
		Start: annotation.Position{Paragraph: "p3", Offset: 0},
		End:   annotation.Position{Paragraph: "p3", Offset: 19},
	}); err != nil {
		t.Fatal(err)
	}
	st.SetDraft("Add owner for follow-ups.")
	h.SettleFrames(2)
	note, err := st.Collect()
	if err != nil {
		t.Fatal(err)
	}
	st.LocateNote(note.ID)
	h.Frame()
	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)

	// Open a selection draft and verify clean unmount while interactive.
	if err := st.Select(doc, annotation.Range{
		Start: annotation.Position{Paragraph: "p2", Offset: 15},
		End:   annotation.Position{Paragraph: "p2", Offset: 22},
	}); err != nil {
		t.Fatal(err)
	}
	st.SetDraft("Pending note")
	h.SettleFrames(2)
	testkit.AssertCleanUnmount(t, h, mounted)
	st.Cancel()
}
