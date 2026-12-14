package gallery

import (
	"fmt"
	"math"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/settings"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type fileTypeIconsDemo struct {
	IconTint *ui.Signal[theme.Tint]
	TintEdit settings.SliderEdit
}

func renderIconTintSection(key string, edit *settings.SliderEdit, tint *ui.Signal[theme.Tint]) {
	c := ui.Current()
	locale := c.Locale()
	settings.Section(settings.SectionOptions{
		Title: prop.Str(galleryText(locale, "fileTreeIconTintSectionTitle")),
		ModifiedCount: func() int {
			if tint.Get().IsSet() {
				return 1
			}
			return 0
		},
		OnReset: func() { tint.Set(theme.Tint{}) },
	}, func(sc *settings.Scope) {
		sc.TintRow(edit, tint, settings.TintRowOptions{
			Description: prop.Str(galleryText(locale, "fileTreeIconTintDesc")),
		})
	}).Key(key)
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
		sourceFile: "file_type_icons.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		render: func(s *State, _ demoSize) { renderFileTypeIcons() },
		sections: func(s *State) documentDetail {
			demo := s.fileTypeIconsDemo()
			return documentDetail{
				Stages: []documentStage{{
					ID:          "icons",
					Title:       galleryText(s.locale, "catalog_file_tree_icons_name"),
					DirectStage: true,
					Preview:     func(_ float32) { renderFileTypeIconsWithDemo(demo) },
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

func renderFileTypeIcons() {
	renderFileTypeIconsWithDemo(nil)
}

func renderFileTypeIconsWithDemo(demo *fileTypeIconsDemo) {
	c := ui.Current()
	locale := c.Locale()

	preview := ui.Column().Style(style.Width(style.Fill), style.MaxWidth(812), style.AlignSelf(style.Center), style.MinWidth(0), style.Gap(16))

	if demo == nil {
		demo = &fileTypeIconsDemo{}
	}
	if demo.IconTint == nil {
		demo.IconTint = ui.NewSignal(theme.Tint{})
	}
	preview.Children(func() {
		tok := theme.TokensOf()
		iconTint := readers.Memo(func() theme.Tint { return demo.TintEdit.PreviewTint(demo.IconTint.Get()) })
		body := paintutil.BodySize(tok)
		ui.Column().Style(style.Width(style.Fill), style.MaxWidth(520)).Children(func() {
			renderIconTintSection("file-type-tint-section", &demo.TintEdit, demo.IconTint)
		})

		ui.Column().Style(style.Width(style.Fill), style.Gap(8)).Children(func() {
			ui.Text(galleryText(locale, "fileTreeIconsFolders")).
				Style(body, style.FontWeight(600), style.TextColor(style.Palette.Text))
			ui.Row().Style(style.Width(style.Fill), style.Wrap(true), style.Gap(8)).Children(func() {
				for _, folder := range []struct {
					path, label string
					open, muted bool
				}{
					{path: "src/", label: "fileTreeIconsClosed"},
					{path: "ui/composer/", label: "fileTreeIconsOpen", open: true},
					{path: "node_modules/", label: "fileTreeIconsIgnored", muted: true},
				} {
					ui.Row().Style(style.Width(156), style.MaxWidth(style.Percent(100)), style.Padding(9, 10), style.Align(style.Center), style.Gap(8), style.Radius(6), style.Background(style.Palette.Surface), style.BorderWidth(1), style.BorderColor(style.Palette.Border.Alpha(.45))).Children(func() {
						if folder.muted {
							icons.DrawFolder(folder.open, 16, theme.TintPercent(0))
						} else {
							ui.DynamicOn(iconTint.Get, func(tint theme.Tint) { icons.DrawFolder(folder.open, 16, tint) })
						}
						ui.Column().Style(style.MinWidth(0), style.Gap(2)).Children(func() {
							ui.Text(folder.path).Style(body, style.TextColor(style.Palette.Text), style.SingleLine(true), style.Ellipsis("…"))

							ui.Text(galleryText(locale, folder.label)).Style(paintutil.CaptionSize(tok), style.TextColor(style.Palette.TextMuted))
						})
					})
				}
			})
		})

		ui.Column().Style(style.Width(style.Fill), style.Gap(8)).Children(func() {
			ui.Text(galleryText(locale, "fileTreeIconsFiles")).
				Style(body, style.FontWeight(600), style.TextColor(style.Palette.Text))
			ui.Row().Style(style.Width(style.Fill), style.Wrap(true), style.Gap(8)).Children(func() {
				for _, name := range []string{
					"main.go", "go.mod", "script.py", "server.rs", "app.js", "app.tsx",
					"deploy.sh", "schema.sql", "Dockerfile", "package.json", "config.yaml", ".gitignore",
					"README.md", "index.html", "styles.css", "logo.svg", "backup.zip", "notes.txt", "data.unknown",
				} {
					ui.Row().Style(style.Width(156), style.MaxWidth(style.Percent(100)), style.Height(34), style.Padding(0, 10), style.Align(style.Center), style.Gap(8), style.Radius(6), style.Background(style.Palette.Surface), style.BorderWidth(1), style.BorderColor(style.Palette.Border.Alpha(.45))).Children(func() {
						ui.DynamicOn(iconTint.Get, func(tint theme.Tint) { icons.DrawFileType(name, 16, tint) })

						ui.Text(name).Style(body, style.TextColor(style.Palette.Text), style.SingleLine(true), style.Ellipsis("…"))
					})
				}
			})
		})
	})
}
