package markdown

import (
	"math"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	nativemd "github.com/egoist/mygo/ui/markdown"
	"github.com/egoist/mygo/ui/markdown/parser"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// mountMarkdownView mounts and remounts the inner native Markdown view whenever
// mount-time options, theme/table layout, reveal-stop, or block hooks change.
func (m *readerBodyMount) mountMarkdownView() {
	st := m.d.st
	nativeRevSig := st.nativeRevSignal()
	var (
		lastMountKey readerMountKey
		mountKeyGen  uint64
		hasMountKey  bool
	)
	mount.KeyedUint64(func() uint64 {
		cur := readerMountKey{
			ext:              st.Native.Extensions,
			themeEpoch:       m.themeEpoch.Get(),
			revealStopEpoch:  m.revealStopEpoch.Get(),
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
		m.mountNativeView()
	})
}

func (m *readerBodyMount) mountNativeView() {
	if !m.gate.alive {
		return
	}
	st := m.d.st
	wrapSig := st.wrapSignal()
	readDisplaySource := m.readDisplaySource
	readPaused := m.readPaused
	winHidden, reducedMotion := m.winHidden, m.d.reducedMotion

	m.tracker.hasRailSnap = false

	viewOpts, updateReveal := m.prepareNativeViewOptions()
	m.installBlockHook(viewOpts)
	if st.Native.CodeBlock == nil {
		c, gate, guards := m.d.c, m.gate, m.guards
		presMemo, hostInactive, copyCode, trackFind := m.presMemo, m.hostInactive, m.d.o.CopyCode, m.d.o.Find
		viewOpts.CodeBlock = func(b *nativemd.CodeBlockView) {
			buildDefaultCodeFence(c, st, gate, guards, presMemo, hostInactive, reducedMotion, copyCode, trackFind, viewOpts, b)
		}
	}

	ui.Watch(wrapSig.Get, func(w, _ bool) {
		viewOpts.WrapCode = w
		st.Native.WrapCode = w
	})

	streamSrc := ui.NewMemo(func() string {
		_ = readPaused()
		_ = winHidden.Get()
		_ = reducedMotion.Get()
		updateReveal()
		return readDisplaySource()
	})

	if m.d.inline {
		m.mountInline(streamSrc, viewOpts)
		return
	}
	m.mountSingleView(streamSrc, viewOpts)
}

func (m *readerBodyMount) mountSingleView(streamSrc *ui.Memo[string], viewOpts *nativemd.Options) {
	viewSig := m.d.st.viewSignal()
	readStreaming := m.readStreaming
	doneFn := readers.True
	if m.d.o.Streaming != nil {
		doneMemo := ui.NewMemo(func() bool { return !readStreaming() })
		doneFn = doneMemo.Get
	}
	v := nativemd.Stream(streamSrc.Get, doneFn, viewOpts)

	viewSig.Set(v)
	if m.d.o.Streaming != nil {
		ui.Watch(v.Revealed().Get, func(done, _ bool) {
			if done {
				m.retryAnchor()
			}
		})
	}
	m.bindViewInput(v.Element)
	ui.OnCleanup(func() {
		if viewSig.Peek() == v {
			viewSig.Set(nil)
		}
	})

	m.bindNativeViewElement(v)
}

func (m *readerBodyMount) bindViewInput(root ui.Element) {
	view := m.view
	if view.restoreFocus && !m.winHidden.Peek() {
		view.restoreFocus = false
		if m.gate.alive && !m.d.dis.sync() {
			// Restoring keyboard ownership must not scroll a tall reply
			// back to its first block.
			root.Focus(ui.FocusOptions{PreventScroll: true})
		}
	}
	mount.ObserveInput(root, func(ev ui.InputEvent) {
		if ev.Kind == ui.InputPointerDown {
			view.selection = ""
		}
	})
}

func (m *readerBodyMount) prepareNativeViewOptions() (*nativemd.Options, func()) {
	st := m.d.st
	viewOpts := cloneNativeOptions(&st.Native)
	if st.Native.OnLink != nil {
		viewOpts.OnLink = func(dest string) {
			if fn := st.Native.OnLink; fn != nil {
				fn(dest)
			}
		}
	}
	viewOpts.Theme = &st.effectiveTheme
	m.bindFileLinks(viewOpts)
	m.mountedTheme = st.effectiveTheme
	m.hasMountedTheme = true
	viewOpts.WrapCode = st.wrapSignal().Peek()

	readPaused, winHidden, reducedMotion := m.readPaused, m.winHidden, m.d.reducedMotion
	var soft nativemd.Reveal
	updateReveal := func() {
		if ui.Untrack(readPaused) || winHidden.Peek() || reducedMotion.Peek() {
			viewOpts.Reveal = &markdownStillReveal
			return
		}

		soft = defaultReaderReveal(st.Native.Reveal)
		viewOpts.Reveal = &soft
	}
	updateReveal()
	m.view.updateReveal = updateReveal
	return viewOpts, updateReveal
}

func (m *readerBodyMount) bindFileLinks(o *nativemd.Options) {
	links := m.d.o.FileLinks
	if links == nil || links.FileLabel == nil || links.OnOpen == nil {
		return
	}
	if fromCode := links.CodeTarget; fromCode != nil {
		codeLink := o.CodeLink
		o.CodeLink = func(code string) (string, bool) {
			if dest := fromCode(code); dest != "" && links.FileLabel(dest) != "" {
				return dest, true
			}
			if codeLink != nil {
				return codeLink(code)
			}
			return "", false
		}
	}
	ink := o.Theme.Text
	if !ink.IsSet() || ink.A == 0 {
		ink = s.Palette.Text
	}
	color, preview, onLink := o.LinkColor, o.Preview, o.OnLink
	o.LinkColor = func(dest string) (nativemd.Color, bool) {
		if links.FileLabel(dest) != "" {
			return ink, true
		}
		if color != nil {
			return color(dest)
		}
		return nativemd.Color{}, false
	}
	o.Preview = func(dest string) func(ui.Element) {
		if path := links.FileLabel(dest); path != "" {
			return func(tip ui.Element) {
				tip.Label(path).Style(s.Dynamic(func() s.Attr { return m.presMemo.Get().tok.Recipes.LabelTip }))
				ui.Text(path)
			}
		}
		if preview != nil {
			return preview(dest)
		}
		return nil
	}
	o.OnLink = func(dest string) {
		if !m.gate.alive || m.d.dis.sync() {
			return
		}
		switch {
		case links.FileLabel(dest) != "":
			links.OnOpen(dest)
		case onLink != nil:
			onLink(dest)
		case strings.HasPrefix(dest, "#"):
			if _, view := m.currentView(); view != nil {
				view.ScrollToAnchor(dest)
			}
		case ui.SafeToOpen(dest):
			m.d.c.OpenURL(dest)
		}
	}
}

func (m *readerBodyMount) installBlockHook(viewOpts *nativemd.Options) {
	c, st, o := m.d.c, m.d.st, m.d.o
	gate, tracker, find := m.gate, m.tracker, m.find
	readFocusRail := m.readFocusRail

	canTrackRail := m.d.retained || o.FocusRail
	needBlock := canTrackRail || o.TrackHeadings || o.Find
	if !needBlock {
		return
	}

	hostBlock := st.Native.Block
	scheduleRailSync := func() {
		tracker.scheduleRailSync()
		if o.TrackHeadings {
			tracker.scheduleOutlineSync()
		}
	}
	var (
		scheduleFindSync  func()
		isFindActive      func() bool
		getCurrentOrdinal func() int
		getTheme          func() *nativemd.Theme
		getRTL            func() bool
		getWrapCode       func() bool
		getWinActive      func() bool
		getTokens         func() *theme.Tokens
	)
	if o.Find {
		findCurrentSig := st.findCurrentSignal()
		wrapSig := st.wrapSignal()
		dirReader, winActive, presMemo := m.d.dirReader, m.winActive, m.presMemo
		scheduleFindSync = func() { find.schedule(c) }
		isFindActive = func() bool { return find.paintActive() }
		getCurrentOrdinal = func() int { return findCurrentSig.Peek() }
		getTheme = func() *nativemd.Theme { return st.Native.Theme }
		getRTL = func() bool { return dirReader.Peek() == ui.RightToLeft }
		getWrapCode = func() bool { return wrapSig.Peek() }
		getWinActive = func() bool { return winActive.Peek() }
		getTokens = func() *theme.Tokens { return &presMemo.Peek().tok }
	}

	viewOpts.Block = func(doc *parser.Document, i int) bool {
		if !gate.alive {
			return false
		}
		handled := false
		if hostBlock != nil {
			handled = hostBlock(doc, i)
		}
		if !gate.alive {
			return handled
		}
		if o.TrackHeadings {
			st.focusRail.registerMarkdownBlock(doc, i, scheduleRailSync)
		} else if canTrackRail && doc.Block(i).Parent == 0 {
			ui.Show(readFocusRail, func() {
				if gate.alive {
					st.focusRail.registerMarkdownBlock(doc, i, scheduleRailSync)
				}
			})
		}
		if !handled && o.TrackHeadings {
			tracker.registerHeading(doc, i)
		}
		if !handled && o.Find {
			b := doc.Block(i)
			// Host renderers may replace the entire block with unrelated content.
			if b.Kind == parser.CodeBlock && (st.Native.CodeBlock != nil || viewOpts.Code[b.Language()] != nil) ||
				b.Kind == parser.HTMLBlock && viewOpts.HTML != nil ||
				b.Kind == parser.MathBlock && viewOpts.Math != nil {
				return false
			}
			st.find.registerBlock(
				doc, i, viewOpts.PreserveLineBreaks,
				isFindActive,
				getCurrentOrdinal,
				getTheme,
				getRTL,
				getWrapCode,
				getWinActive,
				getTokens,
				scheduleFindSync,
			)
		}
		return handled
	}
}

func buildDefaultCodeFence(
	c *ui.Context,
	st *State,
	gate *readerOwnerGate,
	guards readerActionGuards,
	presMemo ui.Reader[*resolvedReaderPresentation],
	hostInactive *ui.Memo[bool],
	reducedMotion ui.Reader[bool],
	copyCode, trackFind bool,
	viewOpts *nativemd.Options,
	b *nativemd.CodeBlockView,
) {
	wrapSig := st.wrapSignal()
	lang := b.Language
	srcLine := 0
	if trackFind {
		srcLine = b.SourceLine()
	}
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
		if lang != "" || copyCode {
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
				if copyCode {
					buildFenceCopyButton(
						c,
						st,
						b.Code,
						b.Open,
						guards.isDisabledNow,
						guards.isInactiveNow,
						hostInactive,
						guards.actionStamp,
						reducedMotion,
					)
				}
			})
		}
		ui.DynamicOn(wrapSig.Get, func(wrap bool) {
			viewOpts.WrapCode = wrap
			bodyEl := b.Body()
			if gate.alive && trackFind {
				st.find.registerCodeBody(srcLine, bodyEl)
			}
		})
	})
}

func (m *readerBodyMount) bindNativeViewElement(v *nativemd.ViewElement) {
	st := m.d.st
	trackHeadings, boundedH := m.d.o.TrackHeadings, m.d.boundedH
	gate, tracker, find := m.gate, m.tracker, m.find
	presMemo, dirReader := m.presMemo, m.d.dirReader
	winHidden, winActive := m.winHidden, m.winActive
	readFocusRail := m.readFocusRail
	scroll, wrapSig, findCurrentSig := st.Scroll(), st.wrapSignal(), st.findCurrentSignal()

	v.Element.Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Dynamic(func() s.Attr {
			pres := presMemo.Get()
			rtl := dirReader.Get() == ui.RightToLeft
			startPad := float32(0)
			if readFocusRail() {
				startPad = focusRailGutter
			}
			endPad := float32(0)
			if boundedH > 0 && scroll.MaxY() > 0.5 {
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
	mount.BindLabel(v.Element, m.d.o.Label)

	if trackHeadings {
		readers.WatchUint64(func() uint64 {
			sz := v.Element.Size().Get()
			return uint64(math.Float32bits(sz.Width+0))<<32 | uint64(math.Float32bits(sz.Height+0))
		}, func(packed, _ uint64) {
			if math.Float32frombits(uint32(packed)) > 0 {
				tracker.scheduleOutlineSync()
			}
		})
	}

	v.Element.DrawOver(func(p *ui.Painter, rect ui.Rect) {
		if !gate.alive {
			return
		}
		st.outline.jumpPending = false
		if v.Element.Valid() && ui.Untrack(readFocusRail) && !winHidden.Peek() {
			if tracker.railNeedsSync(v.Element.Bounds()) {
				tracker.scheduleRailSync()
			}
		}
		if find.paintActive() && len(st.find.overlayEntries) > 0 {
			ptok := presMemo.Peek().tok
			tok := paintutil.WindowTokens(p, &ptok, winActive.Peek())
			st.find.paintOverlayBlocks(
				p, clipRect(rect, viewportBounds(st.outline.viewportEl, rect)), findCurrentSig.Peek(), findColorsFor(tok),
				st.Native.Theme, dirReader.Peek() == ui.RightToLeft, wrapSig.Peek(),
			)
		}
	})
}
