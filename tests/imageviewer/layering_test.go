package imageviewer_test

import (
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
	"github.com/mira-lake/mila-ui/ui/theme"
)

func uniformBitmap(w, h int, fill color.RGBA) *ui.Bitmap {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			img.SetRGBA(x, y, fill)
		}
	}
	return ui.NewBitmap(img)
}

func assertChromeAboveImage(t *testing.T, h *testkit.Harness, mode theme.AppearanceMode, imgColor color.RGBA, checkBehind bool) {
	t.Helper()
	wantSurface := opaquePixel(theme.Resolve(mode, false).Surface.OverlayOpaque)
	if mode == theme.AppearanceBlack {
		wantSurface = color.RGBA{A: 255}
	}
	fit := h.MustAccessByRole(ui.RoleButton, "Fit to window").Bounds
	caption, img := h.MustFind("Caption visible over zoomed image"), h.Image()
	for _, p := range [][2]int{{int(fit.X + fit.W*0.5), int(fit.Y) - 2}, {int(caption.X + caption.W*0.5), int(caption.Y+caption.H) + 3}} {
		if px := img.RGBAAt(p[0], p[1]); testkit.RGBANear(px, imgColor, 20) || !testkit.RGBANear(px, wantSurface, 8) {
			t.Fatalf("%s: chrome at (%d,%d) obscured: got %v, want %v", mode, p[0], p[1], px, wantSurface)
		}
	}
	for _, name := range []string{"Fit to window", "Actual size", "Close image viewer"} {
		r := h.MustAccessByRole(ui.RoleButton, name).Bounds
		if px := img.RGBAAt(int(r.X+2), int(r.Y+2)); testkit.RGBANear(px, imgColor, 20) {
			t.Fatalf("%s: image painted over %q (%+v): got %v", mode, name, r, px)
		}
	}
	if checkBehind {
		if bx, by := int(fit.X)-160, int(fit.Y+fit.H*0.5); bx > 20 && !testkit.RGBANear(img.RGBAAt(bx, by), imgColor, 16) {
			t.Fatalf("%s: zoomed image did not reach (%d,%d): got %v", mode, bx, by, img.RGBAAt(bx, by))
		}
	}
}

func TestViewerChromeStaysAboveScrimAndZoomedImage(t *testing.T) {
	brightGreen := color.RGBA{R: 16, G: 210, B: 88, A: 255}
	large := uniformBitmap(1600, 1000, brightGreen)
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			var state imageviewer.State
			item := imageviewer.Item{Origin: imageviewer.Origin{Window: "w", Source: "layer", Item: string(mode)}, Image: large, Title: "Layered Schematic", Metadata: "1600 × 1000", Caption: "Caption visible over zoomed image"}
			pins := 0
			h := testkit.New(t, func() {
				ui.Column().Style(s.Size(s.Fill), s.Padding(24)).Children(func() {
					imageviewer.Thumbnail(&state, item, imageviewer.ThumbnailOptions{Width: 160, Height: 100}).Key("thumb")
					imageviewer.Viewer(&state, imageviewer.Options{Actions: func() {
						button.Button("Pin", button.Options{Style: button.Style{Variant: button.Quiet, Size: button.Small}}).Key("pin").OnClick(func() { pins++ })
					}})
				})
			}, testkit.WithSize(960, 640), testkit.WithMode(mode), testkit.WithPreferences(ui.Preferences{ReduceMotion: true, ReduceTransparency: true}))
			h.SetLocale("en")
			h.Frame()

			h.MustClick("Inspect image: Layered Schematic")
			h.Frame()
			assertChromeAboveImage(t, h, mode, brightGreen, false)
			h.MustClick("Actual size")
			h.Frame()
			if state.IsFitted() || math.Abs(float64(state.EffectiveScale()-1)) > 1e-3 {
				t.Fatalf("expected 1:1, got fitted=%v scale=%v", state.IsFitted(), state.EffectiveScale())
			}
			assertChromeAboveImage(t, h, mode, brightGreen, true)
			h.MustClick("Pin")
			h.MustClick("Fit to window")
			h.Frame()
			if pins != 1 || !state.IsFitted() {
				t.Fatalf("toolbar clicks failed at 1:1: pins=%d fitted=%v", pins, state.IsFitted())
			}
			h.Key(0, ui.KeyEscape)
			h.Frame()
			if state.IsOpen() || !h.Focused("Inspect image: Layered Schematic") {
				t.Fatalf("Escape close failed: open=%v focused=%v", state.IsOpen(), h.Focused("Inspect image: Layered Schematic"))
			}
		})
	}
}

func TestViewerTallPanWheelReopenMidExitAndResumeLayerOrder(t *testing.T) {
	brightCyan := color.RGBA{R: 20, G: 196, B: 224, A: 255}
	mkItem := func(id, title, meta string, w, h int) imageviewer.Item {
		return imageviewer.Item{Origin: imageviewer.Origin{Window: "w", Source: "layer", Item: id}, Image: uniformBitmap(w, h, brightCyan), Title: title, Metadata: meta, Caption: "Caption visible over zoomed image"}
	}
	tallItem, wideItem := mkItem("tall", "Tall Trace", "920 × 2640", 920, 2640), mkItem("wide", "Wide Grid", "1600 × 1000", 1600, 1000)

	var state imageviewer.State
	extraOverlay, disabled := ui.NewSignal(false), ui.NewSignal(false)
	h := testkit.New(t, func() {
		ui.Row().Style(s.Size(s.Fill), s.Padding(24), s.Gap(16)).Disabled(disabled).Children(func() {
			imageviewer.Thumbnail(&state, tallItem, imageviewer.ThumbnailOptions{Width: 120, Height: 140}).Key("tall")
			imageviewer.Thumbnail(&state, wideItem, imageviewer.ThumbnailOptions{Width: 160, Height: 100}).Key("wide")
			imageviewer.Viewer(&state, imageviewer.Options{})
		})
		ui.Show(extraOverlay, func() {
			ui.Overlay(func() {
				ui.Box().Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Size(200, 200), s.Background(s.RGB(220, 40, 40))).IgnoreInput(true)
			})
		})
	}, testkit.WithSize(960, 640), testkit.WithMode(theme.AppearanceLight), testkit.WithPreferences(ui.Preferences{ReduceTransparency: true}))
	h.SetLocale("en")
	h.Frame()

	openActual := func(thumb string) {
		t.Helper()
		h.MustClick(thumb)
		h.Advance(500 * time.Millisecond)
		h.MustClick("Actual size")
		h.Advance(300 * time.Millisecond)
		assertChromeAboveImage(t, h, theme.AppearanceLight, brightCyan, true)
	}

	openActual("Inspect image: Tall Trace")
	h.DragBetween(480, 320, 480, 460, 4)
	h.Frame()
	beforeWheel := state.EffectiveScale()
	h.Wheel(pt(480, 320), 0, -120, false, 0)
	h.Frame()
	if _, py := state.Pan(); py == 0 || state.EffectiveScale() <= beforeWheel {
		t.Fatalf("pan/wheel failed on tall image: panY=%v scale=%v->%v", py, beforeWheel, state.EffectiveScale())
	}
	assertChromeAboveImage(t, h, theme.AppearanceLight, brightCyan, true)
	h.Key(0, ui.KeyEscape)
	if state.IsOpen() || !h.Focused("Inspect image: Tall Trace") {
		t.Fatalf("Escape failed: open=%v focused=%v", state.IsOpen(), h.Focused("Inspect image: Tall Trace"))
	}
	h.Advance(400 * time.Millisecond)

	// Reopen wide image, mount an intervening overlay mid-exit, then reopen above it.
	openActual("Inspect image: Wide Grid")
	h.MustClick("Close image viewer")
	h.Advance(48 * time.Millisecond)
	extraOverlay.Set(true)
	h.Frame()
	openActual("Inspect image: Wide Grid")
	if got := h.Image().RGBAAt(20, 20); !testkit.RGBANear(got, brightCyan, 16) {
		t.Fatalf("intervening overlay leaked above reopened viewer at (20,20): got %v", got)
	}

	// Suspend and resume while zoomed at 1:1; chrome stays above image and Fit remains clickable.
	for _, dis := range []bool{true, false} {
		disabled.Set(dis)
		h.Frame()
		h.Frame()
	}
	assertChromeAboveImage(t, h, theme.AppearanceLight, brightCyan, true)
	h.MustClick("Fit to window")
	h.Frame()
	if !state.IsFitted() {
		t.Fatal("Fit button failed after suspend and resume")
	}
	h.Key(0, ui.KeyEscape)
	h.Advance(400 * time.Millisecond)
	if state.IsOpen() || !h.Focused("Inspect image: Wide Grid") || h.FrameRequested() {
		t.Fatalf("final close did not settle: open=%v focused=%v pending=%v", state.IsOpen(), h.Focused("Inspect image: Wide Grid"), h.FrameRequested())
	}
}
