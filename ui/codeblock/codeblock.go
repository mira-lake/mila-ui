package codeblock

import (
	"math"
	"reflect"
	"slices"
	"strconv"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uikernel/codeblockcore"
	"github.com/mira-lake/mila-ui/internal/uishared/choiceinput"
	"github.com/mira-lake/mila-ui/internal/uishared/clipboard"
	"github.com/mira-lake/mila-ui/internal/uishared/codechrome"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// CodeLineRange emphasizes logical lines, numbered from one, inclusively.
// Invalid ranges are ignored. Emphasis is display metadata, not source text.
type CodeLineRange struct{ First, Last int }

// Options configures a read-only code display. Copy is an explicit opt-in
// original-source action; Actions is a build-scoped host toolbar slot.
// Language is declared by the host; unknown names render as plain text.
// Style and ColorMode scope one block independently of its enclosing window;
// Theme optionally overrides the native code palette and its chrome roles.
// Compact shows a short header with the title, an optional leading disclosure,
// and soft wrap. Controls adds native find and line numbers in both layouts.
// Short compact snapshots use a content-sized viewport.
// Embedded adapts the block for placement inside an enclosing card: it softens
// the outer border, scales the header below the host row, and sizes short
// snapshots to their content while keeping standard button roles intact.
//
// Optional *Func fields reactively override their static counterparts when
// non-nil. When StateFunc returns nil, an independent local State is allocated
// instead of falling back to the static state parameter.
type Options struct {
	StateFunc func() *State

	Title, Language, Label      string
	TitleFunc                   func() string
	LanguageFunc                func() string
	LabelFunc                   func() string
	Copy, Collapsible, Controls bool
	CopyFunc                    func() bool
	CollapsibleFunc             func() bool
	ControlsFunc                func() bool
	HideHeader, Compact         bool
	HideHeaderFunc              func() bool
	CompactFunc                 func() bool
	Embedded                    bool
	EmbeddedFunc                func() bool
	// FollowOutput follows incoming snapshots while the reader is at the end.
	// Scrolling back or selecting text pauses following. The header then
	// offers a jump to the latest output.
	FollowOutput      bool
	FollowOutputFunc  func() bool
	ReduceMotion      bool
	ReduceMotionFunc  func() bool
	Disabled          bool
	DisabledFunc      func() bool
	Height, MaxHeight float32
	HeightFunc        func() float32
	MaxHeightFunc     func() float32
	Style             CodeStyle
	StyleFunc         func() CodeStyle
	ColorMode         CodeColorMode
	ColorModeFunc     func() CodeColorMode
	Theme             *editor.Theme
	ThemeFunc         func() *editor.Theme
	Highlights        []CodeLineRange
	HighlightsFunc    func() []CodeLineRange
	Actions           func()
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

type hostProbe struct {
	c             *ui.Context
	root          ui.Element
	baseTokens    ui.Reader[*theme.Tokens]
	overrideTheme *ui.Signal[*ui.Theme]
	disSig        *ui.Signal[bool]
	widthSig      *ui.Signal[float32]
	alive         bool

	pending      bool
	postGen      uint64
	pendingDis   bool
	pendingW     float32
	pendingTheme *ui.Theme
}

func attachHostProbe(c *ui.Context, root ui.Element) *hostProbe {
	p := &hostProbe{
		c:             c,
		root:          root,
		baseTokens:    theme.TokensOf(),
		overrideTheme: ui.NewSignalFunc[*ui.Theme](nil, sameThemePtr),
		disSig:        ui.NewSignal(false),
		widthSig:      ui.NewSignal[float32](0),
		alive:         true,
	}
	ui.OnCleanup(func() {
		p.alive = false
		p.pending = false
		p.postGen++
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
		p.sample(painter.Theme(), painter.Disabled(), root.Bounds().W)
	})
	return p
}

func (p *hostProbe) sample(nt *ui.Theme, paintDisabled bool, w float32) {
	if p == nil || !p.alive {
		return
	}
	baseTok := p.baseTokens.Peek()
	var desiredTheme *ui.Theme
	if nt != nil && (baseTok == nil || baseTok.Native == nil || *nt != *baseTok.Native) {
		cp := *nt
		desiredTheme = &cp
	}
	themeChanged := !sameThemePtr(desiredTheme, p.overrideTheme.Peek())
	disChanged := paintDisabled != p.disSig.Peek()
	widthChanged := w > 0 && math.Abs(float64(w-p.widthSig.Peek())) > 0.5
	if !widthChanged {
		w = p.widthSig.Peek()
	}

	if !themeChanged && !disChanged && !widthChanged {
		if p.pending {
			p.pending = false
			p.postGen++
		}
		return
	}
	if p.pending && p.pendingDis == paintDisabled && p.pendingW == w && sameThemePtr(p.pendingTheme, desiredTheme) {
		return
	}
	p.postGen++
	gen := p.postGen
	p.pending = true
	p.pendingDis = paintDisabled
	p.pendingW = w
	p.pendingTheme = desiredTheme
	p.c.Post(func() {
		if !p.alive || gen != p.postGen {
			return
		}
		p.pending = false
		if p.disSig.Peek() != paintDisabled {
			p.disSig.Set(paintDisabled)
		}
		if !sameThemePtr(p.overrideTheme.Peek(), desiredTheme) {
			p.overrideTheme.Set(desiredTheme)
		}
		if w > 0 && math.Abs(float64(w-p.widthSig.Peek())) > 0.5 {
			p.widthSig.Set(w)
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
// capture, zero-frame ancestor disable, and owner-generation changes.
type clickGuard struct {
	b               ui.Element
	isDisabled      func() bool
	currentGen      func() uint64
	secondaryStolen bool
	pressGen        uint64
	hasPressGen     bool
}

func newClickGuard(b ui.Element, isDisabled func() bool, currentGen func() uint64) *clickGuard {
	g := &clickGuard{
		b:          b,
		isDisabled: isDisabled,
		currentGen: currentGen,
	}
	if !b.Valid() {
		return g
	}
	b.ObserveInput(func(ev ui.InputEvent) {
		switch ev.Kind {
		case ui.InputPointerDown:
			if ev.Button == 0 {
				g.secondaryStolen = false
				if g.currentGen != nil {
					g.pressGen = g.currentGen()
					g.hasPressGen = true
				}
			} else {
				g.secondaryStolen = true
				g.hasPressGen = false
			}
		case ui.InputPointerUp:
			if ev.Canceled {
				g.secondaryStolen = false
				g.hasPressGen = false
			}
		case ui.InputKeyDown:
			if ev.Key == ui.KeyEnter || ev.Key == ui.KeySpace {
				g.secondaryStolen = false
				if g.currentGen != nil {
					g.pressGen = g.currentGen()
					g.hasPressGen = true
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
		genOK := !g.hasPressGen || g.currentGen == nil || g.pressGen == g.currentGen()
		g.secondaryStolen = false
		g.hasPressGen = false
		if stolen || !genOK {
			return
		}
		if g.isDisabled != nil && g.isDisabled() {
			return
		}
		action()
	})
}

func attachClickGuard(b ui.Element, isDisabled func() bool, currentGen func() uint64, action func()) {
	if !b.Valid() || action == nil {
		return
	}
	newClickGuard(b, isDisabled, currentGen).install(action)
}

func buildCodeBlockCopyTool(
	c *ui.Context,
	source ui.Reader[copySourceKey],
	text func() string,
	isDisabled func() bool,
	currentGen func() uint64,
	reduced ui.Reader[bool],
	suffix string,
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

	ui.OnCleanup(func() {
		unmounted = true
		attempt++
		cancelPendingTimer()
	})

	start := func() {
		if unmounted || status.Peek() == clipboard.Pending {
			return
		}
		if isDisabled != nil && isDisabled() {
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

	attachClickGuard(b, isDisabled, currentGen, start)
	b.Busy(func() bool { return status.Get() == clipboard.Pending })
	pendingHost.Disabled(func() bool { return status.Get() == clipboard.Pending })
	ui.Watch(status.Get, func(next, prev clipboard.Status) {
		if prev == clipboard.Pending && next != clipboard.Pending && restoreFocusPending {
			restoreFocusPending = false
			if !unmounted && (isDisabled == nil || !isDisabled()) {
				b.Focus()
			}
		}
	})

	label := ui.NewMemo(func() string {
		key := "codeBlockCopy"
		switch status.Get() {
		case clipboard.Succeeded:
			key = "codeBlockCopied"
		case clipboard.Failed:
			key = "copyFailed"
		}
		return i18n.TextFor(i18n.ResolveLocaleIn(c), key, nil) + suffix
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

type blockOwnerSlot struct {
	st  *State
	gen uint64
}

type resolvedBlockAppearance struct {
	app        *theme.Appearance
	syntax     *editor.Theme
	tok        theme.Tokens
	parentTok  *theme.Tokens
	style      CodeStyle
	colorMode  CodeColorMode
	custom     *editor.Theme
	hasCustom  bool
	nativeSnap ui.Theme
}

// CodeBlock displays exact source through a retained, native read-only editor.
// Height is the body viewport; when zero it estimates short logical content up
// to MaxHeight (320 by default). Wrapped extra rows scroll within that viewport.
func CodeBlock[S ui.StringValue](state *State, source S, o Options) ui.Element {
	c := ui.Current()
	readSource := readStringSource(source)

	readTitle := readOptString(o.Title, o.TitleFunc)
	readLanguage := readOptString(o.Language, o.LanguageFunc)
	readLabel := readOptString(o.Label, o.LabelFunc)
	readCopy := readOptBool(o.Copy, o.CopyFunc)
	readCollapsible := readOptBool(o.Collapsible, o.CollapsibleFunc)
	readControls := readOptBool(o.Controls, o.ControlsFunc)
	readHideHeader := readOptBool(o.HideHeader, o.HideHeaderFunc)
	readCompact := readOptBool(o.Compact, o.CompactFunc)
	readEmbedded := readOptBool(o.Embedded, o.EmbeddedFunc)
	readFollowOutput := readOptBool(o.FollowOutput, o.FollowOutputFunc)
	readOwnReduce := readOptBool(o.ReduceMotion, o.ReduceMotionFunc)
	readOwnDis := readOptBool(o.Disabled, o.DisabledFunc)
	readHeight := readOptFloat32(o.Height, o.HeightFunc)
	readMaxHeight := readOptFloat32(o.MaxHeight, o.MaxHeightFunc)
	readStyle := func() CodeStyle {
		if o.StyleFunc != nil {
			return o.StyleFunc()
		}
		return o.Style
	}
	readColorMode := func() CodeColorMode {
		if o.ColorModeFunc != nil {
			return o.ColorModeFunc()
		}
		return o.ColorMode
	}
	readTheme := func() *editor.Theme {
		if o.ThemeFunc != nil {
			return o.ThemeFunc()
		}
		return o.Theme
	}
	readHighlights := func() []CodeLineRange {
		if o.HighlightsFunc != nil {
			return slices.Clone(o.HighlightsFunc())
		}
		return slices.Clone(o.Highlights)
	}

	// Keep outer root free of internal Disabled(...) so caller-chained .Disabled(true)
	// is never overwritten; internal o.Disabled/o.DisabledFunc lives on inner.
	root := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0))
	hoverHub := overlay.NewHoverHub()
	root.OnHover(hoverHub.Dispatch)
	sentinel := mountDisabledSentinel(root)
	probe := attachHostProbe(c, root)
	parentTokens := probe.tokens(c)

	isDisabledNow := func() bool {
		return ui.Untrack(readOwnDis) || sentinelDisabledNow(root, sentinel)
	}
	effectiveDisabled := ui.NewMemo(func() bool {
		return readOwnDis() || probe.disSig.Get()
	})
	reducedReader := motion.Reduced(readOwnReduce)
	reducedMotion := ui.NewMemo(func() bool {
		return reducedReader.Get()
	})

	mountForState := func(st *State, ownerGen uint64) {
		mountBlockBody(blockBodyDeps{
			c:                 c,
			root:              root,
			hoverHub:          hoverHub,
			st:                st,
			ownerGen:          ownerGen,
			probe:             probe,
			parentTokens:      parentTokens,
			effectiveDisabled: effectiveDisabled,
			reducedMotion:     reducedMotion,
			isDisabledNow:     isDisabledNow,
			readSource:        readSource,
			readTitle:         readTitle,
			readLanguage:      readLanguage,
			readLabel:         readLabel,
			readCopy:          readCopy,
			readCollapsible:   readCollapsible,
			readControls:      readControls,
			readHideHeader:    readHideHeader,
			readCompact:       readCompact,
			readEmbedded:      readEmbedded,
			readFollowOutput:  readFollowOutput,
			readOwnDis:        readOwnDis,
			readHeight:        readHeight,
			readMaxHeight:     readMaxHeight,
			readStyle:         readStyle,
			readColorMode:     readColorMode,
			readTheme:         readTheme,
			readHighlights:    readHighlights,
			actions:           o.Actions,
		})
	}

	if o.StateFunc != nil {
		var (
			curSlot     blockOwnerSlot
			hasSlot     bool
			wasNilState bool
		)
		ownerMemo := ui.NewMemo(func() blockOwnerSlot {
			next := o.StateFunc()
			if next == nil {
				if !hasSlot || !wasNilState {
					curSlot = blockOwnerSlot{st: &State{}, gen: curSlot.gen + 1}
					hasSlot = true
					wasNilState = true
				}
				return curSlot
			}
			wasNilState = false
			if !hasSlot || curSlot.st != next {
				curSlot = blockOwnerSlot{st: next, gen: curSlot.gen + 1}
				hasSlot = true
			}
			return curSlot
		})
		ownerList := ui.NewMemoFunc(func() []blockOwnerSlot {
			return []blockOwnerSlot{ownerMemo.Get()}
		}, slices.Equal)
		root.Children(func() {
			ui.For(ownerList, func(slot blockOwnerSlot) uint64 { return slot.gen }, func(slot blockOwnerSlot) {
				mountForState(slot.st, slot.gen)
			})
		})
	} else {
		st := state
		if st == nil {
			st = &State{}
		}
		root.Children(func() {
			mountForState(st, 1)
		})
	}

	return root
}

type blockBodyDeps struct {
	c                 *ui.Context
	root              ui.Element
	hoverHub          *overlay.HoverHub
	st                *State
	ownerGen          uint64
	probe             *hostProbe
	parentTokens      ui.Reader[*theme.Tokens]
	effectiveDisabled *ui.Memo[bool]
	reducedMotion     *ui.Memo[bool]
	isDisabledNow     func() bool

	readSource       func() string
	readTitle        func() string
	readLanguage     func() string
	readLabel        func() string
	readCopy         func() bool
	readCollapsible  func() bool
	readControls     func() bool
	readHideHeader   func() bool
	readCompact      func() bool
	readEmbedded     func() bool
	readFollowOutput func() bool
	readOwnDis       func() bool
	readHeight       func() float32
	readMaxHeight    func() float32
	readStyle        func() CodeStyle
	readColorMode    func() CodeColorMode
	readTheme        func() *editor.Theme
	readHighlights   func() []CodeLineRange
	actions          func()
}

type blockSourceSnap struct {
	source    string
	followOpt bool
}

type blockEditorSyncSnap struct {
	app         resolvedBlockAppearance
	language    string
	label       string
	title       string
	locale      string
	wrap        bool
	lineNumbers bool
	focused     bool
	sourceRev   uint64
}

type blockHighlightSyncSnap struct {
	app         resolvedBlockAppearance
	highlights  []CodeLineRange
	lineNumbers bool
	collapsed   bool
	reduced     bool
	disabled    bool
	winHidden   bool
	winActive   bool
	inView      bool
	focused     bool
	language    string
	sourceRev   uint64
	locateRev   uint64
}

type blockHeaderMeta struct {
	hideHeader  bool
	compact     bool
	embedded    bool
	collapsible bool
	controls    bool
	copyOn      bool
}

func mountBlockBody(d blockBodyDeps) {
	c := d.c
	st := d.st
	alive := true

	// Seed initial source and view configuration synchronously before creating
	// sourceSig or mounting editor.View so first-frame layout, selection, and
	// RenderFindBar are ready with zero owned signal writes.
	initSource := ui.Untrack(d.readSource)
	initFollowOpt := ui.Untrack(d.readFollowOutput)
	initChanged := !st.ready || initSource != st.source
	initFollow := initFollowOpt && initChanged && st.atEnd() && !st.hasSelection()
	initPrefix := ""
	if initFollowOpt && initChanged {
		initPrefix = codeblockcore.RestoredPrefix(st.source, initSource)
	}
	if initChanged {
		st.setSource(initSource, len(initPrefix), false)
	} else if !st.ready {
		st.setSource("", 0, false)
	}

	winHidden := c.WindowHidden()
	winActive := c.WindowActive()
	wrapSig := st.wrapSignal()
	lineNumbersSig := st.lineNumbersSignal()
	collapsedSig := st.collapsedSignal()
	sourceSig := st.sourceSignal()
	locateSig := st.locateSignal()
	wrappedBottomSig := ui.NewSignal[float64](0)
	var cancelPulseTimer func()
	var pulseLoop *ui.FrameLoop
	stopPulse := func() {
		if cancelPulseTimer != nil {
			cancelPulseTimer()
			cancelPulseTimer = nil
		}
		if pulseLoop != nil {
			pulseLoop.Stop()
			pulseLoop = nil
		}
	}
	ui.OnCleanup(func() {
		alive = false
		stopPulse()
	})
	initAtEnd := initFollow || st.atEnd()
	atEndSig := ui.NewSignal(initAtEnd)

	appMemo := ui.NewMemoFunc(func() resolvedBlockAppearance {
		parentTok := d.parentTokens.Get()
		style := d.readStyle()
		mode := d.readColorMode()
		custom := d.readTheme()
		app, syntax := st.appearance.ResolveFor(parentTok, style, mode, custom)
		localTok := app.Tokens()
		effStyle := ResolveStyleFor(style, localTok.Preset)
		if custom != nil || effStyle != CodeStyleMila {
			localTok.Text.Muted = app.Theme.TextMuted
		}
		appCopy := app
		var nativeSnap ui.Theme
		if app.Theme != nil {
			nativeSnap = *app.Theme
		}
		return resolvedBlockAppearance{
			app:        &appCopy,
			syntax:     syntax,
			tok:        localTok,
			parentTok:  parentTok,
			style:      effStyle,
			colorMode:  mode,
			custom:     custom,
			hasCustom:  custom != nil,
			nativeSnap: nativeSnap,
		}
	}, nil)

	appSourceMemo := ui.NewMemo(func() *theme.Appearance {
		return appMemo.Get().app
	})

	// Keep State's hostWidth synced with root's observed width for OverlayFindBar.
	ui.Watch(d.probe.widthSig.Get, func(w, _ float32) {
		if alive && w > 0 {
			st.setHostWidth(w)
		}
	})

	focusedMemo := ui.NewMemo(func() bool {
		return d.root.FocusWithin()
	})
	hoveredMemo := ui.NewMemo(func() bool {
		return d.hoverHub.Hovered().Get()
	})
	collapsedMemo := ui.NewMemo(func() bool {
		return d.readCollapsible() && collapsedSig.Get()
	})
	quietToolbarMemo := ui.NewMemo(func() bool {
		return d.readEmbedded() && !hoveredMemo.Get() && !focusedMemo.Get()
	})
	showLatestMemo := ui.NewMemo(func() bool {
		return d.readFollowOutput() && !atEndSig.Get()
	})

	// Apply initial editor options before mounting editor.View so first layout
	// uses the resolved font, syntax theme, wrap, line numbers, and language.
	applyEditorOptions := func(snap blockEditorSyncSnap, refresh bool) {
		tok := snap.app.tok
		st.view.Font = editor.Font{Family: tok.Typography.MonoFont, Size: tok.Typography.Label}
		if st.language != snap.language {
			st.language = snap.language
			st.view.Buffer.SetLanguage(editor.LanguageNamed(snap.language))
		}
		st.view.ReadOnly = true
		st.view.SoftWrap = snap.wrap
		if snap.lineNumbers {
			st.view.LineNumbers = editor.LineNumbersOn
		} else {
			st.view.LineNumbers = editor.LineNumbersOff
		}
		var labelFallback string
		if snap.label == "" && snap.title == "" {
			labelFallback = i18n.TextFor(snap.locale, "codeBlockContent", nil)
		}
		st.view.Label = codeblockcore.AccessibleLabel(snap.label, snap.title, labelFallback)
		st.view.Placeholder = i18n.TextFor(snap.locale, "codeBlockEmpty", nil)
		st.view.Theme = resolveEffectiveSyntax(st, snap.app, snap.language, snap.focused)
		st.setResolvedTheme(snap.app.app.Theme)
		if refresh {
			st.view.Refresh()
		}
	}

	initEditorSnap := ui.Untrack(func() blockEditorSyncSnap {
		return blockEditorSyncSnap{
			app:         appMemo.Get(),
			language:    d.readLanguage(),
			label:       d.readLabel(),
			title:       d.readTitle(),
			locale:      i18n.ResolveLocaleIn(c),
			wrap:        wrapSig.Peek(),
			lineNumbers: lineNumbersSig.Peek(),
			focused:     false,
			sourceRev:   st.revision,
		}
	})
	applyEditorOptions(initEditorSnap, false)

	var (
		viewEl       ui.Element
		panels       *codechrome.PanelParts
		curFindBtn   ui.Element
		curFindGuard *clickGuard
		paintState   highlightPaintState
		seenInView   bool
		inViewSig    = ui.NewSignal(true)
	)
	toggleFind := func() {
		if !alive || st.collapsed || d.isDisabledNow() {
			return
		}
		if f := st.activeFind; f != nil {
			f.Close()
			return
		}
		if g := st.activeGoToLine; g != nil {
			g.Close()
		}
		st.view.Run(editor.Find)
	}
	bindPanelsToFind := func() {
		if !alive || panels == nil {
			return
		}
		if ui.Untrack(d.readControls) && !ui.Untrack(d.readHideHeader) && curFindBtn.Valid() {
			panels.Bind(&st.view, curFindBtn, ui.Element{}, ui.Element{})
			// Re-install our guarded OnClick after panels.Bind so Find goes
			// through the same primary-press capture and zero-frame ancestor
			// disabled guard as the rest of the toolbar.
			if curFindGuard != nil {
				curFindGuard.install(toggleFind)
			}
			return
		}
		panels.Bind(&st.view, ui.Element{}, ui.Element{}, ui.Element{})
	}

	var syncHighlights func(snap blockHighlightSyncSnap, refresh bool)

	scoped := theme.WithAppearance(appSourceMemo, func() {
		inner := ui.Column().
			Disabled(d.readOwnDis).
			Style(
				s.Width(s.Fill),
				s.MinWidth(0),
				s.Overflow(s.Clip),
				s.Dynamic(func() s.Attr {
					app := appMemo.Get()
					tok := app.tok
					compact := d.readCompact()
					embedded := d.readEmbedded()
					border := tok.Border.Base
					radius := tok.Radius.Card
					if compact {
						border = tok.Border.Subtle
					}
					if embedded {
						radius = tok.Radius.Panel
						border = tok.Border.Hairline
					}
					return s.Of(
						s.Background(app.app.Theme.Background),
						s.BorderWidth(theme.BorderWidthBase),
						s.BorderColor(border),
						s.Radius(radius),
					)
				}),
			)
		inner.Children(func() {
			headerMetaMemo := ui.NewMemo(func() blockHeaderMeta {
				return blockHeaderMeta{
					hideHeader:  d.readHideHeader(),
					compact:     d.readCompact(),
					embedded:    d.readEmbedded(),
					collapsible: d.readCollapsible(),
					controls:    d.readControls(),
					copyOn:      d.readCopy(),
				}
			})
			ui.DynamicOn(headerMetaMemo.Get, func(hm blockHeaderMeta) {
				if hm.hideHeader {
					curFindBtn = ui.Element{}
					curFindGuard = nil
					if panels != nil {
						c.Post(bindPanelsToFind)
					}
					return
				}
				findEl, findGuard := buildCodeBlockHeader(headerDeps{
					c:              c,
					st:             st,
					wrapSig:        wrapSig,
					lineNumbersSig: lineNumbersSig,
					collapsedSig:   collapsedSig,
					sourceSig:      sourceSig,
					ownerGen:       d.ownerGen,
					meta:           hm,
					appMemo:        appMemo,
					collapsed:      collapsedMemo,
					quietToolbar:   quietToolbarMemo,
					showLatest:     showLatestMemo,
					reduced:        d.reducedMotion,
					effectiveDis:   d.effectiveDisabled,
					isDisNow:       d.isDisabledNow,
					readTitle:      d.readTitle,
					readLanguage:   d.readLanguage,
					actions:        d.actions,
					onJumpLatest: func() {
						end := st.view.Buffer.Len()
						st.view.Select(end, end)
						st.scrollToEnd()
						atEndSig.Set(true)
					},
				})
				curFindBtn = findEl
				curFindGuard = findGuard
				if panels != nil {
					c.Post(bindPanelsToFind)
				}
			})

			body := ui.Column().
				Style(s.Width(s.Fill), s.MinWidth(0)).
				Direction(ui.LeftToRight).
				Hidden(collapsedMemo.Get)
			body.Children(func() {
				viewEl, panels = codechrome.ViewWithPanels(&st.view)
				viewEl.Key("cb-view-" + strconv.FormatUint(st.stateID(), 16))
				inViewReader := viewEl.InView(ui.InViewOptions{})
				ui.Watch(inViewReader.Get, func(iv, _ bool) {
					if !alive {
						return
					}
					if iv {
						seenInView = true
					}
					if seenInView {
						inViewSig.Set(iv)
					}
				})

				heightMemo := ui.NewMemo(func() float32 {
					_ = sourceSig.Get()
					hOpt := d.readHeight()
					maxHOpt := d.readMaxHeight()
					compactOrEmbedded := d.readCompact() || d.readEmbedded()
					wrap := wrapSig.Get()
					app := appMemo.Get()
					fontSize := app.tok.Typography.Label
					wb := float64(0)
					if codeblockcore.NeedsWrappedHeight(hOpt, compactOrEmbedded, wrap) {
						wb = wrappedBottomSig.Get()
					}
					height, limit, autoHeight := codeblockcore.ViewportHeight(
						hOpt, maxHOpt, fontSize, st.view.LineHeight,
						st.lines, compactOrEmbedded, wb,
					)
					if compactOrEmbedded && autoHeight && panels.FindOpen().Get() {
						height = codeblockcore.ExpandHeightForFind(height, limit)
					}
					return height
				})
				viewEl.Style(
					s.Width(s.Fill),
					s.MinWidth(0),
					s.Dynamic(func() s.Attr {
						return s.Height(heightMemo.Get())
					}),
				)

				var wrapCache wrapMetricsCache
				needsWB := func() bool {
					return codeblockcore.NeedsWrappedHeight(ui.Untrack(d.readHeight), ui.Untrack(d.readCompact) || ui.Untrack(d.readEmbedded), st.wrap)
				}
				attachGutterHighlightOverlay(c, viewEl, st, panels, &paintState, &wrapCache, needsWB, wrappedBottomSig, atEndSig, &alive)
			})
		})
	})
	scoped.Key("cb-owner-"+strconv.FormatUint(d.ownerGen, 16)).
		Style(s.Width(s.Fill), s.MinWidth(0))

	// Bind initial header Find toggle to codechrome PanelParts.
	bindPanelsToFind()

	// Apply initial scroll restore or follow-output after viewEl mounts.
	if st.pendingScrollLine > 0 {
		st.restoreReadingScroll = false
	} else if st.restoreReadingScroll {
		if initPrefix != "" {
			line := st.view.Buffer.Snapshot().LineOf(st.viewOffset(len(initPrefix)))
			st.readingScroll += st.view.LineTop(line)
		}
		st.view.SetScrollY(st.readingScroll)
		st.restoreReadingScroll = false
	}
	if initFollow {
		st.pendingFollowEnd = true
		if st.wrap {
			st.view.ScrollTo(max(0, st.lines-1))
		} else {
			st.view.ScrollTo(max(0, st.lines-1))
		}
	}

	// Reactive source & FollowOutput watch. Tracks caller-provided source and
	// follow options only so direct st.SetSource calls are not reverted by a
	// static source string.
	sourceWatchInit := false
	sourceMemo := ui.NewMemo(func() blockSourceSnap {
		return blockSourceSnap{
			source:    d.readSource(),
			followOpt: d.readFollowOutput(),
		}
	})
	ui.Watch(sourceMemo.Get, func(snap, _ blockSourceSnap) {
		if !alive {
			return
		}
		if !sourceWatchInit {
			sourceWatchInit = true
			return
		}
		changed := !st.ready || snap.source != st.source
		follow := snap.followOpt && changed && (st.pendingFollowEnd || st.atEnd()) && !st.hasSelection()
		prefix := ""
		if snap.followOpt && changed {
			prefix = codeblockcore.RestoredPrefix(st.source, snap.source)
		}
		if changed {
			st.setSource(snap.source, len(prefix), true)
			st.view.Refresh()
		}
		if st.pendingScrollLine > 0 {
			st.restoreReadingScroll = false
		} else if st.restoreReadingScroll {
			if prefix != "" {
				line := st.view.Buffer.Snapshot().LineOf(st.viewOffset(len(prefix)))
				st.readingScroll += st.view.LineTop(line)
			}
			st.view.SetScrollY(st.readingScroll)
			st.restoreReadingScroll = false
		}
		if follow {
			if viewH := st.view.ViewportHeight(); viewH > 0 {
				st.pendingFollowEnd = false
				if target := codeblockcore.EndScrollY(st.view.LineTop(st.lines), viewH); target >= 0 {
					st.view.SetScrollY(target)
					st.readingScroll = st.view.ScrollY()
				}
			} else {
				st.pendingFollowEnd = true
				st.view.ScrollTo(max(0, st.lines-1))
			}
			atEndSig.Set(true)
		} else {
			st.pendingFollowEnd = false
			atEndSig.Set(st.atEnd())
		}
	})

	// Reactive editor options watch (theme, font, wrap, line numbers, language, label, focus).
	editorWatchInit := false
	editorSnapMemo := ui.NewMemoFunc(func() blockEditorSyncSnap {
		return blockEditorSyncSnap{
			app:         appMemo.Get(),
			language:    d.readLanguage(),
			label:       d.readLabel(),
			title:       d.readTitle(),
			locale:      i18n.ResolveLocaleIn(c),
			wrap:        wrapSig.Get(),
			lineNumbers: lineNumbersSig.Get(),
			focused:     focusedMemo.Get(),
			sourceRev:   sourceSig.Get(),
		}
	}, nil)
	ui.WatchFunc(editorSnapMemo.Get, func(snap, _ blockEditorSyncSnap) {
		if !alive {
			return
		}
		if !editorWatchInit {
			editorWatchInit = true
			applyEditorOptions(snap, false)
			return
		}
		applyEditorOptions(snap, true)
	}, nil)

	// Reactive highlights and locate-pulse driver.
	highlightSnapMemo := ui.NewMemoFunc(func() blockHighlightSyncSnap {
		return blockHighlightSyncSnap{
			app:         appMemo.Get(),
			highlights:  d.readHighlights(),
			lineNumbers: lineNumbersSig.Get(),
			collapsed:   collapsedMemo.Get(),
			reduced:     d.reducedMotion.Get(),
			disabled:    d.effectiveDisabled.Get(),
			winHidden:   winHidden.Get(),
			winActive:   winActive.Get(),
			inView:      inViewSig.Get(),
			focused:     focusedMemo.Get(),
			language:    d.readLanguage(),
			sourceRev:   sourceSig.Get(),
			locateRev:   locateSig.Get(),
		}
	}, nil)

	syncHighlights = func(snap blockHighlightSyncSnap, refresh bool) {
		stopPulse()
		effectiveSyntax := resolveEffectiveSyntax(st, snap.app, snap.language, snap.focused)
		contrastSyntax := effectiveSyntax
		maskTrailing := snap.lineNumbers && st.hasTrailingEmptyLine()
		if snap.app.hasCustom && (len(snap.highlights) > 0 || st.pulse.Active() || st.pendingScrollLine > 0 || maskTrailing) {
			resolved := codeHighlightPalette(snap.app.app.Theme, effectiveSyntax, snap.app.parentTok.Surface.Canvas)
			contrastSyntax = &resolved
		}

		paused := !snap.inView || !snap.winActive || snap.disabled
		hidden := snap.collapsed || snap.winHidden
		var res highlightApplyResult
		if paused && !hidden && st.pulse.Active() {
			// Pause pulse without clearing it so no timers or frames remain while
			// offscreen, unfocused window, or disabled.
			res = applyCodeHighlights(c.Now(), st, snap.highlights, snap.app.hasCustom, snap.app.colorMode, snap.app.tok, snap.app.style, contrastSyntax, false, snap.reduced)
			res.step.WakeAfter = 0
			res.step.NeedsFrame = false
		} else {
			res = applyCodeHighlights(c.Now(), st, snap.highlights, snap.app.hasCustom, snap.app.colorMode, snap.app.tok, snap.app.style, contrastSyntax, hidden, snap.reduced)
		}

		numInk := contrastSyntax.LineNumber
		if !snap.app.hasCustom && snap.app.style == CodeStyleMila {
			numInk = snap.app.tok.Accent.Blue.Text
		}
		railColor := snap.app.tok.Accent.Blue.Mark
		if snap.app.tok.Traits.StrokeElevation {
			railColor = snap.app.tok.Focus.Ring
		}
		paintState = highlightPaintState{
			bg:            contrastSyntax.Background,
			fallbackInk:   contrastSyntax.Text,
			numInk:        numInk,
			railColor:     railColor,
			pulseBase:     res.pulseBase,
			pulseLine:     res.pulseLine,
			pulseStrength: res.pulseStrength,
			lineNumbers:   snap.lineNumbers,
		}
		if res.changed {
			if refresh {
				st.view.Refresh()
			}
			if !hidden && viewEl.Valid() {
				viewEl.Repaint()
			}
		} else if refresh && !hidden && !paused && viewEl.Valid() && (res.pulseLine >= 0 || maskTrailing) {
			viewEl.Repaint()
		}

		if paused || hidden || !st.pulse.Active() {
			return
		}
		if res.step.WakeAfter > 0 {
			cancelPulseTimer = c.After(res.step.WakeAfter, func() {
				cancelPulseTimer = nil
				if !alive {
					return
				}
				syncHighlights(highlightSnapMemo.Peek(), true)
			})
		} else if res.step.NeedsFrame {
			var loop *ui.FrameLoop
			loop = ui.OnFrame(func(_ ui.Frame) bool {
				if !alive || pulseLoop != loop {
					return false
				}
				curSnap := highlightSnapMemo.Peek()
				if curSnap.collapsed || curSnap.winHidden || !curSnap.inView || !curSnap.winActive || curSnap.disabled || !st.pulse.Active() {
					pulseLoop = nil
					syncHighlights(curSnap, true)
					return false
				}
				eff := resolveEffectiveSyntax(st, curSnap.app, curSnap.language, curSnap.focused)
				cs := eff
				if curSnap.app.hasCustom {
					resolved := codeHighlightPalette(curSnap.app.app.Theme, eff, curSnap.app.parentTok.Surface.Canvas)
					cs = &resolved
				}
				r := applyCodeHighlights(c.Now(), st, curSnap.highlights, curSnap.app.hasCustom, curSnap.app.colorMode, curSnap.app.tok, curSnap.app.style, cs, false, curSnap.reduced)
				paintState.pulseBase = r.pulseBase
				paintState.pulseLine = r.pulseLine
				paintState.pulseStrength = r.pulseStrength
				if r.changed {
					st.view.Refresh()
				}
				if viewEl.Valid() {
					viewEl.Repaint()
				}
				if r.step.NeedsFrame {
					return true
				}
				pulseLoop = nil
				if r.step.WakeAfter > 0 {
					cancelPulseTimer = c.After(r.step.WakeAfter, func() {
						cancelPulseTimer = nil
						if alive {
							syncHighlights(highlightSnapMemo.Peek(), true)
						}
					})
				}
				return false
			})
			pulseLoop = loop
		}
	}

	highlightWatchInit := false
	ui.WatchFunc(highlightSnapMemo.Get, func(snap, _ blockHighlightSyncSnap) {
		if !alive {
			return
		}
		refresh := highlightWatchInit
		highlightWatchInit = true
		syncHighlights(snap, refresh)
	}, nil)
}

func resolveEffectiveSyntax(st *State, app resolvedBlockAppearance, language string, focused bool) *editor.Theme {
	syntax := app.syntax
	if app.hasCustom {
		return syntax
	}
	var bufferLang string
	if st.view.Buffer != nil {
		if l := st.view.Buffer.Language(); l != nil {
			bufferLang = l.Name
		}
	}
	diffLang := codeblockcore.IsDiffLanguage(language, bufferLang)
	if !diffLang && focused {
		return syntax
	}
	hunkInk := app.tok.Accent.Blue.Text
	if st.derivedSyntax == nil || st.derivedBase != syntax || st.derivedDiff != diffLang || st.derivedFocused != focused || st.derivedHunkInk != hunkInk {
		cloned := *syntax
		if diffLang {
			// Keep diff @@ hunk headers in calm cool metadata ink so red stays
			// reserved for deleted lines and failure semantics.
			if isWideColor(hunkInk) || isWideColor(cloned.ActiveLine) || isWideColor(cloned.Background) || isWideColor(cloned.Text) {
				cloned.Tokens[editor.TokenKeyword].Color = codeReadable(hunkInk, theme.Composite(cloned.ActiveLine, cloned.Background), cloned.Text)
			} else {
				cloned.Tokens[editor.TokenKeyword].Color = fromCoreRGBA(codeblockcore.DeriveDiffHunkInk(
					toCoreRGBA(hunkInk), toCoreRGBA(cloned.ActiveLine), toCoreRGBA(cloned.Background), toCoreRGBA(cloned.Text),
				))
			}
		}
		if !focused {
			// Suppress stray bracket-match outlines while the read-only block
			// does not hold focus (non-zero color with zero alpha avoids
			// editor.Theme's zero-value fallback).
			cloned.MatchingBracket = transparentEditorInk()
		}
		st.derivedSyntax = &cloned
		st.derivedBase = syntax
		st.derivedDiff = diffLang
		st.derivedFocused = focused
		st.derivedHunkInk = hunkInk
	}
	return st.derivedSyntax
}

type headerDeps struct {
	c              *ui.Context
	st             *State
	wrapSig        *ui.Signal[bool]
	lineNumbersSig *ui.Signal[bool]
	collapsedSig   *ui.Signal[bool]
	sourceSig      *ui.Signal[uint64]
	ownerGen       uint64
	meta           blockHeaderMeta
	appMemo        *ui.Memo[resolvedBlockAppearance]
	collapsed      *ui.Memo[bool]
	quietToolbar   *ui.Memo[bool]
	showLatest     *ui.Memo[bool]
	reduced        *ui.Memo[bool]
	effectiveDis   *ui.Memo[bool]
	isDisNow       func() bool
	readTitle      func() string
	readLanguage   func() string
	actions        func()
	onJumpLatest   func()
}

type copySourceKey struct {
	st  *State
	rev uint64
}

func buildCodeBlockHeader(hd headerDeps) (find ui.Element, findGuard *clickGuard) {
	c := hd.c
	st := hd.st
	hm := hd.meta
	genFn := func() uint64 { return hd.ownerGen }

	row := ui.Row().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Align(s.Center),
		s.Dynamic(func() s.Attr {
			tok := hd.appMemo.Get().tok
			minH := float32(36)
			padV, padH, gap := float32(4), float32(8), float32(6)
			if hm.compact {
				minH, padV, padH, gap = 26, 1, 5, 4
			} else if hm.embedded {
				minH, padV, padH, gap = 28, 2, 8, 6
			}
			var borderAttr s.Attr
			if hm.embedded && !hd.collapsed.Get() {
				borderAttr = s.Of(
					s.BorderWidth(0, 0, theme.BorderWidthBase, 0),
					s.BorderColor(tok.Border.Hairline),
				)
			}
			return s.Of(
				s.MinHeight(minH),
				s.Padding(padV, padH),
				s.Gap(gap),
				borderAttr,
			)
		}),
	)

	row.Children(func() {
		if hm.compact {
			buildCompactBlockTitle(hd)
		} else if hm.embedded {
			hasTitle := ui.NewMemo(func() bool { return hd.readTitle() != "" })
			ui.Show(hasTitle.Get, func() {
				ui.Text(hd.readTitle).
					Style(
						s.MinWidth(0),
						s.Grow(1),
						s.SingleLine(true),
						s.Ellipsis("…"),
						s.Overflow(s.Clip),
						s.FontWeight(500),
						s.Dynamic(func() s.Attr {
							tok := hd.appMemo.Get().tok
							return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Muted))
						}),
					).
					Tooltip(hd.readTitle)
			}, func() {
				ui.Spacer()
			})
		} else {
			ui.Icon(icons.FileCode()).
				Style(
					s.Width(14),
					s.Height(14),
					s.Shrink(0),
					s.Dynamic(func() s.Attr {
						return s.TextColor(hd.appMemo.Get().tok.Text.Muted)
					}),
				).
				AccessHidden(true)
			hasTitle := ui.NewMemo(func() bool { return hd.readTitle() != "" })
			ui.Show(hasTitle.Get, func() {
				ui.Text(hd.readTitle).
					Style(
						s.MinWidth(0),
						s.Grow(1),
						s.SingleLine(true),
						s.Ellipsis("…"),
						s.Overflow(s.Clip),
						s.FontWeight(500),
						s.Dynamic(func() s.Attr {
							tok := hd.appMemo.Get().tok
							return s.FontSize(tok.Typography.Body)
						}),
					).
					Tooltip(hd.readTitle)
			}, func() {
				ui.Spacer()
			})
		}

		showLangMemo := ui.NewMemo(func() bool {
			_ = hd.sourceSig.Get()
			_ = hd.readLanguage()
			if !hm.compact {
				return true
			}
			return hm.controls && st.view.Buffer != nil && st.view.Buffer.Language() != nil
		})
		ui.Show(showLangMemo.Get, func() {
			langLabel := func() string {
				_ = hd.sourceSig.Get()
				optLang := hd.readLanguage()
				var detected string
				if st.view.Buffer != nil {
					if l := st.view.Buffer.Language(); l != nil {
						detected = l.Name
					}
				}
				var plainFallback string
				if detected == "" && optLang == "" {
					plainFallback = i18n.TextFor(i18n.ResolveLocaleIn(c), "codeBlockPlain", nil)
				}
				return codeblockcore.LanguageLabel(optLang, detected, plainFallback)
			}
			ui.Text(langLabel).
				Style(
					s.MaxWidth(90),
					s.MinWidth(0),
					s.SingleLine(true),
					s.Ellipsis("…"),
					s.Overflow(s.Clip),
					s.Dynamic(func() s.Attr {
						tok := hd.appMemo.Get().tok
						sz := tok.Typography.Caption
						if hm.embedded {
							sz = tok.Typography.Micro
						}
						return s.Of(s.FontSize(sz), s.TextColor(tok.Text.Muted))
					}),
				).
				Tooltip(langLabel)
		})

		tools := ui.Row().Style(s.Wrap(true), s.MinWidth(24), s.Gap(2), s.Align(s.Center))
		tools.Children(func() {
			applyQuietTint := func(b ui.Element, active func() bool) {
				b.Style(s.Dynamic(func() s.Attr {
					if active != nil && active() {
						return s.Attr{}
					}
					if hd.quietToolbar.Get() && !hd.effectiveDis.Get() {
						return s.TextColor(hd.appMemo.Get().tok.Text.Muted)
					}
					return s.Attr{}
				}))
			}

			actionTool := func(key string, labelFn func() string, glyph *ui.SVG, active func() bool, action func()) ui.Element {
				fullLabel := func() string {
					return codeblockcore.CompactToolLabel(labelFn(), hm.compact, hd.readTitle())
				}
				b := codechrome.QuietTool(fullLabel, glyph).Key(key)
				if active != nil {
					codechrome.StyleActiveToolWhen(b, active, .1)
				}
				applyQuietTint(b, active)
				if action != nil {
					attachClickGuard(b, hd.isDisNow, genFn, action)
				}
				return b
			}

			choiceTool := func(key string, labelKey string, glyph *ui.SVG, checked ui.Reader[bool], toggle func()) {
				labelFn := func() string {
					return i18n.TextFor(i18n.ResolveLocaleIn(c), labelKey, nil)
				}
				if !hm.compact {
					actionTool(key, labelFn, glyph, checked.Get, toggle)
					return
				}
				fullLabel := func() string {
					return codeblockcore.CompactToolLabel(labelFn(), true, hd.readTitle())
				}
				b := choiceinput.Checkbox(checked, hd.effectiveDis).
					Key(key).
					Style(s.Align(s.Center), s.Justify(s.Center)).
					KeepFocus().
					Label(fullLabel).
					Tooltip(fullLabel)
				bStyle := button.Style{
					Variant:          button.Quiet,
					Size:             button.Compact,
					IconOnly:         true,
					ReduceMotionFunc: hd.reduced.Get,
				}
				button.StyleButton(b, bStyle)
				codechrome.StyleActiveToolWhen(b, checked.Get, .1)
				applyQuietTint(b, checked.Get)
				button.RenderContent(b, fullLabel, button.Options{Style: bStyle, Icon: glyph})
				attachClickGuard(b, hd.isDisNow, genFn, toggle)
			}

			if hm.controls {
				findLabel := func() string {
					return i18n.TextFor(i18n.ResolveLocaleIn(c), "codeBlockFind", nil)
				}
				// Isolate collapsed-disabled on find's own wrapper so external disabled
				// flags stay independent from PanelParts.Bind.
				find = actionTool("find", findLabel, icons.Search(), nil, nil).Disabled(hd.collapsed.Get)
				findGuard = newClickGuard(find, hd.isDisNow, genFn)
			}

			ui.Show(hd.showLatest.Get, func() {
				latestLabel := func() string {
					return i18n.TextFor(i18n.ResolveLocaleIn(c), "codeBlockLatest", nil)
				}
				b := actionTool("latest", latestLabel, icons.ArrowDownToLine(), nil, hd.onJumpLatest)
				b.Tooltip(latestLabel)
			})

			if hm.compact || hm.controls {
				choiceTool("wrap", "codeBlockWrap", icons.WrapText(), hd.wrapSig, func() {
					st.SetWrap(!st.wrap)
				})
			}

			if hm.controls {
				choiceTool("numbers", "codeBlockNumbers", icons.ListOrdered(), hd.lineNumbersSig, func() {
					st.SetLineNumbers(!st.lineNumbers)
				})
			}

			if hd.actions != nil {
				ui.Row().Key("host").Style(s.Gap(2), s.Shrink(0), s.Align(s.Center)).Children(func() {
					hd.actions()
				})
			}

			if hm.copyOn {
				suffixMemo := ui.NewMemo(func() string {
					return codeblockcore.CompactToolSuffix(hm.compact, hd.readTitle())
				})
				copySrc := ui.NewMemo(func() copySourceKey {
					return copySourceKey{st: st, rev: hd.sourceSig.Get()}
				})
				ui.DynamicOn(suffixMemo.Get, func(suffix string) {
					b, copyStatus := buildCodeBlockCopyTool(c, copySrc, st.sourceUntracked, hd.isDisNow, genFn, hd.reduced, suffix)
					b.Key("copy")
					isSucceeded := func() bool { return copyStatus.Get() == clipboard.Succeeded }
					codechrome.StyleActiveToolWhen(b, isSucceeded, .1)
					b.Style(s.Dynamic(func() s.Attr {
						if copyStatus.Get() == clipboard.Idle && hd.quietToolbar.Get() && !hd.effectiveDis.Get() {
							return s.TextColor(hd.appMemo.Get().tok.Text.Muted)
						}
						return s.Attr{}
					}))
				})
			}

			if hm.collapsible && !hm.compact {
				collapseLabel := func() string {
					key := "codeBlockCollapse"
					if hd.collapsedSig.Get() {
						key = "codeBlockExpand"
					}
					return i18n.TextFor(i18n.ResolveLocaleIn(c), key, nil)
				}
				fullLabel := func() string {
					return codeblockcore.CompactToolLabel(collapseLabel(), hm.compact, hd.readTitle())
				}
				bStyle := button.Style{
					Variant:          button.Quiet,
					Size:             button.Compact,
					IconOnly:         true,
					ReduceMotionFunc: hd.reduced.Get,
				}
				b := button.StyleButton(ui.ButtonBase(), bStyle).
					Key("collapse").
					KeepFocus().
					Label(fullLabel).
					Tooltip(fullLabel)
				b.Children(func() {
					ui.Show(hd.collapsedSig.Get, func() {
						ui.Icon(icons.ChevronDown()).Style(s.Width(14), s.Height(14)).AccessHidden(true)
					}, func() {
						ui.Icon(icons.ChevronUp()).Style(s.Width(14), s.Height(14)).AccessHidden(true)
					})
				})
				applyQuietTint(b, nil)
				attachClickGuard(b, hd.isDisNow, genFn, func() {
					st.SetCollapsed(!st.collapsed)
				})
			}
		})
	})
	return find, findGuard
}

func buildCompactBlockTitle(hd headerDeps) {
	st := hd.st
	if !hd.meta.collapsible {
		ui.Text(hd.readTitle).
			Style(
				s.Grow(1),
				s.MinWidth(0),
				s.Padding(0, 3),
				s.SingleLine(true),
				s.Ellipsis("…"),
				s.FontWeight(500),
				s.Dynamic(func() s.Attr {
					tok := hd.appMemo.Get().tok
					return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Muted))
				}),
			).
			Tooltip(hd.readTitle)
		return
	}
	b := button.Button(hd.readTitle, button.Options{
		Style: button.Style{
			Variant:          button.Quiet,
			Size:             button.Compact,
			ReduceMotionFunc: hd.reduced.Get,
		},
		Content: func() {
			ui.Show(hd.collapsedSig.Get, func() {
				ui.Icon(icons.ChevronRight()).
					Style(
						s.Width(12),
						s.Height(12),
						s.Shrink(0),
						s.Dynamic(func() s.Attr {
							return s.TextColor(hd.appMemo.Get().tok.Text.Muted)
						}),
					).
					AccessHidden(true)
			}, func() {
				ui.Icon(icons.ChevronDown()).
					Style(
						s.Width(12),
						s.Height(12),
						s.Shrink(0),
						s.Dynamic(func() s.Attr {
							return s.TextColor(hd.appMemo.Get().tok.Text.Muted)
						}),
					).
					AccessHidden(true)
			})
			ui.Text(hd.readTitle).
				Style(
					s.MinWidth(0),
					s.SingleLine(true),
					s.Ellipsis("…"),
					s.FontWeight(500),
					s.Dynamic(func() s.Attr {
						tok := hd.appMemo.Get().tok
						return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Muted))
					}),
				)
		},
	}).
		Key("collapse").
		Role(ui.RoleDisclosure).
		Expanded(func() bool { return !hd.collapsedSig.Get() }).
		Style(s.Grow(1), s.MinWidth(0), s.Padding(0, 3), s.Gap(4), s.Justify(s.Start))
	attachClickGuard(b, hd.isDisNow, func() uint64 { return hd.ownerGen }, func() {
		st.SetCollapsed(!st.collapsed)
	})
}
