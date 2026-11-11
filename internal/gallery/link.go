package gallery

import (
	"fmt"
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
	"github.com/mira-lake/mila-ui/icons"
)

var linkIDs = []string{"link-basic", "link-inline", "link-icons"}

const linkDemoURL = "https://github.com/mira-lake/mila-ui"

func linkIndex(id string) int { return slices.Index(linkIDs, id) }

type linkCodeKey struct {
	index                         int
	language                      string
	disabled, underline, external bool
}
type linkDemo struct {
	Disabled, Underline, External bool
	code                          exampleCodeCache[linkCodeKey]
}
type linkFamily struct{ Forms, Previews [3]linkDemo }

func newLinkFamily() linkFamily {
	var f linkFamily
	for i := range f.Forms {
		f.Forms[i] = linkDemo{Underline: true, External: i == 2}
		f.Previews[i] = f.Forms[i]
	}
	return f
}
func linkCopy(language, key string) string { return galleryText(language, "link"+key) }
func linkDemoOptions(index int, d *linkDemo) mila.LinkOptions {
	o := mila.LinkOptions{Disabled: d.Disabled, Underline: d.Underline}
	if index == 2 {
		o.Icon = icons.BookOpen()
		o.External = d.External
	}
	return o
}
func renderLink(c *ui.Context, index int, d *linkDemo) {
	o := linkDemoOptions(index, d)
	if index == 1 {
		ui.RichText(c).FillWidth().MinWidth(0).FontSize(mila.FontBody).LineHeight(1.7).Children(func() {
			ui.Text(c, linkCopy(c.Locale(), "Before"))
			c.Key("destination")
			mila.Link(c, linkCopy(c.Locale(), "InlineLabel"), linkDemoURL, o)
			ui.Text(c, linkCopy(c.Locale(), "After"))
		})
	} else {
		c.Key("destination")
		mila.Link(c, linkCopy(c.Locale(), "Label"), linkDemoURL, o)
	}
}
func linkCode(index int, d *linkDemo, language string) string {
	key := linkCodeKey{index: index, language: language, disabled: d.Disabled, underline: d.Underline, external: d.External}
	return d.code.get(key, func() string {
		options := fmt.Sprintf("mila.LinkOptions{Disabled: %t, Underline: %t", d.Disabled, d.Underline)
		if index == 2 {
			options += fmt.Sprintf(", Icon: icons.BookOpen(), External: %t", d.External)
		}
		options += "}"
		var b strings.Builder
		if index == 1 {
			fmt.Fprintf(&b, "ui.RichText(c).FontSize(mila.FontBody).LineHeight(1.7).Children(func() {\n    ui.Text(c, %q)\n    c.Key(\"destination\")\n    mila.Link(c, %q, %q, %s)\n    ui.Text(c, %q)\n})", linkCopy(language, "Before"), linkCopy(language, "InlineLabel"), linkDemoURL, options, linkCopy(language, "After"))
		} else {
			fmt.Fprintf(&b, "c.Key(\"destination\")\nmila.Link(c, %q, %q, %s)", linkCopy(language, "Label"), linkDemoURL, options)
		}
		return b.String()
	})
}
func (s *State) linkSections(index int) []documentSection {
	d := &s.Links.Forms[index]
	return []documentSection{{ID: "usage", Title: linkCopy(s.locale, "Usage"), Body: func(c *ui.Context, width float32) {
		s.documentExample(c, documentExampleOptions{ID: "usage", Label: linkCopy(c.Locale(), "Usage"), Code: linkCode(index, d, c.Locale()), Preview: func() {
			ui.Column(c).FillWidth().MaxWidth(480).MinWidth(0).Children(func() { renderLink(c, index, d) })
		}, Settings: func() {
			ui.Row(c).Wrap().Gap(16).AlignItems(ui.Center).Children(func() {
				mila.Checkbox(c, &d.Disabled, mila.CheckboxOptions{Label: linkCopy(c.Locale(), "Disabled")})
				mila.Checkbox(c, &d.Underline, mila.CheckboxOptions{Label: linkCopy(c.Locale(), "Underline")})
				if index == 2 {
					mila.Checkbox(c, &d.External, mila.CheckboxOptions{Label: linkCopy(c.Locale(), "External")})
				}
			})
		}})
	}}, {ID: "contract", Title: linkCopy(s.locale, "ContractTitle"), Body: func(c *ui.Context, width float32) {
		ui.Text(c, linkCopy(c.Locale(), "Contract")).FontSize(mila.FontBody).LineHeight(1.7)
	}}}
}
func linkCatalogEntry(index int, id string) CatalogEntry {
	key := "catalog_" + strings.ReplaceAll(id, "-", "_")
	return CatalogEntry{Index: 160 + index, ID: id, Name: galleryText("zh-Hans", key+"_name"), ShortName: galleryText("zh-Hans", key+"_name"), Purpose: galleryText("zh-Hans", key+"_purpose"), NavigationGroup: "基础控件", NavigationModule: "链接", Category: "导航与组织", Doc: "docs/link.md", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		render: func(s *State, c *ui.Context, d demoSize) {
			for _, section := range s.linkSections(index) {
				c.Key(section.ID)
				ui.Column(c).FillWidth().Gap(14).Children(func() {
					ui.Text(c, section.Title).FontSize(mila.FontSection).FontWeight(600)
					section.Body(c, d.ContentWidth)
				})
			}
		}, sections: func(s *State) []documentSection { return s.linkSections(index) }}
}
