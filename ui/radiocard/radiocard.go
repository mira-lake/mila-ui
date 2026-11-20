package radiocard

import (
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// RadioCardOption describes a finite choice. IDs must be nonempty and unique;
// labels may repeat. DisabledReason also disables the option and remains visible.
type RadioCardOption struct {
	ID, Label, Description, Meta string
	Icon                         *ui.SVG
	Disabled                     bool
	DisabledReason               string
}

// RadioCardsLayout controls the arrangement, without changing radio semantics.
type RadioCardsLayout uint8

const (
	// RadioCardsGrid wraps cards within their actual parent width.
	RadioCardsGrid RadioCardsLayout = iota
	// RadioCardsList stacks full-width options with metadata after their text.
	RadioCardsList
)

// RadioCardsOptions configures a single native radio group. Preview is optional
// noninteractive content above each option's label; do not nest controls in it.
// MinCardWidth defaults to 160 DIP; narrow parents can shrink to one column.
// DescriptionSize sets the supporting text size in DIP and defaults to the caption size.
// OnChange runs after native input updates the caller-owned selected ID.
type RadioCardsOptions struct {
	Label           string
	Layout          RadioCardsLayout
	MinCardWidth    float32
	DescriptionSize float32
	Disabled        bool
	ReduceMotion    bool
	Preview         func(c *ui.Context, id string)
	OnChange        func(id string)
}

// RadioCards selects one original ID using native RadioGroup/RadioBase behavior.
// Keep selected non-nil in the original window model and key the group before
// calling. Unknown, removed or newly disabled values are preserved until the
// host or an explicit user choice changes them. Rendering never selects a default.
func RadioCards[T ~string](c *ui.Context, selected *T, options []RadioCardOption, o RadioCardsOptions) ui.Element {
	t := c.Theme()
	minWidth := o.MinCardWidth
	if minWidth <= 0 {
		minWidth = 160
	}
	descriptionSize := o.DescriptionSize
	if descriptionSize <= 0 {
		descriptionSize = theme.FontCaption
	}
	group := ui.RadioGroup(c, func() {}).Label(o.Label).FillWidth().MinWidth(0).
		Gap(theme.SpaceControl).Disabled(o.Disabled).DimDisabled(false)
	owner := ui.Local(group, "mila-radio-card-motion", func() radioCardMotionOwner { return radioCardMotionOwner{} })
	reduced := o.ReduceMotion || c.Preferences().ReduceMotion
	group.Children(func() {
		for _, option := range options {
			unavailable := option.Disabled || option.DisabledReason != ""
			binding := selected
			if unavailable {
				// RadioBase can handle a click before .Disabled is applied.
				// Keep its checked state while isolating a queued activation
				// for an option the host has just made unavailable.
				snapshot := *selected
				binding = &snapshot
			}
			c.Key(option.ID)
			card := ui.RadioBase(c, binding, T(option.ID)).
				Label(option.Label).Description(strings.Join(nonemptyStrings(option.Description, option.Meta, option.DisabledReason), "; ")).
				Disabled(unavailable).DimDisabled(false).
				Column().Gap(theme.SpaceControl).Padding(16).MinWidth(0).MaxWidthPercent(100).
				Radius(theme.RadiusPanel).Border(1, t.Border).Background(t.Background).FocusRingOffset(2)
			if o.Layout == RadioCardsList {
				card.FillWidth()
			} else {
				card.Basis(minWidth).Grow(1).Shrink(1)
			}
			chosen := string(*selected) == option.ID
			tone := t.Accent
			black := theme.ModeOf(t) == theme.AppearanceBlack
			if black {
				tone = t.Focus
			}
			if card.IsDisabled() {
				tone = t.TextMuted
			}
			if black {
				if chosen {
					card.BorderColor(ui.Transparent).ZIndex(1)
				} else if !card.IsDisabled() && card.Hovered() {
					card.BorderColor(t.TextMuted)
				}
			} else if chosen {
				strength := float32(.07)
				if t.Dark {
					strength = .16
				}
				if card.IsDisabled() {
					strength = .05
				}
				card.Border(1, ui.Transparent).Background(tone.Alpha(strength)).ZIndex(1)
			} else if !card.IsDisabled() && card.Hovered() {
				card.Background(t.Text.Alpha(.025))
			}
			if card.IsDisabled() {
				// Availability blocks input, but the reason must remain readable.
				card.TextColor(c.Theme().TextMuted)
				if !chosen {
					card.Border(1, c.Theme().Border.Alpha(.65))
				}
			} else {
				card.Cursor(ui.CursorPointer)
			}
			if o.OnChange != nil {
				card.OnChange(func() { o.OnChange(string(*selected)) })
			}
			card.Children(func() {
				if chosen {
					radioCardSelectionRing(c, owner, tone, reduced)
				}
				if o.Preview != nil {
					c.Key("preview")
					ui.Column(c).FillWidth().MinWidth(0).AccessHidden(true).Children(func() { o.Preview(c, option.ID) })
				}
				c.Key("content")
				ui.Row(c).FillWidth().Grow(1).MinWidth(0).Gap(theme.SpaceControl).AlignItems(ui.Stretch).AccessHidden(true).Children(func() {
					radioCardIndicator(c, tone, chosen, reduced)
					if option.Icon != nil {
						ink := t.TextMuted
						if chosen {
							ink = tone
						}
						ui.Icon(c, option.Icon).Size(theme.IconLarge, theme.IconLarge).Shrink(0).TextColor(ink)
					}
					ui.Column(c).Grow(1).MinWidth(0).Gap(theme.SpaceMicro).Children(func() {
						ui.Text(c, option.Label).FontSize(theme.FontBody).FontWeight(600)
						if option.Description != "" {
							ui.Text(c, option.Description).FontSize(descriptionSize).LineHeight(1.6).TextColor(c.Theme().TextMuted)
						}
						if option.DisabledReason != "" {
							ui.Row(c).Gap(theme.SpaceMicro).AlignItems(ui.Start).Children(func() {
								ui.Icon(c, icons.Lock()).Size(12, 12).Margin(3, 0, 0, 0).Shrink(0).TextColor(t.TextMuted)
								ui.Text(c, option.DisabledReason).MinWidth(0).Shrink(1).FontSize(theme.FontCaption).LineHeight(1.6).TextColor(t.TextMuted)
							})
						}
						if option.Meta != "" && o.Layout != RadioCardsList {
							ui.Spacer(c)
							ui.Text(c, option.Meta).FontSize(theme.FontCaption).TextColor(t.TextMuted).Padding(4, 0, 0, 0)
						}
					})
					if option.Meta != "" && o.Layout == RadioCardsList {
						ui.Text(c, option.Meta).MaxWidthPercent(30).FontSize(theme.FontCaption).TextColor(t.TextMuted)
					}
				})
			})
		}
	})
	if o.Layout == RadioCardsGrid {
		group.Row().Wrap().AlignItems(ui.Stretch)
	}
	return group
}

// A nonzero-sized local identity scopes the shared ring to one keyed group,
// even when two groups happen to bind the same caller-owned value.
type radioCardMotionOwner struct{ marker byte }
type radioCardRingMatch struct{ owner *radioCardMotionOwner }

var radioCardSpring = ui.Animation{Spring: ui.SpringOptions{Duration: 340 * time.Millisecond, Bounce: .12}}

func radioCardSelectionRing(c *ui.Context, owner *radioCardMotionOwner, tone ui.Color, reduced bool) {
	c.Key("selection-ring")
	// Absolute children fill the padding box; include the card's one-DIP
	// border so the settled ring exactly replaces its accepted static edge.
	ring := ui.Box(c).Absolute().Top(-1).Right(-1).Bottom(-1).Left(-1).
		Radius(theme.RadiusPanel).Border(1, tone).AccessHidden(true).
		ZIndex(1).HitTest(radioCardDecorationHitTest)
	transition := ui.ElementTransition{Match: radioCardRingMatch{owner}, Animation: &radioCardSpring}
	if reduced {
		transition.Animation = nil
		transition.Duration = -1
	}
	// Native Match owns spring interruption, width/height interpolation,
	// window-resize snapping and reduced-motion behavior. No stored Elements,
	// geometry observer, timer or custom animation loop is needed.
	ring.Transition(transition)
}

func radioCardDecorationHitTest(float32, float32, ui.Rect) bool { return false }

func radioCardIndicator(c *ui.Context, tone ui.Color, chosen, reduced bool) {
	color, target := c.Theme().Border.Mix(c.Theme().Text, .25), float32(0)
	if chosen {
		color, target = tone, 1
	}
	ui.Box(c).Size(16, 16).Margin(2, 0, 0, 0).AlignSelf(ui.Start).Shrink(0).Radius(8).Border(1, color).Center().Children(func() {
		dot := ui.Box(c).Size(8, 8).Radius(4).Background(tone)
		scale := target
		if reduced {
			dot.Jump("selected", target)
		} else {
			scale = dot.AnimateTo("selected", target, radioCardSpring)
		}
		dot.Scale(scale, scale).Opacity(min(1, max(0, scale)))
	})
}

func nonemptyStrings(values ...string) []string {
	result := make([]string, 0, len(values))
	for _, value := range values {
		if value != "" {
			result = append(result, value)
		}
	}
	return result
}
