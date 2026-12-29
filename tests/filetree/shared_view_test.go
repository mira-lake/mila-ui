package filetree_test

import (
	"fmt"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/filetree"
)

func sharedOutline() *filetree.State {
	st := new(filetree.State)
	for i := range 48 {
		name := fmt.Sprintf("file-%02d.txt", i)
		st.Nodes = append(st.Nodes, &filetree.FileNode{ID: name, Name: name, Path: name})
	}
	return st
}

func firstOutlineFile(t *testing.T, h *testkit.Harness, slot int) string {
	t.Helper()
	for _, n := range h.AccessAll() {
		if n.Role == ui.RoleTreeItem && !n.Offscreen && !n.Bounds.Empty() && int(n.Bounds.Y/200) == slot {
			return n.Name
		}
	}
	t.Fatalf("no visible file in outline %d", slot)
	return ""
}

func TestFileTreeSiblingViewports(t *testing.T) {
	for _, survivor := range []int{0, 1} {
		t.Run(fmt.Sprint(survivor), func(t *testing.T) {
			st := sharedOutline()
			show := []*ui.Signal[bool]{ui.NewSignal(true), ui.NewSignal(false)}
			version := []*ui.Signal[int]{ui.NewSignal(0), ui.NewSignal(0)}
			h := testkit.New(t, func() {
				for i := range show {
					ui.Column().Style(s.Height(200), s.Width(s.Fill)).Children(func() {
						ui.Show(show[i].Get, func() {
							ui.DynamicOn(version[i].Get, func(int) {
								filetree.FileTree(st, filetree.Options{HideHeader: true, Height: 180})
							})
						})
					})
				}
			}, testkit.WithSize(340, 420))
			top := firstOutlineFile(t, h, 0)
			h.Scroll(ui.Point{X: 120, Y: 80}, 0, 420)
			h.Advance(time.Second)
			a := firstOutlineFile(t, h, 0)
			show[1].Set(true)
			h.Frame()
			if got := firstOutlineFile(t, h, 1); got != top {
				t.Errorf("new sibling started at %q instead of %q", got, top)
			}
			h.Scroll(ui.Point{X: 120, Y: 280}, 0, 168)
			h.Advance(time.Second)
			b := firstOutlineFile(t, h, 1)
			if a == b || a == top || b == top || firstOutlineFile(t, h, 0) != a {
				t.Fatalf("independent scroll failed: top=%q first=%q second=%q", top, a, b)
			}
			want := []string{a, b}[survivor]
			version[survivor].Set(1)
			h.Frame()
			if got := firstOutlineFile(t, h, survivor); got != want {
				t.Errorf("replacement adopted sibling scroll: got %q want %q", got, want)
			}
			show[1-survivor].Set(false)
			h.Frame()
			show[survivor].Set(false)
			h.Frame()
			show[survivor].Set(true)
			h.Frame()
			if got := firstOutlineFile(t, h, survivor); got != want {
				t.Errorf("last outline lost scroll: got %q want %q", got, want)
			}
		})
	}
}

func TestFileTreeSiblingRetainsRename(t *testing.T) {
	st := sharedOutline()
	second := ui.NewSignal(true)
	var renamed string
	tree := func() {
		filetree.FileTree(st, filetree.Options{
			HideHeader: true, Height: 180,
			OnAction: func(q filetree.FileTreeActionRequest) { renamed = q.Name },
		})
	}
	h := testkit.New(t, func() {
		tree()
		ui.Show(second.Get, tree)
	}, testkit.WithSize(340, 420))
	h.SetLocale("en")
	if !st.Edit(st.Item(st.Nodes[0]), filetree.FileTreeRename) {
		t.Fatal("could not start rename")
	}
	h.Frame()
	h.ClickAt(h.MustAccessByRole(ui.RoleTextField, "Name").Bounds.Center())
	h.Key(ui.Cmd, ui.KeyA)
	h.Type("new.txt")
	second.Set(false)
	h.Frame()
	h.Key(0, ui.KeyEnter)
	if renamed != "new.txt" {
		t.Fatalf("surviving editor submitted %q", renamed)
	}
}

func TestFileTreeWindowCloseKeepsOtherViewport(t *testing.T) {
	for _, closing := range []int{0, 1} {
		t.Run(fmt.Sprint(closing), func(t *testing.T) {
			st := sharedOutline()
			version := ui.NewSignal(0)
			var windows [2]*testkit.Harness
			var first [2]string
			for i := range windows {
				h := testkit.New(t, func() {
					ui.DynamicOn(version.Get, func(int) {
						filetree.FileTree(st, filetree.Options{HideHeader: true, Height: 180})
					})
				}, testkit.WithSize(340, 220))
				h.Scroll(ui.Point{X: 120, Y: 80}, 0, float32(168*(i+1)))
				h.Advance(time.Second)
				windows[i], first[i] = h, firstOutlineFile(t, h, 0)
			}
			if first[0] == first[1] {
				t.Fatal("windows did not scroll independently")
			}
			windows[closing].Close()
			h := windows[1-closing]
			version.Set(1)
			h.Frame()
			if got, want := firstOutlineFile(t, h, 0), first[1-closing]; got != want {
				t.Fatalf("window adopted closed viewport: got %q want %q", got, want)
			}
		})
	}
}

func TestFileTreeSiblingReplacementOrder(t *testing.T) {
	st := sharedOutline()
	version := ui.NewSignal(0)
	h := testkit.New(t, func() {
		ui.DynamicOn(version.Get, func(int) {
			for range 2 {
				ui.Column().Style(s.Height(200), s.Width(s.Fill)).Children(func() {
					filetree.FileTree(st, filetree.Options{HideHeader: true, Height: 180})
				})
			}
		})
	}, testkit.WithSize(340, 420))
	h.Scroll(ui.Point{X: 120, Y: 80}, 0, 420)
	h.Scroll(ui.Point{X: 120, Y: 280}, 0, 168)
	h.Advance(time.Second)
	before := [2]string{firstOutlineFile(t, h, 0), firstOutlineFile(t, h, 1)}
	if before[0] == before[1] {
		t.Fatal("expected two distinct scroll positions")
	}
	version.Set(1)
	h.Frame()
	for i, want := range before {
		if got := firstOutlineFile(t, h, i); got != want {
			t.Errorf("outline %d moved from %q to %q", i, want, got)
		}
	}
}

func TestFileTreeSiblingRetainsDragHover(t *testing.T) {
	st := outlineTestTree()
	st.Nodes[1].Loaded = false
	second := ui.NewSignal(true)
	tree := func() {
		filetree.FileTree(&st, filetree.Options{Height: 240, OnAction: func(filetree.FileTreeActionRequest) {}})
	}
	h := testkit.New(t, func() {
		tree()
		ui.Show(second.Get, tree)
	}, testkit.WithSize(500, 560))
	to := dragFileOver(h, "docs")
	h.Advance(300 * time.Millisecond)
	if st.Nodes[1].Expanded {
		t.Fatal("folder opened before the hover delay")
	}
	second.Set(false)
	h.Frame()
	h.Advance(320 * time.Millisecond)
	if !st.Nodes[1].Expanded {
		t.Fatal("closing the other tree discarded the pending folder expansion")
	}
	h.Release(to)
}

func TestFileTreeSiblingRetainsReveal(t *testing.T) {
	st := sharedOutline()
	st.SetActive(st.Item(st.Nodes[0]))
	show := ui.NewSignal(true)
	h := testkit.New(t, func() {
		filetree.FileTree(st, filetree.Options{
			HideHeader: true, Height: 180,
		})
		ui.Show(show.Get, func() {
			filetree.FileTree(st, filetree.Options{HideHeader: true, Height: 180})
		})
	}, testkit.WithSize(340, 420))
	st.LocateActive(true)
	h.Frame()
	show.Set(false)
	h.Frame()
	row := h.MustAccessByRole(ui.RoleTreeItem, st.Nodes[0].Name)
	base := ftCloneRect(h.Image(), row.Bounds)
	h.Advance(260 * time.Millisecond)
	if diff := ftMaxDiff(base, ftCloneRect(h.Image(), row.Bounds)); diff < 6 {
		t.Fatalf("closing a sibling interrupted the reveal, max diff=%d", diff)
	}
	h.Advance(time.Second)
	if h.Timers() != 0 || h.FrameRequested() {
		t.Fatal("reveal did not settle")
	}
}

func TestLastWritableViewLeaves(t *testing.T) {
	for _, mode := range []string{"disabled", "hidden", "removed", "read-only"} {
		t.Run(mode, func(t *testing.T) {
			st := sharedOutline()
			show, readOnly := ui.NewSignal(true), ui.NewSignal(false)
			var tree ui.Element
			var request filetree.FileTreeActionRequest
			h := testkit.New(t, func() {
				filetree.FileTree(st, filetree.Options{HideHeader: true, Height: 180})
				ui.Show(show.Get, func() {
					tree = filetree.FileTree(st, filetree.Options{
						HideHeader: true, Height: 180, ReadOnly: readOnly.Get,
						OnAction: func(q filetree.FileTreeActionRequest) { request = q },
					})
				})
			}, testkit.WithSize(480, 420))
			h.SetLocale("en")
			st.Edit(st.Item(st.Nodes[0]), filetree.FileTreeRename)
			h.SettleFrames(3)
			h.ClickAt(h.MustAccessByRole(ui.RoleTextField, "Name").Bounds.Center())
			h.Key(ui.Cmd, ui.KeyA)
			h.Type("draft")
			h.Key(0, ui.KeyEnter)
			if request.Name != "draft" || !st.ResolveAction(request, "name taken") {
				t.Fatal("missing rename request")
			}
			h.Frame()
			if !h.HasText("name taken") {
				t.Fatal("missing host error")
			}
			switch mode {
			case "disabled":
				tree.Disabled(true)
			case "hidden":
				tree.Hidden(true)
			case "removed":
				show.Set(false)
			case "read-only":
				readOnly.Set(true)
			}
			h.SettleFrames(3)
			if h.HasText("name taken") {
				t.Error("stale host error")
			}
			show.Set(true)
			readOnly.Set(false)
			tree.Disabled(false)
			tree.Hidden(false)
			h.SettleFrames(3)
			if h.HasText("Name") {
				t.Error("orphaned draft returned")
			}
		})
	}
}

func TestSharedDraftUndoWithDisabledSibling(t *testing.T) {
	st := sharedOutline()
	var first ui.Element
	var renamed string
	h := testkit.New(t, func() {
		o := filetree.Options{HideHeader: true, Height: 180, OnAction: func(q filetree.FileTreeActionRequest) { renamed = q.Name }}
		first = filetree.FileTree(st, o)
		filetree.FileTree(st, o)
	}, testkit.WithSize(480, 420))
	h.SetLocale("en")
	st.Edit(st.Item(st.Nodes[0]), filetree.FileTreeRename)
	h.SettleFrames(3)
	first.Disabled(true)
	h.Frame()
	for _, n := range h.AccessAll() {
		if n.Role == ui.RoleTextField && n.Name == "Name" && n.Bounds.Y >= 180 {
			h.ClickAt(n.Bounds.Center())
			break
		}
	}
	h.Key(ui.Cmd, ui.KeyA)
	h.Type("draft")
	h.Key(ui.Cmd, ui.KeyZ)
	h.Key(0, ui.KeyEnter)
	if renamed != st.Nodes[0].Name {
		t.Fatalf("undo submitted %q", renamed)
	}
}

func TestOffscreenRenameSkipsTab(t *testing.T) {
	st := sharedOutline()
	h := testkit.New(t, func() {
		filetree.FileTree(st, filetree.Options{HideHeader: true, Height: 180, OnAction: func(filetree.FileTreeActionRequest) { t.Error("submitted invisible draft") }})
		ui.Button("After")
	}, testkit.WithSize(340, 240), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.ClickAt(h.MustAccessByRole(ui.RoleTreeItem, st.Nodes[0].Name).Bounds.Center())
	h.Key(0, ui.KeyF2)
	h.Frame()
	if !h.Focused("Name") {
		t.Fatal("missing editor focus")
	}
	h.Key(ui.Shift, ui.KeyTab)
	h.Key(0, ui.KeyEnd)
	h.Advance(time.Second)
	if firstOutlineFile(t, h, 0) == st.Nodes[0].Name {
		t.Fatal("row did not scroll away")
	}
	h.Key(0, ui.KeyTab)
	if !h.Focused("After") {
		t.Errorf("Tab missed After, focused Name=%v", h.Focused("Name"))
	}
	h.Type("unseen")
	h.Key(0, ui.KeyEnter)
}

func TestScrolledRenameReleasesInput(t *testing.T) {
	st := sharedOutline()
	var name string
	h := testkit.New(t, func() {
		filetree.FileTree(st, filetree.Options{HideHeader: true, Height: 180, OnAction: func(q filetree.FileTreeActionRequest) { name = q.Name }})
	}, testkit.WithSize(340, 240), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.ClickAt(h.MustAccessByRole(ui.RoleTreeItem, st.Nodes[0].Name).Bounds.Center())
	h.Key(0, ui.KeyF2)
	h.Frame()
	if !h.Focused("Name") {
		t.Fatal("missing editor focus")
	}
	h.Type("draft")
	h.Scroll(ui.Point{X: 120, Y: 120}, 0, 620)
	h.Advance(time.Second)
	if firstOutlineFile(t, h, 0) == st.Nodes[0].Name {
		t.Fatal("row did not scroll away")
	}
	if h.Focused("Name") {
		t.Error("hidden editor retained focus")
	}
	h.Type("unseen")
	h.Key(0, ui.KeyEnter)
	if name != "" {
		t.Fatalf("submitted hidden name %q", name)
	}
	h.Scroll(ui.Point{X: 120, Y: 120}, 0, -620)
	h.Advance(time.Second)
	h.MustFocus("Name")
	h.Key(0, ui.KeyEnter)
	if name != "draft.txt" {
		t.Fatalf("submitted restored name %q", name)
	}
}

func TestRenameFocusStaysWithInitiatingTree(t *testing.T) {
	st := sharedOutline()
	submitted := -1
	h := testkit.New(t, func() {
		for i := range 2 {
			filetree.FileTree(st, filetree.Options{HideHeader: true, Height: 180, OnAction: func(filetree.FileTreeActionRequest) { submitted = i }})
		}
	}, testkit.WithSize(340, 420))
	h.Key(0, ui.KeyTab)
	h.Key(0, ui.KeyTab)
	h.Key(0, ui.KeyHome)
	h.Key(0, ui.KeyF2)
	h.Frame()
	h.Type("draft")
	h.Key(0, ui.KeyEnter)
	if submitted != 1 {
		t.Fatalf("rename submitted by tree %d, want second tree", submitted)
	}
}

func TestRenameFocusHandoffBeforeLayout(t *testing.T) {
	for _, mode := range []string{"disabled", "hidden", "unmounted"} {
		for _, outside := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/outside=%v", mode, outside), func(t *testing.T) {
				st := sharedOutline()
				route := newTreeRoute(mode, false)

				var armed bool
				h := testkit.New(t, func() {
					tree := func() {
						filetree.FileTree(st, filetree.Options{HideHeader: true, Height: 180, OnAction: func(filetree.FileTreeActionRequest) {}})
					}
					tree()
					route.build(tree)
					other := ui.Button("Outside")
					ui.WatchFunc(st.SelectedValue, func(_, _ string) {
						if armed {
							armed = false
							route.away.Set(true)
							if outside {
								other.Focus()
							}
						}
					}, nil)
				}, testkit.WithSize(420, 560))
				h.SetLocale("en")
				h.Key(0, ui.KeyTab)
				h.Key(0, ui.KeyTab)
				h.Key(0, ui.KeyHome)
				armed = true
				h.Key(0, ui.KeyF2)
				h.SettleFrames(3)
				if armed || !h.HasText("Name") {
					t.Fatal("draft not retained across handoff")
				}
				if outside {
					if !h.Focused("Outside") {
						t.Error("handoff took focus from host")
					}
				} else if !h.Focused("Name") {
					t.Error("remaining editor missed focus handoff")
				}
				h.MustFocus("Outside")
				st.Invalidate()
				h.SettleFrames(2)
				if !h.Focused("Outside") {
					t.Error("refresh stole focus after handoff")
				}
			})
		}
	}
}

func TestCreateFocusStaysWithInitiatingTree(t *testing.T) {
	for _, label := range []string{"New file", "New folder"} {
		for _, menu := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/menu=%v", label, menu), func(t *testing.T) {
				st := outlineTestTree()
				st.Selected = "src"
				submitted := -1
				h := testkit.New(t, func() {
					for i := range 2 {
						filetree.FileTree(&st, filetree.Options{Height: 240, OnAction: func(filetree.FileTreeActionRequest) { submitted = i }})
					}
				}, testkit.WithSize(600, 560))
				h.SetLocale("en")
				trigger := label
				if menu {
					trigger = "File actions"
				}
				var buttons []ui.Rect
				for _, a := range h.AccessAll() {
					if a.Name == trigger {
						buttons = append(buttons, a.Bounds)
					}
				}
				if len(buttons) != 2 {
					t.Fatalf("found %d triggers for %s", len(buttons), trigger)
				}
				h.ClickAt(buttons[1].Center())
				if menu {
					h.ClickAt(h.MustAccessByRole(ui.RoleMenuItem, label).Bounds.Center())
				}
				h.SettleFrames(2)
				if !h.Focused("Name") {
					t.Fatal("draft did not take focus")
				}
				h.Type("created")
				h.Key(0, ui.KeyEnter)
				if submitted != 1 {
					t.Fatalf("created by tree %d, want second tree", submitted)
				}
			})
		}
	}
}
