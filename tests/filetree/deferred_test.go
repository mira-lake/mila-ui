package filetree_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/filetree"
)

func TestCreateDraftChecksCurrentDirectory(t *testing.T) {
	for _, action := range []filetree.FileTreeAction{filetree.FileTreeNewFile, filetree.FileTreeNewDirectory} {
		for _, finish := range []string{"cancel", "restore"} {
			t.Run(string(action)+"/"+finish, func(t *testing.T) {
				st := outlineTestTree()
				directory := st.Nodes[0]
				target := st.Item(directory)
				if !st.Edit(target, action) {
					t.Fatal("directory refused creation")
				}
				var requests []filetree.FileTreeActionRequest
				h := testkit.New(t, func() {
					filetree.FileTree(&st, filetree.Options{OnAction: func(q filetree.FileTreeActionRequest) {
						requests = append(requests, q)
					}})
				}, testkit.WithSize(500, 400))
				h.SetLocale("en")
				h.Frame()
				h.Type("draft")
				file := &filetree.FileNode{ID: directory.ID, Name: directory.Name, Path: directory.Path}
				st.Replace([]*filetree.FileNode{file})
				h.Frame()
				h.Key(0, ui.KeyEnter)
				field, ok := h.AccessByRole(ui.RoleTextField, "Name")
				confirm, buttonOK := h.AccessByRole(ui.RoleButton, "Confirm")
				if len(requests) != 0 || !ok || field.Value != "draft" || !buttonOK || !confirm.Disabled {
					t.Fatalf("file target: requests=%v draft=%q confirm disabled=%t", requests, field.Value, confirm.Disabled)
				}
				if _, ok := st.Request(action, target, nil, "direct"); ok || st.Edit(target, action) {
					t.Fatal("file accepted creation")
				}
				if finish == "cancel" {
					clickControl(t, h, "Cancel")
					if _, ok := h.AccessByRole(ui.RoleTextField, "Name"); ok || !st.Edit(target, filetree.FileTreeRename) {
						t.Fatal("could not cancel creation and rename the file")
					}
					return
				}
				st.Replace([]*filetree.FileNode{directory})
				h.Frame()
				h.Key(0, ui.KeyEnter)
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
				st := outlineTestTree()
				route := newTreeRoute(mode, false)
				h := testkit.New(t, func() {
					route.build(func() {
						filetree.FileTree(&st, filetree.Options{Height: 240, HideHeader: entry == "embedded"})
					})
				}, testkit.WithSize(500, 600))
				h.SetLocale("en")
				if entry == "row" {
					if err := h.RightClick("one.go"); err != nil {
						t.Fatal(err)
					}
				} else {
					clickControl(t, h, "one.go")
					h.Key(ui.Shift, ui.KeyF10)
				}
				if err := h.Click("Copy"); err != nil {
					t.Fatalf("open Copy submenu: %v", err)
				}
				item, ok := h.Find("Absolute Path")
				if !ok {
					t.Fatal("Copy submenu did not open")
				}
				x, y := item.X+item.W/2, item.Y+item.H/2
				pressAt(h, x, y)
				// Late-disabled and clipped are detected synchronously with zero frames;
				// ancestor Hidden updates Element.InView after layout commits flagHidden.
				route.away.Set(true)
				if mode == "hidden" {
					h.Frame()
				}
				h.SetClipboard("unchanged")
				releaseAt(h, x, y)
				if h.Clipboard() != "unchanged" {
					t.Fatal("deferred menu action escaped its disabled ancestor")
				}
			})
		}
	}
}

func TestToolbarClickCannotCrossSourceReplacement(t *testing.T) {
	for _, label := range []string{"Refresh files", "Collapse all folders"} {
		t.Run(label, func(t *testing.T) {
			st := outlineTestTree()
			var refreshed []filetree.FileRef
			h := testkit.New(t, func() {
				filetree.FileTree(&st, filetree.Options{OnRefresh: func(r filetree.FileRef) { refreshed = append(refreshed, r) }})
			}, testkit.WithSize(500, 400))
			h.SetLocale("en")
			b, ok := h.Find(label)
			if !ok {
				t.Fatalf("missing %s", label)
			}
			x, y := b.X+b.W/2, b.Y+b.H/2
			pressAt(h, x, y)
			st.Ref.Session = "second"
			st.Replace(outlineTestTree().Nodes)
			h.Frame()
			releaseAt(h, x, y)
			if !st.Nodes[0].Expanded || len(refreshed) != 0 {
				t.Fatalf("old click affected the replacement: expanded=%v refresh=%v", st.Nodes[0].Expanded, refreshed)
			}
			clickControl(t, h, label)
			if label == "Refresh files" && (len(refreshed) != 1 || refreshed[0].Session != st.Ref.Session) {
				t.Fatalf("fresh click refreshed %v", refreshed)
			}
			if label == "Collapse all folders" && st.Nodes[0].Expanded {
				t.Fatal("fresh click did not collapse")
			}
		})
	}
}

func TestRootEscapeOnlyCancelsItsOriginalDraft(t *testing.T) {
	for _, source := range []string{"same", "replacement"} {
		t.Run(source, func(t *testing.T) {
			st := outlineTestTree()
			open := func() {
				if !st.Edit(st.Item(st.Nodes[0]), filetree.FileTreeNewFile) {
					t.Fatal("new draft refused")
				}
			}
			open()
			var request filetree.FileTreeActionRequest
			h := testkit.New(t, func() {
				filetree.FileTree(&st, filetree.Options{OnAction: func(q filetree.FileTreeActionRequest) { request = q }})
			}, testkit.WithSize(500, 400))
			h.SetLocale("en")
			clickControl(t, h, "one.go")
			if source == "replacement" {
				st.Ref.Session = "second"
				st.Replace(outlineTestTree().Nodes)
			}
			open()
			h.Frame()
			h.Frame()
			if !h.Focused("Name") {
				t.Fatal("new draft did not receive focus")
			}
			h.Type("fresh")
			h.Key(0, ui.KeyEnter)
			if request.Name != "fresh" || request.Ref != st.Ref {
				t.Fatalf("fresh draft submitted %+v", request)
			}
		})
	}
}

func TestPendingTreeGestureChecksCurrentLayout(t *testing.T) {
	for _, mode := range []string{"hidden", "late-disabled", "clipped"} {
		for _, gesture := range []string{"confirm", "cancel", "drop", "hover"} {
			t.Run(mode+"/"+gesture, func(t *testing.T) {
				st := outlineTestTree()
				st.Nodes[1].Loaded = false
				route := newTreeRoute(mode, false)
				reads, actions := 0, 0
				h := testkit.New(t, func() {
					route.build(func() {
						filetree.FileTree(&st, filetree.Options{
							Height:   240,
							Read:     func(filetree.FileTreeRead) { reads++ },
							OnAction: func(filetree.FileTreeActionRequest) { actions++ },
						})
					})
				}, testkit.WithSize(500, 430))
				h.SetLocale("en")
				point := func(label string) (float32, float32) {
					r, ok := h.Find(label)
					if !ok {
						t.Fatalf("missing %s", label)
					}
					return r.X + r.W/2, r.Y + r.H/2
				}
				var x, y float32
				editing := gesture == "confirm" || gesture == "cancel"
				if editing {
					clickControl(t, h, "one.go")
					h.Key(0, ui.KeyF2)
					h.Frame()
					h.Type("draft")
					label := "Confirm"
					if gesture == "cancel" {
						label = "Cancel"
					}
					x, y = point(label)
					pressAt(h, x, y)
				} else {
					x, y = point("one.go")
					pressAt(h, x, y)
					moveAt(h, x+12, y)
					x, y = point("docs")
					moveAt(h, x, y)
				}
				route.away.Set(true)
				if gesture == "hover" {
					h.Advance(time.Second)
				}
				releaseAt(h, x, y)
				route.set(h, false)
				retained := editing && (mode == "hidden" || mode == "clipped")
				if reads != 0 || actions != 0 || st.Nodes[1].Expanded || h.HasText("Name") != retained {
					t.Fatalf("gesture survived layout: reads=%d actions=%d expanded=%v hasName=%t wantRetained=%t",
						reads, actions, st.Nodes[1].Expanded, h.HasText("Name"), retained)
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
				st := outlineTestTree()
				route := newTreeRoute(mode, false)
				selections, opens := 0, 0
				h := testkit.New(t, func() {
					route.build(func() {
						filetree.FileTree(&st, filetree.Options{
							Height:      240,
							OnSelection: func([]filetree.Item) { selections++ },
							OnOpen:      func(filetree.FileRef) { opens++ },
						})
					})
				}, testkit.WithSize(500, 430))
				clickControl(t, h, "one.go")
				selections, opens = 0, 0
				route.set(h, true)
				h.Key(0, key)
				route.set(h, false)
				if selections != 0 || opens != 0 {
					t.Fatalf("unavailable command selected %d, opened %d", selections, opens)
				}
				clickControl(t, h, "one.go")
				selections, opens = 0, 0
				h.Key(0, key)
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
			st := outlineTestTree()
			old := st.Nodes[1]
			old.Error = "Failed"
			var reads []filetree.FileTreeRead
			h := testkit.New(t, func() {
				filetree.FileTree(&st, filetree.Options{Read: func(q filetree.FileTreeRead) { reads = append(reads, q) }})
			}, testkit.WithSize(500, 430))
			h.SetLocale("en")
			b, ok := h.Find("Retry")
			if !ok {
				t.Fatal("missing retry")
			}
			x, y := b.X+b.W/2, b.Y+b.H/2
			pressAt(h, x, y)
			nodes := outlineTestTree().Nodes
			if next == "failed" {
				nodes[1].Error = old.Error
			} else if next == "removed" {
				nodes = nodes[:1]
			}
			st.Replace(nodes)
			h.Frame()
			releaseAt(h, x, y)
			if old.Loading || old.Request != 0 {
				t.Fatal("retry modified the retired directory")
			}
			if next == "failed" {
				if len(reads) != 1 || reads[0].Item != st.Item(st.Nodes[1]) || !st.Nodes[1].Loading {
					t.Fatalf("current failed directory was not retried: %+v", reads)
				}
			} else if len(reads) != 0 {
				t.Fatalf("retried a %s directory", next)
			}
		})
	}
}

func TestSearchInputLeavesTheUnavailableTree(t *testing.T) {
	st := outlineTestTree()
	route := newTreeRoute("clipped", false)
	h := testkit.New(t, func() {
		route.build(func() { filetree.FileTree(&st, filetree.Options{Height: 240, Search: true}) })
	}, testkit.WithSize(500, 430))
	h.SetLocale("en")
	clickControl(t, h, "Search loaded names or paths")
	h.Type("one")
	route.set(h, true)
	h.Type("hidden")
	route.set(h, false)
	if st.Query != "one" {
		t.Fatalf("offscreen search changed the query to %q", st.Query)
	}
	st.Ref.Session = "next"
	st.Replace(outlineTestTree().Nodes)
	h.Frame()
	clickControl(t, h, "Search loaded names or paths")
	h.Key(ui.Ctrl, ui.KeyZ)
	if st.Query != "one" {
		t.Fatalf("search undid another source's query: %q", st.Query)
	}
	h.Key(ui.Ctrl, ui.KeyA)
	h.Type("fresh")
	if st.Query != "fresh" {
		t.Fatal("restored search failed")
	}
}

func TestNameValidationUsesCurrentTarget(t *testing.T) {
	for _, remove := range []bool{false, true} {
		t.Run("remove="+map[bool]string{true: "true", false: "false"}[remove], func(t *testing.T) {
			st := outlineTestTree()
			h := testkit.New(t, func() {
				filetree.FileTree(&st, filetree.Options{OnAction: func(filetree.FileTreeActionRequest) { t.Fatal("submitted invalid name") }})
			}, testkit.WithSize(500, 400))
			h.SetLocale("en")
			clickControl(t, h, "one.go")
			h.Key(0, ui.KeyF2)
			h.Frame()
			h.Key(ui.Ctrl, ui.KeyA)
			h.Type("/")
			if remove {
				st.Replace(st.Nodes[1:])
				h.Frame()
			}
			h.Key(0, ui.KeyEnter)
			if h.HasText("Enter a name without path separators.") == remove {
				t.Fatalf("incorrect name validation after removal=%t", remove)
			}
		})
	}
}

func TestHoverRestartsAfterHostPermissionReturns(t *testing.T) {
	st := outlineTestTree()
	st.Nodes[1].Loaded = false
	st.Nodes = append(st.Nodes, &filetree.FileNode{ID: "last", Name: "last", Path: "/last"})
	allowed := false
	reads := 0
	h := testkit.New(t, func() {
		filetree.FileTree(&st, filetree.Options{
			OnAction: func(filetree.FileTreeActionRequest) {},
			Read:     func(filetree.FileTreeRead) { reads++ },
			CanMove:  func([]filetree.Item, filetree.Item) bool { return allowed },
		})
	}, testkit.WithSize(500, 400))
	from, sourceOK := h.Find("one.go")
	to, targetOK := h.Find("docs")
	if !sourceOK || !targetOK {
		t.Fatal("missing drag endpoints")
	}
	x, y := from.X+50, from.Y+from.H/2
	dx, dy := to.X+50, to.Y+to.H/2
	pressAt(h, x, y)
	moveAt(h, x+14, y)
	moveAt(h, dx, dy)
	h.Advance(700 * time.Millisecond)
	if reads != 0 {
		t.Fatalf("denied hover issued %d reads", reads)
	}
	allowed = true
	st.Invalidate()
	h.Frame()
	h.Advance(700 * time.Millisecond)
	if reads != 1 || !st.Nodes[1].Expanded {
		t.Fatalf("hover stayed on the directory after permission returned: reads=%d, expanded=%t", reads, st.Nodes[1].Expanded)
	}
}

func TestSearchResultKeys(t *testing.T) {
	for _, mode := range []string{"enter", "down", "next", "selected"} {
		t.Run(mode, func(t *testing.T) {
			st := outlineTestTree()
			if mode == "selected" {
				st.Selected = "one"
			}
			var opened string
			h := testkit.New(t, func() {
				filetree.FileTree(&st, filetree.Options{Search: true, Height: 240, OnActivate: func(i filetree.Item, permanent bool) {
					if permanent {
						opened = i.Ref.Path
					}
				}})
			}, testkit.WithSize(500, 430))
			h.SetLocale("en")
			clickControl(t, h, "Search loaded names or paths")
			if mode == "enter" {
				h.Type("one")
			} else {
				h.Type(".go")
			}
			h.Frame()
			if mode != "enter" {
				h.Key(0, ui.KeyDown)
			}
			want := "/src/one.go"
			if mode == "next" {
				h.Key(0, ui.KeyDown)
				want = "/src/two.go"
			}
			h.Key(0, ui.KeyEnter)
			h.Frame()
			if opened != want {
				t.Fatalf("opened %q, want %q", opened, want)
			}
		})
	}
}

func TestDraftValidationLeavesRequestError(t *testing.T) {
	dir := &filetree.FileNode{
		ID: "d", Name: "dir", Path: "/dir",
		Directory: true, Loaded: true,
	}
	st := filetree.State{Nodes: []*filetree.FileNode{dir}}

	h := testkit.New(t, func() {
		filetree.FileTree(&st, filetree.Options{
			OnAction: func(filetree.FileTreeActionRequest) {},
		})
	}, testkit.WithSize(500, 400))

	h.SetLocale("en")
	if !st.Edit(st.Item(dir), filetree.FileTreeNewFile) {
		t.Fatal("edit")
	}
	h.SettleFrames(3)

	h.Type("bad/name")
	h.Key(0, ui.KeyEnter)

	const invalid = "Enter a name without path separators."
	if !h.HasText(invalid) {
		t.Fatal("expected validation error")
	}

	q, ok := st.Request(
		filetree.FileTreeNewFile, st.Item(dir), nil, "sibling",
	)
	if !ok || !st.ResolveAction(q, "disk full") {
		t.Fatal("request")
	}

	h.Frame()
	if !h.HasText(invalid) || !h.HasText("disk full") || h.MustFind(invalid).Y >= h.MustFind("disk full").Y {
		t.Errorf("draft validation and unrelated request error must appear separately")
	}
	h.MustClick("Name")
	h.Key(ui.Ctrl, ui.KeyA)
	h.Type("good")
	h.Frame()

	field := h.MustAccessByRole(ui.RoleTextField, "Name")
	if field.Value != "good" ||
		h.HasText(invalid) || !h.HasText("disk full") {
		t.Fatalf("name=%q invalid=%t external=%t",
			field.Value, h.HasText(invalid), h.HasText("disk full"))
	}
}
