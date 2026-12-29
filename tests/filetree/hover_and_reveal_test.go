package filetree_test

import (
	"fmt"
	"image"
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

func ftCloneRect(img *image.RGBA, r ui.Rect) []byte {
	x0 := max(img.Bounds().Min.X, int(r.X))
	y0 := max(img.Bounds().Min.Y, int(r.Y))
	x1 := min(img.Bounds().Max.X, int(r.X+r.W))
	y1 := min(img.Bounds().Max.Y, int(r.Y+r.H))
	if x1 <= x0 || y1 <= y0 {
		return nil
	}
	out := make([]byte, 0, (x1-x0)*(y1-y0)*4)
	for y := y0; y < y1; y++ {
		off := img.PixOffset(x0, y)
		out = append(out, img.Pix[off:off+(x1-x0)*4]...)
	}
	return out
}

func ftMaxDiff(a, b []byte) int {
	n := min(len(a), len(b))
	best := 0
	for i := 0; i < n; i++ {
		d := int(a[i]) - int(b[i])
		if d < 0 {
			d = -d
		}
		if d > best {
			best = d
		}
	}
	return best
}

func ftCountDistinctFrom(img *image.RGBA, r ui.Rect, bg [3]uint8, threshold int) int {
	x0 := max(img.Bounds().Min.X, int(r.X))
	y0 := max(img.Bounds().Min.Y, int(r.Y))
	x1 := min(img.Bounds().Max.X, int(r.X+r.W))
	y1 := min(img.Bounds().Max.Y, int(r.Y+r.H))
	count := 0
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			px := img.RGBAAt(x, y)
			dr := int(px.R) - int(bg[0])
			dg := int(px.G) - int(bg[1])
			db := int(px.B) - int(bg[2])
			if dr < 0 {
				dr = -dr
			}
			if dg < 0 {
				dg = -dg
			}
			if db < 0 {
				db = -db
			}
			if max(dr, max(dg, db)) >= threshold {
				count++
			}
		}
	}
	return count
}

func TestStateIsDirectory(t *testing.T) {
	var nilState *filetree.State
	if nilState.IsDirectory(filetree.Item{ID: "x"}) {
		t.Fatal("nil State.IsDirectory returned true")
	}
	dir := &filetree.FileNode{ID: "dir", Name: "src", Path: "/src", Directory: true, Loaded: true}
	file := &filetree.FileNode{ID: "file", Name: "main.go", Path: "/src/main.go"}
	dir.Children = []*filetree.FileNode{file}
	st := filetree.State{Ref: fileTestRef(), Nodes: []*filetree.FileNode{dir}}

	if st.IsDirectory(filetree.Item{}) {
		t.Fatal("zero item reported as directory")
	}
	if !st.IsDirectory(st.Item(dir)) {
		t.Fatal("directory item returned false")
	}
	if st.IsDirectory(st.Item(file)) {
		t.Fatal("file item returned true")
	}
	if st.IsDirectory(filetree.Item{Ref: st.Ref, ID: "missing"}) {
		t.Fatal("unknown item returned true")
	}
}

func TestHoverTrailingPointerIsolationAccessoriesAndRTL(t *testing.T) {
	dirNode := &filetree.FileNode{
		ID: "dir", Name: "src", Path: "/src", Directory: true, Loaded: true, Expanded: true,
		ContainsChanges: true,
		Children: []*filetree.FileNode{
			{ID: "a", Name: "a.go", Path: "/src/a.go"},
			{
				ID: "b", Name: "b.go", Path: "/src/b.go",
				Modified: true, ReadOnly: true,
				Status: "M", StatusLabel: "Modified status", StatusTone: filetree.FileTreeStatusWarning,
			},
			{
				ID: "c", Name: "c.go", Path: "/src/c.go",
				Loading: true, Status: "M", StatusLabel: "Loading status", StatusTone: filetree.FileTreeStatusWarning,
			},
		},
	}
	st := filetree.State{Ref: fileTestRef(), Nodes: []*filetree.FileNode{dirNode}}
	var hoveredActions []string
	var activations int
	var opens int
	var structuralActions int
	withPermanentTrailing := ui.NewSignal(false)
	disabledTree := ui.NewSignal(false)

	h := testkit.New(t, func() {
		ui.DynamicOn(withPermanentTrailing.Get, func(withTrailing bool) {
			opts := filetree.Options{
				Label:             prop.Str("Files"),
				HideHeader:        true,
				FitContent:        true,
				AllowExternalDrag: prop.True,
				OnAction:          func(filetree.FileTreeActionRequest) { structuralActions++ },
				OnActivate:        func(filetree.Item, bool) { activations++ },
				OnOpen:            func(filetree.FileRef) { opens++ },
				TrailingWidth:     52,
				HoverTrailing: func(item filetree.Item) bool {
					if st.IsDirectory(item) {
						return false
					}
					button.IconButton("Attach "+item.ID, icons.Plus(), button.Style{
						Variant: button.Quiet, Size: button.Mini}).Style(s.Width(22), s.Height(22)).OnClick(func() {
						hoveredActions = append(hoveredActions, item.ID)
					})
					return true
				},
			}
			if withTrailing {
				opts.Trailing = func(item filetree.Item) {
					ui.Text("tag-" + item.ID).Style(s.SingleLine(true))
				}
			}
			filetree.FileTree(&st, opts).Disabled(disabledTree.Get)
		})
	}, testkit.WithSize(340, 220), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()
	h.Frame()

	// Nothing revealed before hover.
	if _, ok := h.Find("Attach b"); ok {
		t.Fatal("HoverTrailing rendered before hovering row")
	}

	// Capture directory ContainsChanges yellow dot before hover, hover directory, ensure dot stays visible.
	dirRow, ok := h.AccessByRole(ui.RoleTreeItem, "src · Contains changed files")
	if !ok {
		t.Fatal("missing src directory row")
	}
	dotSlot := ui.Rect{X: dirRow.Bounds.X + dirRow.Bounds.W - 32, Y: dirRow.Bounds.Y + 4, W: 24, H: dirRow.Bounds.H - 8}
	moveAt(h, dirRow.Bounds.X+60, dirRow.Bounds.Y+dirRow.Bounds.H/2)
	h.Frame()
	if _, ok := h.Find("Attach dir"); ok {
		t.Fatal("directory returned false from HoverTrailing yet rendered action")
	}
	dirBgPx := h.Image().RGBAAt(int(dirRow.Bounds.X+120), int(dirRow.Bounds.Y+dirRow.Bounds.H/2))
	if got := ftCountDistinctFrom(h.Image(), dotSlot, [3]uint8{dirBgPx.R, dirBgPx.G, dirBgPx.B}, 25); got == 0 {
		t.Fatal("directory ContainsChanges yellow dot was hidden even though HoverTrailing returned false")
	}

	// Capture b.go accessory slots while unhovered: Modified (W-80..W-56), ReadOnly (W-56..W-32), Status (W-32..W-8).
	bRow, ok := h.AccessByRole(ui.RoleTreeItem, "b.go · Modified status · Read only · Unsaved changes")
	if !ok {
		t.Fatal("missing b.go row")
	}
	modRect := ui.Rect{X: bRow.Bounds.X + bRow.Bounds.W - 80, Y: bRow.Bounds.Y + 4, W: 24, H: bRow.Bounds.H - 8}
	roRect := ui.Rect{X: bRow.Bounds.X + bRow.Bounds.W - 56, Y: bRow.Bounds.Y + 4, W: 24, H: bRow.Bounds.H - 8}
	unhoveredBg := h.Image().RGBAAt(int(bRow.Bounds.X+140), int(bRow.Bounds.Y+bRow.Bounds.H/2))
	if ftCountDistinctFrom(h.Image(), modRect, [3]uint8{unhoveredBg.R, unhoveredBg.G, unhoveredBg.B}, 18) == 0 {
		t.Fatal("expected unhovered b.go Modified dot pixels")
	}

	// Hover unselected b.go row.
	moveAt(h, bRow.Bounds.X+80, bRow.Bounds.Y+bRow.Bounds.H/2)
	h.Frame()
	attachBounds, ok := h.Find("Attach b")
	if !ok {
		t.Fatal("hovering b.go did not reveal HoverTrailing button")
	}
	if attachBounds.X < bRow.Bounds.X || attachBounds.X+attachBounds.W > bRow.Bounds.X+bRow.Bounds.W {
		t.Fatalf("hover button %v escaped row bounds %v", attachBounds, bRow.Bounds)
	}

	// Modified dot suppressed (Opacity 0), ReadOnly lock icon preserved.
	hoveredBg := h.Image().RGBAAt(int(bRow.Bounds.X+140), int(bRow.Bounds.Y+bRow.Bounds.H/2))
	if got := ftCountDistinctFrom(h.Image(), modRect, [3]uint8{hoveredBg.R, hoveredBg.G, hoveredBg.B}, 18); got != 0 {
		t.Fatalf("Modified dot stayed visible on hovered file row (%d distinct pixels)", got)
	}
	if got := ftCountDistinctFrom(h.Image(), roRect, [3]uint8{hoveredBg.R, hoveredBg.G, hoveredBg.B}, 18); got == 0 {
		t.Fatal("ReadOnly lock icon was hidden on hovered file row")
	}

	// Click Attach b using explicit pointer coordinates: fires once, does NOT select/activate/open.
	bx, by := attachBounds.X+attachBounds.W/2, attachBounds.Y+attachBounds.H/2
	moveAt(h, bx, by)
	h.Frame()
	pressAt(h, bx, by)
	h.Frame()
	releaseAt(h, bx, by)
	h.Frame()
	if len(hoveredActions) != 1 || hoveredActions[0] != "b" {
		t.Fatalf("hoveredActions = %v, want [b]", hoveredActions)
	}
	if st.Selected != "" || activations != 0 || opens != 0 || structuralActions != 0 {
		t.Fatalf("hover action leaked into row: selected=%q act=%d open=%d struct=%d", st.Selected, activations, opens, structuralActions)
	}

	// Press and drag starting on Attach b must not trigger row selection/drag/drop onto dir.
	pressAt(h, bx, by)
	moveAt(h, dirRow.Bounds.X+60, dirRow.Bounds.Y+dirRow.Bounds.H/2)
	releaseAt(h, dirRow.Bounds.X+60, dirRow.Bounds.Y+dirRow.Bounds.H/2)
	h.Frame()
	if st.Selected != "" || activations != 0 || structuralActions != 0 {
		t.Fatalf("drag from hover action leaked: selected=%q act=%d struct=%d", st.Selected, activations, structuralActions)
	}

	// Loading icon stays visible when hovering c.go.
	cRow, ok := h.AccessByRole(ui.RoleTreeItem, "c.go · Loading status")
	if !ok {
		t.Fatal("missing c.go row")
	}
	moveAt(h, cRow.Bounds.X+80, cRow.Bounds.Y+cRow.Bounds.H/2)
	h.Frame()
	if _, ok := h.Find("Attach c"); !ok {
		t.Fatal("hovering c.go did not reveal HoverTrailing button")
	}
	loadRect := ui.Rect{X: cRow.Bounds.X + cRow.Bounds.W - 56, Y: cRow.Bounds.Y + 4, W: 24, H: cRow.Bounds.H - 8}
	cBg := h.Image().RGBAAt(int(cRow.Bounds.X+140), int(cRow.Bounds.Y+cRow.Bounds.H/2))
	if got := ftCountDistinctFrom(h.Image(), loadRect, [3]uint8{cBg.R, cBg.G, cBg.B}, 18); got == 0 {
		t.Fatal("Loading indicator was hidden on hovered file row")
	}

	// Offset cleanly before permanent Trailing in both LTR and RTL.
	withPermanentTrailing.Set(true)
	for _, dir := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		h.SetDirection(dir)
		h.Frame()
		rowNow, ok := h.AccessByRole(ui.RoleTreeItem, "b.go · Modified status · Read only · Unsaved changes")
		if !ok {
			t.Fatalf("missing b.go in %v", dir)
		}
		moveAt(h, rowNow.Bounds.X+rowNow.Bounds.W/2, rowNow.Bounds.Y+rowNow.Bounds.H/2)
		h.Frame()
		hoverBtn, okH := h.Find("Attach b")
		permTag, okP := h.Find("tag-b")
		if !okH || !okP {
			t.Fatalf("%v: missing hoverBtn (%t) or permTag (%t)", dir, okH, okP)
		}
		if dir == ui.LeftToRight && hoverBtn.X+hoverBtn.W > permTag.X+0.5 {
			t.Fatalf("LTR hover button %v overlaps permanent trailing %v", hoverBtn, permTag)
		}
		if dir == ui.RightToLeft && hoverBtn.X < permTag.X+permTag.W-0.5 {
			t.Fatalf("RTL hover button %v overlaps permanent trailing %v", hoverBtn, permTag)
		}
	}
	withPermanentTrailing.Set(false)
	h.SetDirection(ui.LeftToRight)
	h.Frame()

	// Excluded during inline rename on the target row.
	aItem := st.Item(dirNode.Children[0])
	if !st.Edit(aItem, filetree.FileTreeRename) {
		t.Fatal("could not start inline rename on a.go")
	}
	h.Frame()
	if aRow, ok := h.AccessByRole(ui.RoleTreeItem, "a.go"); ok {
		moveAt(h, aRow.Bounds.X+60, aRow.Bounds.Y+aRow.Bounds.H/2)
		h.Frame()
	}
	if _, ok := h.Find("Attach a"); ok {
		t.Fatal("HoverTrailing remained visible during inline rename")
	}
	st.CancelEdit()
	h.Frame()

	// Excluded when tree is disabled.
	disabledTree.Set(true)
	h.Frame()
	h.Frame()
	moveAt(h, bRow.Bounds.X+80, bRow.Bounds.Y+bRow.Bounds.H/2)
	h.Frame()
	if _, ok := h.Find("Attach b"); ok {
		t.Fatal("HoverTrailing remained visible on disabled tree")
	}
	disabledTree.Set(false)
	h.Frame()
	h.Frame()

	// Directory row click still toggles normally when HoverTrailing returns false.
	clickAt(h, dirRow.Bounds.X+60, dirRow.Bounds.Y+dirRow.Bounds.H/2)
	h.Frame()
	if dirNode.Expanded {
		t.Fatal("directory click failed to collapse when HoverTrailing returned false")
	}
}

func TestHoverTrailingKeyboardReachability(t *testing.T) {
	st := filetree.State{
		Ref: fileTestRef(),
		Nodes: []*filetree.FileNode{
			{ID: "a", Name: "a.go", Path: "/a.go"},
			{ID: "b", Name: "b.go", Path: "/b.go"},
		},
	}
	var actions []string
	var permanentActivations int

	h := testkit.New(t, func() {
		filetree.FileTree(&st, filetree.Options{
			Label:      prop.Str("Files"),
			HideHeader: true,
			FitContent: true,
			OnActivate: func(_ filetree.Item, permanent bool) {
				if permanent {
					permanentActivations++
				}
			},
			HoverTrailing: func(item filetree.Item) bool {
				button.IconButton("Attach "+item.ID, icons.Plus(), button.Style{
					Variant: button.Quiet, Size: button.Mini}).Style(s.Width(22), s.Height(22)).OnClick(func() {
					actions = append(actions, item.ID)
				})
				return true
			},
		})
	}, testkit.WithSize(320, 180), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()
	h.Frame()

	// Focus the tree via Tab, move Down onto a.go then b.go.
	h.Key(0, ui.KeyTab)
	h.Frame()
	if !h.Focused("Files") {
		t.Fatal("expected Tab to focus Files tree")
	}
	h.Key(0, ui.KeyDown)
	h.Frame()
	if st.Selected != "a" {
		h.Key(0, ui.KeyDown)
		h.Frame()
	}
	h.Key(0, ui.KeyDown)
	h.Frame()
	if st.Selected != "b" {
		t.Fatalf("selected = %q, want b", st.Selected)
	}
	if _, ok := h.Find("Attach b"); !ok {
		t.Fatal("focused current file row did not expose HoverTrailing for keyboard discovery")
	}

	h.MoveTo(h.MustFind("a.go").Center())
	h.Frame()
	// Tab into the hover action button and press Enter.
	h.Key(0, ui.KeyTab)
	h.Frame()
	if !h.Focused("Attach b") {
		t.Fatal("Tab from focused tree did not reach Attach b button")
	}
	h.Key(0, ui.KeyEnter)
	h.Frame()
	if len(actions) != 1 || actions[0] != "b" || permanentActivations != 0 {
		t.Fatalf("Enter on hover action: actions=%v permanentActivations=%d, want [b], 0", actions, permanentActivations)
	}
	h.Key(0, ui.KeySpace)
	h.Frame()
	if len(actions) != 2 || actions[1] != "b" || permanentActivations != 0 {
		t.Fatalf("Space on hover action: actions=%v permanentActivations=%d, want [b b], 0", actions, permanentActivations)
	}

	// Shift+Tab returns focus cleanly to the tree.
	h.Key(ui.Shift, ui.KeyTab)
	h.Frame()
	if !h.Focused("Files") {
		t.Fatal("Shift+Tab from hover action did not return focus to Files tree")
	}

	// Tab back in and verify Escape also returns focus to the tree.
	h.Key(0, ui.KeyTab)
	h.Frame()
	if !h.Focused("Attach b") {
		t.Fatal("second Tab did not reach Attach b button")
	}
	h.Key(0, ui.KeyEscape)
	h.Frame()
	if !h.Focused("Files") {
		t.Fatal("Escape from hover action did not return focus to Files tree")
	}
}

func TestFileTreeRevealSweepExpandsScrollsAndRespectsFiltersAndGuards(t *testing.T) {
	topFiles := make([]*filetree.FileNode, 24)
	for i := range topFiles {
		topFiles[i] = &filetree.FileNode{
			ID:   fmt.Sprintf("f-%02d", i),
			Name: fmt.Sprintf("file_%02d.go", i),
			Path: fmt.Sprintf("/file_%02d.go", i),
		}
	}
	target := &filetree.FileNode{ID: "deep-file", Name: "target.go", Path: "/pkg/sub/target.go"}
	subDir := &filetree.FileNode{
		ID: "sub", Name: "sub", Path: "/pkg/sub", Directory: true, Loaded: true, Expanded: false,
		Children: []*filetree.FileNode{target},
	}
	pkgDir := &filetree.FileNode{
		ID: "pkg", Name: "pkg", Path: "/pkg", Directory: true, Loaded: true, Partial: true, Expanded: false,
		Children: []*filetree.FileNode{subDir},
	}
	nodes := append(topFiles, pkgDir)
	st := filetree.State{Ref: fileTestRef(), Selected: "f-00", Nodes: nodes}
	targetItem := st.Item(target)

	lateDisabledSig := ui.NewSignal(false)
	reads := 0

	h := testkit.New(t, func() {
		el := filetree.FileTree(&st, filetree.Options{
			Label:      prop.Str("Files"),
			HideHeader: true,
			Height:     180,
			Read:       func(filetree.FileTreeRead) { reads++ },
		})
		el.Disabled(lateDisabledSig.Get)
	}, testkit.WithSize(320, 220), testkit.WithMode(theme.AppearanceDark))
	h.SetLocale("en")
	h.Frame()
	h.Frame()

	sweepScheduled := func() bool {
		return h.FrameRequested() || h.Timers() > 0
	}

	// Filtered out by Query: skips cleanly, preserves Query, zero reads, zero expansion, zero frames.
	st.SetQuery("file_01")
	st.SetActive(targetItem)
	st.LocateActive(true)
	h.Frame()
	if st.Query != "file_01" {
		t.Fatalf("Locate cleared user Query: got %q", st.Query)
	}
	if pkgDir.Expanded || subDir.Expanded {
		t.Fatal("filtered-out Locate unexpectedly expanded collapsed directories")
	}
	if reads != 0 {
		t.Fatalf("filtered-out Locate triggered %d remote reads", reads)
	}
	if sweepScheduled() {
		t.Fatal("filtered-out Locate scheduled animation frames")
	}

	// Matching Query: preserves Query and arms reveal sweep without reads.
	st.SetQuery("target")
	st.LocateActive(true)
	h.Frame()
	if st.Query != "target" {
		t.Fatalf("matching Locate cleared user Query: got %q", st.Query)
	}
	if reads != 0 {
		t.Fatalf("matching filtered Locate triggered %d reads", reads)
	}
	if !sweepScheduled() {
		t.Fatal("matching filtered Locate should arm reveal sweep")
	}
	h.Advance(600 * time.Millisecond)
	if sweepScheduled() {
		t.Fatal("filtered reveal sweep did not settle after 520ms")
	}

	// Clear Query: locate deep offscreen active file inside collapsed Partial parent chain.
	st.SetQuery("")
	h.Frame()
	pkgDir.Expanded, subDir.Expanded = false, false
	st.Invalidate()
	h.Frame()
	st.SetSelected("f-00")
	h.Frame()

	st.SetActive(targetItem)
	st.LocateActive(true)
	h.Frame()
	if !pkgDir.Expanded || !subDir.Expanded {
		t.Fatalf("Locate did not expand collapsed ancestors: pkg=%t sub=%t", pkgDir.Expanded, subDir.Expanded)
	}
	if reads != 0 {
		t.Fatalf("Locate triggered %d remote reads on partial ancestor, want 0", reads)
	}
	if st.Selected != "f-00" {
		t.Fatalf("Locate without AutoReveal overwrote selection: got %q, want f-00", st.Selected)
	}
	treeBounds, okTree := h.AccessByRole(ui.RoleTree, "Files")
	row, okRow := h.AccessByRole(ui.RoleTreeItem, "target.go")
	if !okTree || !okRow {
		t.Fatalf("missing tree (%t) or revealed target.go row (%t)", okTree, okRow)
	}
	if row.Bounds.Y < treeBounds.Bounds.Y-1 || row.Bounds.Y+row.Bounds.H > treeBounds.Bounds.Y+treeBounds.Bounds.H+1 {
		t.Fatalf("revealed target.go bounds %v outside tree viewport %v", row.Bounds, treeBounds.Bounds)
	}
	if !sweepScheduled() {
		t.Fatal("expected pending frame for active filetree reveal sweep")
	}
	base := ftCloneRect(h.Image(), row.Bounds)

	// Midpoint (~260ms): pure paint-only advance (delta Made == 0, Measured == 0) with visible sweep tint.
	before := h.Stats()
	h.Advance(260 * time.Millisecond)
	after := h.Stats()
	if after.Made != before.Made || after.Measured != before.Measured {
		t.Fatalf("reveal sweep caused Made=%d Measured=%d, want 0/0", after.Made-before.Made, after.Measured-before.Measured)
	}
	if diff := ftMaxDiff(base, ftCloneRect(h.Image(), row.Bounds)); diff < 8 {
		t.Fatalf("expected visible filetree reveal sweep at midpoint, max diff=%d", diff)
	}
	if !sweepScheduled() {
		t.Fatal("expected reveal sweep to remain pending at midpoint")
	}

	// Past 520ms: clears pixels and settles to zero pending frames.
	h.Advance(300 * time.Millisecond)
	if sweepScheduled() {
		t.Fatalf("filetree reveal sweep left pending frames=%t timers=%d after 520ms", h.FrameRequested(), h.Timers())
	}
	if diff := ftMaxDiff(base, ftCloneRect(h.Image(), row.Bounds)); diff != 0 {
		t.Fatalf("expired filetree reveal sweep left pixel diff=%d", diff)
	}

	// Locate(item, false) expands and scrolls with zero pending frames.
	pkgDir.Expanded, subDir.Expanded = false, false
	st.Invalidate()
	h.Frame()
	st.LocateActive(false)
	h.Frame()
	if !pkgDir.Expanded || !subDir.Expanded {
		t.Fatal("Locate(..., false) did not expand collapsed ancestors")
	}
	if sweepScheduled() {
		t.Fatal("Locate(..., false) scheduled animation frames")
	}
	// Subsequent invalidation without another Locate must not flash retroactively.
	st.Invalidate()
	h.Frame()
	if sweepScheduled() {
		t.Fatal("subsequent invalidate flashed retroactively")
	}

	// ReduceMotion suppresses reveal sweep and cancels an active sweep immediately (0 timers without advancing).
	st.LocateActive(true)
	h.Frame()
	if !sweepScheduled() {
		t.Fatal("expected active sweep before ReduceMotion toggle")
	}
	h.SetPreferences(ui.Preferences{ReduceMotion: true})
	h.Frame()
	if h.Timers() != 0 || h.FrameRequested() {
		t.Fatalf("ReduceMotion left immediate timers=%d frameReq=%t", h.Timers(), h.FrameRequested())
	}
	h.Advance(50 * time.Millisecond)
	if h.Timers() != 0 || h.FrameRequested() {
		t.Fatalf("ReduceMotion rescheduled after one period: timers=%d frameReq=%t", h.Timers(), h.FrameRequested())
	}
	h.SetPreferences(ui.Preferences{ReduceMotion: false})
	h.Frame()

	// Inactive window, hidden window, late Disabled, and Locate(..., false) mid-sweep all cancel timers immediately.
	st.LocateActive(true)
	h.Frame()
	if !sweepScheduled() {
		t.Fatal("expected active sweep before window deactivation")
	}
	h.SetWindowActive(false)
	h.Frame()
	if h.Timers() != 0 || h.FrameRequested() {
		t.Fatalf("inactive window left immediate timers=%d frameReq=%t", h.Timers(), h.FrameRequested())
	}
	h.Advance(50 * time.Millisecond)
	if h.Timers() != 0 || h.FrameRequested() {
		t.Fatalf("inactive window rescheduled after one period: timers=%d frameReq=%t", h.Timers(), h.FrameRequested())
	}
	h.SetWindowActive(true)
	h.Advance(600 * time.Millisecond)

	st.LocateActive(true)
	h.Frame()
	if !sweepScheduled() {
		t.Fatal("expected active sweep before window hide")
	}
	h.SetWindowHidden(true)
	h.Frame()
	if h.Timers() != 0 || h.FrameRequested() {
		t.Fatalf("hidden window left immediate timers=%d frameReq=%t", h.Timers(), h.FrameRequested())
	}
	h.Advance(50 * time.Millisecond)
	if h.Timers() != 0 || h.FrameRequested() {
		t.Fatalf("hidden window rescheduled after one period: timers=%d frameReq=%t", h.Timers(), h.FrameRequested())
	}
	h.SetWindowHidden(false)
	h.Advance(600 * time.Millisecond)

	st.LocateActive(true)
	h.Frame()
	if !sweepScheduled() {
		t.Fatal("expected active sweep before late Disabled")
	}
	lateDisabledSig.Set(true)
	h.SettleFrames(2)
	if h.Timers() != 0 || h.FrameRequested() {
		t.Fatalf("late Disabled left immediate timers=%d frameReq=%t", h.Timers(), h.FrameRequested())
	}
	h.Advance(50 * time.Millisecond)
	if h.Timers() != 0 || h.FrameRequested() {
		t.Fatalf("late Disabled rescheduled after one period: timers=%d frameReq=%t", h.Timers(), h.FrameRequested())
	}
	lateDisabledSig.Set(false)
	h.Advance(600 * time.Millisecond)

	st.LocateActive(true)
	h.Frame()
	if !sweepScheduled() {
		t.Fatal("expected active sweep before Locate(..., false)")
	}
	st.LocateActive(false)
	h.Frame()
	if h.Timers() != 0 || h.FrameRequested() {
		t.Fatalf("Locate(..., false) mid-sweep left immediate timers=%d frameReq=%t", h.Timers(), h.FrameRequested())
	}
	h.Advance(50 * time.Millisecond)
	if h.Timers() != 0 || h.FrameRequested() {
		t.Fatalf("Locate(..., false) rescheduled after one period: timers=%d frameReq=%t", h.Timers(), h.FrameRequested())
	}
}

func TestFileTreeRetryKeyboardSpaceAfterRejectedPointerRelease(t *testing.T) {
	dir := &filetree.FileNode{ID: "src", Name: "Source", Path: "/src", Directory: true, Error: "Offline"}
	st := filetree.State{Ref: fileTestRef(), Nodes: []*filetree.FileNode{dir}}
	reads := 0
	h := testkit.New(t, func() {
		filetree.FileTree(&st, filetree.Options{
			Label:      prop.Str("Files"),
			HideHeader: true,
			Height:     160,
			Read:       func(filetree.FileTreeRead) { reads++ },
		})
	}, testkit.WithSize(420, 200), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()

	retryRect, ok := h.Find("Retry")
	if !ok {
		t.Fatal("missing Retry button")
	}
	center := retryRect.Center()
	outside := ui.Point{X: center.X, Y: center.Y + 80}
	origRef := st.Ref
	h.PressButton(center, 0, 1)
	st.Ref.Root = "/other-root"
	h.MoveTo(outside)
	h.ReleaseButton(outside, 0)
	st.Ref = origRef
	h.Frame()
	if reads != 0 {
		t.Fatalf("rejected pointer release triggered read: reads=%d", reads)
	}

	h.MustFocus("Retry")
	h.Key(0, ui.KeySpace)
	h.Frame()
	if reads != 1 {
		t.Fatalf("keyboard Space on Retry was swallowed after rejected pointer release: reads=%d", reads)
	}
}

func TestHoverTrailingOffscreenIgnoresInputAndSurvivesVirtualization(t *testing.T) {
	nodes := make([]*filetree.FileNode, 24)
	for i := range nodes {
		nodes[i] = &filetree.FileNode{
			ID:   fmt.Sprintf("f%02d", i),
			Name: fmt.Sprintf("file-%02d.go", i),
			Path: fmt.Sprintf("/file-%02d.go", i),
		}
	}
	st := filetree.State{Ref: fileTestRef(), Nodes: nodes}
	var hoverClicks []string
	h := testkit.New(t, func() {
		filetree.FileTree(&st, filetree.Options{
			Label:      prop.Str("Files"),
			HideHeader: true,
			Height:     140,
			HoverTrailing: func(item filetree.Item) bool {
				button.IconButton("Act "+item.ID, icons.Plus(), button.Style{
					Variant: button.Quiet, Size: button.Mini,
				}).Style(s.Width(28), s.Height(24)).OnClick(func() {
					hoverClicks = append(hoverClicks, item.ID)
				})
				return true
			},
		})
	}, testkit.WithSize(320, 160), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()

	r0 := h.MustAccessByRole(ui.RoleTreeItem, "file-00.go")
	h.ClickAt(ui.Point{X: r0.Bounds.X + 40, Y: r0.Bounds.Center().Y})
	h.Frame()
	actBefore := h.MustAccessByRole(ui.RoleButton, "Act f00")

	// Scroll DOWN (+dy) so f00 leaves the viewport while tree focus stays on cursor f00.
	treePt := ui.Point{X: 100, Y: 70}
	h.Scroll(treePt, 0, 1200)
	h.Frame()
	if h.HasText("file-00.go") {
		t.Fatal("file-00.go did not scroll out of viewport")
	}
	if actOff, ok := h.AccessByRole(ui.RoleButton, "Act f00"); ok {
		t.Fatalf("offscreen HoverTrailing button remained exposed in access tree at %+v", actOff.Bounds)
	}

	// Scrolling back up must re-anchor Act f00 onto the remounted file-00.go row.
	h.Scroll(treePt, 0, -1200)
	h.Frame()
	h.Frame()
	actRestored, ok := h.AccessByRole(ui.RoleButton, "Act f00")
	if !ok {
		t.Fatal("Act f00 missing after scrolling back to top")
	}
	if actRestored.Bounds.X < actBefore.Bounds.X-4 {
		t.Fatalf("Act f00 failed to re-anchor onto remounted row: before=%+v restored=%+v", actBefore.Bounds, actRestored.Bounds)
	}
	h.ClickAt(actRestored.Bounds.Center())
	h.Frame()
	if len(hoverClicks) != 1 || hoverClicks[0] != "f00" {
		t.Fatalf("restored Act f00 click failed: %v", hoverClicks)
	}

	// Return focus to tree on f00, scroll down again, and click the former overlay location;
	// offscreen overlay must ignore pointer input.
	h.Key(0, ui.KeyEscape)
	h.Frame()
	h.Scroll(treePt, 0, 1200)
	h.Frame()
	h.ClickAt(actBefore.Bounds.Center())
	h.Frame()
	if len(hoverClicks) != 1 {
		t.Fatalf("offscreen HoverTrailing button intercepted click at %v: %v", actBefore.Bounds.Center(), hoverClicks)
	}
}

func TestHoverTrailingShortListOneRowScrollAndSettle(t *testing.T) {
	// Six compact 24px rows in a 120px tree (5 visible + 1 overflow) keep all
	// rows mounted within overscan=2 while scrolling one row offscreen.
	nodes := make([]*filetree.FileNode, 6)
	for i := range nodes {
		nodes[i] = &filetree.FileNode{
			ID:   fmt.Sprintf("f%02d", i),
			Name: fmt.Sprintf("file-%02d.go", i),
			Path: fmt.Sprintf("/file-%02d.go", i),
		}
	}
	st := filetree.State{Ref: fileTestRef(), Nodes: nodes}
	var hoverClicks []string
	h := testkit.New(t, func() {
		filetree.FileTree(&st, filetree.Options{
			Label:      prop.Str("Files"),
			HideHeader: true,
			Density:    filetree.FileTreeDensityCompact,
			Height:     120,
			HoverTrailing: func(item filetree.Item) bool {
				button.IconButton("Act "+item.ID, icons.Plus(), button.Style{
					Variant: button.Quiet, Size: button.Mini,
				}).Style(s.Width(28), s.Height(24)).OnClick(func() {
					hoverClicks = append(hoverClicks, item.ID)
				})
				return true
			},
		})
	}, testkit.WithSize(320, 140), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()

	// Select row 1 (stays visible after 1-row scroll) and verify overlay tracks committed geometry and settles.
	r1 := h.MustAccessByRole(ui.RoleTreeItem, "file-01.go")
	h.ClickAt(ui.Point{X: r1.Bounds.X + 40, Y: r1.Bounds.Center().Y})
	h.Frame()
	act1Before := h.MustAccessByRole(ui.RoleButton, "Act f01")

	treePt := ui.Point{X: 100, Y: 60}
	h.Scroll(treePt, 0, 24)
	h.Frame()
	h.Frame()
	r1After := h.MustAccessByRole(ui.RoleTreeItem, "file-01.go")
	act1After := h.MustAccessByRole(ui.RoleButton, "Act f01")
	if act1After.Bounds.Y >= act1Before.Bounds.Y-4 || act1After.Bounds.Y < r1After.Bounds.Y-2 || act1After.Bounds.Y > r1After.Bounds.Y+2 {
		t.Fatalf("Act f01 did not track 1-row scroll: before=%+v after=%+v row=%+v", act1Before.Bounds, act1After.Bounds, r1After.Bounds)
	}
	// Once scrolling settles, no further frames must be requested.
	h.Advance(300 * time.Millisecond)
	h.Frame()
	if h.FrameRequested() || h.Animating() {
		t.Fatalf("hover trailing overlay did not settle after scroll: frame=%v anim=%v", h.FrameRequested(), h.Animating())
	}

	// Scroll back to top, focus row 0, then scroll down 1 row so row 0 exits viewport without unmounting.
	h.Scroll(treePt, 0, -24)
	h.Frame()
	h.Frame()
	r0 := h.MustAccessByRole(ui.RoleTreeItem, "file-00.go")
	h.ClickAt(ui.Point{X: r0.Bounds.X + 40, Y: r0.Bounds.Center().Y})
	h.Frame()
	act0Before := h.MustAccessByRole(ui.RoleButton, "Act f00")

	h.Scroll(treePt, 0, 24)
	h.Frame()
	h.Frame()
	if act0Off, ok := h.AccessByRole(ui.RoleButton, "Act f00"); ok {
		t.Fatalf("short-list 1-row scroll left Act f00 exposed over row 1 at %+v", act0Off.Bounds)
	}
	h.ClickAt(act0Before.Bounds.Center())
	h.Frame()
	if len(hoverClicks) != 0 {
		t.Fatalf("offscreen Act f00 intercepted click after 1-row scroll: %v", hoverClicks)
	}
}

func TestHoverTrailingHeldKeepFocusButtonCanceledWhenScrolledOffscreen(t *testing.T) {
	nodes := make([]*filetree.FileNode, 24)
	for i := range nodes {
		nodes[i] = &filetree.FileNode{
			ID:   fmt.Sprintf("f%02d", i),
			Name: fmt.Sprintf("file-%02d.go", i),
			Path: fmt.Sprintf("/file-%02d.go", i),
		}
	}
	st := filetree.State{Ref: fileTestRef(), Nodes: nodes}
	var hoverClicks []string
	var act0Btn ui.Element
	h := testkit.New(t, func() {
		filetree.FileTree(&st, filetree.Options{
			Label:      prop.Str("Files"),
			HideHeader: true,
			Height:     140,
			HoverTrailing: func(item filetree.Item) bool {
				b := button.IconButton("Act "+item.ID, icons.Plus(), button.Style{
					Variant: button.Quiet, Size: button.Mini,
				}).KeepFocus().Style(s.Width(28), s.Height(24)).OnClick(func() {
					hoverClicks = append(hoverClicks, item.ID)
				})
				if item.ID == "f00" {
					act0Btn = b
				}
				return true
			},
		})
	}, testkit.WithSize(320, 160), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()

	r0 := h.MustAccessByRole(ui.RoleTreeItem, "file-00.go")
	h.ClickAt(ui.Point{X: r0.Bounds.X + 40, Y: r0.Bounds.Center().Y})
	h.Frame()
	act0 := h.MustAccessByRole(ui.RoleButton, "Act f00")

	// Hold primary press on KeepFocus hover action (tree keeps focus on f00),
	// scroll f00 offscreen while still held, then release at the hidden button's
	// current layout position; Disabled(ovHidden) must have canceled capture.
	pt := act0.Bounds.Center()
	h.PressButton(pt, 0, 1)
	h.Scroll(ui.Point{X: 100, Y: 70}, 0, 1200)
	h.Frame()
	h.Frame()
	releasePt := pt
	if act0Btn.Valid() {
		if lb := act0Btn.LayoutBounds(); lb.W > 0 && lb.H > 0 {
			releasePt = lb.Center()
		}
	}
	h.ReleaseButton(releasePt, 0)
	h.Frame()
	if len(hoverClicks) != 0 {
		t.Fatalf("captured press on offscreen KeepFocus HoverTrailing button fired after scroll (release=%v): %v", releasePt, hoverClicks)
	}
}

func TestHoverTrailingAfterPermanentButton(t *testing.T) {
	st := filetree.State{Ref: fileTestRef(), Nodes: []*filetree.FileNode{{ID: "a", Name: "a.go", Path: "/a.go"}}}
	h := testkit.New(t, func() {
		filetree.FileTree(&st, filetree.Options{
			HideHeader: true, FitContent: true,
			Trailing:      func(filetree.Item) { ui.Button("Pin") },
			HoverTrailing: func(filetree.Item) bool { ui.Button("More"); return true },
		})
	}, testkit.WithSize(340, 180), testkit.WithReduceMotion(true))
	h.Key(0, ui.KeyTab)
	h.Key(0, ui.KeyHome)
	h.Frame()
	if !h.HasText("More") {
		t.Fatal("missing cursor action")
	}
	h.Key(0, ui.KeyTab)
	if !h.Focused("Pin") {
		t.Fatal("Tab missed permanent button")
	}
	h.Key(0, ui.KeyTab)
	if !h.Focused("More") {
		t.Fatal("Tab missed hover button")
	}
}

func TestHoverTrailingRowTabOrder(t *testing.T) {
	st := filetree.State{Selected: "a", Nodes: []*filetree.FileNode{{ID: "a", Name: "a.go", Path: "/a.go"}, {ID: "b", Name: "b.go", Path: "/b.go"}}}
	h := testkit.New(t, func() {
		filetree.FileTree(&st, filetree.Options{HideHeader: true, FitContent: true, Label: prop.Str("Files"),
			Trailing:      func(item filetree.Item) { ui.Button("Pin " + item.ID) },
			HoverTrailing: func(item filetree.Item) bool { ui.Button("More " + item.ID); return true },
		})
		ui.Button("After")
	}, testkit.WithSize(340, 180), testkit.WithReduceMotion(true))
	clickControl(t, h, "Pin b")
	h.MoveTo(h.MustFind("After").Center())
	h.Advance(time.Second)
	if st.Selected != "a" || !h.Focused("Pin b") || !h.HasText("More b") || h.HasText("More a") {
		t.Error("hover actions did not follow focused button independently of cursor")
	}
	h.MustFocus("Files")
	for _, want := range []string{"Pin a", "More a", "Pin b", "More b", "After"} {
		h.Key(0, ui.KeyTab)
		if !h.Focused(want) {
			t.Fatalf("Tab missed %s", want)
		}
	}
	for _, want := range []string{"More b", "Pin b", "More a", "Pin a", "Files"} {
		h.KeyPress(ui.Shift, ui.KeyTab)
		if (want == "More b" || want == "Pin b") && h.HasText("More a") {
			t.Error("reverse traversal exposed the cursor action on another row")
		}
		h.KeyRelease(ui.Shift, ui.KeyTab)
		if !h.Focused(want) {
			t.Fatalf("Shift+Tab missed %s", want)
		}
	}
}
