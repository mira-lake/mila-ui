package treetableexamples_test

import (
	"cmp"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	treetableexamples "github.com/mira-lake/mila-ui/examples/treetable"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/treetable"
)

func TestTreeTableExamplesSmoke(t *testing.T) {
	ui.TakeTurn(t)
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	records := map[string]struct {
		name, owner        string
		resources, monthly int
	}{
		"platform": {"Platform", "Nathan", 48, 4450},
		"api":      {"API gateway", "Daniel", 16, 2150},
		"prod":     {"api-prod", "Daniel", 12, 1840},
		"legacy":   {"Legacy services", "Nathan", 4, 635},
	}
	renderCell := func(id string, col int) {
		r := records[id]
		switch col {
		case 0:
			ui.Text(r.name)
		case 1:
			ui.Text(r.owner)
		case 2:
			ui.Textf("%d", r.resources)
		case 3:
			ui.Textf("$%d", r.monthly)
		}
	}
	compare := func(col, a, b string) int {
		switch col {
		case "owner":
			return cmp.Compare(records[a].owner, records[b].owner)
		case "resources":
			return cmp.Compare(records[a].resources, records[b].resources)
		case "monthly":
			return cmp.Compare(records[a].monthly, records[b].monthly)
		default:
			return cmp.Compare(records[a].name, records[b].name)
		}
	}

	makeModel := func(lazy bool) *treetable.State {
		t.Helper()
		rows := []treetable.TreeTableRow{
			{ID: "platform", Label: "Platform", Children: []treetable.TreeTableRow{
				{ID: "api", Label: "API gateway", Children: []treetable.TreeTableRow{
					{ID: "prod", Label: "api-prod"},
				}},
			}},
			{ID: "legacy", Label: "Legacy services", HasChildren: lazy},
		}
		m, err := treetable.NewTreeTableState(rows)
		if err != nil {
			t.Fatalf("NewTreeTableState: %v", err)
		}
		m.SetExpanded("platform", true)
		m.SetExpanded("api", true)
		return m
	}

	t.Run("TreeTable-01", func(t *testing.T) {
		model := makeModel(false)
		defer model.Close()
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(style.Fill), style.Padding(theme.SpaceGroup)).Children(func() {
				treetableexamples.TreeTable01(model, renderCell, compare)
			})
		}, 900, 560)
		defer tt.Close()
		if !tt.HasText("api-prod") {
			t.Fatal("missing expanded child row")
		}
	})

	t.Run("TreeTable-02", func(t *testing.T) {
		model := makeModel(false)
		defer model.Close()
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(style.Fill), style.Padding(theme.SpaceGroup)).Children(func() {
				treetableexamples.TreeTable02(model, renderCell, compare)
			})
		}, 900, 560)
		defer tt.Close()
		model.SetChecked("prod", true)
		tt.Frame()
		if model.CheckedLeafCount() != 1 {
			t.Fatalf("checked leaves = %d, want 1", model.CheckedLeafCount())
		}
	})

	t.Run("TreeTable-03", func(t *testing.T) {
		model := makeModel(true)
		defer model.Close()
		var requested treetable.TreeTableRequest
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(style.Fill), style.Padding(theme.SpaceGroup)).Children(func() {
				treetableexamples.TreeTable03(model, renderCell, compare, func(req treetable.TreeTableRequest) {
					requested = req
				})
			})
		}, 900, 560)
		defer tt.Close()
		req, ok := model.RequestChildren("legacy")
		if !ok || req.ID != "legacy" {
			t.Fatal("RequestChildren failed")
		}
		_ = requested
		if err := model.ReceiveChildren(req, []treetable.TreeTableRow{{ID: "legacy-api", Label: "Legacy API"}}, nil); err != nil {
			t.Fatalf("ReceiveChildren: %v", err)
		}
	})
}
