package codeblock

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uikernel/codeblockcore"
	"github.com/mira-lake/mila-ui/internal/uishared/codechrome"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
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

// CodeBlock displays exact source through a retained, native read-only editor.
// With a nil state, CodeBlock keeps local state until unmount.
// Height is the body viewport; when zero it estimates short logical content up
// to MaxHeight (320 by default). Wrapped extra rows scroll within that viewport.
func CodeBlock[S ui.StringValue](state *State, source S, o Options) ui.Element {
	readSource, reactive, initSource := readers.MemoString(source)
	return mountCodeBlock(state, readSource, reactive, initSource, o)
}

func mountCodeBlock(state *State, readSource func() string, sourceReactive bool, initSource string, o Options) ui.Element {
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
		initSource:        initSource,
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
	initSource        string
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
	app           *resolvedBlockAppearance
	highlightsSeq uint64
	lineNumbers   bool
	collapsed     bool
	reduced       bool
	disabled      bool
	winHidden     bool
	winActive     bool
	inView        bool
	focused       bool
	language      string
	sourceRev     uint64
	locateRev     uint64
}

type editorSyncFingerprint struct {
	theme       *ui.Theme
	syntax      *editor.Theme
	monoFont    string
	labelSize   float32
	language    string
	label       string
	title       string
	locale      string
	wrap        bool
	lineNumbers bool
	focused     bool
	sourceRev   uint64
}

func editorSnapFingerprint(snap blockEditorSyncSnap) editorSyncFingerprint {
	return editorSyncFingerprint{
		theme:       snap.app.app.Theme,
		syntax:      snap.app.syntax,
		monoFont:    snap.app.tok.Typography.MonoFont,
		labelSize:   snap.app.tok.Typography.Label,
		language:    snap.language,
		label:       snap.label,
		title:       snap.title,
		locale:      snap.locale,
		wrap:        snap.wrap,
		lineNumbers: snap.lineNumbers,
		focused:     snap.focused,
		sourceRev:   snap.sourceRev,
	}
}

func mountBlockBody(d blockBodyDeps) {
	c := d.c
	st := d.st
	o := d.opts
	alive := true

	followEnabled := func() bool {
		return ui.Untrack(func() bool { return prop.ReadBool(o.FollowOutput) })
	}

	var atEndSig *ui.Signal[bool]
	applySource := func(nextSrc string, initial bool) bool {
		followOpt := followEnabled()
		if !initial && st.ready {
			curScrollY := ui.Untrack(st.view.ScrollY)
			if curScrollY < st.followScrollY-0.5 && !st.atEnd() {
				st.followLocked = false
				st.pendingFollowEnd = false
			}
		}
		changed := !st.ready || nextSrc != st.source
		follow := followOpt && changed && !st.hasSelection() && st.pendingScrollLine <= 0 && (st.followLocked || st.pendingFollowEnd || st.atEnd())
		if changed {
			st.setSource(nextSrc, followOpt, !initial)
		}
		if initial {
			if follow {
				st.followLocked = true
				st.pendingFollowEnd = true
			} else {
				st.followLocked = followOpt && st.atEnd() && !st.hasSelection() && st.pendingScrollLine <= 0
			}
			st.followScrollY = ui.Untrack(st.view.ScrollY)
			return follow
		}
		if changed {
			st.view.Refresh()
		}
		if follow {
			st.followLocked = true
			if viewH := st.view.ViewportHeight(); viewH > 0 {
				target := codeblockcore.EndScrollY(st.view.LineTop(st.lines), viewH)
				if st.wrap {
					// Keep pendingFollowEnd armed until wrapped rows finish layout.
					st.pendingFollowEnd = true
					if target > ui.Untrack(st.view.ScrollY) {
						st.view.SetScrollY(target)
					}
				} else {
					st.pendingFollowEnd = false
					st.view.SetScrollY(target)
				}
				st.followScrollY = ui.Untrack(st.view.ScrollY)
			} else {
				st.pendingFollowEnd = true
				st.view.ScrollTo(max(0, st.lines-1))
				st.followScrollY = ui.Untrack(st.view.ScrollY)
			}
			if atEndSig != nil {
				atEndSig.Set(true)
			}
			return true
		}
		st.pendingFollowEnd = false
		ae := st.atEnd()
		st.followLocked = followOpt && ae && !st.hasSelection() && st.pendingScrollLine <= 0
		if st.followLocked {
			st.followScrollY = ui.Untrack(st.view.ScrollY)
		}
		if atEndSig != nil {
			atEndSig.Set(ae)
		}
		return false
	}

	// Seed initial source and option highlights synchronously before creating
	// signals or mounting editor.View so Frame 1 layout and panels are ready
	// without owned signal writes during mount.
	initFollow := applySource(d.initSource, true)
	d.initSource = ""
	st.syncOptionHighlights(o.Highlights)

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
	atEndSig = ui.NewSignal(initFollow || st.atEnd())

	st.dockMounts++
	ui.OnCleanup(func() {
		alive = false
		st.dockMounts--
		st.escape = mount.EscapePress{}
	})

	appMemo := newBlockAppearanceMemo(d.parentTokens, st, o, styleSig, colorModeSig)
	localTokens := ui.NewMemoFunc(func() *theme.Tokens {
		return appMemo.Get().tokPtr
	}, nil)
	styleBlockRoot(d.root, o, appMemo, localTokens)

	// Keep State's hostWidth synced with root's observed width for OverlayFindBar.
	rootSize := d.root.Size()
	ui.Watch(func() float32 { return rootSize.Get().Width }, func(w, _ float32) {
		if alive && w > 0 && math.Abs(float64(w-st.hostWidth)) > 0.5 {
			st.setHostWidth(w)
		}
	})

	focusedMemo := ui.NewMemo(func() bool { return d.root.FocusWithin() })
	hoveredMemo := ui.NewMemo(func() bool { return d.hoverHub.Hovered().Get() })
	collapsedMemo := ui.NewMemo(func() bool { return o.Collapsible && collapsedSig.Get() })
	quietToolbarMemo := ui.NewMemo(func() bool { return o.Embedded && !hoveredMemo.Get() && !focusedMemo.Get() })
	showLatestMemo := ui.NewMemo(func() bool { return prop.ReadBool(o.FollowOutput) && !atEndSig.Get() })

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
		}
	}

	var initEditorKey editorSyncFingerprint
	readers.Untrack(func() {
		initSnap := blockEditorSyncSnap{
			app:         appMemo.Peek(),
			language:    prop.ReadText(o.Language),
			label:       prop.ReadText(o.Label),
			title:       prop.ReadText(o.Title),
			locale:      i18n.ResolveLocaleIn(c),
			wrap:        wrapSig.Peek(),
			lineNumbers: lineNumbersSig.Peek(),
			focused:     false,
			sourceRev:   sourceSig.Peek(),
		}
		applyEditorOptions(initSnap, false)
		initEditorKey = editorSnapFingerprint(initSnap)
	})

	var (
		body, viewEl   ui.Element
		panels         *codechrome.PanelParts
		curFindBtn     ui.Element
		allowFindClick func() bool
		paintState     highlightPaintState
		inViewSig      = ui.NewSignal(false)
	)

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
					bodyFocused:    func() bool { return body.FocusWithin() },
					latestFallback: func() ui.Element { return viewEl },
					onJumpLatest: func(restore bool) {
						if restore {
							viewEl.Focus(ui.FocusOptions{PreventScroll: true})
						}
						end := st.view.Buffer.Len()
						st.view.Select(end, end)
						st.scrollToEnd()
						atEndSig.Set(true)
					},
				})
			}

			body, viewEl, panels = mountBlockViewport(blockViewportDeps{
				c:                c,
				st:               st,
				opts:             o,
				wrapSig:          wrapSig,
				sourceSig:        sourceSig,
				wrappedBottomSig: wrappedBottomSig,
				atEndSig:         atEndSig,
				inViewSig:        inViewSig,
				localTokens:      localTokens,
				collapsedMemo:    collapsedMemo,
				isDisabledNow:    d.isDisabledNow,
				followEnabled:    followEnabled,
				paintState:       &paintState,
				alive:            &alive,
			})
		})
		scoped.Key("cb-state").Style(s.Width(s.Fill), s.MinWidth(0))
	})

	bindFindButton(st, o, panels, curFindBtn, allowFindClick, collapsedMemo, d.isDisabledNow, &alive)

	if initFollow {
		st.view.ScrollTo(max(0, st.lines-1))
		st.followScrollY = ui.Untrack(st.view.ScrollY)
	}

	// Install the reactive source watcher only for dynamic source inputs so
	// static string sources skip source watching and direct st.SetSource calls
	// are never overwritten.
	if d.sourceReactive {
		readSource := d.readSource
		sourceWatchSeen := false
		ui.Watch(readSource, func(nextSrc, _ string) {
			if !alive {
				return
			}
			if !sourceWatchSeen {
				sourceWatchSeen = true
				if st.ready && st.source == nextSrc {
					return
				}
			}
			applySource(nextSrc, false)
		})
	}

	// Reactive editor options watch (theme, font, wrap, line numbers, language, label, focus).
	editorWatchSeen := false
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
		if !editorWatchSeen {
			editorWatchSeen = true
			if editorSnapFingerprint(snap) == initEditorKey {
				return
			}
		}
		applyEditorOptions(snap, true)
	}, nil)

	var stepPulse func() bool
	pulseLoop := ui.OnFrame(func(_ ui.Frame) bool {
		if stepPulse == nil {
			return false
		}
		return stepPulse()
	})
	pulseLoop.Stop()

	mountHighlightDriver(highlightDriverDeps{
		c:             c,
		st:            st,
		opts:          o,
		viewEl:        viewEl,
		appMemo:       appMemo,
		highlightsSig: highlightsSig,
		lineNumbers:   lineNumbersSig,
		collapsed:     collapsedMemo,
		reduced:       d.reducedMotion,
		disabled:      d.effectiveDisabled,
		winHidden:     winHidden,
		winActive:     winActive,
		inView:        inViewSig,
		focused:       focusedMemo,
		sourceSig:     sourceSig,
		locateSig:     locateSig,
		isDisabledNow: d.isDisabledNow,
		paintState:    &paintState,
		alive:         &alive,
		setStepPulse:  func(fn func() bool) { stepPulse = fn },
		startPulse:    func() { pulseLoop.Start() },
		stopPulseLoop: func() { pulseLoop.Stop() },
	})

	st.syncPublishedSignals(c, &alive)
}

func styleBlockRoot(root ui.Element, o Options, appMemo *ui.Memo[*resolvedBlockAppearance], localTokens ui.Reader[*theme.Tokens]) {
	if o.Embedded {
		root.Style(
			s.Background(func() s.Color { return appMemo.Get().app.Theme.Background }),
			s.BorderWidth(theme.BorderWidthBase),
			paintutil.BorderHairline(localTokens),
			paintutil.PanelRadius(localTokens),
		)
		return
	}
	root.Style(
		s.Background(func() s.Color { return appMemo.Get().app.Theme.Background }),
		paintutil.CodeFrame(localTokens, false, o.Compact),
	)
}

func bindFindButton(
	st *State,
	o Options,
	panels *codechrome.PanelParts,
	findBtn ui.Element,
	allowFindClick func() bool,
	collapsedMemo *ui.Memo[bool],
	isDisabledNow func() bool,
	alive *bool,
) {
	if !*alive || panels == nil {
		return
	}
	if !o.Controls || o.HideHeader || !findBtn.Valid() {
		panels.Bind(&st.view, ui.Element{}, ui.Element{}, ui.Element{})
		return
	}
	panels.Bind(&st.view, findBtn, ui.Element{}, ui.Element{})
	if allowFindClick == nil {
		return
	}
	// Re-install our guarded OnClick after panels.Bind so Find goes through the
	// same primary-press capture and zero-frame ancestor disabled guard as the
	// rest of the toolbar.
	findBtn.OnClick(func() {
		if !allowFindClick() || !*alive || collapsedMemo.Peek() || isDisabledNow() {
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
	})
}

type blockViewportDeps struct {
	c                *ui.Context
	st               *State
	opts             Options
	wrapSig          *ui.Signal[bool]
	sourceSig        *ui.Signal[uint64]
	wrappedBottomSig *ui.Signal[float64]
	atEndSig         *ui.Signal[bool]
	inViewSig        *ui.Signal[bool]
	localTokens      ui.Reader[*theme.Tokens]
	collapsedMemo    *ui.Memo[bool]
	isDisabledNow    func() bool
	followEnabled    func() bool
	paintState       *highlightPaintState
	alive            *bool
}

func mountBlockViewport(vd blockViewportDeps) (ui.Element, ui.Element, *codechrome.PanelParts) {
	c := vd.c
	st := vd.st
	o := vd.opts
	var (
		viewEl ui.Element
		panels *codechrome.PanelParts
	)

	body := ui.Column().
		Style(s.Width(s.Fill), s.MinWidth(0), s.Overflow(s.Clip)).
		Hidden(vd.collapsedMemo.Get)
	body.Children(func() {
		findSlot := ui.Box().Style(s.MinWidth(0), s.Shrink(0), s.ZIndex(1))
		findSlot.OnKey(func(k ui.KeyEvent) bool {
			if k.Key == ui.KeyG && k.Mods == ui.Ctrl && *vd.alive && !vd.collapsedMemo.Peek() && !vd.isDisabledNow() {
				st.view.Run(editor.GoToLine)
				st.view.Refresh()
				return true
			}
			return false
		})

		viewEl, panels = codechrome.ViewWithPanels(&st.view)
		viewEl.Key("cb-view").Direction(ui.LeftToRight)
		mount.IgnoreInheritedRepeat(viewEl)
		st.escape.Trigger(viewEl, func() bool {
			return st.activeFind != nil || st.activeGoToLine != nil
		})
		inViewReader := viewEl.InView(ui.InViewOptions{})
		ui.Watch(inViewReader.Get, func(iv, _ bool) {
			if *vd.alive {
				vd.inViewSig.Set(iv)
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
			fontSize := vd.localTokens.Get().Typography.Label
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
					vd.localTokens.Get().Shadow.Card.Attr(),
				)
			}
			return s.Width(s.Fill)
		}))

		viewSize := viewEl.Size()
		ui.Watch(func() float32 { return viewSize.Get().Height }, func(h, prev float32) {
			if !*vd.alive || h <= 0 || prev <= 0 || h >= prev || !dockedInFlow.Peek() {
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
				st.view.SetScrollY(ui.Untrack(st.view.ScrollY) + float64(top))
			} else if bottom > h {
				st.view.SetScrollY(ui.Untrack(st.view.ScrollY) + float64(bottom-h))
			}
		})

		findSlot.Children(func() {
			ui.Show(barOpen, func() {
				f := panels.FindBar().Peek()
				if f == nil {
					return
				}
				codechrome.PanelRenderer{
					Generation: func() uint64 {
						if !*vd.alive || vd.collapsedMemo.Peek() || vd.isDisabledNow() {
							return 0
						}
						return 1
					},
					Escape: &st.escape,
				}.DockedFindBar(f, !o.HideHeader && !o.Embedded)
				barSize := findSlot.Size()
				ui.Watch(func() float32 { return barSize.Get().Height }, func(h, _ float32) {
					if *vd.alive && math.Abs(float64(h-barHeightSig.Peek())) > 0.5 {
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
			_ = vd.sourceSig.Get()
			wrap := vd.wrapSig.Get()
			fontSize := vd.localTokens.Get().Typography.Label
			wb := float64(0)
			if codeblockcore.NeedsWrappedHeight(o.Height, compactOrEmbedded, wrap) {
				wb = vd.wrappedBottomSig.Get()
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
		attachGutterHighlightOverlay(c, viewEl, st, panels, vd.paintState, &wrapCache, needsWB, vd.followEnabled, vd.wrappedBottomSig, vd.atEndSig, vd.alive)
	})
	return body, viewEl, panels
}

type highlightDriverDeps struct {
	c             *ui.Context
	st            *State
	opts          Options
	viewEl        ui.Element
	appMemo       *ui.Memo[*resolvedBlockAppearance]
	highlightsSig *ui.Signal[uint64]
	lineNumbers   *ui.Signal[bool]
	collapsed     *ui.Memo[bool]
	reduced       ui.Reader[bool]
	disabled      *ui.Memo[bool]
	winHidden     ui.Reader[bool]
	winActive     ui.Reader[bool]
	inView        *ui.Signal[bool]
	focused       *ui.Memo[bool]
	sourceSig     *ui.Signal[uint64]
	locateSig     *ui.Signal[uint64]
	isDisabledNow func() bool
	paintState    *highlightPaintState
	alive         *bool
	setStepPulse  func(func() bool)
	startPulse    func()
	stopPulseLoop func()
}

func mountHighlightDriver(hd highlightDriverDeps) {
	c := hd.c
	st := hd.st
	o := hd.opts

	var cancelPulseTimer func()
	stopPulse := func() {
		if cancelPulseTimer != nil {
			cancelPulseTimer()
			cancelPulseTimer = nil
		}
		if hd.stopPulseLoop != nil {
			hd.stopPulseLoop()
		}
	}
	ui.OnCleanup(stopPulse)

	highlightSnapMemo := ui.NewMemoFunc(func() *blockHighlightSyncSnap {
		_ = hd.highlightsSig.Get()
		_, seq := st.activeHighlights()
		return &blockHighlightSyncSnap{
			app:           hd.appMemo.Get(),
			highlightsSeq: seq,
			lineNumbers:   hd.lineNumbers.Get(),
			collapsed:     hd.collapsed.Get(),
			reduced:       hd.reduced.Get(),
			disabled:      hd.disabled.Get(),
			winHidden:     hd.winHidden.Get(),
			winActive:     hd.winActive.Get(),
			inView:        hd.inView.Get(),
			focused:       hd.focused.Get(),
			language:      prop.ReadText(o.Language),
			sourceRev:     hd.sourceSig.Get(),
			locateRev:     hd.locateSig.Get(),
		}
	}, func(a, b *blockHighlightSyncSnap) bool {
		if a == b {
			return true
		}
		if a == nil || b == nil {
			return false
		}
		return *a == *b
	})

	var syncHighlights func(snap *blockHighlightSyncSnap, refresh bool)

	// Bind the single mount-scoped FrameLoop callback so syncHighlights and
	// c.After timers only start or stop the existing loop.
	hd.setStepPulse(func() bool {
		if !*hd.alive {
			return false
		}
		curSnap := highlightSnapMemo.Peek()
		if curSnap.collapsed || curSnap.winHidden || !curSnap.inView || !curSnap.winActive || curSnap.disabled || hd.isDisabledNow() || !st.pulse.Active() {
			if !hd.isDisabledNow() {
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
		ranges, seq := st.activeHighlights()
		r := applyCodeHighlights(c.Now(), st, ranges, seq, curSnap.app.hasCustom, curSnap.app.colorMode, curSnap.app.tok, curSnap.app.style, cs, false, false, curSnap.reduced)
		hd.paintState.pulseBase = r.pulseBase
		hd.paintState.pulseLine = r.pulseLine
		hd.paintState.pulseStrength = r.pulseStrength
		if r.changed {
			st.view.Refresh()
		}
		if hd.viewEl.Valid() {
			hd.viewEl.Repaint()
		}
		if r.step.NeedsFrame {
			return true
		}
		if r.step.WakeAfter > 0 {
			cancelPulseTimer = c.After(r.step.WakeAfter, func() {
				cancelPulseTimer = nil
				if *hd.alive {
					syncHighlights(highlightSnapMemo.Peek(), true)
				}
			})
		}
		return false
	})

	syncHighlights = func(snap *blockHighlightSyncSnap, refresh bool) {
		stopPulse()
		effectiveSyntax := resolveEffectiveSyntax(st, snap.app, snap.language, snap.focused)
		contrastSyntax := effectiveSyntax
		ranges, seq := st.activeHighlights()
		maskTrailing := snap.lineNumbers && st.hasTrailingEmptyLine()
		if snap.app.hasCustom && (len(ranges) > 0 || st.pulse.Active() || st.pendingScrollLine > 0 || maskTrailing) {
			resolved := codeHighlightPalette(snap.app.app.Theme, effectiveSyntax, snap.app.parentTok.Surface.Canvas)
			contrastSyntax = &resolved
		}

		paused := !snap.inView || !snap.winActive || snap.disabled
		hidden := snap.collapsed || snap.winHidden
		res := applyCodeHighlights(c.Now(), st, ranges, seq, snap.app.hasCustom, snap.app.colorMode, snap.app.tok, snap.app.style, contrastSyntax, hidden, paused, snap.reduced)

		numInk := contrastSyntax.LineNumber
		if !snap.app.hasCustom && snap.app.style == CodeStyleMila {
			numInk = snap.app.tok.Accent.Blue.Text
		}
		railColor := snap.app.tok.Accent.Blue.Mark
		*hd.paintState = highlightPaintState{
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
			if !hidden && (!paused || res.staticChanged) && hd.viewEl.Valid() {
				hd.viewEl.Repaint()
			}
		} else if refresh && !hidden && !paused && hd.viewEl.Valid() && (res.pulseLine >= 0 || maskTrailing) {
			hd.viewEl.Repaint()
		}

		if paused || hidden || !st.pulse.Active() {
			return
		}
		if res.step.WakeAfter > 0 {
			cancelPulseTimer = c.After(res.step.WakeAfter, func() {
				cancelPulseTimer = nil
				if !*hd.alive {
					return
				}
				syncHighlights(highlightSnapMemo.Peek(), true)
			})
		} else if res.step.NeedsFrame {
			if hd.startPulse != nil {
				hd.startPulse()
			}
		}
	}

	highlightWatchInit := false
	readers.WatchFunc(highlightSnapMemo.Get, func(snap, _ *blockHighlightSyncSnap) {
		if !*hd.alive {
			return
		}
		refresh := highlightWatchInit
		highlightWatchInit = true
		syncHighlights(snap, refresh)
	}, nil)
}
