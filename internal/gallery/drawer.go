package gallery

import (
	"fmt"
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/surface"
)

var drawerIDs = []string{"drawer-right", "drawer-left"}

func drawerIndex(id string) int { return slices.Index(drawerIDs, id) }

type drawerDemo struct {
	Open, Saved bool
	Draft       string
	Scroll      ui.ScrollState
}
type drawerFamily struct{ Forms, Modules, Previews [2]drawerDemo }

func renderDrawer(c *ui.Context, index int, d *drawerDemo) {
	text := func(key string) string { return galleryText(c.Locale(), "drawer"+key) }
	button.StyleButton(c, ui.Button(c, text("Open")), button.Style{}).OnClick(func() { d.Open = true })
	if d.Saved {
		ui.Text(c, text("Saved")).Role(ui.RoleStatus).TextColor(c.Theme().TextMuted)
	}
	c.Key(d)
	surface.Drawer(c, &d.Open, surface.DrawerOptions{Title: text("Title"), Description: text("Description"), Side: surface.DrawerSide(index)}, func() {
		c.Key("workspace-name")
		input.SettingRow(c, input.FieldOptions{Label: text("Field"), Stacked: true}, func() ui.Element {
			field := input.Input(c, &d.Draft, input.Options{Label: text("Field")})
			if d.Scroll.Y == 0 {
				field.AutoFocus()
			}
			return field
		})
		for i := range 14 {
			c.Key(i)
			ui.Column(c).Gap(6).Children(func() {
				ui.Text(c, fmt.Sprintf("%02d · %s", i+1, text("Section"))).FontWeight(500)
				ui.Text(c, text("Paragraph")).TextColor(c.Theme().TextMuted).LineHeight(1.6)
			})
		}
	}, func() {
		button.StyleButton(c, ui.Button(c, text("Save")), button.Style{Variant: button.Primary}).OnClick(func() { d.Saved = true; d.Open = false })
	}, &d.Scroll)
}
func (s *State) drawerSections(index int) []documentSection {
	d := &s.Drawers.Forms[index]
	if s.Browser.ModuleStageOnly {
		d = &s.Drawers.Modules[index]
	}
	title := rawCatalogText(s.locale, CatalogEntry{ID: drawerIDs[index]}, "name")
	return []documentSection{{ID: "usage", Title: title, Body: func(c *ui.Context, _ float32) {
		s.documentExample(c, documentExampleOptions{ID: drawerIDs[index], Label: title, Code: drawerSource(index), Preview: func() { renderDrawer(c, index, d) }})
	}}}
}
func drawerCatalogEntry(index int) CatalogEntry {
	id := drawerIDs[index]
	key := "catalog_" + strings.ReplaceAll(id, "-", "_")
	name := galleryText("zh-Hans", key+"_name")
	return CatalogEntry{Index: 623 + index, ID: id, Name: name, ShortName: name, Purpose: galleryText("zh-Hans", key+"_purpose"), NavigationGroup: "基础控件", NavigationModule: "抽屉", Category: "布局与容器", Topic: "drawer", sourceFile: "drawer.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		sections: func(s *State) []documentSection { return s.drawerSections(index) }, render: func(s *State, c *ui.Context, size demoSize) {
			for _, section := range s.drawerSections(index) {
				section.Body(c, size.ContentWidth)
			}
		}}
}

var drawerSources = [2]string{buildDrawerSource("DrawerRight"), buildDrawerSource("DrawerLeft")}

func drawerSource(index int) string { return drawerSources[index] }

func buildDrawerSource(side string) string {
	return fmt.Sprintf(`package main

import (
 "fmt"
 "github.com/egoist/mygo/ui"
 "github.com/mira-lake/mila-ui/ui/button"
 "github.com/mira-lake/mila-ui/ui/input"
 "github.com/mira-lake/mila-ui/ui/surface"
)

type model struct {
 Open, Saved bool
 Draft string
 Scroll ui.ScrollState
}

func (m *model) View(c *ui.Context) {
 button.StyleButton(c, ui.Button(c, "Open panel"), button.Style{}).OnClick(func() { m.Open = true })
 if m.Saved { ui.Text(c, "Preferences saved").Role(ui.RoleStatus) }
 c.Key("preferences")
 surface.Drawer(c, &m.Open, surface.DrawerOptions{
  Title: "Reading preferences", Description: "Prepare a comfortable workspace for your next reading session.", Side: surface.%s,
 }, func() {
  input.SettingRow(c, input.FieldOptions{Label: "Workspace name", Stacked: true}, func() ui.Element {
   field := input.Input(c, &m.Draft, input.Options{Label: "Workspace name"})
   if m.Scroll.Y == 0 { field.AutoFocus() }
   return field
  })
  for i := range 14 {
   c.Key(i)
   ui.Column(c).Gap(6).Children(func() {
    ui.Text(c, fmt.Sprintf("%%02d · Reading and organization", i+1)).FontWeight(500)
    ui.Text(c, "Keep related materials in a workspace, with a clear title and source for each note. Arrange reading by topic and return to where you left off.").TextColor(c.Theme().TextMuted).LineHeight(1.6)
   })
  }
 }, func() {
  button.StyleButton(c, ui.Button(c, "Save preferences"), button.Style{Variant: button.Primary}).OnClick(func() { m.Saved = true; m.Open = false })
 }, &m.Scroll)
}
`, side)
}
