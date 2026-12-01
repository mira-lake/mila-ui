package gallery

import (
	"fmt"
	"math"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/settings"
	"github.com/mira-lake/mila-ui/ui/slider"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type fileTypeIconsDemo struct {
	TintPct  float64
	TintEdit settings.SliderEdit
}

func renderFileIconTintSetting(c *ui.Context, key string, edit *settings.SliderEdit, pct *float64) {
	locale := c.Locale()
	defaultTint := float64(theme.DefaultTintPercent)
	liveTint := edit.Preview(*pct)
	modified := math.Round(*pct) != defaultTint
	modCount := 0
	if modified {
		modCount = 1
	}
	settings.Section(c.Key(key), settings.SectionOptions{
		Title:         galleryText(locale, "fileTreeIconTintSectionTitle"),
		ModifiedCount: modCount,
		OnReset:       func() { *pct = defaultTint },
	}, func(sc *settings.Scope) {
		shown := int(math.Round(liveTint))
		sc.StackedRow(c.Key("tint-intensity"), settings.StackedRowOptions{
			Title:       galleryText(locale, "callIconIntensityLabel"),
			Description: galleryText(locale, "fileTreeIconTintDesc"),
			Value:       fmt.Sprintf("%d%%", shown),
			Modified:    modified,
			OnReset:     func() { *pct = defaultTint },
		}, func() {
			edit.ElasticSlider(c.Key("tint-slider"), pct, 0, 100, slider.ElasticSliderOptions{
				Label: galleryText(locale, "callIconIntensityLabel"),
				Step:  5,
				Slim:  true,
			})
			scaleInk := theme.TokensFor(c.Theme()).Text.Muted
			ui.Row(c).FillWidth().MinWidth(0).Justify(ui.SpaceBetween).AlignItems(ui.Center).Children(func() {
				ui.Text(c, galleryText(locale, "projectNavWorkbenchBadgeTintMono")).FontSize(theme.TokensOf(c).Typography.Micro).FontFeatures("tnum").TextColor(scaleInk)
				ui.Text(c, galleryText(locale, "bubbleInlineTintDefault")).FontSize(theme.TokensOf(c).Typography.Micro).FontFeatures("tnum").TextColor(scaleInk)
				ui.Text(c, galleryText(locale, "callIconIntensityVivid")+" 100%").FontSize(theme.TokensOf(c).Typography.Micro).FontFeatures("tnum").TextColor(scaleInk)
			})
		})
	})
}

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
	preview := ui.Column(c).FillWidth().MaxWidth(812).AlignSelf(ui.Center).MinWidth(0).Gap(16)
	demo := ui.Local(preview, "file-icon-tint", func() fileTypeIconsDemo {
		return fileTypeIconsDemo{TintPct: float64(theme.DefaultTintPercent)}
	})
	preview.Children(func() {
		liveTint := demo.TintEdit.Preview(demo.TintPct)
		iconTint := theme.TintPercent(float32(liveTint))
		tok := theme.TokensOf(c)
		iconPalette := icons.NewFileTypePalette(tok, tok.Text.Muted)

		ui.Column(c).FillWidth().MaxWidth(520).Children(func() {
			renderFileIconTintSetting(c, "file-type-tint-section", &demo.TintEdit, &demo.TintPct)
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
