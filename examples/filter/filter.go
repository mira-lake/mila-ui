// Package filterexamples contains canonical, compilable Mila UI condition filter usage examples.
package filterexamples

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/filter"
	"github.com/mira-lake/mila-ui/ui/icons"
)

// Model holds host-owned state for condition filter examples.
type Model struct {
	State      filter.State
	Conditions *ui.Signal[[]filter.Condition]
}

// Filter01 demonstrates a horizontal two-step click-menu condition filter bar.
//
//mila:example Filter-01
func Filter01(model *Model) {
	// Initialize model.Conditions with ui.NewSignalFunc([]filter.Condition{
	// 	{ID: "a", Field: "status", Operator: "in", Values: []string{"running"}},
	// 	{ID: "b", Field: "unread", Operator: "eq", Values: []string{"true"}},
	// }, nil) on the owning model.
	fields := []filter.Field{
		{
			ID: "project", Label: "Project", Kind: filter.Choice, Icon: icons.Folder(), DefaultOperator: "eq",
			Operators: []filter.Operator{{ID: "eq", Label: "is"}, {ID: "neq", Label: "is not"}},
			Options:   []filter.Option{{ID: "p1", Label: "Atlas · Research workspace"}, {ID: "p2", Label: "Atlas"}},
		},
		{
			ID: "status", Label: "Run status", Kind: filter.Choice, Icon: icons.CircleDot(),
			Operators: []filter.Operator{{ID: "in", Label: "is any of"}},
			Options:   []filter.Option{{ID: "running", Label: "Running"}, {ID: "idle", Label: "Idle"}, {ID: "failed", Label: "Failed"}},
		},
		{
			ID: "unread", Label: "Unread", Kind: filter.Choice, Icon: icons.Mail(),
			Operators: []filter.Operator{{ID: "eq", Label: "is"}, {ID: "neq", Label: "is not"}},
			Options:   []filter.Option{{ID: "true", Label: "Yes"}, {ID: "false", Label: "No"}},
		},
		{
			ID: "model", Label: "Model / program", Kind: filter.Choice, Icon: icons.Cpu(),
			Operators: []filter.Operator{{ID: "eq", Label: "is"}, {ID: "neq", Label: "is not"}},
			Options:   []filter.Option{{ID: "model-a", Label: "Nova"}, {ID: "model-b", Label: "Orion"}, {ID: "program", Label: "Local program"}},
		},
		{
			ID: "activity", Label: "Last activity", Kind: filter.Choice, Icon: icons.Clock(),
			Operators: []filter.Operator{{ID: "period", Label: "within"}},
			Options:   []filter.Option{{ID: "24h", Label: "Past 24 hours"}, {ID: "7d", Label: "Past 7 days"}, {ID: "30d", Label: "Past 30 days"}},
		},
	}
	filter.Editor(&model.State, model.Conditions, fields, filter.Options{
		Stacked:   false,
		MenuStyle: filter.ClickMenu,
		OnChange:  model.Conditions.Set,
	})
}

// Filter02 demonstrates a stacked condition filter layout suited to narrow sidebars.
//
//mila:example Filter-02
func Filter02(model *Model) {
	// Initialize model.Conditions with ui.NewSignalFunc([]filter.Condition{
	// 	{ID: "a", Field: "status", Operator: "in", Values: []string{"running"}},
	// 	{ID: "b", Field: "unread", Operator: "eq", Values: []string{"true"}},
	// }, nil) on the owning model.
	fields := []filter.Field{
		{
			ID: "project", Label: "Project", Kind: filter.Choice, Icon: icons.Folder(), DefaultOperator: "eq",
			Operators: []filter.Operator{{ID: "eq", Label: "is"}, {ID: "neq", Label: "is not"}},
			Options:   []filter.Option{{ID: "p1", Label: "Atlas · Research workspace"}, {ID: "p2", Label: "Atlas"}},
		},
		{
			ID: "status", Label: "Run status", Kind: filter.Choice, Icon: icons.CircleDot(),
			Operators: []filter.Operator{{ID: "in", Label: "is any of"}},
			Options:   []filter.Option{{ID: "running", Label: "Running"}, {ID: "idle", Label: "Idle"}, {ID: "failed", Label: "Failed"}},
		},
		{
			ID: "unread", Label: "Unread", Kind: filter.Choice, Icon: icons.Mail(),
			Operators: []filter.Operator{{ID: "eq", Label: "is"}, {ID: "neq", Label: "is not"}},
			Options:   []filter.Option{{ID: "true", Label: "Yes"}, {ID: "false", Label: "No"}},
		},
		{
			ID: "model", Label: "Model / program", Kind: filter.Choice, Icon: icons.Cpu(),
			Operators: []filter.Operator{{ID: "eq", Label: "is"}, {ID: "neq", Label: "is not"}},
			Options:   []filter.Option{{ID: "model-a", Label: "Nova"}, {ID: "model-b", Label: "Orion"}, {ID: "program", Label: "Local program"}},
		},
		{
			ID: "activity", Label: "Last activity", Kind: filter.Choice, Icon: icons.Clock(),
			Operators: []filter.Operator{{ID: "period", Label: "within"}},
			Options:   []filter.Option{{ID: "24h", Label: "Past 24 hours"}, {ID: "7d", Label: "Past 7 days"}, {ID: "30d", Label: "Past 30 days"}},
		},
	}
	filter.Editor(&model.State, model.Conditions, fields, filter.Options{
		Stacked:   true,
		MenuStyle: filter.ClickMenu,
		OnChange:  model.Conditions.Set,
	})
}

// Filter03 demonstrates a horizontal condition filter with cascading hover value submenus.
//
//mila:example Filter-03
func Filter03(model *Model) {
	// Initialize model.Conditions with ui.NewSignalFunc([]filter.Condition{
	// 	{ID: "a", Field: "status", Operator: "in", Values: []string{"running"}},
	// 	{ID: "b", Field: "unread", Operator: "eq", Values: []string{"true"}},
	// }, nil) on the owning model.
	fields := []filter.Field{
		{
			ID: "project", Label: "Project", Kind: filter.Choice, Icon: icons.Folder(), DefaultOperator: "eq",
			Operators: []filter.Operator{{ID: "eq", Label: "is"}, {ID: "neq", Label: "is not"}},
			Options:   []filter.Option{{ID: "p1", Label: "Atlas · Research workspace"}, {ID: "p2", Label: "Atlas"}},
		},
		{
			ID: "status", Label: "Run status", Kind: filter.Choice, Icon: icons.CircleDot(),
			Operators: []filter.Operator{{ID: "in", Label: "is any of"}},
			Options:   []filter.Option{{ID: "running", Label: "Running"}, {ID: "idle", Label: "Idle"}, {ID: "failed", Label: "Failed"}},
		},
		{
			ID: "unread", Label: "Unread", Kind: filter.Choice, Icon: icons.Mail(),
			Operators: []filter.Operator{{ID: "eq", Label: "is"}, {ID: "neq", Label: "is not"}},
			Options:   []filter.Option{{ID: "true", Label: "Yes"}, {ID: "false", Label: "No"}},
		},
		{
			ID: "model", Label: "Model / program", Kind: filter.Choice, Icon: icons.Cpu(),
			Operators: []filter.Operator{{ID: "eq", Label: "is"}, {ID: "neq", Label: "is not"}},
			Options:   []filter.Option{{ID: "model-a", Label: "Nova"}, {ID: "model-b", Label: "Orion"}, {ID: "program", Label: "Local program"}},
		},
		{
			ID: "activity", Label: "Last activity", Kind: filter.Choice, Icon: icons.Clock(),
			Operators: []filter.Operator{{ID: "period", Label: "within"}},
			Options:   []filter.Option{{ID: "24h", Label: "Past 24 hours"}, {ID: "7d", Label: "Past 7 days"}, {ID: "30d", Label: "Past 30 days"}},
		},
	}
	filter.Editor(&model.State, model.Conditions, fields, filter.Options{
		Stacked:   false,
		MenuStyle: filter.CascadingMenu,
		OnChange:  model.Conditions.Set,
	})
}
