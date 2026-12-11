package theme

import (
	"reflect"
	"sync"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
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

func (r *rootTokensReader) Get() *Tokens {
	native := r.c.Theme()
	scopesMu.Lock()
	src := r.sc.root
	scopesMu.Unlock()
	if src != nil {
		return src.Get()
	}
	prefs := r.c.Preferences()
	return nativeTokensPtr(native, prefs.HighContrast, prefs.ReduceTransparency)
}

func (r *rootTokensReader) Peek() *Tokens {
	scopesMu.Lock()
	src := r.sc.root
	scopesMu.Unlock()
	if src != nil {
		return src.Peek()
	}
	native := ui.Untrack(func() *ui.Theme { return r.c.Theme() })
	prefs := ui.Untrack(func() ui.Preferences { return r.c.Preferences() })
	return nativeTokensPtr(native, prefs.HighContrast, prefs.ReduceTransparency)
}

type normalizedTokensReader struct {
	src ui.Reader[*Tokens]
}

func (r *normalizedTokensReader) Get() *Tokens {
	if tok := r.src.Get(); tok != nil {
		return tok
	}
	return fallbackTokensPtr
}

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

func isNilReader[T any](r ui.Reader[T]) bool {
	if r == nil {
		return true
	}
	v := reflect.ValueOf(r)
	switch v.Kind() {
	case reflect.Pointer, reflect.Interface, reflect.Map, reflect.Slice, reflect.Func, reflect.Chan:
		return v.IsNil()
	default:
		return false
	}
}

func normalizeTokensReader(r ui.Reader[*Tokens]) ui.Reader[*Tokens] {
	if isNilReader(r) {
		return nil
	}
	switch r.(type) {
	case *normalizedTokensReader, *rootTokensReader:
		return r
	default:
		return &normalizedTokensReader{src: r}
	}
}

func unwrapReader(r ui.Reader[*Tokens]) ui.Reader[*Tokens] {
	for {
		switch x := r.(type) {
		case *normalizedTokensReader:
			r = x.src
		case *rootTokensReader:
			scopesMu.Lock()
			src := x.sc.root
			scopesMu.Unlock()
			if src == nil {
				return r
			}
			r = src
		default:
			return r
		}
	}
}

func sameReader(a, b ui.Reader[*Tokens]) bool {
	a, b = unwrapReader(a), unwrapReader(b)
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	ta, tb := reflect.TypeOf(a), reflect.TypeOf(b)
	if ta != tb || !ta.Comparable() {
		return false
	}
	return a == b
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
	nilMode := isNilReader(mode)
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
	AdoptTokens(memo)
	return memo
}

// AdoptOptions installs a reactive window theme driven by full AppearanceOptions
// and the window's live accessibility preferences (HighContrast upgrades when
// either opts.HighContrast or c.Preferences().HighContrast is set, and
// ReduceTransparency makes floating overlays opaque).
func AdoptOptions(opts ui.Reader[AppearanceOptions]) *ui.Memo[*Tokens] {
	c := ui.Current()
	nilOpts := isNilReader(opts)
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
	AdoptTokens(memo)
	return memo
}

// AdoptAppearance installs a window theme driven by an AppearanceSource
// (*Appearance, func() *Appearance, *ui.Signal[*Appearance], or
// *ui.Memo[*Appearance]), honoring live ReduceTransparency preference changes.
func AdoptAppearance[V AppearanceSource](app V) *ui.Memo[*Tokens] {
	c := ui.Current()
	memo := appearanceMemo(c, app, nil)
	AdoptTokens(memo)
	return memo
}

// AdoptTokens installs an arbitrary reactive *Tokens reader as the window root
// theme, synchronizing native c.SetTheme immediately via ui.Untrack for zero
// Frame-1 flash and keeping it updated via ui.Watch until superseded or the
// owner disposes. Passing a nil (or typed-nil) reader clears the root adoption,
// restores the window's native theme to system-appearance following, and
// releases the window registry entry when no scoped subtrees remain.
func AdoptTokens(tokens ui.Reader[*Tokens]) {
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
	initial := ui.Untrack(func() *Tokens { return norm.Get() })
	cp := *nativeOf(initial)
	rootNative := &cp

	var captureInitial *ui.Theme
	scopesMu.Lock()
	needInitial := !sc.hasInitial
	scopesMu.Unlock()
	if needInitial {
		captureInitial = ui.Untrack(func() *ui.Theme { return c.Theme() })
	}

	scopesMu.Lock()
	if !sc.hasInitial {
		sc.initialNative = captureInitial
		sc.hasInitial = true
	}
	sc.rootGen++
	gen := sc.rootGen
	sc.root = norm
	sc.rootNative = rootNative
	scopesMu.Unlock()

	c.SetTheme(rootNative)

	ui.Watch(func() *ui.Theme {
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
		return nativeOf(norm.Get())
	}, func(next, _ *ui.Theme) {
		if next == nil {
			return
		}
		scopesMu.Lock()
		if sc.rootGen != gen {
			scopesMu.Unlock()
			return
		}
		if sc.rootNative != nil && *sc.rootNative == *next {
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
	norm := normalizeTokensReader(tokens)
	if norm == nil {
		el := ui.Column()
		if build != nil {
			el.Children(build)
		}
		return el
	}
	c := ui.Current()
	if enclosing := enclosingRegisteredReader(c); enclosing != nil && sameReader(norm, enclosing) {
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
	})
	if build != nil {
		el.Children(build)
	}
	return el
}

// WithAppearance mounts a scoped subtree under an AppearanceSource, honoring
// live ReduceTransparency preference changes. A nil or empty Appearance (either
// statically or dynamically from a signal/memo/func) inherits the enclosing
// theme scope rather than resetting to Light.
func WithAppearance[V AppearanceSource](app V, build func()) ui.Element {
	if isStaticEmptyAppearance(app) {
		return WithTokens(nil, build)
	}
	parent := TokensOf()
	return WithTokens(appearanceMemo(ui.Current(), app, parent), build)
}

// WithOptions mounts a scoped subtree under opts, honoring live HighContrast
// and ReduceTransparency preference changes. Passing a nil (or typed-nil)
// reader inherits the enclosing scope.
func WithOptions(opts ui.Reader[AppearanceOptions], build func()) ui.Element {
	if isNilReader(opts) {
		return WithTokens(nil, build)
	}
	c := ui.Current()
	memo := ui.NewMemo(func() *Tokens {
		o := opts.Get()
		prefs := c.Preferences()
		if prefs.HighContrast {
			o.HighContrast = true
		}
		return ResolveOptions(o, prefs.ReduceTransparency)
	})
	return WithTokens(memo, build)
}

func enclosingRegisteredReader(c *ui.Context) ui.Reader[*Tokens] {
	sc := lookupScope(c)
	if sc == nil {
		return nil
	}
	mounted := ui.Untrack(func() *ui.Theme { return c.Theme() })
	scopesMu.Lock()
	var scoped ui.Reader[*Tokens]
	if mounted != nil && sc.byNative != nil {
		scoped = sc.byNative[mounted]
	}
	var root ui.Reader[*Tokens]
	if sc.root != nil && (mounted == nil || mounted == sc.rootNative) {
		root = &sc.rootReader
	}
	scopesMu.Unlock()
	if scoped != nil {
		return scoped
	}
	return root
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
	mounted := ui.Untrack(func() *ui.Theme { return c.Theme() })
	if sc := lookupScope(c); sc != nil {
		scopesMu.Lock()
		var scoped ui.Reader[*Tokens]
		if mounted != nil && sc.byNative != nil {
			scoped = sc.byNative[mounted]
		}
		hasRoot := sc.root != nil
		rootNative := sc.rootNative
		rootReader := &sc.rootReader
		scopesMu.Unlock()
		if scoped != nil {
			return scoped
		}
		if hasRoot && (mounted == nil || mounted == rootNative) {
			return rootReader
		}
		if hasRoot && mounted != nil {
			return ui.NewMemo(func() *Tokens {
				prefs := c.Preferences()
				return nativeTokensPtr(mounted, prefs.HighContrast, prefs.ReduceTransparency)
			})
		}
	}
	// Unadopted window (or raw ui.Themed inside an unadopted window): preserve
	// the mounted theme across preference-only updates (which may update the
	// window's system theme while c.parent == 0) so live raw ui.Themed children
	// and deferred ui.Show children stay aligned, while explicit window-level
	// c.SetTheme or OS appearance switches still propagate.
	prevPrefs := ui.Untrack(func() ui.Preferences { return c.Preferences() })
	prevTheme := mounted
	pinned := false
	return ui.NewMemo(func() *Tokens {
		curTheme := c.Theme()
		prefs := c.Preferences()
		if !pinned {
			if prefs != prevPrefs {
				// If curTheme (evaluated outside mount where c.parent == 0)
				// differs from prevTheme during a preference update, prevTheme
				// came from an enclosing raw ui.Themed override rather than
				// the window root, so keep it pinned across theme signals.
				if curTheme != prevTheme {
					pinned = true
				}
			} else if curTheme != prevTheme {
				prevTheme = curTheme
			}
		}
		prevPrefs = prefs
		return nativeTokensPtr(prevTheme, prefs.HighContrast, prefs.ReduceTransparency)
	})
}

// Style captures the current scoped Tokens reader at mount time and returns a
// reactive s.Dynamic attribute. Prefer returning precompiled tok.Recipes.*
// bundles so MyGo interns each style once across all instances.
func Style(fn func(*Tokens) s.Attr) s.Attr {
	tok := TokensOf()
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
	tok := TokensOf()
	return s.Dynamic(func() s.Attr {
		return tok.Get().Typography.Attr(role)
	})
}

func isStaticEmptyAppearance[V AppearanceSource](src V) bool {
	switch x := any(src).(type) {
	case *Appearance:
		return x == nil || x.Theme == nil
	case func() *Appearance:
		return x == nil
	case *ui.Signal[*Appearance]:
		return x == nil
	case *ui.Memo[*Appearance]:
		return x == nil
	default:
		return true
	}
}

func appearanceMemo[V AppearanceSource](c *ui.Context, src V, parent ui.Reader[*Tokens]) *ui.Memo[*Tokens] {
	read := func() *Appearance {
		switch x := any(src).(type) {
		case *Appearance:
			return x
		case func() *Appearance:
			if x == nil {
				return nil
			}
			return x()
		case *ui.Signal[*Appearance]:
			if x == nil {
				return nil
			}
			return x.Get()
		case *ui.Memo[*Appearance]:
			if x == nil {
				return nil
			}
			return x.Get()
		default:
			return nil
		}
	}
	return ui.NewMemo(func() *Tokens {
		a := read()
		rt := c.Preferences().ReduceTransparency
		if a == nil || a.Theme == nil {
			if parent != nil {
				return parent.Get()
			}
			return fallbackTokensPtr
		}
		key := a.snapshotKey(rt)
		return &appearanceSnapshots.snapshot(&key, (*appearanceKey).resolve).value
	})
}
