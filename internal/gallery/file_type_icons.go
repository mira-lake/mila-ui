package gallery

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func fileTypeCatalogEntry() CatalogEntry {
	const id = "file-tree-icons"
	name := galleryText("zh-Hans", "catalog_file_tree_icons_name")
	return CatalogEntry{
		Index: 760, ID: id, Name: name, ShortName: name,
		Purpose:         galleryText("zh-Hans", "catalog_file_tree_icons_purpose"),
		NavigationGroup: "专业组件", NavigationModule: "文件树", Category: "导航与组织",
		Topic:      "file-tree",
		sourceFile: "file_type_icons.go", Measure: MeasureReading, LivePreview: true, customPhoneFrame: true, frame: scrollFrame,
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
	locale := c.Locale()
	t := c.Theme()
	preview := ui.Column(c).FillWidth().MinWidth(0).Gap(16)
	mode := ui.Local(preview, "icon-mode", func() string { return "color" })
	preview.Children(func() {
		c.Key("icon-mode")
		segmented.Segmented(c, mode, []segmented.SegmentOption{
			{ID: "color", Label: galleryText(locale, "fileTreeIconsColor")},
			{ID: "monochrome", Label: galleryText(locale, "fileTreeIconsMonochrome")},
		}, segmented.Options{
			Label: galleryText(locale, "fileTreeIconsAppearance"),
			Size:  button.Small,
		})
		monochrome := *mode == "monochrome"

		ui.Column(c).FillWidth().Gap(8).Children(func() {
			ui.Text(c, galleryText(locale, "fileTreeIconsFolders")).
				FontSize(theme.FontBody).FontWeight(600).TextColor(t.Text)
			ui.Row(c).FillWidth().Wrap().Gap(8).Children(func() {
				for _, folder := range []struct {
					path, label string
					open, muted bool
				}{
					{path: "src/", label: "fileTreeIconsClosed"},
					{path: "ui/composer/", label: "fileTreeIconsOpen", open: true},
					{path: "node_modules/", label: "fileTreeIconsIgnored", muted: true},
				} {
					c.Key(folder.path)
					ui.Row(c).Width(156).MaxWidthPercent(100).Padding(9, 10).
						AlignItems(ui.Center).Gap(8).Radius(6).Background(t.Surface).Border(1, t.Border.Alpha(.45)).Children(func() {
						icons.DrawFolder(c, folder.open, 16, monochrome || folder.muted)
						ui.Column(c).MinWidth(0).Gap(2).Children(func() {
							ui.Text(c, folder.path).FontSize(theme.FontBody).TextColor(t.Text).SingleLine().Ellipsis("…")
							ui.Text(c, galleryText(locale, folder.label)).FontSize(theme.FontCaption).TextColor(t.TextMuted)
						})
					})
				}
			})
		})

		ui.Column(c).FillWidth().Gap(8).Children(func() {
			ui.Text(c, galleryText(locale, "fileTreeIconsFiles")).
				FontSize(theme.FontBody).FontWeight(600).TextColor(t.Text)
			ui.Row(c).FillWidth().Wrap().Gap(8).Children(func() {
				for _, name := range []string{
					"main.go", "go.mod", "script.py", "server.rs", "app.js", "app.tsx",
					"deploy.sh", "schema.sql", "Dockerfile", "package.json", "config.yaml", ".gitignore",
					"README.md", "index.html", "styles.css", "logo.svg", "backup.zip", "notes.txt", "data.unknown",
				} {
					c.Key(name)
					ui.Row(c).Width(156).MaxWidthPercent(100).Height(34).Padding(0, 10).
						AlignItems(ui.Center).Gap(8).Radius(6).Background(t.Surface).Border(1, t.Border.Alpha(.45)).Children(func() {
						icons.DrawFileType(c, name, 16, monochrome)
						ui.Text(c, name).FontSize(theme.FontBody).TextColor(t.Text).SingleLine().Ellipsis("…")
					})
				}
			})
		})
	})
}
