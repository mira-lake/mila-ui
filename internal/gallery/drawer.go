package gallery

import (
	"fmt"
	"slices"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/surface"
)

var drawerIDs = []string{"drawer-right", "drawer-left"}

func drawerIndex(id string) int { return slices.Index(drawerIDs, id) }

type drawerDemo struct {
	Open, Saved *ui.Signal[bool]
	Draft       *ui.Signal[string]
	Scroll      *ui.ScrollState
}

type drawerFamily struct{ Forms, Modules, Previews [2]drawerDemo }

func renderDrawer(index int, d *drawerDemo) {
	if d.Open == nil {
		d.Open, d.Saved = ui.NewSignal(false), ui.NewSignal(false)
		d.Draft, d.Scroll = ui.NewSignal(""), ui.NewScrollState()
	}
	ui.OnCleanup(setFlag(d.Open, false))
	c := ui.Current()
	text := func(key string) string { return galleryText(c.Locale(), "drawer"+key) }
	button.StyleButton(ui.Button(text("Open")), button.Style{}).OnClick(setFlag(d.Open, true))

	ui.Show(d.Saved, func() {
		ui.Text(text("Saved")).Role(ui.RoleStatus).Style(style.TextColor(style.Palette.TextMuted))
	})

	surface.Drawer(d.Open, surface.DrawerOptions{Title: prop.Str(text("Title")), Description: prop.Str(text("Description")), Side: surface.DrawerSide(index)}, func() {
		input.SettingRow(input.FieldOptions{Label: func() string { return text("Field") }, Stacked: true}, func() ui.Element {
			field := input.Input(d.Draft, input.Options{Label: func() string { return text("Field") }})
			if ui.Untrack(d.Scroll.Y) == 0 {
				field.AutoFocus()
			}
			return field.Element
		})
		for i := range 14 {
			ui.Column().Style(style.Gap(6)).Children(func() {
				ui.Textf("%02d · %s", i+1, text("Section")).Style(style.FontWeight(500))
				ui.Text(text("Paragraph")).Style(style.TextColor(style.Palette.TextMuted), style.LineHeight(1.6))
			})
		}
	}, func() {
		button.StyleButton(ui.Button(text("Save")), button.Style{Variant: button.Primary}).OnClick(func() {
			d.Saved.Set(true)
			d.Open.Set(false)
		})
	}, d.Scroll)
}

func (s *State) drawerSections(index int) documentDetail {
	d := &s.Drawers.Forms[index]
	if s.Browser.ModuleStageOnly {
		d = &s.Drawers.Modules[index]
	}
	title := rawCatalogText(s.locale, CatalogEntry{ID: drawerIDs[index]}, "name")
	return documentDetail{
		Stages: []documentStage{{
			ID:      "usage",
			Title:   title,
			Preview: func(_ float32) { renderDrawer(index, d) },
		}},
		Code: drawerSource(index),
	}
}

func drawerCatalogEntry(index int) CatalogEntry {
	id := drawerIDs[index]
	key := "catalog_" + strings.ReplaceAll(id, "-", "_")
	name := galleryText("zh-Hans", key+"_name")
	return CatalogEntry{Index: 623 + index, ID: id, Name: name, ShortName: name, Purpose: galleryText("zh-Hans", key+"_purpose"), NavigationGroup: "基础控件", NavigationModule: "抽屉", Category: "布局与容器", Topic: "drawer", Guide: "drawer", sourceFile: "drawer.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		sections: func(s *State) documentDetail { return s.drawerSections(index) }, render: func(s *State, size demoSize) {
			s.renderDocumentDetail(s.drawerSections(index), size.ContentWidth)
		}}
}

var drawerSources = [2]string{buildDrawerSource("DrawerRight"), buildDrawerSource("DrawerLeft")}

func drawerSource(index int) string { return drawerSources[index] }

func buildDrawerSource(side string) string {
	return fmt.Sprintf(`package main

import (
 "fmt"
 "github.com/egoist/mygo/style"
 "github.com/egoist/mygo/ui"
 "github.com/mira-lake/mila-ui/ui/button"
 "github.com/mira-lake/mila-ui/ui/input"
 "github.com/mira-lake/mila-ui/ui/prop"
 "github.com/mira-lake/mila-ui/ui/surface"
)

type model struct {
 Open, Saved *ui.Signal[bool]
 Draft *ui.Signal[string]
 Scroll *ui.ScrollState
}

func (m *model) View() {
 if m.Open == nil {
  m.Open, m.Saved = ui.NewSignal(false), ui.NewSignal(false)
  m.Draft, m.Scroll = ui.NewSignal(""), ui.NewScrollState()
 }
 button.StyleButton(ui.Button("Open panel"), button.Style{}).OnClick(func() { m.Open.Set(true) })
 ui.Show(m.Saved.Get, func() { ui.Text("Preferences saved").Role(ui.RoleStatus) })

 surface.Drawer(m.Open, surface.DrawerOptions{
  Title: prop.Str("Reading preferences"), Description: prop.Str("Prepare a comfortable workspace for your next reading session."), Side: surface.%s,
 }, func() {
  input.SettingRow(input.FieldOptions{Label: prop.Str("Workspace name"), Stacked: true}, func() ui.Element {
   field := input.Input(m.Draft, input.Options{Label: prop.Str("Workspace name")})
   if ui.Untrack(m.Scroll.Y) == 0 { field.AutoFocus() }
   return field.Element
  })
  for i := range 14 {

   ui.Column().Style(style.Gap(6)).Children(func() {
    ui.Text(fmt.Sprintf("%%02d · Reading and organization", i+1)).Style(style.FontWeight(500))
    ui.Text("Keep related materials in a workspace, with a clear title and source for each note. Arrange reading by topic and return to where you left off.").Style(style.TextColor(style.Palette.TextMuted), style.LineHeight(1.6))
   })
  }
 }, func() {
  button.StyleButton(ui.Button("Save preferences"), button.Style{Variant: button.Primary}).OnClick(func() { m.Saved.Set(true); m.Open.Set(false) })
 }, m.Scroll)
}
`, side)
}
