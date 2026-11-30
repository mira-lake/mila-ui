package theme

import "github.com/egoist/mygo/ui"

type scopeKey struct{}

type appearanceSlot struct {
	theme *ui.Theme
	app   *Appearance
	tok   Tokens
	ok    bool
}

type appearanceScope struct {
	passRoot     ui.Element
	root, active *Appearance
	slots        [16]appearanceSlot
	count        int
	overflow     []appearanceSlot
}

func windowScope(root ui.Element) *appearanceScope {
	s := ui.Local(root, scopeKey{}, func() appearanceScope { return appearanceScope{} })
	s.syncPass(root)
	return s
}

func (s *appearanceScope) syncPass(root ui.Element) {
	if s.passRoot == root {
		return
	}
	s.passRoot = root
	s.active, s.root = nil, nil
	clear(s.slots[:s.count])
	s.count = 0
	clear(s.overflow)
	s.overflow = s.overflow[:0]
}

func (s *appearanceScope) slot(t *ui.Theme) *appearanceSlot {
	for i := 0; i < s.count; i++ {
		if s.slots[i].theme == t {
			return &s.slots[i]
		}
	}
	for i := range s.overflow {
		if s.overflow[i].theme == t {
			return &s.overflow[i]
		}
	}
	return nil
}

func (s *appearanceScope) recordSlot(a *Appearance) *appearanceSlot {
	if slot := s.slot(a.Theme); slot != nil {
		if slot.app != a {
			slot.app, slot.ok = a, false
		}
		return slot
	}
	slot := appearanceSlot{theme: a.Theme, app: a}
	if s.count < len(s.slots) {
		s.slots[s.count] = slot
		s.count++
		return &s.slots[s.count-1]
	}
	s.overflow = append(s.overflow, slot)
	return &s.overflow[len(s.overflow)-1]
}

// Adopt binds app to the window for this build pass. A nil appearance clears the binding.
func Adopt(c *ui.Context, app *Appearance) {
	if c == nil || !c.Root().Valid() {
		return
	}
	s := windowScope(c.Root())
	if app == nil || app.Theme == nil {
		if s.root != nil {
			if slot := s.slot(s.root.Theme); slot != nil && slot.app == s.root {
				slot.app, slot.ok = nil, false
			}
		}
		s.root = nil
		return
	}
	c.SetTheme(app.Theme)
	s.root = app
	s.recordSlot(app)
}

// WithAppearance builds a themed column. Give each distinct deferred subtree
// its own theme pointer so layout-time builders can recover its appearance.
func WithAppearance(c *ui.Context, app *Appearance, build func()) ui.Element {
	if c == nil || !c.Root().Valid() {
		return ui.Element{}
	}
	if app == nil || app.Theme == nil {
		el := ui.Column(c)
		if build != nil {
			el.Children(build)
		}
		return el
	}
	el := ui.Themed(c, app.Theme)
	s := windowScope(c.Root())
	prev := s.active
	s.active = app
	defer func() { s.active = prev }()
	s.recordSlot(app)
	if build != nil {
		el.Children(build)
	}
	return el
}

func (s *appearanceScope) matching(t *ui.Theme) *Appearance {
	if s.active != nil && s.active.Theme == t {
		return s.active
	}
	if s.root != nil && s.root.Theme == t {
		return s.root
	}
	if slot := s.slot(t); slot != nil {
		return slot.app
	}
	return nil
}

// AppearanceOf returns the appearance matching the current theme during this pass.
func AppearanceOf(c *ui.Context) *Appearance {
	if c == nil || !c.Root().Valid() {
		return nil
	}
	return windowScope(c.Root()).matching(c.Theme())
}

// TokensOf resolves the current theme and caches adopted tokens for this pass.
func TokensOf(c *ui.Context) Tokens {
	if c == nil || !c.Root().Valid() {
		return TokensFor(nil)
	}
	s := windowScope(c.Root())
	t := c.Theme()
	slot := s.slot(t)
	if slot != nil && slot.app != nil {
		// A synchronous ancestor may resume after a child registered a different
		// appearance for its theme pointer. Keep the child's deferred binding intact.
		a := slot.app
		if s.active != nil && s.active.Theme == t {
			a = s.active
		} else if s.root != nil && s.root.Theme == t {
			a = s.root
		}
		if a != slot.app {
			return a.contextTokens(c)
		}
		if !slot.ok {
			slot.tok = a.contextTokens(c)
			slot.ok = true
		}
		return slot.tok
	}
	tok := TokensFor(t)
	tok.ReduceTransparency = c.Preferences().ReduceTransparency
	return tok
}

func (a *Appearance) contextTokens(c *ui.Context) Tokens {
	reduce := c.Preferences().ReduceTransparency
	// Resolve contrasts against the actual floating material in this window.
	view := *a
	if reduce {
		view.Overlay.A = 255
	}
	tok := view.Tokens()
	tok.ReduceTransparency = reduce
	return tok
}

// Catalog returns the resolved color catalog for this appearance.
func (a *Appearance) Catalog() []TokenSpec { return catalogFromTokens(a.Tokens()) }
