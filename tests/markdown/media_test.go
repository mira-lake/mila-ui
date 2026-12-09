package markdown_test

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/markdown"
	"github.com/mira-lake/mila-ui/ui/theme"
	"image"
	"testing"
)

func TestImagePreviewFitOutsideManualZoomBounds(t *testing.T) {
	for _, width := range []int{390, 1280} {
		for _, size := range []int{16, 4096} {
			t.Run(fmt.Sprintf("%dx%d-source-%d", width, 844, size), func(t *testing.T) {
				var p markdown.ImagePreview
				p.Open(markdown.MediaItem{
					Name:    "缩放边界合成图",
					Picture: ui.NewBitmap(image.NewRGBA(image.Rect(0, 0, size, size))),
				})
				tt := ui.NewTester(func(c *ui.Context) {
					c.SetTheme(theme.Theme(width == 1280))
					markdown.ImagePreviewSurface(c, &p)
				}, width, 844)
				defer func() { p.Close(); tt.Frame() }()
				fit, ok := tt.AccessByRole(ui.RoleImage, "缩放边界合成图")
				if !ok {
					t.Fatal("fit picture absent")
				}
				blocked, allowed := "放大", "缩小"
				if size == 4096 {
					blocked, allowed = allowed, blocked
				}
				button, ok := tt.AccessByRole(ui.RoleButton, blocked)
				if !ok {
					t.Fatal("zoom action absent")
				}
				// A pointer press at the limit must not reverse direction or
				// turn a fully visible fit into overflowing content.
				tt.ClickAt(button.Bounds.X+button.Bounds.W/2, button.Bounds.Y+button.Bounds.H/2)
				after, _ := tt.AccessByRole(ui.RoleImage, "缩放边界合成图")
				if after.Bounds.W != fit.Bounds.W || after.Bounds.H != fit.Bounds.H {
					t.Fatalf("%s at fit limit changed picture: before=%+v after=%+v", blocked, fit.Bounds, after.Bounds)
				}
				if !button.Disabled {
					t.Fatal("unavailable zoom direction is not disabled")
				}
				if p.Scroll.MaxX != 0 || p.Scroll.MaxY != 0 {
					t.Fatalf("fit limit introduced overflow: %+v", p.Scroll)
				}
				if err := tt.Click(allowed); err != nil {
					t.Fatal(err)
				}
				after, _ = tt.AccessByRole(ui.RoleImage, "缩放边界合成图")
				if size == 16 && after.Bounds.W >= fit.Bounds.W || size == 4096 && after.Bounds.W <= fit.Bounds.W {
					t.Fatalf("available %s did not move in its direction: before=%+v after=%+v", allowed, fit.Bounds, after.Bounds)
				}
				if err := tt.Click("适合"); err != nil {
					t.Fatal(err)
				}
				after, _ = tt.AccessByRole(ui.RoleImage, "缩放边界合成图")
				if after.Bounds.W != fit.Bounds.W || after.Bounds.H != fit.Bounds.H {
					t.Fatalf("fit did not restore the picture: before=%+v after=%+v", fit.Bounds, after.Bounds)
				}
			})
		}
	}
}

func TestImagePreviewIdentityAndEvents(t *testing.T) {
	for _, width := range []int{390, 1280} {
		t.Run(fmt.Sprint(width), func(t *testing.T) {
			picture := ui.NewBitmap(image.NewRGBA(image.Rect(0, 0, 1440, 960)))
			a := markdown.MediaItem{Ref: markdown.MediaRef{Window: "w1", Target: "a", Message: "m", Position: "0"}, Name: "同名.png", Picture: picture}
			b := a
			b.Ref.Position = "1"
			b.Ref.Target = "b"
			var p markdown.ImagePreview
			var pending markdown.MediaRequest
			var downloads []markdown.MediaRef
			current := a
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(true))
				ui.Button(c, "打开原位置").OnClick(func() { pending = p.Open(current) })
				markdown.ImagePreviewSurface(c, &p)
			}, width, 844)
			tt.Key(0, ui.KeyTab)
			tt.Key(0, ui.KeyEnter)
			if !p.IsOpen() || p.Request().Ref != a.Ref {
				t.Fatal("keyboard did not open original reference")
			}
			current = b
			for range 3 {
				tt.Frame()
			}
			if p.Request().Ref != a.Ref {
				t.Fatal("rebuild rebound to current object")
			}
			if err := tt.Click("原尺寸"); err != nil {
				t.Fatal(err)
			}
			if p.Scroll.MaxX <= 0 || p.Scroll.MaxY <= 0 {
				t.Fatalf("large picture does not overflow: %+v", p.Scroll)
			}
			before, ok := tt.AccessByRole(ui.RoleDialog, "图片预览")
			if !ok {
				t.Fatal("no modal")
			}
			// Scroll over the image body rather than changing the enclosing window.
			tt.Scroll(float32(width)/2, 520, 120, 150)
			tt.Frame()
			if p.Scroll.X == 0 && p.Scroll.Y == 0 {
				t.Fatal("pointer wheel did not scroll picture")
			}
			savedX, savedY := p.Scroll.X, p.Scroll.Y
			for range 3 {
				tt.Frame()
			}
			if p.Scroll.X != savedX || p.Scroll.Y != savedY {
				t.Fatal("ordinary rebuild lost picture scroll")
			}
			oldMax := p.Scroll.MaxX
			if err := tt.Click("放大"); err != nil {
				t.Fatal(err)
			}
			after, _ := tt.AccessByRole(ui.RoleDialog, "图片预览")
			if before.Bounds != after.Bounds {
				t.Fatal("image zoom enlarged dialog")
			}
			if p.Scroll.MaxX <= oldMax {
				t.Fatal("local zoom did not enlarge scroll content")
			}
			if err := tt.Click("适合"); err != nil {
				t.Fatal(err)
			}
			if p.Scroll.X != 0 || p.Scroll.Y != 0 {
				t.Fatal("fit did not reset scroll")
			}
			tt.Key(0, ui.KeyEscape)
			if p.IsOpen() || !tt.Focused("打开原位置") {
				t.Fatal("dismiss/focus restoration failed")
			}
			if p.Apply(pending, a) {
				t.Fatal("dismissed result resurrected preview")
			}
			tt.Key(0, ui.KeyEnter)
			if p.Apply(pending, a) {
				t.Fatal("old opening accepted into new object")
			}
			latest := p.Request()
			b.OnDownload = func(ref markdown.MediaRef) { downloads = append(downloads, ref) }
			if !p.Apply(latest, b) {
				t.Fatal("valid original result rejected")
			}
			tt.Frame()
			if err := tt.Click("下载原对象"); err != nil {
				t.Fatal(err)
			}
			if len(downloads) != 1 || downloads[0] != b.Ref {
				t.Fatal("download lost original occurrence")
			}
			p.Invalidate(b.Ref)
			tt.Frame()
			if p.Apply(latest, b) || p.IsOpen() {
				t.Fatal("invalid window/target revived")
			}
		})
	}
}

func TestMediaCardCallbacks(t *testing.T) {
	var calls []string
	var got []markdown.MediaRef
	items := []markdown.MediaItem{}
	for _, position := range []string{"first", "second", "repeat"} {
		items = append(items, markdown.MediaItem{Ref: markdown.MediaRef{Message: "m", Position: position}, Name: "same.png", Source: position, Metadata: "大小未知"})
	}
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Fill().Children(func() {
			for _, item := range items {
				item.Preview = func(ref markdown.MediaRef) { calls = append(calls, "preview"); got = append(got, ref) }
				item.OnDownload = func(ref markdown.MediaRef) { calls = append(calls, "download"); got = append(got, ref) }
				c.Key(item.Ref)
				markdown.MediaCard(c, item)
			}
		})
	}, 600, 900)
	// Each card's native Tab sequence: full name, preview, download.
	for _, item := range items {
		tt.Key(0, ui.KeyTab)
		tt.Key(0, ui.KeyTab)
		tt.Key(0, ui.KeyEnter)
		tt.Key(0, ui.KeyTab)
		tt.Key(0, ui.KeySpace)
		if len(got) < 2 || got[len(got)-1] != item.Ref || got[len(got)-2] != item.Ref {
			t.Fatalf("wrong occurrence: %v", got)
		}
	}
	if len(calls) != 6 {
		t.Fatalf("action count: %v", calls)
	}
	for i := range calls {
		if calls[i] != []string{"preview", "download"}[i%2] {
			t.Fatal("download and preview crossed")
		}
	}
}

func TestMediaCardAndPreviewFollowLocale(t *testing.T) {
	var p markdown.ImagePreview
	var downloaded markdown.MediaRef
	item := markdown.MediaItem{
		Ref: markdown.MediaRef{Window: "w", Target: "image"}, Name: "tile.png",
		Availability: markdown.MediaPartial, Detail: "Caller detail",
		Picture:    ui.NewBitmap(image.NewRGBA(image.Rect(0, 0, 2048, 1024))),
		OnDownload: func(ref markdown.MediaRef) { downloaded = ref },
	}
	item.Preview = func(markdown.MediaRef) { p.Open(item) }
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Children(func() {
			markdown.MediaCard(c, item)
			markdown.ImagePreviewSurface(c, &p)
		})
	}, 980, 780)
	tt.SetLocale("en")
	if !tt.HasText("Partial content · Caller detail") {
		t.Fatal("media availability or caller detail was lost")
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "Show full name: tile.png"); !ok {
		t.Fatal("missing localized full-name action")
	}
	if err := tt.Click("Preview thumbnail: tile.png"); err != nil {
		t.Fatal(err)
	}
	if _, ok := tt.AccessByRole(ui.RoleDialog, "Image preview"); !ok {
		t.Fatal("missing localized preview dialog")
	}
	if err := tt.Click("Actual size"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("100% · At 100%, one image pixel equals one DIP") {
		t.Fatal("actual size did not display the localized scale explanation")
	}
	if err := tt.Click("Download original"); err != nil || downloaded != item.Ref {
		t.Fatalf("download used %v for %v: %v", downloaded, item.Ref, err)
	}
}

func TestMediaCardFullNameClosesWhenScrolledAway(t *testing.T) {
	var scroll ui.ScrollState
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Scroll(c).Size(400, 160).TrackScroll(&scroll).Children(func() {
			markdown.MediaCard(c, markdown.MediaItem{Name: "tile.png"}).Shrink(0)
			ui.Box(c).Height(400).Shrink(0)
		})
	}, 480, 320)
	tt.SetLocale("en")
	const label = "Show full name: tile.png"
	if err := tt.Click(label); err != nil {
		t.Fatal(err)
	}
	if _, ok := tt.AccessByRole(ui.RolePopup, ""); !ok {
		t.Fatal("full name did not open")
	}
	scroll.Y = scroll.MaxY
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RolePopup, ""); ok {
		t.Fatal("full name remained open after its button scrolled out of view")
	}
	scroll.Y = 0
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RolePopup, ""); ok {
		t.Fatal("returning to the card reopened the full name")
	}
	if err := tt.Click(label); err != nil {
		t.Fatal(err)
	}
	if _, ok := tt.AccessByRole(ui.RolePopup, ""); !ok {
		t.Fatal("the returned button could not reopen the full name")
	}
}

func TestMediaAvailabilityIndependentCapabilities(t *testing.T) {
	for i, label := range []string{"已有内容", "读取中", "内容缺失", "读取失败", "无权限", "不支持预览", "部分内容"} {
		t.Run(label, func(t *testing.T) {
			count := 0
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(false))
				markdown.MediaCard(c, markdown.MediaItem{Name: "file.unknown", Metadata: "大小未知", Availability: markdown.MediaAvailability(i), Detail: "明确范围", OnDownload: func(markdown.MediaRef) { count++ }})
			}, 390, 400)
			if !tt.HasText(label+" · 明确范围") || !tt.HasText("大小未知") {
				t.Fatal("availability lost")
			}
			if err := tt.Click("下载"); err != nil {
				t.Fatal(err)
			}
			if count != 1 {
				t.Fatal("availability incorrectly suppressed explicit download capability")
			}
			if err := tt.Click("预览"); err == nil && count != 1 {
				t.Fatal("preview routed to download")
			}
		})
	}
}

func TestPreviewNewWindowRejectsOldWindow(t *testing.T) {
	oldItem := markdown.MediaItem{Ref: markdown.MediaRef{Window: "incarnation-1", Target: "a", Message: "m", Position: "0"}}
	var oldWindow, newWindow markdown.ImagePreview
	old := oldWindow.Open(oldItem)
	oldWindow.Close()
	newItem := oldItem
	newItem.Ref.Window = "incarnation-2"
	current := newWindow.Open(newItem)
	if newWindow.Apply(old, oldItem) || oldWindow.Apply(old, oldItem) {
		t.Fatal("closed window reply revived or hit replacement window")
	}
	if !newWindow.Apply(current, newItem) {
		t.Fatal("replacement window result rejected")
	}
}

func TestPreviewRejectsOtherOwnerOfSameOccurrence(t *testing.T) {
	item := markdown.MediaItem{Ref: markdown.MediaRef{Window: "window", Target: "target", Message: "message", Position: "first"}, Name: "original"}
	var first, second markdown.ImagePreview
	firstRequest, secondRequest := first.Open(item), second.Open(item)
	item.Name = "loaded"
	if second.Apply(firstRequest, item) || first.Apply(secondRequest, item) {
		t.Fatal("a different preview accepted the same occurrence's receipt")
	}
	if !first.Apply(firstRequest, item) || !second.Apply(secondRequest, item) {
		t.Fatal("the original previews rejected their own receipts")
	}
}

func TestPreviewRetiresReplacedAndUnmountedOwner(t *testing.T) {
	item := markdown.MediaItem{Ref: markdown.MediaRef{Window: "window", Target: "target"}}
	var first, second markdown.ImagePreview
	shown := &first
	firstRequest := first.Open(item)
	tt := ui.NewTester(func(c *ui.Context) {
		if shown != nil {
			markdown.ImagePreviewSurface(c.Key("preview"), shown)
		}
	}, 500, 420)
	secondRequest := second.Open(item)
	shown = &second
	tt.Frame()
	if first.IsOpen() || first.Apply(firstRequest, item) || !second.IsOpen() {
		t.Fatal("replacing the mounted preview did not retire its previous owner")
	}
	shown = nil
	tt.Frame()
	tt.Frame()
	if second.IsOpen() || second.Apply(secondRequest, item) {
		t.Fatal("unmounting the surface left its preview receipt live")
	}
}

func TestPreviewRetiresWhenSurfaceBecomesInactive(t *testing.T) {
	for _, cause := range []string{"window hidden", "disabled ancestor", "hidden ancestor"} {
		t.Run(cause, func(t *testing.T) {
			item := markdown.MediaItem{Ref: markdown.MediaRef{Window: "window", Target: "target"}}
			var preview markdown.ImagePreview
			disabled, hidden := false, false
			request := preview.Open(item)
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Column(c).Disabled(disabled).Hidden(hidden).Children(func() {
					markdown.ImagePreviewSurface(c, &preview)
				})
			}, 500, 420)
			switch cause {
			case "window hidden":
				tt.SetWindowHidden(true)
			case "disabled ancestor":
				disabled = true
			case "hidden ancestor":
				hidden = true
			}
			tt.Frame()
			if preview.IsOpen() || preview.Apply(request, item) {
				t.Fatal("inactive preview still accepted a result")
			}
			disabled, hidden = false, false
			tt.SetWindowHidden(false)
			tt.Frame()
			if _, ok := tt.AccessByRole(ui.RoleDialog, "图片预览"); ok {
				t.Fatal("inactive preview returned without another open")
			}
		})
	}
}
