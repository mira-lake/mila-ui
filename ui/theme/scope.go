package theme

import (
	"runtime"
	"sync"
	"weak"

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
// scopesMu protects the registry and its bindings. Never hold it
// across a host read or a reactive notification.
type windowScope struct {
	rootBinding
	rootGen       uint64
	initialNative *ui.Theme
	hasInitial    bool
	rootReader    *rootTokensReader
	probe         *ui.Signal[uint64]
	cycleReset    *ui.Signal[uint64]
	byNative      map[*ui.Theme]ui.Reader[*Tokens]
	detached      *ui.Signal[bool]

	// UI-thread only, shared by aliases of this window's reader.
	reading, cycled  bool
	probeBump        uint64
	probeClearEpoch  uint64
	probeClearPosted bool
	lastCleanTok     weak.Pointer[Tokens]
	lastSourceTok    weak.Pointer[Tokens]
	lastProbeTok     weak.Pointer[Tokens]
	lastProbeSig     weak.Pointer[ui.Signal[uint64]]
	lastProbeEpoch   uint64
}

// Copy these fields together under scopesMu before sampling a window.
type rootBinding struct {
	root         ui.Reader[*Tokens]
	rootNative   *ui.Theme
	matchPalette bool
}

func (sc *windowScope) empty() bool {
	return sc.root == nil && len(sc.byNative) == 0
}

// rootTokensReader is the single stable ui.Reader[*Tokens] handed out by
// TokensOf for an adopted window root. It tracks c.Theme() so swapping root
// adoption via AdoptTokens (or clearing it via AdoptTokens(nil)) updates every
// previously mounted subscriber without writing any signal during mount.
type rootTokensReader struct {
	c weak.Pointer[ui.Context]
}

// Each valid root link visits a distinct registered window. Reactive
// reads and adoption run on the UI thread, including cross-window reads.
func (r *rootTokensReader) scope(hops int) (*windowScope, rootBinding) {
	if r.c.Value() == nil {
		return nil, rootBinding{}
	}
	scopesMu.Lock()
	defer scopesMu.Unlock()
	sc := scopes[r.c]
	if sc == nil || hops >= len(scopes) {
		return nil, rootBinding{}
	}
	return sc, sc.rootBinding
}

// AdoptTokens accepts an equal palette copy. An Appearance owns a
// particular native theme and can have a different overlay at equal colors.
func (sc rootBinding) matches(native *ui.Theme) bool {
	return native == sc.rootNative || sc.matchPalette && native != nil && sc.rootNative != nil && *native == *sc.rootNative
}

// Read through the window root when a local Themed boundary may have
// supplied the current palette during construction. The caller reads Theme
// first so entering the untracked construction context keeps its subscription.
func windowTheme(c *ui.Context, read func() *ui.Theme) *ui.Theme {
	var window *ui.Theme
	c.Root().Children(func() { window = ui.Untrack(read) })
	return window
}

// Get reads the tokens for the current window and tracks dependencies.
func (r *rootTokensReader) Get() *Tokens {
	var bumpSig *ui.Signal[uint64]
	var bumpEpoch uint64
	for hops := 0; ; hops++ {
		c := r.c.Value()
		if c == nil {
			return fallbackTokensPtr
		}
		sc, source, native := r.source(hops, c.Theme, true)
		if b := probeBumpEpoch(sc); b > bumpEpoch {
			bumpSig = probeSignalFor(sc)
			bumpEpoch = b
		}
		switch src := source.(type) {
		case *rootTokensReader:
			r = src
		case nil:
			tok := TokensPtrForPreferences(native, c.Preferences())
			recordRootDelivery(sc, tok, bumpSig, bumpEpoch)
			return tok
		default:
			return sampleRootSource(sc, src, bumpSig, bumpEpoch)
		}
	}
}

// Peek reads the tokens for the current window without subscribing.
func (r *rootTokensReader) Peek() *Tokens {
	for hops := 0; ; hops++ {
		c := r.c.Value()
		if c == nil {
			return fallbackTokensPtr
		}
		sc, source, native := r.source(hops, c.Theme, false)
		switch src := source.(type) {
		case *rootTokensReader:
			r = src
		case nil:
			return TokensPtrForPreferences(native, ui.Untrack(c.Preferences))
		default:
			tok, _ := sc.sample(src, false)
			return tok
		}
	}
}

var (
	scopesMu         sync.Mutex
	scopes           = map[weak.Pointer[ui.Context]]*windowScope{}
	probeBypassReset = ui.NewSignal[uint64](0).OwnedWrite()
	probingCycle     bool // UI-thread only: bypass temporary native overrides while probing cycles.
)

// ActiveScopeCount returns the number of windows currently holding active
// theme scope registrations (from Adopt or WithTokens).
func ActiveScopeCount() int {
	scopesMu.Lock()
	n := 0
	for k, sc := range scopes {
		if k.Value() == nil {
			delete(scopes, k)
			continue
		}
		if sc != nil && !sc.empty() {
			n++
		}
	}
	scopesMu.Unlock()
	return n
}

// HasScope reports whether the current window holds an active theme scope
// registration (from Adopt or WithTokens).
func HasScope() bool {
	return lookupScope(ui.Current()) != nil
}

func lookupScope(c *ui.Context) *windowScope {
	if c == nil {
		return nil
	}
	scopesMu.Lock()
	sc := scopes[weak.Make(c)]
	if sc != nil && sc.empty() {
		sc = nil
	}
	scopesMu.Unlock()
	return sc
}

func getOrCreateScopeLocked(c *ui.Context) *windowScope {
	key := weak.Make(c)
	sc := scopes[key]
	if sc == nil {
		sc = &windowScope{
			rootReader: &rootTokensReader{c: key},
			probe:      ui.NewSignal[uint64](0).OwnedWrite(),
			cycleReset: ui.NewSignal[uint64](0).OwnedWrite(),
		}
		scopes[key] = sc
		runtime.AddCleanup(c, func(k weak.Pointer[ui.Context]) {
			scopesMu.Lock()
			if k.Value() == nil {
				delete(scopes, k)
			}
			scopesMu.Unlock()
		}, key)
	}
	return sc
}

func retireEmptyScopeLocked(sc *windowScope) {
	if sc == nil || !sc.empty() {
		return
	}
	sc.initialNative = nil
	sc.hasInitial = false
	sc.detached = nil
	sc.byNative = nil
	clearScopeProbeState(sc)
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
// the same *Tokens pointer while the entry remains in the 16-slot snapshot
// cache. Lookups are allocation-free for resident font stacks, ignoring
// surrounding whitespace. Across evictions, compare with Tokens.EqualValues.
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
// A memo providing mode must not read this window's root TokensOf reader.
// To derive a subtree theme, capture the enclosing TokensOf reader first
// and pass a memo based on it to WithTokens.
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
// releases the active root scope registration (retaining only a weak-keyed
// dormant probe shell until the window context is garbage-collected).
// Replacing the native palette with an equal copy preserves this reader's
// semantic colors. A window may follow another window's root reader. An
// adoption that would close a cycle leaves the existing binding intact.
// A memo providing tokens must not read this window's root TokensOf reader,
// even conditionally. For a derived subtree, capture the enclosing TokensOf
// reader before calling WithTokens and use it in the subtree's memo.
func AdoptTokens(tokens ui.Reader[*Tokens]) {
	adoptTokens(tokens, true)
}

func adoptTokens(tokens ui.Reader[*Tokens], matchPalette bool) {
	c := ui.Current()
	key := weak.Make(c)
	prevProbing := probingCycle
	probingCycle = false
	defer func() { probingCycle = prevProbing }()

	scopesMu.Lock()
	outerSC := scopes[key]
	scopesMu.Unlock()
	if outerSC != nil {
		prevReading, prevCycled := outerSC.reading, outerSC.cycled
		outerSC.reading, outerSC.cycled = false, false
		defer func() {
			outerSC.reading, outerSC.cycled = prevReading, prevCycled
		}()
	}

	norm := normalizeTokensReader(tokens)
	if norm == nil {
		var restore *ui.Theme
		var detached *ui.Signal[bool]
		var retiredProbe *ui.Signal[uint64]
		scopesMu.Lock()
		if sc := scopes[key]; sc != nil {
			hadRoot := sc.root != nil
			restore = sc.initialNative
			detached, sc.detached = sc.detached, nil
			sc.rootBinding = rootBinding{}
			clearScopeProbeState(sc)
			sc.rootGen++
			retireEmptyScopeLocked(sc)
			if hadRoot && sc.empty() {
				retiredProbe = sc.probe
			}
		}
		scopesMu.Unlock()
		bumpProbeSignal(retiredProbe)
		if restore != nil {
			c.SetTheme(restore)
		}
		c.SetTheme(nil)
		if detached != nil {
			detached.Set(true)
		}
		return
	}

	// Reinstalling TokensOf would make the root reader its own source.
	root, _ := norm.(*rootTokensReader)
	scopesMu.Lock()
	if root != nil && cyclesToWindowLocked(c, root) {
		scopesMu.Unlock()
		return
	}
	sc := getOrCreateScopeLocked(c)
	startGen := sc.rootGen
	probe := sc.probe
	scopesMu.Unlock()

	// Sampling can call host code, which may re-entrantly clear or supersede
	// this window's adoption or panic. Only commit or clean up when this scope
	// and generation are still current, and never touch c.SetTheme before commit.
	committed := false
	probed := false
	stale := func() bool {
		scopesMu.Lock()
		changed := scopes[key] != sc || sc.rootGen != startGen
		scopesMu.Unlock()
		return changed
	}
	defer func() {
		if !committed {
			scopesMu.Lock()
			stillCurrent := scopes[key] == sc && sc.rootGen == startGen
			if stillCurrent && !probed && sc.empty() {
				retireEmptyScopeLocked(sc)
			}
			scopesMu.Unlock()
			if stillCurrent && probed {
				scheduleProbeClear(c, sc, probeEpoch)
			}
		}
	}()

	initial, cycled := sampleInitialTokens(c, sc, norm, startGen)
	if stale() {
		return
	}
	if cycled {
		bumpCycleResetOnly(sc)
		return
	}
	probed = true
	if detectIndirectCycle(c, sc, probe, norm, startGen) || stale() {
		return
	}

	cp := *nativeOf(initial)
	rootNative := &cp
	captureInitial := windowTheme(c, c.Theme)

	scopesMu.Lock()
	if scopes[key] != sc || sc.rootGen != startGen || (root != nil && cyclesToWindowLocked(c, root)) {
		scopesMu.Unlock()
		return
	}
	committed = true
	sc.detached = nil
	clearScopeProbeState(sc)
	sc.lastSourceTok = weak.Make(initial)
	if !sc.hasInitial {
		sc.initialNative = captureInitial
		sc.hasInitial = true
	}
	sc.rootGen++
	gen := sc.rootGen
	sc.rootBinding = rootBinding{root: norm, matchPalette: matchPalette, rootNative: rootNative}
	scopesMu.Unlock()

	ui.OnCleanup(func() {
		var restore, adopted *ui.Theme
		var detached *ui.Signal[bool]
		var retiredProbe *ui.Signal[uint64]
		scopesMu.Lock()
		if sc.rootGen == gen {
			restore, adopted = sc.initialNative, sc.rootNative
			detached, sc.detached = sc.detached, nil
			sc.rootBinding = rootBinding{}
			clearScopeProbeState(sc)
			sc.rootGen++
			retireEmptyScopeLocked(sc)
			if sc.empty() {
				retiredProbe = sc.probe
			}
		}
		scopesMu.Unlock()
		bumpProbeSignal(retiredProbe)
		// Do not overwrite a host replacement or a successor's palette.
		if adopted != nil && ui.Untrack(c.Theme) == adopted {
			if restore != nil {
				c.SetTheme(restore)
			}
			c.SetTheme(nil)
		} else if detached != nil {
			detached.Set(true)
		}
	})
	c.SetTheme(rootNative)

	var seenProbe map[weak.Pointer[ui.Signal[uint64]]]uint64
	consumeSeen := func(sig *ui.Signal[uint64], epoch uint64) bool {
		return consumeProbeForSeen(&seenProbe, sig, epoch)
	}
	var readProbeSig weak.Pointer[ui.Signal[uint64]]
	var readProbeEpoch uint64
	readers.WatchSnapshot(func() *Tokens {
		scopesMu.Lock()
		src, active := sc.root, sc.rootGen == gen
		scopesMu.Unlock()
		if !active {
			seenProbe = nil
			readProbeSig, readProbeEpoch = weak.Pointer[ui.Signal[uint64]]{}, 0
			return nil
		}
		// Subscribe to c.Theme() so (1) static readers never trip StaticEffects
		// and (2) a successor AdoptTokens calling c.SetTheme wakes this watch
		// once to unlink the superseded source immediately.
		_ = c.Theme()
		tok, cycled, state := sampleWatchSource(sc, src, consumeSeen)
		scopesMu.Lock()
		stillActive := sc.rootGen == gen
		scopesMu.Unlock()
		if cycled || !stillActive {
			if !stillActive {
				seenProbe = nil
			}
			readProbeSig, readProbeEpoch = weak.Pointer[ui.Signal[uint64]]{}, 0
			return nil
		}
		readProbeSig, readProbeEpoch = resolveWatchProbe(sc, tok, state, consumeSeen)
		return tok
	}, func(tokens, prev *Tokens) {
		if tokens == nil {
			return
		}
		probeSig, probeEp := readProbeSig, readProbeEpoch
		readProbeSig, readProbeEpoch = weak.Pointer[ui.Signal[uint64]]{}, 0
		next := nativeOf(tokens)
		current := c.Theme()
		scopesMu.Lock()
		if sc.rootGen != gen {
			scopesMu.Unlock()
			return
		}
		if probeEp != 0 && prev != nil && tokens.EqualValues(*prev) {
			sc.lastSourceTok = weak.Make(tokens)
			sc.lastProbeTok = weak.Make(tokens)
			sc.lastProbeSig = probeSig
			sc.lastProbeEpoch = probeEp
			scopesMu.Unlock()
			return
		}
		sc.lastSourceTok = weak.Make(tokens)
		sc.lastProbeTok = weak.Pointer[Tokens]{}
		sc.lastProbeSig = weak.Pointer[ui.Signal[uint64]]{}
		sc.lastProbeEpoch = 0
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
	if enclosing, mounted := enclosingRegisteredReader(c); enclosing != nil && sameReader(norm, enclosing, mounted) {
		el := ui.Column()
		if build != nil {
			el.Children(build)
		}
		return el
	}

	var sc *windowScope
	var lastClone *ui.Theme
	el := ui.Themed(func() *ui.Theme {
		tok := norm.Get()
		native := nativeOf(tok)
		if lastClone != nil && *lastClone == *native {
			return lastClone
		}
		cp := *native
		next := &cp
		scopesMu.Lock()
		if sc == nil {
			sc = getOrCreateScopeLocked(c)
		}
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
		retireEmptyScopeLocked(sc)
		scopesMu.Unlock()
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
// the first frame after a raw theme change keeps the previous palette. The
// next frame applies native and semantic colors together. A nil (or typed-nil)
// local reader inherits the enclosing scope cleanly.
func WithReducedMotion(local ui.Reader[bool], build func()) ui.Element {
	if readers.IsNil(local) {
		return WithTokens(nil, build)
	}
	c := ui.Current()
	enclosing, pinned := enclosingRegisteredReader(c)
	if enclosing != nil || pinned == nil {
		if enclosing == nil {
			enclosing = TokensOf()
		}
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
	// Observe the raw theme outside the derived boundary. Post a single
	// snapshot so both palettes and layout metrics change in the same frame.
	initSnap := *pinned
	rawNative := ui.NewSignal(&initSnap).OwnedWrite()
	alive := true
	var pending *ui.Theme
	derived := ui.NewMemo(func() *Tokens {
		native := rawNative.Get()
		prefs := c.Preferences()
		t := TokensPtrForPreferences(native, prefs)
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
				if cur == nil {
					cur = rawNative.Peek()
				}
				if cur != nil && *pt == *cur {
					return
				}
				if pending != nil {
					*pending = *pt
					return
				}
				cp := *pt
				pending = &cp
				c.Post(func() {
					next := pending
					pending = nil
					if alive && *rawNative.Peek() != *next {
						rawNative.Set(next)
					}
				})
			})
		WithTokens(derived, build).Style(s.Background(s.Transparent), s.MinWidth(0))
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
			root = sc.rootReader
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
	if mounted != windowTheme(c, c.Theme) {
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
		return TokensPtrForPreferences(native, prefs)
	})
}

// Style captures the current scoped Tokens reader at mount time and returns a
// reactive s.Dynamic attribute. Prefer returning precompiled tok.Recipes.*
// bundles so MyGo interns each style once across all instances.
func Style(fn func(*Tokens) s.Attr) s.Attr {
	if fn == nil {
		return s.Attr{}
	}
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
	if fn == nil {
		return func() s.Color { return s.Color{} }
	}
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
