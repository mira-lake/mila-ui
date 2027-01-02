package imageviewer

import (
	"math"
	"strconv"
	"time"
	"weak"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/imagecore"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	flightExitDuration = 210 * time.Millisecond
	scrimEnterDuration = 220 * time.Millisecond
	scrimExitDuration  = 190 * time.Millisecond
	openFlightDuration = 300 * time.Millisecond

	minFramedImageSpan = float32(16)
)

func liveImageSource(src ui.ImageSource) ui.ImageSource {
	if !hasValidImage(src) {
		return nil
	}
	return src
}

type flightHandle struct {
	gen               uint64
	ctxWeak           weak.Pointer[ui.Context]
	scrimOpacity      *ui.Animated
	flightX           *ui.Animated
	flightY           *ui.Animated
	flightScale       *ui.Animated
	flightOpacity     *ui.Animated
	widthAnim         *ui.Animated
	panXAnim          *ui.Animated
	panYAnim          *ui.Animated
	fitWSig           *ui.Signal[float32]
	fitHSig           *ui.Signal[float32]
	centerXSig        *ui.Signal[float32]
	centerYSig        *ui.Signal[float32]
	hasImageSig       *ui.Signal[bool]
	srcSig            *ui.Signal[ui.ImageSource]
	paintRev          *ui.Signal[uint64]
	outerEl           ui.Element
	layout            imagecore.StageLayout
	item              Item
	contentRev        uint64
	svgRasterSrc      *ui.SVG
	svgRasterPW       int
	svgRasterPH       int
	svgGestureActive  bool
	svgGesturePending bool
	svgSettleCancel   func()
	onSourceResized   func(ui.ImageSource)
	resizePostPending bool
	exitStarted       bool
	openedFlight      bool
	openPosted        bool
	alive             bool
}

func (f *flightHandle) currentShown() (shownW, shownH, panX, panY float32) {
	if f == nil {
		return 0, 0, 0, 0
	}
	shownW = f.widthAnim.Peek()
	imgW := f.layout.ImageW
	imgH := f.layout.ImageH
	if imagecore.ValidImageSize(imgW, imgH) && shownW > 0 {
		shownH = shownW * (imgH / imgW)
	}
	return shownW, shownH, f.panXAnim.Peek(), f.panYAnim.Peek()
}

func (f *flightHandle) currentImageRect(dpiScale float32) imagecore.Rect {
	if f == nil || !f.hasImageSig.Peek() {
		return imagecore.Rect{}
	}
	w, h, px, py := f.currentShown()
	return f.layout.ScreenImageRect(w, h, px, py, f.flightX.Peek(), f.flightY.Peek(), f.flightScale.Peek(), dpiScale)
}

func (f *flightHandle) toInnerPoint(px, py float32) (float32, float32) {
	if f == nil || !f.alive {
		return px, py
	}
	return f.layout.FlightToInnerPoint(px, py, f.flightX.Peek(), f.flightY.Peek(), f.flightScale.Peek())
}

func (f *flightHandle) cancelSVGSettle() {
	if f == nil {
		return
	}
	if f.svgSettleCancel != nil {
		f.svgSettleCancel()
		f.svgSettleCancel = nil
	}
}

func (f *flightHandle) markSVGZoomGesture() {
	if f == nil || !f.alive {
		return
	}
	if _, ok := f.item.Image.(*ui.SVG); ok {
		f.svgGesturePending = true
	}
}

// svgLogicalTargetSpan returns the pan-invariant logical target span (DIPs)
// used by both paintSVGSafe and the post-gesture settle timer so raster cache
// keys never depend on device-pixel snapping of translated drawRect edges.
func (f *flightHandle) svgLogicalTargetSpan() (wantW, wantH float32) {
	tw := f.widthAnim.Target()
	if !(tw > 0) {
		tw = f.widthAnim.Peek()
	}
	if !(tw > 0) || !imagecore.ValidImageSize(f.layout.ImageW, f.layout.ImageH) {
		return 0, 0
	}
	return tw, tw * (f.layout.ImageH / f.layout.ImageW)
}

func (f *flightHandle) armSVGSettle() {
	if f == nil || !f.alive {
		return
	}
	f.cancelSVGSettle()
	c := f.ctxWeak.Value()
	if c == nil {
		return
	}
	f.svgSettleCancel = c.After(theme.DurationFast, func() {
		f.svgSettleCancel = nil
		if !f.alive || f.exitStarted {
			return
		}
		f.svgGestureActive = false
		svg, ok := f.item.Image.(*ui.SVG)
		if !ok || svg == nil || !f.layout.HasImage {
			return
		}
		scale := float32(1)
		if cx := f.ctxWeak.Value(); cx != nil {
			if sc := cx.Scale().Peek(); sc > 0 {
				scale = sc
			}
		}
		wantW, wantH := f.svgLogicalTargetSpan()
		if !(wantW > 0) || !(wantH > 0) {
			return
		}
		pw, ph := imagecore.SVGRasterSize(wantW, wantH, scale, 0, 0, false)
		if f.svgRasterSrc != svg || f.svgRasterPW != pw || f.svgRasterPH != ph {
			if f.outerEl.Valid() {
				f.outerEl.Repaint()
			}
		}
	})
}

func (f *flightHandle) isViewportAnimating() bool {
	if f == nil || !f.alive || !f.layout.HasImage {
		return false
	}
	return f.widthAnim.Peek() != f.widthAnim.Target() ||
		f.panXAnim.Peek() != f.panXAnim.Target() ||
		f.panYAnim.Peek() != f.panYAnim.Target()
}

func (f *flightHandle) freezeViewport() (shownW, shownH, panX, panY float32) {
	shownW, shownH, panX, panY = f.currentShown()
	f.widthAnim.Jump(shownW)
	f.panXAnim.Jump(panX)
	f.panYAnim.Jump(panY)
	return shownW, shownH, panX, panY
}

func triggerMotionFor(layout imagecore.StageLayout, item Item, shownW, shownH, panX, panY float32) imagecore.FlightMotion {
	if !layout.HasImage {
		return imagecore.FlightMotion{}
	}
	var trigRect imagecore.Rect
	if item.Trigger != nil {
		trigRect = toCoreRect(item.Trigger.Bounds())
	}
	return layout.FlightMotion(shownW, shownH, panX, panY, trigRect)
}

func (f *flightHandle) triggerMotion() imagecore.FlightMotion {
	if f == nil || !f.alive || !f.layout.HasImage {
		return imagecore.FlightMotion{}
	}
	shownW, shownH, panX, panY := f.currentShown()
	return triggerMotionFor(f.layout, f.item, shownW, shownH, panX, panY)
}

func (f *flightHandle) jumpAll() {
	if f == nil || !f.alive {
		return
	}
	f.scrimOpacity.Jump(f.scrimOpacity.Target())
	f.flightX.Jump(f.flightX.Target())
	f.flightY.Jump(f.flightY.Target())
	f.flightScale.Jump(f.flightScale.Target())
	f.flightOpacity.Jump(f.flightOpacity.Target())
	f.widthAnim.Jump(f.widthAnim.Target())
	f.panXAnim.Jump(f.panXAnim.Target())
	f.panYAnim.Jump(f.panYAnim.Target())
}

func (f *flightHandle) stopAll() {
	if f == nil {
		return
	}
	f.scrimOpacity.Stop()
	f.flightX.Stop()
	f.flightY.Stop()
	f.flightScale.Stop()
	f.flightOpacity.Stop()
	f.widthAnim.Stop()
	f.panXAnim.Stop()
	f.panYAnim.Stop()
}

func (f *flightHandle) updateOpen(layout imagecore.StageLayout, item Item, contentRev uint64, panX, panY float32, immediate, reduceMotion bool) {
	if f == nil || !f.alive {
		return
	}
	prevTargetW := f.layout.TargetW
	prevImg := f.item.Image
	paintChanged := f.layout != layout || prevImg != item.Image || f.contentRev != contentRev
	f.layout = layout
	f.item = item
	f.contentRev = contentRev
	if nextSrc := liveImageSource(item.Image); nextSrc != f.srcSig.Peek() {
		f.srcSig.Set(nextSrc)
	}
	if prevImg != item.Image {
		f.cancelSVGSettle()
		f.svgGestureActive = false
		f.svgGesturePending = false
		f.svgRasterSrc = nil
		f.svgRasterPW = 0
		f.svgRasterPH = 0
	} else if f.svgGesturePending {
		f.svgGesturePending = false
		if _, ok := item.Image.(*ui.SVG); ok {
			f.svgGestureActive = true
			f.armSVGSettle()
		}
	} else if layout.TargetW != prevTargetW {
		f.cancelSVGSettle()
		f.svgGestureActive = false
	}
	f.fitWSig.Set(layout.FitW)
	f.fitHSig.Set(layout.FitH)
	f.centerXSig.Set(layout.CenterX)
	f.centerYSig.Set(layout.CenterY)
	f.hasImageSig.Set(layout.HasImage)
	if paintChanged {
		f.paintRev.Set(f.paintRev.Peek() + 1)
	}

	if reduceMotion {
		f.scrimOpacity.Jump(1)
		f.flightX.Jump(0)
		f.flightY.Jump(0)
		f.flightScale.Jump(1)
		f.flightOpacity.Jump(1)
	}
	if !layout.HasImage {
		f.widthAnim.Jump(0)
		f.panXAnim.Jump(0)
		f.panYAnim.Jump(0)
		return
	}
	if reduceMotion || immediate {
		f.widthAnim.Jump(layout.TargetW)
		f.panXAnim.Jump(panX)
		f.panYAnim.Jump(panY)
		return
	}
	zoomAnim := ui.Animation{Duration: theme.DurationNormal, Ease: ui.EaseOut}
	if f.widthAnim.Target() != layout.TargetW {
		f.widthAnim.Animate(layout.TargetW, zoomAnim)
	}
	if f.panXAnim.Target() != panX {
		f.panXAnim.Animate(panX, zoomAnim)
	}
	if f.panYAnim.Target() != panY {
		f.panYAnim.Animate(panY, zoomAnim)
	}
}

func (f *flightHandle) startOpenFlight(reduceMotion, keepScrim bool) {
	if f == nil || !f.alive || f.openedFlight {
		return
	}
	f.openedFlight = true
	if reduceMotion {
		f.scrimOpacity.Jump(1)
		f.flightX.Jump(0)
		f.flightY.Jump(0)
		f.flightScale.Jump(1)
		f.flightOpacity.Jump(1)
		return
	}
	if keepScrim {
		f.scrimOpacity.Jump(1)
	} else {
		f.scrimOpacity.Jump(0)
		f.scrimOpacity.Animate(1, ui.Animation{Duration: scrimEnterDuration, Ease: ui.EaseOut, NonMotion: true})
	}
	if !f.layout.HasImage {
		f.flightX.Jump(0)
		f.flightY.Jump(0)
		f.flightScale.Jump(1)
		f.flightOpacity.Jump(1)
		return
	}
	if delta := f.triggerMotion(); delta.HasTrigger {
		openSpring := ui.Animation{Spring: ui.SpringOptions{Duration: openFlightDuration, Bounce: 0}}
		f.flightX.Jump(delta.EnterX)
		f.flightY.Jump(delta.EnterY)
		f.flightScale.Jump(delta.EnterScale)
		f.flightOpacity.Jump(0.92)
		f.flightX.Animate(0, openSpring)
		f.flightY.Animate(0, openSpring)
		f.flightScale.Animate(1, openSpring)
		f.flightOpacity.Animate(1, ui.Animation{Duration: openFlightDuration, Ease: ui.EaseOut, NonMotion: true})
		return
	}
	openSpring := ui.Animation{Spring: ui.SpringOptions{Duration: theme.DurationSlow, Bounce: 0}}
	f.flightX.Jump(0)
	f.flightY.Jump(0)
	f.flightScale.Jump(0.94)
	f.flightOpacity.Jump(0)
	f.flightScale.Animate(1, openSpring)
	f.flightOpacity.Animate(1, ui.Animation{Duration: theme.DurationSlow, Ease: ui.EaseOut, NonMotion: true})
}

func (f *flightHandle) plannedExitDuration() time.Duration {
	if f == nil || !f.alive || !f.layout.HasImage {
		return scrimExitDuration
	}
	if delta := f.triggerMotion(); delta.HasTrigger {
		return flightExitDuration
	}
	return max(scrimExitDuration, theme.DurationNormal)
}

func (f *flightHandle) startExit() time.Duration {
	if f == nil || !f.alive {
		return scrimExitDuration
	}
	if f.exitStarted {
		return f.plannedExitDuration()
	}
	f.exitStarted = true
	f.cancelSVGSettle()
	f.svgGestureActive = false
	f.svgGesturePending = false
	f.scrimOpacity.Animate(0, ui.Animation{Duration: scrimExitDuration, Ease: ui.EaseOut, NonMotion: true})
	if !f.layout.HasImage {
		f.flightOpacity.Jump(0)
		return scrimExitDuration
	}
	// Freeze in-flight zoom/pan animations before computing exit deltas so the
	// inner viewport stays fixed while flying back to the trigger.
	f.freezeViewport()
	if delta := f.triggerMotion(); delta.HasTrigger {
		exitAnim := ui.Animation{Duration: flightExitDuration, Ease: ui.EaseOut}
		exitFade := ui.Animation{Duration: flightExitDuration, Ease: ui.EaseOut, NonMotion: true}
		f.flightX.Animate(delta.ExitX, exitAnim)
		f.flightY.Animate(delta.ExitY, exitAnim)
		f.flightScale.Animate(delta.ExitScale, exitAnim)
		f.flightOpacity.Animate(0, exitFade)
		return flightExitDuration
	}
	exitAnim := ui.Animation{Duration: theme.DurationNormal, Ease: ui.EaseOut}
	exitFade := ui.Animation{Duration: theme.DurationNormal, Ease: ui.EaseOut, NonMotion: true}
	f.flightScale.Animate(0.95, exitAnim)
	f.flightOpacity.Animate(0, exitFade)
	return max(scrimExitDuration, theme.DurationNormal)
}

func paintBitmapRegion(p *ui.Painter, bmp *ui.Bitmap, drawRect, visBounds ui.Rect, scale float32) {
	bw, bh := bmp.Size()
	if bw <= 0 || bh <= 0 || !(drawRect.W > 0) || !(drawRect.H > 0) {
		return
	}
	dx0 := imagecore.SnapDevicePixel(drawRect.X * scale)
	dy0 := imagecore.SnapDevicePixel(drawRect.Y * scale)
	dx1 := imagecore.SnapDevicePixel((drawRect.X + drawRect.W) * scale)
	dy1 := imagecore.SnapDevicePixel((drawRect.Y + drawRect.H) * scale)
	if dx1 <= dx0 {
		cx := imagecore.SnapDevicePixel((drawRect.X + drawRect.W*0.5) * scale)
		dx0, dx1 = cx, cx+1
	}
	if dy1 <= dy0 {
		cy := imagecore.SnapDevicePixel((drawRect.Y + drawRect.H*0.5) * scale)
		dy0, dy1 = cy, cy+1
	}

	bx0 := float32(math.Floor(float64(visBounds.X * scale)))
	by0 := float32(math.Floor(float64(visBounds.Y * scale)))
	bx1 := float32(math.Ceil(float64((visBounds.X + visBounds.W) * scale)))
	by1 := float32(math.Ceil(float64((visBounds.Y + visBounds.H) * scale)))

	vx0 := max(dx0, bx0)
	vy0 := max(dy0, by0)
	vx1 := min(dx1, bx1)
	vy1 := min(dy1, by1)
	if vx1 <= vx0 || vy1 <= vy0 {
		return
	}

	dw := dx1 - dx0
	dh := dy1 - dy0
	src := ui.Rect{
		X: (vx0 - dx0) / dw * float32(bw),
		Y: (vy0 - dy0) / dh * float32(bh),
		W: (vx1 - vx0) / dw * float32(bw),
		H: (vy1 - vy0) / dh * float32(bh),
	}
	dst := ui.Rect{
		X: vx0 / scale,
		Y: vy0 / scale,
		W: (vx1 - vx0) / scale,
		H: (vy1 - vy0) / scale,
	}
	p.ImageRegion(bmp, src, dst)
}

func (f *flightHandle) paintSVGSafe(p *ui.Painter, svg *ui.SVG, drawRect ui.Rect, scale float32) {
	if svg == nil || !(drawRect.W > 0) || !(drawRect.H > 0) {
		return
	}
	var pw, ph int
	// Freeze the already-cached raster dimensions throughout exit flight so
	// dismissing right after a continuous gesture never pays a full refine
	// rasterization while fading out.
	if f.exitStarted && f.svgRasterSrc == svg && f.svgRasterPW > 0 && f.svgRasterPH > 0 {
		pw, ph = f.svgRasterPW, f.svgRasterPH
	} else {
		wantW, wantH := f.svgLogicalTargetSpan()
		if !(wantW > 0) || !(wantH > 0) {
			wantW, wantH = drawRect.W, drawRect.H
		}
		cachedW, cachedH := 0, 0
		if f.svgRasterSrc == svg {
			cachedW, cachedH = f.svgRasterPW, f.svgRasterPH
		}
		pw, ph = imagecore.SVGRasterSize(wantW, wantH, scale, cachedW, cachedH, f.svgGestureActive)
		if pw <= 0 || ph <= 0 {
			return
		}
		f.svgRasterSrc = svg
		f.svgRasterPW = pw
		f.svgRasterPH = ph
	}

	// Rasterize at exact integer device pixels from origin (0, 0) so panning
	// never perturbs snapped width/height by +-1 px and aspect scaling uses the
	// actual rasterized dimensions rather than pre-round floats.
	rasterBox := ui.Rect{W: float32(pw) / scale, H: float32(ph) / scale}
	sx := drawRect.W / rasterBox.W
	sy := drawRect.H / rasterBox.H
	p.Transform(ui.Matrix{A: sx, D: sy, X: drawRect.X, Y: drawRect.Y}, func() {
		p.Image(svg, rasterBox, ui.FillBox)
	})
}

func (f *flightHandle) drawImage(p *ui.Painter, tok *theme.Tokens) {
	if !f.alive || !f.layout.HasImage {
		return
	}
	src := f.item.Image
	if !hasValidImage(src) {
		return
	}
	// If an in-place Bitmap.Update changed the source dimensions without an
	// explicit State.Apply, post a geometry resync outside Draw so stage
	// bounds and upgrade scaling stay accurate.
	if !f.exitStarted && f.onSourceResized != nil && !f.resizePostPending {
		if liveW, liveH := ui.ImageSize(src); liveW != f.layout.ImageW || liveH != f.layout.ImageH {
			f.resizePostPending = true
			if cx := f.ctxWeak.Value(); cx != nil {
				cx.Post(func() {
					f.resizePostPending = false
					if f.alive && !f.exitStarted && f.onSourceResized != nil {
						f.onSourceResized(src)
					}
				})
			}
		}
	}
	shownW, shownH, panX, panY := f.currentShown()
	if !(shownW > 0) || !(shownH > 0) {
		return
	}
	fx := f.flightX.Peek()
	fy := f.flightY.Peek()
	fs := f.flightScale.Peek()
	if !(fs > 0) {
		return
	}
	scale := p.Scale()
	if !(scale > 0) {
		scale = 1
	}

	layout := f.layout
	painted := layout.PaintedImageRect(shownW, shownH, panX, panY, scale)
	if !(painted.W > 0) || !(painted.H > 0) {
		return
	}
	drawRect := ui.Rect{
		X: painted.X,
		Y: painted.Y,
		W: painted.W,
		H: painted.H,
	}

	minScreen := min(drawRect.W*fs, drawRect.H*fs)
	media := mediaTokens(tok)
	bw := theme.BorderWidthBase
	showFrame := minScreen >= minFramedImageSpan
	imgRadius := float32(0)
	if showFrame {
		imgRadius = theme.OuterRadius(tok.Radius.Panel, 2)
		if layout.ImageOverflows(shownW, shownH) {
			imgRadius = tok.Radius.Small
		}
		if maxR := minScreen * 0.25; imgRadius > maxR {
			imgRadius = maxR
		}
	}

	winW, winH := layout.WindowW, layout.WindowH
	inFlight := fx != 0 || fy != 0 || fs != 1
	visBounds := ui.Rect{X: 0, Y: 0, W: winW, H: winH}
	if inFlight {
		visBounds = ui.Rect{
			X: layout.CenterX + (-layout.CenterX-fx)/fs,
			Y: layout.CenterY + (-layout.CenterY-fy)/fs,
			W: winW / fs,
			H: winH / fs,
		}
	}

	paintBody := func() {
		var frameRect ui.Rect
		var frameRadius float32
		if showFrame {
			frameRect = ui.Rect{
				X: drawRect.X - bw,
				Y: drawRect.Y - bw,
				W: drawRect.W + 2*bw,
				H: drawRect.H + 2*bw,
			}
			frameRadius = theme.OuterRadius(imgRadius, bw)
			media.Shadow.Modal.Paint(p, frameRect, frameRadius)
		}

		// Canvas matte matches the full image bounds behind transparent regions.
		p.Fill(drawRect, media.Surface.Base, imgRadius)

		needClip := imgRadius > 0 && (drawRect.X+imgRadius > visBounds.X ||
			drawRect.X+drawRect.W-imgRadius < visBounds.X+visBounds.W ||
			drawRect.Y+imgRadius > visBounds.Y ||
			drawRect.Y+drawRect.H-imgRadius < visBounds.Y+visBounds.H)

		paintContent := func() {
			switch s := src.(type) {
			case *ui.Bitmap:
				paintBitmapRegion(p, s, drawRect, visBounds, scale)
			case *ui.SVG:
				f.paintSVGSafe(p, s, drawRect, scale)
			default:
				p.Image(src, drawRect, ui.FillBox)
			}
		}
		if needClip {
			p.Clip(drawRect, imgRadius, paintContent)
		} else {
			paintContent()
		}

		// Frame border sits strictly outside drawRect so 1:1 content is never shrunk.
		if showFrame {
			p.Border(frameRect, media.Border.ControlInset, bw, frameRadius)
		}
	}

	if inFlight {
		m := ui.Matrix{
			A: fs,
			D: fs,
			X: layout.CenterX*(1-fs) + fx,
			Y: layout.CenterY*(1-fs) + fy,
		}
		p.Transform(m, paintBody)
		return
	}
	paintBody()
}

func (vc *viewerController) mountFlightLayer(gen uint64) {
	layout := vc.peekLayout()
	item := vc.peekItem()
	panX, panY := vc.state.core.Pan()
	reduceMotion := vc.effectiveReducedSig.Peek()
	mountingExit := !vc.wantModalOpen
	keepScrim := vc.scrimVisible && !mountingExit

	initScrim := float32(1)
	initFX, initFY, initFScale, initFOpacity := float32(0), float32(0), float32(1), float32(1)
	if !reduceMotion && !mountingExit {
		if !keepScrim {
			initScrim = 0
		}
		if layout.HasImage {
			if delta := triggerMotionFor(layout, item, layout.TargetW, layout.TargetH, panX, panY); delta.HasTrigger {
				initFX, initFY, initFScale, initFOpacity = delta.EnterX, delta.EnterY, delta.EnterScale, 0.92
			} else {
				initFScale, initFOpacity = 0.94, 0
			}
		}
	}
	if !mountingExit {
		vc.scrimVisible = true
	}

	zoomAnim := ui.Animation{Duration: theme.DurationNormal, Ease: ui.EaseOut}
	fh := &flightHandle{
		gen:           gen,
		ctxWeak:       vc.ctxWeak,
		scrimOpacity:  ui.NewAnimated(initScrim, ui.Animation{Duration: scrimEnterDuration, Ease: ui.EaseOut, NonMotion: true}),
		flightX:       ui.NewAnimated(initFX, ui.Animation{Spring: ui.SpringOptions{Duration: openFlightDuration, Bounce: 0}}),
		flightY:       ui.NewAnimated(initFY, ui.Animation{Spring: ui.SpringOptions{Duration: openFlightDuration, Bounce: 0}}),
		flightScale:   ui.NewAnimated(initFScale, ui.Animation{Spring: ui.SpringOptions{Duration: openFlightDuration, Bounce: 0}}),
		flightOpacity: ui.NewAnimated(initFOpacity, ui.Animation{Duration: openFlightDuration, Ease: ui.EaseOut, NonMotion: true}),
		widthAnim:     ui.NewAnimated(layout.TargetW, zoomAnim),
		panXAnim:      ui.NewAnimated(panX, zoomAnim),
		panYAnim:      ui.NewAnimated(panY, zoomAnim),
		fitWSig:       ui.NewSignal(layout.FitW).OwnedWrite(),
		fitHSig:       ui.NewSignal(layout.FitH).OwnedWrite(),
		centerXSig:    ui.NewSignal(layout.CenterX).OwnedWrite(),
		centerYSig:    ui.NewSignal(layout.CenterY).OwnedWrite(),
		hasImageSig:   ui.NewSignal(layout.HasImage).OwnedWrite(),
		srcSig:        ui.NewSignal(liveImageSource(item.Image)).OwnedWrite(),
		paintRev:      ui.NewSignal[uint64](0).OwnedWrite(),
		layout:        layout,
		item:          item,
		contentRev:    vc.state.contentRev,
		onSourceResized: func(src ui.ImageSource) {
			if vc.alive && vc.state.core.IsCurrent(gen) {
				vc.state.syncCommittedImageSize(src)
			}
		},
		alive: true,
	}
	vc.activeFlight = fh
	ui.OnCleanup(func() {
		fh.alive = false
		fh.cancelSVGSettle()
		fh.stopAll()
		fh.onSourceResized = nil
		fh.svgRasterSrc = nil
		fh.outerEl = ui.Element{}
		fh.item = Item{}
		if vc.activeFlight == fh {
			vc.activeFlight = nil
		}
	})

	// Scrim layer (fades independently of image flight).
	ui.Box().Key("viewer-scrim").
		Style(
			paintutil.CanvasStyle,
			s.Background(func() s.Color { return mediaTokens(vc.tokens.Get()).Surface.Scrim }),
			ui.LiveOpacity(fh.scrimOpacity),
		).
		IgnoreInput(true).
		AccessHidden(true)

	// Image flight container (keyed per generation so replacements drop prior pixels immediately).
	flightContainer := ui.Box().Key("iv-flight-" + strconv.FormatUint(gen, 16)).
		Style(paintutil.CanvasStyle).
		PassThrough(true).
		IgnoreInput(true).
		AccessHidden(true)

	// Start open flight only once the layer actually paints (so a layer muted by
	// an initially-hidden ancestor never spawns idle animations), posting the
	// actual Animated writes outside Draw.
	if reduceMotion {
		fh.startOpenFlight(true, keepScrim)
	} else if !mountingExit {
		flightContainer.Draw(func(_ *ui.Painter, _ ui.Rect) {
			if fh.alive && !fh.openedFlight && !fh.openPosted && !fh.exitStarted {
				fh.openPosted = true
				if cx := vc.ctx(); cx != nil {
					cx.Post(func() {
						if !vc.alive || !fh.alive || vc.activeFlight != fh || fh.openedFlight || fh.exitStarted {
							return
						}
						fh.startOpenFlight(vc.effectiveReducedSig.Peek() || !vc.ownerAvailableNow(), keepScrim)
					})
				}
			}
		})
	}

	winScale := vc.ctx().Scale()

	flightContainer.Children(func() {
		ui.Show(fh.hasImageSig, func() {
			// Use ui.Image so MyGo registers this element on Bitmap observers
			// for automatic repaint on in-place Bitmap.Update, while overriding
			// Draw to paint via ImageRegion and quantized SVG caching.
			outer := ui.Image(fh.srcSig).Key("image-flight").
				Style(
					s.Position(s.Absolute),
					s.Dynamic(func() s.Attr {
						fw := fh.fitWSig.Get()
						fhH := fh.fitHSig.Get()
						cx := fh.centerXSig.Get()
						cy := fh.centerYSig.Get()
						return s.Of(
							s.Left(cx-fw*0.5),
							s.Top(cy-fhH*0.5),
							s.Width(fw),
							s.Height(fhH),
						)
					}),
					ui.LiveOpacity(fh.flightOpacity),
				).
				IgnoreInput(true).
				AccessHidden(true)

			fh.outerEl = outer
			ui.OnCleanup(func() {
				if fh.outerEl == outer {
					fh.outerEl = ui.Element{}
				}
			})

			outer.Draw(func(p *ui.Painter, _ ui.Rect) {
				fh.drawImage(p, vc.tokens.Peek())
			})

			// Drive pure-paint redraws whenever animated viewport/flight pose,
			// image source, theme tokens, or display DPI scale changes.
			type imagePaintSnap struct {
				w, px, py  float32
				fx, fy, fs float32
				rev        uint64
				tok        *theme.Tokens
				scale      float32
			}
			var prevPaint, nextPaint imagePaintSnap
			hasPaint := false
			readers.Watch(func() bool {
				nextPaint = imagePaintSnap{
					w:     fh.widthAnim.Get(),
					px:    fh.panXAnim.Get(),
					py:    fh.panYAnim.Get(),
					fx:    fh.flightX.Get(),
					fy:    fh.flightY.Get(),
					fs:    fh.flightScale.Get(),
					rev:   fh.paintRev.Get(),
					tok:   vc.tokens.Get(),
					scale: winScale.Get(),
				}
				return hasPaint && nextPaint == prevPaint
			}, func() {
				prevPaint = nextPaint
				if !hasPaint {
					hasPaint = true
					return
				}
				if fh.alive && outer.Valid() {
					outer.Repaint()
				}
			})
		})
	})

	if mountingExit {
		dur := fh.startExit()
		vc.armExitTimer(gen, dur)
	}
}
