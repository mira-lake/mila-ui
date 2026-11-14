package card

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
	"math"
	"time"
)

// ExpandableCardOptions describes a reusable information panel. Title and
// Description are caller-localized. Summary is short, noninteractive metadata;
// Actions builds independent header controls. Overview stays visible when the
// details fold, for readouts that must remain available. Footer stays visible
// below details for an operation status. All slots build now.
// Width and ExpandedWidth are optional width caps; zero fills the host. Omit
// ExpandedWidth to keep a stable column. No slot performs library-owned I/O.
// Flat selects a compact, transparent section with only a bottom divider, for
// continuous stacks. Flat sections use Width and ignore ExpandedWidth.
type ExpandableCardOptions struct {
	Title, Description                 string
	Icon                               *ui.SVG
	Summary, Actions, Overview, Footer func()
	Width, ExpandedWidth               float32
	Flat                               bool
}

type expandableCardLocal struct {
	trigger ui.Handle
}

// ExpandableCard composes a native disclosure, retained details and the shared
// information-panel appearance. Keep expanded with the original object/window;
// nil keeps the panel open without a disclosure. Folded children retain native
// state but cannot receive input or accessibility focus. Escape closes from
// inside the card and returns focus to its header. Key independent instances.
func ExpandableCard(c *ui.Context, expanded *bool, o ExpandableCardOptions, content func()) ui.Element {
	t := c.Theme()
	edge := t.Border.Mix(t.Surface, .45)
	root := ui.Column(c).FillWidth().MinWidth(0).Gap(0).Clip().Role(ui.RoleGroup)
	if o.Flat {
		root.BorderWidth(0, 0, 1, 0).BorderColor(edge)
	} else {
		root.Radius(theme.RadiusPanel).Border(1, edge).Background(t.Surface)
		shade := float32(.06)
		if t.Dark {
			shade = .18
		}
		root.Shadow(0, 1, 2, 0, ui.RGBA(0, 0, 0, shade))
	}
	width := o.Width
	if !o.Flat && expanded != nil && *expanded && expandableCardWidth(o.ExpandedWidth) {
		width = o.ExpandedWidth
	}
	if expandableCardWidth(width) {
		root.Width(width).MaxWidthPercent(100)
	}
	if !o.Flat && expandableCardWidth(o.Width) && expandableCardWidth(o.ExpandedWidth) && o.ExpandedWidth != o.Width {
		root.Transition(ui.ElementTransition{Width: true, Animation: &ui.Animation{Duration: 200 * time.Millisecond}})
	}
	local := ui.Local(root, "expandable-card", func() expandableCardLocal { return expandableCardLocal{} })
	return root.Children(func() {
		progress := float32(1)
		c.Key("header")
		ui.Row(c).FillWidth().MinWidth(0).Gap(0).AlignItems(ui.Center).Children(func() {
			c.Key("trigger")
			var trigger ui.Element
			if expanded != nil && content != nil {
				parts := ui.CollapsibleBase(c, expanded)
				trigger, progress = parts.Trigger, parts.Progress()
				trigger.Bind(&local.trigger).Label(o.Title).Cursor(ui.CursorPointer)
			} else {
				trigger = ui.Row(c)
			}
			height := float32(40)
			inset := float32(theme.SpaceControl)
			if o.Flat {
				height, inset = 32, 0
			}
			if o.Description != "" {
				height += 20
			}
			trigger.Grow(1).MinWidth(0).MinHeight(height).Padding(8, inset).
				Gap(theme.SpaceInline).AlignItems(ui.Center)
			if expanded != nil && content != nil && trigger.Hovered() {
				trigger.Background(t.SurfaceHover)
			}
			trigger.Transition(ui.ElementTransition{Colors: true, Animation: &ui.Animation{Duration: 120 * time.Millisecond}})
			trigger.Children(func() {
				c.Key("icon")
				ui.Icon(c, o.Icon).Size(theme.IconDefault, theme.IconDefault).Shrink(0).TextColor(t.TextMuted).Hidden(o.Icon == nil)
				c.Key("copy")
				copyColumn := ui.Column(c).MinWidth(0).Gap(theme.SpaceMicro)
				if !o.Flat {
					copyColumn.Grow(1)
				}
				copyColumn.Children(func() {
					title := ui.Text(c, o.Title).FontSize(theme.FontBody).FontWeight(500).MinWidth(0).SingleLine()
					if o.Flat {
						title.FontSize(theme.FontCaption).TextColor(t.TextMuted)
					}
					ui.Text(c, o.Description).FontSize(theme.FontCaption).TextColor(t.TextMuted).MinWidth(0).SingleLine().Hidden(o.Description == "")
				})
				c.Key("summary")
				ui.Row(c).MinWidth(0).MaxWidthPercent(45).Shrink(1).Gap(theme.SpaceMicro).
					FontSize(theme.FontCaption).TextColor(t.TextMuted).Hidden(o.Summary == nil).Children(func() {
					if o.Summary != nil {
						o.Summary()
					}
				})
				c.Key("arrow")
				arrow, rotation := icons.ChevronRight(), 90*progress
				if o.Flat && c.Direction() == ui.RightToLeft {
					arrow, rotation = icons.ChevronLeft(), -90*progress
				}
				ui.Icon(c, arrow).Size(theme.IconSmall, theme.IconSmall).Shrink(0).
					TextColor(t.TextMuted).Rotate(rotation).Hidden(expanded == nil || content == nil)
			})
			c.Key("actions")
			actions := ui.Row(c).Shrink(0).Gap(theme.SpaceMicro).PaddingEnd(theme.SpaceInline).Hidden(o.Actions == nil)
			if o.Flat {
				actions.PaddingEnd(0)
			}
			actions.Children(func() {
				if o.Actions != nil {
					o.Actions()
				}
			})
		})
		if expanded != nil && *expanded {
			c.OnShortcut(0, ui.KeyEscape, func() { *expanded = false; local.trigger.Focus(c) })
		}
		c.Key("overview")
		inset := float32(theme.SpaceControl)
		if o.Flat {
			inset = 0
		}
		ui.Column(c).FillWidth().MinWidth(0).Gap(theme.SpaceInline).Padding(0, inset, theme.SpaceControl).
			Hidden(o.Overview == nil).Children(func() {
			if o.Overview != nil {
				o.Overview()
			}
		})
		c.Key("details")
		closed := expanded != nil && !*expanded
		clip := ui.Column(c).FillWidth().MinWidth(0).Shrink(0).Gap(0).ClipY().
			Disabled(closed).DimDisabled(false).AccessHidden(closed).
			Hidden(content == nil || closed && progress == 0)
		var inner ui.Element
		clip.Children(func() {
			inner = ui.Column(c).FillWidth().MinWidth(0).Shrink(0).Gap(theme.SpaceInline)
			if o.Flat {
				inner.Padding(0, 0, theme.SpaceControl)
			} else {
				inner.Padding(theme.SpaceControl).Background(t.Surface.Mix(t.Background, .5))
				inner.DrawOver(func(p *ui.Painter, r ui.Rect) {
					p.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W, H: 1}, edge, 0)
				})
			}
			inner.Children(func() {
				if content != nil {
					content()
				}
			})
		})
		if progress < 1 {
			clip.Height(progress * inner.Bounds().H)
		}
		inner.Opacity(max(0, min(1, (progress-.2)/.8)))
		c.Key("footer")
		ui.Column(c).FillWidth().MinWidth(0).Gap(theme.SpaceInline).Padding(0, inset, theme.SpaceControl).Hidden(o.Footer == nil).Children(func() {
			if o.Footer != nil {
				o.Footer()
			}
		})
	})
}

func expandableCardWidth(v float32) bool {
	return v > 0 && !math.IsInf(float64(v), 0) && !math.IsNaN(float64(v))
}
