package imageviewer_test

import (
	"math"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/imageviewer"
)

func TestLateDisabledThumbnailAndViewerBlockDeferredActions(t *testing.T) {
	t.Run("late disabled thumbnail blocks open", func(t *testing.T) {
		var state imageviewer.State
		lateDisable := false
		opens := 0
		item := imageviewer.Item{
			Origin: imageviewer.Origin{Window: "w", Source: "s", Item: "thumb"},
			Image:  solidBitmap(120, 80),
			Title:  "Preview",
		}
		tt := ui.NewTester(func(c *ui.Context) {
			imageviewer.Thumbnail(c, &state, item, imageviewer.ThumbnailOptions{
				ReduceMotion: true,
				OnOpen:       func(imageviewer.Request) { opens++ },
			}).Disabled(lateDisable)
		}, 480, 320)
		tt.SetLocale("en")

		btn, ok := tt.AccessByRole(ui.RoleButton, "Inspect image: Preview")
		if !ok || btn.Disabled {
			t.Fatalf("expected enabled thumbnail button, got %+v", btn)
		}
		x, y := btn.Bounds.X+btn.Bounds.W/2, btn.Bounds.Y+btn.Bounds.H/2
		tt.Press(x, y)
		lateDisable = true
		tt.Release(x, y)
		tt.Frame()
		if state.IsOpen() || opens != 0 {
			t.Fatalf("late-disabled thumbnail opened viewer: open=%v opens=%d", state.IsOpen(), opens)
		}
	})

	t.Run("late disabled viewer blocks toolbar clicks and shortcuts", func(t *testing.T) {
		var state imageviewer.State
		state.Open(imageviewer.Item{
			Origin: imageviewer.Origin{Window: "w", Source: "s", Item: "doc"},
			Image:  solidBitmap(1200, 800),
			Title:  "Doc",
		})
		lateDisable := false
		tt := ui.NewTester(func(c *ui.Context) {
			imageviewer.Viewer(c, &state, imageviewer.Options{ReduceMotion: true}).Disabled(lateDisable)
		}, 800, 600)
		tt.SetLocale("en")

		initialScale := state.EffectiveScale()
		zoomBtn, ok := tt.AccessByRole(ui.RoleButton, "Zoom in")
		if !ok || zoomBtn.Disabled {
			t.Fatalf("expected enabled Zoom in button, got %+v", zoomBtn)
		}
		x, y := zoomBtn.Bounds.X+zoomBtn.Bounds.W/2, zoomBtn.Bounds.Y+zoomBtn.Bounds.H/2
		tt.Press(x, y)
		lateDisable = true
		tt.Release(x, y)
		tt.Frame()
		if state.EffectiveScale() != initialScale {
			t.Fatalf("late-disabled viewer accepted Zoom in: %v -> %v", initialScale, state.EffectiveScale())
		}

		tt.Key(0, ui.KeyEqual)
		tt.Frame()
		if state.EffectiveScale() != initialScale {
			t.Fatalf("late-disabled viewer accepted KeyEqual shortcut: %v -> %v", initialScale, state.EffectiveScale())
		}

		// Re-enable, press Close, then disable before release: Close must be blocked.
		lateDisable = false
		tt.Frame()
		closeBtn, ok := tt.AccessByRole(ui.RoleButton, "Close image viewer")
		if !ok || closeBtn.Disabled {
			t.Fatalf("expected enabled Close button, got %+v", closeBtn)
		}
		cx, cy := closeBtn.Bounds.X+closeBtn.Bounds.W/2, closeBtn.Bounds.Y+closeBtn.Bounds.H/2
		tt.Press(cx, cy)
		lateDisable = true
		tt.Release(cx, cy)
		tt.Frame()
		if !state.IsOpen() {
			t.Fatal("late-disabled viewer closed on deferred Close click")
		}
	})
}

func TestLiveApplyClearingImageBlocksDeferredZoomWithoutGhostQueue(t *testing.T) {
	img := solidBitmap(1600, 1000)
	infSVG := ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="1e40" height="100"></svg>`))
	if w, _ := ui.ImageSize(infSVG); !math.IsInf(float64(w), 1) {
		t.Fatalf("expected +Inf SVG width for regression fixture, got %v", w)
	}
	replacements := []struct {
		name string
		item imageviewer.Item
	}{
		{name: "cleared", item: imageviewer.Item{Error: "Network interrupted"}},
		{name: "inf-width", item: imageviewer.Item{Image: infSVG}},
	}
	for _, repl := range replacements {
		for _, trigger := range []string{"toolbar-click", "shortcut", "numpad", "pinch"} {
			t.Run(repl.name+"/"+trigger, func(t *testing.T) {
				var state imageviewer.State
				origin := imageviewer.Origin{Window: "w", Source: "s", Item: repl.name + "-" + trigger}
				req := state.Open(imageviewer.Item{Origin: origin, Image: img, Title: "Specimen"})

				var afterViewer func()
				tt := ui.NewTester(func(c *ui.Context) {
					imageviewer.Viewer(c, &state, imageviewer.Options{ReduceMotion: true})
					if afterViewer != nil {
						fn := afterViewer
						afterViewer = nil
						fn()
					}
				}, 800, 600)
				tt.SetLocale("en")

				applyInvalid := func() {
					bad := repl.item
					bad.Origin = origin
					if !state.Apply(req, bad) {
						t.Fatalf("live Apply (%s) was rejected", repl.name)
					}
				}

				switch trigger {
				case "toolbar-click":
					btn, ok := tt.AccessByRole(ui.RoleButton, "Zoom in")
					if !ok {
						t.Fatal("missing Zoom in button")
					}
					x, y := btn.Bounds.X+btn.Bounds.W/2, btn.Bounds.Y+btn.Bounds.H/2
					tt.Press(x, y)
					afterViewer = applyInvalid
					tt.Release(x, y)
				case "shortcut":
					afterViewer = applyInvalid
					tt.Key(0, ui.KeyEqual)
				case "numpad":
					applyInvalid()
					tt.CodeDown(0, ui.CodeNumpadAdd)
					tt.CodeUp(0, ui.CodeNumpadAdd)
				case "pinch":
					applyInvalid()
					tt.Pinch(400, 300, 1.5)
				}
				tt.Frame()

				// Re-delivering a valid image later must land cleanly in Fit mode without
				// replaying any ghost zoom queued while the source was cleared or non-finite.
				if !state.Apply(req, imageviewer.Item{Origin: origin, Image: img, Title: "Specimen"}) {
					t.Fatal("re-delivering image rejected")
				}
				tt.Frame()
				if !state.IsFitted() {
					t.Fatalf("stale %s/%s queued ghost zoom while image was invalid: scale=%v", repl.name, trigger, state.EffectiveScale())
				}
			})
		}
	}
}

func TestCloseReleasesOriginStringsAndBlocksStaleRequest(t *testing.T) {
	var state imageviewer.State
	origin := imageviewer.Origin{Window: "win-alpha", Source: "doc-beta", Item: "img-gamma"}
	req := state.Open(imageviewer.Item{
		Origin:   origin,
		Image:    solidBitmap(320, 200),
		Title:    "Title",
		Caption:  "Caption",
		Metadata: "320 × 200",
	})
	state.Close()
	if state.IsOpen() {
		t.Fatal("state remained open after Close")
	}
	if state.Request().Origin != (imageviewer.Origin{}) {
		t.Fatalf("Close retained origin metadata: %+v", state.Request().Origin)
	}
	if state.Current() != (imageviewer.Item{}) {
		t.Fatalf("Close retained current item: %+v", state.Current())
	}
	if state.Apply(req, imageviewer.Item{Origin: origin, Image: solidBitmap(640, 400)}) {
		t.Fatal("closed viewer accepted stale Apply")
	}
}
