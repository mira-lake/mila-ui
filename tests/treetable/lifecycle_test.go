package treetable_test

import (
	"errors"
	"fmt"
	"reflect"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
	"unsafe"
	"weak"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/treetable"
)

func TestTreeTableMountedSnapshotReleasesRowIDs(t *testing.T) {
	for _, update := range []string{"replace", "reply", "small branch reply"} {
		t.Run(update, func(t *testing.T) {
			children := make([]treetable.TreeTableRow, 64)
			oldIDs := make([]weak.Pointer[byte], len(children))
			for i := range children {
				name := fmt.Sprintf("row-%02d", i)
				data := name + strings.Repeat(".", 4096)
				children[i].ID = data[:len(name)]
				oldIDs[i] = weak.Make(unsafe.StringData(data))
			}
			roots := []treetable.TreeTableRow{{ID: "root", Children: children}}
			if update == "small branch reply" {
				roots = append(roots, treetable.TreeTableRow{ID: "sibling", Disabled: true, Children: benchmarkTreeRows(128)[0].Children})
			}
			s, err := treetable.NewTreeTableState(roots)
			if err != nil {
				t.Fatal(err)
			}
			s.SetExpanded("root", true)
			s.SetAllChecked(true)
			s.SetChecked("row-63", false)
			tt := ui.NewTester(func(c *ui.Context) {
				treetable.TreeTable(c, s, []ui.TableColumn{{ID: "name", Title: "Name"}}, nil,
					treetable.Options{Selectable: true, ReduceMotion: true}).Fill()
			}, 480, 200)
			if !tt.HasText("row-00") || tt.HasText("row-63") {
				t.Fatal("expected only the first rows in the viewport")
			}
			next := []treetable.TreeTableRow{{ID: "row-00"}, {ID: "new"}}
			if update == "replace" {
				err = s.ReplaceRows([]treetable.TreeTableRow{{ID: "root", Children: next}})
			} else {
				req, ok := s.RequestChildren("root")
				if !ok {
					t.Fatal("could not refresh the root")
				}
				err = s.ReceiveChildren(req, next, nil)
			}
			if err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			if !tt.HasText("new") || !slices.Equal(s.CheckedLeafIDs(), []string{"row-00"}) {
				t.Fatal("replacement did not preserve the surviving choice")
			}
			runtime.GC()
			for i, key := range oldIDs {
				if key.Value() != nil {
					t.Errorf("mounted table retained the previous storage for row %d", i)
				}
			}
			runtime.KeepAlive(tt)
		})
	}
}

func TestTreeTableChildRepliesReleaseOversizedIndex(t *testing.T) {
	roots := make([]treetable.TreeTableRow, 8)
	for i := range roots {
		id := fmt.Sprintf("branch-%d", i)
		roots[i].ID = id
		for j := range 16 {
			roots[i].Children = append(roots[i].Children, treetable.TreeTableRow{ID: fmt.Sprintf("%s-%d", id, j)})
		}
	}
	s, err := treetable.NewTreeTableState(roots)
	if err != nil {
		t.Fatal(err)
	}
	index := reflect.ValueOf(s).Elem().FieldByName("tree").FieldByName("nodes")
	initial := index.Pointer()
	refresh := func(id string, children []treetable.TreeTableRow) {
		t.Helper()
		req, ok := s.RequestChildren(id)
		if !ok {
			t.Fatalf("cannot refresh %q", id)
		}
		if err := s.ReceiveChildren(req, children, nil); err != nil {
			t.Fatal(err)
		}
	}
	refresh(roots[0].ID, nil)
	if index.Pointer() != initial {
		t.Fatal("small reply rebuilt the index of the surviving tree")
	}
	for _, branch := range roots[1:6] {
		refresh(branch.ID, nil)
	}
	if index.Pointer() == initial || index.Len() != 40 {
		t.Fatalf("successive removals kept the oversized index or lost rows: %d nodes", index.Len())
	}
	small := index.Pointer()
	refresh(roots[6].ID, benchmarkTreeRows(64))
	if index.Pointer() == small || s.Label("row-0063") == "" {
		t.Fatal("large nested reply did not rebuild a complete index")
	}
}

func TestTreeTableSnapshotKeepsScrolledCursorAndChecks(t *testing.T) {
	rows := benchmarkTreeRows(200)[0].Children
	s, err := treetable.NewTreeTableState(rows)
	if err != nil {
		t.Fatal(err)
	}
	tt := ui.NewTester(func(c *ui.Context) {
		treetable.TreeTable(c, s, []ui.TableColumn{{ID: "name", Title: "Name"}}, nil,
			treetable.Options{Selectable: true, ReduceMotion: true}).Fill()
	}, 500, 250)
	clickTreeRow(t, tt, rows[0].Label)
	tt.Key(0, ui.KeyEnd)
	tt.Key(0, ui.KeySpace)
	last := rows[len(rows)-1]
	before, ok := tt.Find(last.Label)
	if !ok || s.CurrentID() != last.ID || s.CheckState(last.ID) != ui.CheckOn {
		t.Fatal("End and Space did not select the last row")
	}
	if err := s.ReplaceRows(rows); err != nil {
		t.Fatal(err)
	}
	runtime.GC()
	tt.Frame()
	after, ok := tt.Find(last.Label)
	if !ok || after.Y != before.Y || s.CurrentID() != last.ID {
		t.Fatalf("current %q, last row moved from %v to %v", s.CurrentID(), before, after)
	}
	if err := s.ReplaceRows(rows[1:]); err != nil {
		t.Fatal(err)
	}
	s.Close()
	if s.CurrentID() != last.ID || s.CheckState(last.ID) != ui.CheckOn || s.CanSelect(last.ID) {
		t.Fatal("closing before redraw lost the last snapshot")
	}
	tt.Frame()
	if pos, visible := tt.Find(last.Label); !visible || pos.Y != before.Y || s.CurrentID() != last.ID {
		t.Fatalf("closed viewport has current %q and last row at %v (visible=%t)", s.CurrentID(), pos, visible)
	}
}

func TestTreeTableInputAcrossSnapshotBeforeRedraw(t *testing.T) {
	s := treeState(t)
	s.SetExpanded("platform", true)
	s.SetExpanded("api", true)
	var activated string
	tt := ui.NewTester(func(c *ui.Context) {
		treetable.TreeTable(c, s, []ui.TableColumn{{ID: "name", Title: "Name"}}, nil, treetable.Options{
			Selectable: true, ReduceMotion: true, OnActivate: func(id string) { activated = id },
		}).Fill()
	}, 600, 500)
	replace := func() {
		t.Helper()
		if err := s.ReplaceRows(sampleTreeRows()); err != nil {
			t.Fatal(err)
		}
	}
	clickTreeRow(t, tt, "Production")
	replace()
	tt.Key(0, ui.KeyEnd)
	tt.Key(0, ui.KeySpace)
	if s.CurrentID() != "legacy" || s.CheckState("legacy") != ui.CheckOn || s.CheckState("prod") != ui.CheckOff {
		t.Fatalf("End and Space after replacement selected %q, checks %v", s.CurrentID(), s.PendingBranchIDs())
	}
	stage, ok := tt.Find("Staging")
	if !ok {
		t.Fatal("Staging is outside the viewport")
	}
	replace()
	tt.ClickAt(stage.X+120, stage.Y+stage.H/2)
	activated = ""
	tt.Key(0, ui.KeyEnter)
	if s.CurrentID() != "stage" || activated != "stage" {
		t.Fatalf("row click and Enter after replacement: current %q, activated %q", s.CurrentID(), activated)
	}
	platform, ok := tt.Find("Platform")
	if !ok {
		t.Fatal("Platform is outside the viewport")
	}
	replace()
	tt.ClickAt(platform.X+18, platform.Y+platform.H/2)
	tt.Frame()
	if s.IsExpanded("platform") || tt.HasText("Production") {
		t.Fatal("native disclosure after replacement did not collapse the branch")
	}
}

func TestTreeTableDisabledDisclosureDuringSnapshot(t *testing.T) {
	for _, update := range []string{"replace", "reply"} {
		t.Run(update, func(t *testing.T) {
			rows := []treetable.TreeTableRow{
				{ID: "locked", Label: "Locked branch", Disabled: true, Children: []treetable.TreeTableRow{{ID: "child", Label: "Visible child"}}},
				{ID: "other", HasChildren: true},
			}
			s, err := treetable.NewTreeTableState(rows)
			if err != nil {
				t.Fatal(err)
			}
			s.SetExpanded("locked", true)
			var adopt func()
			tt := ui.NewTester(func(c *ui.Context) {
				treetable.TreeTable(c, s, []ui.TableColumn{{ID: "name", Title: "Name"}}, func(id string, _ int) {
					if f := adopt; f != nil {
						adopt = nil
						f()
					}
					ui.Text(c, s.Label(id))
				}, treetable.Options{ReduceMotion: true}).Fill()
			}, 500, 300)
			clickTreeRow(t, tt, "Locked branch")
			if s.CurrentID() != "locked" || !tt.HasText("Visible child") {
				t.Fatal("expected the expanded disabled branch to have the cursor")
			}
			req, ok := s.RequestChildren("other")
			if !ok {
				t.Fatal("could not load sibling")
			}
			// Adopt the snapshot in the frame handling the native Left key.
			adopt = func() {
				if update == "replace" {
					err = s.ReplaceRows(rows)
				} else {
					err = s.ReceiveChildren(req, nil, nil)
				}
			}
			tt.Key(0, ui.KeyLeft)
			if adopt != nil || err != nil {
				t.Fatalf("snapshot did not complete during input: %v", err)
			}
			if !s.IsExpanded("locked") || !tt.HasText("Visible child") {
				t.Fatal("late native input collapsed a disabled branch")
			}
		})
	}
}

func TestDisabledExpansionFollowsHostDuringBuild(t *testing.T) {
	s, err := treetable.NewTreeTableState([]treetable.TreeTableRow{
		{ID: "locked", Disabled: true, Children: []treetable.TreeTableRow{{ID: "child"}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	var change func()
	tt := ui.NewTester(func(c *ui.Context) {
		treetable.TreeTable(c, s, []ui.TableColumn{{Title: "Name"}}, func(id string, _ int) {
			if fn := change; fn != nil {
				change = nil
				fn()
			}
			ui.Text(c, id)
		}, treetable.Options{ReduceMotion: true}).Fill()
	}, 320, 180)
	for _, open := range []bool{true, false} {
		change = func() { s.SetExpanded("locked", open) }
		tt.Frame()
		tt.Frame()
		if s.IsExpanded("locked") != open || tt.HasText("child") != open {
			t.Fatalf("native reconciliation undid host expansion %v", open)
		}
	}
}

func TestDisabledTreeKeepsOpenBranchDuringRelease(t *testing.T) {
	s := treeState(t)
	s.SetExpanded("platform", true)
	var disabled bool
	tt := ui.NewTester(func(c *ui.Context) {
		treetable.TreeTable(c, s, []ui.TableColumn{{Title: "Name"}}, nil, treetable.Options{Disabled: disabled, ReduceMotion: true}).Fill()
	}, 420, 240)
	row, ok := tt.AccessByRole(ui.RoleTreeItem, "Platform")
	if !ok {
		t.Fatal("missing open branch")
	}
	x, y := row.Bounds.X+18, row.Bounds.Y+row.Bounds.H/2
	tt.Press(x, y)
	if !s.IsExpanded("platform") {
		t.Fatal("press collapsed the branch before release")
	}
	disabled = true
	tt.Release(x, y)
	if !s.IsExpanded("platform") {
		t.Fatal("release on the disabled table collapsed a host-opened branch")
	}
}

func TestEmptyReplyRetiresDisabledDisclosure(t *testing.T) {
	s, err := treetable.NewTreeTableState([]treetable.TreeTableRow{{ID: "branch", Disabled: true, HasChildren: true}})
	if err != nil {
		t.Fatal(err)
	}
	s.SetExpanded("branch", true)
	tt := ui.NewTester(func(c *ui.Context) {
		treetable.TreeTable(c, s, []ui.TableColumn{{Title: "Name"}}, nil, treetable.Options{}).Fill()
	}, 420, 240)
	req, ok := s.RequestChildren("branch")
	if !ok {
		t.Fatal("host request rejected")
	}
	if err := s.ReceiveChildren(req, nil, nil); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if s.IsExpanded("branch") || s.HasChildren("branch") {
		t.Fatal("empty reply restored a retired disclosure")
	}
}

func TestLoadingNoticeRestsInInactiveWindow(t *testing.T) {
	s := treeState(t)
	s.SetExpanded("legacy", true)
	if _, ok := s.RequestChildren("legacy"); !ok {
		t.Fatal("expected a loading branch")
	}
	paints := 0
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Box(c).Fill().DrawOver(func(p *ui.Painter, _ ui.Rect) {
			paints++
			p.After(time.Hour)
		}).Children(func() {
			treetable.TreeTable(c, s, []ui.TableColumn{{Title: "Name"}}, nil, treetable.Options{}).Fill()
		})
	}, 400, 260)
	for _, active := range []bool{true, false, true} {
		tt.SetWindowActive(active)
		tt.Frame()
		before := paints
		tt.Advance(250 * time.Millisecond)
		if (paints > before) != active {
			t.Fatalf("active=%v: loading notice caused %d further paints", active, paints-before)
		}
	}
}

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
		treetable.TreeTable(c, s, []ui.TableColumn{{ID: "name", Title: "Name"}}, nil, treetable.Options{ReduceMotion: true}).Fill()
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
		}, treetable.Options{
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
		table := treetable.TreeTable(c, s, []ui.TableColumn{{ID: "name", Title: "Name"}}, nil, treetable.Options{ReduceMotion: true, OnLoad: load}).Fill()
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
		treetable.TreeTable(c, s, []ui.TableColumn{{ID: "name", Title: "Name"}}, nil, treetable.Options{ReduceMotion: true}).Fill()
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
				table := treetable.TreeTable(c, s, []ui.TableColumn{{ID: "name", Title: "Name"}}, nil, treetable.Options{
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
