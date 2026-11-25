package gallery

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/filter"
	"github.com/mira-lake/mila-ui/ui/icons"
	"strings"
)

var filterIDs = [...]string{"condition-filter", "condition-filter-sidebar", "condition-filter-cascading"}

type filterFamily struct{ Forms, Previews, Modules [3]filterDemo }

type filterDemo struct {
	Editor               filter.State
	Conditions           []filter.Condition
	Revision             uint64
	Initialized, Retired bool
	conditionVersion     uint64
	code                 exampleCodeCache[filterCodeKey]
}

func filterCopy(language, key string) string {
	return galleryText(language, key)
}

func filterFields(language string, retired bool) []filter.Field {
	eq := []filter.Operator{{ID: "eq", Label: filterCopy(language, "filterDemoIs")}, {ID: "neq", Label: filterCopy(language, "filterDemoIsNot")}}
	projects := []filter.Option{{ID: "p1", Label: filterCopy(language, "filterDemoResearchWorkspace")}, {ID: "p2", Label: "Atlas"}}
	if retired {
		projects = projects[1:]
	}
	return []filter.Field{
		{ID: "project", Label: filterCopy(language, "filterDemoProject"), Kind: filter.Choice, Icon: icons.Folder(), Operators: eq, DefaultOperator: "eq", Options: projects},
		{ID: "status", Label: filterCopy(language, "filterDemoRunStatus"), Kind: filter.Choice, Icon: icons.CircleDot(), Operators: []filter.Operator{{ID: "in", Label: filterCopy(language, "filterDemoIsAnyOf")}}, Options: []filter.Option{{ID: "running", Label: filterCopy(language, "filterDemoRunning")}, {ID: "idle", Label: filterCopy(language, "filterDemoIdle")}, {ID: "failed", Label: filterCopy(language, "filterDemoFailed")}}},
		{ID: "unread", Label: filterCopy(language, "filterDemoUnread"), Kind: filter.Choice, Icon: icons.Mail(), Operators: eq, Options: []filter.Option{{ID: "true", Label: filterCopy(language, "filterDemoYes")}, {ID: "false", Label: filterCopy(language, "filterDemoNo")}}},
		{ID: "model", Label: filterCopy(language, "filterDemoModel"), Kind: filter.Choice, Icon: icons.Cpu(), Operators: eq, Options: []filter.Option{{ID: "model-a", Label: "Nova"}, {ID: "model-b", Label: "Orion"}, {ID: "program", Label: filterCopy(language, "filterDemoLocalProgram")}}},
		{ID: "activity", Label: filterCopy(language, "filterDemoLastActivity"), Kind: filter.Choice, Icon: icons.Clock(), Operators: []filter.Operator{{ID: "period", Label: filterCopy(language, "filterDemoWithin")}}, Options: []filter.Option{{ID: "24h", Label: filterCopy(language, "filterDemoPastDay")}, {ID: "7d", Label: filterCopy(language, "filterDemoPastWeek")}, {ID: "30d", Label: filterCopy(language, "filterDemoPastMonth")}}},
	}
}
func (d *filterDemo) init() {
	if !d.Initialized {
		d.Initialized = true
		d.setConditions([]filter.Condition{{ID: "a", Field: "status", Operator: "in", Values: []string{"running"}}, {ID: "b", Field: "unread", Operator: "eq", Values: []string{"true"}}})
	}
}
func renderFilter(c *ui.Context, d *filterDemo, index int) {
	stacked, menuStyle := filterLayout(index)
	d.init()
	col := ui.Column(c).FillWidth().Gap(18)
	if stacked {
		col.MaxWidth(320)
	}
	col.Children(func() {
		filter.Editor(c, &d.Editor, d.Conditions, filterFields(c.Locale(), d.Retired), filter.Options{Scope: "sessions", Revision: d.Revision, Stacked: stacked, MenuStyle: menuStyle, OnChange: d.setConditions})
	})
}
func filterSettings(c *ui.Context, d *filterDemo) {
	language := c.Locale()
	ui.Row(c).Wrap().Gap(8).Children(func() {
		button.StyleButton(c, ui.Button(c, filterCopy(language, "filterDemoReplace")), button.Style{Size: button.Small, Variant: button.Quiet}).OnClick(func() {
			d.Revision++
			d.setConditions([]filter.Condition{{ID: "project", Field: "project", Operator: "eq", Values: []string{"p1"}}})
		})
		button.StyleButton(c, ui.Button(c, filterCopy(language, "filterDemoRefreshOptions")), button.Style{Size: button.Small, Variant: button.Quiet}).OnClick(func() { d.Retired = !d.Retired })
	})
}
func filterCatalogEntry(index int) CatalogEntry {
	ids := filterIDs
	key := []string{"catalog_condition_filter", "catalog_condition_filter_sidebar", "catalog_condition_filter_cascading"}[index]
	return CatalogEntry{ID: ids[index], Index: 610 + index, Name: galleryText("zh-Hans", key+"_name"), ShortName: galleryText("zh-Hans", key+"_short"), Purpose: galleryText("zh-Hans", key+"_purpose"), NavigationGroup: "基础控件", NavigationModule: "选择器", Category: "输入与选择", Doc: "docs/components/filter.md", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		render: func(s *State, c *ui.Context, size demoSize) { renderFilter(c, &s.Filters.Previews[index], index) },
		sections: func(s *State) []documentSection {
			return []documentSection{{ID: "usage", Title: galleryText(s.locale, key+"_name"), Body: func(c *ui.Context, _ float32) {
				d := filterFormState(s, index)
				s.documentExample(c, documentExampleOptions{ID: ids[index], Label: galleryText(c.Locale(), key+"_name"), Code: d.source(index, c.Locale()), Preview: func() { renderFilter(c, d, index) }, Settings: func() { filterSettings(c, d) }})
			}}}
		}}
}

func filterFormState(s *State, index int) *filterDemo {
	if s.Browser.ModuleStageOnly {
		return &s.Filters.Modules[index]
	}
	return &s.Filters.Forms[index]
}

func filterLayout(index int) (bool, filter.MenuStyle) {
	style := filter.ClickMenu
	if index == 2 {
		style = filter.CascadingMenu
	}
	return index == 1, style
}

func (d *filterDemo) setConditions(next []filter.Condition) {
	d.Conditions = next
	d.conditionVersion++
}

type filterCodeKey struct {
	index                int
	language             string
	revision, conditions uint64
	retired              bool
}

func (d *filterDemo) source(index int, language string) string {
	d.init()
	key := filterCodeKey{index: index, language: language, revision: d.Revision, conditions: d.conditionVersion, retired: d.Retired}
	return d.code.get(key, func() string { return buildFilterCode(d, index, language) })
}

func buildFilterCode(d *filterDemo, index int, language string) string {
	stacked, menuStyle := filterLayout(index)
	style := "ClickMenu"
	if menuStyle == filter.CascadingMenu {
		style = "CascadingMenu"
	}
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
	for _, f := range filterFields(language, d.Retired) {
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
