package filetree_test

import (
	"bytes"
	"fmt"
	"runtime"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/filetree"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestMultiSelectDeleteFreezesItemsAcrossCompactAndSelectionChanges(t *testing.T) {
	for _, entry := range []string{"toolbar", "row", "embedded"} {
		mutations := []string{"compact-remap", "selection-shrink", "member-readonly", "member-removed"}
		if entry == "row" {
			mutations = append(mutations, "outside-selection")
		}
		for _, mutation := range mutations {
			t.Run(entry+"/"+mutation, func(t *testing.T) {
				childB := &filetree.FileNode{
					ID: "b", Name: "b", Path: "/a/b", Directory: true, Loaded: true, Expanded: false,
				}
				dirA := &filetree.FileNode{
					ID: "a", Name: "a", Path: "/a", Directory: true, Loaded: true, Expanded: false,
					Children: []*filetree.FileNode{childB},
				}
				fileC := &filetree.FileNode{ID: "c", Name: "c.go", Path: "/c.go"}
				fileD := &filetree.FileNode{ID: "d", Name: "d.go", Path: "/d.go"}
				st := filetree.State{
					Ref:   fileTestRef(),
					Nodes: []*filetree.FileNode{dirA, fileC, fileD},
				}
				st.SetCompact(false)

				var requests []filetree.FileTreeActionRequest
				h := testkit.New(t, func() {
					filetree.FileTree(&st, filetree.Options{
						Label:      prop.Str("Files"),
						Height:     240,
						HideHeader: entry == "embedded",
						Multiple:   true,
						OnAction: func(q filetree.FileTreeActionRequest) {
							requests = append(requests, q)
						},
					})
				}, testkit.WithSize(460, 420), testkit.WithReduceMotion(true))
				h.SetLocale("en")
				h.Frame()

				// Select dir A, then Cmd/Ctrl+select file C so cursor is C and chosen is [A, C].
				clickControl(t, h, "a")
				clickWith(t, h, ui.Cmd, "c.go")
				if sel := st.Selection(); len(sel) != 2 || sel[0].ID != "a" || sel[1].ID != "c" {
					t.Fatalf("unexpected initial selection: %+v", sel)
				}

				switch entry {
				case "toolbar":
					clickControl(t, h, "File actions")
				case "row":
					target := "c.go"
					if mutation == "outside-selection" {
						target = "d.go"
					}
					if err := h.RightClick(target); err != nil {
						t.Fatal(err)
					}
				case "embedded":
					h.Key(ui.Shift, ui.KeyF10)
				}
				h.Frame()
				if !h.HasText("Delete…") {
					t.Fatal("actions menu did not open")
				}

				switch mutation {
				case "compact-remap":
					st.SetCompact(true)
				case "selection-shrink":
					st.SetSelected("d")
				case "member-readonly":
					dirA.ReadOnly = true
					st.Invalidate()
				case "member-removed":
					st.Replace([]*filetree.FileNode{fileC, fileD})
				}
				h.Frame()

				if mutation == "member-readonly" || mutation == "member-removed" {
					del, ok := h.AccessByRole(ui.RoleMenuItem, "Delete…")
					if !ok {
						t.Fatal("missing Delete menu item")
					}
					if !del.Disabled {
						t.Fatalf("expected Delete to be disabled after %s", mutation)
					}
					h.ClickAt(del.Bounds.Center())
					h.Frame()
					if len(requests) != 0 {
						t.Fatalf("revoked multi-delete still fired request: %+v", requests)
					}
					return
				}

				del, ok := h.AccessByRole(ui.RoleMenuItem, "Delete…")
				if !ok {
					t.Fatal("missing Delete menu item")
				}
				h.ClickAt(del.Bounds.Center())
				h.Frame()
				if len(requests) != 1 {
					t.Fatalf("expected 1 delete request after %s, got %+v", mutation, requests)
				}
				q := requests[0]
				if mutation == "outside-selection" {
					if q.Action != filetree.FileTreeDelete || q.Target.ID != "d" || len(q.Items) != 1 || q.Items[0] != q.Target {
						t.Fatalf("delete outside selection = %+v", q)
					}
					return
				}
				if q.Action != filetree.FileTreeDelete || q.Target.ID != "c" ||
					len(q.Items) != 2 || q.Items[0].ID != "a" || q.Items[1].ID != "c" {
					t.Fatalf("multi-delete mutated targets after %s: target=%+v items=%+v", mutation, q.Target, q.Items)
				}
			})
		}
	}
}

func TestEmbeddedFallbackMenuValidatesFrozenTargetOnClose(t *testing.T) {
	for _, tc := range []struct {
		name      string
		action    string
		mutate    func(st *filetree.State)
		wantDel   bool
		wantOpen  bool
		wantDisab bool
	}{
		{
			name:   "reselect-readonly",
			action: "Delete…",
			mutate: func(st *filetree.State) {
				st.SetSelected("two")
			},
			wantDel: true,
		},
		{
			name:   "query-clears-cursor",
			action: "Delete…",
			mutate: func(st *filetree.State) {
				st.SetQuery("nonexistent-pattern")
			},
			wantDel: true,
		},
		{
			name:   "reselect-directory-open-in-tab",
			action: "Open in tab",
			mutate: func(st *filetree.State) {
				st.SetSelected("docs")
			},
			wantOpen: true,
		},
		{
			name:   "original-target-revoked-readonly",
			action: "Delete…",
			mutate: func(st *filetree.State) {
				st.Nodes[0].Children[0].ReadOnly = true
				st.Invalidate()
			},
			wantDisab: true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			st := outlineTestTree()
			st.Nodes[0].Children[1].ReadOnly = true // two.go is read-only
			var requests []filetree.FileTreeActionRequest
			var opened []filetree.Item
			h := testkit.New(t, func() {
				filetree.FileTree(&st, filetree.Options{
					Label:       prop.Str("Files"),
					Height:      240,
					HideHeader:  true,
					Multiple:    true,
					OnAction:    func(q filetree.FileTreeActionRequest) { requests = append(requests, q) },
					OnOpenInTab: func(item filetree.Item) { opened = append(opened, item) },
				})
			}, testkit.WithSize(460, 320), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.Frame()

			clickControl(t, h, "one.go")
			clickWith(t, h, ui.Cmd, "one.go")
			if st.Selected != "one" || len(st.Selection()) != 0 || h.HasText(tc.action) {
				t.Fatalf("expected unchosen cursor on one without menu: sel=%q chosen=%v", st.Selected, st.Selection())
			}

			h.Key(ui.Shift, ui.KeyF10)
			h.Frame()
			if !h.HasText(tc.action) {
				t.Fatalf("fallback menu missing %q", tc.action)
			}

			tc.mutate(&st)
			h.Frame()

			// The fixed title leaves the last command below the viewport.
			if tc.action == "Delete…" {
				first := h.MustAccessByRole(ui.RoleMenuItem, "Open in tab")
				h.Scroll(first.Bounds.Center(), 0, 320)
				h.Frame()
			}
			item := h.MustAccessByRole(ui.RoleMenuItem, tc.action)
			if item.Offscreen || item.Bounds != item.UnclippedBounds {
				t.Fatalf("fallback command %q not fully visible: %v", tc.action, item.Bounds)
			}
			if tc.wantDisab {
				if !item.Disabled {
					t.Fatalf("expected %q to become disabled", tc.action)
				}
				h.ClickAt(item.Bounds.Center())
				h.Frame()
				if len(requests) != 0 || len(opened) != 0 {
					t.Fatalf("disabled item still fired: req=%+v open=%+v", requests, opened)
				}
				return
			}
			if item.Disabled {
				t.Fatalf("expected %q to stay enabled for frozen target", tc.action)
			}
			h.ClickAt(item.Bounds.Center())
			h.Frame()

			if h.HasText(tc.action) {
				t.Fatalf("fallback menu stayed open after %q", tc.action)
			}
			if tc.wantDel {
				if len(requests) != 1 || requests[0].Action != filetree.FileTreeDelete || requests[0].Target.ID != "one" {
					t.Fatalf("expected delete of frozen target one, got %+v", requests)
				}
			}
			if tc.wantOpen {
				if len(opened) != 1 || opened[0].ID != "one" {
					t.Fatalf("expected OpenInTab of frozen target one, got %+v", opened)
				}
			}
		})
	}
}

func TestLeafRowArrowGutterSelectsRowAndOmitsUnnamedAccessNode(t *testing.T) {
	for _, rtl := range []bool{false, true} {
		name := "ltr"
		if rtl {
			name = "rtl"
		}
		t.Run(name, func(t *testing.T) {
			st := outlineTestTree()
			// one.go is a file leaf; docs is a loaded empty directory leaf.
			h := testkit.New(t, func() {
				dir := ui.LeftToRight
				if rtl {
					dir = ui.RightToLeft
				}
				ui.Column().Direction(dir).Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
					filetree.FileTree(&st, filetree.Options{
						Label:      prop.Str("Files"),
						HideHeader: true,
						Height:     220,
					})
				})
			}, testkit.WithSize(400, 260), testkit.WithReduceMotion(true))
			h.Frame()

			for _, target := range []struct {
				label string
				id    string
				depth float32
			}{
				{label: "one.go", id: "one", depth: 1},
				{label: "docs", id: "docs", depth: 0},
			} {
				row := h.MustAccessByRole(ui.RoleTreeItem, target.label)
				indent := 6 + 16*target.depth
				gutterX := row.Bounds.X + indent + 9
				if rtl {
					gutterX = row.Bounds.X + row.Bounds.W - indent - 9
				}
				h.ClickAt(ui.Point{X: gutterX, Y: row.Bounds.Center().Y})
				h.Frame()
				if st.Selected != target.id {
					t.Fatalf("clicking leaf arrow gutter on %s did not select row: got %q, want %q", target.label, st.Selected, target.id)
				}

				for _, n := range h.AccessAll() {
					if n.ParentID == row.ID && n.Name == "" {
						t.Fatalf("leaf row %s exposed unnamed child access node: %+v", target.label, n)
					}
				}
			}
		})
	}
}

func TestTrailingDoesNotReceiveZeroItemOnRefSwap(t *testing.T) {
	st := filetree.State{
		Ref:   filetree.FileRef{Root: "/a"},
		Nodes: []*filetree.FileNode{{ID: "only-a", Name: "a.go", Path: "/a.go"}},
	}
	var seen []filetree.Item
	h := testkit.New(t, func() {
		filetree.FileTree(&st, filetree.Options{
			HideHeader: true,
			Height:     180,
			Trailing: func(item filetree.Item) {
				seen = append(seen, item)
				ui.Text(item.ID)
			},
		})
	}, testkit.WithSize(400, 220), testkit.WithReduceMotion(true))
	h.Frame()

	st.Ref.Root = "/b"
	st.Replace([]*filetree.FileNode{{ID: "only-b", Name: "b.go", Path: "/b.go"}})
	h.Frame()

	sawB := false
	for _, it := range seen {
		if it == (filetree.Item{}) {
			t.Fatalf("Trailing received zero Item on Ref swap: seen=%+v", seen)
		}
		if it.ID == "only-b" {
			sawB = true
		}
	}
	if !sawB {
		t.Fatalf("Trailing never mounted replacement item only-b: seen=%+v", seen)
	}
}

func TestFinishedRevealSweepDoesNotReplayOnRemount(t *testing.T) {
	nodes := make([]*filetree.FileNode, 40)
	for i := range nodes {
		name := fmt.Sprintf("doc-%02d.md", i)
		nodes[i] = &filetree.FileNode{ID: name, Name: name, Path: "/" + name}
	}
	st := filetree.State{Ref: fileTestRef(), Nodes: nodes}
	ver := ui.NewSignal(0)
	h := testkit.New(t, func() {
		ui.DynamicOn(ver.Get, func(_ int) {
			filetree.FileTree(&st, filetree.Options{
				Label:      prop.Str("Files"),
				HideHeader: true,
				Height:     160,
			})
		})
	}, testkit.WithSize(360, 220))
	h.Frame()

	st.Locate(st.Item(nodes[39]), true)
	h.Frame()
	h.Advance(600 * time.Millisecond)
	h.Frame()
	if h.Timers() != 0 {
		t.Fatalf("expected completed reveal sweep to leave 0 timers, got %d", h.Timers())
	}

	// Scroll back to top so doc-00.md is visible and doc-39.md is offscreen,
	// and let the scrollbar fade timer settle before remounting.
	tree := h.MustAccessByRole(ui.RoleTree, "Files")
	h.Scroll(tree.Bounds.Center(), 0, -2000)
	h.Advance(time.Second)
	h.Frame()
	top := h.MustAccessByRole(ui.RoleTreeItem, "doc-00.md")
	if top.Offscreen || top.Bounds.Empty() {
		t.Fatalf("failed to scroll back to top before remount: %+v", top)
	}
	if h.Timers() != 0 {
		t.Fatalf("expected settled scrollbar before remount, got timers=%d", h.Timers())
	}

	// Remount in place: viewport must stay at top and finished sweep must not replay.
	ver.Set(1)
	h.SettleFrames(2)

	topAfter, ok := h.AccessByRole(ui.RoleTreeItem, "doc-00.md")
	if !ok || topAfter.Offscreen || topAfter.Bounds.Empty() {
		t.Fatalf("remount jumped away from top viewport after finished sweep: %+v (ok=%t)", topAfter, ok)
	}
	if h.Timers() != 0 {
		t.Fatalf("finished reveal sweep replayed on remount: timers=%d", h.Timers())
	}
}

func TestStaleRefMutationRollsBackTreeExpansion(t *testing.T) {
	st := outlineTestTree()
	st.Nodes[0].Expanded = false
	h := testkit.New(t, func() {
		filetree.FileTree(&st, filetree.Options{
			Label:       prop.Str("Files"),
			HideHeader:  true,
			Height:      220,
			FolderClick: filetree.FileTreeFolderClickSelectOnly,
		})
	}, testkit.WithSize(400, 260), testkit.WithReduceMotion(true))
	h.Frame()

	clickControl(t, h, "src")
	if st.Nodes[0].Expanded {
		t.Fatal("setup expected collapsed src")
	}

	// Mutate Ref without calling Replace, then try to expand via keyboard.
	st.Ref.Root = "/other"
	h.Key(0, ui.KeyRight)
	h.Frame()

	if st.Nodes[0].Expanded {
		t.Fatal("stale Ref allowed keyboard expansion to mutate FileNode.Expanded")
	}
	if h.HasText("one.go") {
		t.Fatal("stale Ref left tree visually expanded without rollback")
	}
}

func TestStateEditWhileAlreadyUnavailableDoesNotSurfaceOnReturn(t *testing.T) {
	for _, mode := range []string{"disabled", "late-disabled", "window", "hidden", "clipped", "initially-hidden"} {
		for _, action := range []filetree.FileTreeAction{filetree.FileTreeRename, filetree.FileTreeNewFile} {
			t.Run(mode+"/"+string(action), func(t *testing.T) {
				st := outlineTestTree()
				routeMode := mode
				startHidden := false
				if mode == "initially-hidden" {
					routeMode = "hidden"
					startHidden = true
				}
				route := newTreeRoute(routeMode, startHidden)
				outside := ui.NewSignal("")
				h := testkit.New(t, func() {
					route.build(func() {
						filetree.FileTree(&st, filetree.Options{
							Height:   220,
							OnAction: func(filetree.FileTreeActionRequest) {},
						})
					})
					ui.TextInput(outside).Label("Host field")
				}, testkit.WithSize(500, 420), testkit.WithReduceMotion(true))
				h.SetLocale("en")
				h.Frame()

				clickControl(t, h, "Host field")
				if !startHidden {
					route.set(h, true)
					h.Frame()
				}

				if !st.Edit(st.Item(st.Nodes[0]), action) {
					t.Fatal("State.Edit refused target")
				}
				h.Frame()

				route.set(h, false)
				h.SettleFrames(2)

				if h.HasText("Name") {
					t.Fatalf("draft created while %s appeared upon returning", mode)
				}
				if mode != "window" && !h.Focused("Host field") {
					t.Fatalf("draft created while %s stole focus from Host field", mode)
				}
			})
		}
	}
}

func TestFocusedChildButtonsBlockTreeTypeaheadKeys(t *testing.T) {
	fileA := &filetree.FileNode{ID: "a", Name: "a.go", Path: "/a.go"}
	fileB := &filetree.FileNode{ID: "b", Name: "b.go", Path: "/b.go"}
	file1 := &filetree.FileNode{ID: "1", Name: "1.go", Path: "/1.go"}
	errDir := &filetree.FileNode{ID: "err", Name: "errdir", Path: "/errdir", Directory: true, Loaded: false, Error: "load failed"}
	st := filetree.State{
		Ref:      fileTestRef(),
		Selected: "a",
		Nodes:    []*filetree.FileNode{fileA, fileB, file1, errDir},
	}
	activations := 0
	note := ui.NewSignal("")
	h := testkit.New(t, func() {
		filetree.FileTree(&st, filetree.Options{
			Label:         prop.Str("Files"),
			HideHeader:    true,
			Height:        240,
			TrailingWidth: 110,
			Read:          func(filetree.FileTreeRead) {},
			OnActivate:    func(filetree.Item, bool) { activations++ },
			Trailing: func(item filetree.Item) {
				switch item.ID {
				case "a":
					ui.Button("Action a").OnClick(func() {})
				case "b":
					ui.TextInput(note).Label("Note b")
				}
			},
		})
	}, testkit.WithSize(460, 280), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()

	for _, btnLabel := range []string{"Action a", "Retry"} {
		t.Run(btnLabel, func(t *testing.T) {
			st.SetSelected("a")
			h.Frame()
			activations = 0
			if err := h.Focus(btnLabel); err != nil {
				t.Fatalf("focus %s: %v", btnLabel, err)
			}
			for _, tc := range []struct {
				mods ui.Modifiers
				key  ui.Key
			}{
				{0, ui.KeyB},
				{ui.Shift, ui.KeyB},
				{0, ui.Key1},
			} {
				h.Key(tc.mods, tc.key)
				if st.Selected != "a" || activations != 0 {
					t.Fatalf("key (%v,%v) on focused %s leaked to tree typeahead: selected=%q act=%d",
						tc.mods, tc.key, btnLabel, st.Selected, activations)
				}
			}
		})
	}

	// TextInput inside Trailing must still receive letters and digits normally.
	st.SetSelected("a")
	h.Frame()
	activations = 0
	clickControl(t, h, "Note b")
	h.Type("b1")
	if note.Peek() != "b1" || st.Selected != "a" || activations != 0 {
		t.Fatalf("Trailing TextInput broken: note=%q selected=%q act=%d", note.Peek(), st.Selected, activations)
	}
}

func TestSearchCompositionEscapeDoesNotCancelNameDraft(t *testing.T) {
	st := outlineTestTree()
	armCompose := false
	delivered := false
	var h *testkit.Harness
	h = testkit.New(t, func() {
		filetree.FileTree(&st, filetree.Options{
			Label:    prop.Str("Files"),
			Search:   true,
			Height:   260,
			OnAction: func(filetree.FileTreeActionRequest) {},
		})
		ui.Current().Root().ObserveInput(func(ev ui.InputEvent) {
			if armCompose && ev.Kind == ui.InputKeyDown && ev.Key == ui.KeyEscape {
				armCompose = false
				delivered = true
				h.Compose("ni", 2)
			}
		})
	}, testkit.WithSize(460, 320), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()

	clickControl(t, h, "one.go")
	h.Key(0, ui.KeyF2)
	h.Frame()
	if !h.HasText("Name") {
		t.Fatal("rename draft did not open")
	}

	clickControl(t, h, "Search loaded names or paths")
	if !h.Focused("Search loaded names or paths") {
		t.Fatal("search input did not take focus")
	}

	armCompose = true
	h.Key(0, ui.KeyEscape)
	h.Frame()
	if !delivered {
		t.Fatal("Escape composition probe did not fire")
	}
	if !h.HasText("Name") {
		t.Fatal("Escape during SearchInput IME composition cancelled active rename draft")
	}

	// Commit composition, clear search text, then Escape cancels draft as expected.
	h.Type("a")
	h.Key(0, ui.KeyEscape)
	h.Frame()
	h.Key(0, ui.KeyEscape)
	h.Frame()
	if h.HasText("Name") {
		t.Fatal("Escape on non-composing empty SearchInput did not cancel rename draft")
	}
}

func TestRevealSweepSuppressedWhileInactiveOffscreenOrCompacted(t *testing.T) {
	t.Run("window-inactive", func(t *testing.T) {
		st := outlineTestTree()
		h := testkit.New(t, func() {
			filetree.FileTree(&st, filetree.Options{Label: prop.Str("Files"), HideHeader: true, Height: 220})
		}, testkit.WithSize(360, 260))
		h.Frame()

		h.SetWindowActive(false)
		h.Frame()
		st.Locate(st.Item(st.Nodes[0].Children[0]), true)
		h.Frame()
		h.SetWindowActive(true)
		h.Frame()
		if h.Timers() != 0 {
			t.Fatalf("Locate while window inactive armed sweep that fired on reactivation: timers=%d", h.Timers())
		}
	})

	t.Run("hidden", func(t *testing.T) {
		st := outlineTestTree()
		route := newTreeRoute("hidden", false)
		h := testkit.New(t, func() {
			route.build(func() {
				filetree.FileTree(&st, filetree.Options{Label: prop.Str("Files"), HideHeader: true, Height: 220})
			})
		}, testkit.WithSize(360, 260))
		h.Frame()

		route.set(h, true)
		h.Frame()
		st.Locate(st.Item(st.Nodes[0].Children[0]), true)
		h.Frame()
		route.set(h, false)
		h.Frame()
		if h.Timers() != 0 {
			t.Fatalf("Locate while hidden armed sweep that fired on return: timers=%d", h.Timers())
		}
	})

	t.Run("compact-merge-clears-sweep", func(t *testing.T) {
		childB := &filetree.FileNode{ID: "b", Name: "b", Path: "/a/b", Directory: true, Loaded: true, Expanded: false}
		dirA := &filetree.FileNode{ID: "a", Name: "a", Path: "/a", Directory: true, Loaded: true, Expanded: true, Children: []*filetree.FileNode{childB}}
		st := filetree.State{Ref: fileTestRef(), Nodes: []*filetree.FileNode{dirA}}
		st.SetCompact(false)
		h := testkit.New(t, func() {
			filetree.FileTree(&st, filetree.Options{Label: prop.Str("Files"), HideHeader: true, Height: 220})
		}, testkit.WithSize(360, 260))
		h.Frame()

		st.Locate(st.Item(dirA), true)
		h.Frame()
		if h.Timers() == 0 {
			t.Fatal("setup expected active reveal sweep timer on dirA")
		}
		st.SetCompact(true)
		h.Frame()
		if h.Timers() != 0 {
			t.Fatalf("compacting dirA into a / b did not stop stale reveal sweep timer: timers=%d", h.Timers())
		}
		// Un-compacting back to dirA must not replay the stale sweep either.
		st.SetCompact(false)
		h.Frame()
		if h.Timers() != 0 {
			t.Fatalf("un-compacting after compact merge replayed stale reveal sweep: timers=%d", h.Timers())
		}
	})
}

func TestDisclosureArrowCanceledRecursivePressResetsModifiers(t *testing.T) {
	leaf := &filetree.FileNode{ID: "leaf", Name: "leaf.go", Path: "/src/sub/leaf.go"}
	sub := &filetree.FileNode{ID: "sub", Name: "sub", Path: "/src/sub", Directory: true, Loaded: true, Expanded: false, Children: []*filetree.FileNode{leaf}}
	src := &filetree.FileNode{ID: "src", Name: "src", Path: "/src", Directory: true, Loaded: true, Expanded: false, Children: []*filetree.FileNode{sub}}
	st := filetree.State{Ref: fileTestRef(), Nodes: []*filetree.FileNode{src}}
	h := testkit.New(t, func() {
		filetree.FileTree(&st, filetree.Options{Label: prop.Str("Files"), HideHeader: true, Height: 220})
	}, testkit.WithSize(360, 260), testkit.WithReduceMotion(true))
	h.Frame()

	allMod := ui.Shift
	if runtime.GOOS == "darwin" {
		allMod = ui.Alt
	}
	srcRow := h.MustAccessByRole(ui.RoleTreeItem, "src")
	arrowPt := ui.Point{X: srcRow.Bounds.X + 6 + 9, Y: srcRow.Bounds.Center().Y}

	// Press with recursive modifier, drag off arrow and release (canceled click).
	h.Press(arrowPt, allMod)
	h.MoveTo(ui.Point{X: srcRow.Bounds.X + 200, Y: srcRow.Bounds.Y + 120})
	h.Release(ui.Point{X: srcRow.Bounds.X + 200, Y: srcRow.Bounds.Y + 120})
	if src.Expanded || sub.Expanded {
		t.Fatalf("canceled arrow press toggled expansion: src=%t sub=%t", src.Expanded, sub.Expanded)
	}

	// Subsequent plain arrow click must expand only src, not sub.
	h.ClickAt(arrowPt)
	h.Frame()
	if !src.Expanded || sub.Expanded {
		t.Fatalf("plain arrow click after canceled recursive press: src=%t sub=%t", src.Expanded, sub.Expanded)
	}
}

func TestDisclosureArrowModifiersAndCrossGestureRelease(t *testing.T) {
	allMod := ui.Shift
	if runtime.GOOS == "darwin" {
		allMod = ui.Alt
	}

	t.Run("release-modifier-before-mouseup-still-recurses", func(t *testing.T) {
		leaf := &filetree.FileNode{ID: "leaf", Name: "leaf.go", Path: "/src/sub/leaf.go"}
		sub := &filetree.FileNode{ID: "sub", Name: "sub", Path: "/src/sub", Directory: true, Loaded: true, Expanded: false, Children: []*filetree.FileNode{leaf}}
		src := &filetree.FileNode{ID: "src", Name: "src", Path: "/src", Directory: true, Loaded: true, Expanded: false, Children: []*filetree.FileNode{sub}}
		st := filetree.State{Ref: fileTestRef(), Nodes: []*filetree.FileNode{src}}
		h := testkit.New(t, func() {
			filetree.FileTree(&st, filetree.Options{Label: prop.Str("Files"), HideHeader: true, Height: 220})
		}, testkit.WithSize(360, 260), testkit.WithReduceMotion(true))
		h.Frame()

		srcRow := h.MustAccessByRole(ui.RoleTreeItem, "src")
		arrowPt := ui.Point{X: srcRow.Bounds.X + 6 + 9, Y: srcRow.Bounds.Center().Y}

		h.HoldModifiers(allMod)
		h.PressButton(arrowPt, 0, 1)
		h.HoldModifiers(0)
		h.ReleaseButton(arrowPt, 0)
		h.Frame()
		if !src.Expanded || !sub.Expanded {
			t.Fatalf("releasing modifier before mouseup lost recursive expand: src=%t sub=%t", src.Expanded, sub.Expanded)
		}
	})

	t.Run("cross-gesture-release-over-arrow", func(t *testing.T) {
		leaf := &filetree.FileNode{ID: "leaf", Name: "leaf.go", Path: "/src/sub/leaf.go"}
		sub := &filetree.FileNode{ID: "sub", Name: "sub", Path: "/src/sub", Directory: true, Loaded: true, Expanded: false, Children: []*filetree.FileNode{leaf}}
		src := &filetree.FileNode{ID: "src", Name: "src", Path: "/src", Directory: true, Loaded: true, Expanded: false, Children: []*filetree.FileNode{sub}}
		other := &filetree.FileNode{ID: "other", Name: "other.go", Path: "/other.go"}
		st := filetree.State{Ref: fileTestRef(), Nodes: []*filetree.FileNode{src, other}}
		h := testkit.New(t, func() {
			filetree.FileTree(&st, filetree.Options{Label: prop.Str("Files"), HideHeader: true, Height: 220})
		}, testkit.WithSize(360, 260), testkit.WithReduceMotion(true))
		h.Frame()

		srcRow := h.MustAccessByRole(ui.RoleTreeItem, "src")
		otherRow := h.MustAccessByRole(ui.RoleTreeItem, "other.go")
		arrowPt := ui.Point{X: srcRow.Bounds.X + 6 + 9, Y: srcRow.Bounds.Center().Y}
		otherPt := ui.Point{X: otherRow.Bounds.X + 44, Y: otherRow.Bounds.Center().Y}

		// Gesture 1: modifier press on arrow, drag off and release on other row.
		h.Press(arrowPt, allMod)
		h.MoveTo(otherPt)
		h.Release(otherPt)
		// Gesture 2: plain press on other row, drag onto arrow and release on arrow.
		h.Press(otherPt, 0)
		h.MoveTo(arrowPt)
		h.Release(arrowPt)
		if src.Expanded || sub.Expanded {
			t.Fatalf("cross-gesture release expanded directory: src=%t sub=%t", src.Expanded, sub.Expanded)
		}

		// Plain arrow click afterwards still expands only src.
		h.ClickAt(arrowPt)
		h.Frame()
		if !src.Expanded || sub.Expanded {
			t.Fatalf("plain arrow click after cross-gesture release: src=%t sub=%t", src.Expanded, sub.Expanded)
		}
	})
}

func TestMenuCreateActionsFreezeTargetDirectory(t *testing.T) {
	for _, entry := range []string{"toolbar", "row", "embedded", "embedded-fallback"} {
		for _, tc := range []struct {
			name      string
			menuLabel string
			action    filetree.FileTreeAction
		}{
			{name: "new-file", menuLabel: "New file", action: filetree.FileTreeNewFile},
			{name: "new-folder", menuLabel: "New folder", action: filetree.FileTreeNewDirectory},
		} {
			for _, mutation := range []string{"parent-id-replaced", "dir-becomes-file", "cursor-changed", "parent-readonly"} {
				t.Run(entry+"/"+tc.name+"/"+mutation, func(t *testing.T) {
					fileF := &filetree.FileNode{ID: "f", Name: "f.go", Path: "/work/f.go"}
					dirA := &filetree.FileNode{
						ID: "dir-a", Name: "work", Path: "/work", Directory: true, Loaded: true, Expanded: true,
						Children: []*filetree.FileNode{fileF},
					}
					emptyDir := &filetree.FileNode{
						ID: "empty-dir", Name: "empty", Path: "/root/empty", Directory: true, Loaded: true, Expanded: false,
					}
					fileG := &filetree.FileNode{ID: "g", Name: "g.go", Path: "/other/g.go"}
					dirB := &filetree.FileNode{
						ID: "dir-b", Name: "other", Path: "/other", Directory: true, Loaded: true, Expanded: true,
						Children: []*filetree.FileNode{fileG},
					}
					root := &filetree.FileNode{
						ID: "root", Name: "root", Path: "/root", Directory: true, Loaded: true, Expanded: true,
						Children: []*filetree.FileNode{dirA, emptyDir, dirB},
					}
					st := filetree.State{
						Ref:   fileTestRef(),
						Nodes: []*filetree.FileNode{root},
					}

					var requests []filetree.FileTreeActionRequest
					h := testkit.New(t, func() {
						filetree.FileTree(&st, filetree.Options{
							Label:       prop.Str("Files"),
							Height:      260,
							HideHeader:  entry == "embedded" || entry == "embedded-fallback",
							Multiple:    entry == "embedded-fallback",
							FolderClick: filetree.FileTreeFolderClickSelectOnly,
							OnAction: func(q filetree.FileTreeActionRequest) {
								requests = append(requests, q)
							},
						})
					}, testkit.WithSize(460, 420), testkit.WithReduceMotion(true))
					h.SetLocale("en")
					h.Frame()

					openTargetLabel := "f.go"
					if mutation == "dir-becomes-file" {
						openTargetLabel = "empty"
					}
					clickControl(t, h, openTargetLabel)
					if entry == "embedded-fallback" {
						clickWith(t, h, ui.Cmd, openTargetLabel)
						if len(st.Selection()) != 0 || h.HasText(tc.menuLabel) {
							t.Fatalf("embedded-fallback setup did not clear selection cleanly: sel=%v hasMenu=%t",
								st.Selection(), h.HasText(tc.menuLabel))
						}
					}

					switch entry {
					case "toolbar":
						clickControl(t, h, "File actions")
					case "row":
						if err := h.RightClick(openTargetLabel); err != nil {
							t.Fatal(err)
						}
					case "embedded", "embedded-fallback":
						h.Key(ui.Shift, ui.KeyF10)
					}
					h.Frame()
					if !h.HasText(tc.menuLabel) {
						t.Fatalf("menu missing %q", tc.menuLabel)
					}

					switch mutation {
					case "parent-id-replaced":
						// Keep F's Ref, ID, and Path identical, but replace parent dir ID dir-a -> dir-a-v2.
						newF := &filetree.FileNode{ID: "f", Name: "f.go", Path: "/work/f.go"}
						newParent := &filetree.FileNode{
							ID: "dir-a-v2", Name: "work", Path: "/work", Directory: true, Loaded: true, Expanded: true,
							Children: []*filetree.FileNode{newF},
						}
						newRoot := &filetree.FileNode{
							ID: "root", Name: "root", Path: "/root", Directory: true, Loaded: true, Expanded: true,
							Children: []*filetree.FileNode{newParent, emptyDir, dirB},
						}
						st.Replace([]*filetree.FileNode{newRoot})
					case "dir-becomes-file":
						// Loaded empty dir turns into a file in place without changing HasChildren;
						// create target must not jump to root.
						emptyDir.Directory = false
						st.Invalidate()
					case "cursor-changed":
						st.SetSelected("g")
					case "parent-readonly":
						dirA.ReadOnly = true
						st.Invalidate()
					}
					h.Frame()

					item, ok := h.AccessByRole(ui.RoleMenuItem, tc.menuLabel)
					if !ok {
						t.Fatalf("menu lost %q after %s", tc.menuLabel, mutation)
					}

					if mutation != "cursor-changed" {
						if !item.Disabled {
							t.Fatalf("expected %q to be disabled after %s", tc.menuLabel, mutation)
						}
						h.ClickAt(item.Bounds.Center())
						h.Frame()
						if h.HasText("Name") || len(requests) != 0 {
							t.Fatalf("%s opened editor or fired request after %s: hasName=%t req=%+v",
								tc.menuLabel, mutation, h.HasText("Name"), requests)
						}
						return
					}

					if item.Disabled {
						t.Fatalf("expected %q to stay enabled after cursor change", tc.menuLabel)
					}
					h.ClickAt(item.Bounds.Center())
					h.Frame()
					if !h.Focused("Name") {
						t.Fatalf("%s did not focus Name editor", tc.menuLabel)
					}
					h.Type("created.go")
					h.Key(0, ui.KeyEnter)
					h.Frame()
					if len(requests) != 1 || requests[0].Action != tc.action || requests[0].Target.ID != "dir-a" {
						t.Fatalf("create action targeted wrong directory after cursor change: %+v", requests)
					}
				})
			}
		}
	}
}

func TestRecursiveExpandSyncsOpenCompactChainWithoutProjectedChildren(t *testing.T) {
	allMod := ui.Shift
	if runtime.GOOS == "darwin" {
		allMod = ui.Alt
	}

	run := func(t *testing.T, recursive bool) (bExpanded bool, emptyExpanded bool, closedChainExpanded bool, subDirs []string, sawHidden bool) {
		t.Helper()
		hidden := &filetree.FileNode{ID: "hid", Name: "hidden.tmp", Path: "/root/a/b/hidden.tmp", Ignored: true}
		dirB := &filetree.FileNode{
			ID: "b", Name: "b", Path: "/root/a/b", Directory: true, Loaded: true, Expanded: false,
			Children: []*filetree.FileNode{hidden},
		}
		dirA := &filetree.FileNode{
			ID: "a", Name: "a", Path: "/root/a", Directory: true, Loaded: true, Expanded: true,
			Children: []*filetree.FileNode{dirB},
		}
		closedHidden := &filetree.FileNode{ID: "chid", Name: "c_hidden.tmp", Path: "/root/c/d/c_hidden.tmp", Ignored: true}
		dirD := &filetree.FileNode{
			ID: "d", Name: "d", Path: "/root/c/d", Directory: true, Loaded: true, Expanded: false,
			Children: []*filetree.FileNode{closedHidden},
		}
		dirC := &filetree.FileNode{
			ID: "c", Name: "c", Path: "/root/c", Directory: true, Loaded: true, Expanded: false,
			Children: []*filetree.FileNode{dirD},
		}
		emptyDir := &filetree.FileNode{
			ID: "empty", Name: "empty", Path: "/root/empty", Directory: true, Loaded: true, Expanded: false,
		}
		keep := &filetree.FileNode{ID: "keep", Name: "keep.go", Path: "/root/keep.go"}
		root := &filetree.FileNode{
			ID: "root", Name: "root", Path: "/root", Directory: true, Loaded: true, Expanded: false,
			Children: []*filetree.FileNode{keep, dirA, dirC, emptyDir},
		}
		st := filetree.State{Ref: fileTestRef(), Nodes: []*filetree.FileNode{root}}
		st.SetCompact(true)
		st.SetHideIgnored(true)

		h := testkit.New(t, func() {
			filetree.FileTree(&st, filetree.Options{Label: prop.Str("Files"), HideHeader: true, Height: 260})
		}, testkit.WithSize(400, 300), testkit.WithReduceMotion(true))
		h.Frame()

		rootRow := h.MustAccessByRole(ui.RoleTreeItem, "root")
		arrowPt := ui.Point{X: rootRow.Bounds.X + 6 + 9, Y: rootRow.Bounds.Center().Y}
		if recursive {
			h.Press(arrowPt, allMod)
			h.Release(arrowPt)
		} else {
			h.ClickAt(arrowPt)
		}
		h.Frame()

		bExpanded = dirB.Expanded
		emptyExpanded = emptyDir.Expanded
		closedChainExpanded = dirC.Expanded || dirD.Expanded
		subDirs = st.Subscription(true, true, false, "").Directories

		st.SetCompact(false)
		st.SetHideIgnored(false)
		h.Frame()
		sawHidden = h.HasText("hidden.tmp")
		return
	}

	plainB, plainEmpty, plainClosed, plainSub, plainHidden := run(t, false)
	recB, recEmpty, recClosed, recSub, recHidden := run(t, true)

	if !plainB || !recB {
		t.Fatalf("expected open compact terminal B to sync Expanded=true: plain=%t recursive=%t", plainB, recB)
	}
	if plainEmpty || recEmpty {
		t.Fatalf("empty directory must remain collapsed: plain=%t recursive=%t", plainEmpty, recEmpty)
	}
	if plainClosed || recClosed {
		t.Fatalf("closed compact chain without projected children must remain collapsed: plain=%t recursive=%t", plainClosed, recClosed)
	}
	if fmt.Sprint(plainSub) != fmt.Sprint(recSub) {
		t.Fatalf("Subscription.Directories diverged between plain (%v) and recursive (%v)", plainSub, recSub)
	}
	if !plainHidden || !recHidden {
		t.Fatalf("unhiding ignored files after uncompacting diverged: plain=%t recursive=%t", plainHidden, recHidden)
	}
}

func TestDisclosureArrowTouchScrollAndTap(t *testing.T) {
	makeScrollTree := func() (*filetree.State, *filetree.FileNode) {
		nodes := make([]*filetree.FileNode, 25)
		for i := range nodes {
			id := fmt.Sprintf("dir-%02d", i)
			nodes[i] = &filetree.FileNode{
				ID: id, Name: id, Path: "/" + id, Directory: true, Loaded: true, Expanded: false,
				Children: []*filetree.FileNode{
					{ID: id + "-child", Name: "child.go", Path: "/" + id + "/child.go"},
				},
			}
		}
		return &filetree.State{Ref: fileTestRef(), Nodes: nodes}, nodes[3]
	}

	t.Run("vertical-swipe-scrolls-without-toggling", func(t *testing.T) {
		st, target := makeScrollTree()
		h := testkit.New(t, func() {
			filetree.FileTree(st, filetree.Options{Label: prop.Str("Files"), HideHeader: true, Height: 160})
		}, testkit.WithSize(360, 220), testkit.WithReduceMotion(true))
		h.Frame()

		before := h.MustAccessByRole(ui.RoleTreeItem, target.Name).Bounds
		arrowPt := ui.Point{X: before.X + 6 + 9, Y: before.Center().Y}

		h.FingerDown(arrowPt)
		h.FingerMove(ui.Point{X: arrowPt.X, Y: arrowPt.Y - 24})
		h.FingerMove(ui.Point{X: arrowPt.X, Y: arrowPt.Y - 80})
		h.FingerUp(ui.Point{X: arrowPt.X, Y: arrowPt.Y - 80})
		h.Frame()

		after, ok := h.AccessByRole(ui.RoleTreeItem, target.Name)
		scrolled := !ok || after.Offscreen || after.Bounds.Y < before.Y-10
		if !scrolled {
			t.Fatalf("vertical finger swipe starting on branch arrow did not scroll tree: before=%+v after=%+v (ok=%t)",
				before, after.Bounds, ok)
		}
		if target.Expanded {
			t.Fatal("vertical finger swipe starting on branch arrow toggled directory")
		}
		if st.Selected != "" {
			t.Fatalf("vertical finger swipe starting on branch arrow changed selection to %q", st.Selected)
		}
	})

	t.Run("swipe-past-slop-and-return-to-arrow-does-not-toggle", func(t *testing.T) {
		st, target := makeScrollTree()
		h := testkit.New(t, func() {
			filetree.FileTree(st, filetree.Options{Label: prop.Str("Files"), HideHeader: true, Height: 160})
		}, testkit.WithSize(360, 220), testkit.WithReduceMotion(true))
		h.Frame()

		before := h.MustAccessByRole(ui.RoleTreeItem, target.Name).Bounds
		arrowPt := ui.Point{X: before.X + 6 + 9, Y: before.Center().Y}

		h.FingerDown(arrowPt)
		h.FingerMove(ui.Point{X: arrowPt.X, Y: arrowPt.Y - 24})
		h.FingerMove(ui.Point{X: arrowPt.X, Y: arrowPt.Y - 48})
		h.FingerMove(arrowPt)
		h.FingerUp(arrowPt)
		h.Frame()

		if target.Expanded {
			t.Fatal("returning finger onto branch arrow after passing scroll slop toggled directory")
		}
	})

	t.Run("normal-touch-tap-still-toggles", func(t *testing.T) {
		st, target := makeScrollTree()
		h := testkit.New(t, func() {
			filetree.FileTree(st, filetree.Options{Label: prop.Str("Files"), HideHeader: true, Height: 160})
		}, testkit.WithSize(360, 220), testkit.WithReduceMotion(true))
		h.Frame()

		// Right-click elsewhere first to verify a prior secondary click does not poison touch tap.
		r0 := h.MustAccessByRole(ui.RoleTreeItem, "dir-00").Bounds
		h.PressButton(ui.Point{X: r0.X + 44, Y: r0.Center().Y}, 1, 1)
		h.ReleaseButton(ui.Point{X: r0.X + 44, Y: r0.Center().Y}, 1)
		h.Key(0, ui.KeyEscape)
		h.Frame()

		before := h.MustAccessByRole(ui.RoleTreeItem, target.Name).Bounds
		arrowPt := ui.Point{X: before.X + 6 + 9, Y: before.Center().Y}

		h.FingerDown(arrowPt)
		h.FingerUp(arrowPt)
		h.Frame()

		if !target.Expanded {
			t.Fatal("touch tap on branch arrow did not expand directory")
		}
	})

	t.Run("horizontal-swipe-over-arrow-does-not-toggle", func(t *testing.T) {
		st, target := makeScrollTree()
		h := testkit.New(t, func() {
			filetree.FileTree(st, filetree.Options{Label: prop.Str("Files"), HideHeader: true, Height: 160})
		}, testkit.WithSize(360, 220), testkit.WithReduceMotion(true))
		h.Frame()

		before := h.MustAccessByRole(ui.RoleTreeItem, target.Name).Bounds
		arrowPt := ui.Point{X: before.X + 6 + 9, Y: before.Center().Y}

		h.FingerDown(arrowPt)
		h.FingerMove(ui.Point{X: arrowPt.X + 24, Y: arrowPt.Y})
		h.FingerMove(ui.Point{X: arrowPt.X + 60, Y: arrowPt.Y})
		h.FingerMove(arrowPt)
		h.FingerUp(arrowPt)
		h.Frame()

		if target.Expanded {
			t.Fatal("horizontal finger swipe starting from branch arrow toggled directory")
		}
	})
}

func TestAsyncReadOnlyAndExternalDragFirstResolve(t *testing.T) {
	t.Run("readonly-resolves-true-suspends-draft-and-disables-create", func(t *testing.T) {
		st := outlineTestTree()
		if !st.Edit(st.Item(st.Nodes[0]), filetree.FileTreeRename) {
			t.Fatal("expected pre-mount Edit to prepare draft")
		}
		var readOnlySrc *ui.AsyncSource[bool]
		h := testkit.New(t, func() {
			ro, src := ui.NewAsyncSource[bool]()
			readOnlySrc = src
			filetree.FileTree(&st, filetree.Options{
				Label:    prop.Str("Files"),
				Height:   240,
				ReadOnly: ro.Get,
				OnAction: func(filetree.FileTreeActionRequest) {},
			})
		}, testkit.WithSize(460, 320), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.Frame()

		if !h.HasText("Name") {
			t.Fatal("expected Name editor before ReadOnly async resolves")
		}

		readOnlySrc.Resolve(true)
		h.SettleFrames(2)

		if h.HasText("Name") {
			t.Fatal("first ReadOnly=true async resolution did not discard active draft")
		}
		newFileBtn, ok := h.AccessByRole(ui.RoleButton, "New file")
		if !ok || !newFileBtn.Disabled {
			t.Fatalf("expected New file toolbar button disabled after ReadOnly=true async resolve: ok=%t disabled=%t", ok, newFileBtn.Disabled)
		}
	})

	t.Run("state-replace-while-readonly-pending-applies-when-resolving-false", func(t *testing.T) {
		st := outlineTestTree()
		var readOnlySrc *ui.AsyncSource[bool]
		h := testkit.New(t, func() {
			ro, src := ui.NewAsyncSource[bool]()
			readOnlySrc = src
			filetree.FileTree(&st, filetree.Options{
				Label:    prop.Str("Files"),
				Height:   240,
				ReadOnly: ro.Get,
				OnAction: func(filetree.FileTreeActionRequest) {},
			})
		}, testkit.WithSize(460, 320), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.Frame()

		st.Replace([]*filetree.FileNode{{ID: "fresh", Name: "fresh.go", Path: "/fresh.go"}})
		h.Frame()

		readOnlySrc.Resolve(false)
		h.SettleFrames(2)

		if !h.HasText("fresh.go") {
			t.Fatal("state update queued while ReadOnly async was pending was dropped on first resolve(false)")
		}
	})

	t.Run("drag-over-hover-rechecks-when-readonly-resolves-true", func(t *testing.T) {
		st := outlineTestTree()
		st.Nodes[1].Loaded = false
		st.Nodes[1].Expanded = false
		var readOnlySrc *ui.AsyncSource[bool]
		moves := 0
		h := testkit.New(t, func() {
			ro, src := ui.NewAsyncSource[bool]()
			readOnlySrc = src
			filetree.FileTree(&st, filetree.Options{
				Label:    prop.Str("Files"),
				Height:   240,
				ReadOnly: ro.Get,
				OnAction: func(filetree.FileTreeActionRequest) { moves++ },
			})
		}, testkit.WithSize(460, 320), testkit.WithReduceMotion(true), testkit.WithPreferences(ui.Preferences{AlwaysShowScrollbars: true}))
		h.SetLocale("en")
		h.Frame()

		docsBounds := h.MustAccessByRole(ui.RoleTreeItem, "docs").Bounds
		to := dragFileOver(h, "docs")
		h.Frame()
		beforeTimers := h.Timers()
		if beforeTimers == 0 {
			t.Fatal("expected hover-expand timer while dragging over unloaded docs")
		}
		dragImg := ftCloneRect(h.Image(), docsBounds)

		readOnlySrc.Resolve(true)
		h.SettleFrames(2)
		if h.Timers() >= beforeTimers {
			t.Fatalf("first ReadOnly=true async resolution did not cancel hover-expand timer: before=%d after=%d", beforeTimers, h.Timers())
		}
		afterImg := ftCloneRect(h.Image(), docsBounds)
		if bytes.Equal(dragImg, afterImg) {
			t.Fatal("first ReadOnly=true async resolution did not clear active drop-target highlight")
		}
		h.Advance(time.Second)

		if st.Nodes[1].Expanded {
			t.Fatal("first ReadOnly=true async resolution did not recheck active drag hover and cancel hover-expand")
		}
		h.Release(to)
		h.Frame()
		if moves != 0 {
			t.Fatalf("drop after ReadOnly=true async resolution emitted %d moves", moves)
		}
	})

	t.Run("allow-external-drag-resolves-true-rechecks-and-exports", func(t *testing.T) {
		st := outlineTestTree()
		var extSrc *ui.AsyncSource[bool]
		var target dragTarget
		h := testkit.New(t, func() {
			ext, src := ui.NewAsyncSource[bool]()
			extSrc = src
			filetree.FileTree(&st, filetree.Options{
				Label:             prop.Str("Files"),
				Height:            200,
				AllowExternalDrag: ext.Get,
			})
			target.build()
		}, testkit.WithSize(460, 340), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.Frame()

		// Update snapshot while AllowExternalDrag is pending, then resolve AllowExternalDrag to true.
		st.Replace([]*filetree.FileNode{{ID: "export", Name: "export.go", Path: "/export.go"}})
		h.Frame()
		extSrc.Resolve(true)
		h.SettleFrames(2)

		if !h.HasText("export.go") {
			t.Fatal("snapshot update while AllowExternalDrag async was pending was dropped on first resolve(true)")
		}
		row := h.MustAccessByRole(ui.RoleTreeItem, "export.go").Bounds
		dropBounds := h.MustFind("Drop here")
		from := ui.Point{X: row.X + 44, Y: row.Center().Y}
		to := dropBounds.Center()
		h.Press(from, 0)
		h.MoveTo(ui.Point{X: from.X + 14, Y: from.Y})
		h.MoveTo(to)
		h.Release(to)
		h.Frame()

		if target.drops != 1 {
			t.Fatalf("external drag after AllowExternalDrag async resolve(true) emitted %d drops, want 1", target.drops)
		}
	})

	t.Run("readonly-signal-updates-editor-while-allow-external-drag-pending", func(t *testing.T) {
		st := outlineTestTree()
		if !st.Edit(st.Item(st.Nodes[0]), filetree.FileTreeRename) {
			t.Fatal("expected pre-mount Edit to prepare draft")
		}
		readOnly := ui.NewSignal(false)
		var extSrc *ui.AsyncSource[bool]
		actions := 0
		h := testkit.New(t, func() {
			ext, src := ui.NewAsyncSource[bool]()
			extSrc = src
			filetree.FileTree(&st, filetree.Options{
				Label:             prop.Str("Files"),
				Height:            240,
				ReadOnly:          readOnly.Get,
				AllowExternalDrag: ext.Get,
				OnAction:          func(filetree.FileTreeActionRequest) { actions++ },
			})
		}, testkit.WithSize(460, 320), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.Frame()

		if !h.HasText("Name") {
			t.Fatal("expected Name editor before ReadOnly turns true")
		}

		// Flip ReadOnly to true while AllowExternalDrag is still pending.
		readOnly.Set(true)
		h.SettleFrames(2)

		if h.HasText("Name") {
			t.Fatal("pending AllowExternalDrag blocked ReadOnly=true from discarding active draft")
		}
		newFileBtn, ok := h.AccessByRole(ui.RoleButton, "New file")
		if !ok || !newFileBtn.Disabled {
			t.Fatalf("expected New file button disabled while AllowExternalDrag pending: ok=%t disabled=%t", ok, newFileBtn.Disabled)
		}
		h.Key(0, ui.KeyEnter)
		h.Frame()
		if actions != 0 {
			t.Fatalf("expected 0 OnAction calls after ReadOnly=true, got %d", actions)
		}

		extSrc.Resolve(true)
		h.SettleFrames(2)
		if h.HasText("Name") || actions != 0 {
			t.Fatalf("unexpected draft or action after AllowExternalDrag resolved: hasName=%t actions=%d", h.HasText("Name"), actions)
		}
	})
}

func TestHeaderIconGapFollowsRTL(t *testing.T) {
	measure := func(dir ui.Direction) (header ui.Rect, iconRightEdge int, title ui.Rect) {
		st := outlineTestTree()
		h := testkit.New(t, func() {
			ui.Column().Direction(dir).Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
				filetree.FileTree(&st, filetree.Options{
					Label:  prop.Str("Files"),
					Height: 200,
				})
			})
		}, testkit.WithSize(360, 240), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.Frame()

		title = h.MustFind("Files")
		header = ui.Rect{X: 0, Y: 0, W: 360, H: 36}
		bg := h.Tokens().Peek().Surface.Canvas
		// Inspect the 16x16 icon band inside the header on the leading side.
		band := ui.Rect{X: 1, Y: 6, W: 40, H: 22}
		if dir == ui.RightToLeft {
			band = ui.Rect{X: 360 - 41, Y: 6, W: 40, H: 22}
		}
		painted, ok := h.PaintedBoundsIn(band, bg, 12)
		if !ok {
			t.Fatalf("could not locate painted header folder icon in %v", dir)
		}
		return header, painted.Max.X, title
	}

	_, _, ltrTitle := measure(ui.LeftToRight)
	_, rtlIconMaxX, rtlTitle := measure(ui.RightToLeft)

	// In LTR: border(1) + pad(8) + icon(16) + marginEnd(5) + gap(2) = 32 DIP from left.
	// In RTL: the 5 DIP marginEnd must sit between the icon and title (not between
	// the right padding and the icon), so the icon sits near X = 360 - 1 - 8 = 351
	// and the gap between title.MaxX and icon's left edge is >= 6 DIP (not 2 DIP).
	if rtlIconMaxX < 347 {
		t.Fatalf("RTL header folder icon was pushed inward by physical right margin: iconMaxX=%d (ltrTitle=%+v rtlTitle=%+v)",
			rtlIconMaxX, ltrTitle, rtlTitle)
	}
	// Title right edge in RTL should mirror LTR title left edge within 1 DIP.
	rtlTitleDistFromRight := 360 - (rtlTitle.X + rtlTitle.W)
	if diff := rtlTitleDistFromRight - ltrTitle.X; diff < -1.5 || diff > 1.5 {
		t.Fatalf("RTL title start inset (%v) does not mirror LTR (%v)", rtlTitleDistFromRight, ltrTitle.X)
	}
}
