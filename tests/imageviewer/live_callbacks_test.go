package imageviewer_test

import (
	"math"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/imageviewer"
)

func TestThumbnailOpensSelectedPageWithLiveTrigger(t *testing.T) {
	var state imageviewer.State
	var first, second imageviewer.Trigger
	img := solidBitmap(120, 80)
	pages := []imageviewer.Item{
		{Origin: imageviewer.Origin{Source: "book", Item: "1"}, Image: img, Trigger: &first, Caption: "First page"},
		{Origin: imageviewer.Origin{Source: "book", Item: "2"}, Image: img, Trigger: &second, Caption: "Second page"},
	}
	selected := ui.NewSignal(0)
	mounted := ui.NewSignal(true)
	var opened []imageviewer.Request
	h := testkit.New(t, func() {
		ui.Show(mounted, func() {
			item := ui.NewMemo(func() imageviewer.Item { return pages[selected.Get()] })
			imageviewer.Thumbnail(&state, item, func() imageviewer.ThumbnailOptions {
				index := selected.Get()
				return imageviewer.ThumbnailOptions{
					Label: "Preview", ReduceMotion: true,
					OnOpen: func(req imageviewer.Request) {
						page := pages[index]
						opened = append(opened, req)
						if got := state.Current(); got != page {
							t.Errorf("OnOpen saw %+v, want %+v", got, page)
						}
						page.Caption += " updated"
						page.Trigger = nil
						if !state.Apply(req, page) {
							t.Errorf("OnOpen could not update page %q for %+v", page.Origin.Item, req)
						}
					},
				}
			})
		})
		imageviewer.Viewer(&state, imageviewer.Options{ReduceMotion: true})
	})

	btn, ok := h.AccessByRole(ui.RoleButton, "Preview")
	if !ok || !first.Valid() || first.Bounds() != btn.Bounds || second.Valid() {
		t.Fatalf("initial trigger bounds first=%v second=%v, want first on %v", first.Bounds(), second.Bounds(), btn.Bounds)
	}
	// Both pages use the same bitmap. Change the selection while the button is held.
	h.Press(btn.Bounds.Center(), 0)
	selected.Set(1)
	h.Release(btn.Bounds.Center())
	if first.Valid() || !second.Valid() || second.Bounds() != btn.Bounds {
		t.Fatalf("after selection first=%v second=%v, want second on %v", first.Bounds(), second.Bounds(), btn.Bounds)
	}
	if len(opened) != 1 || opened[0] != state.Request() || opened[0].Origin != pages[1].Origin {
		t.Fatalf("OnOpen requests = %+v, want one for page 2 matching %+v", opened, state.Request())
	}
	if got := state.Current(); got.Trigger != &second || got.Origin != pages[1].Origin || !h.HasText("Second page updated") {
		t.Fatalf("viewer did not keep the second trigger and updated caption: %+v", got)
	}
	h.Key(0, ui.KeyEscape)
	if state.IsOpen() || !h.Focused("Preview") {
		t.Fatal("Escape did not return focus to the selected thumbnail")
	}
	mounted.Set(false)
	h.Frame()
	if second.Valid() {
		t.Fatal("unmount left the selected page trigger bound")
	}
}

func TestLateDisabledThumbnailAndViewerBlockDeferredActions(t *testing.T) {
	t.Run("late disabled thumbnail blocks open", func(t *testing.T) {
		var state imageviewer.State
		lateDisable := ui.NewSignal(false)
		opens := 0
		item := imageviewer.Item{
			Origin: imageviewer.Origin{Window: "w", Source: "s", Item: "thumb"},
			Image:  solidBitmap(120, 80),
			Title:  "Preview",
		}
		h := testkit.New(t, func() {
			imageviewer.Thumbnail(&state, item, imageviewer.ThumbnailOptions{
				ReduceMotion: true,
				OnOpen:       func(imageviewer.Request) { opens++ },
			}).Disabled(lateDisable)
		}, testkit.WithSize(480, 320))
		h.SetLocale("en")

		btn, ok := h.AccessByRole(ui.RoleButton, "Inspect image: Preview")
		if !ok || btn.Disabled {
			t.Fatalf("expected enabled thumbnail button, got %+v", btn)
		}
		pt := btn.Bounds.Center()
		h.Press(pt, 0)
		lateDisable.Set(true)
		h.Release(pt)
		h.Frame()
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
		lateDisable := ui.NewSignal(false)
		h := testkit.New(t, func() {
			imageviewer.Viewer(&state, imageviewer.Options{ReduceMotion: true}).Disabled(lateDisable)
		}, testkit.WithSize(800, 600))
		h.SetLocale("en")

		initialScale := state.EffectiveScale()
		zoomBtn, ok := h.AccessByRole(ui.RoleButton, "Zoom in")
		if !ok || zoomBtn.Disabled {
			t.Fatalf("expected enabled Zoom in button, got %+v", zoomBtn)
		}
		pt := zoomBtn.Bounds.Center()
		h.Press(pt, 0)
		lateDisable.Set(true)
		h.Release(pt)
		h.Frame()
		if state.EffectiveScale() != initialScale {
			t.Fatalf("late-disabled viewer accepted Zoom in: %v -> %v", initialScale, state.EffectiveScale())
		}

		h.Key(0, ui.KeyEqual)
		h.Frame()
		if state.EffectiveScale() != initialScale {
			t.Fatalf("late-disabled viewer accepted KeyEqual shortcut: %v -> %v", initialScale, state.EffectiveScale())
		}

		// Re-enable, press Close, then disable before release: Close must be blocked.
		lateDisable.Set(false)
		h.Frame()
		h.Frame()
		closeBtn, ok := h.AccessByRole(ui.RoleButton, "Close image viewer")
		if !ok || closeBtn.Disabled {
			t.Fatalf("expected enabled Close button, got %+v", closeBtn)
		}
		cpt := closeBtn.Bounds.Center()
		h.Press(cpt, 0)
		lateDisable.Set(true)
		h.Release(cpt)
		h.Frame()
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

				h := testkit.New(t, func() {
					imageviewer.Viewer(&state, imageviewer.Options{ReduceMotion: true})
				}, testkit.WithSize(800, 600))
				h.SetLocale("en")

				applyInvalid := func() {
					bad := repl.item
					bad.Origin = origin
					if !state.Apply(req, bad) {
						t.Fatalf("live Apply (%s) was rejected", repl.name)
					}
				}

				switch trigger {
				case "toolbar-click":
					btn, ok := h.AccessByRole(ui.RoleButton, "Zoom in")
					if !ok {
						t.Fatal("missing Zoom in button")
					}
					pt := btn.Bounds.Center()
					h.Press(pt, 0)
					applyInvalid()
					h.Release(pt)
				case "shortcut":
					applyInvalid()
					h.Key(0, ui.KeyEqual)
				case "numpad":
					applyInvalid()
					h.CodeDown(0, ui.CodeNumpadAdd)
					h.CodeUp(0, ui.CodeNumpadAdd)
				case "pinch":
					applyInvalid()
					h.Pinch(pt(400, 300), 1.5)
				}
				h.Frame()

				// Re-delivering a valid image later must land cleanly in Fit mode without
				// replaying any ghost zoom queued while the source was cleared or non-finite.
				if !state.Apply(req, imageviewer.Item{Origin: origin, Image: img, Title: "Specimen"}) {
					t.Fatal("re-delivering image rejected")
				}
				h.Frame()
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
