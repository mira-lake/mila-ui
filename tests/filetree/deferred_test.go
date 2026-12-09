package filetree_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/filetree"
)

func TestCreateDraftChecksCurrentDirectory(t *testing.T) {
	for _, action := range []filetree.FileTreeAction{filetree.FileTreeNewFile, filetree.FileTreeNewDirectory} {
		for _, finish := range []string{"cancel", "restore"} {
			t.Run(string(action)+"/"+finish, func(t *testing.T) {
				s := outlineTestTree()
				directory := s.Nodes[0]
				target := s.Item(directory)
				if !s.Edit(target, action) {
					t.Fatal("directory refused creation")
				}
				var requests []filetree.FileTreeActionRequest
				tt := ui.NewTester(func(c *ui.Context) {
					filetree.FileTree(c, &s, filetree.Options{OnAction: func(q filetree.FileTreeActionRequest) {
						requests = append(requests, q)
					}})
				}, 500, 400)
				tt.SetLocale("en")
				tt.Type("draft")
				file := &filetree.FileNode{ID: directory.ID, Name: directory.Name, Path: directory.Path}
				s.Replace([]*filetree.FileNode{file})
				tt.Key(0, ui.KeyEnter)
				field, ok := tt.AccessByRole(ui.RoleTextField, "Name")
				confirm, buttonOK := tt.AccessByRole(ui.RoleButton, "Confirm")
				if len(requests) != 0 || !ok || field.Value != "draft" || !buttonOK || !confirm.Disabled {
					t.Fatalf("file target: requests=%v draft=%q confirm disabled=%t", requests, field.Value, confirm.Disabled)
				}
				if _, ok := s.Request(action, target, nil, "direct"); ok || s.Edit(target, action) {
					t.Fatal("file accepted creation")
				}
				if finish == "cancel" {
					clickFileControl(t, tt, "Cancel")
					if _, ok := tt.AccessByRole(ui.RoleTextField, "Name"); ok || !s.Edit(target, filetree.FileTreeRename) {
						t.Fatal("could not cancel creation and rename the file")
					}
					return
				}
				s.Replace([]*filetree.FileNode{directory})
				tt.Frame()
				tt.Key(0, ui.KeyEnter)
				if len(requests) != 1 || requests[0].Name != "draft" || requests[0].Target != target || requests[0].Action != action {
					t.Fatalf("restored directory received %+v", requests)
				}
			})
		}
	}
}

func TestMenuReleaseChecksCurrentAncestor(t *testing.T) {
	for _, mode := range []string{"hidden", "late-disabled", "clipped"} {
		for _, entry := range []string{"toolbar", "row", "embedded"} {
			t.Run(mode+"/"+entry, func(t *testing.T) {
				s := outlineTestTree()
				route := treeRoute{mode: mode}
				tt := ui.NewTester(func(c *ui.Context) {
					route.build(c, func() {
						filetree.FileTree(c, &s, filetree.Options{Height: 240, HideHeader: entry == "embedded"})
					})
				}, 500, 600)
				tt.SetLocale("en")
				if entry == "row" {
					if err := tt.RightClick("one.go"); err != nil {
						t.Fatal(err)
					}
				} else {
					clickFileControl(t, tt, "one.go")
					tt.Key(ui.Shift, ui.KeyF10)
				}
				if err := tt.Click("Copy"); err != nil {
					t.Fatalf("open Copy submenu: %v", err)
				}
				item, ok := tt.Find("Absolute Path")
				if !ok {
					t.Fatal("Copy submenu did not open")
				}
				x, y := item.X+item.W/2, item.Y+item.H/2
				tt.Press(x, y)
				route.away = true
				tt.SetClipboard("unchanged")
				tt.Release(x, y)
				if tt.Clipboard() != "unchanged" {
					t.Fatal("deferred menu action escaped its disabled ancestor")
				}
			})
		}
	}
}

func TestToolbarClickCannotCrossSourceReplacement(t *testing.T) {
	for _, label := range []string{"Refresh files", "Collapse all folders"} {
		t.Run(label, func(t *testing.T) {
			s := outlineTestTree()
			swap := false
			var refreshed []filetree.FileRef
			tt := ui.NewTester(func(c *ui.Context) {
				filetree.FileTree(c, &s, filetree.Options{OnRefresh: func(r filetree.FileRef) { refreshed = append(refreshed, r) }})
				if swap {
					swap = false
					s.Ref.Session = "second"
					s.Replace(outlineTestTree().Nodes)
					c.Invalidate()
				}
			}, 500, 400)
			tt.SetLocale("en")
			b, ok := tt.Find(label)
			if !ok {
				t.Fatalf("missing %s", label)
			}
			x, y := b.X+b.W/2, b.Y+b.H/2
			tt.Press(x, y)
			swap = true
			tt.Release(x, y)
			if swap || !s.Nodes[0].Expanded || len(refreshed) != 0 {
				t.Fatalf("old click affected the replacement: expanded=%v refresh=%v", s.Nodes[0].Expanded, refreshed)
			}
			clickFileControl(t, tt, label)
			if label == "Refresh files" && (len(refreshed) != 1 || refreshed[0].Session != s.Ref.Session) {
				t.Fatalf("fresh click refreshed %v", refreshed)
			}
			if label == "Collapse all folders" && s.Nodes[0].Expanded {
				t.Fatal("fresh click did not collapse")
			}
		})
	}
}

func TestRootEscapeOnlyCancelsItsOriginalDraft(t *testing.T) {
	for _, source := range []string{"same", "replacement"} {
		t.Run(source, func(t *testing.T) {
			s := outlineTestTree()
			open := func() {
				if !s.Edit(s.Item(s.Nodes[0]), filetree.FileTreeNewFile) {
					t.Fatal("new draft refused")
				}
			}
			open()
			replace := false
			var request filetree.FileTreeActionRequest
			tt := ui.NewTester(func(c *ui.Context) {
				filetree.FileTree(c, &s, filetree.Options{OnAction: func(q filetree.FileTreeActionRequest) { request = q }})
				if replace {
					replace = false
					if source == "replacement" {
						s.Ref.Session = "second"
						s.Replace(outlineTestTree().Nodes)
					}
					open()
					c.Invalidate()
				}
			}, 500, 400)
			tt.SetLocale("en")
			clickFileControl(t, tt, "one.go")
			replace = true
			tt.Key(0, ui.KeyEscape)
			if replace || !tt.Focused("Name") {
				t.Fatal("Escape discarded the newly opened draft")
			}
			tt.Type("fresh")
			tt.Key(0, ui.KeyEnter)
			if request.Name != "fresh" || request.Ref != s.Ref {
				t.Fatalf("fresh draft submitted %+v", request)
			}
		})
	}
}

func TestPendingTreeGestureChecksCurrentLayout(t *testing.T) {
	for _, mode := range []string{"hidden", "late-disabled", "clipped"} {
		for _, gesture := range []string{"confirm", "cancel", "drop", "hover"} {
			t.Run(mode+"/"+gesture, func(t *testing.T) {
				s := outlineTestTree()
				s.Nodes[1].Loaded = false
				route := treeRoute{mode: mode}
				reads, actions := 0, 0
				tt := ui.NewTester(func(c *ui.Context) {
					route.build(c, func() {
						filetree.FileTree(c, &s, filetree.Options{
							Height:   240,
							Read:     func(filetree.FileTreeRead) { reads++ },
							OnAction: func(filetree.FileTreeActionRequest) { actions++ },
						})
					})
				}, 500, 430)
				tt.SetLocale("en")
				point := func(label string) (float32, float32) {
					r, ok := tt.Find(label)
					if !ok {
						t.Fatalf("missing %s", label)
					}
					return r.X + r.W/2, r.Y + r.H/2
				}
				var x, y float32
				editing := gesture == "confirm" || gesture == "cancel"
				if editing {
					clickFileControl(t, tt, "one.go")
					tt.Key(0, ui.KeyF2)
					tt.Type("draft")
					label := "Confirm"
					if gesture == "cancel" {
						label = "Cancel"
					}
					x, y = point(label)
					tt.Press(x, y)
				} else {
					x, y = point("one.go")
					tt.Press(x, y)
					tt.Move(x+12, y)
					x, y = point("docs")
					tt.Move(x, y)
				}
				route.away = true
				if gesture == "hover" {
					tt.Advance(time.Second)
				}
				tt.Release(x, y)
				route.set(tt, false)
				retained := editing && (mode == "hidden" || mode == "clipped")
				if reads != 0 || actions != 0 || s.Nodes[1].Expanded || tt.HasText("Name") != retained {
					t.Fatalf("gesture survived layout: reads=%d actions=%d expanded=%v", reads, actions, s.Nodes[1].Expanded)
				}
			})
		}
	}
}

func TestOutlineCommandsCheckCurrentLayout(t *testing.T) {
	for _, mode := range []string{"hidden", "late-disabled", "clipped"} {
		for _, command := range []string{"select", "open"} {
			t.Run(mode+"/"+command, func(t *testing.T) {
				key := ui.KeyEnter
				if command == "select" {
					key = ui.KeyDown
				}
				s := outlineTestTree()
				route := treeRoute{mode: mode}
				selections, opens := 0, 0
				tt := ui.NewTester(func(c *ui.Context) {
					route.build(c, func() {
						filetree.FileTree(c, &s, filetree.Options{
							Height:      240,
							OnSelection: func([]filetree.Item) { selections++ },
							OnOpen:      func(filetree.FileRef) { opens++ },
						})
					})
				}, 500, 430)
				clickFileControl(t, tt, "one.go")
				selections, opens = 0, 0
				route.away = true
				tt.Key(0, key)
				route.set(tt, false)
				if selections != 0 || opens != 0 {
					t.Fatalf("unavailable command selected %d, opened %d", selections, opens)
				}
				clickFileControl(t, tt, "one.go")
				selections, opens = 0, 0
				tt.Key(0, key)
				if opens != 1 || (key == ui.KeyDown && selections != 1) {
					t.Fatalf("visible command selected %d, opened %d", selections, opens)
				}
			})
		}
	}
}

func TestRetryRechecksCurrentDirectory(t *testing.T) {
	for _, next := range []string{"failed", "recovered", "removed"} {
		t.Run(next, func(t *testing.T) {
			s := outlineTestTree()
			old := s.Nodes[1]
			old.Error = "Failed"
			swap := false
			var reads []filetree.FileTreeRead
			tt := ui.NewTester(func(c *ui.Context) {
				filetree.FileTree(c, &s, filetree.Options{Read: func(q filetree.FileTreeRead) { reads = append(reads, q) }})
				if swap {
					swap = false
					nodes := outlineTestTree().Nodes
					if next == "failed" {
						nodes[1].Error = old.Error
					} else if next == "removed" {
						nodes = nodes[:1]
					}
					s.Replace(nodes)
					c.Invalidate()
				}
			}, 500, 430)
			tt.SetLocale("en")
			b, ok := tt.Find("Retry")
			if !ok {
				t.Fatal("missing retry")
			}
			x, y := b.X+b.W/2, b.Y+b.H/2
			tt.Press(x, y)
			swap = true
			tt.Release(x, y)
			if swap || old.Loading || old.Request != 0 {
				t.Fatal("retry modified the retired directory")
			}
			if next == "failed" {
				if len(reads) != 1 || reads[0].Item != s.Item(s.Nodes[1]) || !s.Nodes[1].Loading {
					t.Fatalf("current failed directory was not retried: %+v", reads)
				}
			} else if len(reads) != 0 {
				t.Fatalf("retried a %s directory", next)
			}
		})
	}
}

func TestSearchInputLeavesTheUnavailableTree(t *testing.T) {
	s := outlineTestTree()
	route := treeRoute{mode: "clipped"}
	tt := ui.NewTester(func(c *ui.Context) {
		route.build(c, func() { filetree.FileTree(c, &s, filetree.Options{Height: 240, Search: true}) })
	}, 500, 430)
	tt.SetLocale("en")
	clickFileControl(t, tt, "Search loaded names or paths")
	tt.Type("one")
	route.set(tt, true)
	tt.Type("hidden")
	route.set(tt, false)
	if s.Query != "one" {
		t.Fatalf("offscreen search changed the query to %q", s.Query)
	}
	s.Ref.Session = "next"
	s.Replace(outlineTestTree().Nodes)
	tt.Frame()
	clickFileControl(t, tt, "Search loaded names or paths")
	tt.Key(ui.Ctrl, ui.KeyZ)
	if s.Query != "one" {
		t.Fatalf("search undid another source's query: %q", s.Query)
	}
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("fresh")
	if s.Query != "fresh" {
		t.Fatal("restored search failed")
	}
}

func TestNameValidationUsesCurrentTarget(t *testing.T) {
	for _, remove := range []bool{false, true} {
		s := outlineTestTree()
		replace := false
		tt := ui.NewTester(func(c *ui.Context) {
			filetree.FileTree(c, &s, filetree.Options{OnAction: func(filetree.FileTreeActionRequest) { t.Fatal("submitted invalid name") }})
			if replace {
				replace = false
				s.Replace(s.Nodes[1:])
				c.Invalidate()
			}
		}, 500, 400)
		tt.SetLocale("en")
		clickFileControl(t, tt, "one.go")
		tt.Key(0, ui.KeyF2)
		tt.Key(ui.Ctrl, ui.KeyA)
		tt.Type("/")
		replace = remove
		tt.Key(0, ui.KeyEnter)
		if tt.HasText("Enter a name without path separators.") == remove {
			t.Fatalf("incorrect name validation after removal=%t", remove)
		}
	}
}

func TestHoverRestartsAfterHostPermissionReturns(t *testing.T) {
	s := outlineTestTree()
	s.Nodes[1].Loaded = false
	s.Nodes = append(s.Nodes, &filetree.FileNode{ID: "last", Name: "last", Path: "/last"})
	rejectAtDelivery, allowed := true, true
	reads := 0
	tt := ui.NewTester(func(c *ui.Context) {
		filetree.FileTree(c, &s, filetree.Options{
			OnAction: func(filetree.FileTreeActionRequest) {},
			Read:     func(filetree.FileTreeRead) { reads++ },
			CanMove:  func([]filetree.Item, filetree.Item) bool { return allowed },
			Trailing: func(item filetree.Item) {
				// The host can revoke a move after the hovered directory has been built.
				switch item.ID {
				case "docs":
					allowed = true
				case "last":
					allowed = !rejectAtDelivery
				}
			},
		})
	}, 500, 400)
	from, sourceOK := tt.Find("one.go")
	to, targetOK := tt.Find("docs")
	if !sourceOK || !targetOK {
		t.Fatal("missing drag endpoints")
	}
	x, y := from.X+50, from.Y+from.H/2
	dx, dy := to.X+50, to.Y+to.H/2
	tt.Press(x, y)
	tt.Move(x+14, y)
	tt.Move(dx, dy)
	tt.Advance(700 * time.Millisecond)
	if reads != 0 {
		t.Fatalf("denied hover issued %d reads", reads)
	}
	rejectAtDelivery = false
	tt.Frame()
	tt.Advance(700 * time.Millisecond)
	if reads != 1 || !s.Nodes[1].Expanded {
		t.Fatalf("hover stayed on the directory after permission returned: reads=%d, expanded=%t", reads, s.Nodes[1].Expanded)
	}
}
