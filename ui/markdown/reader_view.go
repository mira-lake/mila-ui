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
		viewOpts.CodeBlock = func(b *nativemd.CodeBlockView) { m.buildDefaultCodeFence(viewOpts, b) }
	}

	ui.Watch(wrapSig.Get, func(w, _ bool) {
		viewOpts.WrapCode = w
	})

	streamSrc := ui.NewMemo(func() renderedSource {
		_ = readPaused()
		_ = winHidden.Get()
		_ = reducedMotion.Get()
		snap := readDisplaySource()
		updateReveal(snap.revealWhole)
		return snap
	})

	if m.d.inline {
		m.mountInline(streamSrc, viewOpts)
		return
	}
	m.mountSingleView(streamSrc, viewOpts)
}

func (m *readerBodyMount) mountSingleView(streamSrc *ui.Memo[renderedSource], viewOpts *nativemd.Options) {
	viewSig := m.d.st.viewSignal()
	readStreaming := m.readStreaming
	doneFn := readers.True
	if m.d.o.Streaming != nil {
		doneMemo := ui.NewMemo(func() bool { return !readStreaming() || streamSrc.Get().revealWhole })
		doneFn = doneMemo.Get
	}
	v := nativemd.Stream(func() string { return streamSrc.Get().text }, doneFn, viewOpts)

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

// Prepare the Tab position only for a handoff. A focusable container
// would also capture clicks and arrow navigation in the surrounding row.
func readerFocusTarget(root ui.Element) ui.Element {
	return root.TabStop(false).FocusRing(false)
}

func (m *readerBodyMount) bindViewInput(root ui.Element) {
	if m.d.o.Find || m.d.o.CopyCode {
		mount.IgnoreInheritedRepeat(root)
	}
	if m.d.o.Find {
		m.find.escape.Bind(root)
	}

	view := m.view
	m.watchTableFit(root)
	if view.flow != nil || !m.d.st.Native.ShareSelection {
		m.followSelection(root)
	}
	drag := mount.SelectionDrag()
	var dragging bool
	ui.Watch(func() bool {
		return m.winActive.Get() && root.Selecting() && root.FocusWithin()
	}, func(pressed, _ bool) {
		if !pressed {
			return
		}
		// A double click already selects a word at press time. Wait for
		// the pointer to extend the range before suspending follow.
		initial := selectedTexts(root)
		ui.Watch(func() bool {
			if dragging {
				return true
			}
			parts := root.SelectedTexts()
			return len(parts) > 0 && (len(parts) != len(initial) ||
				parts[0].Element != initial[0].Element || parts[0].Start != initial[0].Start ||
				parts[len(parts)-1].End != initial[len(initial)-1].End)
		}, func(moved, _ bool) {
			if moved {
				dragging = true
				drag.Set(root)
			}
		})
		ui.OnCleanup(func() {
			if !dragging {
				return
			}
			dragging = false
			// Row retirement can also release focus inside virtual layout.
			m.d.c.Post(func() {
				if !dragging && drag.Peek() == root {
					drag.Set(ui.Element{})
				}
			})
		})
	})
	if view.restoreFocus && !m.winHidden.Peek() {
		view.restoreFocus = false
		if m.gate.alive && !m.d.dis.sync() {
			// Restoring keyboard ownership must not scroll a tall reply
			// back to its first block.
			root.Focus(ui.FocusOptions{PreventScroll: true})
		}
	}
	// Native task rows can survive a source replacement. Record each press
	// on the view because the native checkbox owns its click handler.
	tasks := m.d.st.Native.OnTask != nil
	var pointer, space uint64
	mount.ObserveInput(root, func(ev ui.InputEvent) {
		if ev.Kind == ui.InputPointerDown {
			view.selection = ""
			view.press.X, view.press.Y = root.LocalToWindow(ev.X, ev.Y)
		}
		view.extending = false
		if ev.Kind == ui.InputKeyDown && ev.Mods&ui.Shift != 0 {
			switch ev.Key {
			case ui.KeyLeft, ui.KeyRight, ui.KeyUp, ui.KeyDown, ui.KeyHome, ui.KeyEnd:
				view.extending = true
			}
		}
		if !tasks {
			return
		}
		view.taskRelease = 0
		switch ev.Kind {
		case ui.InputPointerDown:
			if ev.Button == 0 {
				pointer = m.guards.actionStamp()
			}
		case ui.InputPointerUp:
			if ev.Button == 0 {
				view.taskRelease, pointer = pointer, 0
			}
		case ui.InputKeyDown:
			if ev.Key == ui.KeySpace && !ev.Repeat {
				space = m.guards.actionStamp()
			}
		case ui.InputKeyUp:
			if ev.Key == ui.KeySpace {
				view.taskRelease, space = space, 0
			}
		}
		if view.taskRelease != 0 {
			m.d.c.Post(func() { view.taskRelease = 0 })
		}
	})
}

func (m *readerBodyMount) prepareNativeViewOptions() (*nativemd.Options, func(bool)) {
	st := m.d.st
	viewOpts := cloneNativeOptions(&st.Native)
	viewOpts.Theme = &st.effectiveTheme
	viewOpts.Anchor = freezeReaderValue(m.gate, viewOpts.Anchor)
	if lookup := viewOpts.AnchorBlock; lookup != nil {
		gate := m.gate
		viewOpts.AnchorBlock = func(doc *parser.Document, name string) int {
			if !gate.alive || name == "" {
				return -1
			}
			return lookup(doc, name)
		}
	}
	links := m.bindFileLinks(viewOpts)
	viewOpts.LinkColor = freezeResolver(m.gate, viewOpts.LinkColor)
	viewOpts.Resolve = freezeResolver(m.gate, viewOpts.Resolve)
	viewOpts.CodeLink = freezeResolver(m.gate, viewOpts.CodeLink)
	viewOpts.LinkIcon = m.gate.inlineObject(viewOpts.LinkIcon)
	viewOpts.InlineMath = m.gate.inlineObject(viewOpts.InlineMath)
	if task := viewOpts.OnTask; task != nil {
		viewOpts.OnTask = func(line int, checked bool) {
			stamp := m.view.taskRelease
			if !m.d.dis.sync() && m.gate.alive && (stamp == 0 || stamp == m.guards.actionStamp()) {
				task(st.sourceLine(line), checked)
			}
		}
	}
	viewOpts.OnLink = func(dest string) bool {
		if m.d.dis.sync() || !m.gate.alive {
			return true
		}
		if links != nil && links.FileLabel(dest) != "" {
			links.OnOpen(dest)
			return true
		}
		local := strings.HasPrefix(dest, "#")
		if fn := st.Native.OnLink; fn != nil {
			v, rev, doc := st.viewSignal().Peek(), st.anchorRev, m.gate.docRev
			if fn(dest) || m.d.dis.sync() || !m.gate.alive {
				return true
			}
			if local && (st.viewSignal().Peek() != v || st.anchorRev != rev || m.gate.docRev != doc) {
				return true
			}
		}
		if local && st.viewSignal().Peek() != nil {
			if st.Native.AnchorBlock == nil && m.followHeading(dest) {
				return true
			}
			st.ScrollToAnchor(dest)
			return true
		}
		return false
	}
	m.mountedTheme = st.effectiveTheme
	m.hasMountedTheme = true

	readPaused, winHidden, reducedMotion := m.readPaused, m.winHidden, m.d.reducedMotion
	var soft nativemd.Reveal
	updateReveal := func(whole bool) {
		if whole || ui.Untrack(readPaused) || winHidden.Peek() || reducedMotion.Peek() {
			viewOpts.Reveal = &markdownStillReveal
			return
		}

		soft = defaultReaderReveal(st.Native.Reveal)
		viewOpts.Reveal = &soft
	}
	updateReveal(st.revealWhole)
	m.view.updateReveal = func() { updateReveal(st.revealWhole) }
	return viewOpts, updateReveal
}

// Native rechecks every resolved link on signal changes. Preserve each
// answer through exit so this last check cannot invalidate the paragraph.
func freezeResolver[K comparable, V any](gate *readerOwnerGate, read func(K) (V, bool)) func(K) (V, bool) {
	if read == nil {
		return nil
	}
	last := make(map[K]V)
	var rev uint64
	return func(key K) (V, bool) {
		if !gate.alive {
			v, ok := last[key]
			return v, ok
		}
		if rev != gate.sourceRev {
			clear(last)
			rev = gate.sourceRev
		}
		v, ok := read(key)
		if ok {
			last[key] = v
		} else {
			delete(last, key)
		}
		return v, ok
	}
}

func (g *readerOwnerGate) inlineObject(read func(string, float32) (nativemd.InlineObject, bool)) func(string, float32) (nativemd.InlineObject, bool) {
	if read == nil {
		return nil
	}
	return func(text string, size float32) (nativemd.InlineObject, bool) {
		if !g.alive {
			return nativemd.InlineObject{}, false
		}
		return read(text, size)
	}
}

func (m *readerBodyMount) bindFileLinks(o *nativemd.Options) *FileLinks {
	links := m.d.o.FileLinks
	if links == nil || links.FileLabel == nil || links.OnOpen == nil {
		return nil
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
	color, preview := o.LinkColor, o.Preview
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
		if !m.gate.alive {
			return nil
		}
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
	return links
}

func (m *readerBodyMount) installBlockHook(viewOpts *nativemd.Options) {
	st, o := m.d.st, &m.d.o
	gate, tracker := m.gate, m.tracker
	readFocusRail := m.readFocusRail

	canTrackRail := m.d.retained || o.FocusRail
	trackTargets := !m.d.inline && m.d.boundedH > 0
	trackTables := !m.d.inline && !st.Native.ShareSelection
	needBlock := canTrackRail || o.TrackHeadings || o.Find || trackTargets || trackTables && len(st.tableFit.cols) > 0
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
		if !handled && (o.TrackHeadings || trackTargets && doc.Block(i).Parent == 0) {
			tracker.registerHeading(doc, i)
		}
		if !handled && trackTables && doc.Block(i).Kind == parser.Table {
			if m.view.tables == nil {
				m.view.tables = make(map[ui.Element]struct{})
			}
			table := readerCanvas()
			m.view.tables[table] = struct{}{}
			ui.OnCleanup(func() { delete(m.view.tables, table) })
		}
		if !handled && o.Find {
			b := doc.Block(i)
			// Host renderers may replace the entire block with unrelated content.
			if b.Kind == parser.CodeBlock && (st.Native.CodeBlock != nil || viewOpts.Code[b.Language()] != nil) ||
				b.Kind == parser.HTMLBlock && viewOpts.HTML != nil ||
				b.Kind == parser.MathBlock && viewOpts.Math != nil {
				return false
			}
			m.registerFindBlock(doc, i, viewOpts.PreserveLineBreaks)
		}
		return handled
	}
}

func (m *readerBodyMount) buildDefaultCodeFence(viewOpts *nativemd.Options, b *nativemd.CodeBlockView) {
	c, st := m.d.c, m.d.st
	copyCode := m.d.o.CopyCode
	wrapSig := st.wrapSignal()
	lang := b.Language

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
				th := m.presMemo.Get().theme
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
					btn := buildFenceCopyButton(
						c,
						st,
						b.Code,
						b.Open,
						m.guards.isDisabledNow,
						m.guards.isInactiveNow,
						m.hostInactive,
						m.guards.actionStamp,
						m.d.reducedMotion,
					)
					handoff := mount.HandoffOnRemoval{PreventScroll: true, Candidates: func() []ui.Element {
						if m.guards.isInactiveNow() {
							return nil
						}
						if f := m.find.field; f != nil && f.Valid() && m.find.active() {
							return []ui.Element{f.Element}
						}
						root, _ := m.currentView()
						return []ui.Element{readerFocusTarget(root)}
					}}
					handoff.Watch(btn)
				}
			})
		}
		ui.DynamicOn(wrapSig.Get, func(wrap bool) {
			viewOpts.WrapCode = wrap
			bodyEl := b.Body()
			if m.view.codeBodies == nil {
				m.view.codeBodies = make(map[ui.Element]struct{})
			}
			m.view.codeBodies[bodyEl] = struct{}{}
			ui.OnCleanup(func() { delete(m.view.codeBodies, bodyEl) })
			if m.gate.alive && m.d.o.Find {
				st.find.registerCodeBody(b.SourceLine, bodyEl)
			}
		})
	})
}

func (m *readerBodyMount) bindNativeViewElement(v *nativemd.ViewElement) {
	st := m.d.st
	v.Element.Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Dynamic(func() s.Attr {
			pres := m.presMemo.Get()
			rtl := m.d.dirReader.Get() == ui.RightToLeft
			startPad := float32(0)
			if m.readFocusRail() {
				startPad = focusRailGutter
			}
			endPad := float32(0)
			if m.d.boundedH > 0 && st.Scroll().MaxY() > 0.5 {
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

	if m.d.o.TrackHeadings {
		readers.WatchUint64(func() uint64 {
			sz := v.Element.Size().Get()
			return uint64(math.Float32bits(sz.Width+0))<<32 | uint64(math.Float32bits(sz.Height+0))
		}, func(packed, _ uint64) {
			if math.Float32frombits(uint32(packed)) > 0 {
				m.tracker.scheduleOutlineSync()
			}
		})
	}

	v.Element.DrawOver(func(p *ui.Painter, rect ui.Rect) {
		if !m.gate.alive {
			return
		}
		st.outline.jumpPending = false
		if v.Element.Valid() && ui.Untrack(m.readFocusRail) && !m.winHidden.Peek() {
			if m.tracker.railNeedsSync(v.Element.Bounds()) {
				m.tracker.scheduleRailSync()
			}
		}
		if m.find.paintActive() && len(st.find.overlayEntries) > 0 {
			ptok := m.presMemo.Peek().tok
			tok := paintutil.WindowTokens(p, ptok, m.winActive.Peek())
			if vp := st.outline.viewportEl; vp.Valid() {
				rect = rect.Intersect(vp.Bounds())
			}
			st.find.paintOverlayBlocks(
				p, rect, st.findCurrentSignal().Peek(), tok,
				st.Native.Theme, m.d.dirReader.Peek() == ui.RightToLeft, st.wrapSignal().Peek(),
			)
		}
	})
}
