package gallery

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/breadcrumb"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
)

var breadcrumbIDs = []string{"breadcrumb-basic", "breadcrumb-separator", "breadcrumb-icons", "breadcrumb-dropdown", "breadcrumb-collapsed"}

func breadcrumbIndex(id string) int { return stringIndex(breadcrumbIDs, id) }

func breadcrumbCopy(language, key string) string { return galleryText(language, "breadcrumb"+key) }

type breadcrumbDemo struct {
	Disabled *ui.Signal[bool]
}

type breadcrumbFamily struct{ Forms, Modules, Previews [5]breadcrumbDemo }

func (d *breadcrumbDemo) disabled() *ui.Signal[bool] {
	if d.Disabled == nil {
		d.Disabled = ui.NewSignal(false)
	}
	return d.Disabled
}

func breadcrumbItems(index int, language, ref string) []breadcrumb.Item {
	labels := []string{"Home", "Components", "Current"}
	ids := []string{"home", "components", "current"}
	workspace := repositoryURL + "/tree/" + ref
	components := workspace + "/ui"
	themeSource := repositoryURL + "/blob/" + ref + "/ui/theme/theme.go"
	targets := []string{repositoryURL, components, ""}
	if index == 4 {
		labels = []string{"Home", "Workspace", "Design", "Source", "Current"}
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

func breadcrumbOptions(index int, language string) breadcrumb.Options {
	o := breadcrumb.Options{Label: prop.Str(breadcrumbCopy(language, "Navigation"))}
	if index == 1 {
		o.Separator = "·"
	}
	if index == 4 {
		o.MaxItems = 3
	}
	return o
}

func renderBreadcrumb(index int, d *breadcrumbDemo, ref string) {
	c := ui.Current()
	breadcrumb.Breadcrumb(breadcrumbItems(index, c.Locale(), ref), breadcrumbOptions(index, c.Locale())).Disabled(d.disabled().Get)
}

func (s *State) breadcrumbSections(index int) documentDetail {
	d := &s.Breadcrumbs.Forms[index]
	if s.Browser.ModuleStageOnly {
		d = &s.Breadcrumbs.Modules[index]
	}
	title := breadcrumbCopy(s.locale, "Usage")
	if index == 4 {
		title = breadcrumbCopy(s.locale, "CollapsedUsage")
	}
	return documentDetail{
		Stages: []documentStage{{
			ID:    "usage",
			Title: title,
			Preview: func(_ float32) {
				ui.Column().Style(style.MaxWidth(640), style.MinWidth(0)).Children(func() { renderBreadcrumb(index, d, s.sourceRef()) })
			},
			Settings: func() {
				c := ui.Current()
				checkbox.Checkbox(d.disabled(), checkbox.Options{Label: func() string { return breadcrumbCopy(c.Locale(), "Disabled") }})
			},
		}},
		Code: compiledExample(fmt.Sprintf("Breadcrumb-%02d", index+1)),
	}
}

func breadcrumbCatalogEntry(index int, id string) CatalogEntry {
	key := "catalog_" + strings.ReplaceAll(id, "-", "_")
	return CatalogEntry{Index: 163 + index, ID: id, Name: galleryText("zh-Hans", key+"_name"), ShortName: galleryText("zh-Hans", key+"_name"), Purpose: galleryText("zh-Hans", key+"_purpose"), NavigationGroup: "基础控件", NavigationModule: "面包屑", Category: "导航与组织", Topic: "breadcrumb", Guide: "breadcrumb", sourceFile: "breadcrumb.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		sections: func(s *State) documentDetail { return s.breadcrumbSections(index) }}
}
