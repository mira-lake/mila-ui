package choiceface

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	switchThumbStretchRatio       float32 = 0.42
	switchThumbSwellRatio         float32 = 0.34
	switchMaxStretchTravel        float32 = 0.58
	switchMaxPosOvershoot         float32 = 0.14
	switchTravelLevitateThreshold float32 = 0.15
)

type switchThumbKey struct{}
type switchLevitateKey struct{}
type switchStopKey struct{}

// SwitchColors holds the resolved palette for a switch frame at normalized progress pos.
type SwitchColors struct {
	Track           ui.Color
	Thumb           ui.Color
	Edge            ui.Color
	ContentInk      ui.Color
	ThumbContentInk ui.Color
	// ThumbRim paints a crisp 1-DIP border on the thumb while lifted proud of the track
	// so it reads clearly against light or OLED pure-black canvases.
	ThumbRim ui.Color
	// ThumbShadow elevates the lifted thumb on Light/Dark appearances (transparent on OLED).
	ThumbShadow theme.ShadowSpec
	// PressGlow paints a subtle 1-DIP perimeter highlight on the track while pressed or dragged.
	// Leave transparent for OLED pure black, Busy and Disabled states.
	PressGlow ui.Color
}

// SwitchTrackOptions configures a shared decorative, access-hidden switch track
// and thumb driven by the caller's native interactive owner element.
type SwitchTrackOptions struct {
	Width, Height float32
	ThumbSize     float32
	On            bool
	Pressed       bool
	Dragging      bool
	DragPos       float32
	Busy          bool
	Disabled      bool
	ReduceMotion  bool

	// Colors resolves the track, thumb, border, content ink and optional press glow
	// for the clamped normalized travel progress pos in [0, 1].
	Colors func(pos float32) SwitchColors
	// TrackContent optionally builds decorative text or icons beside the thumb.
	TrackContent func(c *ui.Context, ink ui.Color)
	// ThumbContent optionally builds a decorative icon or busy indicator inside the thumb.
	ThumbContent func(c *ui.Context, ink ui.Color)
}

// SwitchTrack renders a shared pill switch track and thumb with underdamped spring
// travel, press swell, directional pill stretch and live drag tracking. Callers keep
// ownership of native input, focus and accessibility on owner.
func SwitchTrack(c *ui.Context, owner ui.Element, o SwitchTrackOptions) ui.Element {
	reduced := motion.Reduced(c, o.ReduceMotion)
	disabledNow := o.Disabled || (!o.Busy && owner.IsDisabled())
	lateDisabled := ui.Local(owner, switchStopKey{}, func() bool { return false })
	if disabledNow {
		*lateDisabled = false
	}
	disabled := disabledNow || *lateDisabled
	snap := shouldSnapMotion(c, owner, disabled, reduced)

	target := float32(0)
	if o.On {
		target = 1
	}

	var pos float32
	switch {
	case snap:
		if o.Dragging && !disabled && !o.Busy && !c.WindowHidden() && c.WindowActive() && owner.InView() {
			pos = owner.Jump(switchThumbKey{}, clamp01(o.DragPos))
		} else {
			pos = owner.Jump(switchThumbKey{}, target)
		}
	case o.Dragging && !o.Busy:
		pos = owner.AnimateTo(switchThumbKey{}, clamp01(o.DragPos), SwitchDragFollowSpring)
	case o.Busy:
		pos = owner.AnimateTo(switchThumbKey{}, target, FillEnterSpring)
	default:
		pos = owner.AnimateTo(switchThumbKey{}, target, SwitchThumbSpring)
	}

	// Levitate while pressed, dragging, or actively flying across the track so even
	// fast clicks and Space toggles visibly pop the thumb proud before landing.
	distToTarget := pos - target
	if distToTarget < 0 {
		distToTarget = -distToTarget
	}
	traveling := !o.Busy && !disabled && !o.Dragging && distToTarget > switchTravelLevitateThreshold
	levitateTarget := float32(0)
	if ((o.Pressed || o.Dragging) && !disabled && !o.Busy) || traveling {
		levitateTarget = 1
	}

	var swell float32
	swellSnap := snap || o.Busy
	if swellSnap {
		swell = owner.Jump(switchLevitateKey{}, 0)
	} else if levitateTarget > 0 {
		swell = owner.AnimateTo(switchLevitateKey{}, 1, SwitchLevitateSpring)
	} else {
		swell = owner.AnimateTo(switchLevitateKey{}, 0, SwitchLandSpring)
	}
	swellMoving := swell != levitateTarget

	colorPos := clamp01(pos)
	colors := o.Colors(colorPos)
	trackRadius := o.Height / 2

	inset := (o.Height - o.ThumbSize) / 2
	travel := max(float32(0), o.Width-o.ThumbSize-2*inset)
	visualPos := max(-switchMaxPosOvershoot, min(1+switchMaxPosOvershoot, pos))

	extraW := min(travel*switchMaxStretchTravel, o.ThumbSize*switchThumbStretchRatio*max(float32(0), swell))
	extraH := max(-o.ThumbSize*0.08, min(o.ThumbSize*0.42, o.ThumbSize*switchThumbSwellRatio*swell))
	thumbW := o.ThumbSize + extraW
	thumbH := o.ThumbSize + extraH
	thumbStart := inset + visualPos*travel - colorPos*extraW
	thumbTop := inset - extraH/2

	dragGoal := target
	if o.Dragging && !o.Busy {
		dragGoal = clamp01(o.DragPos)
	}
	animating := swellMoving || pos != dragGoal

	track := ui.Box(c).Size(o.Width, o.Height).Shrink(0).Radius(trackRadius).Background(colors.Track).AccessHidden(true)

	glow := colors.PressGlow
	if disabled || o.Busy {
		glow = ui.Transparent
	}
	if colors.Edge.A != 0 || (glow.A != 0 && swell > 0.02) {
		edge := colors.Edge
		track.Draw(func(p *ui.Painter, r ui.Rect) {
			if glow.A != 0 && swell > 0.02 {
				glowAlpha := min(float32(1), swell) * pressGlowMaxAlpha
				glowRect := ui.Rect{X: r.X - 1, Y: r.Y - 1, W: r.W + 2, H: r.H + 2}
				p.Stroke(glowRect, glow.Alpha(glowAlpha), trackRadius+1, theme.BorderWidthBase)
			}
			if edge.A != 0 {
				// Paint the perimeter without changing the thumb's positioning box.
				p.Stroke(r, edge, trackRadius, theme.BorderWidthBase)
			}
		})
	}
	if (animating || *lateDisabled) && !disabledNow && !owner.IsDisabled() {
		watch := paintutil.BindDisabledWatch(c, track)
		track.DrawOver(func(_ *ui.Painter, _ ui.Rect) {
			watch.Sample(c, lateDisabled)
		})
	}

	track.Children(func() {
		if o.TrackContent != nil {
			o.TrackContent(c, colors.ContentInk)
		}
		thumb := ui.Box(c).Absolute().Start(thumbStart).Top(thumbTop).
			Size(thumbW, thumbH).Radius(thumbH / 2).
			Background(colors.Thumb).Center()
		if !disabled && !o.Busy && swell > 0.02 {
			lift := min(float32(1), swell)
			if colors.ThumbRim.A != 0 {
				thumb.Border(theme.BorderWidthBase, colors.ThumbRim.Alpha(lift))
			}
			if colors.ThumbShadow.Color.A != 0 {
				sh := colors.ThumbShadow
				sh.Color = sh.Color.Alpha(lift)
				sh.Apply(thumb)
			}
		}
		if o.ThumbContent != nil {
			thumb.Children(func() { o.ThumbContent(c, colors.ThumbContentInk) })
		}
	})
	return track
}
