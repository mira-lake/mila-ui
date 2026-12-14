package markdown

import (
	"math"
	"reflect"
	"strconv"
	"strings"
	"weak"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	nativemd "github.com/egoist/mygo/ui/markdown"
	"github.com/egoist/mygo/ui/markdown/parser"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/uimath"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// MarkdownReaderOptions controls presentation, not transport or persistence.
// Streaming means more source may arrive; State.Revealed never confirms host
// completion. Paused flushes available text without reveal animation while
// preserving streaming syntax. Set it while a retained reader is hidden; it
// does not cancel host work.
//
// Disable the reader using native .Disabled(...) on the returned ui.Element,
// configure reduced motion via ui/motion, and update Style, ColorMode, or
// FocusRail live through State methods without remounting.
type MarkdownReaderOptions struct {
	// Title sets an optional header title displayed above the document.
	Title prop.Text
	// Label sets an accessible name on the native Markdown view.
	Label prop.Text
	// Height sets a fixed bounded scroll viewport height in DIPs. Zero flows with content.
	Height float32
	// BodySize overrides the base prose reading size in DIPs. Zero uses theme ReadingSize.
	BodySize float32
	// Style selects the initial code fence syntax style (update live via State.SetStyle).
	Style codeblock.CodeStyle
	// ColorMode overrides the initial code fence color mode (update live via State.SetColorMode).
	ColorMode codeblock.CodeColorMode
	// Theme supplies an optional mount-time native theme snapshot; zero fields use defaults.
	Theme *nativemd.Theme
	// Streaming reports whether additional source content is still arriving.
	Streaming prop.Bool
	// Paused flushes available text without reveal animation while preserving streaming syntax.
	Paused prop.Bool
	// Controls enables the header code-wrap toggle button.
	Controls bool
	// CopySource enables the header button that copies the exact original Markdown source.
	CopySource bool
	// CopyCode enables per-fence copy actions on rendered code blocks.
	CopyCode bool
	// HideHeader suppresses the header bar while leaving Find shortcuts available.
	HideHeader bool
	// TrackHeadings enables live heading outline measurement via State.Headings.
	TrackHeadings bool
	// FocusRail draws a quiet vertical indicator in the leading margin that
	// tracks the active top-level reading block as the document scrolls.
	// Update live via State.SetFocusRail.
	FocusRail bool
	// Find enables literal visible-text search across rendered content.
	Find bool
	// Actions renders optional caller-provided header controls.
	Actions func()
}

// MarkdownReader composes the native MyGo Markdown view and its code Body,
// keeping selection continuous across prose, lists, tables, and code. Source is
// never formatted or rewritten; display parsing bounds concurrent inline
// delimiter nesting at 64 levels to prevent recursive parser stack exhaustion
// while retaining verbatim source for CopySource. Host callbacks remain on
// state.Native; this component owns state.Native.Theme and installs a fence
// face only when state.Native.CodeBlock is nil.
//
// Passing a nil state uses an element-local fallback State. Inspect State.View,
// State.Revealed, State.Scroll, State.Headings, State.FocusRailBlock, and
// State.FindCount for reactive reader telemetry.
func MarkdownReader[S ui.StringValue](state *State, source S, o MarkdownReaderOptions) ui.Element {
	return mountMarkdownReader(state, readers.StringGetter(source), dynamicSource(source), o)
}

func scrollOverflow(scroll *ui.ScrollState) func() bool {
	return func() bool { return scroll.MaxY() > 0.5 || scroll.MaxX() > 0.5 }
}

func dynamicSource(value any) bool {
	switch v := value.(type) {
	case func() string:
		return v != nil
	case ui.Reader[string]:
		return !readers.IsNil(v)
	}
	return false
}

func mountMarkdownReader(state *State, readSource func() string, sourceDyn bool, o MarkdownReaderOptions) ui.Element {
	c := ui.Current()
	st := state
	if st == nil {
		st = &State{}
	}

	root := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0))
	parentTokens := paintutil.ObserveTheme(root)
	dis := watchDisabled(root)
	width := readerWidth(root)
	dirReader := mount.WatchDirection(c, root)
	inView := root.InView(ui.InViewOptions{})
	reducedMotion := motion.Reduced(false)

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

	d := readerBodyDeps{
		c:             c,
		st:            st,
		o:             o,
		bindKey:       bindKey,
		width:         width,
		parentTokens:  parentTokens,
		dirReader:     dirReader,
		inView:        inView,
		dis:           dis,
		reducedMotion: reducedMotion,
		readSource:    readSource,
		sourceDyn:     sourceDyn,
		boundedH:      uimath.FiniteNonNegative(o.Height),
	}

	root.Children(func() {
		// For may revive a row without calling its builder again. Rebuild
		// just the body when a displaced host is shown again.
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
				st.SetFindOpen(true)
			}
			revive.Set(revive.Peek() + 1)
		})
		var bodyGen uint64
		ui.DynamicOn(revive.Get, func(_ uint64) {
			bodyGen++
			d.mountGen = bodyGen
			mountReaderBody(d, resume)
		})
	})
	return root
}

type readerBodyDeps struct {
	c             *ui.Context
	st            *State
	o             MarkdownReaderOptions
	mountGen      uint64
	bindKey       func(id uint64, fn func(ui.KeyEvent) bool) func()
	width         ui.Reader[float32]
	parentTokens  ui.Reader[*theme.Tokens]
	dirReader     ui.Reader[ui.Direction]
	inView        ui.Reader[bool]
	dis           *disabledMonitor
	reducedMotion ui.Reader[bool]
	readSource    func() string
	sourceDyn     bool
	boundedH      float32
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
	o := d.o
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

	isCurrentOwner := func() bool { return alive }
	isDisabledNow := func() bool { return d.dis.sync() }
	readStreaming := func() bool { return alive && prop.ReadBool(o.Streaming) }
	readPaused := func() bool { return !alive || prop.ReadBool(o.Paused) }
	readFocusRail := func() bool { return alive && st.effectiveFocusRail(o.FocusRail) }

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
		if previous.waiting() && !seenInView {
			previous.reopen = findOpenSig.Peek()
		}
		st.Close()
	})

	st.outline.ctx = weak.Make(c)
	st.outline.reducedPeek = func() bool {
		return d.reducedMotion.Peek() || c.Instant()
	}

	presMemo := d.presentation(&alive)
	initPres := presMemo.Peek()
	st.seedPresentation(initPres)

	readCurrentSource := d.readSource
	if d.sourceDyn {
		m := ui.NewMemo(d.readSource)
		readCurrentSource = m.Get
	}
	peekCurrentSource := func() string { return ui.Untrack(readCurrentSource) }
	initSource := peekCurrentSource()
	displaySource := st.renderSource(initSource)
	readDisplaySource := func() string {
		if alive {
			displaySource = st.renderSource(readCurrentSource())
		}
		return displaySource
	}

	st.streamingActive = ui.Untrack(readStreaming)
	st.resetOutlineSource(initSource)
	st.outline.tracking = o.TrackHeadings
	st.outline.boundedH = d.boundedH
	st.outline.reduceMotion = d.reducedMotion.Peek()

	var initialViewport tableViewport
	readers.Untrack(func() {
		initialViewport = resolveTableViewport(c, d.width.Peek(), d.boundedH > 0, ui.Untrack(readFocusRail), false)
	})
	st.fitTables(initPres, displaySource, initialViewport)

	hostInactiveMemo := ui.NewMemo(func() bool {
		iv := d.inView.Get()
		if iv {
			seenInView = true
		}
		routeHidden := seenInView && !iv
		return d.dis.get() || winHidden.Get() || routeHidden
	})

	isInactiveNow := func() bool {
		routeHidden := seenInView && !d.inView.Peek()
		return !alive || d.dis.sync() || winHidden.Peek() || routeHidden
	}

	var viewportEl ui.Element
	findRequested := func() bool {
		return o.Find && !readStreaming() && !readPaused()
	}
	find := mountedFind{
		st:             st,
		isCurrentOwner: isCurrentOwner,
		enabled: ui.NewMemo(func() bool {
			inactive := hostInactiveMemo.Get()
			return findRequested() && !inactive
		}),
		enabledNow: func() bool { return !isInactiveNow() && ui.Untrack(findRequested) },
		canFocus:   func() bool { return !winHidden.Peek() && !d.dis.sync() },
		dir:        d.dirReader,
		viewport:   func() (ui.Element, float32) { return viewportEl, d.boundedH },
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
		sourceRev           uint64
		docRev              uint64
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
		if parts := selectedTexts(v.Element); len(parts) > 0 {
			if txt := joinSelectedTexts(parts); txt != "" {
				retainedSelText = txt
			}
		}
		if ui.Untrack(v.Element.FocusWithin) {
			restoreFocusRemount = true
		}
	}

	sourceStamp := func() uint64 {
		if !alive {
			return 0
		}
		return (d.mountGen << 32) ^ sourceRev ^ 1
	}
	actionStamp := func() uint64 {
		if !alive {
			return 0
		}
		return (d.mountGen << 32) ^ docRev ^ 1
	}

	shouldStopRailPeek := func() bool {
		if !alive || !ui.Untrack(readFocusRail) || ui.Untrack(readPaused) {
			return true
		}
		if d.reducedMotion.Peek() || c.Instant() || winHidden.Peek() || !winActive.Peek() || d.dis.peek() {
			return true
		}
		if seenInView && !d.inView.Peek() {
			return true
		}
		return false
	}

	st.focusRail.bindLoop(shouldStopRailPeek, blockSig, rangeSig)

	syncRailNow := func() {
		if !alive {
			return
		}
		en := ui.Untrack(readFocusRail)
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
		sy, my, vh := normalizeRailScroll(scroll, viewportEl, d.boundedH)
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

	unbindKey := d.bindKey(d.mountGen, func(k ui.KeyEvent) bool {
		if !alive {
			return false
		}
		st.keyDispatches++
		if find.handleKey(c, k) {
			return true
		}
		if k.Key == ui.KeyC && k.Mods == ui.Cmd && retainedSelText != "" && !c.FocusTakesText() {
			v := viewSig.Peek()
			if v == nil || !v.Element.Valid() || len(selectedTexts(v.Element)) == 0 {
				c.WriteClipboard(retainedSelText)
				return true
			}
		}
		return false
	})

	detach := func() {
		if !alive {
			return
		}
		alive = false
		unbindKey()
		retainedSelText = ""
		find.field = nil
		viewportEl = ui.Element{}
	}
	ui.OnCleanup(detach)

	scoped := theme.WithAppearance(func() *theme.Appearance { return presMemo.Get().app }, func() {
		container := ui.Column().Style(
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

		container.Children(func() {
			if !o.HideHeader {
				mount.KeyedInt(func() int {
					mask := 0
					if prop.ReadText(o.Title) != "" {
						mask |= 1
					}
					if find.enabled.Get() {
						mask |= 2
					}
					return mask
				}, func(mask int) {
					hasTitle := mask&1 != 0
					enabledFind := mask&2 != 0
					if !hasTitle && !o.Controls && !o.CopySource && !enabledFind && o.Actions == nil {
						return
					}
					buildMarkdownHeader(readerHeaderDeps{
						c:              c,
						st:             st,
						hasTitle:       hasTitle,
						enabledFind:    enabledFind,
						controls:       o.Controls,
						copySource:     o.CopySource,
						hasActions:     o.Actions != nil,
						readSource:     readCurrentSource,
						sourceDyn:      d.sourceDyn,
						wrapSig:        wrapSig,
						findOpenSig:    findOpenSig,
						isDisabledNow:  isDisabledNow,
						isInactiveNow:  isInactiveNow,
						hostInactive:   hostInactiveMemo,
						isCurrentOwner: isCurrentOwner,
						sourceStamp:    sourceStamp,
						actionStamp:    actionStamp,
						title:          o.Title,
						actions:        o.Actions,
						onToggleFind:   func() { find.toggle() },
					})
				})
			}

			ui.DynamicOn(func() uint64 { return find.barKey() }, func(sessGen uint64) {
				if sessGen == 0 {
					find.field = nil
					return
				}
				buildReaderFindBar(findBarDeps{
					st:             st,
					mountGen:       d.mountGen,
					sessionGen:     sessGen,
					querySig:       findQuerySig,
					countSig:       st.findCountSignal(),
					currentSig:     findCurrentSig,
					isDisabledNow:  isDisabledNow,
					isCurrentOwner: isCurrentOwner,
					onMove:         func(delta int) { find.move(delta) },
					onClose:        func(restore bool) { find.close(restore) },
					onFieldMount:   func(f *ui.TextInputElement) { find.field = f },
				})
			})

			viewportFrame := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0))
			viewportFrame.Children(func() {
				var (
					lastMountKey readerMountKey
					mountKeyGen  uint64
					hasMountKey  bool
				)
				mountMarkdownView := func() {
					mount.KeyedUint64(func() uint64 {
						cur := readerMountKey{
							ext:              st.Native.Extensions,
							blockEpoch:       blockEpochSig.Get(),
							themeEpoch:       themeEpochSig.Get(),
							revealStopEpoch:  revealStopEpochSig.Get(),
							nativeRev:        nativeRevSig.Get(),
							hasCustomCode:    st.Native.CodeBlock != nil,
							frontmatterBuilt: hasNativeFrontmatterBuilder(&st.Native),
						}
						if !hasMountKey || cur != lastMountKey {
							lastMountKey = cur
							hasMountKey = true
							mountKeyGen++
						}
						return mountKeyGen
					}, func(uint64) {
						if !alive {
							return
						}
						lastOutlineR = ui.Rect{}
						hasRailSnap = false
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

						updateReveal := func() {
							paused := ui.Untrack(readPaused)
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

						// Always install the Block hook when FocusRail may be
						// toggled via State.SetFocusRail or any block tracker is enabled.
						needBlock := st.Native.Block != nil || o.TrackHeadings || o.Find || ui.Untrack(readFocusRail) || st.focusRailSet
						prevNeedBlock = needBlock
						if needBlock {
							hostBlock := st.Native.Block
							viewOpts.Block = func(doc *parser.Document, i int) bool {
								handled := false
								if hostBlock != nil {
									handled = hostBlock(doc, i)
								}
								if !alive {
									return handled
								}
								if ui.Untrack(readFocusRail) || st.focusRailSet {
									st.focusRail.registerMarkdownBlock(doc, i, scheduleRailSync)
								}
								if !handled && o.TrackHeadings {
									st.outline.registerHeading(doc, i, scheduleOutlineSync)
								}
								if !handled && o.Find {
									st.find.registerBlock(
										doc, i, st.Native.Theme,
										func() bool { return find.active() },
										func() int { return findCurrentSig.Peek() },
										func() *nativemd.Theme { return st.Native.Theme },
										func() bool { return d.dirReader.Peek() == ui.RightToLeft },
										func() bool { return wrapSig.Peek() },
										func() bool { return winActive.Peek() },
										func() *theme.Tokens { return &presMemo.Peek().tok },
										scheduleFindSync,
									)
								}
								return handled
							}
						}

						if st.Native.CodeBlock == nil {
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
									if lang != "" || o.CopyCode {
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
												captionEl = ui.Text(i18n.Live(c, "codeBlockPlain"))
											}
											captionEl.Unselectable().Style(
												s.Grow(1),
												s.MinWidth(0),
												s.SingleLine(true),
												s.Ellipsis("…"),
												theme.Style(func(tok *theme.Tokens) s.Attr {
													return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Muted))
												}),
											)
											if o.CopyCode {
												buildFenceCopyButton(
													c,
													st,
													b.Code,
													b.Open,
													isDisabledNow,
													isInactiveNow,
													hostInactiveMemo,
													actionStamp,
													d.reducedMotion,
												)
											}
										})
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

						ui.Watch(wrapSig.Get, func(w, _ bool) {
							viewOpts.WrapCode = w
							st.Native.WrapCode = w
						})

						streamSrc := ui.NewMemo(func() string {
							_ = readPaused()
							_ = winHidden.Get()
							_ = d.reducedMotion.Get()
							updateReveal()
							return readDisplaySource()
						})

						var v *nativemd.ViewElement
						if o.Streaming != nil {
							doneMemo := ui.NewMemo(func() bool { return !readStreaming() })
							v = nativemd.Stream(streamSrc, doneMemo, viewOpts)
						} else {
							v = nativemd.Stream(streamSrc, true, viewOpts)
						}
						viewSig.Set(v)
						st.outline.viewEl = v.Element
						if restoreFocusRemount && !winHidden.Peek() {
							restoreFocusRemount = false
							if alive && !d.dis.sync() {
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
								if readFocusRail() {
									startPad = focusRailGutter
								}
								endPad := float32(0)
								if d.boundedH > 0 && scroll.MaxY() > 0.5 {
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
						mount.BindLabel(v.Element, o.Label)

						v.Element.DrawOver(func(p *ui.Painter, rect ui.Rect) {
							if !alive {
								return
							}
							st.outline.jumpPending = false
							if o.TrackHeadings {
								if rect != lastOutlineR {
									lastOutlineR = rect
									scheduleOutlineSync()
								}
							}
							if ui.Untrack(readFocusRail) && !winHidden.Peek() {
								sy, my, vh := normalizeRailScroll(scroll, viewportEl, d.boundedH)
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

				if d.boundedH > 0 {
					vp := ui.ScrollView().
						TrackScroll(scroll).
						Style(s.Width(s.Fill), s.MinWidth(0), s.Height(d.boundedH))
					ui.Watch(scrollOverflow(scroll), func(overflow, _ bool) {
						if vp.Valid() {
							vp.KeepScrollbars(overflow)
						}
					})
					vp.ObserveInput(func(ev ui.InputEvent) { st.outlineInput(ev) })
					vp.OnScroll(func(ev ui.ScrollEvent) bool { return st.handleViewportScroll(ev) })
					viewportEl = vp
					st.outline.viewportEl = vp
					vp.Children(func() {
						mountMarkdownView()
						if o.TrackHeadings {
							ui.Show(func() bool { return scroll.MaxY() > 0.5 }, func() {
								ui.Box().AccessHidden(true).Style(s.Height(max(float32(0), d.boundedH*0.55)))
							})
						}
					})
				} else {
					viewportEl = ui.Element{}
					st.outline.viewportEl = ui.Element{}
					ui.Column().Style(s.Width(s.Fill), s.MinWidth(0)).Children(mountMarkdownView)
				}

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
					if d.dis.peek() || p.Disabled() {
						col = tok.Disabled.Icon
					}
					rtl := d.dirReader.Peek() == ui.RightToLeft
					sy, _, _ := normalizeRailScroll(scroll, viewportEl, d.boundedH)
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
	scoped.Key("md-owner-"+strconv.FormatUint(d.mountGen, 16)).
		Style(s.Width(s.Fill), s.MinWidth(0))

	// Synchronously stop in-flight native reveal ticks when Paused, WindowHidden,
	// or ReduceMotion engages so Timers() drops to 0 without advancing the clock.
	readers.WatchInt(func() int {
		mask := 0
		if readPaused() {
			mask |= 1
		}
		if winHidden.Get() {
			mask |= 2
		}
		if d.reducedMotion.Get() {
			mask |= 4
		}
		return mask
	}, func(next, prev int) {
		if !alive {
			return
		}
		if curUpdateReveal != nil {
			curUpdateReveal()
		}
		if prev&2 != 0 && next&2 == 0 && restoreFocusRemount {
			restoreFocusRemount = false
			if v := viewSig.Peek(); v != nil && v.Element.Valid() && !d.dis.sync() && !ui.Untrack(c.Root().FocusWithin) {
				v.Element.Focus()
			}
		}
		if next != 0 {
			st.clearPendingAnchor()
			if v := viewSig.Peek(); v != nil && v.Revealed() != nil && !v.Revealed().Peek() {
				captureRetainedSelection(v)
				revealStopEpochSig.Set(revealStopEpochSig.Peek() + 1)
			}
		}
	})

	overflow := ui.NewMemo(scrollOverflow(scroll))
	themeSyncInit := false
	var (
		lastThemeSnap readerThemeSnapshot
		prevThemeSnap readerThemeSnapshot
		themeSnapGen  uint64
		hasThemeSnap  bool
	)
	readers.WatchUint64(func() uint64 {
		cur := readerThemeSnapshot{
			pres:       presMemo.Get(),
			source:     readCurrentSource(),
			displaySrc: readDisplaySource(),
			streaming:  readStreaming(),
			viewport:   resolveTableViewport(c, d.width.Get(), d.boundedH > 0, readFocusRail(), overflow.Get()),
		}
		if !hasThemeSnap || cur != lastThemeSnap {
			prevThemeSnap = lastThemeSnap
			lastThemeSnap = cur
			hasThemeSnap = true
			themeSnapGen++
		}
		return themeSnapGen
	}, func(_, _ uint64) {
		if !alive {
			return
		}
		snap, prev := lastThemeSnap, prevThemeSnap
		st.setResolvedTheme(snap.pres.app.Theme)
		if *findColorsSig.Peek() != snap.pres.findColors {
			colors := snap.pres.findColors
			findColorsSig.Set(&colors)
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
			sourceRev++
			replaced := !strings.HasPrefix(snap.source, prev.source)
			if replaced {
				docRev++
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
	})

	find.watch(func() {
		if previous.waiting() && seenInView && !d.inView.Peek() && !winHidden.Peek() && !d.dis.peek() {
			c.Post(func() {
				if alive && !find.enabled.Peek() {
					find.close(!d.dis.peek())
				}
			})
			return
		}
		find.close(!d.dis.peek())
	})

	type trackingSnap struct {
		focusRail bool
		hidden    bool
		active    bool
		inView    bool
		disabled  bool
		paused    bool
		reduced   bool
		scrollY   float32
		maxY      float32
		scrolling bool
	}
	var (
		lastTrack trackingSnap
		prevTrack trackingSnap
		trackGen  uint64
		hasTrack  bool
	)
	readers.WatchUint64(func() uint64 {
		iv := d.inView.Get()
		if iv {
			seenInView = true
		}
		cur := trackingSnap{
			focusRail: readFocusRail(),
			hidden:    winHidden.Get(),
			active:    winActive.Get(),
			inView:    iv,
			disabled:  d.dis.get(),
			paused:    readPaused(),
			reduced:   d.reducedMotion.Get(),
			scrollY:   scroll.Y(),
			maxY:      scroll.MaxY(),
			scrolling: scroll.Scrolling(),
		}
		if !hasTrack || cur != lastTrack {
			prevTrack = lastTrack
			lastTrack = cur
			hasTrack = true
			trackGen++
		}
		return trackGen
	}, func(_, _ uint64) {
		if !alive {
			return
		}
		next, prev := lastTrack, prevTrack
		wantBlock := o.TrackHeadings || next.focusRail || o.Find
		if wantBlock && !prevNeedBlock {
			blockEpochSig.Set(blockEpochSig.Peek() + 1)
		}

		routeHidden := seenInView && !next.inView
		st.outline.boundedH = d.boundedH
		st.outline.reduceMotion = next.reduced
		if o.TrackHeadings {
			if next.hidden || routeHidden {
				if routeHidden && !next.hidden {
					st.stopHeadingJumpDeferred(c)
				} else {
					st.stopHeadingJump()
				}
				st.outline.tracking = false
				st.outline.committed = nil
				st.publishHeadings(nil)
			} else {
				st.outline.tracking = true
				if next.disabled || next.paused || d.boundedH <= 0 {
					st.stopHeadingJump()
				} else if st.outline.pinned != "" && next.scrolling && (next.reduced || c.Instant()) {
					scroll.ScrollTo(ui.Untrack(scroll.X), st.outline.target)
				}
				st.syncNavigationHeading()
				if prev.hidden || !prev.inView {
					scheduleOutlineSync()
				}
			}
		}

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

// readerWidth publishes root's painted width after layout so the first pass
// uses the window estimate while preserving the last usable width across
// hidden frames.
func readerWidth(root ui.Element) ui.Reader[float32] {
	c := ui.Current()
	width := ui.NewSignal(float32(0)).OwnedWrite()
	probe, ok := paintutil.PassiveLeaf(root, paintutil.ProbeStyle)
	if !ok {
		return width
	}
	var latest float32
	queued := false
	changed := func() bool {
		return latest > 0 && math.Abs(float64(latest-width.Peek())) > 0.5
	}
	publish := func() {
		queued = false
		if root.Valid() && changed() {
			width.Set(latest)
		}
	}
	probe.Draw(func(_ *ui.Painter, _ ui.Rect) {
		if !root.Valid() {
			return
		}
		latest = root.Bounds().W
		if !queued && changed() {
			queued = true
			c.Post(publish)
		}
	})
	return width
}

func selectedTexts(el ui.Element) (parts []ui.SelectedText) {
	readers.Untrack(func() { parts = el.SelectedTexts() })
	return parts
}
