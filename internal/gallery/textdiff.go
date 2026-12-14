package gallery

import (
	"fmt"
	"slices"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/prop"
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
	}
	return owners[i]
}

type textDiffDemo struct {
	index                             int
	Before, After, Display            *ui.Signal[string]
	seedLocale, seedBefore, seedAfter string
	Granularity                       textdiff.Granularity
	Comparison                        *ui.Signal[*textdiff.Comparison]
	Error                             *ui.Signal[string]
	Scroll                            *ui.ScrollState
	code                              exampleCodeCache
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
		index: i, Before: ui.NewSignal(before), After: ui.NewSignal(after), Display: ui.NewSignal("combined"), Scroll: ui.NewScrollState(),
		seedLocale: language, seedBefore: before, seedAfter: after,
	}
	if i == 1 {
		d.Granularity = textdiff.Characters
	}
	d.seedComparison()
	return d
}

func (d *textDiffDemo) syncDefaultLocale(language string) {
	if language == "" || d.seedLocale == language || d.Before.Peek() != d.seedBefore || d.After.Peek() != d.seedAfter {
		return
	}
	before, after := textDiffDefaultSample(d.index, language)
	d.Before.Set(before)
	d.After.Set(after)
	d.seedLocale, d.seedBefore, d.seedAfter = language, before, after
	d.compare()
}

func (d *textDiffDemo) snapshot() (*textdiff.Comparison, string) {
	comparison, err := textdiff.Compare(d.Before.Peek(), d.After.Peek(), d.Granularity)
	if err != nil {
		return nil, err.Error()
	}
	return comparison, ""
}
func (d *textDiffDemo) seedComparison() {
	comparison, message := d.snapshot()
	d.Comparison, d.Error = ui.NewSignal(comparison), ui.NewSignal(message)
}
func (d *textDiffDemo) compare() {
	comparison, message := d.snapshot()
	d.Error.Set(message)
	d.Comparison.Set(comparison)
}

func renderTextDiff(d *textDiffDemo, preview bool) {
	c := ui.Current()
	ui.Watch(c.Locale, func(locale, _ string) { d.syncDefaultLocale(locale) })
	ui.Show(func() bool { return d.Comparison.Get() == nil }, func() {
		ui.Text(d.Error).Style(style.TextColor(style.Palette.Danger)).Role(ui.RoleAlert)
	}, func() {
		ui.Column().Style(style.Width(style.Fill), style.Gap(12)).Children(func() {
			if !preview {
				ui.Row().Style(style.Width(style.Fill), style.Wrap(true), style.Gap(8), style.Justify(style.SpaceBetween), style.Align(style.Center)).Children(func() {
					options := []picker.SelectOption{{ID: "combined", Label: galleryText(c.Locale(), "textDiffCombined")}, {ID: "original", Label: galleryText(c.Locale(), "textDiffOriginal")}, {ID: "replacement", Label: galleryText(c.Locale(), "textDiffReplacement")}}
					picker.Select(d.Display, options, picker.SelectOptions{Label: prop.Str(galleryText(c.Locale(), "textDiffDisplay"))}).Style(style.Width(140))
					ui.Row().Style(style.Wrap(true), style.Gap(6), style.Align(style.Center)).Children(func() {
						button.CopyButton(galleryText(c.Locale(), "textDiffCopyOriginal"), func() string {
							if snap := d.Comparison.Get(); snap != nil {
								return snap.Original()
							}
							return ""
						}, button.CopyButtonOptions{Style: button.Style{Size: button.Small, Variant: button.Quiet}})
						button.CopyButton(galleryText(c.Locale(), "textDiffCopyReplacement"), func() string {
							if snap := d.Comparison.Get(); snap != nil {
								return snap.Replacement()
							}
							return ""
						}, button.CopyButtonOptions{Style: button.Style{Size: button.Small, Variant: button.Quiet}})
					})
				})
			}
			mode := readers.Memo(func() textdiff.Display {
				switch d.Display.Get() {
				case "original":
					return textdiff.OriginalOnly
				case "replacement":
					return textdiff.ReplacementOnly
				default:
					return textdiff.Combined
				}
			})
			height := float32(300)
			if preview {
				height = 160
			}
			ui.ScrollView().Key("scroll").TrackScroll(d.Scroll).Style(style.Width(style.Fill), style.MaxHeight(height)).Children(func() {
				ui.DynamicOn(mode.Get, func(display textdiff.Display) {
					textdiff.View(d.Comparison.Get, textdiff.Options{Description: func() string { return galleryText(c.Locale(), "textDiffBody") }, Display: display, FontSize: 16})
				})
			})
			ui.Show(func() bool {
				snap := d.Comparison.Get()
				return snap != nil && snap.Original() == "" && snap.Replacement() == ""
			}, func() {
				ui.Text(galleryText(c.Locale(), "textDiffEmpty")).Style(style.TextColor(style.Palette.TextMuted))
			})
			ui.Show(func() bool { snap := d.Comparison.Get(); return snap != nil && snap.Coarse() }, func() {
				ui.Text(galleryText(c.Locale(), "textDiffCoarse")).Style(paintutil.CaptionSize(theme.TokensOf()), style.TextColor(style.Palette.TextMuted))
			})
		})
	})
}

func textDiffUsage(d *textDiffDemo) string {
	key := textDiffCodeKey{Snapshot: d.Comparison.Get(), Display: d.Display.Get()}
	if d.code.matches(key) {
		return d.code.text
	}
	return d.code.store(key, buildTextDiffUsage(key, d.Granularity))
}

func buildTextDiffUsage(key textDiffCodeKey, gran textdiff.Granularity) string {
	granularity := "Words"
	if gran == textdiff.Characters {
		granularity = "Characters"
	}
	display := "Combined"
	if key.Display == "original" {
		display = "OriginalOnly"
	}
	if key.Display == "replacement" {
		display = "ReplacementOnly"
	}
	if key.Snapshot == nil {
		return "// Show the comparison error; no valid snapshot is available."
	}
	before, after := "original", "replacement"
	if len(key.Snapshot.Original())+len(key.Snapshot.Replacement()) <= 4000 {
		before, after = fmt.Sprintf("%q", key.Snapshot.Original()), fmt.Sprintf("%q", key.Snapshot.Replacement())
	}
	return fmt.Sprintf(`// Compare when the inputs change, outside View. Retain comparison.
comparison, err := textdiff.Compare(%s, %s, textdiff.%s)
if err != nil {
    return err
}
// In View:
textdiff.View(comparison, textdiff.Options{
    Description: prop.Str("Text comparison"), FontSize: 16, Display: textdiff.%s,
})`, before, after, granularity, display)
}

func (s *State) textDiffSections(i int) documentDetail {
	d := s.TextDiffs.owner(i, false, s.Browser.ModuleStageOnly, s.locale)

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
			Preview: func(width float32) {
				ui.Column().Style(style.Width(style.Fill), style.MaxWidth(previewMax)).Children(func() { renderTextDiff(d, false) })
			},
			Settings: func() {
				c := ui.Current()

				origLabel := galleryText(c.Locale(), "textDiffOriginal")
				revisedLabel := galleryText(c.Locale(), "textDiffRevised")
				ui.Column().Style(style.Width(style.Fill), style.MaxWidth(760), style.Gap(theme.SpaceControl)).Children(func() {
					ui.Column().Style(style.Width(style.Fill), style.Gap(theme.SpaceMicro)).Children(func() {
						ui.Text(origLabel).Style(theme.TextRoleStyle(theme.TextCaption), style.FontWeight(500), paintutil.SecondaryText(theme.TokensOf()))
						textarea.TextArea(d.Before, textarea.Options{Label: prop.Str(origLabel), MinLines: 2, MaxLines: 4})
					})
					ui.Column().Style(style.Width(style.Fill), style.Gap(theme.SpaceMicro)).Children(func() {
						ui.Text(revisedLabel).Style(theme.TextRoleStyle(theme.TextCaption), style.FontWeight(500), paintutil.SecondaryText(theme.TokensOf()))
						textarea.TextArea(d.After, textarea.Options{Label: prop.Str(revisedLabel), MinLines: 2, MaxLines: 4})
					})
					button.Button(galleryText(c.Locale(), "textDiffCompare"), button.Options{}).Style(style.AlignSelf(style.Start)).OnClick(d.compare)
				})
			},
			Feedback: func() {
				c := ui.Current()
				ui.Text(galleryText(c.Locale(), "textDiffContract")).Style(paintutil.CaptionSize(theme.TokensOf()), style.TextColor(style.Palette.TextMuted), style.LineHeight(1.6))
			},
		}},
		BuildCode: func() string { return textDiffUsage(d) },
	}
}

func textDiffCatalogEntry(i int) CatalogEntry {
	id := textDiffIDs[i]
	key := "catalog_" + strings.ReplaceAll(id, "-", "_")
	return CatalogEntry{Index: 436 + i, ID: id, Name: galleryText("zh-Hans", key+"_name"), ShortName: galleryText("zh-Hans", key+"_name"), Purpose: galleryText("zh-Hans", key+"_purpose"), NavigationGroup: "专业组件", NavigationModule: "正文差异", Category: "阅读与媒体", Topic: "text-diff", Guide: "text-diff", sourceFile: "textdiff.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame, render: func(s *State, size demoSize) {
		s.renderDocumentDetail(s.textDiffSections(i), size.ContentWidth)
	}, sections: func(s *State) documentDetail { return s.textDiffSections(i) }}
}
