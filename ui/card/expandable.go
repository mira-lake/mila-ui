package card

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/cardcore"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// OverviewStyle selects the presentation of an always-visible card overview.
type OverviewStyle uint8

const (
	// OverviewInline keeps the overview on the header's surface.
	OverviewInline OverviewStyle = iota
	// OverviewStrip gives the overview its own inset, surface and top divider.
	// Its controls remain independent of the header disclosure.
	OverviewStrip
)

// ExpandableCardOptions describes a reusable information panel. Title and
// Description are caller-localized. Leading optionally replaces Icon with a
// noninteractive custom leading indicator. Summary is short, noninteractive
// metadata; Actions builds independent header controls. Overview stays visible
// when the details fold, for readouts that must remain available. Footer stays
// visible below details for an operation status. All slots build now.
// Width and ExpandedWidth are optional width caps; zero fills the host. Omit
// ExpandedWidth to keep a stable column. No slot performs library-owned I/O.
// Flat selects a compact, transparent section with only a bottom divider, for
// continuous stacks. Its summary follows the title; its arrow defaults to the end.
// Flat sections use Width and ignore ExpandedWidth.
type ExpandableCardOptions struct {
	Title, Description                          string
	Icon                                        *ui.SVG
	Leading, Summary, Actions, Overview, Footer func()
	Width, ExpandedWidth                        float32
	Flat                                        bool
	// OverviewStyle applies to a nonnil Overview in a framed card. Flat sections
	// retain their existing presentation. The zero value is OverviewInline.
	OverviewStyle OverviewStyle
	// LeadingDisclosure places the disclosure before the title in flat sections.
	LeadingDisclosure bool
	// RevealActions keeps the header actions' layout slots but reveals them only
	// on header hover or focus within. Leave false while an action is active.
	RevealActions bool
	// ReduceMotion disables disclosure and width expansion transitions in addition to system settings.
	ReduceMotion bool
}

type expandableActionHost struct {
	core          cardcore.DisclosureActions
	triggerHandle *ui.Handle
	mirror        bool
	toggleFn      func()
	escapeFn      func()
}

type topHairlinePainter struct {
	color ui.Color
	draw  func(*ui.Painter, ui.Rect)
}

func applyTopHairline(owner ui.Element, color ui.Color) {
	hp := ui.Local(owner, "top-hairline", func() topHairlinePainter { return topHairlinePainter{} })
	hp.color = color
	if hp.draw == nil {
		hp.draw = func(p *ui.Painter, r ui.Rect) {
			p.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W, H: 1}, hp.color, 0)
		}
	}
	owner.DrawOver(hp.draw)
}

// ExpandableCard composes a native disclosure, retained details and the shared
// information-panel appearance. Keep expanded with the original object/window;
// nil keeps the panel open without a disclosure. Folded children retain native
// state but cannot receive input or accessibility focus. Escape closes from
// inside the card and returns focus to its header. Key independent instances.
func ExpandableCard(c *ui.Context, expanded *bool, o ExpandableCardOptions, content func()) ui.Element {
	tok := theme.TokensOf(c)
	divider := tok.Border.Subtle
	root := ui.Column(c).FillWidth().MinWidth(0).Gap(0).Clip().Role(ui.RoleGroup)
	if o.Flat {
		root.Padding(6, 0).BorderWidth(0, 0, 1, 0).BorderColor(divider)
	} else {
		tok.ApplyPanel(root)
		// In Moon Light, elevate the framed card header to Surface.Raised (#fcfbf9)
		// so the header, recessed OverviewStrip (Surface.Inset #eeece6), and
		// collapsible details (Surface.Subtle #f3f2ed) preserve the same
		// Header > Details > Strip three-tier hierarchy as Moon Dark.
		if tok.Mode == theme.AppearanceLight && o.Overview != nil && o.OverviewStyle == OverviewStrip {
			root.Background(tok.Surface.Raised)
		}
		tok.Shadow.Subtle.Apply(root)
	}
	plan := cardcore.PlanExpandable(cardcore.ExpandableInput{
		Flat:              o.Flat,
		HasExpanded:       expanded != nil,
		Expanded:          expanded != nil && *expanded,
		HasContent:        content != nil,
		HasDescription:    o.Description != "",
		LeadingDisclosure: o.LeadingDisclosure,
		Width:             o.Width,
		ExpandedWidth:     o.ExpandedWidth,
	})
	if plan.ApplyWidth {
		root.Width(plan.TargetWidth).MaxWidthPercent(100)
	}
	reduced := motion.Reduced(c, o.ReduceMotion)
	if plan.AnimateWidth {
		if reduced {
			root.Transition(ui.ElementTransition{Width: true, Duration: -1})
		} else {
			root.Transition(ui.ElementTransition{Width: true, Animation: &ui.Animation{Duration: theme.DurationNormal}})
		}
	}
	triggerHandle := handlepool.Local(c, root, "disclosure-handle")
	actions := ui.Local(root, "expandable-actions", func() expandableActionHost { return expandableActionHost{} })
	actions.triggerHandle = triggerHandle
	actions.core.Refresh(expanded, plan.Disclosable, root.IsDisabled() || c.WindowHidden())
	if actions.toggleFn == nil {
		actions.toggleFn = func() {
			if h := actions.triggerHandle; h != nil {
				if el := c.Resolve(*h); !el.Valid() || el.IsDisabled() {
					return
				}
			}
			actions.core.Toggle()
		}
	}
	if actions.escapeFn == nil {
		actions.escapeFn = func() {
			if h := actions.triggerHandle; h != nil {
				if el := c.Resolve(*h); !el.Valid() || el.IsDisabled() {
					return
				}
			}
			if actions.core.CloseEscape() {
				actions.triggerHandle.Focus(c)
			}
		}
	}
	return root.Children(func() {
		disclosable := plan.Disclosable
		progress := float32(1)
		c.Key("header")
		header := ui.Grid(c).Columns(1).FillWidth().MinWidth(0)
		if o.Flat {
			// The native focus ring extends four DIPs beyond the trigger.
			// Keep that space inside the clipped section in both directions.
			header.Padding(0, 4)
		}
		header.Children(func() {
			c.Key("trigger")
			var trigger ui.Element
			if disclosable {
				if reduced {
					// Avoid starting CollapsibleBase's 200ms disclosure animation when
					// ReduceMotion is enabled explicitly while system motion is on.
					trigger = ui.Row(c).Focusable().Shrink(0).Role(ui.RoleDisclosure).Expanded(*expanded).
						OnClick(actions.toggleFn)
					progress = plan.ReducedProgress
				} else {
					// Bind CollapsibleBase to a per-frame mirror synced from *expanded so
					// build-time toggleInput never mutates caller state before post-build
					// ancestor Disabled modifiers and live DisclosureActions validation run.
					actions.mirror = *expanded
					parts := ui.CollapsibleBase(c, &actions.mirror)
					trigger, progress = parts.Trigger.OnClick(actions.toggleFn), parts.Progress()
				}
				trigger.Bind(triggerHandle).Label(o.Title).Cursor(ui.CursorPointer)
				tok.ConfigureFocusRing(trigger, false)
				if !o.Flat {
					// Keep the native ring inside the clipped card frame.
					trigger.FocusRingOffset(-max(tok.Focus.Width, 2) - 2)
				}
			} else {
				trigger = ui.Row(c)
			}
			trigger.ColumnStart(1).RowStart(1).FillWidth().MinHeight(plan.HeaderMinHeight)
			if disclosable && !trigger.IsDisabled() && (trigger.Hovered() || trigger.Pressed()) {
				tok.ApplyInteractive(trigger, false, trigger.Hovered(), trigger.Pressed()).BorderWidth(0).Radius(0)
			}
			if o.Flat {
				trigger.Radius(tok.Radius.Control)
			}
			if reduced {
				trigger.Transition(ui.ElementTransition{Colors: true, Duration: -1})
			} else {
				trigger.Transition(ui.ElementTransition{Colors: true, Animation: &ui.Animation{Duration: theme.DurationFast}})
			}
			face := ui.Row(c.Key("face")).ColumnStart(1).RowStart(1).FillWidth().MinWidth(0).Padding(8, theme.SpaceControl).Gap(theme.SpaceInline).AlignItems(ui.Center).HitTest(filterStripHitTest)
			if o.Flat {
				face.Padding(4, 8)
			}
			face.Children(func() {
				if plan.LeadingArrow {
					expandableCardArrow(c.Key("leading-arrow"), disclosable, progress, trigger, o, tok.Text)
				}
				if o.Leading != nil {
					c.Key("leading")
					leading := ui.Row(c).Shrink(0).Center().IgnoreInput(true).AccessHidden(true)
					if !o.Flat {
						leading.MarginEnd(theme.SpaceInline)
					}
					leading.Children(o.Leading)
				} else {
					c.Key("icon")
					icon := ui.Icon(c, o.Icon).IgnoreInput(true).Size(theme.IconDefault, theme.IconDefault).Shrink(0).TextColor(tok.Text.Tertiary).Hidden(o.Icon == nil)
					if o.Flat {
						icon.Size(theme.IconSmall, theme.IconSmall).TextColor(tok.Text.Muted)
					} else {
						icon.MarginEnd(theme.SpaceInline)
					}
				}
				c.Key("copy")
				ui.Column(c).IgnoreInput(true).Grow(1).MinWidth(0).Gap(theme.SpaceMicro).Children(func() {
					if o.Flat {
						ui.Row(c).FillWidth().MinWidth(0).Gap(theme.SpaceInline).AlignItems(ui.Center).Children(func() {
							ui.Text(c, o.Title).FontSize(tok.Typography.Label).FontWeight(600).MinWidth(0).SingleLine()
							c.Key("summary")
							expandableCardSummary(c, o, tok.Text.Muted)
						})
					} else {
						ui.Text(c, o.Title).FontSize(tok.Typography.Body).FontWeight(500).MinWidth(0).SingleLine()
					}
					ui.Text(c, o.Description).FontSize(tok.Typography.Caption).TextColor(tok.Text.Muted).MinWidth(0).SingleLine().Hidden(o.Description == "")
				})
				if !o.Flat {
					c.Key("summary")
					expandableCardSummary(c, o, tok.Text.Muted)
				}
				c.Key("actions")
				actionsRow := ui.Row(c).HitTest(filterStripHitTest).Shrink(0).Gap(theme.SpaceMicro).Hidden(o.Actions == nil)
				actionsRow.Children(func() {
					if o.Actions != nil {
						o.Actions()
					}
				})
				if o.RevealActions {
					overlay.ApplyActionReveal(c, header, actionsRow, overlay.ActionRevealOptions{
						ReduceMotion: reduced,
					})
				}
				if plan.TrailingArrow {
					expandableCardArrow(c.Key("arrow"), disclosable, progress, trigger, o, tok.Text)
				}
			})
		})
		if disclosable && *expanded {
			c.OnShortcut(0, ui.KeyEscape, actions.escapeFn)
		}
		c.Key("overview")
		overview := ui.Column(c).FillWidth().MinWidth(0).Gap(theme.SpaceInline).Padding(0, theme.SpaceControl, theme.SpaceControl).Hidden(o.Overview == nil)
		if o.Flat {
			overview.Padding(2, theme.SpaceControl, 6).Gap(8)
		} else if o.OverviewStyle == OverviewStrip {
			overview.Padding(8, theme.SpaceControl).Background(tok.Surface.Inset)
			applyTopHairline(overview, divider)
		}
		overview.Children(func() {
			if o.Overview != nil {
				o.Overview()
			}
		})
		c.Key("details")
		closed := plan.Closed
		detailPre := cardcore.ResolveExpandableDetail(content != nil, closed, progress, 0)
		clip := ui.Column(c).FillWidth().MinWidth(0).Shrink(0).Gap(0).ClipY().
			Disabled(closed).DimDisabled(false).AccessHidden(closed).
			Hidden(detailPre.HideDetails)
		if closed && clip.FocusWithin() {
			// The caller can fold the card while focus is still in its details.
			triggerHandle.Focus(c)
		}
		var inner ui.Element
		clip.Children(func() {
			inner = ui.Column(c).FillWidth().MinWidth(0).Shrink(0).Gap(theme.SpaceInline).Padding(theme.SpaceControl)
			if o.Flat {
				inner.Padding(2, theme.SpaceControl, 8).Gap(8)
			} else {
				inner.Background(tok.Surface.Subtle)
				applyTopHairline(inner, divider)
			}
			inner.Children(func() {
				if content != nil {
					content()
				}
			})
		})
		detailFrame := cardcore.ResolveExpandableDetail(content != nil, closed, progress, inner.LayoutBounds().H)
		if detailFrame.ApplyClipHeight {
			clip.Height(detailFrame.ClipHeight)
		}
		inner.Opacity(detailFrame.InnerOpacity)
		c.Key("footer")
		footer := ui.Column(c).FillWidth().MinWidth(0).Gap(theme.SpaceInline).Padding(0, theme.SpaceControl, theme.SpaceControl).Hidden(o.Footer == nil)
		if o.Flat {
			footer.Padding(4, theme.SpaceControl, 6).Gap(8)
		}
		footer.Children(func() {
			if o.Footer != nil {
				o.Footer()
			}
		})
	})
}

func expandableCardArrow(c *ui.Context, visible bool, progress float32, trigger ui.Element, o ExpandableCardOptions, text theme.TextTokens) {
	useLeft, rotation := cardcore.ExpandableChevron(o.Flat, c.Direction() == ui.RightToLeft, progress)
	arrow := icons.ChevronRight()
	if useLeft {
		arrow = icons.ChevronLeft()
	}
	draw := func() {
		chevron := ui.Icon(c, arrow).IgnoreInput(true).Size(theme.IconSmall, theme.IconSmall).Shrink(0).
			TextColor(text.Tertiary).Rotate(rotation).Hidden(!visible).AccessHidden(true)
		if o.Flat {
			chevron.Size(12, 12).TextColor(text.Muted)
			if trigger.Hovered() || trigger.FocusVisible() {
				chevron.TextColor(text.Secondary)
			}
		}
	}
	if o.Flat && o.LeadingDisclosure {
		// Match the compact list's 14-DIP marker slot, not the glyph's bounds.
		ui.Box(c).IgnoreInput(true).Size(14, 14).Shrink(0).Center().Hidden(!visible).AccessHidden(true).Children(draw)
	} else {
		draw()
	}
}

func expandableCardSummary(c *ui.Context, o ExpandableCardOptions, ink ui.Color) {
	tok := theme.TokensOf(c)
	row := ui.Row(c).IgnoreInput(true).MinWidth(0).MaxWidthPercent(45).Shrink(1).Gap(theme.SpaceMicro).
		FontSize(tok.Typography.Caption).TextColor(ink).Hidden(o.Summary == nil)
	if o.Flat {
		row.MaxWidthPercent(35).Shrink(0)
	}
	row.Children(func() {
		if o.Summary != nil {
			o.Summary()
		}
	})
}
