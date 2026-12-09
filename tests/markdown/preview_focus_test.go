package markdown_test

import (
	"image"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/markdown"
)

func TestPreviewReplacementDismissalReturnsFocus(t *testing.T) {
	for _, dismissal := range []string{"Escape", "Close panel", "backdrop", "backdrop-after-frame"} {
		t.Run(dismissal, func(t *testing.T) {
			var p markdown.ImagePreview
			item := markdown.MediaItem{Name: "Chart", Ref: markdown.MediaRef{Position: "one"}, Picture: ui.NewBitmap(image.NewRGBA(image.Rect(0, 0, 48, 48)))}
			calls := 0
			item.OnDownload = func(markdown.MediaRef) { calls++ }
			tt := ui.NewTester(func(c *ui.Context) {
				c.DisableAnimations()
				ui.Button(c, "Previous")
				ui.Button(c, "Open chart").OnClick(func() { p.Open(item) })
				markdown.ImagePreviewSurface(c, &p)
			}, 900, 850)
			tt.SetLocale("en")
			focusPreviewButton(t, tt, "Open chart")
			tt.Key(0, ui.KeyEnter)
			focusPreviewButton(t, tt, "Download original")
			backdrop := dismissal == "backdrop" || dismissal == "backdrop-after-frame"
			if backdrop {
				tt.Press(10, 10)
			}
			old := p.Request()
			item.Name = "Updated chart"
			req := p.Open(item)
			if dismissal == "backdrop-after-frame" {
				tt.Frame()
			}
			if backdrop {
				tt.Release(10, 10)
			} else if dismissal == "Escape" {
				tt.Key(0, ui.KeyEscape)
			} else {
				tt.Key(0, ui.KeySpace) // Sent to the previously focused button.
			}
			if calls != 0 || !p.IsOpen() || p.Request() != req || p.Apply(old, item) {
				t.Fatalf("old input affected the replacement: calls=%d open=%v", calls, p.IsOpen())
			}
			var dialogs, images int
			for _, node := range tt.AccessAll() {
				switch node.Role {
				case ui.RoleDialog:
					dialogs++
				case ui.RoleImage:
					images++
					if node.Name != item.Name {
						t.Fatalf("old image is accessible: %q", node.Name)
					}
				}
				tt.Key(0, ui.KeyTab)
				if tt.Focused("Previous") || tt.Focused("Open chart") {
					t.Fatal("Tab moved outside the preview")
				}
			}
			if dialogs != 1 || images != 1 {
				t.Fatalf("expected one preview of the new image, got %d dialogs and %d images", dialogs, images)
			}
			focusPreviewButton(t, tt, "Download original")
			tt.Key(0, ui.KeyEnter)
			if calls != 1 {
				t.Fatalf("fresh keyboard download called %d times", calls)
			}
			switch dismissal {
			case "Escape":
				tt.Key(0, ui.KeyEscape)
			case "Close panel":
				focusPreviewButton(t, tt, dismissal)
				tt.Key(0, ui.KeySpace)
			case "backdrop", "backdrop-after-frame":
				tt.ClickAt(10, 10)
			}
			if p.Request().Generation == req.Generation {
				t.Fatal("dismissal kept the previous request generation")
			}
			if p.IsOpen() || p.Apply(req, item) || !tt.Focused("Open chart") {
				t.Fatalf("dismissal: open=%v opener focused=%v", p.IsOpen(), tt.Focused("Open chart"))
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
			tt := ui.NewTester(func(c *ui.Context) {
				markdown.ImagePreviewSurface(c, &p)
			}, 900, 850)
			tt.SetLocale("en")
			if err := tt.Click("Show full title: Chart"); err != nil {
				t.Fatal(err)
			}
			if change == "reopen" {
				p.Open(item)
			}
			tt.KeyDown(ui.KeyEscape)
			if change == "reopen" {
				tt.KeyRepeat(0, ui.KeyEscape)
			}
			tt.KeyUp(ui.KeyEscape)
			if !p.IsOpen() {
				t.Fatal("Escape dismissed the image preview")
			}
			tt.Key(0, ui.KeyEscape)
			if p.IsOpen() {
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
			tt := ui.NewTester(func(c *ui.Context) {
				c.DisableAnimations()
				markdown.ImagePreviewSurface(c, &p, func() {
					if target == "body" {
						ui.Box(c).Size(70, 950)
					}
				})
			}, 900, 850)
			tt.SetLocale("en")
			top, ok := tt.Find(item.Source)
			if !ok || top.H <= 0 {
				t.Fatal("body is not visible")
			}
			x, y := top.X+8, top.Y+5
			if target != "body" {
				if err := tt.Click("Actual size"); err != nil {
					t.Fatal(err)
				}
				img, ok := tt.AccessByRole(ui.RoleImage, item.Name)
				if !ok || p.Scroll.MaxX <= 0 || p.Scroll.MaxY <= 0 {
					t.Fatal("image has no scrollable viewport")
				}
				x, y = img.Bounds.X+20, img.Bounds.Y+20
			}
			if target == "picture removed" {
				item.Picture = nil
			}
			req := p.Open(item)
			tt.Scroll(x, y, 84, 95)
			after, ok := tt.Find(item.Source)
			if !ok || after != top || p.Scroll.X != 0 || p.Scroll.Y != 0 || p.Request() != req || !p.IsOpen() {
				t.Fatalf("scroll crossed openings: body=%v image=(%g,%g)", after, p.Scroll.X, p.Scroll.Y)
			}
			if target == "body" {
				tt.Scroll(x, y, 0, 95)
				if now, _ := tt.Find(item.Source); now == top {
					t.Fatal("new body did not respond to scrolling")
				}
			}
		})
	}
}

func TestPreviewRetainsCallerScrollBinding(t *testing.T) {
	var p markdown.ImagePreview
	var window *ui.Context
	item := markdown.MediaItem{Name: "Chart", Picture: ui.NewBitmap(image.NewRGBA(image.Rect(0, 0, 1024, 512)))}
	p.Open(item)
	tt := ui.NewTester(func(c *ui.Context) {
		window = c
		c.DisableAnimations()
		markdown.ImagePreviewSurface(c, &p)
	}, 900, 850)
	tt.SetLocale("en")
	if err := tt.Click("Actual size"); err != nil {
		t.Fatal(err)
	}
	if r := p.Scroll.Bounds(window); r.W <= 0 || r.H <= 0 {
		t.Fatalf("caller scroll handle has no viewport: %v", r)
	}
	p.Scroll.X, p.Scroll.Y = 60, 70
	tt.Frame()
	if p.Scroll.X != 60 || p.Scroll.Y != 70 {
		t.Fatalf("caller scroll position was lost: (%g,%g)", p.Scroll.X, p.Scroll.Y)
	}
	p.Scroll.ScrollTo(110, 120, ui.Smooth)
	tt.Frame()
	if p.Scroll.X != 110 || p.Scroll.Y != 120 || p.Scroll.Scrolling() {
		t.Fatalf("caller ScrollTo did not settle: (%g,%g)", p.Scroll.X, p.Scroll.Y)
	}
	p.Scroll.ScrollTo(200, 220, ui.Smooth)
	p.Open(item)
	tt.Frame()
	if p.Scroll.X != 0 || p.Scroll.Y != 0 || p.Scroll.Scrolling() {
		t.Fatalf("replacement inherited the pending scroll: (%g,%g)", p.Scroll.X, p.Scroll.Y)
	}
}

func TestPreviewScrollUpdatesDuringLayoutAndInput(t *testing.T) {
	for _, route := range []string{"offsets", "ScrollTo"} {
		t.Run(route, func(t *testing.T) {
			var p markdown.ImagePreview
			p.Open(markdown.MediaItem{Name: "Chart", Picture: ui.NewBitmap(image.NewRGBA(image.Rect(0, 0, 1024, 768)))})
			var pending, observe bool
			var atEntry [2]float32
			var bounds ui.Rect
			tt := ui.NewTester(func(c *ui.Context) {
				if observe {
					observe = false
					atEntry = [2]float32{p.Scroll.X, p.Scroll.Y}
				}
				c.DisableAnimations()
				markdown.ImagePreviewSurface(c, &p)
				bounds = p.Scroll.Bounds(c)
				if pending {
					pending = false
					if route == "offsets" {
						p.Scroll.X, p.Scroll.Y = 60, 70
					} else {
						p.Scroll.ScrollTo(60, 70, ui.Smooth)
					}
				}
			}, 900, 850)
			tt.SetLocale("en")
			if err := tt.Click("Actual size"); err != nil {
				t.Fatal(err)
			}
			pending = true
			for frame := range 2 {
				tt.Frame()
				if p.Scroll.X != 60 || p.Scroll.Y != 70 || p.Scroll.Scrolling() {
					t.Fatalf("frame %d after host scroll: (%g,%g)", frame, p.Scroll.X, p.Scroll.Y)
				}
			}
			observe = true
			tt.Scroll(bounds.X+40, bounds.Y+40, 25, 35)
			if atEntry != [2]float32{85, 105} || p.Scroll.X != 85 || p.Scroll.Y != 105 {
				t.Fatalf("wheel at view entry %v, after layout (%g,%g)", atEntry, p.Scroll.X, p.Scroll.Y)
			}
		})
	}
}

func TestPreviewProgrammaticScrollStopsOnWheelAndReopen(t *testing.T) {
	var p markdown.ImagePreview
	item := markdown.MediaItem{Name: "Chart", Picture: ui.NewBitmap(image.NewRGBA(image.Rect(0, 0, 1000, 800)))}
	p.Open(item)
	tt := ui.NewTester(func(c *ui.Context) { markdown.ImagePreviewSurface(c, &p) }, 900, 850)
	tt.SetLocale("en")
	if err := tt.Click("Actual size"); err != nil {
		t.Fatal(err)
	}
	img, ok := tt.AccessByRole(ui.RoleImage, item.Name)
	if !ok {
		t.Fatal("missing image")
	}
	startGlide := func() {
		t.Helper()
		p.Scroll.ScrollTo(160, 180, ui.Animation{Duration: 900 * time.Millisecond})
		tt.Frame()
		tt.Advance(120 * time.Millisecond)
		if !p.Scroll.Scrolling() {
			t.Fatal("expected an ongoing programmatic scroll")
		}
	}
	startGlide()
	tt.Scroll(img.Bounds.X+45, img.Bounds.Y+45, 35, 28)
	x, y := p.Scroll.X, p.Scroll.Y
	tt.Advance(time.Second)
	if p.Scroll.Scrolling() || p.Scroll.X != x || p.Scroll.Y != y {
		t.Fatalf("wheel stopped at (%g,%g), viewport continued to (%g,%g)", x, y, p.Scroll.X, p.Scroll.Y)
	}
	startGlide()
	p.Open(item)
	tt.Frame()
	if err := tt.Click("Actual size"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if p.Scroll.Scrolling() || p.Scroll.X != 0 || p.Scroll.Y != 0 {
		t.Fatalf("replacement inherited a moving viewport: (%g,%g)", p.Scroll.X, p.Scroll.Y)
	}
}

func TestPreviewWheelContinuationBelongsToOpening(t *testing.T) {
	for _, route := range []string{"apply", "close", "reopen", "remove picture"} {
		t.Run(route, func(t *testing.T) {
			var p markdown.ImagePreview
			item := markdown.MediaItem{Name: "Chart", Picture: ui.NewBitmap(image.NewRGBA(image.Rect(0, 0, 1024, 768)))}
			req := p.Open(item)
			var box ui.Rect
			var record bool
			var atEntry [2]float32
			tt := ui.NewTester(func(c *ui.Context) {
				if record {
					atEntry, record = [2]float32{p.Scroll.X, p.Scroll.Y}, false
				}
				markdown.ImagePreviewSurface(c, &p)
				box = p.Scroll.Bounds(c)
			}, 900, 850)
			tt.SetLocale("en")
			if err := tt.Click("Actual size"); err != nil {
				t.Fatal(err)
			}
			tt.Wheel(box.X+45, box.Y+45, 50, 90)
			switch route {
			case "apply":
				item.Metadata = "Updated"
				if !p.Apply(req, item) {
					t.Fatal("current content update was rejected")
				}
			case "close":
				tt.Advance(24 * time.Millisecond)
				p.Close()
			case "reopen":
				item.Picture = nil
				p.Open(item)
			case "remove picture":
				item.Picture = nil
				if !p.Apply(req, item) {
					t.Fatal("picture removal was rejected")
				}
			}
			before := [2]float32{p.Scroll.X, p.Scroll.Y}
			record = true
			tt.Advance(60 * time.Millisecond)
			tt.Frame()
			if route == "apply" {
				if atEntry[0] <= before[0] || atEntry[1] <= before[1] {
					t.Fatalf("wheel step at view entry %v, before %v", atEntry, before)
				}
				tt.Advance(time.Second)
				if p.Scroll.X != 50 || p.Scroll.Y != 90 || p.Scroll.Scrolling() {
					t.Fatalf("wheel after Apply: (%g,%g)", p.Scroll.X, p.Scroll.Y)
				}
			} else if atEntry != before || [2]float32{p.Scroll.X, p.Scroll.Y} != before || p.Scroll.Scrolling() {
				t.Fatalf("retired wheel: before %v, view entry %v, after (%g,%g)", before, atEntry, p.Scroll.X, p.Scroll.Y)
			}
		})
	}
}

func TestPreviewScrollbarCaptureAndRepaint(t *testing.T) {
	for _, horizontal := range []bool{false, true} {
		name := "vertical"
		if horizontal {
			name = "horizontal"
		}
		t.Run(name, func(t *testing.T) {
			var p markdown.ImagePreview
			item := markdown.MediaItem{Name: "Chart", Picture: ui.NewBitmap(image.NewRGBA(image.Rect(0, 0, 1024, 768)))}
			p.Open(item)
			var box ui.Rect
			var builds, paints int
			var record bool
			var atEntry [2]float32
			tt := ui.NewTester(func(c *ui.Context) {
				builds++
				if record {
					atEntry, record = [2]float32{p.Scroll.X, p.Scroll.Y}, false
				}
				c.DisableAnimations()
				markdown.ImagePreviewSurface(c, &p, func() {
					ui.Box(c).Size(8, 8).Draw(func(painter *ui.Painter, _ ui.Rect) {
						paints++
						painter.AnimationFrameRate(30)
					})
				})
				box = p.Scroll.Bounds(c)
			}, 900, 850)
			tt.SetLocale("en")
			if err := tt.Click("Actual size"); err != nil {
				t.Fatal(err)
			}
			x, y, dx, dy := box.X+box.W-4, box.Y+16, float32(0), float32(50)
			if horizontal {
				x, y, dx, dy = box.X+16, box.Y+box.H-4, 50, 0
			}
			tt.Press(x, y)
			record = true
			tt.Move(x+dx, y+dy)
			if atEntry == [2]float32{} || atEntry != [2]float32{p.Scroll.X, p.Scroll.Y} {
				t.Fatalf("drag at view entry %v, after layout (%g,%g)", atEntry, p.Scroll.X, p.Scroll.Y)
			}
			tt.Advance(100 * time.Millisecond)
			beforeBuild, beforePaint := builds, paints
			p.Scroll.X, p.Scroll.Y = 60, 70
			tt.Advance(100 * time.Millisecond)
			if tt.Image().Bounds().Empty() || builds != beforeBuild || paints == beforePaint ||
				p.Scroll.X != 60 || p.Scroll.Y != 70 {
				t.Fatalf("repaint during drag: builds +%d paints +%d offset (%g,%g)", builds-beforeBuild, paints-beforePaint, p.Scroll.X, p.Scroll.Y)
			}
			item.Picture = nil
			next := p.Open(item)
			tt.Move(x+dx*2, y+dy*2)
			tt.Release(x+dx*2, y+dy*2)
			if !p.IsOpen() || p.Request() != next || p.Scroll.X != 0 || p.Scroll.Y != 0 {
				t.Fatalf("retired thumb moved the next opening to (%g,%g)", p.Scroll.X, p.Scroll.Y)
			}
		})
	}
}
