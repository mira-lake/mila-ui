package codeblock

import (
	"math"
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
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// CodeLineRange emphasizes logical lines, numbered from one, inclusively.
// Invalid ranges are ignored. Emphasis is display metadata, not source text.
type CodeLineRange struct {
	// First is the 1-based inclusive starting logical line number.
	First int
	// Last is the 1-based inclusive ending logical line number.
	Last int
}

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
// Disable the block using native Element.Disabled on the returned element or an
// ancestor container, and configure reduced motion via theme.WithReducedMotion
// or motion.Adopt. Update Style, ColorMode, or Highlights dynamically via State
// setters without remounting.
type Options struct {
	// Title sets the header title text.
	Title prop.Text
	// Language sets the declared syntax language (unknown names render as plain text).
	Language prop.Text
	// Label sets the accessible name for the code viewport.
	Label prop.Text
	// Copy shows an explicit original-source copy action in the header.
	Copy bool
	// Collapsible enables collapsing and expanding the code body from the header.
	Collapsible bool
	// Controls adds native find, soft-wrap, and line-number actions to the header.
	Controls bool
	// HideHeader hides the header bar completely.
	HideHeader bool
	// Compact selects the dense header and content-sized viewport layout.
	Compact bool
	// Embedded softens borders and header scale for placement inside an enclosing card.
	Embedded bool
	// FollowOutput follows incoming snapshots while the reader is at the end.
	// Scrolling back or selecting text pauses following. The header then
	// offers a jump to the latest output.
	FollowOutput prop.Bool
	// Height fixes the body viewport height in DIPs when positive.
	Height float32
	// MaxHeight caps automatic body viewport height in DIPs (320 by default).
	MaxHeight float32
	// Style selects the initial syntax palette (override live via State.SetStyle).
	Style CodeStyle
	// ColorMode pins light or dark appearance for this block (override live via State.SetColorMode).
	ColorMode CodeColorMode
	// Theme optionally overrides the native code palette and its chrome roles.
	Theme *editor.Theme
	// Highlights emphasizes 1-based inclusive line ranges (override live via State.SetHighlights).
	Highlights []CodeLineRange
	// Actions builds optional host toolbar items inside the header.
	Actions func()
}

func installToolPressGuard(b ui.Element, isDisabled func() bool) func() bool {
	c := ui.Current()
	var (
		pressed       bool
		suppressClick bool
		suppressSeq   uint64
	)
	b.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			if ev.Button == 0 && (isDisabled == nil || !isDisabled()) {
				pressed = true
				suppressClick = false
			} else {
				pressed = false
				suppressClick = true
			}
		case ui.PointerRelease:
			if ev.Button != 0 {
				pressed = false
				suppressClick = true
				return
			}
			ok := pressed && !suppressClick && (isDisabled == nil || !isDisabled())
			pressed = false
			if !ok {
				suppressClick = true
				suppressSeq++
				seq := suppressSeq
				c.Post(func() {
					if suppressSeq == seq {
						suppressClick = false
					}
				})
			}
		case ui.PointerCancel:
			pressed = false
			suppressClick = false
		}
	})
	return func() bool {
		blocked := suppressClick
		suppressClick = false
		return !blocked && b.Valid() && (isDisabled == nil || !isDisabled())
	}
}

func bindToolClick(b ui.Element, isDisabled func() bool, action func()) {
	allow := installToolPressGuard(b, isDisabled)
	b.OnClick(func() {
		if allow() {
			action()
		}
	})
}

func buildCodeBlockCopyTool(
	c *ui.Context,
	sourceRev *ui.Signal[uint64],
	text func() string,
	isDisabled func() bool,
	readSuffix func() string,
) (ui.Element, ui.Reader[clipboard.Status]) {
	const feedbackDuration = 2 * time.Second
	status := ui.NewSignal(clipboard.Idle).OwnedWrite()
	label := ui.NewMemo(func() string {
		key := "codeBlockCopy"
		switch status.Get() {
		case clipboard.Succeeded:
			key = "codeBlockCopied"
		case clipboard.Failed:
			key = "copyFailed"
		}
		suffix := ""
		if readSuffix != nil {
			suffix = readSuffix()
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
	var b ui.Element
	pendingHost := ui.Box().Style(s.Shrink(0)).DimDisabled(false)
	bStyle := button.Style{
		Variant:  button.Quiet,
		Size:     button.Compact,
		IconOnly: true,
	}
	pendingHost.Children(func() {
		b = button.Button(label, button.Options{Style: bStyle, Icon: glyph.Get}).KeepFocus()
	})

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

	if sourceRev != nil {
		initialized := false
		ui.Watch(sourceRev.Get, func(_, _ uint64) {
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

	bindToolClick(b, isDisabled, start)
	b.Busy(func() bool { return status.Get() == clipboard.Pending })
	pendingHost.Disabled(func() bool { return status.Get() == clipboard.Pending })
	readers.WatchInt(func() int { return int(status.Get()) }, func(next, prev int) {
		if clipboard.Status(prev) == clipboard.Pending && clipboard.Status(next) != clipboard.Pending && restoreFocusPending {
			restoreFocusPending = false
			if !unmounted && !ui.Untrack(c.Root().FocusWithin) && (isDisabled == nil || !isDisabled()) {
				b.Focus()
			}
		}
	})

	return b, status
}

type resolvedBlockAppearance struct {
	app        *theme.Appearance
	syntax     *editor.Theme
	tok        theme.Tokens
	tokPtr     *theme.Tokens
	parentTok  *theme.Tokens
	style      CodeStyle
	colorMode  CodeColorMode
	custom     *editor.Theme
	hasCustom  bool
	nativeSnap ui.Theme
}

// CodeBlock displays exact source through a retained, native read-only editor.
// With a nil state, CodeBlock keeps local state until unmount.
// Height is the body viewport; when zero it estimates short logical content up
// to MaxHeight (320 by default). Wrapped extra rows scroll within that viewport.
func CodeBlock[S ui.StringValue](state *State, source S, o Options) ui.Element {
	var reactive bool
	switch v := any(source).(type) {
	case *ui.Signal[string]:
		reactive = v != nil
	case func() string:
		reactive = v != nil
	}
	return mountCodeBlock(state, readers.StringGetter(source), reactive, o)
}

func mountCodeBlock(state *State, readSource func() string, sourceReactive bool, o Options) ui.Element {
	c := ui.Current()
	st := state
	if st == nil {
		st = &State{}
	}

	root := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Overflow(s.Clip))
	hoverHub := overlay.NewHoverHub()
	root.OnHover(func(on bool) { hoverHub.Dispatch(on) })

	parentTokens := paintutil.ObserveTheme(root)
	if scoped, ok := parentTokens.(paintutil.ScopedTokens); ok {
		parentTokens = scoped.WithPreferences(c)
	}

	watch, _ := paintutil.PassiveCanvas(root, paintutil.WatchDisabledStyle)
	watchSize := watch.Size()
	effectiveDisabled := ui.NewMemo(func() bool {
		return watchSize.Get().Width > 0
	})
	isDisabledNow := func() bool {
		if !root.Valid() {
			return true
		}
		if _, _, laidOut := root.WindowToLocal(0, 0); laidOut {
			return paintutil.DisabledNow(root, watch)
		}
		return false
	}
	reducedMotion := motion.Reduced(false)

	mountBlockBody(blockBodyDeps{
		c:                 c,
		root:              root,
		hoverHub:          hoverHub,
		st:                st,
		opts:              o,
		parentTokens:      parentTokens,
		effectiveDisabled: effectiveDisabled,
		reducedMotion:     reducedMotion,
		isDisabledNow:     isDisabledNow,
		readSource:        readSource,
		sourceReactive:    sourceReactive,
	})

	return root
}

type blockBodyDeps struct {
	c        *ui.Context
	root     ui.Element
	hoverHub *overlay.HoverHub
	st       *State
	opts     Options

	parentTokens      ui.Reader[*theme.Tokens]
	effectiveDisabled *ui.Memo[bool]
	reducedMotion     ui.Reader[bool]
	isDisabledNow     func() bool
	readSource        func() string
	sourceReactive    bool
}

type blockEditorSyncSnap struct {
	app         *resolvedBlockAppearance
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
	app         *resolvedBlockAppearance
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

func mountBlockBody(d blockBodyDeps) {
	c := d.c
	st := d.st
	o := d.opts
	alive := true

	// Seed initial source and view configuration synchronously before creating
	// sourceSig or mounting editor.View so first-frame layout, selection, and
	// RenderFindBar are ready with zero owned signal writes.
	initSource := ui.Untrack(d.readSource)
	initFollowOpt := readers.PeekBool(o.FollowOutput)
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
	styleSig := st.styleSignal()
	colorModeSig := st.colorModeSignal()
	highlightsSig := st.highlightsSignal()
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

	appMemo := ui.NewMemoFunc(func() *resolvedBlockAppearance {
		parentTok := d.parentTokens.Get()
		_ = styleSig.Get()
		_ = colorModeSig.Get()
		style := st.styleOr(o.Style)
		mode := st.colorModeOr(o.ColorMode)
		custom := o.Theme
		app, syntax := st.appearance.ResolveFor(parentTok, style, mode, custom)
		localTok := app.Tokens()
		effStyle := resolveStyleForScheme(style, localTok.SyntaxScheme)
		if custom != nil || effStyle != CodeStyleMila {
			localTok.Text.Muted = app.Theme.TextMuted
		}
		appCopy := app
		var nativeSnap ui.Theme
		if app.Theme != nil {
			nativeSnap = *app.Theme
		}
		res := &resolvedBlockAppearance{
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
		res.tokPtr = &res.tok
		return res
	}, nil)
	localTokens := ui.NewMemoFunc(func() *theme.Tokens {
		return appMemo.Get().tokPtr
	}, nil)

	// Style the outer root frame directly without a double inner wrapper shell.
	if o.Embedded {
		d.root.Style(
			s.Background(func() s.Color { return appMemo.Get().app.Theme.Background }),
			s.BorderWidth(theme.BorderWidthBase),
			paintutil.BorderHairline(localTokens),
			paintutil.PanelRadius(localTokens),
		)
	} else {
		d.root.Style(
			s.Background(func() s.Color { return appMemo.Get().app.Theme.Background }),
			paintutil.CodeFrame(localTokens, false, o.Compact),
		)
	}

	// Keep State's hostWidth synced with root's observed width for OverlayFindBar.
	rootSize := d.root.Size()
	ui.Watch(func() float32 { return rootSize.Get().Width }, func(w, _ float32) {
		if alive && w > 0 && math.Abs(float64(w-st.hostWidth)) > 0.5 {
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
		return o.Collapsible && collapsedSig.Get()
	})
	quietToolbarMemo := ui.NewMemo(func() bool {
		return o.Embedded && !hoveredMemo.Get() && !focusedMemo.Get()
	})
	showLatestMemo := ui.NewMemo(func() bool {
		return prop.ReadBool(o.FollowOutput) && !atEndSig.Get()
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
		if refresh {
			st.setResolvedTheme(snap.app.app.Theme)
			st.view.Refresh()
		} else if st.themeSig != nil && st.themeSig.Peek() != snap.app.app.Theme {
			c.Post(func() {
				if alive {
					st.setResolvedTheme(st.appearance.local.Theme)
				}
			})
		}
	}

	var initEditorSnap blockEditorSyncSnap
	readers.Untrack(func() {
		initEditorSnap = blockEditorSyncSnap{
			app:         appMemo.Peek(),
			language:    prop.ReadText(o.Language),
			label:       prop.ReadText(o.Label),
			title:       prop.ReadText(o.Title),
			locale:      i18n.ResolveLocaleIn(c),
			wrap:        wrapSig.Peek(),
			lineNumbers: lineNumbersSig.Peek(),
			focused:     false,
			sourceRev:   st.revision,
		}
	})
	applyEditorOptions(initEditorSnap, false)

	var (
		viewEl         ui.Element
		panels         *codechrome.PanelParts
		curFindBtn     ui.Element
		allowFindClick func() bool
		paintState     highlightPaintState
		seenInView     bool
		inViewSig      = ui.NewSignal(true)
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
		if o.Controls && !o.HideHeader && curFindBtn.Valid() {
			panels.Bind(&st.view, curFindBtn, ui.Element{}, ui.Element{})
			// Re-install our guarded OnClick after panels.Bind so Find goes
			// through the same primary-press capture and zero-frame ancestor
			// disabled guard as the rest of the toolbar.
			if allowFindClick != nil {
				curFindBtn.OnClick(func() {
					if allowFindClick() {
						toggleFind()
					}
				})
			}
			return
		}
		panels.Bind(&st.view, ui.Element{}, ui.Element{}, ui.Element{})
	}

	var syncHighlights func(snap *blockHighlightSyncSnap, refresh bool)

	d.root.Children(func() {
		scoped := theme.WithAppearance(func() *theme.Appearance { return appMemo.Get().app }, func() {
			if !o.HideHeader {
				curFindBtn, allowFindClick = buildCodeBlockHeader(headerDeps{
					c:              c,
					st:             st,
					opts:           o,
					wrapSig:        wrapSig,
					lineNumbersSig: lineNumbersSig,
					collapsedSig:   collapsedSig,
					sourceSig:      sourceSig,
					localTokens:    localTokens,
					collapsed:      collapsedMemo,
					quietToolbar:   quietToolbarMemo,
					showLatest:     showLatestMemo,
					effectiveDis:   d.effectiveDisabled,
					isDisNow:       d.isDisabledNow,
					onJumpLatest: func() {
						end := st.view.Buffer.Len()
						st.view.Select(end, end)
						st.scrollToEnd()
						atEndSig.Set(true)
					},
				})
			}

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

				compactOrEmbedded := o.Compact || o.Embedded
				heightMemo := ui.NewMemo(func() float32 {
					_ = sourceSig.Get()
					wrap := wrapSig.Get()
					fontSize := localTokens.Get().Typography.Label
					wb := float64(0)
					if codeblockcore.NeedsWrappedHeight(o.Height, compactOrEmbedded, wrap) {
						wb = wrappedBottomSig.Get()
					}
					height, limit, autoHeight := codeblockcore.ViewportHeight(
						o.Height, o.MaxHeight, fontSize, st.view.LineHeight,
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
					s.Height(heightMemo.Get),
				)

				var wrapCache wrapMetricsCache
				needsWB := func() bool {
					return codeblockcore.NeedsWrappedHeight(o.Height, compactOrEmbedded, st.wrap)
				}
				attachGutterHighlightOverlay(c, viewEl, st, panels, &paintState, &wrapCache, needsWB, wrappedBottomSig, atEndSig, &alive)
			})
		})
		scoped.Key("cb-state-"+strconv.FormatUint(st.stateID(), 16)).Style(s.Width(s.Fill), s.MinWidth(0))
	})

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
		st.view.ScrollTo(max(0, st.lines-1))
	}

	// Reactive source & FollowOutput watch. Installed only for dynamic source
	// inputs so static string sources allocate zero effects and direct
	// st.SetSource calls are never reverted.
	if d.sourceReactive {
		srcMemo := ui.NewMemo(d.readSource)
		sourceWatchInit := false
		ui.Watch(srcMemo.Get, func(nextSrc, _ string) {
			if !alive {
				return
			}
			if !sourceWatchInit {
				sourceWatchInit = true
				return
			}
			followOpt := ui.Untrack(func() bool { return prop.ReadBool(o.FollowOutput) })
			changed := !st.ready || nextSrc != st.source
			follow := followOpt && changed && (st.pendingFollowEnd || st.atEnd()) && !st.hasSelection()
			prefix := ""
			if followOpt && changed {
				prefix = codeblockcore.RestoredPrefix(st.source, nextSrc)
			}
			if changed {
				st.setSource(nextSrc, len(prefix), true)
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
	}

	// Reactive editor options watch (theme, font, wrap, line numbers, language, label, focus).
	editorWatchInit := false
	readers.WatchFunc(func() blockEditorSyncSnap {
		return blockEditorSyncSnap{
			app:         appMemo.Get(),
			language:    prop.ReadText(o.Language),
			label:       prop.ReadText(o.Label),
			title:       prop.ReadText(o.Title),
			locale:      i18n.ResolveLocaleIn(c),
			wrap:        wrapSig.Get(),
			lineNumbers: lineNumbersSig.Get(),
			focused:     focusedMemo.Get(),
			sourceRev:   sourceSig.Get(),
		}
	}, func(snap, _ blockEditorSyncSnap) {
		if !alive {
			return
		}
		if !editorWatchInit {
			editorWatchInit = true
			return
		}
		applyEditorOptions(snap, true)
	}, nil)

	// Reactive highlights and locate-pulse driver.
	highlightSnapMemo := ui.NewMemoFunc(func() *blockHighlightSyncSnap {
		_ = highlightsSig.Get()
		return &blockHighlightSyncSnap{
			app:         appMemo.Get(),
			highlights:  slices.Clone(st.highlightsOr(o.Highlights)),
			lineNumbers: lineNumbersSig.Get(),
			collapsed:   collapsedMemo.Get(),
			reduced:     d.reducedMotion.Get(),
			disabled:    d.effectiveDisabled.Get(),
			winHidden:   winHidden.Get(),
			winActive:   winActive.Get(),
			inView:      inViewSig.Get(),
			focused:     focusedMemo.Get(),
			language:    prop.ReadText(o.Language),
			sourceRev:   sourceSig.Get(),
			locateRev:   locateSig.Get(),
		}
	}, nil)

	syncHighlights = func(snap *blockHighlightSyncSnap, refresh bool) {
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
			if refresh && (!paused || res.staticChanged) {
				st.view.Refresh()
			}
			if !hidden && (!paused || res.staticChanged) && viewEl.Valid() {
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
				if curSnap.collapsed || curSnap.winHidden || !curSnap.inView || !curSnap.winActive || curSnap.disabled || d.isDisabledNow() || !st.pulse.Active() {
					pulseLoop = nil
					if !d.isDisabledNow() {
						syncHighlights(curSnap, true)
					}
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
	readers.WatchFunc(highlightSnapMemo.Get, func(snap, _ *blockHighlightSyncSnap) {
		if !alive {
			return
		}
		refresh := highlightWatchInit
		highlightWatchInit = true
		syncHighlights(snap, refresh)
	}, nil)
}

func resolveEffectiveSyntax(st *State, app *resolvedBlockAppearance, language string, focused bool) *editor.Theme {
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
	opts           Options
	wrapSig        *ui.Signal[bool]
	lineNumbersSig *ui.Signal[bool]
	collapsedSig   *ui.Signal[bool]
	sourceSig      *ui.Signal[uint64]
	localTokens    ui.Reader[*theme.Tokens]
	collapsed      *ui.Memo[bool]
	quietToolbar   *ui.Memo[bool]
	showLatest     *ui.Memo[bool]
	effectiveDis   *ui.Memo[bool]
	isDisNow       func() bool
	onJumpLatest   func()
}

func buildCodeBlockHeader(hd headerDeps) (find ui.Element, allowFind func() bool) {
	c := hd.c
	st := hd.st
	o := hd.opts
	readTitle := func() string { return prop.ReadText(o.Title) }
	readLanguage := func() string { return prop.ReadText(o.Language) }

	minH := float32(36)
	padV, padH, gap := float32(4), float32(8), float32(6)
	if o.Compact {
		minH, padV, padH, gap = 26, 1, 5, 4
	} else if o.Embedded {
		minH, padV, padH, gap = 28, 2, 8, 6
	}

	row := ui.Row().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Align(s.Center),
		s.MinHeight(minH),
		s.Padding(padV, padH),
		s.Gap(gap),
	)
	if o.Embedded {
		row.Style(s.Dynamic(func() s.Attr {
			if hd.collapsed.Get() {
				return s.Attr{}
			}
			return s.Of(
				s.BorderWidth(0, 0, theme.BorderWidthBase, 0),
				s.BorderColor(hd.localTokens.Get().Border.Hairline),
			)
		}))
	}

	row.Children(func() {
		if o.Compact {
			buildCompactBlockTitle(hd, readTitle)
		} else if o.Embedded {
			hasTitle := ui.NewMemo(func() bool { return readTitle() != "" })
			ui.Show(hasTitle, func() {
				ui.Text(readTitle).
					Style(
						s.MinWidth(0),
						s.Grow(1),
						s.SingleLine(true),
						s.Ellipsis("…"),
						s.Overflow(s.Clip),
						s.FontWeight(500),
						paintutil.CaptionSize(hd.localTokens),
						paintutil.MutedText(hd.localTokens),
					).
					Tooltip(readTitle)
			}, func() {
				ui.Spacer()
			})
		} else {
			ui.Icon(icons.FileCode()).
				Style(
					s.Width(14),
					s.Height(14),
					s.Shrink(0),
					paintutil.MutedText(hd.localTokens),
				).
				AccessHidden(true)
			hasTitle := ui.NewMemo(func() bool { return readTitle() != "" })
			ui.Show(hasTitle, func() {
				ui.Text(readTitle).
					Style(
						s.MinWidth(0),
						s.Grow(1),
						s.SingleLine(true),
						s.Ellipsis("…"),
						s.Overflow(s.Clip),
						s.FontWeight(500),
						paintutil.BodySize(hd.localTokens),
					).
					Tooltip(readTitle)
			}, func() {
				ui.Spacer()
			})
		}

		showLangMemo := ui.NewMemo(func() bool {
			_ = hd.sourceSig.Get()
			_ = readLanguage()
			if !o.Compact {
				return true
			}
			return o.Controls && st.view.Buffer != nil && st.view.Buffer.Language() != nil
		})
		ui.Show(showLangMemo, func() {
			langLabel := func() string {
				_ = hd.sourceSig.Get()
				optLang := readLanguage()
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
			langSize := paintutil.CaptionSize(hd.localTokens)
			if o.Embedded {
				langSize = paintutil.MicroSize(hd.localTokens)
			}
			ui.Text(langLabel).
				Style(
					s.MaxWidth(90),
					s.MinWidth(0),
					s.SingleLine(true),
					s.Ellipsis("…"),
					s.Overflow(s.Clip),
					langSize,
					paintutil.MutedText(hd.localTokens),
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
						return s.TextColor(hd.localTokens.Get().Text.Muted)
					}
					return s.Attr{}
				}))
			}

			actionTool := func(key string, labelFn func() string, glyph *ui.SVG, active func() bool, action func()) ui.Element {
				fullLabel := func() string {
					return codeblockcore.CompactToolLabel(labelFn(), o.Compact, readTitle())
				}
				b := codechrome.QuietTool(fullLabel, glyph).Key(key)
				if active != nil {
					codechrome.StyleActiveToolWhen(b, active, .1)
				}
				applyQuietTint(b, active)
				if action != nil {
					bindToolClick(b, hd.isDisNow, action)
				}
				return b
			}

			choiceTool := func(key string, labelKey string, glyph *ui.SVG, checked ui.Reader[bool], toggle func()) {
				labelFn := func() string {
					return i18n.TextFor(i18n.ResolveLocaleIn(c), labelKey, nil)
				}
				if !o.Compact {
					actionTool(key, labelFn, glyph, checked.Get, toggle)
					return
				}
				fullLabel := func() string {
					return codeblockcore.CompactToolLabel(labelFn(), true, readTitle())
				}
				b := choiceinput.Checkbox(checked, hd.effectiveDis).
					Key(key).
					Style(s.Align(s.Center), s.Justify(s.Center)).
					KeepFocus().
					Label(fullLabel).
					Tooltip(fullLabel)
				bStyle := button.Style{
					Variant:  button.Quiet,
					Size:     button.Compact,
					IconOnly: true,
				}
				button.StyleButton(b, bStyle)
				codechrome.StyleActiveToolWhen(b, checked.Get, .1)
				applyQuietTint(b, checked.Get)
				button.RenderContent(b, fullLabel, button.Options{Style: bStyle, Icon: func() *ui.SVG { return glyph }})
				bindToolClick(b, hd.isDisNow, toggle)
			}

			if o.Controls {
				findLabel := func() string {
					return i18n.TextFor(i18n.ResolveLocaleIn(c), "codeBlockFind", nil)
				}
				// Isolate collapsed-disabled on find's own wrapper so external disabled
				// flags stay independent from PanelParts.Bind.
				find = actionTool("find", findLabel, icons.Search(), nil, nil).Disabled(hd.collapsed.Get)
				allowFind = installToolPressGuard(find, hd.isDisNow)
			}

			ui.Show(hd.showLatest, func() {
				latestLabel := func() string {
					return i18n.TextFor(i18n.ResolveLocaleIn(c), "codeBlockLatest", nil)
				}
				b := actionTool("latest", latestLabel, icons.ArrowDownToLine(), nil, hd.onJumpLatest)
				b.Tooltip(latestLabel)
			})

			if o.Compact || o.Controls {
				choiceTool("wrap", "codeBlockWrap", icons.WrapText(), hd.wrapSig, func() {
					st.SetWrap(!st.wrap)
				})
			}

			if o.Controls {
				choiceTool("numbers", "codeBlockNumbers", icons.ListOrdered(), hd.lineNumbersSig, func() {
					st.SetLineNumbers(!st.lineNumbers)
				})
			}

			if o.Actions != nil {
				ui.Row().Key("host").Style(s.Gap(2), s.Shrink(0), s.Align(s.Center)).Children(func() {
					o.Actions()
				})
			}

			if o.Copy {
				readSuffix := func() string {
					return codeblockcore.CompactToolSuffix(o.Compact, readTitle())
				}
				b, copyStatus := buildCodeBlockCopyTool(c, hd.sourceSig, func() string { return st.sourceUntracked() }, hd.isDisNow, readSuffix)
				b.Key("copy")
				isSucceeded := func() bool { return copyStatus.Get() == clipboard.Succeeded }
				codechrome.StyleActiveToolWhen(b, isSucceeded, .1)
				b.Style(s.Dynamic(func() s.Attr {
					if copyStatus.Get() == clipboard.Idle && hd.quietToolbar.Get() && !hd.effectiveDis.Get() {
						return s.TextColor(hd.localTokens.Get().Text.Muted)
					}
					return s.Attr{}
				}))
			}

			if o.Collapsible && !o.Compact {
				collapseLabel := func() string {
					key := "codeBlockCollapse"
					if hd.collapsedSig.Get() {
						key = "codeBlockExpand"
					}
					return i18n.TextFor(i18n.ResolveLocaleIn(c), key, nil)
				}
				fullLabel := func() string {
					return codeblockcore.CompactToolLabel(collapseLabel(), o.Compact, readTitle())
				}
				bStyle := button.Style{
					Variant:  button.Quiet,
					Size:     button.Compact,
					IconOnly: true,
				}
				b := button.Button(fullLabel, button.Options{
					Style: bStyle,
					Content: func() {
						ui.Icon(func() *ui.SVG {
							if hd.collapsedSig.Get() {
								return icons.ChevronDown()
							}
							return icons.ChevronUp()
						}).Style(s.Width(14), s.Height(14)).AccessHidden(true)
					},
				}).Key("collapse").KeepFocus()
				applyQuietTint(b, nil)
				bindToolClick(b, hd.isDisNow, func() {
					st.SetCollapsed(!st.collapsed)
				})
			}
		})
	})
	return find, allowFind
}

func buildCompactBlockTitle(hd headerDeps, readTitle func() string) {
	st := hd.st
	if !hd.opts.Collapsible {
		ui.Text(readTitle).
			Style(
				s.Grow(1),
				s.MinWidth(0),
				s.Padding(0, 3),
				s.SingleLine(true),
				s.Ellipsis("…"),
				s.FontWeight(500),
				paintutil.CaptionSize(hd.localTokens),
				paintutil.MutedText(hd.localTokens),
			).
			Tooltip(readTitle)
		return
	}
	b := button.Button(readTitle, button.Options{
		Style: button.Style{
			Variant: button.Quiet,
			Size:    button.Compact,
		},
		Content: func() {
			ui.Show(hd.collapsedSig, func() {
				ui.Icon(icons.ChevronRight()).
					Style(
						s.Width(12),
						s.Height(12),
						s.Shrink(0),
						paintutil.MutedText(hd.localTokens),
					).
					AccessHidden(true)
			}, func() {
				ui.Icon(icons.ChevronDown()).
					Style(
						s.Width(12),
						s.Height(12),
						s.Shrink(0),
						paintutil.MutedText(hd.localTokens),
					).
					AccessHidden(true)
			})
			ui.Text(readTitle).
				Style(
					s.MinWidth(0),
					s.SingleLine(true),
					s.Ellipsis("…"),
					s.FontWeight(500),
					paintutil.CaptionSize(hd.localTokens),
					paintutil.MutedText(hd.localTokens),
				)
		},
	}).
		Key("collapse").
		Role(ui.RoleDisclosure).
		Expanded(func() bool { return !hd.collapsedSig.Get() }).
		Style(s.Grow(1), s.MinWidth(0), s.Padding(0, 3), s.Gap(4), s.Justify(s.Start))
	bindToolClick(b, hd.isDisNow, func() {
		st.SetCollapsed(!st.collapsed)
	})
}
