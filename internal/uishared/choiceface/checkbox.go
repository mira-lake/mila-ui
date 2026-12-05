package choiceface

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	defaultCheckboxSize    float32 = 18
	checkboxExpandFraction float32 = 0.085
	checkboxCheckPivot     float32 = 0.33
	strokeFadeWindow       float32 = 0.14
	strokeMinVisible       float32 = 0.005
	pressGlowMaxAlpha      float32 = 0.22
)

type fillChannelKey struct{}
type checkChannelKey struct{}
type minusChannelKey struct{}
type checkboxDisabledKey struct{}

// CheckboxBoxOptions configures a decorative, access-hidden checkbox face driven
// by the caller's native choice element.
type CheckboxBoxOptions struct {
	// Size is the resting square side length in DIPs (defaults to 18).
	Size         float32
	Radius       float32
	State        ui.CheckState
	Pressed      bool
	Hovered      bool
	Disabled     bool
	Invalid      bool
	ReduceMotion bool

	UncheckedFill   ui.Color
	UncheckedBorder ui.Color
	// HoverBorder replaces UncheckedBorder on hover or press when non-transparent.
	HoverBorder   ui.Color
	CheckedFill   ui.Color
	CheckedBorder ui.Color
	MarkInk       ui.Color
	// PressGlow paints a subtle outer perimeter highlight while swelling.
	// Leave transparent for OLED pure black and disabled states.
	PressGlow ui.Color
	// UncheckedPressGlow optionally overrides PressGlow while unchecked.
	UncheckedPressGlow ui.Color
}

// CheckboxBox renders a shared square checkbox mark with underdamped press swell
// and reversible vector checkmark / mixed-bar stroke animation. Layout dimensions
// never change during swell; outward expansion stays strictly in the paint pass.
func CheckboxBox(c *ui.Context, owner ui.Element, o CheckboxBoxOptions) ui.Element {
	size := o.Size
	if size <= 0 {
		size = defaultCheckboxSize
	}
	reduced := motion.Reduced(c, o.ReduceMotion)
	disabledNow := o.Disabled || owner.IsDisabled()
	lateDisabled := ui.Local(owner, checkboxDisabledKey{}, func() bool { return false })
	if disabledNow {
		*lateDisabled = false
	}
	disabled := disabledNow || *lateDisabled
	snap := shouldSnapMotion(c, owner, disabled, reduced)

	swell, swellMoving := PressSwell(c, owner, o.Pressed && !disabled, snap, uint8(o.State))

	fillTarget := float32(0)
	checkTarget := float32(0)
	minusTarget := float32(0)
	switch o.State {
	case ui.CheckOn:
		fillTarget, checkTarget = 1, 1
	case ui.CheckMixed:
		fillTarget, minusTarget = 1, 1
	}

	var fillProg, checkProg, minusProg float32
	if snap {
		fillProg = owner.Jump(fillChannelKey{}, fillTarget)
		checkProg = owner.Jump(checkChannelKey{}, checkTarget)
		minusProg = owner.Jump(minusChannelKey{}, minusTarget)
	} else {
		fillAnim := FillExitSpring
		if fillTarget > 0 {
			fillAnim = FillEnterSpring
		}
		checkAnim := MarkStrokeExitSpring
		if checkTarget > 0 {
			checkAnim = MarkStrokeEnterSpring
		}
		minusAnim := MarkStrokeExitSpring
		if minusTarget > 0 {
			minusAnim = MarkStrokeEnterSpring
		}
		fillProg = owner.AnimateTo(fillChannelKey{}, fillTarget, fillAnim)
		checkProg = owner.AnimateTo(checkChannelKey{}, checkTarget, checkAnim)
		minusProg = owner.AnimateTo(minusChannelKey{}, minusTarget, minusAnim)
	}

	animating := swellMoving || fillProg != fillTarget || checkProg != checkTarget || minusProg != minusTarget

	fp := clamp01(fillProg)
	restBorder := o.UncheckedBorder
	if !disabled && !o.Invalid && (o.Hovered || o.Pressed) && o.HoverBorder.A != 0 {
		restBorder = o.HoverBorder
	}
	fillColor := o.UncheckedFill.Mix(o.CheckedFill, fp)
	var edgeColor ui.Color
	if o.CheckedBorder.A != 0 {
		edgeColor = restBorder.Mix(o.CheckedBorder, fp)
	} else {
		edgeColor = restBorder.Alpha(1 - fp)
	}

	glowColor := o.PressGlow
	if o.UncheckedPressGlow.A != 0 {
		glowColor = o.UncheckedPressGlow.Mix(o.PressGlow, fp)
	} else if fp < 1 {
		glowColor = o.PressGlow.Alpha(fp)
	}
	if disabled {
		glowColor = ui.Transparent
	}

	maxExpand := size * checkboxExpandFraction
	expand := swell * maxExpand
	minExpand := -size * 0.04
	if expand < minExpand {
		expand = minExpand
	} else if expand > maxExpand*1.25 {
		expand = maxExpand * 1.25
	}
	radius := max(float32(0), o.Radius+expand*0.45)

	mark := ui.Box(c).Size(size, size).Shrink(0).AccessHidden(true)
	var watch paintutil.DisabledWatch
	watchDisabled := (animating || *lateDisabled) && !disabledNow
	if watchDisabled {
		watch = paintutil.BindDisabledWatch(c, mark)
	}

	markInk := o.MarkInk
	mark.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if watchDisabled {
			watch.Sample(c, lateDisabled)
		}
		box := ui.Rect{
			X: r.X - expand,
			Y: r.Y - expand,
			W: r.W + 2*expand,
			H: r.H + 2*expand,
		}
		if glowColor.A != 0 && swell > 0.02 {
			glowAlpha := min(float32(1), swell) * pressGlowMaxAlpha
			glowRect := ui.Rect{
				X: box.X - 1,
				Y: box.Y - 1,
				W: box.W + 2,
				H: box.H + 2,
			}
			p.Stroke(glowRect, glowColor.Alpha(glowAlpha), radius+1, theme.BorderWidthBase)
		}
		p.Fill(box, fillColor, radius)
		if edgeColor.A != 0 {
			p.Stroke(box, edgeColor, radius, theme.BorderWidthBase)
		}
		if checkProg > strokeMinVisible {
			ink := markStrokeInk(markInk, fp, checkProg)
			PaintCheckmark(p, box, checkProg, ink)
		}
		if minusProg > strokeMinVisible {
			ink := markStrokeInk(markInk, fp, minusProg)
			PaintMinus(p, box, minusProg, ink)
		}
	})
	return mark
}

func markStrokeInk(ink ui.Color, fillProg, strokeProg float32) ui.Color {
	alpha := float32(1)
	if strokeProg < strokeFadeWindow {
		alpha = strokeProg / strokeFadeWindow
	}
	if fillVisibility := fillProg * 1.4; fillVisibility < alpha {
		alpha = fillVisibility
	}
	alpha = clamp01(alpha)
	if alpha >= 1 {
		return ink
	}
	return ink.Alpha(alpha)
}

// PaintCheckmark strokes a proportional two-segment checkmark inside box for
// progress in (0, 1], tracing smoothly from left-mid through the vertex to top-right.
func PaintCheckmark(p *ui.Painter, box ui.Rect, progress float32, ink ui.Color) {
	t := clamp01(progress)
	if t <= strokeMinVisible || ink.A == 0 || box.W <= 0 || box.H <= 0 {
		return
	}
	strokeW := max(float32(1.4), box.W*0.105)
	p0 := [2]float32{box.X + box.W*0.25, box.Y + box.H*0.51}
	p1 := [2]float32{box.X + box.W*0.42, box.Y + box.H*0.68}
	p2 := [2]float32{box.X + box.W*0.76, box.Y + box.H*0.33}
	if t <= checkboxCheckPivot {
		u := t / checkboxCheckPivot
		mid := [2]float32{
			p0[0] + (p1[0]-p0[0])*u,
			p0[1] + (p1[1]-p0[1])*u,
		}
		p.StrokePolyline([][2]float32{p0, mid}, strokeW, ink)
		return
	}
	u := (t - checkboxCheckPivot) / (1 - checkboxCheckPivot)
	end := [2]float32{
		p1[0] + (p2[0]-p1[0])*u,
		p1[1] + (p2[1]-p1[1])*u,
	}
	p.StrokePolyline([][2]float32{p0, p1, end}, strokeW, ink)
}

// PaintMinus strokes a centered horizontal mixed-state bar expanding symmetrically
// outward from the box center for progress in (0, 1].
func PaintMinus(p *ui.Painter, box ui.Rect, progress float32, ink ui.Color) {
	t := clamp01(progress)
	if t <= strokeMinVisible || ink.A == 0 || box.W <= 0 || box.H <= 0 {
		return
	}
	strokeW := max(float32(1.4), box.W*0.105)
	cx := box.X + box.W*0.5
	cy := box.Y + box.H*0.5
	half := box.W * 0.25 * t
	p.StrokePolyline([][2]float32{{cx - half, cy}, {cx + half, cy}}, strokeW, ink)
}
