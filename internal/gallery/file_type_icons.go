package gallery

import (
	"fmt"
	"math"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/settings"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type fileTypeIconsDemo struct {
	IconTint theme.Tint
	TintEdit settings.SliderEdit
}

func renderIconTintSection(c *ui.Context, key string, edit *settings.SliderEdit, tint *theme.Tint) {
	locale := c.Locale()
	modCount := 0
	if tint.IsSet() {
		modCount = 1
	}
	settings.Section(c.Key(key), settings.SectionOptions{
		Title:         galleryText(locale, "fileTreeIconTintSectionTitle"),
		ModifiedCount: modCount,
		OnReset:       func() { *tint = theme.Tint{} },
	}, func(sc *settings.Scope) {
		sc.TintRow(c.Key("tint-intensity"), edit, tint, settings.TintRowOptions{
			Description: galleryText(locale, "fileTreeIconTintDesc"),
		})
	})
}

func formatTintCodeExpr(t theme.Tint) string {
	if !t.IsSet() {
		return "theme.Tint{}"
	}
	return fmt.Sprintf("theme.TintPercent(%d)", int(math.Round(float64(t.Percent(theme.DefaultTintAmount)))))
}

func fileTypeCatalogEntry() CatalogEntry {
	const id = "file-tree-icons"
	name := galleryText("zh-Hans", "catalog_file_tree_icons_name")
	return CatalogEntry{
		Index: 760, ID: id, Name: name, ShortName: name,
		Purpose:         galleryText("zh-Hans", "catalog_file_tree_icons_purpose"),
		NavigationGroup: "专业组件", NavigationModule: "文件树", Category: "导航与组织",
		Topic:      "file-tree",
		Guide:      "file-tree",
		sourceFile: "file_type_icons.go", Measure: MeasureReading, LivePreview: true, customPhoneFrame: true, frame: scrollFrame,
		render: func(s *State, c *ui.Context, _ demoSize) { renderFileTypeIconsWithDemo(c, s.fileTypeIconsDemo()) },
		sections: func(s *State) documentDetail {
			return documentDetail{
				Stages: []documentStage{{
					ID:          "icons",
					Title:       galleryText(s.locale, "catalog_file_tree_icons_name"),
					DirectStage: true,
					Preview:     func(c *ui.Context, _ float32) { renderFileTypeIconsWithDemo(c, s.fileTypeIconsDemo()) },
				}},
			}
		},
	}
}

func (s *State) fileTypeIconsDemo() *fileTypeIconsDemo {
	if s == nil {
		return nil
	}
	if s.Browser.ModuleStageOnly {
		return &s.moduleFileTypeIcons
	}
	return &s.fileTypeIcons
}

func renderFileTypeIcons(c *ui.Context) {
	renderFileTypeIconsWithDemo(c, nil)
}

func renderFileTypeIconsWithDemo(c *ui.Context, demo *fileTypeIconsDemo) {
	locale := c.Locale()
	t := c.Theme()
	preview := ui.Column(c).FillWidth().MaxWidth(812).AlignSelf(ui.Center).MinWidth(0).Gap(16)
	if demo == nil {
		demo = ui.Local(preview, "file-icon-tint", func() fileTypeIconsDemo {
			return fileTypeIconsDemo{}
		})
	}
	preview.Children(func() {
		iconTint := demo.TintEdit.PreviewTint(demo.IconTint)
		tok := theme.TokensOf(c)
		iconPalette := icons.NewFileTypePalette(tok, tok.Text.Muted)

		ui.Column(c).FillWidth().MaxWidth(520).Children(func() {
			renderIconTintSection(c, "file-type-tint-section", &demo.TintEdit, &demo.IconTint)
		})

		ui.Column(c).FillWidth().Gap(8).Children(func() {
			ui.Text(c, galleryText(locale, "fileTreeIconsFolders")).
				FontSize(theme.TokensOf(c).Typography.Body).FontWeight(600).TextColor(t.Text)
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
						folderTint := iconTint
						if folder.muted {
							folderTint = theme.TintPercent(0)
						}
						iconPalette.DrawFolder(c, folder.open, 16, folderTint)
						ui.Column(c).MinWidth(0).Gap(2).Children(func() {
							ui.Text(c, folder.path).FontSize(theme.TokensOf(c).Typography.Body).TextColor(t.Text).SingleLine().Ellipsis("…")
							ui.Text(c, galleryText(locale, folder.label)).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(t.TextMuted)
						})
					})
				}
			})
		})

		ui.Column(c).FillWidth().Gap(8).Children(func() {
			ui.Text(c, galleryText(locale, "fileTreeIconsFiles")).
				FontSize(theme.TokensOf(c).Typography.Body).FontWeight(600).TextColor(t.Text)
			ui.Row(c).FillWidth().Wrap().Gap(8).Children(func() {
				for _, name := range []string{
					"main.go", "go.mod", "script.py", "server.rs", "app.js", "app.tsx",
					"deploy.sh", "schema.sql", "Dockerfile", "package.json", "config.yaml", ".gitignore",
					"README.md", "index.html", "styles.css", "logo.svg", "backup.zip", "notes.txt", "data.unknown",
				} {
					c.Key(name)
					ui.Row(c).Width(156).MaxWidthPercent(100).Height(34).Padding(0, 10).
						AlignItems(ui.Center).Gap(8).Radius(6).Background(t.Surface).Border(1, t.Border.Alpha(.45)).Children(func() {
						iconPalette.DrawFile(c, name, 16, iconTint)
						ui.Text(c, name).FontSize(theme.TokensOf(c).Typography.Body).TextColor(t.Text).SingleLine().Ellipsis("…")
					})
				}
			})
		})
	})
}
