package scrollprogress

import (
	"math"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Ring renders a minimal hollow circular scroll progress indicator.
//
// A subtle monochrome track circle remains quietly visible while the active
// progress arc sweeps clockwise from twelve o'clock in the theme's primary ink
// (tok.Text.Primary). No percentage text or center glyph is drawn.
//
// When RingOptions.OnClick is nil, Ring is a passive, non-focusable, pointer
// pass-through indicator (ui.RoleProgress). When RingOptions.OnClick is non-nil,
// Ring becomes a native focusable circular button (ui.RoleButton) suitable for
// host-owned actions such as scrolling back to the top.
func Ring(c *ui.Context, o RingOptions) ui.Element {
	diameter := finiteClamped(o.Size, DefaultRingSize, minRingSize, maxRingSize)
	stroke := finiteClamped(o.StrokeWidth, DefaultRingStroke, minRingStroke, diameter*0.25)
	builtTarget, builtScrollable := resolveSource(o.Scroll, o.Progress, o.HasProgress)
	explicit := o.HasProgress || o.Scroll == nil
	interactive := o.OnClick != nil

	tok := theme.TokensFor(c.Theme())
	highContrast := tok.HighContrast || c.Preferences().HighContrast
	reduced := o.ReduceMotion || c.Preferences().ReduceMotion
	label := resolveLabel(c, o.Label)

	var root ui.Element
	if interactive {
		root = ui.ButtonBase(c).Size(diameter, diameter).Radius(diameter / 2).Shrink(0).
			Center().Label(label).Value(formatPercent(builtTarget)).
			FocusRingColor(tok.Focus.Ring).Disabled(o.Disabled)
		if o.Tooltip != "" {
			root.Tooltip(o.Tooltip)
		}
	} else {
		root = ui.Box(c).Size(diameter, diameter).Shrink(0).
			PassThrough().IgnoreInput(true).
			Label(label).Role(ui.RoleProgress).
			Range(0, 1, float64(builtTarget)).
			Value(formatPercent(builtTarget)).
			Disabled(o.Disabled)
	}

	disabled := o.Disabled || root.IsDisabled()
	hovered := false
	pressed := false
	if interactive {
		if !disabled {
			root.Cursor(ui.CursorPointer)
			hovered = root.Hovered()
			pressed = root.Pressed()
			if pressed && !reduced {
				root.Scale(0.96, 0.96)
			}
		}
		onClick := o.OnClick
		root.OnClick(func() {
			if disabled || onClick == nil {
				return
			}
			onClick()
		})
	}

	arcInk := tok.Text.Primary
	if o.Color.A != 0 {
		arcInk = o.Color
	}
	trackInk := tok.Border.Subtle
	if highContrast {
		trackInk = tok.Border.Base
	}
	if o.TrackColor.A != 0 {
		trackInk = o.TrackColor
	} else if interactive && !disabled && (hovered || pressed) {
		trackInk = tok.Border.Control
	}
	var hoverFill ui.Color
	if interactive && !disabled {
		if pressed {
			hoverFill = tok.Action.GhostPressed
		} else if hovered {
			hoverFill = tok.Action.GhostHover
		}
	}
	disabledArc := tok.Disabled.Text
	disabledTrack := tok.Disabled.Border

	snapBuild := reduced || o.NoSpring || c.Instant() || c.WindowHidden() || !c.WindowActive() || disabled || !builtScrollable
	st := ui.Local(root, "scrollprogress-ring-state", func() springState { return springState{} })
	st.prepareBuild(c.Now(), o.Scroll, explicit, snapBuild)
	watch := paintutil.BindDisabledWatch(c, root)
	services := c.Services()

	snapDraw := reduced || o.NoSpring || c.Instant()
	scrollRef := o.Scroll
	progressVal := o.Progress
	hasProgress := o.HasProgress

	root.Draw(func(p *ui.Painter, r ui.Rect) {
		side := min(r.W, r.H)
		radius := (side - stroke) / 2
		if radius <= 0 {
			return
		}
		cx, cy := r.X+r.W/2, r.Y+r.H/2
		circle := ui.Rect{X: cx - side/2, Y: cy - side/2, W: side, H: side}

		liveTarget, liveScrollable := resolveSource(scrollRef, progressVal, hasProgress)
		disabledNow := disabled || watch.Disabled(c)
		if !explicit && !c.WindowHidden() && !disabledNow && paintutil.VisibleOverlap(r, p.Visible()) &&
			math.Abs(float64(liveTarget-builtTarget)) >= accessSyncDelta {
			services.Invalidate()
		}

		shown := st.samplePaint(p, c, r, liveTarget, liveScrollable, snapDraw, disabledNow)

		curTrack := trackInk
		curArc := arcInk
		if disabledNow {
			curTrack = disabledTrack
			curArc = disabledArc
		} else if hoverFill.A != 0 {
			p.Fill(circle, hoverFill, side/2)
		}

		p.Stroke(circle, curTrack, side/2, stroke)
		if shown <= 0 {
			return
		}
		if shown >= 1 {
			p.Stroke(circle, curArc, side/2, stroke)
			return
		}

		const startAngle = -math.Pi / 2
		endAngle := startAngle + 2*math.Pi*float64(shown)
		paintArc(p, cx, cy, radius, stroke, startAngle, endAngle, curArc)
	})

	return root
}

func paintArc(p *ui.Painter, cx, cy, radius, stroke float32, startAngle, endAngle float64, color ui.Color) {
	span := endAngle - startAngle
	if span <= 0 {
		return
	}
	steps := max(3, int(math.Ceil(span/(2*math.Pi)*128)))
	var buf [129][2]float32
	if steps > len(buf)-1 {
		steps = len(buf) - 1
	}
	for i := 0; i <= steps; i++ {
		angle := startAngle + span*float64(i)/float64(steps)
		buf[i] = [2]float32{cx + radius*float32(math.Cos(angle)), cy + radius*float32(math.Sin(angle))}
	}
	p.StrokePolyline(buf[:steps+1], stroke, color)
}
