package settings

import (
	"math"
	"sync"
	"weak"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	i18nui "github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/tabs"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// SubNavStyle chooses the visual presentation of horizontal secondary
// navigation tabs above their content panel.
type SubNavStyle uint8

const (
	// SubNavStyleDefault renders a standalone segmented pill tray above the
	// content panel.
	SubNavStyleDefault SubNavStyle = iota
	// SubNavStyleCard wraps the horizontal tab strip and content panel inside a
	// single theme card using plucked underline tabs along the header seam.
	// Under SubNavAuto it remains a horizontal card (with strip overflow
	// scrolling) so resizing never tears down panel state; explicit
	// SubNavVertical overrides it to render the vertical side rail.
	SubNavStyleCard
)

const (
	cardSubNavStripInset float32 = 8
	cardSubNavInsetH     float32 = 20
)

type cardPanelHost struct {
	frame     ui.Element
	bounded   bool
	maxPanelH ui.Reader[float32]
	sheetBg   ui.Reader[s.Color]
}

// Each window has its own stack of panels during construction and layout.
type cardPanelScope struct {
	panels int
	active *cardPanelHost
}

// cardPanelLayout keeps the native column responsible for flex layout.
// Restoring the scope around both passes also covers nested panels and
// descendants added later by the caller's ui.Show.
type cardPanelLayout struct {
	scope  *cardPanelScope
	host   *cardPanelHost
	column ui.Element
	height *ui.Signal[float32]
	width  float32
}

// ContentSize measures the panel column at its last assigned width.
func (p *cardPanelLayout) ContentSize() (float32, float32) {
	prev := p.scope.active
	p.scope.active = p.host
	defer func() { p.scope.active = prev }()
	return p.column.MeasureWithin(p.width, 1e30)
}

// Place lays out the native column inside the available panel bounds.
func (p *cardPanelLayout) Place(w, h float32) {
	prev := p.scope.active
	p.scope.active = p.host
	defer func() { p.scope.active = prev }()
	p.width = w
	// A change inside a Placer can rerun Place alone. Publish the measured
	// height so the surrounding column can also shrink or expand.
	_, natural := p.column.MeasureWithin(w, 1e30)
	p.height.Set(natural)
	p.column.Place(0, 0, w, h)
}

var (
	cardHostMu sync.Mutex
	cardHosts  = map[weak.Pointer[ui.Context]]*cardPanelScope{}
)

func mountCardPanelContent(c weak.Pointer[ui.Context], col ui.Element, host *cardPanelHost, observe func(ui.Element), content func()) {
	cardHostMu.Lock()
	scope := cardHosts[c]
	if scope == nil {
		scope = &cardPanelScope{}
		cardHosts[c] = scope
	}
	scope.panels++
	cardHostMu.Unlock()
	layout := &cardPanelLayout{scope: scope, host: host, width: 1e30, height: ui.NewSignal[float32](-1).OwnedWrite()}
	ui.OnCleanup(func() {
		col = ui.Element{}
		layout.column = ui.Element{}
		host.frame = ui.Element{}
		cardHostMu.Lock()
		scope.panels--
		if scope.panels == 0 {
			delete(cardHosts, c)
		}
		cardHostMu.Unlock()
	})

	if observe != nil {
		col.DrawOver(func(*ui.Painter, ui.Rect) { observe(col) })
	}
	prev := scope.active
	scope.active = host
	defer func() { scope.active = prev }()
	col.Children(func() {
		host.frame = ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.MinHeight(0), s.Shrink(1),
			s.Height(func() s.Length {
				if h := layout.height.Get(); h >= 0 {
					return s.Px(h)
				}
				return s.Auto
			})).Placer(layout)
		host.frame.Children(func() {
			layout.column = ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(22))
			layout.column.Children(content)
		})
	})
}

// A deferred stage binds once during layout, before the first paint.
// Clearing scope records completion even for standalone siblings.
type stagePanelBinding struct {
	scope *cardPanelScope
	host  *ui.Signal[*cardPanelHost]
}

// ContentSize reserves no space for the layout binding.
func (*stagePanelBinding) ContentSize() (float32, float32) { return 0, 0 }

// Place binds the nearest enclosing panel once, including a nil panel.
func (b *stagePanelBinding) Place(_, _ float32) {
	if b.scope != nil {
		host := b.scope.active
		b.scope = nil
		if host != nil {
			b.host.Set(host)
			// The new insets may change the column's height in this pass.
			host.frame.Relayout()
		}
	}
}

func stagePanel(c weak.Pointer[ui.Context], root ui.Element) func() *cardPanelHost {
	cardHostMu.Lock()
	scope := cardHosts[c]
	cardHostMu.Unlock()
	if scope == nil {
		return func() *cardPanelHost { return nil }
	}
	if host := scope.active; host != nil {
		return func() *cardPanelHost { return host }
	}
	host := ui.NewSignal[*cardPanelHost](nil).OwnedWrite()
	probe, _ := paintutil.PassiveLeaf(root, s.Of(s.Position(s.Absolute), s.Size(0)))
	probe.Placer(&stagePanelBinding{scope: scope, host: host})
	return host.Get
}

func renderCardSubNav(
	c *ui.Context,
	root ui.Element,
	tokens ui.Reader[*theme.Tokens],
	hostDisabled *settingsDisabled,
	activeSig *ui.Signal[string],
	snapMemo *ui.Memo[*subNavItemSnap],
	resolvedIDMemo *ui.Memo[string],
	o SubNavOptions,
	bounded bool,
	wrapPanelScroll bool,
	panelScroll *ui.ScrollState,
	content func(activeID string),
) {
	cWeak := weak.Make(c)
	sheetBg := readers.Func[s.Color](func() s.Color {
		return tokens.Get().Surface.Card
	})

	shrinkStyle := s.Of(s.Shrink(0), s.MinHeight(s.Auto))
	if bounded {
		shrinkStyle = s.Of(s.Shrink(1), s.MinHeight(0))
	}

	root.Style(
		s.Overflow(s.Clip),
		shrinkStyle,
		s.Dynamic(func() s.Attr {
			tok := tokens.Get()
			dis := hostDisabled.Get()
			attrs := []s.Attr{
				tok.PanelStyle(),
				s.Background(sheetBg.Get()),
			}
			if dis {
				attrs = append(attrs, s.BorderWidth(theme.BorderWidthBase), s.BorderColor(tok.Disabled.Border))
			}
			attrs = append(attrs, tok.Shadow.LightSubtle.Attr())
			return s.Of(attrs...)
		}),
	)

	selectedProxy := ui.NewSignal(resolvedIDMemo.Peek()).OwnedWrite()

	// Tabs publishes a tentative selection before OnSelect. Mount the body
	// from the accepted ID so a rejection also keeps local state and scroll.
	panelID := ui.NewSignal(resolvedIDMemo.Peek()).OwnedWrite()
	selecting := false
	lastTabID := resolvedIDMemo.Peek()
	syncSelected := func(curID string) {
		if curID != "" && lastTabID != "" && lastTabID != curID && wrapPanelScroll && o.Scroll == nil {
			panelScroll.ScrollTo(0, 0)
		}
		if curID != "" {
			lastTabID = curID
		}
		panelID.Set(curID)
		if selectedProxy.Peek() != curID {
			selectedProxy.Set(curID)
		}
	}
	readers.WatchString(resolvedIDMemo.Get, func(id, _ string) {
		if !selecting {
			syncSelected(id)
		}
	})

	tabItems := func() []tabs.Item {
		items := snapMemo.Get().items
		var modifiedTip string
		out := make([]tabs.Item, len(items))
		for i, item := range items {
			label := item.Label
			if item.Badge != "" {
				label = item.Label + " · " + item.Badge
			}
			attention := ""
			if item.Modified {
				if modifiedTip == "" {
					modifiedTip = i18nui.TextFor(i18nui.ResolveLocaleIn(cWeak.Value()), "settingsModified", nil)
				}
				attention = modifiedTip
			}
			itemID := item.ID
			out[i] = tabs.Item{
				ID:        itemID,
				Label:     label,
				Icon:      item.Icon,
				Disabled:  item.Disabled,
				Attention: attention,
				Content: func() {
					ui.Show(func() bool { return panelID.Get() == itemID }, func() {
						renderCardSubNavPanel(cWeak, root, itemID, bounded, wrapPanelScroll, panelScroll, sheetBg, content)
					})
				},
			}
		}
		return out
	}

	root.Children(func() {
		tabs.Tabs(selectedProxy, tabItems, tabs.Options{
			Label:       o.Label,
			Variant:     tabs.Plucked,
			StripInset:  cardSubNavStripInset,
			FillContent: false,
			OnSelect: func(next string) {
				if !hostDisabled.syncNow() && activeSig.Peek() != next {
					selecting = true
					activeSig.Set(next)
					if o.OnChange != nil {
						o.OnChange(next)
					}
					selecting = false
				}
				// A rejected selection can leave the resolved memo unchanged.
				syncSelected(resolvedIDMemo.Peek())
			},
		}).Style(s.Gap(0), shrinkStyle)
	})
}

func renderCardSubNavPanel(
	cWeak weak.Pointer[ui.Context],
	cardLayout ui.Element,
	currentID string,
	bounded bool,
	wrapScroll bool,
	panelScroll *ui.ScrollState,
	sheetBg ui.Reader[s.Color],
	content func(activeID string),
) {
	mountContent := func() {
		if content != nil && currentID != "" {
			content(currentID)
		}
	}
	if !bounded {
		col := ui.Column().Style(
			s.Width(s.Fill),
			s.MinWidth(0),
			s.Height(s.Auto),
			s.Shrink(0),
			s.MinHeight(s.Auto),
			s.MaxHeight(s.Auto),
			s.Padding(14, cardSubNavInsetH, cardSubNavInsetH, cardSubNavInsetH),
		)
		mountCardPanelContent(cWeak, col, &cardPanelHost{sheetBg: sheetBg}, nil, mountContent)
		return
	}

	panelClampH, observeOverflow := bindCardPanelClamp(cWeak, cardLayout)

	maxHeightAttr := s.MaxHeight(func() s.Length {
		if h := panelClampH.Get(); h > 0 {
			return s.Px(h)
		}
		return s.Auto
	})

	if wrapScroll {
		// Keep padding inside the scroll viewport so the native vertical scrollbar
		// sits flush along the card's inner right border clear of row controls,
		// while applying only MaxHeight so shortened content hugs bottom tightly.
		sc := ui.ScrollView().
			TrackScroll(panelScroll).
			Style(
				s.Width(s.Fill),
				s.MinWidth(0),
				s.MinHeight(0),
				s.Shrink(1),
				s.Height(s.Auto),
				maxHeightAttr,
			)
		bindPanelFade(sc, panelScroll, observeOverflow, func(*ui.Painter) s.Color { return sheetBg.Peek() })
		sc.Children(func() {
			col := ui.Column().Style(
				s.Width(s.Fill),
				s.MinWidth(0),
				s.Padding(14, cardSubNavInsetH, cardSubNavInsetH, cardSubNavInsetH),
			)
			mountCardPanelContent(cWeak, col, &cardPanelHost{bounded: true, sheetBg: sheetBg}, nil, mountContent)
		})
		return
	}

	// Leave horizontal edges unpadded so a PanelOwnsScroll child (such as
	// PinnedStage) can keep its scrollbar flush on the card border while
	// applying symmetric cardSubNavInsetH padding inside its scroll content.
	// Apply only MaxHeight so shortened content hugs bottom without blank space.
	col := ui.Column().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Height(s.Auto),
		s.Shrink(1),
		s.MinHeight(0),
		s.Padding(14, 0, 0, 0),
		maxHeightAttr,
	)
	mountCardPanelContent(cWeak, col, &cardPanelHost{
		bounded:   true,
		maxPanelH: panelClampH,
		sheetBg:   sheetBg,
	}, observeOverflow, mountContent)
}

func bindCardPanelClamp(cWeak weak.Pointer[ui.Context], cardLayout ui.Element) (*ui.Signal[float32], func(ui.Element)) {
	panelClampH := ui.NewSignal[float32](0).OwnedWrite()
	alive := true
	postPending := false
	var latestClamp float32
	ui.OnCleanup(func() {
		alive = false
		cardLayout = ui.Element{}
	})

	// Reset clamp when card bounds change so growing viewports re-expand cleanly.
	cardSize := cardLayout.Size()
	var winSize ui.Reader[ui.Size]
	if c := cWeak.Value(); c != nil {
		winSize = c.Size()
	}
	sizeInit := false
	readers.WatchUint64(func() uint64 {
		cs := cardSize.Get()
		var ws ui.Size
		if winSize != nil {
			ws = winSize.Get()
		}
		return packFourFloat32(cs.Width, cs.Height, ws.Width, ws.Height)
	}, func(_, _ uint64) {
		if !sizeInit {
			sizeInit = true
			return
		}
		if panelClampH.Peek() != 0 {
			panelClampH.Set(0)
		}
	})

	observeOverflow := func(panelEl ui.Element) {
		if !alive || !panelEl.Valid() || !cardLayout.Valid() {
			return
		}
		cb := cardLayout.LayoutBounds()
		pb := panelEl.LayoutBounds()
		if cb.H <= 0 || pb.H <= 0 {
			return
		}
		// Account for the card's bottom border (1 DIP).
		avail := cb.Y + cb.H - pb.Y - theme.BorderWidthBase
		if avail <= 0 {
			return
		}
		curClamp := panelClampH.Peek()
		if pb.H > avail+0.5 && math.Abs(float64(avail-curClamp)) > 0.5 {
			latestClamp = avail
			if !postPending {
				if c := cWeak.Value(); c != nil {
					postPending = true
					c.Post(func() {
						postPending = false
						if alive && latestClamp > 0 {
							panelClampH.Set(latestClamp)
						}
					})
				}
			}
		}
	}

	return panelClampH, observeOverflow
}

func packFourFloat32(a, b, c, d float32) uint64 {
	var h uint64 = 14695981039346656037
	for _, v := range [4]uint32{math.Float32bits(a), math.Float32bits(b), math.Float32bits(c), math.Float32bits(d)} {
		h ^= uint64(v)
		h *= 1099511628211
	}
	return h
}
