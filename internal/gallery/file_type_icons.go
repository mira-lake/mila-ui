package gallery

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func fileTypeCatalogEntry() CatalogEntry {
	const id = "file-tree-icons"
	name := galleryText("zh-Hans", "catalog_file_tree_icons_name")
	return CatalogEntry{
		Index: 760, ID: id, Name: name, ShortName: name,
		Purpose:         galleryText("zh-Hans", "catalog_file_tree_icons_purpose"),
		NavigationGroup: "专业组件", NavigationModule: "文件树", Category: "导航与组织",
		Doc: "docs/components/file-tree.md", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		render: func(_ *State, c *ui.Context, _ demoSize) { renderFileTypeIcons(c) },
		sections: func(s *State) []documentSection {
			return []documentSection{{
				ID: "icons", Title: galleryText(s.locale, "catalog_file_tree_icons_name"),
				Body: func(c *ui.Context, _ float32) { renderFileTypeIcons(c) },
			}}
		},
	}
}

func renderFileTypeIcons(c *ui.Context) {
	t := c.Theme()
	ui.Row(c).FillWidth().Wrap().Gap(8).Children(func() {
		for _, name := range []string{
			"main.go", "go.mod", "script.py", "server.rs", "app.js", "app.tsx",
			"package.json", "README.md", "index.html", "styles.css", "config.yaml",
			"logo.svg", "backup.zip", "notes.txt", ".gitignore", "data.unknown",
		} {
			c.Key(name)
			ui.Row(c).Width(156).MaxWidthPercent(100).Height(32).Padding(0, 8).
				AlignItems(ui.Center).Gap(8).Radius(6).Background(t.Surface).Children(func() {
				icons.DrawFileType(c, name, 16, false)
				ui.Text(c, name).FontSize(theme.FontBody).TextColor(t.Text).SingleLine()
			})
		}
	})
}
