package settings

import (
	"math"
	"slices"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/badge"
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

// SubNavOptions configures an in-page secondary navigation layout (B + C).
// When ViewportHeight > 0 or FillHeight is true, the navigation rail or strip
// stays pinned while the active content panel scrolls independently.
type SubNavOptions struct {
	// Label is the accessible name of the tablist.
	Label string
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
	// ReduceMotion disables tab transition animations in addition to system settings.
	ReduceMotion bool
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

type subNavLocal struct {
	vertical    bool
	width       float32
	height      float32
	lastIndex   int
	fallbackID  string
	panelScroll ui.ScrollState
	navScroll   ui.ScrollState
	lastTabID   string
	pool        *handlepool.Pool
}

// TrackScroll binds the embedded Handle. A caller's Scroll keeps its binding
// across mounts, so only the two internal scroll states use these leases.
func (s *subNavLocal) ownedScroll(scroll *ui.ScrollState) *ui.ScrollState {
	if scroll.Handle == (ui.Handle{}) {
		scroll.Handle = s.pool.Take()
	}
	return scroll
}

// Close returns both mount-owned scroll handles to their window.
func (s *subNavLocal) Close() error {
	s.pool.Put(s.navScroll.Handle)
	s.pool.Put(s.panelScroll.Handle)
	s.navScroll.Handle, s.panelScroll.Handle = ui.Handle{}, ui.Handle{}
	return nil
}

var subNavPillSpring = ui.Animation{Spring: ui.SpringOptions{Duration: theme.DurationSlow, Bounce: .06}}

// SubNavLayout composes in-page secondary navigation (horizontal tabs or a
// vertical rail) with the active content panel using native MyGo TabsBase for
// roving keyboard focus, arrow/Home/End navigation, and tab-to-panel ARIA
// linkage. The caller owns activeID; when activeID is nil, SubNavLayout retains
// its active tab in keyed local state. If activeID is empty or points to a
// missing/disabled item, the first enabled item is presented.
func SubNavLayout(c *ui.Context, activeID *string, items []SubNavItem, o SubNavOptions, content func(activeID string)) ui.Element {
	// OnChange can edit the caller's slice while the selected tab and panel
	// are being linked. Use the same items for building and resolving tabs.
	items = slices.Clone(items)
	tok := theme.TokensOf(c)
	rtl := c.Direction() == ui.RightToLeft

	bounded := o.ViewportHeight > 0 || o.FillHeight
	root := ui.Column(c).FillWidth().MinWidth(0).Gap(0)
	disabled, sampleDisabled := effectiveDisabled(c, root, false)
	local := ui.Local(root, "settings-subnav", func() subNavLocal { return subNavLocal{pool: handlepool.For(c)} })
	wrapPanelScroll := bounded && !o.PanelOwnsScroll
	panelScroll := o.Scroll
	if wrapPanelScroll && panelScroll == nil {
		panelScroll = local.ownedScroll(&local.panelScroll)
	}

	if activeID == nil {
		activeID = &local.fallbackID
	}

	resolvedIdx := resolveSubNavIndex(*activeID, items)
	if resolvedIdx >= 0 && *activeID == "" {
		*activeID = items[resolvedIdx].ID
	}
	index := resolvedIdx
	if index < 0 {
		index = 0
	}

	breakpoint := o.VerticalBreakpoint
	if breakpoint <= 0 {
		breakpoint = 720
	}
	bounds := root.LayoutBounds()
	width := bounds.W
	if bounded || o.Orientation != SubNavHorizontal {
		services := c.Services()
		root.DrawOver(func(_ *ui.Painter, r ui.Rect) {
			if math.Abs(float64(r.W-width)) > 0.5 || (bounded && math.Abs(float64(r.H-bounds.H)) > 0.5) {
				services.Invalidate()
			}
		})
	}
	vertical := o.Orientation == SubNavVertical
	if o.Orientation == SubNavAuto && o.Style == SubNavStyleDefault {
		w := width
		if w <= 0 {
			w, _ = c.Size()
		}
		vertical = w >= breakpoint
	}
	cardStyle := !vertical && o.Style == SubNavStyleCard
	if cardStyle {
		// Fit card height tightly to content when short, capping cleanly at the
		// available viewport height (or ViewportHeight) so the header strip stays
		// pinned and overflow scrolls inside the card without empty bottom slack.
		if o.FillHeight {
			root.Shrink(1).MinHeight(0).MaxHeightPercent(100)
		} else if o.ViewportHeight > 0 {
			root.Shrink(1).MinHeight(0).MaxHeight(o.ViewportHeight)
		}
	} else if o.FillHeight {
		root.FillHeight().MinHeight(0)
	} else if o.ViewportHeight > 0 {
		root.Height(o.ViewportHeight).MinHeight(0)
	}
	resized := vertical != local.vertical || width != local.width || bounds.H != local.height
	local.vertical, local.width, local.height = vertical, width, bounds.H

	railWidth, railGap := subNavRailSize(o.RailWidth, width, vertical)

	// Single unified container keyed identically in both orientations so crossing
	// the SubNavAuto breakpoint preserves tab focus and active panel local state.
	return root.Children(func() {
		layout := ui.Column(c.Key("layout")).FillWidth().MinWidth(0).Draw(sampleDisabled)
		if cardStyle {
			if bounded {
				layout.Shrink(1).MinHeight(0)
			}
			renderCardSubNav(c, layout, local, activeID, items, resolvedIdx, o, &tok, disabled, bounded, wrapPanelScroll, panelScroll, content)
			return
		}
		if bounded {
			layout.Grow(1).MinHeight(0)
		}
		if vertical {
			layout.Row().Gap(railGap).AlignItems(ui.Stretch)
		} else if bounded {
			layout.Gap(12)
		} else {
			layout.Gap(20)
		}
		layout.Children(func() {
			navFrame := subNavFrame(c, local, bounded, vertical, rtl, railWidth, tok.Border.Hairline)

			var activeTab ui.Element
			selectedIdx := resolvedIdx
			renderTabDeck := func(deck ui.Element) {
				tabs := ui.TabsBase(c.Key("tablist"), &index, len(items))
				list := tabs.List.MinWidth(0)
				if o.Label != "" {
					list.Label(o.Label)
				}
				if vertical {
					list.Column().FillWidth().Gap(3).FocusGroup(ui.Vertical).Orientation(ui.Vertical)
				} else {
					list.Row().Wrap().FillWidth().Gap(4).AlignItems(ui.Stretch).
						FocusGroup(ui.Horizontal).Orientation(ui.Horizontal)
				}
				hadFocus := list.FocusWithin()

				var inlineTabs [16]ui.Element
				tabEls := inlineTabs[:min(len(items), len(inlineTabs))]
				if len(items) > len(inlineTabs) {
					tabEls = make([]ui.Element, len(items))
				}
				list.Children(func() {
					for i, item := range items {
						active := resolvedIdx >= 0 && i == index && !item.Disabled
						c.Key(item.ID)
						tab := tabs.Tab(i).Disabled(item.Disabled)
						item.Disabled = disabled || item.Disabled
						styleSubNavTab(c, &tok, tab, item, active, vertical, rtl)
						tabEls[i] = tab
					}
				})

				// Flush native tab input (pointer clicks + arrow/Home/End keys) so
				// activeID, OnChange, the spring pill underlay, and the panel all
				// reflect the new selection in the same build pass.
				changed := list.Changed()
				// TabsBase reports index changes. Clicking the displayed fallback
				// selects it explicitly even though that index was already shown.
				pickedFallback := resolvedIdx >= 0 && *activeID != items[resolvedIdx].ID && tabEls[resolvedIdx].Clicked()
				if (changed || pickedFallback) && index >= 0 && index < len(items) && !items[index].Disabled {
					next := items[index].ID
					if *activeID != next {
						*activeID = next
						if o.OnChange != nil {
							o.OnChange(next)
						}
					}
				}

				selectedIdx = resolveSubNavIndex(*activeID, items)
				if selectedIdx < 0 {
					if hadFocus {
						// Keep focus off disabled tabs and let Tab leave the empty group.
						list.TabStop(false).Focus()
					}
				} else {
					activeTab = tabEls[selectedIdx]
					moved := hadFocus && !activeTab.Focused()
					if moved {
						activeTab.Focus()
					}
					if bounded && (moved || resized || selectedIdx != local.lastIndex || items[selectedIdx].ID != local.lastTabID) {
						activeTab.ScrollIntoView()
					}
				}
				local.lastIndex = selectedIdx

				if activeTab.Valid() {
					renderSubNavActivePill(c, root, deck, activeTab, &tok, vertical, rtl, disabled, o.ReduceMotion)
				}
			}

			navFrame.Children(func() {
				// Keep a single stable wrapper key across vertical/horizontal transitions
				// so crossing the SubNavAuto breakpoint preserves keyboard focus.
				tray := ui.Column(c.Key("nav-tray")).FillWidth().MinWidth(0).Shrink(0)
				if !vertical {
					innerR := tok.Radius.Control
					outerR := theme.OuterRadius(innerR, 4)
					tray.Padding(4).Radius(outerR)
					if tok.Traits.StrokeElevation {
						tray.Background(tok.Surface.Canvas).Border(theme.BorderWidthBase, tok.Border.Control)
					} else {
						tray.Background(tok.Surface.Base).Border(theme.BorderWidthBase, tok.Border.Subtle)
					}
				}
				tray.Children(func() {
					deck := ui.Column(c.Key("nav-deck")).FillWidth().MinWidth(0).Shrink(0)
					deck.Children(func() { renderTabDeck(deck) })
				})
			})

			currentID := ""
			activeLabel := ""
			if selectedIdx >= 0 {
				currentID = items[selectedIdx].ID
				activeLabel = items[selectedIdx].Label
			}
			if currentID != "" && local.lastTabID != "" && local.lastTabID != currentID && o.Scroll == nil {
				local.panelScroll.Y = 0
			}
			if currentID != "" {
				local.lastTabID = currentID
			}

			var panel ui.Element
			if wrapPanelScroll {
				sc := ui.Scroll(c.Key("panel")).MinWidth(0).Grow(1).MinHeight(0).Gap(22).
					Role(ui.RoleRegion).TrackScroll(panelScroll)
				if vertical {
					sc.FillHeight().Padding(0, 2, 16)
				} else {
					sc.FillWidth().Padding(4, 2, 16)
				}
				if panelScroll.Y > 2 {
					fadeBg := tok.Surface.Canvas
					sc.DrawOver(func(pt *ui.Painter, r ui.Rect) {
						fadeH := min(float32(18), r.H*0.24)
						if fadeH > 0 && r.W > 0 {
							pt.FillGradient(ui.Rect{X: r.X, Y: r.Y, W: r.W, H: fadeH}, ui.LinearGradient{
								From:  fadeBg,
								To:    paintutil.TransparentOf(fadeBg),
								Angle: 180,
								Start: 0.18,
							}, 0)
						}
					})
				}
				panel = sc
			} else if bounded {
				col := ui.Column(c.Key("panel")).MinWidth(0).Grow(1).MinHeight(0).Gap(22).Role(ui.RoleRegion)
				if vertical {
					col.FillHeight()
				} else {
					col.FillWidth()
				}
				panel = col
			} else {
				col := ui.Column(c.Key("panel")).MinWidth(0).Gap(22).Role(ui.RoleRegion)
				if vertical {
					col.Grow(1)
				} else {
					col.FillWidth()
				}
				panel = col
			}
			if activeLabel != "" {
				panel.Label(activeLabel)
			}
			if activeTab.Valid() {
				panel.LabelledBy(activeTab)
				activeTab.Controls(panel)
			}
			panel.Children(func() {
				if content != nil && currentID != "" {
					content(currentID)
				}
			})
		})
	})
}

func subNavRelativeBounds(tab, deck ui.Rect) ui.Rect {
	return ui.Rect{X: tab.X - deck.X, Y: tab.Y - deck.Y, W: tab.W, H: tab.H}
}

func renderSubNavActivePill(c *ui.Context, root, deck, tab ui.Element, tok *theme.Tokens, vertical, rtl, disabled, reduceMotion bool) {
	anchor := handlepool.Local(c, root, "pill-anchor")
	tab.Bind(anchor)
	// The pill inherits the deck's transforms, so place it in layout space.
	target := subNavRelativeBounds(tab.LayoutBounds(), deck.LayoutBounds())
	services := c.Services()
	deck.DrawOver(func(_ *ui.Painter, currentDeck ui.Rect) {
		// Build sees the last commit. Check the new geometry after layout,
		// including when the real tab is clipped by a scroll viewport.
		if subNavRelativeBounds(anchor.Bounds(c), currentDeck) != target {
			services.Invalidate()
		}
	})
	if target.W <= 0 || target.H <= 0 {
		return
	}

	pillRadius := tok.Radius.Card
	face, edge, mark := tok.Selection.Surface, tok.Selection.Border, tok.Selection.Mark
	if !vertical {
		pillRadius = tok.Radius.Control
		if !tok.Traits.FlatRestingSurfaces {
			if tok.Mode == theme.AppearanceLight {
				face = tok.Surface.Raised
			} else {
				face = theme.Composite(tok.Selection.Surface, tok.Surface.Raised)
			}
		}
	}
	if disabled {
		face, edge, mark = tok.Disabled.Surface, tok.Disabled.Border, tok.Disabled.Icon
	}
	pill := ui.Box(c.Key("active-pill")).Absolute().Left(target.X).Top(target.Y).Size(target.W, target.H).
		ZIndex(-1).Radius(pillRadius).Background(face).
		AccessHidden(true).PassThrough()

	// In the OLED rail the leading bar carries selection. The horizontal pill
	// sits inside a bordered tray and keeps both its perimeter and bottom accent.
	if !tok.Traits.StrokeElevation || !vertical {
		pill.Border(theme.BorderWidthBase, edge)
	}
	if (!vertical && !tok.Traits.SuppressShadows) || (vertical && tok.Mode == theme.AppearanceLight) {
		tok.Shadow.Subtle.Apply(pill)
	}

	if vertical {
		pillInset := float32(3)
		if tok.Traits.StrokeElevation {
			pillInset = 2
		}
		pill.DrawOver(func(p *ui.Painter, r ui.Rect) {
			barH := min(float32(16), max(float32(10), r.H-16))
			y := r.Y + (r.H-barH)/2
			x := r.X + pillInset
			if rtl {
				x = r.X + r.W - pillInset - 2.5
			}
			p.Fill(ui.Rect{X: x, Y: y, W: 2.5, H: barH}, mark, 1.25)
		})
	} else {
		pill.DrawOver(func(p *ui.Painter, r ui.Rect) {
			barW := min(float32(28), max(float32(14), r.W-20))
			if barW <= 0 || r.H < 10 {
				return
			}
			x := r.X + (r.W-barW)/2
			y := r.Y + r.H - 4.5
			p.Fill(ui.Rect{X: x, Y: y, W: barW, H: 2.5}, mark, 1.25)
		})
	}

	switch {
	case !disabled && canAnimate(c, root, reduceMotion) && deck.InView():
		pill.Transition(ui.ElementTransition{Animation: &subNavPillSpring})
	case pill.Transitioning():
		// Drop the running spring, then register its resting box for the next move.
		services.Invalidate()
	default:
		pill.Transition(ui.ElementTransition{Position: true, Size: true, Duration: -1})
	}
}

func styleSubNavTab(c *ui.Context, tok *theme.Tokens, tab ui.Element, item SubNavItem, active, vertical, rtl bool) {
	tabRadius := tok.Radius.Card
	if !vertical {
		tabRadius = tok.Radius.Control
	}
	tab.AlignItems(ui.Center).MinWidth(0).Radius(tabRadius).
		Selected(active).DimDisabled(false).Label(item.Label).
		Background(ui.Transparent)
	if vertical {
		tab.FillWidth().MinHeight(34).Padding(7, 10).PaddingStart(12).Gap(8).Justify(ui.Start)
	} else {
		// Cap horizontal pill width to 100% of the strip so long labels ellipsize
		// cleanly instead of overflowing narrow containers.
		tab.Shrink(1).MaxWidthPercent(100).MinHeight(34).Padding(6, 13).Gap(7)
	}
	tok.ConfigureFocusRing(tab, false).FocusRingOffset(-2)
	if !item.Disabled {
		tab.Cursor(ui.CursorPointer)
	}

	var perimeter ui.Color
	if !item.Disabled {
		if tok.Traits.StrokeElevation {
			// On OLED black, horizontal active tabs keep their selection border,
			// whereas inactive tabs and vertical tabs (no resting box) reveal
			// a crisp perimeter on hover/press.
			if vertical || !active {
				if tab.Pressed() {
					perimeter = tok.Action.GhostBorderPressed
				} else if tab.Hovered() {
					perimeter = tok.Action.GhostBorderHover
				}
			}
		} else if !active {
			if tab.Pressed() {
				if vertical {
					tab.Background(tok.Action.GhostPressed)
				} else {
					tab.Background(tok.Surface.Pressed)
				}
			} else if tab.Hovered() {
				if vertical {
					tab.Background(tok.Action.GhostHover)
				} else {
					tab.Background(tok.Surface.Hover)
				}
			}
		}
	}

	// In horizontal mode, paint the modified indicator via DrawOver so toggling
	// modified state never shifts neighboring tabs horizontally.
	dot := item.Modified && !vertical
	dotInk := tok.Selection.Mark
	if item.Disabled {
		dotInk = tok.Disabled.Icon
	}
	if perimeter.A != 0 || dot {
		tab.DrawOver(func(p *ui.Painter, r ui.Rect) {
			if perimeter.A != 0 {
				p.Stroke(r, perimeter, tabRadius, theme.BorderWidthBase)
			}
			if dot {
				x := r.X + r.W - 8
				if rtl {
					x = r.X + 3
				}
				p.Fill(ui.Rect{X: x, Y: r.Y + 5, W: 5, H: 5}, dotInk, 2.5)
			}
		})
	}

	tab.Children(func() {
		renderSubNavTabContent(c, tok, item, active, vertical)
	})
}

func renderSubNavTabContent(c *ui.Context, tok *theme.Tokens, item SubNavItem, active, vertical bool) {
	ink, iconInk, dotInk := tok.Text.Tertiary, tok.Text.Muted, tok.Selection.Mark
	if !vertical {
		ink, iconInk = tok.Text.Secondary, tok.Text.Tertiary
	}
	weight := 500
	if active {
		if vertical {
			ink, iconInk = tok.Selection.Text, tok.Selection.Text
		} else {
			ink = tok.Text.Primary
			if tok.Traits.FlatRestingSurfaces {
				iconInk = tok.Selection.Text
			} else {
				iconInk = tok.Selection.Mark
			}
		}
		weight = 600
	}
	if item.Disabled {
		ink, iconInk, dotInk = tok.Disabled.Text, tok.Disabled.Icon, tok.Disabled.Icon
	}

	if item.Icon != nil {
		ui.Icon(c, item.Icon).Size(14, 14).Shrink(0).TextColor(iconInk).AccessHidden(true)
	}
	labelEl := ui.Text(c, item.Label).FontSize(tok.Typography.Label).FontWeight(weight).TextColor(ink).
		MinWidth(0).SingleLine().Ellipsis("…")
	if vertical {
		labelEl.Grow(1)
	}
	if item.Modified && vertical {
		ui.Box(c.Key("mod")).Size(5, 5).Radius(theme.RadiusPill).Shrink(0).
			Background(dotInk).AccessHidden(true)
	}
	if item.Badge != "" {
		if tok.Traits.FlatRestingSurfaces {
			// Keep OLED tab counts as unboxed tabular numerals.
			badgeInk := tok.Text.Tertiary
			if active {
				badgeInk = tok.Text.Secondary
			}
			if item.Disabled {
				badgeInk = tok.Disabled.Text
			}
			ui.Row(c.Key("badge")).Shrink(0).AlignItems(ui.Center).Padding(0, 2).Children(func() {
				ui.Text(c, item.Badge).FontSize(max(float32(10), tok.Typography.Micro-0.5)).FontWeight(500).FontFeatures("tnum").
					TextColor(badgeInk).SingleLine()
			})
		} else {
			badge.Badge(c.Key("badge"), badge.Options{
				Text:     item.Badge,
				Subtle:   true,
				Tone:     badge.BadgeNeutral,
				Size:     badge.BadgeSmall,
				Disabled: item.Disabled,
			})
		}
	}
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

// SubNavSpacer keeps vertical rhythm consistent when composing custom blocks
// inside a settings panel.
const SubNavSpacer float32 = theme.SpaceSection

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

func subNavFrame(c *ui.Context, local *subNavLocal, bounded, vertical, rtl bool, railWidth float32, edge ui.Color) ui.Element {
	var navFrame ui.Element
	if bounded {
		navFrame = ui.Scroll(c.Key("nav-frame")).TrackScroll(local.ownedScroll(&local.navScroll))
	} else {
		navFrame = ui.Column(c.Key("nav-frame"))
	}
	navFrame.MinWidth(0).Shrink(0)
	if vertical {
		navFrame.Width(railWidth).PaddingEnd(min(16, railWidth/4)).BorderColor(edge)
		if bounded {
			navFrame.FillHeight().MinHeight(0)
		}
		if rtl {
			navFrame.BorderWidth(0, 0, 0, 1)
		} else {
			navFrame.BorderWidth(0, 1, 0, 0)
		}
	} else {
		// Rounded segmented tray in nav-deck provides structural framing directly.
		if bounded {
			// Long wrapped tab lists scroll within their half of a short window.
			navFrame.MaxHeightPercent(50)
		}
		navFrame.FillWidth().Padding(0, 0, 4)
	}
	return navFrame
}
