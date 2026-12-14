package settings

import (
	"math"
	"slices"
	"weak"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/badge"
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
	ID       string
	Label    string
	Icon     *ui.SVG
	Badge    string
	Modified bool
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
	// OnChange fires when the user selects a different item.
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
	snapMemo := ui.NewMemoFunc(func() *subNavItemSnap {
		items := source.Static
		if source.Live != nil {
			items = slices.Clone(source.Live())
		}
		return buildSubNavSnap(items)
	}, func(a, b *subNavItemSnap) bool { return slices.Equal(a.items, b.items) })

	activeSig := activeID
	if activeSig == nil {
		activeSig = ui.NewSignal("")
	}

	resolvedIdxMemo := ui.NewMemo(func() int {
		return resolveSubNavIndex(activeSig.Get(), snapMemo.Get().items)
	})
	resolvedIDMemo := ui.NewMemo(func() string {
		idx := resolvedIdxMemo.Get()
		its := snapMemo.Get().items
		if idx < 0 || idx >= len(its) {
			return ""
		}
		return its[idx].ID
	})
	panelLabel := func() string {
		idx := resolvedIdxMemo.Get()
		its := snapMemo.Get().items
		if idx < 0 || idx >= len(its) {
			return ""
		}
		return its[idx].Label
	}

	// Seed empty activeID signal with first enabled item without overwriting
	// an explicit missing/disabled caller ID (fallback display semantics).
	readers.WatchString(func() string {
		return activeSig.Get() + "\x00" + resolvedIDMemo.Get()
	}, func(_, _ string) {
		if activeSig.Peek() == "" {
			if resolved := resolvedIDMemo.Peek(); resolved != "" {
				activeSig.Set(resolved)
			}
		}
	})

	bounded := o.ViewportHeight > 0 || o.FillHeight
	wrapPanelScroll := bounded && !o.PanelOwnsScroll
	isCard := o.Orientation != SubNavVertical && o.Style == SubNavStyleCard

	panelScroll := o.Scroll
	if panelScroll == nil {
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

	if isCard {
		renderCardSubNav(
			c, root, tokens, hostDisabled, activeSig, snapMemo, resolvedIDMemo,
			o, bounded, wrapPanelScroll, panelScroll, content,
		)
		return root
	}

	renderDefaultSubNav(c, &subNavMount{
		cWeak:           weak.Make(c),
		root:            root,
		tokens:          tokens,
		hostDisabled:    hostDisabled,
		activeSig:       activeSig,
		snapMemo:        snapMemo,
		resolvedIDMemo:  resolvedIDMemo,
		panelLabel:      panelLabel,
		o:               o,
		bounded:         bounded,
		wrapPanelScroll: wrapPanelScroll,
		panelScroll:     panelScroll,
		navScroll:       ui.NewScrollState(),
		content:         content,
		tabEls:          make(map[string]ui.Element),
		pill:            newSubNavPill(),
		alive:           true,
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
	activeSig       *ui.Signal[string]
	snapMemo        *ui.Memo[*subNavItemSnap]
	resolvedIDMemo  *ui.Memo[string]
	panelLabel      func() string
	o               SubNavOptions
	bounded         bool
	wrapPanelScroll bool
	panelScroll     *ui.ScrollState
	navScroll       *ui.ScrollState
	content         func(string)

	isAuto             bool
	staticVert         bool
	effectiveWidthMemo *ui.Memo[float32]
	verticalMemo       *ui.Memo[bool]

	rootInView ui.Reader[bool]
	deckInView ui.Reader[bool]
	winHidden  ui.Reader[bool]
	winActive  ui.Reader[bool]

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

func (m *subNavMount) canAnimatePillNow() bool {
	if m.hostDisabled.Peek() || m.reduced.Peek() || m.winHidden.Peek() || !m.winActive.Peek() || !m.rootInView.Peek() {
		return false
	}
	if m.deckInView != nil && !m.deckInView.Peek() {
		return false
	}
	return true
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

func (m *subNavMount) selectByID(nextID string, moveFocus bool) {
	if nextID == "" || m.hostDisabled.syncNow() {
		return
	}
	its := m.snapMemo.Peek().items
	found := false
	for _, it := range its {
		if it.ID == nextID && !it.Disabled {
			found = true
			break
		}
	}
	if !found {
		return
	}
	if m.activeSig.Peek() != nextID {
		m.activeSig.Set(nextID)
		if m.o.OnChange != nil {
			m.o.OnChange(nextID)
		}
	}
	// Resolve again in case OnChange disabled or reordered items synchronously.
	targetID := nextID
	if idx := resolveSubNavIndex(m.activeSig.Peek(), m.snapMemo.Peek().items); idx >= 0 {
		targetID = m.snapMemo.Peek().items[idx].ID
	}
	if tab, ok := m.tabEls[targetID]; ok && tab.Valid() {
		if moveFocus {
			tab.Focus()
		}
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
	m.reduced = motion.Reduced(false)
	m.rootInView = m.root.InView(ui.InViewOptions{})
	m.winHidden = c.WindowHidden()
	m.winActive = c.WindowActive()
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
		navFrame = ui.ScrollView().TrackScroll(m.navScroll)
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
	bg, edge := tok.Surface.Base, tok.Border.Subtle
	if tok.Traits.StrokeElevation {
		bg, edge = tok.Surface.Canvas, tok.Border.Control
	}
	return s.Of(
		s.Padding(4),
		s.Radius(theme.OuterRadius(tok.Radius.Control, 4)),
		s.Background(bg),
		s.BorderWidth(theme.BorderWidthBase),
		s.BorderColor(edge),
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
				tok := m.tokens.Get()
				if tok.Traits.StrokeElevation {
					return tok.Surface.Canvas
				}
				return tok.Surface.Base
			}),
			s.BorderColor(func() s.Color {
				tok := m.tokens.Get()
				if tok.Traits.StrokeElevation {
					return tok.Border.Control
				}
				return tok.Border.Subtle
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
		m.deckInView = deck.InView(ui.InViewOptions{})

		deck.Children(func() {
			mountSubNavPillUnderlay(m)
			mountSubNavTabList(m)
		})
	})
}

func mountSubNavPillUnderlay(m *subNavMount) {
	// Pure-paint active pill underlay canvas (ZIndex -1).
	m.pill.canvas = ui.Box().PassThrough(true).IgnoreInput(true).AccessHidden(true).
		DimDisabled(false).Style(paintutil.UnderlayStyle)

	readers.WatchUint64(func() uint64 {
		return packFourFloat32(m.pill.x.Get(), m.pill.y.Get(), m.pill.w.Get(), m.pill.h.Get())
	}, func(_, _ uint64) {
		m.pill.repaint()
	})

	m.pill.canvas.Draw(func(p *ui.Painter, deckRect ui.Rect) {
		if deckRect.W <= 0 || deckRect.H <= 0 {
			return
		}
		id := m.resolvedIDMemo.Peek()
		if id == "" {
			return
		}
		tabEl, ok := m.tabEls[id]
		if !ok || !tabEl.Valid() || !m.deckEl.Valid() {
			return
		}
		curDeck := m.deckEl.LayoutBounds()
		curTarget := subNavRelativeBounds(tabEl.LayoutBounds(), curDeck)
		if curTarget.W <= 0 || curTarget.H <= 0 {
			return
		}

		resized := math.Abs(float64(curDeck.W-m.pill.deckSize[0])) > 0.5 ||
			math.Abs(float64(curDeck.H-m.pill.deckSize[1])) > 0.5
		moved := !rectNear(curTarget, m.pill.target)
		drawRel := curTarget
		switch {
		case !m.pill.hasRect:
			// Paint the first layout immediately, then seed the springs.
			m.postTarget(false)
		case m.pill.animating() && !resized:
			drawRel = m.pill.peek()
			if moved {
				m.postTarget(true)
			}
		case moved || resized:
			m.pill.target = curTarget
			m.pill.deckSize = [2]float32{curDeck.W, curDeck.H}
			if m.canAnimatePillNow() {
				m.postTarget(false)
			}
		default:
			drawRel = m.pill.peek()
		}
		if drawRel.W <= 0 || drawRel.H <= 0 {
			return
		}

		tok := paintutil.PainterTokens(p.Theme(), m.tokens.Peek())
		vert := m.peekVert()
		rtl := m.direction.Peek() == ui.RightToLeft
		dis := p.Disabled()

		pillRadius := tok.Radius.Card
		face, edge, mark := tok.Selection.Surface, tok.Selection.Border, tok.Selection.Mark
		if !vert {
			pillRadius = tok.Radius.Control
			if !tok.Traits.FlatRestingSurfaces {
				if tok.Mode == theme.AppearanceLight {
					face = tok.Surface.Raised
				} else {
					face = theme.Composite(tok.Selection.Surface, tok.Surface.Raised)
				}
			}
		}
		if dis {
			face, edge, mark = tok.Disabled.Surface, tok.Disabled.Border, tok.Disabled.Icon
		}

		r := ui.Rect{
			X: deckRect.X + drawRel.X,
			Y: deckRect.Y + drawRel.Y,
			W: drawRel.W,
			H: drawRel.H,
		}
		if (!vert && !tok.Traits.SuppressShadows) || (vert && tok.Mode == theme.AppearanceLight) {
			tok.Shadow.Subtle.Paint(p, r, pillRadius)
		}
		p.Fill(r, paintutil.Color(p.Theme(), face), pillRadius)
		if !tok.Traits.StrokeElevation || !vert {
			p.Border(r, paintutil.Color(p.Theme(), edge), theme.BorderWidthBase, pillRadius)
		}

		if vert {
			pillInset := float32(3)
			if tok.Traits.StrokeElevation {
				pillInset = 2
			}
			barH := min(float32(16), max(float32(10), r.H-16))
			y := r.Y + (r.H-barH)/2
			x := r.X + pillInset
			if rtl {
				x = r.X + r.W - pillInset - 2.5
			}
			p.Fill(ui.Rect{X: x, Y: y, W: 2.5, H: barH}, paintutil.Color(p.Theme(), mark), 1.25)
		} else {
			barW := min(float32(28), max(float32(14), r.W-20))
			if barW > 0 && r.H >= 10 {
				x := r.X + (r.W-barW)/2
				y := r.Y + r.H - 4.5
				p.Fill(ui.Rect{X: x, Y: y, W: barW, H: 2.5}, paintutil.Color(p.Theme(), mark), 1.25)
			}
		}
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
	curIdx := -1
	for i, it := range its {
		if el, ok := m.tabEls[it.ID]; ok && el.Valid() && ui.Untrack(el.Focused) {
			curIdx = i
			break
		}
	}
	if curIdx < 0 {
		curIdx = resolveSubNavIndex(m.activeSig.Peek(), its)
	}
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
	m.selectByID(its[targetIdx].ID, true)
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

func (m *subNavMount) markTabBlurred(itemID string) {
	if m.focusedTabID != itemID {
		return
	}
	m.focusedTabID = ""
	m.prevFocusedTabID = itemID
	m.justLostListFocus = true
	if c := m.cWeak.Value(); c != nil {
		c.Post(func() {
			if m.alive {
				m.justLostListFocus = false
				m.prevFocusedTabID = ""
			}
		})
	}
}

func bindSubNavWatchers(m *subNavMount, rootSize ui.Reader[ui.Size]) {
	// Selection changes: scroll active tab into view, preserve list focus on
	// disable/removal, reset unmanaged panel scroll, link ARIA Controls, animate pill.
	lastTabID := m.resolvedIDMemo.Peek()
	selInit := false
	ui.Watch(m.resolvedIDMemo.Get, func(nextID, _ string) {
		if !selInit {
			selInit = true
			if nextID != "" {
				if tab, ok := m.tabEls[nextID]; ok && tab.Valid() && m.panelEl.Valid() {
					tab.Controls(m.panelEl)
				}
			}
			return
		}
		hadFocus := m.listEl.Valid() && ui.Untrack(m.listEl.FocusWithin)
		if !hadFocus && m.justLostListFocus && m.prevFocusedTabID != "" {
			if prev, ok := m.snapMemo.Peek().byID[m.prevFocusedTabID]; !ok || prev.Disabled {
				hadFocus = true
			}
		}
		if nextID != "" && lastTabID != "" && lastTabID != nextID && m.o.Scroll == nil {
			m.panelScroll.ScrollTo(0, 0)
		}
		if nextID != "" {
			lastTabID = nextID
		}
		if nextID == "" {
			if hadFocus && m.listEl.Valid() {
				// Keep focus off disabled tabs and let Tab leave the empty group.
				m.listEl.TabStop(false).Focus()
			}
			m.pill.clear()
			return
		}
		if tab, ok := m.tabEls[nextID]; ok && tab.Valid() {
			if m.panelEl.Valid() {
				tab.Controls(m.panelEl)
			}
			if hadFocus && !ui.Untrack(tab.Focused) {
				tab.Focus()
			}
			if m.bounded {
				tab.ScrollIntoView(ui.ScrollIntoViewOptions{})
			}
		}
		m.retargetPill(true)
	})

	// Layout/order/resize changes (excluding pure selection changes): snap pill
	// and reveal active tab after the new layout settles.
	layoutInit := false
	readers.WatchUint64(func() uint64 {
		sz := rootSize.Get()
		return hashSubNavLayout(m.isVert(), m.direction.Get(), m.snapMemo.Get().keys, math.Round(float64(sz.Width)), math.Round(float64(sz.Height)))
	}, func(_, _ uint64) {
		if !layoutInit {
			layoutInit = true
			return
		}
		if m.bounded {
			if c := m.cWeak.Value(); c != nil {
				c.Post(func() {
					if !m.alive {
						return
					}
					if id := m.resolvedIDMemo.Peek(); id != "" {
						if tab, ok := m.tabEls[id]; ok && tab.Valid() {
							tab.ScrollIntoView(ui.ScrollIntoViewOptions{})
						}
					}
				})
			}
		}
		m.retargetPill(false)
	})

	// Stop in-flight pill spring immediately when any guard engages.
	canAnimate := func() bool {
		dis := m.hostDisabled.Get()
		red := m.reduced.Get()
		hid := m.winHidden.Get()
		act := m.winActive.Get()
		vis := m.rootInView.Get()
		dVis := true
		if m.deckInView != nil {
			dVis = m.deckInView.Get()
		}
		return !dis && !red && !hid && act && vis && dVis
	}
	ui.Watch(canAnimate, func(ok, _ bool) {
		if !ok && m.pill.animating() {
			if m.pill.hasRect {
				m.pill.move(m.pill.target, m.deckEl, false)
			} else {
				m.pill.clear()
			}
		}
	})
}

func hashSubNavLayout(vert bool, dir ui.Direction, keys []string, w, h float64) uint64 {
	var sum uint64 = 14695981039346656037
	mix := func(v uint64) {
		sum ^= v
		sum *= 1099511628211
	}
	if vert {
		mix(1)
	} else {
		mix(0)
	}
	mix(uint64(dir) + 2)
	mix(math.Float64bits(w))
	mix(math.Float64bits(h))
	mix(uint64(len(keys)))
	for _, k := range keys {
		for i := 0; i < len(k); i++ {
			mix(uint64(k[i]))
		}
		mix(0xff)
	}
	return sum
}

// The four springs repaint one passive canvas without invalidating layout.
type subNavPill struct {
	x, y, w, h *ui.Animated
	canvas     ui.Element
	target     ui.Rect
	deckSize   [2]float32
	hasRect    bool
}

func newSubNavPill() *subNavPill {
	return &subNavPill{
		x: ui.NewAnimated(0, subNavPillSpring), y: ui.NewAnimated(0, subNavPillSpring),
		w: ui.NewAnimated(0, subNavPillSpring), h: ui.NewAnimated(0, subNavPillSpring),
	}
}

func (p *subNavPill) peek() ui.Rect {
	return ui.Rect{X: p.x.Peek(), Y: p.y.Peek(), W: p.w.Peek(), H: p.h.Peek()}
}

func (p *subNavPill) animating() bool {
	return !ui.Untrack(p.x.Settled) || !ui.Untrack(p.y.Settled) || !ui.Untrack(p.w.Settled) || !ui.Untrack(p.h.Settled)
}

func (p *subNavPill) repaint() {
	if p.canvas.Valid() {
		p.canvas.Repaint()
	}
}

func (p *subNavPill) clear() {
	p.hasRect = false
	p.target = ui.Rect{}
	p.x.Stop()
	p.y.Stop()
	p.w.Stop()
	p.h.Stop()
	p.repaint()
}

func (p *subNavPill) move(r ui.Rect, deck ui.Element, animate bool) {
	p.hasRect = true
	p.target = r
	if deck.Valid() {
		db := deck.LayoutBounds()
		p.deckSize = [2]float32{db.W, db.H}
	}
	if animate {
		p.x.Animate(r.X, subNavPillSpring)
		p.y.Animate(r.Y, subNavPillSpring)
		p.w.Animate(r.W, subNavPillSpring)
		p.h.Animate(r.H, subNavPillSpring)
		return
	}
	paintutil.Snap(p.x, r.X)
	paintutil.Snap(p.y, r.Y)
	paintutil.Snap(p.w, r.W)
	paintutil.Snap(p.h, r.H)
	p.repaint()
}

func bindPanelFade(sc ui.Element, scroll *ui.ScrollState, observe func(ui.Element), background func(*ui.Painter) s.Color) {
	var visible bool
	ui.Watch(func() bool { return scroll.Y() > 2 }, func(on, _ bool) {
		visible = on
		if sc.Valid() {
			sc.Repaint()
		}
	})
	ui.OnCleanup(func() {
		sc = ui.Element{}
	})
	sc.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if observe != nil {
			observe(sc)
		}
		h := min(float32(18), r.H*0.24)
		if !visible || h <= 0 || r.W <= 0 {
			return
		}
		bg := paintutil.Color(p.Theme(), background(p))
		p.FillGradient(ui.Rect{X: r.X, Y: r.Y, W: r.W, H: h}, ui.LinearGradient{
			From: bg, To: paintutil.TransparentOf(bg), Angle: 180, Start: 0.18,
		}, 0)
	})
}

func renderSubNavTab(m *subNavMount, itemID string) {
	itemMemo := ui.NewMemoFunc(func() *SubNavItem {
		item := m.snapMemo.Get().byID[itemID]
		return &item
	}, func(a, b *SubNavItem) bool { return *a == *b })
	itemDisabled := func() bool { return itemMemo.Get().Disabled }
	disabled := func() bool { return m.hostDisabled.Get() || itemDisabled() }
	activeMemo := ui.NewMemo(func() bool {
		return !itemDisabled() && m.resolvedIDMemo.Get() == itemID
	})
	label := func() string { return itemMemo.Get().Label }

	renderContent := func() {
		renderSubNavTabContent(m, itemMemo, activeMemo, disabled, label)
	}

	tab := settingsAction(label, itemDisabled, renderContent).
		Role(ui.RoleTab).
		Checked(activeMemo).
		TabStop(activeMemo.Peek()).
		Style(
			s.Direction(s.Horizontal),
			s.Align(s.Center),
			s.MinWidth(0),
			s.MinHeight(34),
			s.Cursor(s.CursorPointer),
			s.Disabled(s.Cursor(s.CursorDefault)),
			s.Dynamic(func() s.Attr {
				tok := m.tokens.Get()
				vert := m.isVert()
				active := activeMemo.Get()
				rad := tok.Radius.Control
				if vert {
					rad = tok.Radius.Card
				}
				attrs := []s.Attr{s.Radius(rad)}
				if vert {
					attrs = append(attrs,
						s.Width(s.Fill),
						s.MaxWidth(s.Auto),
						s.Shrink(0),
						s.Padding(7, 10),
						s.PaddingStart(12),
						s.Gap(8),
						s.Justify(s.Start),
					)
				} else {
					attrs = append(attrs,
						s.Width(s.Auto),
						s.Shrink(1),
						s.MaxWidth(s.Percent(100)),
						s.Padding(6, 13),
						s.Gap(7),
						s.Justify(s.Center),
					)
				}
				if !tok.Traits.StrokeElevation && !active {
					if vert {
						attrs = append(attrs,
							s.Hover(s.Background(tok.Action.GhostHover)),
							s.Pressed(s.Background(tok.Action.GhostPressed)),
						)
					} else {
						attrs = append(attrs,
							s.Hover(s.Background(tok.Surface.Hover)),
							s.Pressed(s.Background(tok.Surface.Pressed)),
						)
					}
				}
				attrs = append(attrs, s.Disabled(s.Background(s.Transparent), s.Cursor(s.CursorDefault)))
				return s.Of(attrs...)
			}),
		)

	tab.OnFocus(func(focused bool) {
		if focused {
			m.focusedTabID = itemID
			m.prevFocusedTabID = ""
			m.justLostListFocus = false
		} else {
			m.markTabBlurred(itemID)
		}
	})

	m.tabEls[itemID] = tab
	ui.OnCleanup(func() {
		m.markTabBlurred(itemID)
		if cur, ok := m.tabEls[itemID]; ok && cur == tab {
			delete(m.tabEls, itemID)
		}
		tab = ui.Element{}
	})

	ui.Watch(activeMemo.Get, func(on, _ bool) {
		if tab.Valid() {
			tab.TabStop(on)
		}
	})

	bindActionRing(tab, m.tokens, func(*theme.Tokens) float32 { return -2 })
	bindSubNavTabOverlay(m, tab, itemMemo, activeMemo, itemID)
}

func renderSubNavTabContent(
	m *subNavMount,
	itemMemo *ui.Memo[*SubNavItem],
	activeMemo *ui.Memo[bool],
	disabled func() bool,
	label prop.Text,
) {
	icon := func() *ui.SVG { return itemMemo.Get().Icon }
	badgeText := func() string { return itemMemo.Get().Badge }

	ui.Show(func() bool { return icon() != nil }, func() {
		ui.Icon(icon).AccessHidden(true).Style(
			s.Width(14),
			s.Height(14),
			s.NoShrink(true),
			s.TextColor(func() s.Color {
				tok := m.tokens.Get()
				if disabled() {
					return tok.Disabled.Icon
				}
				vert := m.isVert()
				if activeMemo.Get() {
					if vert || tok.Traits.FlatRestingSurfaces {
						return tok.Selection.Text
					}
					return tok.Selection.Mark
				}
				if vert {
					return tok.Text.Muted
				}
				return tok.Text.Tertiary
			}),
		)
	})

	ui.Text(label).Style(
		s.MinWidth(0),
		s.SingleLine(true),
		s.Ellipsis("…"),
		paintutil.LabelSize(m.tokens),
		s.Dynamic(func() s.Attr {
			tok := m.tokens.Get()
			vert := m.isVert()
			active := activeMemo.Get()
			dis := disabled()
			ink := tok.Text.Secondary
			if vert {
				ink = tok.Text.Tertiary
			}
			weight := 500
			if active {
				weight = 600
				if vert {
					ink = tok.Selection.Text
				} else {
					ink = tok.Text.Primary
				}
			}
			if dis {
				ink = tok.Disabled.Text
			}
			grow := float32(0)
			if vert {
				grow = 1
			}
			return s.Of(s.FontWeight(weight), s.TextColor(ink), s.Grow(grow))
		}),
	)

	ui.Show(func() bool { return itemMemo.Get().Modified && m.isVert() }, func() {
		ui.Box().AccessHidden(true).Style(
			s.Width(5),
			s.Height(5),
			s.Radius(theme.RadiusPill),
			s.NoShrink(true),
			s.Background(func() s.Color {
				tok := m.tokens.Get()
				if disabled() {
					return tok.Disabled.Icon
				}
				return tok.Selection.Mark
			}),
		)
	})

	ui.Show(func() bool { return badgeText() != "" }, func() {
		ui.Show(func() bool { return m.tokens.Get().Traits.FlatRestingSurfaces }, func() {
			// Keep stroke-elevation tab counts as unboxed tabular numerals.
			ui.Row().Style(s.NoShrink(true), s.Align(s.Center), s.Padding(0, 2)).Children(func() {
				ui.Text(badgeText).Style(
					s.SingleLine(true),
					s.FontWeight(500),
					s.FontFeatures("tnum"),
					s.FontSize(func() float32 { return max(float32(10), m.tokens.Get().Typography.Micro-0.5) }),
					s.TextColor(func() s.Color {
						tok := m.tokens.Get()
						if disabled() {
							return tok.Disabled.Text
						}
						if activeMemo.Get() {
							return tok.Text.Secondary
						}
						return tok.Text.Tertiary
					}),
				)
			})
		}, func() {
			badge.Text(badgeText, badge.Options{
				Subtle: true,
				Tone:   func() badge.Tone { return badge.BadgeNeutral },
				Size:   badge.BadgeSmall,
			})
		})
	})
}

func bindSubNavTabOverlay(
	m *subNavMount,
	tab ui.Element,
	itemMemo *ui.Memo[*SubNavItem],
	activeMemo *ui.Memo[bool],
	itemID string,
) {
	pressed := ui.NewSignal(false).OwnedWrite()
	mount.ObservePress(tab, pressed.Set)
	tabHovered := ui.NewSignal(false).OwnedWrite()
	tab.OnHover(tabHovered.Set)

	// Repaint DrawOver when hover, press, modified, active, or direction changes.
	readers.WatchInt(func() int {
		it := itemMemo.Get()
		v := 0
		if tabHovered.Get() {
			v |= 1 << 0
		}
		if pressed.Get() {
			v |= 1 << 1
		}
		if activeMemo.Get() {
			v |= 1 << 2
		}
		if it.Modified {
			v |= 1 << 3
		}
		if it.Disabled {
			v |= 1 << 4
		}
		if m.isVert() {
			v |= 1 << 5
		}
		if m.direction.Get() == ui.RightToLeft {
			v |= 1 << 6
		}
		return v
	}, func(_, _ int) {
		if tab.Valid() {
			tab.Repaint()
		}
	})

	tab.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if r.W <= 0 || r.H <= 0 {
			return
		}
		tok := paintutil.PainterTokens(p.Theme(), m.tokens.Peek())
		it := itemMemo.Peek()
		vert := m.peekVert()
		rtl := m.direction.Peek() == ui.RightToLeft
		active := activeMemo.Peek()
		dis := p.Disabled() || it.Disabled

		tabRadius := tok.Radius.Control
		if vert {
			tabRadius = tok.Radius.Card
		}

		var perimeter s.Color
		if !dis && tok.Traits.StrokeElevation && (vert || !active) {
			if pressed.Peek() {
				perimeter = tok.Action.GhostBorderPressed
			} else if tabHovered.Peek() {
				perimeter = tok.Action.GhostBorderHover
			}
		}
		if perimeter.A != 0 {
			p.Border(r, paintutil.Color(p.Theme(), perimeter), theme.BorderWidthBase, tabRadius)
		}

		if it.Modified && !vert {
			dotInk := tok.Selection.Mark
			if dis {
				dotInk = tok.Disabled.Icon
			}
			x := r.X + r.W - 8
			if rtl {
				x = r.X + 3
			}
			p.Fill(ui.Rect{X: x, Y: r.Y + 5, W: 5, H: 5}, paintutil.Color(p.Theme(), dotInk), 2.5)
		}
	})

	blocked := mount.GuardSelfRelease(tab, nil)
	tab.OnClick(func() {
		if blocked() {
			return
		}
		m.selectByID(itemID, true)
	})
}

func subNavRelativeBounds(tab, deck ui.Rect) ui.Rect {
	return ui.Rect{X: tab.X - deck.X, Y: tab.Y - deck.Y, W: tab.W, H: tab.H}
}

func rectNear(a, b ui.Rect) bool {
	return math.Abs(float64(a.X-b.X)) <= 0.5 &&
		math.Abs(float64(a.Y-b.Y)) <= 0.5 &&
		math.Abs(float64(a.W-b.W)) <= 0.5 &&
		math.Abs(float64(a.H-b.H)) <= 0.5
}

func resolveSubNavIndex(activeID string, items []SubNavItem) int {
	for i, item := range items {
		if item.ID == activeID && !item.Disabled {
			return i
		}
	}
	for i, item := range items {
		if !item.Disabled {
			return i
		}
	}
	return -1
}

func firstEnabledSubNav(items []SubNavItem) int {
	for i, item := range items {
		if !item.Disabled {
			return i
		}
	}
	return -1
}

func lastEnabledSubNav(items []SubNavItem) int {
	for i := len(items) - 1; i >= 0; i-- {
		if !items[i].Disabled {
			return i
		}
	}
	return -1
}

func stepEnabledSubNav(items []SubNavItem, cur, delta int) int {
	n := len(items)
	if n == 0 {
		return -1
	}
	for step := 1; step <= n; step++ {
		idx := (cur + delta*step + n*step) % n
		if !items[idx].Disabled {
			return idx
		}
	}
	return -1
}

func subNavRailSize(configured, width float32, vertical bool) (float32, float32) {
	railWidth := configured
	if railWidth <= 0 {
		railWidth = 176
	}
	railGap := float32(24)
	if vertical && width > 0 {
		if width < railWidth+220 {
			railWidth = min(railWidth, max(float32(108), width*0.38), width/2)
		}
		railGap = min(railGap, width*0.15)
	}
	return railWidth, railGap
}
