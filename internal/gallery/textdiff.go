package gallery

import (
	"fmt"
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/textarea"
	"github.com/mira-lake/mila-ui/ui/textdiff"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var textDiffIDs = []string{"text-diff-words", "text-diff-characters", "text-diff-paragraphs", "text-diff-whitespace", "text-diff-empty", "text-diff-large"}

func textDiffIndex(id string) int { return slices.Index(textDiffIDs, id) }

type textDiffFamily struct{ Forms, Previews, Modules [6]*textDiffDemo }

func (f *textDiffFamily) owner(i int, preview, module bool, language string) *textDiffDemo {
	owners := &f.Forms
	if preview {
		owners = &f.Previews
	}
	if module {
		owners = &f.Modules
	}
	if owners[i] == nil {
		owners[i] = newTextDiffDemo(i, language)
	} else {
		owners[i].syncDefaultLocale(i, language)
	}
	return owners[i]
}

type textDiffDemo struct {
	Before, After, Display            string
	seedLocale, seedBefore, seedAfter string
	Granularity                       textdiff.Granularity
	Comparison                        *textdiff.Comparison
	Error                             string
	Scroll                            ui.ScrollState
	code                              exampleCodeCache[textDiffCodeKey]
}

type textDiffCodeKey struct {
	Snapshot *textdiff.Comparison
	Display  string
}

func textDiffDefaultSample(i int, language string) (before, after string) {
	if i == 5 {
		return strings.Repeat(galleryText(language, "textDiffLargeBefore"), 1100),
			strings.Repeat(galleryText(language, "textDiffLargeAfter"), 1100)
	}
	return galleryText(language, fmt.Sprintf("textDiffSample%dBefore", i)),
		galleryText(language, fmt.Sprintf("textDiffSample%dAfter", i))
}

func newTextDiffDemo(i int, language string) *textDiffDemo {
	before, after := textDiffDefaultSample(i, language)
	d := &textDiffDemo{
		Before: before, After: after, Display: "combined",
		seedLocale: language, seedBefore: before, seedAfter: after,
	}
	if i == 1 {
		d.Granularity = textdiff.Characters
	}
	d.compare()
	return d
}

func (d *textDiffDemo) syncDefaultLocale(i int, language string) {
	if language == "" || d.seedLocale == language || d.Before != d.seedBefore || d.After != d.seedAfter {
		return
	}
	before, after := textDiffDefaultSample(i, language)
	d.Before, d.After = before, after
	d.seedLocale, d.seedBefore, d.seedAfter = language, before, after
	d.compare()
}

func (d *textDiffDemo) compare() {
	comparison, err := textdiff.Compare(d.Before, d.After, d.Granularity)
	d.Comparison = comparison
	d.Error = ""
	if err != nil {
		d.Error = err.Error()
	}
}

func renderTextDiff(c *ui.Context, d *textDiffDemo, preview bool) {
	if d.Error != "" {
		ui.Text(c, d.Error).TextColor(c.Theme().Danger).Role(ui.RoleAlert)
		return
	}
	ui.Column(c).FillWidth().Gap(12).Children(func() {
		if !preview {
			ui.Row(c).FillWidth().Wrap().Gap(8).Justify(ui.SpaceBetween).AlignItems(ui.Center).Children(func() {
				options := []picker.SelectOption{{ID: "combined", Label: galleryText(c.Locale(), "textDiffCombined")}, {ID: "original", Label: galleryText(c.Locale(), "textDiffOriginal")}, {ID: "replacement", Label: galleryText(c.Locale(), "textDiffReplacement")}}
				picker.Select(c.Key("display"), &d.Display, options, picker.SelectOptions{Label: galleryText(c.Locale(), "textDiffDisplay")}).Width(140)
				ui.Row(c).Wrap().Gap(6).AlignItems(ui.Center).Children(func() {
					button.CopyButton(c.Key("copy-original"), galleryText(c.Locale(), "textDiffCopyOriginal"), d.Comparison.Original(), button.CopyButtonOptions{Style: button.Style{Size: button.Small, Variant: button.Quiet}})
					button.CopyButton(c.Key("copy-replacement"), galleryText(c.Locale(), "textDiffCopyReplacement"), d.Comparison.Replacement(), button.CopyButtonOptions{Style: button.Style{Size: button.Small, Variant: button.Quiet}})
				})
			})
		}
		mode := textdiff.Combined
		if d.Display == "original" {
			mode = textdiff.OriginalOnly
		}
		if d.Display == "replacement" {
			mode = textdiff.ReplacementOnly
		}
		height := float32(300)
		if preview {
			height = 160
		}
		ui.Scroll(c.Key("scroll")).TrackScroll(&d.Scroll).FillWidth().MaxHeight(height).Children(func() {
			textdiff.View(c.Key("comparison"), d.Comparison, textdiff.Options{Description: galleryText(c.Locale(), "textDiffBody"), Display: mode, FontSize: 16})
		})
		if d.Comparison.Original() == "" && d.Comparison.Replacement() == "" {
			ui.Text(c, galleryText(c.Locale(), "textDiffEmpty")).TextColor(c.Theme().TextMuted)
		}
		if d.Comparison.Coarse() {
			ui.Text(c, galleryText(c.Locale(), "textDiffCoarse")).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(c.Theme().TextMuted)
		}
	})
}

func textDiffUsage(d *textDiffDemo) string {
	key := textDiffCodeKey{Snapshot: d.Comparison, Display: d.Display}
	return d.code.get(key, func() string { return buildTextDiffUsage(d) })
}

func buildTextDiffUsage(d *textDiffDemo) string {
	granularity := "Words"
	if d.Granularity == textdiff.Characters {
		granularity = "Characters"
	}
	display := "Combined"
	if d.Display == "original" {
		display = "OriginalOnly"
	}
	if d.Display == "replacement" {
		display = "ReplacementOnly"
	}
	if d.Comparison == nil {
		return "// Show the comparison error; no valid snapshot is available."
	}
	before, after := "original", "replacement"
	if len(d.Comparison.Original())+len(d.Comparison.Replacement()) <= 4000 {
		before, after = fmt.Sprintf("%q", d.Comparison.Original()), fmt.Sprintf("%q", d.Comparison.Replacement())
	}
	return fmt.Sprintf(`// Compare when the inputs change, outside View. Retain comparison.
comparison, err := textdiff.Compare(%s, %s, textdiff.%s)
if err != nil {
    return err
}
// In View:
textdiff.View(c.Key("comparison"), comparison, textdiff.Options{
    Description: "Text comparison", FontSize: 16, Display: textdiff.%s,
})`, before, after, granularity, display)
}

func (s *State) textDiffSections(i int) documentDetail {
	d := s.TextDiffs.owner(i, false, s.Browser.ModuleStageOnly, s.locale)
	d.syncDefaultLocale(i, s.locale)
	code := textDiffUsage(d)
	previewMax := float32(760)
	switch i {
	case 0:
		previewMax = 560
	case 1, 2, 3, 4:
		previewMax = 500
	}
	return documentDetail{
		Stages: []documentStage{{
			ID:    "usage",
			Title: galleryText(s.locale, "textDiffUsage"),
			Preview: func(c *ui.Context, width float32) {
				d.syncDefaultLocale(i, c.Locale())
				ui.Column(c).FillWidth().MaxWidth(previewMax).Children(func() { renderTextDiff(c, d, false) })
			},
			Settings: func(c *ui.Context) {
				tok := theme.TokensOf(c)
				origLabel := galleryText(c.Locale(), "textDiffOriginal")
				revisedLabel := galleryText(c.Locale(), "textDiffRevised")
				ui.Column(c).FillWidth().MaxWidth(760).Gap(theme.SpaceControl).Children(func() {
					ui.Column(c).FillWidth().Gap(theme.SpaceMicro).Children(func() {
						tok.Typography.Apply(ui.Text(c, origLabel), theme.TextCaption).FontWeight(500).TextColor(tok.Text.Secondary)
						textarea.TextArea(c.Key("before"), &d.Before, textarea.Options{Label: origLabel, MinLines: 2, MaxLines: 4})
					})
					ui.Column(c).FillWidth().Gap(theme.SpaceMicro).Children(func() {
						tok.Typography.Apply(ui.Text(c, revisedLabel), theme.TextCaption).FontWeight(500).TextColor(tok.Text.Secondary)
						textarea.TextArea(c.Key("after"), &d.After, textarea.Options{Label: revisedLabel, MinLines: 2, MaxLines: 4})
					})
					button.Button(c.Key("compare"), galleryText(c.Locale(), "textDiffCompare"), button.Options{}).AlignSelf(ui.Start).OnClick(d.compare)
				})
			},
			Feedback: func(c *ui.Context) {
				ui.Text(c, galleryText(c.Locale(), "textDiffContract")).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(c.Theme().TextMuted).LineHeight(1.6)
			},
		}},
		Code: code,
	}
}

func textDiffCatalogEntry(i int) CatalogEntry {
	id := textDiffIDs[i]
	key := "catalog_" + strings.ReplaceAll(id, "-", "_")
	return CatalogEntry{Index: 436 + i, ID: id, Name: galleryText("zh-Hans", key+"_name"), ShortName: galleryText("zh-Hans", key+"_name"), Purpose: galleryText("zh-Hans", key+"_purpose"), NavigationGroup: "专业组件", NavigationModule: "正文差异", Category: "阅读与媒体", Topic: "text-diff", Guide: "text-diff", sourceFile: "textdiff.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame, render: func(s *State, c *ui.Context, size demoSize) {
		s.renderDocumentDetail(c, s.textDiffSections(i), size.ContentWidth)
	}, sections: func(s *State) documentDetail { return s.textDiffSections(i) }}
}
