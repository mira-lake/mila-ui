package markdown

import "github.com/egoist/mygo/ui"

// A thumb press belongs to the opening that received it, even if the pointer
// moves after a new opening and before the next layout.
type previewViewport struct {
	motion      ui.ListState
	drag        *previewThumb
	press       bool
	nativePress bool
	sdk         previewNativeScroll
}

type previewThumb struct {
	horizontal         bool
	start, offset      float32
	contentW, contentH float32
}

func previewBar(horizontal bool, box ui.Rect, s *ui.ScrollState, style ui.ScrollbarStyle, rtl bool) ui.Scrollbar {
	bar := ui.Scrollbar{Box: box, Style: style, Horizontal: horizontal}
	// The two native tracks leave the same corner clear when both overflow.
	var corner float32
	if s.MaxX > .5 && s.MaxY > .5 {
		corner = max(0, style.TrackWidth-3)
	}
	if horizontal {
		bar.View, bar.Content, bar.Offset = box.W, box.W+s.MaxX, s.X
		bar.Box.W -= corner
		if rtl {
			bar.Box.X += corner
			bar.Offset = s.MaxX - s.X
		}
	} else {
		bar.View, bar.Content, bar.Offset = box.H, box.H+s.MaxY, s.Y
		bar.Box.H -= corner
		if rtl {
			bar.Box.X -= box.W - style.TrackWidth
		}
	}
	return bar
}

func previewTrackAt(x, y float32, box ui.Rect, s *ui.ScrollState, style ui.ScrollbarStyle, rtl bool) (ui.Scrollbar, float32, bool) {
	for _, horizontal := range [...]bool{false, true} {
		bar := previewBar(horizontal, box, s, style, rtl)
		track, pos := bar.Box, y
		if horizontal {
			track.Y, track.H = track.Y+track.H-style.TrackWidth, style.TrackWidth
			pos = x
		} else {
			track.X, track.W = track.X+track.W-style.TrackWidth, style.TrackWidth
		}
		if bar.Scrolls() && track.Contains(x, y) {
			return bar, pos, true
		}
	}
	return ui.Scrollbar{}, 0, false
}

func (v *previewViewport) bind(c *ui.Context, viewport ui.Element, p *ImagePreview, current func() bool, width, height, viewHeight float32) {
	style, rtl := (ui.ScrollbarStyle{}).Resolve(c.Theme()), c.Direction() == ui.RightToLeft
	viewport.ObserveInput(func(ev ui.InputEvent) {
		if ev.Kind != ui.InputPointerDown || ev.Button != 0 || !current() {
			return
		}
		box := p.Scroll.Bounds(c)
		bar, pos, ok := previewTrackAt(ev.X, ev.Y, ui.Rect{W: box.W, H: box.H}, &p.Scroll, style, rtl)
		if !ok {
			return
		}
		start, length := bar.Thumb()
		onThumb := pos >= start && pos < start+length
		if !bar.Horizontal && previewNativeVertical {
			v.nativePress = true
			if onThumb {
				stopPreviewScroll(&p.Scroll)
			}
			return
		}
		if onThumb {
			start, offset := ev.Y+box.Y, p.Scroll.Y
			if bar.Horizontal {
				start, offset = ev.X+box.X, p.Scroll.X
			}
			v.drag = &previewThumb{
				horizontal: bar.Horizontal, start: start, offset: offset,
				contentW: box.W + p.Scroll.MaxX, contentH: box.H + p.Scroll.MaxY,
			}
			v.press = true
		}
	})
	if previewNativeVertical && height > viewHeight+.5 {
		v.sdk.bind(c, viewport, p, v, width, height)
	}
	catcher := ui.Box(c.Key("picture-thumb")).Absolute().Fill().KeepFocus().AccessHidden(true)
	catcher.HitTest(func(_, _ float32, _ ui.Rect) bool { return v.press && current() })
	catcher.HandleInput(func(ev ui.InputEvent) bool {
		drag := v.drag
		if drag == nil {
			return false
		}
		switch ev.Kind {
		case ui.InputPointerDown:
			v.press = false
			if current() {
				stopPreviewScroll(&p.Scroll)
			}
		case ui.InputPointerUp:
			v.drag = nil
			if ev.Canceled || !current() {
				return true
			}
			fallthrough
		case ui.InputPointerMove:
			if current() {
				drag.move(&p.Scroll, p.Scroll.Bounds(c), ev.X, ev.Y, style, rtl)
			}
		default:
			return false
		}
		return true
	})
	if drag := v.drag; drag != nil {
		h := drag.horizontal
		viewport.ScrollbarAxes(!h, h && !previewNativeVertical)
		catcher.DrawOver(func(painter *ui.Painter, box ui.Rect) {
			bar := previewBar(h, box, &p.Scroll, style, rtl)
			painter.ScrollbarTrack(bar)
			painter.ScrollbarThumb(bar, ui.ScrollbarState{Dragging: true})
		})
	}
}

func (d *previewThumb) move(s *ui.ScrollState, box ui.Rect, x, y float32, style ui.ScrollbarStyle, rtl bool) {
	// Keep the content extent from the press. A resize or an Apply can
	// change the current range while the pointer holds the thumb.
	original := ui.ScrollState{MaxX: max(0, d.contentW-box.W), MaxY: max(0, d.contentH-box.H)}
	bar := previewBar(d.horizontal, ui.Rect{W: box.W, H: box.H}, &original, style, rtl)
	_, thumb := bar.Thumb()
	track, moved, reach, target := bar.Box.H, y+box.Y-d.start, s.MaxY, &s.Y
	if d.horizontal {
		track, moved, reach, target = bar.Box.W, x+box.X-d.start, s.MaxX, &s.X
		if rtl {
			moved = -moved
		}
	}
	// Native thumb dragging reserves two DIPs at either end of the track.
	travel, originalReach := track-4-thumb, bar.Content-bar.View
	if travel > 0 && originalReach > 0 {
		fraction := float64(d.offset)/float64(originalReach) + float64(moved)/float64(travel)
		*target = float32(max(0, min(1, fraction)) * float64(reach))
	}
}

func (p *ImagePreview) resetScroll() {
	if p.viewport != nil {
		p.viewport.motion.ScrollTo(0, ui.Start)
	}
	stopPreviewScroll(&p.Scroll)
	p.Scroll.X, p.Scroll.Y = 0, 0
}

func (p *ImagePreview) retireViewport() {
	if p.viewport != nil {
		p.viewport.motion.ScrollTo(0, ui.Start)
		p.viewport = nil
	}
}
