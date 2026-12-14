package menu

import (
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func projectMenuTree(groups []MenuGroup) ([]MenuGroup, overlay.SubmenuSource[MenuGroup]) {
	out := make([]MenuGroup, len(groups))
	for gi, g := range groups {
		cg := g
		cg.Items = make([]Entry, len(g.Items))
		for ii, e := range g.Items {
			ce := e
			if len(e.Children) > 0 {
				ce.Children = []MenuGroup{{ID: "sub"}}
			}
			cg.Items[ii] = ce
		}
		out[gi] = cg
	}
	return out, func(gi, ii int) ([]MenuGroup, overlay.SubmenuSource[MenuGroup]) {
		if gi < 0 || gi >= len(groups) || ii < 0 || ii >= len(groups[gi].Items) {
			return nil, nil
		}
		ch := groups[gi].Items[ii].Children
		if len(ch) == 0 {
			return nil, nil
		}
		return projectMenuTree(ch)
	}
}

func TestProjectedSubmenuSearchGrandchildValidatesIntermediateAncestors(t *testing.T) {
	ui.TakeTurn(t)
	for _, mutation := range []string{
		"none",
		"disable-root-filter",
		"disable-cloud",
		"disable-region",
		"clear-region-children",
		"replace-region-children",
	} {
		t.Run(mutation, func(t *testing.T) {
			open := ui.NewSignal(false)
			regionChecked := ui.NewSignal(false)
			var actions []string
			children := []MenuGroup{{
				ID: "root",
				Items: []Entry{{
					ID:                "filter",
					Label:             "Filter",
					SearchPlaceholder: "Search...",
					Children: []MenuGroup{{
						ID: "clouds",
						Items: []Entry{{
							ID:    "cloud",
							Label: "Cloud",
							Children: []MenuGroup{{
								ID: "regions",
								Items: []Entry{{
									ID:    "region",
									Label: "Region",
									Children: []MenuGroup{{
										ID: "zones",
										Items: []Entry{
											{ID: "us-west-2", Label: "us-west-2", Checked: regionChecked, Control: MenuControlCheckbox},
										},
									}},
								}},
							}},
						}},
					}},
				}},
			}}

			tt := ui.NewTester(func() {
				theme.Adopt(ui.NewSignal(theme.AppearanceLight))
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
					parts := button.MenuButton(open, "View", button.Options{})
					var latestSource overlay.SubmenuSource[MenuGroup]
					rootProxy := func(gi, ii int) ([]MenuGroup, overlay.SubmenuSource[MenuGroup]) {
						if latestSource == nil {
							return nil, nil
						}
						return latestSource(gi, ii)
					}
					readProjected := func() []MenuGroup {
						pg, src := projectMenuTree(children)
						latestSource = src
						return pg
					}
					overlay.WithSubmenuSource[MenuGroup](parts.Trigger, rootProxy, func() {
						BuildPopupNavigation(parts, readProjected, Options{
							Label:    prop.Str("View"),
							Width:    260,
							OnAction: func(id string) { actions = append(actions, id) },
						}, true, nil)
					})
				})
			}, 720, 480)
			defer tt.Close()
			tt.SetPreferences(ui.Preferences{ReduceMotion: true})
			tt.Frame()

			if err := tt.Click("View"); err != nil {
				t.Fatal(err)
			}
			filterRow, ok := tt.AccessByRole(ui.RoleMenuItem, "Filter")
			if !ok {
				t.Fatal("missing Filter item")
			}
			tt.MoveTo(filterRow.Bounds.Center())
			tt.Advance(250 * time.Millisecond)
			tt.Type("us-west")

			leaf, ok := tt.AccessByRole(ui.RoleMenuItemCheckBox, "us-west-2")
			if !ok {
				t.Fatal("missing projected leaf us-west-2")
			}
			pt := leaf.Bounds.Center()
			tt.Press(pt, 0)
			if mutation != "none" {
				filter := &children[0].Items[0]
				cloud := &filter.Children[0].Items[0]
				region := &cloud.Children[0].Items[0]
				switch mutation {
				case "disable-root-filter":
					filter.Disabled = true
				case "disable-cloud":
					cloud.Disabled = true
				case "disable-region":
					region.Disabled = true
				case "clear-region-children":
					region.Children = nil
				case "replace-region-children":
					region.Children = []MenuGroup{{
						ID:    "other-zones",
						Items: []Entry{{ID: "eu-north-1", Label: "eu-north-1"}},
					}}
				}
			}
			tt.Release(pt)

			if mutation == "none" {
				if !regionChecked.Peek() || !slices.Equal(actions, []string{"us-west-2"}) {
					t.Fatalf("unmutated projected grandchild did not dispatch: checked=%v actions=%v", regionChecked.Peek(), actions)
				}
			} else if regionChecked.Peek() || len(actions) != 0 {
				t.Fatalf("%s bypassed intermediate ancestor check on projected grandchild: checked=%v actions=%v", mutation, regionChecked.Peek(), actions)
			}
		})
	}
}

func TestProjectedSubmenuParentReorderRoutesToOriginalBranch(t *testing.T) {
	ui.TakeTurn(t)
	for _, backingMode := range []string{"shared-backing", "independent-backing"} {
		t.Run(backingMode, func(t *testing.T) {
			open := ui.NewSignal(false)
			chkA := ui.NewSignal(false)
			chkX := ui.NewSignal(false)
			deepChkA := ui.NewSignal(false)
			deepChkX := ui.NewSignal(false)
			headerA, headerX := 0, 0
			var actions []string

			makeSubTree := func(prefix string, leafSig, deepSig *ui.Signal[bool], onHeader func()) []MenuGroup {
				return []MenuGroup{{
					ID:          "sub",
					Label:       "SubGroup",
					ActionLabel: "SubHeader",
					OnAction:    onHeader,
					Items: []Entry{
						{ID: "leaf", Label: prefix + "Leaf", Checked: leafSig, KeepOpen: true, Control: MenuControlCheckbox},
						{
							ID:    "nested",
							Label: "Nested",
							Children: []MenuGroup{{
								ID: "deep-g",
								Items: []Entry{
									{ID: "deep-leaf", Label: "TargetZone", Checked: deepSig, KeepOpen: true, Control: MenuControlCheckbox},
								},
							}},
						},
					},
				}}
			}

			origChildrenA := makeSubTree("A-", chkA, deepChkA, func() { headerA++ })
			entryA := Entry{
				ID:                "branch-a",
				Label:             "Branch A",
				SearchPlaceholder: "Filter...",
				Children:          origChildrenA,
			}
			entryX := Entry{
				ID:                "branch-x",
				Label:             "Branch X",
				SearchPlaceholder: "Filter...",
				Children:          makeSubTree("X-", chkX, deepChkX, func() { headerX++ }),
			}

			groupsSig := ui.NewSignalFunc([]MenuGroup{{
				ID:    "root",
				Items: []Entry{entryA},
			}}, nil)

			tt := ui.NewTester(func() {
				theme.Adopt(ui.NewSignal(theme.AppearanceLight))
				ui.Column().Style(s.Width(s.Fill), s.Padding(16)).Children(func() {
					parts := button.MenuButton(open, "ProjectedRoot", button.Options{})
					var latestSource overlay.SubmenuSource[MenuGroup]
					rootProxy := func(gi, ii int) ([]MenuGroup, overlay.SubmenuSource[MenuGroup]) {
						if latestSource == nil {
							return nil, nil
						}
						return latestSource(gi, ii)
					}
					readProjected := func() []MenuGroup {
						pg, src := projectMenuTree(groupsSig.Get())
						latestSource = src
						return pg
					}
					overlay.WithSubmenuSource[MenuGroup](parts.Trigger, rootProxy, func() {
						BuildPopupNavigation(parts, readProjected, Options{
							Label:    prop.Str("ProjectedRoot"),
							Width:    240,
							OnAction: func(id string) { actions = append(actions, id) },
						}, true, nil)
					})
				})
			}, 720, 460)
			defer tt.Close()
			tt.SetPreferences(ui.Preferences{ReduceMotion: true})
			tt.Frame()

			if err := tt.Click("ProjectedRoot"); err != nil {
				t.Fatal(err)
			}
			rowA, ok := tt.AccessByRole(ui.RoleMenuItem, "Branch A")
			if !ok {
				t.Fatal("missing Branch A")
			}
			tt.MoveTo(rowA.Bounds.Center())
			tt.Advance(250 * time.Millisecond)
			leafA, ok := tt.AccessByRole(ui.RoleMenuItemCheckBox, "A-Leaf")
			if !ok {
				t.Fatal("missing A-Leaf")
			}
			tt.MoveTo(leafA.Bounds.Center())

			nextA := entryA
			if backingMode == "independent-backing" {
				nextA.Children = makeSubTree("A-", chkA, deepChkA, func() { headerA++ })
			}
			groupsSig.Set([]MenuGroup{{
				ID:    "root",
				Items: []Entry{entryX, nextA},
			}})
			tt.Frame()
			rowX, ok := tt.AccessByRole(ui.RoleMenuItem, "Branch X")
			if !ok {
				t.Fatal("missing Branch X")
			}
			rowA, ok = tt.AccessByRole(ui.RoleMenuItem, "Branch A")
			if !ok {
				t.Fatal("missing Branch A after insert")
			}
			if rowX.Bounds.Y >= rowA.Bounds.Y {
				t.Fatal("Branch X was not inserted before Branch A")
			}

			if err := tt.Click("A-Leaf"); err != nil {
				t.Fatal(err)
			}
			if !chkA.Peek() || chkX.Peek() {
				t.Fatalf("direct leaf routed to wrong branch: chkA=%v chkX=%v", chkA.Peek(), chkX.Peek())
			}

			if err := tt.Click("SubHeader"); err != nil {
				t.Fatal(err)
			}
			if headerA != 1 || headerX != 0 {
				t.Fatalf("group header routed to wrong branch: headerA=%d headerX=%d", headerA, headerX)
			}

			tt.Key(0, ui.KeySlash)
			tt.Type("TargetZone")
			if err := tt.Click("TargetZone"); err != nil {
				t.Fatal(err)
			}
			if !deepChkA.Peek() || deepChkX.Peek() {
				t.Fatalf("promoted search leaf routed to wrong branch: deepChkA=%v deepChkX=%v", deepChkA.Peek(), deepChkX.Peek())
			}
			if !slices.Equal(actions, []string{"leaf", "deep-leaf"}) {
				t.Fatalf("actions after reorder = %v, want [leaf deep-leaf]", actions)
			}

			target, ok := tt.AccessByRole(ui.RoleMenuItemCheckBox, "TargetZone")
			if !ok {
				t.Fatal("missing TargetZone")
			}
			pt := target.Bounds.Center()
			tt.Press(pt, 0)
			nextA.Children[0].Items[1].Disabled = true
			tt.Release(pt)
			if !deepChkA.Peek() || deepChkX.Peek() || len(actions) != 2 {
				t.Fatalf("disabled branch changed promoted leaf: A=%v X=%v actions=%v", deepChkA.Peek(), deepChkX.Peek(), actions)
			}
		})
	}
}
