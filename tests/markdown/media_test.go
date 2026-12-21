package markdown_test

import (
	"fmt"
	"image"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/markdown"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestImagePreviewFitOutsideManualZoomBounds(t *testing.T) {
	for _, width := range []float32{390, 1280} {
		for _, size := range []int{16, 4096} {
			t.Run(fmt.Sprintf("%.0fx844-source-%d", width, size), func(t *testing.T) {
				var p markdown.ImagePreview
				p.Open(markdown.MediaItem{
					Name:    "缩放边界合成图",
					Picture: ui.NewBitmap(image.NewRGBA(image.Rect(0, 0, size, size))),
				})
				mode := theme.AppearanceLight
				if width == 1280 {
					mode = theme.AppearanceDark
				}
				h := testkit.New(t, func() {
					markdown.ImagePreviewSurface(&p)
				}, testkit.WithMode(mode), testkit.WithSize(width, 844))
				h.SetLocale("zh-Hans")
				h.Frame()
				defer func() { p.Dismiss(); h.Frame() }()

				fit := h.MustAccessByRole(ui.RoleImage, "缩放边界合成图")
				blocked, allowed := "放大", "缩小"
				if size == 4096 {
					blocked, allowed = allowed, blocked
				}
				btn := h.MustAccessByRole(ui.RoleButton, blocked)
				h.ClickAt(ui.Point{X: btn.Bounds.X + btn.Bounds.W/2, Y: btn.Bounds.Y + btn.Bounds.H/2})
				after := h.MustAccessByRole(ui.RoleImage, "缩放边界合成图")
				if after.Bounds.W != fit.Bounds.W || after.Bounds.H != fit.Bounds.H {
					t.Fatalf("%s at fit limit changed picture: before=%+v after=%+v", blocked, fit.Bounds, after.Bounds)
				}
				if !btn.Disabled {
					t.Fatal("unavailable zoom direction is not disabled")
				}
				if ui.Untrack(p.Scroll().MaxX) != 0 || ui.Untrack(p.Scroll().MaxY) != 0 {
					t.Fatalf("fit limit introduced overflow: max=(%g,%g)", ui.Untrack(p.Scroll().MaxX), ui.Untrack(p.Scroll().MaxY))
				}
				h.MustClick(allowed)
				after = h.MustAccessByRole(ui.RoleImage, "缩放边界合成图")
				if size == 16 && after.Bounds.W >= fit.Bounds.W || size == 4096 && after.Bounds.W <= fit.Bounds.W {
					t.Fatalf("available %s did not move in its direction: before=%+v after=%+v", allowed, fit.Bounds, after.Bounds)
				}
				h.MustClick("适合")
				after = h.MustAccessByRole(ui.RoleImage, "缩放边界合成图")
				if after.Bounds.W != fit.Bounds.W || after.Bounds.H != fit.Bounds.H {
					t.Fatalf("fit did not restore the picture: before=%+v after=%+v", fit.Bounds, after.Bounds)
				}
			})
		}
	}
}

func TestImagePreviewIdentityAndEvents(t *testing.T) {
	for _, width := range []float32{390, 1280} {
		t.Run(fmt.Sprintf("%.0f", width), func(t *testing.T) {
			picture := ui.NewBitmap(image.NewRGBA(image.Rect(0, 0, 1440, 960)))
			a := markdown.MediaItem{Ref: markdown.MediaRef{Window: "w1", Target: "a", Message: "m", Position: "0"}, Name: "同名.png", Picture: picture}
			b := a
			b.Ref.Position = "1"
			b.Ref.Target = "b"
			var p markdown.ImagePreview
			var pending markdown.MediaRequest
			var downloads []markdown.MediaRef
			current := a

			h := testkit.New(t, func() {
				ui.Button("打开原位置").OnClick(func() { pending = p.Open(current) })
				markdown.ImagePreviewSurface(&p)
			}, testkit.WithMode(theme.AppearanceDark), testkit.WithSize(width, 844))
			h.SetLocale("zh-Hans")
			h.Frame()

			h.Key(0, ui.KeyTab)
			h.Key(0, ui.KeyEnter)
			if !ui.Untrack(p.IsOpen) || ui.Untrack(p.Request).Ref != a.Ref {
				t.Fatal("keyboard did not open original reference")
			}
			current = b
			for range 3 {
				h.Frame()
			}
			if ui.Untrack(p.Request).Ref != a.Ref {
				t.Fatal("rebuild rebound to current object")
			}
			h.MustClick("原尺寸")
			if ui.Untrack(p.Scroll().MaxX) <= 0 || ui.Untrack(p.Scroll().MaxY) <= 0 {
				t.Fatalf("large picture does not overflow: max=(%g,%g)", ui.Untrack(p.Scroll().MaxX), ui.Untrack(p.Scroll().MaxY))
			}
			before := h.MustAccessByRole(ui.RoleDialog, "图片预览")
			img := h.MustAccessByRole(ui.RoleImage, a.Name)
			h.Scroll(ui.Point{X: img.Bounds.X + 24, Y: img.Bounds.Y + 24}, 120, 150)
			h.Frame()
			if ui.Untrack(p.Scroll().X) == 0 && ui.Untrack(p.Scroll().Y) == 0 {
				t.Fatal("pointer wheel did not scroll picture")
			}
			savedX, savedY := ui.Untrack(p.Scroll().X), ui.Untrack(p.Scroll().Y)
			for range 3 {
				h.Frame()
			}
			if ui.Untrack(p.Scroll().X) != savedX || ui.Untrack(p.Scroll().Y) != savedY {
				t.Fatal("ordinary frames lost picture scroll")
			}
			oldMax := ui.Untrack(p.Scroll().MaxX)
			h.MustClick("放大")
			after := h.MustAccessByRole(ui.RoleDialog, "图片预览")
			if before.Bounds != after.Bounds {
				t.Fatal("image zoom enlarged dialog")
			}
			if ui.Untrack(p.Scroll().MaxX) <= oldMax {
				t.Fatal("local zoom did not enlarge scroll content")
			}
			h.MustClick("适合")
			h.Frame()
			if ui.Untrack(p.Scroll().X) != 0 || ui.Untrack(p.Scroll().Y) != 0 {
				t.Fatal("fit did not reset scroll")
			}
			h.Key(0, ui.KeyEscape)
			if ui.Untrack(p.IsOpen) || !h.Focused("打开原位置") {
				t.Fatalf("dismiss/focus restoration failed: open=%v focused=%v", ui.Untrack(p.IsOpen), h.Focused("打开原位置"))
			}
			if p.Apply(pending, a) {
				t.Fatal("dismissed result resurrected preview")
			}
			h.Key(0, ui.KeyEnter)
			if p.Apply(pending, a) {
				t.Fatal("old opening accepted into new object")
			}
			latest := ui.Untrack(p.Request)
			b.OnDownload = func(ref markdown.MediaRef) { downloads = append(downloads, ref) }
			if !p.Apply(latest, b) {
				t.Fatal("valid original result rejected")
			}
			h.Frame()
			h.MustClick("下载原对象")
			if len(downloads) != 1 || downloads[0] != b.Ref {
				t.Fatal("download lost original occurrence")
			}
			p.Invalidate(b.Ref)
			h.Frame()
			if p.Apply(latest, b) || ui.Untrack(p.IsOpen) {
				t.Fatal("invalid window/target revived")
			}
		})
	}
}

func TestMediaCardCallbacks(t *testing.T) {
	var calls []string
	var got []markdown.MediaRef
	var items []markdown.MediaItem
	for _, position := range []string{"first", "second", "repeat"} {
		items = append(items, markdown.MediaItem{
			Ref:      markdown.MediaRef{Message: "m", Position: position},
			Name:     "same.png",
			Source:   position,
			Metadata: "大小未知",
		})
	}
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			for _, item := range items {
				item.Preview = func(ref markdown.MediaRef) { calls = append(calls, "preview"); got = append(got, ref) }
				item.OnDownload = func(ref markdown.MediaRef) { calls = append(calls, "download"); got = append(got, ref) }
				markdown.MediaCard(item).Key(item.Ref.Position)
			}
		})
	}, testkit.WithSize(600, 900))
	h.SetLocale("zh-Hans")
	h.Frame()

	for _, item := range items {
		h.Key(0, ui.KeyTab)
		h.Key(0, ui.KeyTab)
		h.Key(0, ui.KeyEnter)
		h.Key(0, ui.KeyTab)
		h.Key(0, ui.KeySpace)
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
	h := testkit.New(t, func() {
		ui.Column().Children(func() {
			markdown.MediaCard(item)
			markdown.ImagePreviewSurface(&p)
		})
	}, testkit.WithSize(980, 780))
	h.SetLocale("en")
	h.Frame()

	if !h.HasText("Partial content · Caller detail") {
		t.Fatal("media availability or caller detail was lost")
	}
	if _, ok := h.AccessByRole(ui.RoleButton, "Show full name: tile.png"); !ok {
		t.Fatal("missing localized full-name action")
	}
	h.MustClick("Preview thumbnail: tile.png")
	if _, ok := h.AccessByRole(ui.RoleDialog, "Image preview"); !ok {
		t.Fatal("missing localized preview dialog")
	}
	h.MustClick("Actual size")
	if !h.HasText("100% · At 100%, one image pixel equals one DIP") {
		t.Fatal("actual size did not display the localized scale explanation")
	}
	h.MustClick("Download original")
	if downloaded != item.Ref {
		t.Fatalf("download used %v for %v", downloaded, item.Ref)
	}
}

func TestMediaCardFullNameClosesWhenScrolledAway(t *testing.T) {
	scroll := ui.NewScrollState()
	h := testkit.New(t, func() {
		ui.ScrollView().Style(s.Width(400), s.Height(160)).TrackScroll(scroll).Children(func() {
			markdown.MediaCard(markdown.MediaItem{Name: "tile.png"}).Style(s.NoShrink(true))
			ui.Box().Style(s.Height(400), s.NoShrink(true))
		})
	}, testkit.WithSize(480, 320))
	h.SetLocale("en")
	h.Frame()

	const label = "Show full name: tile.png"
	h.MustClick(label)
	if _, ok := h.AccessByRole(ui.RolePopup, ""); !ok {
		t.Fatal("full name did not open")
	}
	scroll.ScrollTo(0, ui.Untrack(scroll.MaxY))
	h.Frame()
	h.Frame()
	if _, ok := h.AccessByRole(ui.RolePopup, ""); ok {
		t.Fatal("full name remained open after its button scrolled out of view")
	}
	scroll.ScrollTo(0, 0)
	h.Frame()
	h.Frame()
	if _, ok := h.AccessByRole(ui.RolePopup, ""); ok {
		t.Fatal("returning to the card reopened the full name")
	}
	h.MustClick(label)
	if _, ok := h.AccessByRole(ui.RolePopup, ""); !ok {
		t.Fatal("the returned button could not reopen the full name")
	}
}

func TestMediaAvailabilityIndependentCapabilities(t *testing.T) {
	for i, label := range []string{"已有内容", "读取中", "内容缺失", "读取失败", "无权限", "不支持预览", "部分内容"} {
		t.Run(label, func(t *testing.T) {
			count := 0
			h := testkit.New(t, func() {
				markdown.MediaCard(markdown.MediaItem{
					Name:         "file.unknown",
					Metadata:     "大小未知",
					Availability: markdown.MediaAvailability(i),
					Detail:       "明确范围",
					OnDownload:   func(markdown.MediaRef) { count++ },
				})
			}, testkit.WithSize(390, 400))
			h.SetLocale("zh-Hans")
			h.Frame()

			if !h.HasText(label+" · 明确范围") || !h.HasText("大小未知") {
				t.Fatal("availability lost")
			}
			h.MustClick("下载")
			if count != 1 {
				t.Fatal("availability incorrectly suppressed explicit download capability")
			}
			if err := h.Click("预览"); err == nil && count != 1 {
				t.Fatal("preview routed to download")
			}
		})
	}
}

func TestPreviewNewWindowRejectsOldWindow(t *testing.T) {
	oldItem := markdown.MediaItem{Ref: markdown.MediaRef{Window: "incarnation-1", Target: "a", Message: "m", Position: "0"}}
	var oldWindow, newWindow markdown.ImagePreview
	old := oldWindow.Open(oldItem)
	oldWindow.Dismiss()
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
	shownSig := ui.NewSignal(&first)
	firstRequest := first.Open(item)

	h := testkit.New(t, func() {
		ui.DynamicOn(shownSig.Get, func(p *markdown.ImagePreview) {
			if p != nil {
				markdown.ImagePreviewSurface(p)
			}
		})
	}, testkit.WithSize(500, 420))
	h.Frame()

	secondRequest := second.Open(item)
	shownSig.Set(&second)
	h.Frame()
	if ui.Untrack(first.IsOpen) || first.Apply(firstRequest, item) || !ui.Untrack(second.IsOpen) {
		t.Fatal("replacing the mounted preview did not retire its previous owner")
	}
	shownSig.Set(nil)
	h.Frame()
	h.Frame()
	if ui.Untrack(second.IsOpen) || second.Apply(secondRequest, item) {
		t.Fatal("unmounting the surface left its preview receipt live")
	}
}

func TestPreviewRetiresWhenSurfaceBecomesInactive(t *testing.T) {
	for _, cause := range []string{"window hidden", "disabled ancestor", "hidden ancestor"} {
		t.Run(cause, func(t *testing.T) {
			item := markdown.MediaItem{Ref: markdown.MediaRef{Window: "window", Target: "target"}}
			var preview markdown.ImagePreview
			disabledSig := ui.NewSignal(false)
			hiddenSig := ui.NewSignal(false)
			request := preview.Open(item)

			h := testkit.New(t, func() {
				ui.Column().Disabled(disabledSig).Hidden(hiddenSig).Children(func() {
					markdown.ImagePreviewSurface(&preview)
				})
			}, testkit.WithSize(500, 420))
			h.SetLocale("zh-Hans")
			h.Frame()

			switch cause {
			case "window hidden":
				h.SetWindowHidden(true)
			case "disabled ancestor":
				disabledSig.Set(true)
			case "hidden ancestor":
				hiddenSig.Set(true)
			}
			h.Frame()
			h.Frame()
			if ui.Untrack(preview.IsOpen) || preview.Apply(request, item) {
				t.Fatal("inactive preview still accepted a result")
			}
			disabledSig.Set(false)
			hiddenSig.Set(false)
			h.SetWindowHidden(false)
			h.Frame()
			if _, ok := h.AccessByRole(ui.RoleDialog, "图片预览"); ok {
				t.Fatal("inactive preview returned without another open")
			}
		})
	}
}

func TestMediaAndPreviewNeverFlushDuringDraw(t *testing.T) {
	pic := ui.NewBitmap(image.NewRGBA(image.Rect(0, 0, 128, 64)))
	var p markdown.ImagePreview
	item := markdown.MediaItem{
		Ref:        markdown.MediaRef{Position: "p-draw"},
		Name:       "Diagram.png",
		Picture:    pic,
		Preview:    func(markdown.MediaRef) {},
		OnDownload: func(markdown.MediaRef) {},
	}
	p.Open(item)

	disSig := ui.NewSignal(false)
	probeSig := ui.NewSignal(0)
	inPaint := false
	armProbe := false
	flushedInDraw := 0
	watchRuns := 0
	slotClicks := 0
	var (
		batchAsync *ui.Async[int]
		batchSrc   *ui.AsyncSource[int]
		beforeBox  ui.Element
		afterBox   ui.Element
	)

	h := testkit.New(t, func() {
		batchAsync, batchSrc = ui.NewAsyncSource[int]()
		batchSrc.Resolve(1)
		ui.Watch(probeSig.Get, func(_, _ int) {
			watchRuns++
			if inPaint {
				flushedInDraw++
			}
		})
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Disabled(disSig).Children(func() {
			beforeBox = ui.Box().Style(s.Width(1), s.Height(1)).Draw(func(_ *ui.Painter, _ ui.Rect) {
				inPaint = true
				if armProbe {
					probeSig.Set(probeSig.Peek() + 1)
				}
			})
			markdown.MediaCard(item)
			markdown.ImagePreviewSurface(&p, func() {
				ui.Button("Inspect asset").OnClick(func() { slotClicks++ })
			})
			afterBox = ui.Box().Style(s.Width(1), s.Height(1)).Draw(func(_ *ui.Painter, _ ui.Rect) {
				inPaint = false
			})
		})
	}, testkit.WithSize(900, 850), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()

	// Exercise the suppressed-slot recovery path inside ImagePreviewSurface's paint callback:
	// press the caller action, synchronously disable the ancestor before release, then
	// re-enable and paint inside an outer reactive batch so any ui.Flush() called
	// mid-Draw would immediately drain probeSig's watcher while inPaint is true.
	pt := previewButtonCenter(t, h, "Inspect asset")
	h.Press(pt, 0)
	disSig.Set(true)
	h.Release(pt)
	disSig.Set(false)

	runsBefore := watchRuns
	batchSrc.OnRetry(func() {
		armProbe = true
		if beforeBox.Valid() {
			beforeBox.Repaint()
		}
		if afterBox.Valid() {
			afterBox.Repaint()
		}
		h.Frame()
		inPaint = false
		armProbe = false
	})
	ui.Refresh(batchAsync)
	h.Frame()

	if watchRuns <= runsBefore {
		t.Fatalf("probe watcher did not run after batched paint (before=%d after=%d)", runsBefore, watchRuns)
	}
	if flushedInDraw != 0 {
		t.Fatalf("MediaCard / ImagePreviewSurface triggered %d reactive flushes during Draw", flushedInDraw)
	}
	h.MustClick("Inspect asset")
	if slotClicks != 1 {
		t.Fatalf("caller slot did not recover after re-enabling: clicks=%d", slotClicks)
	}
}
