package markdown

import (
	"strconv"
	"strings"
	"weak"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	nativemd "github.com/egoist/mygo/ui/markdown"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// mountReaderBody owns one outer reader body generation inside mountMarkdownReader.
// Inner native views inside mountMarkdownView may rebuild multiple times while
// preserving this mount's handoff state, subscriptions, and revision counters.
func mountReaderBody(d readerBodyDeps, resume *ui.Signal[*readerHandoff]) {
	st := d.st
	previous := retirePreviousReaderMount(st, d.inView)

	gate := &readerOwnerGate{alive: true, mountGen: d.mountGen}
	findOpenSig := st.findOpenSignal()
	mount.Bind(st, func(st *State) {
		if previous.waiting() && !gate.seenInView {
			previous.reopen = findOpenSig.Peek()
		}
		st.Reset()
	})

	m := newReaderBodyMount(d, gate)
	st.focusRail.bindLoop(m.tracker.shouldStopRail, st.focusBlockSignal(), st.focusRangeSignal())
	m.unbindKey = d.bindKey(d.mountGen, func(k ui.KeyEvent) bool { return m.handleKey(k) })
	ui.OnCleanup(func() { m.detach() })

	scoped := m.buildScopedTree()
	st.activeCleanup = func(next *readerHandoff) {
		m.detach()
		if next != nil {
			next.visible = scoped.InView(ui.InViewOptions{})
			resume.Set(next)
		}
	}
	scoped.Key("md-owner-"+strconv.FormatUint(d.mountGen, 16)).
		Style(s.Width(s.Fill), s.MinWidth(0))

	m.watchRevealStop()
	m.watchPresentationAndSource(previous)
	m.watchFindDeactivation(previous)
	m.watchTrackingAndScroll()
}

// retirePreviousReaderMount hands off State from any still-mounted reader
// before the new generation installs its own markers and callbacks.
func retirePreviousReaderMount(st *State, successorInView ui.Reader[bool]) *readerHandoff {
	if st.activeCleanup == nil {
		return nil
	}
	previous := &readerHandoff{successor: successorInView}
	st.activeCleanup(previous)
	st.find.retire(nil)
	st.focusRail.retire(nil, nil)
	st.clearPendingAnchor()
	st.resetOutlineMount()
	return previous
}

// readerOwnerGate holds scalar liveness and revision stamps shared with narrow
// closures so deferred callbacks never pin the full readerBodyMount scene.
type readerOwnerGate struct {
	alive      bool
	seenInView bool
	mountGen   uint64
	sourceRev  uint64
	docRev     uint64
}

func (g *readerOwnerGate) stamp(rev uint64) uint64 {
	if !g.alive {
		return 0
	}
	return (g.mountGen << 32) ^ rev ^ 1
}

// readerActionGuards caches narrow guard closures shared by header buttons,
// the find bar, and default code-fence copy buttons.
type readerActionGuards struct {
	isCurrentOwner func() bool
	isDisabledNow  func() bool
	isInactiveNow  func() bool
	sourceStamp    func() uint64
	actionStamp    func() uint64
}

func newReaderActionGuards(gate *readerOwnerGate, dis *disabledMonitor, winHidden, inView ui.Reader[bool]) readerActionGuards {
	return readerActionGuards{
		isCurrentOwner: func() bool { return gate.alive },
		isDisabledNow:  func() bool { return dis.sync() },
		isInactiveNow: func() bool {
			return !gate.alive || dis.sync() || winHidden.Peek() || (gate.seenInView && !inView.Peek())
		},
		sourceStamp: func() uint64 { return gate.stamp(gate.sourceRev) },
		actionStamp: func() uint64 { return gate.stamp(gate.docRev) },
	}
}

// readerBodyMount coordinates one mounted reader generation across multiple
// inner native view rebuilds.
type readerBodyMount struct {
	d       readerBodyDeps
	gate    *readerOwnerGate
	guards  readerActionGuards
	tracker *readerGeometryTracker

	winHidden ui.Reader[bool]
	winActive ui.Reader[bool]

	presMemo          ui.Reader[*resolvedReaderPresentation]
	readCurrentSource func() string
	readDisplaySource func() string
	readStreaming     func() bool
	readPaused        func() bool
	readFocusRail     func() bool
	hostInactive      *ui.Memo[bool]
	find              *mountedFind

	blockEpoch      *ui.Signal[uint64]
	themeEpoch      *ui.Signal[uint64]
	revealStopEpoch *ui.Signal[uint64]

	unbindKey       func()
	prevNeedBlock   bool
	mountedTheme    nativemd.Theme
	hasMountedTheme bool
	view            *readerViewState
}

// Native view callbacks share just the state needed across remounts.
type readerViewState struct {
	updateReveal func()
	flow         *flowWindow
	selection    string
	restoreFocus bool
}

func newReaderBodyMount(d readerBodyDeps, gate *readerOwnerGate) *readerBodyMount {
	c, st, o := d.c, d.st, d.o

	_ = st.Scroll()
	_ = st.viewSignal().OwnedWrite()

	winHidden := c.WindowHidden()
	winActive := c.WindowActive()
	guards := newReaderActionGuards(gate, d.dis, winHidden, d.inView)

	readStreaming := func() bool { return gate.alive && prop.ReadBool(o.Streaming) }
	readPaused := func() bool { return !gate.alive || prop.ReadBool(o.Paused) }
	readFocusRail := func() bool { return gate.alive && st.effectiveFocusRail(o.FocusRail) }

	presMemo := d.presentation(&gate.alive)
	initPres := presMemo.Peek()
	st.seedPresentation(initPres)

	readCurrentSource := d.readSource
	if d.sourceDyn {
		readCurrentSource = ui.NewMemo(d.readSource).Get
	}
	initSource := ui.Untrack(readCurrentSource)
	// Keep the last rendered source local to exiting frames so a detached
	// reader never overwrites the successor's cache on State.
	displaySource := st.renderSource(initSource)
	readDisplaySource := func() string {
		if gate.alive {
			displaySource = st.renderSource(readCurrentSource())
		}
		return displaySource
	}

	st.outline.ctx = weak.Make(c)
	st.outline.reducedPeek = func() bool { return d.reducedMotion.Peek() || c.Instant() }
	st.streamingActive = ui.Untrack(readStreaming)
	st.resetOutlineSource(initSource)
	st.outline.tracking = o.TrackHeadings
	st.outline.boundedH = d.boundedH
	st.outline.reduceMotion = d.reducedMotion.Peek()

	var initialViewport tableViewport
	readers.Untrack(func() {
		initialViewport = resolveTableViewport(c, d.width.Peek(), d.boundedH > 0, readFocusRail(), false)
	})
	if d.inline && o.Flow.sizes != nil {
		// A returning row can fit its first tables before the host paints.
		// The first measured width takes precedence if the pane changed.
		st.tableFit.committedW = o.Flow.sizes.width
	}
	st.fitTables(initPres, displaySource, initialViewport)

	hostInactive := ui.NewMemo(func() bool {
		iv := d.inView.Get()
		if iv {
			gate.seenInView = true
		}
		return d.dis.get() || winHidden.Get() || (gate.seenInView && !iv)
	})

	findRequested := func() bool { return o.Find && !readStreaming() && !readPaused() }
	find := &mountedFind{
		st:             st,
		isCurrentOwner: guards.isCurrentOwner,
		enabled: ui.NewMemo(func() bool {
			inactive := hostInactive.Get()
			return findRequested() && !inactive
		}),
		enabledNow: func() bool { return !guards.isInactiveNow() && ui.Untrack(findRequested) },
		canFocus:   func() bool { return !winHidden.Peek() && !d.dis.sync() },
		dir:        d.dirReader,
		viewport:   func() (ui.Element, float32) { return st.outline.viewportEl, d.boundedH },
	}

	return &readerBodyMount{
		d:                 d,
		gate:              gate,
		guards:            guards,
		tracker:           newReaderGeometryTracker(d, gate, winHidden, winActive, readFocusRail, readPaused),
		winHidden:         winHidden,
		winActive:         winActive,
		presMemo:          presMemo,
		readCurrentSource: readCurrentSource,
		readDisplaySource: readDisplaySource,
		readStreaming:     readStreaming,
		readPaused:        readPaused,
		readFocusRail:     readFocusRail,
		hostInactive:      hostInactive,
		find:              find,
		blockEpoch:        ui.NewSignal[uint64](0),
		themeEpoch:        ui.NewSignal[uint64](0),
		revealStopEpoch:   ui.NewSignal[uint64](0),
		view:              &readerViewState{},
	}
}

func (m *readerBodyMount) detach() {
	if !m.gate.alive {
		return
	}
	m.gate.alive = false
	if m.unbindKey != nil {
		m.unbindKey()
		m.unbindKey = nil
	}
	*m.view = readerViewState{}
	m.mountedTheme = nativemd.Theme{}
	m.hasMountedTheme = false
	m.find.field = nil
	m.readDisplaySource = nil
}

// The selection owner and the live tail coincide for a single view.
func (m *readerBodyMount) currentView() (ui.Element, *nativemd.ViewElement) {
	if f := m.view.flow; f != nil {
		return f.el, f.mounted[len(f.sections)-1]
	}
	if v := m.d.st.viewSignal().Peek(); v != nil {
		return v.Element, v
	}
	return ui.Element{}, nil
}

func (m *readerBodyMount) captureRetainedSelection() {
	root, _ := m.currentView()
	if !root.Valid() {
		return
	}
	if parts := selectedTexts(root); len(parts) > 0 {
		if txt := joinSelectedTexts(parts); txt != "" {
			m.view.selection = txt
		}
	}
	if ui.Untrack(root.FocusWithin) {
		m.view.restoreFocus = true
	}
}

func (m *readerBodyMount) handleKey(k ui.KeyEvent) bool {
	if !m.gate.alive {
		return false
	}
	c, st := m.d.c, m.d.st
	st.keyDispatches++
	if m.find.handleKey(c, k) {
		return true
	}
	if k.Key == ui.KeyC && k.Mods == ui.Cmd && m.view.selection != "" && !c.FocusTakesText() {
		root, _ := m.currentView()
		if !root.Valid() || len(selectedTexts(root)) == 0 {
			c.WriteClipboard(m.view.selection)
			return true
		}
	}
	return false
}

func (m *readerBodyMount) buildScopedTree() ui.Element {
	presMemo, parentTokens := m.presMemo, m.d.parentTokens
	return theme.WithAppearance(func() *theme.Appearance { return presMemo.Get().app }, func() {
		container := ui.Column().Style(
			s.Width(s.Fill),
			s.MinWidth(0),
			s.Dynamic(func() s.Attr {
				pres := presMemo.Get()
				if pres.colorMode == codeblock.CodeColorLight || pres.colorMode == codeblock.CodeColorDark {
					return s.Of(
						s.Background(pres.tok.Surface.Canvas),
						s.Radius(parentTokens.Get().Radius.Card),
					)
				}
				return s.Background(s.Transparent)
			}),
		)
		container.Children(func() {
			if !m.d.o.HideHeader {
				m.buildHeaderSlot()
			}
			m.buildFindBarSlot()
			m.buildViewportSection()
		})
	})
}

func (m *readerBodyMount) buildHeaderSlot() {
	c, st, o := m.d.c, m.d.st, m.d.o
	find, guards := m.find, m.guards
	readCurrentSource, sourceDyn, hostInactive := m.readCurrentSource, m.d.sourceDyn, m.hostInactive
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
			sourceDyn:      sourceDyn,
			wrapSig:        st.wrapSignal(),
			findOpenSig:    st.findOpenSignal(),
			isDisabledNow:  guards.isDisabledNow,
			isInactiveNow:  guards.isInactiveNow,
			hostInactive:   hostInactive,
			isCurrentOwner: guards.isCurrentOwner,
			sourceStamp:    guards.sourceStamp,
			actionStamp:    guards.actionStamp,
			title:          o.Title,
			actions:        o.Actions,
			onToggleFind:   func() { find.toggle() },
		})
	})
}

func (m *readerBodyMount) buildFindBarSlot() {
	st, find, guards, mountGen := m.d.st, m.find, m.guards, m.d.mountGen
	ui.DynamicOn(func() uint64 { return find.barKey() }, func(sessGen uint64) {
		if sessGen == 0 {
			find.field = nil
			return
		}
		buildReaderFindBar(findBarDeps{
			st:             st,
			mountGen:       mountGen,
			sessionGen:     sessGen,
			querySig:       st.findQuerySignal(),
			countSig:       st.findCountSignal(),
			currentSig:     st.findCurrentSignal(),
			isDisabledNow:  guards.isDisabledNow,
			isCurrentOwner: guards.isCurrentOwner,
			onMove:         func(delta int) { find.move(delta) },
			onClose:        func(restore bool) { find.close(restore) },
			onFieldMount:   func(f *ui.TextInputElement) { find.field = f },
		})
	})
}

func (m *readerBodyMount) buildViewportSection() {
	st := m.d.st
	scroll := st.Scroll()
	boundedH := m.d.boundedH

	viewportFrame := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0))
	viewportFrame.Children(func() {
		mountView := func() { m.mountMarkdownView() }
		if boundedH > 0 {
			vp := ui.ScrollView().
				TrackScroll(scroll).
				Style(s.Width(s.Fill), s.MinWidth(0), s.Height(boundedH))
			ui.Watch(scrollOverflow(scroll), func(overflow, _ bool) {
				if vp.Valid() {
					vp.KeepScrollbars(overflow)
				}
			})
			mount.ObserveInput(vp, func(ev ui.InputEvent) { st.outlineInput(ev) })
			vp.OnScroll(func(ev ui.ScrollEvent) bool { return st.handleViewportScroll(ev) })
			st.outline.viewportEl = vp
			vp.Children(func() {
				mountView()
				if m.d.o.TrackHeadings {
					ui.Show(func() bool { return scroll.MaxY() > 0.5 }, func() {
						ui.Box().AccessHidden(true).Style(s.Height(max(float32(0), boundedH*0.55)))
					})
				}
			})
		} else {
			st.outline.viewportEl = ui.Element{}
			ui.Column().Style(s.Width(s.Fill), s.MinWidth(0)).Children(mountView)
		}

		m.buildFocusRailOverlay()
	})
}

// watchRevealStop stops in-flight native reveal ticks when Paused,
// WindowHidden, or ReduceMotion engages so Timers() drops to 0 immediately.
func (m *readerBodyMount) watchRevealStop() {
	c, st := m.d.c, m.d.st
	readers.WatchInt(func() int {
		mask := 0
		if m.readPaused() {
			mask |= 1
		}
		if m.winHidden.Get() {
			mask |= 2
		}
		if m.d.reducedMotion.Get() {
			mask |= 4
		}
		return mask
	}, func(next, prev int) {
		if !m.gate.alive {
			return
		}
		if fn := m.view.updateReveal; fn != nil {
			fn()
		}
		if prev&2 != 0 && next&2 == 0 && m.view.restoreFocus {
			m.view.restoreFocus = false
			if root, _ := m.currentView(); root.Valid() && !m.d.dis.sync() && !ui.Untrack(c.Root().FocusWithin) {
				root.Focus(ui.FocusOptions{PreventScroll: true})
			}
		}
		if next != 0 {
			st.clearPendingAnchor()
			if _, v := m.currentView(); v != nil && v.Revealed() != nil && !v.Revealed().Peek() {
				m.captureRetainedSelection()
				m.revealStopEpoch.Set(m.revealStopEpoch.Peek() + 1)
			}
		}
	})
}

func (m *readerBodyMount) watchPresentationAndSource(previous *readerHandoff) {
	c, st := m.d.c, m.d.st
	readDisplaySource := m.readDisplaySource
	findColorsSig := st.findColorsSignal()
	overflow := ui.NewMemo(scrollOverflow(st.Scroll()))

	readers.WatchAny(func() any {
		vp := resolveTableViewport(c, m.d.width.Get(), m.d.boundedH > 0, m.readFocusRail(), overflow.Get())
		vp.hostWidth = normFloat32(vp.hostWidth)
		vp.windowWidth = normFloat32(vp.windowWidth)
		return readerThemeSnapshot{
			pres:       m.presMemo.Get(),
			source:     m.readCurrentSource(),
			displaySrc: readDisplaySource(),
			streaming:  m.readStreaming(),
			viewport:   vp,
		}
	}, func(nextRaw, prevRaw any) {
		if !m.gate.alive {
			return
		}
		snap := nextRaw.(readerThemeSnapshot)
		prev, hasPrev := prevRaw.(readerThemeSnapshot)
		st.setResolvedTheme(snap.pres.app.Theme)
		if *findColorsSig.Peek() != snap.pres.findColors {
			colors := snap.pres.findColors
			findColorsSig.Set(&colors)
		}
		st.streamingActive = snap.streaming
		if !hasPrev {
			if previous != nil {
				st.clearOutlineSignals()
			}
			return
		}
		st.fitTables(snap.pres, snap.displaySrc, snap.viewport)
		if m.hasMountedTheme && (!sameNativeMarkdownTheme(st.effectiveTheme, m.mountedTheme) ||
			st.needsTableLayout(m.mountedTheme.TableMaxColumn, snap.pres.customMax)) {
			m.captureRetainedSelection()
			m.themeEpoch.Set(m.themeEpoch.Peek() + 1)
		}
		if snap.source != prev.source {
			m.handleSourceChange(snap.source, prev.source)
		}
		if !snap.streaming && st.pendingAnchor != "" {
			anchor, anchorSrc := st.pendingAnchor, st.pendingAnchorSource
			st.clearPendingAnchor()
			if strings.HasPrefix(snap.source, anchorSrc) {
				postPendingAnchorEnd(c, m.gate, st, anchor)
			}
		}
	})
}

func (m *readerBodyMount) handleSourceChange(source, prevSource string) {
	st := m.d.st
	m.gate.sourceRev++
	replaced := !strings.HasPrefix(source, prevSource)
	if replaced {
		m.gate.docRev++
		m.view.selection = ""
		st.clearPendingAnchor()
	} else if st.pendingAnchor != "" {
		postPendingAnchorAppend(m.d.c, m.gate, st, m.readCurrentSource, st.pendingAnchor, source)
	}
	st.resetOutlineSource(source)
	m.find.sourceChanged(m.d.c, source, replaced)
	m.tracker.scheduleOutlineSync()
}

func postPendingAnchorAppend(c *ui.Context, gate *readerOwnerGate, st *State, readCurrentSource func() string, anchor, srcSnap string) {
	viewSig := st.viewSignal()
	c.Post(func() {
		if !gate.alive || st.pendingAnchor != anchor || !strings.HasPrefix(ui.Untrack(readCurrentSource), srcSnap) {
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

func postPendingAnchorEnd(c *ui.Context, gate *readerOwnerGate, st *State, anchor string) {
	viewSig := st.viewSignal()
	c.Post(func() {
		if !gate.alive {
			return
		}
		if v := viewSig.Peek(); v != nil {
			v.ScrollToAnchor(anchor)
			v.ScrollToAnchor("")
		}
	})
}

func (m *readerBodyMount) watchFindDeactivation(previous *readerHandoff) {
	c, gate, find, dis := m.d.c, m.gate, m.find, m.d.dis
	inView, winHidden := m.d.inView, m.winHidden
	find.watch(func() {
		if previous.waiting() && gate.seenInView && !inView.Peek() && !winHidden.Peek() && !dis.peek() {
			c.Post(func() {
				if gate.alive && !find.enabled.Peek() {
					find.close(!dis.peek())
				}
			})
			return
		}
		find.close(!dis.peek())
	})
}
