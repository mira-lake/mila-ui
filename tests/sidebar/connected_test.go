package sidebar_test

import (
	"bytes"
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
						sidebar.Sidebar(c, nodes, sidebar.Options{TreeGuides: guides, SelectedID: "task"}).Width(float32(width)).Height(320)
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
				sidebar.Sidebar(c, nodes, sidebar.Options{TreeGuides: true, SelectedID: selected, NeutralSelection: true,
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
					{ID: "resources", Label: "Resources", Children: []sidebar.SidebarNode{
						{ID: "files", Label: "Files"},
						{ID: "more", Label: "More", OnActivate: func() {}},
						{ID: "heading", Label: "Heading", Children: []sidebar.SidebarNode{}},
					}},
				}
				selected := "files"
				tt := ui.NewTesterWith(func(c *ui.Context) {
					c.SetTheme(theme.Theme(dark))
					sidebar.Sidebar(c, nodes, sidebar.Options{TreeGuides: true, SelectedID: selected, AnimateChanges: true}).Width(300).Height(260)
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
				for _, invalid := range []string{"unavailable", "more", "heading"} {
					selected = invalid
					tt.Frame()
					if marker("Components") != quiet || marker("Resources") != quiet || tt.FramePending() {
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
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		sidebar.Sidebar(c, nodes, sidebar.Options{TreeGuides: true, SelectedID: selected}).Width(300).Height(210)
	}, 300, 210)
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
	tt.Frame()
	tt.Advance(24 * time.Millisecond)
	selected = "b"
	tt.Frame()
	for range 18 {
		frame := tt.Image()
		if frame.RGBAAt(elbowX, elbowY) != quiet || frame.RGBAAt(trunkX, trunkY) != shared {
			t.Fatal("retarget flashed an unreached elbow or dimmed the shared trunk")
		}
		tt.Advance(16 * time.Millisecond)
	}
	if tt.FramePending() {
		t.Fatal("retarget animation did not settle")
	}

	nodes[0].Children = nodes[0].Children[1:]
	tt.Frame()
	last, _ = tt.AccessByRole(ui.RoleTreeItem, "C")
	frame := tt.Image()
	y := int(last.Bounds.Y + last.Bounds.H/2 - 3)
	if frame.RGBAAt(trunkX, y) == shared || tt.FramePending() {
		t.Fatal("removing a preceding sibling retargeted the trunk beyond the current row")
	}
}

func TestConnectedSidebarHeadingFeedbackAndMarkerGutter(t *testing.T) {
	for _, direction := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		t.Run(fmt.Sprint(direction), func(t *testing.T) {
			nodes := []sidebar.SidebarNode{{ID: "group", Label: "Group", Children: []sidebar.SidebarNode{{ID: "item", Label: "Item"}}}}
			disabled := false
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(false))
				sidebar.Sidebar(c, nodes, sidebar.Options{
					TreeGuides: true, HideDisclosure: true, Disabled: disabled, SelectedID: "item",
					ContentPadding: [4]float32{20, 0, 20, 0},
				}).Width(300).Height(160)
			}, 300, 160)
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
			tt.Move(x, y)
			hover := tt.Image().RGBAAt(int(x), int(y))
			if hover == rest || tt.Image().RGBAAt(int(markerX), int(y)) != marker {
				t.Fatal("hover must show a row surface without changing the group marker")
			}
			tt.Press(x, y)
			pressed := tt.Image().RGBAAt(int(x), int(y))
			if pressed == rest || pressed == hover || nodes[0].Expanded {
				t.Fatal("press feedback must be distinct before activation")
			}
			tt.Release(x, y)
			if !nodes[0].Expanded {
				t.Fatal("releasing the heading did not disclose the group")
			}
			tt.Move(0, 0)
			disabled = true
			tt.Frame()
			disabledRest := tt.Image().RGBAAt(int(x), int(y))
			tt.Move(x, y)
			tt.ClickAt(x, y)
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
	width := float32(155)
	tt := ui.NewTester(func(c *ui.Context) {
		sidebar.Sidebar(c, nodes, sidebar.Options{
			TreeGuides: true,
			Trailing: func(c *ui.Context, id string, row ui.Element) {
				if id == "item" {
					row.Label(accessibleName)
					ui.Box(c).Width(56).Shrink(0)
				}
			},
		}).Width(width).Height(210)
	}, 500, 210)
	tt.Frame()
	box, ok := tt.Find(title)
	row, found := tt.AccessByRole(ui.RoleTreeItem, accessibleName)
	if !ok || !found || box.W != 0 || row.Description != title {
		t.Fatalf("fully clipped title lost its tooltip: box=%v description=%q", box, row.Description)
	}
	width = 500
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
			tt := ui.NewTesterWith(func(c *ui.Context) {
				c.SetTheme(theme.Theme(true))
				sidebar.Sidebar(c, nodes, sidebar.Options{
					TreeGuides: true, HideDisclosure: true, SelectedID: "conv", NeutralSelection: true,
				}).Width(300).Height(180)
			}, 300, 180, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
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
			tt := ui.NewTesterWith(func(c *ui.Context) {
				c.SetTheme(theme.Theme(true))
				ui.Row(c).Children(func() {
					options := sidebar.Options{TreeGuides: true, HideDisclosure: true, SelectedID: "child", NeutralSelection: true}
					c.Key("plain")
					sidebar.Sidebar(c, plain, options).Width(260).Height(180)
					c.Key("section")
					sidebar.Sidebar(c, section, options).Width(260).Height(180)
				})
			}, 520, 180, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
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
				tt := ui.NewTesterWith(func(c *ui.Context) {
					c.SetTheme(app.Theme)
					sidebar.Sidebar(c, nodes, sidebar.Options{
						TreeGuides:       true,
						HideDisclosure:   true,
						NeutralSelection: true,
						GuideRowHeight:   34,
						SelectedID:       "buttons",
					}).Width(320).Height(200).Background(app.Theme.Background)
				}, 340, 220, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
				if rtl {
					tt.SetDirection(ui.RightToLeft)
				}

				selRow, okS := tt.AccessByRole(ui.RoleTreeItem, "Buttons")
				hovRow, okH := tt.AccessByRole(ui.RoleTreeItem, "Fields")
				if !okS || !okH {
					t.Fatalf("missing rows: sel=%v hov=%v", okS, okH)
				}
				// Hover the unselected sibling while Buttons stays selected.
				tt.Move(hovRow.Bounds.X+hovRow.Bounds.W/2, hovRow.Bounds.Y+hovRow.Bounds.H/2)
				tt.Frame()

				img := tt.Image()
				canvas := img.RGBAAt(2, 2)
				sampleX := int(selRow.Bounds.X + selRow.Bounds.W - 10)
				if rtl {
					sampleX = int(selRow.Bounds.X + 10)
				}
				if mode == theme.AppearanceBlack {
					// OLED Pure Black frames the content pill with Selection.Border (brighter) vs Border.Subtle (quieter).
					selBorder := img.RGBAAt(sampleX, int(selRow.Bounds.Y))
					hovBorder := img.RGBAAt(sampleX, int(hovRow.Bounds.Y))
					if hovBorder == canvas {
						t.Fatalf("OLED hover pill border missing: got canvas %v", hovBorder)
					}
					if selBorder == canvas {
						t.Fatalf("OLED selected pill border missing: got canvas %v", selBorder)
					}
					if colorDeltaRGB(selBorder, canvas) <= colorDeltaRGB(hovBorder, canvas) {
						t.Fatalf("OLED selected border (%v) does not outweigh hover border (%v) over canvas (%v)",
							selBorder, hovBorder, canvas)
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
	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		ui.Column(c).Draw(func(p *ui.Painter, _ ui.Rect) {
			paints++
			p.After(20 * time.Millisecond)
		}).Children(func() {
			sidebar.Sidebar(c, nodes, sidebar.Options{TreeGuides: true, AnimateChanges: true}).Width(300).Height(300)
		})
	}, 320, 320)
	for _, expanded := range []bool{true, false, true} {
		nodes[0].Children[0].Expanded = expanded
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
