package card

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/cardcore"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type toolCallMotion struct {
	watch    paintutil.DisabledWatch
	disabled *bool
	state    *toolCallAvailability
}

type toolCallAvailability struct {
	watching, disabled bool
	watch              paintutil.DisabledWatch
	observeDraw        func(*ui.Painter, ui.Rect)
}

func watchToolCallMotion(c *ui.Context, owner ui.Element, reduced bool) toolCallMotion {
	state := ui.Local(owner, "tool-call-availability", func() toolCallAvailability { return toolCallAvailability{} })
	if motion.Reduced(c, reduced) || c.WindowHidden() || !c.WindowActive() || !owner.InView() {
		state.watching = false
		return toolCallMotion{}
	}
	// The tree may have changed while painting was paused. Once drawing
	// resumes, the completed tree accounts for modifiers applied after build.
	if !state.watching {
		state.disabled = owner.IsDisabled()
		state.watching = true
	}
	watch := paintutil.BindDisabledWatch(c, owner)
	state.watch = watch
	return toolCallMotion{
		watch:    watch,
		disabled: &state.disabled,
		state:    state,
	}
}

// observe samples the completed tree on an existing private surface when
// visible. A standalone or clipped heading can still have a visible card
// edge; cover the owner there without taking either of its paint callbacks.
func (m toolCallMotion) observe(c *ui.Context, owner, surface ui.Element) {
	if m.disabled == nil || m.state == nil {
		return
	}
	if !surface.InView() {
		owner.Children(func() {
			surface = ui.Box(c.Key("motion-watch")).Absolute().Top(0).Bottom(0).Start(0).End(0).PassThrough().AccessHidden(true)
		})
	}
	if m.state.observeDraw == nil {
		st := m.state
		st.observeDraw = func(_ *ui.Painter, _ ui.Rect) { st.watch.Sample(c, &st.disabled) }
	}
	surface.Draw(m.state.observeDraw)
}

func watchStandaloneHeader(c *ui.Context, owner ui.Element, reduced bool) toolCallMotion {
	m := watchToolCallMotion(c, owner, reduced)
	m.observe(c, owner, ui.Element{})
	return m
}

func (m toolCallMotion) paused() bool { return m.disabled == nil || *m.disabled }

func (m toolCallMotion) paintActive(c *ui.Context, r, clip ui.Rect) bool {
	if m.disabled == nil || !paintutil.PaintActive(c, r, clip) {
		return false
	}
	disabled, _ := m.watch.Sample(c, m.disabled)
	return !disabled
}

type activityOutlinePainter struct {
	path           ui.Path
	ink, tip       ui.Color
	expandedHeader bool
	animation      toolCallMotion
	ambientPace    motion.FramePace
	draw           func(*ui.Painter, ui.Rect)
}

// toolCallActivity paints only the running outline. The fill stays transparent
// so the reader's attention can return to the adjacent conversation.
func toolCallActivity(c *ui.Context, root ui.Element, tok theme.Tokens, expandedHeader bool, animation toolCallMotion) {
	ambientPace := motion.PaceOf(c, motion.CadenceAmbient)
	if animation.paused() {
		return
	}
	ink := tok.Status.Info.Mark
	tip := ink
	if tok.Mode != theme.AppearanceLight {
		tip = tok.Status.Info.Text
	}
	st := ui.Local(root, "running-outline", func() activityOutlinePainter { return activityOutlinePainter{} })
	st.ink = ink
	st.tip = tip
	st.expandedHeader = expandedHeader
	st.animation = animation
	st.ambientPace = ambientPace
	if st.draw == nil {
		const breath = 4 * time.Second
		const orbit = 5200 * time.Millisecond
		st.draw = func(p *ui.Painter, r ui.Rect) {
			if r.W <= 2 || r.H <= 2 || !st.animation.paintActive(c, r, p.Visible()) {
				return
			}
			now := p.Now()
			wave := paintutil.CosinePulse(now, breath)
			head := float32(paintutil.CyclePhase(now, orbit))
			frame := cardcore.SampleActivityOutline(r.X, r.Y, r.W, r.H, st.expandedHeader, wave, head)
			if !frame.Valid {
				return
			}
			x, y, right, bottom, rad := frame.X, frame.Y, frame.Right, frame.Bottom, frame.Radius
			st.path.Reset().MoveTo(x+rad, y).LineTo(right-rad, y).QuadTo(right, y, right, y+rad)
			if st.expandedHeader {
				st.path.LineTo(right, bottom).LineTo(x, bottom).LineTo(x, y+rad).QuadTo(x, y, x+rad, y).Close()
			} else {
				st.path.LineTo(right, bottom-rad).QuadTo(right, bottom, right-rad, bottom).
					LineTo(x+rad, bottom).QuadTo(x, bottom, x, bottom-rad).
					LineTo(x, y+rad).QuadTo(x, y, x+rad, y).Close()
			}
			p.StrokePath(&st.path, 1, st.ink.Alpha(frame.BaseAlpha))
			for i := range frame.Segments {
				seg := frame.Segments[i]
				segColor := st.ink.Alpha(seg.Alpha)
				if seg.IsTip {
					segColor = st.tip
				}
				p.StrokePath(st.path.Trim(seg.A1, seg.B1), 1, segColor)
				if seg.Split {
					p.StrokePath(st.path.Trim(seg.A2, seg.B2), 1, segColor)
				}
			}
			motion.RequestFrame(p, st.ambientPace)
		}
	}
	root.DrawOver(st.draw)
}

type recapBeamPainter struct {
	cool, warm, tip ui.Color
	radius          float32
	animation       toolCallMotion
	ambientPace     motion.FramePace
	draw            func(*ui.Painter, ui.Rect)
}

// toolCallRecapBeam leaves the reading surface untouched. A short band of
// light crosses the bottom edge and fades as it clears each rounded corner.
func toolCallRecapBeam(c *ui.Context, head ui.Element, tok theme.Tokens, animation toolCallMotion) {
	ambientPace := motion.PaceOf(c, motion.CadenceAmbient)
	if animation.paused() {
		return
	}
	st := ui.Local(head, "recap-beam", func() recapBeamPainter { return recapBeamPainter{} })
	st.cool = tok.Accent.Blue.Mark
	st.warm = tok.Accent.Teal.Mark
	st.tip = tok.Accent.Blue.Text
	st.radius = theme.NestedRadius(tok.Radius.Card, theme.BorderWidthBase)
	st.animation = animation
	st.ambientPace = ambientPace
	if st.draw == nil {
		const period = 3600 * time.Millisecond
		st.draw = func(p *ui.Painter, r ui.Rect) {
			if r.W <= 2 || r.H <= 2 || !st.animation.paintActive(c, r, p.Visible()) {
				return
			}
			phase := float32(paintutil.CyclePhase(p.Now(), period))
			frame := cardcore.SampleRecapBeam(r.X, r.W, r.H, phase)
			if !frame.Valid {
				return
			}
			envelope := frame.Envelope
			stops := [...]ui.GradientStop{
				{At: 0, Color: ui.Transparent},
				{At: .28, Color: st.cool.Alpha(.42 * envelope)},
				{At: .56, Color: st.tip.Alpha(.86 * envelope)},
				{At: .76, Color: st.warm.Alpha(.54 * envelope)},
				{At: 1, Color: ui.Transparent},
			}
			haloStops := [...]ui.GradientStop{
				{At: 0, Color: ui.Transparent},
				{At: .55, Color: st.cool.Alpha(.20 * envelope)},
				{At: 1, Color: ui.Transparent},
			}
			halo := ui.LinearGradient{Angle: 90, Stops: haloStops[:]}
			beam := ui.LinearGradient{Angle: 90, Stops: stops[:]}
			p.Clip(r, st.radius, func() {
				p.FillGradient(ui.Rect{X: frame.X, Y: r.Y + r.H - 3, W: frame.W, H: 3}, halo, 0)
				p.FillGradient(ui.Rect{X: frame.X, Y: r.Y + r.H - 1.5, W: frame.W, H: 1.5}, beam, 0)
			})
			motion.RequestFrame(p, st.ambientPace)
		}
	}
	head.DrawOver(st.draw)
}
