package gallery

import (
	"slices"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/filter"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type filterFamily struct{ Forms, Previews, Modules [3]filterDemo }

var filterCodes = []string{"Filter-01", "Filter-02", "Filter-03"}

type filterDemo struct {
	Editor           filter.State
	Conditions       []filter.Condition
	Revision         *ui.Signal[uint64]
	Retired          *ui.Signal[bool]
	conditionVersion *ui.Signal[uint64]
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
	if d.Revision != nil {
		return
	}
	d.Revision = ui.NewSignal[uint64](0)
	d.Retired = ui.NewSignal(false)
	d.conditionVersion = ui.NewSignal[uint64](0)
	d.Conditions = []filter.Condition{{ID: "a", Field: "status", Operator: "in", Values: []string{"running"}}, {ID: "b", Field: "unread", Operator: "eq", Values: []string{"true"}}}
}

func (d *filterDemo) conditions() []filter.Condition {
	d.conditionVersion.Get()
	return d.Conditions
}

const filterSidebarWidth = 320

func renderFilter(d *filterDemo, index int) {
	c := ui.Current()
	stacked, menuStyle := filterLayout(index)
	d.init()
	col := ui.Column().Style(style.Width(style.Fill), style.Gap(18))
	if stacked {
		col.Style(style.MaxWidth(filterSidebarWidth))
	}
	col.Children(func() {
		fields := func() []filter.Field { return filterFields(c.Locale(), d.Retired.Get()) }
		ui.Watch(d.Revision.Get, func(next, prev uint64) {
			if next != prev {
				d.Editor.Dismiss()
			}
		})
		filter.Editor(&d.Editor, d.conditions, fields, filter.Options{
			Stacked: stacked, MenuStyle: menuStyle, OnChange: d.setConditions,
		})
	})
}

type filterRun struct {
	id, project, status, unread, model string
	hoursAgo                           int
}

var filterActivityHours = map[string]int{"24h": 24, "7d": 7 * 24, "30d": 30 * 24}

var filterRuns = [...]filterRun{
	{"#105", "p1", "running", "true", "model-a", 1},
	{"#104", "p2", "running", "false", "program", 4},
	{"#103", "p2", "running", "true", "model-b", 26},
	{"#102", "p1", "failed", "true", "program", 72},
	{"#101", "p2", "idle", "false", "model-a", 240},
}

// Each validated Choice has one value, including the status facet.
func (r filterRun) matches(conditions []filter.Condition) bool {
	for _, cond := range conditions {
		value := cond.Values[0]
		var match bool
		switch cond.Field {
		case "project":
			match = r.project == value
		case "status":
			match = r.status == value
		case "unread":
			match = r.unread == value
		case "model":
			match = r.model == value
		case "activity":
			match = r.hoursAgo <= filterActivityHours[value]
		}
		if cond.Operator == "neq" {
			match = !match
		}
		if !match {
			return false
		}
	}
	return true
}

func renderFilterStage(d *filterDemo, index int) {
	if index != 1 {
		renderFilter(d, index)
		return
	}
	ui.Row().Style(style.Width(style.Fill), style.Wrap(true), style.Align(style.Start), style.Justify(style.Center), style.Gap(theme.SpaceSection)).Children(func() {
		ui.Column().Style(style.Width(filterSidebarWidth), style.MaxWidth(style.Percent(100))).Children(func() { renderFilter(d, index) })
		renderFilterRuns(d)
	})
}

func renderFilterRuns(d *filterDemo) {
	d.init()
	c, tokens := ui.Current(), theme.TokensOf()
	fields := ui.NewMemoFunc(func() []filter.Field { return filterFields(c.Locale(), d.Retired.Get()) }, nil)
	results := ui.NewMemoFunc(func() []filterRun {
		conditions := d.conditions()
		if len(filter.Validate(fields.Get(), conditions)) != 0 {
			return nil // An unavailable filter is distinct from a valid query with no matches.
		}
		matches := make([]filterRun, 0, len(filterRuns))
		for _, run := range filterRuns {
			if run.matches(conditions) {
				matches = append(matches, run)
			}
		}
		return matches
	}, func(a, b []filterRun) bool {
		return (a == nil) == (b == nil) && slices.Equal(a, b)
	})
	// Reserve one line per run so clearing filters keeps Settings in place.
	ui.Column().Style(style.Width(256), style.MaxWidth(style.Percent(100)), style.Gap(theme.SpaceInline),
		style.MinHeight(func() float32 {
			line := tokens.Get().Typography.Body * theme.LineHeightBody
			return line + float32(len(filterRuns))*(line+theme.SpaceInline)
		}),
	).Children(func() {
		row := style.Of(style.Width(style.Fill), style.Justify(style.SpaceBetween), style.Gap(theme.SpaceControl))
		unread := browserLabel("filterDemoUnread")
		ui.Row().Style(row).Children(func() {
			ui.Text(func() string {
				runs := results.Get()
				if runs == nil {
					return filterCopy(c.Locale(), "filterDemoUnavailable")
				}
				return galleryText(c.Locale(), "filterDemoRuns", map[string]any{"count": len(runs), "total": len(filterRuns)})
			}).Role(ui.RoleStatus).Style(paintutil.PrimaryLabel(tokens), style.MinWidth(0))
			ui.Show(func() bool { return results.Get() != nil }, func() {
				ui.Text(unread).Style(paintutil.PrimaryLabel(tokens), style.NoShrink(true))
			})
		})
		ui.Show(func() bool { return results.Get() != nil && len(results.Get()) == 0 }, func() {
			ui.Text(browserLabel("filterDemoNoRuns")).Style(paintutil.SecondaryBody(tokens))
		})
		ui.For(results, func(run filterRun) string { return run.id }, func(run filterRun) {
			ui.Row().Key(run.id).Style(row).Children(func() {
				ui.Text(func() string {
					f := fields.Get()
					return run.id + " · " + filterOptionLabel(f, "model", run.model) + " · " + filterOptionLabel(f, "status", run.status)
				}).Style(paintutil.SecondaryBody(tokens), style.MinWidth(0))
				ui.Text(func() string {
					return filterOptionLabel(fields.Get(), "unread", run.unread)
				}).Description(unread).Style(paintutil.SecondaryBody(tokens), style.NoShrink(true))
			})
		})
	})
}

func filterOptionLabel(fields []filter.Field, field, value string) string {
	for _, f := range fields {
		if f.ID != field {
			continue
		}
		for _, option := range f.Options {
			if option.ID == value {
				return option.Label
			}
		}
	}
	return ""
}

func filterSettings(d *filterDemo) {
	d.init()
	ui.Row().Style(style.Wrap(true), style.Gap(8)).Children(func() {
		opts := button.Options{Style: button.Style{Size: button.Small, Variant: button.Quiet}}
		button.Button(pickerText("filterDemoReplace"), opts).OnClick(func() {
			d.Revision.Set(d.Revision.Peek() + 1)
			d.setConditions([]filter.Condition{{ID: "project", Field: "project", Operator: "eq", Values: []string{"p1"}}})
		})
		button.Button(pickerText("filterDemoRefreshOptions"), opts).OnClick(toggleFlag(d.Retired))
	})
}

func filterCatalogEntry(index int) CatalogEntry {
	ids := []string{"condition-filter", "condition-filter-sidebar", "condition-filter-cascading"}
	key := []string{"catalog_condition_filter", "catalog_condition_filter_sidebar", "catalog_condition_filter_cascading"}[index]
	return CatalogEntry{ID: ids[index], Index: 610 + index, Name: galleryText("zh-Hans", key+"_name"), ShortName: galleryText("zh-Hans", key+"_short"), Purpose: galleryText("zh-Hans", key+"_purpose"), NavigationGroup: "基础控件", NavigationModule: "选择器", Category: "输入与选择", Topic: "filter", Guide: "filter", sourceFile: "filter.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		customRender: func(s *State, size demoSize) { renderFilter(&s.Filters.Previews[index], index) },
		sections: func(s *State) documentDetail {
			d := filterFormState(s, index)
			return documentDetail{
				Stages: []documentStage{{
					ID:       "usage",
					Title:    galleryText(s.locale, [...]string{"filterDemoClickHint", "selectUsage", "filterDemoCascadingHint"}[index]),
					Preview:  func(_ float32) { renderFilterStage(d, index) },
					Settings: func() { filterSettings(d) },
				}},
				Code: compiledExample(filterCodes[index]),
			}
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
	d.conditionVersion.Set(d.conditionVersion.Peek() + 1)
}
