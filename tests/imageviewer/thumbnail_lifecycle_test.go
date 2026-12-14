package imageviewer_test

import (
	"context"
	"errors"
	"runtime"
	"testing"
	"testing/synctest"
	"weak"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/imageviewer"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestViewerAndThumbnailWaitForFirstOptions(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var state imageviewer.State
		item := imageviewer.Item{Origin: imageviewer.Origin{Item: "preview"}, Image: solidBitmap(80, 60)}
		request := ui.NewSignal(1)
		ready := make(chan struct{})
		h := testkit.New(t, func() {
			options := ui.NewAsync(request.Get, func(ctx context.Context, _ int) (string, error) {
				select {
				case <-ready:
					return "Photo", nil
				case <-ctx.Done():
					return "", ctx.Err()
				}
			})
			imageviewer.Viewer(&state, imageviewer.Options{Label: options.Get})
			imageviewer.Thumbnail(&state, func() imageviewer.Item {
				options.Get()
				return item
			}, imageviewer.ThumbnailOptions{
				Label: func() string { return "Open " + options.Get() },
			})
		}, testkit.WithReduceMotion(true))
		synctest.Wait()
		h.Frame()
		if _, ok := h.AccessByRole(ui.RoleButton, "Open Photo"); ok {
			t.Fatal("thumbnail published an unresolved label")
		}
		close(ready)
		synctest.Wait()
		h.Frame()
		if err := h.Click("Open Photo"); err != nil {
			t.Fatal(err)
		}
		if _, ok := h.AccessByRole(ui.RoleDialog, "Photo"); !ok || state.Current().Image != item.Image {
			t.Fatal("viewer did not open with the resolved options and image")
		}
	})
}

func TestThumbnailMountedDuringRetryHandsOffTrigger(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var state imageviewer.State
		var first, second imageviewer.Trigger
		img := solidBitmap(80, 60)
		start := imageviewer.Item{Origin: imageviewer.Origin{Item: "first"}, Image: img, Trigger: &first}
		next := imageviewer.Item{Origin: imageviewer.Origin{Item: "second"}, Image: img, Trigger: &second}
		request := ui.NewSignal(0)
		mounted := ui.NewSignal(false)
		reply := make(chan struct{})
		var item *ui.Async[imageviewer.Item]
		h := testkit.New(t, func() {
			item = ui.NewAsync(request.Get, func(ctx context.Context, n int) (imageviewer.Item, error) {
				switch n {
				case 0:
					return start, nil
				case 1:
					return imageviewer.Item{}, errors.New("unavailable")
				default:
					select {
					case <-reply:
						return next, nil
					case <-ctx.Done():
						return imageviewer.Item{}, ctx.Err()
					}
				}
			})
			ui.Show(mounted, func() {
				imageviewer.Thumbnail(&state, item.Get, imageviewer.ThumbnailOptions{Label: prop.Str("Preview")})
			})
			imageviewer.Viewer(&state, imageviewer.Options{})
		}, testkit.WithReduceMotion(true))
		synctest.Wait()
		h.Frame()
		if got := item.Peek(); got != start {
			t.Fatalf("initial item = %+v, want %+v", got, start)
		}
		request.Set(1)
		synctest.Wait()
		h.Frame()
		request.Set(2)
		mounted.Set(true)
		h.Frame()
		if !first.Valid() || second.Valid() {
			t.Fatalf("during retry first=%t second=%t, want only first bound", first.Valid(), second.Valid())
		}

		close(reply)
		synctest.Wait()
		h.Frame()
		btn, ok := h.AccessByRole(ui.RoleButton, "Preview")
		if !ok || first.Valid() || !second.Valid() || second.Bounds() != btn.Bounds {
			t.Fatalf("after retry first=%v second=%v, want only second bound to %v", first.Bounds(), second.Bounds(), btn.Bounds)
		}
		if err := h.Click("Preview"); err != nil {
			t.Fatal(err)
		}
		if got := state.Current(); got != next {
			t.Fatalf("opened %+v, want %+v", got, next)
		}
		h.Key(0, ui.KeyEscape)
		if state.IsOpen() || !h.Focused("Preview") {
			t.Fatal("dismissal did not return focus to the replacement trigger")
		}
	})
}

func TestThumbnailSameTriggerPageChangeKeepsLaterBinding(t *testing.T) {
	var state imageviewer.State
	var trigger imageviewer.Trigger
	page := ui.NewSignal(imageviewer.Item{
		Origin: imageviewer.Origin{Item: "first"}, Image: solidBitmap(80, 60), Trigger: &trigger,
	})
	h := testkit.New(t, func() {
		ui.Column().Children(func() {
			imageviewer.Thumbnail(&state, page.Get, imageviewer.ThumbnailOptions{Label: prop.Str("Preview")})
			trigger.Bind(ui.Button("Return here"))
		})
		imageviewer.Viewer(&state, imageviewer.Options{})
	}, testkit.WithReduceMotion(true))
	target, ok := h.Find("Return here")
	if !ok || trigger.Bounds() != target {
		t.Fatal("later button did not acquire the trigger")
	}
	next := page.Peek()
	next.Origin.Item = "second"
	page.Set(next)
	h.Frame()
	if got := trigger.Bounds(); got != target {
		t.Fatalf("page change moved the trigger to %v, want %v", got, target)
	}
	if err := h.Click("Preview"); err != nil {
		t.Fatal(err)
	}
	if got := state.Current(); got != next {
		t.Fatalf("opened %+v, want %+v", got, next)
	}
	h.Key(0, ui.KeyEscape)
	if !h.Focused("Return here") {
		t.Fatal("dismissal did not follow the later trigger binding")
	}
}

func TestThumbnailReleasesReplacedSourcesWhileMounted(t *testing.T) {
	var state imageviewer.State
	item := ui.NewSignal(imageviewer.Item{})
	label := ui.NewSignal("First")
	var onOpen func(imageviewer.Request)
	// Keep the three allocations independent. The trigger is a field of a
	// page, so keeping even the detached slot would retain the page's image.
	oldImage, oldPage, oldCallback := func() (weak.Pointer[ui.Bitmap], weak.Pointer[ui.Bitmap], weak.Pointer[ui.Bitmap]) {
		page := &struct {
			trigger imageviewer.Trigger
			image   *ui.Bitmap
		}{image: solidBitmap(120, 90)}
		preview := solidBitmap(80, 60)
		payload := solidBitmap(160, 120)
		item.Set(imageviewer.Item{Image: preview, Trigger: &page.trigger})
		onOpen = func(req imageviewer.Request) {
			state.Apply(req, imageviewer.Item{Image: payload})
		}
		return weak.Make(preview), weak.Make(page.image), weak.Make(payload)
	}()
	h := testkit.New(t, func() {
		imageviewer.Thumbnail(&state, item.Get, imageviewer.ThumbnailOptions{
			Label: label.Get,
			OnOpen: func(req imageviewer.Request) {
				if onOpen != nil {
					onOpen(req)
				}
			},
		})
	})
	if !item.Peek().Trigger.Valid() {
		t.Fatal("initial trigger was not bound")
	}

	var trigger imageviewer.Trigger
	next := imageviewer.Item{Image: solidBitmap(100, 80), Trigger: &trigger}
	var opened imageviewer.Request
	item.Set(next)
	label.Set("Next")
	onOpen = func(req imageviewer.Request) { opened = req }
	h.Frame()
	// Check that this collection clears weak references to an unowned
	// bitmap of the same kind before attributing retention to the button.
	control := weak.Make(solidBitmap(80, 60))
	runtime.GC()
	if control.Value() != nil {
		t.Skip("the unowned control bitmap was not collected")
	}
	if oldImage.Value() != nil {
		t.Error("thumbnail retained the replaced preview")
	}
	if oldPage.Value() != nil {
		t.Error("thumbnail retained the previous trigger's page")
	}
	if oldCallback.Value() != nil {
		t.Error("thumbnail retained the previous callback's image")
	}
	if err := h.Click("Next"); err != nil {
		t.Fatal(err)
	}
	if !trigger.Valid() || state.Current() != next || opened != state.Request() {
		t.Fatalf("replacement opened %+v with request %+v, want %+v and %+v", state.Current(), opened, next, state.Request())
	}
}
