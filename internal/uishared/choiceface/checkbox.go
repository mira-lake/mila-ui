package choiceface

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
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

// CheckboxColors holds the resolved palette for a checkbox face.
type CheckboxColors struct {
	UncheckedFill   s.Color
	UncheckedBorder s.Color
	// HoverBorder replaces UncheckedBorder on hover or press when non-transparent.
	HoverBorder   s.Color
	CheckedFill   s.Color
	CheckedBorder s.Color
	MarkInk       s.Color
	// PressGlow paints a subtle outer perimeter highlight while swelling.
	// Leave transparent for OLED pure black and disabled states.
	PressGlow s.Color
	// UncheckedPressGlow optionally overrides PressGlow while unchecked.
	UncheckedPressGlow s.Color
}

// CheckboxBoxOptions configures a decorative, access-hidden checkbox face driven
// by the caller's native choice element.
type CheckboxBoxOptions struct {
	// Size is the resting square side length in DIPs (defaults to 18).
	Size float32
	// Radius is the resting corner radius in DIPs.
	Radius float32
	// RadiusFunc optionally overrides Radius reactively (for example following theme tokens).
	RadiusFunc func() float32

	State              ui.CheckState
	StateReader        ui.Reader[ui.CheckState]
	Pressed            bool
	PressedReader      ui.Reader[bool]
	Hovered            bool
	HoveredReader      ui.Reader[bool]
	Disabled           bool
	DisabledReader     ui.Reader[bool]
	Invalid            bool
	InvalidReader      ui.Reader[bool]
	ReduceMotion       bool
	ReduceMotionReader ui.Reader[bool]

	UncheckedFill   s.Color
	UncheckedBorder s.Color
	// HoverBorder replaces UncheckedBorder on hover or press when non-transparent.
	HoverBorder   s.Color
	CheckedFill   s.Color
	CheckedBorder s.Color
	MarkInk       s.Color
	// PressGlow paints a subtle outer perimeter highlight while swelling.
	// Leave transparent for OLED pure black and disabled states.
	PressGlow s.Color
	// UncheckedPressGlow optionally overrides PressGlow while unchecked.
	UncheckedPressGlow s.Color

	// Colors optionally resolves colors reactively inside a tracked scope so
	// theme, disabled, and invalid changes repaint live. When non-nil, it
	// supersedes the static color fields above.
	Colors func(disabled bool) CheckboxColors
}

type checkboxEnv struct {
	state    ui.CheckState
	disabled bool
	reduced  bool
	hidden   bool
	active   bool
	inView   bool
}

type checkboxPaintSnap struct {
	swell    float32
	fill     float32
	check    float32
	minus    float32
	radius   float32
	hovered  bool
	pressed  bool
	disabled bool
	invalid  bool
	colors   CheckboxColors
}

func checkTargets(st ui.CheckState) (fill, check, minus float32) {
	switch st {
	case ui.CheckOn:
		return 1, 1, 0
	case ui.CheckMixed:
		return 1, 0, 1
	default:
		return 0, 0, 0
	}
}

// CheckboxBox renders a shared square checkbox mark with underdamped press swell
// and reversible vector checkmark / mixed-bar stroke animation. Layout dimensions
// never change during swell or stroke animation; all spring motion stays strictly
// in the paint pass.
func CheckboxBox(owner ui.Element, o CheckboxBoxOptions) ui.Element {
	if owner.Valid() {
		mount.BindViewportClip(owner)
	}
	size := o.Size
	if size <= 0 {
		size = defaultCheckboxSize
	}
	c := ui.Current()
	hidden := c.WindowHidden()
	active := c.WindowActive()
	reduced := reduceReader(o.ReduceMotion, o.ReduceMotionReader)
	paintDisabled := ui.NewSignal(false)

	mark := ui.Box().
		Style(s.Width(size), s.Height(size), s.NoShrink(true)).
		AccessHidden(true)

	inViewTarget := owner
	if !inViewTarget.Valid() {
		inViewTarget = mark
	}
	inView := inViewTarget.InView(ui.InViewOptions{})

	var tokenReader ui.Reader[uint8]
	if !readers.IsNil(o.StateReader) {
		tokenReader = ui.NewMemo(func() uint8 { return uint8(o.StateReader.Get()) })
	}
	swell := newPressSwell(inViewTarget, PressSwellOptions{
		Pressed:            o.Pressed,
		PressedReader:      o.PressedReader,
		Token:              uint8(o.State),
		TokenReader:        tokenReader,
		Disabled:           o.Disabled,
		DisabledReader:     o.DisabledReader,
		ReduceMotion:       o.ReduceMotion,
		ReduceMotionReader: o.ReduceMotionReader,
	}, paintDisabled)

	initState := ui.Untrack(func() ui.CheckState { return readCheckState(o.State, o.StateReader) })
	initFill, initCheck, initMinus := checkTargets(initState)
	fillAnim := ui.NewAnimated(initFill, FillEnterSpring)
	checkAnim := ui.NewAnimated(initCheck, MarkStrokeEnterSpring)
	minusAnim := ui.NewAnimated(initMinus, MarkStrokeEnterSpring)

	initialized := false
	readers.WatchAny(func() any {
		hid := hidden.Get()
		act := active.Get()
		red := reduced.Get()
		iv := inView.Get()
		pDis := paintDisabled.Get()
		dis := readBool(o.Disabled, o.DisabledReader) || pDis
		st := readCheckState(o.State, o.StateReader)
		return checkboxEnv{
			state:    st,
			disabled: dis,
			reduced:  red,
			hidden:   hid,
			active:   act,
			inView:   iv,
		}
	}, func(nextRaw, _ any) {
		next := nextRaw.(checkboxEnv)
		fillTarget, checkTarget, minusTarget := checkTargets(next.state)
		snap := next.reduced || next.disabled || next.hidden || !next.active || !next.inView
		if !initialized {
			initialized = true
			paintutil.Snap(fillAnim, fillTarget)
			paintutil.Snap(checkAnim, checkTarget)
			paintutil.Snap(minusAnim, minusTarget)
			return
		}
		if snap {
			paintutil.Snap(fillAnim, fillTarget)
			paintutil.Snap(checkAnim, checkTarget)
			paintutil.Snap(minusAnim, minusTarget)
			return
		}
		if fillAnim.Target() != fillTarget || fillAnim.Peek() != fillTarget {
			anim := FillExitSpring
			if fillTarget > 0 {
				anim = FillEnterSpring
			}
			fillAnim.Animate(fillTarget, anim)
		}
		if checkAnim.Target() != checkTarget || checkAnim.Peek() != checkTarget {
			anim := MarkStrokeExitSpring
			if checkTarget > 0 {
				anim = MarkStrokeEnterSpring
			}
			checkAnim.Animate(checkTarget, anim)
		}
		if minusAnim.Target() != minusTarget || minusAnim.Peek() != minusTarget {
			anim := MarkStrokeExitSpring
			if minusTarget > 0 {
				anim = MarkStrokeEnterSpring
			}
			minusAnim.Animate(minusTarget, anim)
		}
	})

	staticColors := CheckboxColors{
		UncheckedFill:      o.UncheckedFill,
		UncheckedBorder:    o.UncheckedBorder,
		HoverBorder:        o.HoverBorder,
		CheckedFill:        o.CheckedFill,
		CheckedBorder:      o.CheckedBorder,
		MarkInk:            o.MarkInk,
		PressGlow:          o.PressGlow,
		UncheckedPressGlow: o.UncheckedPressGlow,
	}

	alive := true
	ui.OnCleanup(func() { alive = false })

	var snapState checkboxPaintSnap
	var face ui.Element
	mark.Children(func() {
		face = ui.Box().
			Style(s.Position(s.Absolute), s.Insets(0)).
			PassThrough(true).
			IgnoreInput(true).
			AccessHidden(true).
			DimDisabled(false)
		face.DrawOver(func(p *ui.Painter, r ui.Rect) {
			if alive {
				if d := p.Disabled(); d != paintDisabled.Peek() {
					c.Post(func() {
						if alive {
							paintDisabled.Set(d)
						}
					})
				}
			}
			paintCheckboxFace(p, r, size, snapState)
		})
	})

	paintInit := false
	readers.WatchAny(func() any {
		sw := swell.Get()
		fp := fillAnim.Get()
		cp := checkAnim.Get()
		mp := minusAnim.Get()
		pDis := paintDisabled.Get()
		dis := readBool(o.Disabled, o.DisabledReader) || pDis
		hov := readBool(o.Hovered, o.HoveredReader)
		prs := readBool(o.Pressed, o.PressedReader)
		inv := readBool(o.Invalid, o.InvalidReader)
		rad := o.Radius
		if o.RadiusFunc != nil {
			rad = o.RadiusFunc()
		}
		cols := staticColors
		if o.Colors != nil {
			cols = o.Colors(dis)
		}
		return checkboxPaintSnap{
			swell:    sw,
			fill:     fp,
			check:    cp,
			minus:    mp,
			radius:   rad,
			hovered:  hov,
			pressed:  prs,
			disabled: dis,
			invalid:  inv,
			colors:   cols,
		}
	}, func(nextRaw, _ any) {
		snapState = nextRaw.(checkboxPaintSnap)
		if paintInit {
			face.Repaint()
		}
		paintInit = true
	})

	return mark
}

func paintCheckboxFace(p *ui.Painter, r ui.Rect, size float32, st checkboxPaintSnap) {
	if r.W <= 0 || r.H <= 0 {
		return
	}
	fp := clamp01(st.fill)
	uncheckedFill := paintutil.PainterColor(p, nil, st.colors.UncheckedFill)
	checkedFill := paintutil.PainterColor(p, nil, st.colors.CheckedFill)
	uncheckedBorder := paintutil.PainterColor(p, nil, st.colors.UncheckedBorder)
	hoverBorder := paintutil.PainterColor(p, nil, st.colors.HoverBorder)
	checkedBorder := paintutil.PainterColor(p, nil, st.colors.CheckedBorder)
	markInk := paintutil.PainterColor(p, nil, st.colors.MarkInk)
	pressGlow := paintutil.PainterColor(p, nil, st.colors.PressGlow)
	uncheckedPressGlow := paintutil.PainterColor(p, nil, st.colors.UncheckedPressGlow)

	restBorder := uncheckedBorder
	if !st.disabled && !st.invalid && (st.hovered || st.pressed) && hoverBorder.A != 0 {
		restBorder = hoverBorder
	}
	fillColor := uncheckedFill.Mix(checkedFill, fp)
	var edgeColor s.Color
	if checkedBorder.A != 0 {
		edgeColor = restBorder.Mix(checkedBorder, fp)
	} else {
		edgeColor = restBorder.Alpha(1 - fp)
	}

	glowColor := pressGlow
	if uncheckedPressGlow.A != 0 {
		glowColor = uncheckedPressGlow.Mix(pressGlow, fp)
	} else if fp < 1 {
		glowColor = pressGlow.Alpha(fp)
	}
	if st.disabled {
		glowColor = s.Transparent
	}

	maxExpand := size * checkboxExpandFraction
	expand := st.swell * maxExpand
	minExpand := -size * 0.04
	if expand < minExpand {
		expand = minExpand
	} else if expand > maxExpand*1.25 {
		expand = maxExpand * 1.25
	}
	radius := max(float32(0), st.radius+expand*0.45)

	box := ui.Rect{
		X: r.X - expand,
		Y: r.Y - expand,
		W: r.W + 2*expand,
		H: r.H + 2*expand,
	}
	if glowColor.A != 0 && st.swell > 0.02 {
		glowAlpha := min(float32(1), st.swell) * pressGlowMaxAlpha
		glowRect := ui.Rect{
			X: box.X - 1,
			Y: box.Y - 1,
			W: box.W + 2,
			H: box.H + 2,
		}
		p.Border(glowRect, glowColor.Alpha(glowAlpha), theme.BorderWidthBase, radius+1)
	}
	p.Fill(box, fillColor, radius)
	if edgeColor.A != 0 {
		p.Border(box, edgeColor, theme.BorderWidthBase, radius)
	}
	if st.check > strokeMinVisible {
		ink := markStrokeInk(markInk, fp, st.check)
		PaintCheckmark(p, box, st.check, ink)
	}
	if st.minus > strokeMinVisible {
		ink := markStrokeInk(markInk, fp, st.minus)
		PaintMinus(p, box, st.minus, ink)
	}
}

func markStrokeInk(ink s.Color, fillProg, strokeProg float32) s.Color {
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
func PaintCheckmark(p *ui.Painter, box ui.Rect, progress float32, ink s.Color) {
	if p == nil {
		return
	}
	ink = paintutil.PainterColor(p, nil, ink)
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
func PaintMinus(p *ui.Painter, box ui.Rect, progress float32, ink s.Color) {
	if p == nil {
		return
	}
	ink = paintutil.PainterColor(p, nil, ink)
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
