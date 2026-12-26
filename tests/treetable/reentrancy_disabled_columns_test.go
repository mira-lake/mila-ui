package treetable_test

import (
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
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
		st, err := treetable.NewTreeTableState(initial)
		if err != nil {
			t.Fatal(err)
		}
		replaced := false
		cols := []ui.TableColumn{{ID: "name", Title: "Name", Width: 180, Sortable: true}}
		h := testkit.New(t, func() {
			treetable.TreeTable(st, cols, func(id string, _ int) {
				ui.Text(func() string { return st.Label(id) })
			}, treetable.Options{
				Compare: func(_, a, b string) int {
					if !replaced {
						replaced = true
						if err := st.ReplaceRows(replacement); err != nil {
							t.Errorf("reentrant ReplaceRows failed: %v", err)
						}
					}
					la, lb := st.Label(a), st.Label(b)
					switch {
					case la < lb:
						return -1
					case la > lb:
						return 1
					default:
						return 0
					}
				},
			}).Style(s.Size(s.Fill, s.Fill))
		}, testkit.WithSize(480, 320), testkit.WithReduceMotion(true))

		st.SetSort(ui.SortOrder{Column: "name"})
		h.Frame()
		if !replaced {
			t.Fatal("Compare callback did not run")
		}
		if h.HasText("Alpha") || h.HasText("Beta") || h.HasText("Gamma") {
			t.Fatalf("stale pre-replacement rows rendered: %v", h.Texts())
		}
		xRect, okX := h.Find("Xray")
		yRect, okY := h.Find("Yankee")
		if !okX || !okY {
			t.Fatalf("replacement rows missing after reentrant sort: %v", h.Texts())
		}
		if xRect.Y >= yRect.Y {
			t.Fatalf("replacement rows were not sorted cleanly: Xray=%+v Yankee=%+v", xRect, yRect)
		}
		mustRowAccessPlace(t, h, "Xray", 1, 1, 2)
		mustRowAccessPlace(t, h, "Yankee", 1, 2, 2)
	})

	t.Run("always mutating comparator terminates cleanly", func(t *testing.T) {
		st, err := treetable.NewTreeTableState([]treetable.TreeTableRow{
			{ID: "r1", Label: "Row 1"},
			{ID: "r2", Label: "Row 2"},
		})
		if err != nil {
			t.Fatal(err)
		}
		gen := 0
		cols := []ui.TableColumn{{ID: "name", Title: "Name", Width: 180, Sortable: true}}
		h := testkit.New(t, func() {
			treetable.TreeTable(st, cols, func(id string, _ int) {
				ui.Text(func() string { return st.Label(id) })
			}, treetable.Options{
				Compare: func(_, _, _ string) int {
					gen++
					_ = st.ReplaceRows([]treetable.TreeTableRow{
						{ID: "g-a", Label: "Latest A"},
						{ID: "g-b", Label: "Latest B"},
					})
					return 0
				},
			}).Style(s.Size(s.Fill, s.Fill))
		}, testkit.WithSize(480, 320), testkit.WithReduceMotion(true))

		st.SetSort(ui.SortOrder{Column: "name"})
		h.Frame()
		if gen == 0 || gen > 16 {
			t.Fatalf("expected bounded reentrant prepareOrder attempts, got %d Compare calls", gen)
		}
		if !h.HasText("Latest A") || !h.HasText("Latest B") || h.HasText("Row 1") {
			t.Fatalf("fallback did not render latest consistent snapshot: %v", h.Texts())
		}
		mustRowAccessPlace(t, h, "Latest A", 1, 1, 2)
		mustRowAccessPlace(t, h, "Latest B", 1, 2, 2)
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
	st, err := treetable.NewTreeTableState(rows)
	if err != nil {
		t.Fatal(err)
	}
	var activated []string
	var loads []string
	cols := []ui.TableColumn{{ID: "name", Title: "Name", Width: 260}}
	h := testkit.New(t, func() {
		treetable.TreeTable(st, cols, func(id string, _ int) {
			ui.Text(func() string { return st.Label(id) })
		}, treetable.Options{
			OnActivate: func(id string) { activated = append(activated, id) },
			OnLoad:     func(req treetable.TreeTableRequest) { loads = append(loads, req.ID) },
		}).Style(s.Size(s.Fill, s.Fill))
	}, testkit.WithSize(500, 360), testkit.WithReduceMotion(true))

	// Control check: enabled leaf still activates via click and Enter.
	clickTreeRow(t, h.Tester, "Enabled Leaf")
	if len(activated) != 1 || activated[0] != "enabled" {
		t.Fatalf("enabled leaf click did not activate: %v", activated)
	}
	activated = nil
	h.Key(0, ui.KeyEnter)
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
		r, ok := h.Find(tc.label)
		if !ok {
			t.Fatalf("missing row %q", tc.label)
		}
		// Click row body, double-click, press Enter, Space, Right, Left, and click near disclosure arrow.
		h.ClickAt(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
		h.ClickAt(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
		h.Key(0, ui.KeyEnter)
		h.Key(0, ui.KeySpace)
		h.Key(0, ui.KeyRight)
		h.Key(0, ui.KeyLeft)
		// Disclosure chevron sits to the left of the label text inside the first cell.
		arrowX := max(float32(6), r.X-14)
		h.ClickAt(ui.Point{X: arrowX, Y: r.Y + r.H/2})
		h.Frame()

		if st.IsExpanded(tc.id) {
			t.Fatalf("disabled row %q expanded via user interaction", tc.id)
		}
		if len(activated) != 0 {
			t.Fatalf("disabled row %q emitted OnActivate: %v", tc.id, activated)
		}
		if len(loads) != 0 {
			t.Fatalf("disabled row %q triggered OnLoad: %v", tc.id, loads)
		}
		if h.HasText("Hidden Child") {
			t.Fatalf("disabled branch %q revealed children", tc.id)
		}
	}
}

func TestTreeTableNonFiniteColumnWidthsSanitized(t *testing.T) {
	st := treeState(t)
	nan := float32(math.NaN())
	pinf := float32(math.Inf(1))
	ninf := float32(math.Inf(-1))
	colsSig := ui.NewSignalFunc([]ui.TableColumn{
		{ID: "name", Title: "Name", Width: 200, MinWidth: 100, MaxWidth: 320},
		{ID: "meta", Title: "Meta", Width: 140, MinWidth: 80, MaxWidth: 260},
	}, nil)
	var rootEl ui.Element
	h := testkit.New(t, func() {
		rootEl = treetable.TreeTable(st, colsSig, func(id string, col int) {
			if col == 0 {
				ui.Text(func() string { return st.Label(id) })
			} else {
				ui.Text(id)
			}
		}, treetable.Options{}).Style(s.Size(s.Fill, s.Fill))
	}, testkit.WithSize(520, 320), testkit.WithReduceMotion(true))

	// Mutate column definitions to non-finite widths across subsequent frames.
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
		colsSig.Set(bad)
		h.Frame()
		_ = h.Image()
		rootBounds := rootEl.Bounds()
		if math.IsNaN(float64(rootBounds.W)) || math.IsInf(float64(rootBounds.W), 0) || rootBounds.W <= 0 {
			t.Fatalf("non-finite root bounds after bad columns: %+v", rootBounds)
		}
		for _, text := range []string{"Name", "Platform", "Legacy"} {
			r, ok := h.Find(text)
			if !ok || math.IsNaN(float64(r.X)) || math.IsNaN(float64(r.W)) || math.IsInf(float64(r.W), 0) || r.W <= 0 {
				t.Fatalf("text %q corrupted by non-finite column width: ok=%v rect=%+v", text, ok, r)
			}
		}
	}
}

func TestTreeTableDisabledRowControlsBlockedAcrossRetainModes(t *testing.T) {
	for _, retain := range []bool{false, true} {
		name := "default"
		if retain {
			name = "retain"
		}
		t.Run(name, func(t *testing.T) {
			st, err := treetable.NewTreeTableState([]treetable.TreeTableRow{
				{ID: "enabled", Label: "Enabled"},
				{ID: "disabled", Label: "Disabled", Disabled: true},
			})
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(st.Close)

			var clicks []string
			cols := []ui.TableColumn{
				{ID: "name", Title: "Name", Width: 240},
				{ID: "action", Title: "Action", Width: 180},
			}
			h := testkit.New(t, func() {
				treetable.TreeTable(st, cols, func(id string, col int) {
					if col == 0 {
						ui.Button("C0-" + id).OnClick(func() { clicks = append(clicks, "c0:"+id) })
					} else {
						ui.Button("C1-" + id).OnClick(func() { clicks = append(clicks, "c1:"+id) })
					}
				}, treetable.Options{RetainCells: retain}).Style(s.Size(s.Fill, s.Fill))
			}, testkit.WithSize(460, 240), testkit.WithReduceMotion(true))

			// Control: buttons on the enabled row work in both modes.
			h.MustClick("C0-enabled")
			h.MustClick("C1-enabled")
			if len(clicks) != 2 {
				t.Fatalf("enabled row buttons fired %v, want 2 clicks", clicks)
			}
			clicks = nil

			// Disabled row buttons in both columns must be disabled and non-interactive.
			for _, label := range []string{"C0-disabled", "C1-disabled"} {
				btn := h.MustAccessByRole(ui.RoleButton, label)
				if !btn.Disabled {
					t.Fatalf("button %q on disabled row was not marked disabled (retain=%v)", label, retain)
				}
				h.ClickAt(btn.Bounds.Center())
			}
			h.Frame()
			if len(clicks) != 0 {
				t.Fatalf("disabled row buttons executed callbacks (retain=%v): %v", retain, clicks)
			}
		})
	}
}
