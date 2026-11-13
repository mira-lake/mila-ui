package gallery

import (
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/annotation"
	"github.com/mira-lake/mila-ui/ui/button"
)

var annotationIDs = []string{"text-annotation-selection", "text-annotation-embedded", "text-annotation-review", "text-annotation-rich", "text-annotation-overlap", "text-annotation-version"}

func annotationIndex(id string) int { return slices.Index(annotationIDs, id) }

type annotationFamily struct{ Forms, Previews, Modules [6]*annotationDemo }

func (f *annotationFamily) owner(i int, preview, module bool, language string) *annotationDemo {
	owners := &f.Forms
	if preview {
		owners = &f.Previews
	}
	if module {
		owners = &f.Modules
	}
	if owners[i] == nil {
		d := &annotationDemo{Index: i, Language: language, Embedded: i == 1 || module}
		d.reset()
		owners[i] = d
	}
	return owners[i]
}

type annotationDemo struct {
	Index          int
	Language       string
	Embedded       bool
	Notes          annotation.State
	Document, Next *annotation.Document
	Receipt        string
	code           exampleCodeCache[annotationCodeKey]
}

type annotationCodeKey struct {
	Index    int
	Embedded bool
}

func (d *annotationDemo) reset() {
	text := func(key string) string { return galleryText(d.Language, key) }
	paragraphs := []annotation.Paragraph{
		{ID: "title", Heading: 2, Spans: []ui.Span{{Text: text("annotationDemoTitle")}}},
		{ID: "opening", Spans: []ui.Span{{Text: text("annotationDemoOpening")}}},
		{ID: "details", Spans: []ui.Span{{Text: text("annotationDemoDetails")}}},
		{ID: "closing", Spans: []ui.Span{{Text: text("annotationDemoClosing")}}},
	}
	if d.Index == 3 {
		paragraphs[1].Spans = []ui.Span{{Text: text("annotationRichStart")}, {Text: text("annotationRichStrong"), Weight: 600}, {Text: text("annotationRichEnd")}}
		paragraphs[2].Spans = []ui.Span{{Text: text("annotationRichItem"), Italic: true}}
	}
	d.Document, _ = annotation.NewDocument("release-note", "v1", paragraphs)
	changed := append([]annotation.Paragraph(nil), paragraphs...)
	changed[1].Spans = []ui.Span{{Text: text("annotationNextOpening")}}
	d.Next, _ = annotation.NewDocument("release-note", "v2", changed)
	d.Notes.Reset(d.Document)
	d.Receipt = ""
	rangeFor := func(id string, from, to int) annotation.Range {
		return annotation.Range{Start: annotation.Position{Paragraph: id, Offset: from}, End: annotation.Position{Paragraph: id, Offset: to}}
	}
	opening := utf8.RuneCountInString(text("annotationDemoOpening"))
	if d.Index == 1 {
		_ = d.Notes.Select(d.Document, rangeFor("opening", 0, opening))
		return
	}
	if d.Index >= 2 {
		if d.Index == 3 {
			_, _ = d.Notes.Add(annotation.Range{Start: annotation.Position{Paragraph: "opening", Offset: 0}, End: annotation.Position{Paragraph: "details", Offset: utf8.RuneCountInString(text("annotationRichItem"))}}, text("annotationCommentChange"))
		} else {
			_, _ = d.Notes.Add(rangeFor("opening", 0, opening), text("annotationCommentChange"))
		}
		if d.Index == 4 {
			_, _ = d.Notes.Add(rangeFor("opening", max(1, opening/2), opening), text("annotationCommentKeep"))
		} else {
			_, _ = d.Notes.Add(rangeFor("closing", 0, utf8.RuneCountInString(text("annotationDemoClosing"))), text("annotationCommentKeep"))
		}
	}
}

func renderAnnotation(c *ui.Context, d *annotationDemo, preview bool) {
	if preview {
		ui.Scroll(c.Key("excerpt")).FillWidth().MaxHeight(150).Children(func() {
			annotation.Reader(c.Key("reader"), &d.Notes, d.Document, annotation.ReaderOptions{ReadOnly: true, FontSize: 13})
		})
		ui.Text(c, galleryText(c.Locale(), "annotationExcerpt")).FontSize(11).TextColor(c.Theme().TextMuted)
		return
	}
	padding := float32(20)
	w, _ := c.Size()
	if w < 600 {
		padding = 12
	}
	ui.Column(c).FillWidth().MinWidth(0).MaxWidth(780).Gap(20).Children(func() {
		ui.Column(c.Key("document")).FillWidth().MinWidth(0).Padding(padding).Radius(14).Border(1, c.Theme().Border).Background(c.Theme().Surface).Children(func() {
			annotation.Reader(c.Key("reader"), &d.Notes, d.Document, annotation.ReaderOptions{Embedded: d.Embedded, Label: galleryText(c.Locale(), "annotationDocumentLabel")})
		})
		annotation.Review(c.Key("review"), &d.Notes, d.Document, annotation.ReviewOptions{OnSubmit: func(feedback annotation.Feedback) {
			d.Receipt = galleryText(c.Locale(), "annotationCollected", map[string]any{"count": len(feedback.Notes)})
		}})
	})
}

func annotationUsage(d *annotationDemo) string {
	return d.code.get(annotationCodeKey{Index: d.Index, Embedded: d.Embedded}, func() string {
		return fmt.Sprintf(`// Retain the prepared document and notes with their owner/window.
document, err := annotation.NewDocument("document", "v1", []annotation.Paragraph{
    {ID: "intro", Spans: []ui.Span{{Text: "Read this passage."}}},
})
if err != nil { return err }
var notes annotation.State
notes.Reset(document)
// In View; Reader and Review may live in different host surfaces.
annotation.Reader(c.Key("reader"), &notes, document, annotation.ReaderOptions{
    Embedded: %t,
})
annotation.Review(c.Key("review"), &notes, document, annotation.ReviewOptions{
    OnSubmit: submitFeedback, // Host owns saving and any actual request.
})
// Selection and collection do not submit. OnSubmit leaves current notes intact.
// A host source adapter supplies stable paragraph IDs and native rich spans.`, d.Embedded)
	})
}

func (s *State) annotationSections(i int) []documentSection {
	d := s.Annotations.owner(i, false, s.Browser.ModuleStageOnly, s.locale)
	return []documentSection{{ID: "usage", Title: galleryText(s.locale, "annotationUsage"), Body: func(c *ui.Context, width float32) {
		inset := float32(0)
		if width < 600 {
			inset = 12
		}
		s.documentExample(c, documentExampleOptions{ID: "usage", Inset: inset, Label: galleryText(c.Locale(), "annotationUsage"), Code: annotationUsage(d), Preview: func() { renderAnnotation(c, d, false) }, Settings: func() {
			ui.Row(c).Wrap().Gap(8).Children(func() {
				button.Button(c.Key("reset"), galleryText(c.Locale(), "annotationReset"), button.ButtonOptions{Style: button.ButtonStyle{Size: button.Small, Variant: button.Quiet}}).OnClick(d.reset)
				if i == 5 {
					button.Button(c.Key("version"), galleryText(c.Locale(), "annotationNextVersion"), button.ButtonOptions{Style: button.ButtonStyle{Size: button.Small}}).OnClick(func() { d.Document = d.Next })
				}
			})
		}, Feedback: func() {
			ui.Text(c, galleryText(c.Locale(), "annotationContract")).FontSize(12).TextColor(c.Theme().TextMuted).LineHeight(1.6)
			if d.Receipt != "" {
				ui.Text(c, d.Receipt).Role(ui.RoleStatus)
			}
		}})
	}}}
}

func annotationCatalogEntry(i int) CatalogEntry {
	id := annotationIDs[i]
	key := "catalog_" + strings.ReplaceAll(id, "-", "_")
	return CatalogEntry{Index: 430 + i, ID: id, Name: galleryText("zh-Hans", key+"_name"), ShortName: galleryText("zh-Hans", key+"_name"), Purpose: galleryText("zh-Hans", key+"_purpose"), NavigationGroup: "专业组件", NavigationModule: "文本批注", Category: "阅读与媒体", Doc: "docs/components/text-annotation.md", Measure: MeasureReading, LivePreview: true, frame: scrollFrame, render: func(s *State, c *ui.Context, size demoSize) {
		for _, section := range s.annotationSections(i) {
			section.Body(c, size.ContentWidth)
		}
	}, sections: func(s *State) []documentSection { return s.annotationSections(i) }}
}
