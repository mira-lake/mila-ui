package gallery

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/filter"
	"github.com/mira-lake/mila-ui/ui/icons"
	"strings"
)

type filterFamily struct{ Forms, Previews, Modules [3]filterDemo }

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
		{ID: "project", Label: filterText(c, "Project", "项目"), Kind: filter.Choice, Icon: icons.Folder(), Operators: eq, DefaultOperator: "eq", Options: projects},
		{ID: "status", Label: filterText(c, "Run status", "运行状态"), Kind: filter.Choice, Icon: icons.CircleDot(), Operators: []filter.Operator{{ID: "in", Label: filterText(c, "is any of", "属于任一")}}, Options: []filter.Option{{ID: "running", Label: filterText(c, "Running", "运行中")}, {ID: "idle", Label: filterText(c, "Idle", "空闲")}, {ID: "failed", Label: filterText(c, "Failed", "失败")}}},
		{ID: "unread", Label: filterText(c, "Unread", "未读"), Kind: filter.Choice, Icon: icons.Mail(), Operators: eq, Options: []filter.Option{{ID: "true", Label: filterText(c, "Yes", "是")}, {ID: "false", Label: filterText(c, "No", "否")}}},
		{ID: "model", Label: filterText(c, "Model / program", "模型 / 程序"), Kind: filter.Choice, Icon: icons.Cpu(), Operators: eq, Options: []filter.Option{{ID: "model-a", Label: "Nova"}, {ID: "model-b", Label: "Orion"}, {ID: "program", Label: filterText(c, "Local program", "本地程序")}}},
		{ID: "activity", Label: filterText(c, "Last activity", "最近活动"), Kind: filter.Choice, Icon: icons.Clock(), Operators: []filter.Operator{{ID: "period", Label: filterText(c, "within", "在此期间")}}, Options: []filter.Option{{ID: "24h", Label: filterText(c, "Past 24 hours", "过去 24 小时")}, {ID: "7d", Label: filterText(c, "Past 7 days", "过去 7 天")}, {ID: "30d", Label: filterText(c, "Past 30 days", "过去 30 天")}}},
	}
}
func (d *filterDemo) init() {
	if !d.Initialized {
		d.Initialized = true
		d.Conditions = []filter.Condition{{ID: "a", Field: "status", Operator: "in", Values: []string{"running"}}, {ID: "b", Field: "unread", Operator: "eq", Values: []string{"true"}}}
	}
}
func renderFilter(c *ui.Context, d *filterDemo, index int) {
	stacked := index == 1
	menuStyle := filter.ClickMenu
	if index == 2 {
		menuStyle = filter.CascadingMenu
	}
	d.init()
	col := ui.Column(c).FillWidth().Gap(18)
	if stacked {
		col.MaxWidth(320)
	}
	col.Children(func() {
		filter.Editor(c, &d.Editor, d.Conditions, filterFields(c, d.Retired), filter.Options{Scope: "sessions", Revision: d.Revision, Stacked: stacked, MenuStyle: menuStyle, OnChange: func(v []filter.Condition) { d.Conditions = v }})
	})
}
func filterSettings(c *ui.Context, d *filterDemo) {
	ui.Row(c).Wrap().Gap(8).Children(func() {
		button.StyleButton(c, ui.Button(c, filterText(c, "Replace conditions", "替换条件")), button.ButtonStyle{Size: button.Small, Variant: button.Quiet}).OnClick(func() {
			d.Revision++
			d.Conditions = []filter.Condition{{ID: "project", Field: "project", Operator: "eq", Values: []string{"p1"}}}
		})
		button.StyleButton(c, ui.Button(c, filterText(c, "Refresh project options", "更新项目选项")), button.ButtonStyle{Size: button.Small, Variant: button.Quiet}).OnClick(func() { d.Retired = !d.Retired })
	})
}
func filterCatalogEntry(index int) CatalogEntry {
	ids := []string{"condition-filter", "condition-filter-sidebar", "condition-filter-cascading"}
	key := []string{"catalog_condition_filter", "catalog_condition_filter_sidebar", "catalog_condition_filter_cascading"}[index]
	return CatalogEntry{ID: ids[index], Index: 590 + index, Name: galleryText("zh-Hans", key+"_name"), ShortName: galleryText("zh-Hans", key+"_short"), Purpose: galleryText("zh-Hans", key+"_purpose"), NavigationGroup: "基础控件", NavigationModule: "选择器", Category: "输入与选择", Doc: "docs/components/filter.md", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		render: func(s *State, c *ui.Context, size demoSize) { renderFilter(c, &s.Filters.Previews[index], index) },
		sections: func(s *State) []documentSection {
			return []documentSection{{ID: "usage", Title: galleryText(s.locale, key+"_name"), Body: func(c *ui.Context, _ float32) {
				d := filterFormState(s, index)
				s.documentExample(c, documentExampleOptions{ID: ids[index], Label: galleryText(c.Locale(), key+"_name"), Code: filterCode(c, d, index), Preview: func() { renderFilter(c, d, index) }, Settings: func() { filterSettings(c, d) }})
			}}}
		}}
}

func filterFormState(s *State, index int) *filterDemo {
	if s.Browser.ModuleStageOnly {
		return &s.Filters.Modules[index]
	}
	return &s.Filters.Forms[index]
}

func filterCode(c *ui.Context, d *filterDemo, index int) string {
	stacked := index == 1
	style := "ClickMenu"
	if index == 2 {
		style = "CascadingMenu"
	}
	d.init()
	var b strings.Builder
	b.WriteString("var state filter.State\nconditions := []filter.Condition{\n")
	for _, v := range d.Conditions {
		fmt.Fprintf(&b, "    {ID: %q, Field: %q, Operator: %q, Text: %q, Values: []string{", v.ID, v.Field, v.Operator, v.Text)
		for _, id := range v.Values {
			fmt.Fprintf(&b, "%q,", id)
		}
		b.WriteString("}},\n")
	}
	b.WriteString("}\nfields := []filter.Field{\n")
	for _, f := range filterFields(c, d.Retired) {
		kind := []string{"Text", "Choice", "Multiple", "Date"}[f.Kind]
		fmt.Fprintf(&b, "    {ID: %q, Label: %q, Kind: filter.%s, DefaultOperator: %q,\n        Operators: []filter.Operator{", f.ID, f.Label, kind, f.DefaultOperator)
		for _, op := range f.Operators {
			fmt.Fprintf(&b, "{ID: %q, Label: %q},", op.ID, op.Label)
		}
		b.WriteString("},\n")
		if len(f.Options) > 0 {
			b.WriteString("        Options: []filter.Option{")
			for _, v := range f.Options {
				fmt.Fprintf(&b, "{ID: %q, Label: %q},", v.ID, v.Label)
			}
			b.WriteString("},\n")
		}
		b.WriteString("    },\n")
	}
	fmt.Fprintf(&b, "}\nfilter.Editor(c, &state, conditions, fields, filter.Options{\n    Scope: \"sessions\", Stacked: %t, Revision: %d, MenuStyle: filter.%s,\n    OnChange: func(next []filter.Condition) { conditions = next },\n})", stacked, d.Revision, style)
	return b.String()
}
