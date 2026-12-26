package actioncluster_test

import (
	"fmt"
	"math"
	"testing"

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
		name   string
		style  s.Attr
		layout actioncluster.Layout
	}{
		{"top-left-auto", s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Start), s.Justify(s.Start), s.Padding(8)), actioncluster.LayoutAuto},
		{"top-right-auto", s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.End), s.Justify(s.Start), s.Padding(8)), actioncluster.LayoutAuto},
		{"bottom-left-auto", s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Start), s.Justify(s.End), s.Padding(8)), actioncluster.LayoutAuto},
		{"bottom-right-auto", s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.End), s.Justify(s.End), s.Padding(8)), actioncluster.LayoutAuto},
		{"right-edge-fan-right", s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.End), s.Justify(s.Center), s.Padding(8)), actioncluster.LayoutFanRight},
		{"bottom-edge-line-down", s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.End), s.Padding(8)), actioncluster.LayoutLineDown},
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
		})
	}
}
