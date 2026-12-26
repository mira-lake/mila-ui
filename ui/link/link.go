package link

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Options styles native navigation. Underline keeps the underline visible;
// otherwise MyGo shows it on hover. Icon and External decorate standalone
// links by installing DrawOver on the returned element (leaving Draw available
// to callers); undecorated links leave both Draw and DrawOver untouched so
// native inline wrapping inside RichText stays intact. External marks a
// resource outside the current app; it does not force a tab, launch a second
// URL, or replace the host's navigation policy.
//
// Disable a link by chaining Disabled on the returned element or an ancestor
// container. An empty url renders a non-focusable disabled link run without
// binding Element.Disabled on the returned element.
type Options struct {
	// Underline keeps the link underline always visible instead of showing only on hover.
	Underline bool
	// External appends an external-destination glyph and localized accessible description.
	External bool
	// Icon returns an optional decorative leading SVG glyph for standalone links.
	Icon func() *ui.SVG
}

// Link navigates to url with native MyGo Link semantics: a router-relative path
// inside a Router, otherwise the host's URL opener. Give it a meaningful label.
// An empty destination is unavailable and non-focusable. Click and Enter
// activate; Space retains native scrolling. Standalone links with Icon or
// External reserve DrawOver to paint icon slots (leaving Draw free);
// undecorated links leave both Draw and DrawOver available.
func Link[S ui.StringValue](label S, url string, o Options) ui.Element {
	return Navigation(label, url, o, false)
}

// Navigation builds a native link with optional muted ancestor styling.
// Empty destinations are unavailable and non-focusable; navigation and external
// opening follow Link's host-owned routing contract. Standalone links with Icon
// or External reserve DrawOver to paint icon slots (leaving Draw free);
// undecorated links leave both Draw and DrawOver available.
func Navigation[S ui.StringValue](label S, url string, o Options, muted bool) ui.Element {
	read, dynamic, initial := readers.String(label)
	return mountLink(read, dynamic, initial, url, o, muted)
}

var linkLayoutBase = s.Of(
	s.AlignSelf(s.Start),
	s.MaxWidth(s.Percent(100)),
)

// mountLink builds the native link element without binding Element.Disabled on
// the returned node so caller-chained Disabled bindings remain authoritative.
// Mid-press ancestor-disable cancellation relies on MyGo's native
// pointer-release dispatch rather than mutating the root element's disabled flag.
func mountLink(readLabel func() string, labelDyn bool, initLabel, url string, o Options, muted bool) ui.Element {
	c := ui.Current()
	tokens := theme.TokensOf()
	emptyURL := url == ""

	var el ui.Element
	if emptyURL {
		if labelDyn {
			el = ui.Text(readLabel).Label(readLabel)
		} else {
			el = ui.Text(initLabel).Label(initLabel)
		}
		el.Role(ui.RoleLink).AccessDisabled(true)
	} else {
		if labelDyn {
			el = ui.Link(readLabel, url).Label(readLabel)
		} else {
			el = ui.Link(initLabel, url).Label(initLabel)
		}
	}
	el.DimDisabled(false)

	if o.External {
		el.Description(func() string {
			return i18n.TextFor(i18n.ResolveLocaleIn(c), "linkExternal", nil)
		})
	}

	hasDecor := o.Icon != nil || o.External
	if !hasDecor {
		el.Style(
			linkLayoutBase,
			theme.Style(func(tok *theme.Tokens) s.Attr {
				return buildLinkStyle(tok, muted, o.Underline, emptyURL)
			}),
		)
		if !emptyURL {
			paintutil.BindFocusRing(el, tokens, nil)
		}
		return el
	}

	scoped := paintutil.ScopedTokens{
		Base:     tokens,
		Override: ui.NewSignal[*ui.Theme](nil).OwnedWrite(),
	}
	applyDecoratedStyle(el, scoped, o, muted, emptyURL)
	if !emptyURL {
		paintutil.BindFocusRing(el, scoped, nil)
	}
	attachLinkDecorations(c, el, tokens, scoped, o, muted, emptyURL)
	return el
}

func buildLinkStyle(tok *theme.Tokens, muted, underline, emptyURL bool) s.Attr {
	if tok == nil {
		return s.Attr{}
	}
	if emptyURL {
		if underline {
			return s.Of(
				s.TextColor(tok.Disabled.Text),
				s.Cursor(s.CursorDefault),
				s.Underline(true),
			)
		}
		return s.Of(
			s.TextColor(tok.Disabled.Text),
			s.Cursor(s.CursorDefault),
		)
	}
	base, hover := tok.Action.InlineText, tok.Action.InlineHover
	if muted {
		base, hover = tok.Text.Muted, tok.Text.Primary
	}
	disabledAttr := s.Disabled(
		s.TextColor(tok.Disabled.Text),
		s.Cursor(s.CursorDefault),
		s.Underline(underline),
	)
	if underline {
		return s.Of(
			s.TextColor(base),
			s.Underline(true),
			s.Hover(s.TextColor(hover), s.Underline(true)),
			s.Pressed(s.TextColor(hover)),
			disabledAttr,
		)
	}
	return s.Of(
		s.TextColor(base),
		s.Hover(s.TextColor(hover), s.Underline(true)),
		s.Pressed(s.TextColor(hover)),
		disabledAttr,
	)
}

func applyDecoratedStyle(el ui.Element, scoped paintutil.ScopedTokens, o Options, muted, emptyURL bool) {
	const slot = theme.IconSmall + theme.SpaceInline
	attrs := make([]s.Attr, 0, 5)
	attrs = append(attrs, linkLayoutBase)
	if o.External {
		attrs = append(attrs, s.PaddingEnd(slot), s.MinHeight(theme.IconSmall))
	}
	if o.Icon != nil {
		iconFn := o.Icon
		attrs = append(attrs, s.Dynamic(func() s.Attr {
			tok := scoped.Get()
			base := buildLinkStyle(tok, muted, o.Underline, emptyURL)
			hasIcon := iconFn() != nil
			if !hasIcon && !o.External {
				return base
			}
			var radius s.Attr
			if tok != nil {
				radius = s.Radius(tok.Radius.Small)
			}
			if !hasIcon {
				return s.Of(base, radius)
			}
			if o.External {
				return s.Of(base, s.PaddingStart(slot), radius)
			}
			return s.Of(base, s.PaddingStart(slot), s.MinHeight(theme.IconSmall), radius)
		}))
	} else {
		attrs = append(attrs, s.Dynamic(func() s.Attr {
			tok := scoped.Get()
			base := buildLinkStyle(tok, muted, o.Underline, emptyURL)
			if o.External && tok != nil {
				return s.Of(base, s.Radius(tok.Radius.Small))
			}
			return base
		}))
	}
	el.Style(attrs...)
}

func attachLinkDecorations(
	c *ui.Context,
	el ui.Element,
	tokens ui.Reader[*theme.Tokens],
	scoped paintutil.ScopedTokens,
	o Options,
	muted, emptyURL bool,
) {
	alive := mount.Alive()
	type linkDecorSnap struct {
		icon  *ui.SVG
		rtl   bool
		stamp uint64
	}
	var (
		curIcon *ui.SVG
		curRTL  bool
	)
	readers.WatchAny(func() any {
		var icon *ui.SVG
		if o.Icon != nil {
			icon = o.Icon()
		}
		return linkDecorSnap{
			icon:  icon,
			rtl:   mount.Direction(c, el) == ui.RightToLeft,
			stamp: paintutil.TokenStamp(scoped.Get()),
		}
	}, func(nextRaw, prevRaw any) {
		next := nextRaw.(linkDecorSnap)
		curIcon = next.icon
		curRTL = next.rtl
		if prevRaw != nil && *alive && el.Valid() {
			el.Repaint()
		}
	})

	// Only decoration is painted. The original text node owns the whole target,
	// native focus, accessible name, disabled state and URL activation.
	el.DrawOver(func(p *ui.Painter, r ui.Rect) {
		baseTok := tokens.Peek()
		nt := p.Theme()
		tok := paintutil.PaintTokens(baseTok, nt)
		// Native links are text runs and cannot contain a host canvas.
		if tok == baseTok {
			nt = nil
		}
		if !paintutil.SameTheme(nt, scoped.Override.Peek()) {
			if nt != nil {
				cp := *nt
				nt = &cp
			}
			c.Post(func() {
				if *alive {
					scoped.Override.Set(nt)
				}
			})
		}

		ink, hover := tok.Action.InlineText, tok.Action.InlineHover
		if muted {
			ink, hover = tok.Text.Muted, tok.Text.Primary
		}
		switch {
		case emptyURL || p.Disabled():
			ink = tok.Disabled.Text
		case p.Pressed() || p.Hovered():
			ink = hover
		}

		var endIcon *ui.SVG
		if o.External {
			endIcon = icons.ExternalLink()
		}
		for _, item := range [...]struct {
			icon *ui.SVG
			end  bool
		}{{curIcon, false}, {endIcon, true}} {
			if item.icon == nil {
				continue
			}
			x := r.X
			if item.end != curRTL {
				x = r.X + r.W - theme.IconSmall
			}
			p.Icon(item.icon, ui.Rect{
				X: x,
				Y: r.Y + (r.H-theme.IconSmall)/2,
				W: theme.IconSmall,
				H: theme.IconSmall,
			}, ink)
		}
	})
}
