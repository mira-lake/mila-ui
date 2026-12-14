package gallery

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/expandabletext"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/slider"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const expandableTextDefaultDuration = 240

var expandableTextIDs = []string{"expandable-text-0", "expandable-text-1", "expandable-text-2"}

func expandableTextIndex(id string) int { return slices.Index(expandableTextIDs, id) }

func expandableTextLines(index int) int { return []int{3, 2, 6}[index] }

type expandableTextSettings struct {
	Duration float64
	Narrow   bool
}

type expandableTextCodeKey struct {
	Index    int
	Language string
	Settings expandableTextSettings
}

type expandableTextDemo struct {
	Expanded, Narrow *ui.Signal[bool]
	Duration         *ui.Signal[float64]
	code             exampleCodeCache
}

type expandableTextFamily struct {
	Forms   [3]expandableTextDemo
	Modules [3]expandableTextDemo
}

func (s *State) expandableTextDemo(index int) *expandableTextDemo {
	d := &s.ExpandableTexts.Forms[index]
	if s.Browser.ModuleStageOnly {
		d = &s.ExpandableTexts.Modules[index]
	}
	d.init()
	return d
}

func (d *expandableTextDemo) init() {
	if d.Expanded == nil {
		d.Expanded, d.Narrow = ui.NewSignal(false), ui.NewSignal(false)
		d.Duration = ui.NewSignal(float64(expandableTextDefaultDuration))
	}
}

func (d *expandableTextDemo) source(index int, language string) string {
	key := expandableTextCodeKey{Index: index, Language: language, Settings: expandableTextSettings{Duration: d.Duration.Get(), Narrow: d.Narrow.Get()}}
	if d.code.matches(key) {
		return d.code.text
	}
	return d.code.store(key, expandableTextSourceSettings(key.Index, key.Language, key.Settings))
}

func (s expandableTextSettings) width() int {
	if s.Narrow {
		return 320
	}
	return 620
}

func renderExpandableText(index int) {
	d := &expandableTextDemo{}
	d.init()
	renderExpandableTextConfigured(index, d, browserCatalogSurface)
}

func renderExpandableTextConfigured(index int, d *expandableTextDemo, surface func(theme.Tokens) style.Color) {
	locale := ui.Current().Locale()
	tok := theme.TokensOf()
	background := func() style.Color { return surface(*tok.Get()) }
	root := ui.Column().Style(style.Width(style.Fill), style.MaxWidth(func() float32 {
		return float32(expandableTextSettings{Narrow: d.Narrow.Get()}.width())
	}), style.MinWidth(0), style.Padding(12, 16), style.Gap(12), style.Background(background), theme.Style(func(t *theme.Tokens) style.Attr {
		radius := style.Radius(t.Radius.Card)
		if t.Mode == theme.AppearanceBlack {
			return style.Of(radius, style.BorderWidth(theme.BorderWidthBase), style.BorderColor(t.Border.Subtle))
		}
		return radius
	}))
	value := galleryText(locale, "etBody")
	root.Children(func() {
		ui.Row().Children(func() {
			button.CopyButton(galleryText(locale, "etCopy"), value, button.CopyButtonOptions{Style: button.Style{Variant: button.Quiet, Size: button.Small}}).Style(style.Justify(style.Start), style.Padding(0, 4), style.MarginStart(-4), style.BorderWidth(0))
		})
		// Duration is fixed for the lifetime of the text. Keep the disclosure
		// signal and all controls when replacing this transition.
		ui.DynamicOn(d.Duration.Get, func(ms float64) {
			expandabletext.Text(d.Expanded, value, expandabletext.Options{
				Duration: time.Duration(ms) * time.Millisecond, Lines: expandableTextLines(index), FadeBackground: background,
				MoreLabel: prop.Str(galleryText(locale, "etMore")), LessLabel: prop.Str(galleryText(locale, "etLess")),
			}).Key("message").Style(style.Width(style.Fill), style.MaxWidth(style.Percent(100)))
		})
	})
}

func renderExpandableTextSettings(d *expandableTextDemo) {
	locale := ui.Current().Locale()
	checkbox.Checkbox(d.Narrow, checkbox.Options{Label: prop.Str(galleryText(locale, "etNarrow"))})
	ui.Row().Style(style.Width(style.Fill), style.MaxWidth(400), style.Gap(10), style.Align(style.Center)).Children(func() {
		ui.Text(galleryText(locale, "etDuration")).Style(style.FontSize(13))
		ui.Column().Key("duration").Style(style.Grow(1), style.MinWidth(0)).Children(func() {
			slider.Slider(d.Duration, 100, 600, slider.Options{Label: prop.Str(galleryText(locale, "etDuration")), Step: 20})
		})
		ui.Textf("%.0f ms", d.Duration).Style(style.FontSize(13), style.NoShrink(true))
	})
}

func expandableTextSource(index int, language string) string {
	return expandableTextSourceSettings(index, language, expandableTextSettings{Duration: expandableTextDefaultDuration})
}

func expandableTextSourceSettings(index int, language string, settings expandableTextSettings) string {
	return fmt.Sprintf(`// Match the fade to the opaque surface hosting the text.
tokens := theme.TokensOf()
background := func() style.Color {
    tok := tokens.Get()
    switch tok.Mode {
    case theme.AppearanceBlack:
        return tok.Surface.Canvas
    case theme.AppearanceDark:
        return tok.Surface.Subtle
    }
    return tok.Surface.Raised
}
// Keep message.Expanded = ui.NewSignal(false) with the original message.
ui.Column().Key(message.ID).Style(style.Width(style.Fill), style.MaxWidth(%d), style.MinWidth(0),
    style.Padding(12, 16), style.Background(background)).Children(func() {
    expandabletext.Text(message.Expanded, message.Text, expandabletext.Options{
        Duration: %d * time.Millisecond,
        Lines: %d, FadeBackground: background, MoreLabel: prop.Str(%q), LessLabel: prop.Str(%q),
    }).Style(style.Width(style.Fill), style.MaxWidth(style.Percent(100)))
})`, settings.width(), int(settings.Duration), expandableTextLines(index), galleryText(language, "etMore"), galleryText(language, "etLess"))
}

func (s *State) expandableTextSections(index int) documentDetail {
	demo := s.expandableTextDemo(index)
	return documentDetail{
		Stages: []documentStage{{
			ID:    "usage",
			Title: galleryText(s.locale, "etUsage"),
			Preview: func(_ float32) {
				renderExpandableTextConfigured(index, demo, browserStageSurface)
			},
			Settings: func() { renderExpandableTextSettings(demo) },
		}},
		BuildCode: func() string { return demo.source(index, s.locale) },
	}
}

func expandableTextCatalogEntry(index int) CatalogEntry {
	key := "catalog_" + strings.ReplaceAll(expandableTextIDs[index], "-", "_")
	return CatalogEntry{Index: 650 + index, ID: expandableTextIDs[index], Name: galleryText("zh-Hans", key+"_name"), ShortName: galleryText("zh-Hans", key+"_name"), Purpose: galleryText("zh-Hans", key+"_purpose"), NavigationGroup: "基础控件", NavigationModule: "长文本折叠", Category: "阅读与媒体", Topic: "expandable-text", Guide: "expandable-text", sourceFile: "expandable_text.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		sections: func(s *State) documentDetail { return s.expandableTextSections(index) }, render: func(s *State, d demoSize) {
			s.renderDocumentDetail(s.expandableTextSections(index), d.ContentWidth)
		}}
}
