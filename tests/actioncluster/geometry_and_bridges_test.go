package actioncluster_test

import (
	"bytes"
	"fmt"
	"image"
	"math"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/actioncluster"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestClusterTightSquareHitTargetsClearTrigger(t *testing.T) {
	open := ui.NewSignal(true)
	var hits []string
	items := []actioncluster.Item{
		{ID: "i1", Label: "Act 1", Icon: icons.FileText(), KeepOpen: true},
		{ID: "i2", Label: "Act 2", Icon: icons.Terminal(), KeepOpen: true},
		{ID: "i3", Label: "Act 3", Icon: icons.Bot(), KeepOpen: true},
		{ID: "i4", Label: "Act 4", Icon: icons.Zap(), KeepOpen: true},
	}

	h := testkit.New(t, func() {
		ui.Box().Style(fillCenter()).Children(func() {
			actioncluster.Cluster(open, items, actioncluster.Options{
				Label:      prop.Str("Open"),
				CloseLabel: prop.Str("Close"),
				Layout:     actioncluster.LayoutAuto,
				OnSelect:   func(id string) { hits = append(hits, id) },
			})
		})
	}, testkit.WithSize(160, 160), testkit.WithReduceMotion(true))
	h.Frame()

	closeBtn := h.MustAccessByRole(ui.RoleMenuButton, "Close")
	trigC := closeBtn.Bounds.Center()

	for _, it := range items {
		node, ok := findAccess(h, it.Label)
		if !ok {
			t.Fatalf("missing item %q", it.Label)
		}
		if node.Bounds.X < 0 || node.Bounds.Y < 0 ||
			node.Bounds.X+node.Bounds.W > 160 || node.Bounds.Y+node.Bounds.H > 160 {
			t.Fatalf("item %q extends outside 160x160 viewport: %+v", it.Label, node.Bounds)
		}
		itemC := node.Bounds.Center()
		if d := math.Hypot(float64(itemC.X-trigC.X), float64(itemC.Y-trigC.Y)); d < 42 {
			t.Fatalf("item %q overlaps trigger: dist=%.2f item=%+v trigger=%+v", it.Label, d, node.Bounds, closeBtn.Bounds)
		}
		h.ClickAt(itemC)
	}
	if len(hits) != len(items) {
		t.Fatalf("tight square hit %d/%d items (%v)", len(hits), len(items), hits)
	}

	// Clicking the trigger center must hit the close button rather than an item.
	h.ClickAt(trigC)
	if open.Peek() {
		t.Fatalf("clicking trigger center did not close cluster (hits=%v)", hits)
	}
}

func TestClusterNarrowAxisStaysInViewportAndHittable(t *testing.T) {
	cases := []struct {
		name   string
		w, h   float32
		layout actioncluster.Layout
	}{
		{"narrow-width", 60, 500, actioncluster.LayoutLineRight},
		{"narrow-height", 500, 60, actioncluster.LayoutLineDown},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			open := ui.NewSignal(true)
			var hits []string
			items := []actioncluster.Item{
				{ID: "a", Label: "Act A", Icon: icons.FileText(), KeepOpen: true},
				{ID: "b", Label: "Act B", Icon: icons.Terminal(), KeepOpen: true},
				{ID: "c", Label: "Act C", Icon: icons.Bot(), KeepOpen: true},
			}

			h := testkit.New(t, func() {
				ui.Box().Style(fillCenter()).Children(func() {
					actioncluster.Cluster(open, items, actioncluster.Options{
						Label:      prop.Str("Open"),
						CloseLabel: prop.Str("Close"),
						Layout:     tc.layout,
						OnSelect:   func(id string) { hits = append(hits, id) },
					})
				})
			}, testkit.WithSize(tc.w, tc.h), testkit.WithReduceMotion(true))
			h.Frame()

			for _, it := range items {
				node, ok := findAccess(h, it.Label)
				if !ok {
					t.Fatalf("missing item %q", it.Label)
				}
				if node.Bounds.X < -0.5 || node.Bounds.Y < -0.5 ||
					node.Bounds.X+node.Bounds.W > tc.w+0.5 || node.Bounds.Y+node.Bounds.H > tc.h+0.5 {
					t.Fatalf("item %q outside %.0fx%.0f window: %+v", it.Label, tc.w, tc.h, node.Bounds)
				}
				h.ClickAt(node.Bounds.Center())
			}
			if len(hits) != len(items) {
				t.Fatalf("narrow viewport hit %d/%d items (%v)", len(hits), len(items), hits)
			}
		})
	}
}

func TestClusterSettledFanAndCornerHaveNoResidualBridges(t *testing.T) {
	cases := []struct {
		name   string
		layout actioncluster.Layout
		align  s.Attr
		count  int
	}{
		{
			name:   "fan-up-5",
			layout: actioncluster.LayoutFanUp,
			align:  fillCenter(),
			count:  5,
		},
		{
			name:   "corner-top-left-4",
			layout: actioncluster.LayoutCornerTopLeft,
			align:  s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.End), s.Justify(s.End), s.Padding(78)),
			count:  4,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			open := ui.NewSignal(true)
			items := make([]actioncluster.Item, tc.count)
			for i := range tc.count {
				items[i] = actioncluster.Item{
					ID:    fmt.Sprintf("i%d", i),
					Label: fmt.Sprintf("Item %d", i),
					Icon:  icons.FileText(),
				}
			}

			h := testkit.New(t, func() {
				ui.Box().Style(
					tc.align,
					s.Background(theme.Color(func(tok *theme.Tokens) s.Color { return tok.Surface.Canvas })),
				).Children(func() {
					actioncluster.Cluster(open, items, actioncluster.Options{
						Label:      prop.Str("Open"),
						CloseLabel: prop.Str("Close"),
						Layout:     tc.layout,
					})
				})
			}, testkit.WithSize(800, 600), testkit.WithMode(theme.AppearanceBlack), testkit.WithReduceMotion(true))
			h.Frame()

			img := h.Image()
			centers := make([]ui.Point, tc.count)
			for i, it := range items {
				node, ok := findAccess(h, it.Label)
				if !ok {
					t.Fatalf("missing item %q", it.Label)
				}
				centers[i] = node.Bounds.Center()
			}
			for i := 0; i+1 < tc.count; i++ {
				midX := int(math.Round(float64(centers[i].X+centers[i+1].X) * 0.5))
				midY := int(math.Round(float64(centers[i].Y+centers[i+1].Y) * 0.5))
				// Sample a small 3x3 patch around the gap midpoint on pure black OLED canvas.
				for dy := -1; dy <= 1; dy++ {
					for dx := -1; dx <= 1; dx++ {
						r, g, b, _ := img.At(midX+dx, midY+dy).RGBA()
						if r > 0x0800 || g > 0x0800 || b > 0x0800 {
							t.Fatalf("residual bridge pixel at (%d,%d) between items %d and %d: rgb=(%x,%x,%x)",
								midX+dx, midY+dy, i, i+1, r, g, b)
						}
					}
				}
			}
		})
	}
}

func TestClusterOverflowHidesUnplacedItemsAndRecoversOnResize(t *testing.T) {
	open := ui.NewSignal(true)
	var hits []string
	items := []actioncluster.Item{
		{ID: "i1", Label: "Act 1", Icon: icons.FileText(), KeepOpen: true},
		{ID: "i2", Label: "Act 2", Icon: icons.Terminal(), KeepOpen: true},
		{ID: "i3", Label: "Act 3", Icon: icons.Bot(), KeepOpen: true},
		{ID: "i4", Label: "Act 4", Icon: icons.Zap(), KeepOpen: true},
		{ID: "i5", Label: "Act 5", Icon: icons.Bell(), KeepOpen: true},
	}

	h := testkit.New(t, func() {
		ui.Box().Style(fillCenter()).Children(func() {
			actioncluster.Cluster(open, items, actioncluster.Options{
				Label:      prop.Str("Open"),
				CloseLabel: prop.Str("Close"),
				Layout:     actioncluster.LayoutLineRight,
				OnSelect:   func(id string) { hits = append(hits, id) },
			})
		})
	}, testkit.WithSize(64, 180), testkit.WithReduceMotion(true))
	h.Frame()

	closeBtn := h.MustAccessByRole(ui.RoleMenuButton, "Close")
	trigC := closeBtn.Bounds.Center()

	mounted := 0
	for _, it := range items {
		node, ok := findAccess(h, it.Label)
		if !ok {
			continue
		}
		mounted++
		c := node.Bounds.Center()
		if d := math.Hypot(float64(c.X-trigC.X), float64(c.Y-trigC.Y)); d < 42 {
			t.Fatalf("mounted item %q overlaps trigger: dist=%.2f item=%+v trigger=%+v", it.Label, d, node.Bounds, closeBtn.Bounds)
		}
		h.ClickAt(c)
	}
	if mounted != 2 || len(hits) != 2 {
		t.Fatalf("64x180 overflow mounted=%d hits=%v, want 2 clickable non-overlapping items", mounted, hits)
	}

	// Resizing to a spacious viewport exposes all 5 items without reopening.
	hits = nil
	h.Resize(420, 320)
	h.Frame()
	for _, it := range items {
		node, ok := findAccess(h, it.Label)
		if !ok {
			t.Fatalf("resized viewport missing item %q", it.Label)
		}
		h.ClickAt(node.Bounds.Center())
	}
	if len(hits) != len(items) {
		t.Fatalf("resized viewport hit %d/%d items (%v)", len(hits), len(items), hits)
	}

	// Return to tight 64x180 and confirm trigger close button stays directly clickable.
	h.Resize(64, 180)
	h.Frame()
	closeBtn = h.MustAccessByRole(ui.RoleMenuButton, "Close")
	h.ClickAt(closeBtn.Bounds.Center())
	if open.Peek() {
		t.Fatal("trigger close button was obstructed under capacity overflow")
	}
}

func TestClusterWindowEdgeAnchorsKeepHitTargetsInsideAndSeparate(t *testing.T) {
	edges := []struct {
		name      string
		style     s.Attr
		layout    actioncluster.Layout
		cornerArc bool
	}{
		{"top-left-auto", s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Start), s.Justify(s.Start), s.Padding(8)), actioncluster.LayoutAuto, true},
		{"top-right-auto", s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.End), s.Justify(s.Start), s.Padding(8)), actioncluster.LayoutAuto, true},
		{"bottom-left-auto", s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Start), s.Justify(s.End), s.Padding(8)), actioncluster.LayoutAuto, true},
		{"bottom-right-auto", s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.End), s.Justify(s.End), s.Padding(8)), actioncluster.LayoutAuto, true},
		{"right-edge-fan-right", s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.End), s.Justify(s.Center), s.Padding(8)), actioncluster.LayoutFanRight, false},
		{"bottom-edge-line-down", s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.End), s.Padding(8)), actioncluster.LayoutLineDown, false},
	}

	const winW, winH = float32(360), float32(280)
	for _, tc := range edges {
		t.Run(tc.name, func(t *testing.T) {
			open := ui.NewSignal(true)
			var hits []string
			items := []actioncluster.Item{
				{ID: "i1", Label: "Edge 1", Icon: icons.FileText(), KeepOpen: true},
				{ID: "i2", Label: "Edge 2", Icon: icons.Terminal(), KeepOpen: true},
				{ID: "i3", Label: "Edge 3", Icon: icons.Bot(), KeepOpen: true},
				{ID: "i4", Label: "Edge 4", Icon: icons.Zap(), KeepOpen: true},
				{ID: "i5", Label: "Edge 5", Icon: icons.Bell(), KeepOpen: true},
			}

			h := testkit.New(t, func() {
				ui.Box().Style(tc.style).Children(func() {
					actioncluster.Cluster(open, items, actioncluster.Options{
						Label:      prop.Str("Open"),
						CloseLabel: prop.Str("Close"),
						Layout:     tc.layout,
						OnSelect:   func(id string) { hits = append(hits, id) },
					})
				})
			}, testkit.WithSize(winW, winH), testkit.WithReduceMotion(true))
			h.Frame()

			closeBtn := h.MustAccessByRole(ui.RoleMenuButton, "Close")
			trigC := closeBtn.Bounds.Center()
			bounds := make([]ui.Rect, len(items))
			for i, it := range items {
				node, ok := findAccess(h, it.Label)
				if !ok {
					t.Fatalf("missing item %q", it.Label)
				}
				b := node.Bounds
				bounds[i] = b
				if b.X < -0.5 || b.Y < -0.5 || b.X+b.W > winW+0.5 || b.Y+b.H > winH+0.5 {
					t.Fatalf("item %q outside %.0fx%.0f window: %+v", it.Label, winW, winH, b)
				}
				c := b.Center()
				if d := math.Hypot(float64(c.X-trigC.X), float64(c.Y-trigC.Y)); d < 42 {
					t.Fatalf("item %q overlaps trigger: dist=%.2f", it.Label, d)
				}
				for j := range i {
					oc := bounds[j].Center()
					if d := math.Hypot(float64(c.X-oc.X), float64(c.Y-oc.Y)); d < 49.5 {
						t.Fatalf("items %d and %d violate declared gap: dist=%.2f", j, i, d)
					}
				}
				h.ClickAt(c)
			}
			if len(hits) != len(items) {
				t.Fatalf("window-edge hit %d/%d items (%v)", len(hits), len(items), hits)
			}
			if tc.cornerArc {
				// Verify the corner layout kept its translated circular arc rather
				// than falling back to a rectangular grid.
				first := bounds[0].Center()
				last := bounds[len(bounds)-1].Center()
				// For a 90-degree quadrant arc, one endpoint shares the arc origin's X
				// and the other shares its Y; check uniform adjacent chords and equal
				// radii from the corner intersection of the two endpoint axes.
				c0 := ui.Point{X: first.X, Y: last.Y}
				c1 := ui.Point{X: last.X, Y: first.Y}
				arcOrigin := c0
				if math.Hypot(float64(c1.X-trigC.X), float64(c1.Y-trigC.Y)) < math.Hypot(float64(c0.X-trigC.X), float64(c0.Y-trigC.Y)) {
					arcOrigin = c1
				}
				wantR := math.Hypot(float64(first.X-arcOrigin.X), float64(first.Y-arcOrigin.Y))
				for i, b := range bounds {
					c := b.Center()
					r := math.Hypot(float64(c.X-arcOrigin.X), float64(c.Y-arcOrigin.Y))
					if math.Abs(r-wantR) > 1.5 {
						t.Fatalf("corner item %d broke circular arc shape: r=%.2f want=%.2f (bounds=%+v)", i, r, wantR, bounds)
					}
					if i > 0 {
						prev := bounds[i-1].Center()
						chord := math.Hypot(float64(c.X-prev.X), float64(c.Y-prev.Y))
						if math.Abs(chord-50) > 1.5 {
							t.Fatalf("corner adjacent chord %d-%d = %.2f, want ~50 (bounds=%+v)", i-1, i, chord, bounds)
						}
					}
				}
			}
		})
	}
}

func TestClusterTightSquareOffCenterAllFourHittable(t *testing.T) {
	open := ui.NewSignal(true)
	var hits []string
	items := []actioncluster.Item{
		{ID: "i1", Label: "Act 1", Icon: icons.FileText(), KeepOpen: true},
		{ID: "i2", Label: "Act 2", Icon: icons.Terminal(), KeepOpen: true},
		{ID: "i3", Label: "Act 3", Icon: icons.Bot(), KeepOpen: true},
		{ID: "i4", Label: "Act 4", Icon: icons.Zap(), KeepOpen: true},
	}

	// Padding 33 with 44x44 medium trigger places anchor center at (55, 55).
	h := testkit.New(t, func() {
		ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Start), s.Justify(s.Start), s.Padding(33)).Children(func() {
			actioncluster.Cluster(open, items, actioncluster.Options{
				Label:      prop.Str("Open"),
				CloseLabel: prop.Str("Close"),
				Layout:     actioncluster.LayoutLineRight,
				OnSelect:   func(id string) { hits = append(hits, id) },
			})
		})
	}, testkit.WithSize(160, 160), testkit.WithReduceMotion(true))
	h.Frame()

	closeBtn := h.MustAccessByRole(ui.RoleMenuButton, "Close")
	trigC := closeBtn.Bounds.Center()
	bounds := make([]ui.Rect, len(items))
	for i, it := range items {
		node, ok := findAccess(h, it.Label)
		if !ok {
			t.Fatalf("missing item %q; all four should mount in 160x160 at anchor (55,55)", it.Label)
		}
		bounds[i] = node.Bounds
		if node.Bounds.X < 0 || node.Bounds.Y < 0 || node.Bounds.X+node.Bounds.W > 160 || node.Bounds.Y+node.Bounds.H > 160 {
			t.Fatalf("item %q out of 160x160 bounds: %+v", it.Label, node.Bounds)
		}
		c := node.Bounds.Center()
		if d := math.Hypot(float64(c.X-trigC.X), float64(c.Y-trigC.Y)); d < 46.5 {
			t.Fatalf("item %q crowds trigger: dist=%.2f", it.Label, d)
		}
		for j := range i {
			oc := bounds[j].Center()
			if d := math.Hypot(float64(c.X-oc.X), float64(c.Y-oc.Y)); d < 49.5 {
				t.Fatalf("items %d/%d overlap: dist=%.2f", j, i, d)
			}
		}
		h.ClickAt(c)
	}
	if len(hits) != 4 {
		t.Fatalf("hit %d/4 items (%v)", len(hits), hits)
	}
	h.ClickAt(trigC)
	if open.Peek() {
		t.Fatal("trigger close button did not close cluster")
	}
}

func TestClusterShrinkTransfersFocusFromUnmountedItem(t *testing.T) {
	open := ui.NewSignal(true)
	var hits []string
	items := []actioncluster.Item{
		{ID: "i1", Label: "Act 1", Icon: icons.FileText(), Shortcut: "1", KeepOpen: true},
		{ID: "i2", Label: "Act 2", Icon: icons.Terminal(), Shortcut: "2", KeepOpen: true},
		{ID: "i3", Label: "Act 3", Icon: icons.Bot(), Shortcut: "3", KeepOpen: true},
		{ID: "i4", Label: "Act 4", Icon: icons.Zap(), Shortcut: "4", KeepOpen: true},
		{ID: "i5", Label: "Act 5", Icon: icons.Bell(), Shortcut: "5", KeepOpen: true},
	}

	h := testkit.New(t, func() {
		ui.Box().Style(fillCenter()).Children(func() {
			ui.Button("Outside").Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Size(4, 4))
			actioncluster.Cluster(open, items, actioncluster.Options{
				Label:      prop.Str("Open"),
				CloseLabel: prop.Str("Close"),
				Layout:     actioncluster.LayoutLineRight,
				OnSelect:   func(id string) { hits = append(hits, id) },
			})
		})
	}, testkit.WithSize(420, 320), testkit.WithReduceMotion(true))
	h.Frame()

	if err := h.Focus("Act 5"); err != nil {
		t.Fatalf("focus Act 5: %v", err)
	}
	if !h.Focused("Act 5") {
		t.Fatal("Act 5 did not take focus")
	}

	// Shrink to 64x180 where only 2 items fit: focus must transfer cleanly to a
	// surviving cluster control instead of dropping to empty.
	h.Resize(64, 180)
	h.Frame()
	if !h.Focused("Act 1") && !h.Focused("Act 2") && !h.Focused("Close") {
		t.Fatalf("shrinking window dropped focus when Act 5 unmounted (Act1=%v Act2=%v Close=%v)",
			h.Focused("Act 1"), h.Focused("Act 2"), h.Focused("Close"))
	}

	// Scope keyboard navigation (Home/End/Arrow) must remain active.
	h.Key(0, ui.KeyHome)
	if !h.Focused("Act 1") {
		t.Fatal("Home after shrink did not focus Act 1")
	}
	h.Key(0, ui.KeyEnd)
	if !h.Focused("Act 2") {
		t.Fatal("End after shrink did not focus Act 2")
	}
	h.Key(0, ui.Key1)
	h.Key(0, ui.Key5)
	if len(hits) != 1 || hits[0] != "i1" {
		t.Fatalf("shortcuts under overflow = %v, want [i1] only", hits)
	}

	// Shrinking further so zero items fit must transfer focus to the Close
	// button inside the overlay scope rather than dropping focus.
	h.Resize(44, 44)
	h.Frame()
	if !h.Focused("Close") {
		t.Fatal("shrinking to zero placed items did not transfer focus to Close button")
	}

	// Expanding window back exposes Act 5 again; keyboard navigation and shortcut
	// reach it immediately.
	h.Resize(420, 320)
	h.Frame()
	h.Key(0, ui.KeyEnd)
	if !h.Focused("Act 5") {
		t.Fatal("End after expanding back did not focus Act 5")
	}
	h.Key(0, ui.Key5)
	if len(hits) != 2 || hits[1] != "i5" {
		t.Fatalf("shortcut 5 after expand = %v, want [i1 i5]", hits)
	}

	// Shrinking while focus is outside the cluster must not steal external focus.
	if err := h.Focus("Outside"); err != nil {
		t.Fatalf("focus Outside: %v", err)
	}
	h.Resize(64, 180)
	h.Frame()
	if !h.Focused("Outside") {
		t.Fatal("shrinking cluster stole focus from external control")
	}
}

func snapshotRectPixels(img *image.RGBA, r ui.Rect) []byte {
	b := img.Bounds()
	x0 := max(b.Min.X, int(math.Floor(float64(r.X))))
	y0 := max(b.Min.Y, int(math.Floor(float64(r.Y))))
	x1 := min(b.Max.X, int(math.Ceil(float64(r.X+r.W))))
	y1 := min(b.Max.Y, int(math.Ceil(float64(r.Y+r.H))))
	if x0 >= x1 || y0 >= y1 {
		return nil
	}
	out := make([]byte, 0, (x1-x0)*(y1-y0)*4)
	for y := y0; y < y1; y++ {
		off := img.PixOffset(x0, y)
		out = append(out, img.Pix[off:off+(x1-x0)*4]...)
	}
	return out
}

func TestClusterOverflowMotionTracksOnlyVisibleItems(t *testing.T) {
	items := make([]actioncluster.Item, 100)
	for i := range items {
		items[i] = actioncluster.Item{
			ID:       fmt.Sprintf("item-%d", i),
			Label:    fmt.Sprintf("Act %d", i+1),
			Icon:     icons.FileText(),
			KeepOpen: true,
		}
	}

	t.Run("narrow-open-and-close", func(t *testing.T) {
		open := ui.NewSignal(false)
		h := testkit.New(t, func() {
			ui.Box().Style(fillCenter(), s.Background(theme.Color(func(tok *theme.Tokens) s.Color { return tok.Surface.Canvas }))).Children(func() {
				actioncluster.Cluster(open, items, actioncluster.Options{
					Label:      prop.Str("Open"),
					CloseLabel: prop.Str("Close"),
					Layout:     actioncluster.LayoutLineRight,
				})
			})
		}, testkit.WithSize(64, 180), testkit.WithMode(theme.AppearanceBlack))
		h.Frame()

		// Opening with only 2 placed items must settle in <1s rather than waiting
		// 3.5s+ for 98 hidden overflow items.
		open.Set(true)
		h.Frame()
		h.Advance(900 * time.Millisecond)
		h.Frame()
		if hasPendingWork(h) {
			t.Fatalf("2-visible / 100-item cluster still animating after 900ms (req=%v timers=%d)", h.FrameRequested(), h.Timers())
		}
		item0, ok0 := findAccess(h, "Act 1")
		item1, ok1 := findAccess(h, "Act 2")
		if !ok0 || !ok1 {
			t.Fatal("missing settled visible items in 64x180")
		}
		openImg := h.Image()
		openItem0 := snapshotRectPixels(openImg, item0.Bounds)
		openItem1 := snapshotRectPixels(openImg, item1.Bounds)

		// Closing must move the visible action circles themselves (not just the
		// trigger rotation) promptly and settle cleanly within 900ms.
		open.Set(false)
		h.Frame()
		h.Advance(140 * time.Millisecond)
		midImg := h.Image()
		if bytes.Equal(snapshotRectPixels(midImg, item0.Bounds), openItem0) &&
			bytes.Equal(snapshotRectPixels(midImg, item1.Bounds), openItem1) {
			t.Fatal("visible action items stalled 140ms into close animation")
		}
		h.Advance(760 * time.Millisecond)
		h.Frame()
		if hasPendingWork(h) {
			t.Fatalf("2-visible / 100-item cluster still retracting after 900ms (req=%v timers=%d)", h.FrameRequested(), h.Timers())
		}

		// Reopen in 64x180, settle, then expand window: newly visible items appear
		// cleanly and stay open without breaking state.
		open.Set(true)
		h.Frame()
		h.Advance(900 * time.Millisecond)
		h.Frame()
		h.Resize(420, 320)
		h.Frame()
		if _, ok := findAccess(h, "Act 5"); !ok {
			t.Fatal("expanding viewport did not mount newly fitting items")
		}
	})

	t.Run("close-in-large-viewport-then-shrink", func(t *testing.T) {
		open := ui.NewSignal(true)
		h := testkit.New(t, func() {
			ui.Box().Style(fillCenter(), s.Background(theme.Color(func(tok *theme.Tokens) s.Color { return tok.Surface.Canvas }))).Children(func() {
				actioncluster.Cluster(open, items, actioncluster.Options{
					Label:      prop.Str("Open"),
					CloseLabel: prop.Str("Close"),
					Layout:     actioncluster.LayoutLineRight,
				})
			})
		}, testkit.WithSize(800, 600), testkit.WithMode(theme.AppearanceBlack))
		h.Frame()

		// Start closing while 100 items are placed (giving items 0/1 >2s reverse
		// stagger), then immediately shrink to 64x180 where only 2 items remain.
		open.Set(false)
		h.Frame()
		h.Resize(64, 180)
		h.Frame()
		h.Advance(900 * time.Millisecond)
		h.Frame()
		if hasPendingWork(h) {
			t.Fatalf("close-then-shrink still retracting after 900ms (req=%v timers=%d)", h.FrameRequested(), h.Timers())
		}
	})
}

func TestClusterNarrowStripAlternatesAllThreeHittable(t *testing.T) {
	open := ui.NewSignal(true)
	var hits []string
	items := []actioncluster.Item{
		{ID: "i1", Label: "Strip 1", Icon: icons.FileText(), KeepOpen: true},
		{ID: "i2", Label: "Strip 2", Icon: icons.Terminal(), KeepOpen: true},
		{ID: "i3", Label: "Strip 3", Icon: icons.Bot(), KeepOpen: true},
	}

	// 104x174 with top padding 10 centers 44x44 trigger at (52, 32).
	h := testkit.New(t, func() {
		ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Start), s.Padding(10, 0, 0, 0)).Children(func() {
			actioncluster.Cluster(open, items, actioncluster.Options{
				Label:      prop.Str("Open"),
				CloseLabel: prop.Str("Close"),
				Layout:     actioncluster.LayoutLineDown,
				OnSelect:   func(id string) { hits = append(hits, id) },
			})
		})
	}, testkit.WithSize(104, 174), testkit.WithReduceMotion(true))
	h.Frame()

	closeBtn := h.MustAccessByRole(ui.RoleMenuButton, "Close")
	trigC := closeBtn.Bounds.Center()
	bounds := make([]ui.Rect, len(items))
	for i, it := range items {
		node, ok := findAccess(h, it.Label)
		if !ok {
			t.Fatalf("missing item %q; all 3 should alternate along opposite strip edges", it.Label)
		}
		bounds[i] = node.Bounds
		if node.Bounds.X < -0.5 || node.Bounds.Y < -0.5 || node.Bounds.X+node.Bounds.W > 104.5 || node.Bounds.Y+node.Bounds.H > 174.5 {
			t.Fatalf("item %q out of 104x174 bounds: %+v", it.Label, node.Bounds)
		}
		c := node.Bounds.Center()
		if d := math.Hypot(float64(c.X-trigC.X), float64(c.Y-trigC.Y)); d < 46.5 {
			t.Fatalf("item %q crowds trigger: dist=%.2f", it.Label, d)
		}
		for j := range i {
			oc := bounds[j].Center()
			if d := math.Hypot(float64(c.X-oc.X), float64(c.Y-oc.Y)); d < 49.5 {
				t.Fatalf("items %d/%d overlap: dist=%.2f", j, i, d)
			}
		}
		h.ClickAt(c)
	}
	if len(hits) != 3 {
		t.Fatalf("narrow strip hit %d/3 items (%v)", len(hits), hits)
	}
	h.ClickAt(trigC)
	if open.Peek() {
		t.Fatal("trigger close button did not close strip cluster")
	}
}

func TestClusterReentrantBlurRedirectDoesNotStealFocusOnShrink(t *testing.T) {
	open := ui.NewSignal(true)
	items := []actioncluster.Item{
		{ID: "i1", Label: "Act 1", Icon: icons.FileText(), KeepOpen: true},
		{ID: "i2", Label: "Act 2", Icon: icons.Terminal(), KeepOpen: true},
		{ID: "i3", Label: "Act 3", Icon: icons.Bot(), KeepOpen: true},
		{ID: "i4", Label: "Act 4", Icon: icons.Zap(), KeepOpen: true},
		{ID: "i5", Label: "Act 5", Icon: icons.Bell(), KeepOpen: true},
	}

	var btnB ui.Element
	h := testkit.New(t, func() {
		ui.Box().Style(fillCenter()).Children(func() {
			ui.Button("Outside A").
				Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Size(4, 4)).
				OnFocus(func(in bool) {
					if !in && btnB.Valid() {
						btnB.Focus()
					}
				})
			btnB = ui.Button("Outside B").
				Style(s.Position(s.Absolute), s.Left(8), s.Top(0), s.Size(4, 4))
			actioncluster.Cluster(open, items, actioncluster.Options{
				Label:      prop.Str("Open"),
				CloseLabel: prop.Str("Close"),
				Layout:     actioncluster.LayoutLineRight,
			})
		})
	}, testkit.WithSize(420, 320), testkit.WithReduceMotion(true))
	h.Frame()

	if err := h.Focus("Outside A"); err != nil {
		t.Fatalf("focus Outside A: %v", err)
	}
	if !h.Focused("Outside A") {
		t.Fatal("Outside A did not take initial focus")
	}

	// Attempt to focus Act 5: Outside A's blur handler synchronously redirects
	// focus to Outside B before Act 5's OnFocus(true) callback finishes.
	_ = h.Focus("Act 5")
	h.Frame()
	if !h.Focused("Outside B") {
		t.Fatalf("expected Outside B to hold redirected focus (Act5=%v)", h.Focused("Act 5"))
	}

	// Shrinking to 64x180 unmounts Act 5; it must NOT steal focus from Outside B.
	h.Resize(64, 180)
	h.Frame()
	if !h.Focused("Outside B") {
		t.Fatalf("unmounting Act 5 stole focus from Outside B (Act1=%v Act2=%v Close=%v)",
			h.Focused("Act 1"), h.Focused("Act 2"), h.Focused("Close"))
	}
}

func BenchmarkClusterClosedResize(b *testing.B) {
	open := ui.NewSignal(false)
	items := make([]actioncluster.Item, 100)
	for i := range items {
		items[i] = actioncluster.Item{
			ID:    fmt.Sprintf("item-%d", i),
			Label: fmt.Sprintf("Act %d", i+1),
		}
	}
	h := testkit.New(b, func() {
		ui.Box().Style(fillCenter()).Children(func() {
			actioncluster.Cluster(open, items, actioncluster.Options{
				Layout: actioncluster.LayoutLineRight,
			})
		})
	}, testkit.WithSize(160, 160))
	h.Frame()
	flip := false
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		flip = !flip
		if flip {
			h.Resize(104, 174)
		} else {
			h.Resize(160, 160)
		}
		h.Frame()
	}
}
