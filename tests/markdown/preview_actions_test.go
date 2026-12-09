package markdown_test

import (
	"image"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/markdown"
)

func previewButtonCenter(t *testing.T, tt *ui.Tester, label string) (float32, float32) {
	t.Helper()
	b, ok := tt.AccessByRole(ui.RoleButton, label)
	if !ok || !b.Focusable || b.Disabled || b.Bounds.W <= 0 || b.Bounds.H <= 0 {
		t.Fatalf("expected an enabled, visible button %q, got %+v", label, b)
	}
	return b.Bounds.X + b.Bounds.W/2, b.Bounds.Y + b.Bounds.H/2
}

func focusPreviewButton(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	for range len(tt.AccessAll()) + 1 {
		if tt.Focused(label) {
			return
		}
		tt.Key(0, ui.KeyTab)
	}
	t.Fatalf("Tab did not reach %q", label)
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
				tt := ui.NewTester(func(c *ui.Context) {
					c.DisableAnimations()
					markdown.ImagePreviewSurface(c, &p)
				}, 900, 850)
				tt.SetLocale("en")
				x, y := previewButtonCenter(t, tt, cmd.label)
				tt.Press(x, y)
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
						tt.Frame()
					}
				case "close":
					p.Close()
				}
				tt.Release(x, y)
				if change == "close" {
					if p.IsOpen() || len(downloads) != 0 || p.Apply(req, item) {
						t.Fatalf("closed opening received the release: downloads=%v", downloads)
					}
					return
				}
				if req != first {
					if !p.IsOpen() || p.Request() != req || len(downloads) != 0 {
						t.Fatalf("release reached replacement: open=%v request=%v downloads=%v", p.IsOpen(), p.Request(), downloads)
					}
					wantPreviewScale(t, tt, "50%")
					if err := tt.Click(cmd.label); err != nil {
						t.Fatal(err)
					}
				}
				if cmd.label == "Close panel" {
					if p.IsOpen() || p.Apply(req, item) {
						t.Fatal("close left the opening live")
					}
					return
				}
				wantPreviewScale(t, tt, scale)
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
				var calls []string
				tt := ui.NewTester(func(c *ui.Context) {
					markdown.ImagePreviewSurface(c, &p, func() {
						name := item.Name
						ui.Button(c, "Use image").OnClick(func() { calls = append(calls, name) })
					})
				}, 900, 850)
				x, y := previewButtonCenter(t, tt, "Use image")
				keyboard := input == "keyboard" || input == "keyboard-after-frame"
				if keyboard {
					focusPreviewButton(t, tt, "Use image")
				} else {
					tt.Press(x, y)
				}
				item.Name = "Final"
				if change == "reopen" {
					p.Open(item)
				} else if !p.Apply(req, item) {
					t.Fatal("current update was rejected")
				}
				if input == "pointer-after-frame" || input == "keyboard-after-frame" {
					tt.Frame()
				}
				if keyboard {
					tt.Key(0, ui.KeySpace)
				} else {
					tt.Release(x, y)
				}
				if change == "reopen" {
					if len(calls) != 0 {
						t.Fatalf("activation reached the replacement: %v", calls)
					}
					focusPreviewButton(t, tt, "Use image")
					tt.Key(0, ui.KeyEnter)
				}
				if len(calls) != 1 || calls[0] != "Final" {
					t.Fatalf("expected one action on updated content, got %v", calls)
				}
			})
		}
	}
}

func wantPreviewScale(t *testing.T, tt *ui.Tester, scale string) {
	t.Helper()
	if !tt.HasText(scale + " · At 100%, one image pixel equals one DIP") {
		t.Fatalf("expected scale %s, got %v", scale, tt.Texts())
	}
}

func TestPreviewFitAndScrollOriginAfterReopen(t *testing.T) {
	item := markdown.MediaItem{Name: "Chart", Picture: ui.NewBitmap(image.NewRGBA(image.Rect(0, 0, 1024, 512)))}
	for _, label := range []string{"Fit", "Back to top left"} {
		t.Run(label, func(t *testing.T) {
			var p markdown.ImagePreview
			p.Open(item)
			tt := ui.NewTester(func(c *ui.Context) {
				c.DisableAnimations()
				markdown.ImagePreviewSurface(c, &p)
			}, 900, 850)
			tt.SetLocale("en")
			x, y := previewButtonCenter(t, tt, label)
			tt.Press(x, y)
			p.Open(item)
			tt.Frame()
			focusPreviewButton(t, tt, "Actual size")
			tt.Key(0, ui.KeyEnter)
			image, ok := tt.AccessByRole(ui.RoleImage, item.Name)
			if !ok {
				t.Fatal("missing preview image")
			}
			tt.Scroll(image.Bounds.X+20, image.Bounds.Y+20, 80, 64)
			sx, sy := p.Scroll.X, p.Scroll.Y
			if sx <= 0 || sy <= 0 {
				t.Fatalf("expected both axes to scroll, got %v, %v", sx, sy)
			}
			tt.Release(x, y)
			wantPreviewScale(t, tt, "100%")
			if p.Scroll.X != sx || p.Scroll.Y != sy {
				t.Fatal("old release reset the current view")
			}
			focusPreviewButton(t, tt, label)
			tt.Key(0, ui.KeySpace)
			if p.Scroll.X != 0 || p.Scroll.Y != 0 {
				t.Fatal("current control did not reset the scroll position")
			}
			if label == "Fit" {
				wantPreviewScale(t, tt, "50%")
			} else {
				wantPreviewScale(t, tt, "100%")
			}
		})
	}
}

func TestPreviewActionsAfterHostChangeNotice(t *testing.T) {
	var p markdown.ImagePreview
	var downloads []string
	item := markdown.MediaItem{
		Name: "Chart", Picture: ui.NewBitmap(image.NewRGBA(image.Rect(0, 0, 1024, 512))),
		OnDownload: func(markdown.MediaRef) { downloads = append(downloads, "original") },
	}
	req := p.Open(item)
	var change func()
	tt := ui.NewTester(func(c *ui.Context) {
		c.DisableAnimations()
		// A host change notice runs after construction and before OnClick.
		host := ui.Box(c).Absolute()
		if change != nil {
			host.SetChanged().OnChange(func() {
				change()
				change = nil
			})
		}
		markdown.ImagePreviewSurface(c, &p)
	}, 900, 850)
	tt.SetLocale("en")
	activate := func(label string, update func()) {
		t.Helper()
		focusPreviewButton(t, tt, label)
		change = update
		tt.Key(0, ui.KeyEnter)
		if change != nil {
			t.Fatal("host change was not delivered")
		}
	}
	apply := func() {
		t.Helper()
		if !p.Apply(req, item) {
			t.Fatal("current update was rejected")
		}
	}
	activate("Download original", func() {
		item.OnDownload = func(markdown.MediaRef) { downloads = append(downloads, "updated") }
		apply()
	})
	if len(downloads) != 1 || downloads[0] != "updated" {
		t.Fatalf("download after update used %v", downloads)
	}
	activate("Zoom in", func() {
		item.Picture = ui.NewBitmap(image.NewRGBA(image.Rect(0, 0, 2048, 1024)))
		apply()
	})
	wantPreviewScale(t, tt, "38%")
	activate("Close panel", func() { req = p.Open(item) })
	if !p.IsOpen() || p.Request() != req {
		t.Fatal("queued close dismissed the new opening")
	}
	activate("Download original", func() {
		item.OnDownload = nil
		apply()
	})
	if len(downloads) != 1 {
		t.Fatalf("withdrawn download still ran: %v", downloads)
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
			tt := ui.NewTester(func(c *ui.Context) { markdown.ImagePreviewSurface(c, &p) }, 900, 850)
			tt.SetLocale("en")
			x, y := previewButtonCenter(t, tt, label)
			tt.Press(x, y)
			item.Picture, item.OnDownload = nil, nil
			if !p.Apply(req, item) {
				t.Fatal("withdrawal was rejected")
			}
			tt.Release(x, y)
			for _, node := range tt.AccessAll() {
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
			tt.Frame()
			wantPreviewScale(t, tt, "50%")
			if _, ok := tt.AccessByRole(ui.RoleImage, "Final"); !ok {
				t.Fatal("restored image was not labeled with the new name")
			}
			if _, ok := tt.AccessByRole(ui.RoleButton, "Show full title: Final"); !ok {
				t.Fatal("preview title was not updated")
			}
			if err := tt.Click("Zoom in"); err != nil {
				t.Fatal(err)
			}
			wantPreviewScale(t, tt, "75%")
			if err := tt.Click("Download original"); err != nil {
				t.Fatal(err)
			}
			if len(refs) != 1 || refs[0] != req.Ref || p.Request() != req {
				t.Fatalf("restored download: refs=%v request=%v", refs, p.Request())
			}
		})
	}
}
