package sidebar_test

import (
	"fmt"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/sidebar"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestConnectedSidebarGuideGeometryAndFolding(t *testing.T) {
	for _, width := range []int{280, 360} {
		for _, dark := range []bool{false, true} {
			for _, rtl := range []bool{false, true} {
				t.Run(fmt.Sprintf("%d/dark=%t/rtl=%t", width, dark, rtl), func(t *testing.T) {
					nodes := []sidebar.SidebarNode{{ID: "root", Label: "Workspace", Expanded: true, Children: []sidebar.SidebarNode{
						{ID: "branch", Label: "Components", Expanded: true, Children: []sidebar.SidebarNode{{ID: "task", Label: "Buttons"}}},
						{ID: "review", Label: "Review"},
					}}}
					guides := true
					tt := ui.NewTester(func(c *ui.Context) {
						c.SetTheme(theme.Theme(dark))
						sidebar.Sidebar(c, nodes, sidebar.SidebarOptions{TreeGuides: guides, SelectedID: "task"}).Width(float32(width)).Height(320)
					}, width, 320)
					if rtl {
						tt.SetDirection(ui.RightToLeft)
					}
					root, _ := tt.AccessByRole(ui.RoleTreeItem, "Workspace")
					task, _ := tt.AccessByRole(ui.RoleTreeItem, "Buttons")
					review, _ := tt.AccessByRole(ui.RoleTreeItem, "Review")
					if root.Level != 1 || task.Level != 3 || task.Bounds.X != root.Bounds.X || task.Bounds.W != root.Bounds.W {
						t.Fatal("connectors changed native levels or full-width hit targets")
					}
					x := int(review.Bounds.X + 14)
					innerX := x + 40
					if rtl {
						x = int(review.Bounds.X + review.Bounds.W - 14)
						innerX = x - 40
					}
					top, bottom := int(review.Bounds.Y+3), int(review.Bounds.Y+review.Bounds.H-3)
					taskBottom := int(task.Bounds.Y + task.Bounds.H - 3)
					with := tt.Image()
					if dir := os.Getenv("MILA_SIDEBAR_EVIDENCE"); dir != "" {
						file, err := os.Create(filepath.Join(dir, fmt.Sprintf("connected-%d-dark-%t-rtl-%t.png", width, dark, rtl)))
						if err != nil {
							t.Fatal(err)
						}
						err = png.Encode(file, with)
						closeErr := file.Close()
						if err != nil || closeErr != nil {
							t.Fatalf("write evidence: %v / %v", err, closeErr)
						}
					}
					background := with.RGBAAt(int(review.Bounds.X+2), bottom)
					if with.RGBAAt(x, top) == background || with.RGBAAt(x, bottom) != background {
						t.Fatal("last-child rail is missing or continues below its elbow")
					}
					if with.RGBAAt(x, taskBottom) == background || with.RGBAAt(innerX, taskBottom) != background {
						t.Fatal("ancestor rail does not continue independently of the nested last-child rail")
					}
					guides = true
					tt.Frame()
					for cycle := 0; cycle < 6; cycle++ {
						if err := tt.Click("Workspace"); err != nil {
							t.Fatal(err)
						}
						tt.Frame()
						if nodes[0].Expanded || tt.HasText("Buttons") {
							t.Fatal("selected descendant forced a guided branch open")
						}
						if err := tt.Click("Workspace"); err != nil {
							t.Fatal(err)
						}
						item, ok := tt.AccessByRole(ui.RoleTreeItem, "Buttons")
						if !ok || !(item.Selected || item.Checked) || !nodes[0].Children[0].Expanded {
							t.Fatal("reopening lost the nested fold or selection")
						}
					}
				})
			}
		}
	}
}

func TestConnectedSidebarAnchorsCurrentPathAndFiniteMotion(t *testing.T) {
	for _, rtl := range []bool{false, true} {
		t.Run(fmt.Sprint(rtl), func(t *testing.T) {
			nodes := []sidebar.SidebarNode{{ID: "group", Label: "Workspace", Expanded: true, Children: []sidebar.SidebarNode{
				{ID: "first", Label: "First", Icon: icons.File()},
				{ID: "second", Label: "Second", Icon: icons.File()},
				{ID: "third", Label: "Third", Icon: icons.File()},
			}}}
			selected := "third"
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(true))
				sidebar.Sidebar(c, nodes, sidebar.SidebarOptions{TreeGuides: true, SelectedID: selected, NeutralSelection: true,
					OnSelect: func(id string) { selected = id },
				}).Width(300).Height(240)
			}, 320, 260)
			if rtl {
				tt.SetDirection(ui.RightToLeft)
			}
			group, _ := tt.AccessByRole(ui.RoleTreeItem, "Workspace")
			first, _ := tt.AccessByRole(ui.RoleTreeItem, "First")
			title, _ := tt.Find("Workspace")
			label, _ := tt.Find("First")
			indent := label.X - title.X
			if rtl {
				indent = title.X + title.W - label.X - label.W
			}
			if indent != 64 || first.Bounds.H != 32 || first.Bounds.X != group.Bounds.X || first.Bounds.W != group.Bounds.W {
				t.Fatalf("title/content anchors or full-width hit area changed: indent=%v row=%v", indent, first.Bounds)
			}
			x := int(first.Bounds.X + 14)
			if rtl {
				x = int(first.Bounds.X + first.Bounds.W - 14)
			}
			y := int(first.Bounds.Y + first.Bounds.H - 3)
			full := tt.Image().RGBAAt(x, y)
			if err := tt.Click("First"); err != nil {
				t.Fatal(err)
			}
			tt.Advance(90 * time.Millisecond)
			if !tt.FramePending() {
				t.Fatal("path selection has no finite transition")
			}
			// Reverse a selection while its path is still moving.
			if err := tt.Click("Second"); err != nil {
				t.Fatal(err)
			}
			tt.Advance(300 * time.Millisecond)
			if selected != "second" || tt.FramePending() {
				t.Fatal("path reversal lost selection or did not settle")
			}
			if err := tt.Click("First"); err != nil {
				t.Fatal(err)
			}
			tt.Advance(300 * time.Millisecond)
			if full == tt.Image().RGBAAt(x, y) {
				t.Fatal("current path did not retract above the later siblings")
			}
			if err := tt.Click("Workspace"); err != nil {
				t.Fatal(err)
			}
			if nodes[0].Expanded || selected != "first" {
				t.Fatal("folding rewrote caller selection or forced the group open")
			}
			markerX := int(group.Bounds.X - 8)
			if rtl {
				markerX = int(group.Bounds.X + group.Bounds.W + 8)
			}
			markerY := int(group.Bounds.Y + group.Bounds.H/2)
			marked := tt.Image().RGBAAt(markerX, markerY)
			selected = "unavailable"
			tt.Frame()
			tt.Advance(300 * time.Millisecond)
			if marked == tt.Image().RGBAAt(markerX, markerY) {
				t.Fatal("folded current branch did not expose its independent position mark")
			}
			tt.SetPreferences(ui.Preferences{ReduceMotion: true})
			selected = "second"
			nodes[0].Expanded = true
			tt.Frame()
			if tt.FramePending() {
				t.Fatal("reduced motion kept a path animation alive")
			}
		})
	}
}

// A current item in a closed sibling must not make only that heading acquire a
// marker. Markers occupy the same slots before and after either group folds.
func TestConnectedSidebarGroupMarkersPersistAcrossDisclosure(t *testing.T) {
	for _, dark := range []bool{false, true} {
		for _, rtl := range []bool{false, true} {
			t.Run(fmt.Sprintf("dark=%t/rtl=%t", dark, rtl), func(t *testing.T) {
				nodes := []sidebar.SidebarNode{
					{ID: "components", Label: "Components", Expanded: true, Children: []sidebar.SidebarNode{{ID: "buttons", Label: "Buttons"}}},
					{ID: "resources", Label: "Resources", Children: []sidebar.SidebarNode{{ID: "files", Label: "Files"}}},
				}
				selected := "files"
				tt := ui.NewTesterWith(func(c *ui.Context) {
					c.SetTheme(theme.Theme(dark))
					sidebar.Sidebar(c, nodes, sidebar.SidebarOptions{TreeGuides: true, SelectedID: selected, AnimateChanges: true}).Width(300).Height(260)
				}, 320, 280, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
				if rtl {
					tt.SetDirection(ui.RightToLeft)
				}
				marker := func(name string) color.RGBA {
					t.Helper()
					row, ok := tt.AccessByRole(ui.RoleTreeItem, name)
					if !ok {
						t.Fatalf("missing group %q", name)
					}
					x := row.Bounds.X - 8
					if rtl {
						x = row.Bounds.X + row.Bounds.W + 8
					}
					return tt.Image().RGBAAt(int(x), int(row.Bounds.Y+row.Bounds.H/2))
				}
				quiet, current := marker("Components"), marker("Resources")
				background := tt.Image().RGBAAt(0, 0)
				if quiet == background || current == background || quiet == current {
					t.Fatal("both groups need visible markers with distinct current ink")
				}
				for _, label := range []string{"Components", "Resources", "Resources", "Components"} {
					if err := tt.Click(label); err != nil {
						t.Fatal(err)
					}
					if marker("Components") != quiet || marker("Resources") != current || selected != "files" {
						t.Fatalf("folding %s changed marker presence/ink or caller selection", label)
					}
				}
				selected = "buttons"
				tt.Frame()
				if marker("Components") != current || marker("Resources") != quiet {
					t.Fatal("changing current item did not swap group emphasis")
				}
				selected = "unavailable"
				tt.Frame()
				if marker("Components") != quiet || marker("Resources") != quiet || tt.FramePending() {
					t.Fatal("missing current destination removed a marker or retained motion")
				}
			})
		}
	}
}
