package markdown_test

import (
	"image"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/markdown"
)

func TestPreviewReplacementDismissalReturnsFocus(t *testing.T) {
	for _, dismissal := range []string{"Escape", "Close panel", "backdrop", "backdrop-after-frame"} {
		t.Run(dismissal, func(t *testing.T) {
			var p markdown.ImagePreview
			item := markdown.MediaItem{Name: "Chart", Ref: markdown.MediaRef{Position: "one"}, Picture: ui.NewBitmap(image.NewRGBA(image.Rect(0, 0, 48, 48)))}
			calls := 0
			item.OnDownload = func(markdown.MediaRef) { calls++ }

			h := testkit.New(t, func() {
				ui.Column().Children(func() {
					ui.Button("Previous")
					ui.Button("Open chart").OnClick(func() { p.Open(item) })
					markdown.ImagePreviewSurface(&p)
				})
			}, testkit.WithSize(900, 850), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.Frame()

			focusPreviewButton(t, h, "Open chart")
			h.Key(0, ui.KeyEnter)
			focusPreviewButton(t, h, "Download original")
			backdrop := dismissal == "backdrop" || dismissal == "backdrop-after-frame"
			if backdrop {
				h.Press(ui.Point{X: 10, Y: 10}, 0)
			}
			old := ui.Untrack(p.Request)
			item.Name = "Updated chart"
			req := p.Open(item)
			if dismissal == "backdrop-after-frame" {
				h.Frame()
			}
			if backdrop {
				h.Release(ui.Point{X: 10, Y: 10})
			} else if dismissal == "Escape" {
				h.Key(0, ui.KeyEscape)
			} else {
				h.Key(0, ui.KeySpace)
			}
			if calls != 0 || !ui.Untrack(p.IsOpen) || ui.Untrack(p.Request) != req || p.Apply(old, item) {
				t.Fatalf("old input affected the replacement: calls=%d open=%v", calls, ui.Untrack(p.IsOpen))
			}

			var dialogs, images int
			var dialogRect ui.Rect
			for _, node := range h.AccessAll() {
				switch node.Role {
				case ui.RoleDialog:
					dialogs++
					dialogRect = node.Bounds
				case ui.RoleImage:
					images++
					if node.Name != item.Name {
						t.Fatalf("old image is accessible: %q", node.Name)
					}
				}
				h.Key(0, ui.KeyTab)
				if h.Focused("Previous") || h.Focused("Open chart") {
					t.Fatal("Tab moved outside the preview")
				}
			}
			if dialogs != 1 || images != 1 {
				t.Fatalf("expected one preview of the new image, got %d dialogs and %d images", dialogs, images)
			}

			focusPreviewButton(t, h, "Download original")
			h.Key(0, ui.KeyEnter)
			if calls != 1 {
				t.Fatalf("fresh keyboard download called %d times", calls)
			}

			switch dismissal {
			case "Escape":
				h.Key(0, ui.KeyEscape)
			case "Close panel":
				focusPreviewButton(t, h, dismissal)
				h.Key(0, ui.KeySpace)
			case "backdrop", "backdrop-after-frame":
				h.ClickAt(ui.Point{X: max(1, dialogRect.X/2), Y: max(1, dialogRect.Y/2)})
			}
			if ui.Untrack(p.Request).Generation == req.Generation {
				t.Fatal("dismissal kept the previous request generation")
			}
			if ui.Untrack(p.IsOpen) || p.Apply(req, item) || !h.Focused("Open chart") {
				t.Fatalf("dismissal: open=%v opener focused=%v", ui.Untrack(p.IsOpen), h.Focused("Open chart"))
			}
		})
	}
}

func TestPreviewEscapeWithTitleOpen(t *testing.T) {
	for _, change := range []string{"same opening", "reopen"} {
		t.Run(change, func(t *testing.T) {
			var p markdown.ImagePreview
			item := markdown.MediaItem{Name: "Chart"}
			p.Open(item)
			h := testkit.New(t, func() {
				markdown.ImagePreviewSurface(&p)
			}, testkit.WithSize(900, 850))
			h.SetLocale("en")
			h.Frame()

			h.MustClick("Show full title: Chart")
			if change == "reopen" {
				p.Open(item)
			}
			h.KeyPress(0, ui.KeyEscape)
			if change == "reopen" {
				h.KeyRepeat(0, ui.KeyEscape)
			}
			h.KeyRelease(0, ui.KeyEscape)
			if !ui.Untrack(p.IsOpen) {
				t.Fatal("Escape dismissed the image preview")
			}
			h.Key(0, ui.KeyEscape)
			if ui.Untrack(p.IsOpen) {
				t.Fatal("new Escape did not dismiss the preview")
			}
		})
	}
}

func TestPreviewScrollBeforeReplacementFrame(t *testing.T) {
	for _, target := range []string{"body", "picture", "picture removed"} {
		t.Run(target, func(t *testing.T) {
			var p markdown.ImagePreview
			item := markdown.MediaItem{Name: "Chart", Source: "Image source", Picture: ui.NewBitmap(image.NewRGBA(image.Rect(0, 0, 1024, 512)))}
			p.Open(item)
			h := testkit.New(t, func() {
				markdown.ImagePreviewSurface(&p, func() {
					if target == "body" {
						ui.Box().Style(s.Width(70), s.Height(950))
					}
				})
			}, testkit.WithSize(900, 850), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.Frame()

			top := h.MustFind(item.Source)
			pt := ui.Point{X: top.X + 8, Y: top.Y + 5}
			if target != "body" {
				h.MustClick("Actual size")
				img := h.MustAccessByRole(ui.RoleImage, item.Name)
				if ui.Untrack(p.Scroll().MaxX) <= 0 || ui.Untrack(p.Scroll().MaxY) <= 0 {
					t.Fatal("image has no scrollable viewport")
				}
				pt = ui.Point{X: img.Bounds.X + 20, Y: img.Bounds.Y + 20}
			}
			if target == "picture removed" {
				item.Picture = nil
			}
			req := p.Open(item)
			h.Scroll(pt, 84, 95)
			after := h.MustFind(item.Source)
			if after != top || ui.Untrack(p.Scroll().X) != 0 || ui.Untrack(p.Scroll().Y) != 0 ||
				ui.Untrack(p.Request) != req || !ui.Untrack(p.IsOpen) {
				t.Fatalf("scroll crossed openings: body=%v image=(%g,%g)",
					after, ui.Untrack(p.Scroll().X), ui.Untrack(p.Scroll().Y))
			}
			if target == "body" {
				h.Scroll(pt, 0, 95)
				if now, _ := h.Find(item.Source); now == top {
					t.Fatal("new body did not respond to scrolling")
				}
			}
		})
	}
}

func TestPreviewProgrammaticScrollStopsOnWheelAndReopen(t *testing.T) {
	var p markdown.ImagePreview
	item := markdown.MediaItem{Name: "Chart", Picture: ui.NewBitmap(image.NewRGBA(image.Rect(0, 0, 1000, 800)))}
	p.Open(item)
	h := testkit.New(t, func() {
		markdown.ImagePreviewSurface(&p)
	}, testkit.WithSize(900, 850))
	h.SetLocale("en")
	h.Frame()

	h.MustClick("Actual size")
	img := h.MustAccessByRole(ui.RoleImage, item.Name)
	startGlide := func() {
		t.Helper()
		p.Scroll().ScrollTo(160, 180, ui.Animation{Duration: 900 * time.Millisecond})
		h.Frame()
		h.Advance(120 * time.Millisecond)
		if !ui.Untrack(p.Scroll().Scrolling) {
			t.Fatal("expected an ongoing programmatic scroll")
		}
	}
	startGlide()
	h.Scroll(ui.Point{X: img.Bounds.X + 45, Y: img.Bounds.Y + 45}, 35, 28)
	x, y := ui.Untrack(p.Scroll().X), ui.Untrack(p.Scroll().Y)
	h.Advance(time.Second)
	if ui.Untrack(p.Scroll().Scrolling) || ui.Untrack(p.Scroll().X) != x || ui.Untrack(p.Scroll().Y) != y {
		t.Fatalf("wheel stopped at (%g,%g), viewport continued to (%g,%g)",
			x, y, ui.Untrack(p.Scroll().X), ui.Untrack(p.Scroll().Y))
	}

	startGlide()
	p.Open(item)
	h.Frame()
	h.MustClick("Actual size")
	h.Advance(time.Second)
	if ui.Untrack(p.Scroll().Scrolling) || ui.Untrack(p.Scroll().X) != 0 || ui.Untrack(p.Scroll().Y) != 0 {
		t.Fatalf("replacement inherited a moving viewport: (%g,%g)", ui.Untrack(p.Scroll().X), ui.Untrack(p.Scroll().Y))
	}
}
