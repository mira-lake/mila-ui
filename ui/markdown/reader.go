package markdown

import (
	"math"
	"reflect"
	"slices"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	nativemd "github.com/egoist/mygo/ui/markdown"
	"github.com/egoist/mygo/ui/markdown/parser"
	"github.com/mira-lake/mila-ui/internal/uishared/codechrome"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/uimath"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// MarkdownReaderOptions controls presentation, not transport or persistence.
// Streaming means more source may arrive; State.Revealed never confirms host
// completion. Paused flushes available text without reveal animation while
// preserving streaming syntax. Set it while a retained reader is hidden; it
// does not cancel host work.
//
// Theme is an optional native-theme snapshot; its zero fields use native
// defaults. Controls enables the code-wrap toggle. HideHeader suppresses header
// actions while leaving supported Find shortcuts available.
//
// Optional *Func fields reactively override their static counterparts when
// non-nil. When StateFunc returns nil, an independent local State is allocated
// instead of falling back to the static state parameter.
type MarkdownReaderOptions struct {
	StateFunc func() *State

	Title, Label      string
	TitleFunc         func() string
	LabelFunc         func() string
	Height, BodySize  float32
	HeightFunc        func() float32
	BodySizeFunc      func() float32
	Style             codeblock.CodeStyle
	StyleFunc         func() codeblock.CodeStyle
	ColorMode         codeblock.CodeColorMode
	ColorModeFunc     func() codeblock.CodeColorMode
	Theme             *nativemd.Theme
	ThemeFunc         func() *nativemd.Theme
	Streaming         bool
	StreamingFunc     func() bool
	Paused            bool
	PausedFunc        func() bool
	Controls          bool
	ControlsFunc      func() bool
	CopySource        bool
	CopySourceFunc    func() bool
	CopyCode          bool
	CopyCodeFunc      func() bool
	HideHeader        bool
	HideHeaderFunc    func() bool
	TrackHeadings     bool
	TrackHeadingsFunc func() bool
	// FocusRail draws a quiet vertical indicator in the leading margin that
	// tracks the active top-level reading block as the document scrolls.
	FocusRail     bool
	FocusRailFunc func() bool
	// ReduceMotion disables animated transitions for this reader, converging
	// with the system ReduceMotion preference.
	ReduceMotion     bool
	ReduceMotionFunc func() bool
	Disabled         bool
	DisabledFunc     func() bool
	// Find enables literal visible-text search across rendered content.
	Find     bool
	FindFunc func() bool
	Actions  func()
}

type readerOwnerSlot struct {
	st         *State
	gen        uint64
	isNilLocal bool
}

type sourceClickToken struct {
	owner    *State
	ownerGen uint64
	source   string
}

type fenceClickToken struct {
	owner        *State
	ownerGen     uint64
	replaceEpoch uint64
	code         string
}

type findNavToken struct {
	owner    *State
	ownerGen uint64
	source   string
	query    string
}

type ownerActionToken struct {
	owner        *State
	ownerGen     uint64
	replaceEpoch uint64
}

// MarkdownReader composes the native MyGo Markdown view and its code Body,
// keeping selection continuous across prose, lists, tables, and code. Source is
// never formatted or rewritten; display parsing bounds concurrent inline
// delimiter nesting at 64 levels to prevent recursive parser stack exhaustion
// while retaining verbatim source for CopySource. Host callbacks remain on
// state.Native; this component owns state.Native.Theme and installs a fence
// face only when state.Native.CodeBlock is nil.
//
// Passing a nil state (with nil StateFunc) uses an element-local fallback
// State. Inspect State.View, State.Revealed, State.Scroll, State.Headings,
// State.FocusRailBlock, and State.FindCount for reactive reader telemetry.
func MarkdownReader[S ui.StringValue](state *State, source S, o MarkdownReaderOptions) ui.Element {
	c := ui.Current()
	readSource := readers.StringGetter(source)

	readTitle := readers.Live(o.Title, o.TitleFunc)
	readLabel := readers.Live(o.Label, o.LabelFunc)
	readHeight := readers.Live(o.Height, o.HeightFunc)
	readBodySize := readers.Live(o.BodySize, o.BodySizeFunc)
	readStreaming := readers.Live(o.Streaming, o.StreamingFunc)
	readPaused := readers.Live(o.Paused, o.PausedFunc)
	readControls := readers.Live(o.Controls, o.ControlsFunc)
	readCopySource := readers.Live(o.CopySource, o.CopySourceFunc)
	readCopyCode := readers.Live(o.CopyCode, o.CopyCodeFunc)
	readHideHeader := readers.Live(o.HideHeader, o.HideHeaderFunc)
	readTrackHeadings := readers.Live(o.TrackHeadings, o.TrackHeadingsFunc)
	readFocusRail := readers.Live(o.FocusRail, o.FocusRailFunc)
	readOwnReduce := readers.Live(o.ReduceMotion, o.ReduceMotionFunc)
	readOwnDis := readers.Live(o.Disabled, o.DisabledFunc)
	readFind := readers.Live(o.Find, o.FindFunc)
	readStyle := func() codeblock.CodeStyle {
		if o.StyleFunc != nil {
			return o.StyleFunc()
		}
		return o.Style
	}
	readColorMode := func() codeblock.CodeColorMode {
		if o.ColorModeFunc != nil {
			return o.ColorModeFunc()
		}
		return o.ColorMode
	}
	readTheme := func() *nativemd.Theme {
		if o.ThemeFunc != nil {
			return o.ThemeFunc()
		}
		return o.Theme
	}

	// Keep outer root free of internal Disabled(...) so caller-chained
	// .Disabled(true) is never overwritten; internal o.Disabled lives on inner.
	root := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0))
	sentinel := paintutil.DisabledProbe(root)
	probe := attachHostProbe(c, root)
	parentTokens := probe.palette.WithPreferences(c)
	dirReader := mount.WatchDirection(c, root)
	inView := root.InView(ui.InViewOptions{})

	// Register exactly one persistent key handler on root and delegate to the
	// active mounted owner so switching StateFunc never accumulates closures.
	var (
		activeKeyID uint64
		activeKeyFn func(ui.KeyEvent) bool
	)
	bindKey := func(id uint64, fn func(ui.KeyEvent) bool) func() {
		activeKeyID, activeKeyFn = id, fn
		return func() {
			if activeKeyID == id {
				activeKeyFn = nil
			}
		}
	}
	root.OnKey(func(k ui.KeyEvent) bool {
		if fn := activeKeyFn; fn != nil {
			return fn(k)
		}
		return false
	})

	isDisabledNow := func() bool {
		return ui.Untrack(readOwnDis) || paintutil.DisabledNow(root, sentinel)
	}
	effectiveDisabled := ui.NewMemo(func() bool {
		probeDis := probe.disSig.Get()
		return readOwnDis() || probeDis
	})
	reducedReader := motion.Reduced(readOwnReduce)
	reducedMotion := ui.NewMemo(func() bool {
		return reducedReader.Get()
	})

	var bodyGen uint64
	mountForState := func(slot readerOwnerSlot) {
		d := readerBodyDeps{
			c:                 c,
			st:                slot.st,
			stateFunc:         o.StateFunc,
			isNilLocal:        slot.isNilLocal,
			bindKey:           bindKey,
			probe:             probe,
			parentTokens:      parentTokens,
			dirReader:         dirReader,
			inView:            inView,
			effectiveDisabled: effectiveDisabled,
			reducedMotion:     reducedMotion,
			isDisabledNow:     isDisabledNow,
			readSource:        readSource,
			sourceDyn:         isStringSourceDynamic(source),
			readTitle:         readTitle,
			titleDyn:          o.TitleFunc != nil,
			staticTitle:       o.Title,
			readLabel:         readLabel,
			labelDyn:          o.LabelFunc != nil,
			staticLabel:       o.Label,
			readHeight:        readHeight,
			heightDyn:         o.HeightFunc != nil,
			staticHeight:      o.Height,
			readBodySize:      readBodySize,
			readStyle:         readStyle,
			readColorMode:     readColorMode,
			readTheme:         readTheme,
			readStreaming:     readStreaming,
			streamingDyn:      o.StreamingFunc != nil,
			staticStreaming:   o.Streaming,
			readPaused:        readPaused,
			readControls:      readControls,
			readCopySource:    readCopySource,
			readCopyCode:      readCopyCode,
			copyCodeDyn:       o.CopyCodeFunc != nil,
			staticCopyCode:    o.CopyCode,
			readHideHeader:    readHideHeader,
			readTrackHeadings: readTrackHeadings,
			readFocusRail:     readFocusRail,
			staticDisabled:    o.Disabled,
			disabledFunc:      o.DisabledFunc,
			readFind:          readFind,
			hasDynamicTrack:   o.TrackHeadingsFunc != nil,
			hasDynamicRail:    o.FocusRailFunc != nil,
			hasDynamicFind:    o.FindFunc != nil,
			actions:           o.Actions,
		}
		// For may revive a row without calling its builder again. Rebuild
		// just the body when a displaced host is shown again. A fresh
		// InView observation also covers leaving and returning in one frame.
		resume := ui.NewSignal[*readerHandoff](nil).OwnedWrite()
		revive := ui.NewSignal[uint64](0)
		ui.OnCleanup(func() {
			if h := resume.Peek(); h != nil {
				h.visible = nil
			}
		})
		ui.Watch(func() *readerHandoff {
			h := resume.Get()
			if h.waiting() && h.visible.Get() && !h.successor.Get() {
				return h
			}
			return nil
		}, func(h, _ *readerHandoff) {
			if h == nil {
				return
			}
			resume.Set(nil)
			if h.reopen {
				slot.st.SetFindOpen(true)
			}
			revive.Set(revive.Peek() + 1)
		})
		ui.DynamicOn(revive.Get, func(_ uint64) {
			bodyGen++
			d.ownerGen = bodyGen
			mountReaderBody(d, resume)
		})
	}

	if o.StateFunc != nil {
		var (
			curSlot     readerOwnerSlot
			hasSlot     bool
			wasNilState bool
		)
		ownerMemo := ui.NewMemo(func() readerOwnerSlot {
			next := o.StateFunc()
			if next == nil {
				if !hasSlot || !wasNilState {
					curSlot = readerOwnerSlot{st: &State{}, gen: curSlot.gen + 1, isNilLocal: true}
					hasSlot = true
					wasNilState = true
				}
				return curSlot
			}
			wasNilState = false
			if !hasSlot || curSlot.st != next {
				curSlot = readerOwnerSlot{st: next, gen: curSlot.gen + 1, isNilLocal: false}
				hasSlot = true
			}
			return curSlot
		})
		ownerList := ui.NewMemoFunc(func() []readerOwnerSlot {
			return []readerOwnerSlot{ownerMemo.Get()}
		}, slices.Equal)
		root.Children(func() {
			ui.For(ownerList, func(slot readerOwnerSlot) uint64 { return slot.gen }, func(slot readerOwnerSlot) {
				mountForState(slot)
			})
		})
	} else {
		st := state
		if st == nil {
			st = &State{}
		}
		root.Children(func() {
			mountForState(readerOwnerSlot{st: st, gen: 1})
		})
	}
	return root
}

type readerBodyDeps struct {
	c                 *ui.Context
	st                *State
	ownerGen          uint64
	stateFunc         func() *State
	isNilLocal        bool
	bindKey           func(id uint64, fn func(ui.KeyEvent) bool) func()
	probe             *hostProbe
	parentTokens      ui.Reader[*theme.Tokens]
	dirReader         ui.Reader[ui.Direction]
	inView            ui.Reader[bool]
	effectiveDisabled *ui.Memo[bool]
	reducedMotion     *ui.Memo[bool]
	isDisabledNow     func() bool

	readSource        func() string
	sourceDyn         bool
	readTitle         func() string
	titleDyn          bool
	staticTitle       string
	readLabel         func() string
	labelDyn          bool
	staticLabel       string
	readHeight        func() float32
	heightDyn         bool
	staticHeight      float32
	readBodySize      func() float32
	readStyle         func() codeblock.CodeStyle
	readColorMode     func() codeblock.CodeColorMode
	readTheme         func() *nativemd.Theme
	readStreaming     func() bool
	streamingDyn      bool
	staticStreaming   bool
	readPaused        func() bool
	readControls      func() bool
	readCopySource    func() bool
	readCopyCode      func() bool
	copyCodeDyn       bool
	staticCopyCode    bool
	readHideHeader    func() bool
	readTrackHeadings func() bool
	readFocusRail     func() bool
	staticDisabled    bool
	disabledFunc      func() bool
	readFind          func() bool
	hasDynamicTrack   bool
	hasDynamicRail    bool
	hasDynamicFind    bool
	actions           func()
}

type readerHeaderMeta struct {
	hideHeader  bool
	hasTitle    bool
	controls    bool
	copySource  bool
	enabledFind bool
	hasActions  bool
}

type readerMountKey struct {
	ext              parser.Extensions
	blockEpoch       uint64
	themeEpoch       uint64
	revealStopEpoch  uint64
	nativeRev        uint64
	hasCustomCode    bool
	frontmatterBuilt bool
}

func joinSelectedTexts(parts []ui.SelectedText) string {
	if len(parts) == 0 {
		return ""
	}
	var b strings.Builder
	for _, pt := range parts {
		runes := []rune(pt.Text)
		lo := max(0, min(pt.Start, pt.End))
		hi := min(len(runes), max(pt.Start, pt.End))
		if hi <= lo {
			continue
		}
		if b.Len() > 0 {
			b.WriteString("\n\n")
		}
		b.WriteString(string(runes[lo:hi]))
	}
	return b.String()
}

type readerHandoff struct {
	visible, successor ui.Reader[bool]
	reopen             bool
}

func (h *readerHandoff) waiting() bool {
	return h != nil && h.visible != nil
}

func mountReaderBody(d readerBodyDeps, resume *ui.Signal[*readerHandoff]) {
	c := d.c
	st := d.st
	// A previous tree can still receive updates during its exit. Disconnect
	// it before registering blocks, retaining the query and open session.
	var previous *readerHandoff
	if st.activeCleanup != nil {
		previous = &readerHandoff{successor: d.inView}
		st.activeCleanup(previous)
		st.find.retire(nil)
		st.focusRail.retire(nil, nil)
		st.clearPendingAnchor()
		st.resetOutlineMount()
	}
	alive := true
	seenInView := false

	isCurrentOwner := func() bool {
		if !alive {
			return false
		}
		if d.stateFunc != nil {
			live := ui.Untrack(d.stateFunc)
			if d.isNilLocal {
				return live == nil
			}
			return live == st
		}
		return true
	}

	scroll := st.Scroll()
	wrapSig := st.wrapSignal()
	viewSig := st.viewSignal().OwnedWrite()
	nativeRevSig := st.nativeRevSignal()
	findOpenSig := st.findOpenSignal()
	findQuerySig := st.findQuerySignal()
	findCurrentSig := st.findCurrentSignal()
	findColorsSig := st.findColorsSignal()
	blockSig := st.focusBlockSignal()
	rangeSig := st.focusRangeSignal()

	winHidden := c.WindowHidden()
	winActive := c.WindowActive()

	blockEpochSig := ui.NewSignal[uint64](0)
	themeEpochSig := ui.NewSignal[uint64](0)
	revealStopEpochSig := ui.NewSignal[uint64](0)

	mount.Bind(st, func(st *State) {
		// A replacement removed before its first layout never reports
		// leaving the viewport. Only a revived predecessor may reopen it.
		if previous.waiting() && !seenInView {
			previous.reopen = findOpenSig.Peek()
		}
		st.Close()
	})

	st.outline.c = c
	st.outline.reducedPeek = func() bool {
		return d.reducedMotion.Peek() || c.Instant()
	}

	presMemo := d.presentation(&alive)
	initPres := ui.Untrack(presMemo.Get)
	st.seedPresentation(initPres)

	readCurrentSource := d.readSource
	if d.sourceDyn {
		m := ui.NewMemo(d.readSource)
		readCurrentSource = m.Get
	}
	peekCurrentSource := func() string {
		return ui.Untrack(readCurrentSource)
	}
	initSource := peekCurrentSource()
	displaySource := st.renderSource(initSource)
	readDisplaySource := func() string {
		// Keep an exiting stream on its last text. A late edit must not
		// replace the active reader's source cache and anchor identity.
		if alive {
			displaySource = st.renderSource(readCurrentSource())
		}
		return displaySource
	}

	st.streamingActive = ui.Untrack(d.readStreaming)
	st.resetOutlineSource(initSource)
	st.outline.tracking = ui.Untrack(d.readTrackHeadings)
	st.outline.boundedH = uimath.FiniteNonNegative(ui.Untrack(d.readHeight))
	st.outline.reduceMotion = d.reducedMotion.Peek()

	initialViewport := ui.Untrack(func() tableViewport {
		return d.tableViewport(d.probe.widthSig.Peek(), false)
	})
	st.fitTables(initPres, displaySource, initialViewport)

	hostInactiveMemo := ui.NewMemo(func() bool {
		iv := d.inView.Get()
		if iv {
			seenInView = true
		}
		routeHidden := seenInView && !iv
		return d.effectiveDisabled.Get() || winHidden.Get() || routeHidden
	})

	isInactiveNow := func() bool {
		routeHidden := seenInView && !d.inView.Peek()
		return !isCurrentOwner() || d.isDisabledNow() || winHidden.Peek() || routeHidden
	}

	var viewportEl ui.Element
	findRequested := func() bool {
		return d.readFind() && FindAvailable() && !d.readStreaming() && !d.readPaused()
	}
	find := mountedFind{
		st:             st,
		isCurrentOwner: isCurrentOwner,
		enabled: ui.NewMemo(func() bool {
			inactive := hostInactiveMemo.Get()
			return findRequested() && !inactive
		}),
		enabledNow: func() bool { return !isInactiveNow() && ui.Untrack(findRequested) },
		canFocus:   func() bool { return !winHidden.Peek() && !d.isDisabledNow() },
		dir:        d.dirReader,
		viewport:   func() (ui.Element, float32) { return viewportEl, ui.Untrack(d.readHeight) },
	}
	scheduleFindSync := func() { find.schedule(c) }

	var (
		lastRootRect        ui.Rect
		lastRailY           float32
		lastRailMaxY        float32
		lastRailVpH         float32
		hasRailSnap         bool
		lastOutlineR        ui.Rect
		prevNeedBlock       bool
		sourceReplaceEpoch  uint64
		mountedTheme        nativemd.Theme
		hasMountedTheme     bool
		curUpdateReveal     func()
		retainedSelText     string
		restoreFocusRemount bool
	)

	captureRetainedSelection := func(v *nativemd.ViewElement) {
		if v == nil || !v.Element.Valid() {
			return
		}
		if parts := ui.Untrack(v.Element.SelectedTexts); len(parts) > 0 {
			if txt := joinSelectedTexts(parts); txt != "" {
				retainedSelText = txt
			}
		}
		if ui.Untrack(v.Element.FocusWithin) {
			restoreFocusRemount = true
		}
	}

	sourceClickTokenFn := func() any {
		if !isCurrentOwner() {
			return sourceClickToken{}
		}
		return sourceClickToken{owner: st, ownerGen: d.ownerGen, source: peekCurrentSource()}
	}
	findNavTokenFn := func() any {
		if !isCurrentOwner() {
			return findNavToken{}
		}
		return findNavToken{owner: st, ownerGen: d.ownerGen, source: peekCurrentSource(), query: findQuerySig.Peek()}
	}
	ownerActionTokenFn := func() any {
		if !isCurrentOwner() {
			return ownerActionToken{}
		}
		return ownerActionToken{owner: st, ownerGen: d.ownerGen, replaceEpoch: sourceReplaceEpoch}
	}

	shouldStopRailPeek := func() bool {
		if !alive || !ui.Untrack(d.readFocusRail) || ui.Untrack(d.readPaused) {
			return true
		}
		if d.reducedMotion.Peek() || c.Instant() || winHidden.Peek() || !winActive.Peek() || d.effectiveDisabled.Peek() {
			return true
		}
		if seenInView && !d.inView.Peek() {
			return true
		}
		return false
	}

	syncRailNow := func() {
		if !alive {
			return
		}
		en := ui.Untrack(d.readFocusRail)
		hidden := winHidden.Peek()
		if !en || hidden {
			st.focusRail.disable(blockSig, rangeSig)
			hasRailSnap = false
			return
		}
		st.focusRail.tracking = true
		v := viewSig.Peek()
		if v == nil || !v.Element.Valid() {
			return
		}
		rootRect := v.Element.Bounds()
		hOpt := uimath.FiniteNonNegative(ui.Untrack(d.readHeight))
		sy, my, vh := normalizeRailScroll(scroll, viewportEl, hOpt)
		lastRootRect = rootRect
		lastRailY, lastRailMaxY, lastRailVpH = sy, my, vh
		hasRailSnap = true
		instant := shouldStopRailPeek()
		st.focusRail.syncGeometry(c, rootRect, sy, my, vh, instant, shouldStopRailPeek, blockSig, rangeSig)
	}

	scheduleRailSync := func() {
		if !alive || st.focusRail.dirtyPost {
			return
		}
		st.focusRail.postGen++
		gen := st.focusRail.postGen
		st.focusRail.dirtyPost = true
		c.Post(func() {
			if !alive || gen != st.focusRail.postGen {
				return
			}
			st.focusRail.dirtyPost = false
			syncRailNow()
		})
	}

	scheduleOutlineSync := func() {
		if !alive {
			return
		}
		st.scheduleOutlineSync(c)
	}

	unbindKey := d.bindKey(d.ownerGen, func(k ui.KeyEvent) bool {
		if !isCurrentOwner() {
			return false
		}
		st.keyDispatches++
		if find.handleKey(c, k) {
			return true
		}
		if k.Key == ui.KeyC && k.Mods == ui.Cmd && retainedSelText != "" && !c.FocusTakesText() {
			v := viewSig.Peek()
			if v == nil || !v.Element.Valid() || len(ui.Untrack(v.Element.SelectedTexts)) == 0 {
				c.WriteClipboard(retainedSelText)
				return true
			}
		}
		return false
	})

	// Only mount.Bind may retire shared state. The bar's own cleanup
	// collapses its selection: doing so here could commit IME input while
	// building the next mount.
	detach := func() {
		if !alive {
			return
		}
		alive = false
		unbindKey()
		retainedSelText = ""
		find.field = nil
	}
	ui.OnCleanup(detach)

	appSourceMemo := ui.NewMemo(func() *theme.Appearance {
		return presMemo.Get().app
	})

	scoped := theme.WithAppearance(appSourceMemo, func() {
		inner := ui.Column().
			Style(
				s.Width(s.Fill),
				s.MinWidth(0),
				s.Dynamic(func() s.Attr {
					pres := presMemo.Get()
					if pres.colorMode == codeblock.CodeColorLight || pres.colorMode == codeblock.CodeColorDark {
						return s.Of(
							s.Background(pres.tok.Surface.Canvas),
							s.Radius(d.parentTokens.Get().Radius.Card),
						)
					}
					return s.Background(s.Transparent)
				}),
			)
		if d.disabledFunc != nil {
			inner.Disabled(d.disabledFunc)
		} else if d.staticDisabled {
			inner.Disabled(true)
		}

		inner.Children(func() {
			mount.Keyed(func() readerHeaderMeta {
				return readerHeaderMeta{
					hideHeader:  d.readHideHeader(),
					hasTitle:    d.readTitle() != "",
					controls:    d.readControls(),
					copySource:  d.readCopySource(),
					enabledFind: find.enabled.Get(),
					hasActions:  d.actions != nil,
				}
			}, func(hm readerHeaderMeta) {
				if hm.hideHeader || (!hm.hasTitle && !hm.controls && !hm.copySource && !hm.enabledFind && !hm.hasActions) {
					return
				}
				buildMarkdownHeader(readerHeaderDeps{
					c:                c,
					st:               st,
					ownerGen:         d.ownerGen,
					meta:             hm,
					readSource:       readCurrentSource,
					sourceDyn:        d.sourceDyn,
					wrapSig:          wrapSig,
					findOpenSig:      findOpenSig,
					presMemo:         presMemo,
					reduced:          d.reducedMotion,
					isDisabledNow:    d.isDisabledNow,
					isInactiveNow:    isInactiveNow,
					hostInactive:     hostInactiveMemo,
					isCurrentOwner:   isCurrentOwner,
					sourceClickToken: sourceClickTokenFn,
					ownerActionToken: ownerActionTokenFn,
					readTitle:        d.readTitle,
					titleDyn:         d.titleDyn,
					staticTitle:      d.staticTitle,
					actions:          d.actions,
					onToggleFind:     find.toggle,
				})
			})

			ui.DynamicOn(find.barKey, func(sessGen uint64) {
				if sessGen == 0 {
					find.field = nil
					return
				}
				buildReaderFindBar(findBarDeps{
					c:              c,
					st:             st,
					ownerGen:       d.ownerGen,
					sessionGen:     sessGen,
					querySig:       findQuerySig,
					countSig:       st.findCountSignal(),
					currentSig:     findCurrentSig,
					tokens:         ui.NewMemo(func() *theme.Tokens { tok := presMemo.Get().tok; return &tok }),
					reduced:        d.reducedMotion,
					isDisabledNow:  d.isDisabledNow,
					isCurrentOwner: isCurrentOwner,
					navToken:       findNavTokenFn,
					closeToken:     ownerActionTokenFn,
					onMove:         find.move,
					onClose:        find.close,
					onFieldMount: func(f *ui.TextInputElement) {
						find.field = f
					},
				})
			})

			// Viewport frame holding either bounded ScrollView or flowing Column, plus FocusRail overlay.
			viewportFrame := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0))
			viewportFrame.Children(func() {
				mountMarkdownView := func() {
					mount.Keyed(func() readerMountKey {
						return readerMountKey{
							ext:              st.Native.Extensions,
							blockEpoch:       blockEpochSig.Get(),
							themeEpoch:       themeEpochSig.Get(),
							revealStopEpoch:  revealStopEpochSig.Get(),
							nativeRev:        nativeRevSig.Get(),
							hasCustomCode:    st.Native.CodeBlock != nil,
							frontmatterBuilt: hasNativeFrontmatterBuilder(&st.Native),
						}
					}, func(_ readerMountKey) {
						if !alive {
							return
						}
						lastOutlineR = ui.Rect{}
						hasRailSnap = false
						// Copy exported host options and preserve EnableFrontmatter()
						// without touching Native's internal sync.Map.
						viewOpts := cloneNativeOptions(&st.Native)
						if st.Native.OnLink != nil {
							viewOpts.OnLink = func(dest string) {
								if fn := st.Native.OnLink; fn != nil {
									fn(dest)
								}
							}
						}
						viewOpts.Theme = &st.effectiveTheme
						mountedTheme = st.effectiveTheme
						hasMountedTheme = true
						viewOpts.WrapCode = wrapSig.Peek()

						// Dynamic Reveal pointer evaluated on every stream update.
						updateReveal := func() {
							paused := ui.Untrack(d.readPaused)
							hidden := winHidden.Peek()
							red := d.reducedMotion.Peek()
							if paused || hidden || red {
								viewOpts.Reveal = &markdownStillReveal
								return
							}
							soft := defaultReaderReveal(st.Native.Reveal)
							viewOpts.Reveal = &soft
						}
						updateReveal()
						curUpdateReveal = updateReveal

						needBlock := st.Native.Block != nil ||
							ui.Untrack(d.readTrackHeadings) ||
							ui.Untrack(d.readFocusRail) ||
							ui.Untrack(d.readFind) ||
							d.hasDynamicTrack ||
							d.hasDynamicRail ||
							d.hasDynamicFind
						prevNeedBlock = needBlock
						if needBlock {
							hostBlock := st.Native.Block
							viewOpts.Block = func(doc *parser.Document, i int) bool {
								handled := false
								if hostBlock != nil {
									handled = hostBlock(doc, i)
								}
								// An exiting native stream can still produce blocks.
								if !alive {
									return handled
								}
								if ui.Untrack(d.readFocusRail) || d.hasDynamicRail {
									st.focusRail.registerMarkdownBlock(doc, i, scheduleRailSync)
								}
								if !handled && (ui.Untrack(d.readTrackHeadings) || d.hasDynamicTrack) {
									st.outline.registerHeading(doc, i, scheduleOutlineSync)
								}
								if !handled && (ui.Untrack(d.readFind) || d.hasDynamicFind) {
									st.find.registerBlock(
										doc, i, st.Native.Theme,
										find.active,
										func() int { return findCurrentSig.Peek() },
										func() *nativemd.Theme { return st.Native.Theme },
										func() bool { return d.dirReader.Peek() == ui.RightToLeft },
										func() bool { return wrapSig.Peek() },
										func() bool { return winActive.Peek() },
										func() *theme.Tokens { tok := presMemo.Peek().tok; return &tok },
										scheduleFindSync,
									)
								}
								return handled
							}
						}

						if st.Native.CodeBlock == nil {
							fenceTokens := ui.NewMemo(func() *theme.Tokens {
								tok := presMemo.Get().tok
								return &tok
							})
							viewOpts.CodeBlock = func(b *nativemd.CodeBlockView) {
								lang := b.Language
								srcLine := b.SourceLine()
								box := ui.Column().
									Role(ui.RoleGroup).
									Label(func() string {
										loc := i18n.ResolveLocaleIn(c)
										if lang == "" {
											return i18n.TextFor(loc, "markdownFenceLabel", nil)
										}
										return i18n.TextFor(loc, "markdownFenceLanguage", map[string]any{"language": lang})
									}).
									Style(
										s.Width(s.Fill),
										s.MinWidth(0),
										s.BorderWidth(1),
										s.Overflow(s.Clip),
										s.Dynamic(func() s.Attr {
											th := presMemo.Get().theme
											return s.Of(
												s.Background(th.CodeBlockBackground),
												s.BorderColor(th.CodeBlockBorder),
												s.Radius(th.CodeBlockRadius),
											)
										}),
									)
								box.Children(func() {
									renderFenceBar := func() {
										ui.Row().Style(
											s.Width(s.Fill),
											s.MinWidth(0),
											s.MinHeight(28),
											s.Padding(2, 12, 0, 12),
											s.Gap(6),
											s.Align(s.Center),
										).Children(func() {
											var captionEl ui.Element
											if lang != "" {
												captionEl = ui.Text(lang)
											} else {
												captionEl = ui.Text(func() string {
													return i18n.TextFor(i18n.ResolveLocaleIn(c), "codeBlockPlain", nil)
												})
											}
											captionEl.Unselectable().Style(
												s.Grow(1),
												s.MinWidth(0),
												s.SingleLine(true),
												s.Ellipsis("…"),
												s.Dynamic(func() s.Attr {
													tok := fenceTokens.Get()
													return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Muted))
												}),
											)
											renderFenceCopy := func() {
												fenceToken := func() any {
													if !isCurrentOwner() {
														return fenceClickToken{}
													}
													return fenceClickToken{
														owner:        st,
														ownerGen:     d.ownerGen,
														replaceEpoch: sourceReplaceEpoch,
														code:         ui.Untrack(b.Code),
													}
												}
												buildFenceCopyButton(
													c,
													st,
													b.Code,
													b.Open,
													fenceTokens,
													d.isDisabledNow,
													isInactiveNow,
													hostInactiveMemo,
													fenceToken,
													d.reducedMotion,
												)
											}
											if d.copyCodeDyn {
												ui.Show(d.readCopyCode, renderFenceCopy)
											} else if d.staticCopyCode {
												renderFenceCopy()
											}
										})
									}
									if lang != "" {
										renderFenceBar()
									} else if d.copyCodeDyn {
										ui.Show(d.readCopyCode, renderFenceBar)
									} else if d.staticCopyCode {
										renderFenceBar()
									}
									ui.DynamicOn(wrapSig.Get, func(wrap bool) {
										viewOpts.WrapCode = wrap
										bodyEl := b.Body()
										if alive {
											st.find.registerCodeBody(srcLine, bodyEl)
										}
									})
								})
							}
						}

						// Keep viewOpts.WrapCode synchronized with state.WrapCode.
						ui.Watch(wrapSig.Get, func(w, _ bool) {
							viewOpts.WrapCode = w
							st.Native.WrapCode = w
						})

						// Feed paused-aware source into nativemd.Stream so Paused flushes
						// available text immediately without reveal timers while keeping
						// streaming syntax intact.
						streamSrc := ui.NewMemo(func() string {
							_ = d.readPaused()
							_ = winHidden.Get()
							_ = d.reducedMotion.Get()
							updateReveal()
							return readDisplaySource()
						})

						var v *nativemd.ViewElement
						if d.streamingDyn {
							doneMemo := ui.NewMemo(func() bool {
								return !d.readStreaming()
							})
							v = nativemd.Stream(streamSrc, doneMemo, viewOpts)
						} else {
							v = nativemd.Stream(streamSrc, !d.staticStreaming, viewOpts)
						}
						viewSig.Set(v)
						st.outline.viewEl = v.Element
						if restoreFocusRemount && !winHidden.Peek() {
							restoreFocusRemount = false
							if alive && isCurrentOwner() && !d.isDisabledNow() {
								v.Element.Focus()
							}
						}
						ui.OnCleanup(func() {
							if viewSig.Peek() == v {
								curUpdateReveal = nil
								viewSig.Set(nil)
							}
							if st.outline.viewEl == v.Element {
								st.outline.viewEl = ui.Element{}
							}
						})

						v.Element.ObserveInput(func(ev ui.InputEvent) {
							if ev.Kind == ui.InputPointerDown {
								retainedSelText = ""
							}
						})

						v.Element.Style(
							s.Width(s.Fill),
							s.MinWidth(0),
							s.Dynamic(func() s.Attr {
								pres := presMemo.Get()
								rtl := d.dirReader.Get() == ui.RightToLeft
								startPad := float32(0)
								if d.readFocusRail() {
									startPad = focusRailGutter
								}
								endPad := float32(0)
								hOpt := uimath.FiniteNonNegative(d.readHeight())
								if hOpt > 0 && scroll.MaxY() > 0.5 {
									endPad = st.scrollbarGutter()
								}
								leftPad, rightPad := startPad, endPad
								if rtl {
									leftPad, rightPad = endPad, startPad
								}
								return s.Of(
									s.FontSize(pres.body),
									s.Padding(0, rightPad, 0, leftPad),
								)
							}),
						)
						if d.labelDyn {
							v.Element.Label(d.readLabel)
						} else if d.staticLabel != "" {
							v.Element.Label(d.staticLabel)
						}

						v.Element.DrawOver(func(p *ui.Painter, rect ui.Rect) {
							if !alive {
								return
							}
							st.outline.jumpPending = false
							if ui.Untrack(d.readTrackHeadings) {
								if rect != lastOutlineR {
									lastOutlineR = rect
									scheduleOutlineSync()
								}
							}
							if ui.Untrack(d.readFocusRail) && !winHidden.Peek() {
								hOpt := uimath.FiniteNonNegative(ui.Untrack(d.readHeight))
								sy, my, vh := normalizeRailScroll(scroll, viewportEl, hOpt)
								if !hasRailSnap || rect != lastRootRect || sy != lastRailY || my != lastRailMaxY || math.Abs(float64(vh-lastRailVpH)) > 0.5 || st.focusRail.geometryDrifted(rect) {
									scheduleRailSync()
								}
							}
							if find.active() && len(st.find.overlayEntries) > 0 {
								ptok := presMemo.Peek().tok
								tok := paintutil.WindowTokens(p, &ptok, winActive.Peek())
								st.find.paintOverlayBlocks(
									p, rect, findCurrentSig.Peek(), findColorsFor(tok),
									st.Native.Theme, d.dirReader.Peek() == ui.RightToLeft, wrapSig.Peek(),
								)
							}
						})
					})
				}

				mountViewport := func(bounded bool) {
					if !alive {
						return
					}
					if bounded {
						vp := ui.ScrollView().
							TrackScroll(scroll).
							Style(s.Width(s.Fill), s.MinWidth(0))
						ui.Watch(func() bool {
							return scroll.MaxY() > 0.5 || scroll.MaxX() > 0.5
						}, func(overflow, _ bool) {
							if vp.Valid() {
								vp.KeepScrollbars(overflow)
							}
						})
						if d.heightDyn {
							vp.Style(s.Dynamic(func() s.Attr {
								return s.Height(uimath.FiniteNonNegative(d.readHeight()))
							}))
						} else {
							vp.Style(s.Height(uimath.FiniteNonNegative(d.staticHeight)))
						}
						vp.ObserveInput(st.outlineInput)
						vp.OnScroll(st.handleViewportScroll)
						viewportEl = vp
						st.outline.viewportEl = vp
						vp.Children(func() {
							mountMarkdownView()
							showLookahead := ui.NewMemo(func() bool {
								overflow := scroll.MaxY() > 0.5
								return d.readTrackHeadings() && overflow
							})
							ui.Show(showLookahead.Get, func() {
								spacer := ui.Box().AccessHidden(true)
								if d.heightDyn {
									spacer.Style(s.Dynamic(func() s.Attr {
										h := uimath.FiniteNonNegative(d.readHeight())
										return s.Height(max(float32(0), h*0.55))
									}))
								} else {
									h := uimath.FiniteNonNegative(d.staticHeight)
									spacer.Style(s.Height(max(float32(0), h*0.55)))
								}
							})
						})
					} else {
						viewportEl = ui.Element{}
						st.outline.viewportEl = ui.Element{}
						ui.Column().Style(s.Width(s.Fill), s.MinWidth(0)).Children(mountMarkdownView)
					}
				}

				if d.heightDyn {
					ui.DynamicOn(func() bool {
						return uimath.FiniteNonNegative(d.readHeight()) > 0
					}, mountViewport)
				} else {
					mountViewport(uimath.FiniteNonNegative(d.staticHeight) > 0)
				}

				// FocusRail overlay paints directly in viewportFrame coordinates.
				railOverlay := ui.Box().
					Style(paintutil.CanvasStyle).
					PassThrough(true).
					IgnoreInput(true).
					AccessHidden(true)
				st.focusRail.overlayEl = railOverlay
				railOverlay.Draw(func(p *ui.Painter, r ui.Rect) {
					if !alive || !st.focusRail.tracking || !st.focusRail.hasActive || !st.focusRail.initialized {
						return
					}
					ptok := presMemo.Peek().tok
					tok := paintutil.WindowTokens(p, &ptok, winActive.Peek())
					col := tok.Text.Primary
					if d.effectiveDisabled.Peek() || p.Disabled() {
						col = tok.Disabled.Icon
					}
					rtl := d.dirReader.Peek() == ui.RightToLeft
					hOpt := uimath.FiniteNonNegative(ui.Untrack(d.readHeight))
					sy, _, _ := normalizeRailScroll(scroll, viewportEl, hOpt)
					paintFocusRail(p, r, rtl, sy, float32(st.focusRail.animTop), float32(st.focusRail.animBottom), col)
				})
			})
		})
	})
	st.activeCleanup = func(next *readerHandoff) {
		detach()
		if next != nil {
			next.visible = scoped.InView(ui.InViewOptions{})
			resume.Set(next)
		}
	}
	scoped.Key("md-owner-"+strconv.FormatUint(d.ownerGen, 16)).
		Style(s.Width(s.Fill), s.MinWidth(0))

	// Synchronously stop in-flight native reveal ticks when Paused, WindowHidden,
	// or ReduceMotion engages so Timers() drops to 0 without advancing the clock
	// while preserving streaming syntax and historical selection.
	ui.Watch(func() [3]bool {
		return [3]bool{d.readPaused(), winHidden.Get(), d.reducedMotion.Get()}
	}, func(next, prev [3]bool) {
		if !alive {
			return
		}
		if curUpdateReveal != nil {
			curUpdateReveal()
		}
		if prev[1] && !next[1] && restoreFocusRemount {
			restoreFocusRemount = false
			if v := viewSig.Peek(); v != nil && v.Element.Valid() && isCurrentOwner() && !d.isDisabledNow() && !ui.Untrack(c.Root().FocusWithin) {
				v.Element.Focus()
			}
		}
		if next[0] || next[1] || next[2] {
			st.clearPendingAnchor()
			if v := viewSig.Peek(); v != nil && v.Revealed() != nil && !v.Revealed().Peek() {
				captureRetainedSelection(v)
				revealStopEpochSig.Set(revealStopEpochSig.Peek() + 1)
			}
		}
	})

	// Scroll offsets and limits share one signal. Only a change in
	// overflow can alter the gutter reserved for the scrollbar.
	overflow := ui.NewMemo(func() bool { return scroll.MaxY() > 0.5 || scroll.MaxX() > 0.5 })
	themeSyncInit := false
	ui.WatchFunc(func() readerThemeSnapshot {
		return readerThemeSnapshot{
			pres:       presMemo.Get(),
			source:     readCurrentSource(),
			displaySrc: readDisplaySource(),
			streaming:  d.readStreaming(),
			viewport:   d.tableViewport(d.probe.widthSig.Get(), overflow.Get()),
		}
	}, func(snap, prev readerThemeSnapshot) {
		if !alive {
			return
		}
		st.setResolvedTheme(snap.pres.app.Theme)
		if findColorsSig.Peek() != snap.pres.findColors {
			findColorsSig.Set(snap.pres.findColors)
		}
		st.streamingActive = snap.streaming
		if !themeSyncInit {
			themeSyncInit = true
			if previous != nil {
				st.clearOutlineSignals()
			}
			return
		}
		st.fitTables(snap.pres, snap.displaySrc, snap.viewport)
		if hasMountedTheme && (!sameNativeMarkdownTheme(st.effectiveTheme, mountedTheme) ||
			st.needsTableLayout(mountedTheme.TableMaxColumn, snap.pres.customMax)) {
			captureRetainedSelection(viewSig.Peek())
			themeEpochSig.Set(themeEpochSig.Peek() + 1)
		}
		if snap.source != prev.source {
			replaced := !strings.HasPrefix(snap.source, prev.source)
			if replaced {
				sourceReplaceEpoch++
				retainedSelText = ""
				st.clearPendingAnchor()
			} else if st.pendingAnchor != "" {
				anchor := st.pendingAnchor
				srcSnap := snap.source
				c.Post(func() {
					if !alive || st.pendingAnchor != anchor || !strings.HasPrefix(peekCurrentSource(), srcSnap) {
						return
					}
					if v := viewSig.Peek(); v != nil {
						if v.ScrollToAnchor(anchor) {
							st.clearPendingAnchor()
						} else {
							v.ScrollToAnchor("")
						}
					}
				})
			}
			st.resetOutlineSource(snap.source)
			find.sourceChanged(c, snap.source, replaced)
			scheduleOutlineSync()
		}
		if !snap.streaming && st.pendingAnchor != "" {
			anchor := st.pendingAnchor
			anchorSrc := st.pendingAnchorSource
			st.clearPendingAnchor()
			if strings.HasPrefix(snap.source, anchorSrc) {
				c.Post(func() {
					if !alive {
						return
					}
					if v := viewSig.Peek(); v != nil {
						v.ScrollToAnchor(anchor)
						v.ScrollToAnchor("")
					}
				})
			}
		}
	}, nil)

	find.watch(func() {
		if previous.waiting() && seenInView && !d.inView.Peek() && !winHidden.Peek() && !d.effectiveDisabled.Peek() {
			// The previous host may return in this same layout. Let both
			// visibility observations settle before closing the shared bar.
			c.Post(func() {
				if alive && !find.enabled.Peek() {
					find.close(!d.effectiveDisabled.Peek())
				}
			})
			return
		}
		find.close(!d.effectiveDisabled.Peek())
	})

	// Watch TrackHeadings, FocusRail, scroll, motion, and stop conditions.
	type trackingSnap struct {
		trackHeadings bool
		focusRail     bool
		findOn        bool
		hidden        bool
		active        bool
		inView        bool
		disabled      bool
		paused        bool
		reduced       bool
		height        float32
		scrollY       float32
		maxY          float32
		scrolling     bool
	}
	readers.WatchSnapshot(func() trackingSnap {
		iv := d.inView.Get()
		if iv {
			seenInView = true
		}
		return trackingSnap{
			trackHeadings: d.readTrackHeadings(),
			focusRail:     d.readFocusRail(),
			findOn:        d.readFind(),
			hidden:        winHidden.Get(),
			active:        winActive.Get(),
			inView:        iv,
			disabled:      d.effectiveDisabled.Get(),
			paused:        d.readPaused(),
			reduced:       d.reducedMotion.Get(),
			height:        uimath.FiniteNonNegative(d.readHeight()),
			scrollY:       scroll.Y(),
			maxY:          scroll.MaxY(),
			scrolling:     scroll.Scrolling(),
		}
	}, func(next, prev trackingSnap) {
		if !alive {
			return
		}
		// If block-level tracking or Find flips false -> true dynamically and
		// the native view mounted without a Block hook, remount once so blocks
		// register their markers.
		wantBlock := next.trackHeadings || next.focusRail || next.findOn
		if wantBlock && !prevNeedBlock {
			blockEpochSig.Set(blockEpochSig.Peek() + 1)
		}

		// Sync outline tracking & glide cancellation.
		routeHidden := seenInView && !next.inView
		st.outline.boundedH = next.height
		st.outline.reduceMotion = next.reduced
		if next.trackHeadings {
			if next.hidden || routeHidden {
				if routeHidden && !next.hidden {
					st.stopHeadingJumpDeferred(c)
				} else {
					st.stopHeadingJump()
				}
				st.outline.tracking = false
				st.outline.committed = nil
				if st.headingsSig != nil && len(st.headingsSig.Peek()) > 0 {
					st.headingsSig.Set(nil)
				}
			} else {
				st.outline.tracking = true
				if next.disabled || next.paused || next.height <= 0 {
					st.stopHeadingJump()
				} else if st.outline.pinned != "" && next.scrolling && (next.reduced || c.Instant()) {
					scroll.ScrollTo(ui.Untrack(scroll.X), st.outline.target)
				}
				st.syncNavigationHeading()
				if !prev.trackHeadings || prev.hidden || !prev.inView {
					scheduleOutlineSync()
				}
			}
		} else if prev.trackHeadings {
			st.pauseOutline()
		}

		// Sync FocusRail tracking & immediate stop discipline.
		if !next.focusRail || next.hidden || routeHidden {
			st.focusRail.disable(blockSig, rangeSig)
			if !next.hidden && !routeHidden && st.focusRail.overlayEl.Valid() {
				st.focusRail.overlayEl.Repaint()
			}
		} else {
			if next.reduced || !next.active || next.disabled || next.paused {
				st.focusRail.snapIfStopped(blockSig, rangeSig)
			}
			syncRailNow()
			if st.focusRail.overlayEl.Valid() {
				st.focusRail.overlayEl.Repaint()
			}
		}
	})
}

type readerHeaderDeps struct {
	c                *ui.Context
	st               *State
	ownerGen         uint64
	meta             readerHeaderMeta
	readSource       func() string
	sourceDyn        bool
	wrapSig          *ui.Signal[bool]
	findOpenSig      *ui.Signal[bool]
	presMemo         *ui.Memo[*resolvedReaderPresentation]
	reduced          *ui.Memo[bool]
	isDisabledNow    func() bool
	isInactiveNow    func() bool
	hostInactive     ui.Reader[bool]
	isCurrentOwner   func() bool
	sourceClickToken func() any
	ownerActionToken func() any
	readTitle        func() string
	titleDyn         bool
	staticTitle      string
	actions          func()
	onToggleFind     func()
}

func buildMarkdownHeader(d readerHeaderDeps) {
	c := d.c
	hm := d.meta
	ui.Row().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.MinHeight(32),
		s.Padding(0, 0, 16, 0),
		s.Gap(6),
		s.Align(s.Center),
	).Children(func() {
		if hm.hasTitle {
			ui.Icon(icons.FileText()).AccessHidden(true).Style(
				s.Width(14),
				s.Height(14),
				s.NoShrink(true),
				s.Dynamic(func() s.Attr {
					return s.TextColor(d.presMemo.Get().tok.Text.Muted)
				}),
			)
			var titleEl ui.Element
			if d.titleDyn {
				titleEl = ui.Text(d.readTitle).Tooltip(d.readTitle)
			} else {
				titleEl = ui.Text(d.staticTitle).Tooltip(d.staticTitle)
			}
			titleEl.Style(
				s.Grow(1),
				s.MinWidth(0),
				s.SingleLine(true),
				s.Ellipsis("…"),
				s.FontWeight(500),
				s.Dynamic(func() s.Attr {
					tok := d.presMemo.Get().tok
					return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Muted))
				}),
			)
		} else {
			ui.Spacer()
		}

		if hm.hasActions && d.actions != nil {
			ui.Row().Style(s.Gap(4), s.Align(s.Center)).Children(d.actions)
		}

		if hm.enabledFind {
			findBtn := codechrome.QuietTool(
				func() string { return i18n.TextFor(i18n.ResolveLocaleIn(c), "markdownFind", nil) },
				icons.Search(),
			).Checked(d.findOpenSig).Expanded(d.findOpenSig)
			codechrome.StyleActiveToolWhen(findBtn, d.findOpenSig, 0.1)
			attachClickGuard(findBtn, d.isDisabledNow, d.ownerActionToken, d.onToggleFind)
		}

		if hm.controls {
			wrapBtn := codechrome.QuietTool(
				func() string { return i18n.TextFor(i18n.ResolveLocaleIn(c), "markdownWrapCode", nil) },
				icons.WrapText(),
			).Checked(d.wrapSig)
			codechrome.StyleActiveToolWhen(wrapBtn, d.wrapSig, 0.1)
			attachClickGuard(wrapBtn, d.isDisabledNow, d.ownerActionToken, func() {
				if d.isCurrentOwner != nil && !d.isCurrentOwner() {
					return
				}
				d.st.SetWrapCode(!d.wrapSig.Peek())
			})
		}

		if hm.copySource {
			var copyKey ui.Reader[copySourceKey]
			if d.sourceDyn {
				copyKey = ui.NewMemo(func() copySourceKey {
					return copySourceKey{ownerGen: d.ownerGen, source: d.readSource()}
				})
			}
			buildSourceCopyTool(
				c,
				d.st,
				copyKey,
				func() string { return ui.Untrack(d.readSource) },
				d.isDisabledNow,
				d.isInactiveNow,
				d.hostInactive,
				d.sourceClickToken,
				d.reduced,
			)
		}
	})
}

func hasNativeFrontmatterBuilder(src *nativemd.Options) bool {
	if src == nil {
		return false
	}
	f := reflect.ValueOf(src).Elem().FieldByName("frontmatter")
	return f.IsValid() && f.Kind() == reflect.Func && !f.IsNil()
}

func cloneNativeOptions(src *nativemd.Options) *nativemd.Options {
	if src == nil {
		return &nativemd.Options{}
	}
	dst := &nativemd.Options{
		Theme:          src.Theme,
		Extensions:     src.Extensions,
		OnLink:         src.OnLink,
		LinkMenu:       src.LinkMenu,
		Preview:        src.Preview,
		LinkIcon:       src.LinkIcon,
		LinkColor:      src.LinkColor,
		OnTask:         src.OnTask,
		Resolve:        src.Resolve,
		CodeLink:       src.CodeLink,
		Anchor:         src.Anchor,
		AnchorBlock:    src.AnchorBlock,
		LoadImage:      src.LoadImage,
		CodeBlock:      src.CodeBlock,
		Code:           src.Code,
		WrapCode:       src.WrapCode,
		Math:           src.Math,
		InlineMath:     src.InlineMath,
		HTML:           src.HTML,
		Block:          src.Block,
		Reveal:         src.Reveal,
		ShareSelection: src.ShareSelection,
	}
	if hasNativeFrontmatterBuilder(src) {
		dst.EnableFrontmatter()
		dst.Extensions = src.Extensions
	}
	return dst
}
