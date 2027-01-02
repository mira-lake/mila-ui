package choiceface

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/uimath"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	switchThumbStretchRatio       float32 = 0.42
	switchThumbSwellRatio         float32 = 0.34
	switchMaxStretchTravel        float32 = 0.58
	switchMaxPosOvershoot         float32 = 0.14
	switchTravelLevitateThreshold float32 = 0.15
	switchThumbBackdropBlendFloor float64 = 1.25
)

// SwitchPaintState exposes the latest paint-pass spring progress committed by
// SwitchTrack so caller-owned DrawOver corrections resolve colors from ColorPos
// while positioning the thumb from TravelPos and Swell.
type SwitchPaintState struct {
	TravelPos float32
	ColorPos  float32
	Swell     float32
	Disabled  bool
}

// SwitchColors holds the resolved palette for a switch frame at normalized progress pos.
type SwitchColors struct {
	Track           s.Color
	Thumb           s.Color
	Edge            s.Color
	ContentInk      s.Color
	ThumbContentInk s.Color
	// ThumbEdge paints an optional resting 1-DIP border around the thumb so a dark
	// thumb stays sharply bounded against a bright track on flat-surface appearances.
	ThumbEdge s.Color
	// ThumbRim paints a crisp 1-DIP border on the thumb while lifted proud of the track
	// so it reads clearly against light or OLED pure-black canvases.
	ThumbRim s.Color
	// ThumbShadow elevates the lifted thumb on Light/Dark appearances (transparent on OLED).
	ThumbShadow theme.ShadowSpec
	// PressGlow paints a subtle 1-DIP perimeter highlight on the track while pressed or dragged.
	// Leave transparent for OLED pure black, Busy and Disabled states.
	PressGlow s.Color
}

// SwitchTrackOptions configures a shared decorative, access-hidden switch track
// and thumb driven by the caller's native interactive owner element.
type SwitchTrackOptions struct {
	Width, Height float32
	ThumbSize     float32

	On                 bool
	OnReader           ui.Reader[bool]
	Pressed            bool
	PressedReader      ui.Reader[bool]
	Dragging           bool
	DraggingReader     ui.Reader[bool]
	DragPos            float32
	DragPosReader      ui.Reader[float32]
	Busy               bool
	BusyReader         ui.Reader[bool]
	Disabled           bool
	DisabledReader     ui.Reader[bool]
	ReduceMotion       bool
	ReduceMotionReader ui.Reader[bool]

	// Colors resolves the track, thumb, border, content ink and optional press glow
	// for the clamped normalized color transition progress pos in [0, 1] and effective
	// disabled state. SwitchTrack drives pos with a critically damped color spring so
	// high-contrast tracks transition smoothly without overshoot flicker.
	Colors func(pos float32, disabled bool) SwitchColors
	// TrackContent optionally builds decorative text or icons beside the thumb.
	// ink updates reactively as the thumb travels or the theme changes.
	TrackContent func(ink ui.Reader[s.Color])
	// ThumbContent optionally builds a decorative icon or busy indicator inside the thumb.
	// ink updates reactively as the thumb travels or the theme changes.
	ThumbContent func(ink ui.Reader[s.Color])
	// PaintState, when non-nil, receives the latest travel, color, swell, and
	// disabled snapshot committed by SwitchTrack so caller-owned DrawOver
	// corrections stay aligned with both springs.
	PaintState *SwitchPaintState
}

type switchPaintSnap struct {
	pos      float32
	colorPos float32
	swell    float32
	colors   SwitchColors
	disabled bool
	busy     bool
	rtl      bool
}

type switchInkReader struct {
	colors ui.Reader[*SwitchColors]
	thumb  bool
}

// Get subscribes to the switch color snapshot and returns the selected ink color.
func (r switchInkReader) Get() s.Color {
	cols := r.colors.Get()
	if cols == nil {
		return s.Color{}
	}
	if r.thumb {
		return cols.ThumbContentInk
	}
	return cols.ContentInk
}

// Peek returns the latest switch ink color without subscribing.
func (r switchInkReader) Peek() s.Color {
	cols := r.colors.Peek()
	if cols == nil {
		return s.Color{}
	}
	if r.thumb {
		return cols.ThumbContentInk
	}
	return cols.ContentInk
}

// SwitchColorOptions supplies optional overrides for ResolveSwitchColors.
// Zero values use the standard theme roles and tok.Surface.Canvas as backdrop.
type SwitchColorOptions struct {
	// Host is the backing surface behind the track used when compositing
	// translucent track colors. Zero defaults to tok.Surface.Canvas.
	Host s.Color
	// Invalid highlights the track edge and press glow with the danger mark.
	Invalid bool
	// OnColor overrides the resolved active track fill when non-transparent.
	OnColor s.Color
	// OffColor overrides the resolved inactive track fill when non-transparent.
	OffColor s.Color
}

// ResolveSwitchColors resolves the shared track, thumb, outline, resting thumb
// edge, lift rim, shadow, glow, and content inks for a switch at normalized
// progress pos in [0, 1]. Standalone toggles, menu inline switches, and compact
// toolbar switches share this palette across Light, Dark, and pure-black OLED
// appearances.
func ResolveSwitchColors(tok *theme.Tokens, pos float32, disabled bool, o SwitchColorOptions) SwitchColors {
	if tok == nil {
		tok = theme.TokensOf().Peek()
	}
	if disabled {
		return SwitchColors{
			Track:           tok.Disabled.Surface,
			Thumb:           tok.Disabled.Icon,
			Edge:            tok.Disabled.Border,
			ContentInk:      tok.Disabled.Text,
			ThumbContentInk: tok.Disabled.Surface,
		}
	}
	pos = clamp01(pos)
	host := o.Host
	if host.A == 0 {
		host = tok.Surface.Canvas
	}
	opaqueHost := theme.Composite(host, tok.Surface.Canvas)
	active, onInk := tok.Selection.ControlFill, tok.Selection.ControlInk
	onThumb := onInk
	inactive, offInk, offThumb := tok.Surface.Inset, tok.Text.Primary, tok.Border.Control
	flatSurface := inactive == tok.Surface.Canvas && tok.Surface.Base == tok.Surface.Canvas
	if flatSurface {
		inactive = tok.Surface.Hover
		offThumb = tok.Text.Muted
	}
	if o.OnColor.A != 0 || active.A != 255 {
		if o.OnColor.A != 0 {
			active = o.OnColor
		}
		active, onInk = opaqueSwitchTrackColor(tok, active)
		onThumb = switchOnThumbColor(*tok, active, onInk)
	}
	var thumbEdge s.Color
	if flatSurface && (switchOnThumbMergesIntoBackdrop(active, onThumb, opaqueHost) || switchOnThumbMergesIntoBackdrop(active, onThumb, tok.Surface.Canvas)) {
		opaqueTrack := theme.Composite(active, opaqueHost)
		candidate := theme.Composite(tok.Border.Hairline, opaqueTrack)
		onThumb = paintutil.FitInk(candidate, opaqueHost, switchThumbBackdropBlendFloor, theme.ContrastPole(opaqueHost))
		thumbEdge = tok.Surface.Hover.Alpha(pos)
	}
	if o.OffColor.A != 0 {
		inactive, offInk = opaqueSwitchTrackColor(tok, o.OffColor)
		offThumb = switchOnThumbColor(*tok, inactive, offInk)
	}
	trackColor := inactive.Mix(active, pos)
	backdrop := theme.Composite(trackColor, opaqueHost)
	ink, thumb := switchInks(backdrop, offInk, offThumb, onInk, onThumb, pos)
	edge := tok.Border.Control.Alpha(1 - pos)
	if o.OffColor.A != 0 {
		edge = s.Transparent
	}
	if o.Invalid {
		edge = tok.Status.Danger.Mark
	}
	thumbRim := tok.Border.Strong
	var glow s.Color
	thumbShadow := tok.Shadow.Subtle
	if thumbShadow.Color.A != 0 {
		if o.Invalid {
			glow = tok.Status.Danger.Mark
		} else {
			glow = tok.Border.Strong.Mix(active, pos)
		}
	}
	return SwitchColors{
		Track:           trackColor,
		Thumb:           thumb,
		Edge:            edge,
		ContentInk:      ink,
		ThumbContentInk: backdrop,
		ThumbEdge:       thumbEdge,
		ThumbRim:        thumbRim,
		ThumbShadow:     thumbShadow,
		PressGlow:       glow,
	}
}

func switchOnThumbMergesIntoBackdrop(track, thumb, backdrop s.Color) bool {
	opaqueTrack := theme.Composite(track, backdrop)
	opaqueThumb := theme.Composite(thumb, opaqueTrack)
	return theme.RelativeLuminance(opaqueTrack) > theme.RelativeLuminance(opaqueThumb) &&
		theme.ContrastRatio(opaqueThumb, backdrop) < switchThumbBackdropBlendFloor
}

func opaqueSwitchTrackColor(tok *theme.Tokens, col s.Color) (track, ink s.Color) {
	col = paintutil.TokenColor(tok, col)
	if col.A == 0 {
		col = tok.Action.Primary
	}
	col = theme.WithAlpha8(col, 255)
	return col, theme.ContrastPole(col)
}

func switchOnThumbColor(tok theme.Tokens, track, fallbackInk s.Color) s.Color {
	white := tok.Status.Neutral.OnFill
	if theme.ContrastRatio(white, track) >= theme.ContrastNonText {
		return white
	}
	return fallbackInk
}

func switchInks(backdrop, offInk, offThumb, onInk, onThumb s.Color, pos float32) (ink, thumb s.Color) {
	switch pos {
	case 0:
		return offInk, paintutil.FitInk(offThumb, backdrop, theme.ContrastNonText, offInk)
	case 1:
		return onInk, paintutil.FitInk(onThumb, backdrop, theme.ContrastNonText, onInk)
	default:
		return theme.ContrastInk(backdrop, offInk, onInk), paintutil.FitAnimatedInk(backdrop, offThumb, onThumb, theme.ContrastNonText)
	}
}

const (
	swBitOn uint64 = 1 << iota
	swBitDragging
	swBitBusy
	swBitSnap
	swBitDragSnapOK
)

func syncSwitchAnim(anim *ui.Animated, travelAnim ui.Animation, next, prev uint64, first bool) {
	target := float32(0)
	if next&swBitOn != 0 {
		target = 1
	}
	dpos := math.Float32frombits(uint32(next >> 32))
	if first || next&swBitSnap != 0 {
		if next&swBitDragSnapOK != 0 {
			paintutil.Snap(anim, dpos)
		} else {
			paintutil.Snap(anim, target)
		}
		return
	}
	busy := next&swBitBusy != 0
	if next&swBitDragging != 0 && !busy {
		anim.Animate(dpos, switchDragFollowSpring)
		return
	}
	spring := travelAnim
	if busy {
		spring = fillEnterSpring
	}
	prevDragging := prev&swBitDragging != 0
	prevBusy := prev&swBitBusy != 0
	if anim.Target() != target || (prevDragging || prevBusy != busy) && !ui.Untrack(anim.Settled) || anim.Peek() != target && ui.Untrack(anim.Settled) {
		anim.Animate(target, spring)
	}
}

// SwitchTrack renders a shared pill switch track and thumb with underdamped spring
// travel, press swell, directional pill stretch and live drag tracking. Callers keep
// ownership of native input, focus and accessibility on owner. All spring travel,
// stretch and levitation run strictly in the paint pass with zero layout churn.
func SwitchTrack(owner ui.Element, o SwitchTrackOptions) ui.Element {
	c := ui.Current()
	reduced := reduceReader(o.ReduceMotion, o.ReduceMotionReader)
	paintDisabled := ui.NewSignal(false)

	track := ui.Box().
		Style(s.Width(o.Width), s.Height(o.Height), s.NoShrink(true)).
		AccessHidden(true)

	rtlSig := mount.WatchRTL(c, track)
	inViewTarget := owner
	if !inViewTarget.Valid() {
		inViewTarget = track
	}
	gate := overlay.TrackAvailability(inViewTarget, nil, nil)

	effectiveDisabled := ui.NewMemo(func() bool {
		dis := readBool(o.Disabled, o.DisabledReader)
		busy := readBool(o.Busy, o.BusyReader)
		pDis := paintDisabled.Get()
		return dis || (!busy && pDis)
	})

	initOn := o.On
	if !readers.IsNil(o.OnReader) {
		initOn = o.OnReader.Peek()
	}
	initPos := float32(0)
	if initOn {
		initPos = 1
	}
	posAnim := ui.NewAnimated(initPos, switchThumbSpring)
	colorAnim := ui.NewAnimated(initPos, switchTrackColorSpring)
	swellAnim := ui.NewAnimated(0, switchLandSpring)

	initialized := false
	readers.WatchUint64(func() uint64 {
		a := gate.Get()
		red := reduced.Get()
		dis := effectiveDisabled.Get()
		on := readBool(o.On, o.OnReader)
		drg := readBool(o.Dragging, o.DraggingReader)
		rawDragPos := o.DragPos
		if !readers.IsNil(o.DragPosReader) {
			rawDragPos = o.DragPosReader.Get()
		}
		dpos := clamp01(rawDragPos)
		busy := readBool(o.Busy, o.BusyReader)
		bits := uint64(math.Float32bits(dpos)) << 32
		if on {
			bits |= swBitOn
		}
		if drg {
			bits |= swBitDragging
		}
		if busy {
			bits |= swBitBusy
		}
		if red || dis || a.Hidden || a.Inactive || !a.InView {
			bits |= swBitSnap
		}
		if drg && !dis && !busy && !a.Hidden && !a.Inactive && a.InView {
			bits |= swBitDragSnapOK
		}
		return bits
	}, func(next, prev uint64) {
		first := !initialized
		initialized = true
		syncSwitchAnim(posAnim, switchThumbSpring, next, prev, first)
		syncSwitchAnim(colorAnim, switchTrackColorSpring, next, prev, first)
	})

	readers.WatchInt(func() int {
		a := gate.Get()
		red := reduced.Get()
		dis := effectiveDisabled.Get()
		busy := readBool(o.Busy, o.BusyReader)
		prs := readBool(o.Pressed, o.PressedReader)
		drg := readBool(o.Dragging, o.DraggingReader)
		on := readBool(o.On, o.OnReader)
		settled := posAnim.Settled()

		if red || dis || busy || a.Hidden || a.Inactive || !a.InView {
			return 2
		}
		if prs || drg {
			return 1
		}
		if !settled {
			target := float32(0)
			if on {
				target = 1
			}
			d := posAnim.Get() - target
			if d < 0 {
				d = -d
			}
			if d > switchTravelLevitateThreshold {
				return 1
			}
		}
		return 0
	}, func(goal, _ int) {
		if goal == 2 {
			paintutil.Snap(swellAnim, 0)
			return
		}
		if goal == 1 {
			swellAnim.Animate(1, switchLevitateSpring)
		} else if swellAnim.Peek() != 0 || !ui.Untrack(swellAnim.Settled) || swellAnim.Velocity() != 0 {
			swellAnim.Animate(0, switchLandSpring)
		}
	})

	colorsMemo := ui.NewMemoFunc(func() *SwitchColors {
		pos := clamp01(colorAnim.Get())
		dis := effectiveDisabled.Get()
		var cols SwitchColors
		if o.Colors != nil {
			cols = o.Colors(pos, dis)
		}
		return &cols
	}, func(a, b *SwitchColors) bool {
		return a != nil && b != nil && *a == *b
	})

	inset := (o.Height - o.ThumbSize) / 2
	travel := max(float32(0), o.Width-o.ThumbSize-2*inset)

	alive := true
	ui.OnCleanup(func() { alive = false })

	var snapState switchPaintSnap
	var trackFace, thumbFace ui.Element

	track.Children(func() {
		trackFace = ui.Box().
			Style(s.Position(s.Absolute), s.Insets(0)).
			PassThrough(true).
			IgnoreInput(true).
			AccessHidden(true).
			DimDisabled(false)
		trackFace.Draw(func(p *ui.Painter, r ui.Rect) {
			syncPaintDisabled(c, &alive, paintDisabled, p.Disabled())
			paintSwitchTrackFace(p, r, o.Height/2, snapState)
		})

		if o.TrackContent != nil {
			o.TrackContent(switchInkReader{colors: colorsMemo})
		}

		thumbFace = ui.Box().
			Style(s.Position(s.Absolute), s.Insets(0)).
			PassThrough(true).
			IgnoreInput(true).
			AccessHidden(true).
			DimDisabled(false)
		thumbFace.Draw(func(p *ui.Painter, r ui.Rect) {
			paintSwitchThumbFace(p, r, o.ThumbSize, inset, travel, snapState)
		})

		if o.ThumbContent != nil {
			thumbInk := switchInkReader{colors: colorsMemo, thumb: true}
			ui.Box().
				Style(
					s.Position(s.Absolute),
					s.Top(inset),
					s.InsetStart(inset),
					s.Width(o.ThumbSize),
					s.Height(o.ThumbSize),
					s.Align(s.Center),
					s.Justify(s.Center),
					ui.LivePose(func() s.Transform {
						pos := posAnim.Get()
						sw := swellAnim.Get()
						rtl := rtlSig.Get()
						dx := switchThumbContentOffset(pos, sw, o.ThumbSize, travel, rtl)
						if dx == 0 {
							return s.Transform{}
						}
						return s.Transform{X: dx}
					}),
				).
				PassThrough(true).
				IgnoreInput(true).
				AccessHidden(true).
				Children(func() { o.ThumbContent(thumbInk) })
		}
	})

	mounted := false
	readers.WatchAny(func() any {
		var cols SwitchColors
		if p := colorsMemo.Get(); p != nil {
			cols = *p
		}
		return switchPaintSnap{
			pos:      posAnim.Get(),
			colorPos: clamp01(colorAnim.Get()),
			swell:    swellAnim.Get(),
			colors:   cols,
			disabled: effectiveDisabled.Get(),
			busy:     readBool(o.Busy, o.BusyReader),
			rtl:      rtlSig.Get(),
		}
	}, func(nextRaw, _ any) {
		snapState = nextRaw.(switchPaintSnap)
		if o.PaintState != nil {
			*o.PaintState = SwitchPaintState{
				TravelPos: snapState.pos,
				ColorPos:  snapState.colorPos,
				Swell:     snapState.swell,
				Disabled:  snapState.disabled,
			}
		}
		if mounted {
			trackFace.Repaint()
			thumbFace.Repaint()
		}
	})
	mounted = true

	return track
}

func switchThumbGeometry(pos, swell, thumbSize, travel, inset float32) (start, top, w, h float32) {
	if !uimath.IsFinite(pos) {
		pos = 0
	}
	if !uimath.IsFinite(swell) {
		swell = 0
	}
	thumbSize = uimath.FiniteNonNegative(thumbSize)
	travel = uimath.FiniteNonNegative(travel)
	if !uimath.IsFinite(inset) {
		inset = 0
	}
	colorPos := uimath.Clamp01Finite(pos)
	visualPos := uimath.Clamp(pos, -switchMaxPosOvershoot, 1+switchMaxPosOvershoot)
	extraW := min(travel*switchMaxStretchTravel, thumbSize*switchThumbStretchRatio*max(float32(0), swell))
	extraH := uimath.Clamp(thumbSize*switchThumbSwellRatio*swell, -thumbSize*0.08, thumbSize*0.42)
	w = thumbSize + extraW
	h = thumbSize + extraH
	start = inset + visualPos*travel - colorPos*extraW
	top = inset - extraH/2
	return start, top, w, h
}

func switchThumbContentOffset(pos, swell, thumbSize, travel float32, rtl bool) float32 {
	start, _, w, _ := switchThumbGeometry(pos, swell, thumbSize, travel, 0)
	dx := start + (w-thumbSize)*0.5
	if rtl {
		return -dx
	}
	return dx
}

// PaintSwitchFace repaints a switch track and thumb using SwitchTrack's exact
// geometry and paint order. Callers applying a DrawOver theme or first-frame
// disabled correction pass SwitchPaintState captured from SwitchTrack together
// with colors resolved from state.ColorPos.
func PaintSwitchFace(p *ui.Painter, r ui.Rect, thumbSize float32, state SwitchPaintState, cols SwitchColors, disabled, busy, rtl bool) {
	if p == nil || !uimath.IsFinite(r.X) || !uimath.IsFinite(r.Y) || !uimath.FinitePositive(r.W) || !uimath.FinitePositive(r.H) || !uimath.FinitePositive(thumbSize) {
		return
	}
	swell := state.Swell
	if disabled || busy || !uimath.IsFinite(swell) {
		swell = 0
	}
	pos := state.TravelPos
	if !uimath.IsFinite(pos) {
		pos = 0
	}
	st := switchPaintSnap{
		pos:      pos,
		colorPos: uimath.Clamp01Finite(state.ColorPos),
		swell:    swell,
		colors:   cols,
		disabled: disabled,
		busy:     busy,
		rtl:      rtl,
	}
	inset := (r.H - thumbSize) / 2
	travel := max(float32(0), r.W-thumbSize-2*inset)
	paintSwitchTrackFace(p, r, r.H/2, st)
	paintSwitchThumbFace(p, r, thumbSize, inset, travel, st)
}

func paintSwitchTrackFace(p *ui.Painter, r ui.Rect, trackRadius float32, st switchPaintSnap) {
	if p == nil || r.W <= 0 || r.H <= 0 {
		return
	}
	trackColor := paintutil.PainterColor(p, nil, st.colors.Track)
	edge := paintutil.PainterColor(p, nil, st.colors.Edge)
	glow := paintutil.PainterColor(p, nil, st.colors.PressGlow)
	effDis := st.disabled || (!st.busy && p.Disabled())
	if effDis || st.busy {
		glow = s.Transparent
	}
	if glow.A != 0 && uimath.IsFinite(st.swell) && st.swell > 0.02 {
		glowAlpha := min(float32(1), st.swell) * pressGlowMaxAlpha
		glowRect := ui.Rect{X: r.X - 1, Y: r.Y - 1, W: r.W + 2, H: r.H + 2}
		p.Border(glowRect, glow.Alpha(glowAlpha), theme.BorderWidthBase, trackRadius+1)
	}
	if trackColor.A != 0 {
		p.Fill(r, trackColor, trackRadius)
	}
	if edge.A != 0 {
		p.Border(r, edge, theme.BorderWidthBase, trackRadius)
	}
}

func paintSwitchThumbFace(p *ui.Painter, r ui.Rect, thumbSize, inset, travel float32, st switchPaintSnap) {
	if p == nil || r.W <= 0 || r.H <= 0 || !uimath.FinitePositive(thumbSize) {
		return
	}
	effDis := st.disabled || (!st.busy && p.Disabled())
	swell := st.swell
	if effDis || st.busy || !uimath.IsFinite(swell) {
		swell = 0
	}
	thumbStart, thumbTop, thumbW, thumbH := switchThumbGeometry(st.pos, swell, thumbSize, travel, inset)
	thumbX := r.X + thumbStart
	if st.rtl {
		thumbX = r.X + r.W - thumbStart - thumbW
	}
	thumbRect := ui.Rect{
		X: thumbX,
		Y: r.Y + thumbTop,
		W: thumbW,
		H: thumbH,
	}
	thumbRadius := thumbH / 2
	if !effDis && !st.busy && swell > 0.02 {
		lift := min(float32(1), swell)
		if sh := st.colors.ThumbShadow; sh.Color.A != 0 {
			sh.Color = paintutil.PainterColor(p, nil, sh.Color).Alpha(lift)
			sh.Paint(p, thumbRect, thumbRadius)
		}
	}
	thumbColor := paintutil.PainterColor(p, nil, st.colors.Thumb)
	if thumbColor.A != 0 {
		p.Fill(thumbRect, thumbColor, thumbRadius)
	}
	if edge := paintutil.PainterColor(p, nil, st.colors.ThumbEdge); edge.A != 0 {
		p.Border(thumbRect, edge, theme.BorderWidthBase, thumbRadius)
	}
	if !effDis && !st.busy && swell > 0.02 {
		lift := min(float32(1), swell)
		if rim := paintutil.PainterColor(p, nil, st.colors.ThumbRim); rim.A != 0 {
			p.Border(thumbRect, rim.Alpha(lift), theme.BorderWidthBase, thumbRadius)
		}
	}
}
