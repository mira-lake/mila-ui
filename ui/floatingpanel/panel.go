package floatingpanel

import (
	"slices"
	"strconv"
	"time"
	"weak"

	"github.com/egoist/mygo/plugins/glass"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/floatingpanelcore"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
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
// Floating surfaces inherit the current appearance.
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
	FallbackFocus   *ui.Handle
	OnClose         func()
}

func toCorePlacement(p Placement) floatingpanelcore.Placement {
	switch p {
	case PlacementBelow:
		return floatingpanelcore.PlacementBelow
	case PlacementAbove:
		return floatingpanelcore.PlacementAbove
	case PlacementEnd:
		return floatingpanelcore.PlacementEnd
	default:
		return floatingpanelcore.PlacementAuto
	}
}

// Trigger renders a button bound to o.Anchor when non-nil, or to state.Anchor()
// otherwise. Because each ui.Handle may bind to at most one control per build,
// mount at most one default Trigger (o.Anchor == nil) per State, or pass a
// distinct caller-retained o.Anchor for each trigger sharing state. Clicking it
// invokes o.OnOpen when supplied, or opens state anchored to this button.
// Key before calling when rendering multiple triggers. Passing a nil state
// returns an empty element.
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
	current := target{state: state, anchor: anchor, generation: state.core.OpenGeneration()}
	bound := ui.Local(b, "fp-trigger", func() floatingpanelcore.TriggerBinding[target] {
		return floatingpanelcore.TriggerBinding[target]{}
	})
	if bound.Sync(current, b.Pressed(), o.Style.Disabled) {
		b.OnClick(func() {
			if !state.core.MatchesGeneration(current.generation) {
				return
			}
			if el := c.Resolve(*anchor); el.Valid() && el.IsDisabled() {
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
// An edit stays open when shrinking the window puts its anchor outside the
// viewport. The moment close begins, Panel releases the modal scope and restores focus
// immediately while the visual copy glides out inertly via paint-only
// AnimatePose without rebuilding the surrounding window tree. Passing a nil
// state returns an empty element after retiring any prior mounted state.
func Panel(c *ui.Context, state *State, o PanelOptions, body, footer func()) ui.Element {
	return buildPanel(c, state, o, body, footer, nil)
}

func buildPanel(c *ui.Context, state *State, o PanelOptions, body, footer func(), text *draftActions) ui.Element {
	owner := ui.Box(c).Absolute().Left(0).Top(0).Size(1, 1).IgnoreInput(true).AccessHidden(true)
	ownerHandle := handlepool.Local(c, owner, "floating-panel-owner")
	owner.Bind(ownerHandle)
	services := c.Services()
	// Focus cancellation selects a window even when a host handle is shared.
	window := weak.Make(c)
	mount.Bind(c, owner, "floating-panel", state, func(old *State) {
		old.core.MarkOwnerUnavailable()
		cancelPanelHandles(window.Value(), old)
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
		state.core.SuspendHidden()
		cancelPanelHandles(c, state)
		return ui.Element{}
	}

	now := c.Now()
	if owner.IsDisabled() {
		state.core.MarkOwnerUnavailable()
		cancelPanelHandles(c, state)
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
			if !state.core.IsOpen() {
				requestCloseFocus(c, state, o, state.core.FocusReturnNext())
			}
		}
	}

	reduceMotion := motion.Reduced(c, o.ReduceMotion)
	if state.core.NeedsReturnFocus() {
		first := state.core.BeginClose(reduceMotion, now, exitMotionDuration)
		requestCloseFocus(c, state, o, first)
	}

	if remaining, closing := state.core.ClosingRemaining(reduceMotion, now); closing {
		c.After(remaining)
	} else if !state.core.IsOpen() {
		return ui.Element{}
	}

	measuredHeight := state.panelHandle.Bounds(c).H
	state.core.RecordPanelHeight(measuredHeight)

	winW, winH := c.Size()
	measuredAnchor := state.activeAnchor.Bounds(c)
	probe := overlay.Owner(c, panelLayoutKey(owner.ID())).AccessHidden(true)
	watchPanelLayout(c, probe, ownerHandle, state, measuredHeight, measuredAnchor)
	guard := func() bool {
		if ownerHandle == nil {
			return false
		}
		_, available := readLayout(c, c.Resolve(*ownerHandle), state.core.LastOwner())
		return available
	}
	anchorRect := state.core.EffectiveAnchor(toCoreRect(measuredAnchor))
	rtl := c.Direction() == ui.RightToLeft
	layout := floatingpanelcore.ResolveLayout(floatingpanelcore.LayoutInput{
		WindowW:        winW,
		WindowH:        winH,
		RequestedWidth: o.Width,
		MeasuredHeight: state.core.LastPanelHeight(),
		Anchor:         anchorRect,
		Placement:      toCorePlacement(o.Placement),
		RTL:            rtl,
	})

	tok := theme.TokensOf(c)
	scrim := tok.Surface.Scrim
	if layout.HasAnchor {
		scrim = tok.Surface.ScrimSubtle
	}
	highContrast := tok.HighContrast || c.Preferences().HighContrast
	divider := tok.Border.Hairline
	if tok.Traits.StrongBorders || highContrast {
		divider = tok.Border.Base
	}

	keyToken := state.core.EnsureKeyToken()
	gen := state.core.OpenGeneration()
	dismiss := func() {
		if state.core.IsOpen() && state.core.MatchesGeneration(gen) && guard() {
			state.Close()
		}
	}
	closeKey := any("fp-header-close")
	if text != nil {
		dismiss = text.cancel
		closeKey = text.epoch
	}

	open := state.core.IsOpen()
	var dlg ui.Element
	overlayKey := "fp-overlay-" + strconv.FormatUint(keyToken, 10) + "-" + strconv.FormatUint(gen, 10)
	overlay.Owner(c, overlayKey).Children(func() {
		back := ui.Box(c).Absolute().Left(0).Top(0).Right(0).Bottom(0)
		if open {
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
		if !open {
			back.IgnoreInput(true).AccessHidden(true)
		}

		buildCard := func() ui.Element {
			card := tok.ApplyFloating(ui.Box(c)).
				Column().
				Width(layout.PanelW).MaxHeight(layout.MaxAvailH).MinWidth(0).Shrink(0).
				Label(o.Title).Description(o.Subtitle).
				Clip().
				IgnoreInput(!open).
				AccessHidden(!open)
			if highContrast {
				card.BorderColor(tok.Border.Base)
			}
			if open {
				card.Role(ui.RoleDialog).Bind(&state.panelHandle)
				_ = card.Clicked()
			}
			return card
		}

		back.Children(func() {
			slot := ui.Column(c.Key("fp-position")).PassThrough().
				Absolute().Left(layout.PanelX).Top(layout.EdgeMarginY).
				Width(layout.PanelW).Height(layout.MaxAvailH)
			if !open {
				slot.IgnoreInput(true).AccessHidden(true)
			}
			slot.Children(func() {
				spacer := func() ui.Element { return ui.Box(c).PassThrough().Shrink(1).MinHeight(0) }
				switch {
				case !layout.HasAnchor:
					spacer().Grow(36)
					dlg = buildCard()
					spacer().Grow(64)
				case layout.PlaceAbove:
					spacer().Grow(1)
					dlg = buildCard()
					spacer().Height(layout.BottomGap)
				default:
					spacer().Height(layout.TopGap)
					dlg = buildCard()
				}
			})
		})

		firstOpenFrame := state.core.MarkEntered()
		state.core.RecordMorphOffset(layout.MorphDX, layout.MorphDY)

		if !reduceMotion {
			if open {
				backPose := ui.Pose{}
				dlgPose := ui.Pose{}
				if firstOpenFrame {
					backPose = ui.Pose{Fade: 1}
					dlgPose = ui.Pose{X: layout.MorphDX, Y: layout.MorphDY, Scale: 0.96, Fade: 1}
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
				exitDX, exitDY := state.core.ExitMorph()
				exitAnim := ui.Animation{
					Duration: exitMotionDuration,
					Ease:     ui.EaseIn,
				}
				back.AnimatePose(ui.Pose{Fade: 1}, exitAnim)
				dlg.AnimatePose(ui.Pose{X: exitDX, Y: exitDY, Scale: 0.97, Fade: 1}, exitAnim)
			}
		}
	})

	if !dlg.Valid() {
		return ui.Element{}
	}

	chrome := floatingpanelcore.ResolveChromeLayout(floatingpanelcore.ChromeInput{
		HasTitle:        o.Title != "",
		HasSubtitle:     o.Subtitle != "",
		HasIcon:         o.Icon != nil,
		ShowCloseButton: o.ShowCloseButton,
		HasFooter:       footer != nil,
		PanelWidth:      layout.PanelW,
	})

	// Build descendants after Overlay returns so AutoFocus / explicit focus
	// inside the panel never overwrites MyGo's saved opener target.
	dlg.Children(func() {
		if chrome.HasHeader {
			renderHeader(c, state, o, chrome, tok, divider, closeKey, dismiss)
		}
		if body != nil {
			c.Key("fp-body")
			ui.Scroll(c).TrackScroll(&state.bodyScroll).
				FillWidth().MinWidth(0).MinHeight(0).Shrink(1).
				Padding(chrome.BodyPaddingTop, 16, chrome.BodyPaddingBottom, 16).Gap(12).
				Children(body)
		}
		if footer != nil {
			c.Key("fp-footer")
			ui.Row(c).FillWidth().MinWidth(0).Shrink(0).Wrap().Padding(10, chrome.FooterPaddingHoriz).Gap(8).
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

func cancelPanelHandles(c *ui.Context, state *State) {
	for _, handle := range [...]*ui.Handle{state.cancelFocus, state.pendingFocus, &state.inputHandle} {
		if handle != nil && c != nil {
			handle.CancelFocus(c)
		}
	}
	state.cancelFocus, state.pendingFocus = nil, nil
}

func deliverCloses(services ui.Services, state *State, onClose func()) {
	n := state.core.DrainPendingCloses()
	if onClose != nil {
		for range n {
			onClose()
		}
	}
	if n > 0 {
		services.Invalidate()
	}
}

func requestCloseFocus(c *ui.Context, state *State, o PanelOptions, first int) {
	handles := [3]*ui.Handle{state.activeAnchor, o.FallbackFocus, &state.anchor}
	var candidates [3]floatingpanelcore.FocusCandidate
	for i, h := range handles {
		if h == nil {
			continue
		}
		dup := slices.Contains(handles[:i], h)
		cand := floatingpanelcore.FocusCandidate{Present: true, Duplicate: dup}
		if !dup {
			if el := c.Resolve(*h); el.Valid() {
				cand.Resolved = true
				cand.Disabled = el.IsDisabled()
			} else {
				cand.Bounds = toCoreRect(h.Bounds(c))
			}
		}
		candidates[i] = cand
	}
	if idx, ok := state.core.SelectFocusCandidate(candidates, first); ok {
		h := handles[idx]
		h.Focus(c)
		state.pendingFocus = h
		c.Invalidate()
	}
}

func renderHeader(c *ui.Context, state *State, o PanelOptions, chrome floatingpanelcore.ChromeLayout, tok theme.Tokens, divider ui.Color, closeKey any, dismiss func()) {
	align := ui.Center
	if chrome.AlignHeaderStart {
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
			boxRadius := tok.Radius.Control
			if chrome.IconUseCardRadius {
				boxRadius = tok.Radius.Card
			}
			badge := ui.Box(c).Size(chrome.IconBoxSize, chrome.IconBoxSize).Shrink(0).Center().Radius(boxRadius).AccessHidden(true)
			if chrome.IconTopMargin > 0 {
				badge.Margin(chrome.IconTopMargin, 0, 0, 0)
			}
			tok.ApplyInset(badge).Radius(boxRadius)
			badge.Children(func() {
				ui.Icon(c, o.Icon).Size(chrome.IconSize, chrome.IconSize).TextColor(tok.Text.Secondary)
			})
		}
		ui.Column(c).Grow(1).MinWidth(0).Gap(2).Children(func() {
			if o.Title != "" {
				ui.Text(c, o.Title).FontSize(tok.Typography.Subheading - 1).FontWeight(600).LineHeight(1.3).SingleLine().MinWidth(0)
			}
			if o.Subtitle != "" {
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
