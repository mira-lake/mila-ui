package gallery

import (
	"strings"
	"unicode/utf8"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/annotation"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var annotationIDs = []string{"text-annotation-selection", "text-annotation-embedded", "text-annotation-review", "text-annotation-rich", "text-annotation-overlap", "text-annotation-version"}
var annotationCodes = []string{"TextAnnotation-01", "TextAnnotation-02", "TextAnnotation-03", "TextAnnotation-04", "TextAnnotation-05", "TextAnnotation-06"}

func annotationIndex(id string) int { return stringIndex(annotationIDs, id) }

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
	Document       *ui.Signal[*annotation.Document]
	Next           *annotation.Document
	SubmittedCount *ui.Signal[int] // -1 before submission, 0 for overall feedback alone.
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
		d.SubmittedCount = ui.NewSignal(-1)
	} else {
		d.Document.Set(doc)
		d.SubmittedCount.Set(-1)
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
			annotation.Reader(&d.Notes, d.Document.Get, annotation.ReaderOptions{ReadOnly: prop.True, FontSize: 13})
		})
		ui.Text(galleryText(c.Locale(), "annotationExcerpt")).Style(style.FontSize(11), style.TextColor(style.Palette.TextMuted))
		return
	}
	size := c.Size()
	ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.MaxWidth(780), style.Gap(20)).Children(func() {
		renderDoc := func() {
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
				annotation.Reader(&d.Notes, d.Document.Get, annotation.ReaderOptions{Embedded: d.Embedded, Label: prop.Str(galleryText(c.Locale(), "annotationDocumentLabel"))})
			})
		}
		if d.Index == 5 && !d.Embedded {
			ui.Column().Key("version-document").Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(theme.SpaceControl)).Children(func() {
				ui.Row().Key("version-actions").Style(style.Width(style.Fill), style.Wrap(true), style.Gap(theme.SpaceControl), style.Align(style.Center)).Children(func() {
					button.Button(galleryText(c.Locale(), "annotationNextVersion"), button.Options{Style: button.Style{Size: button.Small}}).OnClick(func() { d.Document.Set(d.Next) })
				})
				renderDoc()
			})
		} else {
			renderDoc()
		}
		if d.Index == 2 {
			ui.Column().Key("review-block").Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(theme.SpaceInline)).Children(func() {
				annotation.Review(&d.Notes, d.Document.Get, annotation.ReviewOptions{OnSubmit: func(feedback annotation.Feedback) {
					d.SubmittedCount.Set(len(feedback.Notes))
				}})
				ui.Column().Key("submission-receipt").Style(style.Width(style.Fill), style.MinWidth(0), style.MinHeight(func() float32 {
					return theme.TokensOf().Get().Typography.Caption * 1.5
				})).Children(func() {
					ui.Show(func() bool { return d.SubmittedCount.Get() >= 0 }, func() {
						ui.Text(func() string {
							return galleryText(c.Locale(), "annotationCollected", map[string]any{"count": d.SubmittedCount.Get()})
						}).Role(ui.RoleStatus).Style(
							theme.TextRoleStyle(theme.TextCaption),
							style.TextColor(theme.Color(func(t *theme.Tokens) style.Color { return t.Text.Secondary })),
							style.TextAlign(style.End),
							style.Width(style.Fill),
						)
					})
				})
			})
		} else {
			annotation.Review(&d.Notes, d.Document.Get, annotation.ReviewOptions{OnSubmit: func(feedback annotation.Feedback) {
				d.SubmittedCount.Set(len(feedback.Notes))
			}})
		}
	})
}

func (s *State) annotationSections(i int) documentDetail {
	d := s.Annotations.owner(i, false, s.Browser.ModuleStageOnly, s.locale)
	title := "annotationUsage"
	if i == 5 {
		title = "annotationVersionUsage"
	}
	var feedback func()
	if i != 2 {
		feedback = func() {
			c := ui.Current()
			ui.Show(func() bool { return d.SubmittedCount.Get() >= 0 }, func() {
				ui.Text(func() string {
					return galleryText(c.Locale(), "annotationCollected", map[string]any{"count": d.SubmittedCount.Get()})
				}).Role(ui.RoleStatus)
			})
		}
	}
	return documentDetail{
		Stages: []documentStage{{
			ID:      "usage",
			Title:   galleryText(s.locale, title),
			Preview: func(_ float32) { renderAnnotation(d, false) },
			Settings: func() {
				c := ui.Current()
				ui.Row().Style(style.Wrap(true), style.Gap(8)).Children(func() {
					button.Button(galleryText(c.Locale(), "annotationReset"), button.Options{Style: button.Style{Size: button.Small, Variant: button.Quiet}}).OnClick(d.reset)
				})
			},
			Feedback: feedback,
		}},
		Code: compiledExample(annotationCodes[i]),
	}
}

func annotationCatalogEntry(i int) CatalogEntry {
	id := annotationIDs[i]
	key := "catalog_" + strings.ReplaceAll(id, "-", "_")
	return CatalogEntry{Index: 430 + i, ID: id, Name: galleryText("zh-Hans", key+"_name"), ShortName: galleryText("zh-Hans", key+"_name"), Purpose: galleryText("zh-Hans", key+"_purpose"), NavigationGroup: "专业组件", NavigationModule: "文本批注", Category: "阅读与媒体", Topic: "text-annotation", Guide: "annotation", sourceFile: "annotation.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame, sections: func(s *State) documentDetail { return s.annotationSections(i) }}
}
