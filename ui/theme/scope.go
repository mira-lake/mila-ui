package theme

import "github.com/egoist/mygo/ui"

type scopeKey struct{}

type appearanceSlot struct {
	theme *ui.Theme
	app   *Appearance
	tok   *Tokens
}

// A slot index stays valid for the pass even when the overflow slice grows.
type appearanceBinding struct {
	app   *Appearance
	index int
}

type appearanceScope struct {
	pass         ui.Handle
	root, active appearanceBinding
	slots        [16]appearanceSlot
	count        int
	overflow     []appearanceSlot
	native       windowSnapshots[ui.Theme]
	adopted      windowSnapshots[appearanceKey]
}

func windowScope(c *ui.Context) *appearanceScope {
	root := c.Root()
	s := ui.Local(root, scopeKey{}, func() appearanceScope { return appearanceScope{} })
	s.syncPass(c, root)
	return s
}

func (s *appearanceScope) syncPass(c *ui.Context, root ui.Element) {
	if c.Resolve(s.pass) == root {
		return
	}
	root.Bind(&s.pass)
	s.active, s.root = appearanceBinding{}, appearanceBinding{}
	clear(s.slots[:s.count])
	s.count = 0
	clear(s.overflow)
	s.overflow = s.overflow[:0]
}

func (s *appearanceScope) slot(index int) *appearanceSlot {
	if index < len(s.slots) {
		return &s.slots[index]
	}
	return &s.overflow[index-len(s.slots)]
}

func (s *appearanceScope) findSlot(t *ui.Theme) int {
	for i := 0; i < s.count; i++ {
		if s.slots[i].theme == t {
			return i
		}
	}
	for i := range s.overflow {
		if s.overflow[i].theme == t {
			return len(s.slots) + i
		}
	}
	return -1
}

func (s *appearanceScope) recordSlot(a *Appearance) appearanceBinding {
	index := s.findSlot(a.Theme)
	if index < 0 {
		if s.count < len(s.slots) {
			index = s.count
			s.count++
		} else {
			index = len(s.slots) + len(s.overflow)
			s.overflow = append(s.overflow, appearanceSlot{})
		}
	}
	slot := s.slot(index)
	if slot.app != a {
		slot.theme, slot.app, slot.tok = a.Theme, a, nil
	}
	return appearanceBinding{app: a, index: index}
}

// Adopt binds app to the window for this build pass. A nil appearance clears the binding.
func Adopt(c *ui.Context, app *Appearance) {
	if c == nil || !c.Root().Valid() {
		return
	}
	s := windowScope(c)
	if app == nil || app.Theme == nil {
		if s.root.app != nil {
			if slot := s.slot(s.root.index); slot.app == s.root.app {
				slot.app, slot.tok = nil, nil
			}
		}
		s.root = appearanceBinding{}
		return
	}
	c.SetTheme(app.Theme)
	s.root = s.recordSlot(app)
}

// WithAppearance builds a themed column. Give each distinct deferred subtree
// its own theme pointer so layout-time builders can recover its appearance.
func WithAppearance(c *ui.Context, app *Appearance, build func()) ui.Element {
	if c == nil || !c.Root().Valid() {
		return ui.Element{}
	}
	if app == nil || app.Theme == nil {
		return runChildren(ui.Column(c), build)
	}
	el := ui.Themed(c, app.Theme)
	s := windowScope(c)
	prev := s.active
	s.active = s.recordSlot(app)
	defer func() { s.active = prev }()
	return runChildren(el, build)
}

func runChildren(el ui.Element, build func()) ui.Element {
	if build != nil {
		// Let the native child builder restore its parent and theme before unwinding.
		var failure any
		el.Children(func() {
			defer func() { failure = recover() }()
			build()
		})
		if failure != nil {
			panic(failure)
		}
	}
	return el
}

func (s *appearanceScope) matching(t *ui.Theme) appearanceBinding {
	if s.active.app != nil && s.active.app.Theme == t {
		return s.active
	}
	if s.root.app != nil && s.root.app.Theme == t {
		return s.root
	}
	if index := s.findSlot(t); index >= 0 {
		return appearanceBinding{app: s.slot(index).app, index: index}
	}
	return appearanceBinding{}
}

// AppearanceOf returns the appearance matching the current theme during this pass.
func AppearanceOf(c *ui.Context) *Appearance {
	if c == nil || !c.Root().Valid() {
		return nil
	}
	return windowScope(c).matching(c.Theme()).app
}

// TokensOf returns an editable copy of the current window's resolved tokens.
func TokensOf(c *ui.Context) Tokens {
	return *TokensPtrOf(c)
}

// TokensPtrOf returns the current window's shared, read-only token snapshot.
// It honors scoped appearances and ReduceTransparency. The snapshot stays
// valid when later builds change appearance. Use TokensOf for an editable copy.
func TokensPtrOf(c *ui.Context) *Tokens {
	if c == nil || !c.Root().Valid() {
		return &fallbackTokens
	}
	s := windowScope(c)
	t := c.Theme()
	binding := s.matching(t)
	if a := binding.app; a != nil {
		slot := s.slot(binding.index)
		// A child sharing its parent's theme owns the deferred binding even
		// after the synchronous parent resumes.
		if slot.app != a {
			return s.adoptedTokens(c, a)
		}
		if slot.tok == nil {
			slot.tok = s.adoptedTokens(c, a)
		}
		return slot.tok
	}
	if t == nil {
		return &fallbackTokens
	}
	return s.native.lookup(t, &nativeSnapshots, nativeTokens)
}

func (s *appearanceScope) adoptedTokens(c *ui.Context, a *Appearance) *Tokens {
	key := a.snapshotKey(c.Preferences().ReduceTransparency)
	return s.adopted.lookup(&key, &appearanceSnapshots, (*appearanceKey).resolve)
}

// Catalog returns the resolved color catalog for this appearance.
func (a *Appearance) Catalog() []TokenSpec { return catalogFromTokens(a.Tokens()) }
