package tableexamples_test

import (
	"cmp"
	"math"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	tableexamples "github.com/mira-lake/mila-ui/examples/table"
	"github.com/mira-lake/mila-ui/ui/icons/brands"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func sampleProjects() []tableexamples.Project {
	return []tableexamples.Project{
		{ID: "aurora", Name: "Aurora redesign", Owner: "Emma Collins", Status: "Review", Due: 16, Score: 92},
		{ID: "billing", Name: "Billing migration", Owner: "Noah Williams", Status: "Active", Due: 24, Score: 86},
		{ID: "cinder", Name: "Cinder analytics", Owner: "Inez Park", Status: "Risk", Due: 18, Score: 64},
	}
}

func compareProjects(a, b tableexamples.Project, order ui.SortOrder) int {
	n := cmp.Compare(a.Name, b.Name)
	switch order.Column {
	case "owner":
		n = cmp.Compare(a.Owner, b.Owner)
	case "due":
		n = cmp.Compare(a.Due, b.Due)
	case "score":
		n = cmp.Compare(a.Score, b.Score)
	}
	if order.Descending {
		return -n
	}
	return n
}

func renderProjectCell(row tableexamples.Project, colID string) {
	switch colID {
	case "name":
		ui.Text(row.Name)
	case "owner":
		ui.Text(row.Owner)
	case "status":
		ui.Text(row.Status)
	case "due":
		ui.Textf("11/%02d", row.Due)
	case "score":
		ui.Textf("%d", row.Score)
	}
}

func newTableModel() *tableexamples.Model {
	return &tableexamples.Model{
		Selected:    ui.NewSet[string](),
		Sort:        ui.NewSignal(ui.SortOrder{}),
		Layout:      ui.NewSignalFunc(ui.TableLayout{}, ui.TableLayout.Equal),
		Hidden:      ui.NewSet[string](),
		ColumnsOpen: ui.NewSignal(false),
	}
}

func TestTableExamplesSmoke(t *testing.T) {
	ui.TakeTurn(t)
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})

	t.Run("Table-01", func(t *testing.T) {
		model := newTableModel()
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(style.Fill), style.Padding(theme.SpaceGroup)).Children(func() {
				tableexamples.Table01(model, sampleProjects(), compareProjects, renderProjectCell)
			})
		}, 920, 440)
		defer tt.Close()

		if err := tt.Click("Select Aurora redesign"); err != nil {
			t.Fatalf("select row: %v", err)
		}
		if !model.Selected.Has("aurora") {
			t.Fatal("aurora not selected")
		}
	})

	t.Run("Table-02", func(t *testing.T) {
		model := newTableModel()
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(style.Fill), style.Gap(theme.SpaceControl), style.Padding(theme.SpaceGroup)).Children(func() {
				tableexamples.Table02(model, sampleProjects(), compareProjects, renderProjectCell)
			})
		}, 920, 480)
		defer tt.Close()

		if err := tt.Click("Columns"); err != nil {
			t.Fatalf("open Columns menu: %v", err)
		}
		if !model.ColumnsOpen.Peek() {
			t.Fatal("columns menu did not open")
		}
	})

	t.Run("Table-04", func(t *testing.T) {
		rows := ui.NewSignalFunc(sampleProjects(), nil)
		open := ui.NewSet[string]()
		sort := ui.NewSignal(ui.SortOrder{})
		tt := ui.NewTester(func() { theme.AdoptAppearance(app); tableexamples.Table04(rows, open, sort) }, 720, 400)
		defer tt.Close()
		if err := tt.Click("Aurora redesign"); err != nil {
			t.Fatal(err)
		}
		if !open.PeekHas("aurora") || !tt.HasExactText("Review") || !tt.HasExactText("Score") || !tt.HasExactText("92") {
			t.Fatal("project details missing")
		}
	})

	t.Run("Table-03", func(t *testing.T) {
		model := &tableexamples.ValueBarModel{
			Sort:        ui.NewSignal(ui.SortOrder{Column: "hours", Descending: true}),
			EntranceKey: ui.NewSignal("initial"),
		}
		rows := []tableexamples.ModelRow{
			{ID: "claude", Name: "Claude Sonnet 4", Icon: brands.Claude(), Hours: 142.6, HoursKnown: true, TokensM: 18.4, TokensKnown: true, CostUSD: 64.20, CostKnown: true},
			{ID: "local", Name: "Local Llama", Hours: math.NaN(), HoursKnown: false, TokensM: math.NaN(), TokensKnown: false, CostUSD: math.NaN(), CostKnown: false},
		}
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(style.Fill), style.Padding(theme.SpaceGroup)).Children(func() {
				tableexamples.Table03(model, rows)
			})
		}, 920, 420)
		defer tt.Close()

		if !tt.HasText("Claude Sonnet 4") {
			t.Fatal("missing ranked model row")
		}
		if _, ok := tt.AccessNamed("$64.20"); !ok {
			t.Fatal("missing accessible cost label")
		}
	})
}
