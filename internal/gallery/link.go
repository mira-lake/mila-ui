package gallery

import (
	"fmt"
	"slices"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/link"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var linkIDs = []string{"link-basic", "link-inline", "link-icons"}

const repositoryURL = "https://github.com/mira-lake/mila-ui"

func linkIndex(id string) int { return slices.Index(linkIDs, id) }

type linkCodeKey struct {
	index                         int
	language                      string
	disabled, underline, external bool
}

type linkDemo struct {
	Disabled, Underline, External *ui.Signal[bool]
	code                          exampleCodeCache
}

type linkFamily struct{ Forms, Modules, Previews [3]linkDemo }

func newLinkFamily() linkFamily {
	var f linkFamily
	for _, group := range []*[3]linkDemo{&f.Forms, &f.Modules, &f.Previews} {
		for i := range group {
			group[i] = linkDemo{Disabled: ui.NewSignal(false), Underline: ui.NewSignal(true), External: ui.NewSignal(i == 2)}
		}
	}
	return f
}

func linkCopy(language, key string) string { return galleryText(language, "link"+key) }

func renderLink(index int, d *linkDemo) {
	c := ui.Current()
	type linkCfg struct {
		underline bool
		external  bool
	}
	ui.DynamicOn(func() linkCfg {
		return linkCfg{underline: d.Underline.Get(), external: index == 2 && d.External.Get()}
	}, func(cfg linkCfg) {
		o := link.Options{Underline: cfg.underline}
		if index == 2 {
			o.Icon = icons.BookOpen
			o.External = cfg.external
		}
		if index == 1 {
			tokens := theme.TokensOf()
			ui.RichText(func() {
				ui.Text(linkCopy(c.Locale(), "Before"))
				link.Link(linkCopy(c.Locale(), "InlineLabel"), repositoryURL, o).Disabled(d.Disabled.Get)
				ui.Text(linkCopy(c.Locale(), "After"))
			}).Style(style.Width(style.Fill), style.MinWidth(0), paintutil.BodySize(tokens), style.LineHeight(1.7))
		} else {
			link.Link(linkCopy(c.Locale(), "Label"), repositoryURL, o).Disabled(d.Disabled.Get)
		}
	})
}

func linkCode(index int, d *linkDemo, language string) string {
	key := linkCodeKey{index: index, language: language, disabled: d.Disabled.Get(), underline: d.Underline.Get(), external: d.External.Get()}
	if d.code.matches(key) {
		return d.code.text
	}
	return d.code.build(key, func() string {
		options := fmt.Sprintf("link.Options{Underline: %t", key.underline)
		if index == 2 {
			options += fmt.Sprintf(", Icon: icons.BookOpen, External: %t", key.external)
		}
		options += "}"
		var b strings.Builder
		if index == 1 {
			fmt.Fprintf(&b, "tokens := theme.TokensOf()\nui.RichText(func() {\n    ui.Text(%q)\n    link.Link(%q, %q, %s).Disabled(%t)\n    ui.Text(%q)\n}).Style(style.Width(style.Fill), style.MinWidth(0), style.FontSize(func() float32 { return tokens.Get().Typography.Body }), style.LineHeight(1.7))", linkCopy(language, "Before"), linkCopy(language, "InlineLabel"), repositoryURL, options, key.disabled, linkCopy(language, "After"))
		} else {
			fmt.Fprintf(&b, "link.Link(%q, %q, %s).Disabled(%t)", linkCopy(language, "Label"), repositoryURL, options, key.disabled)
		}
		return b.String()
	})
}

func (s *State) linkSections(index int) documentDetail {
	d := &s.Links.Forms[index]
	if s.Browser.ModuleStageOnly {
		d = &s.Links.Modules[index]
	}
	return documentDetail{
		Stages: []documentStage{{
			ID:    "usage",
			Title: linkCopy(s.locale, "Usage"),
			Preview: func(_ float32) {
				col := ui.Column().Style(style.MaxWidth(480), style.MinWidth(0))
				if index == 1 {
					col.Style(style.Width(style.Fill))
				}
				col.Children(func() {
					// Dynamic route replacement restores focus by child position.
					// Give each form its own position and mount only its destination.
					for i := range linkIDs {
						ui.Show(i == index, func() { renderLink(i, d) })
					}
				})
			},
			Settings: func() {
				c := ui.Current()
				ui.Row().Style(style.Wrap(true), style.Gap(16), style.Align(style.Center)).Children(func() {
					checkbox.Checkbox(d.Disabled, checkbox.Options{Label: func() string { return linkCopy(c.Locale(), "Disabled") }})
					checkbox.Checkbox(d.Underline, checkbox.Options{Label: func() string { return linkCopy(c.Locale(), "Underline") }})
					if index == 2 {
						checkbox.Checkbox(d.External, checkbox.Options{Label: func() string { return linkCopy(c.Locale(), "External") }})
					}
				})
			},
		}},
		BuildCode: func() string { return linkCode(index, d, s.locale) },
	}
}

func linkCatalogEntry(index int, id string) CatalogEntry {
	key := "catalog_" + strings.ReplaceAll(id, "-", "_")
	return CatalogEntry{Index: 160 + index, ID: id, Name: galleryText("zh-Hans", key+"_name"), ShortName: galleryText("zh-Hans", key+"_name"), Purpose: galleryText("zh-Hans", key+"_purpose"), NavigationGroup: "基础控件", NavigationModule: "链接", Category: "导航与组织", Topic: "link", Guide: "link", sourceFile: "link.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		render: func(s *State, d demoSize) {
			s.renderDocumentDetail(s.linkSections(index), d.ContentWidth)
		}, sections: func(s *State) documentDetail { return s.linkSections(index) }}
}
