package link

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// LinkOptions styles native navigation. Underline keeps the underline visible;
// otherwise MyGo shows it on hover. Icon and External decorate standalone links;
// use undecorated links within RichText so native inline wrapping stays intact.
// External marks a resource outside the current app; it does not force a tab,
// launch a second URL, or replace the host's navigation policy.
type LinkOptions struct {
	Disabled, Underline, External bool
	Icon                          *ui.SVG
}

// Link navigates to url with native MyGo Link semantics: a router-relative path
// inside a Router, otherwise the host's URL opener. Give it a meaningful label
// and a stable key. An empty destination is disabled. Click and Enter activate;
// Space retains native scrolling. Returned elements expire after this build.
func Link(c *ui.Context, label, url string, o LinkOptions) ui.Element {
	return Navigation(c, label, url, o, false)
}

// Navigation builds a native link with optional muted ancestor styling.
// Empty destinations are disabled; navigation and external opening follow Link's
// host-owned routing contract. The returned element belongs to this build.
func Navigation(c *ui.Context, label, url string, o LinkOptions, muted bool) ui.Element {
	link := ui.Link(c, label, url).Label(label).Disabled(o.Disabled || url == "").AlignSelf(ui.Start).MaxWidthPercent(100)
	t := c.Theme()
	color, hover, pressed := t.Accent, t.AccentHover, t.AccentPressed
	if t.Dark {
		// The dark accent is a filled-control color. Reuse the brighter
		// theme emphasis already used for selected navigation text.
		color = t.Focus
		hover = t.Focus.Mix(t.Text, .15)
		pressed = t.Focus.Mix(t.Background, .1)
	}
	if muted {
		color, hover, pressed = t.TextMuted, t.Text, t.Text
	}
	switch {
	case link.IsDisabled():
		color = t.TextMuted
		if muted {
			color = color.Alpha(.55)
		}
		link.Cursor(ui.CursorDefault)
	case link.Pressed():
		color = pressed
	case link.Hovered():
		color = hover
	}
	link.TextColor(color)
	if o.Underline {
		link.Underline()
	}
	if o.External {
		link.Description(i18n.Text(c, "linkExternal", nil))
	}
	if o.Icon == nil && !o.External {
		return link
	}
	const slot = theme.IconSmall + theme.SpaceInline
	if o.Icon != nil {
		link.PaddingStart(slot)
	}
	if o.External {
		link.PaddingEnd(slot)
	}
	link.MinHeight(theme.IconSmall)
	rtl := c.Direction() == ui.RightToLeft
	startIcon := o.Icon
	var endIcon *ui.SVG
	if o.External {
		endIcon = icons.ExternalLink()
	}
	// Only decoration is painted. The original text node owns the whole target,
	// native focus, accessible name, disabled state and URL activation.
	link.DrawOver(func(p *ui.Painter, r ui.Rect) {
		for _, item := range []struct {
			icon *ui.SVG
			end  bool
		}{{startIcon, false}, {endIcon, true}} {
			if item.icon == nil {
				continue
			}
			x := r.X
			if item.end != rtl {
				x = r.X + r.W - theme.IconSmall
			}
			p.Icon(item.icon, ui.Rect{X: x, Y: r.Y + (r.H-theme.IconSmall)/2, W: theme.IconSmall, H: theme.IconSmall}, color)
		}
	})
	return link
}
