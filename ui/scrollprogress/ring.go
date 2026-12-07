package scrollprogress

import (
	"math"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Ring renders a minimal hollow circular scroll progress indicator. Key it with
// c.Key(...) when sibling order can change so local spring state stays stable.
//
// A subtle monochrome track circle remains quietly visible while the active
// progress arc sweeps clockwise from twelve o'clock in the theme's primary ink
// (tok.Text.Primary). At rest no percentage text or center glyph is drawn;
// when OnClick is non-nil and the pointer hovers the ring, a subtle upward
// arrow fades in inside the ring to hint the scroll-to-top action.
//
// When RingOptions.OnClick is nil, Ring is a passive, non-focusable, pointer
// pass-through indicator (ui.RoleProgress) and RingOptions.Tooltip is ignored.
// When RingOptions.OnClick is non-nil, Ring becomes a native focusable circular
// button (ui.RoleButton) suitable for host-owned actions such as scrolling back
// to the top.
func Ring(c *ui.Context, o RingOptions) ui.Element {
	diameter := finiteClamped(o.Size, DefaultRingSize, minRingSize, maxRingSize)
	stroke := finiteClamped(o.StrokeWidth, DefaultRingStroke, minRingStroke, diameter*0.25)
	builtTarget, builtScrollable := resolveSource(o.Scroll, o.Progress, o.HasProgress)
	explicit := o.HasProgress || o.Scroll == nil
	interactive := o.OnClick != nil

	tok := theme.TokensOf(c)
	highContrast := tok.HighContrast || c.Preferences().HighContrast
	reduced := motion.Reduced(c, o.ReduceMotion)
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
	var pace motion.FramePace
	if !snapDraw {
		pace = motion.PaceOf(c, motion.CadenceInteractive)
	}
	scrollRef := o.Scroll
	progressVal := o.Progress
	hasProgress := o.HasProgress

	var arrowAlpha float32
	if interactive {
		arrowTarget := float32(0)
		if !disabled && (hovered || pressed) {
			arrowTarget = 1
		}
		if reduced || c.Instant() || c.WindowHidden() || !c.WindowActive() || disabled {
			arrowAlpha = root.Jump("hover-arrow", arrowTarget)
		} else {
			arrowAlpha = root.AnimateTo("hover-arrow", arrowTarget, ui.Animation{Duration: theme.DurationFast})
		}
	}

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
			accessChanged(builtTarget, liveTarget) {
			services.Invalidate()
		}

		shown := st.samplePaint(p, c, r, liveTarget, liveScrollable, snapDraw, disabledNow, pace)

		curTrack := trackInk
		curArc := arcInk
		if disabledNow {
			curTrack = disabledTrack
			curArc = disabledArc
		} else if hoverFill.A != 0 {
			p.Fill(circle, hoverFill, side/2)
		}

		p.Stroke(circle, curTrack, side/2, stroke)
		if shown >= 1 {
			p.Stroke(circle, curArc, side/2, stroke)
		} else if shown > 0 {
			const startAngle = -math.Pi / 2
			endAngle := startAngle + 2*math.Pi*float64(shown)
			paintutil.StrokeArc(p, cx, cy, radius, stroke, startAngle, endAngle, curArc)
		}
		if arrowAlpha > 0.01 && !disabledNow {
			inner := side - 2*stroke
			if iconSize := min(inner*0.62, side*0.50); iconSize >= 7 {
				arrowRect := ui.Rect{X: cx - iconSize/2, Y: cy - iconSize/2, W: iconSize, H: iconSize}
				p.Icon(icons.ArrowUp(), arrowRect, curArc.Alpha(arrowAlpha*0.9))
			}
		}
	})

	return root
}
