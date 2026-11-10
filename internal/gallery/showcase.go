package gallery

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
)

// CatalogEntry locates one stable primary example and its version-matched usage.
type CatalogEntry struct {
	Index                        int
	Name, Category, Purpose, Doc string
}

var catalogCategories = browserGroups

// Catalog returns independent metadata; indices remain the original -page values.
func Catalog() []CatalogEntry {
	entries := make([]CatalogEntry, len(pageNames))
	for i, name := range pageNames {
		doc := catalogDoc(i)
		entries[i] = CatalogEntry{i, name, browserGroup(i), browserPurposes[i], "docs/" + doc + ".md"}
	}
	return entries
}

var catalogDocs = [...]string{"foundation", "buttons", "fields", "fields", "fields", "navigation", "navigation", "navigation", "navigation", "panels", "panels", "panels", "split", "collections", "collections", "collections", "status", "status", "working-metrics", "status", "reading", "reading", "reading", "reading", "settings-layouts", "settings-layouts", "dates", "dates", "dates", "sessions", "sessions", "name-editing", "directory", "preparation", "archive", "media", "questions", "tasks", "activity", "round-error", "approvals", "elicitation", "statistics-preferences", "context-capacity", "proposal", "context-reader", "goals", "recaps", "sidechat", "environment", "message-flow", "message-history", "chapters", "compression", "pending-queue", "native-queue", "request-reader", "files", "task-panel", "runtime", "notifications", "operation-feedback", "git-panel", "git-diff", "git-history", "settings-general", "settings-appearance", "settings-chat", "settings-shortcuts", "settings-notifications", "settings-session-files-git", "usage-report", "managed-agents", "managed-resources", "settings-workspace", "settings-storage", "settings-access", "settings-about", "settings-programs", "settings-accounts", "settings-native-config", "settings-native-resources", "settings-plugins-sync", "command-output", "terminal-session"}

func catalogDoc(i int) string { return catalogDocs[i] }

// SearchCatalog matches names, uses, categories, documentation and stable indices.
func SearchCatalog(query, category string) []CatalogEntry {
	// Keep the earlier internal category names as search aliases.
	aliases := map[string]string{"基础": "基础与动作", "交互": "输入与选择", "布局": "布局与容器", "阅读": "阅读与媒体", "工作台": "Mila 专用组合", "设置": "Mila 专用组合"}
	if alias, ok := aliases[category]; ok {
		category = alias
	}
	words := strings.Fields(strings.ToLower(query))
	var out []CatalogEntry
	for _, e := range Catalog() {
		if category != "" && category != "全部分类" && category != e.Category {
			continue
		}
		haystack := strings.ToLower(fmt.Sprintf("%d %s %s %s %s", e.Index, e.Name, e.Category, e.Purpose, e.Doc))
		match := true
		for _, word := range words {
			if !strings.Contains(haystack, word) {
				match = false
				break
			}
		}
		if match {
			out = append(out, e)
		}
	}
	return out
}

// View keeps each full-page consumer under the same native parent while hidden.
func (s *State) View(c *ui.Context) {
	if s.closed {
		return
	}
	if s.ComponentsOnly && s.Mode != "" && s.Mode != "catalog" {
		s.Mode = "catalog"
	}
	s.componentActivity(s.Mode == "")
	if s.SettingsAppearance.Adopted && s.SettingsAppearance.Style != nil && s.Appearance != s.SettingsAppearance.Style {
		s.AdoptAppearance(s.SettingsAppearance.Style)
		if s.Workbench != nil {
			s.Workbench.SetAppearance(s.Appearance)
		}
	}
	if s.Appearance.Theme.Dark != s.Dark {
		mode := mila.AppearanceLight
		if s.Dark {
			mode = mila.AppearanceDark
		}
		s.AdoptAppearance(mila.NewAppearance(mila.AppearanceOptions{Mode: mode}))
	}
	s.SettingsAppearance.PreviewAppearance = s.Appearance
	c.SetTheme(s.Appearance.Theme)
	if s.ComponentsOnly {
		s.browserView(c)
		return
	}
	w, h := c.Size()
	// The fixed host toolbar owns 64 DIP; consumers receive only the remainder.
	ui.Column(c).Fill().Background(c.Theme().Background).Children(func() {
		ui.Row(c).Height(64).FillWidth().Padding(mila.SpaceControl).Gap(mila.SpaceInline).AlignItems(ui.Center).Children(func() {
			action(c, "showcase-home", "mila / ui", mila.ButtonStyle{Variant: mila.Quiet}, func() { s.Mode = "catalog" })
			if !s.ComponentsOnly {
				action(c, "showcase-workbench", "工作台", mila.ButtonStyle{Variant: mila.Quiet}, func() { s.Mode = "workbench" })
				action(c, "showcase-settings", "设置", mila.ButtonStyle{Variant: mila.Quiet}, func() { s.Mode = "settings" })
			}
			if s.PreviewVersion != "" {
				ui.Text(c, s.PreviewVersion).FontSize(mila.FontCaption).TextColor(c.Theme().TextMuted)
			}
			themeLabel := "浅色主题"
			if !s.Dark {
				themeLabel = "深色主题"
			}
			action(c, "showcase-theme", themeLabel, mila.ButtonStyle{Variant: mila.Quiet}, func() {
				s.SettingsAppearance.Adopted = false
				mode := mila.AppearanceLight
				if !s.Dark {
					mode = mila.AppearanceDark
				}
				s.AdoptAppearance(mila.NewAppearance(mila.AppearanceOptions{Mode: mode}))
				if s.Workbench != nil {
					s.Workbench.SetAppearance(s.Appearance)
				}
			})
		})
		remaining := max(float32(0), h-64)
		c.Key("showcase-catalog")
		ui.Scroll(c).Hidden(s.Mode != "catalog").FillWidth().Height(remaining).Padding(mila.SpaceSection).Gap(mila.SpaceSection).Children(func() { s.catalogView(c, w) })
		c.Key("showcase-components")
		ui.Column(c).Hidden(s.Mode != "").FillWidth().Height(remaining).MinHeight(0).Children(func() { s.componentView(c) })
		c.Key("showcase-settings")
		ui.Column(c).Hidden(s.Mode != "settings").FillWidth().Height(remaining).MinHeight(0).Children(func() {
			s.FullSettings.Visible = s.Mode == "settings"
			s.FullSettings.View(c, w, remaining, s.Appearance)
		})
		if s.Workbench != nil {
			c.Key("showcase-workbench")
			ui.Column(c).Hidden(s.Mode != "workbench").FillWidth().Height(remaining).MinHeight(0).Children(func() {
				s.Workbench.Visible = s.Mode == "workbench"
				s.Workbench.Width = w
				s.Workbench.Height = remaining
				s.Workbench.View(c)
			})
		}
	})
}

func (s *State) catalogView(c *ui.Context, width float32) {
	p := mila.Colors(s.Dark)
	ui.Text(c, "把界面，放回使用之中。").FontSize(mila.FontTitle).FontWeight(600)
	text(c, fmt.Sprintf("Mila UI · %d 个可操作组件示例。", PageCount()), mila.FontSection, p.Secondary)
	text(c, "从用途寻找部件，在同一程序里体验交互、设置与阅读。全部数据为合成示例。", mila.FontBody, p.Tertiary)
	if !s.ComponentsOnly {
		mila.ActionGroup(c).Children(func() {
			action(c, "catalog-workbench", "探索完整工作台", mila.ButtonStyle{Variant: mila.Primary}, func() { s.Mode = "workbench" })
			action(c, "catalog-settings", "浏览 N01—N20 设置", mila.ButtonStyle{}, func() { s.Mode = "settings" })
		})
	}
	c.Key("catalog-search")
	mila.StyleInput(c, ui.TextInput(c, &s.Query)).Label("搜索名称或用途").Placeholder("例如：保存、Markdown、快捷键、终端").FillWidth()
	categories := append([]string{"全部分类"}, catalogCategories...)
	if s.Category == "" {
		s.Category = "全部分类"
	}
	ui.Select(c, &s.Category, categories).Label("分类").FillWidth()
	matches := SearchCatalog(s.Query, s.Category)
	text(c, fmt.Sprintf("%d / %d 个示例 · 保留原 -page 索引", len(matches), PageCount()), mila.FontCaption, p.Tertiary)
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
		ui.Column(c).FillWidth().Gap(mila.SpaceControl).Children(func() {
			ui.Text(c, category).FontSize(mila.FontSection).FontWeight(600)
			row := ui.Row(c).FillWidth().Wrap().Gap(mila.SpaceControl).AlignItems(ui.Stretch)
			row.Children(func() {
				for _, e := range entries {
					c.Key(e.Index)
					cardWidth := float32(280)
					if width < 720 {
						cardWidth = max(0, width-2*mila.SpaceSection)
					}
					mila.InfoCard(c).Width(cardWidth).Padding(mila.SpaceControl).Gap(mila.SpaceInline).Children(func() {
						action(c, fmt.Sprintf("catalog-%d", e.Index), e.Name, mila.ButtonStyle{Variant: mila.Quiet}, func() { s.Page = e.Index; s.Mode = "" })
						text(c, e.Purpose, mila.FontCaption, p.Secondary)
						text(c, fmt.Sprintf("-page %d · %s", e.Index, e.Doc), mila.FontCaption, p.Tertiary)
					})
				}
			})
		})
	}
}
