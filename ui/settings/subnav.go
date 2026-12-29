package settings

import (
	"slices"
	"weak"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// SubNavOrientation chooses whether in-page secondary navigation renders as a
// horizontal tab strip above content, a vertical rail beside content, or
// adapts automatically to the container's allocated width.
type SubNavOrientation uint8

const (
	// SubNavAuto uses a vertical side rail when the container is at least
	// VerticalBreakpoint DIPs wide and switches to a horizontal strip below it.
	SubNavAuto SubNavOrientation = iota
	// SubNavHorizontal always renders a horizontal pill-tab strip above content.
	SubNavHorizontal
	// SubNavVertical always renders a vertical rail beside content.
	SubNavVertical
)

// SubNavItem describes one local section inside a settings page.
// ID must be non-empty, stable, and unique within the SubNavLayout call.
// Modified shows a subtle accent indicator dot beside the label.
type SubNavItem struct {
	// ID is the non-empty, stable, unique identifier for this settings section.
	ID string
	// Label is the caller-localized display text shown on the navigation item.
	Label string
	// Icon optionally renders a leading vector icon beside Label.
	Icon *ui.SVG
	// Badge optionally displays short trailing metadata beside Label.
	Badge string
	// Modified shows a subtle accent indicator dot when this section has modified settings.
	Modified bool
	// Disabled prevents selecting this navigation item.
	Disabled bool
}

// SubNavOptions configures an in-page secondary navigation layout.
// When ViewportHeight > 0 or FillHeight is true, the navigation rail or strip
// stays pinned while the active content panel scrolls independently. Disable
// the layout by chaining .Disabled(...) on the returned element or an enclosing
// container, and configure reduced motion via theme.WithReducedMotion or
// motion.Adopt.
type SubNavOptions struct {
	// Label is the accessible name of the tablist.
	Label prop.Text
	// Orientation controls horizontal, vertical, or width-adaptive placement.
	Orientation SubNavOrientation
	// Style selects the tab presentation: SubNavStyleDefault renders a segmented
	// pill tray (horizontal) or side rail (vertical/SubNavAuto wide);
	// SubNavStyleCard wraps a horizontal tabs.Plucked strip and content panel in
	// a single theme card (including under SubNavAuto so resizing never unmounts
	// card state). Explicit SubNavVertical always renders the side rail.
	Style SubNavStyle
	// VerticalBreakpoint is the container width threshold in DIPs for SubNavAuto.
	// Zero defaults to 720 DIPs.
	VerticalBreakpoint float32
	// RailWidth is the vertical rail width in DIPs. Zero defaults to 176 DIPs.
	RailWidth float32
	// ViewportHeight bounds SubNavLayout's height in DIPs so navigation stays
	// pinned while the active panel scrolls independently. Under SubNavStyleCard
	// it acts as a maximum height so short panels still hug their content.
	ViewportHeight float32
	// FillHeight bounds SubNavLayout to its parent's remaining height so
	// navigation stays pinned while the active panel scrolls independently.
	// SubNavStyleDefault/vertical fills the parent height; SubNavStyleCard hugs
	// short content tightly and caps to the parent's remaining height on overflow.
	FillHeight bool
	// PanelOwnsScroll lets the active panel manage its own scroll region when
	// bounded by ViewportHeight or FillHeight instead of wrapping content in an
	// outer scroll container. Use this when the panel mounts a self-scrolling
	// layout such as PinnedStage with FillHeight so nested scroll containers do
	// not conflict. Under SubNavStyleCard, horizontal card edges are left
	// unpadded so self-scrolling panels keep scrollbars flush against the card
	// border (PinnedStage inherits the 20-DIP card inset automatically; custom
	// scroll panels supply their own horizontal content padding). When
	// PanelOwnsScroll is true, Scroll is unused.
	PanelOwnsScroll bool
	// Scroll optionally tracks the active panel scroll offset when bounded by
	// ViewportHeight or FillHeight. Leaving Scroll nil allocates per-mount state
	// that resets to top when switching tabs.
	Scroll *ui.ScrollState
	// OnChange fires after a user selection updates activeID. To wait for
	// confirmation, restore the prior ID in this callback or a synchronous
	// watch, then set the requested ID once approved.
	OnChange func(id string)
}

var subNavPillSpring = ui.Animation{Spring: ui.SpringOptions{Duration: theme.DurationSlow, Bounce: .06}}

// SubNavSpacer keeps vertical rhythm consistent when composing custom blocks
// inside a settings panel.
const SubNavSpacer float32 = theme.SpaceSection

type subNavItemSnap struct {
	items []SubNavItem
	keys  []string
	byID  map[string]SubNavItem
}

func buildSubNavSnap(items []SubNavItem) *subNavItemSnap {
	if len(items) == 0 {
		return &subNavItemSnap{}
	}
	keys := make([]string, len(items))
	byID := make(map[string]SubNavItem, len(items))
	for i, it := range items {
		keys[i] = it.ID
		byID[it.ID] = it
	}
	return &subNavItemSnap{items: items, keys: keys, byID: byID}
}

// SubNavLayout composes in-page secondary navigation (horizontal tabs or a
// vertical rail) with the active content panel using roving keyboard focus,
// arrow/Home/End navigation, and tab-to-panel ARIA linkage. The caller owns
// activeID; when activeID is nil, SubNavLayout retains its active tab in
// component-local state. If activeID is empty or points to a missing/disabled
// item, the first enabled item is presented.
func SubNavLayout[V ui.ListValue[SubNavItem]](activeID *ui.Signal[string], items V, o SubNavOptions, content func(activeID string)) ui.Element {
	return mountSubNav(activeID, readers.ListOf[SubNavItem](items), o, content)
}

func mountSubNav(activeID *ui.Signal[string], source readers.List[SubNavItem], o SubNavOptions, content func(string)) ui.Element {
	c := ui.Current()
	var previous *subNavItemSnap
	snapMemo := ui.NewMemo(func() *subNavItemSnap {
		items := source.Static
		if source.Live != nil {
			items = source.Live()
			if previous != nil && slices.Equal(items, previous.items) {
				return previous
			}
			items = slices.Clone(items)
		}
		previous = buildSubNavSnap(items)
		return previous
	})

	activeSig := activeID
	if activeSig == nil {
		activeSig = ui.NewSignal("")
	}

	// Resolve the selection before publishing the panel key. A host
	// watching a derived selection can still veto it in this pass.
	resolvedIndex := ui.NewMemo(func() int {
		return resolveSubNavIndex(activeSig.Get(), snapMemo.Get().items)
	})
	resolvedIDMemo := ui.NewMemo(func() string {
		if idx := resolvedIndex.Get(); idx >= 0 {
			items := snapMemo.Get().items
			return items[idx].ID
		}
		return ""
	})
	panelLabel := func() string {
		return snapMemo.Get().byID[resolvedIDMemo.Get()].Label
	}

	// Seed empty activeID signal with first enabled item without overwriting
	// an explicit missing/disabled caller ID (fallback display semantics).
	readers.WatchString(func() string {
		if activeSig.Get() == "" {
			return resolvedIDMemo.Get()
		}
		return ""
	}, func(id, _ string) {
		if id != "" && activeSig.Peek() == "" {
			activeSig.Set(id)
		}
	})

	bounded := o.ViewportHeight > 0 || o.FillHeight
	wrapPanelScroll := bounded && !o.PanelOwnsScroll
	isCard := o.Orientation != SubNavVertical && o.Style == SubNavStyleCard

	panelScroll := o.Scroll
	if wrapPanelScroll && panelScroll == nil {
		panelScroll = ui.NewScrollState()
	}

	var root ui.Element
	if isCard {
		root = ui.Column().DimDisabled(false).Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(0), subNavRootBoundStyle(o, true))
	} else {
		root = ui.Box().DimDisabled(false).Style(s.Width(s.Fill), s.MinWidth(0), subNavRootBoundStyle(o, false))
	}
	tokens := paintutil.ObserveTheme(root)
	hostDisabled := observeHostDisabled(root)

	// Run the request in one reactive pass. A callback can veto the
	// selection or load a shared editor without flushing the old page.
	requested := ui.NewSignalFunc("", nil)
	ui.WatchFunc(requested.Get, func(id, _ string) {
		if id == "" {
			return
		}
		activeSig.Set(id)
		if o.OnChange != nil {
			o.OnChange(id)
		}
	}, nil)
	request := func(id string) bool {
		if activeSig.Peek() == id {
			return true
		}
		requested.Set(id)
		return !hostDisabled.syncNow()
	}

	if isCard {
		renderCardSubNav(
			c, root, tokens, hostDisabled, request, snapMemo, resolvedIDMemo,
			o, bounded, wrapPanelScroll, panelScroll, content,
		)
		return root
	}

	renderDefaultSubNav(c, &subNavMount{
		cWeak:           weak.Make(c),
		root:            root,
		tokens:          tokens,
		hostDisabled:    hostDisabled,
		request:         request,
		snapMemo:        snapMemo,
		resolvedIDMemo:  resolvedIDMemo,
		panelLabel:      panelLabel,
		o:               o,
		bounded:         bounded,
		wrapPanelScroll: wrapPanelScroll,
		panelScroll:     panelScroll,

		content: content,
		tabEls:  make(map[string]ui.Element),
		pill:    newSubNavPill(),
		alive:   true,
	})
	return root
}

func subNavRootBoundStyle(o SubNavOptions, isCard bool) s.Attr {
	if isCard {
		if o.FillHeight {
			return s.Of(s.Height(s.Auto), s.Shrink(1), s.MinHeight(0), s.MaxHeight(s.Percent(100)))
		}
		if o.ViewportHeight > 0 {
			return s.Of(s.Height(s.Auto), s.Shrink(1), s.MinHeight(0), s.MaxHeight(o.ViewportHeight))
		}
		return s.Of(s.Height(s.Auto), s.Shrink(0), s.MinHeight(s.Auto), s.MaxHeight(s.Auto))
	}
	if o.FillHeight {
		return s.Of(s.Height(s.Fill), s.MinHeight(0), s.MaxHeight(s.Auto))
	}
	if o.ViewportHeight > 0 {
		return s.Of(s.Height(o.ViewportHeight), s.MinHeight(0), s.MaxHeight(s.Auto))
	}
	return s.Of(s.Height(s.Auto), s.MinHeight(s.Auto), s.MaxHeight(s.Auto))
}

type subNavMount struct {
	cWeak           weak.Pointer[ui.Context]
	root            ui.Element
	tokens          ui.Reader[*theme.Tokens]
	hostDisabled    *settingsDisabled
	direction       ui.Reader[ui.Direction]
	reduced         ui.Reader[bool]
	request         func(string) bool
	snapMemo        *ui.Memo[*subNavItemSnap]
	resolvedIDMemo  *ui.Memo[string]
	panelLabel      func() string
	o               SubNavOptions
	bounded         bool
	wrapPanelScroll bool
	panelScroll     *ui.ScrollState

	content func(string)

	isAuto             bool
	staticVert         bool
	effectiveWidthMemo *ui.Memo[float32]
	verticalMemo       *ui.Memo[bool]

	rootGate, deckGate *overlay.AvailabilityGate

	tabEls            map[string]ui.Element
	listEl            ui.Element
	deckEl            ui.Element
	panelEl           ui.Element
	pill              *subNavPill
	focusedTabID      string
	prevFocusedTabID  string
	justLostListFocus bool
	alive             bool
	postPending       bool
}

func (m *subNavMount) isVert() bool {
	if m.isAuto {
		return m.verticalMemo.Get()
	}
	return m.staticVert
}

func (m *subNavMount) peekVert() bool {
	if m.isAuto {
		return m.verticalMemo.Peek()
	}
	return m.staticVert
}

func (m *subNavMount) railMetrics() (float32, float32) {
	vert := m.isVert()
	var w float32
	if vert {
		w = m.effectiveWidthMemo.Get()
	}
	return subNavRailSize(m.o.RailWidth, w, vert)
}

func (m *subNavMount) canAnimatePillWith(disabled bool) bool {
	a := m.rootGate.Peek()
	if disabled || m.reduced.Peek() || a.Hidden || a.Inactive || !a.InView {
		return false
	}
	if m.deckGate != nil && !m.deckGate.Peek().InView {
		return false
	}
	return true
}

func (m *subNavMount) canAnimatePillNow() bool {
	return m.canAnimatePillWith(m.hostDisabled.Peek())
}

func (m *subNavMount) retargetPill(animate bool) {
	id := m.resolvedIDMemo.Peek()
	if id == "" || !m.deckEl.Valid() {
		m.pill.clear()
		return
	}
	tabEl, ok := m.tabEls[id]
	if !ok || !tabEl.Valid() {
		m.pill.clear()
		return
	}
	target := subNavRelativeBounds(tabEl.LayoutBounds(), m.deckEl.LayoutBounds())
	if target.W <= 0 || target.H <= 0 {
		return
	}
	m.pill.move(target, m.deckEl, animate && m.pill.hasRect && m.canAnimatePillNow())
}

func (m *subNavMount) postTarget(animate bool) {
	if m.postPending || !m.alive {
		return
	}
	c := m.cWeak.Value()
	if c == nil {
		return
	}
	m.postPending = true
	c.Post(func() {
		m.postPending = false
		if m.alive {
			m.retargetPill(animate)
		}
	})
}

func (m *subNavMount) selectByID(nextID string) {
	if it, ok := m.snapMemo.Peek().byID[nextID]; !ok || it.Disabled || nextID == "" {
		return
	}
	if !m.request(nextID) {
		return
	}
	targetID := m.resolvedIDMemo.Peek()
	if targetID == "" || !m.shouldFocusTab() {
		return
	}
	if tab, ok := m.tabEls[targetID]; ok && tab.Valid() {
		tab.Focus()
		if m.bounded {
			tab.ScrollIntoView(ui.ScrollIntoViewOptions{})
		}
	}
}

func renderDefaultSubNav(c *ui.Context, m *subNavMount) {
	rootSize := m.root.Size()
	winSize := c.Size()
	m.effectiveWidthMemo = ui.NewMemo(func() float32 {
		if w := rootSize.Get().Width; w > 0 {
			return w
		}
		return winSize.Get().Width
	})
	m.isAuto = m.o.Orientation == SubNavAuto
	m.staticVert = m.o.Orientation == SubNavVertical
	if m.isAuto {
		bp := m.o.VerticalBreakpoint
		if bp <= 0 {
			bp = 720
		}
		m.verticalMemo = ui.NewMemo(func() bool { return m.effectiveWidthMemo.Get() >= bp })
	}
	m.direction = mount.WatchDirection(c, m.root)
	m.reduced = motion.Reduced()
	m.rootGate = overlay.TrackAvailability(m.root, nil, nil)
	ui.OnCleanup(func() {
		m.alive = false
		m.root = ui.Element{}
		m.listEl = ui.Element{}
		m.deckEl = ui.Element{}
		m.panelEl = ui.Element{}
		m.pill.canvas = ui.Element{}
		clear(m.tabEls)
	})

	applySubNavRootDirectionStyle(m)

	m.root.Children(func() {
		mountSubNavFrame(m)
		mountSubNavPanel(m)
	})

	bindSubNavWatchers(m, rootSize)
}

func applySubNavRootDirectionStyle(m *subNavMount) {
	horizGap := float32(20)
	if m.bounded {
		horizGap = 12
	}
	if !m.isAuto && !m.staticVert {
		m.root.Style(s.Direction(s.Vertical), s.Gap(horizGap), s.Align(s.Stretch))
		return
	}
	m.root.Style(s.Dynamic(func() s.Attr {
		if m.isVert() {
			_, gap := m.railMetrics()
			return s.Of(s.Direction(s.Horizontal), s.Gap(gap), s.Align(s.Stretch))
		}
		return s.Of(s.Direction(s.Vertical), s.Gap(horizGap), s.Align(s.Stretch))
	}))
}

func subNavHorizFrameStyle(bounded bool) s.Attr {
	maxH := s.Auto
	if bounded {
		// Long wrapped tab lists scroll within their half of a short window.
		maxH = s.Percent(50)
	}
	return s.Of(
		s.Width(s.Fill),
		s.Height(s.Auto),
		s.MinHeight(s.Auto),
		s.Padding(0, 0, 4, 0),
		s.BorderWidth(0),
		s.MaxHeight(maxH),
	)
}

func mountSubNavFrame(m *subNavMount) {
	var navFrame ui.Element
	if m.bounded {
		navFrame = ui.ScrollView()
	} else {
		navFrame = ui.Column()
	}

	if !m.isAuto && !m.staticVert {
		navFrame.Style(s.MinWidth(0), s.NoShrink(true), subNavHorizFrameStyle(m.bounded))
	} else {
		navFrame.Style(
			s.MinWidth(0),
			s.NoShrink(true),
			s.Dynamic(func() s.Attr {
				tok := m.tokens.Get()
				if !m.isVert() {
					return subNavHorizFrameStyle(m.bounded)
				}
				rw, _ := m.railMetrics()
				heightAttr := s.Of(s.Height(s.Auto), s.MinHeight(s.Auto))
				if m.bounded {
					heightAttr = s.Of(s.Height(s.Fill), s.MinHeight(0))
				}
				borderAttr := s.BorderWidth(0, 1, 0, 0)
				if m.direction.Get() == ui.RightToLeft {
					borderAttr = s.BorderWidth(0, 0, 0, 1)
				}
				return s.Of(
					s.Width(rw),
					s.Padding(0),
					s.PaddingEnd(min(float32(16), rw/4)),
					s.BorderColor(tok.Border.Hairline),
					s.MaxHeight(s.Auto),
					heightAttr,
					borderAttr,
				)
			}),
		)
	}

	navFrame.Children(func() {
		mountSubNavDeck(m)
	})
}

var subNavVertTrayStyle = s.Of(s.Padding(0), s.Radius(0), s.Background(s.Color{}), s.BorderWidth(0))

func subNavHorizTrayStyle(tok *theme.Tokens) s.Attr {
	return s.Of(
		s.Padding(4),
		s.Radius(theme.OuterRadius(tok.Radius.Control, 4)),
		s.Background(tok.Surface.Base),
		s.BorderWidth(theme.BorderWidthBase),
		s.BorderColor(tok.Border.ControlInset),
	)
}

func mountSubNavDeck(m *subNavMount) {
	// Single stable nav-tray + nav-deck across vertical/horizontal transitions
	// so crossing the SubNavAuto breakpoint preserves keyboard focus.
	tray := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.NoShrink(true))
	switch {
	case !m.isAuto && m.staticVert:
		tray.Style(subNavVertTrayStyle)
	case !m.isAuto && !m.staticVert:
		tray.Style(
			s.Padding(4),
			s.BorderWidth(theme.BorderWidthBase),
			s.Radius(func() float32 { return theme.OuterRadius(m.tokens.Get().Radius.Control, 4) }),
			s.Background(func() s.Color {
				return m.tokens.Get().Surface.Base
			}),
			s.BorderColor(func() s.Color {
				return m.tokens.Get().Border.ControlInset
			}),
		)
	default:
		tray.Style(s.Dynamic(func() s.Attr {
			if m.isVert() {
				return subNavVertTrayStyle
			}
			return subNavHorizTrayStyle(m.tokens.Get())
		}))
	}

	tray.Children(func() {
		deck := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.NoShrink(true))
		m.deckEl = deck
		m.deckGate = overlay.TrackAvailability(deck, nil, nil)

		deck.Children(func() {
			mountSubNavPillUnderlay(m)
			mountSubNavTabList(m)
		})
	})
}

func mountSubNavTabList(m *subNavMount) {
	list := ui.Box().Role(ui.RoleTabList).Style(s.MinWidth(0), s.Width(s.Fill))
	switch {
	case !m.isAuto && m.staticVert:
		list.Orientation(ui.Vertical).Style(s.Direction(s.Vertical), s.Wrap(false), s.Gap(3), s.Align(s.Stretch))
	case !m.isAuto && !m.staticVert:
		list.Orientation(ui.Horizontal).Style(s.Direction(s.Horizontal), s.Wrap(true), s.Gap(4), s.Align(s.Stretch))
	default:
		list.Style(s.Dynamic(func() s.Attr {
			if m.isVert() {
				return s.Of(s.Direction(s.Vertical), s.Wrap(false), s.Gap(3), s.Align(s.Stretch))
			}
			return s.Of(s.Direction(s.Horizontal), s.Wrap(true), s.Gap(4), s.Align(s.Stretch))
		}))
		ui.Watch(m.verticalMemo.Get, func(vert, _ bool) {
			if !list.Valid() {
				return
			}
			if vert {
				list.Orientation(ui.Vertical)
			} else {
				list.Orientation(ui.Horizontal)
			}
		})
	}
	mount.BindLabel(list, m.o.Label)
	m.listEl = list

	// Keyboard navigation (roving single Tab stop; arrows/Home/End skip disabled items).
	list.OnKey(func(k ui.KeyEvent) bool {
		return handleSubNavKey(m, k)
	})

	list.Children(func() {
		mount.ForStrings(func() []string { return m.snapMemo.Get().keys }, func(itemID string) {
			renderSubNavTab(m, itemID)
		})
	})
}

func handleSubNavKey(m *subNavMount, k ui.KeyEvent) bool {
	if k.Mods != 0 || m.hostDisabled.syncNow() {
		return false
	}
	its := m.snapMemo.Peek().items
	if len(its) == 0 {
		return false
	}
	current := m.focusedTabID
	if current == "" {
		current = m.resolvedIDMemo.Peek()
	}
	curIdx := resolveSubNavIndex(current, its)
	if curIdx < 0 {
		return false
	}

	vert := m.peekVert()
	rtl := m.direction.Peek() == ui.RightToLeft
	targetIdx := -1
	switch k.Key {
	case ui.KeyHome:
		targetIdx = firstEnabledSubNav(its)
	case ui.KeyEnd:
		targetIdx = lastEnabledSubNav(its)
	case ui.KeyLeft:
		if !vert {
			delta := -1
			if rtl {
				delta = 1
			}
			targetIdx = stepEnabledSubNav(its, curIdx, delta)
		}
	case ui.KeyRight:
		if !vert {
			delta := 1
			if rtl {
				delta = -1
			}
			targetIdx = stepEnabledSubNav(its, curIdx, delta)
		}
	case ui.KeyUp:
		if vert {
			targetIdx = stepEnabledSubNav(its, curIdx, -1)
		}
	case ui.KeyDown:
		if vert {
			targetIdx = stepEnabledSubNav(its, curIdx, 1)
		}
	default:
		return false
	}
	if targetIdx < 0 || targetIdx >= len(its) {
		return false
	}
	m.selectByID(its[targetIdx].ID)
	return true
}

func mountSubNavPanel(m *subNavMount) {
	// Panel mounts per active ID so inactive tabs automatically drop dead
	// ARIA Controls links, while resizing across SubNavAuto keeps the panel alive.
	mount.KeyedString(m.resolvedIDMemo.Get, func(id string) {
		panel := buildSubNavPanel(m)
		panel.Label(m.panelLabel)
		m.panelEl = panel
		if id != "" {
			if tab, ok := m.tabEls[id]; ok && tab.Valid() {
				tab.Controls(panel)
			}
		}
		panel.Children(func() {
			if m.content != nil && id != "" {
				m.content(id)
			}
		})
	})
}

func buildSubNavPanel(m *subNavMount) ui.Element {
	var panel ui.Element
	if m.wrapPanelScroll {
		panel = ui.ScrollView().TrackScroll(m.panelScroll)
		bindPanelFade(panel, m.panelScroll, nil, func(p *ui.Painter) s.Color {
			return paintutil.PainterTokens(p.Theme(), m.tokens.Peek()).Surface.Canvas
		})
	} else {
		panel = ui.Column()
	}
	panel.Role(ui.RoleRegion).Style(s.MinWidth(0), s.Gap(22))
	if m.bounded {
		panel.Style(s.Grow(1), s.MinHeight(0))
	}
	if !m.isAuto {
		return panel.Style(subNavPanelOrientationStyle(m.staticVert, m.bounded, m.wrapPanelScroll))
	}
	return panel.Style(s.Dynamic(func() s.Attr {
		return subNavPanelOrientationStyle(m.isVert(), m.bounded, m.wrapPanelScroll)
	}))
}

func subNavPanelOrientationStyle(vert, bounded, wrapScroll bool) s.Attr {
	if !bounded {
		if vert {
			return s.Of(s.Grow(1), s.Width(s.Auto))
		}
		return s.Of(s.Grow(0), s.Width(s.Fill))
	}
	var padding s.Attr
	if wrapScroll {
		if vert {
			padding = s.Padding(0, 2, 16, 2)
		} else {
			padding = s.Padding(4, 2, 16, 2)
		}
	}
	if vert {
		return s.Of(s.Height(s.Fill), s.Width(s.Auto), padding)
	}
	return s.Of(s.Width(s.Fill), s.Height(s.Auto), padding)
}
