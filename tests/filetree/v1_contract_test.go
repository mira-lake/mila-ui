package filetree_test

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/filetree"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestFileTreeMultiRefAndDuplicateIDKeyCollisionSafety(t *testing.T) {
	// Combine three tricky collisions in one snapshot:
	// 1. Default ref node with ID="dup", Path="/a/dup.go"
	// 2. Default ref node with same ID="dup", different Path="/b/dup.go"
	// 3. Mounted ref node with same ID="dup", same Path="/a/dup.go", distinct Source="mounted"
	// 4. Node with NUL/colon characters in ID to ensure separator encoding never collides.
	aDup := &filetree.FileNode{ID: "dup", Name: "dup-a.go", Path: "/a/dup.go"}
	bDup := &filetree.FileNode{ID: "dup", Name: "dup-b.go", Path: "/b/dup.go"}
	mDup := &filetree.FileNode{
		ID: "dup", Name: "dup-mounted.go", Path: "/a/dup.go",
		Ref: filetree.FileRef{Source: "mounted", Window: "w1", Root: "/mnt"},
	}
	weird := &filetree.FileNode{ID: "\x000:3:dup", Name: "weird.go", Path: "/weird.go"}
	destDefault := &filetree.FileNode{ID: "dest", Name: "dest-default", Path: "/dest", Directory: true, Loaded: true}
	destMounted := &filetree.FileNode{
		ID: "dest", Name: "dest-mounted", Path: "/dest", Directory: true, Loaded: true,
		Ref: filetree.FileRef{Source: "mounted", Window: "w1", Root: "/mnt"},
	}

	st := filetree.State{
		Ref:   fileTestRef(),
		Nodes: []*filetree.FileNode{aDup, bDup, mDup, weird, destDefault, destMounted},
	}

	var activated []filetree.Item
	h := testkit.New(t, func() {
		filetree.FileTree(&st, filetree.Options{
			Label:      prop.Str("MultiRef"),
			HideHeader: true,
			Multiple:   true,
			OnActivate: func(item filetree.Item, _ bool) { activated = append(activated, item) },
		})
	}, testkit.WithSize(440, 320))

	// Select all three colliding "dup" nodes + the weird-ID node simultaneously.
	clickControl(t, h, "dup-a.go")
	clickWith(t, h, ui.Ctrl, "dup-b.go")
	clickWith(t, h, ui.Ctrl, "dup-mounted.go")
	clickWith(t, h, ui.Ctrl, "weird.go")

	want := []filetree.Item{st.Item(aDup), st.Item(bDup), st.Item(mDup), st.Item(weird)}
	if got := st.Selection(); !slices.Equal(got, want) {
		t.Fatalf("multi-ref selection = %+v, want %+v", got, want)
	}

	// Cross-source CanMove must reject moving a mounted node into a default directory
	// and accept moving a mounted node into a mounted directory of the same source.
	if st.CanMove([]filetree.Item{st.Item(mDup)}, st.Item(destDefault)) {
		t.Fatal("CanMove accepted cross-source move from mounted to default")
	}
	if !st.CanMove([]filetree.Item{st.Item(mDup)}, st.Item(destMounted)) {
		t.Fatal("CanMove rejected same-source move within mounted source")
	}

	// Activating mounted node reports its exact FileRef without colliding with default nodes.
	activated = nil
	clickControl(t, h, "dup-mounted.go")
	if len(activated) != 1 || activated[0] != st.Item(mDup) {
		t.Fatalf("activated = %+v, want %+v", activated, st.Item(mDup))
	}

	// In-place rename on mounted node (unique StableKey within mounted source) preserves selection.
	mDup.Name, mDup.Path = "dup-mounted-renamed.go", "/a/dup-mounted-renamed.go"
	st.Invalidate()
	h.Frame()
	if got := st.Selection(); !slices.Equal(got, []filetree.Item{st.Item(mDup)}) {
		t.Fatalf("mounted rename selection = %+v, want [%+v]", got, st.Item(mDup))
	}
}

func TestFileTreeLocatePreservesQueryAndMultiSelection(t *testing.T) {
	deep := &filetree.FileNode{ID: "deep", Name: "deep.go", Path: "/pkg/deep.go"}
	pkg := &filetree.FileNode{
		ID: "pkg", Name: "pkg", Path: "/pkg", Directory: true, Loaded: true, Expanded: false,
		Children: []*filetree.FileNode{deep},
	}
	a := &filetree.FileNode{ID: "a", Name: "alpha.go", Path: "/alpha.go"}
	b := &filetree.FileNode{ID: "b", Name: "beta.go", Path: "/beta.go"}

	st := filetree.State{
		Ref:   fileTestRef(),
		Nodes: []*filetree.FileNode{a, b, pkg},
	}
	reads := 0
	h := testkit.New(t, func() {
		filetree.FileTree(&st, filetree.Options{
			Label:      prop.Str("Files"),
			HideHeader: true,
			Multiple:   true,
			Height:     220,
			Read:       func(filetree.FileTreeRead) { reads++ },
		})
	}, testkit.WithSize(360, 260), testkit.WithMode(theme.AppearanceDark))
	h.Frame()

	// Build a multi-selection [alpha.go, beta.go].
	clickControl(t, h, "alpha.go")
	clickWith(t, h, ui.Ctrl, "beta.go")
	wantSel := []filetree.Item{st.Item(a), st.Item(b)}
	if got := st.Selection(); !slices.Equal(got, wantSel) {
		t.Fatalf("initial multi-selection = %+v, want %+v", got, wantSel)
	}

	// Locate(deep, false) expands pkg with zero reads, zero timers, and preserves multi-selection.
	st.Locate(st.Item(deep), false)
	h.Frame()
	if !pkg.Expanded || !h.HasText("deep.go") {
		t.Fatalf("Locate(deep, false) did not expand ancestor: expanded=%t visible=%t", pkg.Expanded, h.HasText("deep.go"))
	}
	if reads != 0 {
		t.Fatalf("Locate triggered %d reads, want 0", reads)
	}
	if h.Timers() != 0 || h.FrameRequested() {
		t.Fatalf("Locate(deep, false) scheduled frames/timers: timers=%d frameReq=%t", h.Timers(), h.FrameRequested())
	}
	if got := st.Selection(); !slices.Equal(got, wantSel) {
		t.Fatalf("Locate overwrote multi-selection: got %+v, want %+v", got, wantSel)
	}

	// LocateActive(true) under a matching query preserves both query and multi-selection and arms highlight.
	st.SetQuery("deep")
	st.SetActive(st.Item(deep))
	st.LocateActive(true)
	h.Frame()
	if st.Query != "deep" {
		t.Fatalf("LocateActive cleared Query: got %q", st.Query)
	}
	if got := st.Selection(); !slices.Equal(got, wantSel) {
		t.Fatalf("LocateActive overwrote multi-selection: got %+v, want %+v", got, wantSel)
	}
	if h.Timers() == 0 && !h.FrameRequested() {
		t.Fatal("LocateActive(true) did not arm highlight sweep")
	}
	h.Advance(600 * time.Millisecond)
	if h.Timers() != 0 || h.FrameRequested() {
		t.Fatalf("LocateActive(true) did not settle: timers=%d frameReq=%t", h.Timers(), h.FrameRequested())
	}
}

func TestFileTreeSetActiveWithAutoRevealAndReactiveGetters(t *testing.T) {
	deep := &filetree.FileNode{ID: "deep", Name: "deep.go", Path: "/pkg/deep.go"}
	pkg := &filetree.FileNode{
		ID: "pkg", Name: "pkg", Path: "/pkg", Directory: true, Loaded: true, Expanded: false,
		Children: []*filetree.FileNode{deep},
	}
	a := &filetree.FileNode{ID: "a", Name: "a.go", Path: "/a.go"}
	st := filetree.State{
		Ref:   fileTestRef(),
		Nodes: []*filetree.FileNode{a, pkg},
	}

	var activeSeen filetree.Item
	var compactSeen bool
	var sortSeen filetree.FileTreeSort
	h := testkit.New(t, func() {
		ui.Effect(func() {
			activeSeen = st.Active()
			compactSeen = st.Compact()
			sortSeen = st.Sort()
		})
		filetree.FileTree(&st, filetree.Options{HideHeader: true, Height: 220})
	}, testkit.WithSize(360, 260))

	clickControl(t, h, "a.go")
	moveAt(h, 1, 1) // clear row tooltip hover delay timer
	h.Frame()
	st.SetAutoReveal(true)
	st.SetCompact(true)
	st.SetSort(filetree.FileTreeSortName)
	st.SetActive(st.Item(deep))
	h.Frame()

	if !pkg.Expanded || !h.HasText("deep.go") {
		t.Fatal("SetActive with AutoReveal enabled did not locate deep.go")
	}
	if st.Selected != "a" {
		t.Fatalf("SetActive with AutoReveal overwrote selection: got %q, want a", st.Selected)
	}
	if activeSeen != st.Item(deep) || !compactSeen || sortSeen != filetree.FileTreeSortName {
		t.Fatalf("reactive getters missed updates: active=%+v compact=%t sort=%v", activeSeen, compactSeen, sortSeen)
	}
	if h.Animating() || h.Timers() != 0 || h.FrameRequested() {
		t.Fatalf("SetActive AutoReveal scheduled unexpected sweep: animating=%t timers=%d frameReq=%t", h.Animating(), h.Timers(), h.FrameRequested())
	}
}

func TestFileTreePostPruneKeyNonReuseAndSearchUndo(t *testing.T) {
	t.Run("PostPruneSameIDDifferentPathRebuildsTrailing", func(t *testing.T) {
		nodes := make([]*filetree.FileNode, 0, 72)
		nodes = append(nodes, &filetree.FileNode{ID: "target", Name: "old.go", Path: "/old/target.go"})
		for i := range 70 {
			nodes = append(nodes, &filetree.FileNode{
				ID:   fmt.Sprintf("n%d", i),
				Name: fmt.Sprintf("f%d.go", i),
				Path: fmt.Sprintf("/f%d.go", i),
			})
		}
		st := filetree.State{Ref: fileTestRef(), Nodes: nodes}
		var clickedPaths []string
		h := testkit.New(t, func() {
			filetree.FileTree(&st, filetree.Options{
				HideHeader: true,
				Height:     240,
				Trailing: func(it filetree.Item) {
					ui.Button("Act").OnClick(func() { clickedPaths = append(clickedPaths, it.Ref.Path) })
				},
			})
		}, testkit.WithSize(360, 260))

		// Same-batch clear -> Selection() (triggers prune on >64 keys) -> reload
		// with same bare ID "target" at a brand new path.
		st.Nodes = nil
		_ = st.Selection()
		st.Nodes = []*filetree.FileNode{{ID: "target", Name: "new.go", Path: "/new/target.go"}}
		st.Replace(st.Nodes)
		h.Frame()

		h.MustClick("Act")
		if !slices.Equal(clickedPaths, []string{"/new/target.go"}) {
			t.Fatalf("stale Trailing closure reused after prune: got %v, want [/new/target.go]", clickedPaths)
		}
	})

	t.Run("SearchNativeUndoSyncsQuery", func(t *testing.T) {
		st := filetree.State{
			Ref: fileTestRef(),
			Nodes: []*filetree.FileNode{
				{ID: "a", Name: "alpha.go", Path: "/alpha.go"},
				{ID: "b", Name: "beta.go", Path: "/beta.go"},
			},
		}
		h := testkit.New(t, func() {
			filetree.FileTree(&st, filetree.Options{Search: true, Height: 220})
		}, testkit.WithSize(360, 260))
		h.SetLocale("en")

		clickControl(t, h, "Search loaded names or paths")
		h.Type("beta")
		h.Frame()
		if st.Query != "beta" || h.HasText("alpha.go") {
			t.Fatalf("search filter failed: query=%q hasAlpha=%t", st.Query, h.HasText("alpha.go"))
		}
		h.Key(ui.Cmd, ui.KeyZ)
		h.Frame()
		if st.Query != "" || !h.HasText("alpha.go") {
			t.Fatalf("native undo did not sync filetree search query: query=%q hasAlpha=%t", st.Query, h.HasText("alpha.go"))
		}
	})
}
