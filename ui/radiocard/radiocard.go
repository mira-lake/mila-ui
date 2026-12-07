package radiocard

import (
	"math"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/choiceinput"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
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
// Compact switches to tighter 8-DIP group and card rhythm, 10×12 card padding,
// single-line caption titles, and a vertically centered 14-DIP radio indicator.
// OnChange runs after native input updates the caller-owned selected ID.
type RadioCardsOptions struct {
	Label           string
	Layout          RadioCardsLayout
	MinCardWidth    float32
	DescriptionSize float32
	Compact         bool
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
	tok := theme.TokensOf(c)
	minWidth := o.MinCardWidth
	if !(minWidth > 0) || math.IsInf(float64(minWidth), 1) {
		minWidth = 160
	}
	descriptionSize := o.DescriptionSize
	if !(descriptionSize > 0) || math.IsInf(float64(descriptionSize), 1) {
		descriptionSize = tok.Typography.Caption
	}
	groupGap := theme.SpaceControl
	if o.Compact {
		groupGap = theme.SpaceTight
	}
	group := ui.RadioGroup(c, func() {}).Label(o.Label).FillWidth().MinWidth(0).
		Gap(groupGap).Disabled(o.Disabled).DimDisabled(false)
	groupDisabled := o.Disabled || group.IsDisabled()
	owner := ui.Local(group, "mila-radio-card-motion", func() radioCardMotionOwner { return radioCardMotionOwner{} })
	reduced := motion.Reduced(c, o.ReduceMotion)
	group.Children(func() {
		for _, option := range options {
			unavailable := groupDisabled || option.Disabled || option.DisabledReason != ""
			c.Key(option.ID)
			card := choiceinput.Radio(c, selected, T(option.ID), unavailable).
				Label(option.Label).Description(strings.Join(nonemptyStrings(option.Description, option.Meta, option.DisabledReason), "; ")).
				Disabled(unavailable).DimDisabled(false).
				Column().Gap(groupGap).MinWidth(0).MaxWidthPercent(100).
				Radius(tok.Radius.Card)
			if o.Compact {
				card.Padding(10, 12)
			} else {
				card.Padding(16)
			}
			tok.ConfigureFocusRing(card, false)
			if o.Layout == RadioCardsList {
				card.FillWidth()
			} else {
				card.Basis(minWidth).Grow(1).Shrink(1)
			}
			chosen := string(*selected) == option.ID
			disabled := card.IsDisabled()
			bg, edge := tok.Surface.Canvas, tok.Border.Control
			ring, mark := tok.Selection.Border, tok.Selection.Mark
			supportInk := tok.Text.Secondary
			iconBase := tok.Text.Muted
			switch {
			case disabled:
				bg, edge = tok.Disabled.Surface, tok.Disabled.Border
				ring, mark = tok.Disabled.Border, tok.Disabled.Icon
				iconBase = tok.Disabled.Icon
				supportInk = tok.Disabled.Text
				// Keep disabled titles above supporting text and metadata while
				// remaining clearly quieter than enabled cards across all appearances.
				card.TextColor(tok.Text.Muted)
			case chosen && card.Pressed():
				bg = tok.Selection.SurfacePressed
			case chosen && card.Hovered():
				bg = tok.Selection.SurfaceHover
			case chosen:
				bg = tok.Selection.Surface
			case card.Pressed():
				if tok.Mode == theme.AppearanceBlack {
					bg = tok.Surface.Canvas.Mix(tok.Selection.Surface, .45)
					edge = tok.Border.Strong
				} else {
					bg = tok.Surface.Canvas.Mix(tok.Surface.Pressed, .52)
					edge = tok.Border.Control.Mix(tok.Border.Strong, .55)
				}
			case card.Hovered():
				if tok.Mode == theme.AppearanceBlack {
					edge = tok.Border.Control.Mix(tok.Border.Strong, .50)
				} else {
					bg = tok.Surface.Canvas.Mix(tok.Surface.Hover, .42)
					edge = tok.Border.Control.Mix(tok.Border.Strong, .35)
				}
			}
			if !disabled {
				card.Cursor(ui.CursorPointer)
			}
			if chosen {
				edge = ui.Transparent
				card.ZIndex(1)
			}
			card.Border(1, edge).Background(bg)
			if o.OnChange != nil {
				card.OnChange(func() { o.OnChange(string(*selected)) })
			}
			card.Children(func() {
				if chosen {
					radioCardSelectionRing(c, owner, ring, tok.Radius.Card, reduced)
				}
				if o.Preview != nil {
					c.Key("preview")
					ui.Column(c).FillWidth().MinWidth(0).AccessHidden(true).Children(func() { o.Preview(c, option.ID) })
				}
				c.Key("content")
				contentAlign := ui.Stretch
				if o.Compact {
					contentAlign = ui.Center
				}
				titleSize := tok.Typography.Body
				titleWeight := 600
				if o.Compact {
					titleSize = tok.Typography.Caption
					titleWeight = 500
				}
				ui.Row(c).FillWidth().Grow(1).MinWidth(0).Gap(groupGap).AlignItems(contentAlign).AccessHidden(true).Children(func() {
					radioCardIndicator(c, edge, mark, chosen, reduced, o.Compact)
					ui.Column(c).Grow(1).MinWidth(0).Gap(theme.SpaceMicro).Children(func() {
						if option.Icon != nil {
							ink := iconBase
							if chosen {
								ink = mark
							}
							ui.Row(c).FillWidth().MinWidth(0).Gap(theme.SpaceInline).AlignItems(ui.Center).Children(func() {
								ui.Icon(c, option.Icon).Size(theme.IconDefault, theme.IconDefault).Shrink(0).TextColor(ink)
								t := ui.Text(c, option.Label).MinWidth(0).Shrink(1).FontSize(titleSize).FontWeight(titleWeight)
								if o.Compact {
									t.SingleLine().Ellipsis("…")
								}
							})
						} else {
							t := ui.Text(c, option.Label).FontSize(titleSize).FontWeight(titleWeight)
							if o.Compact {
								t.MinWidth(0).Shrink(1).SingleLine().Ellipsis("…")
							}
						}
						if option.Description != "" {
							ui.Text(c, option.Description).FontSize(descriptionSize).LineHeight(1.6).TextColor(supportInk)
						}
						if option.DisabledReason != "" {
							ui.Row(c).Gap(theme.SpaceMicro).AlignItems(ui.Start).Children(func() {
								ui.Icon(c, icons.Lock()).Size(12, 12).Margin(3, 0, 0, 0).Shrink(0).TextColor(supportInk)
								ui.Text(c, option.DisabledReason).MinWidth(0).Shrink(1).FontSize(tok.Typography.Caption).LineHeight(1.6).TextColor(supportInk)
							})
						}
						if option.Meta != "" && o.Layout != RadioCardsList {
							ui.Spacer(c)
							ui.Text(c, option.Meta).FontSize(tok.Typography.Caption).TextColor(supportInk).Padding(4, 0, 0, 0)
						}
					})
					if option.Meta != "" && o.Layout == RadioCardsList {
						ui.Text(c, option.Meta).MaxWidthPercent(30).FontSize(tok.Typography.Caption).TextColor(supportInk)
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

var radioCardSpring = ui.Animation{Spring: ui.SpringOptions{Duration: theme.DurationSpring, Bounce: .10}}

func radioCardSelectionRing(c *ui.Context, owner *radioCardMotionOwner, tone ui.Color, radius float32, reduced bool) {
	c.Key("selection-ring")
	// Absolute children fill the padding box; include the card's one-DIP
	// border so the settled ring exactly replaces its accepted static edge.
	ring := ui.Box(c).Absolute().Top(-1).Right(-1).Bottom(-1).Left(-1).
		Radius(radius).Border(1, tone).AccessHidden(true).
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

func radioCardIndicator(c *ui.Context, edge, mark ui.Color, chosen, reduced, compact bool) {
	target := float32(0)
	if chosen {
		edge, target = mark, 1
	}
	outerSize, dotSize := float32(16), float32(8)
	if compact {
		outerSize, dotSize = 14, 6
	}
	outer := ui.Box(c).Size(outerSize, outerSize).Shrink(0).Radius(theme.RadiusPill).Border(1, edge).Center()
	if compact {
		outer.AlignSelf(ui.Center)
	} else {
		outer.Margin(2, 0, 0, 0).AlignSelf(ui.Start)
	}
	outer.Children(func() {
		dot := ui.Box(c).Size(dotSize, dotSize).Radius(theme.RadiusPill).Background(mark)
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
