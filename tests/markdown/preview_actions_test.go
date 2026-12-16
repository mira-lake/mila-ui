package markdown_test

import (
	"image"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/markdown"
)

func previewButtonCenter(t *testing.T, h *testkit.Harness, label string) ui.Point {
	t.Helper()
	b, ok := h.AccessByRole(ui.RoleButton, label)
	if !ok || !b.Focusable || b.Disabled || b.Bounds.W <= 0 || b.Bounds.H <= 0 {
		t.Fatalf("expected an enabled, visible button %q, got %+v", label, b)
	}
	return ui.Point{X: b.Bounds.X + b.Bounds.W/2, Y: b.Bounds.Y + b.Bounds.H/2}
}

func focusPreviewButton(t *testing.T, h *testkit.Harness, label string) {
	t.Helper()
	for range len(h.AccessAll()) + 2 {
		if h.Focused(label) {
			return
		}
		h.Key(0, ui.KeyTab)
	}
	t.Fatalf("Tab did not reach %q", label)
}

func wantPreviewScale(t *testing.T, h *testkit.Harness, scale string) {
	t.Helper()
	if !h.HasText(scale + " · At 100%, one image pixel equals one DIP") {
		t.Fatalf("expected scale %s, got %v", scale, h.Texts())
	}
}

func TestPreviewActionBelongsToOpening(t *testing.T) {
	pic := ui.NewBitmap(image.NewRGBA(image.Rect(0, 0, 1024, 512)))
	full := ui.NewBitmap(image.NewRGBA(image.Rect(0, 0, 2048, 1024)))
	for _, change := range []string{"unchanged", "apply", "replace", "reopen", "replace-and-draw", "close"} {
		for _, cmd := range []struct {
			label, scale, updatedScale string
		}{
			{"Download original", "50%", "25%"},
			{"Actual size", "100%", "100%"},
			{"Zoom in", "75%", "38%"},
			{"Zoom out", "33%", "17%"},
			{"Close panel", "", ""},
		} {
			t.Run(cmd.label+"/"+change, func(t *testing.T) {
				var p markdown.ImagePreview
				var downloads []string
				item := markdown.MediaItem{Ref: markdown.MediaRef{Message: "first"}, Name: "Chart", Picture: pic}
				setDownload := func(version string) {
					item.OnDownload = func(ref markdown.MediaRef) {
						downloads = append(downloads, ref.Message+"/"+version)
					}
				}
				setDownload("original")
				first := p.Open(item)
				req := first

				h := testkit.New(t, func() {
					markdown.ImagePreviewSurface(&p)
				}, testkit.WithSize(900, 850), testkit.WithReduceMotion(true))
				h.SetLocale("en")
				h.Frame()

				pt := previewButtonCenter(t, h, cmd.label)
				h.Press(pt, 0)
				scale, receiver := cmd.scale, "original"
				switch change {
				case "apply":
					item.Picture = full
					scale, receiver = cmd.updatedScale, "updated"
					setDownload(receiver)
					if !p.Apply(req, item) {
						t.Fatal("current content update was rejected")
					}
				case "replace", "replace-and-draw", "reopen":
					if change != "reopen" {
						item.Ref.Message = "second"
					}
					receiver = "next"
					setDownload(receiver)
					req = p.Open(item)
					if change == "replace-and-draw" {
						h.Frame()
					}
				case "close":
					p.Dismiss()
				}
				h.Release(pt)
				if change == "close" {
					if ui.Untrack(p.IsOpen) || len(downloads) != 0 || p.Apply(req, item) {
						t.Fatalf("closed opening received the release: downloads=%v", downloads)
					}
					return
				}
				if req != first {
					if !ui.Untrack(p.IsOpen) || ui.Untrack(p.Request) != req || len(downloads) != 0 {
						t.Fatalf("release reached replacement: open=%v request=%v downloads=%v",
							ui.Untrack(p.IsOpen), ui.Untrack(p.Request), downloads)
					}
					wantPreviewScale(t, h, "50%")
					h.MustClick(cmd.label)
				}
				if cmd.label == "Close panel" {
					if ui.Untrack(p.IsOpen) || p.Apply(req, item) {
						t.Fatal("close left the opening live")
					}
					return
				}
				wantPreviewScale(t, h, scale)
				if cmd.label == "Download original" {
					if len(downloads) != 1 || downloads[0] != item.Ref.Message+"/"+receiver {
						t.Fatalf("unexpected download receivers: %v", downloads)
					}
				} else if len(downloads) != 0 {
					t.Fatalf("unexpected downloads: %v", downloads)
				}
			})
		}
	}
}

func TestPreviewCallerActionDuringContentUpdate(t *testing.T) {
	for _, input := range []string{"pointer", "keyboard", "pointer-after-frame", "keyboard-after-frame"} {
		for _, change := range []string{"apply", "reopen"} {
			t.Run(input+"/"+change, func(t *testing.T) {
				var p markdown.ImagePreview
				item := markdown.MediaItem{Name: "Draft"}
				req := p.Open(item)
				nameSig := ui.NewSignal(item.Name)
				var calls []string

				h := testkit.New(t, func() {
					markdown.ImagePreviewSurface(&p, func() {
						ui.Button("Use image").OnClick(func() {
							calls = append(calls, nameSig.Peek())
						})
					})
				}, testkit.WithSize(900, 850))
				h.Frame()

				pt := previewButtonCenter(t, h, "Use image")
				keyboard := input == "keyboard" || input == "keyboard-after-frame"
				if keyboard {
					focusPreviewButton(t, h, "Use image")
				} else {
					h.Press(pt, 0)
				}
				item.Name = "Final"
				nameSig.Set("Final")
				if change == "reopen" {
					p.Open(item)
				} else if !p.Apply(req, item) {
					t.Fatal("current update was rejected")
				}
				if input == "pointer-after-frame" || input == "keyboard-after-frame" {
					h.Frame()
				}
				if keyboard {
					h.Key(0, ui.KeySpace)
				} else {
					h.Release(pt)
				}
				if change == "reopen" {
					if len(calls) != 0 {
						t.Fatalf("activation reached the replacement: %v", calls)
					}
					focusPreviewButton(t, h, "Use image")
					h.Key(0, ui.KeyEnter)
				}
				if len(calls) != 1 || calls[0] != "Final" {
					t.Fatalf("expected one action on updated content, got %v", calls)
				}
			})
		}
	}
}

func TestPreviewFitAndScrollOriginAfterReopen(t *testing.T) {
	item := markdown.MediaItem{Name: "Chart", Picture: ui.NewBitmap(image.NewRGBA(image.Rect(0, 0, 1024, 512)))}
	for _, label := range []string{"Fit", "Back to top left"} {
		t.Run(label, func(t *testing.T) {
			var p markdown.ImagePreview
			p.Open(item)
			h := testkit.New(t, func() {
				markdown.ImagePreviewSurface(&p)
			}, testkit.WithSize(900, 850), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.Frame()

			pt := previewButtonCenter(t, h, label)
			h.Press(pt, 0)
			p.Open(item)
			h.Frame()
			focusPreviewButton(t, h, "Actual size")
			h.Key(0, ui.KeyEnter)
			img := h.MustAccessByRole(ui.RoleImage, item.Name)
			h.Scroll(ui.Point{X: img.Bounds.X + 20, Y: img.Bounds.Y + 20}, 80, 64)
			h.Frame()
			sx, sy := ui.Untrack(p.Scroll().X), ui.Untrack(p.Scroll().Y)
			if sx <= 0 || sy <= 0 {
				t.Fatalf("expected both axes to scroll, got %v, %v", sx, sy)
			}
			h.Release(pt)
			wantPreviewScale(t, h, "100%")
			if ui.Untrack(p.Scroll().X) != sx || ui.Untrack(p.Scroll().Y) != sy {
				t.Fatal("old release reset the current view")
			}
			focusPreviewButton(t, h, label)
			h.Key(0, ui.KeySpace)
			h.Frame()
			if ui.Untrack(p.Scroll().X) != 0 || ui.Untrack(p.Scroll().Y) != 0 {
				t.Fatal("current control did not reset the scroll position")
			}
			if label == "Fit" {
				wantPreviewScale(t, h, "50%")
			} else {
				wantPreviewScale(t, h, "100%")
			}
		})
	}
}

func TestPreviewApplyWithdrawsAndRestoresControls(t *testing.T) {
	for _, label := range []string{"Zoom in", "Download original"} {
		t.Run(label, func(t *testing.T) {
			var p markdown.ImagePreview
			bitmap := ui.NewBitmap(image.NewRGBA(image.Rect(0, 0, 1024, 512)))
			item := markdown.MediaItem{
				Name: "Draft", Ref: markdown.MediaRef{Position: "figure"}, Picture: bitmap,
				OnDownload: func(markdown.MediaRef) { t.Fatal("withdrawn download was called") },
			}
			req := p.Open(item)
			h := testkit.New(t, func() {
				markdown.ImagePreviewSurface(&p)
			}, testkit.WithSize(900, 850))
			h.SetLocale("en")
			h.Frame()

			pt := previewButtonCenter(t, h, label)
			h.Press(pt, 0)
			item.Picture, item.OnDownload = nil, nil
			if !p.Apply(req, item) {
				t.Fatal("withdrawal was rejected")
			}
			h.Frame()
			h.Release(pt)
			for _, node := range h.AccessAll() {
				if node.Role == ui.RoleImage || node.Name == "Zoom in" || node.Name == "Download original" {
					t.Fatalf("withdrawn content still accessible: %+v", node)
				}
			}

			item.Name, item.Picture = "Final", bitmap
			var refs []markdown.MediaRef
			item.OnDownload = func(ref markdown.MediaRef) { refs = append(refs, ref) }
			if !p.Apply(req, item) {
				t.Fatal("restored content was rejected")
			}
			h.Frame()
			wantPreviewScale(t, h, "50%")
			if _, ok := h.AccessByRole(ui.RoleImage, "Final"); !ok {
				t.Fatal("restored image was not labeled with the new name")
			}
			if _, ok := h.AccessByRole(ui.RoleButton, "Show full title: Final"); !ok {
				t.Fatal("preview title was not updated")
			}
			h.MustClick("Zoom in")
			wantPreviewScale(t, h, "75%")
			h.MustClick("Download original")
			if len(refs) != 1 || refs[0] != req.Ref || ui.Untrack(p.Request) != req {
				t.Fatalf("restored download: refs=%v request=%v", refs, ui.Untrack(p.Request))
			}
		})
	}
}
