package gallery

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/prop"
)

const descriptiveMenuID = "menu-descriptive"

type descriptiveMenuDemo struct {
	Open *ui.Signal[bool]
	Last *ui.Signal[string]
	code exampleCodeCache
}

type descriptiveMenuFamily struct{ Form, Module, Preview descriptiveMenuDemo }

func descriptiveMenuCopy(language, key string) string {
	return galleryText(language, "menuDescriptive"+key)
}

func descriptiveMenuGroups(language string) []menu.MenuGroup {
	copy := func(key string) string { return descriptiveMenuCopy(language, key) }
	entry := func(id, name string, icon *ui.SVG, description string) menu.Entry {
		return menu.Entry{ID: id, Label: copy(name), Icon: icon, Description: copy(description), InlineDescription: true}
	}
	return []menu.MenuGroup{
		{ID: "add", Label: copy("Add"), Items: []menu.Entry{
			{ID: "attachments", Label: copy("Attachments"), Icon: icons.Paperclip()},
			entry("goal", "Goal", icons.Target(), "GoalDetail"),
			entry("plan", "Plan", icons.ListChecks(), "PlanDetail"),
		}},
		{ID: "create", Label: copy("Tools"), Items: []menu.Entry{
			entry("document", "Document", icons.FileText(), "DocumentDetail"),
			entry("spreadsheet", "Spreadsheet", icons.Table2(), "SpreadsheetDetail"),
			entry("slides", "Slides", icons.Presentation(), "SlidesDetail"),
			entry("code", "Code", icons.CodeXml(), "CodeDetail"),
		}},
	}
}

func (d *descriptiveMenuDemo) init() {
	if d.Open == nil {
		d.Open = ui.NewSignal(false)
		d.Last = ui.NewSignal("")
	}
}

func renderDescriptiveMenu(d *descriptiveMenuDemo) {
	c := ui.Current()
	d.init()
	menu.DropdownMenu(d.Open, descriptiveMenuGroups(c.Locale()), menu.Options{
		Label: prop.Str(descriptiveMenuCopy(c.Locale(), "Add")), Width: 360, MaxHeight: 420,
		OnAction: func(id string) { d.Last.Set(id) },
	})
}

func descriptiveMenuCode(language string) string {
	var b strings.Builder
	b.WriteString("// Initialize model.Open with ui.NewSignal(false).\ngroups := ")
	menuGroupsCode(&b, descriptiveMenuGroups(language))
	fmt.Fprintf(&b, "\nmenu.DropdownMenu(model.Open, groups, menu.Options{\n    Label: prop.Str(%q), Width: 360, MaxHeight: 420, OnAction: requestedAction,\n})", descriptiveMenuCopy(language, "Add"))
	return b.String()
}

func (s *State) descriptiveMenuSections() documentDetail {
	d := &s.DescriptiveMenus.Form
	if s.Browser.ModuleStageOnly {
		d = &s.DescriptiveMenus.Module
	}
	d.init()
	return documentDetail{
		Stages: []documentStage{{
			ID:    "usage",
			Title: menuCopy(s.locale, "Usage"),
			Preview: func(_ float32) {
				renderDescriptiveMenu(d)
			},
			Feedback: func() {
				c := ui.Current()
				groups := descriptiveMenuGroups(c.Locale())
				ui.Show(textDiffers(d.Last, ""), func() {
					ui.Text(func() string {
						return galleryText(c.Locale(), "menuIntent", map[string]any{"action": menuIntentLabel(groups, d.Last.Get())})
					}).Role(ui.RoleStatus)
				})
			},
		}},
		Code: d.code.get(s.locale, func() string { return descriptiveMenuCode(s.locale) }),
	}
}

func descriptiveMenuCatalogEntry() CatalogEntry {
	return CatalogEntry{Index: 732, ID: descriptiveMenuID, Name: descriptiveMenuCopy("zh-Hans", "Title"), ShortName: descriptiveMenuCopy("zh-Hans", "Title"), Purpose: descriptiveMenuCopy("zh-Hans", "Purpose"), NavigationGroup: "基础控件", NavigationModule: "菜单", Category: "基础与动作", Topic: "menu", Guide: "menu", sourceFile: "menu_descriptive.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		render: func(s *State, size demoSize) {
			s.renderDocumentDetail(s.descriptiveMenuSections(), size.ContentWidth)
		},
		sections: func(s *State) documentDetail { return s.descriptiveMenuSections() },
	}
}
