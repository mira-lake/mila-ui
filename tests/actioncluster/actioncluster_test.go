package actioncluster_test

import (
	"bytes"
	"image"
	"math"
	"testing"
	"testing/fstest"
	"time"

	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/actioncluster"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func sampleItems(onAction *[]string) []actioncluster.Item {
	return []actioncluster.Item{
		{
			ID:       "note",
			Label:    "Quick note",
			Icon:     icons.FileText(),
			Shortcut: "1",
			OnAction: func() { *onAction = append(*onAction, "action:note") },
		},
		{
			ID:       "disabled",
			Label:    "Unavailable",
			Icon:     icons.Lock(),
			Shortcut: "2",
			Disabled: true,
			OnAction: func() { *onAction = append(*onAction, "action:disabled") },
		},
		{
			ID:       "terminal",
			Label:    "Open terminal",
			Icon:     icons.Terminal(),
			Shortcut: "3",
			OnAction: func() { *onAction = append(*onAction, "action:terminal") },
		},
	}
}

func TestClusterClickOpenSelectAndOutsideDismiss(t *testing.T) {
	open := false
	var selected []string
	var actions []string

	tt := ui.NewTester(func(c *ui.Context) {
		ui.Box(c).Fill().Center().Children(func() {
			c.Key("cluster")
			actioncluster.Cluster(c, &open, sampleItems(&actions), actioncluster.Options{
				Label:        "Quick actions",
				CloseLabel:   "Close actions",
				Layout:       actioncluster.LayoutFanUp,
				ReduceMotion: true,
				OnSelect: func(id string) {
					selected = append(selected, id)
				},
			})
		})
	}, 480, 360)

	if _, ok := tt.Access("Quick note"); ok {
		t.Fatal("items should not be mounted while collapsed")
	}

	if err := tt.Click("Quick actions"); err != nil {
		t.Fatalf("click trigger: %v", err)
	}
	if !open {
		t.Fatal("expected cluster to open on trigger click")
	}
	if _, ok := tt.Access("Quick note"); !ok {
		t.Fatal("expected expanded item to be accessible")
	}

	tt.ClickAt(8, 8)
	if open {
		t.Fatal("expected outside click to close cluster")
	}
	if len(selected) != 0 || len(actions) != 0 {
		t.Fatalf("unexpected callbacks on dismiss: selected=%v actions=%v", selected, actions)
	}

	if err := tt.Click("Quick actions"); err != nil {
		t.Fatalf("reopen trigger: %v", err)
	}
	if !open {
		t.Fatal("expected reopen")
	}
	if err := tt.Click("Quick note"); err != nil {
		t.Fatalf("click item: %v", err)
	}
	if open {
		t.Fatal("expected non-KeepOpen item activation to close cluster")
	}
	if len(selected) != 1 || selected[0] != "note" {
		t.Fatalf("selected = %v, want [note]", selected)
	}
	if len(actions) != 1 || actions[0] != "action:note" {
		t.Fatalf("actions = %v, want [action:note]", actions)
	}
}

func TestClusterKeepOpenActiveAndDisabledItems(t *testing.T) {
	open := true
	active := false
	var hits []string

	tt := ui.NewTester(func(c *ui.Context) {
		ui.Box(c).Fill().Center().Children(func() {
			c.Key("cluster")
			actioncluster.Cluster(c, &open, []actioncluster.Item{
				{
					ID:       "guard",
					Label:    "Guard bot",
					Icon:     icons.Bot(),
					Active:   active,
					KeepOpen: true,
					Status:   actioncluster.StatusSuccess,
					OnAction: func() { active = !active },
				},
				{
					ID:       "locked",
					Label:    "Locked action",
					Icon:     icons.Lock(),
					Disabled: true,
				},
			}, actioncluster.Options{
				Layout:       actioncluster.LayoutLineDown,
				ReduceMotion: true,
				OnSelect:     func(id string) { hits = append(hits, id) },
			})
		})
	}, 480, 360)

	if err := tt.Click("Guard bot"); err != nil {
		t.Fatalf("click Guard bot: %v", err)
	}
	if !open || !active || len(hits) != 1 || hits[0] != "guard" {
		t.Fatalf("unexpected KeepOpen state: open=%v active=%v hits=%v", open, active, hits)
	}

	// Disabled item must be present in accessibility tree and ignore pointer clicks.
	locked, ok := tt.Access("Locked action")
	if !ok {
		t.Fatal("expected disabled item to remain readable in accessibility tree")
	}
	tt.ClickAt(locked.Bounds.X+locked.Bounds.W/2, locked.Bounds.Y+locked.Bounds.H/2)
	if len(hits) != 1 {
		t.Fatalf("disabled item fired callback: hits=%v", hits)
	}
}

func TestClusterKeyboardTabEnterDownShortcutsAndEscape(t *testing.T) {
	open := false
	var selected []string
	var actions []string

	tt := ui.NewTester(func(c *ui.Context) {
		ui.Box(c).Fill().Center().Children(func() {
			c.Key("cluster")
			actioncluster.Cluster(c, &open, sampleItems(&actions), actioncluster.Options{
				Label:        "Quick actions",
				CloseLabel:   "Close actions",
				Layout:       actioncluster.LayoutFanUp,
				ReduceMotion: true,
				OnSelect:     func(id string) { selected = append(selected, id) },
			})
		})
	}, 480, 360)

	// Tab to trigger, Enter opens (focus remains on trigger), then Down must
	// hand off to overlay navigation instead of being swallowed by host trigger.
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	if !open {
		t.Fatal("Enter on focused trigger should open cluster")
	}
	tt.Key(0, ui.KeyDown)
	if !tt.Focused("Quick note") {
		t.Fatal("Down arrow after Enter-open should focus first enabled item")
	}

	// Right skips disabled item "Unavailable" and lands on "Open terminal".
	tt.Key(0, ui.KeyRight)
	if !tt.Focused("Open terminal") {
		t.Fatal("Right arrow should skip disabled item and focus Open terminal")
	}

	// Escape closes and returns focus to trigger.
	tt.Key(0, ui.KeyEscape)
	if open {
		t.Fatal("Escape should close cluster")
	}
	if !tt.Focused("Quick actions") {
		t.Fatal("Escape should return focus to trigger")
	}

	// Reopen with Down and verify single-key shortcuts.
	tt.Key(0, ui.KeyDown)
	if !open {
		t.Fatal("reopen with Down failed")
	}
	tt.Key(0, ui.Key2)
	if !open || len(selected) != 0 {
		t.Fatalf("disabled shortcut 2 should not fire: open=%v selected=%v", open, selected)
	}
	tt.Key(0, ui.Key3)
	if open || len(selected) != 1 || selected[0] != "terminal" {
		t.Fatalf("shortcut 3 failed: open=%v selected=%v", open, selected)
	}
}

func TestClusterDuplicateShortcutsOnlyRenderOneBadge(t *testing.T) {
	open := true
	var hits []string

	tt := ui.NewTester(func(c *ui.Context) {
		ui.Box(c).Fill().Center().Children(func() {
			c.Key("dup")
			actioncluster.Cluster(c, &open, []actioncluster.Item{
				{ID: "first", Label: "First A", Icon: icons.FileText(), Shortcut: "a", KeepOpen: true},
				{ID: "second", Label: "Second A", Icon: icons.Terminal(), Shortcut: "A", KeepOpen: true},
			}, actioncluster.Options{
				Layout:       actioncluster.LayoutFanUp,
				ReduceMotion: true,
				OnSelect:     func(id string) { hits = append(hits, id) },
			})
		})
	}, 420, 300)

	countA := 0
	for _, txt := range tt.Texts() {
		if txt == "A" {
			countA++
		}
	}
	if countA != 1 {
		t.Fatalf("duplicate shortcut badge count = %d, want 1 (texts=%v)", countA, tt.Texts())
	}

	tt.Key(0, ui.KeyA)
	if len(hits) != 1 || hits[0] != "first" {
		t.Fatalf("shortcut A hit = %v, want [first]", hits)
	}
}

func TestClusterTranslatedParentAndResizeStayAlignedAndIdle(t *testing.T) {
	open := false
	var actions []string

	tt := ui.NewTester(func(c *ui.Context) {
		ui.Box(c).Fill().Center().Translate(40, 20).Children(func() {
			c.Key("shifted")
			actioncluster.Cluster(c, &open, sampleItems(&actions), actioncluster.Options{
				Label:        "Quick actions",
				CloseLabel:   "Close actions",
				Layout:       actioncluster.LayoutFanUp,
				ReduceMotion: true,
			})
		})
	}, 480, 360)

	trig, ok := tt.Access("Quick actions")
	if !ok {
		t.Fatal("missing translated trigger")
	}
	if err := tt.Click("Quick actions"); err != nil {
		t.Fatalf("click translated trigger: %v", err)
	}
	if !open {
		t.Fatal("expected translated trigger to open")
	}
	closeNode, ok := tt.Access("Close actions")
	if !ok {
		t.Fatal("missing overlay close trigger")
	}
	if math.Abs(float64(closeNode.Bounds.X-trig.Bounds.X)) > 1 || math.Abs(float64(closeNode.Bounds.Y-trig.Bounds.Y)) > 1 {
		t.Fatalf("overlay trigger misaligned with translated host: overlay=%+v host=%+v", closeNode.Bounds, trig.Bounds)
	}
	if tt.FramePending() {
		t.Fatal("translated settled cluster should not loop invalidations")
	}

	// Resizing the window keeps items in bounds and settles cleanly.
	tt.SetSize(360, 260)
	if tt.FramePending() {
		t.Fatal("resized settled cluster should not keep scheduling frames")
	}
}

func TestClusterTightViewportMultiItemAllHittable(t *testing.T) {
	open := true
	var hits []string
	items := []actioncluster.Item{
		{ID: "i1", Label: "Act 1", Icon: icons.FileText(), KeepOpen: true},
		{ID: "i2", Label: "Act 2", Icon: icons.Terminal(), KeepOpen: true},
		{ID: "i3", Label: "Act 3", Icon: icons.Bot(), KeepOpen: true},
		{ID: "i4", Label: "Act 4", Icon: icons.Zap(), KeepOpen: true},
		{ID: "i5", Label: "Act 5", Icon: icons.Bell(), KeepOpen: true},
		{ID: "i6", Label: "Act 6", Icon: icons.Wrench(), KeepOpen: true},
	}

	tt := ui.NewTester(func(c *ui.Context) {
		ui.Box(c).Fill().Center().Children(func() {
			c.Key("tight")
			actioncluster.Cluster(c, &open, items, actioncluster.Options{
				Layout:       actioncluster.LayoutLineDown,
				ReduceMotion: true,
				OnSelect:     func(id string) { hits = append(hits, id) },
			})
		})
	}, 320, 240)

	for _, it := range items {
		node, ok := tt.Access(it.Label)
		if !ok {
			t.Fatalf("missing item %q", it.Label)
		}
		tt.ClickAt(node.Bounds.X+node.Bounds.W/2, node.Bounds.Y+node.Bounds.H/2)
	}
	if len(hits) != len(items) {
		t.Fatalf("tight viewport hit %d/%d items (%v); overlapping buttons blocked pointer hits", len(hits), len(items), hits)
	}
}

func TestClusterStableIdentityAcrossInsertAndSyncReopen(t *testing.T) {
	open := true
	reopenOnSelect := true
	items := []actioncluster.Item{
		{ID: "alpha", Label: "Shared", Icon: icons.FileText(), KeepOpen: true},
		{ID: "beta", Label: "Focus target", Icon: icons.Terminal(), KeepOpen: true},
	}

	tt := ui.NewTester(func(c *ui.Context) {
		ui.Box(c).Fill().Center().Children(func() {
			c.Key("ident")
			actioncluster.Cluster(c, &open, items, actioncluster.Options{
				Label:        "Quick actions",
				Layout:       actioncluster.LayoutFanUp,
				ReduceMotion: true,
				OnSelect: func(id string) {
					if id == "reopen" && reopenOnSelect {
						open = true
					}
				},
			})
		})
	}, 480, 360)

	// Focus beta, then prepend a new item before it: focus must remain on beta.
	tt.Key(0, ui.KeyTab)
	for range 6 {
		if tt.Focused("Focus target") {
			break
		}
		tt.Key(0, ui.KeyTab)
	}
	if !tt.Focused("Focus target") {
		t.Fatal("could not focus beta before insertion")
	}
	items = append([]actioncluster.Item{{ID: "zero", Label: "Shared", Icon: icons.Plus(), KeepOpen: true}}, items...)
	tt.Frame()
	if !tt.Focused("Focus target") {
		t.Fatal("prepending sibling item disrupted focus identity of beta")
	}

	// Synchronous reopen inside OnSelect must not leave a stale returnFocus for a
	// later outside click.
	items = []actioncluster.Item{
		{ID: "reopen", Label: "Reopen item", Icon: icons.RefreshCw(), KeepOpen: false},
	}
	tt.Frame()
	if err := tt.Click("Reopen item"); err != nil {
		t.Fatalf("click reopen item: %v", err)
	}
	if !open {
		t.Fatal("synchronous OnSelect reopen did not keep cluster open")
	}
	tt.ClickAt(6, 6)
	if open {
		t.Fatal("outside click after sync reopen should close")
	}
	if tt.Focused("Quick actions") {
		t.Fatal("stale returnFocus from prior close stole focus on outside click")
	}
}

func TestClusterAnimatedRetractionClearsCanvasAndOLEDDrawsBridgeNeck(t *testing.T) {
	open := false
	var actions []string
	oled := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack})

	tt := ui.NewTester(func(c *ui.Context) {
		theme.Adopt(c, oled)
		ui.Box(c).Fill().Background(oled.Theme.Background).Center().Children(func() {
			c.Key("oled")
			actioncluster.Cluster(c, &open, sampleItems(&actions), actioncluster.Options{
				Layout: actioncluster.LayoutLineUp,
			})
		})
	}, 360, 280)

	if tt.FramePending() {
		t.Fatal("initial collapsed cluster scheduled idle frame")
	}
	closedImg := cloneRGBA(tt.Image())

	open = true
	tt.Frame()
	// Advance to bridge-stretching phase where item 0 pulls upward from trigger.
	for range 4 {
		tt.Advance(16 * time.Millisecond)
	}
	midImg := tt.Image()
	// Check the bridge neck corridor strictly above trigger top edge (center is
	// at 180,140; trigger radius 22 -> top edge 118; inspect y in [104..117]).
	neckPixels := 0
	for y := 104; y <= 117; y++ {
		for x := 162; x <= 198; x++ {
			r, g, b, a := midImg.At(x, y).RGBA()
			if a > 0 && (r > 0x0800 || g > 0x0800 || b > 0x0800) {
				neckPixels++
			}
		}
	}
	if neckPixels == 0 {
		t.Fatal("expected visible OLED contour pixels in the bridge neck region above trigger")
	}

	// Settled LineUp (SizeSmall) must detach completely: no residual bridge neck
	// pixels between settled adjacent circles.
	for range 80 {
		tt.Advance(16 * time.Millisecond)
	}
	tt.Frame()
	settledImg := tt.Image()
	n0, ok0 := tt.Access("Quick note")
	n1, ok1 := tt.Access("Unavailable")
	if !ok0 || !ok1 {
		t.Fatal("missing settled items for detach check")
	}
	c0x, c0y := n0.Bounds.X+n0.Bounds.W/2, n0.Bounds.Y+n0.Bounds.H/2
	c1x, c1y := n1.Bounds.X+n1.Bounds.W/2, n1.Bounds.Y+n1.Bounds.H/2
	midX, midY := int((c0x+c1x)/2), int((c0y+c1y)/2)
	r, g, b, _ := settledImg.At(midX, midY).RGBA()
	if r > 0x0800 || g > 0x0800 || b > 0x0800 {
		t.Fatalf("expected detached black gap at (%d,%d), got bright residual pixel (%x,%x,%x)", midX, midY, r, g, b)
	}

	// Reverse mid-flight and settle completely: canvas must return to resting pixels.
	open = false
	tt.Frame()
	for range 80 {
		tt.Advance(16 * time.Millisecond)
	}
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("settled collapsed cluster still has pending animation frames")
	}
	if !bytes.Equal(tt.Image().Pix, closedImg.Pix) {
		t.Fatal("retracted overlay left residual pixels on canvas after settling")
	}
}

func TestClusterRouteHideSnapsImmediatelyAndLateDisabledStopsPulse(t *testing.T) {
	open := true
	hideRoute := false
	disableAncestor := false

	tt := ui.NewTester(func(c *ui.Context) {
		root := ui.Box(c).Fill().Center()
		root.Children(func() {
			route := ui.Box(c.Key("route")).Hidden(hideRoute)
			route.Children(func() {
				c.Key("pulsing")
				actioncluster.Cluster(c, &open, []actioncluster.Item{
					{
						ID:       "bot",
						Label:    "Guard bot",
						Icon:     icons.Bot(),
						Status:   actioncluster.StatusSuccess,
						Pulse:    true,
						KeepOpen: true,
					},
				}, actioncluster.Options{Layout: actioncluster.LayoutFanUp})
			})
		})
		root.Disabled(disableAncestor)
	}, 360, 260)

	// Let opening settle; active Pulse schedules frames while enabled.
	for range 80 {
		tt.Advance(16 * time.Millisecond)
	}
	if !tt.FramePending() {
		t.Fatal("expected active Pulse status indicator to animate while enabled")
	}

	// Late ancestor disable must close cluster and stop Pulse frames.
	disableAncestor = true
	tt.Frame()
	tt.Frame()
	if open || tt.FramePending() {
		t.Fatalf("late ancestor disable should close and halt pulse frames: open=%v pending=%v", open, tt.FramePending())
	}

	// Re-enable, reopen, then hide route: must retire immediately without
	// lingering closing animation frames over hidden route.
	disableAncestor = false
	open = true
	tt.Frame()
	if !open {
		t.Fatal("reopen before route hide failed")
	}
	hideRoute = true
	tt.Frame()
	tt.Frame()
	if open || tt.FramePending() {
		t.Fatalf("hiding anchor route must snap-retire immediately: open=%v pending=%v", open, tt.FramePending())
	}
}

func TestClusterHoverCorridorAutoRetractAndEscapeSuppression(t *testing.T) {
	open := false
	var actions []string

	tt := ui.NewTester(func(c *ui.Context) {
		ui.Box(c).Fill().Center().Children(func() {
			c.Key("hover")
			actioncluster.Cluster(c, &open, sampleItems(&actions), actioncluster.Options{
				Label:        "Hover actions",
				CloseLabel:   "Close actions",
				Layout:       actioncluster.LayoutLineUp,
				HoverOpen:    true,
				ReduceMotion: true,
			})
		})
	}, 420, 320)

	trig, ok := tt.Access("Hover actions")
	if !ok {
		t.Fatal("missing trigger")
	}
	cx := trig.Bounds.X + trig.Bounds.W/2
	cy := trig.Bounds.Y + trig.Bounds.H/2
	tt.Move(cx, cy)
	tt.Advance(220 * time.Millisecond)
	if !open {
		t.Fatal("expected HoverOpen to expand after dwell")
	}

	// Hovering inside the bridge corridor between trigger and item 0 beyond the
	// close grace delay must keep the cluster open.
	item0, ok := tt.Access("Quick note")
	if !ok {
		t.Fatal("missing item 0")
	}
	midY := (cy + (item0.Bounds.Y + item0.Bounds.H/2)) / 2
	tt.Move(cx, midY)
	tt.Advance(260 * time.Millisecond)
	if !open {
		t.Fatal("hovering in bridge corridor should keep HoverOpen cluster expanded")
	}

	// Escape while pointer stays over trigger must close and suppress immediate
	// hover reopen until pointer leaves.
	tt.Move(cx, cy)
	tt.Key(0, ui.KeyEscape)
	if open {
		t.Fatal("Escape should close HoverOpen cluster")
	}
	tt.Advance(250 * time.Millisecond)
	if open {
		t.Fatal("Escape should suppress HoverOpen reopen while pointer remains on trigger")
	}

	// Re-enter after leaving, then move away: must close and unmount items
	// without requiring an extra manual tt.Frame().
	tt.Move(4, 4)
	tt.Move(cx, cy)
	tt.Advance(220 * time.Millisecond)
	if !open {
		t.Fatal("expected HoverOpen to reopen after re-entering trigger")
	}
	tt.Move(4, 4)
	tt.Advance(220 * time.Millisecond)
	if open {
		t.Fatal("expected HoverOpen to close after leaving")
	}
	if _, stillMounted := tt.Access("Quick note"); stillMounted {
		t.Fatal("HoverOpen retraction did not invalidate to unmount overlay items")
	}
}

func TestClusterNilOpenAndUnmountReset(t *testing.T) {
	var got ui.Element
	ui.NewTester(func(c *ui.Context) {
		got = actioncluster.Cluster(c, nil, nil, actioncluster.Options{})
	}, 200, 200)
	if got.Valid() {
		t.Fatal("Cluster with nil open must return zero Element")
	}

	open := true
	mounted := true
	var actions []string
	tt := ui.NewTester(func(c *ui.Context) {
		if !mounted {
			ui.Box(c).Fill()
			return
		}
		ui.Box(c).Fill().Center().Children(func() {
			c.Key("unmount")
			actioncluster.Cluster(c, &open, sampleItems(&actions), actioncluster.Options{ReduceMotion: true})
		})
	}, 320, 240)
	if !open {
		t.Fatal("expected mounted cluster to stay open")
	}
	mounted = false
	tt.Frame()
	if open {
		t.Fatal("unmounting cluster must reset open to false")
	}
}

func cloneRGBA(src *image.RGBA) *image.RGBA {
	dst := image.NewRGBA(src.Bounds())
	copy(dst.Pix, src.Pix)
	return dst
}

// countLocalInkPixels counts pixels inside a centered square box around (cx, cy)
// whose RGB differs noticeably from surfaceCol, isolating glyph ink from background.
func countLocalInkPixels(img *image.RGBA, cx, cy, half int, surfaceCol ui.Color) int {
	b := img.Bounds()
	x0, x1 := max(b.Min.X, cx-half), min(b.Max.X-1, cx+half)
	y0, y1 := max(b.Min.Y, cy-half), min(b.Max.Y-1, cy+half)
	n := 0
	for y := y0; y <= y1; y++ {
		for x := x0; x <= x1; x++ {
			c := img.RGBAAt(x, y)
			dr := absDiffU8(c.R, surfaceCol.R)
			dg := absDiffU8(c.G, surfaceCol.G)
			db := absDiffU8(c.B, surfaceCol.B)
			if dr+dg+db > 60 {
				n++
			}
		}
	}
	return n
}

func absDiffU8(a, b uint8) int {
	if a > b {
		return int(a - b)
	}
	return int(b - a)
}

func TestClusterLandingFramePaintsForegroundInBothDirections(t *testing.T) {
	open := false
	oled := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack})
	surfaceCol := oled.Tokens().Surface.Canvas
	surfaceCol.A = 255
	var actions []string

	tt := ui.NewTester(func(c *ui.Context) {
		theme.Adopt(c, oled)
		ui.Box(c).Fill().Background(oled.Theme.Background).Center().Children(func() {
			c.Key("landing")
			actioncluster.Cluster(c, &open, sampleItems(&actions), actioncluster.Options{
				Label:      "Quick actions",
				CloseLabel: "Close actions",
				Layout:     actioncluster.LayoutLineUp,
			})
		})
	}, 360, 280)

	trigNode, ok := tt.Access("Quick actions")
	if !ok {
		t.Fatal("missing initial trigger")
	}
	trigCX := int(trigNode.Bounds.X + trigNode.Bounds.W/2)
	trigCY := int(trigNode.Bounds.Y + trigNode.Bounds.H/2)

	// Expand and capture every frame until settled; check the landing frame where
	// motion finishes between Build and Draw (before the next settled rebuild).
	open = true
	tt.Frame()
	item0Node, ok := tt.Access("Quick note")
	if !ok {
		t.Fatal("missing expanded item 0")
	}
	item0CX := int(item0Node.Bounds.X + item0Node.Bounds.W/2)
	item0CY := int(item0Node.Bounds.Y + item0Node.Bounds.H/2)

	minExpandTrigInk := math.MaxInt
	minExpandItemInk := math.MaxInt
	sampledItem := false
	sawExpandLanding := false
	for step := range 120 {
		tt.Advance(16 * time.Millisecond)
		img := tt.Image()
		tInk := countLocalInkPixels(img, trigCX, trigCY, 10, surfaceCol)
		iInk := countLocalInkPixels(img, item0CX, item0CY, 10, surfaceCol)
		if tInk < minExpandTrigInk {
			minExpandTrigInk = tInk
		}
		if step > 15 {
			sampledItem = true
			if iInk < minExpandItemInk {
				minExpandItemInk = iInk
			}
		}
		if !tt.FramePending() {
			sawExpandLanding = true
			break
		}
	}
	if !sawExpandLanding {
		t.Fatal("expand animation did not settle")
	}
	if !sampledItem || minExpandItemInk == math.MaxInt {
		t.Fatal("expand loop settled before sampling item ink past step 15")
	}
	tt.Frame()
	settledOpenImg := tt.Image()
	settledOpenTrigInk := countLocalInkPixels(settledOpenImg, trigCX, trigCY, 10, surfaceCol)
	settledOpenItemInk := countLocalInkPixels(settledOpenImg, item0CX, item0CY, 10, surfaceCol)
	if settledOpenTrigInk == 0 || settledOpenItemInk == 0 {
		t.Fatalf("expected non-zero settled open ink: trig=%d item=%d", settledOpenTrigInk, settledOpenItemInk)
	}
	if minExpandTrigInk < settledOpenTrigInk/2 {
		t.Fatalf("trigger glyph vanished during expand landing: min=%d settled=%d", minExpandTrigInk, settledOpenTrigInk)
	}
	if minExpandItemInk < settledOpenItemInk/2 {
		t.Fatalf("item glyph vanished during expand landing: min=%d settled=%d", minExpandItemInk, settledOpenItemInk)
	}

	// Collapse and verify trigger glyph stays visible through the landing frame
	// and stops scheduling frames once retracted.
	open = false
	tt.Frame()
	minCloseTrigInk := math.MaxInt
	sawCloseLanding := false
	for range 120 {
		tt.Advance(16 * time.Millisecond)
		img := tt.Image()
		tInk := countLocalInkPixels(img, trigCX, trigCY, 10, surfaceCol)
		if tInk < minCloseTrigInk {
			minCloseTrigInk = tInk
		}
		if !tt.FramePending() {
			sawCloseLanding = true
			break
		}
	}
	if !sawCloseLanding {
		t.Fatal("collapse animation did not settle")
	}
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("settled collapsed cluster still has FramePending")
	}
	settledClosedTrigInk := countLocalInkPixels(tt.Image(), trigCX, trigCY, 10, surfaceCol)
	if settledClosedTrigInk == 0 {
		t.Fatal("expected non-zero settled closed trigger ink")
	}
	if minCloseTrigInk < settledClosedTrigInk/2 {
		t.Fatalf("trigger glyph vanished during collapse landing: min=%d settled=%d", minCloseTrigInk, settledClosedTrigInk)
	}
}

func TestClusterShortcutsYieldToFocusedTextInput(t *testing.T) {
	open := false
	draft := ""
	var selected []string
	items := []actioncluster.Item{
		{ID: "alpha", Label: "Alpha", Icon: icons.FileText(), Shortcut: "a", KeepOpen: true},
		{ID: "one", Label: "One", Icon: icons.Terminal(), Shortcut: "1", KeepOpen: true},
	}

	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Padding(16).Gap(20).Children(func() {
			ui.TextInput(c.Key("draft"), &draft).Width(200).Height(32).Label("Draft input")
			ui.Button(c.Key("other"), "Other control")
			ui.Box(c).Height(120).Center().Children(func() {
				c.Key("hover-cluster")
				actioncluster.Cluster(c, &open, items, actioncluster.Options{
					Label:        "Hover actions",
					CloseLabel:   "Close actions",
					Layout:       actioncluster.LayoutFanUp,
					HoverOpen:    true,
					ReduceMotion: true,
					OnSelect:     func(id string) { selected = append(selected, id) },
				})
			})
		})
	}, 420, 320)

	// Expand the HoverOpen cluster via pointer dwell so no backdrop intercepts clicks.
	trig, ok := tt.Access("Hover actions")
	if !ok {
		t.Fatal("missing trigger")
	}
	cx := trig.Bounds.X + trig.Bounds.W/2
	cy := trig.Bounds.Y + trig.Bounds.H/2
	tt.Move(cx, cy)
	tt.Advance(220 * time.Millisecond)
	if !open {
		t.Fatal("expected HoverOpen cluster to open")
	}

	// Focus the text input while keeping the cluster open.
	if err := tt.Click("Draft input"); err != nil {
		t.Fatalf("click Draft input: %v", err)
	}
	if !tt.Focused("Draft input") {
		t.Fatal("expected Draft input to be focused")
	}
	if !open {
		t.Fatal("expected HoverOpen cluster to remain open during grace window")
	}

	tt.TypeKey(0, ui.KeyA, "a")
	tt.TypeKey(0, ui.Key1, "1")
	if draft != "a1" {
		t.Fatalf("draft = %q, want %q", draft, "a1")
	}
	if len(selected) != 0 {
		t.Fatalf("single-key shortcuts escaped focused text input: selected=%v", selected)
	}
	if !tt.Focused("Draft input") {
		t.Fatal("focus left Draft input after typing shortcut characters")
	}

	// Move focus to a non-text control while cluster is open: shortcut must fire.
	open = true
	tt.Move(cx, cy)
	tt.Frame()
	if err := tt.Click("Other control"); err != nil {
		t.Fatalf("click Other control: %v", err)
	}
	tt.Key(0, ui.KeyA)
	if len(selected) != 1 || selected[0] != "alpha" {
		t.Fatalf("shortcut did not fire without text focus: selected=%v", selected)
	}
}

func TestClusterShortcutsYieldToCustomTextReceiver(t *testing.T) {
	open := true
	customText := ""
	var selected []string
	items := []actioncluster.Item{
		{ID: "alpha", Label: "Alpha", Icon: icons.FileText(), Shortcut: "a", KeepOpen: true},
	}

	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Padding(16).Gap(20).Children(func() {
			custom := ui.Box(c.Key("custom-editor")).Width(200).Height(32).
				Focusable().Label("Custom editor").
				TextCaret(ui.Rect{W: 1, H: 16}).
				HandleInput(func(ev ui.InputEvent) bool {
					if ev.Kind == ui.InputText {
						customText += ev.Text
						return true
					}
					return false
				})
			custom.OnClick(func() {})
			ui.Box(c).Height(120).Center().Children(func() {
				c.Key("hover-cluster")
				actioncluster.Cluster(c, &open, items, actioncluster.Options{
					Label:        "Hover actions",
					CloseLabel:   "Close actions",
					Layout:       actioncluster.LayoutFanUp,
					HoverOpen:    true,
					ReduceMotion: true,
					OnSelect:     func(id string) { selected = append(selected, id) },
				})
			})
		})
	}, 420, 320)

	// Focus the custom text receiver via Tab so FocusTakesText() is true while
	// InputKeyDown is not consumed by the receiver itself.
	for range 6 {
		if tt.Focused("Custom editor") {
			break
		}
		tt.Key(0, ui.KeyTab)
	}
	if !tt.Focused("Custom editor") {
		t.Fatal("failed to focus custom text receiver")
	}
	tt.TypeKey(0, ui.KeyA, "a")
	if customText != "a" {
		t.Fatalf("customText = %q, want %q", customText, "a")
	}
	if len(selected) != 0 {
		t.Fatalf("single-key shortcut escaped custom text receiver: selected=%v", selected)
	}
	if !tt.Focused("Custom editor") {
		t.Fatal("focus left custom text receiver")
	}
}

func TestClusterFallbackLabelsLocaleAndOverrides(t *testing.T) {
	checkCase := func(t *testing.T, locale, label, closeLabel, wantOpen, wantClose string) {
		t.Helper()
		open := false
		tt := ui.NewTester(func(c *ui.Context) {
			ui.Box(c).Fill().Center().Children(func() {
				c.Key("loc-cluster")
				actioncluster.Cluster(c, &open, []actioncluster.Item{
					{ID: "a", Label: "Item A", Icon: icons.FileText()},
				}, actioncluster.Options{
					Label:        label,
					CloseLabel:   closeLabel,
					ReduceMotion: true,
				})
			})
		}, 320, 240)
		tt.SetLocale(locale)
		if _, ok := tt.Access(wantOpen); !ok {
			t.Fatalf("collapsed trigger label want %q not found in locale %q", wantOpen, locale)
		}
		open = true
		tt.Frame()
		if _, ok := tt.Access(wantClose); !ok {
			t.Fatalf("expanded trigger label want %q not found in locale %q", wantClose, locale)
		}
	}

	cases := []struct {
		name       string
		locale     string
		label      string
		closeLabel string
		wantOpen   string
		wantClose  string
	}{
		{"empty locale", "", "", "", "Quick actions", "Close actions"},
		{"non-zh locale fr without override", "fr", "", "", "Quick actions", "Close actions"},
		{"zh-TW", "zh-TW", "", "", "快捷操作", "收起操作"},
		{"zh-Hans", "zh-Hans", "", "", "快捷操作", "收起操作"},
		{"custom label only en", "en", "Tools", "", "Tools", "Close actions"},
		{"custom close only zh", "zh-Hans", "", "关闭工具", "快捷操作", "关闭工具"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			checkCase(t, tc.locale, tc.label, tc.closeLabel, tc.wantOpen, tc.wantClose)
		})
	}

	// Register a host catalog overriding mila.actionClusterLabel for French:
	// the French override must win for fr while unoverridden keys still fall
	// back to English and explicit Options remain highest priority.
	hostCatalog, err := i18n.NewCatalog(fstest.MapFS{
		"en.json": {Data: []byte(`{}`)},
		"fr.json": {Data: []byte(`{"mila.actionClusterLabel":"Actions rapides"}`)},
	}, "en")
	if err != nil {
		t.Fatal(err)
	}
	i18n.Register(hostCatalog)

	t.Run("host fr catalog override", func(t *testing.T) {
		checkCase(t, "fr", "", "", "Actions rapides", "Close actions")
	})
	t.Run("explicit option beats host fr override", func(t *testing.T) {
		checkCase(t, "fr", "Custom tools", "Fermer", "Custom tools", "Fermer")
	})
	t.Run("unoverridden non-zh locale still falls back to English", func(t *testing.T) {
		checkCase(t, "de", "", "", "Quick actions", "Close actions")
	})
}

func TestClusterShortcutWithSuffixedExplicitID(t *testing.T) {
	open := true
	var selected string
	items := []actioncluster.Item{{ID: "a", Label: "First"}, {ID: "a", Label: "Second"}, {ID: "a#1", Label: "Third", Shortcut: "t"}}
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Box(c).Fill().Center().Children(func() {
			actioncluster.Cluster(c, &open, items, actioncluster.Options{Label: "Actions", ReduceMotion: true, OnSelect: func(id string) { selected = id }})
		})
	}, 480, 360)
	tt.Key(0, ui.KeyT)
	if selected != "a#1" {
		t.Fatalf("shortcut selected %q, want explicit suffixed ID", selected)
	}
}

func BenchmarkClusterFrame(b *testing.B) {
	for _, name := range []string{"Closed", "Open"} {
		b.Run(name, func(b *testing.B) {
			open := name == "Open"
			var actions []string
			items := sampleItems(&actions)
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Box(c).Fill().Center().Children(func() { actioncluster.Cluster(c, &open, items, actioncluster.Options{ReduceMotion: true}) })
			}, 480, 360)
			tt.Frame()
			for b.Loop() {
				tt.Frame()
			}
		})
	}
}

func TestReopenAfterChangingRetractingItems(t *testing.T) {
	open := true
	items := []actioncluster.Item{{ID: "a", Label: "A", Shortcut: "1"}, {ID: "b", Label: "B", Shortcut: "2"}}
	var selected string
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Box(c).Fill().Center().Children(func() {
			actioncluster.Cluster(c, &open, items, actioncluster.Options{OnSelect: func(id string) { selected = id }})
		})
	}, 480, 360)
	tt.Frame()
	open = false
	tt.Frame()
	items[0] = actioncluster.Item{ID: "new", Label: "New", Shortcut: "3"}
	items[0], items[1] = items[1], items[0]
	tt.Advance(16 * time.Millisecond)
	open = true
	tt.Frame()
	tt.Key(0, ui.Key3)
	if selected != "new" || open {
		t.Fatalf("selected=%q open=%v", selected, open)
	}
}
