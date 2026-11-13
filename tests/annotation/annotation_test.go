package annotation_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/annotation"
)

func document(t *testing.T, revision string) *annotation.Document {
	t.Helper()
	d, err := annotation.NewDocument("document", revision, []annotation.Paragraph{
		{ID: "first", Spans: []ui.Span{{Text: "Same "}, {Text: "text.", Weight: 600}}},
		{ID: "second", Spans: []ui.Span{{Text: "Same text. 中文 e\u0301 👩‍💻\r\n"}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func selected(paragraph string, from, to int) annotation.Range {
	return annotation.Range{Start: annotation.Position{Paragraph: paragraph, Offset: from}, End: annotation.Position{Paragraph: paragraph, Offset: to}}
}

func TestExactSourceAndDetachedFeedback(t *testing.T) {
	d := document(t, "v1")
	var s annotation.State
	s.Reset(d)
	note, err := s.Add(selected("second", 0, 10), "Keep this passage.")
	if err != nil || note.Quote != "Same text." || note.Range.Start.Paragraph != "second" {
		t.Fatalf("wrong repeated occurrence: %+v, %v", note, err)
	}
	notes := s.Notes()
	notes[0].Comment = "mutated"
	if s.Notes()[0].Comment != "Keep this passage." {
		t.Fatal("notes exposed mutable state")
	}
	s.Message = "Overall opinion"
	feedback, err := s.Feedback(d)
	if err != nil || feedback.DocumentID != "document" || feedback.Revision != "v1" || len(feedback.Notes) != 1 {
		t.Fatalf("bad feedback: %+v, %v", feedback, err)
	}
	feedback.Notes[0].Comment = "detached"
	if !s.Update(note.ID, "") {
		t.Fatal("could not edit comment")
	}
	feedback, err = s.Feedback(d)
	if err != nil || len(feedback.Notes) != 0 || s.Notes()[0].Comment != "" {
		t.Fatal("blank editing comment was lost or sent")
	}
	s.Message = ""
	if _, err = s.Feedback(d); err == nil {
		t.Fatal("blank feedback submitted")
	}
	if !s.Remove(note.ID) || s.Remove(note.ID) || s.Notes() != nil {
		t.Fatal("remove did not release one note")
	}
}

func TestCrossParagraphUnicodeAndVersionBinding(t *testing.T) {
	d := document(t, "v1")
	r := annotation.Range{Start: annotation.Position{Paragraph: "first", Offset: 5}, End: annotation.Position{Paragraph: "second", Offset: 12}}
	quote, err := d.Quote(r)
	if err != nil || quote != "text.\n\nSame text. 中" {
		t.Fatalf("wrong cross-paragraph quote: %q, %v", quote, err)
	}
	var s annotation.State
	s.Reset(d)
	if err := s.Select(d, r); err != nil {
		t.Fatal(err)
	}
	s.Draft = "Change the second occurrence."
	note, err := s.Collect()
	if err != nil || note.Quote != quote || s.Draft != "" {
		t.Fatal("selection did not collect")
	}
	if _, err := s.Feedback(document(t, "v2")); !errors.Is(err, annotation.ErrDocumentChanged) {
		t.Fatal("notes attached to a new revision")
	}
	changed, err := annotation.NewDocument("document", "v1", []annotation.Paragraph{{ID: "first", Spans: []ui.Span{{Text: "Different source"}}}})
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Select(changed, selected("first", 0, 4)); !errors.Is(err, annotation.ErrDocumentChanged) {
		t.Fatal("same revision with changed content bypassed validation")
	}
	if len(s.Notes()) != 1 {
		t.Fatal("source conflict discarded previous notes")
	}
	s.Reset(document(t, "v2"))
	newNote, err := s.Add(selected("first", 0, 4), "New note")
	if err != nil || newNote.ID <= note.ID {
		t.Fatal("reset reused note identity")
	}
}

func TestDocumentSnapshotAndValidation(t *testing.T) {
	spans := []ui.Span{{Text: "Original"}}
	d, err := annotation.NewDocument("id", "v1", []annotation.Paragraph{{ID: "p", Spans: spans}})
	if err != nil {
		t.Fatal(err)
	}
	spans[0].Text = "mutated"
	if quote, err := d.Quote(selected("p", 0, 8)); err != nil || quote != "Original" {
		t.Fatal("document exposed caller span slice")
	}
	for _, paragraphs := range [][]annotation.Paragraph{
		nil, {{ID: ""}}, {{ID: "p"}, {ID: "p"}}, {{ID: "p", Spans: []ui.Span{{Text: "\xff"}}}}, {{ID: "p", Spans: []ui.Span{{Text: strings.Repeat("x", (256<<10)+1)}}}},
	} {
		if _, err := annotation.NewDocument("id", "v1", paragraphs); err == nil {
			t.Fatal("invalid document accepted")
		}
	}
	var s annotation.State
	s.Reset(d)
	for _, r := range []annotation.Range{selected("unknown", 0, 1), selected("p", -1, 2), selected("p", 1, 1), selected("p", 0, 9)} {
		if _, err := s.Add(r, "comment"); err == nil {
			t.Fatal("invalid selection accepted")
		}
	}
	if _, err := s.Add(selected("p", 0, 3), "  \n"); err == nil {
		t.Fatal("blank comment accepted")
	}
}
