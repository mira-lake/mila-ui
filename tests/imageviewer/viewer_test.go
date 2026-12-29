package imageviewer_test

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/imageviewer"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func pt(x, y float32) ui.Point { return ui.Point{X: x, Y: y} }

func solidBitmap(w, h int) *ui.Bitmap {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	if w > 0 && h > 0 {
		img.SetRGBA(0, 0, color.RGBA{R: 56, G: 116, B: 203, A: 255})
		img.SetRGBA(w-1, h-1, color.RGBA{R: 220, G: 140, B: 84, A: 255})
	}
	return ui.NewBitmap(img)
}

func TestMediaMatteAndScrimAcrossAppearances(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, highContrast := range []bool{false, true} {
			name := string(mode)
			if highContrast {
				name += "/high-contrast"
			}
			t.Run(name, func(t *testing.T) {
				app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode, HighContrast: highContrast})
				if highContrast {
					app.Theme.FocusRingWidth = 2 // Only the Appearance carries the explicit contrast setting.
				}
				mediaMode := mode
				if mediaMode == theme.AppearanceLight {
					mediaMode = theme.AppearanceDark
				}
				tok := theme.NewAppearance(theme.AppearanceOptions{Mode: mediaMode, HighContrast: highContrast}).Tokens()
				backdrop := s.Hex("#c0c0c0")
				var state imageviewer.State
				state.Open(imageviewer.Item{Image: solidBitmap(80, 60)})
				h := testkit.New(t, func() {
					theme.AdoptAppearance(app)
					ui.Box().Style(s.Size(s.Fill), s.Background(backdrop))
					imageviewer.Viewer(&state, imageviewer.Options{})
				}, testkit.WithSize(480, 320), testkit.WithoutTheme(), testkit.WithPreferences(ui.Preferences{ReduceMotion: true}))
				h.Advance(time.Second)
				img := h.Image()
				// The transparent center of the fitted image exposes the matte.
				if got, want := img.RGBAAt(240, 180), tok.Surface.Base; got.R != want.R || got.G != want.G || got.B != want.B || got.A != 255 {
					t.Errorf("media matte = %v, want %v", got, want)
				}
				if highContrast {
					// The 1-DIP border frames the 80x60 image [200..280) externally at x=199.
					if got, want := img.RGBAAt(199, 180), opaquePixel(tok.Border.Control); got != want {
						t.Errorf("high-contrast matte edge = %v, want %v", got, want)
					}
				}
				scrim := img.RGBAAt(4, 4)
				want := theme.Composite(tok.Surface.Scrim, backdrop)
				for _, pair := range [][2]uint8{{scrim.R, want.R}, {scrim.G, want.G}, {scrim.B, want.B}} {
					if math.Abs(float64(pair[0])-float64(pair[1])) > 1 {
						t.Fatalf("scrim = %v, want %v", scrim, want)
					}
				}
				if mode == theme.AppearanceBlack {
					if got := img.RGBAAt(240, 215); got != scrim {
						t.Errorf("outside OLED matte = %v, want scrim without shadow %v", got, scrim)
					}
				}
			})
		}
	}
}

func TestOriginIdentityAndStaleUpdates(t *testing.T) {
	preview := solidBitmap(400, 250)
	fullRes := solidBitmap(1600, 1000)

	originA := imageviewer.Origin{Window: "win-1", Source: "doc-7", Item: "fig-0"}
	originB := imageviewer.Origin{Window: "win-1", Source: "doc-7", Item: "fig-1"}
	otherWindow := imageviewer.Origin{Window: "win-2", Source: "doc-7", Item: "fig-0"}

	var state imageviewer.State
	reqA := state.Open(imageviewer.Item{
		Origin:   originA,
		Image:    preview,
		Title:    " Pipeline Schematic ",
		Metadata: "400 × 250",
		Loading:  true,
	})
	if !state.IsOpen() || state.Request() != reqA || reqA.Generation == 0 {
		t.Fatalf("unexpected initial request: open=%v req=%+v", state.IsOpen(), state.Request())
	}

	h := testkit.New(t, func() {
		imageviewer.Viewer(&state, imageviewer.Options{})
	}, testkit.WithSize(1000, 720), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
	h.Advance(400 * time.Millisecond)

	// Zoom in manually before the async full-resolution image arrives.
	state.ActualSize()
	h.Frame()
	state.ZoomIn()
	h.Frame()
	beforeScale := state.EffectiveScale()
	beforeOnScreenW := float32(400) * beforeScale

	// Stale generation, wrong occurrence, and wrong window incarnation must fail.
	stale := reqA
	stale.Generation--
	if state.Apply(stale, imageviewer.Item{Origin: originA, Image: fullRes}) {
		t.Fatal("accepted stale generation")
	}
	if state.Apply(reqA, imageviewer.Item{Origin: originB, Image: fullRes}) {
		t.Fatal("accepted mismatched item origin")
	}
	if state.Apply(imageviewer.Request{Origin: otherWindow, Generation: reqA.Generation}, imageviewer.Item{Origin: otherWindow, Image: fullRes}) {
		t.Fatal("accepted reply from another window incarnation")
	}
	if state.Invalidate(originB) || !state.IsOpen() {
		t.Fatal("invalidating another occurrence closed active viewer")
	}

	// Valid async high-res upgrade succeeds and preserves on-screen DIP width.
	if !state.Apply(reqA, imageviewer.Item{
		Origin:   originA,
		Image:    fullRes,
		Title:    "Pipeline Schematic",
		Metadata: "1600 × 1000",
		Loading:  false,
	}) {
		t.Fatal("rejected live high-resolution upgrade")
	}
	h.Frame()
	afterOnScreenW := float32(1600) * state.EffectiveScale()
	if math.Abs(float64(afterOnScreenW-beforeOnScreenW)) > 1.5 {
		t.Fatalf("high-res upgrade jumped on-screen width: before=%.1f after=%.1f", beforeOnScreenW, afterOnScreenW)
	}

	// Invalidating the active occurrence closes and clears retained image references.
	if !state.Invalidate(originA) || state.IsOpen() {
		t.Fatal("expected active occurrence invalidation to close viewer")
	}
	if state.Current().Image != nil || state.Current().Trigger != nil {
		t.Fatalf("closed state retained item payload: %+v", state.Current())
	}
	if state.Apply(reqA, imageviewer.Item{Origin: originA, Image: fullRes}) {
		t.Fatal("accepted reply after invalidation")
	}
}

func TestModalDismissalAndFocusReturn(t *testing.T) {
	picA := solidBitmap(1200, 800)
	picB := solidBitmap(1200, 800)
	itemA := imageviewer.Item{
		Origin:  imageviewer.Origin{Window: "win-1", Source: "page", Item: "first"},
		Image:   picA,
		Title:   "Architecture Diagram",
		Caption: "Primary inspection figure",
	}
	itemB := imageviewer.Item{
		Origin: imageviewer.Origin{Window: "win-1", Source: "page", Item: "second"},
		Image:  picB,
		Title:  "Latency Profile",
	}

	var state imageviewer.State
	var opened []imageviewer.Request
	var downloads int

	h := testkit.New(t, func() {
		ui.Row().Style(s.Gap(16), s.Padding(24)).Children(func() {
			imageviewer.Thumbnail(&state, itemA, imageviewer.ThumbnailOptions{
				OnOpen: func(r imageviewer.Request) { opened = append(opened, r) },
			}).Key("first")
			imageviewer.Thumbnail(&state, itemB, imageviewer.ThumbnailOptions{}).Key("second")
		})
		imageviewer.Viewer(&state, imageviewer.Options{
			Actions: func() {
				button.StyleButton(ui.Button("Save"), button.Style{Variant: button.Quiet, Size: button.Small}).
					Key("download").OnClick(func() { downloads++ })
			},
		})
	}, testkit.WithSize(1080, 760), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	h.SetLocale("en")

	// Focus second thumbnail via keyboard Tab twice and open it with Enter.
	h.Key(0, ui.KeyTab)
	h.Key(0, ui.KeyTab)
	if !h.Focused("Inspect image: Latency Profile") {
		t.Fatal("expected second thumbnail focused before opening")
	}
	h.Key(0, ui.KeyEnter)
	h.Advance(250 * time.Millisecond)
	if !state.IsOpen() || state.Current().Origin != itemB.Origin {
		t.Fatalf("expected second item open, got %+v", state.Current())
	}
	if !h.Focused("Close image viewer") {
		t.Fatal("expected modal AutoFocus on close button")
	}

	// Escape dismisses and returns focus to the second thumbnail (not the first).
	h.Key(0, ui.KeyEscape)
	h.Advance(250 * time.Millisecond)
	if state.IsOpen() {
		t.Fatal("Escape did not dismiss viewer")
	}
	if !h.Focused("Inspect image: Latency Profile") {
		t.Fatal("Escape did not restore focus to activating second thumbnail")
	}

	// Open first thumbnail via click, invoke caller toolbar action, then test drag vs backdrop dismissal.
	if err := h.Click("Inspect image: Architecture Diagram"); err != nil {
		t.Fatal(err)
	}
	h.Advance(250 * time.Millisecond)
	if len(opened) != 1 || opened[0].Origin != itemA.Origin {
		t.Fatalf("unexpected OnOpen receipts: %+v", opened)
	}
	if err := h.Click("Save"); err != nil {
		t.Fatal(err)
	}
	if downloads != 1 {
		t.Fatalf("caller action count=%d, want 1", downloads)
	}

	// Clicking on the centered image itself must not dismiss.
	h.ClickAt(pt(540, 380))
	h.Advance(50 * time.Millisecond)
	if !state.IsOpen() {
		t.Fatal("clicking the stage image dismissed viewer")
	}

	// Dragging from empty space (or across margins) must not dismiss on release.
	h.Press(pt(24, 380), 0)
	h.MoveTo(pt(60, 410))
	h.Release(pt(60, 410))
	if !state.IsOpen() {
		t.Fatal("pointer drag release misfired as backdrop dismissal")
	}

	// A clean tap on empty backdrop margin dismisses cleanly.
	h.ClickAt(pt(12, 380))
	h.Advance(250 * time.Millisecond)
	if state.IsOpen() {
		t.Fatal("backdrop click did not dismiss viewer")
	}
}

func TestReplacementDismissalReturnsFocusToLiveTrigger(t *testing.T) {
	for _, tc := range []struct {
		name, method  string
		hide, disable bool
	}{
		{name: "escape", method: "escape"},
		{name: "close", method: "close"},
		{name: "backdrop", method: "backdrop"},
		{name: "missing trigger", method: "escape", hide: true},
		{name: "disabled trigger", method: "escape", disable: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var state imageviewer.State
			var replacementTrigger imageviewer.Trigger
			first := imageviewer.Item{
				Origin: imageviewer.Origin{Window: "w", Source: "page", Item: "first"},
				Image:  solidBitmap(64, 64),
				Title:  "First image",
			}
			replacement := imageviewer.Item{
				Origin:  imageviewer.Origin{Window: "w", Source: "page", Item: "second"},
				Image:   solidBitmap(64, 64),
				Title:   "Replacement image",
				Trigger: &replacementTrigger,
			}
			showSecond := ui.NewSignal(true)
			disableSecond := ui.NewSignal(false)
			h := testkit.New(t, func() {
				imageviewer.Viewer(&state, imageviewer.Options{})
				ui.Row().Style(s.Gap(16), s.Padding(24)).Children(func() {
					imageviewer.Thumbnail(&state, first, imageviewer.ThumbnailOptions{}).Key("first")
					ui.Show(showSecond, func() {
						imageviewer.Thumbnail(&state, replacement, imageviewer.ThumbnailOptions{}).Disabled(disableSecond).Key("second")
					})
				})
			}, testkit.WithSize(800, 600), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			if err := h.Click("Inspect image: First image"); err != nil {
				t.Fatal(err)
			}

			state.Open(replacement)
			showSecond.Set(!tc.hide)
			disableSecond.Set(tc.disable)
			h.Frame()
			h.Advance(250 * time.Millisecond)
			switch tc.method {
			case "escape":
				h.Key(0, ui.KeyEscape)
			case "close":
				if err := h.Click("Close image viewer"); err != nil {
					t.Fatal(err)
				}
			case "backdrop":
				h.ClickAt(pt(12, 320))
			}
			h.Advance(250 * time.Millisecond)
			showSecond.Set(true)
			disableSecond.Set(false)
			h.Frame()
			h.Frame()
			wantFocus := "Inspect image: Replacement image"
			if tc.hide || tc.disable {
				wantFocus = "Inspect image: First image"
			}
			if state.IsOpen() || !h.Focused(wantFocus) {
				t.Fatalf("after dismissal: open=%v, want closed and focus on %q", state.IsOpen(), wantFocus)
			}
			if h.FrameRequested() {
				t.Fatal("dismissed viewer did not settle")
			}
		})
	}
}

func TestStageDismissalAfterCanceledPressAndRemount(t *testing.T) {
	var state imageviewer.State
	state.Open(imageviewer.Item{Image: solidBitmap(64, 64)})
	mounted := ui.NewSignal(true)
	h := testkit.New(t, func() {
		ui.Show(mounted, func() {
			imageviewer.Viewer(&state, imageviewer.Options{})
		})
	}, testkit.WithSize(800, 600), testkit.WithReduceMotion(true))
	h.Advance(250 * time.Millisecond)

	h.Press(pt(12, 320), 0)
	h.Release(pt(400, 320))
	if !state.IsOpen() {
		t.Fatal("release far from the press was treated as a backdrop tap")
	}
	h.Press(pt(12, 320), 0)
	h.CancelPress()
	if !state.IsOpen() {
		t.Fatal("canceled press dismissed viewer")
	}
	h.Press(pt(12, 320), 0)
	mounted.Set(false)
	h.Frame()
	mounted.Set(true)
	h.Frame()
	h.Release(pt(12, 320))
	if !state.IsOpen() {
		t.Fatal("press from the previous mount dismissed viewer")
	}
	h.ClickAt(pt(12, 320))
	h.Advance(250 * time.Millisecond)
	if state.IsOpen() || h.FrameRequested() {
		t.Fatal("fresh backdrop tap after remount did not close and settle viewer")
	}
}

func TestActualSizeAtFullFitSurvivesResize(t *testing.T) {
	for _, input := range []string{"pointer", "keyboard"} {
		t.Run(input, func(t *testing.T) {
			var state imageviewer.State
			state.Open(imageviewer.Item{Image: solidBitmap(600, 320), Title: "Diagram"})
			h := testkit.New(t, func() {
				imageviewer.Viewer(&state, imageviewer.Options{})
			}, testkit.WithSize(900, 700), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.Advance(250 * time.Millisecond)
			if !state.IsFitted() || state.EffectiveScale() != 1 {
				t.Fatal("expected the diagram to open at 100% fit")
			}

			if input == "pointer" {
				if err := h.Click("Actual size"); err != nil {
					t.Fatal(err)
				}
			} else {
				h.Key(0, ui.Key1)
			}
			h.Resize(390, 560)
			if state.IsFitted() || state.EffectiveScale() != 1 {
				t.Fatalf("after choosing 1:1 and resizing: fitted=%v scale=%v", state.IsFitted(), state.EffectiveScale())
			}
			if err := h.Click("Fit to window"); err != nil {
				t.Fatal(err)
			}
			if !state.IsFitted() || state.EffectiveScale() >= 1 {
				t.Fatalf("the diagram did not refit the narrower window: scale=%v", state.EffectiveScale())
			}
		})
	}
}

func TestActualSizeRemainsAvailableAtRounded100Percent(t *testing.T) {
	var state imageviewer.State
	state.Open(imageviewer.Item{Image: solidBitmap(600, 320)})
	h := testkit.New(t, func() {
		imageviewer.Viewer(&state, imageviewer.Options{})
	}, testkit.WithSize(900, 700), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Advance(250 * time.Millisecond)
	h.Pinch(pt(450, 350), 0.998)
	if scale := state.EffectiveScale(); scale >= 1 || scale <= 0.995 {
		t.Fatalf("expected a scale that rounds to 100%%, got %v", scale)
	}
	if err := h.Click("Actual size"); err != nil {
		t.Fatal(err)
	}
	if scale := state.EffectiveScale(); scale != 1 {
		t.Fatalf("1:1 set scale to %v", scale)
	}
}

func TestZoomPanAndAspectRatioBounds(t *testing.T) {
	cases := []struct {
		name  string
		iw    int
		ih    int
		small bool
	}{
		{name: "small-icon", iw: 64, ih: 64, small: true},
		{name: "wide-diagram", iw: 2400, ih: 1500},
		{name: "tall-capture", iw: 900, ih: 4800},
	}

	for _, tc := range cases {
		bitmap := solidBitmap(tc.iw, tc.ih)
		for _, width := range []float32{390, 1280} {
			t.Run(fmt.Sprintf("%.0fw-%s", width, tc.name), func(t *testing.T) {
				var state imageviewer.State
				state.Open(imageviewer.Item{
					Origin:   imageviewer.Origin{Window: "w", Source: tc.name, Item: "0"},
					Image:    bitmap,
					Title:    tc.name,
					Metadata: fmt.Sprintf("%d × %d", tc.iw, tc.ih),
				})
				mode := theme.AppearanceLight
				if width == 1280 {
					mode = theme.AppearanceDark
				}
				h := testkit.New(t, func() {
					imageviewer.Viewer(&state, imageviewer.Options{})
				}, testkit.WithSize(width, 760), testkit.WithMode(mode), testkit.WithReduceMotion(true))
				h.SetScale(0.5)
				h.SetLocale("en")
				h.Advance(250 * time.Millisecond)

				fitScale := state.EffectiveScale()
				if tc.small {
					if math.Abs(float64(fitScale-1)) > 1e-4 {
						t.Fatalf("small asset upscaled on initial fit: got %v, want 1", fitScale)
					}
				} else if fitScale >= 1 || fitScale <= 0 {
					t.Fatalf("oversized asset did not shrink to fit stage: got %v", fitScale)
				}

				// Toolbar Zoom in / Zoom out / 1:1 / Fit.
				if err := h.Click("Zoom in"); err != nil {
					t.Fatal(err)
				}
				zoomedScale := state.EffectiveScale()
				if zoomedScale <= fitScale {
					t.Fatalf("Zoom in did not increase scale: fit=%v after=%v", fitScale, zoomedScale)
				}

				// Keyboard =, -, 1, 0 shortcuts.
				h.Key(0, ui.KeyEqual)
				if state.EffectiveScale() <= zoomedScale {
					t.Fatalf("KeyEqual did not zoom in further: %v", state.EffectiveScale())
				}
				h.Key(0, ui.Key1)
				if math.Abs(float64(state.EffectiveScale()-1)) > 1e-3 {
					t.Fatalf("Key1 did not set 1:1 actual size: got %v", state.EffectiveScale())
				}

				// Zoom deep enough to guarantee overflow in both viewport widths, then drag pan.
				for range 4 {
					h.Key(0, ui.KeyEqual)
				}
				deepScale := state.EffectiveScale()
				if float32(tc.iw)*deepScale > width || float32(tc.ih)*deepScale > 700 {
					cx, cy := width*0.5, float32(380)
					h.Press(pt(cx, cy), 0)
					h.MoveTo(pt(cx-90, cy-110))
					h.Release(pt(cx-90, cy-110))
					px, py := state.Pan()
					if px == 0 && py == 0 {
						t.Fatalf("pointer drag while overflowing did not pan: scale=%v", deepScale)
					}
					// Clamp check: extreme drag cannot push pan unboundedly.
					h.Press(pt(cx, cy), 0)
					h.MoveTo(pt(cx+50000, cy+50000))
					h.Release(pt(cx+50000, cy+50000))
					clampedX, clampedY := state.Pan()
					maxBoundX := float32(tc.iw)*deepScale*0.5 + width
					maxBoundY := float32(tc.ih)*deepScale*0.5 + 760
					if math.Abs(float64(clampedX)) > float64(maxBoundX) || math.Abs(float64(clampedY)) > float64(maxBoundY) {
						t.Fatalf("pan escaped bounds: (%v, %v)", clampedX, clampedY)
					}
				}

				// Wheel zoom around off-center point and Reset back to Fit.
				beforeWheel := state.EffectiveScale()
				h.Wheel(pt(width*0.35, 300), 0, -120, false, 0)
				if state.EffectiveScale() < beforeWheel && beforeWheel < 8 {
					t.Fatalf("upward wheel unexpectedly zoomed out: before=%v after=%v", beforeWheel, state.EffectiveScale())
				}

				if err := h.Click("Fit to window"); err != nil {
					t.Fatal(err)
				}
				px, py := state.Pan()
				if !state.IsFitted() || px != 0 || py != 0 || math.Abs(float64(state.EffectiveScale()-fitScale)) > 1e-4 {
					t.Fatalf("Fit did not restore initial stage: scale=%v want=%v pan=(%v,%v)", state.EffectiveScale(), fitScale, px, py)
				}
			})
		}
	}
}

func TestReopenQueuesZoomAgainstNewImageBounds(t *testing.T) {
	var state imageviewer.State
	state.Open(imageviewer.Item{
		Origin: imageviewer.Origin{Window: "w", Source: "s", Item: "large"},
		Image:  solidBitmap(2400, 1200),
	})
	h := testkit.New(t, func() {
		imageviewer.Viewer(&state, imageviewer.Options{})
	}, testkit.WithSize(1000, 720), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
	h.Advance(250 * time.Millisecond)
	if fit := state.EffectiveScale(); fit >= 0.5 {
		t.Fatalf("large image fit scale=%v, want below 0.5", fit)
	}

	state.Open(imageviewer.Item{
		Origin: imageviewer.Origin{Window: "w", Source: "s", Item: "small"},
		Image:  solidBitmap(64, 64),
	})
	state.ZoomOut()
	h.Frame()

	want := float32(1) / 1.5
	if got := state.EffectiveScale(); math.Abs(float64(got-want)) > 1e-4 {
		t.Fatalf("zoom before replacement's first layout used stale bounds: got=%v want=%v", got, want)
	}
}

func TestOpenDuringDragDiscardsPreviousGesture(t *testing.T) {
	var state imageviewer.State
	state.Open(imageviewer.Item{
		Origin: imageviewer.Origin{Window: "w", Source: "s", Item: "first"},
		Image:  solidBitmap(1800, 1200),
	})
	h := testkit.New(t, func() {
		imageviewer.Viewer(&state, imageviewer.Options{})
	}, testkit.WithSize(1000, 720), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
	h.Advance(250 * time.Millisecond)
	state.ActualSize()
	h.Frame()

	h.Press(pt(500, 360), 0)
	h.MoveTo(pt(560, 400))
	if x, y := state.Pan(); x == 0 && y == 0 {
		t.Fatal("expected initial drag to pan")
	}

	state.Open(imageviewer.Item{
		Origin: imageviewer.Origin{Window: "w", Source: "s", Item: "replacement"},
		Image:  solidBitmap(2400, 1200),
	})
	h.Frame()
	state.ActualSize()
	h.Frame()
	h.MoveTo(pt(680, 500))
	if x, y := state.Pan(); x != 0 || y != 0 {
		t.Fatalf("replacement inherited previous drag: pan=(%v,%v)", x, y)
	}
	h.Release(pt(680, 500))
}

func TestDoubleClickPointZoomToggle(t *testing.T) {
	var state imageviewer.State
	state.Open(imageviewer.Item{
		Origin: imageviewer.Origin{Window: "w", Source: "dbl", Item: "0"},
		Image:  solidBitmap(1800, 1200),
		Title:  "Double Click Specimen",
	})
	h := testkit.New(t, func() {
		imageviewer.Viewer(&state, imageviewer.Options{})
	}, testkit.WithSize(1000, 720), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
	h.Advance(250 * time.Millisecond)

	fit := state.EffectiveScale()
	// Double-click off-center on the fitted image: zooms in and shifts pan toward pointer.
	target := pt(620, 430)
	h.ClickAt(target)
	h.Advance(40 * time.Millisecond)
	h.ClickCount(target, 2)
	if state.EffectiveScale() <= fit {
		t.Fatalf("double-click did not zoom in: fit=%v got=%v", fit, state.EffectiveScale())
	}
	panX, panY := state.Pan()
	if panX >= 0 || panY >= 0 {
		t.Fatalf("off-center right/bottom double-click should pan negative to keep target under cursor, got (%v, %v)", panX, panY)
	}

	// Wait past double-click window, then double-click again to reset back to Fit.
	h.Advance(700 * time.Millisecond)
	h.ClickAt(pt(500, 360))
	h.Advance(40 * time.Millisecond)
	h.ClickCount(pt(500, 360), 2)
	if !state.IsFitted() || math.Abs(float64(state.EffectiveScale()-fit)) > 1e-4 {
		t.Fatalf("second double-click did not reset to fit: scale=%v fit=%v", state.EffectiveScale(), fit)
	}
}

func TestZoomSettlesWithoutSpringTail(t *testing.T) {
	var state imageviewer.State
	state.Open(imageviewer.Item{
		Origin: imageviewer.Origin{Window: "w", Source: "s", Item: "zoom"},
		Image:  solidBitmap(1600, 1000),
	})
	h := testkit.New(t, func() {
		imageviewer.Viewer(&state, imageviewer.Options{})
	}, testkit.WithSize(1440, 1000), testkit.WithMode(theme.AppearanceDark))
	h.SetScale(0.5)
	h.Advance(time.Second)

	state.ZoomIn()
	h.Frame()
	h.Advance(200 * time.Millisecond)
	if h.FrameRequested() {
		t.Fatal("zoom retained a spring tail after its visible transition")
	}
}

func TestFiniteMotionReduceMotionAndDisappearingTrigger(t *testing.T) {
	picA := solidBitmap(1280, 800)
	picB := solidBitmap(1280, 800)

	t.Run("normal-motion-settles-and-handles-missing-trigger", func(t *testing.T) {
		var state imageviewer.State
		showTriggers := ui.NewSignal(true)
		h := testkit.New(t, func() {
			ui.Show(showTriggers, func() {
				ui.Row().Style(s.Gap(16), s.Padding(32)).Children(func() {
					imageviewer.Thumbnail(&state, imageviewer.Item{
						Origin: imageviewer.Origin{Window: "w", Source: "s", Item: "a"},
						Image:  picA,
						Title:  "Slot A",
					}, imageviewer.ThumbnailOptions{}).Key("a")
					imageviewer.Thumbnail(&state, imageviewer.Item{
						Origin: imageviewer.Origin{Window: "w", Source: "s", Item: "b"},
						Image:  picB,
						Title:  "Slot B",
					}, imageviewer.ThumbnailOptions{}).Key("b")
				})
			})
			imageviewer.Viewer(&state, imageviewer.Options{})
		}, testkit.WithSize(1024, 720), testkit.WithMode(theme.AppearanceDark))
		h.SetLocale("en")

		if h.FrameRequested() {
			t.Fatal("idle closed viewer should not request frames")
		}

		// Open Slot A and verify finite open flight settles to zero pending frames.
		if err := h.Click("Inspect image: Slot A"); err != nil {
			t.Fatal(err)
		}
		h.Advance(80 * time.Millisecond)
		// Rapidly switch to Slot B mid-flight without closing first.
		state.Open(imageviewer.Item{
			Origin: imageviewer.Origin{Window: "w", Source: "s", Item: "b"},
			Image:  picB,
			Title:  "Slot B",
		})
		h.Frame()
		if state.Current().Title != "Slot B" {
			t.Fatalf("mid-flight switch cross-wired item: %+v", state.Current())
		}
		h.Advance(1200 * time.Millisecond)
		if h.FrameRequested() {
			t.Fatal("settled open viewer still requests animation frames")
		}

		state.ZoomIn()
		h.Frame()
		h.Advance(200 * time.Millisecond)

		// Unmount triggers while the transformed image is zoomed, then dismiss safely.
		showTriggers.Set(false)
		h.Frame()
		h.Key(0, ui.KeyEscape)
		h.Advance(800 * time.Millisecond)
		if state.IsOpen() {
			t.Fatal("viewer remained open after Escape")
		}
		if h.FrameRequested() {
			t.Fatal("closed viewer still requests frames after exit transition")
		}
	})

	t.Run("system-reduce-motion", func(t *testing.T) {
		var state imageviewer.State
		h := testkit.New(t, func() {
			imageviewer.Thumbnail(&state, imageviewer.Item{
				Origin: imageviewer.Origin{Window: "w", Source: "s", Item: "rm"},
				Image:  picA,
				Title:  "Calm Diagram",
			}, imageviewer.ThumbnailOptions{})
			imageviewer.Viewer(&state, imageviewer.Options{})
		}, testkit.WithSize(960, 680), testkit.WithMode(theme.AppearanceLight), testkit.WithPreferences(ui.Preferences{ReduceMotion: true}))
		h.SetLocale("en")

		if err := h.Click("Inspect image: Calm Diagram"); err != nil {
			t.Fatal(err)
		}
		h.Advance(500 * time.Millisecond)
		if h.FrameRequested() {
			t.Fatal("reduced-motion open did not settle")
		}
		h.Key(0, ui.KeyEscape)
		h.Advance(500 * time.Millisecond)
		if state.IsOpen() || h.FrameRequested() {
			t.Fatal("reduced-motion close did not settle cleanly")
		}
	})
}

// Rounding belongs to the image paint, so removing the ancestor coverage mask
// must not expose square bitmap corners during fit or stage-crossing zoom.
func TestZoomPreservesRoundedImageCorners(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 400, 250))
	for y := range 250 {
		for x := range 400 {
			img.SetRGBA(x, y, color.RGBA{R: 255, A: 255})
		}
	}
	var state imageviewer.State
	state.Open(imageviewer.Item{Image: ui.NewBitmap(img)})
	h := testkit.New(t, func() {
		imageviewer.Viewer(&state, imageviewer.Options{})
	}, testkit.WithSize(640, 480), testkit.WithMode(theme.AppearanceDark))
	h.Advance(time.Second)
	check := func(corner, inside image.Point) {
		t.Helper()
		pixels := h.Image()
		if got := pixels.RGBAAt(corner.X, corner.Y); got.R > 100 {
			t.Errorf("square image corner at %v: %v", corner, got)
		}
		if got := pixels.RGBAAt(inside.X, inside.Y); got.R < 240 || got.G > 20 {
			t.Errorf("missing image interior at %v: %v", inside, got)
		}
	}
	check(image.Pt(121, 136), image.Pt(132, 147))
	state.ZoomIn()
	h.Frame()
	h.Advance(200 * time.Millisecond)
	// At 150%, the unshrunk 600x375 picture spans [20, 620) x [73, 448) across the 592-DIP stage width.
	check(image.Pt(20, 73), image.Pt(32, 85))
}

func TestNarrowViewportToolbarWithActionsAndFooterBounds(t *testing.T) {
	for _, width := range []float32{360, 390, 420} {
		t.Run(fmt.Sprintf("%.0fw", width), func(t *testing.T) {
			var state imageviewer.State
			state.Open(imageviewer.Item{
				Origin:   imageviewer.Origin{Window: "w", Source: "composer", Item: "img-1"},
				Image:    solidBitmap(1200, 800),
				Title:    "very-long-screenshot-filename-from-attachment-composer-preview.png",
				Metadata: "1200 × 800",
				Caption:  "Long attachment description that must truncate cleanly inside narrow viewport bounds.",
			})

			copied, removed := 0, 0
			h := testkit.New(t, func() {
				imageviewer.Viewer(&state, imageviewer.Options{
					Actions: func() {
						button.StyleButton(ui.Button("Copy"), button.Style{
							Variant: button.Quiet,
							Size:    button.Small,
						}).Key("copy").OnClick(func() { copied++ })
						button.StyleButton(ui.Button("Remove"), button.Style{
							Variant: button.Quiet,
							Size:    button.Small,
						}).Key("remove").OnClick(func() { removed++ })
					},
				})
			}, testkit.WithSize(width, 640), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.Advance(250 * time.Millisecond)

			const padX = float32(10)
			maxRight := width - padX + 0.5
			controls := []string{"Zoom out", "Zoom in", "Fit to window", "Actual size", "Copy", "Remove", "Close image viewer"}
			boxes := make(map[string]ui.Rect, len(controls))
			for _, label := range controls {
				box, ok := h.Find(label)
				if !ok {
					t.Fatalf("toolbar control %q missing at width=%.0f", label, width)
				}
				if box.X < padX-0.5 || box.X+box.W > maxRight {
					t.Fatalf("toolbar control %q out of viewport bounds at width=%.0f: box=%+v (allowed [%.1f, %.1f])",
						label, width, box, padX, maxRight)
				}
				boxes[label] = box
			}
			for i := 0; i < len(controls); i++ {
				for j := i + 1; j < len(controls); j++ {
					a, b := boxes[controls[i]], boxes[controls[j]]
					if rectsOverlap(a, b) {
						t.Fatalf("toolbar controls %q and %q overlap at width=%.0f: a=%+v b=%+v",
							controls[i], controls[j], width, a, b)
					}
				}
			}

			// Footer metadata and title must stay inside the viewport margins too.
			metaBox, ok := h.Find("1200 × 800")
			if !ok {
				t.Fatalf("footer metadata missing at width=%.0f", width)
			}
			if metaBox.X < padX-0.5 || metaBox.X+metaBox.W > maxRight {
				t.Fatalf("footer metadata escaped narrow viewport %.0f: box=%+v", width, metaBox)
			}

			// Caller actions and Fit/1:1 presets remain interactive via pointer.
			if err := h.Click("Actual size"); err != nil {
				t.Fatal(err)
			}
			if state.IsFitted() {
				t.Fatalf("Actual size (1:1) button did not zoom to 1:1 at width=%.0f", width)
			}
			if err := h.Click("Fit to window"); err != nil {
				t.Fatal(err)
			}
			if !state.IsFitted() {
				t.Fatalf("Fit to window button did not reset viewport at width=%.0f", width)
			}
			if err := h.Click("Copy"); err != nil {
				t.Fatal(err)
			}
			if err := h.Click("Remove"); err != nil {
				t.Fatal(err)
			}
			if copied != 1 || removed != 1 {
				t.Fatalf("caller actions did not fire: copied=%d removed=%d", copied, removed)
			}
		})
	}
}

func TestNarrowViewportWideCallerActionsDoNotOverlapClose(t *testing.T) {
	for _, width := range []float32{360, 480} {
		t.Run(fmt.Sprintf("%.0fw", width), func(t *testing.T) {
			var state imageviewer.State
			state.Open(imageviewer.Item{
				Origin: imageviewer.Origin{Window: "w", Source: "wide-actions", Item: "img-1"},
				Image:  solidBitmap(1200, 800),
				Title:  "Wide actions specimen",
			})
			actionA, actionB := 0, 0
			h := testkit.New(t, func() {
				imageviewer.Viewer(&state, imageviewer.Options{
					Actions: func() {
						button.StyleButton(ui.Button("Download Full"), button.Style{
							Variant: button.Quiet,
							Size:    button.Small,
						}).Key("act-a").Style(s.Width(144), s.NoShrink(true)).OnClick(func() { actionA++ })
						button.StyleButton(ui.Button("Copy Markdown"), button.Style{
							Variant: button.Quiet,
							Size:    button.Small,
						}).Key("act-b").Style(s.Width(144), s.NoShrink(true)).OnClick(func() { actionB++ })
					},
				})
			}, testkit.WithSize(width, 640), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.Advance(250 * time.Millisecond)

			const padX = float32(10)
			maxRight := width - padX + 0.5
			labels := []string{"Zoom out", "Zoom in", "Fit to window", "Actual size", "Download Full", "Copy Markdown", "Close image viewer"}
			boxes := make(map[string]ui.Rect, len(labels))
			for _, label := range labels {
				box, ok := h.Find(label)
				if !ok {
					t.Fatalf("width=%.0f: missing control %q", width, label)
				}
				if box.X < padX-0.5 || box.X+box.W > maxRight || box.W <= 0 || box.H <= 0 {
					t.Fatalf("width=%.0f: control %q out of bounds: box=%+v", width, label, box)
				}
				boxes[label] = box
			}
			for i := 0; i < len(labels); i++ {
				for j := i + 1; j < len(labels); j++ {
					if rectsOverlap(boxes[labels[i]], boxes[labels[j]]) {
						t.Fatalf("width=%.0f: controls %q (%+v) and %q (%+v) overlap",
							width, labels[i], boxes[labels[i]], labels[j], boxes[labels[j]])
					}
				}
			}
			if h.FrameRequested() {
				t.Fatalf("width=%.0f: stacked toolbar did not settle", width)
			}
			if err := h.Click("Download Full"); err != nil {
				t.Fatal(err)
			}
			if err := h.Click("Copy Markdown"); err != nil {
				t.Fatal(err)
			}
			if actionA != 1 || actionB != 1 {
				t.Fatalf("width=%.0f: wide actions did not fire: a=%d b=%d", width, actionA, actionB)
			}
			if err := h.Click("Close image viewer"); err != nil {
				t.Fatal(err)
			}
			h.Advance(250 * time.Millisecond)
			if state.IsOpen() {
				t.Fatalf("width=%.0f: Close button did not dismiss viewer", width)
			}
		})
	}
}

func rectsOverlap(a, b ui.Rect) bool {
	return a.X < b.X+b.W-0.5 && a.X+a.W > b.X+0.5 && a.Y < b.Y+b.H-0.5 && a.Y+a.H > b.Y+0.5
}

func TestTransparentImageCanvasMatte(t *testing.T) {
	transparent := image.NewRGBA(image.Rect(0, 0, 240, 160)) // All pixels alpha=0.
	bmp := ui.NewBitmap(transparent)
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			var state imageviewer.State
			state.Open(imageviewer.Item{Image: bmp})
			window := theme.NewAppearance(theme.AppearanceOptions{Mode: mode}).Theme
			h := testkit.New(t, func() {
				ui.Current().SetTheme(window)
				ui.Box().Style(s.Size(s.Fill), s.Background(window.Background))
				imageviewer.Viewer(&state, imageviewer.Options{})
			}, testkit.WithSize(640, 480), testkit.WithoutTheme(), testkit.WithPreferences(ui.Preferences{ReduceMotion: true}))
			h.Advance(250 * time.Millisecond)

			pixels := h.Image()
			scrimPx := pixels.RGBAAt(40, 240)
			if mode == theme.AppearanceBlack && (scrimPx.R != 0 || scrimPx.G != 0 || scrimPx.B != 0) {
				t.Errorf("scrim lifts the OLED canvas to %v", scrimPx)
			}
			// Stage center: x=320, y=64+(480-64-24)/2 = 260.
			centerPx := pixels.RGBAAt(320, 260)
			if mode == theme.AppearanceBlack {
				if centerPx != scrimPx {
					t.Errorf("OLED matte lifts the black canvas: scrim=%v center=%v", scrimPx, centerPx)
				}
				// The 1-DIP border frames the 240x160 image [200..440) externally at x=199.
				if edge := pixels.RGBAAt(199, 260); edge == scrimPx {
					t.Error("OLED matte perimeter disappeared against the scrim")
				}
			} else if centerPx == scrimPx {
				t.Fatalf("transparent PNG showed raw scrim with no canvas matte: scrim=%v center=%v", scrimPx, centerPx)
			}
			// Matte should remain a quiet neutral tone (not high-saturation color).
			diffRG := int(centerPx.R) - int(centerPx.G)
			if diffRG < 0 {
				diffRG = -diffRG
			}
			if diffRG > 12 {
				t.Fatalf("canvas matte is not neutral: %v", centerPx)
			}
		})
	}
}

func TestInitiallyHiddenRouteWaitsForLayoutBeforeMountingDialog(t *testing.T) {
	var state imageviewer.State
	state.Open(imageviewer.Item{Title: "Photo", Image: solidBitmap(48, 48)})
	hidden := ui.NewSignal(true)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill)).Hidden(hidden).Children(func() {
			imageviewer.Viewer(&state, imageviewer.Options{})
		})
	}, testkit.WithSize(560, 450))
	if _, ok := h.AccessByRole(ui.RoleDialog, "Photo"); ok {
		t.Fatal("modal was exposed before the hidden owner became visible")
	}
	h.SettleFrames(2)
	testkit.AssertZeroIdleRepaints(t, h, 10)
	hidden.Set(false)
	h.Frame()
	if _, ok := h.AccessByRole(ui.RoleDialog, "Photo"); !ok {
		t.Fatal("first visible layout did not present the requested image")
	}
}

func TestRetainedRouteSuspendsViewerAndRestoresSameRequest(t *testing.T) {
	var state imageviewer.State
	var req imageviewer.Request
	item := imageviewer.Item{Title: "Image", Image: solidBitmap(1, 1)}
	hidden := ui.NewSignal(false)
	visits := 0
	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill)).Children(func() {
			theme.WithReducedMotion(ui.NewSignal(true), func() {
				imageviewer.Thumbnail(&state, item, imageviewer.ThumbnailOptions{
					Label: prop.Str("Show image"), Width: 96, Height: 80,
					OnOpen: func(r imageviewer.Request) { req = r },
				})
			})
			ui.Column().Style(s.Grow(1)).Hidden(hidden).Children(func() {
				imageviewer.Viewer(&state, imageviewer.Options{})
			})
			ui.Button("Other route").OnClick(func() { visits++ })
		})
	}, testkit.WithSize(640, 480))
	r, ok := h.Find("Show image")
	if !ok {
		t.Fatal("missing thumbnail")
	}
	x, y := int(r.X+r.W/2), int(r.Y+r.H/2)
	thumbnailPixel := h.Image().RGBAAt(x, y)
	if err := h.Click("Show image"); err != nil {
		t.Fatal(err)
	}
	if _, ok := h.AccessByRole(ui.RoleDialog, "Image"); !ok {
		t.Fatal("missing open image")
	}
	hidden.Set(true)
	h.Frame()
	if _, ok := h.AccessByRole(ui.RoleDialog, "Image"); ok {
		t.Fatal("hidden route retained its modal")
	}
	h.Frame()
	if got := h.Image().RGBAAt(x, y); got != thumbnailPixel {
		t.Fatalf("suspended viewer obscured the visible thumbnail: %v, want %v", got, thumbnailPixel)
	}
	if err := h.Click("Other route"); err != nil || visits != 1 {
		t.Fatalf("active route click: %v, calls %d", err, visits)
	}
	if !state.Apply(req, imageviewer.Item{Title: "Full resolution", Image: solidBitmap(80, 80)}) {
		t.Fatal("suspending the surface invalidated the host request")
	}
	hidden.Set(false)
	h.Frame()
	h.Frame()
	if _, ok := h.AccessByRole(ui.RoleDialog, "Full resolution"); !ok || h.FrameRequested() {
		t.Fatalf("returning to the image: dialog visible %t, animation pending %t", ok, h.FrameRequested())
	}
}

func TestUnmountViewerDropsPaintedFlightAndModal(t *testing.T) {
	var state imageviewer.State
	state.Open(imageviewer.Item{Image: solidBitmap(28, 20), Title: "Photo"})
	mounted := ui.NewSignal(true)
	canvas := s.Hex("#ccddee")
	h := testkit.New(t, func() {
		ui.Box().Style(s.Size(s.Fill), s.Background(canvas))
		ui.Show(mounted, func() {
			imageviewer.Viewer(&state, imageviewer.Options{})
		})
	}, testkit.WithSize(400, 300))
	h.Advance(time.Second)
	r, g, b, a := h.Image().At(4, 4).RGBA()
	if r>>8 == uint32(canvas.R) && g>>8 == uint32(canvas.G) && b>>8 == uint32(canvas.B) && a>>8 == uint32(canvas.A) {
		t.Fatal("viewer scrim did not paint")
	}
	mounted.Set(false)
	h.Frame()
	img := h.Image()
	outside := img.RGBAAt(4, 4)
	if outside.R != canvas.R || outside.G != canvas.G || outside.B != canvas.B || outside.A != canvas.A || img.RGBAAt(200, 150) != outside {
		t.Fatal("unmounted viewer kept its scrim or image flight painted")
	}
	if _, ok := h.AccessByRole(ui.RoleDialog, "Photo"); ok {
		t.Fatal("unmounted viewer retained its dialog")
	}
}

func TestViewerReducedMotionIsInstant(t *testing.T) {
	for _, cause := range []string{"option", "system", "disabled", "window"} {
		t.Run(cause, func(t *testing.T) {
			var state imageviewer.State
			disabled := ui.NewSignal(false)
			opts := []testkit.Option{
				testkit.WithSize(640, 480),
				testkit.WithPreferences(ui.Preferences{ReduceMotion: cause == "system"}),
			}
			if cause == "option" {
				opts = append(opts, testkit.WithReduceMotion(true))
			}
			h := testkit.New(t, func() {
				ui.Box().Style(s.Size(s.Fill)).Disabled(disabled).Children(func() {
					imageviewer.Viewer(&state, imageviewer.Options{})
				})
			}, opts...)
			state.Open(imageviewer.Item{Image: solidBitmap(1000, 700)})
			h.Frame()
			if cause == "disabled" || cause == "window" {
				h.Advance(time.Second)
				state.ZoomIn()
				h.Frame()
				if !h.FrameRequested() {
					t.Fatal("zoom did not start")
				}
				if cause == "disabled" {
					disabled.Set(true)
					h.Frame()
					h.Frame()
				}
				if cause == "window" {
					h.SetWindowHidden(true)
					h.Frame()
				}
			}
			if !state.IsOpen() || h.FrameRequested() {
				t.Fatal("viewer retained motion while open")
			}
			if cause == "disabled" {
				disabled.Set(false)
				h.Frame()
				h.Frame()
				if h.FrameRequested() {
					t.Fatal("enabling the owner resumed obsolete zoom")
				}
				return
			}
			state.Dismiss()
			h.Frame()
			if cause == "window" {
				h.SetWindowHidden(false)
				h.Frame()
			}
			if state.IsOpen() || h.FrameRequested() {
				t.Fatal("viewer retained a timed reduced-motion exit")
			}
		})
	}
}

func TestThumbnailNonFiniteDimensionsUseDefaults(t *testing.T) {
	value := ui.NewSignal[float32](0)
	h := testkit.New(t, func() {
		ui.DynamicOn(value.Get, func(v float32) {
			imageviewer.Thumbnail(new(imageviewer.State), imageviewer.Item{}, imageviewer.ThumbnailOptions{
				Label: prop.Str("Inspect"), Width: v, Height: v, Radius: v,
			})
		})
	}, testkit.WithSize(480, 320))
	for _, invalid := range []float64{math.NaN(), math.Inf(1), math.Inf(-1)} {
		value.Set(float32(invalid))
		h.Frame()
		got, ok := h.Find("Inspect")
		if !ok || got.W != 240 || got.H != 156 {
			t.Fatalf("invalid dimensions %v: %+v", invalid, got)
		}
	}
}

func TestDismissPreservesReentrantOpening(t *testing.T) {
	var state imageviewer.State
	var trigger imageviewer.Trigger
	var next imageviewer.Request
	second := imageviewer.Item{Origin: imageviewer.Origin{Item: "second"}, Image: solidBitmap(72, 48)}
	h := testkit.New(t, func() {
		trigger.Bind(ui.Button("Open").OnFocus(func(on bool) {
			if on && state.IsOpen() {
				next = state.Open(second)
			}
		}))
		imageviewer.Viewer(&state, imageviewer.Options{})
	}, testkit.WithSize(800, 600), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	state.Open(imageviewer.Item{Origin: imageviewer.Origin{Item: "first"}, Trigger: &trigger, Image: solidBitmap(80, 60)})
	h.SettleFrames(3)
	h.MustClick("Close image viewer")
	h.SettleFrames(3)
	if next.Generation == 0 || !state.Apply(next, second) {
		t.Fatalf("replacement %v lost, current=%v", next, state.Request())
	}
}
