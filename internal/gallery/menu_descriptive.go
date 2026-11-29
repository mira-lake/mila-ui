package gallery

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/menu"
)

const descriptiveMenuID = "menu-descriptive"

type descriptiveMenuDemo struct {
	Open bool
	Last string
	code exampleCodeCache[string]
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

func renderDescriptiveMenu(c *ui.Context, d *descriptiveMenuDemo) {
	c.Key(descriptiveMenuID)
	menu.DropdownMenu(c, &d.Open, descriptiveMenuGroups(c.Locale()), menu.Options{
		Label: descriptiveMenuCopy(c.Locale(), "Add"), Width: 360, MaxHeight: 420,
		OnAction: func(id string) { d.Last = id },
	})
}

func descriptiveMenuCode(language string) string {
	var b strings.Builder
	b.WriteString("// Retain model.Open per window.\nc.Key(\"add-actions\")\ngroups := ")
	menuGroupsCode(&b, descriptiveMenuGroups(language))
	fmt.Fprintf(&b, "\nmenu.DropdownMenu(c, &model.Open, groups, menu.Options{\n    Label: %q, Width: 360, MaxHeight: 420, OnAction: requestedAction,\n})", descriptiveMenuCopy(language, "Add"))
	return b.String()
}

func (s *State) descriptiveMenuSections() []documentSection {
	d := &s.DescriptiveMenus.Form
	if s.Browser.ModuleStageOnly {
		d = &s.DescriptiveMenus.Module
	}
	return []documentSection{{ID: "usage", Title: menuCopy(s.locale, "Usage"), Body: func(c *ui.Context, width float32) {
		s.documentExample(c, documentExampleOptions{ID: descriptiveMenuID, Label: menuCopy(c.Locale(), "Usage"), Code: d.code.get(c.Locale(), func() string { return descriptiveMenuCode(c.Locale()) }), Preview: func() {
			renderDescriptiveMenu(c, d)
		}, Feedback: func() {
			for _, group := range descriptiveMenuGroups(c.Locale()) {
				for _, entry := range group.Items {
					if entry.ID == d.Last {
						ui.Text(c, galleryText(c.Locale(), "menuIntent", map[string]any{"action": entry.Label})).Role(ui.RoleStatus)
					}
				}
			}
		}})
	}}}
}

func descriptiveMenuCatalogEntry() CatalogEntry {
	return CatalogEntry{Index: 732, ID: descriptiveMenuID, Name: descriptiveMenuCopy("zh-Hans", "Title"), ShortName: descriptiveMenuCopy("zh-Hans", "Title"), Purpose: descriptiveMenuCopy("zh-Hans", "Purpose"), NavigationGroup: "基础控件", NavigationModule: "菜单", Category: "基础与动作", Topic: "menu", sourceFile: "menu_descriptive.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		render: func(s *State, c *ui.Context, size demoSize) {
			for _, section := range s.descriptiveMenuSections() {
				c.Key(section.ID)
				section.Body(c, size.ContentWidth)
			}
		},
		sections: func(s *State) []documentSection { return s.descriptiveMenuSections() },
	}
}
