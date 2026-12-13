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

// Options styles native navigation. Underline (or UnderlineFunc) keeps the
// underline visible; otherwise MyGo shows it on hover. Disabled (or
// DisabledFunc) disables navigation in addition to an empty url. Icon (or
// IconFunc) and External (or ExternalFunc) decorate standalone links by
// installing DrawOver on the returned element (leaving Draw available to
// callers); undecorated links leave both Draw and DrawOver untouched so native
// inline wrapping inside RichText stays intact. External marks a resource
// outside the current app; it does not force a tab, launch a second URL, or
// replace the host's navigation policy.
type Options struct {
	Disabled      bool
	DisabledFunc  func() bool
	Underline     bool
	UnderlineFunc func() bool
	External      bool
	ExternalFunc  func() bool
	Icon          *ui.SVG
	IconFunc      func() *ui.SVG
}

// Link navigates to url with native MyGo Link semantics: a router-relative path
// inside a Router, otherwise the host's URL opener. Give it a meaningful label.
// An empty destination is disabled. Click and Enter activate; Space retains
// native scrolling. Standalone links with Icon or External reserve DrawOver to
// paint icon slots (leaving Draw free); undecorated links leave both Draw and
// DrawOver available.
func Link[S ui.StringValue](label S, url string, o Options) ui.Element {
	return Navigation(label, url, o, false)
}

// Navigation builds a native link with optional muted ancestor styling.
// Empty destinations are disabled; navigation and external opening follow Link's
// host-owned routing contract. Standalone links with Icon or External reserve
// DrawOver to paint icon slots (leaving Draw free); undecorated links leave
// both Draw and DrawOver available.
func Navigation[S ui.StringValue](label S, url string, o Options, muted bool) ui.Element {
	read, dynamic, initial := readers.String(label)
	return mountLink(read, dynamic, initial, url, o, muted)
}

func mountLink(readLabel func() string, labelDyn bool, initLabel, url string, o Options, muted bool) ui.Element {
	c := ui.Current()
	tokens := theme.TokensOf()

	var el ui.Element
	if labelDyn {
		el = ui.Link(readLabel, url).Label(readLabel)
	} else {
		el = ui.Link(initLabel, url).Label(initLabel)
	}

	alive := true
	ui.OnCleanup(func() { alive = false })

	if url == "" || o.Disabled {
		el.Disabled(true)
	} else {
		// Guard against an ancestor disabling between pointer press and
		// release: disabling an ancestor drops focus immediately, so if focus
		// left during an active press, toggle own Disabled before native
		// release click dispatch runs, then restore on the next tick.
		suppressRelease := ui.NewSignal(false).OwnedWrite()
		if o.DisabledFunc != nil {
			disFn := o.DisabledFunc
			el.Disabled(func() bool { return disFn() || suppressRelease.Get() })
		} else {
			el.Disabled(suppressRelease)
		}
		var pointerPressed bool
		el.OnPointer(func(ev ui.PointerEvent) {
			switch ev.Kind {
			case ui.PointerPress:
				pointerPressed = true
			case ui.PointerRelease:
				if pointerPressed && !ui.Untrack(el.Focused) {
					suppressRelease.Set(true)
					c.Post(func() {
						if alive {
							suppressRelease.Set(false)
						}
					})
				}
				pointerPressed = false
			case ui.PointerCancel:
				pointerPressed = false
			}
		})
	}
	el.DimDisabled(false)

	hasDecor := o.Icon != nil || o.IconFunc != nil || o.External || o.ExternalFunc != nil

	scoped := paintutil.ScopedTokens{Base: tokens}
	if hasDecor {
		scoped.Override = ui.NewSignal[*ui.Theme](nil).OwnedWrite()
	}
	readUnderline := readers.Live(o.Underline, o.UnderlineFunc)
	readExternal := readers.Live(o.External, o.ExternalFunc)
	readIcon := readers.Live(o.Icon, o.IconFunc)

	el.Style(
		s.AlignSelf(s.Start),
		s.MaxWidth(s.Percent(100)),
		s.Dynamic(func() s.Attr {
			tok := scoped.Get()
			base, hover := tok.Action.InlineText, tok.Action.InlineHover
			if muted {
				base, hover = tok.Text.Muted, tok.Text.Primary
			}
			underline := readUnderline()
			attrs := make([]s.Attr, 0, 8)
			attrs = append(attrs,
				s.TextColor(base),
				s.Hover(s.TextColor(hover), s.Underline(true)),
				s.Pressed(s.TextColor(hover)),
				s.Disabled(s.TextColor(tok.Disabled.Text), s.Cursor(s.CursorDefault), s.Underline(underline)),
			)
			if underline {
				attrs = append(attrs, s.Underline(true))
			}
			if hasDecor {
				const slot = theme.IconSmall + theme.SpaceInline
				startIcon := readIcon()
				ext := readExternal()
				if startIcon != nil {
					attrs = append(attrs, s.PaddingStart(slot))
				}
				if ext {
					attrs = append(attrs, s.PaddingEnd(slot))
				}
				if startIcon != nil || ext {
					attrs = append(attrs, s.MinHeight(theme.IconSmall))
				}
			}
			return s.Of(attrs...)
		}),
	)

	if o.ExternalFunc != nil || o.External {
		el.Description(func() string {
			if readExternal() {
				return i18n.TextFor(i18n.ResolveLocaleIn(c), "linkExternal", nil)
			}
			return ""
		})
	}

	ui.Effect(func() {
		tok := scoped.Get()
		_ = c.Theme()
		if alive && el.Valid() {
			tok.ConfigureFocusRing(el, false)
		}
	})

	if !hasDecor {
		return el
	}

	var curIcon *ui.SVG
	var curExternal, curRTL bool
	initialized := false
	ui.Effect(func() {
		icon := readIcon()
		ext := readExternal()
		dir := mount.Direction(c, el)
		_ = scoped.Get()
		if !alive {
			return
		}
		curIcon = icon
		curExternal = ext
		curRTL = dir == ui.RightToLeft
		if !initialized {
			initialized = true
			return
		}
		if el.Valid() {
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
				copy := *nt
				nt = &copy
			}
			c.Post(func() {
				if alive {
					scoped.Override.Set(nt)
				}
			})
		}

		ink, hover := tok.Action.InlineText, tok.Action.InlineHover
		if muted {
			ink, hover = tok.Text.Muted, tok.Text.Primary
		}
		switch {
		case p.Disabled():
			ink = tok.Disabled.Text
		case p.Pressed() || p.Hovered():
			ink = hover
		}

		var endIcon *ui.SVG
		if curExternal {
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

	return el
}
