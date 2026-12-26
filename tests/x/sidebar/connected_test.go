package sidebar_test

import (
	"bytes"
	"fmt"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/sidebar"
)

func TestConnectedGroupsMoveWithSurvivingRows(t *testing.T) {
	for _, reduced := range []bool{false, true} {
		t.Run(fmt.Sprintf("reduced=%t", reduced), func(t *testing.T) {
			removed := ui.NewSignal(false)
			tt := testkit.New(t, func() {
				sidebar.Sidebar(nil, func() []sidebar.SidebarNode {
					rows := []sidebar.SidebarNode{{ID: "a", Label: "One"}, {ID: "b", Label: "Two"}}
					if removed.Get() {
						rows = rows[1:]
					}
					return []sidebar.SidebarNode{
						{ID: "first", Label: "First", Expanded: true, Children: rows},
						{ID: "second", Label: "Second", Children: []sidebar.SidebarNode{{ID: "c", Label: "Three"}}},
					}
				}, sidebar.Options{TreeGuides: true, GuideRowHeight: 34, GuideGroupGap: 6, AnimateChanges: true}).Style(s.Width(280), s.Height(320))
			}, testkit.WithSize(280, 320), testkit.WithReduceMotion(reduced))
			y := func(label string) float32 {
				t.Helper()
				r, ok := tt.Find(label)
				if !ok {
					t.Fatalf("missing %q", label)
				}
				return r.Y
			}
			tt.Advance(350 * time.Millisecond)
			first, before, group := y("One"), y("Two"), y("Second")
			check := func() float32 {
				t.Helper()
				delta, moved := y("Two")-before, y("Second")-group
				if math.Abs(float64(delta-moved)) > .5 {
					t.Fatalf("row moved %.2f DIP, following group moved %.2f DIP", delta, moved)
				}
				return delta
			}
			removed.Set(true)
			tt.Frame()
			if delta := check(); reduced {
				if delta != first-before {
					t.Fatalf("reduced motion left offset %.2f", delta)
				}
			} else {
				if delta != 0 {
					t.Fatalf("first frame jumped by %.2f", delta)
				}
				tt.Advance(25 * time.Millisecond)
				if d := check(); d >= 0 || d <= first-before {
					t.Fatalf("expected an intermediate offset, got %.2f", d)
				}
			}
			tt.Advance(350 * time.Millisecond)
			if delta := check(); delta != first-before {
				t.Fatalf("settled offset %.2f, want %.2f", delta, first-before)
			}
		})
	}
}

func TestConnectedGroupGapFollowsOptionsAndFolding(t *testing.T) {
	nodes := []sidebar.SidebarNode{
		{ID: "first", Label: "First", Expanded: true, Children: []sidebar.SidebarNode{{ID: "item", Label: "Item"}}},
		{ID: "second", Label: "Second", Children: []sidebar.SidebarNode{{ID: "more", Label: "More"}}},
	}
	gap := ui.NewSignal(float32(0))
	tt := testkit.New(t, func() {
		ui.DynamicOn(func() uint32 { return math.Float32bits(gap.Get()) }, func(bits uint32) {
			sidebar.Sidebar(nil, nodes, sidebar.Options{
				TreeGuides: true, GuideRowHeight: 34, GuideGroupGap: math.Float32frombits(bits),
			}).Style(s.Width(280), s.Height(320))
		})
	}, testkit.WithSize(280, 320), testkit.WithReduceMotion(true)).Tester
	row := func(label string) ui.Rect {
		t.Helper()
		item, ok := tt.AccessByRole(ui.RoleTreeItem, label)
		if !ok {
			t.Fatalf("missing row %q", label)
		}
		return item.Bounds
	}
	check := func(previous string, want float32) {
		t.Helper()
		tt.Frame()
		prev, next := row(previous), row("Second")
		if got := next.Y - prev.Y - prev.H; got != want || next.H != 34 || prev.H != 34 {
			t.Fatalf("after %s: gap %v, want %v, rows %v and %v", previous, got, want, prev, next)
		}
	}
	check("Item", 28)
	top := row("First")
	gap.Set(6)
	check("Item", 12)
	if row("First") != top {
		t.Fatal("changing the gap moved the first group")
	}
	tt.ClickAt(ui.Point{X: top.X + top.W/2, Y: top.Y + top.H/2})
	check("First", 6)
	for _, invalid := range []float32{0, -1, float32(math.Inf(1)), float32(math.NaN())} {
		gap.Set(invalid)
		check("First", 22)
	}
}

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
					var data hostChanges
					tt := testkit.New(t, func() {
						ui.Current().SetTheme(theme.Theme(dark))
						sidebar.Sidebar(nil, func() []sidebar.SidebarNode {
							data.track()
							return nodes
						}, sidebar.Options{TreeGuides: guides, SelectedID: prop.Str("task")}).Style(s.Width(float32(width))).Style(s.Height(320))
					}, testkit.WithoutTheme(), testkit.WithSize(float32(width), 320)).Tester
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
					data.publish()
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
			var data hostChanges
			tt := testkit.New(t, func() {
				ui.Current().SetTheme(theme.Theme(true))
				sidebar.Sidebar(nil, func() []sidebar.SidebarNode {
					data.track()
					return nodes
				}, sidebar.Options{
					TreeGuides: true, SelectedID: func() string { data.track(); return selected }, NeutralSelection: true,
					OnSelect: func(id string) { defer data.refresh(); selected = id },
				}).Style(s.Width(300)).Style(s.Height(240))
			}, testkit.WithoutTheme(), testkit.WithSize(320, 260)).Tester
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
			if !tt.FrameRequested() {
				t.Fatal("path selection has no finite transition")
			}
			// Reverse a selection while its path is still moving.
			if err := tt.Click("Second"); err != nil {
				t.Fatal(err)
			}
			tt.Advance(300 * time.Millisecond)
			if selected != "second" || tt.FrameRequested() {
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
			data.publish()
			tt.Frame()
			tt.Advance(300 * time.Millisecond)
			if marked == tt.Image().RGBAAt(markerX, markerY) {
				t.Fatal("folded current branch did not expose its independent position mark")
			}
			tt.SetPreferences(ui.Preferences{ReduceMotion: true})
			selected = "second"
			nodes[0].Expanded = true
			data.publish()
			tt.Frame()
			if tt.FrameRequested() {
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
					{ID: "resources", Label: "Resources", Children: []sidebar.SidebarNode{
						{ID: "files", Label: "Files"},
						{ID: "more", Label: "More", OnActivate: func() {}},
						{ID: "heading", Label: "Heading", Children: []sidebar.SidebarNode{}},
					}},
				}
				selected := "files"
				var data hostChanges
				tt := testkit.New(t, func() {
					ui.Current().SetTheme(theme.Theme(dark))
					sidebar.Sidebar(nil, func() []sidebar.SidebarNode {
						data.track()
						return nodes
					}, sidebar.Options{TreeGuides: true, SelectedID: func() string { data.track(); return selected }, AnimateChanges: true}).Style(s.Width(300)).Style(s.Height(260))
				}, testkit.WithoutTheme(), testkit.WithSize(320, 280), testkit.WithReduceMotion(true)).Tester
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
				data.publish()
				tt.Frame()
				if marker("Components") != current || marker("Resources") != quiet {
					t.Fatal("changing current item did not swap group emphasis")
				}
				for _, invalid := range []string{"unavailable", "more", "heading"} {
					selected = invalid
					data.publish()
					tt.Frame()
					if marker("Components") != quiet || marker("Resources") != quiet || tt.FrameRequested() {
						t.Fatalf("non-destination %q changed the markers or retained motion", invalid)
					}
				}
			})
		}
	}
}

// Moving to B before C has been reached must never light C's elbow.
func TestConnectedSidebarRetargetKeepsVisibleTrunk(t *testing.T) {
	nodes := []sidebar.SidebarNode{{ID: "group", Label: "Group", Expanded: true, Children: []sidebar.SidebarNode{
		{ID: "a", Label: "A"}, {ID: "b", Label: "B"}, {ID: "c", Label: "C"},
	}}}
	selected := "a"
	var data hostChanges
	tt := testkit.New(t, func() {
		ui.Current().SetTheme(theme.Theme(true))
		sidebar.Sidebar(nil, func() []sidebar.SidebarNode {
			data.track()
			return nodes
		}, sidebar.Options{TreeGuides: true, SelectedID: func() string { data.track(); return selected }}).Style(s.Width(300)).Style(s.Height(210))
	}, testkit.WithoutTheme(), testkit.WithSize(300, 210)).Tester
	first, ok := tt.AccessByRole(ui.RoleTreeItem, "A")
	last, found := tt.AccessByRole(ui.RoleTreeItem, "C")
	if !ok || !found {
		t.Fatal("missing destination rows")
	}
	trunkX, trunkY := int(first.Bounds.X+14), int(first.Bounds.Y+first.Bounds.H/2-3)
	elbowX, elbowY := int(last.Bounds.X+24), int(last.Bounds.Y+last.Bounds.H/2)
	shared := tt.Image().RGBAAt(trunkX, trunkY)
	quiet := tt.Image().RGBAAt(elbowX, elbowY)

	selected = "c"
	data.publish()
	tt.Frame()
	tt.Advance(24 * time.Millisecond)
	selected = "b"
	data.publish()
	tt.Frame()
	for range 18 {
		frame := tt.Image()
		if frame.RGBAAt(elbowX, elbowY) != quiet || frame.RGBAAt(trunkX, trunkY) != shared {
			t.Fatal("retarget flashed an unreached elbow or dimmed the shared trunk")
		}
		tt.Advance(16 * time.Millisecond)
	}
	if tt.FrameRequested() {
		t.Fatal("retarget animation did not settle")
	}

	nodes[0].Children = nodes[0].Children[1:]
	data.publish()
	tt.Frame()
	last, _ = tt.AccessByRole(ui.RoleTreeItem, "C")
	frame := tt.Image()
	y := int(last.Bounds.Y + last.Bounds.H/2 - 3)
	if frame.RGBAAt(trunkX, y) == shared || tt.FrameRequested() {
		t.Fatal("removing a preceding sibling retargeted the trunk beyond the current row")
	}
}

func TestConnectedSidebarHeadingFeedbackAndMarkerGutter(t *testing.T) {
	for _, direction := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		t.Run(fmt.Sprint(direction), func(t *testing.T) {
			nodes := []sidebar.SidebarNode{{ID: "group", Label: "Group", Children: []sidebar.SidebarNode{{ID: "item", Label: "Item"}}}}
			disabled := false
			var data hostChanges
			tt := testkit.New(t, func() {
				ui.Current().SetTheme(theme.Theme(false))
				sidebar.Sidebar(nil, func() []sidebar.SidebarNode {
					data.track()
					return nodes
				}, sidebar.Options{
					TreeGuides: true, HideDisclosure: true, SelectedID: prop.Str("item"),
					ContentPadding: [4]float32{20, 0, 20, 0},
				}).Disabled(func() bool { data.track(); return disabled }).Style(s.Width(300)).Style(s.Height(160))
			}, testkit.WithoutTheme(), testkit.WithSize(300, 160)).Tester
			tt.SetDirection(direction)
			row, ok := tt.AccessByRole(ui.RoleTreeItem, "Group")
			if !ok {
				t.Fatal("missing group")
			}
			markerX := row.Bounds.X - 8
			if direction == ui.RightToLeft {
				markerX = row.Bounds.X + row.Bounds.W + 8
			}
			x, y := row.Bounds.X+row.Bounds.W/2, row.Bounds.Y+row.Bounds.H/2
			marker := tt.Image().RGBAAt(int(markerX), int(y))
			rest := tt.Image().RGBAAt(int(x), int(y))
			if markerX < 0 || markerX >= 300 || marker == rest {
				t.Fatal("zero horizontal padding hid the current group marker")
			}
			tt.MoveTo(ui.Point{X: x, Y: y})
			hover := tt.Image().RGBAAt(int(x), int(y))
			if hover == rest || tt.Image().RGBAAt(int(markerX), int(y)) != marker {
				t.Fatal("hover must show a row surface without changing the group marker")
			}
			tt.Press(ui.Point{X: x, Y: y}, 0)
			pressed := tt.Image().RGBAAt(int(x), int(y))
			if pressed == rest || pressed == hover || nodes[0].Expanded {
				t.Fatal("press feedback must be distinct before activation")
			}
			tt.Release(ui.Point{X: x, Y: y})
			if !nodes[0].Expanded {
				t.Fatal("releasing the heading did not disclose the group")
			}
			tt.MoveTo(ui.Point{X: 0, Y: 0})
			disabled = true
			data.publish()
			tt.Frame()
			disabledRest := tt.Image().RGBAAt(int(x), int(y))
			tt.MoveTo(ui.Point{X: x, Y: y})
			tt.ClickAt(ui.Point{X: x, Y: y})
			if !nodes[0].Expanded || tt.Image().RGBAAt(int(x), int(y)) != disabledRest {
				t.Fatal("disabled heading still reacts to pointer input")
			}
		})
	}
}

func TestConnectedSidebarFullyClippedTitleKeepsTooltip(t *testing.T) {
	const title = "A full conversation title"
	const accessibleName = title + " · detail"
	nodes := []sidebar.SidebarNode{{ID: "group", Label: "Group", Expanded: true, Children: []sidebar.SidebarNode{{ID: "item", Label: title}}}}
	width := ui.NewSignal(float32(155))
	tt := testkit.New(t, func() {
		sidebar.Sidebar(nil, nodes, sidebar.Options{
			TreeGuides: true,
			Trailing: func(id string, row ui.Element) {
				if id == "item" {
					row.Label(accessibleName)
					ui.Box().Style(s.Width(56), s.NoShrink(true))
				}
			},
		}).Style(s.Width(width)).Style(s.Height(210))
	}, testkit.WithoutTheme(), testkit.WithSize(500, 210)).Tester
	tt.Frame()
	box, ok := tt.Find(title)
	row, found := tt.AccessByRole(ui.RoleTreeItem, accessibleName)
	if !ok || !found || box.W != 0 || row.Description != title {
		t.Fatalf("fully clipped title lost its tooltip: box=%v description=%q", box, row.Description)
	}
	width.Set(500)
	tt.Frame()
	tt.Frame()
	row, _ = tt.AccessByRole(ui.RoleTreeItem, accessibleName)
	if row.Description != "" {
		t.Fatalf("fully visible title kept a redundant tooltip: %q", row.Description)
	}
}

func TestConnectedSidebarIconTrunkAlignment(t *testing.T) {
	for _, rtl := range []bool{false, true} {
		t.Run(fmt.Sprintf("rtl=%t", rtl), func(t *testing.T) {
			nodes := []sidebar.SidebarNode{{
				ID: "project", Label: "studio-app", Icon: icons.FolderOpen(), Expanded: true,
				Children: []sidebar.SidebarNode{{ID: "conv", Label: "Conversation", Icon: icons.File()}},
			}}
			tt := testkit.New(t, func() {
				ui.Current().SetTheme(theme.Theme(true))
				sidebar.Sidebar(nil, nodes, sidebar.Options{
					TreeGuides: true, HideDisclosure: true, SelectedID: prop.Str("conv"), NeutralSelection: true,
				}).Style(s.Width(300)).Style(s.Height(180))
			}, testkit.WithoutTheme(), testkit.WithSize(300, 180), testkit.WithReduceMotion(true)).Tester
			if rtl {
				tt.SetDirection(ui.RightToLeft)
			}
			child, ok := tt.AccessByRole(ui.RoleTreeItem, "Conversation")
			if !ok {
				t.Fatal("missing child row")
			}
			iconCenterX := int(child.Bounds.X + 8)
			oldTextTrunkX := int(child.Bounds.X + 14)
			if rtl {
				iconCenterX = int(child.Bounds.X + child.Bounds.W - 8)
				oldTextTrunkX = int(child.Bounds.X + child.Bounds.W - 14)
			}
			y := int(child.Bounds.Y + 4)
			img := tt.Image()
			bgX := int(child.Bounds.X + 2)
			if rtl {
				bgX = int(child.Bounds.X + child.Bounds.W - 2)
			}
			bg := img.RGBAAt(bgX, y)
			if img.RGBAAt(iconCenterX, y) == bg {
				t.Fatalf("icon-backed branch trunk is missing at icon center x=%d", iconCenterX)
			}
			if img.RGBAAt(oldTextTrunkX, y) != bg {
				t.Fatalf("icon-backed branch trunk stayed at text inset x=%d", oldTextTrunkX)
			}
		})
	}
}

func TestConnectedSidebarGuideAlignmentAcrossTrees(t *testing.T) {
	for _, rtl := range []bool{false, true} {
		t.Run(fmt.Sprintf("rtl=%t", rtl), func(t *testing.T) {
			plain := []sidebar.SidebarNode{{ID: "project", Label: "Plain project", Icon: icons.FolderOpen(), Expanded: true,
				Children: []sidebar.SidebarNode{{ID: "child", Label: "Plain child", Icon: icons.File()}},
			}}
			section := []sidebar.SidebarNode{{ID: "project", Label: "Section project", Icon: icons.FolderOpen(), Expanded: true, Section: true,
				Children: []sidebar.SidebarNode{{ID: "child", Label: "Section child", Icon: icons.File()}},
			}}
			tt := testkit.New(t, func() {
				ui.Current().SetTheme(theme.Theme(true))
				ui.Row().Children(func() {
					options := sidebar.Options{TreeGuides: true, HideDisclosure: true, SelectedID: prop.Str("child"), NeutralSelection: true}

					sidebar.Sidebar(nil, plain, options).Style(s.Width(260)).Style(s.Height(180))

					sidebar.Sidebar(nil, section, options).Style(s.Width(260)).Style(s.Height(180))
				})
			}, testkit.WithoutTheme(), testkit.WithSize(520, 180), testkit.WithReduceMotion(true)).Tester
			if rtl {
				tt.SetDirection(ui.RightToLeft)
			}
			for _, tc := range []struct {
				label string
				inset float32
			}{{"Plain child", 8}, {"Section child", 19}} {
				child, ok := tt.AccessByRole(ui.RoleTreeItem, tc.label)
				if !ok {
					t.Fatalf("missing %q", tc.label)
				}
				x := child.Bounds.X + tc.inset
				if rtl {
					x = child.Bounds.X + child.Bounds.W - tc.inset
				}
				y := int(child.Bounds.Y + 4)
				img := tt.Image()
				if img.RGBAAt(int(x), y) == img.RGBAAt(int(x)-3, y) {
					t.Errorf("%q trunk does not align with icon center x=%g", tc.label, x)
				}
			}
		})
	}
}

func colorDeltaRGB(a, b color.RGBA) float64 {
	dr := float64(a.R) - float64(b.R)
	dg := float64(a.G) - float64(b.G)
	db := float64(a.B) - float64(b.B)
	return dr*dr + dg*dg + db*db
}

func TestConnectedSidebarSelectionOutweighsHoverAcrossThemes(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, rtl := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/rtl=%t", mode, rtl), func(t *testing.T) {
				nodes := []sidebar.SidebarNode{
					{ID: "components", Label: "Components", Icon: icons.FolderOpen(), Expanded: true, Children: []sidebar.SidebarNode{
						{ID: "buttons", Label: "Buttons", Icon: icons.MousePointer()},
						{ID: "fields", Label: "Fields", Icon: icons.TextCursorInput()},
					}},
				}
				app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
				tt := testkit.New(t, func() {
					ui.Current().SetTheme(app.Theme)
					sidebar.Sidebar(nil, nodes, sidebar.Options{
						TreeGuides:       true,
						HideDisclosure:   true,
						NeutralSelection: true,
						GuideRowHeight:   34,
						SelectedID:       prop.Str("buttons"),
					}).Style(s.Width(320)).Style(s.Height(200)).Style(s.Background(app.Theme.Background))
				}, testkit.WithoutTheme(), testkit.WithSize(340, 220), testkit.WithReduceMotion(true)).Tester
				if rtl {
					tt.SetDirection(ui.RightToLeft)
				}

				selRow, okS := tt.AccessByRole(ui.RoleTreeItem, "Buttons")
				hovRow, okH := tt.AccessByRole(ui.RoleTreeItem, "Fields")
				if !okS || !okH {
					t.Fatalf("missing rows: sel=%v hov=%v", okS, okH)
				}
				// Hover the unselected sibling while Buttons stays selected.
				tt.MoveTo(ui.Point{X: hovRow.Bounds.X + hovRow.Bounds.W/2, Y: hovRow.Bounds.Y + hovRow.Bounds.H/2})
				tt.Frame()

				img := tt.Image()
				canvas := img.RGBAAt(2, 2)
				sampleX := int(selRow.Bounds.X + selRow.Bounds.W - 10)
				if rtl {
					sampleX = int(selRow.Bounds.X + 10)
				}
				if mode == theme.AppearanceBlack {
					tok := app.Tokens()
					wantSel := color.RGBA{R: tok.Selection.Surface.R, G: tok.Selection.Surface.G, B: tok.Selection.Surface.B, A: 255}
					wantHov := color.RGBA{R: tok.Surface.Hover.R, G: tok.Surface.Hover.G, B: tok.Surface.Hover.B, A: 255}
					selFill := img.RGBAAt(sampleX, int(selRow.Bounds.Center().Y))
					hovFill := img.RGBAAt(sampleX, int(hovRow.Bounds.Center().Y))
					if selFill != wantSel {
						t.Fatalf("OLED selected pill fill = %v, want %v", selFill, wantSel)
					}
					if hovFill != wantHov {
						t.Fatalf("OLED hover pill fill = %v, want %v", hovFill, wantHov)
					}
					if colorDeltaRGB(selFill, canvas) <= colorDeltaRGB(hovFill, canvas) {
						t.Fatalf("OLED selected fill (%v) does not outweigh hover fill (%v) over canvas (%v)",
							selFill, hovFill, canvas)
					}
					if selEdge := img.RGBAAt(sampleX, int(selRow.Bounds.Y)); selEdge != wantSel {
						t.Fatalf("OLED standard selected pill painted unexpected border %v, want %v", selEdge, wantSel)
					}
					if hovEdge := img.RGBAAt(sampleX, int(hovRow.Bounds.Y)); hovEdge != wantHov {
						t.Fatalf("OLED standard hover pill painted unexpected border %v, want %v", hovEdge, wantHov)
					}
					tt.Key(0, ui.KeyTab)
					tt.Key(0, ui.KeyHome)
					group, _ := tt.AccessByRole(ui.RoleTreeItem, "Components")
					img = tt.Image()
					fill := img.RGBAAt(sampleX, int(selRow.Bounds.Center().Y))
					hover := img.RGBAAt(sampleX, int(hovRow.Bounds.Center().Y))
					ring := img.RGBAAt(sampleX, int(group.Bounds.Y))
					if !group.Focused || fill != wantSel || hover != wantHov || ring == canvas || ring == wantSel {
						t.Fatalf("expected independent OLED selection, hover and keyboard focus: %v %v %v", fill, hover, ring)
					}
					return
				}
				selFill := img.RGBAAt(sampleX, int(selRow.Bounds.Y+selRow.Bounds.H/2))
				hovFill := img.RGBAAt(sampleX, int(hovRow.Bounds.Y+hovRow.Bounds.H/2))
				if hovFill == canvas {
					t.Fatalf("%s: hover fill missing on unselected row", mode)
				}
				if selFill == canvas {
					t.Fatalf("%s: selected fill missing on active row", mode)
				}
				if colorDeltaRGB(selFill, canvas) <= colorDeltaRGB(hovFill, canvas) {
					t.Fatalf("%s: selected fill (%v) does not outweigh hover fill (%v) over canvas (%v)",
						mode, selFill, hovFill, canvas)
				}
			})
		}
	}
}

func TestGuideTopologyAcrossCollapseAndRepaint(t *testing.T) {
	nodes := []sidebar.SidebarNode{{ID: "root", Label: "Root", Expanded: true, Children: []sidebar.SidebarNode{
		{ID: "branch", Label: "Branch", Expanded: true, Children: []sidebar.SidebarNode{{ID: "leaf", Label: "Leaf"}}},
		{ID: "end", Label: "End"},
	}}}
	builds, paints := 0, 0
	var data hostChanges
	tt := testkit.New(t, func() {
		builds++
		ui.Column().Draw(func(p *ui.Painter, _ ui.Rect) {
			paints++
			p.RepaintAfter(20 * time.Millisecond)
		}).Children(func() {
			sidebar.Sidebar(nil, func() []sidebar.SidebarNode {
				data.track()
				return nodes
			}, sidebar.Options{TreeGuides: true, AnimateChanges: true}).Style(s.Width(300)).Style(s.Height(300))
		})
	}, testkit.WithoutTheme(), testkit.WithSize(320, 320)).Tester
	for _, expanded := range []bool{true, false, true} {
		nodes[0].Children[0].Expanded = expanded
		data.publish()
		tt.Frame()
		tt.Advance(2 * time.Second)
		end, ok := tt.AccessByRole(ui.RoleTreeItem, "End")
		if !ok || tt.HasText("Leaf") != expanded {
			t.Fatal("unexpected visible rows")
		}
		x := int(end.Bounds.X) + 14
		y := int(end.Bounds.Y) + 3
		img := tt.Image()
		if img.RGBAAt(x, y) == img.RGBAAt(x-3, y) || img.RGBAAt(x+40, y) != img.RGBAAt(x-3, y) {
			t.Fatal("last sibling inherited the nested rail")
		}
		pixels := bytes.Clone(img.Pix)
		beforeBuild, beforePaint := builds, paints
		tt.Advance(80 * time.Millisecond)
		if builds != beforeBuild || paints < beforePaint+2 || !bytes.Equal(tt.Image().Pix, pixels) {
			t.Fatalf("unstable guide repaint: builds %d, paints %d", builds-beforeBuild, paints-beforePaint)
		}
	}
}
