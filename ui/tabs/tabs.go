package tabs

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// TabsVariant selects an underlined strip, individually outlined cards, or an inset deck rail.
type TabsVariant uint8

const (
	TabsLine TabsVariant = iota
	TabsCard
	TabsDeck
)

// TabItem is a local content page with a nonempty, unique, stable ID. Attention
// is a host-owned notice, independent of selection, also exposed as a description.
// Content builds under a keyed native Hidden parent even when inactive, keeping
// editing state and undo. It must not start work or I/O merely by rendering.
type TabItem struct {
	ID, Label          string
	Icon               *ui.SVG
	Disabled, Closable bool
	Attention          string
	Content            func(*ui.Context)
}

// TabsOptions configures a finite, host-owned page set. A zero Accent uses the
// theme's readable emphasis. Custom accent contrast belongs to the host.
// OnClose/OnAdd/OnReorder are intents; the component never deletes data, creates
// pages, or mutates caller slice order. Missing callbacks disable the action.
// Selection changes only local content; an external controller must apply changes
// on the UI thread.
type TabsOptions struct {
	Label   string
	Variant TabsVariant
	Accent  ui.Color
	// MaxTabWidth defaults to 260 DIP; constrain it to the host slot for smaller containers.
	MaxTabWidth  float32
	Disabled     bool
	ReduceMotion bool
	OnClose      func(string)
	OnAdd        func()
	OnReorder    func(id string, toIndex int)
}

type tabsLocal struct {
	add                *ui.Handle
	activePanel        *ui.Handle
	shownID            string
	revealID           string
	index              int
	selected           *ui.Handle
	revealTarget       *ui.Handle
	strip              ui.ScrollState
	reveal             bool
	suppressRevealOnce bool
	closeFocusID       string
	drag               tabDragState
	overflow           tabOverflow
}

// Tabs composes native TabsBase, scrolling, buttons and keyed content regions.
// The selected ID is caller-owned. Empty, removed or disabled selections choose
// an enabled neighbor at the previous position, then to its right, then left;
// no enabled pages clears the ID. Reordering/renaming preserves existing IDs.
// Programmatic selection and attention never explicitly move keyboard focus.
// Native arrowsWorkspace switch pages; Delete requests close for a focused tab;
// when OnReorder is set, horizontal pointer drag and Alt+Shift+Left/Right emit
// reorder intents without replacing page state or accidentally switching selection.
func Tabs(c *ui.Context, selectedID *string, items []TabItem, o TabsOptions) ui.Element {
	var fallbackSelected string
	if selectedID == nil {
		selectedID = &fallbackSelected
	}
	root := ui.Column(c).FillWidth().MinWidth(0).Gap(theme.SpaceControl).Disabled(o.Disabled)
	local := ui.Local(root, "tabs", func() tabsLocal {
		return tabsLocal{
			add:          handlepool.Local(c, root, "add-handle"),
			activePanel:  handlepool.Local(c, root, "panel-handle"),
			selected:     handlepool.Local(c, root, "selected-handle"),
			revealTarget: handlepool.Local(c, root, "reveal-target-handle"),
			overflow: tabOverflow{
				rail: handlepool.Local(c, root, "strip-handle"),
				list: handlepool.Local(c, root, "list-handle"),
			},
		}
	})
	o.Disabled = root.IsDisabled()
	windowHidden := c.WindowHidden()
	hadListFocus := local.overflow.list.FocusWithin(c)
	hadPanelFocus := local.activePanel.FocusWithin(c)
	if !windowHidden && local.overflow.viewportResized(c, local.strip.Bounds(c).W) {
		local.reveal = true
	}
	rtl := c.Direction() == ui.RightToLeft
	reduced := o.ReduceMotion || c.Preferences().ReduceMotion
	resolvePostCommitDrag(&local.drag, items, rtl, reduced)

	previousIndex := local.index
	index := -1
	for i, item := range items {
		if item.ID == *selectedID && !item.Disabled {
			index = i
			break
		}
	}
	if index < 0 {
		index = enabledTabIndex(items, local.index)
	}
	selected := index
	if index < 0 {
		index = 0
	}
	indexBeforeInput := index
	elements := make([]ui.Element, len(items))
	canReorder := o.OnReorder != nil && !o.Disabled && !windowHidden && len(items) > 1
	var retainedListFocus bool
	divColor := deckDividerColor(c.Theme())

	root.Children(func() {
		c.Key("strip")
		stripRow := styleTabStrip(c, o)
		showNavigation := false
		if o.Variant != TabsDeck {
			stripRow.Bind(local.overflow.rail)
			showNavigation = local.overflow.measure(c, o.OnAdd != nil)
			if showNavigation {
				stripRow.Background(c.Theme().Background)
			}
		}
		stripRow.Children(func() {
			if showNavigation {
				tabScrollButton(c, local, false, rtl)
			}
			c.Key("scroll")
			scrollView := ui.ScrollHorizontal(c).Grow(1).MinWidth(0).TrackScroll(&local.strip)
			if o.Variant != TabsDeck {
				scrollView.Scrollbars(false)
			}
			var listEl ui.Element
			scrollView.Children(func() {
				c.Key("list")
				tabs := ui.TabsBase(c, &index, len(items))
				label := o.Label
				if label == "" {
					label = i18n.Text(c, "tabsLabel", nil)
				}
				list := tabs.List.Label(label).Gap(theme.SpaceMicro).AlignItems(ui.Center)
				if o.Variant == TabsDeck {
					list.Padding(3)
				}
				list.Bind(local.overflow.list)
				listEl = list
				list.Children(func() {
					for i, item := range items {
						c.Key(item.ID)
						tab := tabs.Tab(i).Label(item.Label).Description(item.Attention).Disabled(item.Disabled)
						elements[i] = tab
						tabFocused := tab.Focused()
						retainedListFocus = retainedListFocus || (tabFocused && !tab.IsDisabled())
						on := selected >= 0 && index == i
						tabOptions := o
						if o.Variant != TabsDeck && local.overflow.width > 0 {
							// Use a stable cap independent of arrow visibility to avoid
							// fit/overflow oscillation with a few very long labels.
							limit := local.overflow.width
							if len(items) > 1 {
								limit -= 64
							}
							limit = max(float32(40), limit)
							if o.OnAdd != nil {
								limit = max(float32(40), limit-40)
							}
							if tabOptions.MaxTabWidth <= 0 {
								tabOptions.MaxTabWidth = 260
							}
							tabOptions.MaxTabWidth = min(tabOptions.MaxTabWidth, limit)
						}
						styleTab(c, tab, on, item.Closable, canReorder && !item.Disabled, tabOptions)
						tab.Checked(on)
						if canReorder && !item.Disabled {
							tab.KeyShortcuts(ui.Alt|ui.Shift, ui.KeyLeft).KeyShortcuts(ui.Alt|ui.Shift, ui.KeyRight)
						}
						closeLabel := ""
						if item.Closable {
							closeLabel = i18n.Text(c, "tabsClose", map[string]any{"label": item.Label})
						}
						closeTab := func() {
							if o.OnClose != nil && !item.Disabled && !o.Disabled {
								if tabFocused || item.ID == local.shownID {
									local.closeFocusID = item.ID
								}
								o.OnClose(item.ID)
							}
						}
						reorderByStep := func(delta int) {
							if o.OnReorder == nil || item.Disabled || o.Disabled {
								return
							}
							to := i + delta
							if to >= 0 && to < len(items) {
								local.revealID = item.ID
								o.OnReorder(item.ID, to)
							}
						}
						tab.Children(func() {
							if item.Icon != nil {
								ic := ui.Icon(c, item.Icon).Size(theme.IconSmall, theme.IconSmall).Shrink(0).AccessHidden(true)
								if o.Variant == TabsDeck && on && !item.Disabled && !o.Disabled {
									ic.TextColor(theme.EmphasisColor(c, o.Accent))
								}
							}
							label := ui.Text(c, item.Label).MinWidth(0).SingleLine()
							tip := ""
							if item.Attention != "" {
								tip = item.Label + "\n" + item.Attention
							} else if tab.LayoutBounds().W > 0 {
								weight := 500
								if on && (o.Variant == TabsDeck || !tab.IsDisabled()) {
									weight = 600
								}
								width, _ := c.MeasureText(0, ui.Span{Text: item.Label, Font: c.Theme().Font, Size: theme.FontBody, Weight: weight})
								if width > label.LayoutBounds().W+.5 {
									tip = item.Label
								}
							}
							if tip != "" {
								tab.Tooltip(tip)
								// The full name is already supplied by Label.
								tab.Description(item.Attention)
							}
							if item.Attention != "" {
								ui.Text(c, "\u2022").TextColor(theme.EmphasisColor(c, o.Accent)).Shrink(0).AccessHidden(true)
							}
							if item.Closable {
								c.Key("close")
								button.IconButton(c, closeLabel, icons.X(), button.ButtonStyle{
									Variant:      button.Quiet,
									Size:         button.Small,
									Disabled:     o.OnClose == nil,
									ReduceMotion: true,
								}).TabStop(false).KeepFocus().OnClick(closeTab)
							}
							if item.Closable && o.OnClose != nil {
								c.OnShortcut(0, ui.KeyDelete, closeTab)
							}
							if canReorder && !item.Disabled {
								leftStep, rightStep := -1, 1
								if rtl {
									leftStep, rightStep = 1, -1
								}
								c.OnShortcut(ui.Alt|ui.Shift, ui.KeyLeft, func() { reorderByStep(leftStep) })
								c.OnShortcut(ui.Alt|ui.Shift, ui.KeyRight, func() { reorderByStep(rightStep) })
							}
						})
					}

					dragFrom, dragTo := stepTabDrag(c, local, list, scrollView, elements, items, *selectedID, o, canReorder, rtl, reduced)
					if o.Variant == TabsDeck {
						for k := 0; k+1 < len(items); k++ {
							leftIdx, rightIdx := tabAtSlot(k, dragFrom, dragTo), tabAtSlot(k+1, dragFrom, dragTo)
							if leftIdx < 0 || rightIdx < 0 {
								continue
							}
							onLeft := selected >= 0 && index == leftIdx
							onRight := selected >= 0 && index == rightIdx
							left, right := elements[leftIdx], elements[rightIdx]
							if onLeft || onRight || (!left.IsDisabled() && left.Hovered()) || (!right.IsDisabled() && right.Hovered()) {
								continue
							}
							left.Draw(func(p *ui.Painter, r ui.Rect) {
								if r.W <= 0 || r.H <= 0 {
									return
								}
								x := r.X + r.W + theme.SpaceMicro/2 - .5
								if rtl {
									x = r.X - theme.SpaceMicro/2 - .5
								}
								h := min(float32(14), max(8, r.H-18))
								p.Fill(ui.Rect{X: x, Y: r.Y + (r.H-h)/2, W: 1, H: h}, divColor, .5)
							})
						}
					}
				})
				// Flush composite tab input so drag suppression can inspect index cleanly.
				_ = list.Changed()
			})
			if o.Variant == TabsDeck {
				railFill := theme.PaletteFor(c.Theme()).Inset
				railRadius := max(float32(0), c.Theme().Radius+2)
				hasAdd := o.OnAdd != nil
				scrollView.DrawOver(func(p *ui.Painter, r ui.Rect) {
					if r.W <= 24 || r.H <= 4 {
						return
					}
					lb := listEl.Bounds()
					if lb.W <= r.W+1 {
						return
					}
					fadeW := min(float32(18), r.W*.18)
					if lb.X < r.X-1 {
						leftR := railRadius
						if rtl && hasAdd {
							leftR = 0
						}
						box := ui.Rect{X: r.X, Y: r.Y + 1, W: fadeW, H: r.H - 2}
						p.Clip(box, leftR, func() {
							p.FillGradient(box, ui.LinearGradient{
								From:  railFill,
								To:    railFill.Alpha(0),
								Angle: 90,
							}, 0)
						})
					}
					if lb.X+lb.W > r.X+r.W+1 {
						rightR := railRadius
						if !rtl && hasAdd {
							rightR = 0
						}
						box := ui.Rect{X: r.X + r.W - fadeW, Y: r.Y + 1, W: fadeW, H: r.H - 2}
						p.Clip(box, rightR, func() {
							p.FillGradient(box, ui.LinearGradient{
								From:  railFill,
								To:    railFill.Alpha(0),
								Angle: 270,
							}, 0)
						})
					}
				})
			}
			if o.Variant != TabsDeck {
				drawTabOverflow(c, scrollView, listEl)
				if showNavigation {
					tabScrollButton(c, local, true, rtl)
				}
			}
			if o.OnAdd != nil {
				c.Key("add")
				addBtn := button.IconButton(c, i18n.Text(c, "tabsAdd", nil), icons.Plus(), button.ButtonStyle{
					Variant:      button.Quiet,
					Size:         button.Small,
					ReduceMotion: true,
				}).Bind(local.add).OnClick(o.OnAdd)
				if o.Variant != TabsDeck {
					addBtn.Margin(0, 4).FocusRingOffset(-2)
				}
				if o.Variant == TabsDeck {
					if rtl {
						addBtn.Margin(0, 0, 0, 4)
					} else {
						addBtn.Margin(0, 4, 0, 0)
					}
					addBtn.Draw(func(p *ui.Painter, r ui.Rect) {
						if r.W <= 0 || r.H <= 0 {
							return
						}
						x := r.X - theme.SpaceMicro/2 - .5
						if rtl {
							x = r.X + r.W + theme.SpaceMicro/2 - .5
						}
						p.Fill(ui.Rect{X: x, Y: r.Y + (r.H-16)/2, W: 1, H: 16}, divColor, .5)
					})
				}
			}
		})

		if local.drag.suppressID != "" {
			if index >= 0 && index < len(items) && items[index].ID == local.drag.suppressID {
				index = indexBeforeInput
			}
			if !local.drag.lifted && local.drag.pressID == "" {
				local.drag.suppressID = ""
			}
		}

		selected = -1
		if len(items) > 0 && index >= 0 && index < len(items) && !items[index].Disabled {
			selected = index
			*selectedID = items[index].ID
			local.index = index
		} else {
			*selectedID = ""
		}

		c.Key("panels")
		ui.Column(c).FillWidth().MinWidth(0).Children(func() {
			for i, item := range items {
				c.Key(item.ID)
				panel := ui.Column(c).FillWidth().MinWidth(0).Hidden(i != selected).Role(ui.RoleRegion).Label(item.Label).LabelledBy(elements[i])
				if i == selected {
					panel.Bind(local.activePanel)
				}
				elements[i].Controls(panel)
				if item.Content != nil {
					panel.Children(func() { item.Content(c) })
				}
			}
		})
	})

	if selected >= 0 {
		elements[selected].Bind(local.selected)
	}
	hasRevealTarget := false
	if local.revealID != "" {
		if idx := tabIndexByID(items, local.revealID); idx >= 0 {
			elements[idx].Bind(local.revealTarget)
			hasRevealTarget = true
		} else {
			local.revealID = ""
		}
	}

	suppressReveal := local.suppressRevealOnce
	local.suppressRevealOnce = false
	if hasRevealTarget && !local.reveal {
		local.reveal = true
		c.After(0)
	} else if selected >= 0 && (local.shownID != *selectedID || previousIndex != selected) {
		if !suppressReveal || local.shownID != *selectedID {
			// Wait for committed geometry, then reveal only inside this strip.
			// ScrollIntoView would also move an enclosing page on first mount.
			local.reveal = true
			c.After(0)
		}
	} else if local.reveal && (hasRevealTarget || selected >= 0) {
		viewport := local.strip.Bounds(c)
		tab := local.selected.Bounds(c)
		if hasRevealTarget {
			tab = local.revealTarget.Bounds(c)
		}
		if viewport.W > 0 && tab.W > 0 {
			delta := float32(0)
			if tab.X < viewport.X {
				delta = tab.X - viewport.X
			} else if tab.X+tab.W > viewport.X+viewport.W {
				delta = tab.X + tab.W - viewport.X - viewport.W
			}
			if rtl {
				delta = -delta
			}
			local.strip.X += delta
			local.reveal = false
			local.revealID = ""
			if delta != 0 {
				c.After(0)
			}
		}
	}
	closeRemoved := local.closeFocusID != "" && tabIndexByID(items, local.closeFocusID) < 0
	local.closeFocusID = ""
	lostPanelFocus := false
	if hadPanelFocus && local.shownID != *selectedID {
		prev := tabIndexByID(items, local.shownID)
		lostPanelFocus = prev < 0 || items[prev].Disabled
	}
	if !o.Disabled && !windowHidden && (closeRemoved || lostPanelFocus || hadListFocus && !retainedListFocus) {
		if selected >= 0 {
			local.selected.Focus(c)
		} else if o.OnAdd != nil {
			local.add.Focus(c)
		}
	}
	local.shownID = *selectedID
	return root
}

func enabledTabIndex(items []TabItem, from int) int {
	if len(items) == 0 {
		return -1
	}
	from = max(0, min(from, len(items)-1))
	for i := from; i < len(items); i++ {
		if !items[i].Disabled {
			return i
		}
	}
	for i := from - 1; i >= 0; i-- {
		if !items[i].Disabled {
			return i
		}
	}
	return -1
}

func styleTabStrip(c *ui.Context, o TabsOptions) ui.Element {
	t := c.Theme()
	row := ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(theme.SpaceMicro)
	if o.Variant == TabsDeck {
		railFill := theme.PaletteFor(t).Inset
		railBorder := t.Border.Alpha(.72)
		if t.Dark {
			railBorder = t.Border.Alpha(.88)
		}
		return row.Radius(t.Radius+3).Background(railFill).Border(1, railBorder)
	}
	return row.Border(1, t.Border.Alpha(.65)).BorderWidth(0, 0, 1, 0)
}

func styleTab(c *ui.Context, tab ui.Element, on, closable, reorderable bool, o TabsOptions) {
	t := c.Theme()
	color := theme.EmphasisColor(c, o.Accent)
	maxWidth := o.MaxTabWidth
	if maxWidth <= 0 {
		maxWidth = 260
	}
	if reorderable && !tab.IsDisabled() {
		tab.Cursor(ui.CursorPointer)
	}
	if o.Variant == TabsDeck {
		tab.Height(34).Gap(theme.SpaceInline).MinWidth(0).MaxWidth(maxWidth).Shrink(0).
			FontSize(theme.FontBody).FontWeight(500).Radius(t.Radius).
			TextColor(t.TextMuted).Border(1, ui.Transparent).FocusRingOffset(-2)
		if closable {
			if c.Direction() == ui.RightToLeft {
				tab.Padding(0, theme.SpaceControl, 0, 4)
			} else {
				tab.Padding(0, 4, 0, theme.SpaceControl)
			}
		} else {
			tab.Padding(0, theme.SpaceControl)
		}
		if on {
			face, edge := deckElevatedColors(t, o.Accent != (ui.Color{}), color)
			ink := t.Text
			if o.Accent != (ui.Color{}) {
				ink = color
			}
			tab.Background(face).Border(1, edge).TextColor(ink).FontWeight(600)
			if t.Dark {
				tab.Shadow(0, 1, 3, 0, ui.RGBA(0, 0, 0, .34))
			} else {
				tab.Shadow(0, 1, 2, 0, t.Text.Alpha(.08))
			}
		} else if tab.Hovered() && !tab.IsDisabled() {
			if theme.ModeOf(t) == theme.AppearanceBlack {
				tab.BorderColor(t.TextMuted).TextColor(t.Text)
			} else {
				tab.Background(t.Text.Alpha(.045)).TextColor(t.Text.Alpha(.88))
			}
		}
		if tab.IsDisabled() {
			tab.TextColor(t.TextMuted.Alpha(.52))
		}
		return
	}

	// Keep the underline and card forms distinct from the inset deck, while
	// sharing its compact type, centered content and restrained surface hierarchy.
	tab.Height(38).Padding(0, theme.SpaceControl).Gap(theme.SpaceInline).
		AlignItems(ui.Center).MinWidth(0).MaxWidth(maxWidth).Shrink(0).
		FontSize(theme.FontBody).FontWeight(500).TextColor(t.TextMuted).
		Radius(t.Radius, t.Radius, 0, 0).FocusRingOffset(-3)
	if closable {
		if c.Direction() == ui.RightToLeft {
			tab.Padding(0, theme.SpaceControl, 0, 4)
		} else {
			tab.Padding(0, 4, 0, theme.SpaceControl)
		}
	}
	if o.Variant == TabsCard {
		tab.Border(1, t.Border.Alpha(.6)).BorderWidth(1, 1, 0, 1)
		if on {
			face, edge := deckElevatedColors(t, o.Accent != (ui.Color{}), color)
			tab.Background(face).BorderColor(edge)
		}
	}
	if on {
		ink := t.Text
		if o.Accent != (ui.Color{}) {
			ink = color
		}
		tab.TextColor(ink).FontWeight(600)
	}
	if !tab.IsDisabled() {
		if theme.ModeOf(t) == theme.AppearanceBlack && (tab.Pressed() || tab.Hovered()) {
			tab.TextColor(t.Text).DrawOver(func(p *ui.Painter, r ui.Rect) {
				p.Fill(ui.Rect{X: r.X + 6, Y: r.Y + 2, W: max(0, r.W-12), H: 1}, t.TextMuted, 0)
			})
		} else if tab.Pressed() {
			tab.Background(t.SurfacePressed)
		} else if tab.Hovered() && !on {
			tab.Background(t.Text.Alpha(.045)).TextColor(t.Text)
		}
	}
	if tab.IsDisabled() {
		tab.TextColor(t.TextMuted.Alpha(.52))
	}
	if on {
		// Paint the inset marker without changing the label's layout or baseline.
		// The native focus ring remains separate from selection.
		marker := color
		if tab.IsDisabled() {
			marker = t.TextMuted.Alpha(.35)
		}
		tab.DrawOver(func(p *ui.Painter, r ui.Rect) {
			inset := theme.SpaceControl
			p.Fill(ui.Rect{X: r.X + inset, Y: r.Y + r.H - 2,
				W: max(float32(0), r.W-2*inset), H: 2}, marker, 1)
		})
	}
}

func styleDraggedTab(c *ui.Context, tab ui.Element, o TabsOptions) {
	t := c.Theme()
	color := theme.EmphasisColor(c, o.Accent)
	face, _ := deckElevatedColors(t, true, color)
	edge := color.Alpha(.52)
	if t.Dark {
		edge = color.Alpha(.62)
	}
	switch o.Variant {
	case TabsCard:
		tab.Radius(t.Radius, t.Radius, 0, 0).Background(face).Border(1, edge).BorderWidth(1, 1, 2, 1).BorderColor(color)
	case TabsLine:
		tab.Radius(t.Radius).Background(face).Border(1, edge).BorderWidth(1, 1, 2, 1)
	default:
		tab.Radius(t.Radius).Background(face).Border(1, edge)
	}
	if t.Dark {
		tab.Shadow(0, 3, 8, -1, ui.RGBA(0, 0, 0, .5))
	} else {
		tab.Shadow(0, 3, 8, -1, t.Text.Alpha(.16))
	}
}

func deckElevatedColors(t *ui.Theme, customAccent bool, accent ui.Color) (face, edge ui.Color) {
	face = theme.OverlaySurfaceColor(t)
	edge = t.Border.Alpha(.78)
	if theme.ModeOf(t) == theme.AppearanceBlack {
		edge = t.TextMuted
	} else if t.Dark {
		face = t.SurfaceHover.Mix(t.Text, .06)
		edge = t.Border.Mix(t.Text, .15)
	}
	if customAccent {
		edge = accent.Alpha(.48)
	}
	return face, edge
}

func deckDividerColor(t *ui.Theme) ui.Color {
	if t.Dark {
		return t.Border.Mix(t.TextMuted, .22)
	}
	return t.Border.Mix(t.TextMuted, .34)
}

// tabAtSlot returns the original tab index at a visual slot. The dragged
// tab leaves a gap at the destination while the other tabs keep their order.
func tabAtSlot(slot, from, to int) int {
	if from < 0 {
		return slot
	}
	if slot == to {
		return -1
	}
	if slot > to {
		slot--
	}
	if slot >= from {
		slot++
	}
	return slot
}
