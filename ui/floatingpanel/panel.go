package floatingpanel

import (
	"github.com/mira-lake/mila-ui/ui/motion"
	"math"
	"slices"
	"time"
	"weak"

	"github.com/egoist/mygo/plugins/glass"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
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
	exitMotionDuration         = overlay.ExitDuration
)

// TriggerOptions configures a Trigger button for a floating panel.
// Style controls the button appearance; Icon is optional. Anchor optionally
// supplies a caller-retained handle to bind to this trigger: when nil, Trigger
// binds state.Anchor(), which supports at most one mounted default Trigger per
// State in a build. Pass distinct Anchor handles (and keys) when mounting
// multiple triggers that share one State. OnOpen overrides the default
// state.Open call when the caller needs to initialize draft state first.
type TriggerOptions struct {
	Style  button.Style
	Icon   *ui.SVG
	Anchor *ui.Handle
	OnOpen func()
}

// PanelOptions configures an anchored floating panel surface.
// Width defaults to 360 DIP and clamps to the viewport with 12 DIP edge margins.
// Backdrop defaults to BackdropScrim. ReduceMotion disables entrance/exit
// motion in addition to the system preference.
// A matching Appearance supplies the panel palette. An Appearance with a nil
// Theme overrides only the overlay color. Other windows' appearances are ignored.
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
	b := button.Button(c, label, button.Options{
		Style: o.Style,
		Icon:  o.Icon,
	}).Bind(anchor)
	// A stable button can be rebound while the pointer is held. Discard that
	// activation through release, including a switch back to the first target.
	type target struct {
		state      *State
		anchor     *ui.Handle
		generation uint64
	}
	type binding struct {
		target   target
		canceled bool
	}
	current := target{state: state, anchor: anchor, generation: state.openGeneration}
	bound := ui.Local(b, "fp-trigger", func() binding { return binding{target: current} })
	accept := bound.target == current && !bound.canceled
	bound.target, bound.canceled = current, !accept && b.Pressed()
	if accept && !o.Style.Disabled {
		b.OnClick(func() {
			if state.openGeneration != current.generation {
				return
			}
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
// scrolling body, and clamps to the viewport using current layout height.
// A hidden, disabled, removed or scrolled-away anchor dismisses the panel.
// An edit stays open when shrinking the window puts its anchor outside the viewport.
// The moment close begins, Panel releases the modal scope and restores focus
// immediately while the visual copy glides out inertly via paint-only
// AnimatePose without rebuilding the surrounding window tree.
func Panel(c *ui.Context, state *State, o PanelOptions, body, footer func()) ui.Element {
	return buildPanel(c, state, o, body, footer, nil)
}

func buildPanel(c *ui.Context, state *State, o PanelOptions, body, footer func(), text *draftActions) ui.Element {
	owner := ui.Box(c).Absolute().Left(0).Top(0).Size(1, 1).IgnoreInput(true).AccessHidden(true)
	services := c.Services()
	// Focus cancellation selects a window even when a host handle is shared.
	window := weak.Make(c)
	mount.Bind(c, owner, "floating-panel", state, func(old *State) {
		old.Close()
		suspendPanel(window.Value(), old)
		deliverCloses(services, old, o.OnClose)
	})
	if state == nil {
		return ui.Element{}
	}
	// A host can close and reopen between builds. Deliver each close after
	// constructing the current generation's controls.
	defer deliverCloses(services, state, o.OnClose)

	// Window hiding suspends native presentation while preserving the draft.
	if c.WindowHidden() {
		suspendPanel(c, state)
		state.enteredGen = state.openGeneration
		return ui.Element{}
	}

	now := c.Now()
	if owner.IsDisabled() {
		state.Close()
		suspendPanel(c, state)
		return ui.Element{}
	}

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

	reduceMotion := motion.Reduced(c, o.ReduceMotion)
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
	if !(panelW > 0 && panelW <= math.MaxFloat32) {
		panelW = defaultPanelWidth
	}
	panelW = min(max(panelW, minPanelWidth), maxAvailW)

	estH := state.lastPanelH
	if estH <= 0 {
		estH = defaultEstPanelH
	}
	estH = min(estH, maxAvailH)

	measuredAnchor := state.activeAnchor.Bounds(c)
	probe := overlay.Owner(c, panelLayoutKey(owner.ID())).AccessHidden(true)
	watchPanelLayout(c, probe, owner, state, measuredHeight, measuredAnchor)
	guard := func() bool {
		_, available := readLayout(c, owner, state.lastOwner)
		return available
	}
	anchorRect := measuredAnchor
	if anchorRect.W <= 0 || anchorRect.H <= 0 {
		anchorRect = state.lastAnchor.bounds
	}
	rtl := c.Direction() == ui.RightToLeft
	layout := resolvePanelLayout(winW, winH, edgeMarginX, edgeMarginY, panelW, estH, anchorRect, o.Placement, rtl)

	tok := panelTokens(c, o.Appearance)
	scrim := tok.Surface.Scrim
	if layout.hasAnchor {
		scrim = tok.Surface.ScrimSubtle
	}
	highContrast := tok.HighContrast || c.Preferences().HighContrast
	divider := tok.Border.Hairline
	if tok.Mode == theme.AppearanceBlack || highContrast {
		divider = tok.Border.Base
	}

	type fpOverlayKey struct {
		state *State
		gen   uint64
	}

	gen := state.openGeneration
	dismiss := func() {
		if state.open && state.openGeneration == gen && guard() {
			state.Close()
		}
	}
	closeKey := any("fp-header-close")
	if text != nil {
		dismiss = text.cancel
		closeKey = text.epoch
	}

	var dlg ui.Element
	overlay.Owner(c, fpOverlayKey{state: state, gen: gen}).Children(func() {
		back := ui.Box(c).Absolute().Left(0).Top(0).Right(0).Bottom(0)
		if state.open {
			back.Modal()
			target := back
			if text != nil {
				// Replace the dismissal target without remounting the modal or its helpers.
				back.Children(func() {
					target = ui.Box(c.Key(text.epoch)).Absolute().Left(0).Top(0).Right(0).Bottom(0)
				})
			}
			target.OnClick(dismiss)
			// Consume Escape at the stable probe. A key delivered during
			// replacement belongs to the previous target, not the mounting one.
			if probe.OverlayShortcut(0, ui.KeyEscape) && target.InView() {
				probe.SetChanged().OnChange(dismiss)
			}
		}

		styleBackdrop(back, scrim, o.Backdrop)
		if !state.open {
			back.IgnoreInput(true).AccessHidden(true)
		}

		buildCard := func() ui.Element {
			card := tok.ApplyFloating(ui.Box(c)).
				Column().
				Width(panelW).MaxHeight(maxAvailH).MinWidth(0).Shrink(0).
				Label(o.Title).Description(o.Subtitle).
				Clip().
				IgnoreInput(!state.open).
				AccessHidden(!state.open)
			if highContrast {
				card.BorderColor(tok.Border.Base)
			}
			if state.open {
				card.Role(ui.RoleDialog).Bind(&state.panelHandle)
				_ = card.Clicked()
			}
			return card
		}

		back.Children(func() {
			slot := ui.Column(c.Key("fp-position")).PassThrough().
				Absolute().Left(layout.panelX).Top(edgeMarginY).
				Width(panelW).Height(maxAvailH)
			if !state.open {
				slot.IgnoreInput(true).AccessHidden(true)
			}
			slot.Children(func() {
				spacer := func() ui.Element { return ui.Box(c).PassThrough().Shrink(1).MinHeight(0) }
				switch {
				case !layout.hasAnchor:
					spacer().Grow(36)
					dlg = buildCard()
					spacer().Grow(64)
				case layout.placeAbove:
					spacer().Grow(1)
					dlg = buildCard()
					spacer().Height(layout.bottomGap)
				default:
					spacer().Height(layout.topGap)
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
	dlg.Children(func() {
		hasHeader := o.Title != "" || o.Subtitle != "" || o.Icon != nil || o.ShowCloseButton
		if hasHeader {
			renderHeader(c, state, o, tok, divider, closeKey, dismiss)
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
			ui.Row(c).FillWidth().MinWidth(0).Shrink(0).Wrap().Padding(10, min(16, panelW/10)).Gap(8).
				AlignItems(ui.Center).Justify(ui.End).
				BorderWidth(1, 0, 0, 0).BorderColor(divider).
				Background(tok.Surface.Subtle).Children(footer)
		}
	})
	if text != nil {
		text.dispatch(c, probe, guard)
	}
	return dlg
}

func suspendPanel(c *ui.Context, state *State) {
	for _, handle := range [...]*ui.Handle{state.cancelFocus, state.pendingFocus, &state.inputHandle} {
		if handle != nil && c != nil {
			handle.CancelFocus(c)
		}
	}
	state.cancelFocus, state.pendingFocus = nil, nil
	state.returnFocus = false
	state.closingUntil = time.Time{}
}

func deliverCloses(services ui.Services, state *State, onClose func()) {
	n := state.pendingCloses
	state.pendingCloses = 0
	if onClose != nil {
		for range n {
			onClose()
		}
	}
	if n > 0 {
		services.Invalidate()
	}
}

func beginClose(c *ui.Context, state *State, o PanelOptions, reduceMotion bool, now time.Time) {
	first := 0
	if state.anchorLost {
		first = 1
	} else if !reduceMotion && state.enteredGen == state.openGeneration {
		state.closingUntil = now.Add(exitMotionDuration)
	}
	state.returnFocus = false
	requestCloseFocus(c, state, o, first)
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

func panelTokens(c *ui.Context, appearance *theme.Appearance) theme.Tokens {
	t := c.Theme()
	if appearance != nil {
		switch overlay.MatchTheme(t, appearance.Theme) {
		case overlay.MaterialOnly:
			tok := theme.TokensOf(c)
			tok.Surface.Overlay = appearance.Overlay
			return tok
		case overlay.WindowTheme:
			return theme.TokensForAppearance(appearance)
		}
	}
	return theme.TokensOf(c)
}

func renderHeader(c *ui.Context, state *State, o PanelOptions, tok theme.Tokens, divider ui.Color, closeKey any, dismiss func()) {
	hasSubtitle := o.Subtitle != ""
	align := ui.Center
	if hasSubtitle {
		align = ui.Start
	}
	row := ui.Row(c).FillWidth().Shrink(0).Padding(14, 16, 10, 16).Gap(10).AlignItems(align)
	if state.bodyScroll.Y > 0 {
		row.DrawOver(func(p *ui.Painter, r ui.Rect) {
			p.Line(r.X, r.Y+r.H-0.5, r.X+r.W, r.Y+r.H-0.5, 1, divider)
		})
	}
	row.Children(func() {
		if o.Icon != nil {
			boxSize, boxRadius, iconSize := float32(28), tok.Radius.Control, float32(14)
			if hasSubtitle {
				boxSize, boxRadius, iconSize = 32, tok.Radius.Card, 15
			}
			badge := ui.Box(c).Size(boxSize, boxSize).Shrink(0).Center().Radius(boxRadius).AccessHidden(true)
			if hasSubtitle {
				badge.Margin(2, 0, 0, 0)
			}
			tok.ApplyInset(badge).Radius(boxRadius)
			badge.Children(func() {
				ui.Icon(c, o.Icon).Size(iconSize, iconSize).TextColor(tok.Text.Secondary)
			})
		}
		ui.Column(c).Grow(1).MinWidth(0).Gap(2).Children(func() {
			if o.Title != "" {
				ui.Text(c, o.Title).FontSize(15).FontWeight(600).LineHeight(1.3).SingleLine().MinWidth(0)
			}
			if hasSubtitle {
				ui.Text(c, o.Subtitle).FontSize(tok.Typography.Caption).TextColor(tok.Text.Muted).LineHeight(1.35).SingleLine().MinWidth(0)
			}
		})
		if o.ShowCloseButton {
			c.Key(closeKey)
			button.IconButton(c, i18n.Text(c, "floatingPanelClose", nil), icons.X(), button.Style{
				Variant:      button.Quiet,
				Size:         button.Small,
				ReduceMotion: o.ReduceMotion,
			}).Size(28, 28).Radius(tok.Radius.Control).OnClick(dismiss)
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

func styleBackdrop(back ui.Element, scrim ui.Color, style BackdropStyle) {
	back.Justify(ui.Start).AlignItems(ui.Start)
	if style == BackdropNone {
		back.Background(ui.Transparent)
		return
	}
	if style == BackdropBlur {
		back.Material(backdropBlurMaterial{radius: backdropBlurRadius, tint: scrim})
		return
	}
	back.Background(scrim)
}
