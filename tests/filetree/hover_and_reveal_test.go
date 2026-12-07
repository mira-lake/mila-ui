package filetree_test

import (
	"fmt"
	"image"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/filetree"
	"github.com/mira-lake/mila-ui/ui/icons"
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
	s := filetree.State{Ref: fileTestRef(), Nodes: []*filetree.FileNode{dir}}

	if s.IsDirectory(filetree.Item{}) {
		t.Fatal("zero item reported as directory")
	}
	if !s.IsDirectory(s.Item(dir)) {
		t.Fatal("directory item returned false")
	}
	if s.IsDirectory(s.Item(file)) {
		t.Fatal("file item returned true")
	}
	if s.IsDirectory(filetree.Item{Ref: s.Ref, ID: "missing"}) {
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
	s := filetree.State{Ref: fileTestRef(), Nodes: []*filetree.FileNode{dirNode}}
	var hoveredActions []string
	var activations int
	var opens int
	var structuralActions int
	withPermanentTrailing := false
	disabledTree := false

	tt := ui.NewTesterWith(func(c *ui.Context) {
		theme.Adopt(c, theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		opts := filetree.Options{
			Label:             "Files",
			HideHeader:        true,
			FitContent:        true,
			AllowExternalDrag: true,
			Action:            func(filetree.FileTreeActionRequest) { structuralActions++ },
			Activate:          func(filetree.Item, bool) { activations++ },
			Open:              func(filetree.FileRef) { opens++ },
			HoverTrailing: func(c *ui.Context, item filetree.Item) bool {
				if s.IsDirectory(item) {
					return false
				}
				button.IconButton(c, "Attach "+item.ID, icons.Plus(), button.Style{
					Variant: button.Quiet, Size: button.Mini, ReduceMotion: true,
				}).Size(22, 22).OnClick(func() {
					hoveredActions = append(hoveredActions, item.ID)
				})
				return true
			},
		}
		if withPermanentTrailing {
			opts.TrailingWidth = 52
			opts.Trailing = func(c *ui.Context, item filetree.Item) {
				ui.Text(c, "tag-"+item.ID).SingleLine()
			}
		}
		filetree.FileTree(c, &s, opts).Disabled(disabledTree)
	}, 340, 220, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()

	// Nothing revealed before hover.
	if _, ok := tt.Find("Attach b"); ok {
		t.Fatal("HoverTrailing rendered before hovering row")
	}

	// Capture directory ContainsChanges yellow dot before hover, hover directory, ensure dot stays visible.
	dirRow, ok := tt.AccessByRole(ui.RoleTreeItem, "src · Contains changed files")
	if !ok {
		t.Fatal("missing src directory row")
	}
	dotSlot := ui.Rect{X: dirRow.Bounds.X + dirRow.Bounds.W - 32, Y: dirRow.Bounds.Y + 4, W: 24, H: dirRow.Bounds.H - 8}
	tt.Move(dirRow.Bounds.X+60, dirRow.Bounds.Y+dirRow.Bounds.H/2)
	tt.Frame()
	if _, ok := tt.Find("Attach dir"); ok {
		t.Fatal("directory returned false from HoverTrailing yet rendered action")
	}
	dirBgPx := tt.Image().RGBAAt(int(dirRow.Bounds.X+120), int(dirRow.Bounds.Y+dirRow.Bounds.H/2))
	if got := ftCountDistinctFrom(tt.Image(), dotSlot, [3]uint8{dirBgPx.R, dirBgPx.G, dirBgPx.B}, 25); got == 0 {
		t.Fatal("directory ContainsChanges yellow dot was hidden even though HoverTrailing returned false")
	}

	// Capture b.go accessory slots while unhovered: Modified (W-80..W-56), ReadOnly (W-56..W-32), Status (W-32..W-8).
	bRow, ok := tt.AccessByRole(ui.RoleTreeItem, "b.go · Modified status · Read only · Unsaved changes")
	if !ok {
		t.Fatal("missing b.go row")
	}
	modRect := ui.Rect{X: bRow.Bounds.X + bRow.Bounds.W - 80, Y: bRow.Bounds.Y + 4, W: 24, H: bRow.Bounds.H - 8}
	roRect := ui.Rect{X: bRow.Bounds.X + bRow.Bounds.W - 56, Y: bRow.Bounds.Y + 4, W: 24, H: bRow.Bounds.H - 8}
	unhoveredBg := tt.Image().RGBAAt(int(bRow.Bounds.X+140), int(bRow.Bounds.Y+bRow.Bounds.H/2))
	if ftCountDistinctFrom(tt.Image(), modRect, [3]uint8{unhoveredBg.R, unhoveredBg.G, unhoveredBg.B}, 18) == 0 {
		t.Fatal("expected unhovered b.go Modified dot pixels")
	}

	// Hover unselected b.go row.
	tt.Move(bRow.Bounds.X+80, bRow.Bounds.Y+bRow.Bounds.H/2)
	tt.Frame()
	attachBounds, ok := tt.Find("Attach b")
	if !ok {
		t.Fatal("hovering b.go did not reveal HoverTrailing button")
	}
	if attachBounds.X < bRow.Bounds.X || attachBounds.X+attachBounds.W > bRow.Bounds.X+bRow.Bounds.W {
		t.Fatalf("hover button %v escaped row bounds %v", attachBounds, bRow.Bounds)
	}

	// Modified dot suppressed (Opacity 0), ReadOnly lock icon preserved.
	hoveredBg := tt.Image().RGBAAt(int(bRow.Bounds.X+140), int(bRow.Bounds.Y+bRow.Bounds.H/2))
	if got := ftCountDistinctFrom(tt.Image(), modRect, [3]uint8{hoveredBg.R, hoveredBg.G, hoveredBg.B}, 18); got != 0 {
		t.Fatalf("Modified dot stayed visible on hovered file row (%d distinct pixels)", got)
	}
	if got := ftCountDistinctFrom(tt.Image(), roRect, [3]uint8{hoveredBg.R, hoveredBg.G, hoveredBg.B}, 18); got == 0 {
		t.Fatal("ReadOnly lock icon was hidden on hovered file row")
	}

	// Click Attach b using explicit pointer Move/Press/Release coordinates: fires once, does NOT select/activate/open.
	bx, by := attachBounds.X+attachBounds.W/2, attachBounds.Y+attachBounds.H/2
	tt.Move(bx, by)
	tt.Frame()
	tt.Press(bx, by)
	tt.Frame()
	tt.Release(bx, by)
	tt.Frame()
	if len(hoveredActions) != 1 || hoveredActions[0] != "b" {
		t.Fatalf("hoveredActions = %v, want [b]", hoveredActions)
	}
	if s.Selected != "" || activations != 0 || opens != 0 || structuralActions != 0 {
		t.Fatalf("hover action leaked into row: selected=%q act=%d open=%d struct=%d", s.Selected, activations, opens, structuralActions)
	}

	// Press and drag starting on Attach b must not trigger row selection/drag/drop onto dir.
	tt.Press(bx, by)
	tt.Move(dirRow.Bounds.X+60, dirRow.Bounds.Y+dirRow.Bounds.H/2)
	tt.Release(dirRow.Bounds.X+60, dirRow.Bounds.Y+dirRow.Bounds.H/2)
	tt.Frame()
	if s.Selected != "" || activations != 0 || structuralActions != 0 {
		t.Fatalf("drag from hover action leaked: selected=%q act=%d struct=%d", s.Selected, activations, structuralActions)
	}

	// Loading icon stays visible when hovering c.go.
	cRow, ok := tt.AccessByRole(ui.RoleTreeItem, "c.go · Loading status")
	if !ok {
		t.Fatal("missing c.go row")
	}
	tt.Move(cRow.Bounds.X+80, cRow.Bounds.Y+cRow.Bounds.H/2)
	tt.Frame()
	if _, ok := tt.Find("Attach c"); !ok {
		t.Fatal("hovering c.go did not reveal HoverTrailing button")
	}
	loadRect := ui.Rect{X: cRow.Bounds.X + cRow.Bounds.W - 56, Y: cRow.Bounds.Y + 4, W: 24, H: cRow.Bounds.H - 8}
	cBg := tt.Image().RGBAAt(int(cRow.Bounds.X+140), int(cRow.Bounds.Y+cRow.Bounds.H/2))
	if got := ftCountDistinctFrom(tt.Image(), loadRect, [3]uint8{cBg.R, cBg.G, cBg.B}, 18); got == 0 {
		t.Fatal("Loading indicator was hidden on hovered file row")
	}

	// Offset cleanly before permanent Trailing in both LTR and RTL.
	withPermanentTrailing = true
	for _, dir := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		tt.SetDirection(dir)
		tt.Frame()
		rowNow, ok := tt.AccessByRole(ui.RoleTreeItem, "b.go · Modified status · Read only · Unsaved changes")
		if !ok {
			t.Fatalf("missing b.go in %v", dir)
		}
		tt.Move(rowNow.Bounds.X+rowNow.Bounds.W/2, rowNow.Bounds.Y+rowNow.Bounds.H/2)
		tt.Frame()
		hoverBtn, okH := tt.Find("Attach b")
		permTag, okP := tt.Find("tag-b")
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
	withPermanentTrailing = false
	tt.SetDirection(ui.LeftToRight)
	tt.Frame()

	// Excluded during inline rename on the target row.
	aItem := s.Item(dirNode.Children[0])
	if !s.Edit(aItem, filetree.FileTreeRename) {
		t.Fatal("could not start inline rename on a.go")
	}
	tt.Frame()
	if aRow, ok := tt.AccessByRole(ui.RoleTreeItem, "a.go"); ok {
		tt.Move(aRow.Bounds.X+60, aRow.Bounds.Y+aRow.Bounds.H/2)
		tt.Frame()
	}
	if _, ok := tt.Find("Attach a"); ok {
		t.Fatal("HoverTrailing remained visible during inline rename")
	}
	s.CancelEdit()
	tt.Frame()

	// Excluded when tree is disabled.
	disabledTree = true
	tt.Frame()
	tt.Frame()
	tt.Move(bRow.Bounds.X+80, bRow.Bounds.Y+bRow.Bounds.H/2)
	tt.Frame()
	if _, ok := tt.Find("Attach b"); ok {
		t.Fatal("HoverTrailing remained visible on disabled tree")
	}
	disabledTree = false
	tt.Frame()
	tt.Frame()

	// Directory row click still toggles normally when HoverTrailing returns false.
	tt.ClickAt(dirRow.Bounds.X+60, dirRow.Bounds.Y+dirRow.Bounds.H/2)
	tt.Frame()
	if dirNode.Expanded {
		t.Fatal("directory click failed to collapse when HoverTrailing returned false")
	}
}

func TestHoverTrailingKeyboardReachability(t *testing.T) {
	s := filetree.State{
		Ref: fileTestRef(),
		Nodes: []*filetree.FileNode{
			{ID: "a", Name: "a.go", Path: "/a.go"},
			{ID: "b", Name: "b.go", Path: "/b.go"},
		},
	}
	var actions []string
	var permanentActivations int

	tt := ui.NewTesterWith(func(c *ui.Context) {
		theme.Adopt(c, theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		filetree.FileTree(c, &s, filetree.Options{
			Label:      "Files",
			HideHeader: true,
			FitContent: true,
			Activate: func(_ filetree.Item, permanent bool) {
				if permanent {
					permanentActivations++
				}
			},
			HoverTrailing: func(c *ui.Context, item filetree.Item) bool {
				button.IconButton(c, "Attach "+item.ID, icons.Plus(), button.Style{
					Variant: button.Quiet, Size: button.Mini, ReduceMotion: true,
				}).Size(22, 22).OnClick(func() {
					actions = append(actions, item.ID)
				})
				return true
			},
		})
	}, 320, 180, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()

	// Focus the Outline via Tab, move Down onto a.go then b.go.
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	if !tt.Focused("Files") {
		t.Fatal("expected Tab to focus Files outline")
	}
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	if s.Selected != "a" {
		tt.Key(0, ui.KeyDown)
		tt.Frame()
	}
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	if s.Selected != "b" {
		t.Fatalf("selected = %q, want b", s.Selected)
	}
	if _, ok := tt.Find("Attach b"); !ok {
		t.Fatal("focused current file row did not expose HoverTrailing for keyboard discovery")
	}

	// Tab into the hover action button and press Enter.
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	if !tt.Focused("Attach b") {
		t.Fatal("Tab from focused Outline did not reach Attach b button")
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if len(actions) != 1 || actions[0] != "b" || permanentActivations != 0 {
		t.Fatalf("Enter on hover action: actions=%v permanentActivations=%d, want [b], 0", actions, permanentActivations)
	}
	tt.Key(0, ui.KeySpace)
	tt.Frame()
	if len(actions) != 2 || actions[1] != "b" || permanentActivations != 0 {
		t.Fatalf("Space on hover action: actions=%v permanentActivations=%d, want [b b], 0", actions, permanentActivations)
	}

	// Shift+Tab returns focus cleanly to the Outline.
	tt.Key(ui.Shift, ui.KeyTab)
	tt.Frame()
	if !tt.Focused("Files") {
		t.Fatal("Shift+Tab from hover action did not return focus to Files outline")
	}

	// Tab back in and verify Escape also returns focus to the Outline.
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	if !tt.Focused("Attach b") {
		t.Fatal("second Tab did not reach Attach b button")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if !tt.Focused("Files") {
		t.Fatal("Escape from hover action did not return focus to Files outline")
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
	// Mark outer dir Partial: true to verify programmatic RevealSeq never triggers remote Read.
	pkgDir := &filetree.FileNode{
		ID: "pkg", Name: "pkg", Path: "/pkg", Directory: true, Loaded: true, Partial: true, Expanded: false,
		Children: []*filetree.FileNode{subDir},
	}
	nodes := append(topFiles, pkgDir)
	s := filetree.State{Ref: fileTestRef(), Selected: "f-00", Nodes: nodes}
	targetItem := s.Item(target)

	var active filetree.Item
	var revealSeq uint64
	revealHighlight := true
	reads := 0
	lateDisabled := false
	builds := 0

	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		theme.Adopt(c, theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		el := filetree.FileTree(c, &s, filetree.Options{
			Label:           "Files",
			HideHeader:      true,
			Height:          180,
			Active:          active,
			RevealSeq:       revealSeq,
			RevealHighlight: revealHighlight,
			Read:            func(filetree.FileTreeRead) { reads++ },
		})
		if lateDisabled {
			el.Disabled(true)
		}
	}, 320, 220)
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()

	// Filtered out by Query: skips cleanly, preserves Query, zero reads, zero expansion, zero frames.
	s.Query = "file_01"
	active, revealSeq = targetItem, 1
	tt.Frame()
	if s.Query != "file_01" {
		t.Fatalf("RevealSeq cleared user Query: got %q", s.Query)
	}
	if pkgDir.Expanded || subDir.Expanded {
		t.Fatal("filtered-out RevealSeq unexpectedly expanded collapsed directories")
	}
	if reads != 0 {
		t.Fatalf("filtered-out RevealSeq triggered %d remote reads", reads)
	}
	if tt.FramePending() {
		t.Fatal("filtered-out RevealSeq scheduled animation frames")
	}

	// Matching Query: preserves Query and arms reveal sweep without reads.
	s.Query = "target"
	revealSeq = 2
	tt.Frame()
	if s.Query != "target" {
		t.Fatalf("matching RevealSeq cleared user Query: got %q", s.Query)
	}
	if reads != 0 {
		t.Fatalf("matching filtered RevealSeq triggered %d reads", reads)
	}
	if !tt.FramePending() {
		t.Fatal("matching filtered RevealSeq should arm reveal sweep")
	}
	tt.Advance(600 * time.Millisecond)
	if tt.FramePending() {
		t.Fatal("filtered reveal sweep did not settle after 520ms")
	}

	// Clear Query: reveal deep offscreen active file inside collapsed Partial parent chain.
	s.Query = ""
	tt.Frame()
	pkgDir.Expanded, subDir.Expanded = false, false
	s.Invalidate()
	tt.Frame()
	s.Selected = "f-00"
	tt.Frame()

	active, revealSeq = targetItem, 3
	tt.Frame()
	if !pkgDir.Expanded || !subDir.Expanded {
		t.Fatalf("RevealSeq did not expand collapsed ancestors: pkg=%t sub=%t", pkgDir.Expanded, subDir.Expanded)
	}
	if reads != 0 {
		t.Fatalf("RevealSeq triggered %d remote reads on partial ancestor, want 0", reads)
	}
	if s.Selected != "f-00" {
		t.Fatalf("RevealSeq without AutoReveal overwrote selection: got %q, want f-00", s.Selected)
	}
	treeBounds, okTree := tt.AccessByRole(ui.RoleTree, "Files")
	row, okRow := tt.AccessByRole(ui.RoleTreeItem, "target.go")
	if !okTree || !okRow {
		t.Fatalf("missing tree (%t) or revealed target.go row (%t)", okTree, okRow)
	}
	if row.Bounds.Y < treeBounds.Bounds.Y-1 || row.Bounds.Y+row.Bounds.H > treeBounds.Bounds.Y+treeBounds.Bounds.H+1 {
		t.Fatalf("revealed target.go bounds %v outside tree viewport %v", row.Bounds, treeBounds.Bounds)
	}
	if !tt.FramePending() {
		t.Fatal("expected pending frame for active filetree reveal sweep")
	}
	base := ftCloneRect(tt.Image(), row.Bounds)

	// Midpoint (~260ms): pure paint-only advance with visible sweep tint.
	buildsBefore := builds
	tt.Advance(260 * time.Millisecond)
	if builds != buildsBefore {
		t.Fatalf("filetree reveal sweep caused %d rebuilds during advance, want 0", builds-buildsBefore)
	}
	if diff := ftMaxDiff(base, ftCloneRect(tt.Image(), row.Bounds)); diff < 8 {
		t.Fatalf("expected visible filetree reveal sweep at midpoint, max diff=%d", diff)
	}
	if !tt.FramePending() {
		t.Fatal("expected reveal sweep to remain pending at midpoint")
	}

	// Past 520ms: clears pixels and settles to zero pending frames.
	tt.Advance(300 * time.Millisecond)
	if tt.FramePending() {
		t.Fatal("filetree reveal sweep left pending frames after 520ms")
	}
	if diff := ftMaxDiff(base, ftCloneRect(tt.Image(), row.Bounds)); diff != 0 {
		t.Fatalf("expired filetree reveal sweep left pixel diff=%d", diff)
	}

	// RevealHighlight: false expands and scrolls with zero pending frames.
	revealHighlight = false
	pkgDir.Expanded, subDir.Expanded = false, false
	s.Invalidate()
	tt.Frame()
	revealSeq = 4
	tt.Frame()
	if !pkgDir.Expanded || !subDir.Expanded {
		t.Fatal("RevealHighlight: false did not expand collapsed ancestors")
	}
	if tt.FramePending() {
		t.Fatal("RevealHighlight: false scheduled animation frames")
	}
	// Turning RevealHighlight back on without advancing RevealSeq must not flash retroactively.
	revealHighlight = true
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("toggling RevealHighlight on without RevealSeq advance flashed retroactively")
	}

	// ReduceMotion suppresses reveal sweep.
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	revealSeq = 5
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("ReduceMotion scheduled reveal sweep frames")
	}
	tt.SetPreferences(ui.Preferences{ReduceMotion: false})
	tt.Frame()

	// Inactive window, hidden window, late Disabled, and RevealHighlight=false mid-sweep all yield zero pending frames.
	revealSeq = 6
	tt.Frame()
	tt.SetWindowActive(false)
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("inactive window left pending reveal sweep frame")
	}
	tt.SetWindowActive(true)
	tt.SetWindowHidden(true)
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("hidden window left pending reveal sweep frame")
	}
	tt.SetWindowHidden(false)
	tt.Advance(600 * time.Millisecond)

	revealSeq = 7
	tt.Frame()
	lateDisabled = true
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("late Disabled left pending reveal sweep frame")
	}
	lateDisabled = false
	tt.Advance(600 * time.Millisecond)

	revealSeq = 8
	tt.Frame()
	revealHighlight = false
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("disabling RevealHighlight mid-sweep left pending frame")
	}
}
