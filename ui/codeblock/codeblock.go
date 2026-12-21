package codeblock

import (
	"math"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uikernel/codeblockcore"
	"github.com/mira-lake/mila-ui/internal/uishared/codechrome"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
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
	reducedMotion := motion.Reduced()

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
		}
	}
	st.dockMounts++
	ui.OnCleanup(func() {
		alive = false
		stopPulse()
		st.dockMounts--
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
		if !alive || collapsedMemo.Peek() || d.isDisabledNow() {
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
		st.view.Refresh()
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
				Style(s.Width(s.Fill), s.MinWidth(0), s.Overflow(s.Clip)).
				Hidden(collapsedMemo.Get)
			body.Children(func() {
				findSlot := ui.Box().Style(s.MinWidth(0), s.Shrink(0), s.ZIndex(1))
				findSlot.OnKey(func(k ui.KeyEvent) bool {
					if k.Key == ui.KeyG && k.Mods == ui.Ctrl && alive && !collapsedMemo.Peek() && !d.isDisabledNow() {
						st.view.Run(editor.GoToLine)
						st.view.Refresh()
						return true
					}
					return false
				})

				viewEl, panels = codechrome.ViewWithPanels(&st.view)
				viewEl.Key("cb-view").Direction(ui.LeftToRight)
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

				barOpen := ui.NewMemo(func() bool {
					f := panels.FindBar().Get()
					return f != nil && st.activeFind == f
				})
				barHeightSig := ui.NewSignal[float32](0).OwnedWrite()
				compactOrEmbedded := o.Compact || o.Embedded
				overlayBar := ui.NewMemo(func() bool {
					if !barOpen.Get() {
						return false
					}
					h := barHeightSig.Get()
					if h <= 0 {
						return false
					}
					fontSize := localTokens.Get().Typography.Label
					return !codeblockcore.DockedFindFits(o.Height, o.MaxHeight, fontSize, st.view.LineHeight, h, compactOrEmbedded)
				})
				dockedInFlow := ui.NewMemo(func() bool {
					return barOpen.Get() && !overlayBar.Get()
				})

				findSlot.Style(s.Dynamic(func() s.Attr {
					if overlayBar.Get() {
						return s.Of(
							s.Position(s.Absolute),
							s.Top(0),
							s.Left(0),
							s.Right(0),
							localTokens.Get().Shadow.Card.Attr(),
						)
					}
					return s.Width(s.Fill)
				}))

				viewSize := viewEl.Size()
				ui.Watch(func() float32 { return viewSize.Get().Height }, func(h, prev float32) {
					if !alive || h <= 0 || prev <= 0 || h >= prev || !dockedInFlow.Peek() {
						return
					}
					if n, _ := st.view.FindMatches(); n <= 0 {
						return
					}
					sel := ui.Untrack(func() editor.Selection { return st.view.Selection() })
					if sel.Anchor == sel.Head {
						return
					}
					start, end := min(sel.Anchor, sel.Head), max(sel.Anchor, sel.Head)
					r0, ok0 := st.view.Rect(start)
					r1, ok1 := st.view.Rect(end)
					if !ok0 || !ok1 {
						return
					}
					top := min(r0.Y, r1.Y)
					bottom := max(r0.Y+r0.H, r1.Y+r1.H)
					if top < 0 {
						st.view.SetScrollY(st.view.ScrollY() + float64(top))
					} else if bottom > h {
						st.view.SetScrollY(st.view.ScrollY() + float64(bottom-h))
					}
				})

				findSlot.Children(func() {
					ui.Show(barOpen, func() {
						f := panels.FindBar().Peek()
						if f == nil {
							return
						}
						bar := codechrome.PanelRenderer{Generation: func() uint64 {
							if !alive || collapsedMemo.Peek() || d.isDisabledNow() {
								return 0
							}
							return 1
						}}.DockedFindBar(f, !o.HideHeader && !o.Embedded)
						barSize := bar.Size()
						ui.Watch(func() float32 { return barSize.Get().Height }, func(h, _ float32) {
							if alive && math.Abs(float64(h-barHeightSig.Peek())) > 0.5 {
								barHeightSig.Set(h)
							}
						})
						ui.OnCleanup(func() {
							if barHeightSig.Peek() != 0 {
								barHeightSig.Set(0)
							}
						})
					})
				})

				type bodyLayout struct {
					restH      float32
					capH       float32
					autoHeight bool
				}
				layoutMemo := ui.NewMemo(func() bodyLayout {
					_ = sourceSig.Get()
					wrap := wrapSig.Get()
					fontSize := localTokens.Get().Typography.Label
					wb := float64(0)
					if codeblockcore.NeedsWrappedHeight(o.Height, compactOrEmbedded, wrap) {
						wb = wrappedBottomSig.Get()
					}
					restH, limit, autoHeight := codeblockcore.ViewportHeight(
						o.Height, o.MaxHeight, fontSize, st.view.LineHeight,
						st.lines, compactOrEmbedded, wb,
					)
					capH := restH
					if autoHeight {
						capH = max(restH, limit)
					}
					return bodyLayout{restH: restH, capH: capH, autoHeight: autoHeight}
				})
				body.Style(s.Dynamic(func() s.Attr {
					lay := layoutMemo.Get()
					if !lay.autoHeight {
						return s.Height(lay.restH)
					}
					if dockedInFlow.Get() {
						return s.MaxHeight(lay.capH)
					}
					h := lay.restH
					if compactOrEmbedded && panels.FindOpen().Get() {
						h = codeblockcore.ExpandHeightForFind(h, lay.capH)
					}
					return s.Height(h)
				}))
				viewEl.Style(
					s.Width(s.Fill),
					s.MinWidth(0),
					s.MinHeight(0),
					s.Dynamic(func() s.Attr {
						lay := layoutMemo.Get()
						if lay.autoHeight && dockedInFlow.Get() {
							return s.Of(s.Basis(lay.restH), s.Grow(1), s.Shrink(1))
						}
						return s.Of(s.Grow(1), s.Shrink(1))
					}),
				)

				var wrapCache wrapMetricsCache
				needsWB := func() bool {
					return codeblockcore.NeedsWrappedHeight(o.Height, compactOrEmbedded, st.wrap)
				}
				attachGutterHighlightOverlay(c, viewEl, st, panels, &paintState, &wrapCache, needsWB, wrappedBottomSig, atEndSig, &alive)
			})
		})
		scoped.Key("cb-state").Style(s.Width(s.Fill), s.MinWidth(0))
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
	}, func(a, b *blockHighlightSyncSnap) bool {
		if a == b {
			return true
		}
		if a == nil || b == nil {
			return false
		}
		return a.app == b.app &&
			slices.Equal(a.highlights, b.highlights) &&
			a.lineNumbers == b.lineNumbers &&
			a.collapsed == b.collapsed &&
			a.reduced == b.reduced &&
			a.disabled == b.disabled &&
			a.winHidden == b.winHidden &&
			a.winActive == b.winActive &&
			a.inView == b.inView &&
			a.focused == b.focused &&
			a.language == b.language &&
			a.sourceRev == b.sourceRev &&
			a.locateRev == b.locateRev
	})

	// Allocate one mount-scoped FrameLoop (initially stopped) so syncHighlights
	// and c.After timers only start or stop the existing loop.
	pulseLoop = ui.OnFrame(func(_ ui.Frame) bool {
		if !alive {
			return false
		}
		curSnap := highlightSnapMemo.Peek()
		if curSnap.collapsed || curSnap.winHidden || !curSnap.inView || !curSnap.winActive || curSnap.disabled || d.isDisabledNow() || !st.pulse.Active() {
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
	pulseLoop.Stop()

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
			if pulseLoop != nil {
				pulseLoop.Start()
			}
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
