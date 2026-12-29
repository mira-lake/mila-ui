package imageviewer_test

import (
	"image"
	"image/color"
	"math"
	"runtime"
	"testing"
	"time"
	"weak"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/imageviewer"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func markedBitmap(w, h, markX, markHalfW int) *ui.Bitmap {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	bg := color.RGBA{R: 24, G: 32, B: 48, A: 255}
	mark := color.RGBA{R: 250, G: 20, B: 20, A: 255}
	for y := range h {
		for x := range w {
			c := bg
			if x >= markX-markHalfW && x <= markX+markHalfW {
				c = mark
			}
			img.SetRGBA(x, y, c)
		}
	}
	return ui.NewBitmap(img)
}

func redBandCenterX(img *image.RGBA, y int) (float32, bool) {
	b := img.Bounds()
	minX, maxX := b.Max.X, b.Min.X-1
	for x := b.Min.X; x < b.Max.X; x++ {
		p := img.RGBAAt(x, y)
		if p.R > 180 && p.G < 70 && p.B < 70 {
			if x < minX {
				minX = x
			}
			if x > maxX {
				maxX = x
			}
		}
	}
	if maxX < minX {
		return 0, false
	}
	return float32(minX+maxX) * 0.5, true
}

func TestDirectInputMidZoomAnimationAdoptsVisibleViewport(t *testing.T) {
	cy := 64 + (600-64-24)/2

	t.Run("wheel-during-zoom-animation", func(t *testing.T) {
		var state imageviewer.State
		state.Open(imageviewer.Item{
			Origin: imageviewer.Origin{Window: "w", Source: "mid", Item: "wheel"},
			Image:  markedBitmap(1600, 1000, 1100, 4),
		})
		h := testkit.New(t, func() {
			imageviewer.Viewer(&state, imageviewer.Options{})
		}, testkit.WithSize(800, 600), testkit.WithMode(theme.AppearanceDark))
		h.Advance(time.Second)

		h.Key(0, ui.KeyEqual)
		h.Frame()
		beforeX, ok := redBandCenterX(h.Image(), cy)
		if !ok {
			t.Fatal("marker not visible on first zoom animation frame")
		}

		h.Wheel(pt(beforeX, float32(cy)), 0, -120, false, 0)
		h.Frame()
		afterX, ok := redBandCenterX(h.Image(), cy)
		if !ok {
			t.Fatal("marker disappeared after mid-animation wheel zoom")
		}
		if math.Abs(float64(afterX-beforeX)) > 3 {
			t.Fatalf("mid-animation wheel zoom jumped marker under cursor: before=%.1f after=%.1f", beforeX, afterX)
		}
	})

	t.Run("drag-during-zoom-animation", func(t *testing.T) {
		var state imageviewer.State
		state.Open(imageviewer.Item{
			Origin: imageviewer.Origin{Window: "w", Source: "mid", Item: "drag"},
			Image:  markedBitmap(1600, 1000, 1100, 4),
		})
		h := testkit.New(t, func() {
			imageviewer.Viewer(&state, imageviewer.Options{})
		}, testkit.WithSize(800, 600), testkit.WithMode(theme.AppearanceDark))
		h.Advance(time.Second)

		state.ActualSize()
		h.Frame()
		h.Advance(time.Second)

		h.Key(0, ui.KeyEqual)
		h.Frame()
		beforeX, ok := redBandCenterX(h.Image(), cy)
		if !ok {
			t.Fatal("marker not visible on first zoom animation frame")
		}

		start := pt(400, float32(cy))
		h.Press(start, 0)
		h.MoveTo(pt(401, float32(cy)))
		h.Frame()
		afterX, ok := redBandCenterX(h.Image(), cy)
		h.Release(pt(401, float32(cy)))
		if !ok {
			t.Fatal("marker disappeared after 1-DIP drag during zoom animation")
		}
		if math.Abs(float64((afterX-beforeX)-1)) > 3 {
			t.Fatalf("1-DIP drag during zoom animation jumped marker: before=%.1f after=%.1f (delta=%.1f)", beforeX, afterX, afterX-beforeX)
		}
	})
}

func TestOpenFlightHitTestMatchesVisibleImage(t *testing.T) {
	red := color.RGBA{R: 250, G: 20, B: 20, A: 255}
	var state imageviewer.State
	item := imageviewer.Item{
		Origin: imageviewer.Origin{Window: "w", Source: "flight", Item: "hit"},
		Image:  uniformBitmap(240, 120, red),
		Title:  "Flying specimen",
	}
	h := testkit.New(t, func() {
		ui.Box().Style(s.Size(s.Fill), s.Padding(8)).Children(func() {
			imageviewer.Thumbnail(&state, item, imageviewer.ThumbnailOptions{
				Width: 80, Height: 40, Label: prop.Str("Open flying"),
			})
			imageviewer.Viewer(&state, imageviewer.Options{})
		})
	}, testkit.WithSize(800, 600), testkit.WithMode(theme.AppearanceDark))
	h.SetLocale("en")

	if err := h.Click("Open flying"); err != nil {
		t.Fatal(err)
	}
	h.Frame()
	h.Frame()

	minX, minY, maxX, maxY, ok := redBoundingBox(h.Image())
	if !ok {
		t.Fatal("flying image not painted during open flight")
	}
	cx := float32(minX+maxX) * 0.5
	cy := float32(minY+maxY) * 0.5
	h.ClickAt(pt(cx, cy))
	h.Frame()
	if !state.IsOpen() {
		t.Fatalf("clicking visible flying image center (%.1f, %.1f) in painted box (%d,%d)-(%d,%d) dismissed viewer",
			cx, cy, minX, minY, maxX, maxY)
	}
}

func TestBackdropPressInvalidatedByViewportChangeOrOutsideRelease(t *testing.T) {
	cases := []struct {
		name   string
		during func(h *testkit.Harness, start ui.Point) (release ui.Point)
	}{
		{
			name: "wheel-zoom",
			during: func(h *testkit.Harness, start ui.Point) ui.Point {
				h.Wheel(start, 0, -120, false, 0)
				return start
			},
		},
		{
			name: "pinch-zoom",
			during: func(h *testkit.Harness, start ui.Point) ui.Point {
				h.Pinch(start, 1.2)
				return start
			},
		},
		{
			name: "arrow-pan",
			during: func(h *testkit.Harness, start ui.Point) ui.Point {
				h.Key(0, ui.KeyLeft)
				return start
			},
		},
		{
			name: "trackpad-pan",
			during: func(h *testkit.Harness, start ui.Point) ui.Point {
				h.Scroll(start, 60, 0)
				return start
			},
		},
		{
			name: "small-drag-3dip",
			during: func(h *testkit.Harness, start ui.Point) ui.Point {
				end := pt(start.X+3, start.Y)
				h.MoveTo(end)
				return end
			},
		},
		{
			name: "outside-window-release",
			during: func(h *testkit.Harness, _ ui.Point) ui.Point {
				return pt(-1, 100)
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var state imageviewer.State
			state.Open(imageviewer.Item{
				Origin: imageviewer.Origin{Window: "w", Source: "backdrop", Item: tc.name},
				Image:  solidBitmap(1200, 300),
			})
			h := testkit.New(t, func() {
				imageviewer.Viewer(&state, imageviewer.Options{})
			}, testkit.WithSize(800, 600), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
			state.ActualSize()
			h.Frame()

			start := pt(100, 100)
			if tc.name == "outside-window-release" {
				start = pt(1, 100)
			}
			panX0, panY0 := state.Pan()
			h.Press(start, 0)
			release := tc.during(h, start)
			h.Release(release)
			h.Frame()

			if tc.name == "small-drag-3dip" {
				panX1, panY1 := state.Pan()
				// Either the small backdrop jitter did not pan at all (and closed),
				// or it moved the image and kept the viewer open — never both.
				if (panX1 != panX0 || panY1 != panY0) && !state.IsOpen() {
					t.Fatalf("backdrop drag moved image (%v,%v -> %v,%v) and still dismissed viewer", panX0, panY0, panX1, panY1)
				}
				return
			}
			if !state.IsOpen() {
				t.Fatalf("%s falsely dismissed viewer on release", tc.name)
			}
		})
	}
}

func TestZeroDeltaTrackpadScrollPreservesZoomAnimation(t *testing.T) {
	var state imageviewer.State
	state.Open(imageviewer.Item{
		Origin: imageviewer.Origin{Window: "w", Source: "zero-scroll", Item: "img"},
		Image:  markedBitmap(1600, 1000, 1100, 4),
	})
	h := testkit.New(t, func() {
		imageviewer.Viewer(&state, imageviewer.Options{})
	}, testkit.WithSize(800, 600), testkit.WithMode(theme.AppearanceDark))
	h.Advance(time.Second)

	state.ActualSize()
	h.Advance(time.Second)

	h.Key(0, ui.KeyEqual)
	h.Frame()
	if !h.FrameRequested() {
		t.Fatal("zoom animation did not start")
	}

	h.SendScroll(pt(400, 320), ui.ScrollEvent{Precise: true, Phase: ui.ScrollBegan, DX: 0, DY: 0})
	h.Frame()
	if !h.FrameRequested() {
		t.Fatal("zero-delta trackpad scroll abruptly stopped running zoom animation")
	}
}

func TestPannedExitFlightTargetsTriggerCenter(t *testing.T) {
	red := color.RGBA{R: 250, G: 20, B: 20, A: 255}
	var state imageviewer.State
	var trig imageviewer.Trigger
	item := imageviewer.Item{
		Origin:  imageviewer.Origin{Window: "w", Source: "exit-pan", Item: "img"},
		Image:   uniformBitmap(1600, 400, red),
		Title:   "Panned exit specimen",
		Trigger: &trig,
	}
	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			trig.Bind(ui.Box().Style(s.Size(120, 60), s.Background(s.RGB(20, 40, 80))).Label("Centered trigger"))
			imageviewer.Viewer(&state, imageviewer.Options{})
		})
	}, testkit.WithSize(800, 600), testkit.WithMode(theme.AppearanceDark))
	h.SetLocale("en")

	trigBounds := trig.Bounds()
	if trigBounds.Empty() {
		t.Fatal("missing centered trigger")
	}
	trigCX := trigBounds.Center().X

	state.Open(item)
	h.Advance(time.Second)

	state.ActualSize()
	h.Advance(time.Second)

	// Drag image 200 DIP to the right.
	h.Press(pt(400, 320), 0)
	h.MoveTo(pt(600, 320))
	h.Release(pt(600, 320))
	h.Frame()
	panX, _ := state.Pan()
	if math.Abs(float64(panX-200)) > 2 {
		t.Fatalf("expected panX near 200, got %v", panX)
	}

	h.Key(0, ui.KeyEscape)
	// Sample mid-to-late exit flight frames (16ms each). With panned start at x=600
	// and trigger center at x=400, true flight moves monotonically from 600 -> 400
	// and must never overshoot left of x=395.
	var sampled int
	for frame := 1; frame <= 8; frame++ {
		h.Frame()
		if frame < 4 {
			continue
		}
		img := h.Image()
		b := img.Bounds()
		minX, maxX := b.Max.X, b.Min.X-1
		for y := b.Min.Y; y < b.Max.Y; y++ {
			for x := b.Min.X; x < b.Max.X; x++ {
				p := img.RGBAAt(x, y)
				if int(p.R)-int(p.G) > 12 && int(p.R)-int(p.B) > 12 {
					if x < minX {
						minX = x
					}
					if x > maxX {
						maxX = x
					}
				}
			}
		}
		if maxX < minX {
			continue
		}
		sampled++
		exitCX := float32(minX+maxX) * 0.5
		if exitCX < trigCX-10 || exitCX > trigCX+panX+10 {
			t.Fatalf("frame %d: panned exit flight overshot trigger center %.1f: center=%.1f (box %d..%d)",
				frame, trigCX, exitCX, minX, maxX)
		}
	}
	if sampled < 3 {
		t.Fatalf("only sampled %d exit frames, expected at least 3", sampled)
	}
}

func TestHiddenAndDisabledViewerReleasesReplacedBitmap(t *testing.T) {
	waitCollected := func(t *testing.T, label string, wp weak.Pointer[ui.Bitmap]) {
		t.Helper()
		testkit.WaitUntil(t, nil, 2*time.Second, func() bool {
			runtime.GC()
			return wp.Value() == nil
		})
		if wp.Value() != nil {
			t.Fatalf("%s: replaced bitmap remained strongly referenced", label)
		}
	}

	for _, mode := range []string{"hidden", "disabled"} {
		t.Run(mode, func(t *testing.T) {
			var state imageviewer.State
			hidden := ui.NewSignal(false)
			disabled := ui.NewSignal(false)
			origin := imageviewer.Origin{Window: "w", Source: "gc-suspend", Item: mode}

			var req imageviewer.Request
			wp := func() weak.Pointer[ui.Bitmap] {
				bmp := solidBitmap(256, 160)
				req = state.Open(imageviewer.Item{Origin: origin, Image: bmp, Title: "First"})
				return weak.Make(bmp)
			}()

			h := testkit.New(t, func() {
				ui.Box().Style(s.Size(s.Fill)).Hidden(hidden).Disabled(disabled).Children(func() {
					imageviewer.Viewer(&state, imageviewer.Options{})
				})
			}, testkit.WithSize(640, 480), testkit.WithReduceMotion(true))
			h.Frame()

			if mode == "hidden" {
				hidden.Set(true)
			} else {
				disabled.Set(true)
			}
			h.Frame()
			h.Frame()

			if !state.Apply(req, imageviewer.Item{Origin: origin, Image: solidBitmap(256, 160), Title: "Second"}) {
				t.Fatal("Apply while suspended rejected")
			}
			h.Frame()
			waitCollected(t, mode, wp)
		})
	}
}

func TestHiddenResizeRecomputesFitBeforeQueuedZoom(t *testing.T) {
	var state imageviewer.State
	hidden := ui.NewSignal(false)
	state.Open(imageviewer.Item{
		Origin: imageviewer.Origin{Window: "w", Source: "hidden-resize", Item: "img"},
		Image:  solidBitmap(1600, 1000),
	})
	h := testkit.New(t, func() {
		ui.Box().Style(s.Size(s.Fill)).Hidden(hidden).Children(func() {
			imageviewer.Viewer(&state, imageviewer.Options{})
		})
	}, testkit.WithSize(800, 600), testkit.WithReduceMotion(true))
	h.Frame()

	hidden.Set(true)
	h.Frame()
	h.Frame()

	h.Resize(1000, 800)
	h.Frame()

	state.ZoomIn()
	hidden.Set(false)
	h.Frame()
	h.Frame()

	// Fresh fit in 1000x800: stageW = 952 -> fit = 952/1600 = 0.595; ZoomIn -> 0.595*1.5 = 0.8925.
	want := float32(952) / float32(1600) * 1.5
	if got := state.EffectiveScale(); math.Abs(float64(got-want)) > 1e-3 {
		t.Fatalf("ZoomIn while hidden after resize used stale fit scale: got %.4f, want %.4f", got, want)
	}
}

func TestNarrowWrappedToolbarClearsImageTop(t *testing.T) {
	red := color.RGBA{R: 250, G: 20, B: 20, A: 255}
	var state imageviewer.State
	state.Open(imageviewer.Item{
		Origin: imageviewer.Origin{Window: "w", Source: "narrow-top", Item: "img"},
		Image:  uniformBitmap(610, 1000, red),
		Title:  "Tall narrow specimen",
	})
	h := testkit.New(t, func() {
		imageviewer.Viewer(&state, imageviewer.Options{
			Actions: func() {
				button.Button("Custom Export", button.Options{
					Style: button.Style{Variant: button.Quiet, Size: button.Medium},
				}).Key("custom-export").Style(s.Width(124))
			},
		})
	}, testkit.WithSize(360, 640), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Advance(250 * time.Millisecond)

	actionRect, ok := h.Find("Custom Export")
	if !ok {
		t.Fatal("missing Custom Export action button")
	}
	actionBottom := int(math.Ceil(float64(actionRect.Y + actionRect.H)))

	_, minY, _, _, found := redBoundingBox(h.Image())
	if !found {
		t.Fatal("fitted image not painted")
	}
	if minY < actionBottom {
		t.Fatalf("fitted image top y=%d overlapped stacked toolbar action bottom y=%d (rect=%+v)", minY, actionBottom, actionRect)
	}

	// At 1:1 panned to the top edge, image top must also clear the stacked toolbar.
	state.ActualSize()
	h.Frame()
	h.Press(pt(180, 320), 0)
	h.MoveTo(pt(180, 1200))
	h.Release(pt(180, 1200))
	h.Frame()
	_, minY, _, _, found = redBoundingBox(h.Image())
	if !found {
		t.Fatal("1:1 image not painted")
	}
	if minY < actionBottom {
		t.Fatalf("1:1 top-panned image top y=%d overlapped stacked toolbar action bottom y=%d", minY, actionBottom)
	}
}

func TestDoubleClickRelativeThresholdAndTripleClickIgnored(t *testing.T) {
	var state imageviewer.State
	state.Open(imageviewer.Item{
		Origin: imageviewer.Origin{Window: "w", Source: "dbl-huge", Item: "img"},
		Image:  solidBitmap(20000, 400),
	})
	h := testkit.New(t, func() {
		imageviewer.Viewer(&state, imageviewer.Options{})
	}, testkit.WithSize(800, 600), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
	h.Frame()

	fit := state.EffectiveScale()
	cy := float32(64 + (600-64-24)/2)
	center := pt(400, cy)

	// Pinch zoom +20% on a 20000x400 image (absolute delta < 0.01, relative delta = 20%).
	h.Pinch(center, 1.2)
	h.Frame()
	if got := state.EffectiveScale(); !(got > fit*1.15) {
		t.Fatalf("pinch did not zoom in: fit=%v got=%v", fit, got)
	}

	// Double-click must reset to Fit rather than jumping 22x to 1.0.
	h.ClickCount(center, 2)
	h.Frame()
	if !state.IsFitted() || math.Abs(float64(state.EffectiveScale()-fit)) > 1e-4 {
		t.Fatalf("double-click after 20%% pinch on huge image did not reset to fit: fitted=%v scale=%v fit=%v",
			state.IsFitted(), state.EffectiveScale(), fit)
	}

	// Triple-click must not re-toggle zoom.
	h.ClickCount(center, 3)
	h.Frame()
	if !state.IsFitted() {
		t.Fatalf("triple-click unexpectedly toggled zoom: scale=%v", state.EffectiveScale())
	}
}

func TestContinuousInputAllocationBudget(t *testing.T) {
	var state imageviewer.State
	item := imageviewer.Item{
		Origin:   imageviewer.Origin{Window: "w", Source: "allocs", Item: "img"},
		Image:    solidBitmap(1600, 1000),
		Title:    "Alloc specimen",
		Metadata: "1600 × 1000",
		Caption:  "Steady caption",
	}
	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill)).Children(func() {
			imageviewer.Thumbnail(&state, item, imageviewer.ThumbnailOptions{Width: 120, Height: 80})
			imageviewer.Viewer(&state, imageviewer.Options{})
		})
	}, testkit.WithSize(800, 600), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	state.Open(item)
	h.Frame()
	h.Frame()

	// Fitted no-op trackpad pan.
	fitPanAllocs := testing.AllocsPerRun(20, func() {
		h.Scroll(pt(400, 320), 12, 0)
		h.Frame()
	})
	t.Logf("allocs: fitted-noop-pan=%.1f", fitPanAllocs)

	// Continuous drag at 1:1.
	state.ActualSize()
	h.Frame()
	h.Press(pt(400, 320), 0)
	dir := float32(1)
	dragAllocs := testing.AllocsPerRun(20, func() {
		h.MoveTo(pt(400+dir*10, 320))
		h.Frame()
		dir = -dir
	})
	h.Release(pt(400, 320))
	h.Frame()
	t.Logf("allocs: continuous-drag=%.1f", dragAllocs)

	// Trackpad pan at 1:1.
	dir = 1
	tpPanAllocs := testing.AllocsPerRun(20, func() {
		h.Scroll(pt(400, 320), dir*10, 0)
		h.Frame()
		dir = -dir
	})
	t.Logf("allocs: trackpad-pan=%.1f", tpPanAllocs)

	// Wheel zoom around 1:1 (crossing 1:1 repeatedly: 2 full input+frame ops per run).
	// Crossing 1:1 must not rebuild toolbar button nodes.
	h.AssertBudget("cross-1to1-no-node-rebuild", testkit.Budget{
		Made: testkit.Zero,
	}, func() {
		h.Wheel(pt(400, 320), 0, -120, false, 0)
		h.Frame()
		state.ActualSize()
		h.Frame()
	})
	wheelCrossAllocs := testing.AllocsPerRun(20, func() {
		h.Wheel(pt(400, 320), 0, -120, false, 0)
		h.Frame()
		state.ActualSize()
		h.Frame()
	})
	t.Logf("allocs: cross-1to1-pair=%.1f (%.1f/op)", wheelCrossAllocs, wheelCrossAllocs/2)

	// At ceiling (8x) no-op zoom in.
	for range 12 {
		state.ZoomIn()
	}
	h.Frame()
	ceilAllocs := testing.AllocsPerRun(20, func() {
		h.Wheel(pt(400, 320), 0, -120, false, 0)
		h.Frame()
	})
	t.Logf("allocs: ceiling-noop-zoom=%.1f", ceilAllocs)

	if fitPanAllocs > 2 {
		t.Errorf("fitted no-op trackpad pan allocated %.1f times/op, want <= 2", fitPanAllocs)
	}
	if ceilAllocs > 2 {
		t.Errorf("ceiling no-op wheel zoom allocated %.1f times/op, want <= 2", ceilAllocs)
	}
	if dragAllocs > 2 {
		t.Errorf("continuous drag allocated %.1f times/op, want <= 2", dragAllocs)
	}
	if tpPanAllocs > 2 {
		t.Errorf("trackpad pan allocated %.1f times/op, want <= 2", tpPanAllocs)
	}
	if wheelCrossAllocs > 60 {
		t.Errorf("crossing 1:1 pair allocated %.1f times/op, want <= 60", wheelCrossAllocs)
	}
}

func TestDynamicThumbnailOriginChangeUnhidesSlot(t *testing.T) {
	red := color.RGBA{R: 240, G: 30, B: 30, A: 255}
	green := color.RGBA{R: 25, G: 210, B: 60, A: 255}

	var state imageviewer.State
	var sharedTrigger imageviewer.Trigger
	itemA := imageviewer.Item{
		Origin:  imageviewer.Origin{Window: "w", Source: "feed", Item: "A"},
		Image:   uniformBitmap(120, 80, red),
		Title:   "Item A",
		Trigger: &sharedTrigger,
	}
	itemB := imageviewer.Item{
		Origin:  imageviewer.Origin{Window: "w", Source: "feed", Item: "B"},
		Image:   uniformBitmap(120, 80, green),
		Title:   "Item B",
		Trigger: &sharedTrigger,
	}
	current := ui.NewSignal(itemA)

	h := testkit.New(t, func() {
		ui.Row().Style(s.Size(s.Fill), s.Padding(20)).Children(func() {
			imageviewer.Thumbnail(&state, current.Get, imageviewer.ThumbnailOptions{
				Width: 120, Height: 80, Label: prop.Str("Dynamic slot"),
			})
			imageviewer.Viewer(&state, imageviewer.Options{})
		})
	}, testkit.WithSize(800, 600), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
	h.SetLocale("en")

	bounds, ok := h.Find("Dynamic slot")
	if !ok {
		t.Fatal("missing dynamic thumbnail")
	}
	if err := h.Click("Dynamic slot"); err != nil {
		t.Fatal(err)
	}
	h.Frame()
	if !state.IsOpen() || state.Current().Origin != itemA.Origin {
		t.Fatal("did not open item A")
	}

	// Host swaps the slot to item B while keeping the same Trigger pointer.
	// Sample the slot behind the translucent scrim: green channel must reappear
	// because item B's image is not lifted.
	beforeSwap := h.Image().RGBAAt(int(bounds.X+20), int(bounds.Y+20))
	current.Set(itemB)
	h.Frame()
	afterSwap := h.Image().RGBAAt(int(bounds.X+20), int(bounds.Y+20))
	if afterSwap.G <= beforeSwap.G+15 {
		t.Fatalf("dynamic thumbnail showing item B stayed hidden by open item A: before=%v after=%v", beforeSwap, afterSwap)
	}
}

func TestTypedNilImageSourceUnavailableInThumbnail(t *testing.T) {
	var nilBitmap *ui.Bitmap
	var nilSVG *ui.SVG
	for _, tc := range []struct {
		name string
		src  ui.ImageSource
	}{
		{"typed-nil-bitmap", nilBitmap},
		{"typed-nil-svg", nilSVG},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var state imageviewer.State
			item := imageviewer.Item{
				Origin: imageviewer.Origin{Window: "w", Source: "typed-nil", Item: tc.name},
				Image:  tc.src,
			}
			h := testkit.New(t, func() {
				imageviewer.Thumbnail(&state, item, imageviewer.ThumbnailOptions{
					Label: prop.Str("Missing preview"),
				})
				imageviewer.Viewer(&state, imageviewer.Options{})
			}, testkit.WithSize(480, 320), testkit.WithReduceMotion(true))
			h.SetLocale("en")

			if !h.HasText("Image unavailable") {
				t.Fatalf("%s did not render unavailable state", tc.name)
			}
			r, ok := h.Find("Missing preview")
			if !ok {
				t.Fatal("missing thumbnail")
			}
			h.ClickAt(r.Center())
			h.Frame()
			if state.IsOpen() {
				t.Fatalf("clicking thumbnail with %s opened empty viewer", tc.name)
			}
		})
	}
}

func TestProgrammaticDismissRestoresReplacementTriggerFocus(t *testing.T) {
	for _, method := range []string{"dismiss", "invalidate", "apply-dismiss", "apply-invalidate", "open-dismiss", "open-invalidate"} {
		t.Run(method, func(t *testing.T) {
			var state imageviewer.State
			var ctx *ui.Context
			var trigB imageviewer.Trigger
			originB := imageviewer.Origin{Window: "w", Source: "prog", Item: "B"}
			itemA := imageviewer.Item{
				Origin: imageviewer.Origin{Window: "w", Source: "prog", Item: "A"},
				Image:  solidBitmap(80, 60),
				Title:  "Thumb A",
			}
			itemB := imageviewer.Item{
				Origin:  originB,
				Image:   solidBitmap(80, 60),
				Title:   "Thumb B",
				Trigger: &trigB,
			}
			h := testkit.New(t, func() {
				ctx = ui.Current()
				ui.Row().Style(s.Padding(16), s.Gap(16)).Children(func() {
					imageviewer.Thumbnail(&state, itemA, imageviewer.ThumbnailOptions{}).Key("a")
					imageviewer.Thumbnail(&state, itemB, imageviewer.ThumbnailOptions{}).Key("b")
				})
				imageviewer.Viewer(&state, imageviewer.Options{})
			}, testkit.WithSize(640, 480), testkit.WithReduceMotion(true))
			h.SetLocale("en")

			if err := h.Click("Inspect image: Thumb A"); err != nil {
				t.Fatal(err)
			}
			closeViewer := func(origin imageviewer.Origin) {
				if method == "dismiss" || method == "apply-dismiss" || method == "open-dismiss" {
					state.Dismiss()
				} else {
					state.Invalidate(origin)
				}
			}
			switch method {
			case "apply-dismiss", "apply-invalidate":
				ctx.Post(func() {
					item := state.Current()
					item.Trigger = &trigB
					if !state.Apply(state.Request(), item) {
						t.Error("replacement rejected")
					}
					closeViewer(item.Origin)
				})
			case "open-dismiss", "open-invalidate":
				ctx.Post(func() { state.Open(itemB); closeViewer(originB) })
			default:
				state.Open(itemB)
				h.Frame()
				closeViewer(originB)
			}
			h.Frame()
			if state.IsOpen() || !h.Focused("Inspect image: Thumb B") {
				t.Fatalf("programmatic %s did not restore focus to replacement trigger B", method)
			}
		})
	}
}

func TestOffscreenTriggerFallsBackToFadeFlight(t *testing.T) {
	red := color.RGBA{R: 250, G: 20, B: 20, A: 255}
	var state imageviewer.State
	var offscreenTrig imageviewer.Trigger
	h := testkit.New(t, func() {
		ui.Box().Style(s.Size(s.Fill)).Children(func() {
			offscreenTrig.Bind(ui.Box().Style(s.Position(s.Absolute), s.Left(-400), s.Top(100), s.Size(100, 60)))
			imageviewer.Viewer(&state, imageviewer.Options{})
		})
	}, testkit.WithSize(800, 600), testkit.WithMode(theme.AppearanceDark))
	h.Frame()

	state.Open(imageviewer.Item{
		Origin:  imageviewer.Origin{Window: "w", Source: "offscreen", Item: "img"},
		Image:   uniformBitmap(240, 120, red),
		Trigger: &offscreenTrig,
	})
	// Advance a few early frames (64ms): centered fade-in must appear around x=400
	// rather than flying in from x=-400 offscreen.
	for range 4 {
		h.Frame()
	}

	img := h.Image()
	b := img.Bounds()
	minX, maxX := b.Max.X, b.Min.X-1
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			p := img.RGBAAt(x, y)
			if int(p.R)-int(p.G) > 20 && int(p.R)-int(p.B) > 20 {
				if x < minX {
					minX = x
				}
				if x > maxX {
					maxX = x
				}
			}
		}
	}
	if maxX < minX {
		t.Fatal("offscreen trigger caused opening image to fly completely offscreen on early frames")
	}
	cx := float32(minX+maxX) * 0.5
	if math.Abs(float64(cx-400)) > 20 {
		t.Fatalf("offscreen trigger did not fall back to centered fade: early frame center X=%.1f (box %d..%d)", cx, minX, maxX)
	}
}

func TestTrackpadZoomMomentumDoesNotSwitchToPan(t *testing.T) {
	var state imageviewer.State
	state.Open(imageviewer.Item{
		Origin: imageviewer.Origin{Window: "w", Source: "momentum", Item: "img"},
		Image:  solidBitmap(2000, 1600),
	})
	h := testkit.New(t, func() {
		imageviewer.Viewer(&state, imageviewer.Options{})
	}, testkit.WithSize(800, 600), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
	state.ActualSize()
	h.Frame()

	center := pt(400, 320)
	// Start Ctrl+trackpad zoom gesture, end fingers, then release Ctrl while momentum arrives.
	h.SendScroll(center, ui.ScrollEvent{Precise: true, Phase: ui.ScrollBegan, Mods: ui.Ctrl})
	h.SendScroll(center, ui.ScrollEvent{Precise: true, Phase: ui.ScrollMoved, Mods: ui.Ctrl, DY: -80})
	h.SendScroll(center, ui.ScrollEvent{Precise: true, Phase: ui.ScrollEnded, Mods: ui.Ctrl})
	h.Frame()

	scaleAfterZoom := state.EffectiveScale()
	panXAfterZoom, panYAfterZoom := state.Pan()

	// Momentum tail arrives after modifier key released.
	h.SendScroll(center, ui.ScrollEvent{Precise: true, Momentum: true, Phase: ui.ScrollNoPhase, Mods: 0, DX: 40, DY: -60})
	h.Frame()

	panXAfterMomentum, panYAfterMomentum := state.Pan()
	if panXAfterMomentum != panXAfterZoom || panYAfterMomentum != panYAfterZoom || state.EffectiveScale() != scaleAfterZoom {
		t.Fatalf("zoom momentum without modifier unexpectedly shifted viewport: scale %v->%v pan (%v,%v)->(%v,%v)",
			scaleAfterZoom, state.EffectiveScale(), panXAfterZoom, panYAfterZoom, panXAfterMomentum, panYAfterMomentum)
	}

	// A fresh non-modified trackpad pan gesture and its momentum must still pan normally.
	h.SendScroll(center, ui.ScrollEvent{Precise: true, Phase: ui.ScrollBegan})
	h.SendScroll(center, ui.ScrollEvent{Precise: true, Phase: ui.ScrollMoved, DX: 20, DY: 0})
	h.SendScroll(center, ui.ScrollEvent{Precise: true, Phase: ui.ScrollEnded})
	panBeforeMomX, _ := state.Pan()
	h.SendScroll(center, ui.ScrollEvent{Precise: true, Momentum: true, DX: 25, DY: 0})
	panAfterMomX, _ := state.Pan()
	if panAfterMomX == panBeforeMomX {
		t.Fatal("normal trackpad pan momentum was suppressed")
	}
}

func TestReleasePixelsSettledPanDoesNotRedecode(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 1600, 1000))
	for i := 0; i < len(src.Pix); i += 4 {
		src.Pix[i] = 90
		src.Pix[i+1] = 140
		src.Pix[i+2] = 210
		src.Pix[i+3] = 255
	}
	bmp := ui.NewBitmap(src)
	restores := 0
	bmp.ReleasePixelsWith(func() (image.Image, error) {
		restores++
		return src, nil
	})

	var state imageviewer.State
	state.Open(imageviewer.Item{
		Origin: imageviewer.Origin{Window: "w", Source: "release", Item: "img"},
		Image:  bmp,
	})
	h := testkit.New(t, func() {
		imageviewer.Viewer(&state, imageviewer.Options{})
	}, testkit.WithSize(800, 600), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
	state.ActualSize()
	h.Frame()
	_ = h.Image()

	beforePan := restores
	for i := range 5 {
		h.Scroll(pt(400, 320), float32(10*(i+1)), 0)
		h.Frame()
		_ = h.Image()
	}
	if restores != beforePan {
		t.Fatalf("settled 1:1 panning triggered %d extra ReleasePixels restores", restores-beforePan)
	}
}

func TestMidZoomClampedAxisScrollKeepsScreenAndToolbarSynced(t *testing.T) {
	var state imageviewer.State
	state.Open(imageviewer.Item{
		Origin: imageviewer.Origin{Window: "w", Source: "sync", Item: "wide"},
		Image:  uniformBitmap(1600, 200, color.RGBA{R: 220, G: 40, B: 40, A: 255}),
	})
	h := testkit.New(t, func() {
		imageviewer.Viewer(&state, imageviewer.Options{})
	}, testkit.WithSize(800, 600), testkit.WithMode(theme.AppearanceDark))
	h.Advance(time.Second)

	state.ActualSize()
	h.Advance(time.Second)

	// Start animated zoom 100% -> 150%, then mid-flight send a vertical-only
	// trackpad scroll while the 1600x200 image only overflows horizontally.
	state.ZoomIn()
	h.Advance(32 * time.Millisecond)

	h.SendScroll(pt(400, 320), ui.ScrollEvent{
		Precise: true,
		Phase:   ui.ScrollMoved,
		DX:      0,
		DY:      40,
	})
	h.Advance(time.Second)

	wantPercent := int(math.Round(float64(state.EffectiveScale()) * 100))
	gotLabel := ""
	for _, txt := range h.Texts() {
		if txt != "" && txt[len(txt)-1] == '%' {
			gotLabel = txt
			break
		}
	}
	wantLabel := ""
	if wantPercent == 150 {
		wantLabel = "150%"
	}
	if gotLabel == "" || (wantLabel != "" && gotLabel != wantLabel) || math.Abs(float64(state.EffectiveScale()-1.5)) > 0.02 {
		t.Fatalf("clamped-axis scroll mid-zoom left screen and toolbar desynchronized: scale=%.4f (want ~1.50), toolbar=%q",
			state.EffectiveScale(), gotLabel)
	}
	if h.FrameRequested() {
		t.Fatal("viewer still requesting frames after zoom settled")
	}
}

func TestMidZoomNonOverflowingDragAndScrollDoNotJumpAnimation(t *testing.T) {
	for _, mode := range []string{"drag", "scroll"} {
		t.Run(mode, func(t *testing.T) {
			var state imageviewer.State
			state.Open(imageviewer.Item{
				Origin: imageviewer.Origin{Window: "w", Source: "non-overflow", Item: mode},
				Image:  uniformBitmap(600, 320, color.RGBA{R: 230, G: 30, B: 30, A: 255}),
			})
			h := testkit.New(t, func() {
				imageviewer.Viewer(&state, imageviewer.Options{})
			}, testkit.WithSize(800, 600), testkit.WithMode(theme.AppearanceDark))
			h.Advance(time.Second)

			// 600x320 fits at 100%; zoom to 150% (900x480 target, overflows horizontally once settled).
			state.ZoomIn()
			h.Frame()

			minX0, _, maxX0, _, ok0 := redBoundingBox(h.Image())
			if !ok0 || maxX0-minX0+1 >= 750 {
				t.Fatalf("expected frame 1 not yet overflowing stage width, got x=%d..%d", minX0, maxX0)
			}

			if mode == "drag" {
				h.Press(pt(400, 320), 0)
				h.MoveTo(pt(401, 320))
			} else {
				h.SendScroll(pt(400, 320), ui.ScrollEvent{
					Precise: true,
					Phase:   ui.ScrollMoved,
					DX:      1,
					DY:      0,
				})
				h.Frame()
			}

			minX1, _, maxX1, _, ok1 := redBoundingBox(h.Image())
			if !ok1 {
				t.Fatal("image disappeared after non-overflowing input")
			}
			// A 1-DIP input while the visible image still fits inside the stage
			// must neither terminate the zoom animation nor snap it to full 150% width.
			if !h.FrameRequested() || maxX1-minX1+1 >= 795 {
				t.Fatalf("%s while visible image did not overflow jumped animation: x=%d..%d (was %d..%d) frameRequested=%v",
					mode, minX1, maxX1, minX0, maxX0, h.FrameRequested())
			}
			if mode == "drag" {
				h.Release(pt(401, 320))
			}
		})
	}
}

func TestTrackpadScrollEndedAfterModifierReleaseSuppressesMomentumPan(t *testing.T) {
	var state imageviewer.State
	state.Open(imageviewer.Item{
		Origin: imageviewer.Origin{Window: "w", Source: "momentum-early-mod-up", Item: "img"},
		Image:  solidBitmap(2000, 1600),
	})
	h := testkit.New(t, func() {
		imageviewer.Viewer(&state, imageviewer.Options{})
	}, testkit.WithSize(800, 600), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
	state.ActualSize()
	h.Frame()

	center := pt(400, 320)
	h.SendScroll(center, ui.ScrollEvent{Precise: true, Phase: ui.ScrollBegan, Mods: ui.Ctrl})
	h.SendScroll(center, ui.ScrollEvent{Precise: true, Phase: ui.ScrollMoved, Mods: ui.Ctrl, DY: -80})
	// Modifier released BEFORE fingers lift (ScrollEnded arrives with Mods=0, DX=0, DY=0).
	h.SendScroll(center, ui.ScrollEvent{Precise: true, Phase: ui.ScrollEnded, Mods: 0})
	h.Frame()

	panX0, panY0 := state.Pan()
	h.SendScroll(center, ui.ScrollEvent{Precise: true, Momentum: true, Phase: ui.ScrollNoPhase, Mods: 0, DX: 40, DY: -60})
	h.Frame()

	panX1, panY1 := state.Pan()
	if panX1 != panX0 || panY1 != panY0 {
		t.Fatalf("momentum after ScrollEnded without modifier shifted pan from (%v,%v) to (%v,%v)", panX0, panY0, panX1, panY1)
	}

	// Next distinct pan gesture without modifier must pan normally.
	h.SendScroll(center, ui.ScrollEvent{Precise: true, Phase: ui.ScrollBegan})
	h.SendScroll(center, ui.ScrollEvent{Precise: true, Phase: ui.ScrollMoved, DX: 30, DY: 0})
	h.Frame()
	panX2, _ := state.Pan()
	if panX2 == panX1 {
		t.Fatal("fresh pan gesture after zoom momentum did not pan")
	}
}

func TestMidOpenFlightWheelZoomAnchorsToFlyingImagePoint(t *testing.T) {
	var state imageviewer.State
	var trig imageviewer.Trigger
	h := testkit.New(t, func() {
		ui.Box().Style(s.Position(s.Absolute), s.Left(16), s.Top(16)).Children(func() {
			imageviewer.Thumbnail(&state, imageviewer.Item{
				Origin:  imageviewer.Origin{Window: "w", Source: "flight-anchor", Item: "img"},
				Image:   uniformBitmap(1200, 600, color.RGBA{R: 230, G: 30, B: 30, A: 255}),
				Title:   "Flight Anchor",
				Trigger: &trig,
			}, imageviewer.ThumbnailOptions{Width: 100, Height: 60}).Key("thumb")
		})
		imageviewer.Viewer(&state, imageviewer.Options{})
	}, testkit.WithSize(800, 600), testkit.WithMode(theme.AppearanceDark))
	h.SetLocale("en")
	h.Frame()

	h.ClickRect(h.MustAccessByRole(ui.RoleButton, "Inspect image: Flight Anchor").Bounds)
	h.Advance(32 * time.Millisecond)

	minX, minY, maxX, maxY, ok := redBoundingBox(h.Image())
	if !ok {
		t.Fatal("opening flight frame had no visible image")
	}
	cx := float32(minX+maxX) * 0.5
	cy := float32(minY+maxY) * 0.5

	// Wheel-zooming at the center of the flying image should stay centered
	// rather than introducing a large spurious horizontal pan offset.
	h.Wheel(pt(cx, cy), 0, -120, false, 0)
	h.Advance(time.Second)

	panX, panY := state.Pan()
	if math.Abs(float64(panX)) > 12 || math.Abs(float64(panY)) > 12 {
		t.Fatalf("wheel zoom at flying image center (%.1f, %.1f) drifted pan to (%.1f, %.1f)", cx, cy, panX, panY)
	}
}

func TestSuppressedScrollEventsDoNotInterruptNewZoomAnimation(t *testing.T) {
	for _, name := range []string{"ctrl-held-momentum", "modifier-released-moved-same-gesture"} {
		t.Run(name, func(t *testing.T) {
			var state imageviewer.State
			state.Open(imageviewer.Item{
				Origin: imageviewer.Origin{Window: "w", Source: "suppress-anim", Item: name},
				Image:  solidBitmap(2000, 1600),
			})
			h := testkit.New(t, func() {
				imageviewer.Viewer(&state, imageviewer.Options{})
			}, testkit.WithSize(800, 600), testkit.WithMode(theme.AppearanceDark))
			h.Advance(time.Second)

			state.ActualSize()
			h.Advance(time.Second)

			center := pt(400, 320)
			h.SendScroll(center, ui.ScrollEvent{Precise: true, Phase: ui.ScrollBegan, Mods: ui.Ctrl})
			h.SendScroll(center, ui.ScrollEvent{Precise: true, Phase: ui.ScrollMoved, Mods: ui.Ctrl, DY: -40})
			if name == "ctrl-held-momentum" {
				h.SendScroll(center, ui.ScrollEvent{Precise: true, Phase: ui.ScrollEnded, Mods: ui.Ctrl})
			}
			h.Frame()

			startScale := state.EffectiveScale()
			wantScale := startScale * 1.5

			state.ZoomIn()
			h.Advance(32 * time.Millisecond)

			if name == "ctrl-held-momentum" {
				h.SendScroll(center, ui.ScrollEvent{Precise: true, Momentum: true, Phase: ui.ScrollNoPhase, Mods: ui.Ctrl, DY: -60})
			} else {
				h.SendScroll(center, ui.ScrollEvent{Precise: true, Phase: ui.ScrollMoved, Mods: 0, DX: 20, DY: 0})
			}
			h.Advance(time.Second)

			if math.Abs(float64(state.EffectiveScale()-wantScale)) > 0.02 {
				t.Fatalf("%s interrupted running ZoomIn animation: got scale %.4f, want %.4f", name, state.EffectiveScale(), wantScale)
			}
		})
	}
}

func TestTrackpadNewPanWithoutScrollBeganDoesNotInheritZoomSuppression(t *testing.T) {
	var state imageviewer.State
	state.Open(imageviewer.Item{
		Origin: imageviewer.Origin{Window: "w", Source: "missing-began", Item: "img"},
		Image:  solidBitmap(2000, 1600),
	})
	h := testkit.New(t, func() {
		imageviewer.Viewer(&state, imageviewer.Options{})
	}, testkit.WithSize(800, 600), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
	state.ActualSize()
	h.Frame()

	center := pt(400, 320)
	// Finish a Ctrl+trackpad zoom gesture cleanly.
	h.SendScroll(center, ui.ScrollEvent{Precise: true, Phase: ui.ScrollBegan, Mods: ui.Ctrl})
	h.SendScroll(center, ui.ScrollEvent{Precise: true, Phase: ui.ScrollMoved, Mods: ui.Ctrl, DY: -80})
	h.SendScroll(center, ui.ScrollEvent{Precise: true, Phase: ui.ScrollEnded, Mods: 0})
	h.Frame()

	panX0, _ := state.Pan()
	// Next pan gesture arrives without ScrollBegan: first a zero-delta ScrollMoved,
	// then two 24-DIP horizontal moves.
	h.SendScroll(center, ui.ScrollEvent{Precise: true, Phase: ui.ScrollMoved, Mods: 0, DX: 0, DY: 0})
	h.SendScroll(center, ui.ScrollEvent{Precise: true, Phase: ui.ScrollMoved, Mods: 0, DX: 24, DY: 0})
	h.SendScroll(center, ui.ScrollEvent{Precise: true, Phase: ui.ScrollMoved, Mods: 0, DX: 24, DY: 0})
	h.Frame()

	panX1, _ := state.Pan()
	if math.Abs(float64((panX1-panX0)-(-48))) > 0.5 {
		t.Fatalf("new pan gesture without ScrollBegan inherited stale zoom suppression: dx=%.2f (want -48)", panX1-panX0)
	}
}

func TestPanMomentumWithNewlyPressedModifierDoesNotZoomOrInterruptAnimation(t *testing.T) {
	t.Run("mid-zoom-animation", func(t *testing.T) {
		var state imageviewer.State
		state.Open(imageviewer.Item{
			Origin: imageviewer.Origin{Window: "w", Source: "pan-mom-ctrl", Item: "anim"},
			Image:  solidBitmap(2000, 1600),
		})
		h := testkit.New(t, func() {
			imageviewer.Viewer(&state, imageviewer.Options{})
		}, testkit.WithSize(800, 600), testkit.WithMode(theme.AppearanceDark))
		h.Advance(time.Second)

		state.ActualSize()
		h.Advance(time.Second)

		center := pt(400, 320)
		h.SendScroll(center, ui.ScrollEvent{Precise: true, Phase: ui.ScrollBegan})
		h.SendScroll(center, ui.ScrollEvent{Precise: true, Phase: ui.ScrollMoved, DX: 20})
		h.SendScroll(center, ui.ScrollEvent{Precise: true, Phase: ui.ScrollEnded})
		h.Frame()

		state.ZoomIn()
		h.Advance(32 * time.Millisecond)

		// Trailing pan momentum while user newly holds Ctrl must not switch
		// into zoom or interrupt the running ZoomIn animation.
		h.SendScroll(center, ui.ScrollEvent{Precise: true, Momentum: true, Phase: ui.ScrollNoPhase, Mods: ui.Ctrl, DY: 60})
		h.Advance(time.Second)

		if math.Abs(float64(state.EffectiveScale()-1.5)) > 0.02 {
			t.Fatalf("pan momentum with Ctrl interrupted ZoomIn animation: got scale %.4f, want 1.5000", state.EffectiveScale())
		}
	})

	t.Run("settled-viewport", func(t *testing.T) {
		var state imageviewer.State
		state.Open(imageviewer.Item{
			Origin: imageviewer.Origin{Window: "w", Source: "pan-mom-ctrl", Item: "settled"},
			Image:  solidBitmap(2000, 1600),
		})
		h := testkit.New(t, func() {
			imageviewer.Viewer(&state, imageviewer.Options{})
		}, testkit.WithSize(800, 600), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
		state.ActualSize()
		h.Frame()

		center := pt(400, 320)
		h.SendScroll(center, ui.ScrollEvent{Precise: true, Phase: ui.ScrollBegan})
		h.SendScroll(center, ui.ScrollEvent{Precise: true, Phase: ui.ScrollMoved, DX: 20})
		h.SendScroll(center, ui.ScrollEvent{Precise: true, Phase: ui.ScrollEnded})
		h.Frame()

		h.SendScroll(center, ui.ScrollEvent{Precise: true, Momentum: true, Phase: ui.ScrollNoPhase, Mods: ui.Ctrl, DY: -60})
		h.Frame()

		if math.Abs(float64(state.EffectiveScale()-1.0)) > 1e-4 {
			t.Fatalf("pan momentum with newly pressed Ctrl zoomed settled viewport to %.4f", state.EffectiveScale())
		}
	})
}

func TestMissingScrollBoundariesAfterCtrlZeroDeltaOrWindowBlurAllowPan(t *testing.T) {
	t.Run("ctrl-zero-delta-moved-without-began", func(t *testing.T) {
		var state imageviewer.State
		state.Open(imageviewer.Item{
			Origin: imageviewer.Origin{Window: "w", Source: "missing-bound", Item: "ctrl-zero"},
			Image:  solidBitmap(2000, 1600),
		})
		h := testkit.New(t, func() {
			imageviewer.Viewer(&state, imageviewer.Options{})
		}, testkit.WithSize(800, 600), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
		state.ActualSize()
		h.Frame()

		center := pt(400, 320)
		h.SendScroll(center, ui.ScrollEvent{Precise: true, Phase: ui.ScrollBegan, Mods: ui.Ctrl})
		h.SendScroll(center, ui.ScrollEvent{Precise: true, Phase: ui.ScrollMoved, Mods: ui.Ctrl, DY: -80})
		h.SendScroll(center, ui.ScrollEvent{Precise: true, Phase: ui.ScrollEnded, Mods: 0})
		h.Frame()

		panX0, _ := state.Pan()
		// Zero-delta ScrollMoved with Ctrl outside any active gesture must not
		// establish a sticky zoom gesture that swallows subsequent pan moves.
		h.SendScroll(center, ui.ScrollEvent{Precise: true, Phase: ui.ScrollMoved, Mods: ui.Ctrl, DX: 0, DY: 0})
		h.SendScroll(center, ui.ScrollEvent{Precise: true, Phase: ui.ScrollMoved, Mods: 0, DX: 24, DY: 0})
		h.SendScroll(center, ui.ScrollEvent{Precise: true, Phase: ui.ScrollMoved, Mods: 0, DX: 24, DY: 0})
		h.Frame()

		panX1, _ := state.Pan()
		if math.Abs(float64((panX1-panX0)-(-48))) > 0.5 {
			t.Fatalf("zero-delta Ctrl ScrollMoved without ScrollBegan swallowed subsequent pan: dx=%.2f (want -48)", panX1-panX0)
		}
	})

	for _, blurKind := range []string{"focus-blur", "window-inactive"} {
		t.Run("window-blur-drops-scroll-ended/"+blurKind, func(t *testing.T) {
			var state imageviewer.State
			state.Open(imageviewer.Item{
				Origin: imageviewer.Origin{Window: "w", Source: "missing-bound", Item: blurKind},
				Image:  solidBitmap(2000, 1600),
			})
			h := testkit.New(t, func() {
				imageviewer.Viewer(&state, imageviewer.Options{})
			}, testkit.WithSize(800, 600), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
			state.ActualSize()
			h.Frame()

			center := pt(400, 320)
			// Start Ctrl zoom and lose window focus without receiving ScrollEnded.
			h.SendScroll(center, ui.ScrollEvent{Precise: true, Phase: ui.ScrollBegan, Mods: ui.Ctrl})
			h.SendScroll(center, ui.ScrollEvent{Precise: true, Phase: ui.ScrollMoved, Mods: ui.Ctrl, DY: -80})
			h.Frame()

			if blurKind == "focus-blur" {
				h.SetFocused(false)
				h.SetFocused(true)
			} else {
				h.SetWindowActive(false)
				h.SetWindowActive(true)
			}

			panX0, _ := state.Pan()
			h.SendScroll(center, ui.ScrollEvent{Precise: true, Phase: ui.ScrollMoved, Mods: 0, DX: 24, DY: 0})
			h.SendScroll(center, ui.ScrollEvent{Precise: true, Phase: ui.ScrollMoved, Mods: 0, DX: 24, DY: 0})
			h.Frame()

			panX1, _ := state.Pan()
			if math.Abs(float64((panX1-panX0)-(-48))) > 0.5 {
				t.Fatalf("%s without ScrollEnded left stale zoom suppression: dx=%.2f (want -48)", blurKind, panX1-panX0)
			}
		})
	}
}
