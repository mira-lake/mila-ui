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
	root ui.Handle
}

// SubNavLayout composes in-page secondary navigation (horizontal tabs or a
// vertical rail) with the active content panel. The caller owns activeID; if
// activeID is empty or points to a missing/disabled item, the first enabled
// item is presented.
func SubNavLayout(c *ui.Context, activeID *string, items []SubNavItem, o SubNavOptions, content func(activeID string)) ui.Element {
	var fallbackID string
	if activeID == nil {
		activeID = &fallbackID
	}

	resolvedIdx := resolveSubNavIndex(*activeID, items)
	currentID := ""
	activeLabel := ""
	if resolvedIdx >= 0 {
		currentID = items[resolvedIdx].ID
		activeLabel = items[resolvedIdx].Label
		if *activeID == "" {
			*activeID = currentID
		}
	}

	root := ui.Column(c).FillWidth().MinWidth(0).Gap(0)
	local := ui.Local(root, "settings-subnav", func() subNavLocal { return subNavLocal{} })
	root.Bind(&local.root)

	breakpoint := o.VerticalBreakpoint
	if breakpoint <= 0 {
		breakpoint = 720
	}
	vertical := o.Orientation == SubNavVertical
	if o.Orientation == SubNavAuto {
		w := local.root.Bounds(c).W
		vertical = w >= breakpoint
	}

	selectItem := func(idx int) {
		if idx < 0 || idx >= len(items) || items[idx].Disabled {
			return
		}
		next := items[idx].ID
		if *activeID == next {
			return
		}
		*activeID = next
		if o.OnChange != nil {
			o.OnChange(next)
		}
	}

	moveSelection := func(delta int) {
		if len(items) == 0 {
			return
		}
		start := resolvedIdx
		if start < 0 {
			start = 0
		}
		for step := 1; step <= len(items); step++ {
			cand := (start + delta*step%len(items) + len(items)) % len(items)
			if !items[cand].Disabled {
				selectItem(cand)
				return
			}
		}
	}

	jumpEdge := func(last bool) {
		if last {
			for i := len(items) - 1; i >= 0; i-- {
				if !items[i].Disabled {
					selectItem(i)
					return
				}
			}
			return
		}
		for i := range items {
			if !items[i].Disabled {
				selectItem(i)
				return
			}
		}
	}

	return root.Children(func() {
		if vertical {
			railWidth := o.RailWidth
			if railWidth <= 0 {
				railWidth = 176
			}
			t := c.Theme()
			ui.Row(c.Key("split")).FillWidth().MinWidth(0).Gap(28).AlignItems(ui.Start).Children(func() {
				rail := ui.Column(c.Key("rail")).Width(railWidth).Shrink(0).Gap(3).
					PaddingEnd(18).BorderWidth(0, 1, 0, 0).BorderColor(t.Border.Alpha(.42)).
					Role(ui.RoleTabList)
				if o.Label != "" {
					rail.Label(o.Label)
				}
				rail.HandleInput(func(ev ui.InputEvent) bool {
					if ev.Kind != ui.InputKeyDown {
						return false
					}
					switch ev.Key {
					case ui.KeyDown:
						moveSelection(1)
						return true
					case ui.KeyUp:
						moveSelection(-1)
						return true
					case ui.KeyHome:
						jumpEdge(false)
						return true
					case ui.KeyEnd:
						jumpEdge(true)
						return true
					}
					return false
				})
				rail.Children(func() {
					for i, item := range items {
						idx := i
						renderSubNavButton(c.Key(item.ID), item, idx == resolvedIdx, true, func() { selectItem(idx) })
					}
				})

				ui.Column(c.Key("panel")).Grow(1).MinWidth(0).Gap(22).Role(ui.RoleRegion).Label(activeLabel).Children(func() {
					if content != nil && currentID != "" {
						content(currentID)
					}
				})
			})
			return
		}

		// Horizontal strip (B above C), matching compact pill tabs over a hairline rule.
		t := c.Theme()
		ui.Column(c.Key("stack")).FillWidth().MinWidth(0).Gap(20).Children(func() {
			strip := ui.Row(c.Key("strip")).FillWidth().MinWidth(0).Wrap().Gap(6).
				Padding(0, 0, 12).BorderWidth(0, 0, 1, 0).BorderColor(t.Border.Alpha(.45)).
				Role(ui.RoleTabList)
			if o.Label != "" {
				strip.Label(o.Label)
			}
			strip.HandleInput(func(ev ui.InputEvent) bool {
				if ev.Kind != ui.InputKeyDown {
					return false
				}
				switch ev.Key {
				case ui.KeyRight:
					moveSelection(1)
					return true
				case ui.KeyLeft:
					moveSelection(-1)
					return true
				case ui.KeyHome:
					jumpEdge(false)
					return true
				case ui.KeyEnd:
					jumpEdge(true)
					return true
				}
				return false
			})
			strip.Children(func() {
				for i, item := range items {
					idx := i
					renderSubNavButton(c.Key(item.ID), item, idx == resolvedIdx, false, func() { selectItem(idx) })
				}
			})

			ui.Column(c.Key("panel")).FillWidth().MinWidth(0).Gap(22).Role(ui.RoleRegion).Label(activeLabel).Children(func() {
				if content != nil && currentID != "" {
					content(currentID)
				}
			})
		})
	})
}

func renderSubNavButton(c *ui.Context, item SubNavItem, active, vertical bool, onClick func()) {
	t := c.Theme()
	btn := ui.ButtonBase(c).Radius(7).Gap(7).AlignItems(ui.Center).
		Role(ui.RoleTab).Selected(active).Disabled(item.Disabled).Label(item.Label)
	if vertical {
		btn.FillWidth().MinWidth(0).Padding(7, 10).Justify(ui.Start)
	} else {
		btn.Shrink(0).Padding(6, 11)
	}
	if !item.Disabled {
		btn.Cursor(ui.CursorPointer)
	}

	ink := t.TextMuted
	weight := 500
	if item.Disabled {
		ink = t.TextMuted.Alpha(.45)
	} else if active {
		if t.Dark {
			btn.Background(t.Surface)
		} else {
			btn.Background(t.Surface.Mix(t.Background, .15))
		}
		ink = t.Text
		weight = 600
	} else if btn.Pressed() {
		btn.Background(t.SurfacePressed.Alpha(.65))
		ink = t.Text
	} else if btn.Hovered() {
		btn.Background(t.SurfaceHover.Alpha(.55))
		ink = t.Text
	}
	// In horizontal mode, paint the modified indicator via DrawOver so toggling
	// modified state never shifts neighboring tabs horizontally.
	if item.Modified && !vertical {
		dotInk := modifiedAccent(t).Alpha(.85)
		btn.DrawOver(func(p *ui.Painter, r ui.Rect) {
			p.Fill(ui.Rect{X: r.X + r.W - 8, Y: r.Y + 5, W: 5, H: 5}, dotInk, 2.5)
		})
	}
	btn.Transition(ui.ElementTransition{Colors: true, Animation: &ui.Animation{Duration: 110 * time.Millisecond}})

	btn.OnClick(onClick).Children(func() {
		if item.Icon != nil {
			iconInk := ink
			if !active && !item.Disabled {
				iconInk = t.TextMuted.Alpha(.85)
			}
			ui.Icon(c, item.Icon).Size(14, 14).Shrink(0).TextColor(iconInk).AccessHidden(true)
		}
		labelEl := ui.Text(c, item.Label).FontSize(13).FontWeight(weight).TextColor(ink).SingleLine().Ellipsis("…")
		if vertical {
			labelEl.Grow(1).MinWidth(0)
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
