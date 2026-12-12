package button

import (
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/spinnerpaint"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func (ctrl *slideController) drawThumb(p *ui.Painter, r ui.Rect) {
	if !paintutil.VisibleOverlap(r, p.Visible()) {
		return
	}
	f := ctrl.face(p)
	if !f.disabled && !f.busy && !f.done && ui.Untrack(ctrl.track.FocusVisible) {
		f.tok.PaintFocusRing(p, r, r.H/2, false)
	}
	start, dir, span := slideRail(r, f.rtl)
	x, y := start+dir*span*f.position, r.Y+r.H/2
	pulse := float32(0)
	if !f.reduced {
		pulse = 4 * f.detent * (1 - f.detent)
		x += dir * ctrl.st.nudgeAnim.Peek()
	}
	rad := slideGripRadius(r.W, r.H) - pulse*1.8
	if rad < 1 {
		return
	}
	circle := func(radius float32) ui.Rect {
		return ui.Rect{X: x - radius, Y: y - radius, W: 2 * radius, H: 2 * radius}
	}
	if pulse > 0 {
		outer := rad + 2 + 4*f.detent
		p.Border(circle(outer), theme.ScaleAlpha(f.Mark, pulse), 1.5, outer)
	}
	grip := circle(rad)
	theme.ShadowSpec{Y: 2, Blur: 4, Color: f.shadow}.Paint(p, grip, rad)
	top, bottom, ink := f.gripColors()
	p.FillGradient(grip, ui.LinearGradient{From: top, To: bottom, Angle: 165}, rad)
	p.Border(grip, bottom.Mix(f.Mark, .35), 1, rad)
	if rad >= 10 {
		p.Border(circle(rad-1), top.Mix(f.OnFill, .24), 1, rad-1)
	}
	if f.busy {
		if rad < 2 {
			return
		}
		box := circle(min(slideArcRadius, rad))
		head := -math.Pi / 2
		if !f.reduced && paintutil.VisibleOverlap(box, p.Visible()) {
			head = spinnerpaint.ArcHead(p.Now(), false)
			ctrl.requestSpin(p)
		}
		spinnerpaint.PaintArc(p, box, ink, bottom.Mix(ink, .18), head)
		return
	}
	if rad < 10 {
		return
	}
	glyph := circle(min(11, rad))
	if !f.reduced && !f.armed && !f.done {
		glyph.X += dir * f.heat * 2
	}
	p.Icon(ctrl.glyph.Peek(), glyph, ink)
}

func (f slideFace) gripColors() (top, bottom, ink s.Color) {
	if f.disabled {
		return f.Fill, f.Fill, f.Mark
	}
	// Invert the grip against the fill as it starts moving. Fit the glyph
	// against the intermediate face as well as the two endpoints.
	lift := min(1, f.position*6)
	top = f.Fill.Mix(f.Mark, .36).Mix(f.OnFill, .14+.09*f.heat).Mix(f.OnFill, lift)
	bottom = f.FillPressed.Mix(f.OnFill, lift*.87)
	floor := theme.ContrastNonText
	if f.tok.HighContrast {
		floor = theme.ContrastNormalText
		top = f.Fill.Mix(f.OnFill, lift)
	}
	ink = paintutil.FitAnimatedInk(top.Mix(bottom, .5), f.OnFill.Mix(f.Fill, .12), f.FillPressed, floor)
	return top, bottom, ink
}

func (ctrl *slideController) icon() *ui.SVG {
	o := ctrl.o
	if ctrl.readDone() {
		if o.ConfirmedIconFunc != nil {
			o.ConfirmedIcon = o.ConfirmedIconFunc()
		}
		return resolveSlideIcon(o.ConfirmedIcon, icons.Check())
	}
	if ctrl.st.armedSig.Get() {
		if o.ArmedIconFunc != nil {
			o.ArmedIcon = o.ArmedIconFunc()
		}
		return resolveSlideIcon(o.ArmedIcon, icons.LockKeyholeOpen())
	}
	if o.IconFunc != nil {
		o.Icon = o.IconFunc()
	}
	return resolveSlideRestIcon(o.Icon, ctrl.rtlReader.Get())
}

// A scroll clip can hide the dock while the rest of the slider remains
// visible. Observe the arc's footprint so a pose or scroll stops the timer
// in that frame, without mutating animation state in Draw.
func (ctrl *slideController) watchSpinVisibility() {
	size := ctrl.thumb.Size()
	dock := ui.Box().Style(s.Position(s.Absolute), s.Disabled(s.Invisible(true)),
		s.Dynamic(func() s.Attr {
			r := size.Get()
			_, _, span := slideThumbMetrics(r.Width, r.Height)
			rad := min(slideArcRadius, slideGripRadius(r.Width, r.Height))
			if rad < 2 {
				return s.Size(0)
			}
			return s.Of(s.Size(2*rad), s.InsetEnd((r.Width-span)/2-rad), s.Top(r.Height/2-rad))
		})).
		IgnoreInput(true).PassThrough(true).AccessHidden(true)
	ctrl.spinInView = dock.InView(ui.InViewOptions{})
	ui.Watch(ctrl.spinInView.Get, func(in, _ bool) {
		if !in {
			ctrl.stopSpin()
		} else if ui.Untrack(ctrl.readBusy) && !ctrl.reduced.Peek() {
			ctrl.thumb.Repaint()
		}
	})
}

// A single cancelable wake repaints only the grip while the busy arc shows.
func (ctrl *slideController) requestSpin(p *ui.Painter) {
	if ctrl.cancelSpin != nil || !ctrl.spinInView.Peek() {
		return
	}
	fps := ctrl.busyPace.Peek().Cap(motion.FPS30).EffectiveFPS(p.Accelerated())
	delay := time.Duration(float64(time.Second) / float64(fps))
	ctrl.cancelSpin = ctrl.c.After(delay, func() {
		ctrl.cancelSpin = nil
		if ctrl.thumb.Valid() {
			ctrl.thumb.Repaint()
		}
	})
}

func (ctrl *slideController) stopSpin() {
	if ctrl.cancelSpin != nil {
		ctrl.cancelSpin()
		ctrl.cancelSpin = nil
	}
}
