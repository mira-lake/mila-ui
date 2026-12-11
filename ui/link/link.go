package link

import (
	"reflect"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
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

func constEmptyString() string { return "" }

func stringSource[S ui.StringValue](v S) (read func() string, dynamic bool, initial string) {
	switch x := any(v).(type) {
	case string:
		if x == "" {
			return constEmptyString, false, ""
		}
		return func() string { return x }, false, x
	case func() string:
		if x == nil {
			return constEmptyString, false, ""
		}
		return x, true, ui.Untrack(x)
	case *ui.Signal[string]:
		if x == nil {
			return constEmptyString, false, ""
		}
		return x.Get, true, x.Peek()
	case *ui.Memo[string]:
		if x == nil {
			return constEmptyString, false, ""
		}
		return x.Get, true, x.Peek()
	case *ui.Async[string]:
		if x == nil {
			return constEmptyString, false, ""
		}
		return x.Get, true, x.Peek()
	default:
		val := reflect.ValueOf(v).String()
		if val == "" {
			return constEmptyString, false, ""
		}
		return func() string { return val }, false, val
	}
}

func resolvePaintTokens(tok *theme.Tokens, native *ui.Theme) *theme.Tokens {
	if native != nil && (tok == nil || tok.Native == nil || *native != *tok.Native) {
		return theme.TokensPtrFor(native)
	}
	return tok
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
	c := ui.Current()
	tokens := theme.TokensOf()

	readLabel, labelDyn, initLabel := stringSource(label)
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

	overrideTheme := ui.NewSignal[*ui.Theme](nil).OwnedWrite()
	effectiveTokens := func() *theme.Tokens {
		if nt := overrideTheme.Get(); nt != nil {
			return theme.TokensPtrFor(nt)
		}
		return tokens.Get()
	}

	readUnderline := func() bool {
		if o.UnderlineFunc != nil {
			return o.UnderlineFunc()
		}
		return o.Underline
	}
	readExternal := func() bool {
		if o.ExternalFunc != nil {
			return o.ExternalFunc()
		}
		return o.External
	}
	readIcon := func() *ui.SVG {
		if o.IconFunc != nil {
			return o.IconFunc()
		}
		return o.Icon
	}

	el.Style(
		s.AlignSelf(s.Start),
		s.MaxWidth(s.Percent(100)),
		s.Dynamic(func() s.Attr {
			tok := effectiveTokens()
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

	if o.ExternalFunc != nil {
		extFn := o.ExternalFunc
		el.Description(func() string {
			if extFn() {
				return i18n.TextFor(i18n.ResolveLocaleIn(c), "linkExternal", nil)
			}
			return ""
		})
	} else if o.External {
		el.Description(func() string {
			return i18n.TextFor(i18n.ResolveLocaleIn(c), "linkExternal", nil)
		})
	}

	ui.Effect(func() {
		tok := effectiveTokens()
		_ = c.Theme()
		if alive && el.Valid() {
			tok.ConfigureFocusRing(el, false)
		}
	})

	if !hasDecor {
		return el
	}

	var (
		curIcon     = ui.Untrack(readIcon)
		curExternal = ui.Untrack(readExternal)
		curRTL      = ui.Untrack(func() bool {
			dir := c.Direction()
			if el.Valid() {
				el.Children(func() { dir = ui.Untrack(c.Direction) })
			}
			return dir == ui.RightToLeft
		})
	)

	initialized := false
	ui.Effect(func() {
		icon := readIcon()
		ext := readExternal()
		dir := c.Direction()
		if el.Valid() {
			el.Children(func() { dir = ui.Untrack(c.Direction) })
		}
		_ = effectiveTokens()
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
		tok := resolvePaintTokens(baseTok, nt)
		if tok != baseTok && nt != nil {
			if prev := overrideTheme.Peek(); prev == nil || *prev != *nt {
				cp := *nt
				c.Post(func() {
					if alive {
						overrideTheme.Set(&cp)
					}
				})
			}
		} else if overrideTheme.Peek() != nil {
			c.Post(func() {
				if alive {
					overrideTheme.Set(nil)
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
