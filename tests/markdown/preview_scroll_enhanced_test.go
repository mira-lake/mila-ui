//go:build mila_enhanced

package markdown_test

import (
	"image"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/markdown"
)

func TestPreviewScrollNotificationBelongsToOpening(t *testing.T) {
	var p markdown.ImagePreview
	item := markdown.MediaItem{Name: "Chart", Picture: ui.NewBitmap(image.NewRGBA(image.Rect(0, 0, 1024, 512)))}
	var calls []string
	p.Scroll.UserScroll = func(ui.ConsumedScroll) { calls = append(calls, "first") }
	p.Open(item)
	tt := ui.NewTester(func(c *ui.Context) { markdown.ImagePreviewSurface(c, &p) }, 900, 850)
	tt.SetLocale("en")
	actual := func() (float32, float32) {
		t.Helper()
		if err := tt.Click("Actual size"); err != nil {
			t.Fatal(err)
		}
		img, ok := tt.AccessByRole(ui.RoleImage, item.Name)
		if !ok {
			t.Fatal("missing image")
		}
		return img.Bounds.X + 32, img.Bounds.Y + 32
	}
	x, y := actual()
	tt.Scroll(x, y, 60, 70)
	p.Scroll.ScrollTo(160, 180, ui.Animation{Duration: time.Second})
	tt.Frame()
	tt.Advance(120 * time.Millisecond)
	if !p.Scroll.Scrolling() {
		t.Fatal("expected an ongoing programmatic scroll")
	}
	p.Scroll.UserScroll = func(ui.ConsumedScroll) { calls = append(calls, "second") }
	p.Open(item)
	tt.Scroll(x, y, 70, 75)
	if len(calls) != 1 || calls[0] != "first" || p.Scroll.Y != 0 {
		t.Fatalf("old input reached the replacement: calls=%v y=%g", calls, p.Scroll.Y)
	}
	x, y = actual()
	tt.Scroll(x, y, 60, 70)
	p.Close()
	tt.Scroll(x, y, 25, 30)
	if len(calls) != 2 || calls[1] != "second" {
		t.Fatalf("scroll notifications after replacement and close: %v", calls)
	}
}

func TestPreviewScrollUsesLiveNotificationAndReadingAnchor(t *testing.T) {
	var p markdown.ImagePreview
	item := markdown.MediaItem{Name: "Chart", Picture: ui.NewBitmap(image.NewRGBA(image.Rect(0, 0, 1024, 768)))}
	req := p.Open(item)
	var configure func()
	var bounds ui.Rect
	tt := ui.NewTester(func(c *ui.Context) {
		c.DisableAnimations()
		markdown.ImagePreviewSurface(c, &p)
		bounds = p.Scroll.Bounds(c)
		if configure != nil {
			configure()
			configure = nil
		}
	}, 900, 850)
	tt.SetLocale("en")
	if err := tt.Click("Actual size"); err != nil {
		t.Fatal(err)
	}
	p.Scroll.UserScroll = func(ui.ConsumedScroll) { t.Error("called the superseded scroll notification") }
	anchor := &ui.ScrollReadAnchor{Found: true}
	var calls int
	configure = func() {
		p.Scroll.ReadAnchor = anchor
		p.Scroll.UserScroll = func(e ui.ConsumedScroll) {
			calls++
			if p.Scroll.Y != e.Y || p.Scroll.X != 30 || e.Y != 45 || p.Scroll.ReadAnchor != nil {
				t.Errorf("notification observed offset (%g,%g), event %+v, anchor %p", p.Scroll.X, p.Scroll.Y, e, p.Scroll.ReadAnchor)
			}
			p.Scroll.X = 80
			p.Scroll.ReadAnchor = anchor
			p.Scroll.UserScroll = nil
		}
	}
	tt.Frame()
	if p.Scroll.ReadAnchor != anchor || anchor.Found {
		t.Fatal("layout did not resolve the reading anchor installed after construction")
	}
	item.Metadata = "Updated"
	if !p.Apply(req, item) {
		t.Fatal("current content update was rejected")
	}
	tt.Scroll(bounds.X+24, bounds.Y+24, 30, 45)
	if calls != 1 || p.Scroll.X != 80 || p.Scroll.Y != 45 || p.Scroll.ReadAnchor != anchor || p.Scroll.UserScroll != nil {
		t.Fatalf("callback changes after layout: calls=%d offset=(%g,%g) anchor=%p", calls, p.Scroll.X, p.Scroll.Y, p.Scroll.ReadAnchor)
	}
	tt.Scroll(bounds.X+24, bounds.Y+24, 10, 15)
	if calls != 1 || p.Scroll.X != 90 || p.Scroll.Y != 60 || p.Scroll.ReadAnchor != anchor {
		t.Fatalf("wheel after notification was removed: calls=%d offset=(%g,%g) anchor=%p", calls, p.Scroll.X, p.Scroll.Y, p.Scroll.ReadAnchor)
	}
}

func TestPreviewWheelStepUsesCurrentNotification(t *testing.T) {
	var p markdown.ImagePreview
	item := markdown.MediaItem{Name: "Chart", Picture: ui.NewBitmap(image.NewRGBA(image.Rect(0, 0, 1024, 768)))}
	req := p.Open(item)
	var box ui.Rect
	tt := ui.NewTester(func(c *ui.Context) {
		markdown.ImagePreviewSurface(c, &p)
		box = p.Scroll.Bounds(c)
	}, 900, 850)
	tt.SetLocale("en")
	if err := tt.Click("Actual size"); err != nil {
		t.Fatal(err)
	}
	var first ui.ConsumedScroll
	p.Scroll.UserScroll = func(e ui.ConsumedScroll) { first = e }
	tt.Wheel(box.X+40, box.Y+40, 30, 60)
	if first.Source != "wheel" || first.Sequence == 0 || first.ToY != 60 {
		t.Fatalf("notch started with %+v", first)
	}
	if !p.Apply(req, item) {
		t.Fatal("current update was rejected")
	}
	var steps int
	p.Scroll.UserScroll = func(e ui.ConsumedScroll) {
		steps++
		if e.Source != "wheel-step" || e.Sequence != first.Sequence || e.Y <= first.Y || e.Y != p.Scroll.Y {
			t.Errorf("wheel step %+v with caller offset %g", e, p.Scroll.Y)
		}
		p.Open(item)
		p.Scroll.UserScroll = func(e ui.ConsumedScroll) { t.Errorf("retired wheel notified the new opening: %+v", e) }
	}
	tt.Advance(60 * time.Millisecond)
	tt.Advance(time.Second)
	if steps != 1 || p.Request() == req || p.Scroll.X != 0 || p.Scroll.Y != 0 {
		t.Fatalf("reopened from wheel notification: steps=%d, offset=(%g,%g)", steps, p.Scroll.X, p.Scroll.Y)
	}
}

func TestPreviewScrollBoundaryReachesDialogBody(t *testing.T) {
	for _, tc := range []struct {
		name        string
		press, tick bool
	}{
		{name: "precise"},
		{name: "notch", tick: true},
		{name: "precise during thumb press", press: true},
		{name: "notch during thumb press", press: true, tick: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var p markdown.ImagePreview
			p.Open(markdown.MediaItem{Name: "Chart", Picture: ui.NewBitmap(image.NewRGBA(image.Rect(0, 0, 1024, 768)))})
			var marker ui.Handle
			var window *ui.Context
			var reveal bool
			tt := ui.NewTester(func(c *ui.Context) {
				window = c
				c.DisableAnimations()
				markdown.ImagePreviewSurface(c, &p, func() {
					ui.Box(c).Size(16, 470).Bind(&marker)
				})
				if reveal {
					reveal = false
					c.Resolve(p.Scroll.Handle).ScrollIntoView()
				}
			}, 900, 850)
			tt.SetLocale("en")
			reveal = true
			tt.Frame()
			focusPreviewButton(t, tt, "Actual size")
			tt.Key(0, ui.KeyEnter)
			reveal = true
			tt.Frame()
			r := p.Scroll.Bounds(window)
			x, y := r.X+r.W-4, r.Y+16
			if tc.press {
				tt.Press(x, y)
			}
			before := marker.Bounds(window).Y
			if tc.tick {
				tt.Wheel(x, y, 0, -45)
				tt.Advance(200 * time.Millisecond)
			} else {
				tt.Scroll(x, y, 0, -45)
			}
			if p.Scroll.Y != 0 || p.Scroll.UserScroll != nil || marker.Bounds(window).Y <= before {
				t.Fatalf("upward wheel at image start: image=%g body marker=%g to %g", p.Scroll.Y, before, marker.Bounds(window).Y)
			}
			if tc.press {
				tt.Release(x, y)
			}
		})
	}
}

func TestPreviewScrollbarUsesCurrentNotification(t *testing.T) {
	var p markdown.ImagePreview
	item := markdown.MediaItem{Name: "Chart", Picture: ui.NewBitmap(image.NewRGBA(image.Rect(0, 0, 1024, 768)))}
	first := p.Open(item)
	var r ui.Rect
	tt := ui.NewTester(func(c *ui.Context) {
		c.DisableAnimations()
		markdown.ImagePreviewSurface(c, &p)
		r = p.Scroll.Bounds(c)
	}, 900, 850)
	tt.SetLocale("en")
	if err := tt.Click("Actual size"); err != nil {
		t.Fatal(err)
	}
	x, y := r.X+r.W-4, r.Y+16
	tt.Press(x, y)
	var calls int
	var last uint64
	handler := func(e ui.ConsumedScroll) {
		calls++
		if e.Source != "scrollbar" || e.Sequence <= last || e.Y <= e.FromY || e.Y != p.Scroll.Y || p.Scroll.ReadAnchor != nil {
			t.Errorf("scrollbar notification %+v, binding y=%g anchor=%p", e, p.Scroll.Y, p.Scroll.ReadAnchor)
		}
		last = e.Sequence
	}
	p.Scroll.ReadAnchor = &ui.ScrollReadAnchor{}
	p.Scroll.UserScroll = handler
	if !p.Apply(first, item) {
		t.Fatal("current content update was rejected")
	}
	tt.Move(x, y+25)
	p.Scroll.UserScroll = nil
	tt.Move(x, y+50)
	if calls != 1 || p.Scroll.Y <= 0 {
		t.Fatalf("live drag with a removed notification: calls=%d y=%g", calls, p.Scroll.Y)
	}
	p.Scroll.UserScroll = handler
	tt.Move(x, y+65)
	if calls != 2 {
		t.Fatalf("restored notification called %d times", calls)
	}
	p.Close()
	saved := p.Scroll.Y
	tt.Move(x, y+80)
	tt.Release(x, y+80)
	if calls != 2 || p.Scroll.Y != saved {
		t.Fatalf("closed scrollbar delivered input: calls=%d y=%g want %g", calls, p.Scroll.Y, saved)
	}
}
