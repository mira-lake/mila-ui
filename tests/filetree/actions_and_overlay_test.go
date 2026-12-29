package filetree_test

import (
	"bytes"
	"fmt"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/filetree"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestSharedActionsMenuKeepsFrozenTargetAfterSelectionChange(t *testing.T) {
	for _, tc := range []struct {
		name           string
		hideHeader     bool
		multiple       bool
		unchosen       bool
		openByKey      bool
		clearQuery     bool
		clearSelection bool
	}{
		{name: "embedded-selection-change", hideHeader: true, openByKey: true},
		{name: "embedded-unchosen-selection-change", hideHeader: true, multiple: true, unchosen: true, openByKey: true},
		{name: "toolbar-button-selection-change", hideHeader: false, openByKey: false},
		{name: "toolbar-key-selection-change", hideHeader: false, openByKey: true},
		{name: "toolbar-query-clears-cursor", hideHeader: false, openByKey: false, clearQuery: true},
		{name: "toolbar-clear-selection", hideHeader: false, openByKey: false, clearSelection: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			st := outlineTestTree()
			var requests []filetree.FileTreeActionRequest
			h := testkit.New(t, func() {
				filetree.FileTree(&st, filetree.Options{
					Label:      prop.Str("Files"),
					Height:     240,
					HideHeader: tc.hideHeader,
					Multiple:   tc.multiple,
					OnAction: func(q filetree.FileTreeActionRequest) {
						requests = append(requests, q)
					},
				})
			}, testkit.WithSize(460, 320), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.Frame()

			clickControl(t, h, "one.go")
			if tc.unchosen {
				clickWith(t, h, ui.Cmd, "one.go")
				if st.Selected != "one" || len(st.Selection()) != 0 {
					t.Fatalf("expected unchosen cursor on one: selected=%q len=%d", st.Selected, len(st.Selection()))
				}
			}
			if tc.openByKey {
				h.Key(ui.Shift, ui.KeyF10)
			} else {
				clickControl(t, h, "File actions")
			}
			h.Frame()
			if !h.HasText("Delete…") {
				t.Fatal("actions menu did not open")
			}

			switch {
			case tc.clearQuery:
				st.SetQuery("nonexistent-pattern")
			case tc.clearSelection:
				st.SetSelected("")
			default:
				st.SetSelected("two")
			}
			h.Frame()

			clickControl(t, h, "Delete…")
			h.Frame()

			if len(requests) != 1 {
				t.Fatalf("expected 1 delete request, got %+v", requests)
			}
			if requests[0].Action != filetree.FileTreeDelete || requests[0].Target.ID != "one" ||
				len(requests[0].Items) != 1 || requests[0].Items[0].ID != "one" {
				t.Fatalf("shared actions menu acted on wrong target: %+v", requests[0])
			}
		})
	}
}

func TestHoverTrailingHiddenDuringActiveDragAndRecoversAfterReplace(t *testing.T) {
	st := outlineTestTree()
	var target dragTarget
	h := testkit.New(t, func() {
		filetree.FileTree(&st, filetree.Options{
			Label:             prop.Str("Files"),
			Height:            220,
			AllowExternalDrag: prop.True,
			OnAction:          func(filetree.FileTreeActionRequest) {},
			HoverTrailing: func(item filetree.Item) bool {
				if st.IsDirectory(item) {
					return false
				}
				button.IconButton("Quick "+item.ID, icons.Plus(), button.Style{
					Variant: button.Quiet, Size: button.Mini,
				}).Style(s.Width(22), s.Height(22))
				return true
			},
		})
		target.build()
	}, testkit.WithSize(460, 340), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()

	clickControl(t, h, "one.go")
	h.Frame()
	if _, ok := h.Find("Quick one"); !ok {
		t.Fatal("expected HoverTrailing on focused file row before drag")
	}

	// Drag over another file row (dragOverKeySig == "") and over external target.
	from := h.MustFind("one.go").Center()
	twoPt := h.MustFind("two.go").Center()
	dropPt := h.MustFind("Drop here").Center()
	h.Press(from, 0)
	h.MoveTo(ui.Point{X: from.X + 14, Y: from.Y})
	h.MoveTo(twoPt)
	h.Frame()
	if _, ok := h.Find("Quick one"); ok {
		t.Fatal("HoverTrailing remained visible on dragged row while dragging over file row")
	}
	if _, ok := h.Find("Quick two"); ok {
		t.Fatal("HoverTrailing remained visible on hovered file row during active drag")
	}

	h.MoveTo(dropPt)
	h.Frame()
	if _, ok := h.Find("Quick one"); ok {
		t.Fatal("HoverTrailing remained visible while dragging toward external drop target")
	}

	// Replace snapshot mid-drag, then finish drag; HoverTrailing must not stay stuck hidden.
	st.Replace(outlineTestTree().Nodes)
	h.Frame()
	h.Release(dropPt)
	h.Frame()

	twoRow := h.MustAccessByRole(ui.RoleTreeItem, "two.go")
	moveAt(h, twoRow.Bounds.X+60, twoRow.Bounds.Center().Y)
	h.Frame()
	if _, ok := h.Find("Quick two"); !ok {
		t.Fatal("HoverTrailing stayed permanently hidden after mid-drag State.Replace")
	}
}

func TestHoverTrailingReplacementPreservesAccessoryFade(t *testing.T) {
	makeNodes := func(dir bool) []*filetree.FileNode {
		return []*filetree.FileNode{
			{
				ID: "main", Name: "main.go", Path: "/main.go",
				Directory: dir, Loaded: true,
				Modified: true, Status: "M", StatusLabel: "Modified status", StatusTone: filetree.FileTreeStatusWarning,
			},
		}
	}
	st := filetree.State{Ref: fileTestRef(), Nodes: makeNodes(false)}
	h := testkit.New(t, func() {
		filetree.FileTree(&st, filetree.Options{
			Label:      prop.Str("Files"),
			HideHeader: true,
			FitContent: true,
			HoverTrailing: func(item filetree.Item) bool {
				button.IconButton("Quick "+item.ID, icons.Plus(), button.Style{
					Variant: button.Quiet, Size: button.Mini,
				}).Style(s.Width(22), s.Height(22))
				return true
			},
		})
	}, testkit.WithSize(340, 140), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()

	rowLabel := "main.go · Modified status · Unsaved changes"
	row := h.MustAccessByRole(ui.RoleTreeItem, rowLabel)
	// Modified dot sits in the slot immediately before Status (W-56..W-32).
	modRect := ui.Rect{X: row.Bounds.X + row.Bounds.W - 56, Y: row.Bounds.Y + 4, W: 24, H: row.Bounds.H - 8}
	unhoveredBg := h.Image().RGBAAt(int(row.Bounds.X+140), int(row.Bounds.Center().Y))
	if ftCountDistinctFrom(h.Image(), modRect, [3]uint8{unhoveredBg.R, unhoveredBg.G, unhoveredBg.B}, 18) == 0 {
		t.Fatal("expected unhovered Modified dot pixels")
	}

	// Focus tree and select main.go so HoverTrailing mounts for main.
	clickAt(h, row.Bounds.X+40, row.Bounds.Center().Y)
	h.Frame()
	if _, ok := h.Find("Quick main"); !ok {
		t.Fatal("HoverTrailing did not mount on focused row")
	}
	bg := h.Image().RGBAAt(int(row.Bounds.X+140), int(row.Bounds.Center().Y))
	if got := ftCountDistinctFrom(h.Image(), modRect, [3]uint8{bg.R, bg.G, bg.B}, 18); got != 0 {
		t.Fatalf("Modified dot did not fade before replacement (%d pixels)", got)
	}

	// Swap source in one batch keeping tree focus and same key "main".
	runInBatch(func() {
		st.Ref.Source = "second"
		st.Replace(makeNodes(false))
		st.SetSelected("main")
	})
	h.SettleFrames(2)
	if _, ok := h.Find("Quick main"); !ok {
		t.Fatal("HoverTrailing missing after source swap")
	}
	bg = h.Image().RGBAAt(int(row.Bounds.X+140), int(row.Bounds.Center().Y))
	if got := ftCountDistinctFrom(h.Image(), modRect, [3]uint8{bg.R, bg.G, bg.B}, 18); got != 0 {
		t.Fatalf("Modified dot reappeared behind HoverTrailing after source swap (%d pixels)", got)
	}

	// Flip Directory in place on the same source while keeping HoverTrailing active.
	st.Nodes[0].Directory = true
	st.Invalidate()
	h.SettleFrames(2)
	if _, ok := h.Find("Quick main"); !ok {
		t.Fatal("HoverTrailing missing after in-place directory toggle")
	}
	bg = h.Image().RGBAAt(int(row.Bounds.X+140), int(row.Bounds.Center().Y))
	if got := ftCountDistinctFrom(h.Image(), modRect, [3]uint8{bg.R, bg.G, bg.B}, 18); got != 0 {
		t.Fatalf("Modified dot reappeared behind HoverTrailing after kind toggle (%d pixels)", got)
	}
}

func TestClippedTreeBlocksKeyboardDisclosureAndPreservesExpansion(t *testing.T) {
	st := outlineTestTree()
	route := newTreeRoute("clipped", false)
	h := testkit.New(t, func() {
		route.build(func() {
			filetree.FileTree(&st, filetree.Options{
				Label:       prop.Str("Files"),
				Height:      240,
				FolderClick: filetree.FileTreeFolderClickSelectOnly,
			})
		})
	}, testkit.WithSize(440, 400), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()

	clickControl(t, h, "src")
	h.Frame()
	if !st.Nodes[0].Expanded || !h.HasText("one.go") {
		t.Fatal("src should start expanded with visible children")
	}

	route.set(h, true)
	h.Key(0, ui.KeyLeft)
	h.Frame()
	route.set(h, false)
	h.Frame()

	if !st.Nodes[0].Expanded {
		t.Fatal("clipped Left mutated model expansion")
	}
	if row := h.MustAccessByRole(ui.RoleTreeItem, "src"); !row.Expanded || !h.HasText("one.go") {
		t.Fatalf("clipped Left desynced TreeBase openSet: expanded=%t hasChild=%t", row.Expanded, h.HasText("one.go"))
	}
}

func TestExpandingParentTriggersCompactTerminalRead(t *testing.T) {
	for _, trigger := range []string{"click-row", "click-arrow", "enter", "drag-hover"} {
		t.Run(trigger, func(t *testing.T) {
			b := &filetree.FileNode{ID: "b", Name: "b", Path: "/root/a/b", Directory: true, Loaded: false, Expanded: false}
			a := &filetree.FileNode{ID: "a", Name: "a", Path: "/root/a", Directory: true, Loaded: true, Expanded: true, Children: []*filetree.FileNode{b}}
			peer := &filetree.FileNode{ID: "peer", Name: "peer.go", Path: "/root/peer.go"}
			root := &filetree.FileNode{ID: "root", Name: "root", Path: "/root", Directory: true, Loaded: true, Expanded: false, Children: []*filetree.FileNode{a, peer}}
			dragFile := &filetree.FileNode{ID: "drag", Name: "drag.go", Path: "/drag.go"}
			st := filetree.State{Ref: fileTestRef(), Nodes: []*filetree.FileNode{root, dragFile}}
			st.SetCompact(true)

			var reads []string
			h := testkit.New(t, func() {
				filetree.FileTree(&st, filetree.Options{
					Label:      prop.Str("Files"),
					HideHeader: true,
					Height:     220,
					Read:       func(r filetree.FileTreeRead) { reads = append(reads, r.Node) },
					OnAction:   func(filetree.FileTreeActionRequest) {},
				})
			}, testkit.WithSize(400, 260), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.Frame()

			if len(reads) != 0 {
				t.Fatalf("collapsed parent issued unexpected initial reads: %v", reads)
			}

			switch trigger {
			case "click-row":
				clickControl(t, h, "root")
			case "click-arrow":
				r := disclosureRect(h, "root", false)
				h.ClickAt(r.Center())
			case "enter":
				clickControl(t, h, "drag.go")
				h.Key(0, ui.KeyUp)
				h.Key(0, ui.KeyEnter)
			case "drag-hover":
				from := h.MustFind("drag.go").Center()
				to := h.MustFind("root").Center()
				h.Press(from, 0)
				h.MoveTo(ui.Point{X: from.X + 14, Y: from.Y})
				h.MoveTo(to)
				h.Advance(700 * time.Millisecond)
				h.Release(to)
			}
			h.Frame()

			if !root.Expanded || !h.HasText("a / b") {
				t.Fatalf("%s did not expand root to show a / b", trigger)
			}
			if len(reads) != 1 || reads[0] != "b" || !b.Expanded || !b.Loading {
				t.Fatalf("%s did not trigger compact terminal read: reads=%v b.Expanded=%t b.Loading=%t", trigger, reads, b.Expanded, b.Loading)
			}
		})
	}
}

func TestCopyRelativePathHandlesUNCUnicodeAndPOSIXAmbiguity(t *testing.T) {
	for _, tc := range []struct {
		name     string
		rootPath string
		nodePath string
		want     string
	}{
		{name: "windows-unc-preserved", rootPath: `\`, nodePath: `\\srv\share\dir`, want: `\\srv\share\dir`},
		{name: "windows-unicode-fold-kelvin-path", rootPath: `C:\k`, nodePath: "C:\\\u212a\\a.go", want: `a.go`},
		{name: "windows-unicode-fold-kelvin-root", rootPath: "C:\\\u212a", nodePath: `C:\k\x.go`, want: `x.go`},
		{name: "posix-tilde-protected", rootPath: "/repo", nodePath: "/repo/~/f.go", want: "./~/f.go"},
		{name: "posix-drive-protected", rootPath: "/repo", nodePath: "/repo/C:/f.go", want: "./C:/f.go"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			st := filetree.State{
				Ref: fileTestRef(),
				Nodes: []*filetree.FileNode{
					{ID: "item", Name: "item", Path: tc.nodePath},
				},
			}
			h := testkit.New(t, func() {
				filetree.FileTree(&st, filetree.Options{
					Label:      prop.Str("Project"),
					RootPath:   prop.Str(tc.rootPath),
					HideHeader: true,
					Height:     160,
				})
			}, testkit.WithSize(420, 260), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.Frame()

			if err := h.RightClick("item"); err != nil {
				t.Fatal(err)
			}
			h.Frame()
			clickControl(t, h, "Copy")
			h.Frame()
			clickControl(t, h, "Relative Path")
			h.Frame()

			if got := h.Clipboard(); got != tc.want {
				t.Fatalf("Relative Path(%q, %q) = %q, want %q", tc.rootPath, tc.nodePath, got, tc.want)
			}
		})
	}
}

func TestHoverTrailingHiddenWhenOverscanRowScrollsUnderDockedRename(t *testing.T) {
	hiddenTarget := &filetree.FileNode{ID: "hidden-target", Name: "target.go", Path: "/hidden/target.go"}
	nodes := make([]*filetree.FileNode, 0, 21)
	for i := range 20 {
		nodes = append(nodes, &filetree.FileNode{
			ID:   fmt.Sprintf("f%02d", i),
			Name: fmt.Sprintf("file-%02d.go", i),
			Path: fmt.Sprintf("/file-%02d.go", i),
		})
	}
	nodes = append(nodes, &filetree.FileNode{
		ID: "hidden-dir", Name: "hidden", Path: "/hidden", Directory: true, Loaded: true, Expanded: false,
		Children: []*filetree.FileNode{hiddenTarget},
	})
	st := filetree.State{Ref: fileTestRef(), Nodes: nodes}
	var hoverClicks []string
	h := testkit.New(t, func() {
		filetree.FileTree(&st, filetree.Options{
			Label:      prop.Str("Files"),
			HideHeader: true,
			Height:     160,
			OnAction:   func(filetree.FileTreeActionRequest) {},
			HoverTrailing: func(item filetree.Item) bool {
				button.IconButton("Act "+item.ID, icons.Plus(), button.Style{
					Variant: button.Quiet, Size: button.Mini,
				}).Style(s.Width(28), s.Height(24)).OnClick(func() {
					hoverClicks = append(hoverClicks, item.ID)
				})
				return true
			},
		})
	}, testkit.WithSize(360, 220), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()

	// Open docked rename for the collapsed target.
	if !st.Edit(st.Item(hiddenTarget), filetree.FileTreeRename) {
		t.Fatal("could not start docked rename")
	}
	h.SettleFrames(3)

	// Select first visible file row inside the tree below the docked rename header.
	r0 := h.MustAccessByRole(ui.RoleTreeItem, "file-00.go")
	h.ClickAt(ui.Point{X: r0.Bounds.X + 40, Y: r0.Bounds.Center().Y})
	h.Frame()
	actOn, ok := h.AccessByRole(ui.RoleButton, "Act f00")
	if !ok {
		t.Fatal("expected Act f00 on focused first row before scrolling")
	}

	// Scroll down 1 row (24 DIP): f00 leaves TreeBase viewport but stays mounted in top overscan.
	treeBounds := h.MustAccessByRole(ui.RoleTree, "Files").Bounds
	h.Scroll(treeBounds.Center(), 0, 24)
	h.SettleFrames(2)

	if actOff, ok := h.AccessByRole(ui.RoleButton, "Act f00"); ok {
		t.Fatalf("overscan row scrolled behind docked rename kept HoverTrailing exposed at %+v (tree=%+v)", actOff.Bounds, treeBounds)
	}
	h.ClickAt(actOn.Bounds.Center())
	h.Frame()
	if len(hoverClicks) != 0 {
		t.Fatalf("unexpected hover clicks: %v", hoverClicks)
	}
}

func TestMultipleDeselectDoesNotActivateFile(t *testing.T) {
	st := filetree.State{
		Ref: fileTestRef(),
		Nodes: []*filetree.FileNode{
			{ID: "a", Name: "a.go", Path: "/a.go"},
			{ID: "b", Name: "b.go", Path: "/b.go"},
		},
	}
	var activated []filetree.Item
	h := testkit.New(t, func() {
		filetree.FileTree(&st, filetree.Options{
			Label:    prop.Str("Files"),
			Multiple: true,
			OnActivate: func(item filetree.Item, _ bool) {
				activated = append(activated, item)
			},
		})
	}, testkit.WithSize(400, 260), testkit.WithReduceMotion(true))
	h.Frame()

	clickControl(t, h, "a.go")
	if len(activated) != 1 || activated[0].ID != "a" {
		t.Fatalf("initial select activated %v, want [a]", activated)
	}
	clickWith(t, h, ui.Cmd, "a.go")
	if len(st.Selection()) != 0 || st.Selected != "a" {
		t.Fatalf("expected unchosen cursor on a: selected=%q selection=%v", st.Selected, st.Selection())
	}
	if len(activated) != 1 {
		t.Fatalf("deselecting a.go triggered OnActivate again: %v", activated)
	}
	// Re-selecting with Cmd/Ctrl+Click should activate again.
	clickWith(t, h, ui.Cmd, "a.go")
	if len(activated) != 2 || activated[1].ID != "a" {
		t.Fatalf("re-selecting a.go activated %v, want 2 entries", activated)
	}
}

func TestDragHoverDoesNotExpandLoadedEmptyDirectory(t *testing.T) {
	t.Run("static-loaded-empty", func(t *testing.T) {
		st := outlineTestTree()
		// docs is Loaded: true with Children == nil (complete empty directory).
		moves := 0
		h := testkit.New(t, func() {
			filetree.FileTree(&st, filetree.Options{
				Height:   240,
				OnAction: func(filetree.FileTreeActionRequest) { moves++ },
			})
		}, testkit.WithSize(460, 320), testkit.WithReduceMotion(true))
		h.Frame()

		to := dragFileOver(h, "docs")
		h.Advance(700 * time.Millisecond)
		if st.Nodes[1].Expanded {
			t.Fatal("hovering over loaded empty directory polluted FileNode.Expanded")
		}
		sub := st.Subscription(true, true, false, "")
		for _, dir := range sub.Directories {
			if dir == "/docs" {
				t.Fatalf("loaded empty directory leaked into Subscription.Directories: %v", sub.Directories)
			}
		}
		h.Release(to)
		if moves != 1 {
			t.Fatalf("drop onto loaded empty directory emitted %d moves, want 1", moves)
		}
	})

	t.Run("becomes-empty-during-can-move", func(t *testing.T) {
		st := outlineTestTree()
		st.Nodes[1].Loaded = false
		moves := 0
		flipOnNextCheck := false
		h := testkit.New(t, func() {
			filetree.FileTree(&st, filetree.Options{
				Height:   240,
				OnAction: func(filetree.FileTreeActionRequest) { moves++ },
				CanMove: func(_ []filetree.Item, target filetree.Item) bool {
					if flipOnNextCheck && target.ID == "docs" {
						flipOnNextCheck = false
						st.Nodes[1].Loaded = true
						st.Nodes[1].Children = nil
						st.Invalidate()
					}
					return true
				},
			})
		}, testkit.WithSize(460, 320), testkit.WithReduceMotion(true))
		h.Frame()

		to := dragFileOver(h, "docs")
		flipOnNextCheck = true
		h.Advance(700 * time.Millisecond)
		if st.Nodes[1].Expanded {
			t.Fatal("hover expiry expanded directory that became loaded-empty inside CanMove")
		}
		sub := st.Subscription(true, true, false, "")
		for _, dir := range sub.Directories {
			if dir == "/docs" {
				t.Fatalf("loaded-empty directory leaked into Subscription.Directories: %v", sub.Directories)
			}
		}
		h.Release(to)
		if moves != 1 {
			t.Fatalf("drop onto newly loaded-empty directory emitted %d moves, want 1", moves)
		}
	})
}

func TestSharedStateNavigationScrollsAllViews(t *testing.T) {
	for _, mode := range []string{"reveal", "set-selected", "delayed-auto-reveal", "same-batch-delayed-auto-reveal-and-set-selected", "edit-rename"} {
		t.Run(mode, func(t *testing.T) {
			st := sharedOutline()
			future := &filetree.FileNode{ID: "future", Name: "file-47.txt", Path: "file-47.txt"}
			if mode == "delayed-auto-reveal" || mode == "same-batch-delayed-auto-reveal-and-set-selected" {
				st.Nodes = st.Nodes[:47]
			}
			h := testkit.New(t, func() {
				for range 2 {
					ui.Column().Style(s.Height(200), s.Width(s.Fill)).Children(func() {
						filetree.FileTree(st, filetree.Options{
							HideHeader: true,
							Height:     180,
							OnAction:   func(filetree.FileTreeActionRequest) {},
						})
					})
				}
			}, testkit.WithSize(360, 420), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.Frame()

			wantName := "file-45.txt"
			switch mode {
			case "reveal":
				if !st.Reveal(st.Item(st.Nodes[45])) {
					t.Fatal("Reveal returned false")
				}
			case "set-selected":
				st.SetSelected("file-45.txt")
			case "delayed-auto-reveal":
				wantName = future.Name
				st.SetAutoReveal(true)
				st.SetActive(st.Item(future))
				h.Frame()
				next := append(append([]*filetree.FileNode(nil), st.Nodes...), future)
				st.Replace(next)
			case "same-batch-delayed-auto-reveal-and-set-selected":
				wantName = future.Name
				st.SetAutoReveal(true)
				st.SetActive(st.Item(future))
				h.Frame()
				next := append(append([]*filetree.FileNode(nil), st.Nodes...), future)
				runInBatch(func() {
					st.Replace(next)
					st.SetSelected("file-00.txt")
				})
			case "edit-rename":
				if !st.Edit(st.Item(st.Nodes[45]), filetree.FileTreeRename) {
					t.Fatal("Edit returned false")
				}
			}
			h.SettleFrames(3)

			if mode == "same-batch-delayed-auto-reveal-and-set-selected" && st.Selected != "file-00.txt" {
				t.Fatalf("AutoReveal overwrote SetSelected: got %q, want file-00.txt", st.Selected)
			}

			var seen [2]bool
			for _, n := range h.AccessAll() {
				if n.Role == ui.RoleTreeItem && n.Name == wantName && !n.Offscreen && !n.Bounds.Empty() {
					slot := int(n.Bounds.Y / 200)
					if slot >= 0 && slot < 2 {
						seen[slot] = true
					}
				}
			}
			if !seen[0] || !seen[1] {
				t.Fatalf("%s did not scroll both shared views to %q: seen=%v", mode, wantName, seen)
			}
		})
	}
}

func TestDisabledSiblingReservesSpacerForDockedRename(t *testing.T) {
	st := sharedOutline()
	var first ui.Element
	h := testkit.New(t, func() {
		o := filetree.Options{
			HideHeader: true,
			Height:     180,
			OnAction:   func(filetree.FileTreeActionRequest) {},
		}
		first = filetree.FileTree(st, o)
		filetree.FileTree(st, o)
	}, testkit.WithSize(420, 400), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()

	if !st.Edit(st.Item(st.Nodes[0]), filetree.FileTreeRename) {
		t.Fatal("could not start rename")
	}
	st.SetQuery("file-40.txt")
	h.SettleFrames(3)

	first.Disabled(true)
	h.SettleFrames(2)

	var firstField, firstRow ui.Rect
	for _, n := range h.AccessAll() {
		if n.Bounds.Y >= 180 || n.Bounds.Empty() {
			continue
		}
		if n.Role == ui.RoleTextField && n.Name == "Name" {
			firstField = n.Bounds
		}
		if n.Role == ui.RoleTreeItem && n.Name == "file-40.txt" {
			firstRow = n.Bounds
		}
	}
	if firstField.Empty() || firstRow.Empty() {
		t.Fatalf("missing docked field (%+v) or row (%+v) in disabled first view", firstField, firstRow)
	}
	if firstRow.Y < firstField.Y+firstField.H {
		t.Fatalf("docked rename panel (%+v) overlaps first tree row (%+v) in disabled sibling", firstField, firstRow)
	}
}

func TestEmbeddedKeyboardMenuAnchorsAtRowAndFocusesFirstItem(t *testing.T) {
	for _, tc := range []struct {
		name     string
		multiple bool
		unchosen bool
		key      ui.Key
		mods     ui.Modifiers
	}{
		{name: "shift-f10-row", key: ui.KeyF10, mods: ui.Shift},
		{name: "context-menu-key-row", key: ui.KeyContextMenu, mods: 0},
		{name: "unchosen-cursor-fallback", multiple: true, unchosen: true, key: ui.KeyF10, mods: ui.Shift},
	} {
		t.Run(tc.name, func(t *testing.T) {
			st := outlineTestTree()
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(120, 20, 20, 360)).Children(func() {
					filetree.FileTree(&st, filetree.Options{
						Label:      prop.Str("Files"),
						HideHeader: true,
						Height:     220,
						Multiple:   tc.multiple,
						OnAction:   func(filetree.FileTreeActionRequest) {},
					})
				})
			}, testkit.WithSize(720, 480), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.Frame()

			clickControl(t, h, "two.go")
			if tc.unchosen {
				clickWith(t, h, ui.Cmd, "two.go")
			}
			twoRow := h.MustAccessByRole(ui.RoleTreeItem, "two.go")
			h.Key(tc.mods, tc.key)
			h.Frame()

			firstItem := h.MustAccessByRole(ui.RoleMenuItem, "New file")
			if firstItem.Bounds.X < 340 || firstItem.Bounds.Y < 120 {
				t.Fatalf("embedded keyboard menu anchored near window origin: item=%+v row=%+v", firstItem.Bounds, twoRow.Bounds)
			}
			if !tc.unchosen && !h.Focused("New file") {
				t.Fatal("embedded keyboard menu did not focus its first enabled item")
			}
		})
	}
}

func TestCompactActiveIntermediateDirectoryHighlightsGuide(t *testing.T) {
	fileC := &filetree.FileNode{ID: "c", Name: "c.go", Path: "/a/b/c.go"}
	dirB := &filetree.FileNode{ID: "b", Name: "b", Path: "/a/b", Directory: true, Loaded: true, Expanded: true, Children: []*filetree.FileNode{fileC}}
	dirA := &filetree.FileNode{ID: "a", Name: "a", Path: "/a", Directory: true, Loaded: true, Expanded: true, Children: []*filetree.FileNode{dirB}}
	st := filetree.State{Ref: fileTestRef(), Nodes: []*filetree.FileNode{dirA}}
	st.SetCompact(true)

	h := testkit.New(t, func() {
		filetree.FileTree(&st, filetree.Options{
			Label:      prop.Str("Files"),
			HideHeader: true,
			Height:     140,
		})
	}, testkit.WithSize(320, 180), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
	h.Frame()

	rowC := h.MustAccessByRole(ui.RoleTreeItem, "c.go")
	guideRect := ui.Rect{X: rowC.Bounds.X + 12, Y: rowC.Bounds.Y + 2, W: 6, H: rowC.Bounds.H - 4}

	noActive := ftCloneRect(h.Image(), guideRect)

	st.SetActive(st.Item(dirB))
	h.Frame()
	activeTerminal := ftCloneRect(h.Image(), guideRect)
	if bytes.Equal(noActive, activeTerminal) {
		t.Fatal("baseline test setup failed: terminal active directory did not highlight guide")
	}

	st.SetActive(st.Item(dirA))
	h.Frame()
	activeIntermediate := ftCloneRect(h.Image(), guideRect)
	if !bytes.Equal(activeIntermediate, activeTerminal) {
		t.Fatal("compact intermediate active directory did not highlight its descendant guide")
	}
}

func TestRecheckActiveDragHoverClearsNonDirectoryAndKeepsCrossTreeFeedback(t *testing.T) {
	t.Run("directory-becomes-file", func(t *testing.T) {
		st := outlineTestTree()
		h := testkit.New(t, func() {
			filetree.FileTree(&st, filetree.Options{
				Label:      prop.Str("Files"),
				HideHeader: true,
				Height:     200,
				OnAction:   func(filetree.FileTreeActionRequest) {},
			})
		}, testkit.WithSize(360, 240), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
		h.Frame()

		oneRow := h.MustAccessByRole(ui.RoleTreeItem, "one.go").Bounds
		docsRow := h.MustAccessByRole(ui.RoleTreeItem, "docs").Bounds
		// Inspect the far-left top border of docs, kept outside the drag ghost
		// by dragging from one.go's left edge toward docs' right edge.
		borderSlice := ui.Rect{X: docsRow.X + 4, Y: docsRow.Y, W: 24, H: 2}
		restingTop := ftCloneRect(h.Image(), borderSlice)

		from := ui.Point{X: oneRow.X + 44, Y: oneRow.Center().Y}
		to := ui.Point{X: docsRow.X + docsRow.W - 20, Y: docsRow.Center().Y}
		h.Press(from, 0)
		h.MoveTo(ui.Point{X: from.X + 14, Y: from.Y})
		h.MoveTo(to)
		h.Frame()
		hoveringTop := ftCloneRect(h.Image(), borderSlice)
		if bytes.Equal(restingTop, hoveringTop) {
			t.Fatal("expected visible drop ring on hovered directory")
		}

		// Flip docs from directory to file in place while drag pointer stays over it.
		st.Nodes[1].Directory = false
		st.Invalidate()
		h.Frame()

		afterFlipTop := ftCloneRect(h.Image(), borderSlice)
		if !bytes.Equal(restingTop, afterFlipTop) {
			t.Fatal("drop target ring remained painted after hovered directory became a file")
		}
		h.Release(to)
	})

	t.Run("cross-tree-feedback-survives-refresh", func(t *testing.T) {
		stA := outlineTestTree()
		stB := outlineTestTree()
		h := testkit.New(t, func() {
			ui.Column().Style(s.Height(200), s.Width(s.Fill)).Children(func() {
				filetree.FileTree(&stA, filetree.Options{
					Label:             prop.Str("First"),
					HideHeader:        true,
					Height:            180,
					AllowExternalDrag: prop.True,
					OnAction:          func(filetree.FileTreeActionRequest) {},
				})
			})
			ui.Column().Style(s.Height(200), s.Width(s.Fill)).Children(func() {
				filetree.FileTree(&stB, filetree.Options{
					Label:      prop.Str("Second"),
					HideHeader: true,
					Height:     180,
					OnAction:   func(filetree.FileTreeActionRequest) {},
				})
			})
		}, testkit.WithSize(360, 420), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
		h.Frame()

		oneRow := h.MustAccessByRole(ui.RoleTreeItem, "one.go").Bounds
		var secondDocs ui.Rect
		for _, n := range h.AccessAll() {
			if n.Role == ui.RoleTreeItem && n.Name == "docs" && n.Bounds.Y >= 200 {
				secondDocs = n.Bounds
				break
			}
		}
		if secondDocs.Empty() {
			t.Fatal("missing docs row in second tree")
		}
		borderSlice := ui.Rect{X: secondDocs.X + 4, Y: secondDocs.Y, W: 24, H: 2}
		restingTop := ftCloneRect(h.Image(), borderSlice)

		from := ui.Point{X: oneRow.X + 44, Y: oneRow.Center().Y}
		to := ui.Point{X: secondDocs.X + secondDocs.W - 20, Y: secondDocs.Center().Y}
		h.Press(from, 0)
		h.MoveTo(ui.Point{X: from.X + 14, Y: from.Y})
		h.MoveTo(to)
		h.Frame()

		beforeRefresh := ftCloneRect(h.Image(), borderSlice)
		if bytes.Equal(restingTop, beforeRefresh) {
			t.Fatal("expected invalid drop ring on cross-tree directory hover")
		}

		// Unrelated state refresh on the destination tree must not wipe the red ring.
		stB.SetRefreshing(true)
		h.Frame()

		afterRefresh := ftCloneRect(h.Image(), borderSlice)
		if !bytes.Equal(beforeRefresh, afterRefresh) {
			t.Fatal("unrelated refresh cleared cross-tree invalid drop ring")
		}

		// Same-shape snapshot replacement on the destination tree must also keep the red ring.
		stB.Replace(outlineTestTree().Nodes)
		h.Frame()

		afterReplace := ftCloneRect(h.Image(), borderSlice)
		if !bytes.Equal(beforeRefresh, afterReplace) {
			t.Fatal("same-shape Replace on destination tree cleared cross-tree invalid drop ring")
		}
		h.Release(to)
	})
}

func TestDirectRenameToCreateEditReturnsFocusToTree(t *testing.T) {
	st := outlineTestTree()
	h := testkit.New(t, func() {
		filetree.FileTree(&st, filetree.Options{
			Label:    prop.Str("Files"),
			Height:   240,
			OnAction: func(filetree.FileTreeActionRequest) {},
		})
	}, testkit.WithSize(420, 300), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()

	clickControl(t, h, "one.go")
	h.Key(0, ui.KeyF2)
	h.SettleFrames(2)
	if !h.Focused("Name") {
		t.Fatal("rename editor did not take focus")
	}

	// Switch directly from rename to create draft without cancelling first.
	if !st.Edit(st.Item(st.Nodes[0]), filetree.FileTreeNewFile) {
		t.Fatal("could not switch directly to NewFile draft")
	}
	h.SettleFrames(2)
	if !h.Focused("Name") {
		t.Fatal("create editor did not take focus")
	}

	h.Key(0, ui.KeyEscape)
	h.Frame()
	if !h.Focused("Files") {
		t.Fatal("cancelling create draft after direct switch from rename did not return focus to tree")
	}
}

func TestCompactCollapsedHeadWithExpandedTerminalRead(t *testing.T) {
	leaf := &filetree.FileNode{ID: "leaf", Name: "leaf", Path: "/root/leaf", Directory: true, Loaded: false, Expanded: false}
	readme := &filetree.FileNode{ID: "readme", Name: "readme.md", Path: "/root/readme.md"}
	root := &filetree.FileNode{
		ID: "root", Name: "root", Path: "/root", Directory: true, Loaded: true, Expanded: true,
		Children: []*filetree.FileNode{leaf, readme},
	}
	st := filetree.State{Ref: fileTestRef(), Nodes: []*filetree.FileNode{root}}
	st.SetCompact(true)

	var reads []string
	h := testkit.New(t, func() {
		filetree.FileTree(&st, filetree.Options{
			Label:      prop.Str("Files"),
			HideHeader: true,
			Height:     200,
			Read:       func(r filetree.FileTreeRead) { reads = append(reads, r.Node) },
		})
	}, testkit.WithSize(360, 240), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()

	// Expand leaf -> starts read, then cancel reads leaving leaf.Expanded == true && !Loaded && !Loading.
	clickControl(t, h, "leaf")
	h.Frame()
	if len(reads) != 1 || reads[0] != "leaf" || !leaf.Expanded {
		t.Fatalf("initial leaf expand failed: reads=%v expanded=%v", reads, leaf.Expanded)
	}
	st.CancelReads()
	h.Frame()
	if !leaf.Expanded || leaf.Loading {
		t.Fatalf("CancelReads unexpected state: expanded=%v loading=%v", leaf.Expanded, leaf.Loading)
	}

	// Collapse root (keeps leaf.Expanded == true), then remove readme.md so root/leaf compacts collapsed.
	clickControl(t, h, "root")
	h.Frame()
	if root.Expanded || !leaf.Expanded {
		t.Fatalf("collapse root unexpected state: root=%v leaf=%v", root.Expanded, leaf.Expanded)
	}
	root.Children = []*filetree.FileNode{leaf}
	st.Invalidate()
	h.Frame()
	if !h.HasText("root / leaf") {
		t.Fatal("expected compacted row root / leaf")
	}

	// Expanding the compacted row must trigger a lazy read on leaf.
	reads = nil
	clickControl(t, h, "root / leaf")
	h.Frame()
	if len(reads) != 1 || reads[0] != "leaf" || !root.Expanded || !leaf.Expanded || !leaf.Loading {
		t.Fatalf("expanding collapsed-head compact chain missed lazy read: reads=%v root=%v leaf=%v loading=%v",
			reads, root.Expanded, leaf.Expanded, leaf.Loading)
	}
}

func TestStateCollapseAllDoesNotResurrectRemovedCursor(t *testing.T) {
	a := &filetree.FileNode{ID: "a", Name: "a.go", Path: "/a.go"}
	b := &filetree.FileNode{ID: "b", Name: "b.go", Path: "/b.go"}
	st := filetree.State{Ref: fileTestRef(), Nodes: []*filetree.FileNode{a, b}}
	h := testkit.New(t, func() {
		filetree.FileTree(&st, filetree.Options{
			Label:      prop.Str("Files"),
			HideHeader: true,
			Height:     200,
		})
	}, testkit.WithSize(360, 240), testkit.WithReduceMotion(true))
	h.Frame()

	clickControl(t, h, "a.go")
	if st.Selected != "a" {
		t.Fatalf("expected a selected, got %q", st.Selected)
	}

	runInBatch(func() {
		st.SetSelected("b")
		st.Replace([]*filetree.FileNode{b})
		st.CollapseAll()
		if st.Selected == "a" {
			t.Errorf("CollapseAll immediately resurrected deleted cursor %q", st.Selected)
		}
	})
	h.Frame()

	if st.Selected == "a" {
		t.Fatalf("CollapseAll resurrected deleted cursor %q", st.Selected)
	}
	if len(st.Selection()) != 0 {
		t.Fatalf("CollapseAll retained deleted selection: %v", st.Selection())
	}
}

func TestCanceledDraftErrorDoesNotInvalidateNextEdit(t *testing.T) {
	st := outlineTestTree()
	reads := 0
	h := testkit.New(t, func() {
		ui.Effect(func() { st.Active(); reads++ })
		filetree.FileTree(&st, filetree.Options{Height: 240, OnAction: func(q filetree.FileTreeActionRequest) { st.ResolveAction(q, "Name taken") }})
	}, testkit.WithSize(500, 320))
	h.MustClick("one.go")
	h.Key(0, ui.KeyF2)
	h.Type("two")
	h.Key(0, ui.KeyEnter)
	if !h.HasText("Name taken") {
		t.Fatal("expected a failed draft")
	}
	h.Key(0, ui.KeyEscape)
	h.Key(0, ui.KeyF2)
	h.Frame()
	before := reads
	h.Type("renamed")
	if reads != before {
		t.Errorf("first edit republished the previous draft error: %d to %d", before, reads)
	}
}
