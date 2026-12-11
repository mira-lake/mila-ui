package markdown

import (
	"embed"
	"io/fs"
	"math"
	"reflect"
	"time"

	mygoi18n "github.com/egoist/mygo/i18n"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/clipboard"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

//go:embed fence_locales/*.json
var fenceLocaleFS embed.FS

var fenceCopyCatalog = mustFenceCopyCatalog()

func mustFenceCopyCatalog() *mygoi18n.Catalog {
	sub, err := fs.Sub(fenceLocaleFS, "fence_locales")
	if err != nil {
		panic(err)
	}
	cat, err := mygoi18n.NewLibraryCatalog(sub, "en", "mygo")
	if err != nil {
		panic(err)
	}
	return cat
}

var (
	probeOverlayStyle = s.Of(
		s.Position(s.Absolute),
		s.Insets(0),
		s.MinWidth(1),
		s.MinHeight(1),
	)
	disabledSentinelStyle = s.Of(
		s.Position(s.Absolute),
		s.Width(0),
		s.Height(0),
		s.Disabled(s.Pose(s.Transform{SkewX: 45, SkewY: 45})),
	)
)

func mountDisabledSentinel(host ui.Element) ui.Element {
	if !host.Valid() {
		return ui.Element{}
	}
	var sentinel ui.Element
	host.Children(func() {
		sentinel = ui.Box().
			Style(disabledSentinelStyle).
			PassThrough(true).
			IgnoreInput(true).
			AccessHidden(true).
			DimDisabled(false)
	})
	return sentinel
}

func sentinelDisabledNow(host, sentinel ui.Element) bool {
	if !host.Valid() || !sentinel.Valid() {
		return false
	}
	_, _, ok := sentinel.WindowToLocal(0, 0)
	return !ok
}

func sameThemePtr(a, b *ui.Theme) bool {
	if a == b {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	return *a == *b
}

func sameHostTheme(a, b *ui.Theme, winActive bool) bool {
	if a == b {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	if *a == *b {
		return true
	}
	if !winActive {
		ac, bc := *a, *b
		ac.Accent, bc.Accent = s.Color{}, s.Color{}
		return ac == bc
	}
	return false
}

type hostProbe struct {
	c             *ui.Context
	root          ui.Element
	baseTokens    ui.Reader[*theme.Tokens]
	winActive     ui.Reader[bool]
	overrideTheme *ui.Signal[*ui.Theme]
	disSig        *ui.Signal[bool]
	widthSig      *ui.Signal[float32]
	heightSig     *ui.Signal[float32]
	alive         bool

	// Single in-flight Post coalescing state.
	pending       bool
	pendingCancel bool
	pendingDis    bool
	pendingW      float32
	pendingH      float32
	pendingTheme  *ui.Theme

	postEnqueues int
}

func attachHostProbe(c *ui.Context, root ui.Element) *hostProbe {
	baseTokens := theme.TokensOf()
	var winActive ui.Reader[bool]
	var initOverride *ui.Theme
	if c != nil {
		winActive = c.WindowActive()
		if nt := ui.Untrack(c.Theme); nt != nil {
			baseTok := baseTokens.Peek()
			active := winActive == nil || winActive.Peek()
			if baseTok == nil || baseTok.Native == nil || !sameHostTheme(nt, baseTok.Native, active) {
				cp := *nt
				initOverride = &cp
			}
		}
	}
	p := &hostProbe{
		c:             c,
		root:          root,
		baseTokens:    baseTokens,
		winActive:     winActive,
		overrideTheme: ui.NewSignalFunc(initOverride, sameThemePtr),
		disSig:        ui.NewSignal(false),
		widthSig:      ui.NewSignal[float32](0),
		heightSig:     ui.NewSignal[float32](0),
		alive:         true,
	}
	ui.OnCleanup(func() {
		p.alive = false
		p.pending = false
		p.pendingCancel = true
		p.pendingTheme = nil
	})
	if !root.Valid() {
		return p
	}
	var box ui.Element
	root.Children(func() {
		box = ui.Box().
			Style(probeOverlayStyle).
			PassThrough(true).
			IgnoreInput(true).
			AccessHidden(true).
			DimDisabled(false)
	})
	if !box.Valid() {
		return p
	}
	box.Draw(func(painter *ui.Painter, _ ui.Rect) {
		rb := root.Bounds()
		p.sample(painter.Theme(), painter.Disabled(), rb.W, rb.H)
	})
	return p
}

func (p *hostProbe) sample(nt *ui.Theme, paintDisabled bool, w, h float32) {
	if p == nil || !p.alive {
		return
	}
	baseTok := p.baseTokens.Peek()
	active := p.winActive == nil || p.winActive.Peek()
	var desiredTheme *ui.Theme
	if nt != nil && (baseTok == nil || baseTok.Native == nil || !sameHostTheme(nt, baseTok.Native, active)) {
		cp := *nt
		desiredTheme = &cp
	}
	themeChanged := !sameHostTheme(desiredTheme, p.overrideTheme.Peek(), active)
	if !themeChanged {
		desiredTheme = p.overrideTheme.Peek()
	}
	disChanged := paintDisabled != p.disSig.Peek()
	widthChanged := w > 0 && math.Abs(float64(w-p.widthSig.Peek())) > 0.5
	if !widthChanged {
		w = p.widthSig.Peek()
	}
	heightChanged := h >= 0 && math.Abs(float64(h-p.heightSig.Peek())) > 0.5
	if !heightChanged {
		h = p.heightSig.Peek()
	}

	p.pendingDis = paintDisabled
	p.pendingW = w
	p.pendingH = h
	p.pendingTheme = desiredTheme

	if !themeChanged && !disChanged && !widthChanged && !heightChanged {
		// In-flight A -> B -> A reversal cancels the pending delivery without
		// enqueuing an additional Post callback.
		if p.pending {
			p.pendingCancel = true
		}
		return
	}
	p.pendingCancel = false
	if p.pending {
		// Keep a single in-flight Post callback; it reads the latest pending fields.
		return
	}
	p.pending = true
	p.postEnqueues++
	p.c.Post(func() {
		p.pending = false
		if !p.alive || p.pendingCancel {
			p.pendingCancel = false
			return
		}
		dis := p.pendingDis
		desired := p.pendingTheme
		pw := p.pendingW
		ph := p.pendingH
		if p.disSig.Peek() != dis {
			p.disSig.Set(dis)
		}
		if !sameThemePtr(p.overrideTheme.Peek(), desired) {
			p.overrideTheme.Set(desired)
		}
		if pw > 0 && math.Abs(float64(pw-p.widthSig.Peek())) > 0.5 {
			p.widthSig.Set(pw)
		}
		if ph >= 0 && math.Abs(float64(ph-p.heightSig.Peek())) > 0.5 {
			p.heightSig.Set(ph)
		}
	})
}

func (p *hostProbe) tokens(c *ui.Context) ui.Reader[*theme.Tokens] {
	return ui.NewMemo(func() *theme.Tokens {
		base := p.baseTokens.Get()
		if nt := p.overrideTheme.Get(); nt != nil {
			prefs := c.Preferences()
			tok := theme.TokensFor(nt)
			if prefs.HighContrast && !tok.HighContrast {
				cp := *nt
				hc := theme.NewAppearance(theme.AppearanceOptions{Mode: tok.Mode, HighContrast: true}).Theme
				cp.Border = hc.Border
				cp.Focus = hc.Focus
				tok = theme.TokensFor(&cp)
			}
			if prefs.ReduceTransparency {
				tok.ReduceTransparency = true
			}
			return &tok
		}
		return base
	})
}

func paintTokens(p *ui.Painter, tok *theme.Tokens, winActive bool) *theme.Tokens {
	pt := p.Theme()
	if pt == nil {
		if tok != nil {
			return tok
		}
		return theme.TokensPtrFor(nil)
	}
	if tok != nil && tok.Native != nil {
		if pt == tok.Native || *pt == *tok.Native {
			return tok
		}
		if !winActive &&
			pt.Dark == tok.Native.Dark &&
			pt.Background == tok.Native.Background &&
			pt.Surface == tok.Native.Surface &&
			pt.Text == tok.Native.Text &&
			pt.Border == tok.Native.Border &&
			pt.InactiveAccent == tok.Native.InactiveAccent {
			return tok
		}
	}
	return theme.TokensPtrFor(pt)
}

func resolvePaintColor(p *ui.Painter, col s.Color) s.Color {
	if p != nil && col.Themed() {
		if t := p.Theme(); t != nil {
			return t.Resolve(col)
		}
	}
	return col
}

func readElementDirection(c *ui.Context, el ui.Element) ui.Direction {
	dir := c.Direction()
	if el.Valid() {
		el.Children(func() {
			dir = ui.Untrack(c.Direction)
		})
	}
	return dir
}

func watchElementDirection(c *ui.Context, el ui.Element) ui.Reader[ui.Direction] {
	initDir := ui.Untrack(func() ui.Direction { return readElementDirection(c, el) })
	dirSig := ui.NewSignal(initDir).OwnedWrite()
	ui.Watch(func() ui.Direction {
		return readElementDirection(c, el)
	}, func(next, _ ui.Direction) {
		dirSig.Set(next)
	})
	return dirSig
}

func isStringSourceDynamic[S ui.StringValue](v S) bool {
	switch x := any(v).(type) {
	case func() string:
		return x != nil
	case *ui.Signal[string]:
		return x != nil
	case *ui.Memo[string]:
		return x != nil
	case *ui.Async[string]:
		return x != nil
	default:
		return false
	}
}

func readStringSource[S ui.StringValue](v S) func() string {
	switch x := any(v).(type) {
	case string:
		return func() string { return x }
	case func() string:
		if x == nil {
			return func() string { return "" }
		}
		return x
	case *ui.Signal[string]:
		if x == nil {
			return func() string { return "" }
		}
		return x.Get
	case *ui.Memo[string]:
		if x == nil {
			return func() string { return "" }
		}
		return x.Get
	case *ui.Async[string]:
		if x == nil {
			return func() string { return "" }
		}
		return x.Get
	default:
		str := reflect.ValueOf(v).String()
		return func() string { return str }
	}
}

func readOptString(static string, fn func() string) func() string {
	if fn != nil {
		return fn
	}
	return func() string { return static }
}

func readOptBool(static bool, fn func() bool) func() bool {
	if fn != nil {
		return fn
	}
	return func() bool { return static }
}

func readOptFloat32(static float32, fn func() float32) func() float32 {
	if fn != nil {
		return fn
	}
	return func() float32 { return static }
}

// clickGuard suppresses bogus clicks from sibling secondary/middle-button press
// capture, zero-frame ancestor disable, and press-to-release source or owner
// changes.
type clickGuard struct {
	b               ui.Element
	isDisabled      func() bool
	captureToken    func() any
	secondaryStolen bool
	sawPrimaryDown  bool
	pressToken      any
	hasPressToken   bool
}

func newClickGuard(b ui.Element, isDisabled func() bool, captureToken func() any) *clickGuard {
	g := &clickGuard{
		b:            b,
		isDisabled:   isDisabled,
		captureToken: captureToken,
	}
	if !b.Valid() {
		return g
	}
	b.ObserveInput(func(ev ui.InputEvent) {
		switch ev.Kind {
		case ui.InputPointerDown:
			if ev.Button == 0 {
				if g.isDisabled != nil && g.isDisabled() {
					g.secondaryStolen = true
					g.sawPrimaryDown = false
					g.hasPressToken = false
					return
				}
				g.secondaryStolen = false
				g.sawPrimaryDown = true
				if g.captureToken != nil {
					g.pressToken = g.captureToken()
					g.hasPressToken = true
				}
			} else {
				g.secondaryStolen = true
				g.sawPrimaryDown = false
				g.hasPressToken = false
			}
		case ui.InputPointerUp:
			if ev.Canceled {
				g.secondaryStolen = false
				g.sawPrimaryDown = false
				g.hasPressToken = false
				return
			}
			if ev.Button == 0 && !g.sawPrimaryDown {
				g.secondaryStolen = true
				g.hasPressToken = false
			}
		case ui.InputKeyDown:
			if ev.Key == ui.KeyEnter || ev.Key == ui.KeySpace {
				g.sawPrimaryDown = false
				if g.isDisabled != nil && g.isDisabled() {
					g.secondaryStolen = true
					g.hasPressToken = false
					return
				}
				g.secondaryStolen = false
				if g.captureToken != nil {
					g.pressToken = g.captureToken()
					g.hasPressToken = true
				}
			}
		}
	})
	return g
}

func (g *clickGuard) install(action func()) {
	if g == nil || !g.b.Valid() || action == nil {
		return
	}
	g.b.OnClick(func() {
		stolen := g.secondaryStolen
		tokenOK := !g.hasPressToken || g.captureToken == nil || g.pressToken == g.captureToken()
		g.secondaryStolen = false
		g.sawPrimaryDown = false
		g.hasPressToken = false
		g.pressToken = nil
		if stolen || !tokenOK {
			return
		}
		if g.isDisabled != nil && g.isDisabled() {
			return
		}
		action()
	})
}

func attachClickGuard(b ui.Element, isDisabled func() bool, captureToken func() any, action func()) {
	if !b.Valid() || action == nil {
		return
	}
	newClickGuard(b, isDisabled, captureToken).install(action)
}

type copySourceKey struct {
	ownerGen uint64
	source   string
}

func buildSourceCopyTool(
	c *ui.Context,
	st *State,
	source ui.Reader[copySourceKey],
	text func() string,
	isDisabled func() bool,
	isInactiveNow func() bool,
	hostInactive ui.Reader[bool],
	captureToken func() any,
	reduced ui.Reader[bool],
) (ui.Element, ui.Reader[clipboard.Status]) {
	var b ui.Element
	pendingHost := ui.Box().Style(s.Shrink(0)).DimDisabled(false)
	bStyle := button.Style{
		Variant:          button.Quiet,
		Size:             button.Compact,
		IconOnly:         true,
		ReduceMotionFunc: reduced.Get,
	}
	pendingHost.Children(func() {
		b = button.StyleButton(ui.ButtonBase(), bStyle).KeepFocus()
	})

	const feedbackDuration = 2 * time.Second
	status := ui.NewSignal(clipboard.Idle).OwnedWrite()
	var (
		attempt             uint64
		unmounted           bool
		restoreFocusPending bool
		cancelTimer         func()
	)

	cancelPendingTimer := func() {
		if cancelTimer != nil {
			cancelTimer()
			cancelTimer = nil
		}
	}

	retire := func() {
		attempt++
		restoreFocusPending = false
		cancelPendingTimer()
		if status.Peek() != clipboard.Idle {
			status.Set(clipboard.Idle)
		}
	}

	if source != nil {
		initialized := false
		ui.Watch(source.Get, func(_, _ copySourceKey) {
			if initialized {
				retire()
			}
			initialized = true
		})
	}
	if hostInactive != nil {
		ui.Watch(hostInactive.Get, func(inactive, _ bool) {
			if inactive {
				retire()
			}
		})
	}

	unregister := st.registerCopyRetire(retire)
	ui.OnCleanup(func() {
		unmounted = true
		unregister()
		attempt++
		cancelPendingTimer()
	})

	effectiveDisabled := func() bool {
		if status.Peek() == clipboard.Pending {
			return true
		}
		if isDisabled != nil && isDisabled() {
			return true
		}
		return isInactiveNow != nil && isInactiveNow()
	}

	start := func() {
		if unmounted || effectiveDisabled() {
			return
		}
		cancelPendingTimer()
		restoreFocusPending = ui.Untrack(b.Focused)
		attempt++
		myAttempt := attempt
		val := ""
		if text != nil {
			val = text()
		}
		status.Set(clipboard.Pending)
		c.WriteClipboardThen(val, func(err error) {
			if unmounted || myAttempt != attempt {
				return
			}
			if isInactiveNow != nil && isInactiveNow() {
				retire()
				return
			}
			next := clipboard.Succeeded
			if err != nil {
				next = clipboard.Failed
			}
			status.Set(next)
			cancelTimer = c.After(feedbackDuration, func() {
				if !unmounted && myAttempt == attempt {
					cancelTimer = nil
					status.Set(clipboard.Idle)
				}
			})
		})
	}

	attachClickGuard(b, effectiveDisabled, captureToken, start)
	b.Busy(func() bool { return status.Get() == clipboard.Pending })
	pendingHost.Disabled(func() bool { return status.Get() == clipboard.Pending })
	ui.Watch(status.Get, func(next, prev clipboard.Status) {
		if prev == clipboard.Pending && next != clipboard.Pending && restoreFocusPending {
			restoreFocusPending = false
			if !unmounted && !ui.Untrack(b.Focused) && !ui.Untrack(c.Root().FocusWithin) && !effectiveDisabled() {
				b.Focus()
			}
		}
	})

	label := ui.NewMemo(func() string {
		key := "markdownCopySource"
		switch status.Get() {
		case clipboard.Succeeded:
			key = "markdownCopiedSource"
		case clipboard.Failed:
			key = "copyFailed"
		}
		return i18n.TextFor(i18n.ResolveLocaleIn(c), key, nil)
	})
	glyph := ui.NewMemo(func() *ui.SVG {
		switch status.Get() {
		case clipboard.Succeeded:
			return icons.Check()
		case clipboard.Failed:
			return icons.TriangleAlert()
		default:
			return icons.Copy()
		}
	})
	b.Label(label).Tooltip(label)
	button.RenderContent(b, label, button.Options{
		Style:    bStyle,
		IconFunc: glyph.Get,
	})
	return b, status
}

func fenceCopyText(c *ui.Context, key string) string {
	loc := c.Locale()
	if loc == "" {
		loc = mygoi18n.Locale()
	}
	return fenceCopyCatalog.Format(loc, key, nil)
}

func buildFenceCopyButton(
	c *ui.Context,
	st *State,
	code func() string,
	open func() bool,
	tokens ui.Reader[*theme.Tokens],
	isDisabled func() bool,
	isInactiveNow func() bool,
	hostInactive ui.Reader[bool],
	captureToken func() any,
	reduced ui.Reader[bool],
) ui.Element {
	const feedbackDuration = 2 * time.Second
	status := ui.NewSignal(clipboard.Idle).OwnedWrite()
	var (
		attempt             uint64
		unmounted           bool
		restoreFocusPending bool
		cancelTimer         func()
	)
	cancelPendingTimer := func() {
		if cancelTimer != nil {
			cancelTimer()
			cancelTimer = nil
		}
	}
	retire := func() {
		attempt++
		restoreFocusPending = false
		cancelPendingTimer()
		if status.Peek() != clipboard.Idle {
			status.Set(clipboard.Idle)
		}
	}

	unregister := st.registerCopyRetire(retire)
	ui.OnCleanup(func() {
		unmounted = true
		unregister()
		attempt++
		cancelPendingTimer()
	})

	// Retire receipt if the code content itself changes after being copied.
	initialized := false
	ui.Watch(code, func(_, _ string) {
		if initialized {
			retire()
		}
		initialized = true
	})

	// Immediately cancel active receipt timers and pending async feedback when
	// the host becomes disabled, hidden, or out of view.
	if hostInactive != nil {
		ui.Watch(hostInactive.Get, func(inactive, _ bool) {
			if inactive {
				retire()
			}
		})
	}
	if reduced != nil {
		ui.Watch(reduced.Get, func(next, prev bool) {
			if next && !prev {
				retire()
			}
		})
	}

	var btn ui.Element
	host := ui.Box().Style(s.Shrink(0)).DimDisabled(false)
	host.Disabled(func() bool {
		return open() || status.Get() == clipboard.Pending
	})
	bStyle := button.Style{
		Variant:          button.Quiet,
		Size:             button.Compact,
		ReduceMotionFunc: reduced.Get,
	}
	host.Children(func() {
		btn = button.StyleFace(ui.ButtonBase(), bStyle).
			Style(
				s.Direction(s.Horizontal),
				s.Align(s.Center),
				s.Padding(3, 7),
				s.Radius(5),
				s.Gap(4),
				s.Dynamic(func() s.Attr {
					tok := tokens.Get()
					return s.Of(
						s.TextColor(tok.Text.Muted),
						s.FontSize(tok.Typography.Caption),
					)
				}),
			).
			KeepFocus()
	})

	effectiveDisabled := func() bool {
		if ui.Untrack(open) || status.Peek() == clipboard.Pending {
			return true
		}
		if isDisabled != nil && isDisabled() {
			return true
		}
		return isInactiveNow != nil && isInactiveNow()
	}

	start := func() {
		if unmounted || effectiveDisabled() {
			return
		}
		cancelPendingTimer()
		restoreFocusPending = ui.Untrack(btn.Focused)
		attempt++
		myAttempt := attempt
		val := ui.Untrack(code)
		status.Set(clipboard.Pending)
		c.WriteClipboardThen(val, func(err error) {
			if unmounted || myAttempt != attempt {
				return
			}
			if isInactiveNow != nil && isInactiveNow() {
				retire()
				return
			}
			next := clipboard.Succeeded
			if err != nil {
				next = clipboard.Failed
			}
			status.Set(next)
			cancelTimer = c.After(feedbackDuration, func() {
				if !unmounted && myAttempt == attempt {
					cancelTimer = nil
					status.Set(clipboard.Idle)
				}
			})
		})
	}

	attachClickGuard(btn, effectiveDisabled, captureToken, start)
	btn.Busy(func() bool { return status.Get() == clipboard.Pending })
	btn.Label(func() string {
		return fenceCopyText(c, "copyCode")
	})

	ui.Watch(status.Get, func(next, prev clipboard.Status) {
		if prev == clipboard.Pending && next != clipboard.Pending && restoreFocusPending {
			restoreFocusPending = false
			if !unmounted && !ui.Untrack(btn.Focused) && !ui.Untrack(c.Root().FocusWithin) && !effectiveDisabled() {
				btn.Focus()
			}
		}
	})

	btn.Children(func() {
		glyph := ui.NewMemo(func() *ui.SVG {
			switch status.Get() {
			case clipboard.Succeeded:
				return icons.Check()
			case clipboard.Failed:
				return icons.TriangleAlert()
			default:
				return icons.Copy()
			}
		})
		ui.DynamicOn(glyph.Get, func(svg *ui.SVG) {
			ui.Icon(svg).Style(s.Width(13), s.Height(13), s.NoShrink(true)).AccessHidden(true)
		})
		ui.Text(func() string {
			switch status.Get() {
			case clipboard.Succeeded:
				return fenceCopyText(c, "copied")
			case clipboard.Failed:
				return fenceCopyText(c, "copyFailed")
			default:
				return fenceCopyText(c, "copy")
			}
		}).Unselectable()
	})
	return btn
}
