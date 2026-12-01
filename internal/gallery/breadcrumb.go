package gallery

import (
	"fmt"
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/ui/breadcrumb"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var breadcrumbIDs = []string{"breadcrumb-basic", "breadcrumb-separator", "breadcrumb-icons", "breadcrumb-dropdown", "breadcrumb-collapsed"}

func breadcrumbIndex(id string) int              { return slices.Index(breadcrumbIDs, id) }
func breadcrumbCopy(language, key string) string { return galleryText(language, "breadcrumb"+key) }

type breadcrumbCodeKey struct {
	index         int
	language, ref string
	disabled      bool
}
type breadcrumbDemo struct {
	Disabled bool
	code     exampleCodeCache[breadcrumbCodeKey]
}
type breadcrumbFamily struct{ Forms, Previews [5]breadcrumbDemo }

func breadcrumbItems(index int, language, ref string) []breadcrumb.Item {
	labels := []string{"Home", "Components", "Current"}
	ids := []string{"home", "components", "current"}
	workspace := repositoryURL + "/tree/" + ref
	components := workspace + "/ui"
	themeSource := repositoryURL + "/blob/" + ref + "/ui/theme/theme.go"
	targets := []string{repositoryURL, components, ""}
	if index == 4 {
		labels = []string{"Home", "Workspace", "Design", "Components", "Current"}
		ids = []string{"home", "workspace", "design", "components", "current"}
		targets = []string{repositoryURL, workspace, themeSource, components, ""}
	}
	items := make([]breadcrumb.Item, len(labels))
	for i, label := range labels {
		items[i] = breadcrumb.Item{ID: ids[i], Label: breadcrumbCopy(language, label), URL: targets[i]}
	}
	if index == 2 {
		items[0].Icon = icons.House()
		items[1].Icon = icons.Boxes()
		items[2].Icon = icons.FileText()
	}
	if index == 3 {
		items[1].Children = []breadcrumb.Item{
			{ID: "source", Label: breadcrumbCopy(language, "Source"), URL: components, Icon: icons.BookOpen()},
			{ID: "themes", Label: breadcrumbCopy(language, "Themes"), URL: themeSource, Icon: icons.Palette()},
			{ID: "repository", Label: breadcrumbCopy(language, "Repository"), URL: repositoryURL, Icon: icons.GitBranch()},
		}
	}
	return items
}
func breadcrumbOptions(index int, d *breadcrumbDemo, language string) breadcrumb.Options {
	o := breadcrumb.Options{Label: breadcrumbCopy(language, "Navigation"), Disabled: d.Disabled}
	if index == 1 {
		o.Separator = "·"
	}
	if index == 4 {
		o.MaxItems = 3
	}
	return o
}
func renderBreadcrumb(c *ui.Context, index int, d *breadcrumbDemo, ref string) {
	c.Key("path")
	breadcrumb.Breadcrumb(c, breadcrumbItems(index, c.Locale(), ref), breadcrumbOptions(index, d, c.Locale()))
}
func breadcrumbCode(index int, d *breadcrumbDemo, language, ref string) string {
	key := breadcrumbCodeKey{index, language, ref, d.Disabled}
	return d.code.get(key, func() string {
		var b strings.Builder
		b.WriteString("items := []breadcrumb.Item{\n")
		writeBreadcrumbItems(&b, breadcrumbItems(index, language, ref), "    ")
		o := breadcrumbOptions(index, d, language)
		fmt.Fprintf(&b, "}\nc.Key(\"path\")\nbreadcrumb.Breadcrumb(c, items, breadcrumb.Options{Label: %q, Disabled: %t, Separator: %q, MaxItems: %d})", o.Label, o.Disabled, o.Separator, o.MaxItems)
		return b.String()
	})
}

func writeBreadcrumbItems(b *strings.Builder, items []breadcrumb.Item, indent string) {
	for _, item := range items {
		fmt.Fprintf(b, "%s{ID: %q, Label: %q, URL: %q", indent, item.ID, item.Label, item.URL)
		if item.Icon != nil {
			fmt.Fprintf(b, ", Icon: %s", iconSource(item.Icon))
		}
		if item.Disabled {
			b.WriteString(", Disabled: true")
		}
		if len(item.Children) > 0 {
			b.WriteString(", Children: []breadcrumb.Item{\n")
			writeBreadcrumbItems(b, item.Children, indent+"    ")
			b.WriteString(indent + "}")
		}
		b.WriteString("},\n")
	}
}

func (s *State) breadcrumbSections(index int) []documentSection {
	d := &s.Breadcrumbs.Forms[index]
	return []documentSection{{ID: "usage", Title: breadcrumbCopy(s.locale, "Usage"), Body: func(c *ui.Context, width float32) {
		s.documentExample(c, documentExampleOptions{ID: "usage", Label: breadcrumbCopy(c.Locale(), "Usage"), Code: breadcrumbCode(index, d, c.Locale(), s.sourceRef()), Preview: func() {
			ui.Column(c).MaxWidth(640).MinWidth(0).Children(func() { renderBreadcrumb(c, index, d, s.sourceRef()) })
		}, Settings: func() {
			checkbox.Checkbox(c, &d.Disabled, checkbox.Options{Label: breadcrumbCopy(c.Locale(), "Disabled")})
		}})
	}}, {ID: "contract", Title: breadcrumbCopy(s.locale, "ContractTitle"), Body: func(c *ui.Context, width float32) {
		ui.Text(c, breadcrumbCopy(c.Locale(), "Contract")).FontSize(theme.TokensOf(c).Typography.Body).LineHeight(1.7)
	}}}
}
func breadcrumbCatalogEntry(index int, id string) CatalogEntry {
	key := "catalog_" + strings.ReplaceAll(id, "-", "_")
	return CatalogEntry{Index: 163 + index, ID: id, Name: galleryText("zh-Hans", key+"_name"), ShortName: galleryText("zh-Hans", key+"_name"), Purpose: galleryText("zh-Hans", key+"_purpose"), NavigationGroup: "基础控件", NavigationModule: "面包屑", Category: "导航与组织", Topic: "breadcrumb", sourceFile: "breadcrumb.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		render: func(s *State, c *ui.Context, d demoSize) {
			for _, section := range s.breadcrumbSections(index) {
				c.Key(section.ID)
				ui.Column(c).FillWidth().Gap(14).Children(func() {
					ui.Text(c, section.Title).FontSize(theme.TokensOf(c).Typography.Section).FontWeight(600)
					section.Body(c, d.ContentWidth)
				})
			}
		}, sections: func(s *State) []documentSection { return s.breadcrumbSections(index) }}
}
