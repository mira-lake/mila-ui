package markdown

import (
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	nativemd "github.com/egoist/mygo/ui/markdown"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/themerecipe"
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
		if previous.waiting() && !d.inView.Peek() {
			previous.reopen = findOpenSig.Peek()
		}
		st.Reset()
	})

	m, seed := newReaderBodyMount(&d, gate)
	ui.Watch(m.readFocusRail, func(v, _ bool) {
		if gate.alive && !st.focusRailSet {
			st.focusRailSignal().Set(v)
		}
	})
	st.focusRail.bindLoop(m.tracker.shouldStopRail, st.focusBlockSignal(), st.focusRangeSignal())
	m.unbindKey = d.bindKey(d.mountGen, func(k ui.KeyEvent) bool { return m.handleKey(k) })
	ui.OnCleanup(func() { m.detach() })

	scoped := m.buildScopedTree()
	st.activeCleanup = func(next *readerHandoff) {
		stopReveal := next == nil && m.gate.alive && !ui.Untrack(func() bool { return st.Revealed() })
		m.detach()
		if stopReveal {
			m.revealStopEpoch.Set(m.revealStopEpoch.Peek() + 1)
		}
		if next == nil && scoped.Valid() {
			// Wait for an actual exit before accepting a same-key revival.
			resume.Set(&readerHandoff{})
		} else if next != nil {
			next.visible = scoped.InView(ui.InViewOptions{})
			resume.Set(next)
		}
	}
	scoped.Key("md-owner-"+strconv.FormatUint(d.mountGen, 16)).
		Style(s.Width(s.Fill), s.MinWidth(0))

	m.watchRevealStop()
	m.watchPresentationAndSource(previous, seed)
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
	alive bool

	mountGen  uint64
	sourceRev uint64
	docRev    uint64
}

// Exit animations can outlive the host row. Freeze its last values before
// any memo or native binding can reevaluate a detached getter.
func freezeReaderValue[T any](g *readerOwnerGate, read func() T) func() T {
	if read == nil {
		return nil
	}
	var last T
	return func() T {
		if g.alive {
			last = read()
		}
		return last
	}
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

func newReaderActionGuards(gate *readerOwnerGate, dis *disabledMonitor, availability *overlay.AvailabilityGate) readerActionGuards {
	return readerActionGuards{
		isCurrentOwner: func() bool { return gate.alive },
		isDisabledNow:  func() bool { return dis.sync() },
		isInactiveNow: func() bool {
			a := availability.Peek()
			return !gate.alive || dis.sync() || a.Hidden || (!a.BeforeLayout && !a.InView)
		},
		sourceStamp: func() uint64 { return gate.stamp(gate.sourceRev) },
		actionStamp: func() uint64 { return gate.stamp(gate.docRev) },
	}
}

type renderedSource struct {
	text        string
	revealWhole bool
}

// readerBodyMount coordinates one mounted reader generation across multiple
// inner native view rebuilds.
type readerBodyMount struct {
	d       *readerBodyDeps
	gate    *readerOwnerGate
	guards  readerActionGuards
	tracker *readerGeometryTracker

	winHidden ui.Reader[bool]
	winActive ui.Reader[bool]

	presMemo          ui.Reader[*resolvedReaderPresentation]
	readCurrentSource func() string
	readDisplaySource func() renderedSource
	readStreaming     func() bool
	readPaused        func() bool
	readFocusRail     func() bool
	hostInactive      *ui.Memo[bool]
	find              *mountedFind

	tablePending    *ui.Signal[bool]
	themeEpoch      *ui.Signal[uint64]
	revealStopEpoch *ui.Signal[uint64]

	unbindKey func()

	mountedTheme    nativemd.Theme
	hasMountedTheme bool
	mountedTables   bool
	view            *readerViewState
}

// Native view callbacks share just the state needed across remounts.
type readerViewState struct {
	updateReveal func()
	flow         *flowWindow
	selection    string
	codeBodies   map[ui.Element]struct{}
	restoreFocus bool
	taskRelease  uint64
	extending    bool
	touch        bool
	frame        ui.Element
	inside       *ui.Signal[bool]
	tables       map[ui.Element]struct{}
}

func newReaderBodyMount(d *readerBodyDeps, gate *readerOwnerGate) (*readerBodyMount, readerThemeSnapshot) {
	c, st, o := d.c, d.st, &d.o

	// The host may have configured Native after first reading WrapCode.
	st.wrapSignal().OwnedWrite().Set(st.Native.WrapCode)
	_ = st.Scroll()
	_ = st.viewSignal().OwnedWrite()

	winHidden := c.WindowHidden()
	winActive := c.WindowActive()
	guards := newReaderActionGuards(gate, d.dis, d.availability)

	readStreaming := freezeReaderValue(gate, func() bool { return prop.ReadBool(o.Streaming) })
	readPaused := func() bool { return !gate.alive || prop.ReadBool(o.Paused) }
	readFocusRail := func() bool { return gate.alive && st.effectiveFocusRail(o.FocusRail) }

	presMemo := d.presentation(&gate.alive)
	initPres := presMemo.Peek()
	st.seedPresentation(initPres)

	o.Title, o.Label = freezeReaderValue(gate, o.Title), freezeReaderValue(gate, o.Label)
	readCurrentSource := d.readSource
	if d.sourceDyn {
		readCurrentSource = ui.NewMemo(freezeReaderValue(gate, d.readSource)).Get
	}
	initSource := ui.Untrack(readCurrentSource)
	// Keep the last rendered source local to exiting frames so a detached
	// reader never overwrites the successor's cache on State.
	initDisplay := renderedSource{
		text:        st.renderSource(initSource),
		revealWhole: st.revealWhole,
	}
	display := initDisplay
	readDisplaySource := func() renderedSource {
		if gate.alive {
			_ = st.nativeRevSignal().Get()
			display = renderedSource{
				text:        st.renderSource(readCurrentSource()),
				revealWhole: st.revealWhole,
			}
		}
		return display
	}

	st.streamingActive = ui.Untrack(readStreaming)
	if o.TrackHeadings {
		st.outline.instantPeek = func() bool {
			return c.Instant() || d.reducedMotion.Peek() || d.dis.peek() || ui.Untrack(readPaused)
		}
		st.resetOutlineSource(initSource)
	}
	st.outline.tracking = o.TrackHeadings
	st.outline.boundedH = d.boundedH

	var initialViewport tableViewport
	readers.Untrack(func() {
		initialViewport = resolveTableViewport(c, d.width.Peek(), d.boundedH > 0, readFocusRail(), false)
	})
	if d.inline && o.Flow.sizes != nil {
		// A returning row can fit its first tables before the host paints.
		// The first measured width takes precedence if the pane changed.
		st.tableFit.committedW = o.Flow.sizes.width
	}
	st.fitTables(initPres, initDisplay.text, initialViewport)

	hostInactive := ui.NewMemo(func() bool {
		a := d.availability.Get()
		return d.dis.get() || a.Hidden || (!a.BeforeLayout && !a.InView)
	})

	findRequested := func() bool { return o.Find && !readStreaming() && !readPaused() }
	find := &mountedFind{
		c:              c,
		st:             st,
		isCurrentOwner: guards.isCurrentOwner,
		enabled: ui.NewMemo(func() bool {
			inactive := hostInactive.Get()
			return findRequested() && !inactive
		}),
		enabledNow: func() bool { return !guards.isInactiveNow() && ui.Untrack(findRequested) },
		canFocus:   func() bool { return !guards.isInactiveNow() },
		dir:        d.dirReader,
		viewport:   func() (ui.Element, float32) { return st.outline.viewportEl, d.boundedH },
	}

	return &readerBodyMount{
		tablePending:      ui.NewSignal(false),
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

		themeEpoch:      ui.NewSignal[uint64](0),
		revealStopEpoch: ui.NewSignal[uint64](0),
		view:            &readerViewState{},
	}, readerThemeSnapshot{
		revision: st.nativeRevSignal().Peek(), pres: initPres,
		source: initSource, displaySrc: initDisplay.text,
		streaming: st.streamingActive, viewport: initialViewport,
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
		if txt := m.view.joinSelectedTexts(parts); txt != "" {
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

func (m *readerBodyMount) buildFindBarSlot() {
	find := m.find
	// Observe the close before the dynamic slot removes the focused field.
	readers.WatchBool(find.st.findOpenSignal().Get, func(open, wasOpen bool) {
		if wasOpen && !open && find.isCurrentOwner() && find.bar.Valid() && ui.Untrack(find.bar.FocusWithin) && find.canFocus() {
			if root, _ := m.currentView(); root.Valid() {
				readerFocusTarget(root).Focus(ui.FocusOptions{PreventScroll: true})
			}
		}
	})
	ui.DynamicOn(func() uint64 { return find.barKey() }, func(session uint64) {
		if session == 0 {
			find.field = nil
			return
		}
		find.bar = find.buildBar(m.d.mountGen, session, &m.guards)
	})
}

func (m *readerBodyMount) buildViewportSection() {
	st := m.d.st
	scroll := st.Scroll()
	boundedH := m.d.boundedH

	viewportFrame := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0))
	// Native Markdown inherits one decoration ink for all runs. Scope it
	// below the header and find bar, across both single and windowed views.
	viewportFrame.Style(s.Dynamic(func() s.Attr {
		pres := m.presMemo.Get()
		offset := s.UnderlineOffset(themerecipe.LinkUnderlineOffset(pres.body))
		if pres.underline.IsSet() {
			return s.Of(offset, s.DecorationColor(pres.underline))
		}
		return offset
	}))
	m.view.frame = viewportFrame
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

		st.focusRail.mountOverlay(&m.gate.alive, scroll, &st.outline.viewportEl, boundedH,
			m.d.dirReader, m.winActive, func() *theme.Tokens { return m.presMemo.Peek().tok })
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
		if next&3 != 0 {
			st.clearPendingAnchor()
		}
		if next != 0 {
			if _, v := m.currentView(); v != nil && revealing(v) {
				m.captureRetainedSelection()
				m.revealStopEpoch.Set(m.revealStopEpoch.Peek() + 1)
			}
		}
	})
}

func (m *readerBodyMount) trackTables() bool {
	return !m.d.inline && !m.d.st.Native.ShareSelection && len(m.d.st.tableFit.cols) > 0
}

func (m *readerBodyMount) watchTableFit(root ui.Element) {
	changed := func() bool {
		return m.mountedTheme.TableMaxColumn != m.d.st.effectiveTheme.TableMaxColumn || m.mountedTables != m.trackTables()
	}
	ui.Watch(func() bool {
		if !m.tablePending.Get() || !m.gate.alive {
			return false
		}
		return !changed() ||
			!root.Selecting() && (!root.FocusWithin() ||
				len(root.SelectedTexts()) == 0 && (root.Focused() || m.d.c.FocusSelectsText()))
	}, func(ready, _ bool) {
		if !ready {
			return
		}
		// A press can briefly clear focus before its text takes it.
		mount.ScheduleAction(func() {
			if !m.gate.alive {
				return
			}
			m.tablePending.Set(false)
			if changed() {
				m.captureRetainedSelection()
				m.themeEpoch.Set(m.themeEpoch.Peek() + 1)
			}
		})
	})
}

func (m *readerBodyMount) watchPresentationAndSource(previous *readerHandoff, prev readerThemeSnapshot) {
	c, st := m.d.c, m.d.st
	readDisplaySource := m.readDisplaySource
	findColorsSig := st.findColorsSignal()
	overflow := ui.NewMemo(scrollOverflow(st.Scroll()))

	// A pending source can suspend the watch until the first document
	// arrives. Compare it with what the native view actually mounted.
	var snap readerThemeSnapshot
	readers.Watch(func() bool {
		vp := resolveTableViewport(c, m.d.width.Get(), m.d.boundedH > 0, m.readFocusRail(), overflow.Get())
		vp.hostWidth = normFloat32(vp.hostWidth)
		vp.windowWidth = normFloat32(vp.windowWidth)
		snap = readerThemeSnapshot{
			revision:   st.nativeRevSignal().Get(),
			pres:       m.presMemo.Get(),
			source:     m.readCurrentSource(),
			displaySrc: readDisplaySource().text,
			streaming:  m.readStreaming(),
			viewport:   vp,
		}
		return snap == prev
	}, func() {
		if !m.gate.alive {
			return
		}
		st.setResolvedTheme(snap.pres.app.Theme)
		if *findColorsSig.Peek() != snap.pres.findColors {
			colors := snap.pres.findColors
			findColorsSig.Set(&colors)
		}
		st.streamingActive = snap.streaming
		if previous != nil {
			st.clearOutlineSignals()
			previous = nil
		}
		if snap == prev {
			return
		}
		st.fitTables(snap.pres, snap.displaySrc, snap.viewport)
		if m.hasMountedTheme && !sameNativeMarkdownTheme(st.effectiveTheme, m.mountedTheme) {
			m.tablePending.Set(false)
			m.captureRetainedSelection()
			m.themeEpoch.Set(m.themeEpoch.Peek() + 1)
		} else {
			// A width-only rebuild would discard the live selection owner,
			// its native copy separators and the focused fence control.
			m.tablePending.Set(m.hasMountedTheme && !snap.streaming &&
				(m.mountedTables != m.trackTables() || st.needsTableLayout(m.mountedTheme.TableMaxColumn, snap.pres.customMax)))
		}
		if snap.source != prev.source {
			m.handleSourceChange(snap.source, prev.source)
		}
		if !snap.streaming && prev.streaming {
			m.retryAnchor()
		}
		prev = snap
	})
}

func (m *readerBodyMount) handleSourceChange(source, prevSource string) {
	st := m.d.st
	m.gate.sourceRev++
	replaced := !strings.HasPrefix(source, prevSource)
	if replaced {
		m.gate.docRev++
		st.retireAllCopyTools()
		m.view.selection = ""
		st.clearPendingAnchor()
	} else if st.pendingAnchor != "" {
		m.retryAnchor()
	}
	if m.d.o.TrackHeadings {
		st.resetOutlineSource(source)
	}
	m.find.sourceChanged(m.d.c, replaced)
	if m.d.o.TrackHeadings {
		m.tracker.scheduleOutlineSync()
	}
}

// Retry only after native rows have caught up. A later request, input
// or document replacement invalidates the pending post.
func (m *readerBodyMount) retryAnchor() {
	st := m.d.st
	if st.pendingAnchor == "" || !m.gate.alive {
		return
	}
	rev := st.anchorRev
	src := ui.Untrack(m.readCurrentSource)
	m.d.c.Post(func() {
		if !m.gate.alive || rev != st.anchorRev || !strings.HasPrefix(ui.Untrack(m.readCurrentSource), src) {
			return
		}
		v := st.viewSignal().Peek()
		if v == nil {
			return
		}
		found := st.tryAnchor(v, st.pendingAnchor)
		if !m.gate.alive || rev != st.anchorRev || st.viewSignal().Peek() != v {
			return
		}
		if found {
			st.clearPendingAnchor()
			return
		}
		if !st.streamingActive && !revealing(v) {
			st.clearPendingAnchor()
		}
	})
}

func (m *readerBodyMount) watchFindDeactivation(previous *readerHandoff) {
	c, gate, find, dis := m.d.c, m.gate, m.find, m.d.dis
	availability := m.d.availability
	find.watch(func() {
		a := availability.Peek()
		if previous.waiting() && !a.BeforeLayout && !a.InView && !a.Hidden && !dis.peek() {
			c.Post(func() {
				if gate.alive && !find.enabled.Peek() {
					find.close(find.bar.Valid() && ui.Untrack(find.bar.FocusWithin))
				}
			})
			return
		}
		find.close(find.bar.Valid() && ui.Untrack(find.bar.FocusWithin))
	})
}
