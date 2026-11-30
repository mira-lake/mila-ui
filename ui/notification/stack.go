package notification

import (
	"github.com/mira-lake/mila-ui/ui/motion"
	"math"
	"slices"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// NotificationStackMode selects how active notices arrange inside the viewport.
type NotificationStackMode uint8

const (
	// NotificationStackExpanded renders active notices in an always-open column.
	NotificationStackExpanded NotificationStackMode = iota
	// NotificationStackCollapsible tucks older notices behind the newest card and
	// expands the stack on pointer hover or keyboard focus.
	NotificationStackCollapsible
)

// NotificationPlacement selects which trailing corner anchors the viewport.
type NotificationPlacement uint8

const (
	// NotificationTopEnd anchors notices at the top trailing corner of the window.
	NotificationTopEnd NotificationPlacement = iota
	// NotificationBottomEnd anchors notices at the bottom trailing corner of the window.
	NotificationBottomEnd
)

// NotificationInsets describes physical-edge offsets in DIP.
type NotificationInsets struct {
	Top, Right, Bottom, Left float32
}

// NotificationViewportOptions configures the window's single toast viewport.
// The zero value renders an expanded column at the top trailing corner.
type NotificationViewportOptions struct {
	Stack     NotificationStackMode
	Placement NotificationPlacement
	// Appearance supplies the adopted tokens when its Theme matches the window's
	// theme pointer. An appearance with a nil Theme supplies only Overlay. A nil
	// Appearance or one from another theme uses the current window tokens.
	// OLED Black card surfaces always stay opaque black.
	Appearance *theme.Appearance
	// Margin adds positive physical-edge offsets to the default 16 DIP card margin.
	// Zero and negative values add no offset; available width and height shrink accordingly.
	Margin NotificationInsets
}

const (
	collapsiblePeekStep  = float32(12)
	collapsibleScaleStep = float32(.045)
	collapsibleStackGap  = float32(12)
	viewportOuterGutter  = float32(2)
	scrollShadowPadding  = float32(14)
	compactCardWidth     = float32(180)
)

var collapsibleStackSpring = ui.Animation{
	Spring: ui.SpringOptions{Duration: theme.DurationSlow},
}

func notificationScroll(c *ui.Context, s *State, margin NotificationInsets) (ui.Element, bool) {
	w, h := c.Size()
	width := min(384+2*scrollShadowPadding, max(0, w-2*viewportOuterGutter-margin.Left-margin.Right))
	c.Key("stack-scroll")
	scroll := ui.Scroll(c).
		Width(width).
		MaxHeight(max(0, h-2*viewportOuterGutter-margin.Top-margin.Bottom)).
		MinHeight(0)
	// The native fallback toast viewport can outlive this custom scroll.
	mount.Bind(c, scroll, "notification-focus", s, func(s *State) {
		s.keyboardFocusedID = ""
		s.focusNext = ""
	})
	return scroll, width-2*scrollShadowPadding < compactCardWidth
}

func bindViewportOwner(c *ui.Context, viewport ui.Element, state *State) {
	owner := ui.Local(viewport, "notification-owner", func() *State { return nil })
	previous := *owner
	*owner = state
	if previous != nil && previous != state {
		previous.DismissAll(c)
		previous.keyboardFocusedID = ""
		previous.focusNext = ""
	}
}

func notificationMargin(v float32) float32 {
	if v > 0 && v <= math.MaxFloat32 {
		return v
	}
	return 0
}

func notificationToastActive(toast ui.Toast) bool {
	clock, _ := toast.Data.(*notificationClock)
	return clock == nil || clock.active
}

// NotificationViewportWithOptions styles the window's one native toast viewport
// with the selected stack presentation, placement and optional appearance.
// Rebinding dismisses the previous state’s notices and clears its focus tracking.
// Drain queued host results with State.Show before building the viewport.
// Call once in the window's root view, outside conditional pages.
func NotificationViewportWithOptions(c *ui.Context, s *State, o NotificationViewportOptions) ui.Element {
	margin := NotificationInsets{Top: notificationMargin(o.Margin.Top), Right: notificationMargin(o.Margin.Right), Bottom: notificationMargin(o.Margin.Bottom), Left: notificationMargin(o.Margin.Left)}
	bottom := o.Placement == NotificationBottomEnd
	if o.Stack != NotificationStackCollapsible {
		return ui.ToastViewportBase(c, func(viewport ui.Element, toasts []ui.Toast) {
			bindViewportOwner(c, viewport, s)
			justify := ui.Start
			if bottom {
				justify = ui.End
			}
			viewport.Padding(viewportOuterGutter+margin.Top, viewportOuterGutter+margin.Right, viewportOuterGutter+margin.Bottom, viewportOuterGutter+margin.Left).
				Justify(justify).AlignItems(ui.End).Gap(12)
			s.tick(c, toasts, viewport.Hovered(), viewport.FocusWithin())
			if !slices.ContainsFunc(toasts, notificationToastActive) {
				return
			}
			// Keep long content and stacked cards reachable at small window heights.
			scroll, compact := notificationScroll(c, s, margin)
			scroll.Padding(scrollShadowPadding).Gap(12)
			if bottom {
				scroll.Reverse()
			}
			reduced := motion.Reduced(c, false)
			enterY, exitY := float32(-8), float32(-6)
			if bottom {
				enterY, exitY = 8, 6
			}
			exit := ui.Motion{Y: exitY, Scale: .97, Opacity: 0}
			if !reduced {
				// When the last card leaves, its scroll clip leaves with it.
				// Animate that scroll container's inert copy at its old size.
				scroll.Transition(ui.ElementTransition{
					Position: true, Duration: -1,
					ExitDuration: overlay.ExitDuration, ExitEase: ui.EaseIn, Exit: &exit,
				})
			}
			tok := notificationTokens(c, o.Appearance)
			renderExpandedCard := func(toast ui.Toast) {
				clock, _ := toast.Data.(*notificationClock)
				if clock != nil && !clock.active {
					return
				}
				root := notificationCard(c, s, toast, clock, &tok, notificationCardFace{compact: compact})
				if !reduced {
					root.Transition(ui.ElementTransition{
						Position:     true,
						Duration:     theme.DurationNormal,
						Ease:         overlay.EnterEase,
						ExitDuration: overlay.ExitDuration,
						ExitEase:     ui.EaseIn,
						Enter:        &ui.Motion{Y: enterY, Scale: .97, Opacity: 0},
						Exit:         &exit,
					})
				}
			}
			scroll.Children(func() {
				if bottom {
					for i := len(toasts) - 1; i >= 0; i-- {
						renderExpandedCard(toasts[i])
					}
					return
				}
				for _, toast := range toasts {
					renderExpandedCard(toast)
				}
			})
		})
	}
	return collapsibleNotificationViewport(c, s, bottom, margin, o.Appearance)
}

func notificationTokens(c *ui.Context, appearance *theme.Appearance) theme.Tokens {
	host := c.Theme()
	if appearance != nil {
		switch overlay.MatchTheme(host, appearance.Theme) {
		case overlay.WindowTheme:
			return theme.TokensForAppearance(appearance)
		case overlay.MaterialOnly:
			tok := theme.TokensOf(c)
			tok.Surface.Overlay = appearance.Overlay
			return tok
		}
	}
	return theme.TokensOf(c)
}

type stackMaterialPalette struct {
	mode         theme.AppearanceMode // Selects floating elevation and tucked card shadows.
	highContrast bool
	surface      theme.SurfaceTokens
	border       theme.BorderTokens
}

type stackMaterialTransition struct {
	palette   stackMaterialPalette
	changedAt time.Time
}

func allowStackMaterialTransition(box ui.Element, tok *theme.Tokens, now time.Time) bool {
	// Text adopts the new theme immediately. Snap the card material for every
	// build pass of that frame. Equivalent themes can still animate a fold.
	palette := stackMaterialPalette{mode: tok.Mode, highContrast: tok.HighContrast, surface: tok.Surface, border: tok.Border}
	s := ui.Local(box, "stack-material", func() stackMaterialTransition { return stackMaterialTransition{palette: palette} })
	if s.palette != palette {
		s.palette, s.changedAt = palette, now
	}
	return s.changedAt != now
}

func collapsibleNotificationViewport(c *ui.Context, s *State, bottom bool, margin NotificationInsets, appearance *theme.Appearance) ui.Element {
	return ui.ToastViewportBase(c, func(viewport ui.Element, toasts []ui.Toast) {
		bindViewportOwner(c, viewport, s)
		justify := ui.Start
		if bottom {
			justify = ui.End
		}
		viewport.Padding(viewportOuterGutter+margin.Top, viewportOuterGutter+margin.Right, viewportOuterGutter+margin.Bottom, viewportOuterGutter+margin.Left).
			Justify(justify).AlignItems(ui.End)

		scroll, compact := notificationScroll(c, s, margin)
		hovered := len(toasts) > 0 && (scroll.Hovered() || viewport.Hovered())
		focused := s.tick(c, toasts, hovered, scroll.FocusWithin())

		var active []ui.Toast
		for _, toast := range toasts {
			if notificationToastActive(toast) {
				active = append(active, toast)
			}
		}

		if len(active) == 0 {
			scroll.Padding(0).PassThrough().IgnoreInput(true)
		} else {
			scroll.Padding(scrollShadowPadding)
		}
		reduced := motion.Reduced(c, false)
		if bottom {
			if reduced {
				scroll.Transition(ui.ElementTransition{Position: true, Duration: -1})
			} else {
				scroll.Transition(ui.ElementTransition{
					Position:  true,
					Animation: &collapsibleStackSpring,
				})
			}
		}

		expanded := len(active) > 1 && (hovered || focused)

		scroll.Children(func() {
			c.Key("stack-box")
			box := ui.Column(c).FillWidth().MinWidth(0)
			if len(active) == 0 {
				box.PassThrough().IgnoreInput(true)
				return
			}
			_ = box.Hovered()
			n := len(active)
			tok := notificationTokens(c, appearance)
			interpolateMaterial := allowStackMaterialTransition(box, &tok, c.Now())
			peekSpace := float32(n-1) * collapsiblePeekStep
			if expanded {
				box.Gap(collapsibleStackGap)
				if bottom {
					box.Reverse()
				}
			} else if peekSpace > 0 {
				if bottom {
					box.Padding(peekSpace, 0, 0, 0)
				} else {
					box.Padding(0, 0, peekSpace, 0)
				}
			}

			enterY, exitY := float32(-12), float32(-8)
			originY := float32(1)
			if bottom {
				enterY, exitY = 12, 8
				originY = 0
			}

			box.Children(func() {
				for depth := 0; depth < n; depth++ {
					toast := active[n-1-depth]
					clock, _ := toast.Data.(*notificationClock)
					tucked := !expanded && depth > 0
					root := notificationCard(c, s, toast, clock, &tok, notificationCardFace{
						depth:       depth,
						tucked:      tucked,
						collapsible: true,
						compact:     compact,
					})
					root.ZIndex(10-depth).Clip().TransformOrigin(.5, originY)
					if tucked {
						offset := float32(depth) * collapsiblePeekStep
						root.Absolute().Left(0).Right(0).MinHeight(0)
						if bottom {
							root.Top(peekSpace - offset).Bottom(offset)
						} else {
							root.Top(offset).Bottom(peekSpace - offset)
						}
					}
					scale := float32(1)
					if tucked {
						scale = max(.85, 1-collapsibleScaleStep*float32(depth))
					}
					if reduced {
						root.Scale(scale, scale)
						root.Transition(ui.ElementTransition{Duration: -1, ExitDuration: -1})
					} else {
						root.AnimatePose(ui.Pose{Scale: scale}, collapsibleStackSpring)
						root.Transition(ui.ElementTransition{
							Position:     true,
							Height:       true,
							Colors:       interpolateMaterial,
							Shadows:      interpolateMaterial,
							Animation:    &collapsibleStackSpring,
							ExitDuration: theme.DurationNormal,
							Enter:        &ui.Motion{Y: enterY, Opacity: 1, Scale: .97},
							Exit:         &ui.Motion{Y: exitY, Opacity: 0, Scale: .95},
						})
					}
				}
			})
		})
	})
}
