package treetable_test

import (
	"errors"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/treetable"
)

func TestTreeTableTerminalSnapshotClearsDisclosure(t *testing.T) {
	for _, update := range []string{"replace", "reply"} {
		t.Run(update, func(t *testing.T) {
			s := treeState(t)
			s.SetExpanded("legacy", true)
			if update == "replace" {
				rows := sampleTreeRows()
				rows[1].Children = []treetable.TreeTableRow{}
				if err := s.ReplaceRows(rows); err != nil {
					t.Fatal(err)
				}
			} else {
				req, ok := s.RequestChildren("legacy")
				if !ok {
					t.Fatal("could not load branch")
				}
				if err := s.ReceiveChildren(req, nil, nil); err != nil {
					t.Fatal(err)
				}
			}
			if s.IsExpanded("legacy") || s.HasChildren("legacy") {
				t.Errorf("complete empty result still has disclosure: expanded=%v branch=%v", s.IsExpanded("legacy"), s.HasChildren("legacy"))
			}
			if err := s.ReplaceRows(sampleTreeRows()); err != nil {
				t.Fatal(err)
			}
			if s.IsExpanded("legacy") {
				t.Error("new branch reopened from its obsolete disclosure state")
			}
		})
	}
}

func TestTreeTableResolvedNoticeReturnsCurrentToBranch(t *testing.T) {
	s := treeState(t)
	request, ok := s.RequestChildren("legacy")
	if !ok {
		t.Fatal("could not start a read")
	}
	tt := ui.NewTester(func(c *ui.Context) {
		treetable.TreeTable(c, s, []ui.TableColumn{{ID: "name", Title: "Name"}}, nil, treetable.TreeTableOptions{ReduceMotion: true}).Fill()
	}, 500, 400)
	clickTreeRow(t, tt, "Legacy")
	tt.Key(0, ui.KeyDown)
	if got := s.CurrentID(); got != "" {
		t.Fatalf("Down did not reach the load notice: %q", got)
	}
	if err := s.ReceiveChildren(request, []treetable.TreeTableRow{{ID: "child", Label: "Child"}}, nil); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if got := s.CurrentID(); got != "legacy" {
		t.Fatalf("resolved notice left current row at %q, want legacy", got)
	}
	tt.Key(0, ui.KeyDown)
	if got := s.CurrentID(); got != "child" {
		t.Fatalf("Down after the reply moved to %q, want child", got)
	}
}

func TestTreeTableEmbeddedEnterDoesNotSubmitCurrentRow(t *testing.T) {
	s := treeState(t)
	s.SetExpanded("platform", true)
	s.SetExpanded("api", true)
	var activated []string
	tt := ui.NewTester(func(c *ui.Context) {
		treetable.TreeTable(c, s, []ui.TableColumn{{ID: "name", Title: "Name"}}, func(id string, _ int) {
			ui.Text(c, s.Label(id))
			if id == "stage" {
				ui.Button(c, "Object action").OnClick(func() {})
			}
		}, treetable.TreeTableOptions{
			ReduceMotion: true,
			OnActivate:   func(id string) { activated = append(activated, id) },
		}).Fill()
	}, 500, 400)
	clickTreeRow(t, tt, "Production")
	activated = nil
	if err := tt.Click("Object action"); err != nil {
		t.Fatal(err)
	}
	if !tt.Focused("Object action") {
		t.Fatal("object action did not take focus")
	}
	tt.Key(0, ui.KeyEnter)
	if len(activated) != 0 {
		t.Fatalf("Enter on embedded action activated the table row: %v", activated)
	}
}

func TestTreeTableRetryRequiresLoadHandler(t *testing.T) {
	s := treeState(t)
	req, ok := s.RequestChildren("legacy")
	if !ok {
		t.Fatal("could not start load")
	}
	if err := s.ReceiveChildren(req, nil, errors.New("Offline")); err != nil {
		t.Fatal(err)
	}
	s.SetExpanded("legacy", true)
	var load func(treetable.TreeTableRequest)
	var retryFocused bool
	tt := ui.NewTester(func(c *ui.Context) {
		table := treetable.TreeTable(c, s, []ui.TableColumn{{ID: "name", Title: "Name"}}, nil, treetable.TreeTableOptions{ReduceMotion: true, OnLoad: load}).Fill()
		// Retry is the table's only focusable descendant in this view.
		retryFocused = table.FocusWithin() && !table.Focused()
	}, 500, 400)
	// The SDK exposes the notice as one accessibility row. Try focusing
	// the actual button to distinguish disabled from enabled.
	if err := tt.Click("重试读取"); err != nil {
		t.Fatal(err)
	}
	if retryFocused {
		t.Error("retry took focus without a load handler")
	}
	var got treetable.TreeTableRequest
	load = func(req treetable.TreeTableRequest) { got = req }
	tt.Frame()
	if err := tt.Click("重试读取"); err != nil || got.ID != "legacy" || got.Token == req.Token {
		t.Fatalf("enabled retry did not dispatch the original branch: request=%+v error=%v", got, err)
	}
}

func TestTreeTableResolvedNoticeSurvivesSameFrameReorder(t *testing.T) {
	s := treeState(t)
	req, _ := s.RequestChildren("legacy")
	tt := ui.NewTester(func(c *ui.Context) {
		treetable.TreeTable(c, s, []ui.TableColumn{{ID: "name", Title: "Name"}}, nil, treetable.TreeTableOptions{ReduceMotion: true}).Fill()
	}, 500, 400)
	clickTreeRow(t, tt, "Legacy")
	tt.Key(0, ui.KeyDown)
	rows := append([]treetable.TreeTableRow{{ID: "new", Label: "New"}}, sampleTreeRows()...)
	rows[2].Children = []treetable.TreeTableRow{}
	if err := s.ReplaceRows(rows); err != nil {
		t.Fatal(err)
	}
	if err := s.ReceiveChildren(req, nil, nil); !errors.Is(err, treetable.ErrTreeTableStaleRequest) {
		t.Fatalf("replacement accepted the old notice request: %v", err)
	}
	tt.Frame()
	if got := s.CurrentID(); got != "legacy" {
		t.Fatalf("notice resolved to %q when the original row took its old index", got)
	}
}

func TestTreeTableFocusedLoadButtonsAcceptEnter(t *testing.T) {
	for _, retry := range []bool{false, true} {
		name := "load"
		if retry {
			name = "retry"
		}
		t.Run(name, func(t *testing.T) {
			s := treeState(t)
			if retry {
				req, ok := s.RequestChildren("legacy")
				if !ok {
					t.Fatal("could not start load")
				}
				if err := s.ReceiveChildren(req, nil, errors.New("Offline")); err != nil {
					t.Fatal(err)
				}
			}
			s.SetExpanded("legacy", true)
			var loads []treetable.TreeTableRequest
			var buttonFocused bool
			tt := ui.NewTester(func(c *ui.Context) {
				table := treetable.TreeTable(c, s, []ui.TableColumn{{ID: "name", Title: "Name"}}, nil, treetable.TreeTableOptions{
					ReduceMotion: true,
					OnLoad:       func(req treetable.TreeTableRequest) { loads = append(loads, req) },
				}).Fill()
				buttonFocused = table.FocusWithin() && !table.Focused()
			}, 500, 400)
			tt.Key(0, ui.KeyTab)
			tt.Key(0, ui.KeyTab)
			if !buttonFocused {
				t.Fatal("Tab did not reach the load notice's button")
			}
			tt.Key(0, ui.KeyEnter)
			if len(loads) != 1 || loads[0].ID != "legacy" {
				t.Fatalf("Enter did not dispatch the focused load action: %v", loads)
			}
		})
	}
}
