package filter_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/filter"
)

func TestFilterZeroIdleRepaintsAndCleanUnmount(t *testing.T) {
	mounted := ui.NewSignal(true)
	var st filter.State
	conditions := ui.NewSignalFunc([]filter.Condition{
		{ID: "status", Field: "status", Operator: "in", Values: []string{"running"}},
	}, nil)
	filterFields := []filter.Field{
		{
			ID:        "status",
			Label:     "Status",
			Kind:      filter.Choice,
			Operators: []filter.Operator{{ID: "in", Label: "is"}},
			Options: []filter.Option{
				{ID: "running", Label: "Running"},
				{ID: "idle", Label: "Idle"},
			},
		},
		{
			ID:        "region",
			Label:     "Region",
			Kind:      filter.Choice,
			Operators: []filter.Operator{{ID: "eq", Label: "is"}},
			Options: []filter.Option{
				{ID: "us-west", Label: "US West"},
				{ID: "eu-central", Label: "EU Central"},
			},
		},
	}

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(560), s.Height(s.Fill), s.Padding(16)).Children(func() {
			ui.Show(mounted, func() {
				filter.Editor(&st, conditions, filterFields, filter.Options{
					OnChange: conditions.Set,
				}).Key("filter-idle")
			})
		})
	}, testkit.WithSize(640, 480))
	h.SetLocale("en")
	h.Frame()

	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)

	// Open the add-filter menu, verify it settles with zero idle repaints, then select a condition.
	h.MustClickRole(ui.RoleButton, "Add filter")
	testkit.Settle(t, h, 120)
	if !st.Open() {
		t.Fatal("Filter menu did not open")
	}
	testkit.AssertZeroIdleRepaints(t, h, 100)

	h.MustClickRole(ui.RoleMenuItem, "Region")
	testkit.Settle(t, h, 120)
	h.MustClickRole(ui.RoleMenuItemRadio, "US West")
	testkit.Settle(t, h, 120)
	if len(conditions.Peek()) != 2 {
		t.Fatalf("expected 2 filter conditions after adding region, got %d", len(conditions.Peek()))
	}
	testkit.AssertZeroIdleRepaints(t, h, 100)

	// Reopen the filter menu and verify clean unmount while open.
	h.MustClickRole(ui.RoleButton, "Add filter")
	testkit.Settle(t, h, 120)
	testkit.AssertCleanUnmount(t, h, mounted)
}
