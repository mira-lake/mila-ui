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

var catalogCategories = []string{"基础", "布局", "阅读", "交互", "工作台", "设置"}

// Catalog returns independent metadata; indices remain the original -page values.
func Catalog() []CatalogEntry {
	entries := make([]CatalogEntry, len(pageNames))
	for i, name := range pageNames {
		category, purpose, doc := catalogLocation(i)
		entries[i] = CatalogEntry{i, name, category, purpose, "docs/" + doc + ".md"}
	}
	return entries
}

func catalogLocation(i int) (string, string, string) {
	switch {
	case i == 0:
		return "基础", "主题 字体 颜色 深浅 尺度", "foundation"
	case i == 1:
		return "基础", "确认 取消 按钮 忙碌 禁用 动作", "buttons"
	case i <= 4:
		return "交互", "输入 编辑 表单 保存 密钥 数字 选择", "fields"
	case i <= 8:
		return "交互", "搜索 导航 过滤 选择 菜单", "navigation"
	case i <= 11:
		return "布局", "浮层 提示 弹窗 抽屉 披露 面板", "panels"
	case i == 12:
		return "布局", "分栏 拖动 展开 恢复", "split"
	case i <= 15:
		return "布局", "列表 数据表 文件树 查询 分页", "collections"
	case i == 18:
		return "工作台", "原轮 Working 用量 结算", "working-metrics"
	case i <= 19:
		return "基础", "状态 徽标 快捷键 进度 加载 空 错误", "status"
	case i <= 23:
		return "阅读", "Markdown 源码 JSON 原文 复制 媒体", "reading"
	case i <= 25:
		return "设置", "设置目录 定位 条件 高级 字段", "settings-layouts"
	case i <= 28:
		return "交互", "日期 时间 报告 周期 范围 取消", "dates"
	}
	docs := []string{"sessions", "sessions", "name-editing", "directory", "preparation", "archive", "media", "questions", "tasks", "activity", "round-error", "approvals", "elicitation", "statistics-preferences", "context-capacity", "proposal", "context-reader", "goals", "recaps", "sidechat", "environment", "message-flow", "message-history", "chapters", "compression", "pending-queue", "native-queue", "request-reader", "files", "task-panel", "runtime", "notifications", "operation-feedback", "git-panel", "git-diff", "git-history", "settings-general", "settings-appearance", "settings-chat", "settings-shortcuts", "settings-notifications", "settings-session-files-git", "usage-report", "managed-agents", "managed-resources", "settings-workspace", "settings-storage", "settings-access", "settings-about", "settings-programs", "settings-accounts", "settings-native-config", "settings-native-resources", "settings-plugins-sync", "command-output", "terminal-session"}
	category := "工作台"
	if i >= 65 && i != 71 && i != 72 && i != 73 && i < 83 {
		category = "设置"
	}
	if i >= 44 && i <= 45 || i >= 50 && i <= 53 || i == 56 || i == 63 || i >= 83 {
		category = "阅读"
	}
	doc := docs[i-29]
	return category, pageNames[i] + " · 合成资料 · 原对象交互、详情与回执", doc
}

// SearchCatalog matches names, uses, categories, documentation and stable indices.
func SearchCatalog(query, category string) []CatalogEntry {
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
