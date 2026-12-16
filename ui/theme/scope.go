package theme

import (
	"sync"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
)

// AppearanceSource is what AdoptAppearance and WithAppearance accept: a static
// *Appearance, a function returning one, or a signal or memo holding one.
type AppearanceSource interface {
	*Appearance | func() *Appearance | *ui.Signal[*Appearance] | *ui.Memo[*Appearance]
}

// windowScope holds the active root token reader for one window and a map from
// each scoped ui.Themed native theme clone back to its normalized token reader
// so synchronous children, deferred subtrees (ui.Show, ui.For, ui.List), and
// overlays recover their scope while raw ui.Themed overrides still take effect.
type windowScope struct {
	root          ui.Reader[*Tokens]
	rootGen       uint64
	rootNative    *ui.Theme
	matchPalette  bool
	initialNative *ui.Theme
	hasInitial    bool
	rootReader    rootTokensReader
	byNative      map[*ui.Theme]ui.Reader[*Tokens]
}

func (sc *windowScope) empty() bool {
	return sc.root == nil && len(sc.byNative) == 0
}

// rootTokensReader is the single stable ui.Reader[*Tokens] handed out by
// TokensOf for an adopted window root. It tracks c.Theme() so swapping root
// adoption via AdoptTokens (or clearing it via AdoptTokens(nil)) updates every
// previously mounted subscriber without writing any signal during mount.
type rootTokensReader struct {
	c  *ui.Context
	sc *windowScope
}

// A host can replace the native theme after adopting tokens. Use its new
// palette immediately, until the next publication restores the adopted one.
// A token palette can be copied by value. An Appearance belongs to its
// native window and may carry a different overlay despite equal colors.
func (r *rootTokensReader) source(native *ui.Theme) ui.Reader[*Tokens] {
	scopesMu.Lock()
	src, adopted, matchPalette := r.sc.root, r.sc.rootNative, r.sc.matchPalette
	scopesMu.Unlock()
	if native != nil && adopted != nil && native != adopted && (!matchPalette || *native != *adopted) {
		return nil
	}
	return src
}

// Get reads the tokens for the current window and tracks dependencies.
func (r *rootTokensReader) Get() *Tokens {
	native := r.c.Theme()
	if src := r.source(native); src != nil {
		return src.Get()
	}
	prefs := r.c.Preferences()
	return nativeTokensPtr(native, prefs.HighContrast, prefs.ReduceTransparency)
}

// Peek reads the tokens for the current window without subscribing.
func (r *rootTokensReader) Peek() *Tokens {
	var native *ui.Theme
	readers.Untrack(func() { native = r.c.Theme() })
	if src := r.source(native); src != nil {
		return src.Peek()
	}
	var prefs ui.Preferences
	readers.Untrack(func() { prefs = r.c.Preferences() })
	return nativeTokensPtr(native, prefs.HighContrast, prefs.ReduceTransparency)
}

type normalizedTokensReader struct {
	src ui.Reader[*Tokens]
}

// Get reads the source tokens or the fallback set and tracks dependencies.
func (r *normalizedTokensReader) Get() *Tokens {
	if tok := r.src.Get(); tok != nil {
		return tok
	}
	return fallbackTokensPtr
}

// Peek reads the source tokens or the fallback set without subscribing.
func (r *normalizedTokensReader) Peek() *Tokens {
	if tok := r.src.Peek(); tok != nil {
		return tok
	}
	return fallbackTokensPtr
}

var (
	scopesMu sync.Mutex
	scopes   = map[*ui.Context]*windowScope{}
)

// ActiveScopeCount returns the number of windows currently holding active
// theme scope registrations (from Adopt or WithTokens).
func ActiveScopeCount() int {
	scopesMu.Lock()
	n := len(scopes)
	scopesMu.Unlock()
	return n
}

// HasScope reports whether the current window holds an active theme scope
// registration (from Adopt or WithTokens).
func HasScope() bool {
	return lookupScope(ui.Current()) != nil
}

func lookupScope(c *ui.Context) *windowScope {
	scopesMu.Lock()
	sc := scopes[c]
	scopesMu.Unlock()
	return sc
}

func getOrCreateScope(c *ui.Context) *windowScope {
	scopesMu.Lock()
	defer scopesMu.Unlock()
	sc := scopes[c]
	if sc == nil {
		sc = &windowScope{}
		sc.rootReader = rootTokensReader{c: c, sc: sc}
		scopes[c] = sc
	}
	return sc
}

func normalizeTokensReader(r ui.Reader[*Tokens]) ui.Reader[*Tokens] {
	if readers.IsNil(r) {
		return nil
	}
	switch r.(type) {
	case *normalizedTokensReader, *rootTokensReader:
		return r
	default:
		return &normalizedTokensReader{src: r}
	}
}

func unwrapReader(r ui.Reader[*Tokens], mounted *ui.Theme) ui.Reader[*Tokens] {
	for {
		switch x := r.(type) {
		case *normalizedTokensReader:
			r = x.src
		case *rootTokensReader:
			if mounted == nil {
				return r
			}
			src := x.source(mounted)
			if src == nil {
				return r
			}
			r = src
		default:
			return r
		}
	}
}

func sameReader(a, b ui.Reader[*Tokens], mounted *ui.Theme) bool {
	// A normalized reader can be shared even if its source cannot be compared.
	if readers.Same(a, b) {
		return true
	}
	return readers.Same(unwrapReader(a, mounted), unwrapReader(b, mounted))
}

func nativeOf(tok *Tokens) *ui.Theme {
	if tok == nil {
		return fallbackLightTheme
	}
	if tok.Native != nil {
		return tok.Native
	}
	return Resolve(tok.Mode, tok.HighContrast).Native
}

// Resolve returns a cached, immutable *Tokens snapshot for mode and
// highContrast using concrete RGBA semantic colors, the bridged 20-color
// native ui.Theme, and precompiled Recipes.
func Resolve(mode AppearanceMode, highContrast bool) *Tokens {
	return ResolveOptions(AppearanceOptions{
		Mode:         mode,
		HighContrast: highContrast,
	}, false)
}

// ResolveOptions returns a cached, immutable *Tokens snapshot for opts and
// reduceTransparency. Repeated calls with equivalent normalized options reuse
// the same *Tokens pointer without allocating while the entry remains resident
// in the 16-slot snapshot cache. Callers comparing snapshots across cache
// evictions should use Tokens.EqualValues.
func ResolveOptions(opts AppearanceOptions, reduceTransparency bool) *Tokens {
	key := optionsKey{
		options:            normalizeOptions(opts),
		reduceTransparency: reduceTransparency,
	}
	return &optionsSnapshots.snapshot(&key, (*optionsKey).resolve).value
}

// Adopt installs a reactive window theme driven by mode and the window's live
// accessibility preferences (HighContrast and ReduceTransparency). It sets the
// native 20-color theme synchronously on mount via ui.Untrack so Frame 1
// renders without flash, and keeps it synchronized on subsequent updates.
func Adopt(mode ui.Reader[AppearanceMode]) *ui.Memo[*Tokens] {
	c := ui.Current()
	nilMode := readers.IsNil(mode)
	memo := ui.NewMemo(func() *Tokens {
		m := AppearanceLight
		if !nilMode {
			m = mode.Get()
		}
		prefs := c.Preferences()
		return ResolveOptions(AppearanceOptions{
			Mode:         m,
			HighContrast: prefs.HighContrast,
		}, prefs.ReduceTransparency)
	})
	adoptTokens(memo, false)
	return memo
}

// AdoptOptions installs a reactive window theme driven by full AppearanceOptions
// and the window's live accessibility preferences (HighContrast upgrades when
// either opts.HighContrast or c.Preferences().HighContrast is set, and
// ReduceTransparency makes floating overlays opaque).
func AdoptOptions(opts ui.Reader[AppearanceOptions]) *ui.Memo[*Tokens] {
	c := ui.Current()
	nilOpts := readers.IsNil(opts)
	memo := ui.NewMemo(func() *Tokens {
		var o AppearanceOptions
		if !nilOpts {
			o = opts.Get()
		}
		prefs := c.Preferences()
		if prefs.HighContrast {
			o.HighContrast = true
		}
		return ResolveOptions(o, prefs.ReduceTransparency)
	})
	adoptTokens(memo, false)
	return memo
}

// AdoptAppearance installs a window theme driven by an AppearanceSource
// (*Appearance, func() *Appearance, *ui.Signal[*Appearance], or
// *ui.Memo[*Appearance]), honoring live HighContrast and ReduceTransparency
// preference changes. Replacing the native window theme detaches the appearance
// overrides, even if the replacement has the same native colors.
func AdoptAppearance[V AppearanceSource](app V) *ui.Memo[*Tokens] {
	return mountAppearance(app)
}

func mountAppearance(app any) *ui.Memo[*Tokens] {
	c := ui.Current()
	memo := appearanceMemo(c, app, nil)
	adoptTokens(memo, false)
	return memo
}

// AdoptTokens installs an arbitrary reactive *Tokens reader as the window root
// theme, synchronizing native c.SetTheme immediately via ui.Untrack for zero
// Frame-1 flash and keeping it updated via ui.Watch until superseded or the
// owner disposes. Passing a nil (or typed-nil) reader clears the root adoption,
// restores the window's native theme to system-appearance following, and
// releases the window registry entry when no scoped subtrees remain.
// Replacing the native palette with an equal copy preserves this reader's
// semantic colors.
func AdoptTokens(tokens ui.Reader[*Tokens]) {
	adoptTokens(tokens, true)
}

func adoptTokens(tokens ui.Reader[*Tokens], matchPalette bool) {
	c := ui.Current()
	norm := normalizeTokensReader(tokens)
	if norm == nil {
		var restore *ui.Theme
		scopesMu.Lock()
		if sc := scopes[c]; sc != nil {
			restore = sc.initialNative
			sc.root = nil
			sc.rootNative = nil
			sc.rootGen++
			if sc.empty() {
				delete(scopes, c)
			}
		}
		scopesMu.Unlock()
		if restore != nil {
			c.SetTheme(restore)
		}
		c.SetTheme(nil)
		return
	}

	sc := getOrCreateScope(c)
	initial := norm.Peek()
	cp := *nativeOf(initial)
	rootNative := &cp

	var captureInitial *ui.Theme
	scopesMu.Lock()
	needInitial := !sc.hasInitial
	scopesMu.Unlock()
	if needInitial {
		readers.Untrack(func() { captureInitial = c.Theme() })
	}

	scopesMu.Lock()
	if !sc.hasInitial {
		sc.initialNative = captureInitial
		sc.hasInitial = true
	}
	sc.rootGen++
	gen := sc.rootGen
	sc.root = norm
	sc.matchPalette = matchPalette
	sc.rootNative = rootNative
	scopesMu.Unlock()

	c.SetTheme(rootNative)

	readers.WatchSnapshot(func() *Tokens {
		scopesMu.Lock()
		active := sc.rootGen == gen
		scopesMu.Unlock()
		if !active {
			return nil
		}
		// Subscribe to c.Theme() so (1) static readers never trip StaticEffects
		// and (2) a successor AdoptTokens calling c.SetTheme wakes this watch
		// once to unlink the superseded source immediately.
		_ = c.Theme()
		return norm.Get()
	}, func(tokens, _ *Tokens) {
		if tokens == nil {
			return
		}
		next := nativeOf(tokens)
		current := c.Theme()
		scopesMu.Lock()
		if sc.rootGen != gen {
			scopesMu.Unlock()
			return
		}
		// An equal native palette can still be an external replacement.
		// The next token publication must restore the window binding.
		if sc.rootNative != nil && *sc.rootNative == *next && current == sc.rootNative {
			scopesMu.Unlock()
			return
		}
		clone := *next
		cloned := &clone
		sc.rootNative = cloned
		scopesMu.Unlock()
		c.SetTheme(cloned)
	})

	ui.OnCleanup(func() {
		scopesMu.Lock()
		if sc.rootGen == gen {
			sc.root = nil
			sc.rootNative = nil
			sc.rootGen++
			if sc.empty() {
				delete(scopes, c)
			}
		}
		scopesMu.Unlock()
	})
}

// WithTokens mounts a scoped subtree under tokens (for example, an OLED Pure
// Black preview inside a Light window). It wraps ui.Themed so native widgets,
// deferred branches (ui.Show, ui.For, ui.List), and overlays opened from inside
// the subtree inherit both the bridged native theme and the scoped TokensOf
// reader. Passing a nil (or typed-nil) reader inherits the enclosing scope
// without adding a native theme boundary; passing the same reader already
// active in the enclosing scope reuses the parent native boundary.
//
// Dynamic subtree theme overrides must use WithTokens, WithAppearance, or
// WithOptions; raw ui.Themed provides static mount-time inheritance only.
func WithTokens(tokens ui.Reader[*Tokens], build func()) ui.Element {
	return withTokens(tokens, build, nil)
}

func withTokens(tokens ui.Reader[*Tokens], build func(), onClone func(*ui.Theme)) ui.Element {
	norm := normalizeTokensReader(tokens)
	if norm == nil {
		el := ui.Column()
		if build != nil {
			el.Children(build)
		}
		return el
	}
	c := ui.Current()
	if enclosing, mounted := enclosingRegisteredReader(c); enclosing != nil && sameReader(norm, enclosing, mounted) {
		el := ui.Column()
		if build != nil {
			el.Children(build)
		}
		return el
	}

	sc := getOrCreateScope(c)
	var lastClone *ui.Theme
	el := ui.Themed(func() *ui.Theme {
		tok := norm.Get()
		cp := *nativeOf(tok)
		next := &cp
		scopesMu.Lock()
		if lastClone != nil {
			delete(sc.byNative, lastClone)
		}
		if sc.byNative == nil {
			sc.byNative = make(map[*ui.Theme]ui.Reader[*Tokens])
		}
		sc.byNative[next] = norm
		lastClone = next
		scopesMu.Unlock()
		if onClone != nil {
			onClone(next)
		}
		return next
	})
	ui.OnCleanup(func() {
		scopesMu.Lock()
		if lastClone != nil {
			delete(sc.byNative, lastClone)
			lastClone = nil
		}
		if sc.empty() {
			delete(scopes, c)
		}
		scopesMu.Unlock()
		if onClone != nil {
			onClone(nil)
		}
	})
	if build != nil {
		el.Children(build)
	}
	return el
}

// WithAppearance mounts a scoped subtree under an AppearanceSource, honoring
// live HighContrast and ReduceTransparency preference changes. A nil or empty
// Appearance (either statically or dynamically from a signal/memo/func) inherits
// the enclosing theme scope rather than resetting to Light.
func WithAppearance[V AppearanceSource](app V, build func()) ui.Element {
	return mountScopedAppearance(app, build)
}

func mountScopedAppearance(app any, build func()) ui.Element {
	if a, ok := app.(*Appearance); readers.IsNil(app) || (ok && a.Theme == nil) {
		return WithTokens(nil, build)
	}
	return WithTokens(appearanceMemo(ui.Current(), app, TokensOf()), build)
}

// WithOptions mounts a scoped subtree under opts, honoring live HighContrast
// and ReduceTransparency preference changes. Passing a nil (or typed-nil)
// reader inherits the enclosing scope.
func WithOptions(opts ui.Reader[AppearanceOptions], build func()) ui.Element {
	if readers.IsNil(opts) {
		return WithTokens(nil, build)
	}
	c := ui.Current()
	parent := TokensOf()
	parentReduced := ui.NewMemo(func() bool {
		t := parent.Get()
		return t != nil && t.ReduceMotion
	})
	memo := ui.NewMemo(func() *Tokens {
		o := opts.Get()
		prefs := c.Preferences()
		if prefs.HighContrast {
			o.HighContrast = true
		}
		tok := ResolveOptions(o, prefs.ReduceTransparency)
		if parentReduced.Get() && !tok.ReduceMotion {
			next := *tok
			next.ReduceMotion = true
			return &next
		}
		return tok
	})
	return WithTokens(memo, build)
}

// WithReducedMotion mounts a scoped subtree that enables reduced motion when
// local reports true or the enclosing theme scope already sets ReduceMotion.
// When the enclosing scope already has ReduceMotion enabled or local reports
// false, the parent *Tokens pointer is reused without copying. Inside a raw
// ui.Themed subtree (not registered via Adopt/WithTokens/WithAppearance), live
// native theme updates are observed and forwarded into the inner scope so
// dynamic native overrides keep propagating. A nil (or typed-nil) local reader
// inherits the enclosing scope cleanly.
func WithReducedMotion(local ui.Reader[bool], build func()) ui.Element {
	if readers.IsNil(local) {
		return WithTokens(nil, build)
	}
	c := ui.Current()
	enclosing, pinned := enclosingRegisteredReader(c)
	if enclosing != nil {
		derived := ui.NewMemo(func() *Tokens {
			t := enclosing.Get()
			if t == nil {
				t = fallbackTokensPtr
			}
			if t.ReduceMotion || !local.Get() {
				return t
			}
			next := *t
			next.ReduceMotion = true
			return &next
		})
		return WithTokens(derived, build).Style(s.Background(s.Transparent))
	}
	if pinned == nil {
		parent := TokensOf()
		derived := ui.NewMemo(func() *Tokens {
			t := parent.Get()
			if t == nil {
				t = fallbackTokensPtr
			}
			if t.ReduceMotion || !local.Get() {
				return t
			}
			next := *t
			next.ReduceMotion = true
			return &next
		})
		return WithTokens(derived, build).Style(s.Background(s.Transparent))
	}
	// Inside a raw ui.Themed subtree: observe live native theme updates on an
	// outer wrapper (above the inner ui.Themed boundary). Sync palette fields
	// onto the private inner clone for zero-lag Frame-1 symbolic colors while
	// preserving layout metrics (Font, FontSize, Spacing, Radius) so the posted
	// rawNative update still allocates a fresh clone and triggers restyle/relayout.
	initSnap := *pinned
	rawNative := ui.NewSignal(&initSnap).OwnedWrite()
	alive := true
	var (
		pending     *ui.Theme
		activeClone *ui.Theme
		queued      bool
	)
	derived := ui.NewMemo(func() *Tokens {
		native := rawNative.Get()
		prefs := c.Preferences()
		t := nativeTokensPtr(native, prefs.HighContrast, prefs.ReduceTransparency)
		if t.ReduceMotion || !local.Get() {
			return t
		}
		next := *t
		next.ReduceMotion = true
		return &next
	})
	ui.OnCleanup(func() { alive = false })
	wrap := ui.Column().Style(s.Background(s.Transparent))
	wrap.Children(func() {
		ui.Box().
			Style(s.Position(s.Absolute), s.Insets(0)).
			HitTest(func(float32, float32, ui.Rect) bool { return false }).
			AccessHidden(true).
			DimDisabled(false).
			Draw(func(p *ui.Painter, _ ui.Rect) {
				if !alive {
					return
				}
				var pt *ui.Theme
				if wrap.Valid() {
					wrap.Children(func() { readers.Untrack(func() { pt = c.Theme() }) })
				}
				if pt == nil {
					pt = p.Theme()
				}
				if pt == nil {
					return
				}
				cur := pending
				if !queued {
					cur = rawNative.Peek()
				}
				if cur != nil && *pt == *cur {
					return
				}
				if activeClone != nil {
					nextPaint := *pt
					nextPaint.Font = activeClone.Font
					nextPaint.FontSize = activeClone.FontSize
					nextPaint.Spacing = activeClone.Spacing
					nextPaint.Radius = activeClone.Radius
					*activeClone = nextPaint
				}
				cp := *pt
				pending = &cp
				if !queued {
					queued = true
					c.Post(func() {
						next := pending
						pending, queued = nil, false
						if alive && next != nil {
							if prev := rawNative.Peek(); prev == nil || *prev != *next {
								rawNative.Set(next)
							}
						}
					})
				}
			})
		withTokens(derived, build, func(next *ui.Theme) { activeClone = next }).Style(s.Background(s.Transparent), s.MinWidth(0))
	})
	return wrap
}

// A native theme different from the last adoption can be a window
// replacement or a raw Themed subtree. Read the root's theme in its own
// construction context to distinguish the two even before the first paint.
// Return the mounted theme with a root reader so identity checks use
// the same sample. Without a reader, only raw scoped themes are pinned.
// No children are added during this read.
func enclosingRegisteredReader(c *ui.Context) (ui.Reader[*Tokens], *ui.Theme) {
	var mounted *ui.Theme
	readers.Untrack(func() { mounted = c.Theme() })
	var root ui.Reader[*Tokens]
	if sc := lookupScope(c); sc != nil {
		scopesMu.Lock()
		scoped := sc.byNative[mounted]
		if sc.root != nil {
			root = &sc.rootReader
		}
		isRoot := mounted == sc.rootNative
		scopesMu.Unlock()
		if scoped != nil {
			return scoped, nil
		}
		if root != nil && isRoot {
			return root, mounted
		}
	}
	var window *ui.Theme
	c.Root().Children(func() {
		readers.Untrack(func() { window = c.Theme() })
	})
	if mounted != window {
		return nil, mounted
	}
	if root != nil {
		return root, mounted
	}
	return nil, nil
}

// TokensOf returns the reactive *Tokens reader for the current mount scope.
// Call it once in a component body, then read tok.Get() inside style bindings,
// memos, or effects, and tok.Peek() inside Draw callbacks and event handlers.
//
// Inside WithTokens, WithAppearance, or WithOptions (including deferred
// ui.Show, ui.For, ui.List children and overlays opened from that subtree),
// TokensOf returns the scoped reader. Calling TokensOf in an unadopted window
// does not register global state and returns a local memo derived from the
// mounted theme and live window preferences.
//
// Dynamic subtree theme overrides must use WithTokens, WithAppearance, or
// WithOptions. Raw ui.Themed does not expose a reactive scoped theme signal in
// MyGo, so raw ui.Themed subtrees provide static mount-time theme inheritance
// while still reacting to window accessibility preference changes.
func TokensOf() ui.Reader[*Tokens] {
	c := ui.Current()
	reader, pinned := enclosingRegisteredReader(c)
	if reader != nil {
		return reader
	}
	return ui.NewMemo(func() *Tokens {
		native := pinned
		if native == nil {
			native = c.Theme()
		}
		prefs := c.Preferences()
		return nativeTokensPtr(native, prefs.HighContrast, prefs.ReduceTransparency)
	})
}

// Style captures the current scoped Tokens reader at mount time and returns a
// reactive s.Dynamic attribute. Prefer returning precompiled tok.Recipes.*
// bundles so MyGo interns each style once across all instances.
func Style(fn func(*Tokens) s.Attr) s.Attr {
	return styleFrom(TokensOf(), fn)
}

func styleFrom(tok ui.Reader[*Tokens], fn func(*Tokens) s.Attr) s.Attr {
	return s.Dynamic(func() s.Attr {
		return fn(tok.Get())
	})
}

// Color captures the current scoped Tokens reader at mount time for
// single-property color bindings such as s.Background(theme.Color(...)) or
// s.TextColor(theme.Color(...)).
func Color(fn func(*Tokens) s.Color) func() s.Color {
	tok := TokensOf()
	return func() s.Color {
		return fn(tok.Get())
	}
}

// TextRoleStyle captures the current scoped Tokens reader at mount time and
// returns a reactive style attribute for the given semantic text role.
func TextRoleStyle(role TextRole) s.Attr {
	return Style(func(tok *Tokens) s.Attr {
		return tok.Typography.Attr(role)
	})
}

// BindCompactControl applies the compact control recipe (CompactBare,
// CompactFramed, or CompactActive) onto el using tokens (defaulting to
// TokensOf when nil) and keeps the native focus ring mutually exclusive with
// stroke-elevation inset focus strokes across live appearance changes.
func BindCompactControl(el ui.Element, tokens ui.Reader[*Tokens], framed, active bool) ui.Element {
	if !el.Valid() {
		return el
	}
	if readers.IsNil(tokens) {
		tokens = TokensOf()
	}
	el.Style(styleFrom(tokens, func(tok *Tokens) s.Attr {
		return tok.CompactControlStyle(framed, active)
	}))
	syncFocus := func(tok *Tokens) {
		if !el.Valid() {
			return
		}
		if tok == nil {
			tok = fallbackTokensPtr
		}
		if tok.appearanceTraits().StrokeElevation {
			el.FocusRing(false)
		} else {
			tok.ConfigureFocusRing(el, false)
		}
	}
	c := ui.Current()
	readers.WatchSnapshot(func() *Tokens {
		// Subscribe to c.Theme() so constant read-only readers never trip StaticEffects.
		_ = c.Theme()
		return tokens.Get()
	}, func(tok, _ *Tokens) {
		syncFocus(tok)
	})
	return el
}

func appearanceMemo(c *ui.Context, src any, parent ui.Reader[*Tokens]) *ui.Memo[*Tokens] {
	var read func() *Appearance
	switch x := src.(type) {
	case *Appearance:
		read = readers.Fixed(x)
	case func() *Appearance:
		read = x
	case ui.Reader[*Appearance]:
		if !readers.IsNil(x) {
			read = x.Get
		}
	}
	var parentReduced *ui.Memo[bool]
	if parent != nil {
		parentReduced = ui.NewMemo(func() bool {
			t := parent.Get()
			return t != nil && t.ReduceMotion
		})
	}
	return ui.NewMemo(func() *Tokens {
		var a *Appearance
		if read != nil {
			a = read()
		}
		prefs := c.Preferences()
		if a == nil || a.Theme == nil {
			if parent != nil {
				return parent.Get()
			}
			if !prefs.HighContrast && !prefs.ReduceTransparency {
				return fallbackTokensPtr
			}
			return ResolveOptions(AppearanceOptions{
				Mode:         AppearanceLight,
				HighContrast: prefs.HighContrast,
			}, prefs.ReduceTransparency)
		}
		key := a.snapshotKey(prefs.HighContrast, prefs.ReduceTransparency)
		tok := &appearanceSnapshots.snapshot(&key, (*appearanceKey).resolve).value
		if parentReduced != nil && parentReduced.Get() && !tok.ReduceMotion {
			next := *tok
			next.ReduceMotion = true
			return &next
		}
		return tok
	})
}
