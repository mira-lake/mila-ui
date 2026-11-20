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
	// OnChange fires when the user selects a different item.
	OnChange func(id string)
}

type subNavLocal struct {
	root       ui.Handle
	fallbackID string
}

// SubNavLayout composes in-page secondary navigation (horizontal tabs or a
// vertical rail) with the active content panel using native MyGo TabsBase for
// roving keyboard focus, arrowWorkspace navigation, and tab-to-panel ARIA
// linkage. The caller owns activeID; when activeID is nil, SubNavLayout retains
// its active tab in keyed local state. If activeID is empty or points to a
// missing/disabled item, the first enabled item is presented.
func SubNavLayout(c *ui.Context, activeID *string, items []SubNavItem, o SubNavOptions, content func(activeID string)) ui.Element {
	t := c.Theme()
	rtl := c.Direction() == ui.RightToLeft

	root := ui.Column(c).FillWidth().MinWidth(0).Gap(0)
	local := ui.Local(root, "settings-subnav", func() subNavLocal { return subNavLocal{} })
	root.Bind(&local.root)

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
	vertical := o.Orientation == SubNavVertical
	if o.Orientation == SubNavAuto {
		w := local.root.Bounds(c).W
		if w <= 0 {
			// Resolve initial orientation from window width on frame 1 so wide
			// containers do not flash horizontal before settling into the rail.
			w, _ = c.Size()
		}
		vertical = w >= breakpoint
	}

	railWidth := o.RailWidth
	if railWidth <= 0 {
		railWidth = 176
	}
	// When a forced vertical rail is mounted in a very narrow container, cap
	// railWidth so the adjacent settings panel retains usable reading width.
	if vertical {
		if availW := local.root.Bounds(c).W; availW > 0 && availW < railWidth+220 {
			railWidth = max(float32(108), min(railWidth, availW*0.38))
		}
	}

	// Single unified container keyed identically in both orientations so crossing
	// the SubNavAuto breakpoint preserves tab focus and active panel local state.
	return root.Children(func() {
		layout := ui.Column(c.Key("layout")).FillWidth().MinWidth(0)
		if vertical {
			layout.Row().Gap(24).AlignItems(ui.Start)
		} else {
			layout.Gap(20)
		}
		layout.Children(func() {
			tabs := ui.TabsBase(c.Key("tablist"), &index, len(items))
			list := tabs.List.MinWidth(0)
			if o.Label != "" {
				list.Label(o.Label)
			}
			if vertical {
				list.Column().Width(railWidth).Shrink(0).Gap(3).
					PaddingEnd(16).FocusGroup(ui.Vertical).Orientation(ui.Vertical).
					BorderColor(t.Border.Alpha(.42))
				if rtl {
					list.BorderWidth(0, 0, 0, 1)
				} else {
					list.BorderWidth(0, 1, 0, 0)
				}
			} else {
				list.Row().FillWidth().Wrap().Gap(6).
					Padding(0, 0, 12).FocusGroup(ui.Horizontal).Orientation(ui.Horizontal).
					BorderWidth(0, 0, 1, 0).BorderColor(t.Border.Alpha(.45))
			}

			tabEls := make([]ui.Element, len(items))
			list.Children(func() {
				for i, item := range items {
					active := resolvedIdx >= 0 && i == index && !item.Disabled
					c.Key(item.ID)
					tab := tabs.Tab(i)
					styleSubNavTab(c, tab, item, active, vertical, rtl)
					tabEls[i] = tab
				}
			})

			// Flush native tab input (pointer clicks + arrowWorkspace keys) so
			// activeID, OnChange, and the panel reflect the new selection in the
			// same build pass.
			if list.Changed() && index >= 0 && index < len(items) && !items[index].Disabled {
				next := items[index].ID
				if *activeID != next {
					*activeID = next
					if o.OnChange != nil {
						o.OnChange(next)
					}
				}
			}

			finalIdx := resolveSubNavIndex(*activeID, items)
			currentID := ""
			activeLabel := ""
			if finalIdx >= 0 {
				currentID = items[finalIdx].ID
				activeLabel = items[finalIdx].Label
			}

			panel := ui.Column(c.Key("panel")).MinWidth(0).Gap(22).Role(ui.RoleRegion)
			if vertical {
				panel.Grow(1)
			} else {
				panel.FillWidth()
			}
			if activeLabel != "" {
				panel.Label(activeLabel)
			}
			if finalIdx >= 0 && finalIdx < len(tabEls) {
				panel.LabelledBy(tabEls[finalIdx])
				tabEls[finalIdx].Controls(panel)
			}
			panel.Children(func() {
				if content != nil && currentID != "" {
					content(currentID)
				}
			})
		})
	})
}

func styleSubNavTab(c *ui.Context, tab ui.Element, item SubNavItem, active, vertical, rtl bool) {
	t := c.Theme()
	tab.Radius(7).Gap(7).AlignItems(ui.Center).MinWidth(0).
		Selected(active).Disabled(item.Disabled).Label(item.Label)
	if vertical {
		tab.FillWidth().Padding(7, 10).Justify(ui.Start)
	} else {
		// Cap horizontal pill width to 100% of the strip so long labels ellipsize
		// cleanly instead of overflowing narrow containers.
		tab.Shrink(1).MaxWidthPercent(100).Padding(6, 11)
	}
	if !item.Disabled {
		tab.Cursor(ui.CursorPointer)
	}

	ink := t.TextMuted
	weight := 500
	if item.Disabled {
		ink = t.TextMuted.Alpha(.45)
	} else if active {
		if t.Dark {
			tab.Background(t.Surface)
		} else {
			tab.Background(t.Surface.Mix(t.Background, .15))
		}
		ink = t.Text
		weight = 600
	} else if tab.Pressed() {
		tab.Background(t.SurfacePressed.Alpha(.65))
		ink = t.Text
	} else if tab.Hovered() {
		tab.Background(t.SurfaceHover.Alpha(.55))
		ink = t.Text
	}
	// In horizontal mode, paint the modified indicator via DrawOver so toggling
	// modified state never shifts neighboring tabs horizontally.
	if item.Modified && !vertical {
		dotInk := modifiedAccent(t).Alpha(.85)
		tab.DrawOver(func(p *ui.Painter, r ui.Rect) {
			x := r.X + r.W - 8
			if rtl {
				x = r.X + 3
			}
			p.Fill(ui.Rect{X: x, Y: r.Y + 5, W: 5, H: 5}, dotInk, 2.5)
		})
	}
	tab.Transition(ui.ElementTransition{Colors: true, Animation: &ui.Animation{Duration: 110 * time.Millisecond}})

	tab.Children(func() {
		if item.Icon != nil {
			iconInk := ink
			if !active && !item.Disabled {
				iconInk = t.TextMuted.Alpha(.85)
			}
			ui.Icon(c, item.Icon).Size(14, 14).Shrink(0).TextColor(iconInk).AccessHidden(true)
		}
		labelEl := ui.Text(c, item.Label).FontSize(13).FontWeight(weight).TextColor(ink).
			MinWidth(0).SingleLine().Ellipsis("…")
		if vertical {
			labelEl.Grow(1)
		}
		if item.Modified && vertical {
			ui.Box(c.Key("mod")).Size(5, 5).Radius(2.5).Shrink(0).
				Background(modifiedAccent(t).Alpha(.85)).AccessHidden(true)
		}
		if item.Badge != "" {
			ui.Text(c.Key("badge"), item.Badge).FontSize(11).FontFeatures("tnum").
				TextColor(t.TextMuted.Alpha(.80)).Shrink(0)
		}
	})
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
