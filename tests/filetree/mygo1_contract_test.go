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
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestFileTreeNilZeroAndWindowFreeSafety(t *testing.T) {
	var nilState *filetree.State
	if nilState.IsDirectory(filetree.Item{ID: "x"}) {
		t.Fatal("nil IsDirectory returned true")
	}
	if nilState.Selection() != nil {
		t.Fatal("nil Selection returned non-nil")
	}
	if nilState.QueryValue() != "" || nilState.SelectedValue() != "" {
		t.Fatal("nil query/selected non-empty")
	}
	if nilState.Reveal(filetree.Item{ID: "x"}) || nilState.Edit(filetree.Item{ID: "x"}, filetree.FileTreeRename) {
		t.Fatal("nil Reveal/Edit returned true")
	}
	if _, ok := nilState.Request(filetree.FileTreeDelete, filetree.Item{ID: "x"}, nil, ""); ok {
		t.Fatal("nil Request returned ok")
	}
	if nilState.ResolveAction(filetree.FileTreeActionRequest{}, "") {
		t.Fatal("nil ResolveAction returned true")
	}
	if nilState.CanMove(nil, filetree.Item{}) {
		t.Fatal("nil CanMove returned true")
	}
	nilState.Replace(nil)
	nilState.Invalidate()
	nilState.CancelEdit()
	nilState.CancelReads()
	nilState.CollapseAll()
	nilState.SetQuery("x")
	nilState.SetSelected("x")
	_ = nilState.Subscription(true, true, false, "")

	// Zero-value State outside any window tracks dependencies on first read.
	var zero filetree.State
	zero.Nodes = []*filetree.FileNode{{ID: "a", Name: "a.go", Path: "/a.go"}}
	reads := 0
	var gotQuery string
	h := testkit.New(t, func() {
		ui.Text(func() string {
			reads++
			gotQuery = zero.QueryValue()
			return gotQuery
		})
	}, testkit.WithSize(200, 80))
	if reads == 0 {
		t.Fatal("first read did not run")
	}
	zero.SetQuery("needle")
	h.Frame()
	if gotQuery != "needle" {
		t.Fatalf("first-read subscription missed SetQuery: got %q", gotQuery)
	}

	// FileTree(nil, Options{}) mounts cleanly without panicking.
	hNil := testkit.New(t, func() {
		filetree.FileTree(nil, filetree.Options{Search: true})
	}, testkit.WithSize(320, 240))
	hNil.SetLocale("en")
	if !hNil.HasText("No files") {
		t.Fatal("nil-state FileTree did not render empty state")
	}
}

func TestFileTreeCyclicSnapshotSafeInView(t *testing.T) {
	a := &filetree.FileNode{ID: "a", Name: "dir-a", Path: "/a", Directory: true, Loaded: true, Expanded: true}
	b := &filetree.FileNode{ID: "b", Name: "dir-b", Path: "/a/b", Directory: true, Loaded: true, Expanded: true}
	a.Children = []*filetree.FileNode{b, nil}
	b.Children = []*filetree.FileNode{a}
	st := filetree.State{Nodes: []*filetree.FileNode{a, nil}}

	h := testkit.New(t, func() {
		filetree.FileTree(&st, filetree.Options{Search: true, Compact: true})
	}, testkit.WithSize(360, 260))
	if !h.HasText("dir-a") || !h.HasText("dir-b") {
		t.Fatalf("cyclic snapshot failed to render safely: %v", h.Texts())
	}
}

func TestFileTreeConstantClosuresZeroStaticEffects(t *testing.T) {
	st := outlineTestTree()
	h := testkit.New(t, func() {
		filetree.FileTree(&st, filetree.Options{
			StateFunc:             func() *filetree.State { return &st },
			LabelFunc:             func() string { return "Files" },
			RootPathFunc:          func() string { return "/workspace" },
			HeightFunc:            func() float32 { return 260 },
			FitContentFunc:        func() bool { return false },
			FramelessFunc:         func() bool { return false },
			FillHeightFunc:        func() bool { return false },
			HideHeaderFunc:        func() bool { return false },
			DisabledFunc:          func() bool { return false },
			ReduceMotionFunc:      func() bool { return false },
			MultipleFunc:          func() bool { return true },
			CompactFunc:           func() bool { return false },
			SearchFunc:            func() bool { return true },
			ReadOnlyFunc:          func() bool { return false },
			AllowExternalDragFunc: func() bool { return true },
			ActiveFunc:            func() filetree.Item { return st.Item(st.Nodes[0].Children[0]) },
			AutoRevealFunc:        func() bool { return false },
			RevealSeqFunc:         func() uint64 { return 0 },
			RevealHighlightFunc:   func() bool { return false },
			RefreshingFunc:        func() bool { return false },
			DensityFunc:           func() filetree.FileTreeDensity { return filetree.FileTreeDensityCompact },
			SortFunc:              func() filetree.FileTreeSort { return filetree.FileTreeSortHost },
			FolderClickFunc:       func() filetree.FileTreeFolderClick { return filetree.FileTreeFolderClickToggle },
			HideGuidesFunc:        func() bool { return false },
			IconTintFunc:          func() theme.Tint { return theme.Tint{} },
			HideIgnoredFunc:       func() bool { return false },
			HideDotFilesFunc:      func() bool { return false },
			TrailingWidthFunc:     func() float32 { return 60 },
			TrailingFunc:          func() func(filetree.Item) { return nil },
			HoverTrailingFunc:     func() func(filetree.Item) bool { return nil },
		})
	}, testkit.WithSize(460, 320))
	h.Frame()
	h.AssertClean()
}

func TestFileTreeCallerChainedDisabledPreservedAcrossInternalToggle(t *testing.T) {
	st := outlineTestTree()
	internalDisabled := ui.NewSignal(true)
	var opened []filetree.FileRef
	h := testkit.New(t, func() {
		filetree.FileTree(&st, filetree.Options{
			DisabledFunc: internalDisabled.Get,
			OnOpen:       func(ref filetree.FileRef) { opened = append(opened, ref) },
		}).Disabled(true)
	}, testkit.WithSize(420, 320))
	h.SetLocale("en")

	// Flip internal DisabledFunc from true -> false; caller's chained .Disabled(true) MUST remain active.
	internalDisabled.Set(false)
	h.Frame()
	h.Frame()

	row, ok := h.Find("one.go")
	if !ok {
		t.Fatal("missing one.go")
	}
	clickAt(h, row.X+60, row.Y+row.H/2)
	if len(opened) != 0 || st.Selected != "" {
		t.Fatalf("caller chained .Disabled(true) was overwritten: opened=%v selected=%q", opened, st.Selected)
	}
}

func TestFileTreeSecondaryButtonCaptureStealDoesNotToggleSiblingFolder(t *testing.T) {
	for _, stealBtn := range []int{1, 2} {
		t.Run(fmt.Sprintf("button=%d", stealBtn), func(t *testing.T) {
			src := &filetree.FileNode{
				ID: "src", Name: "src", Path: "/src", Directory: true, Loaded: true, Expanded: false,
				Children: []*filetree.FileNode{{ID: "one", Name: "one.go", Path: "/src/one.go"}},
			}
			docs := &filetree.FileNode{
				ID: "docs", Name: "docs", Path: "/docs", Directory: true, Loaded: true, Expanded: false,
				Children: []*filetree.FileNode{{ID: "guide", Name: "guide.md", Path: "/docs/guide.md"}},
			}
			st := filetree.State{Nodes: []*filetree.FileNode{src, docs}}
			h := testkit.New(t, func() {
				filetree.FileTree(&st, filetree.Options{HideHeader: true})
			}, testkit.WithSize(420, 260))

			rSrc, ok1 := h.Find("src")
			rDocs, ok2 := h.Find("docs")
			if !ok1 || !ok2 {
				t.Fatal("missing directory rows")
			}
			pSrc := ui.Point{X: rSrc.X + 80, Y: rSrc.Y + rSrc.H/2}
			pDocs := ui.Point{X: rDocs.X + 80, Y: rDocs.Y + rDocs.H/2}

			// Press primary on src, press secondary/middle on sibling docs stealing
			// SDK pressed capture, release primary while secondary/middle stays held,
			// then release secondary/middle last.
			h.PressButton(pSrc, 0, 1)
			h.PressButton(pDocs, stealBtn, 1)
			h.ReleaseButton(pDocs, 0)
			h.ReleaseButton(pDocs, stealBtn)

			if src.Expanded || docs.Expanded {
				t.Fatalf("capture steal (btn=%d) toggled folder: src=%t docs=%t", stealBtn, src.Expanded, docs.Expanded)
			}
		})
	}
}

func TestFileTreeStateFuncSwapAndNilGapIsolation(t *testing.T) {
	a := outlineTestTree()
	b := outlineTestTree()
	a.Query = "alpha"
	b.Query = "beta"
	cur := ui.NewSignal[*filetree.State](&a)

	h := testkit.New(t, func() {
		filetree.FileTree(nil, filetree.Options{
			StateFunc: cur.Get,
			Search:    true,
			OnAction:  func(filetree.FileTreeActionRequest) {},
		})
	}, testkit.WithSize(460, 340))
	h.SetLocale("en")

	// Focus search box on state A, select all text (non-empty selection).
	clickControl(t, h, "Search loaded names or paths")
	h.Key(ui.Ctrl, ui.KeyA)

	// Swap A -> nil -> A: old selection must collapse and fresh mount must isolate buffers.
	cur.Set(nil)
	h.Frame()
	h.Type("leaked-into-nil")
	if a.Query != "alpha" {
		t.Fatalf("typing during nil gap leaked into state A: %q", a.Query)
	}

	// Swap nil -> B and type: must not contaminate state A.
	cur.Set(&b)
	h.Frame()
	clickControl(t, h, "Search loaded names or paths")
	h.Key(ui.Ctrl, ui.KeyA)
	h.Type("gamma")
	if b.Query != "gamma" || a.Query != "alpha" {
		t.Fatalf("cross-state search isolation failed: a=%q b=%q", a.Query, b.Query)
	}

	// Swap B -> A: undo stack must NOT revert state A to B's buffer.
	cur.Set(&a)
	h.Frame()
	clickControl(t, h, "Search loaded names or paths")
	h.Key(ui.Ctrl, ui.KeyZ)
	if a.Query != "alpha" {
		t.Fatalf("A->nil->B->A swap leaked undo history into A: %q", a.Query)
	}
}

func TestFileTreeSameFactoryTrailingClosureUpdatesWithoutRebuildingSiblingFocus(t *testing.T) {
	st := outlineTestTree()
	ver := ui.NewSignal(1)
	makeTrailing := func(v int) func(filetree.Item) {
		return func(item filetree.Item) {
			if item.ID == "one" {
				ui.Text("v" + string(rune('0'+v)))
			}
		}
	}
	outsideText := ui.NewSignal("")
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill)).Children(func() {
			ui.TextInput(outsideText).Label("Sibling Input")
			filetree.FileTree(&st, filetree.Options{
				HideHeader:   true,
				Height:       200,
				TrailingFunc: func() func(filetree.Item) { return makeTrailing(ver.Get()) },
			})
		})
	}, testkit.WithSize(420, 300))

	if !h.HasText("v1") {
		t.Fatal("initial TrailingFunc did not render v1")
	}
	clickControl(t, h, "Sibling Input")
	if !h.Focused("Sibling Input") {
		t.Fatal("could not focus sibling input")
	}

	// Replace with a new closure produced by the exact same factory function.
	ver.Set(2)
	h.Frame()
	if !h.HasText("v2") || h.HasText("v1") {
		t.Fatal("same-factory TrailingFunc replacement did not update rendered trailing slot")
	}
	if !h.Focused("Sibling Input") {
		t.Fatal("TrailingFunc update disturbed focused sibling control")
	}
}

func TestFileTreeDynamicThemedSignalAndZeroIdleFrames(t *testing.T) {
	st := outlineTestTree()
	st.Selected = "one"
	customLight := *ui.LightTheme()
	customDark := *ui.DarkTheme()
	themeSig := ui.NewSignal(&customLight)

	h := testkit.New(t, func() {
		ui.Themed(themeSig).Children(func() {
			filetree.FileTree(&st, filetree.Options{HideHeader: true, Height: 220})
		})
	}, testkit.WithSize(360, 260), testkit.WithoutTheme())
	h.Frame()
	before := bytes.Clone(h.Image().Pix)

	themeSig.Set(&customDark)
	h.Frame()
	h.Frame()
	after := bytes.Clone(h.Image().Pix)
	if bytes.Equal(before, after) {
		t.Fatal("dynamic ui.Themed(signal) switch did not update FileTree appearance")
	}

	// Settled idle check: zero animating frames, zero pending frames, zero stray timers.
	h.Advance(250 * time.Millisecond)
	h.Frame()
	if h.Animating() || h.FrameRequested() || h.Timers() != 0 {
		t.Fatalf("idle FileTree not quiescent: animating=%t frameRequested=%t timers=%d",
			h.Animating(), h.FrameRequested(), h.Timers())
	}
}

func makeDeepChain(depth int, expanded bool) []*filetree.FileNode {
	nodes := make([]*filetree.FileNode, depth)
	for i := range nodes {
		nodes[i] = &filetree.FileNode{
			ID:        fmt.Sprintf("d-%04d", i+1),
			Name:      fmt.Sprintf("dir_%04d", i+1),
			Path:      fmt.Sprintf("/chain/%04d", i+1),
			Directory: true,
			Loaded:    true,
			Expanded:  expanded,
		}
		if i > 0 {
			nodes[i-1].Children = []*filetree.FileNode{nodes[i]}
		}
	}
	return nodes
}

func TestFileTreeDeepChainBoundedAtMaxDepth(t *testing.T) {
	const total = 2048
	const maxDepth = 256

	// 1. All-collapsed Reindex + render.
	chain := makeDeepChain(total, false)
	sibling := &filetree.FileNode{ID: "dest", Name: "dest", Path: "/dest", Directory: true, Loaded: true}
	st := filetree.State{Ref: fileTestRef(), Nodes: []*filetree.FileNode{chain[0], sibling}}
	var actions []filetree.FileTreeActionRequest
	h := testkit.New(t, func() {
		filetree.FileTree(&st, filetree.Options{
			HideHeader: true,
			Height:     260,
			Search:     true,
			OnAction:   func(q filetree.FileTreeActionRequest) { actions = append(actions, q) },
		})
	}, testkit.WithSize(460, 320))
	h.SetLocale("en")
	h.Frame()

	if !h.HasText("dir_0001") {
		t.Fatal("collapsed deep chain root not rendered")
	}

	// 2. Search reaches depth-256 leaf boundary (scrolled into virtualized view)
	// and safely prunes depth 257+.
	lastValid := st.Item(chain[maxDepth-1])
	if !st.IsDirectory(lastValid) {
		t.Fatal("last valid depth-256 node was not indexed")
	}
	if st.IsDirectory(st.Item(chain[maxDepth])) {
		t.Fatal("depth-257 node should be pruned beyond max depth 256")
	}
	st.SetQuery("dir_0256")
	st.Reveal(lastValid)
	h.Frame()
	if !h.HasText("dir_0256") {
		t.Fatal("last valid depth-256 node missing in search")
	}
	st.SetQuery("dir_0257")
	h.Frame()
	if h.HasText("dir_0257") || h.HasText("dir_0001") {
		t.Fatal("depth-257 node should be pruned beyond max depth 256")
	}
	st.SetQuery("dir_2048")
	h.Frame()
	if h.HasText("dir_2048") || h.HasText("dir_0001") {
		t.Fatal("depth-2048 node should be pruned beyond max depth 256")
	}

	// 3. All-expanded chain renders, reveals, and selects depth-256 safely.
	st.SetQuery("")
	for _, n := range chain {
		n.Expanded = true
	}
	st.Invalidate()
	h.Frame()
	if !st.Reveal(lastValid) {
		t.Fatal("Reveal failed on depth-256 node")
	}
	h.Frame()
	if st.Selected != lastValid.ID || !h.HasText("dir_0256") {
		t.Fatalf("depth-256 node not operable: selected=%q hasText=%t", st.Selected, h.HasText("dir_0256"))
	}

	// 4. Dragging in the deep expanded tree stays stack-safe.
	st.CollapseAll()
	h.Frame()
	from, ok1 := h.Find("dir_0001")
	to, ok2 := h.Find("dest")
	if !ok1 || !ok2 {
		t.Fatal("missing deep drag endpoints")
	}
	pressAt(h, from.X+40, from.Y+from.H/2)
	moveAt(h, from.X+55, from.Y+from.H/2)
	moveAt(h, to.X+40, to.Y+to.H/2)
	releaseAt(h, to.X+40, to.Y+to.H/2)
	if len(actions) != 1 || actions[0].Action != filetree.FileTreeMove {
		t.Fatalf("deep-chain drag did not emit move: %+v", actions)
	}

	// 5. Replace with another 2048-node chain retains expansion up to depth 256 safely.
	for _, n := range chain {
		n.Expanded = true
	}
	nextChain := makeDeepChain(total, false)
	st.Replace([]*filetree.FileNode{nextChain[0], sibling})
	h.Frame()
	if !nextChain[maxDepth-1].Expanded {
		t.Fatal("Replace did not retain expansion at depth 256")
	}
	if nextChain[maxDepth].Expanded {
		t.Fatal("Replace traversed beyond depth 256")
	}
}

func TestFileTreeToolbarAndEditorButtonsRejectCaptureSteal(t *testing.T) {
	for _, stealBtn := range []int{1, 2} {
		t.Run(fmt.Sprintf("Refresh/btn=%d", stealBtn), func(t *testing.T) {
			st := outlineTestTree()
			refreshes := 0
			h := testkit.New(t, func() {
				filetree.FileTree(&st, filetree.Options{
					Height:    260,
					OnRefresh: func(filetree.FileRef) { refreshes++ },
					OnAction:  func(filetree.FileTreeActionRequest) {},
				})
			}, testkit.WithSize(460, 320))
			h.SetLocale("en")

			rA, okA := h.Find("Collapse all folders")
			rB, okB := h.Find("Refresh files")
			if !okA || !okB {
				t.Fatal("missing toolbar buttons")
			}
			pA := ui.Point{X: rA.X + rA.W/2, Y: rA.Y + rA.H/2}
			pB := ui.Point{X: rB.X + rB.W/2, Y: rB.Y + rB.H/2}

			h.PressButton(pA, 0, 1)
			h.PressButton(pB, stealBtn, 1)
			h.ReleaseButton(pB, 0)
			h.ReleaseButton(pB, stealBtn)
			if refreshes != 0 {
				t.Fatalf("capture steal (btn=%d) triggered Refresh: count=%d", stealBtn, refreshes)
			}

			// Normal click still works.
			clickControl(t, h, "Refresh files")
			if refreshes != 1 {
				t.Fatalf("normal click Refresh count=%d, want 1", refreshes)
			}
			// Keyboard activation still works.
			h.Key(0, ui.KeyEnter)
			if refreshes != 2 {
				t.Fatalf("keyboard Enter Refresh count=%d, want 2", refreshes)
			}
		})

		for _, targetLabel := range []string{"Confirm", "Cancel"} {
			t.Run(fmt.Sprintf("%s/btn=%d", targetLabel, stealBtn), func(t *testing.T) {
				st := outlineTestTree()
				actions := 0
				var lastReq filetree.FileTreeActionRequest
				h := testkit.New(t, func() {
					filetree.FileTree(&st, filetree.Options{
						Height:   260,
						OnAction: func(q filetree.FileTreeActionRequest) { actions++; lastReq = q },
					})
				}, testkit.WithSize(460, 320))
				h.SetLocale("en")

				clickControl(t, h, "one.go")
				h.Key(0, ui.KeyF2)
				h.Frame()
				h.Type("edited")
				if !h.Focused("Name") {
					t.Fatal("rename input not focused")
				}

				otherLabel := "Cancel"
				if targetLabel == "Cancel" {
					otherLabel = "Confirm"
				}
				rA, okA := h.Find(otherLabel)
				rB, okB := h.Find(targetLabel)
				if !okA || !okB {
					t.Fatalf("missing editor buttons %q/%q", otherLabel, targetLabel)
				}
				pA := ui.Point{X: rA.X + rA.W/2, Y: rA.Y + rA.H/2}
				pB := ui.Point{X: rB.X + rB.W/2, Y: rB.Y + rB.H/2}

				h.PressButton(pA, 0, 1)
				h.PressButton(pB, stealBtn, 1)
				h.ReleaseButton(pB, 0)
				h.ReleaseButton(pB, stealBtn)

				if actions != 0 || !h.HasText("Name") || !h.Focused("Name") {
					t.Fatalf("capture steal (btn=%d) on %s disturbed draft: actions=%d hasName=%t focused=%t",
						stealBtn, targetLabel, actions, h.HasText("Name"), h.Focused("Name"))
				}

				// Normal click on targetLabel works cleanly.
				clickControl(t, h, targetLabel)
				if targetLabel == "Confirm" {
					if actions != 1 {
						t.Fatalf("normal click Confirm actions=%d, want 1", actions)
					}
					st.ResolveAction(lastReq, "")
					st.CancelEdit()
					h.Frame()
					// Keyboard Enter on Confirm also works cleanly.
					clickControl(t, h, "one.go")
					h.Key(0, ui.KeyF2)
					h.Frame()
					h.Type("kbconfirm")
					h.Key(0, ui.KeyTab)
					h.Key(0, ui.KeyEnter)
					if actions != 2 {
						t.Fatalf("keyboard Enter Confirm actions=%d, want 2", actions)
					}
				} else {
					if actions != 0 || h.HasText("Name") {
						t.Fatalf("normal click Cancel failed: actions=%d hasName=%t", actions, h.HasText("Name"))
					}
					// Keyboard Enter on Cancel also works cleanly after reopening edit.
					clickControl(t, h, "one.go")
					h.Key(0, ui.KeyF2)
					h.Frame()
					h.Key(0, ui.KeyTab)
					h.Key(0, ui.KeyTab)
					h.Key(0, ui.KeyEnter)
					if actions != 0 || h.HasText("Name") {
						t.Fatalf("keyboard Enter Cancel failed: actions=%d hasName=%t", actions, h.HasText("Name"))
					}
				}
			})
		}
	}
}

func TestFileTreeArrowAndMultiSelectCaptureStealAndZeroFrameDisable(t *testing.T) {
	// Part A: Two directory arrows — capture steal (button 1 & 2) + zero-frame disable & re-enable.
	for _, stealBtn := range []int{1, 2} {
		t.Run(fmt.Sprintf("arrow-steal/btn=%d", stealBtn), func(t *testing.T) {
			src := &filetree.FileNode{
				ID: "src", Name: "src", Path: "/src", Directory: true, Loaded: true, Expanded: false,
				Children: []*filetree.FileNode{{ID: "one", Name: "one.go", Path: "/src/one.go"}},
			}
			docs := &filetree.FileNode{
				ID: "docs", Name: "docs", Path: "/docs", Directory: true, Loaded: true, Expanded: false,
				Children: []*filetree.FileNode{{ID: "guide", Name: "guide.md", Path: "/docs/guide.md"}},
			}
			st := filetree.State{Nodes: []*filetree.FileNode{src, docs}}
			h := testkit.New(t, func() {
				filetree.FileTree(&st, filetree.Options{HideHeader: true, FolderClick: filetree.FileTreeFolderClickSelectOnly})
			}, testkit.WithSize(420, 260))

			rSrc, ok1 := h.AccessByRole(ui.RoleTreeItem, "src")
			rDocs, ok2 := h.AccessByRole(ui.RoleTreeItem, "docs")
			if !ok1 || !ok2 {
				t.Fatal("missing directory items")
			}
			// Arrow sits at indent(6) + half of fileTreeArrow(18) = X + 15.
			pA := ui.Point{X: rSrc.Bounds.X + 15, Y: rSrc.Bounds.Y + rSrc.Bounds.H/2}
			pB := ui.Point{X: rDocs.Bounds.X + 15, Y: rDocs.Bounds.Y + rDocs.Bounds.H/2}

			h.PressButton(pA, 0, 1)
			h.PressButton(pB, stealBtn, 1)
			h.ReleaseButton(pB, 0)
			h.ReleaseButton(pB, stealBtn)

			if src.Expanded || docs.Expanded || h.HasText("one.go") || h.HasText("guide.md") {
				t.Fatalf("arrow capture steal (btn=%d) expanded folder: src=%t docs=%t", stealBtn, src.Expanded, docs.Expanded)
			}
		})
	}

	t.Run("arrow-zero-frame-disable", func(t *testing.T) {
		src := &filetree.FileNode{
			ID: "src", Name: "src", Path: "/src", Directory: true, Loaded: true, Expanded: false,
			Children: []*filetree.FileNode{{ID: "one", Name: "one.go", Path: "/src/one.go"}},
		}
		st := filetree.State{Nodes: []*filetree.FileNode{src}}
		ancDisabled := ui.NewSignal(false)
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill)).Disabled(ancDisabled).Children(func() {
				filetree.FileTree(&st, filetree.Options{HideHeader: true, FolderClick: filetree.FileTreeFolderClickSelectOnly})
			})
		}, testkit.WithSize(420, 260))

		rSrc, ok := h.AccessByRole(ui.RoleTreeItem, "src")
		if !ok {
			t.Fatal("missing src")
		}
		pA := ui.Point{X: rSrc.Bounds.X + 15, Y: rSrc.Bounds.Y + rSrc.Bounds.H/2}
		h.PressButton(pA, 0, 1)
		ancDisabled.Set(true) // 0 frames!
		h.ReleaseButton(pA, 0)
		ancDisabled.Set(false)
		h.SettleFrames(2)
		if src.Expanded || h.HasText("one.go") {
			t.Fatalf("zero-frame disable leaked into arrow openSet: expanded=%t childVisible=%t", src.Expanded, h.HasText("one.go"))
		}
	})

	// Part B: Multiple mode with two preselected items — capture steal (btn 1 & 2) + zero-frame disable & re-enable.
	for _, stealBtn := range []int{1, 2} {
		t.Run(fmt.Sprintf("multiselect-steal/btn=%d", stealBtn), func(t *testing.T) {
			st := outlineTestTree()
			selEvents := 0
			h := testkit.New(t, func() {
				filetree.FileTree(&st, filetree.Options{
					HideHeader:  true,
					Multiple:    true,
					OnAction:    func(filetree.FileTreeActionRequest) {},
					OnSelection: func([]filetree.Item) { selEvents++ },
				})
			}, testkit.WithSize(420, 260))

			clickControl(t, h, "one.go")
			clickWith(t, h, ui.Cmd, "two.go")
			if len(st.Selection()) != 2 {
				t.Fatalf("expected 2 preselected items, got %v", st.Selection())
			}
			selEvents = 0

			rOne, ok1 := h.AccessByRole(ui.RoleTreeItem, "one.go")
			rTwo, ok2 := h.AccessByRole(ui.RoleTreeItem, "two.go")
			if !ok1 || !ok2 {
				t.Fatal("missing file rows")
			}
			// Use row indent area (X+10) so button=1/2 hits rowEl directly rather than opening rowMain menu.
			pOne := ui.Point{X: rOne.Bounds.X + 10, Y: rOne.Bounds.Y + rOne.Bounds.H/2}
			pTwo := ui.Point{X: rTwo.Bounds.X + 10, Y: rTwo.Bounds.Y + rTwo.Bounds.H/2}

			h.PressButton(pOne, 0, 1)
			h.PressButton(pTwo, stealBtn, 1)
			h.ReleaseButton(pTwo, 0)
			h.ReleaseButton(pTwo, stealBtn)

			if len(st.Selection()) != 2 || selEvents != 0 {
				t.Fatalf("multiselect capture steal (btn=%d) mutated selection: sel=%v events=%d", stealBtn, st.Selection(), selEvents)
			}
		})
	}

	t.Run("multiselect-zero-frame-disable", func(t *testing.T) {
		st := outlineTestTree()
		ancDisabled := ui.NewSignal(false)
		selEvents := 0
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill)).Disabled(ancDisabled).Children(func() {
				filetree.FileTree(&st, filetree.Options{
					HideHeader:  true,
					Multiple:    true,
					OnAction:    func(filetree.FileTreeActionRequest) {},
					OnSelection: func([]filetree.Item) { selEvents++ },
				})
			})
		}, testkit.WithSize(420, 260))

		clickControl(t, h, "one.go")
		clickWith(t, h, ui.Cmd, "two.go")
		if len(st.Selection()) != 2 {
			t.Fatalf("expected 2 preselected items, got %v", st.Selection())
		}
		selEvents = 0

		rOne, ok := h.AccessByRole(ui.RoleTreeItem, "one.go")
		if !ok {
			t.Fatal("missing one.go")
		}
		pOne := ui.Point{X: rOne.Bounds.X + 60, Y: rOne.Bounds.Y + rOne.Bounds.H/2}
		h.PressButton(pOne, 0, 1)
		ancDisabled.Set(true) // 0 frames!
		h.ReleaseButton(pOne, 0)
		ancDisabled.Set(false)
		h.SettleFrames(2)

		if len(st.Selection()) != 2 || selEvents != 0 {
			t.Fatalf("zero-frame disable mutated multiselect: sel=%v events=%d", st.Selection(), selEvents)
		}
		item1, ok1 := h.AccessByRole(ui.RoleTreeItem, "one.go")
		item2, ok2 := h.AccessByRole(ui.RoleTreeItem, "two.go")
		if !ok1 || !ok2 || !item1.Selected || !item2.Selected {
			t.Fatalf("native selection state lost after re-enable: one=%t two=%t", item1.Selected, item2.Selected)
		}
	})
}

func TestFileTreeTrailingFocusBlocksTreeNavigationKeys(t *testing.T) {
	dirA := &filetree.FileNode{
		ID: "dirA", Name: "dirA", Path: "/dirA", Directory: true, Loaded: true, Expanded: false,
		Children: []*filetree.FileNode{{ID: "inside", Name: "inside.go", Path: "/dirA/inside.go"}},
	}
	fileB := &filetree.FileNode{ID: "fileB", Name: "b.go", Path: "/b.go"}
	fileC := &filetree.FileNode{ID: "fileC", Name: "c.go", Path: "/c.go"}
	st := filetree.State{Selected: "dirA", Nodes: []*filetree.FileNode{dirA, fileB, fileC}}

	btnClicks, treeActivations, treeActions := 0, 0, 0
	trailingText := ui.NewSignal("")
	h := testkit.New(t, func() {
		filetree.FileTree(&st, filetree.Options{
			HideHeader:    true,
			FitContent:    true,
			TrailingWidth: 110,
			OnAction:      func(filetree.FileTreeActionRequest) { treeActions++ },
			OnActivate:    func(filetree.Item, bool) { treeActivations++ },
			Trailing: func(item filetree.Item) {
				switch item.ID {
				case "fileB":
					ui.Button("Action b").OnClick(func() { btnClicks++ })
				case "fileC":
					ui.TextInput(trailingText).Label("Note c")
				}
			},
		})
	}, testkit.WithSize(460, 220))
	h.SetLocale("en")

	clickControl(t, h, "Action b")
	btnClicks = 0
	treeActivations = 0

	for _, tc := range []struct {
		mods ui.Modifiers
		key  ui.Key
	}{
		{0, ui.KeyRight},
		{0, ui.KeyLeft},
		{0, ui.KeyUp},
		{0, ui.KeyDown},
		{0, ui.KeyHome},
		{0, ui.KeyEnd},
		{0, ui.KeyPageUp},
		{0, ui.KeyPageDown},
		{0, ui.KeyF2},
		{0, ui.KeyDelete},
		{ui.Shift, ui.KeyF10},
		{0, ui.KeyContextMenu},
	} {
		h.Key(tc.mods, tc.key)
		if dirA.Expanded || st.Selected != "dirA" || treeActions != 0 || treeActivations != 0 || h.HasText("Name") || h.HasText("Rename") {
			t.Fatalf("key (%v, %v) on focused trailing button leaked to tree: expanded=%t sel=%q actions=%d act=%d",
				tc.mods, tc.key, dirA.Expanded, st.Selected, treeActions, treeActivations)
		}
	}

	// Trailing button still accepts its own Enter and Space without activating tree.
	h.Key(0, ui.KeyEnter)
	h.Key(0, ui.KeySpace)
	if btnClicks != 2 || treeActivations != 0 || dirA.Expanded {
		t.Fatalf("trailing button Enter/Space broken: clicks=%d treeAct=%d expanded=%t", btnClicks, treeActivations, dirA.Expanded)
	}

	// Trailing TextInput retains local arrow/text editing without expanding dirA.
	clickControl(t, h, "Note c")
	h.Type("hi")
	h.Key(0, ui.KeyLeft)
	h.Type("X")
	if trailingText.Peek() != "hXi" || dirA.Expanded || st.Selected != "dirA" {
		t.Fatalf("trailing TextInput local editing leaked: text=%q expanded=%t sel=%q", trailingText.Peek(), dirA.Expanded, st.Selected)
	}
}

func runInBatch(fn func()) {
	ui.NewStore(struct{}{}).Update(func(*struct{}) { fn() })
}

func TestFileTreeSameBatchStateFuncSwapIsolation(t *testing.T) {
	// 1. Search edit inside same reactive batch as StateFunc A -> B and B -> nil.
	t.Run("search-batch-swap", func(t *testing.T) {
		a := outlineTestTree()
		b := outlineTestTree()
		a.Query = "alpha"
		b.Query = "beta"
		cur := ui.NewSignal[*filetree.State](&a)

		h := testkit.New(t, func() {
			filetree.FileTree(nil, filetree.Options{
				StateFunc: cur.Get,
				Search:    true,
			})
		}, testkit.WithSize(460, 320))
		h.SetLocale("en")

		clickControl(t, h, "Search loaded names or paths")
		h.Key(ui.Ctrl, ui.KeyA)

		// Swap A -> B and type inside the SAME outer batch (before Watch flushes).
		runInBatch(func() {
			cur.Set(&b)
			h.Type("Z")
		})
		h.Frame()
		if a.Query != "alpha" {
			t.Fatalf("same-batch search edit wrote to departed state A: %q", a.Query)
		}
		if b.Query != "beta" {
			t.Fatalf("same-batch stale search edit contaminated state B: %q", b.Query)
		}
		// Stale non-empty selection from state A must be collapsed after swap:
		// copying now must not copy any stale selection from the departed draft.
		h.SetClipboard("sentinel")
		h.Key(ui.Ctrl, ui.KeyC)
		if got := h.Clipboard(); got != "sentinel" {
			t.Fatalf("stale search selection survived same-batch swap: clipboard=%q", got)
		}

		// Swap B -> nil inside same batch and type.
		clickControl(t, h, "Search loaded names or paths")
		h.Key(ui.Ctrl, ui.KeyA)
		runInBatch(func() {
			cur.Set(nil)
			h.Type("W")
		})
		h.Frame()
		if b.Query != "beta" {
			t.Fatalf("same-batch B->nil search edit mutated B: %q", b.Query)
		}
	})

	// 2. Rename draft edit & confirm inside same reactive batch as StateFunc A -> B.
	t.Run("rename-batch-swap", func(t *testing.T) {
		a := outlineTestTree()
		b := outlineTestTree()
		cur := ui.NewSignal[*filetree.State](&a)
		var actions []filetree.FileTreeActionRequest
		h := testkit.New(t, func() {
			filetree.FileTree(nil, filetree.Options{
				StateFunc: cur.Get,
				OnAction:  func(q filetree.FileTreeActionRequest) { actions = append(actions, q) },
			})
		}, testkit.WithSize(460, 320))
		h.SetLocale("en")

		clickControl(t, h, "one.go")
		h.Key(0, ui.KeyF2)
		h.Frame()
		h.Type("renamed")
		h.Key(ui.Ctrl, ui.KeyA)

		// Mid-batch A -> B -> A reversal: typing/Enter while StateFunc points at B
		// must neither emit OnAction nor contaminate A's retained draft ("renamed.go"),
		// and must collapse the stale selection.
		runInBatch(func() {
			cur.Set(&b)
			h.Type("X")
			h.Key(0, ui.KeyEnter)
			cur.Set(&a)
		})
		h.Frame()
		if len(actions) != 0 {
			t.Fatalf("same-batch A->B->A rename emitted %d stale actions", len(actions))
		}
		h.SetClipboard("sentinel")
		h.Key(ui.Ctrl, ui.KeyC)
		if got := h.Clipboard(); got != "sentinel" {
			t.Fatalf("stale rename selection survived mid-batch swap: clipboard=%q", got)
		}
		// Cleanly submitting on A now must submit the untouched "renamed.go" draft.
		h.Key(0, ui.KeyEnter)
		h.Frame()
		if len(actions) != 1 || actions[0].Name != "renamed.go" {
			t.Fatalf("state A draft was corrupted during mid-batch swap: actions=%+v", actions)
		}
		a.ResolveAction(actions[0], "")
		a.CancelEdit()
		h.Frame()

		// Now stay on B after mid-batch A -> B + Type + Enter: zero new actions, no editor on B.
		clickControl(t, h, "one.go")
		h.Key(0, ui.KeyF2)
		h.Frame()
		h.Type("second")
		h.Key(ui.Ctrl, ui.KeyA)
		runInBatch(func() {
			cur.Set(&b)
			h.Type("Y")
			h.Key(0, ui.KeyEnter)
		})
		h.Frame()
		if len(actions) != 1 {
			t.Fatalf("same-batch A->B swap emitted stale rename actions: %+v", actions)
		}
		if _, hasBEdit := h.Find("Confirm"); hasBEdit {
			t.Fatal("same-batch rename leaked editor into state B")
		}

		// A -> nil inside same batch must also emit zero new actions.
		cur.Set(&a)
		h.Frame()
		clickControl(t, h, "one.go")
		h.Key(0, ui.KeyF2)
		h.Frame()
		h.Type("third")
		runInBatch(func() {
			cur.Set(nil)
			h.Type("Z")
			h.Key(0, ui.KeyEnter)
		})
		h.Frame()
		if len(actions) != 1 {
			t.Fatalf("same-batch A->nil rename emitted stale actions: %+v", actions)
		}
	})

	// 3. Toolbar Refresh release inside same reactive batch as StateFunc A -> B.
	t.Run("toolbar-batch-swap", func(t *testing.T) {
		a := outlineTestTree()
		b := outlineTestTree()
		a.Ref.Session = "A"
		b.Ref.Session = "B"
		cur := ui.NewSignal[*filetree.State](&a)
		refreshes := 0
		h := testkit.New(t, func() {
			filetree.FileTree(nil, filetree.Options{
				StateFunc: cur.Get,
				OnRefresh: func(filetree.FileRef) { refreshes++ },
			})
		}, testkit.WithSize(460, 320))
		h.SetLocale("en")

		rBtn, ok := h.Find("Refresh files")
		if !ok {
			t.Fatal("missing Refresh files button")
		}
		p := ui.Point{X: rBtn.X + rBtn.W/2, Y: rBtn.Y + rBtn.H/2}
		h.PressButton(p, 0, 1)
		runInBatch(func() {
			cur.Set(&b)
			h.ReleaseButton(p, 0)
		})
		h.Frame()
		if refreshes != 0 {
			t.Fatalf("same-batch toolbar release triggered %d stale refreshes", refreshes)
		}
	})
}

func TestFileTreeCanMoveRevokingReadOnlyOnFinalDropCancelsMove(t *testing.T) {
	st := outlineTestTree()
	readOnly := ui.NewSignal(false)
	revokeOnNext := false
	var actions []filetree.FileTreeActionRequest

	h := testkit.New(t, func() {
		filetree.FileTree(&st, filetree.Options{
			Height:       260,
			ReadOnlyFunc: readOnly.Get,
			CanMove: func([]filetree.Item, filetree.Item) bool {
				if revokeOnNext {
					readOnly.Set(true)
				}
				return true
			},
			OnAction: func(q filetree.FileTreeActionRequest) { actions = append(actions, q) },
		})
	}, testkit.WithSize(460, 320))
	h.SetLocale("en")

	from, ok1 := h.Find("one.go")
	to, ok2 := h.Find("docs")
	if !ok1 || !ok2 {
		t.Fatal("missing drag endpoints")
	}
	pFrom := ui.Point{X: from.X + 40, Y: from.Y + from.H/2}
	pTo := ui.Point{X: to.X + 40, Y: to.Y + to.H/2}

	pressAt(h, pFrom.X, pFrom.Y)
	moveAt(h, pFrom.X+15, pFrom.Y)
	moveAt(h, pTo.X, pTo.Y)
	// Revoke write permission strictly during the final drop CanMove check.
	revokeOnNext = true
	releaseAt(h, pTo.X, pTo.Y)
	if len(actions) != 0 {
		t.Fatalf("revoked ReadOnlyFunc inside final CanMove still emitted action: %+v", actions)
	}
	// Verify no pending operation was left behind (Request works once writable again).
	revokeOnNext = false
	readOnly.Set(false)
	h.Frame()
	pressAt(h, pFrom.X, pFrom.Y)
	moveAt(h, pFrom.X+15, pFrom.Y)
	moveAt(h, pTo.X, pTo.Y)
	releaseAt(h, pTo.X, pTo.Y)
	if len(actions) != 1 || actions[0].Action != filetree.FileTreeMove {
		t.Fatalf("subsequent drag after restoring ReadOnlyFunc failed: %+v", actions)
	}
}

func TestFileTreeHoverTrailingCallerButtonGuards(t *testing.T) {
	a := outlineTestTree()
	b := outlineTestTree()
	a.Ref.Session = "A"
	b.Ref.Session = "B"
	cur := ui.NewSignal[*filetree.State](&a)
	ancDisabled := ui.NewSignal(false)
	disabledSig := ui.NewSignal(false)
	var hits []string

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill)).Disabled(ancDisabled).Children(func() {
			filetree.FileTree(nil, filetree.Options{
				StateFunc:    cur.Get,
				DisabledFunc: disabledSig.Get,
				HideHeader:   true,
				Height:       240,
				HoverTrailing: func(item filetree.Item) bool {
					if item.ID != "one" {
						return false
					}
					button.IconButton("Quick one", icons.Plus(), button.Style{
						Variant: button.Quiet,
						Size:    button.Small,
					}).OnClick(func() {
						hits = append(hits, item.Ref.Session)
					})
					return true
				},
			})
		})
	}, testkit.WithSize(420, 280))
	h.SetLocale("en")

	row, ok := h.AccessByRole(ui.RoleTreeItem, "one.go")
	if !ok {
		t.Fatal("missing one.go")
	}
	moveAt(h, row.Bounds.X+60, row.Bounds.Y+row.Bounds.H/2)
	h.Frame()
	btnR, ok := h.Find("Quick one")
	if !ok {
		t.Fatal("missing HoverTrailing caller button")
	}
	pBtn := ui.Point{X: btnR.X + btnR.W/2, Y: btnR.Y + btnR.H/2}

	// 1. Zero-frame Options.DisabledFunc flip blocks caller button click at overlay level.
	moveAt(h, pBtn.X, pBtn.Y)
	h.PressButton(pBtn, 0, 1)
	disabledSig.Set(true)
	h.ReleaseButton(pBtn, 0)
	disabledSig.Set(false)
	h.SettleFrames(2)
	if len(hits) != 0 {
		t.Fatalf("zero-frame DisabledFunc triggered HoverTrailing button: %v", hits)
	}

	// 2. External ancestor Disabled(true) hides HoverTrailing after frame and blocks clicks.
	ancDisabled.Set(true)
	h.SettleFrames(2)
	if _, stillVisible := h.Find("Quick one"); stillVisible {
		t.Fatal("HoverTrailing remained visible while ancestor was disabled")
	}
	ancDisabled.Set(false)
	h.SettleFrames(2)

	// 3. Secondary/middle capture steal blocks caller button click (buttons 1 & 2,
	// non-primary released last).
	for _, stealBtn := range []int{1, 2} {
		moveAt(h, row.Bounds.X+60, row.Bounds.Y+row.Bounds.H/2)
		h.Frame()
		btnR, ok = h.Find("Quick one")
		if !ok {
			t.Fatal("missing HoverTrailing button after re-hover")
		}
		pBtn = ui.Point{X: btnR.X + btnR.W/2, Y: btnR.Y + btnR.H/2}
		pOther := ui.Point{X: row.Bounds.X + 40, Y: row.Bounds.Y + row.Bounds.H/2}
		h.PressButton(pOther, 0, 1)
		h.PressButton(pBtn, stealBtn, 1)
		h.ReleaseButton(pBtn, 0)
		h.ReleaseButton(pBtn, stealBtn)
		if len(hits) != 0 {
			t.Fatalf("capture steal (btn=%d) triggered HoverTrailing button: %v", stealBtn, hits)
		}
	}

	// 4. Normal click fires on state A, then StateFunc swap to B cleanly isolates.
	moveAt(h, row.Bounds.X+60, row.Bounds.Y+row.Bounds.H/2)
	h.Frame()
	clickControl(t, h, "Quick one")
	if len(hits) != 1 || hits[0] != "A" {
		t.Fatalf("expected [A], got %v", hits)
	}
	cur.Set(&b)
	h.Frame()
	moveAt(h, row.Bounds.X+60, row.Bounds.Y+row.Bounds.H/2)
	h.Frame()
	clickControl(t, h, "Quick one")
	if len(hits) != 2 || hits[1] != "B" {
		t.Fatalf("StateFunc swap did not isolate HoverTrailing: %v", hits)
	}
}

func TestFileTreeArrowAndTrailingClickDoNotSwallowNextFolderBodyClick(t *testing.T) {
	src := &filetree.FileNode{
		ID: "src", Name: "src", Path: "/src", Directory: true, Loaded: true, Expanded: false,
		Children: []*filetree.FileNode{{ID: "one", Name: "one.go", Path: "/src/one.go"}},
	}
	st := filetree.State{Nodes: []*filetree.FileNode{src}}
	btnClicks := 0
	h := testkit.New(t, func() {
		filetree.FileTree(&st, filetree.Options{
			HideHeader:    true,
			TrailingWidth: 80,
			Trailing: func(item filetree.Item) {
				if item.ID == "src" {
					ui.Button("Act").OnClick(func() { btnClicks++ })
				}
			},
		})
	}, testkit.WithSize(420, 260))

	rSrc, ok := h.AccessByRole(ui.RoleTreeItem, "src")
	if !ok {
		t.Fatal("missing src")
	}
	// 1. Click disclosure arrow -> expands src.
	clickAt(h, rSrc.Bounds.X+15, rSrc.Bounds.Y+rSrc.Bounds.H/2)
	if !src.Expanded {
		t.Fatal("arrow click did not expand src")
	}
	// Immediately click directory body -> MUST collapse on the very first click.
	clickAt(h, rSrc.Bounds.X+80, rSrc.Bounds.Y+rSrc.Bounds.H/2)
	if src.Expanded {
		t.Fatal("stale arrowPressed flag swallowed the next directory body click")
	}

	// 2. Click trailing button -> fires button without expanding src.
	clickControl(t, h, "Act")
	if btnClicks != 1 || src.Expanded {
		t.Fatalf("trailing button click unexpected: clicks=%d expanded=%t", btnClicks, src.Expanded)
	}
	// Immediately click directory body -> MUST expand on the very first click.
	clickAt(h, rSrc.Bounds.X+80, rSrc.Bounds.Y+rSrc.Bounds.H/2)
	if !src.Expanded {
		t.Fatal("stale innerControlPressed flag swallowed the next directory body click")
	}
}

func TestFileTreeStaleHoverPostDoesNotClearNewInstance(t *testing.T) {
	st := outlineTestTree()
	ver := ui.NewSignal(1)
	h := testkit.New(t, func() {
		filetree.FileTree(&st, filetree.Options{
			HideHeader: true,
			Height:     240,
			HoverTrailingFunc: func() func(filetree.Item) bool {
				v := ver.Get()
				return func(item filetree.Item) bool {
					if item.ID != "one" {
						return false
					}
					ui.Button(fmt.Sprintf("Hover v%d", v)).OnClick(func() {})
					return true
				}
			},
		})
	}, testkit.WithSize(420, 280))

	rOne, ok := h.AccessByRole(ui.RoleTreeItem, "one.go")
	if !ok {
		t.Fatal("missing one.go")
	}
	moveAt(h, rOne.Bounds.X+80, rOne.Bounds.Y+rOne.Bounds.H/2)
	h.Frame()
	b1, ok := h.Find("Hover v1")
	if !ok {
		t.Fatal("missing initial Hover v1 overlay")
	}
	// Move pointer onto Hover v1 overlay, then replace HoverTrailingFunc so v1 unmounts
	// and v2 mounts under the same key while leaving/re-entering before deferred Posts run.
	moveAt(h, b1.X+b1.W/2, b1.Y+b1.H/2)
	ver.Set(2)
	h.Frame()
	moveAt(h, rOne.Bounds.X+80, rOne.Bounds.Y+rOne.Bounds.H/2)
	h.Frame()
	if _, ok := h.Find("Hover v2"); !ok {
		t.Fatal("stale hover cleanup cleared newly mounted HoverTrailing instance")
	}
}

func TestFileTreeSiblingRowUpdatePreservesTrailingInputFocusAndSelection(t *testing.T) {
	st := filetree.State{Nodes: []*filetree.FileNode{
		{ID: "a", Name: "a.go", Path: "/a.go"},
		{ID: "b", Name: "b.go", Path: "/b.go"},
	}}
	row2Val := ui.NewSignal("keep me")
	row2Mounts := 0
	h := testkit.New(t, func() {
		filetree.FileTree(&st, filetree.Options{
			HideHeader:    true,
			Height:        220,
			TrailingWidth: 120,
			Trailing: func(item filetree.Item) {
				if item.ID == "b" {
					row2Mounts++
					ui.TextInput(row2Val).Label("Row2 Input")
				}
			},
		})
	}, testkit.WithSize(460, 260))

	clickControl(t, h, "Row2 Input")
	h.Key(ui.Ctrl, ui.KeyA)
	if !h.Focused("Row2 Input") {
		t.Fatal("Row2 Input not focused")
	}
	mountsBefore := row2Mounts

	// Update sibling row 1's status and name; row 2's trailing input must keep
	// its exact mount instance, focus, and text selection intact.
	st.Nodes[0].Status = "M"
	st.Nodes[0].Name = "a_changed.go"
	st.Invalidate()
	h.Frame()

	if row2Mounts != mountsBefore {
		t.Fatalf("sibling row update rebuilt Row2 trailing input: mounts %d -> %d", mountsBefore, row2Mounts)
	}
	if !h.Focused("Row2 Input") {
		t.Fatal("sibling row update dropped focus from Row2 Input")
	}
	h.SetClipboard("")
	h.Key(ui.Ctrl, ui.KeyC)
	if h.Clipboard() != "keep me" {
		t.Fatalf("sibling row update lost Row2 Input selection: clipboard=%q", h.Clipboard())
	}
}

func TestFileTreeReduceMotionFuncOverridesStaticTrue(t *testing.T) {
	target := &filetree.FileNode{ID: "t", Name: "target.go", Path: "/target.go"}
	st := filetree.State{Ref: fileTestRef(), Nodes: []*filetree.FileNode{target}}
	targetItem := st.Item(target)
	dynReduced := ui.NewSignal(false)
	revealSeq := ui.NewSignal[uint64](0)

	h := testkit.New(t, func() {
		filetree.FileTree(&st, filetree.Options{
			HideHeader:       true,
			Height:           180,
			ReduceMotion:     true, // Static true MUST be overridden by non-nil ReduceMotionFunc!
			ReduceMotionFunc: dynReduced.Get,
			Active:           targetItem,
			RevealSeqFunc:    revealSeq.Get,
			RevealHighlight:  true,
		})
	}, testkit.WithSize(320, 220), testkit.WithPreferences(ui.Preferences{ReduceMotion: false}))
	h.Frame()

	revealSeq.Set(1)
	h.Frame()
	if h.Timers() == 0 && !h.FrameRequested() {
		t.Fatal("ReduceMotionFunc(false) did not override static ReduceMotion: true to arm reveal sweep")
	}

	// Flipping ReduceMotionFunc to true immediately stops the sweep with zero timers.
	dynReduced.Set(true)
	h.Frame()
	if h.Timers() != 0 || h.FrameRequested() {
		t.Fatalf("ReduceMotionFunc(true) left timers=%d frameReq=%t", h.Timers(), h.FrameRequested())
	}
	h.Advance(50 * time.Millisecond)
	if h.Timers() != 0 || h.FrameRequested() {
		t.Fatalf("ReduceMotionFunc(true) rescheduled sweep: timers=%d frameReq=%t", h.Timers(), h.FrameRequested())
	}
}

func TestFileTreeEqualLengthDirectorySwapSyncsHostAndReads(t *testing.T) {
	aa := &filetree.FileNode{
		ID: "aa", Name: "aa", Path: "/aa", Directory: true, Loaded: true, Expanded: true,
		Children: []*filetree.FileNode{{ID: "f1", Name: "f1.go", Path: "/aa/f1.go"}},
	}
	bb := &filetree.FileNode{
		ID: "bb", Name: "bb", Path: "/bb", Directory: true, Loaded: false, Expanded: false,
	}
	st := filetree.State{Ref: fileTestRef(), Nodes: []*filetree.FileNode{aa, bb}}
	var reads []string
	h := testkit.New(t, func() {
		filetree.FileTree(&st, filetree.Options{
			HideHeader: true,
			Height:     220,
			Read:       func(r filetree.FileTreeRead) { reads = append(reads, r.Node) },
		})
	}, testkit.WithSize(360, 260))

	// Collapse /aa and expand /bb (equal ID length 2, equal path length 3) via keyboard arrows.
	clickControl(t, h, "aa")
	h.Key(0, ui.KeyLeft)
	h.Key(0, ui.KeyDown)
	h.Key(0, ui.KeyRight)
	if aa.Expanded || !bb.Expanded {
		t.Fatalf("equal-length swap failed to sync host Expanded: aa=%t bb=%t", aa.Expanded, bb.Expanded)
	}
	if len(reads) != 1 || reads[0] != "bb" {
		t.Fatalf("expected Read for bb, got %v", reads)
	}
	// Replace rebuild preserves synced expansion consistently.
	nextAA := &filetree.FileNode{ID: "aa", Name: "aa", Path: "/aa", Directory: true, Loaded: true}
	nextBB := &filetree.FileNode{ID: "bb", Name: "bb", Path: "/bb", Directory: true, Loaded: true, Children: []*filetree.FileNode{{ID: "f2", Name: "f2.go", Path: "/bb/f2.go"}}}
	st.Replace([]*filetree.FileNode{nextAA, nextBB})
	h.Frame()
	if nextAA.Expanded || !nextBB.Expanded || !h.HasText("f2.go") {
		t.Fatalf("post-Replace state inconsistent: aa=%t bb=%t f2=%t", nextAA.Expanded, nextBB.Expanded, h.HasText("f2.go"))
	}
}
