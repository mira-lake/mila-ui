package actioncluster_test

import (
	"bytes"
	"fmt"
	"image"
	"math"
	"testing"
	"testing/fstest"
	"time"

	"github.com/egoist/mygo/i18n"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/actioncluster"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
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

func fillCenter() s.Attr {
	return s.Of(s.Width(s.Percent(100)), s.Height(s.Percent(100)), s.Align(s.Center), s.Justify(s.Center))
}

func findAccess(h *testkit.Harness, name string) (ui.AccessInfo, bool) {
	return h.AccessNamed(name)
}

func hasPendingWork(h *testkit.Harness) bool {
	return h.FrameRequested() || h.Timers() > 0
}

func TestClusterClickOpenSelectAndOutsideDismiss(t *testing.T) {
	open := ui.NewSignal(false)
	var selected []string
	var actions []string

	h := testkit.New(t, func() {
		ui.Box().Style(fillCenter()).Children(func() {
			actioncluster.Cluster(open, sampleItems(&actions), actioncluster.Options{
				Label:      prop.Str("Quick actions"),
				CloseLabel: prop.Str("Close actions"),
				Layout:     actioncluster.LayoutFanUp,
				OnSelect: func(id string) {
					selected = append(selected, id)
				},
			})
		})
	}, testkit.WithSize(480, 360), testkit.WithReduceMotion(true))

	if _, ok := findAccess(h, "Quick note"); ok {
		t.Fatal("items should not be mounted while collapsed")
	}

	if err := h.Click("Quick actions"); err != nil {
		t.Fatalf("click trigger: %v", err)
	}
	if !open.Peek() {
		t.Fatal("expected cluster to open on trigger click")
	}
	item, ok := findAccess(h, "Quick note")
	if !ok {
		t.Fatal("expected expanded item to be accessible")
	}
	trigger := h.MustAccessByRole(ui.RoleMenuButton, "Close actions")
	h.ClickOutside(unionRect(trigger.Bounds, item.Bounds))
	if open.Peek() {
		t.Fatal("expected outside click to close cluster")
	}
	if len(selected) != 0 || len(actions) != 0 {
		t.Fatalf("unexpected callbacks on dismiss: selected=%v actions=%v", selected, actions)
	}

	if err := h.Click("Quick actions"); err != nil {
		t.Fatalf("reopen trigger: %v", err)
	}
	if !open.Peek() {
		t.Fatal("expected reopen")
	}
	if err := h.Click("Quick note"); err != nil {
		t.Fatalf("click item: %v", err)
	}
	if open.Peek() {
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
	open := ui.NewSignal(true)
	active := ui.NewSignal(false)
	var hits []string

	h := testkit.New(t, func() {
		ui.Box().Style(fillCenter()).Children(func() {
			actioncluster.Cluster(open, func() []actioncluster.Item {
				return []actioncluster.Item{
					{
						ID:       "guard",
						Label:    "Guard bot",
						Icon:     icons.Bot(),
						Active:   active.Get(),
						KeepOpen: true,
						Status:   actioncluster.StatusSuccess,
						OnAction: func() { active.Set(!active.Peek()) },
					},
					{
						ID:       "locked",
						Label:    "Locked action",
						Icon:     icons.Lock(),
						Disabled: true,
					},
				}
			}, actioncluster.Options{
				Layout:   actioncluster.LayoutLineDown,
				OnSelect: func(id string) { hits = append(hits, id) },
			})
		})
	}, testkit.WithSize(480, 360), testkit.WithReduceMotion(true))
	h.Frame()

	if err := h.Click("Guard bot"); err != nil {
		t.Fatalf("click Guard bot: %v", err)
	}
	if !open.Peek() || !active.Peek() || len(hits) != 1 || hits[0] != "guard" {
		t.Fatalf("unexpected KeepOpen state: open=%v active=%v hits=%v", open.Peek(), active.Peek(), hits)
	}

	// Disabled item must be present in accessibility tree and ignore pointer clicks.
	locked, ok := findAccess(h, "Locked action")
	if !ok {
		t.Fatal("expected disabled item to remain readable in accessibility tree")
	}
	h.ClickAt(ui.Point{X: locked.Bounds.X + locked.Bounds.W/2, Y: locked.Bounds.Y + locked.Bounds.H/2})
	if len(hits) != 1 {
		t.Fatalf("disabled item fired callback: hits=%v", hits)
	}
}

func TestClusterKeyboardTabEnterDownShortcutsAndEscape(t *testing.T) {
	open := ui.NewSignal(false)
	var selected []string
	var actions []string

	h := testkit.New(t, func() {
		ui.Box().Style(fillCenter()).Children(func() {
			actioncluster.Cluster(open, sampleItems(&actions), actioncluster.Options{
				Label:      prop.Str("Quick actions"),
				CloseLabel: prop.Str("Close actions"),
				Layout:     actioncluster.LayoutFanUp,
				OnSelect:   func(id string) { selected = append(selected, id) },
			})
		})
	}, testkit.WithSize(480, 360), testkit.WithReduceMotion(true))

	// Tab to trigger, Enter opens (focus remains on trigger), then Down must
	// hand off to overlay navigation instead of being swallowed by host trigger.
	h.Key(0, ui.KeyTab)
	h.Key(0, ui.KeyEnter)
	if !open.Peek() {
		t.Fatal("Enter on focused trigger should open cluster")
	}
	h.Key(0, ui.KeyDown)
	if !h.Focused("Quick note") {
		t.Fatal("Down arrow after Enter-open should focus first enabled item")
	}

	// Right skips disabled item "Unavailable" and lands on "Open terminal".
	h.Key(0, ui.KeyRight)
	if !h.Focused("Open terminal") {
		t.Fatal("Right arrow should skip disabled item and focus Open terminal")
	}

	// Escape closes and returns focus to trigger.
	h.Key(0, ui.KeyEscape)
	if open.Peek() {
		t.Fatal("Escape should close cluster")
	}
	if !h.Focused("Quick actions") {
		t.Fatal("Escape should return focus to trigger")
	}

	// Reopen with Down and verify single-key shortcuts.
	h.Key(0, ui.KeyDown)
	if !open.Peek() {
		t.Fatal("reopen with Down failed")
	}
	h.Key(0, ui.Key2)
	if !open.Peek() || len(selected) != 0 {
		t.Fatalf("disabled shortcut 2 should not fire: open=%v selected=%v", open.Peek(), selected)
	}
	h.Key(0, ui.Key3)
	if open.Peek() || len(selected) != 1 || selected[0] != "terminal" {
		t.Fatalf("shortcut 3 failed: open=%v selected=%v", open.Peek(), selected)
	}
}

func TestClusterDuplicateShortcutsOnlyRenderOneBadge(t *testing.T) {
	open := ui.NewSignal(true)
	var hits []string

	h := testkit.New(t, func() {
		ui.Box().Style(fillCenter()).Children(func() {
			actioncluster.Cluster(open, []actioncluster.Item{
				{ID: "first", Label: "First A", Icon: icons.FileText(), Shortcut: "a", KeepOpen: true},
				{ID: "second", Label: "Second A", Icon: icons.Terminal(), Shortcut: "A", KeepOpen: true},
			}, actioncluster.Options{
				Layout:   actioncluster.LayoutFanUp,
				OnSelect: func(id string) { hits = append(hits, id) },
			})
		})
	}, testkit.WithSize(420, 300), testkit.WithReduceMotion(true))
	h.Frame()

	countA := 0
	for _, txt := range h.Texts() {
		if txt == "A" {
			countA++
		}
	}
	if countA != 1 {
		t.Fatalf("duplicate shortcut badge count = %d, want 1 (texts=%v)", countA, h.Texts())
	}

	h.Key(0, ui.KeyA)
	if len(hits) != 1 || hits[0] != "first" {
		t.Fatalf("shortcut A hit = %v, want [first]", hits)
	}
}

func TestClusterTranslatedParentAndResizeStayAlignedAndIdle(t *testing.T) {
	open := ui.NewSignal(false)
	var actions []string

	h := testkit.New(t, func() {
		ui.Box().Style(fillCenter(), s.Translate(40, 20)).Children(func() {
			actioncluster.Cluster(open, sampleItems(&actions), actioncluster.Options{
				Label:      prop.Str("Quick actions"),
				CloseLabel: prop.Str("Close actions"),
				Layout:     actioncluster.LayoutFanUp,
			})
		})
	}, testkit.WithSize(480, 360), testkit.WithReduceMotion(true))

	trig, ok := findAccess(h, "Quick actions")
	if !ok {
		t.Fatal("missing translated trigger")
	}
	if err := h.Click("Quick actions"); err != nil {
		t.Fatalf("click translated trigger: %v", err)
	}
	if !open.Peek() {
		t.Fatal("expected translated trigger to open")
	}
	closeNode, ok := findAccess(h, "Close actions")
	if !ok {
		t.Fatal("missing overlay close trigger")
	}
	if math.Abs(float64(closeNode.Bounds.X-trig.Bounds.X)) > 1 || math.Abs(float64(closeNode.Bounds.Y-trig.Bounds.Y)) > 1 {
		t.Fatalf("overlay trigger misaligned with translated host: overlay=%+v host=%+v", closeNode.Bounds, trig.Bounds)
	}
	if h.FrameRequested() {
		t.Fatal("translated settled cluster should not loop invalidations")
	}

	// Resizing the window keeps items in bounds and settles cleanly.
	h.Resize(360, 260)
	h.Frame()
	if hasPendingWork(h) {
		t.Fatal("resized settled cluster should not keep scheduling frames")
	}
	trigAfter, ok1 := findAccess(h, "Quick actions")
	closeAfter, ok2 := findAccess(h, "Close actions")
	if ok1 && ok2 {
		if math.Abs(float64(closeAfter.Bounds.X-trigAfter.Bounds.X)) > 1 || math.Abs(float64(closeAfter.Bounds.Y-trigAfter.Bounds.Y)) > 1 {
			t.Fatalf("resized overlay trigger misaligned: overlay=%+v host=%+v", closeAfter.Bounds, trigAfter.Bounds)
		}
	}
}

func TestClusterTightViewportMultiItemAllHittable(t *testing.T) {
	open := ui.NewSignal(true)
	var hits []string
	items := []actioncluster.Item{
		{ID: "i1", Label: "Act 1", Icon: icons.FileText(), KeepOpen: true},
		{ID: "i2", Label: "Act 2", Icon: icons.Terminal(), KeepOpen: true},
		{ID: "i3", Label: "Act 3", Icon: icons.Bot(), KeepOpen: true},
		{ID: "i4", Label: "Act 4", Icon: icons.Zap(), KeepOpen: true},
		{ID: "i5", Label: "Act 5", Icon: icons.Bell(), KeepOpen: true},
		{ID: "i6", Label: "Act 6", Icon: icons.Wrench(), KeepOpen: true},
	}

	h := testkit.New(t, func() {
		ui.Box().Style(fillCenter()).Children(func() {
			actioncluster.Cluster(open, items, actioncluster.Options{
				Layout:   actioncluster.LayoutLineDown,
				OnSelect: func(id string) { hits = append(hits, id) },
			})
		})
	}, testkit.WithSize(320, 240), testkit.WithReduceMotion(true))
	h.Frame()

	for _, it := range items {
		node, ok := findAccess(h, it.Label)
		if !ok {
			t.Fatalf("missing item %q", it.Label)
		}
		h.ClickAt(ui.Point{X: node.Bounds.X + node.Bounds.W/2, Y: node.Bounds.Y + node.Bounds.H/2})
	}
	if len(hits) != len(items) {
		t.Fatalf("tight viewport hit %d/%d items (%v); overlapping buttons blocked pointer hits", len(hits), len(items), hits)
	}
}

func TestClusterStableIdentityAcrossInsertAndSyncReopen(t *testing.T) {
	open := ui.NewSignal(true)
	reopenOnSelect := true
	items := ui.NewSignalFunc([]actioncluster.Item{
		{ID: "alpha", Label: "Shared", Icon: icons.FileText(), KeepOpen: true},
		{ID: "beta", Label: "Focus target", Icon: icons.Terminal(), KeepOpen: true},
	}, func(_, _ []actioncluster.Item) bool { return false })

	h := testkit.New(t, func() {
		ui.Box().Style(fillCenter()).Children(func() {
			actioncluster.Cluster(open, items, actioncluster.Options{
				Label:  prop.Str("Quick actions"),
				Layout: actioncluster.LayoutFanUp,
				OnSelect: func(id string) {
					if id == "reopen" && reopenOnSelect {
						open.Set(true)
					}
				},
			})
		})
	}, testkit.WithSize(480, 360), testkit.WithReduceMotion(true))
	h.Frame()

	// Focus beta, then prepend a new item before it: focus must remain on beta.
	h.Key(0, ui.KeyTab)
	for range 6 {
		if h.Focused("Focus target") {
			break
		}
		h.Key(0, ui.KeyTab)
	}
	if !h.Focused("Focus target") {
		t.Fatal("could not focus beta before insertion")
	}
	cur := items.Peek()
	items.Set(append([]actioncluster.Item{{ID: "zero", Label: "Shared", Icon: icons.Plus(), KeepOpen: true}}, cur...))
	h.Frame()
	if !h.Focused("Focus target") {
		t.Fatal("prepending sibling item disrupted focus identity of beta")
	}

	// Synchronous reopen inside OnSelect must not leave a stale returnFocus for a
	// later outside click.
	items.Set([]actioncluster.Item{
		{ID: "reopen", Label: "Reopen item", Icon: icons.RefreshCw(), KeepOpen: false},
	})
	h.Frame()
	if err := h.Click("Reopen item"); err != nil {
		t.Fatalf("click reopen item: %v", err)
	}
	if !open.Peek() {
		t.Fatal("synchronous OnSelect reopen did not keep cluster open")
	}
	reopenItem := h.MustFindAccess("Reopen item")
	trigger := h.MustAccessByRole(ui.RoleMenuButton, "")
	h.ClickOutside(unionRect(trigger.Bounds, reopenItem.Bounds))
	if open.Peek() {
		t.Fatal("outside click after sync reopen should close")
	}
	if h.Focused("Quick actions") {
		t.Fatal("stale returnFocus from prior close stole focus on outside click")
	}
}

func TestClusterAnimatedRetractionClearsCanvasAndOLEDDrawsBridgeNeck(t *testing.T) {
	open := ui.NewSignal(false)
	var actions []string

	h := testkit.New(t, func() {
		ui.Box().Style(fillCenter(), s.Background(theme.Color(func(tok *theme.Tokens) s.Color { return tok.Surface.Canvas }))).Children(func() {
			actioncluster.Cluster(open, sampleItems(&actions), actioncluster.Options{
				Layout: actioncluster.LayoutLineUp,
			})
		})
	}, testkit.WithSize(360, 280), testkit.WithMode(theme.AppearanceBlack))
	h.Frame()

	if hasPendingWork(h) {
		t.Fatal("initial collapsed cluster scheduled idle frame")
	}
	closedImg := testkit.CloneRGBA(h.Image())

	open.Set(true)
	h.Frame()
	// Advance to bridge-stretching phase where item 0 pulls upward from trigger.
	h.Advance(64 * time.Millisecond)
	midImg := h.Image()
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

	// Settled LineUp must detach completely: no residual bridge neck
	// pixels between settled adjacent circles.
	h.Advance(1500 * time.Millisecond)
	h.Frame()
	settledImg := h.Image()
	n0, ok0 := findAccess(h, "Quick note")
	n1, ok1 := findAccess(h, "Unavailable")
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
	open.Set(false)
	h.Frame()
	h.Advance(1500 * time.Millisecond)
	h.Frame()
	if hasPendingWork(h) {
		t.Fatal("settled collapsed cluster still has pending animation frames")
	}
	if !bytes.Equal(h.Image().Pix, closedImg.Pix) {
		t.Fatal("retracted overlay left residual pixels on canvas after settling")
	}
}

func TestClusterPurePaintMotionBudget(t *testing.T) {
	open := ui.NewSignal(false)
	var actions []string

	h := testkit.New(t, func() {
		ui.Box().Style(fillCenter()).Children(func() {
			actioncluster.Cluster(open, sampleItems(&actions), actioncluster.Options{
				Layout: actioncluster.LayoutFanUp,
			})
		})
	}, testkit.WithSize(420, 320))
	h.Frame()

	open.Set(true)
	h.Frame() // mount overlay
	h.AssertBudget("expand-steady", testkit.Budget{Made: testkit.Zero, Measured: testkit.Zero}, func() {
		h.Advance(100 * time.Millisecond)
	})

	h.Advance(1500 * time.Millisecond)

	open.Set(false)
	h.Frame() // start retraction
	h.AssertBudget("collapse-steady", testkit.Budget{Made: testkit.Zero, Measured: testkit.Zero}, func() {
		h.Advance(64 * time.Millisecond)
	})
}

func TestClusterRouteHideSnapsImmediatelyAndLateDisabledStopsPulse(t *testing.T) {
	open := ui.NewSignal(true)
	hideRoute := ui.NewSignal(false)
	disableAncestor := ui.NewSignal(false)

	h := testkit.New(t, func() {
		root := ui.Box().Style(fillCenter())
		root.Children(func() {
			route := ui.Box().Hidden(hideRoute)
			route.Children(func() {
				actioncluster.Cluster(open, []actioncluster.Item{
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
	}, testkit.WithSize(360, 260))

	// Let opening settle; active Pulse schedules paced frames while enabled.
	h.Advance(1500 * time.Millisecond)
	if !hasPendingWork(h) {
		t.Fatal("expected active Pulse status indicator to animate while enabled")
	}

	// Late ancestor disable must close cluster and stop Pulse frames.
	disableAncestor.Set(true)
	h.Frame()
	h.Frame()
	h.Advance(100 * time.Millisecond)
	if open.Peek() || hasPendingWork(h) {
		t.Fatalf("late ancestor disable should close and halt pulse frames: open=%v requested=%v timers=%d", open.Peek(), h.FrameRequested(), h.Timers())
	}

	// Re-enable, reopen, then hide route: must retire immediately without
	// lingering closing animation frames over hidden route.
	disableAncestor.Set(false)
	open.Set(true)
	h.Frame()
	if !open.Peek() {
		t.Fatal("reopen before route hide failed")
	}
	hideRoute.Set(true)
	h.Frame()
	h.Frame()
	h.Advance(100 * time.Millisecond)
	if open.Peek() || hasPendingWork(h) {
		t.Fatalf("hiding anchor route must snap-retire immediately: open=%v requested=%v timers=%d", open.Peek(), h.FrameRequested(), h.Timers())
	}
}

func TestClusterHoverCorridorAutoRetractAndEscapeSuppression(t *testing.T) {
	open := ui.NewSignal(false)
	var actions []string

	h := testkit.New(t, func() {
		ui.Box().Style(fillCenter()).Children(func() {
			actioncluster.Cluster(open, sampleItems(&actions), actioncluster.Options{
				Label:      prop.Str("Hover actions"),
				CloseLabel: prop.Str("Close actions"),
				Layout:     actioncluster.LayoutLineUp,
				HoverOpen:  true,
			})
		})
	}, testkit.WithSize(420, 320), testkit.WithReduceMotion(true))

	trig, ok := findAccess(h, "Hover actions")
	if !ok {
		t.Fatal("missing trigger")
	}
	cx := trig.Bounds.X + trig.Bounds.W/2
	cy := trig.Bounds.Y + trig.Bounds.H/2
	h.MoveTo(ui.Point{X: cx, Y: cy})
	h.Advance(220 * time.Millisecond)
	if !open.Peek() {
		t.Fatal("expected HoverOpen to expand after dwell")
	}

	// Hovering inside the bridge corridor between trigger and item 0 beyond the
	// close grace delay must keep the cluster open.
	item0, ok := findAccess(h, "Quick note")
	if !ok {
		t.Fatal("missing item 0")
	}
	midY := (cy + (item0.Bounds.Y + item0.Bounds.H/2)) / 2
	h.MoveTo(ui.Point{X: cx, Y: midY})
	h.Advance(260 * time.Millisecond)
	if !open.Peek() {
		t.Fatal("hovering in bridge corridor should keep HoverOpen cluster expanded")
	}

	// Escape while pointer stays over trigger must close and suppress immediate
	// hover reopen until pointer leaves.
	h.MoveTo(ui.Point{X: cx, Y: cy})
	h.Key(0, ui.KeyEscape)
	if open.Peek() {
		t.Fatal("Escape should close HoverOpen cluster")
	}
	h.Advance(250 * time.Millisecond)
	if open.Peek() {
		t.Fatal("Escape should suppress HoverOpen reopen while pointer remains on trigger")
	}

	// Re-enter after leaving, then move away: must close and unmount items
	// without requiring an extra manual h.Frame().
	h.MoveTo(ui.Point{X: 4, Y: 4})
	h.MoveTo(ui.Point{X: cx, Y: cy})
	h.Advance(220 * time.Millisecond)
	if !open.Peek() {
		t.Fatal("expected HoverOpen to reopen after re-entering trigger")
	}
	h.MoveTo(ui.Point{X: 4, Y: 4})
	h.Advance(220 * time.Millisecond)
	if open.Peek() {
		t.Fatal("expected HoverOpen to close after leaving")
	}
	if _, stillMounted := findAccess(h, "Quick note"); stillMounted {
		t.Fatal("HoverOpen retraction did not invalidate to unmount overlay items")
	}
}

func TestClusterNilOpenAndUnmountReset(t *testing.T) {
	var got ui.Element
	testkit.New(t, func() {
		got = actioncluster.Cluster[[]actioncluster.Item](nil, nil, actioncluster.Options{})
	}, testkit.WithSize(200, 200))
	if got.Valid() {
		t.Fatal("Cluster with nil open must return zero Element")
	}

	open := ui.NewSignal(true)
	mounted := ui.NewSignal(true)
	var actions []string
	h := testkit.New(t, func() {
		ui.Box().Style(fillCenter()).Children(func() {
			ui.Show(mounted.Get, func() {
				actioncluster.Cluster(open, sampleItems(&actions), actioncluster.Options{})
			})
		})
	}, testkit.WithSize(320, 240), testkit.WithReduceMotion(true))
	h.Frame()
	if !open.Peek() {
		t.Fatal("expected mounted cluster to stay open")
	}
	mounted.Set(false)
	h.Frame()
	if open.Peek() {
		t.Fatal("unmounting cluster must reset open to false")
	}
}

func unionRect(a, b ui.Rect) ui.Rect {
	x0 := min(a.X, b.X)
	y0 := min(a.Y, b.Y)
	x1 := max(a.X+a.W, b.X+b.W)
	y1 := max(a.Y+a.H, b.Y+b.H)
	return ui.Rect{X: x0, Y: y0, W: x1 - x0, H: y1 - y0}
}

// countLocalInkPixels counts pixels inside a centered square box around (cx, cy)
// whose RGB differs noticeably from surfaceCol, isolating glyph ink from background.
func countLocalInkPixels(img *image.RGBA, cx, cy, half int, surfaceCol s.Color) int {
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
	open := ui.NewSignal(false)
	oled := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack})
	surfaceCol := theme.WithAlpha8(oled.Tokens().Surface.Canvas, 255)
	var actions []string

	h := testkit.New(t, func() {
		ui.Box().Style(fillCenter(), s.Background(theme.Color(func(tok *theme.Tokens) s.Color { return tok.Surface.Canvas }))).Children(func() {
			actioncluster.Cluster(open, sampleItems(&actions), actioncluster.Options{
				Label:      prop.Str("Quick actions"),
				CloseLabel: prop.Str("Close actions"),
				Layout:     actioncluster.LayoutLineUp,
			})
		})
	}, testkit.WithSize(360, 280), testkit.WithMode(theme.AppearanceBlack))
	h.Frame()

	trigNode, ok := findAccess(h, "Quick actions")
	if !ok {
		t.Fatal("missing initial trigger")
	}
	trigCX := int(trigNode.Bounds.X + trigNode.Bounds.W/2)
	trigCY := int(trigNode.Bounds.Y + trigNode.Bounds.H/2)

	// Expand and capture every frame until settled; check the landing frame where
	// motion finishes inside Draw before the settled rebuild runs.
	open.Set(true)
	h.Frame()
	item0Node, ok := findAccess(h, "Quick note")
	if !ok {
		t.Fatal("missing expanded item 0")
	}
	item0CX := int(item0Node.Bounds.X + item0Node.Bounds.W/2)
	item0CY := int(item0Node.Bounds.Y + item0Node.Bounds.H/2)

	minExpandTrigInk := math.MaxInt
	minExpandItemInk := math.MaxInt
	sampledItem := false
	sawExpandLanding := false
	for step := range 160 {
		h.Advance(16 * time.Millisecond)
		img := h.Image()
		tInk := countLocalInkPixels(img, trigCX, trigCY, 10, surfaceCol)
		iInk := countLocalInkPixels(img, item0CX, item0CY, 10, surfaceCol)
		if tInk < minExpandTrigInk {
			minExpandTrigInk = tInk
		}
		if step > 8 {
			sampledItem = true
			if iInk < minExpandItemInk {
				minExpandItemInk = iInk
			}
		}
		if !hasPendingWork(h) {
			sawExpandLanding = true
			break
		}
	}
	if !sawExpandLanding {
		t.Fatal("expand animation did not settle")
	}
	if !sampledItem || minExpandItemInk == math.MaxInt {
		t.Fatal("expand loop settled before sampling item ink")
	}
	h.Frame()
	settledOpenImg := h.Image()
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
	open.Set(false)
	h.Frame()
	minCloseTrigInk := math.MaxInt
	sawCloseLanding := false
	for range 160 {
		h.Advance(16 * time.Millisecond)
		img := h.Image()
		tInk := countLocalInkPixels(img, trigCX, trigCY, 10, surfaceCol)
		if tInk < minCloseTrigInk {
			minCloseTrigInk = tInk
		}
		if !hasPendingWork(h) {
			sawCloseLanding = true
			break
		}
	}
	if !sawCloseLanding {
		t.Fatal("collapse animation did not settle")
	}
	h.Frame()
	if hasPendingWork(h) {
		t.Fatal("settled collapsed cluster still has pending work")
	}
	settledClosedTrigInk := countLocalInkPixels(h.Image(), trigCX, trigCY, 10, surfaceCol)
	if settledClosedTrigInk == 0 {
		t.Fatal("expected non-zero settled closed trigger ink")
	}
	if minCloseTrigInk < settledClosedTrigInk/2 {
		t.Fatalf("trigger glyph vanished during collapse landing: min=%d settled=%d", minCloseTrigInk, settledClosedTrigInk)
	}
}

func TestClusterShortcutsYieldToFocusedTextInput(t *testing.T) {
	open := ui.NewSignal(false)
	draft := ui.NewSignal("")
	var selected []string
	items := []actioncluster.Item{
		{ID: "alpha", Label: "Alpha", Icon: icons.FileText(), Shortcut: "a", KeepOpen: true},
		{ID: "one", Label: "One", Icon: icons.Terminal(), Shortcut: "1", KeepOpen: true},
	}

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Percent(100)), s.Height(s.Percent(100)), s.Padding(16), s.Gap(20)).Children(func() {
			ui.TextInput(draft).Style(s.Width(200), s.Height(32)).Label("Draft input")
			ui.Button("Other control")
			ui.Box().Style(s.Height(120), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
				actioncluster.Cluster(open, items, actioncluster.Options{
					Label:      prop.Str("Hover actions"),
					CloseLabel: prop.Str("Close actions"),
					Layout:     actioncluster.LayoutFanUp,
					HoverOpen:  true,
					OnSelect:   func(id string) { selected = append(selected, id) },
				})
			})
		})
	}, testkit.WithSize(420, 320), testkit.WithReduceMotion(true))

	// Expand the HoverOpen cluster via pointer dwell so no backdrop intercepts clicks.
	trig, ok := findAccess(h, "Hover actions")
	if !ok {
		t.Fatal("missing trigger")
	}
	cx := trig.Bounds.X + trig.Bounds.W/2
	cy := trig.Bounds.Y + trig.Bounds.H/2
	h.MoveTo(ui.Point{X: cx, Y: cy})
	h.Advance(220 * time.Millisecond)
	if !open.Peek() {
		t.Fatal("expected HoverOpen cluster to open")
	}

	// Focus the text input while keeping the cluster open.
	if err := h.Click("Draft input"); err != nil {
		t.Fatalf("click Draft input: %v", err)
	}
	if !h.Focused("Draft input") {
		t.Fatal("expected Draft input to be focused")
	}
	if !open.Peek() {
		t.Fatal("expected HoverOpen cluster to remain open during grace window")
	}

	h.Key(0, ui.KeyA)
	h.Type("a")
	h.Key(0, ui.Key1)
	h.Type("1")
	if draft.Peek() != "a1" {
		t.Fatalf("draft = %q, want %q", draft.Peek(), "a1")
	}
	if len(selected) != 0 {
		t.Fatalf("single-key shortcuts escaped focused text input: selected=%v", selected)
	}
	if !h.Focused("Draft input") {
		t.Fatal("focus left Draft input after typing shortcut characters")
	}

	// Move focus to a non-text control while cluster is open: shortcut must fire.
	open.Set(true)
	h.MoveTo(ui.Point{X: cx, Y: cy})
	h.Frame()
	if err := h.Click("Other control"); err != nil {
		t.Fatalf("click Other control: %v", err)
	}
	h.Key(0, ui.KeyA)
	if len(selected) != 1 || selected[0] != "alpha" {
		t.Fatalf("shortcut did not fire without text focus: selected=%v", selected)
	}
}

type customTextReceiver struct {
	text string
}

func (r *customTextReceiver) InsertText(str string, _ bool, _, _ int) { r.text += str }
func (r *customTextReceiver) Compose(string, int, bool, int, int)     {}
func (r *customTextReceiver) EndComposition()                         {}
func (r *customTextReceiver) TextInputState() ui.TextInputState {
	return ui.TextInputState{Text: r.text, Start: len(r.text), End: len(r.text), Caret: ui.Rect{W: 1, H: 16}}
}

func TestClusterShortcutsYieldToCustomTextReceiver(t *testing.T) {
	open := ui.NewSignal(true)
	recv := &customTextReceiver{}
	var selected []string
	items := []actioncluster.Item{
		{ID: "alpha", Label: "Alpha", Icon: icons.FileText(), Shortcut: "a", KeepOpen: true},
	}

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Percent(100)), s.Height(s.Percent(100)), s.Padding(16), s.Gap(20)).Children(func() {
			ui.Box().Style(s.Width(200), s.Height(32)).
				Focusable().
				Label("Custom editor").
				TextClient(recv).
				OnClick(func() {})
			ui.Box().Style(s.Height(120), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
				actioncluster.Cluster(open, items, actioncluster.Options{
					Label:      prop.Str("Hover actions"),
					CloseLabel: prop.Str("Close actions"),
					Layout:     actioncluster.LayoutFanUp,
					HoverOpen:  true,
					OnSelect:   func(id string) { selected = append(selected, id) },
				})
			})
		})
	}, testkit.WithSize(420, 320), testkit.WithReduceMotion(true))
	h.Frame()

	// Focus the custom text receiver via Tab so FocusTakesText() is true while
	// InputKeyDown is not consumed by the receiver itself.
	for range 6 {
		if h.Focused("Custom editor") {
			break
		}
		h.Key(0, ui.KeyTab)
	}
	if !h.Focused("Custom editor") {
		t.Fatal("failed to focus custom text receiver")
	}
	h.Key(0, ui.KeyA)
	h.Type("a")
	if recv.text != "a" {
		t.Fatalf("customText = %q, want %q", recv.text, "a")
	}
	if len(selected) != 0 {
		t.Fatalf("single-key shortcut escaped custom text receiver: selected=%v", selected)
	}
	if !h.Focused("Custom editor") {
		t.Fatal("focus left custom text receiver")
	}
}

func TestClusterFallbackLabelsLocaleAndOverrides(t *testing.T) {
	checkCase := func(t *testing.T, locale, label, closeLabel, wantOpen, wantClose string) {
		t.Helper()
		open := ui.NewSignal(false)
		h := testkit.New(t, func() {
			ui.Box().Style(fillCenter()).Children(func() {
				actioncluster.Cluster(open, []actioncluster.Item{
					{ID: "a", Label: "Item A", Icon: icons.FileText()},
				}, actioncluster.Options{
					Label:      prop.Str(label),
					CloseLabel: prop.Str(closeLabel),
				})
			})
		}, testkit.WithSize(320, 240), testkit.WithReduceMotion(true))
		h.SetLocale(locale)
		if _, ok := findAccess(h, wantOpen); !ok {
			t.Fatalf("collapsed trigger label want %q not found in locale %q", wantOpen, locale)
		}
		open.Set(true)
		h.Frame()
		if _, ok := findAccess(h, wantClose); !ok {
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
	open := ui.NewSignal(true)
	var selected string
	items := []actioncluster.Item{
		{ID: "a", Label: "First"},
		{ID: "a", Label: "Second"},
		{ID: "a#1", Label: "Third", Shortcut: "t"},
	}
	h := testkit.New(t, func() {
		ui.Box().Style(fillCenter()).Children(func() {
			actioncluster.Cluster(open, items, actioncluster.Options{
				Label:    prop.Str("Actions"),
				OnSelect: func(id string) { selected = id },
			})
		})
	}, testkit.WithSize(480, 360), testkit.WithReduceMotion(true))
	h.Frame()
	h.Key(0, ui.KeyT)
	if selected != "a#1" {
		t.Fatalf("shortcut selected %q, want explicit suffixed ID", selected)
	}
}

func TestClusterPressThenAncestorDisableDoesNotActivate(t *testing.T) {
	open := ui.NewSignal(false)
	ancDisabled := ui.NewSignal(false)
	var actions []string
	var openHistory []bool

	h := testkit.New(t, func() {
		ui.Watch(open.Get, func(on, prev bool) {
			if on != prev {
				openHistory = append(openHistory, on)
			}
		})
		ui.Box().Style(fillCenter()).Disabled(ancDisabled).Children(func() {
			actioncluster.Cluster(open, sampleItems(&actions), actioncluster.Options{
				Label: prop.Str("Quick actions"),
			})
		})
	}, testkit.WithSize(400, 300), testkit.WithReduceMotion(true))

	trig, ok := findAccess(h, "Quick actions")
	if !ok {
		t.Fatal("missing trigger")
	}
	pt := ui.Point{X: trig.Bounds.X + trig.Bounds.W/2, Y: trig.Bounds.Y + trig.Bounds.H/2}
	h.Press(pt, 0)
	ancDisabled.Set(true)
	// No intermediate h.Frame(): release immediately in the same turn.
	h.Release(pt)
	if open.Peek() || len(openHistory) != 0 {
		t.Fatalf("releasing trigger after no-frame ancestor disable must not open cluster: open=%v history=%v", open.Peek(), openHistory)
	}
}

func TestClusterExpandedItemsBlockedOnNoFrameAncestorDisable(t *testing.T) {
	for _, via := range []string{"pointer", "keyboard", "shortcut"} {
		t.Run(via, func(t *testing.T) {
			open := ui.NewSignal(true)
			ancDisabled := ui.NewSignal(false)
			var selected []string
			var actions []string

			h := testkit.New(t, func() {
				ui.Box().Style(fillCenter()).Disabled(ancDisabled).Children(func() {
					actioncluster.Cluster(open, []actioncluster.Item{
						{
							ID:       "note",
							Label:    "Quick note",
							Icon:     icons.FileText(),
							Shortcut: "n",
							KeepOpen: true,
							OnAction: func() { actions = append(actions, "note") },
						},
					}, actioncluster.Options{
						Label:    prop.Str("Quick actions"),
						OnSelect: func(id string) { selected = append(selected, id) },
					})
				})
			}, testkit.WithSize(420, 320), testkit.WithReduceMotion(true))
			h.Frame()

			itemAcc, ok := findAccess(h, "Quick note")
			if !ok {
				t.Fatal("missing expanded item Quick note")
			}
			itemPt := ui.Point{X: itemAcc.Bounds.X + itemAcc.Bounds.W/2, Y: itemAcc.Bounds.Y + itemAcc.Bounds.H/2}

			switch via {
			case "pointer":
				h.Press(itemPt, 0)
				ancDisabled.Set(true)
				// No intermediate h.Frame() before release.
				h.Release(itemPt)
			case "keyboard":
				if err := h.Focus("Quick note"); err != nil {
					t.Fatalf("focus Quick note: %v", err)
				}
				ancDisabled.Set(true)
				// No intermediate h.Frame() before Space activation.
				h.Key(0, ui.KeySpace)
			case "shortcut":
				ancDisabled.Set(true)
				// No intermediate h.Frame() before single-key shortcut.
				h.Key(0, ui.KeyN)
			}

			if len(selected) != 0 || len(actions) != 0 {
				t.Fatalf("%s activation after no-frame ancestor disable fired callbacks: selected=%v actions=%v", via, selected, actions)
			}
			if open.Peek() {
				t.Fatalf("%s activation after no-frame ancestor disable left cluster open", via)
			}
		})
	}
}

func TestClusterShortcutsDoNotSwallowPrintableKeyForCustomTextClient(t *testing.T) {
	open := ui.NewSignal(true)
	recv := &customTextReceiver{}
	var selected []string
	// Register a lower-priority fallback OverlayShortcut for KeyA before mounting
	// the cluster. MyGo reaches it only when the cluster's OverlayShortcut did
	// not handle KeyA, proving printable keys stay unhandled for TextClient.
	keyReachedPastOverlay := 0

	items := []actioncluster.Item{
		{ID: "alpha", Label: "Alpha", Icon: icons.FileText(), Shortcut: "a", KeepOpen: true},
	}

	h := testkit.New(t, func() {
		ui.Box().
			Style(s.Position(s.Absolute), s.Size(0)).
			PassThrough(true).
			AccessHidden(true).
			OverlayShortcut(0, ui.KeyA, func() {
				keyReachedPastOverlay++
				recv.InsertText("a", false, 0, 0)
			})
		ui.Column().Style(s.Width(s.Percent(100)), s.Height(s.Percent(100)), s.Padding(16), s.Gap(20)).Children(func() {
			ui.Box().Style(s.Width(200), s.Height(32)).
				Focusable().
				Label("Custom editor").
				TextClient(recv).
				OnClick(func() {})
			ui.Button("Other control")
			ui.Box().Style(s.Height(120), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
				actioncluster.Cluster(open, items, actioncluster.Options{
					Label:      prop.Str("Hover actions"),
					CloseLabel: prop.Str("Close actions"),
					Layout:     actioncluster.LayoutFanUp,
					HoverOpen:  true,
					OnSelect:   func(id string) { selected = append(selected, id) },
				})
			})
		})
	}, testkit.WithSize(420, 320), testkit.WithReduceMotion(true))
	h.Frame()

	for range 6 {
		if h.Focused("Custom editor") {
			break
		}
		h.Key(0, ui.KeyTab)
	}
	if !h.Focused("Custom editor") {
		t.Fatal("failed to focus custom text client")
	}

	// Press printable KeyA while Custom editor has focus: OverlayShortcut must NOT handle it.
	h.Key(0, ui.KeyA)
	if keyReachedPastOverlay != 1 || recv.text != "a" {
		t.Fatalf("OverlayShortcut swallowed printable KeyA from TextClient: passed=%d text=%q", keyReachedPastOverlay, recv.text)
	}
	if len(selected) != 0 {
		t.Fatalf("cluster action fired while TextClient had focus: selected=%v", selected)
	}

	// Move focus to non-text control: OverlayShortcut MUST handle KeyA now.
	if err := h.Focus("Other control"); err != nil {
		t.Fatalf("focus Other control: %v", err)
	}
	h.Key(0, ui.KeyA)
	if len(selected) != 1 || selected[0] != "alpha" {
		t.Fatalf("cluster shortcut did not fire after leaving TextClient: selected=%v", selected)
	}
	if keyReachedPastOverlay != 1 {
		t.Fatalf("fallback shortcut unexpectedly ran when cluster handled KeyA: passed=%d", keyReachedPastOverlay)
	}
}

func TestClusterCallerSlotsPreservedAndTypedNilItems(t *testing.T) {
	open := ui.NewSignal(false)
	var nilItems *ui.Signal[[]actioncluster.Item]
	callerDraws := 0
	callerHovers := 0

	h := testkit.New(t, func() {
		ui.Box().Style(fillCenter()).Children(func() {
			trig := actioncluster.Cluster(open, nilItems, actioncluster.Options{
				Label: prop.Str("Empty cluster"),
			})
			trig.DrawOver(func(_ *ui.Painter, _ ui.Rect) { callerDraws++ })
			trig.OnHover(func(_ bool) { callerHovers++ })
		})
	}, testkit.WithSize(320, 240), testkit.WithReduceMotion(true))

	if callerDraws == 0 {
		t.Fatal("caller DrawOver on returned trigger was clobbered")
	}
	trig, ok := findAccess(h, "Empty cluster")
	if !ok {
		t.Fatal("missing trigger")
	}
	h.MoveTo(ui.Point{X: trig.Bounds.X + trig.Bounds.W/2, Y: trig.Bounds.Y + trig.Bounds.H/2})
	if callerHovers == 0 {
		t.Fatal("caller OnHover on returned trigger was clobbered")
	}
}

func BenchmarkClusterFrame(b *testing.B) {
	for _, name := range []string{"Closed", "Open"} {
		b.Run(name, func(b *testing.B) {
			open := ui.NewSignal(name == "Open")
			var actions []string
			items := sampleItems(&actions)
			tt := ui.NewTester(func() {
				ui.Box().Style(fillCenter()).Children(func() {
					theme.WithReducedMotion(ui.NewSignal(true), func() {
						actioncluster.Cluster(open, items, actioncluster.Options{})
					})
				})
			}, 480, 360)
			defer tt.Close()
			tt.Frame()
			for b.Loop() {
				tt.Frame()
			}
		})
	}
}

func TestReopenAfterChangingRetractingItems(t *testing.T) {
	open := ui.NewSignal(true)
	items := ui.NewSignalFunc([]actioncluster.Item{
		{ID: "a", Label: "A", Shortcut: "1"},
		{ID: "b", Label: "B", Shortcut: "2"},
	}, func(_, _ []actioncluster.Item) bool { return false })
	var selected string
	h := testkit.New(t, func() {
		ui.Box().Style(fillCenter()).Children(func() {
			actioncluster.Cluster(open, items, actioncluster.Options{
				OnSelect: func(id string) { selected = id },
			})
		})
	}, testkit.WithSize(480, 360))
	h.Frame()
	open.Set(false)
	h.Frame()
	items.Set([]actioncluster.Item{
		{ID: "b", Label: "B", Shortcut: "2"},
		{ID: "new", Label: "New", Shortcut: "3"},
	})
	h.Advance(16 * time.Millisecond)
	open.Set(true)
	h.Frame()
	h.Key(0, ui.Key3)
	if selected != "new" || open.Peek() {
		t.Fatalf("selected=%q open=%v", selected, open.Peek())
	}
}

func BenchmarkClusterReorderScaling(b *testing.B) {
	for _, n := range []int{16, 64, 256} {
		b.Run(fmt.Sprintf("items=%d", n), func(b *testing.B) {
			open := ui.NewSignal(true)
			fwd := make([]actioncluster.Item, n)
			rev := make([]actioncluster.Item, n)
			for i := range n {
				it := actioncluster.Item{
					ID:     fmt.Sprintf("item-%d", i),
					Label:  fmt.Sprintf("Item %d", i),
					Status: actioncluster.StatusInfo,
					Pulse:  true,
				}
				fwd[i] = it
				rev[n-1-i] = it
			}
			itemsSig := ui.NewSignalFunc(fwd, func(_, _ []actioncluster.Item) bool { return false })
			tt := ui.NewTester(func() {
				ui.Box().Style(fillCenter()).Children(func() {
					theme.WithReducedMotion(ui.NewSignal(true), func() {
						actioncluster.Cluster(open, itemsSig, actioncluster.Options{})
					})
				})
			}, 600, 600)
			defer tt.Close()
			tt.Frame()
			flip := false
			for b.Loop() {
				flip = !flip
				if flip {
					itemsSig.Set(rev)
				} else {
					itemsSig.Set(fwd)
				}
				tt.Frame()
			}
		})
	}
}

func TestClusterCornerShortcutBadgeClearsSiblingItems(t *testing.T) {
	open := ui.NewSignal(true)
	items := []actioncluster.Item{
		{ID: "note", Label: "Quick note", Icon: icons.FileText(), Shortcut: "1"},
		{ID: "term", Label: "Open terminal", Icon: icons.Terminal(), Shortcut: "2"},
		{ID: "task", Label: "New task", Icon: icons.ListPlus(), Shortcut: "3"},
	}
	h := testkit.New(t, func() {
		ui.Box().Style(
			s.Width(s.Fill),
			s.Height(s.Fill),
			s.Align(s.End),
			s.Justify(s.End),
			s.Padding(24),
		).Children(func() {
			actioncluster.Cluster(open, items, actioncluster.Options{
				Label:      prop.Str("Quick actions"),
				CloseLabel: prop.Str("Close actions"),
				Layout:     actioncluster.LayoutCornerTopLeft,
				Size:       actioncluster.SizeMedium,
			})
		})
	}, testkit.WithSize(480, 360), testkit.WithReduceMotion(true))
	h.Frame()

	trigger, ok := h.AccessByRole(ui.RoleMenuButton, "Close actions")
	if !ok {
		t.Fatal("missing open trigger")
	}
	itemBounds := make([]ui.Rect, len(items))
	badgeBounds := make([]ui.Rect, len(items))
	for i, it := range items {
		acc, ok := h.AccessByRole(ui.RoleMenuItem, it.Label)
		if !ok {
			t.Fatalf("missing item %q", it.Label)
		}
		itemBounds[i] = acc.Bounds
		br, ok := h.Find(it.Shortcut)
		if !ok {
			t.Fatalf("missing shortcut badge %q", it.Shortcut)
		}
		badgeBounds[i] = br
	}

	circleClearance := func(a, b ui.Rect) float64 {
		ac := a.Center()
		bc := b.Center()
		dx := float64(ac.X - bc.X)
		dy := float64(ac.Y - bc.Y)
		return math.Hypot(dx, dy) - float64(a.W+b.W)*0.5
	}

	// Each shortcut badge must stay well clear of sibling item circles and the trigger circle.
	const minClearance = 6.0
	for i, br := range badgeBounds {
		badgeCircle := ui.Rect{X: br.Center().X - 9, Y: br.Center().Y - 9, W: 18, H: 18}
		if gap := circleClearance(badgeCircle, trigger.Bounds); gap < minClearance {
			t.Errorf("shortcut badge %q crowds trigger circle: clearance=%.2f < %.1f (badge=%+v trigger=%+v)",
				items[i].Shortcut, gap, minClearance, br, trigger.Bounds)
		}
		for j, ir := range itemBounds {
			if i == j {
				continue
			}
			if gap := circleClearance(badgeCircle, ir); gap < minClearance {
				t.Errorf("shortcut badge %q crowds sibling %q: clearance=%.2f < %.1f (badge=%+v sibling=%+v)",
					items[i].Shortcut, items[j].Label, gap, minClearance, br, ir)
			}
		}
	}
}

func TestClusterShortcutBadgeAvoidsStatusDotOnSmallLineDown(t *testing.T) {
	open := ui.NewSignal(true)
	items := []actioncluster.Item{
		{
			ID:       "build-guard",
			Label:    "Build guard",
			Icon:     icons.ShieldCheck(),
			Shortcut: "1",
			Status:   actioncluster.StatusSuccess,
		},
	}
	h := testkit.New(t, func() {
		ui.Box().Style(
			s.Width(s.Fill),
			s.Height(s.Fill),
			s.Align(s.Center),
			s.Justify(s.Start),
			s.Padding(40),
		).Children(func() {
			actioncluster.Cluster(open, items, actioncluster.Options{
				Label:      prop.Str("Guards"),
				CloseLabel: prop.Str("Close guards"),
				Layout:     actioncluster.LayoutLineDown,
				Size:       actioncluster.SizeSmall,
			})
		})
	}, testkit.WithSize(360, 320), testkit.WithReduceMotion(true))
	h.Frame()

	trigger, ok := h.AccessByRole(ui.RoleMenuButton, "Close guards")
	if !ok {
		t.Fatal("missing open trigger")
	}
	item, ok := h.AccessByRole(ui.RoleMenuItem, "Build guard")
	if !ok {
		t.Fatal("missing Build guard item")
	}
	br, ok := h.Find("1")
	if !ok {
		t.Fatal("missing shortcut badge 1")
	}

	// paintStatusDot places the status indicator (radius 3.5 + 1.5 cutout halo) at bottom-right.
	const cos45 = 0.70710678
	itemC := item.Bounds.Center()
	itemR := float64(item.Bounds.W) * 0.5
	dotX := float64(itemC.X) + itemR*cos45*0.82
	dotY := float64(itemC.Y) + itemR*cos45*0.82
	badgeC := br.Center()
	distToDot := math.Hypot(float64(badgeC.X)-dotX, float64(badgeC.Y)-dotY)
	const (
		badgeR      = 9.0
		statusHaloR = 5.0
	)
	if distToDot < badgeR+statusHaloR {
		t.Fatalf("shortcut badge covers bottom-right status dot: dist=%.2f < %.1f (badge=%+v item=%+v)",
			distToDot, badgeR+statusHaloR, br, item.Bounds)
	}

	trigC := trigger.Bounds.Center()
	trigR := float64(trigger.Bounds.W) * 0.5
	trigClearance := math.Hypot(float64(badgeC.X-trigC.X), float64(badgeC.Y-trigC.Y)) - (badgeR + trigR)
	if trigClearance < 6.0 {
		t.Fatalf("shortcut badge crowds trigger circle: clearance=%.2f < 6.0 (badge=%+v trigger=%+v)",
			trigClearance, br, trigger.Bounds)
	}
}

func TestClusterLineUpVerticalArrowsFollowVisualDirection(t *testing.T) {
	items := []actioncluster.Item{
		{ID: "bottom", Label: "Bottom guard", Icon: icons.ShieldCheck(), KeepOpen: true},
		{ID: "locked", Label: "Disabled guard", Icon: icons.Lock(), Disabled: true},
		{ID: "middle", Label: "Middle guard", Icon: icons.Activity(), KeepOpen: true},
		{ID: "top", Label: "Top guard", Icon: icons.Bell(), KeepOpen: true},
	}

	t.Run("upward-stack", func(t *testing.T) {
		open := ui.NewSignal(false)
		h := testkit.New(t, func() {
			ui.Box().Style(
				s.Width(s.Fill),
				s.Height(s.Fill),
				s.Align(s.Center),
				s.Justify(s.End),
				s.Padding(24),
			).Children(func() {
				actioncluster.Cluster(open, items, actioncluster.Options{
					Label:      prop.Str("Guards"),
					CloseLabel: prop.Str("Close guards"),
					Layout:     actioncluster.LayoutLineUp,
					Size:       actioncluster.SizeSmall,
				})
			})
		}, testkit.WithSize(360, 360), testkit.WithReduceMotion(true))

		h.Key(0, ui.KeyTab)
		h.Key(0, ui.KeyEnter)
		if !open.Peek() {
			t.Fatal("Enter did not open upward stack")
		}
		bottom, okB := findAccess(h, "Bottom guard")
		middle, okM := findAccess(h, "Middle guard")
		top, okT := findAccess(h, "Top guard")
		if !okB || !okM || !okT {
			t.Fatal("missing upward stack items")
		}
		if !(bottom.Bounds.Y > middle.Bounds.Y && middle.Bounds.Y > top.Bounds.Y) {
			t.Fatalf("expected upward visual order Bottom > Middle > Top, got Y=(%g, %g, %g)",
				bottom.Bounds.Y, middle.Bounds.Y, top.Bounds.Y)
		}

		// From bottom trigger, Up moves visually upward into the first item above it.
		h.Key(0, ui.KeyUp)
		if !h.Focused("Bottom guard") {
			t.Fatal("Up from trigger did not focus Bottom guard immediately above trigger")
		}
		// Pressing Up continues visually upward, skipping the disabled item.
		h.Key(0, ui.KeyUp)
		if !h.Focused("Middle guard") {
			t.Fatal("Up from Bottom guard did not move visually upward to Middle guard")
		}
		h.Key(0, ui.KeyUp)
		if !h.Focused("Top guard") {
			t.Fatal("Up from Middle guard did not move visually upward to Top guard")
		}
		// Pressing Down moves visually downward step by step.
		h.Key(0, ui.KeyDown)
		if !h.Focused("Middle guard") {
			t.Fatal("Down from Top guard did not move visually downward to Middle guard")
		}
		h.Key(0, ui.KeyDown)
		if !h.Focused("Bottom guard") {
			t.Fatal("Down from Middle guard did not move visually downward to Bottom guard")
		}
	})

	t.Run("flipped-downward-at-top-edge", func(t *testing.T) {
		open := ui.NewSignal(false)
		h := testkit.New(t, func() {
			ui.Box().Style(
				s.Width(s.Fill),
				s.Height(s.Fill),
				s.Align(s.Center),
				s.Justify(s.Start),
				s.Padding(24),
			).Children(func() {
				actioncluster.Cluster(open, items, actioncluster.Options{
					Label:      prop.Str("Guards"),
					CloseLabel: prop.Str("Close guards"),
					Layout:     actioncluster.LayoutLineUp,
					Size:       actioncluster.SizeSmall,
				})
			})
		}, testkit.WithSize(360, 360), testkit.WithReduceMotion(true))

		h.Key(0, ui.KeyTab)
		h.Key(0, ui.KeyEnter)
		bottom, _ := findAccess(h, "Bottom guard")
		middle, _ := findAccess(h, "Middle guard")
		top, _ := findAccess(h, "Top guard")
		if !(bottom.Bounds.Y < middle.Bounds.Y && middle.Bounds.Y < top.Bounds.Y) {
			t.Fatalf("expected top-edge flip to downward visual order, got Y=(%g, %g, %g)",
				bottom.Bounds.Y, middle.Bounds.Y, top.Bounds.Y)
		}
		h.Key(0, ui.KeyDown)
		if !h.Focused("Bottom guard") {
			t.Fatal("Down on flipped stack did not focus top-most item below trigger")
		}
		h.Key(0, ui.KeyDown)
		if !h.Focused("Middle guard") {
			t.Fatal("Down on flipped stack did not move visually downward to Middle guard")
		}
		h.Key(0, ui.KeyUp)
		if !h.Focused("Bottom guard") {
			t.Fatal("Up on flipped stack did not move visually upward to Bottom guard")
		}
	})
}

func TestPendingItemsAllowEscape(t *testing.T) {
	open := ui.NewSignal(false)
	var trigger ui.Element
	h := testkit.New(t, func() {
		items, _ := ui.NewAsyncSource[[]actioncluster.Item]()
		ui.Box().Style(fillCenter()).Children(func() { trigger = actioncluster.Cluster(open, items, actioncluster.Options{}) })
	}, testkit.WithSize(460, 360), testkit.WithReduceMotion(true))
	trigger.Focus()
	h.Key(0, ui.KeyDown)
	h.Frame()
	if !open.Peek() {
		t.Fatal("trigger did not open")
	}
	h.Key(0, ui.KeyEscape)
	if open.Peek() {
		t.Fatal("escape did not close")
	}
}

func TestArrowFocusAfterPointerOpen(t *testing.T) {
	for _, key := range []ui.Key{ui.KeyRight, ui.KeyDown} {
		var actions []string
		h := testkit.New(t, func() {
			ui.Box().Style(fillCenter()).Children(func() {
				actioncluster.Cluster(ui.NewSignal(false), sampleItems(&actions), actioncluster.Options{Label: prop.Str("Quick actions"), Layout: actioncluster.LayoutFanUp})
			})
		}, testkit.WithSize(480, 360), testkit.WithReduceMotion(true))
		trigger := h.MustFind("Quick actions").Center()
		h.ClickAt(trigger)
		h.SettleFrames(2)
		item := h.MustFind("Quick note")
		item.X -= 5
		item.Y -= 5
		item.W += 10
		item.H += 10
		before := snapshotRectPixels(h.Image(), item)
		if key == ui.KeyDown {
			h.ClickAt(trigger)
			h.SettleFrames(2)
		}
		h.Key(0, key)
		h.SettleFrames(2)
		if !h.Focused("Quick note") || bytes.Equal(before, snapshotRectPixels(h.Image(), item)) {
			t.Fatalf("key %v did not visibly focus first action", key)
		}
	}
}
