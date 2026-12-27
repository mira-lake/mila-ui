package gallery

import (
	"fmt"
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

func linkIndex(id string) int { return stringIndex(linkIDs, id) }

type linkDemo struct {
	Disabled, Underline, External *ui.Signal[bool]
}

type linkFamily struct {
	initialized              bool
	Forms, Modules, Previews [3]linkDemo
}

func (f *linkFamily) ensure() *linkFamily {
	if f.initialized {
		return f
	}
	for _, group := range []*[3]linkDemo{&f.Forms, &f.Modules, &f.Previews} {
		for i := range group {
			group[i] = linkDemo{Disabled: ui.NewSignal(false), Underline: ui.NewSignal(true), External: ui.NewSignal(i == 2)}
		}
	}
	f.initialized = true
	return f
}

func linkCopy(language, key string) string { return galleryText(language, "link"+key) }

func renderLink(index int, d *linkDemo) {
	type linkCfg struct {
		underline bool
		external  bool
		disabled  bool
	}
	ui.DynamicOn(func() linkCfg {
		return linkCfg{
			underline: d.Underline.Get(),
			external:  index == 2 && d.External.Get(),
			disabled:  index == 1 && d.Disabled.Get(),
		}
	}, func(cfg linkCfg) {
		o := link.Options{Underline: cfg.underline}
		if index == 2 {
			o.Icon = icons.BookOpen
			o.External = cfg.external
		}
		if index == 1 {
			tokens := theme.TokensOf()
			// Rebuild the paragraph without a destination so it loses its
			// link tab stop as well as the active ink.
			href := repositoryURL
			if cfg.disabled {
				href = ""
			}
			ui.RichText(func() {
				ui.Text(liveText(linkCopy, "Before"))
				link.Link(liveText(linkCopy, "InlineLabel"), href, o)
				ui.Text(liveText(linkCopy, "After"))
			}).Style(style.Width(style.Fill), style.MinWidth(0), paintutil.BodySize(tokens), style.LineHeight(1.7))
		} else {
			link.Link(liveText(linkCopy, "Label"), repositoryURL, o).Disabled(d.Disabled.Get)
		}
	})
}

func (s *State) linkSections(index int) documentDetail {
	s.Links.ensure()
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
		Code: compiledExample(fmt.Sprintf("Link-%02d", index+1)),
	}
}

func linkCatalogEntry(index int, id string) CatalogEntry {
	key := "catalog_" + strings.ReplaceAll(id, "-", "_")
	return CatalogEntry{Index: 160 + index, ID: id, Name: galleryText("zh-Hans", key+"_name"), ShortName: galleryText("zh-Hans", key+"_name"), Purpose: galleryText("zh-Hans", key+"_purpose"), NavigationGroup: "基础控件", NavigationModule: "链接", Category: "导航与组织", Topic: "link", Guide: "link", sourceFile: "link.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		sections: func(s *State) documentDetail { return s.linkSections(index) }}
}
