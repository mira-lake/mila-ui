package settings

import (
	"math"
	"sync"
	"weak"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	i18nui "github.com/mira-lake/mila-ui/internal/uishared/i18n"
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
	active    bool
	bounded   bool
	maxPanelH ui.Reader[float32]
	insetH    float32
	sheetBg   ui.Reader[s.Color]
}

var (
	cardHostMu sync.Mutex
	cardHosts  = map[*ui.Context]cardPanelHost{}
)

// Panel content is built synchronously. Save the enclosing panel on the
// caller's stack so nested builders restore it even when content panics.
func swapCardPanelHost(c *ui.Context, next cardPanelHost) cardPanelHost {
	cardHostMu.Lock()
	defer cardHostMu.Unlock()
	prev := cardHosts[c]
	if next.active {
		cardHosts[c] = next
	} else {
		delete(cardHosts, c)
	}
	return prev
}

func activeCardPanelHost(c *ui.Context) (cardPanelHost, bool) {
	cardHostMu.Lock()
	defer cardHostMu.Unlock()
	host, ok := cardHosts[c]
	return host, ok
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
		tok := tokens.Get()
		switch {
		case tok.Mode == theme.AppearanceLight:
			return tok.Surface.Raised
		case tok.Traits.FlatRestingSurfaces:
			return tok.Surface.Canvas
		default:
			return tok.Surface.Base
		}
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
			if tok.Mode == theme.AppearanceLight {
				attrs = append(attrs, tok.Shadow.Subtle.Attr())
			}
			return s.Of(attrs...)
		}),
	)

	selectedProxy := ui.NewSignal(resolvedIDMemo.Peek()).OwnedWrite()

	lastTabID := resolvedIDMemo.Peek()
	readers.WatchString(resolvedIDMemo.Get, func(curID, _ string) {
		if curID != "" && lastTabID != "" && lastTabID != curID && o.Scroll == nil {
			panelScroll.ScrollTo(0, 0)
		}
		if curID != "" {
			lastTabID = curID
		}
		if selectedProxy.Peek() != curID {
			selectedProxy.Set(curID)
		}
	})

	// Build tabs.Item slice reactively; each item captures its own id so
	// MountActiveOnly mounts the exact active panel without cross-tab closure churn.
	tabItems := func() []tabs.Item {
		items := snapMemo.Get().items
		modifiedTip := i18nui.TextFor(i18nui.ResolveLocaleIn(cWeak.Value()), "settingsModified", nil)
		out := make([]tabs.Item, len(items))
		for i, item := range items {
			label := item.Label
			if item.Badge != "" {
				label = item.Label + " · " + item.Badge
			}
			attention := ""
			if item.Modified {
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
					renderCardSubNavPanel(cWeak, root, itemID, bounded, wrapPanelScroll, panelScroll, sheetBg, content)
				},
			}
		}
		return out
	}

	root.Children(func() {
		tabs.Tabs(selectedProxy, tabItems, tabs.Options{
			Label:           o.Label,
			Variant:         tabs.Plucked,
			StripInset:      cardSubNavStripInset,
			MountActiveOnly: true,
			FillContent:     false,
			OnSelect: func(next string) {
				if hostDisabled.syncNow() {
					if cur := resolvedIDMemo.Peek(); selectedProxy.Peek() != cur {
						selectedProxy.Set(cur)
					}
					return
				}
				if activeSig.Peek() != next {
					if o.Scroll == nil {
						panelScroll.ScrollTo(0, 0)
					}
					lastTabID = next
					activeSig.Set(next)
					if o.OnChange != nil {
						o.OnChange(next)
					}
				}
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
	if !bounded {
		ui.Column().Style(
			s.Width(s.Fill),
			s.MinWidth(0),
			s.Gap(22),
			s.Height(s.Auto),
			s.Shrink(0),
			s.MinHeight(s.Auto),
			s.MaxHeight(s.Auto),
			s.Padding(14, cardSubNavInsetH, cardSubNavInsetH, cardSubNavInsetH),
		).Children(func() {
			if content != nil && currentID != "" {
				mountCardPanelContent(cWeak.Value(), cardPanelHost{
					active:  true,
					bounded: false,
					insetH:  cardSubNavInsetH,
					sheetBg: sheetBg,
				}, currentID, content)
			}
		})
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
			ui.Column().Style(
				s.Width(s.Fill),
				s.MinWidth(0),
				s.Padding(14, cardSubNavInsetH, cardSubNavInsetH, cardSubNavInsetH),
				s.Gap(22),
			).Children(func() {
				if content != nil && currentID != "" {
					content(currentID)
				}
			})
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
		s.Gap(22),
		s.Height(s.Auto),
		s.Shrink(1),
		s.MinHeight(0),
		s.Padding(14, 0, 0, 0),
		maxHeightAttr,
	)
	col.DrawOver(func(_ *ui.Painter, _ ui.Rect) {
		observeOverflow(col)
	})
	ui.OnCleanup(func() {
		col = ui.Element{}
	})
	col.Children(func() {
		if content != nil && currentID != "" {
			mountCardPanelContent(cWeak.Value(), cardPanelHost{
				active:    true,
				bounded:   true,
				maxPanelH: panelClampH,
				insetH:    cardSubNavInsetH,
				sheetBg:   sheetBg,
			}, currentID, content)
		}
	})
}

func mountCardPanelContent(c *ui.Context, host cardPanelHost, currentID string, content func(string)) {
	if c == nil {
		content(currentID)
		return
	}
	prev := swapCardPanelHost(c, host)
	defer swapCardPanelHost(c, prev)
	content(currentID)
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
