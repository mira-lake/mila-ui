package imageviewer_test

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/imageviewer"
	"github.com/mira-lake/mila-ui/ui/theme"
)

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
				backdrop := ui.Hex("#c0c0c0")
				var state imageviewer.State
				state.Open(imageviewer.Item{Image: solidBitmap(80, 60)})
				tt := ui.NewTester(func(c *ui.Context) {
					theme.Adopt(c, app)
					ui.Box(c).Fill().Background(backdrop)
					imageviewer.Viewer(c, &state, imageviewer.Options{ReduceMotion: true})
				}, 480, 320)
				tt.Advance(time.Second)
				img := tt.Image()
				// The transparent center of the fitted image exposes the matte.
				if got, want := img.RGBAAt(240, 180), tok.Surface.Base; got.R != want.R || got.G != want.G || got.B != want.B || got.A != 255 {
					t.Errorf("media matte = %v, want %v", got, want)
				}
				if highContrast {
					if got, want := img.RGBAAt(200, 180), opaquePixel(tok.Border.Control); got != want {
						t.Errorf("high-contrast matte edge = %v, want %v", got, want)
					}
				}
				scrim := img.RGBAAt(4, 4)
				want := tok.Surface.Scrim.Over(backdrop)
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

	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		imageviewer.Viewer(c, &state, imageviewer.Options{ReduceMotion: true})
	}, 1000, 720)
	tt.Advance(400 * time.Millisecond)

	// Zoom in manually before the async full-resolution image arrives.
	state.ActualSize()
	tt.Frame()
	state.ZoomIn()
	tt.Frame()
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
	tt.Frame()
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

	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Row(c).Gap(16).Padding(24).Children(func() {
			c.Key("first")
			imageviewer.Thumbnail(c, &state, itemA, imageviewer.ThumbnailOptions{
				OnOpen: func(r imageviewer.Request) { opened = append(opened, r) },
			})
			c.Key("second")
			imageviewer.Thumbnail(c, &state, itemB, imageviewer.ThumbnailOptions{})
		})
		imageviewer.Viewer(c, &state, imageviewer.Options{
			ReduceMotion: true,
			Actions: func() {
				c.Key("download")
				button.StyleButton(c, ui.Button(c, "Save"), button.Style{Variant: button.Quiet, Size: button.Small}).
					OnClick(func() { downloads++ })
			},
		})
	}, 1080, 760)
	tt.SetLocale("en")

	// Focus second thumbnail via keyboard Tab twice and open it with Enter.
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Inspect image: Latency Profile") {
		t.Fatal("expected second thumbnail focused before opening")
	}
	tt.Key(0, ui.KeyEnter)
	tt.Advance(250 * time.Millisecond)
	if !state.IsOpen() || state.Current().Origin != itemB.Origin {
		t.Fatalf("expected second item open, got %+v", state.Current())
	}
	if !tt.Focused("Close image viewer") {
		t.Fatal("expected modal AutoFocus on close button")
	}

	// Escape dismisses and returns focus to the second thumbnail (not the first).
	tt.Key(0, ui.KeyEscape)
	tt.Advance(250 * time.Millisecond)
	if state.IsOpen() {
		t.Fatal("Escape did not dismiss viewer")
	}
	if !tt.Focused("Inspect image: Latency Profile") {
		t.Fatal("Escape did not restore focus to activating second thumbnail")
	}

	// Open first thumbnail via click, invoke caller toolbar action, then test drag vs backdrop dismissal.
	if err := tt.Click("Inspect image: Architecture Diagram"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(250 * time.Millisecond)
	if len(opened) != 1 || opened[0].Origin != itemA.Origin {
		t.Fatalf("unexpected OnOpen receipts: %+v", opened)
	}
	if err := tt.Click("Save"); err != nil {
		t.Fatal(err)
	}
	if downloads != 1 {
		t.Fatalf("caller action count=%d, want 1", downloads)
	}

	// Clicking on the centered image itself must not dismiss.
	tt.ClickAt(540, 380)
	tt.Advance(50 * time.Millisecond)
	if !state.IsOpen() {
		t.Fatal("clicking the stage image dismissed viewer")
	}

	// Dragging from empty space (or across margins) must not dismiss on release.
	tt.Press(24, 380)
	tt.Move(60, 410)
	tt.Release(60, 410)
	if !state.IsOpen() {
		t.Fatal("pointer drag release misfired as backdrop dismissal")
	}

	// A clean tap on empty backdrop margin dismisses cleanly.
	tt.ClickAt(12, 380)
	tt.Advance(250 * time.Millisecond)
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
			var replacementTrigger ui.Handle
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
			hide, disable := false, false
			tt := ui.NewTester(func(c *ui.Context) {
				imageviewer.Viewer(c, &state, imageviewer.Options{ReduceMotion: true})
				ui.Row(c).Gap(16).Padding(24).Children(func() {
					c.Key("first")
					imageviewer.Thumbnail(c, &state, first, imageviewer.ThumbnailOptions{})
					if !hide {
						c.Key("second")
						imageviewer.Thumbnail(c, &state, replacement, imageviewer.ThumbnailOptions{Disabled: disable})
					}
				})
			}, 800, 600)
			tt.SetLocale("en")
			if err := tt.Click("Inspect image: First image"); err != nil {
				t.Fatal(err)
			}

			state.Open(replacement)
			hide, disable = tc.hide, tc.disable
			tt.Frame()
			tt.Advance(250 * time.Millisecond)
			switch tc.method {
			case "escape":
				tt.Key(0, ui.KeyEscape)
			case "close":
				if err := tt.Click("Close image viewer"); err != nil {
					t.Fatal(err)
				}
			case "backdrop":
				tt.ClickAt(12, 320)
			}
			tt.Advance(250 * time.Millisecond)
			hide, disable = false, false
			tt.Frame()
			wantFocus := "Inspect image: Replacement image"
			if tc.hide || tc.disable {
				wantFocus = "Inspect image: First image"
			}
			if state.IsOpen() || !tt.Focused(wantFocus) {
				t.Fatalf("after dismissal: open=%v, want closed and focus on %q", state.IsOpen(), wantFocus)
			}
			if tt.FramePending() {
				t.Fatal("dismissed viewer did not settle")
			}
		})
	}
}

func TestStageDismissalAfterCanceledPressAndRemount(t *testing.T) {
	var state imageviewer.State
	state.Open(imageviewer.Item{Image: solidBitmap(64, 64)})
	mounted := true
	tt := ui.NewTester(func(c *ui.Context) {
		if mounted {
			imageviewer.Viewer(c, &state, imageviewer.Options{ReduceMotion: true})
		}
	}, 800, 600)
	tt.Advance(250 * time.Millisecond)

	tt.Press(12, 320)
	tt.Release(400, 320)
	if !state.IsOpen() {
		t.Fatal("release far from the press was treated as a backdrop tap")
	}
	tt.Press(12, 320)
	tt.CancelPress()
	if !state.IsOpen() {
		t.Fatal("canceled press dismissed viewer")
	}
	tt.Press(12, 320)
	mounted = false
	tt.Frame()
	mounted = true
	tt.Frame()
	tt.Release(12, 320)
	if !state.IsOpen() {
		t.Fatal("press from the previous mount dismissed viewer")
	}
	tt.ClickAt(12, 320)
	tt.Advance(250 * time.Millisecond)
	if state.IsOpen() || tt.FramePending() {
		t.Fatal("fresh backdrop tap after remount did not close and settle viewer")
	}
}

func TestActualSizeAtFullFitSurvivesResize(t *testing.T) {
	for _, input := range []string{"pointer", "keyboard"} {
		t.Run(input, func(t *testing.T) {
			var state imageviewer.State
			state.Open(imageviewer.Item{Image: solidBitmap(600, 320), Title: "Diagram"})
			tt := ui.NewTester(func(c *ui.Context) {
				imageviewer.Viewer(c, &state, imageviewer.Options{ReduceMotion: true})
			}, 900, 700)
			tt.SetLocale("en")
			tt.Advance(250 * time.Millisecond)
			if !state.IsFitted() || state.EffectiveScale() != 1 {
				t.Fatal("expected the diagram to open at 100% fit")
			}

			if input == "pointer" {
				if err := tt.Click("Actual size"); err != nil {
					t.Fatal(err)
				}
			} else {
				tt.Key(0, ui.Key1)
			}
			tt.SetSize(390, 560)
			if state.IsFitted() || state.EffectiveScale() != 1 {
				t.Fatalf("after choosing 1:1 and resizing: fitted=%v scale=%v", state.IsFitted(), state.EffectiveScale())
			}
			if err := tt.Click("Fit to window"); err != nil {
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
	tt := ui.NewTester(func(c *ui.Context) {
		imageviewer.Viewer(c, &state, imageviewer.Options{ReduceMotion: true})
	}, 900, 700)
	tt.SetLocale("en")
	tt.Advance(250 * time.Millisecond)
	tt.Pinch(450, 350, 0.998)
	if scale := state.EffectiveScale(); scale >= 1 || scale <= 0.995 {
		t.Fatalf("expected a scale that rounds to 100%%, got %v", scale)
	}
	if err := tt.Click("Actual size"); err != nil {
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
		for _, width := range []int{390, 1280} {
			t.Run(fmt.Sprintf("%dw-%s", width, tc.name), func(t *testing.T) {
				var state imageviewer.State
				state.Open(imageviewer.Item{
					Origin:   imageviewer.Origin{Window: "w", Source: tc.name, Item: "0"},
					Image:    bitmap,
					Title:    tc.name,
					Metadata: fmt.Sprintf("%d × %d", tc.iw, tc.ih),
				})
				tt := ui.NewTester(func(c *ui.Context) {
					c.SetTheme(theme.Theme(width == 1280))
					imageviewer.Viewer(c, &state, imageviewer.Options{ReduceMotion: true})
				}, width, 760)
				tt.SetScale(0.5)
				tt.SetLocale("en")
				tt.Advance(250 * time.Millisecond)

				fitScale := state.EffectiveScale()
				if tc.small {
					if math.Abs(float64(fitScale-1)) > 1e-4 {
						t.Fatalf("small asset upscaled on initial fit: got %v, want 1", fitScale)
					}
				} else if fitScale >= 1 || fitScale <= 0 {
					t.Fatalf("oversized asset did not shrink to fit stage: got %v", fitScale)
				}

				// Toolbar Zoom in / Zoom out / 1:1 / Fit.
				if err := tt.Click("Zoom in"); err != nil {
					t.Fatal(err)
				}
				zoomedScale := state.EffectiveScale()
				if zoomedScale <= fitScale {
					t.Fatalf("Zoom in did not increase scale: fit=%v after=%v", fitScale, zoomedScale)
				}

				// Keyboard =, -, 1, 0 shortcuts.
				tt.Key(0, ui.KeyEqual)
				if state.EffectiveScale() <= zoomedScale {
					t.Fatalf("KeyEqual did not zoom in further: %v", state.EffectiveScale())
				}
				tt.Key(0, ui.Key1)
				if math.Abs(float64(state.EffectiveScale()-1)) > 1e-3 {
					t.Fatalf("Key1 did not set 1:1 actual size: got %v", state.EffectiveScale())
				}

				// Zoom deep enough to guarantee overflow in both viewport widths, then drag pan.
				for range 4 {
					tt.Key(0, ui.KeyEqual)
				}
				deepScale := state.EffectiveScale()
				if float32(tc.iw)*deepScale > float32(width) || float32(tc.ih)*deepScale > 700 {
					cx, cy := float32(width)*0.5, float32(380)
					tt.Press(cx, cy)
					tt.Move(cx-90, cy-110)
					tt.Release(cx-90, cy-110)
					px, py := state.Pan()
					if px == 0 && py == 0 {
						t.Fatalf("pointer drag while overflowing did not pan: scale=%v", deepScale)
					}
					// Clamp check: extreme drag cannot push pan unboundedly.
					tt.Press(cx, cy)
					tt.Move(cx+50000, cy+50000)
					tt.Release(cx+50000, cy+50000)
					clampedX, clampedY := state.Pan()
					maxBoundX := float32(tc.iw)*deepScale*0.5 + float32(width)
					maxBoundY := float32(tc.ih)*deepScale*0.5 + 760
					if math.Abs(float64(clampedX)) > float64(maxBoundX) || math.Abs(float64(clampedY)) > float64(maxBoundY) {
						t.Fatalf("pan escaped bounds: (%v, %v)", clampedX, clampedY)
					}
				}

				// Wheel zoom around off-center point and Reset back to Fit.
				beforeWheel := state.EffectiveScale()
				tt.Wheel(float32(width)*0.35, 300, 0, -120)
				if state.EffectiveScale() < beforeWheel && beforeWheel < 8 {
					t.Fatalf("upward wheel unexpectedly zoomed out: before=%v after=%v", beforeWheel, state.EffectiveScale())
				}

				if err := tt.Click("Fit to window"); err != nil {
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
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		imageviewer.Viewer(c, &state, imageviewer.Options{ReduceMotion: true})
	}, 1000, 720)
	tt.Advance(250 * time.Millisecond)
	if fit := state.EffectiveScale(); fit >= 0.5 {
		t.Fatalf("large image fit scale=%v, want below 0.5", fit)
	}

	state.Open(imageviewer.Item{
		Origin: imageviewer.Origin{Window: "w", Source: "s", Item: "small"},
		Image:  solidBitmap(64, 64),
	})
	state.ZoomOut()
	tt.Frame()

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
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		imageviewer.Viewer(c, &state, imageviewer.Options{ReduceMotion: true})
	}, 1000, 720)
	tt.Advance(250 * time.Millisecond)
	state.ActualSize()
	tt.Frame()

	tt.Press(500, 360)
	tt.Move(560, 400)
	if x, y := state.Pan(); x == 0 && y == 0 {
		t.Fatal("expected initial drag to pan")
	}

	state.Open(imageviewer.Item{
		Origin: imageviewer.Origin{Window: "w", Source: "s", Item: "replacement"},
		Image:  solidBitmap(2400, 1200),
	})
	tt.Frame()
	state.ActualSize()
	tt.Frame()
	tt.Move(680, 500)
	if x, y := state.Pan(); x != 0 || y != 0 {
		t.Fatalf("replacement inherited previous drag: pan=(%v,%v)", x, y)
	}
	tt.Release(680, 500)
}

func TestDoubleClickPointZoomToggle(t *testing.T) {
	var state imageviewer.State
	state.Open(imageviewer.Item{
		Origin: imageviewer.Origin{Window: "w", Source: "dbl", Item: "0"},
		Image:  solidBitmap(1800, 1200),
		Title:  "Double Click Specimen",
	})
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		imageviewer.Viewer(c, &state, imageviewer.Options{ReduceMotion: true})
	}, 1000, 720)
	tt.Advance(250 * time.Millisecond)

	fit := state.EffectiveScale()
	// Double-click off-center on the fitted image: zooms in and shifts pan toward pointer.
	px, py := float32(620), float32(430)
	tt.ClickAt(px, py)
	tt.Advance(40 * time.Millisecond)
	tt.ClickAt(px, py)
	if state.EffectiveScale() <= fit {
		t.Fatalf("double-click did not zoom in: fit=%v got=%v", fit, state.EffectiveScale())
	}
	panX, panY := state.Pan()
	if panX >= 0 || panY >= 0 {
		t.Fatalf("off-center right/bottom double-click should pan negative to keep target under cursor, got (%v, %v)", panX, panY)
	}

	// Wait past double-click window, then double-click again to reset back to Fit.
	tt.Advance(700 * time.Millisecond)
	tt.ClickAt(500, 360)
	tt.Advance(40 * time.Millisecond)
	tt.ClickAt(500, 360)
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
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		imageviewer.Viewer(c, &state, imageviewer.Options{})
	}, 1440, 1000)
	tt.SetScale(0.5)
	tt.Advance(time.Second)

	state.ZoomIn()
	tt.Frame()
	tt.Advance(200 * time.Millisecond)
	if tt.FramePending() {
		t.Fatal("zoom retained a spring tail after its visible transition")
	}
}

func TestFiniteMotionReduceMotionAndDisappearingTrigger(t *testing.T) {
	picA := solidBitmap(1280, 800)
	picB := solidBitmap(1280, 800)

	t.Run("normal-motion-settles-and-handles-missing-trigger", func(t *testing.T) {
		var state imageviewer.State
		showTriggers := true
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(true))
			if showTriggers {
				ui.Row(c).Gap(16).Padding(32).Children(func() {
					c.Key("a")
					imageviewer.Thumbnail(c, &state, imageviewer.Item{
						Origin: imageviewer.Origin{Window: "w", Source: "s", Item: "a"},
						Image:  picA,
						Title:  "Slot A",
					}, imageviewer.ThumbnailOptions{})
					c.Key("b")
					imageviewer.Thumbnail(c, &state, imageviewer.Item{
						Origin: imageviewer.Origin{Window: "w", Source: "s", Item: "b"},
						Image:  picB,
						Title:  "Slot B",
					}, imageviewer.ThumbnailOptions{})
				})
			}
			imageviewer.Viewer(c, &state, imageviewer.Options{})
		}, 1024, 720)
		tt.SetLocale("en")

		if tt.FramePending() {
			t.Fatal("idle closed viewer should not request frames")
		}

		// Open Slot A and verify finite open flight settles to zero pending frames.
		if err := tt.Click("Inspect image: Slot A"); err != nil {
			t.Fatal(err)
		}
		tt.Advance(80 * time.Millisecond)
		// Rapidly switch to Slot B mid-flight without closing first.
		state.Open(imageviewer.Item{
			Origin: imageviewer.Origin{Window: "w", Source: "s", Item: "b"},
			Image:  picB,
			Title:  "Slot B",
		})
		tt.Frame()
		if state.Current().Title != "Slot B" {
			t.Fatalf("mid-flight switch cross-wired item: %+v", state.Current())
		}
		tt.Advance(1200 * time.Millisecond)
		if tt.FramePending() {
			t.Fatal("settled open viewer still requests animation frames")
		}

		state.ZoomIn()
		tt.Frame()
		tt.Advance(200 * time.Millisecond)

		// Unmount triggers while the transformed image is zoomed, then dismiss safely.
		showTriggers = false
		tt.Frame()
		tt.Key(0, ui.KeyEscape)
		tt.Advance(800 * time.Millisecond)
		if state.IsOpen() {
			t.Fatal("viewer remained open after Escape")
		}
		if tt.FramePending() {
			t.Fatal("closed viewer still requests frames after exit transition")
		}
	})

	t.Run("system-reduce-motion", func(t *testing.T) {
		var state imageviewer.State
		tt := ui.NewTesterWith(func(c *ui.Context) {
			c.SetTheme(theme.Theme(false))
			imageviewer.Thumbnail(c, &state, imageviewer.Item{
				Origin: imageviewer.Origin{Window: "w", Source: "s", Item: "rm"},
				Image:  picA,
				Title:  "Calm Diagram",
			}, imageviewer.ThumbnailOptions{})
			imageviewer.Viewer(c, &state, imageviewer.Options{})
		}, 960, 680, ui.TesterOptions{
			Preferences: ui.Preferences{ReduceMotion: true},
		})
		tt.SetLocale("en")

		if err := tt.Click("Inspect image: Calm Diagram"); err != nil {
			t.Fatal(err)
		}
		tt.Advance(500 * time.Millisecond)
		if tt.FramePending() {
			t.Fatal("reduced-motion open did not settle")
		}
		tt.Key(0, ui.KeyEscape)
		tt.Advance(500 * time.Millisecond)
		if state.IsOpen() || tt.FramePending() {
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
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		imageviewer.Viewer(c, &state, imageviewer.Options{})
	}, 640, 480)
	tt.Advance(time.Second)
	check := func(corner, inside image.Point) {
		t.Helper()
		pixels := tt.Image()
		if got := pixels.RGBAAt(corner.X, corner.Y); got.R > 100 {
			t.Errorf("square image corner at %v: %v", corner, got)
		}
		if got := pixels.RGBAAt(inside.X, inside.Y); got.R < 240 || got.G > 20 {
			t.Errorf("missing image interior at %v: %v", inside, got)
		}
	}
	check(image.Pt(121, 136), image.Pt(132, 147))
	state.ZoomIn()
	tt.Frame()
	tt.Advance(200 * time.Millisecond)
	// At 150%, the 600-DIP picture crosses the 592-DIP stage width.
	check(image.Pt(22, 74), image.Pt(32, 85))
}

func TestNarrowViewportToolbarWithActionsAndFooterBounds(t *testing.T) {
	for _, width := range []int{360, 390, 420} {
		t.Run(fmt.Sprintf("%dw", width), func(t *testing.T) {
			var state imageviewer.State
			state.Open(imageviewer.Item{
				Origin:   imageviewer.Origin{Window: "w", Source: "composer", Item: "img-1"},
				Image:    solidBitmap(1200, 800),
				Title:    "very-long-screenshot-filename-from-attachment-composer-preview.png",
				Metadata: "1200 × 800",
				Caption:  "Long attachment description that must truncate cleanly inside narrow viewport bounds.",
			})

			copied, removed := 0, 0
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(false))
				imageviewer.Viewer(c, &state, imageviewer.Options{
					ReduceMotion: true,
					Actions: func() {
						c.Key("copy")
						button.StyleButton(c, ui.Button(c, "Copy"), button.Style{
							Variant: button.Quiet,
							Size:    button.Small,
						}).OnClick(func() { copied++ })
						c.Key("remove")
						button.StyleButton(c, ui.Button(c, "Remove"), button.Style{
							Variant: button.Quiet,
							Size:    button.Small,
						}).OnClick(func() { removed++ })
					},
				})
			}, width, 640)
			tt.SetLocale("en")
			tt.Advance(250 * time.Millisecond)

			const padX = float32(10)
			maxRight := float32(width) - padX + 0.5
			controls := []string{"Zoom out", "Zoom in", "Fit to window", "Actual size", "Copy", "Remove", "Close image viewer"}
			boxes := make(map[string]ui.Rect, len(controls))
			for _, label := range controls {
				box, ok := tt.Find(label)
				if !ok {
					t.Fatalf("toolbar control %q missing at width=%d", label, width)
				}
				if box.X < padX-0.5 || box.X+box.W > maxRight {
					t.Fatalf("toolbar control %q out of viewport bounds at width=%d: box=%+v (allowed [%.1f, %.1f])",
						label, width, box, padX, maxRight)
				}
				boxes[label] = box
			}
			for i := 0; i < len(controls); i++ {
				for j := i + 1; j < len(controls); j++ {
					a, b := boxes[controls[i]], boxes[controls[j]]
					if rectsOverlap(a, b) {
						t.Fatalf("toolbar controls %q and %q overlap at width=%d: a=%+v b=%+v",
							controls[i], controls[j], width, a, b)
					}
				}
			}

			// Footer metadata and title must stay inside the viewport margins too.
			metaBox, ok := tt.Find("1200 × 800")
			if !ok {
				t.Fatalf("footer metadata missing at width=%d", width)
			}
			if metaBox.X < padX-0.5 || metaBox.X+metaBox.W > maxRight {
				t.Fatalf("footer metadata escaped narrow viewport %d: box=%+v", width, metaBox)
			}

			// Caller actions and Fit/1:1 presets remain interactive via pointer.
			if err := tt.Click("Actual size"); err != nil {
				t.Fatal(err)
			}
			if state.IsFitted() {
				t.Fatalf("Actual size (1:1) button did not zoom to 1:1 at width=%d", width)
			}
			if err := tt.Click("Fit to window"); err != nil {
				t.Fatal(err)
			}
			if !state.IsFitted() {
				t.Fatalf("Fit to window button did not reset viewport at width=%d", width)
			}
			if err := tt.Click("Copy"); err != nil {
				t.Fatal(err)
			}
			if err := tt.Click("Remove"); err != nil {
				t.Fatal(err)
			}
			if copied != 1 || removed != 1 {
				t.Fatalf("caller actions did not fire: copied=%d removed=%d", copied, removed)
			}
		})
	}
}

func TestNarrowViewportWideCallerActionsDoNotOverlapClose(t *testing.T) {
	for _, width := range []int{360, 480} {
		t.Run(fmt.Sprintf("%dw", width), func(t *testing.T) {
			var state imageviewer.State
			state.Open(imageviewer.Item{
				Origin: imageviewer.Origin{Window: "w", Source: "wide-actions", Item: "img-1"},
				Image:  solidBitmap(1200, 800),
				Title:  "Wide actions specimen",
			})
			actionA, actionB := 0, 0
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(false))
				imageviewer.Viewer(c, &state, imageviewer.Options{
					ReduceMotion: true,
					Actions: func() {
						c.Key("act-a")
						button.StyleButton(c, ui.Button(c, "Download Full"), button.Style{
							Variant: button.Quiet,
							Size:    button.Small,
						}).Width(144).Shrink(0).OnClick(func() { actionA++ })
						c.Key("act-b")
						button.StyleButton(c, ui.Button(c, "Copy Markdown"), button.Style{
							Variant: button.Quiet,
							Size:    button.Small,
						}).Width(144).Shrink(0).OnClick(func() { actionB++ })
					},
				})
			}, width, 640)
			tt.SetLocale("en")
			tt.Advance(250 * time.Millisecond)

			const padX = float32(10)
			maxRight := float32(width) - padX + 0.5
			labels := []string{"Zoom out", "Zoom in", "Fit to window", "Actual size", "Download Full", "Copy Markdown", "Close image viewer"}
			boxes := make(map[string]ui.Rect, len(labels))
			for _, label := range labels {
				box, ok := tt.Find(label)
				if !ok {
					t.Fatalf("width=%d: missing control %q", width, label)
				}
				if box.X < padX-0.5 || box.X+box.W > maxRight || box.W <= 0 || box.H <= 0 {
					t.Fatalf("width=%d: control %q out of bounds: box=%+v", width, label, box)
				}
				boxes[label] = box
			}
			for i := 0; i < len(labels); i++ {
				for j := i + 1; j < len(labels); j++ {
					if rectsOverlap(boxes[labels[i]], boxes[labels[j]]) {
						t.Fatalf("width=%d: controls %q (%+v) and %q (%+v) overlap",
							width, labels[i], boxes[labels[i]], labels[j], boxes[labels[j]])
					}
				}
			}
			if tt.FramePending() {
				t.Fatalf("width=%d: stacked toolbar did not settle", width)
			}
			if err := tt.Click("Download Full"); err != nil {
				t.Fatal(err)
			}
			if err := tt.Click("Copy Markdown"); err != nil {
				t.Fatal(err)
			}
			if actionA != 1 || actionB != 1 {
				t.Fatalf("width=%d: wide actions did not fire: a=%d b=%d", width, actionA, actionB)
			}
			if err := tt.Click("Close image viewer"); err != nil {
				t.Fatal(err)
			}
			tt.Advance(250 * time.Millisecond)
			if state.IsOpen() {
				t.Fatalf("width=%d: Close button did not dismiss viewer", width)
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
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(window)
				ui.Box(c).Fill().Background(window.Background)
				imageviewer.Viewer(c, &state, imageviewer.Options{ReduceMotion: true})
			}, 640, 480)
			tt.Advance(250 * time.Millisecond)

			pixels := tt.Image()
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
				if edge := pixels.RGBAAt(200, 260); edge == scrimPx {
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
	hidden := true
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Hidden(hidden).Children(func() {
			panel := imageviewer.Viewer(c, &state, imageviewer.Options{})
			if hidden && panel.Valid() {
				t.Fatal("modal was constructed before the hidden owner had layout")
			}
		})
	}, 560, 450)
	hidden = false
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleDialog, "Photo"); !ok {
		t.Fatal("first visible layout did not present the requested image")
	}
}

func TestRetainedRouteSuspendsViewerAndRestoresSameRequest(t *testing.T) {
	var state imageviewer.State
	var req imageviewer.Request
	item := imageviewer.Item{Title: "Image", Image: solidBitmap(1, 1)}
	hidden := false
	visits := 0
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Children(func() {
			imageviewer.Thumbnail(c, &state, item, imageviewer.ThumbnailOptions{
				Label: "Show image", Width: 96, Height: 80, ReduceMotion: true,
				OnOpen: func(r imageviewer.Request) { req = r },
			})
			ui.Column(c).Grow(1).Hidden(hidden).Children(func() {
				imageviewer.Viewer(c, &state, imageviewer.Options{})
			})
			ui.Button(c, "Other route").OnClick(func() { visits++ })
		})
	}, 640, 480)
	r, ok := tt.Find("Show image")
	if !ok {
		t.Fatal("missing thumbnail")
	}
	x, y := int(r.X+r.W/2), int(r.Y+r.H/2)
	thumbnailPixel := tt.Image().RGBAAt(x, y)
	if err := tt.Click("Show image"); err != nil {
		t.Fatal(err)
	}
	if _, ok := tt.AccessByRole(ui.RoleDialog, "Image"); !ok {
		t.Fatal("missing open image")
	}
	hidden = true
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleDialog, "Image"); ok {
		t.Fatal("hidden route retained its modal")
	}
	if got := tt.Image().RGBAAt(x, y); got != thumbnailPixel {
		t.Fatalf("suspended viewer obscured the visible thumbnail: %v, want %v", got, thumbnailPixel)
	}
	if err := tt.Click("Other route"); err != nil || visits != 1 {
		t.Fatalf("active route click: %v, calls %d", err, visits)
	}
	if !state.Apply(req, imageviewer.Item{Title: "Full resolution", Image: solidBitmap(80, 80)}) {
		t.Fatal("suspending the surface invalidated the host request")
	}
	hidden = false
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleDialog, "Full resolution"); !ok || tt.FramePending() {
		t.Fatalf("returning to the image: dialog visible %t, animation pending %t", ok, tt.FramePending())
	}
}

func TestUnmountViewerDropsPaintedFlightAndModal(t *testing.T) {
	var state imageviewer.State
	state.Open(imageviewer.Item{Image: solidBitmap(28, 20), Title: "Photo"})
	mounted := true
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Box(c).Fill().Background(ui.Hex("#ccddee"))
		if mounted {
			imageviewer.Viewer(c, &state, imageviewer.Options{})
		}
	}, 400, 300)
	tt.Advance(time.Second)
	canvas := ui.Hex("#ccddee")
	r, g, b, a := tt.Image().At(4, 4).RGBA()
	if r>>8 == uint32(canvas.R) && g>>8 == uint32(canvas.G) && b>>8 == uint32(canvas.B) && a>>8 == uint32(canvas.A) {
		t.Fatal("viewer scrim did not paint")
	}
	mounted = false
	tt.Frame()
	img := tt.Image()
	outside := img.RGBAAt(4, 4)
	if outside.R != canvas.R || outside.G != canvas.G || outside.B != canvas.B || outside.A != canvas.A || img.RGBAAt(200, 150) != outside {
		t.Fatal("unmounted viewer kept its scrim or image flight painted")
	}
	if _, ok := tt.AccessByRole(ui.RoleDialog, "Photo"); ok {
		t.Fatal("unmounted viewer retained its dialog")
	}
}

func TestViewerReducedMotionIsInstant(t *testing.T) {
	for _, cause := range []string{"option", "system", "disabled", "window"} {
		t.Run(cause, func(t *testing.T) {
			var state imageviewer.State
			disabled := false
			tt := ui.NewTesterWith(func(c *ui.Context) {
				ui.Box(c).Fill().Disabled(disabled).Children(func() {
					imageviewer.Viewer(c, &state, imageviewer.Options{ReduceMotion: cause == "option"})
				})
			}, 640, 480, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: cause == "system"}})
			state.Open(imageviewer.Item{Image: solidBitmap(1000, 700)})
			tt.Frame()
			if cause == "disabled" || cause == "window" {
				tt.Advance(time.Second)
				state.ZoomIn()
				tt.Frame()
				if !tt.FramePending() {
					t.Fatal("zoom did not start")
				}
				disabled = cause == "disabled"
				if cause == "window" {
					tt.SetWindowHidden(true)
				}
				tt.Frame()
			}
			if !state.IsOpen() || tt.FramePending() {
				t.Fatal("viewer retained motion while open")
			}
			if disabled {
				disabled = false
				tt.Frame()
				if tt.FramePending() {
					t.Fatal("enabling the owner resumed obsolete zoom")
				}
				return
			}
			state.Close()
			tt.Frame()
			if cause == "window" {
				tt.SetWindowHidden(false)
			}
			if state.IsOpen() || tt.FramePending() {
				t.Fatal("viewer retained a timed reduced-motion exit")
			}
		})
	}
}

func TestThumbnailNonFiniteDimensionsUseDefaults(t *testing.T) {
	var value float32
	tt := ui.NewTester(func(c *ui.Context) {
		imageviewer.Thumbnail(c, new(imageviewer.State), imageviewer.Item{}, imageviewer.ThumbnailOptions{
			Label: "Inspect", Width: value, Height: value, Radius: value,
		})
	}, 480, 320)
	for _, invalid := range []float64{math.NaN(), math.Inf(1), math.Inf(-1)} {
		value = float32(invalid)
		tt.Frame()
		got, ok := tt.Find("Inspect")
		if !ok || got.W != 240 || got.H != 156 {
			t.Fatalf("invalid dimensions %v: %+v", value, got)
		}
	}
}
