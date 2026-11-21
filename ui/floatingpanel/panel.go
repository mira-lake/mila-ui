package floatingpanel

import (
	"slices"
	"time"

	"github.com/egoist/mygo/plugins/glass"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	defaultPanelWidth  float32 = 360
	minPanelWidth      float32 = 220
	panelEdgeMargin    float32 = 12
	panelAnchorGap     float32 = 8
	defaultEstPanelH   float32 = 196
	maxMorphShiftX     float32 = 18
	maxMorphShiftY     float32 = 12
	backdropBlurRadius float32 = 3
	exitMotionDuration         = 115 * time.Millisecond
)

// TriggerOptions configures a Trigger button for a floating panel.
// Style controls the button appearance; Icon is optional. Anchor optionally
// supplies a caller-retained handle to bind to this trigger: when nil, Trigger
// binds state.Anchor(), which supports at most one mounted default Trigger per
// State in a build. Pass distinct Anchor handles (and keys) when mounting
// multiple triggers that share one State. OnOpen overrides the default
// state.Open call when the caller needs to initialize draft state first.
type TriggerOptions struct {
	Style  button.ButtonStyle
	Icon   *ui.SVG
	Anchor *ui.Handle
	OnOpen func()
}

// PanelOptions configures an anchored floating panel surface.
// Width defaults to 360 DIP and clamps to the viewport with 12 DIP edge margins.
// Backdrop defaults to BackdropScrim. ReduceMotion disables entrance/exit
// motion in addition to the system preference.
//
// FallbackFocus optionally supplies a mounted handle to receive focus on close
// if the active anchor is unmounted or disabled (otherwise Panel falls back to
// State.Anchor() when distinct and mounted, or leaves focus unforced without
// queueing a pending request on an absent handle).
//
// OnClose is invoked at most once per open-to-close transition on every close
// path: Cancel, header close, Escape, backdrop click, accepted or unchanged
// TextPanel confirmation, programmatic State.Close(), and Source.ID replacement.
// It is not invoked when validation fails and keeps the panel open.
type PanelOptions struct {
	Title           string
	Subtitle        string
	Icon            *ui.SVG
	Width           float32
	Placement       Placement
	Backdrop        BackdropStyle
	ShowCloseButton bool
	ReduceMotion    bool
	Appearance      *theme.Appearance
	FallbackFocus   *ui.Handle
	OnClose         func()
}

// Trigger renders a button bound to o.Anchor when non-nil, or to state.Anchor()
// otherwise. Because each ui.Handle may bind to at most one control per build,
// mount at most one default Trigger (o.Anchor == nil) per State, or pass a
// distinct caller-retained o.Anchor for each trigger sharing state. Clicking it
// invokes o.OnOpen when supplied, or opens state anchored to this button.
// Key before calling when rendering multiple triggers.
func Trigger(c *ui.Context, state *State, label string, o TriggerOptions) ui.Element {
	if state == nil {
		return ui.Element{}
	}
	anchor := o.Anchor
	if anchor == nil {
		anchor = state.Anchor()
	}
	b := button.Button(c, label, button.ButtonOptions{
		Style: o.Style,
		Icon:  o.Icon,
	}).Bind(anchor)
	if !o.Style.Disabled {
		b.OnClick(func() {
			if o.OnOpen != nil {
				o.OnOpen()
				return
			}
			state.Open(anchor)
		})
	}
	return b
}

// Panel renders an anchored, position-aware floating panel while state is open
// or finishing its inert paint-only closing glide. Call on every build with a
// stable key so exit motion, OnClose notification, and focus return run cleanly.
// Callbacks run synchronously while visible; never retain Elements across builds.
//
// While open, Panel establishes a modal overlay scope with Escape and
// outside-click dismissal, keeps header and footer stationary around a
// scrolling body, and clamps to the viewport using current layout height. The
// moment close begins, Panel releases the modal scope and restores focus
// immediately while the visual copy glides out inertly via paint-only
// AnimatePose without rebuilding the surrounding window tree.
func Panel(c *ui.Context, state *State, o PanelOptions, body, footer func()) ui.Element {
	if state == nil {
		return ui.Element{}
	}
	defer func() {
		// A host may close and reopen between builds. Deliver each close
		// after constructing this generation's controls and callbacks.
		n := state.pendingCloses
		if n == 0 {
			return
		}
		state.pendingCloses = 0
		if o.OnClose != nil {
			for range n {
				o.OnClose()
			}
		}
		c.Invalidate()
	}()

	if state.cancelFocus != nil {
		state.cancelFocus.CancelFocus(c)
		state.cancelFocus = nil
	}
	if state.pendingFocus != nil {
		pf := state.pendingFocus
		state.pendingFocus = nil
		if !pf.Focused(c) {
			pf.CancelFocus(c)
			if !state.open {
				requestCloseFocus(c, state, o, state.focusReturnNext)
			}
		}
	}

	hidden := c.WindowHidden()
	reduceMotion := o.ReduceMotion || c.Preferences().ReduceMotion || hidden
	now := c.Now()
	if state.returnFocus {
		beginClose(c, state, o, reduceMotion, now)
	}

	closing := !state.open && !reduceMotion && now.Before(state.closingUntil)
	if closing {
		c.After(state.closingUntil.Sub(now))
	} else if !state.open {
		state.closingUntil = time.Time{}
		return ui.Element{}
	}

	measuredHeight := state.panelHandle.Bounds(c).H
	if state.open && measuredHeight > 0 {
		state.lastPanelH = measuredHeight
	}

	winW, winH := c.Size()
	if winW <= 0 {
		winW = 640
	}
	if winH <= 0 {
		winH = 480
	}

	edgeMarginX := min(panelEdgeMargin, max(0, (winW-1)*0.5))
	edgeMarginY := min(panelEdgeMargin, max(0, (winH-1)*0.5))
	maxAvailW := winW - 2*edgeMarginX
	maxAvailH := winH - 2*edgeMarginY

	panelW := o.Width
	if panelW <= 0 {
		panelW = defaultPanelWidth
	}
	panelW = min(max(panelW, minPanelWidth), maxAvailW)

	estH := state.lastPanelH
	if estH <= 0 {
		estH = defaultEstPanelH
	}
	estH = min(estH, maxAvailH)

	anchor := state.activeAnchor
	var measuredAnchor ui.Rect
	if anchor != nil {
		measuredAnchor = anchor.Bounds(c)
		if measuredAnchor.W > 0 && measuredAnchor.H > 0 {
			state.anchorRect = measuredAnchor
		}
	}
	anchorRect := state.anchorRect
	rtl := c.Direction() == ui.RightToLeft
	layout := resolvePanelLayout(winW, winH, edgeMarginX, edgeMarginY, panelW, estH, anchorRect, o.Placement, rtl)

	t := c.Theme()
	mode := theme.ModeOf(t)
	highContrast := t.FocusRingWidth >= 3 || c.Preferences().HighContrast
	cardBorder := theme.FloatingBorderColor(t)
	if highContrast {
		cardBorder = t.Border
	}
	shadowY, shadowBlur, shadowSpread, shadowAlpha := float32(12), float32(32), float32(-4), float32(0.12)
	if t.Dark {
		shadowY, shadowBlur, shadowSpread, shadowAlpha = 16, 36, -4, 0.48
		cardBorder = t.Border
	}

	type fpOverlayKey struct {
		state *State
		gen   uint64
	}

	var dlg ui.Element
	ui.Overlay(c, func() {
		c.Key(fpOverlayKey{state: state, gen: state.openGeneration})
		back := ui.Box(c).Absolute().Left(0).Top(0).Right(0).Bottom(0)
		if state.open {
			dismissed := back.Clicked() || back.OverlayShortcut(0, ui.KeyEscape)
			if dismissed {
				state.Close()
				beginClose(c, state, o, reduceMotion, now)
				if !now.Before(state.closingUntil) {
					back.IgnoreInput(true).AccessHidden(true)
					c.Invalidate()
					return
				}
				c.After(state.closingUntil.Sub(now))
			} else {
				back.Modal()
			}
		}

		styleBackdrop(back, t, o.Backdrop)
		if !state.open {
			back.IgnoreInput(true).AccessHidden(true)
		}

		buildCard := func() ui.Element {
			card := surface.StyleFloating(c, ui.Box(c), []*theme.Appearance{o.Appearance}).
				NoShadow().
				Column().
				Width(panelW).MaxHeight(maxAvailH).MinWidth(0).Shrink(0).
				Radius(theme.RadiusPanel).
				Border(1, cardBorder).
				Shadow(0, shadowY, shadowBlur, shadowSpread, ui.RGBA(0, 0, 0, shadowAlpha)).
				Label(o.Title).Description(o.Subtitle).
				Clip().
				IgnoreInput(!state.open).
				AccessHidden(!state.open)
			if mode == theme.AppearanceDark {
				card.DrawOver(func(p *ui.Painter, r ui.Rect) {
					if r.W > theme.RadiusPanel*2 {
						p.Line(r.X+theme.RadiusPanel, r.Y+1.5, r.X+r.W-theme.RadiusPanel, r.Y+1.5, 1, ui.RGBA(255, 255, 255, 0.06))
					}
				})
			}
			if state.open {
				card.Role(ui.RoleDialog).Bind(&state.panelHandle)
				_ = card.Clicked()
				if !hidden {
					// Placement uses committed geometry. Follow a size or anchor
					// change discovered during layout, including reduced-motion builds.
					services := c.Services()
					card.Draw(func(_ *ui.Painter, r ui.Rect) {
						if r.H != measuredHeight || (anchor != nil && anchor.Bounds(c) != measuredAnchor) {
							services.Invalidate()
						}
					})
				}
			}
			return card
		}

		back.Children(func() {
			slot := ui.Column(c).
				Absolute().Left(layout.panelX).Top(edgeMarginY).
				Width(panelW).Height(maxAvailH)
			if !state.open {
				slot.IgnoreInput(true).AccessHidden(true)
			}
			slot.Children(func() {
				switch {
				case !layout.hasAnchor:
					ui.Box(c).Grow(36).Shrink(1).MinHeight(0)
					dlg = buildCard()
					ui.Box(c).Grow(64).Shrink(1).MinHeight(0)
				case layout.placeAbove:
					ui.Box(c).Grow(1).Shrink(1).MinHeight(0)
					dlg = buildCard()
					ui.Box(c).Height(layout.bottomGap).Shrink(1).MinHeight(0)
				default:
					ui.Box(c).Height(layout.topGap).Shrink(1).MinHeight(0)
					dlg = buildCard()
				}
			})
		})

		firstOpenFrame := false
		if state.open {
			if state.enteredGen != state.openGeneration {
				firstOpenFrame = true
				state.enteredGen = state.openGeneration
			}
			state.exitDX, state.exitDY = morphStartOffset(layout.panelX, layout.estY, panelW, estH, anchorRect, layout.hasAnchor)
		}

		if !reduceMotion {
			if state.open {
				backPose := ui.Pose{}
				dlgPose := ui.Pose{}
				if firstOpenFrame {
					backPose = ui.Pose{Fade: 1}
					dlgPose = ui.Pose{X: state.exitDX, Y: state.exitDY, Scale: 0.96, Fade: 1}
					c.Invalidate()
				}
				back.AnimatePose(backPose, ui.Animation{
					Duration: 150 * time.Millisecond,
					Ease:     ui.EaseOut,
				})
				dlg.AnimatePose(dlgPose, ui.Animation{
					Spring: ui.SpringOptions{Duration: 230 * time.Millisecond, Bounce: 0.04},
				})
			} else {
				exitAnim := ui.Animation{
					Duration: exitMotionDuration,
					Ease:     ui.EaseIn,
				}
				back.AnimatePose(ui.Pose{Fade: 1}, exitAnim)
				dlg.AnimatePose(ui.Pose{X: state.exitDX * 0.45, Y: state.exitDY * 0.45, Scale: 0.97, Fade: 1}, exitAnim)
			}
		}
	})

	if !dlg.Valid() {
		return ui.Element{}
	}

	// Build descendants after Overlay returns so AutoFocus / explicit focus
	// inside the panel never overwrites MyGo's saved opener target.
	return dlg.Children(func() {
		hasHeader := o.Title != "" || o.Subtitle != "" || o.Icon != nil || o.ShowCloseButton
		if hasHeader {
			renderHeader(c, state, o)
		}
		if body != nil {
			topPad := float32(16)
			if hasHeader {
				topPad = 6
			}
			bottomPad := float32(16)
			if footer != nil {
				bottomPad = 14
			}
			c.Key("fp-body")
			ui.Scroll(c).TrackScroll(&state.bodyScroll).
				FillWidth().MinWidth(0).MinHeight(0).Shrink(1).
				Padding(topPad, 16, bottomPad, 16).Gap(12).
				Children(body)
		}
		if footer != nil {
			c.Key("fp-footer")
			footerBorder := t.Border.Alpha(0.45)
			if mode == theme.AppearanceBlack || highContrast {
				footerBorder = t.Border
			}
			bar := ui.Row(c).FillWidth().MinWidth(0).Shrink(0).Wrap().Padding(10, min(16, panelW/10)).Gap(8).
				AlignItems(ui.Center).Justify(ui.End).
				BorderWidth(1, 0, 0, 0).BorderColor(footerBorder)
			switch mode {
			case theme.AppearanceLight:
				bar.Background(t.Surface.Alpha(0.55))
			case theme.AppearanceDark:
				bar.Background(ui.RGBA(0, 0, 0, 0.14))
			}
			bar.Children(footer)
		}
	})
}

func beginClose(c *ui.Context, state *State, o PanelOptions, reduceMotion bool, now time.Time) {
	if !reduceMotion && state.enteredGen == state.openGeneration {
		state.closingUntil = now.Add(exitMotionDuration)
	}
	state.returnFocus = false
	requestCloseFocus(c, state, o, 0)
}

func requestCloseFocus(c *ui.Context, state *State, o PanelOptions, first int) {
	candidates := [3]*ui.Handle{state.activeAnchor, o.FallbackFocus, &state.anchor}
	for i := first; i < len(candidates); i++ {
		h := candidates[i]
		if h == nil || slices.Contains(candidates[:i], h) {
			continue
		}
		el := c.Resolve(*h)
		if el.Valid() {
			if el.IsDisabled() {
				continue
			}
		} else if r := h.Bounds(c); r.W <= 0 && r.H <= 0 {
			continue
		}
		h.Focus(c)
		state.pendingFocus = h
		state.focusReturnNext = i + 1
		c.Invalidate()
		return
	}
}

func renderHeader(c *ui.Context, state *State, o PanelOptions) {
	t := c.Theme()
	mode := theme.ModeOf(t)
	highContrast := t.FocusRingWidth >= 3 || c.Preferences().HighContrast
	hasSubtitle := o.Subtitle != ""
	align := ui.Center
	if hasSubtitle {
		align = ui.Start
	}
	row := ui.Row(c).FillWidth().Shrink(0).Padding(14, 16, 10, 16).Gap(10).AlignItems(align)
	if state.bodyScroll.Y > 0 {
		sep := t.Border.Alpha(0.45)
		if mode == theme.AppearanceBlack || highContrast {
			sep = t.Border
		}
		row.DrawOver(func(p *ui.Painter, r ui.Rect) {
			p.Line(r.X, r.Y+r.H-0.5, r.X+r.W, r.Y+r.H-0.5, 1, sep)
		})
	}
	row.Children(func() {
		if o.Icon != nil {
			boxSize, boxRadius, iconSize := float32(28), float32(8), float32(14)
			if hasSubtitle {
				boxSize, boxRadius, iconSize = 32, 9, 15
			}
			badge := ui.Box(c).Size(boxSize, boxSize).Shrink(0).Center().Radius(boxRadius).AccessHidden(true)
			if hasSubtitle {
				badge.Margin(2, 0, 0, 0)
			}
			switch mode {
			case theme.AppearanceBlack:
				badge.Border(1, t.Border)
			case theme.AppearanceDark:
				edge := t.Border.Alpha(0.65)
				if highContrast {
					edge = t.Border
				}
				badge.Background(t.Text.Alpha(0.06)).Border(1, edge)
			default:
				edge := t.Border.Alpha(0.55)
				if highContrast {
					edge = t.Border
				}
				badge.Background(t.Surface).Border(1, edge)
			}
			badge.Children(func() {
				ui.Icon(c, o.Icon).Size(iconSize, iconSize).TextColor(theme.PaletteFor(t).Secondary)
			})
		}
		ui.Column(c).Grow(1).MinWidth(0).Gap(2).Children(func() {
			if o.Title != "" {
				ui.Text(c, o.Title).FontSize(15).FontWeight(600).LineHeight(1.3).SingleLine().MinWidth(0)
			}
			if hasSubtitle {
				ui.Text(c, o.Subtitle).FontSize(theme.FontCaption).TextColor(t.TextMuted).LineHeight(1.35).SingleLine().MinWidth(0)
			}
		})
		if o.ShowCloseButton {
			c.Key("fp-header-close")
			button.IconButton(c, i18n.Text(c, "floatingPanelClose", nil), icons.X(), button.ButtonStyle{
				Variant:      button.Quiet,
				Size:         button.Small,
				ReduceMotion: o.ReduceMotion,
			}).Size(28, 28).Radius(7).OnClick(func() {
				state.Close()
			})
		}
	})
}

type backdropBlurMaterial struct {
	radius float32
	tint   ui.Color
}

// PaintMaterial paints the backdrop blur and composites the scrim tint over box.
func (m backdropBlurMaterial) PaintMaterial(p *ui.Painter, box ui.Rect, radii [4]float32) {
	if !p.Preferences().ReduceTransparency {
		glass.Blur{Radius: m.radius}.PaintMaterial(p, box, radii)
	}
	if m.tint.A > 0 {
		p.FillRadii(box, radii, m.tint)
	}
}

func styleBackdrop(back ui.Element, t *ui.Theme, style BackdropStyle) {
	back.Justify(ui.Start).AlignItems(ui.Start)
	if style == BackdropNone {
		back.Background(ui.Transparent)
		return
	}
	tint := ui.RGB(14, 13, 11)
	light, dark := float32(0.06), float32(0.26)
	if style == BackdropBlur {
		light, dark = 0.04, 0.20
	}
	if theme.ModeOf(t) == theme.AppearanceBlack {
		tint = t.Background
	}
	alpha := light
	if t.Dark {
		alpha = dark
	}
	scrim := tint.Alpha(alpha)
	if style == BackdropBlur {
		back.Material(backdropBlurMaterial{radius: backdropBlurRadius, tint: scrim})
		return
	}
	back.Background(scrim)
}

type panelLayout struct {
	panelX     float32
	topGap     float32
	bottomGap  float32
	estY       float32
	placeAbove bool
	hasAnchor  bool
}

func resolvePanelLayout(winW, winH, edgeMarginX, edgeMarginY, panelW, estH float32, anchor ui.Rect, placement Placement, rtl bool) panelLayout {
	maxAvailH := max(float32(0), winH-2*edgeMarginY)
	if anchor.W <= 0 || anchor.H <= 0 {
		x := clampAxis((winW-panelW)*0.5, edgeMarginX, winW-edgeMarginX-panelW)
		estY := clampAxis(edgeMarginY+(maxAvailH-estH)*0.36, edgeMarginY, winH-edgeMarginY-estH)
		return panelLayout{
			panelX:    x,
			estY:      estY,
			hasAnchor: false,
		}
	}

	x := anchor.X
	if rtl {
		x += anchor.W - panelW
	}
	var placeAbove bool
	var desiredTop float32

	switch placement {
	case PlacementRight:
		rightX := anchor.X + anchor.W + panelAnchorGap
		leftX := anchor.X - panelAnchorGap - panelW
		fitsRight, fitsLeft := rightX+panelW <= winW-edgeMarginX, leftX >= edgeMarginX
		if fitsRight && (!rtl || !fitsLeft) {
			x = rightX
			desiredTop = anchor.Y - 4
		} else if fitsLeft {
			x = leftX
			desiredTop = anchor.Y - 4
		} else {
			placeAbove, desiredTop = verticalAnchorPlacement(winH, edgeMarginY, estH, anchor, false)
		}
	case PlacementAbove:
		placeAbove, desiredTop = verticalAnchorPlacement(winH, edgeMarginY, estH, anchor, true)
	default:
		placeAbove, desiredTop = verticalAnchorPlacement(winH, edgeMarginY, estH, anchor, false)
	}

	x = clampAxis(x, edgeMarginX, winW-edgeMarginX-panelW)
	if placeAbove {
		bottomGap := clampAxis((winH-edgeMarginY)-(anchor.Y-panelAnchorGap), 0, maxAvailH)
		estY := clampAxis(anchor.Y-panelAnchorGap-estH, edgeMarginY, winH-edgeMarginY-estH)
		return panelLayout{
			panelX:     x,
			bottomGap:  bottomGap,
			estY:       estY,
			placeAbove: true,
			hasAnchor:  true,
		}
	}
	topGap := clampAxis(desiredTop-edgeMarginY, 0, maxAvailH)
	estY := clampAxis(edgeMarginY+topGap, edgeMarginY, winH-edgeMarginY-estH)
	return panelLayout{
		panelX:    x,
		topGap:    topGap,
		estY:      estY,
		hasAnchor: true,
	}
}

func verticalAnchorPlacement(winH, edgeMarginY, estH float32, anchor ui.Rect, preferAbove bool) (placeAbove bool, desiredTop float32) {
	belowY := anchor.Y + anchor.H + panelAnchorGap
	belowRoom := winH - edgeMarginY - belowY
	aboveRoom := anchor.Y - panelAnchorGap - edgeMarginY
	if preferAbove {
		if aboveRoom >= estH || aboveRoom >= belowRoom {
			return true, 0
		}
		return false, belowY
	}
	if belowRoom >= estH || belowRoom >= aboveRoom {
		return false, belowY
	}
	return true, 0
}

func morphStartOffset(panelX, panelY, panelW, panelH float32, anchor ui.Rect, hasAnchor bool) (tx, ty float32) {
	if !hasAnchor {
		return 0, 8
	}
	acx := anchor.X + anchor.W*0.5
	acy := anchor.Y + anchor.H*0.5
	pcx := panelX + panelW*0.5
	pcy := panelY + panelH*0.5
	dx := clampFloat((acx-pcx)*0.12, -maxMorphShiftX, maxMorphShiftX)
	dy := clampFloat((acy-pcy)*0.12, -maxMorphShiftY, maxMorphShiftY)
	return dx, dy
}

func clampAxis(v, lo, hi float32) float32 {
	if hi < lo {
		return lo
	}
	return clampFloat(v, lo, hi)
}

func clampFloat(v, lo, hi float32) float32 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
