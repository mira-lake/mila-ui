package settings

import (
	"math"
	"sync"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	i18nui "github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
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
	bounded   ui.Reader[bool]
	maxPanelH ui.Reader[float32]
	insetH    float32
	sheetBg   ui.Reader[s.Color]
}

var (
	cardHostMu sync.Mutex
	cardHosts  = map[*ui.Context][]cardPanelHost{}
)

func pushCardPanelHost(c *ui.Context, bounded ui.Reader[bool], maxPanelH ui.Reader[float32], insetH float32, sheetBg ui.Reader[s.Color]) func() {
	if c == nil {
		return func() {}
	}
	cardHostMu.Lock()
	cardHosts[c] = append(cardHosts[c], cardPanelHost{
		active:    true,
		bounded:   bounded,
		maxPanelH: maxPanelH,
		insetH:    insetH,
		sheetBg:   sheetBg,
	})
	cardHostMu.Unlock()
	return func() {
		cardHostMu.Lock()
		stack := cardHosts[c]
		if len(stack) > 1 {
			cardHosts[c] = stack[:len(stack)-1]
		} else {
			delete(cardHosts, c)
		}
		cardHostMu.Unlock()
	}
}

func activeCardPanelHost(c *ui.Context) (cardPanelHost, bool) {
	if c == nil {
		return cardPanelHost{}, false
	}
	cardHostMu.Lock()
	stack := cardHosts[c]
	if len(stack) == 0 {
		cardHostMu.Unlock()
		return cardPanelHost{}, false
	}
	top := stack[len(stack)-1]
	cardHostMu.Unlock()
	return top, top.active
}

func renderCardSubNav(
	c *ui.Context,
	probe *hostProbe,
	tokens ui.Reader[*theme.Tokens],
	activeSigMemo *ui.Memo[*ui.Signal[string]],
	itemsMemo *ui.Memo[[]SubNavItem],
	resolvedIDMemo *ui.Memo[string],
	o SubNavOptions,
	readLabel func() string,
	ownDisabled *ui.Memo[bool],
	hostDisabled *ui.Memo[bool],
	reduced *ui.Memo[bool],
	boundedMemo *ui.Memo[bool],
	wrapPanelScrollMemo *ui.Memo[bool],
	panelScroll *ui.ScrollState,
	content func(activeID string),
) {
	sheetBgMemo := ui.NewMemo(func() s.Color {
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

	layout := ui.Column().
		Disabled(ownDisabled).
		DimDisabled(false).
		Style(
			s.Width(s.Fill),
			s.MinWidth(0),
			s.Gap(0),
			s.Overflow(s.Clip),
			s.Dynamic(func() s.Attr {
				tok := tokens.Get()
				attrs := []s.Attr{
					tok.PanelStyle(),
					s.Background(sheetBgMemo.Get()),
					s.Disabled(s.BorderWidth(theme.BorderWidthBase), s.BorderColor(tok.Disabled.Border)),
				}
				if tok.Mode == theme.AppearanceLight {
					attrs = append(attrs, tok.Shadow.Subtle.Attr())
				}
				if boundedMemo.Get() {
					attrs = append(attrs, s.Shrink(1), s.MinHeight(0))
				} else {
					attrs = append(attrs, s.Shrink(0), s.MinHeight(s.Auto))
				}
				return s.Of(attrs...)
			}),
		)

	// Rotate across a fixed pool of mirror signals per host-binding transition
	// so tabs.Tabs detects ActiveIDFunc swaps (including A -> B and A -> nil -> A)
	// through SelectedIDFunc without mutating an explicit missing/disabled caller ID
	// or allocating signals inside reactive bindings.
	initID := ui.Untrack(resolvedIDMemo.Get)
	var proxyPool [8]*ui.Signal[string]
	for i := range proxyPool {
		proxyPool[i] = ui.NewSignal(initID)
	}
	var mirrorHost *ui.Signal[string]
	proxyIdx := -1
	selectedProxyMemo := ui.NewMemo(func() *ui.Signal[string] {
		host := activeSigMemo.Get()
		if proxyIdx < 0 || host != mirrorHost {
			mirrorHost = host
			proxyIdx = (proxyIdx + 1) % len(proxyPool)
		}
		return proxyPool[proxyIdx]
	})

	lastTabID := initID
	ui.Watch(func() struct {
		proxy *ui.Signal[string]
		id    string
	} {
		return struct {
			proxy *ui.Signal[string]
			id    string
		}{
			proxy: selectedProxyMemo.Get(),
			id:    resolvedIDMemo.Get(),
		}
	}, func(cur, _ struct {
		proxy *ui.Signal[string]
		id    string
	}) {
		if cur.id != "" && lastTabID != "" && lastTabID != cur.id && o.Scroll == nil {
			panelScroll.ScrollTo(0, 0)
		}
		if cur.id != "" {
			lastTabID = cur.id
		}
		for _, p := range proxyPool {
			if p.Peek() != cur.id {
				p.Set(cur.id)
			}
		}
	})

	// Build tabs.Item slice reactively; each item captures its own id so
	// MountActiveOnly mounts the exact active panel without cross-tab closure churn.
	tabItemsMemo := ui.NewMemoFunc(func() []tabs.Item {
		items := itemsMemo.Get()
		modifiedTip := i18nui.TextFor(i18nui.ResolveLocaleIn(c), "settingsModified", nil)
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
					renderCardSubNavPanel(c, layout, itemID, boundedMemo, wrapPanelScrollMemo, panelScroll, sheetBgMemo, content)
				},
			}
		}
		return out
	}, nil)

	layout.Children(func() {
		t := tabs.Tabs(ui.Untrack(selectedProxyMemo.Get), tabItemsMemo, tabs.Options{
			SelectedIDFunc:   selectedProxyMemo.Get,
			LabelFunc:        readLabel,
			Variant:          tabs.Plucked,
			StripInset:       cardSubNavStripInset,
			MountActiveOnly:  true,
			FillContent:      false,
			DisabledFunc:     ownDisabled.Get,
			ReduceMotionFunc: reduced.Get,
			OnSelect: func(next string) {
				if probe.SyncDisabled() || hostDisabled.Peek() {
					return
				}
				activeSig := ui.Untrack(activeSigMemo.Get)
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
		})
		t.Style(
			s.Gap(0),
			s.Dynamic(func() s.Attr {
				if boundedMemo.Get() {
					return s.Of(s.Shrink(1), s.MinHeight(0))
				}
				return s.Of(s.Shrink(0), s.MinHeight(s.Auto))
			}),
		)
	})
}

func renderCardSubNavPanel(
	c *ui.Context,
	cardLayout ui.Element,
	currentID string,
	boundedMemo *ui.Memo[bool],
	wrapPanelScrollMemo *ui.Memo[bool],
	panelScroll *ui.ScrollState,
	sheetBgMemo *ui.Memo[s.Color],
	content func(activeID string),
) {
	ui.DynamicOn(wrapPanelScrollMemo.Get, func(wrapScroll bool) {
		panelClampH := ui.NewSignal[float32](0)
		alive := true
		postPending := false
		var latestClamp float32
		ui.OnCleanup(func() { alive = false })

		// Reset clamp when card bounds change so growing viewports re-expand cleanly.
		cardSize := cardLayout.Size()
		winSize := c.Size()
		sizeInit := false
		ui.Watch(func() [5]float32 {
			cs := cardSize.Get()
			ws := winSize.Get()
			b := float32(0)
			if boundedMemo.Get() {
				b = 1
			}
			return [5]float32{cs.Width, cs.Height, ws.Width, ws.Height, b}
		}, func(_, _ [5]float32) {
			if !sizeInit {
				sizeInit = true
				return
			}
			if panelClampH.Peek() != 0 {
				panelClampH.Set(0)
			}
		})

		observeOverflow := func(panelEl ui.Element) {
			if !panelEl.Valid() || !cardLayout.Valid() {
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
				if !postPending && alive {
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
					s.Dynamic(func() s.Attr {
						if h := panelClampH.Get(); h > 0 {
							return s.MaxHeight(h)
						}
						return s.MaxHeight(s.Auto)
					}),
				)
			showFadeMemo := ui.NewMemo(func() bool { return panelScroll.Y() > 2 })
			ui.Watch(showFadeMemo.Get, func(_, _ bool) {
				if sc.Valid() {
					sc.Repaint()
				}
			})
			sc.DrawOver(func(pt *ui.Painter, r ui.Rect) {
				observeOverflow(sc)
				if !showFadeMemo.Peek() {
					return
				}
				fadeH := min(float32(18), r.H*0.24)
				if fadeH > 0 && r.W > 0 {
					fadeBg := resolveColor(pt, sheetBgMemo.Peek())
					pt.FillGradient(ui.Rect{X: r.X, Y: r.Y, W: r.W, H: fadeH}, ui.LinearGradient{
						From:  fadeBg,
						To:    paintutil.TransparentOf(fadeBg),
						Angle: 180,
						Start: 0.18,
					}, 0)
				}
			})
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

		col := ui.Column().Style(
			s.Width(s.Fill),
			s.MinWidth(0),
			s.Gap(22),
			s.Height(s.Auto),
			s.Dynamic(func() s.Attr {
				if boundedMemo.Get() {
					// Leave horizontal edges unpadded so a PanelOwnsScroll child (such as
					// PinnedStage) can keep its scrollbar flush on the card border while
					// applying symmetric cardSubNavInsetH padding inside its scroll content.
					// Apply only MaxHeight so shortened content hugs bottom without blank space.
					attrs := []s.Attr{s.Shrink(1), s.MinHeight(0), s.Padding(14, 0, 0, 0)}
					if h := panelClampH.Get(); h > 0 {
						attrs = append(attrs, s.MaxHeight(h))
					} else {
						attrs = append(attrs, s.MaxHeight(s.Auto))
					}
					return s.Of(attrs...)
				}
				return s.Of(s.Shrink(0), s.MinHeight(s.Auto), s.MaxHeight(s.Auto), s.Padding(14, cardSubNavInsetH, cardSubNavInsetH, cardSubNavInsetH))
			}),
		)
		col.DrawOver(func(_ *ui.Painter, _ ui.Rect) {
			if boundedMemo.Peek() {
				observeOverflow(col)
			}
		})
		col.Children(func() {
			if content != nil && currentID != "" {
				pop := pushCardPanelHost(c, boundedMemo, panelClampH, cardSubNavInsetH, sheetBgMemo)
				defer pop()
				content(currentID)
			}
		})
	})
}
