package settings

import (
	"time"

	"github.com/egoist/mygo/ui"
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
// ID must be stable and unique within the SubNavLayout call.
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
	// VerticalBreakpoint is the container width threshold in DIPs for SubNavAuto.
	// Zero defaults to 720 DIPs.
	VerticalBreakpoint float32
	// RailWidth is the vertical rail width in DIPs. Zero defaults to 176 DIPs.
	RailWidth float32
	// ViewportHeight fixes SubNavLayout's height in DIPs so navigation stays
	// pinned while the active panel scrolls independently.
	ViewportHeight float32
	// FillHeight stretches SubNavLayout to fill its parent height so navigation
	// stays pinned while the active panel scrolls independently.
	FillHeight bool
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
}

type subNavPillMatch struct {
	owner    *subNavLocal
	vertical bool
}

var subNavPillSpring = ui.Animation{Spring: ui.SpringOptions{Duration: 280 * time.Millisecond, Bounce: .06}}

// SubNavLayout composes in-page secondary navigation (horizontal tabs or a
// vertical rail) with the active content panel using native MyGo TabsBase for
// roving keyboard focus, arrowWorkspace navigation, and tab-to-panel ARIA
// linkage. The caller owns activeID; when activeID is nil, SubNavLayout retains
// its active tab in keyed local state. If activeID is empty or points to a
// missing/disabled item, the first enabled item is presented.
func SubNavLayout(c *ui.Context, activeID *string, items []SubNavItem, o SubNavOptions, content func(activeID string)) ui.Element {
	tok := theme.TokensFor(c.Theme())
	rtl := c.Direction() == ui.RightToLeft
	reduced := c.Preferences().ReduceMotion

	bounded := o.ViewportHeight > 0 || o.FillHeight
	root := ui.Column(c).FillWidth().MinWidth(0).Gap(0)
	if o.FillHeight {
		root.FillHeight().MinHeight(0)
	} else if o.ViewportHeight > 0 {
		root.Height(o.ViewportHeight).MinHeight(0)
	}
	local := ui.Local(root, "settings-subnav", func() subNavLocal { return subNavLocal{} })
	panelScroll := o.Scroll
	if panelScroll == nil {
		panelScroll = &local.panelScroll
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
			if r.W != width || (bounded && r.H != bounds.H) {
				services.Invalidate()
			}
		})
	}
	vertical := o.Orientation == SubNavVertical
	if o.Orientation == SubNavAuto {
		w := width
		if w <= 0 {
			w, _ = c.Size()
		}
		vertical = w >= breakpoint
	}
	resized := vertical != local.vertical || width != local.width || bounds.H != local.height
	local.vertical, local.width, local.height = vertical, width, bounds.H

	railWidth := o.RailWidth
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

	// Single unified container keyed identically in both orientations so crossing
	// the SubNavAuto breakpoint preserves tab focus and active panel local state.
	return root.Children(func() {
		layout := ui.Column(c.Key("layout")).FillWidth().MinWidth(0)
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
			var navFrame ui.Element
			if bounded {
				navFrame = ui.Scroll(c.Key("nav-frame")).TrackScroll(&local.navScroll)
			} else {
				navFrame = ui.Column(c.Key("nav-frame"))
			}
			navFrame.MinWidth(0).Shrink(0)
			if vertical {
				navFrame.Width(railWidth).PaddingEnd(min(16, railWidth/4)).BorderColor(tok.Border.Hairline)
				if bounded {
					navFrame.FillHeight().MinHeight(0)
				}
				if rtl {
					navFrame.BorderWidth(0, 0, 0, 1)
				} else {
					navFrame.BorderWidth(0, 1, 0, 0)
				}
			} else {
				// Open pill-tab strip over a single calm bottom baseline: keeps
				// wrapped multi-row strips airy at narrow widths and avoids a
				// redundant outer wireframe box on OLED black.
				if bounded {
					// Long wrapped tab lists scroll within their half of a short window.
					navFrame.MaxHeightPercent(50)
				}
				navFrame.FillWidth().Padding(0, 0, 12).BorderWidth(0, 0, 1, 0).BorderColor(tok.Border.Hairline)
			}

			var activeTab ui.Element
			selectedIdx := resolvedIdx
			renderTabDeck := func() {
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
						tab := tabs.Tab(i)
						styleSubNavTab(c, &tok, tab, item, active, vertical, rtl)
						tabEls[i] = tab
					}
				})

				// Flush native tab input (pointer clicks + arrowWorkspace keys) so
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

				// Non-interactive matched-geometry underlay paints the gliding
				// active pill behind all real tabs so mid-flight motion never
				// obscures neighboring labels.
				underlay := ui.Row(c.Key("underlay")).Absolute().ZIndex(-1).
					AccessHidden(true).HitTest(passThroughHitTest)
				if vertical {
					underlay.Column().Top(0).Bottom(0).Start(0).End(0).Gap(3)
				} else {
					underlay.Wrap().Top(0).Bottom(0).Start(0).End(0).Gap(4).AlignItems(ui.Stretch)
				}
				underlay.Children(func() {
					for i, item := range items {
						active := i == selectedIdx
						c.Key(item.ID)
						slot := styleSubNavGeometry(ui.Row(c), vertical).
							AccessHidden(true).HitTest(passThroughHitTest)
						slot.Children(func() {
							if active {
								renderSubNavActivePill(c, &tok, local, vertical, rtl, reduced)
							}
							renderSubNavTabContent(c, &tok, item, active, vertical, true)
						})
					}
				})
			}

			navFrame.Children(func() {
				ui.Column(c.Key("nav-deck")).FillWidth().MinWidth(0).Shrink(0).Children(renderTabDeck)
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
			if bounded {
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
								To:    ui.Transparent,
								Angle: 180,
								Start: 0.18,
							}, 0)
						}
					})
				}
				panel = sc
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

func styleSubNavGeometry(el ui.Element, vertical bool) ui.Element {
	el.AlignItems(ui.Center).MinWidth(0)
	if vertical {
		el.FillWidth().MinHeight(34).Padding(7, 10).PaddingStart(12).Gap(8).Radius(theme.RadiusCard).Justify(ui.Start)
	} else {
		// Cap horizontal pill width to 100% of the strip so long labels ellipsize
		// cleanly instead of overflowing narrow containers.
		el.Shrink(1).MaxWidthPercent(100).MinHeight(32).Padding(6, 11).Gap(6.5).Radius(theme.RadiusCard)
	}
	return el
}

func renderSubNavActivePill(c *ui.Context, tok *theme.Tokens, owner *subNavLocal, vertical, rtl, reduced bool) {
	black := tok.Mode == theme.AppearanceBlack
	pill := ui.Box(c.Key("active-pill")).Absolute().Top(0).Right(0).Bottom(0).Left(0).
		Radius(theme.RadiusCard).Background(tok.Selection.Surface).
		AccessHidden(true).HitTest(passThroughHitTest)

	// In the OLED rail the leading bar carries selection. The horizontal pill
	// has no leading bar, so its perimeter carries selection instead.
	if !black || !vertical {
		pill.Border(theme.BorderWidthBase, tok.Selection.Border)
	}
	if !vertical || tok.Mode == theme.AppearanceLight {
		tok.Shadow.Subtle.Apply(pill)
	}

	if vertical {
		barInk := tok.Selection.Mark
		pill.DrawOver(func(p *ui.Painter, r ui.Rect) {
			barH := min(float32(16), max(float32(10), r.H-16))
			y := r.Y + (r.H-barH)/2
			inset := float32(3)
			if black {
				inset = 2
			}
			x := r.X + inset
			if rtl {
				x = r.X + r.W - inset - 2.5
			}
			p.Fill(ui.Rect{X: x, Y: y, W: 2.5, H: barH}, barInk, 1.25)
		})
	}

	transition := ui.ElementTransition{
		Match:     subNavPillMatch{owner: owner, vertical: vertical},
		Animation: &subNavPillSpring,
	}
	if reduced {
		transition.Animation = nil
		transition.Duration = -1
	}
	pill.Transition(transition)
}

func styleSubNavTab(c *ui.Context, tok *theme.Tokens, tab ui.Element, item SubNavItem, active, vertical, rtl bool) {
	black := tok.Mode == theme.AppearanceBlack
	styleSubNavGeometry(tab, vertical).
		Selected(active).Disabled(item.Disabled).DimDisabled(false).Label(item.Label).
		Background(ui.Transparent)
	tok.ConfigureFocusRing(tab, false).FocusRingOffset(-2)
	if !item.Disabled {
		tab.Cursor(ui.CursorPointer)
	}

	if !item.Disabled {
		if black {
			// On OLED black, horizontal active tabs keep their selection border,
			// whereas inactive tabs and vertical tabs (no resting box) reveal
			// a crisp perimeter on hover/press.
			if vertical || !active {
				if tab.Pressed() {
					tab.DrawOver(func(p *ui.Painter, r ui.Rect) {
						p.Stroke(r, tok.Action.GhostBorderPressed, theme.RadiusCard, theme.BorderWidthBase)
					})
				} else if tab.Hovered() {
					tab.DrawOver(func(p *ui.Painter, r ui.Rect) {
						p.Stroke(r, tok.Action.GhostBorderHover, theme.RadiusCard, theme.BorderWidthBase)
					})
				}
			}
		} else if !active {
			if tab.Pressed() {
				tab.Background(tok.Action.GhostPressed)
			} else if tab.Hovered() {
				tab.Background(tok.Action.GhostHover)
			}
		}
	}

	// In horizontal mode, paint the modified indicator via DrawOver so toggling
	// modified state never shifts neighboring tabs horizontally.
	if item.Modified && !vertical {
		dotInk := tok.Selection.Mark
		if item.Disabled {
			dotInk = tok.Disabled.Icon
		}
		tab.DrawOver(func(p *ui.Painter, r ui.Rect) {
			x := r.X + r.W - 8
			if rtl {
				x = r.X + 3
			}
			p.Fill(ui.Rect{X: x, Y: r.Y + 5, W: 5, H: 5}, dotInk, 2.5)
		})
	}

	tab.Children(func() {
		renderSubNavTabContent(c, tok, item, active, vertical, false)
	})
}

func renderSubNavTabContent(c *ui.Context, tok *theme.Tokens, item SubNavItem, active, vertical, mirror bool) {
	black := tok.Mode == theme.AppearanceBlack
	ink, iconInk, dotInk := tok.Text.Tertiary, tok.Text.Muted, tok.Selection.Mark
	weight := 500
	if item.Disabled {
		ink, iconInk, dotInk = tok.Disabled.Text, tok.Disabled.Icon, tok.Disabled.Icon
	} else if active {
		ink, iconInk = tok.Selection.Text, tok.Selection.Text
		weight = 600
	}

	if item.Icon != nil {
		ic := ui.Icon(c, item.Icon).Size(14, 14).Shrink(0).TextColor(iconInk).AccessHidden(true)
		if mirror {
			ic.Opacity(0).HitTest(passThroughHitTest)
		}
	}
	labelEl := ui.Text(c, item.Label).FontSize(13).FontWeight(weight).TextColor(ink).
		MinWidth(0).SingleLine().Ellipsis("…")
	if vertical {
		labelEl.Grow(1)
	}
	if mirror {
		labelEl.Opacity(0).AccessHidden(true).HitTest(passThroughHitTest)
	}
	if item.Modified && vertical {
		dot := ui.Box(c.Key("mod")).Size(5, 5).Radius(2.5).Shrink(0).
			Background(dotInk).AccessHidden(true)
		if mirror {
			dot.Opacity(0).HitTest(passThroughHitTest)
		}
	}
	if item.Badge != "" {
		badge := ui.Row(c.Key("badge")).Shrink(0).AlignItems(ui.Center)
		badgeBg, badgeInk := tok.Surface.Inset, tok.Text.Tertiary
		if active {
			badgeBg, badgeInk = tok.Surface.Base, tok.Text.Secondary
		}
		if item.Disabled {
			badgeBg, badgeInk = tok.Disabled.Surface, tok.Disabled.Text
		}
		if black {
			// Keep OLED tab counts as unboxed tabular numerals.
			badge.Padding(0, 2)
		} else {
			badge.Padding(1, 5.5).Radius(theme.RadiusPill).Background(badgeBg)
		}
		if mirror {
			badge.Opacity(0).AccessHidden(true).HitTest(passThroughHitTest)
		}
		badge.Children(func() {
			txt := ui.Text(c, item.Badge).FontSize(10.5).FontWeight(500).FontFeatures("tnum").
				TextColor(badgeInk).SingleLine()
			if mirror {
				txt.Opacity(0).AccessHidden(true).HitTest(passThroughHitTest)
			}
		})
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
