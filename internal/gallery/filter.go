package gallery

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/filter"
)

type filterFamily struct{ Forms, Previews, Modules [2]filterDemo }

type filterDemo struct {
	Editor               filter.State
	Conditions           []filter.Condition
	Revision             uint64
	Initialized, Retired bool
}

func filterText(c *ui.Context, en, zh string) string {
	if c.Locale() == "en" {
		return en
	}
	return zh
}
func filterFields(c *ui.Context, retired bool) []filter.Field {
	eq := []filter.Operator{{ID: "eq", Label: filterText(c, "is", "是")}, {ID: "neq", Label: filterText(c, "is not", "不是")}}
	projects := []filter.Option{{ID: "p1", Label: filterText(c, "Atlas · Research workspace", "Atlas · 研究工作区")}, {ID: "p2", Label: "Atlas"}}
	if retired {
		projects = projects[1:]
	}
	return []filter.Field{
		{ID: "project", Label: filterText(c, "Project", "项目"), Kind: filter.Choice, Operators: eq, Options: projects},
		{ID: "status", Label: filterText(c, "Run status", "运行状态"), Kind: filter.Multiple, Operators: []filter.Operator{{ID: "in", Label: filterText(c, "is any of", "属于任一")}}, Options: []filter.Option{{ID: "running", Label: filterText(c, "Running", "运行中")}, {ID: "idle", Label: filterText(c, "Idle", "空闲")}, {ID: "failed", Label: filterText(c, "Failed", "失败")}}},
		{ID: "unread", Label: filterText(c, "Unread", "未读"), Kind: filter.Choice, Operators: eq, Options: []filter.Option{{ID: "true", Label: filterText(c, "Yes", "是")}, {ID: "false", Label: filterText(c, "No", "否")}}},
		{ID: "model", Label: filterText(c, "Model / program", "模型 / 程序"), Kind: filter.Text, Operators: []filter.Operator{{ID: "contains", Label: filterText(c, "contains", "包含")}}},
		{ID: "activity", Label: filterText(c, "Last active date", "最近活动日期"), Kind: filter.Date, Operators: []filter.Operator{{ID: "after", Label: filterText(c, "on or after", "当日或之后")}, {ID: "before", Label: filterText(c, "before", "早于")}}},
	}
}
func renderFilter(c *ui.Context, d *filterDemo, stacked bool) {
	if !d.Initialized {
		d.Initialized = true
		d.Conditions = []filter.Condition{{ID: "a", Field: "status", Operator: "in", Values: []string{"running"}}, {ID: "b", Field: "unread", Operator: "eq", Values: []string{"true"}}}
	}
	col := ui.Column(c).FillWidth().Gap(18)
	if stacked {
		col.MaxWidth(320)
	}
	col.Children(func() {
		filter.Editor(c, &d.Editor, d.Conditions, filterFields(c, d.Retired), filter.Options{Scope: "sessions", Revision: d.Revision, Stacked: stacked, OnChange: func(v []filter.Condition) { d.Conditions = v }})
		ui.Row(c).Wrap().Gap(8).Children(func() {
			button.StyleButton(c, ui.Button(c, filterText(c, "Replace conditions", "替换条件")), button.ButtonStyle{Size: button.Small, Variant: button.Quiet}).OnClick(func() {
				d.Revision++
				d.Conditions = []filter.Condition{{ID: "project", Field: "project", Operator: "eq", Values: []string{"p1"}}}
			})
			button.StyleButton(c, ui.Button(c, filterText(c, "Refresh project options", "更新项目选项")), button.ButtonStyle{Size: button.Small, Variant: button.Quiet}).OnClick(func() { d.Retired = !d.Retired })
		})
	})
}
func filterCatalogEntry(index int) CatalogEntry {
	ids := []string{"condition-filter", "condition-filter-sidebar"}
	key := []string{"catalog_condition_filter", "catalog_condition_filter_sidebar"}[index]
	return CatalogEntry{ID: ids[index], Index: 590 + index, Name: galleryText("zh-Hans", key+"_name"), ShortName: galleryText("zh-Hans", key+"_short"), Purpose: galleryText("zh-Hans", key+"_purpose"), NavigationGroup: "基础控件", NavigationModule: "选择器", Category: "输入与选择", Doc: "docs/components/filter.md", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		render: func(s *State, c *ui.Context, size demoSize) { renderFilter(c, &s.Filters.Previews[index], index == 1) },
		sections: func(s *State) []documentSection {
			return []documentSection{{ID: "usage", Title: galleryText(s.locale, key+"_name"), Body: func(c *ui.Context, _ float32) { renderFilter(c, filterFormState(s, index), index == 1) }}}
		}}
}

func filterFormState(s *State, index int) *filterDemo {
	if s.Browser.ModuleStageOnly {
		return &s.Filters.Modules[index]
	}
	return &s.Filters.Forms[index]
}
