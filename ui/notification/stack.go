package notification

import (
	"time"

	"github.com/egoist/mygo/ui"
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
	Stack      NotificationStackMode
	Placement  NotificationPlacement
	Appearance *theme.Appearance
	// Margin adds positive physical-edge offsets to the default 16 DIP card margin.
	// Zero and negative values add no offset; available width and height shrink accordingly.
	Margin NotificationInsets
}

const (
	collapsiblePeekStep  = float32(12)
	collapsibleScaleStep = float32(.045)
	collapsibleStackGap  = float32(12)
)

var collapsibleStackSpring = ui.Animation{
	Spring: ui.SpringOptions{Duration: 260 * time.Millisecond},
}

// notificationFocusLifetime is owned by the custom scroll container.
// MyGo can keep its fallback toast viewport mounted after this one leaves.
type notificationFocusLifetime struct {
	state *NotificationState
}

// Close discards focus bookkeeping when the custom viewport unmounts.
func (v notificationFocusLifetime) Close() error {
	v.state.keyboardFocusedID = ""
	v.state.focusNext = ""
	return nil
}

func notificationScroll(c *ui.Context, s *NotificationState, margin NotificationInsets) ui.Element {
	w, h := c.Size()
	c.Key("stack-scroll")
	scroll := ui.Scroll(c).Width(min(400, max(0, w-16-margin.Left-margin.Right))).MaxHeight(max(0, h-16-margin.Top-margin.Bottom)).MinHeight(0)
	if s != nil {
		ui.Local(scroll, "notification-focus", func() notificationFocusLifetime { return notificationFocusLifetime{s} })
	}
	return scroll
}

// NotificationViewportWithOptions styles the window's one native toast viewport
// with the selected stack presentation, placement and optional appearance.
// Call once in the window's root view, outside conditional pages.
func NotificationViewportWithOptions(c *ui.Context, s *NotificationState, o NotificationViewportOptions) ui.Element {
	var appearance []*theme.Appearance
	if o.Appearance != nil {
		appearance = []*theme.Appearance{o.Appearance}
	}
	margin := NotificationInsets{Top: max(0, o.Margin.Top), Right: max(0, o.Margin.Right), Bottom: max(0, o.Margin.Bottom), Left: max(0, o.Margin.Left)}
	bottom := o.Placement == NotificationBottomEnd
	if o.Stack != NotificationStackCollapsible {
		return ui.ToastViewportBase(c, func(viewport ui.Element, toasts []ui.Toast) {
			justify := ui.Start
			if bottom {
				justify = ui.End
			}
			viewport.Padding(8+margin.Top, 8+margin.Right, 8+margin.Bottom, 8+margin.Left).Justify(justify).AlignItems(ui.End).Gap(12)
			s.tick(c, toasts, viewport.Hovered(), viewport.FocusWithin())
			if len(toasts) == 0 {
				return
			}
			// Keep long content and stacked cards reachable at small window heights.
			scroll := notificationScroll(c, s, margin).Padding(8).Gap(12)
			if bottom {
				scroll.Reverse()
			}
			scroll.Children(func() {
				if bottom {
					for i := len(toasts) - 1; i >= 0; i-- {
						toast := toasts[i]
						clock, _ := toast.Data.(*notificationClock)
						if clock != nil && !clock.active {
							continue
						}
						notificationCard(c, s, toast, clock, notificationCardFace{appearance: appearance})
					}
					return
				}
				for _, toast := range toasts {
					clock, _ := toast.Data.(*notificationClock)
					if clock != nil && !clock.active {
						continue
					}
					notificationCard(c, s, toast, clock, notificationCardFace{appearance: appearance})
				}
			})
		})
	}
	return collapsibleNotificationViewport(c, s, bottom, margin, appearance)
}

func collapsibleNotificationViewport(c *ui.Context, s *NotificationState, bottom bool, margin NotificationInsets, appearance []*theme.Appearance) ui.Element {
	return ui.ToastViewportBase(c, func(viewport ui.Element, toasts []ui.Toast) {
		justify := ui.Start
		if bottom {
			justify = ui.End
		}
		viewport.Padding(8+margin.Top, 8+margin.Right, 8+margin.Bottom, 8+margin.Left).Justify(justify).AlignItems(ui.End)

		scroll := notificationScroll(c, s, margin)
		hovered := len(toasts) > 0 && (scroll.Hovered() || viewport.Hovered())
		focused := s.tick(c, toasts, hovered, scroll.FocusWithin())

		var active []ui.Toast
		for _, toast := range toasts {
			clock, _ := toast.Data.(*notificationClock)
			if clock != nil && !clock.active {
				continue
			}
			active = append(active, toast)
		}

		if len(active) == 0 {
			scroll.Padding(0).PassThrough().IgnoreInput(true)
		} else {
			scroll.Padding(8)
		}
		if bottom {
			scroll.Transition(ui.ElementTransition{
				Position:  true,
				Animation: &collapsibleStackSpring,
			})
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
					root := notificationCard(c, s, toast, clock, notificationCardFace{
						appearance:  appearance,
						depth:       depth,
						tucked:      tucked,
						collapsible: true,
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
					root.AnimatePose(ui.Pose{Scale: scale}, collapsibleStackSpring)
					root.Transition(ui.ElementTransition{
						Position:     true,
						Height:       true,
						Colors:       true,
						Shadows:      true,
						Animation:    &collapsibleStackSpring,
						ExitDuration: 180 * time.Millisecond,
						Enter:        &ui.Motion{Y: enterY, Opacity: 1, Scale: .97},
						Exit:         &ui.Motion{Y: exitY, Opacity: 0, Scale: .95},
					})
				}
			})
		})
	})
}
