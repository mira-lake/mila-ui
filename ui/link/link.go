package link

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/themerecipe"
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
	el.Style(s.UnderlineOffset(func() float32 {
		return themerecipe.LinkUnderlineOffset(tokens.Get().Typography.Body)
	}))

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
	effective := scoped.WithPreferences(c)
	if o.Icon != nil {
		o.Icon = readers.Memo(o.Icon).Get
	}
	applyDecoratedStyle(el, effective, o, muted, emptyURL)
	if !emptyURL {
		paintutil.BindFocusRing(el, effective, nil)
	}
	attachLinkDecorations(c, el, effective, scoped, o, muted, emptyURL)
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
				s.DecorationColor(tok.Disabled.Text),
			)
		}
		return s.Of(
			s.TextColor(tok.Disabled.Text),
			s.Cursor(s.CursorDefault),
		)
	}
	base, hover := linkInk(tok, muted)
	hoverStyle := s.Hover(s.TextColor(hover), s.Underline(true), s.DecorationColor(hover))
	if underline {
		return s.Of(
			s.TextColor(base),
			s.Underline(true),
			s.DecorationColor(base),
			hoverStyle,
			s.Pressed(s.TextColor(hover), s.DecorationColor(hover)),
			s.Disabled(s.TextColor(tok.Disabled.Text), s.Cursor(s.CursorDefault), s.Underline(true), s.DecorationColor(tok.Disabled.Text)),
		)
	}
	return s.Of(
		s.TextColor(base),
		hoverStyle,
		s.Pressed(s.TextColor(hover)),
		s.Disabled(s.TextColor(tok.Disabled.Text), s.Cursor(s.CursorDefault), s.Underline(false)),
	)
}

func applyDecoratedStyle(el ui.Element, scoped ui.Reader[*theme.Tokens], o Options, muted, emptyURL bool) {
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
	active := c.WindowActive()
	var endIcon *ui.SVG
	if o.External {
		endIcon = icons.ExternalLink()
	}
	type linkDecorSnap struct {
		icon                          *ui.SVG
		rtl                           bool
		ink, hover, disabled          s.Color
		ringColor                     s.Color
		ringWidth, ringOffset, radius float32
	}
	var decor linkDecorSnap
	ready := false
	var next linkDecorSnap
	readers.Watch(func() bool {
		tok := tokens.Get()
		ink, hover := linkInk(tok, muted)
		next = linkDecorSnap{
			rtl: mount.Direction(c, el) == ui.RightToLeft,
			ink: ink, hover: hover, disabled: tok.Disabled.Text,
			ringWidth: tok.Focus.Width, ringColor: tok.Focus.Ring, ringOffset: tok.Focus.Offset, radius: tok.Radius.Small,
		}
		if o.Icon != nil {
			next.icon = o.Icon()
		}
		// A raw base theme can retain its default width in high contrast.
		// Only the preference minimum is needed, so reuse the cached palette.
		if !emptyURL && next.ringWidth <= theme.BorderWidthStrong && el.FocusVisible() && scoped.Override.Get() == nil {
			if preferred := paintutil.NativeTokens(nil, c.Preferences()).Focus.Width; preferred > theme.BorderWidthStrong {
				next.ringWidth = preferred
			}
		}
		return next == decor
	}, func() {
		decor = next
		if ready && *alive && el.Valid() {
			el.Repaint()
		}
		ready = true
	})

	// Only decoration is painted. The original text node owns the whole target,
	// native focus, accessible name, disabled state and URL activation.
	el.DrawOver(func(p *ui.Painter, r ui.Rect) {
		raw := scoped.Override.Peek()
		tok := tokens.Peek()
		width := decor.ringWidth
		nt := raw
		// WithTokens supplies a native fallback when the custom palette
		// has none. Keep the scoped decoration in that case.
		if tok.Native != nil {
			if live, changed := paintutil.LiveTokens(p, tok, raw, active.Peek()); changed {
				tok = live
				width = tok.Focus.Width
				nt = p.Theme()
			}
		}
		if nt != nil {
			base := scoped.Base.Peek()
			if base.Native == nil || paintutil.SameNativeTheme(base.Native, nt, active.Peek()) {
				nt = nil
				tok = base
				width = max(width, tok.Focus.Width)
			}
		}
		if !paintutil.SameTheme(nt, raw) {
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

		// The native ring keeps the raw theme's width. Add only the
		// missing outer band so translucent ink is never painted twice.
		if !emptyURL && el.Valid() && el.FocusVisible() {
			nativeWidth := p.Theme().FocusRingWidth
			if nativeWidth <= 0 {
				nativeWidth = theme.BorderWidthStrong
			}
			if extra := width - nativeWidth; extra > 0 {
				d := tok.Focus.Offset + width
				radius := float32(0)
				if (decor.icon != nil || endIcon != nil) && tok.Radius.Small > 0 {
					radius = max(0, tok.Radius.Small+d)
				}
				p.Border(ui.Rect{X: r.X - d, Y: r.Y - d, W: r.W + 2*d, H: r.H + 2*d}, tok.Focus.Ring, extra, radius)
			}
		}
		ink, hover := linkInk(tok, muted)
		switch {
		case emptyURL || p.Disabled():
			ink = tok.Disabled.Text
		case p.Pressed() || p.Hovered():
			ink = hover
		}

		for _, item := range [...]struct {
			icon *ui.SVG
			end  bool
		}{{decor.icon, false}, {endIcon, true}} {
			if item.icon == nil {
				continue
			}
			x := r.X
			if item.end != decor.rtl {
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

func linkInk(tok *theme.Tokens, muted bool) (s.Color, s.Color) {
	if muted {
		return tok.Text.Muted, tok.Text.Primary
	}
	return tok.Action.InlineText, tok.Action.InlineHover
}
