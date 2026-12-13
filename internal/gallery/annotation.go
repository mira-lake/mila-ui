package gallery

import (
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/annotation"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/theme"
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
	Index    int
	Language string
	Embedded bool
	Notes    annotation.State
	Document *ui.Signal[*annotation.Document]
	Next     *annotation.Document
	Receipt  *ui.Signal[string]
	code     exampleCodeCache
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
		paragraphs[1].Spans = []ui.Span{{Text: text("annotationRichStart")}, {Text: text("annotationRichStrong"), Style: style.FontWeight(600)}, {Text: text("annotationRichEnd")}}
		paragraphs[2].Spans = []ui.Span{{Text: text("annotationRichItem"), Style: style.Italic(true)}}
	}
	doc, _ := annotation.NewDocument("release-note", "v1", paragraphs)
	changed := append([]annotation.Paragraph(nil), paragraphs...)
	changed[1].Spans = []ui.Span{{Text: text("annotationNextOpening")}}
	d.Next, _ = annotation.NewDocument("release-note", "v2", changed)
	d.Notes.Reset(doc)
	if d.Document == nil {
		d.Document = ui.NewSignal(doc)
		d.Receipt = ui.NewSignal("")
	} else {
		d.Document.Set(doc)
		d.Receipt.Set("")
	}
	rangeFor := func(id string, from, to int) annotation.Range {
		return annotation.Range{Start: annotation.Position{Paragraph: id, Offset: from}, End: annotation.Position{Paragraph: id, Offset: to}}
	}
	openingText := text("annotationDemoOpening")
	opening := utf8.RuneCountInString(openingText)
	if d.Index == 1 {
		_ = d.Notes.Select(doc, rangeFor("opening", 0, opening))
		return
	}
	if d.Index >= 2 {
		if d.Index == 3 {
			_, _ = d.Notes.Add(annotation.Range{Start: annotation.Position{Paragraph: "opening", Offset: 0}, End: annotation.Position{Paragraph: "details", Offset: utf8.RuneCountInString(text("annotationRichItem"))}}, text("annotationCommentChange"))
		} else {
			_, _ = d.Notes.Add(rangeFor("opening", 0, opening), text("annotationCommentChange"))
		}
		if d.Index == 4 {
			_, _ = d.Notes.Add(rangeFor("opening", annotationOverlapStart(openingText), opening), text("annotationCommentKeep"))
		} else {
			_, _ = d.Notes.Add(rangeFor("closing", 0, utf8.RuneCountInString(text("annotationDemoClosing"))), text("annotationCommentKeep"))
		}
	}
}

func annotationOverlapStart(s string) int {
	for _, anchor := range []string{"逐步", "gradually"} {
		if idx := strings.Index(s, anchor); idx > 0 {
			return utf8.RuneCountInString(s[:idx])
		}
	}
	runes := []rune(s)
	start := max(1, len(runes)/2)
	for start < len(runes) && runes[start] == ' ' {
		start++
	}
	return min(start, max(1, len(runes)-1))
}

func renderAnnotation(d *annotationDemo, preview bool) {
	c := ui.Current()
	if preview {
		ui.ScrollView().Key("excerpt").Style(style.Width(style.Fill), style.MaxHeight(150)).Children(func() {
			annotation.Reader(&d.Notes, nil, annotation.ReaderOptions{DocumentFunc: d.Document.Get, ReadOnly: true, FontSize: 13})
		})
		ui.Text(galleryText(c.Locale(), "annotationExcerpt")).Style(style.FontSize(11), style.TextColor(style.Palette.TextMuted))
		return
	}
	size := c.Size()
	ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.MaxWidth(780), style.Gap(20)).Children(func() {
		doc := ui.Column().Key("document").Style(style.Width(style.Fill), style.MinWidth(0))
		doc.Style(theme.Style(func(tok *theme.Tokens) style.Attr {
			if tok.Mode == theme.AppearanceBlack {
				return style.Attr{}
			}
			padding := float32(20)
			if size.Get().Width < 600 {
				padding = 12
			}
			return style.Of(style.Padding(padding), style.Radius(tok.Radius.Card), style.Background(tok.Surface.Base))
		}))
		doc.Children(func() {
			annotation.Reader(&d.Notes, nil, annotation.ReaderOptions{DocumentFunc: d.Document.Get, Embedded: d.Embedded, Label: galleryText(c.Locale(), "annotationDocumentLabel")})
		})
		annotation.Review(&d.Notes, nil, annotation.ReviewOptions{DocumentFunc: d.Document.Get, OnSubmit: func(feedback annotation.Feedback) {
			d.Receipt.Set(galleryText(c.Locale(), "annotationCollected", map[string]any{"count": len(feedback.Notes)}))
		}})
	})
}

func annotationUsage(d *annotationDemo) string {
	cacheKey := annotationCodeKey{Index: d.Index, Embedded: d.Embedded}
	if d.code.matches(cacheKey) {
		return d.code.text
	}
	return d.code.store(cacheKey, fmt.Sprintf(`// Retain the prepared document and notes with their owner/window.
document, err := annotation.NewDocument("document", "v1", []annotation.Paragraph{
    {ID: "intro", Spans: []ui.Span{{Text: "Read this passage."}}},
})
if err != nil { return err }
var notes annotation.State
notes.Reset(document)
// In View; Reader and Review may live in different host surfaces.
annotation.Reader(&notes, document, annotation.ReaderOptions{
    Embedded: %t,
})
annotation.Review(&notes, document, annotation.ReviewOptions{
    OnSubmit: submitFeedback, // Host owns saving and any actual request.
})
// Selection and collection do not submit. OnSubmit leaves current notes intact.
// A host source adapter supplies stable paragraph IDs and native rich spans.`, d.Embedded))
}

func (s *State) annotationSections(i int) documentDetail {
	d := s.Annotations.owner(i, false, s.Browser.ModuleStageOnly, s.locale)
	return documentDetail{
		Stages: []documentStage{{
			ID:      "usage",
			Title:   galleryText(s.locale, "annotationUsage"),
			Preview: func(_ float32) { renderAnnotation(d, false) },
			Settings: func() {
				c := ui.Current()
				ui.Row().Style(style.Wrap(true), style.Gap(8)).Children(func() {
					button.Button(galleryText(c.Locale(), "annotationReset"), button.Options{Style: button.Style{Size: button.Small, Variant: button.Quiet}}).OnClick(d.reset)
					if i == 5 {
						button.Button(galleryText(c.Locale(), "annotationNextVersion"), button.Options{Style: button.Style{Size: button.Small}}).OnClick(func() { d.Document.Set(d.Next) })
					}
				})
			},
			Feedback: func() {
				ui.Show(textDiffers(d.Receipt, ""), func() { ui.Text(d.Receipt).Role(ui.RoleStatus) })
			},
		}},
		Code: annotationUsage(d),
	}
}

func annotationCatalogEntry(i int) CatalogEntry {
	id := annotationIDs[i]
	key := "catalog_" + strings.ReplaceAll(id, "-", "_")
	return CatalogEntry{Index: 430 + i, ID: id, Name: galleryText("zh-Hans", key+"_name"), ShortName: galleryText("zh-Hans", key+"_name"), Purpose: galleryText("zh-Hans", key+"_purpose"), NavigationGroup: "专业组件", NavigationModule: "文本批注", Category: "阅读与媒体", Topic: "text-annotation", Guide: "annotation", sourceFile: "annotation.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame, render: func(s *State, size demoSize) {
		s.renderDocumentDetail(s.annotationSections(i), size.ContentWidth)
	}, sections: func(s *State) documentDetail { return s.annotationSections(i) }}
}
