package treetable_test

import (
	"math"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/treetable"
)

func TestTreeTableReentrantCompareReplaceRowsDoesNotPanicOrPublishStaleOrder(t *testing.T) {
	t.Run("single replacement during sort", func(t *testing.T) {
		initial := []treetable.TreeTableRow{
			{ID: "a", Label: "Alpha"},
			{ID: "b", Label: "Beta"},
			{ID: "c", Label: "Gamma"},
		}
		replacement := []treetable.TreeTableRow{
			{ID: "y", Label: "Yankee"},
			{ID: "x", Label: "Xray"},
		}
		s, err := treetable.NewTreeTableState(initial)
		if err != nil {
			t.Fatal(err)
		}
		replaced := false
		cols := []ui.TableColumn{{ID: "name", Title: "Name", Width: 180, Sortable: true}}
		tt := ui.NewTester(func(c *ui.Context) {
			treetable.TreeTable(c, s, cols, func(id string, _ int) {
				ui.Text(c, s.Label(id))
			}, treetable.Options{
				ReduceMotion: true,
				Compare: func(_, a, b string) int {
					if !replaced {
						replaced = true
						if err := s.ReplaceRows(replacement); err != nil {
							t.Errorf("reentrant ReplaceRows failed: %v", err)
						}
					}
					la, lb := s.Label(a), s.Label(b)
					switch {
					case la < lb:
						return -1
					case la > lb:
						return 1
					default:
						return 0
					}
				},
			}).Fill()
		}, 480, 320)

		s.Sort = ui.SortOrder{Column: "name"}
		tt.Frame()
		if !replaced {
			t.Fatal("Compare callback did not run")
		}
		if tt.HasText("Alpha") || tt.HasText("Beta") || tt.HasText("Gamma") {
			t.Fatalf("stale pre-replacement rows rendered: %v", tt.Texts())
		}
		xRect, okX := tt.Find("Xray")
		yRect, okY := tt.Find("Yankee")
		if !okX || !okY {
			t.Fatalf("replacement rows missing after reentrant sort: %v", tt.Texts())
		}
		if xRect.Y >= yRect.Y {
			t.Fatalf("replacement rows were not sorted cleanly: Xray=%+v Yankee=%+v", xRect, yRect)
		}
	})

	t.Run("always mutating comparator terminates cleanly", func(t *testing.T) {
		s, err := treetable.NewTreeTableState([]treetable.TreeTableRow{
			{ID: "r1", Label: "Row 1"},
			{ID: "r2", Label: "Row 2"},
		})
		if err != nil {
			t.Fatal(err)
		}
		gen := 0
		cols := []ui.TableColumn{{ID: "name", Title: "Name", Width: 180, Sortable: true}}
		tt := ui.NewTester(func(c *ui.Context) {
			treetable.TreeTable(c, s, cols, func(id string, _ int) {
				ui.Text(c, s.Label(id))
			}, treetable.Options{
				ReduceMotion: true,
				Compare: func(_, _, _ string) int {
					gen++
					_ = s.ReplaceRows([]treetable.TreeTableRow{
						{ID: "g-a", Label: "Latest A"},
						{ID: "g-b", Label: "Latest B"},
					})
					return 0
				},
			}).Fill()
		}, 480, 320)

		s.Sort = ui.SortOrder{Column: "name"}
		tt.Frame()
		if gen == 0 || gen > 16 {
			t.Fatalf("expected bounded reentrant prepareOrder attempts, got %d Compare calls", gen)
		}
		if !tt.HasText("Latest A") || !tt.HasText("Latest B") || tt.HasText("Row 1") {
			t.Fatalf("fallback did not render latest consistent snapshot: %v", tt.Texts())
		}
	})
}

func TestTreeTableDisabledRowsBlockExpandLoadAndActivate(t *testing.T) {
	rows := []treetable.TreeTableRow{
		{ID: "enabled", Label: "Enabled Leaf"},
		{ID: "disabled-leaf", Label: "Disabled Leaf", Disabled: true},
		{ID: "disabled-unloaded", Label: "Disabled Unloaded", HasChildren: true, Disabled: true},
		{
			ID:       "disabled-loaded",
			Label:    "Disabled Loaded",
			Disabled: true,
			Children: []treetable.TreeTableRow{{ID: "hidden-child", Label: "Hidden Child"}},
		},
	}
	s, err := treetable.NewTreeTableState(rows)
	if err != nil {
		t.Fatal(err)
	}
	var activated []string
	var loads []string
	cols := []ui.TableColumn{{ID: "name", Title: "Name", Width: 260}}
	tt := ui.NewTester(func(c *ui.Context) {
		treetable.TreeTable(c, s, cols, func(id string, _ int) {
			ui.Text(c, s.Label(id))
		}, treetable.Options{
			ReduceMotion: true,
			OnActivate:   func(id string) { activated = append(activated, id) },
			OnLoad:       func(req treetable.TreeTableRequest) { loads = append(loads, req.ID) },
		}).Fill()
	}, 500, 360)

	// Control check: enabled leaf still activates via click and Enter.
	clickTreeRow(t, tt, "Enabled Leaf")
	if len(activated) != 1 || activated[0] != "enabled" {
		t.Fatalf("enabled leaf click did not activate: %v", activated)
	}
	activated = nil
	tt.Key(0, ui.KeyEnter)
	if len(activated) != 1 || activated[0] != "enabled" {
		t.Fatalf("enabled leaf Enter did not activate: %v", activated)
	}
	activated = nil

	for _, tc := range []struct {
		id    string
		label string
	}{
		{"disabled-leaf", "Disabled Leaf"},
		{"disabled-unloaded", "Disabled Unloaded"},
		{"disabled-loaded", "Disabled Loaded"},
	} {
		r, ok := tt.Find(tc.label)
		if !ok {
			t.Fatalf("missing row %q", tc.label)
		}
		// Click row body, double-click, press Enter, Space, Right, Left, and click near disclosure arrow.
		tt.ClickAt(r.X+r.W/2, r.Y+r.H/2)
		tt.ClickAt(r.X+r.W/2, r.Y+r.H/2)
		tt.Key(0, ui.KeyEnter)
		tt.Key(0, ui.KeySpace)
		tt.Key(0, ui.KeyRight)
		tt.Key(0, ui.KeyLeft)
		// Disclosure chevron sits to the left of the label text inside the first cell.
		arrowX := max(float32(6), r.X-14)
		tt.ClickAt(arrowX, r.Y+r.H/2)
		tt.Frame()

		if s.IsExpanded(tc.id) {
			t.Fatalf("disabled row %q expanded via user interaction", tc.id)
		}
		if len(activated) != 0 {
			t.Fatalf("disabled row %q emitted OnActivate: %v", tc.id, activated)
		}
		if len(loads) != 0 {
			t.Fatalf("disabled row %q triggered OnLoad: %v", tc.id, loads)
		}
		if tt.HasText("Hidden Child") {
			t.Fatalf("disabled branch %q revealed children", tc.id)
		}
	}
}

func TestTreeTableNonFiniteColumnWidthsSanitized(t *testing.T) {
	s := treeState(t)
	nan := float32(math.NaN())
	pinf := float32(math.Inf(1))
	ninf := float32(math.Inf(-1))
	cols := []ui.TableColumn{
		{ID: "name", Title: "Name", Width: 200, MinWidth: 100, MaxWidth: 320},
		{ID: "meta", Title: "Meta", Width: 140, MinWidth: 80, MaxWidth: 260},
	}
	var rootBounds ui.Rect
	tt := ui.NewTester(func(c *ui.Context) {
		el := treetable.TreeTable(c, s, cols, func(id string, col int) {
			if col == 0 {
				ui.Text(c, s.Label(id))
			} else {
				ui.Text(c, id)
			}
		}, treetable.Options{ReduceMotion: true}).Fill()
		rootBounds = el.Bounds()
	}, 520, 320)

	// Mutate column definitions to non-finite widths across subsequent frames
	// (including after retaining widths from the initial valid frame).
	for _, bad := range [][]ui.TableColumn{
		{
			{ID: "name", Title: "Name", Width: nan, MinWidth: nan, MaxWidth: nan},
			{ID: "meta", Title: "Meta", Width: pinf, MinWidth: ninf, MaxWidth: pinf},
		},
		{
			{ID: "name", Title: "Name", Width: ninf, MinWidth: pinf, MaxWidth: ninf},
			{ID: "meta", Title: "Meta", Width: nan, MinWidth: 120, MaxWidth: 80},
		},
	} {
		cols = bad
		tt.Frame()
		_ = tt.Image()
		if math.IsNaN(float64(rootBounds.W)) || math.IsInf(float64(rootBounds.W), 0) || rootBounds.W <= 0 {
			t.Fatalf("non-finite root bounds after bad columns: %+v", rootBounds)
		}
		for _, text := range []string{"Name", "Platform", "Legacy"} {
			r, ok := tt.Find(text)
			if !ok || math.IsNaN(float64(r.X)) || math.IsNaN(float64(r.W)) || math.IsInf(float64(r.W), 0) || r.W <= 0 {
				t.Fatalf("text %q corrupted by non-finite column width: ok=%v rect=%+v", text, ok, r)
			}
		}
	}
}
