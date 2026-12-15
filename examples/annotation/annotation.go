// Package annotationexamples contains canonical, compilable Mila UI text annotation usage examples.
package annotationexamples

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/annotation"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/prop"
)

// Model holds host-owned document versions and annotation state for one window.
type Model struct {
	Notes        annotation.State
	Document     *annotation.Document
	Current      *ui.Signal[*annotation.Document]
	NextDocument *annotation.Document
}

// NewModel creates a sample annotation document initialized with a fresh State.
func NewModel() (*Model, error) {
	doc, err := annotation.NewDocument("release-note", "v1", []annotation.Paragraph{
		{ID: "title", Heading: 2, Spans: []ui.Span{{Text: "Release Notes"}}},
		{ID: "opening", Spans: []ui.Span{{Text: "Customers will gradually receive the new reports this week."}}},
		{ID: "closing", Spans: []ui.Span{{Text: "Existing exports keep working without manual migration."}}},
	})
	if err != nil {
		return nil, err
	}
	next, err := annotation.NewDocument("release-note", "v2", []annotation.Paragraph{
		{ID: "title", Heading: 2, Spans: []ui.Span{{Text: "Release Notes"}}},
		{ID: "opening", Spans: []ui.Span{{Text: "Updated rollout schedule: reports arrive in two phases."}}},
		{ID: "closing", Spans: []ui.Span{{Text: "Existing exports keep working without manual migration."}}},
	})
	if err != nil {
		return nil, err
	}
	m := &Model{
		Document:     doc,
		Current:      ui.NewSignal(doc),
		NextDocument: next,
	}
	m.Notes.Reset(doc)
	return m, nil
}

// NewRichModel creates a document with mixed bold and italic spans and a cross-paragraph note.
func NewRichModel() (*Model, error) {
	doc, err := annotation.NewDocument("release-note", "v1", []annotation.Paragraph{
		{ID: "title", Heading: 2, Spans: []ui.Span{{Text: "Release Notes"}}},
		{ID: "opening", Spans: []ui.Span{
			{Text: "Rollout covers "},
			{Text: "staged workspaces", Style: style.FontWeight(600)},
			{Text: " before general availability."},
		}},
		{ID: "details", Spans: []ui.Span{
			{Text: "Audit logs preserve original revision metadata.", Style: style.Italic(true)},
		}},
	})
	if err != nil {
		return nil, err
	}
	m := &Model{Document: doc, Current: ui.NewSignal(doc)}
	m.Notes.Reset(doc)
	_, _ = m.Notes.Add(annotation.Range{
		Start: annotation.Position{Paragraph: "opening", Offset: 0},
		End:   annotation.Position{Paragraph: "details", Offset: 10},
	}, "Clarify staged rollout criteria.")
	return m, nil
}

// TextAnnotation01 demonstrates floating selection annotation paired with a review panel.
//
//mila:example TextAnnotation-01
func TextAnnotation01(model *Model, submitFeedback func(annotation.Feedback)) {
	// Outside View: build model.Document via annotation.NewDocument and call model.Notes.Reset(doc).
	// Reader and Review may live in different host surfaces.
	ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(20)).Children(func() {
		annotation.Reader(&model.Notes, model.Document, annotation.ReaderOptions{
			Embedded: false,
			Label:    prop.Str("Release notes"),
		})
		annotation.Review(&model.Notes, model.Document, annotation.ReviewOptions{
			OnSubmit: submitFeedback, // Host owns saving and sending; current notes stay intact.
		})
	})
}

// TextAnnotation02 demonstrates embedded inline selection editing inside a constrained host card.
//
//mila:example TextAnnotation-02
func TextAnnotation02(model *Model, submitFeedback func(annotation.Feedback)) {
	// Outside View: prepare model.Document via annotation.NewDocument and bind model.Notes.
	ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(20)).Children(func() {
		annotation.Reader(&model.Notes, model.Document, annotation.ReaderOptions{
			Embedded: true,
			Label:    prop.Str("Release notes"),
		})
		annotation.Review(&model.Notes, model.Document, annotation.ReviewOptions{
			OnSubmit: submitFeedback,
		})
	})
}

// TextAnnotation03 demonstrates reviewing collected notes and submitting structured feedback.
//
//mila:example TextAnnotation-03
func TextAnnotation03(model *Model, submitFeedback func(annotation.Feedback)) {
	// Outside View: populate notes via user selection or model.Notes.Add(range, comment).
	// Selection and collection do not submit; OnSubmit leaves current notes intact.
	ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(20)).Children(func() {
		annotation.Reader(&model.Notes, model.Document, annotation.ReaderOptions{
			Embedded: false,
			Label:    prop.Str("Release notes"),
		})
		annotation.Review(&model.Notes, model.Document, annotation.ReviewOptions{
			OnSubmit: submitFeedback,
		})
	})
}

// TextAnnotation04 demonstrates annotating rich styled paragraphs spanning multiple blocks.
//
//mila:example TextAnnotation-04
func TextAnnotation04(model *Model, submitFeedback func(annotation.Feedback)) {
	// Outside View: supply styled ui.Span slices on annotation.Paragraph entries.
	ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(20)).Children(func() {
		annotation.Reader(&model.Notes, model.Document, annotation.ReaderOptions{
			Embedded: false,
			Label:    prop.Str("Styled document"),
		})
		annotation.Review(&model.Notes, model.Document, annotation.ReviewOptions{
			OnSubmit: submitFeedback,
		})
	})
}

// TextAnnotation05 demonstrates overlapping annotation ranges within the same paragraph.
//
//mila:example TextAnnotation-05
func TextAnnotation05(model *Model, submitFeedback func(annotation.Feedback)) {
	// Outside View: add overlapping annotation.Range entries with model.Notes.Add.
	ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(20)).Children(func() {
		annotation.Reader(&model.Notes, model.Document, annotation.ReaderOptions{
			Embedded: false,
			Label:    prop.Str("Overlapping notes"),
		})
		annotation.Review(&model.Notes, model.Document, annotation.ReviewOptions{
			OnSubmit: submitFeedback,
		})
	})
}

// TextAnnotation06 demonstrates document revision guarding when the underlying text changes.
//
//mila:example TextAnnotation-06
func TextAnnotation06(model *Model, submitFeedback func(annotation.Feedback)) {
	// Retain model.Current (*ui.Signal[*annotation.Document]) and model.Notes on the window model.
	// Replacing model.Current with a newer revision disables stale feedback submission.
	ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(16)).Children(func() {
		button.Button("Load next revision", button.Options{
			Style: button.Style{Size: button.Small, Variant: button.Neutral},
		}).OnClick(func() {
			model.Current.Set(model.NextDocument)
		})
		annotation.Reader(&model.Notes, model.Current.Get, annotation.ReaderOptions{
			Embedded: false,
			Label:    prop.Str("Versioned document"),
		})
		annotation.Review(&model.Notes, model.Current.Get, annotation.ReviewOptions{
			OnSubmit: submitFeedback,
		})
	})
}
