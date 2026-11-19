package gallery

import (
	"fmt"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/input"

	// View renders the gallery component browser or standalone shell.
	"github.com/mira-lake/mila-ui/ui/notification"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const showcaseToolbarHeight float32 = 64

func (s *State) View(c *ui.Context) {
	s.locale = c.Locale()
	if s.closed {
		return
	}
	if s.Mode != "" && s.Mode != "catalog" && s.Mode != "module" {
		s.Mode = "catalog"
	}
	s.advanceWorkingSimulation(c)
	s.advanceLineSimulation(c)
	s.CodeEditors.advanceSaves(c)
	if s.Appearance.Theme.Dark != s.Dark {
		mode := theme.AppearanceLight
		if s.Dark {
			mode = theme.AppearanceDark
		}
		s.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: mode}))
	}
	c.SetTheme(s.Appearance.Theme)
	w, h := c.Size()
	toolbarHeight := showcaseToolbarHeight
	if s.ComponentsOnly {
		toolbarHeight = browserToolbarHeight
	}
	defer notification.NotificationViewportWithOptions(c, &s.NoticeFamily.Stack, s.NoticeFamily.viewportOptions(s.Appearance, toolbarHeight, w, h))
	if s.ComponentsOnly {
		s.browserView(c)
		return
	}
	ui.Column(c).Fill().Background(c.Theme().Background).Children(func() {
		ui.Row(c).Height(showcaseToolbarHeight).FillWidth().Padding(theme.SpaceControl).Gap(theme.SpaceInline).AlignItems(ui.Center).Children(func() {
			action(c, "showcase-home", "mila / ui", button.ButtonStyle{Variant: button.Quiet}, func() { s.Recorders.stopMicrophones(); s.Mode = "catalog" })
			if s.PreviewVersion != "" {
				ui.Text(c, s.PreviewVersion).FontSize(theme.FontCaption).TextColor(c.Theme().TextMuted)
			}
			themeLabel := "浅色主题"
			if !s.Dark {
				themeLabel = "深色主题"
			}
			action(c, "showcase-theme", themeLabel, button.ButtonStyle{Variant: button.Quiet}, func() {
				mode := theme.AppearanceLight
				if !s.Dark {
					mode = theme.AppearanceDark
				}
				s.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: mode}))
			})
		})
		remaining := max(float32(0), h-showcaseToolbarHeight)
		c.Key("showcase-catalog")
		ui.Scroll(c).Hidden(s.Mode != "catalog").FillWidth().Height(remaining).Padding(theme.SpaceSection).Gap(theme.SpaceSection).Children(func() { s.catalogView(c, w) })
		c.Key("showcase-components")
		ui.Column(c).Hidden(s.Mode != "").FillWidth().Height(remaining).MinHeight(0).Children(func() { s.componentView(c) })
	})
}

func (s *State) catalogView(c *ui.Context, width float32) {
	p := theme.Colors(s.Dark)
	ui.Text(c, "把界面，放回使用之中。").FontSize(theme.FontTitle).FontWeight(600)
	text(c, fmt.Sprintf("Mila UI · %d 个可操作组件示例。", PageCount()), theme.FontSection, p.Secondary)
	text(c, "从用途寻找部件，在同一程序里体验交互与阅读。全部数据为合成示例。", theme.FontBody, p.Tertiary)
	c.Key("catalog-search")
	input.StyleInput(c, ui.TextInput(c, &s.Query)).Label("搜索名称或用途").Placeholder("例如：保存、Markdown、快捷键").FillWidth()
	categories := append([]string{"全部分类"}, catalogCategories...)
	if s.Category == "" {
		s.Category = "全部分类"
	}
	ui.Select(c, &s.Category, categories).Label("分类").FillWidth()
	matches := SearchCatalog(s.Query, s.Category)
	text(c, fmt.Sprintf("%d / %d 个示例", len(matches), PageCount()), theme.FontCaption, p.Tertiary)
	if len(matches) == 0 {
		ui.Text(c, "没有匹配的示例，试试名称或用途。")
		return
	}
	for _, category := range catalogCategories {
		var entries []CatalogEntry
		for _, e := range matches {
			if e.Category == category {
				entries = append(entries, e)
			}
		}
		if len(entries) == 0 {
			continue
		}
		c.Key(category)
		ui.Column(c).FillWidth().Gap(theme.SpaceControl).Children(func() {
			ui.Text(c, category).FontSize(theme.FontSection).FontWeight(600)
			row := ui.Row(c).FillWidth().Wrap().Gap(theme.SpaceControl).AlignItems(ui.Stretch)
			row.Children(func() {
				for _, e := range entries {
					c.Key(e.Index)
					cardWidth := float32(280)
					if width < 720 {
						cardWidth = max(0, width-2*theme.SpaceSection)
					}
					surface.InfoCard(c).Width(cardWidth).Padding(theme.SpaceControl).Gap(theme.SpaceInline).Children(func() {
						action(c, fmt.Sprintf("catalog-%d", e.Index), catalogLabel(e, e.Name), button.ButtonStyle{Variant: button.Quiet}, func() { s.Recorders.stopMicrophones(); s.Page = e.Index; s.Mode = "" })
						text(c, e.Purpose, theme.FontCaption, p.Secondary)
						text(c, fmt.Sprintf("-page %d · %s", e.Index, e.Doc), theme.FontCaption, p.Tertiary)
					})
				}
			})
		})
	}
}
