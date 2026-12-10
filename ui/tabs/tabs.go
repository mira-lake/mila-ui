package tabs

import (
	"math"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Variant selects an underlined strip, individually outlined cards, an inset
// deck rail, or a clean underline strip with elastic string-like hover indicators.
type Variant uint8

const (
	// Line renders an underlined strip with hover surface feedback and a static selection bar.
	Line Variant = iota
	// Card renders individually outlined top-rounded cards over the strip baseline.
	Card
	// Deck renders floating cards inside an inset rail with subtle inactive dividers.
	Deck
	// Plucked renders a transparent underline strip with width-tuned elastic string hover indicators.
	Plucked
)

// TabOverflowMode selects how the horizontal tab strip handles tabs whose
// combined width exceeds the available rail width. The zero value is
// TabOverflowScroll.
type TabOverflowMode uint8

const (
	// TabOverflowScroll keeps each tab at its natural width (up to MaxTabWidth)
	// and exposes horizontal scrolling or paging controls when overflowing.
	TabOverflowScroll TabOverflowMode = iota
	// TabOverflowCompress distributes the available rail width uniformly across
	// tabs down to a compact minimum, shedding secondary elements progressively
	// without horizontal scrollbars or scroll arrow buttons.
	TabOverflowCompress
)

// Item is a local content page with a nonempty, unique, stable ID. Attention
// is a host-owned notice, independent of selection, also exposed as a description.
// By default Content builds under a keyed native Hidden parent even when
// inactive, keeping editing state and undo; set Options.MountActiveOnly to build
// only the selected tab's Content. It must not start work or I/O merely by rendering.
type Item struct {
	ID, Label string
	// Subtitle supplies optional secondary metadata displayed in the tab search
	// popover and tab tooltip; it does not affect tab strip width.
	Subtitle           string
	Icon               *ui.SVG
	Disabled, Closable bool
	Attention          string
	Content            func()
}

// Options configures a finite, host-owned page set. A zero Accent uses the
// theme's readable emphasis. Custom accent contrast belongs to the host.
// OnClose/OnAdd/OnReorder are intents; the component never deletes data, creates
// pages, or mutates caller slice order. Missing callbacks disable the action.
// Selection changes only local content; an external controller must apply changes
// on the UI thread.
type Options struct {
	Label   string
	Variant Variant
	// Overflow selects horizontal scrolling (zero value) or dynamic uniform
	// width compression across tabs.
	Overflow TabOverflowMode
	// Search enables a leading tab search button and anchored popover when
	// non-nil. Leaving Search nil omits both trigger and keyboard shortcut.
	Search *TabSearchOptions
	Accent ui.Color
	// MaxTabWidth defaults to 260 DIP; constrain it to the host slot for smaller containers.
	MaxTabWidth float32
	// MountActiveOnly builds only the currently selected tab's Content instead of
	// mounting inactive tabs as hidden native trees, preserving O(1) active-tab
	// mounting for heavy workspace or editor views.
	MountActiveOnly bool
	// Compact renders the strip at 36 DIP desktop chrome height with a flush bottom
	// hairline border, zero vertical gap before the panel body, compact tab and
	// close/add controls, and Caption typography.
	Compact bool
	// StripInset adds symmetric horizontal padding inside non-Compact, non-Deck
	// tab strip rows while keeping the strip's bottom hairline spanning
	// edge-to-edge (useful when aligning card-mounted tabs with card body
	// padding). Zero uses the variant's default inset; ignored when Compact is
	// true or Variant is Deck.
	StripInset float32
	// FillContent sizes the root and panels containers to fill their host pane
	// both horizontally and vertically.
	FillContent bool
	// Trailing renders optional host chrome controls at the trailing end of the
	// strip row (vertically centered, non-shrinking).
	Trailing     func()
	Disabled     bool
	ReduceMotion bool
	// OnSelect runs when the user explicitly activates a tab via pointer click,
	// tab-strip keyboard navigation, or choosing an open tab from the search
	// popover—including re-clicking the already-selected tab. It does not fire
	// on normal re-renders, programmatic selection changes, drag-reorder
	// releases, or fallback reconciliation when a tab is removed or disabled.
	OnSelect  func(id string)
	OnClose   func(string)
	OnAdd     func()
	OnReorder func(id string, toIndex int)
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
	plucked            tabsPluckedState
	search             tabSearchState
}

// Tabs composes native TabsBase, scrolling, buttons and keyed content regions.
// The selected ID is caller-owned. Empty, removed or disabled selections choose
// an enabled neighbor at the previous position, then to its right, then left;
// no enabled pages clears the ID. Reordering/renaming preserves existing IDs.
// Programmatic selection and attention never explicitly move keyboard focus.
// Native arrows/Home/End switch pages; Delete requests close for a focused tab;
// when OnReorder is set, horizontal pointer drag and Alt+Shift+Left/Right emit
// reorder intents without replacing page state or accidentally switching selection.
func Tabs(c *ui.Context, selectedID *string, items []Item, o Options) ui.Element {
	var fallbackSelected string
	if selectedID == nil {
		selectedID = &fallbackSelected
	}
	rootGap := theme.SpaceControl
	if o.Compact {
		rootGap = 0
	}
	root := ui.Column(c).FillWidth().MinWidth(0).Gap(rootGap).Disabled(o.Disabled)
	if o.FillContent {
		root.Fill().Grow(1).MinWidth(0).MinHeight(0)
	}
	local := ui.Local(root, "tabs", func() tabsLocal {
		return tabsLocal{
			add:          handlepool.Local(c, root, "add-handle"),
			activePanel:  handlepool.Local(c, root, "panel-handle"),
			selected:     handlepool.Local(c, root, "selected-handle"),
			revealTarget: handlepool.Local(c, root, "reveal-target-handle"),
			overflow: tabOverflow{
				list: handlepool.Local(c, root, "list-handle"),
			},
			search: tabSearchState{
				trigger:        handlepool.Local(c, root, "search-trigger-handle"),
				input:          handlepool.Local(c, root, "search-input-handle"),
				recentExpanded: true,
			},
		}
	})
	o.Disabled = root.IsDisabled()
	windowHidden := c.WindowHidden()
	if o.Search == nil || o.Disabled || windowHidden {
		resetTabSearch(local)
	}
	if o.Search != nil && o.Search.EnableShortcut && !o.Disabled && !windowHidden {
		bindTabSearchShortcut(root, func() { openTabSearch(local) })
	}
	hadListFocus := local.overflow.list.FocusWithin(c)
	hadPanelFocus := local.activePanel.FocusWithin(c)
	rtl := c.Direction() == ui.RightToLeft
	reduced := motion.Reduced(c, o.ReduceMotion)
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
	var elementsBuf, shellsBuf [16]ui.Element
	elements := elementsBuf[:min(len(items), len(elementsBuf))]
	shells := shellsBuf[:min(len(items), len(shellsBuf))]
	if len(elements) < len(items) {
		elements = make([]ui.Element, len(items))
		shells = make([]ui.Element, len(items))
	}
	canReorder := o.OnReorder != nil && !o.Disabled && !windowHidden && len(items) > 1
	var retainedListFocus bool
	tok := theme.TokensOf(c)
	mark := tabMark(tok, o.Accent)
	divColor := tok.Border.Subtle

	compress := o.Overflow == TabOverflowCompress
	if len(items) == 0 {
		local.overflow.listWidth = 0
		local.strip.X = 0
		if compress {
			local.drag.resetAll()
		}
	}

	root.Children(func() {
		stripRow, listEl, searchTriggerEl, dragFrom, listFocused := buildTabStrip(
			c, local, selectedID, &index, &selected, elements, shells, items,
			o, tok, mark, divColor, compress, canReorder, rtl, reduced,
		)
		retainedListFocus = listFocused

		suppressedID := local.drag.suppressID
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
			if o.OnSelect != nil && !o.Disabled && items[selected].ID != suppressedID &&
				(index != indexBeforeInput || elements[selected].Clicked()) {
				o.OnSelect(items[selected].ID)
				c.Invalidate()
			}
		} else {
			*selectedID = ""
		}

		if o.Search != nil {
			renderTabSearchPopover(c, searchTriggerEl, local, selectedID, *selectedID, items, o, tok, mark, rtl)
		}

		stepPluckedStrings(c, local, stripRow, listEl, elements, items, selected, dragFrom, o, tok, mark, rtl, reduced, windowHidden)

		c.Key("panels")
		panels := ui.Column(c).FillWidth().MinWidth(0).MinHeight(0).Shrink(1)
		if o.FillContent {
			panels.Fill().Grow(1).MinWidth(0).MinHeight(0)
		}
		panels.Children(func() {
			if o.MountActiveOnly {
				if selected >= 0 && selected < len(items) {
					renderTabPanel(c, items[selected], elements[selected], true, o, local.activePanel)
				}
				return
			}
			for i, item := range items {
				renderTabPanel(c, item, elements[i], i == selected, o, local.activePanel)
			}
		})
	})

	reconcileTabRevealAndFocus(c, local, selectedID, elements, items, selected, previousIndex, o, hadListFocus, retainedListFocus, hadPanelFocus, windowHidden, rtl)
	return root
}

func buildTabStrip(
	c *ui.Context,
	local *tabsLocal,
	selectedID *string,
	index *int,
	selected *int,
	elements, shells []ui.Element,
	items []Item,
	o Options,
	tok theme.Tokens,
	mark, divColor ui.Color,
	compress, canReorder, rtl, reduced bool,
) (stripRow, listEl, searchTriggerEl ui.Element, dragFrom int, retainedListFocus bool) {
	c.Key("strip")
	stripRow = styleTabStrip(c, o, tok)
	dragFrom = -1
	showNavigation := false
	if !compress && o.Variant != Deck && len(items) > 0 {
		showNavigation = local.overflow.needsNavigation(o, o.OnAdd != nil)
	}
	hasLeading := o.Search != nil
	hasAdd := o.OnAdd != nil
	hasTrailing := o.Trailing != nil
	hasScroll := !compress || len(items) > 0
	var availViewportW, availTabW float32
	var compressMeasured bool
	var tabW float32
	if compress {
		availViewportW, availTabW, compressMeasured = local.overflow.compressBudget(o, hasLeading, hasAdd, hasTrailing)
		tabW = compressTabWidth(availTabW, len(items), o, compressMeasured)
	}
	var scrollEl, addEl, trailingEl ui.Element
	wrapPluckedSlot := func(key string, fn func()) {
		if o.Variant != Plucked {
			fn()
			return
		}
		ui.Row(c.Key(key)).Height(tabRowHeight(o)).Shrink(0).AlignItems(ui.Center).Children(fn)
	}
	stripRow.Children(func() {
		if hasLeading {
			wrapPluckedSlot("plucked-search-slot", func() {
				searchTriggerEl = renderTabSearchTrigger(c, local, o, rtl)
			})
		}
		if showNavigation {
			wrapPluckedSlot("plucked-back-slot", func() {
				tabScrollButton(c, local, false, rtl, o.Compact)
			})
		}
		if hasScroll {
			c.Key("scroll")
			scrollView := ui.ScrollHorizontal(c).MinWidth(0).TrackScroll(&local.strip)
			if compress {
				scrollView.Shrink(1).Scrollbars(false)
				if compressMeasured {
					scrollView.MaxWidth(availViewportW)
				}
			} else {
				scrollView.Grow(1)
				if o.Variant != Deck {
					scrollView.Scrollbars(false)
				}
			}
			scrollEl = scrollView
			scrollView.Children(func() {
				c.Key("list")
				tabs := ui.TabsBase(c, index, len(items))
				label := o.Label
				if label == "" {
					label = i18n.Text(c, "tabsLabel", nil)
				}
				list := tabs.List.Label(label).Gap(theme.SpaceMicro).AlignItems(ui.Center)
				if o.Variant == Deck {
					if o.Compact {
						list.Padding(2, 0)
					} else {
						list.Padding(3)
					}
				} else if o.Variant == Plucked {
					list.AlignItems(ui.Start).Padding(0, 0, pluckedSwingRoomFor(o), 0)
				}
				list.Bind(local.overflow.list)
				listEl = list
				list.Children(func() {
					tabOptions := cappedScrollTabOptions(o, local, compress, len(items))
					for i, item := range items {
						on := *selected >= 0 && *index == i
						tab, shell, focused := renderTabItem(c, tabs, local, i, item, len(items), on, compress, tabW, canReorder && !item.Disabled, rtl, tabOptions, tok, mark)
						elements[i] = tab
						shells[i] = shell
						retainedListFocus = retainedListFocus || (focused && !tab.IsDisabled())
					}

					var dragTo int
					dragFrom, dragTo = stepTabDrag(c, local, list, scrollView, elements, shells, items, *selectedID, o, canReorder, rtl, reduced)
					if o.Variant == Deck {
						paintDeckDividers(elements, shells, items, *selected, *index, dragFrom, dragTo, rtl, divColor)
					}
				})
				// Flush composite tab input so drag suppression can inspect index cleanly.
				_ = list.Changed()
			})
			if o.Variant == Deck {
				radius := theme.OuterRadius(tok.Radius.Control, 2)
				if o.Compact {
					radius = 0
				}
				leftRadius, rightRadius := radius, radius
				if hasLeading {
					if rtl {
						rightRadius = 0
					} else {
						leftRadius = 0
					}
				}
				if hasAdd || hasTrailing {
					if rtl {
						leftRadius = 0
					} else {
						rightRadius = 0
					}
				}
				drawTabOverflow(scrollView, listEl, tok.Surface.Inset, true, leftRadius, rightRadius)
			} else {
				seamH := float32(0)
				if o.Variant == Plucked {
					seamH = tabRowHeight(o)
				}
				drawTabOverflowSeam(scrollView, listEl, pluckedOverflowSeamColor(o, tok), seamH)
				if showNavigation {
					wrapPluckedSlot("plucked-fwd-slot", func() {
						tabScrollButton(c, local, true, rtl, o.Compact)
					})
				}
			}
		}
		if hasAdd {
			addSize := button.Small
			divH := float32(16)
			if o.Compact {
				addSize = button.Compact
				divH = 14
			}
			wrapPluckedSlot("plucked-add-slot", func() {
				c.Key("add")
				addBtn := button.IconButton(c, i18n.Text(c, "tabsAdd", nil), icons.Plus(), button.Style{
					Variant:      button.Quiet,
					Size:         addSize,
					ReduceMotion: true,
				}).Bind(local.add).OnClick(o.OnAdd)
				addEl = addBtn
				if o.Variant != Deck {
					addBtn.Margin(0, 4).FocusRingOffset(-2)
				}
				if o.Variant == Deck {
					if rtl {
						addBtn.Margin(0, 0, 0, 4)
					} else {
						addBtn.Margin(0, 4, 0, 0)
					}
					if len(items) > 0 || hasLeading {
						addBtn.Draw(func(p *ui.Painter, r ui.Rect) {
							if r.W <= 0 || r.H <= 0 {
								return
							}
							x := r.X - theme.SpaceMicro/2 - .5
							if rtl {
								x = r.X + r.W + theme.SpaceMicro/2 - .5
							}
							p.Fill(ui.Rect{X: x, Y: r.Y + (r.H-divH)/2, W: 1, H: divH}, divColor, .5)
						})
					}
				}
			})
		}
		if compress {
			ui.Box(c.Key("strip-spacer")).Grow(1).MinWidth(0)
		}
		if hasTrailing {
			c.Key("trailing")
			trailingEl = ui.Row(c).Shrink(0).AlignItems(ui.Center).Gap(theme.SpaceMicro)
			if o.Variant == Plucked {
				trailingEl.Height(tabRowHeight(o))
			}
			trailingEl.Children(func() {
				o.Trailing()
			})
		}
	})
	leadingMargin := tabLeadingMarginH(o)
	addMargin := tabAddMarginH(o)
	drawPluckedSeam := o.Variant == Plucked
	pluckedSeamY := tabRowHeight(o)
	pluckedSeamCol := pluckedSeamColor(o, tok)
	services := c.Services()
	stripRow.Draw(func(p *ui.Painter, r ui.Rect) {
		if drawPluckedSeam && r.W > 0 && r.H > pluckedSeamY {
			p.Fill(ui.Rect{X: r.X, Y: r.Y + pluckedSeamY, W: r.W, H: theme.BorderWidthBase}, pluckedSeamCol, 0)
		}
		if !stripRow.Valid() {
			return
		}
		s := &local.overflow
		width := r.W
		var vpW, content, leadingW, addW, trailingW float32
		if hasScroll {
			if scrollEl.Valid() {
				vpW = scrollEl.LayoutBounds().W
			}
			if listEl.Valid() {
				content = listEl.LayoutBounds().W
			}
		}
		if hasLeading && searchTriggerEl.Valid() {
			if lw := searchTriggerEl.LayoutBounds().W; lw > 0 {
				leadingW = lw + leadingMargin
			}
		}
		if hasAdd && addEl.Valid() {
			if aw := addEl.LayoutBounds().W; aw > 0 {
				addW = aw + addMargin
			}
		}
		if hasTrailing && trailingEl.Valid() {
			if tw := trailingEl.LayoutBounds().W; tw > 0 {
				trailingW = tw
			}
		}
		if math.Abs(float64(s.width-width)) <= 0.5 &&
			math.Abs(float64(s.viewportWidth-vpW)) <= 0.5 &&
			math.Abs(float64(s.listWidth-content)) <= 0.5 &&
			math.Abs(float64(s.leadingWidth-leadingW)) <= 0.5 &&
			math.Abs(float64(s.addWidth-addW)) <= 0.5 &&
			math.Abs(float64(s.trailingWidth-trailingW)) <= 0.5 {
			return
		}
		if s.viewportWidth > 0 && vpW > 0 && math.Abs(float64(s.viewportWidth-vpW)) > 0.5 {
			local.reveal = true
		}
		s.width, s.viewportWidth, s.listWidth = width, vpW, content
		s.leadingWidth, s.addWidth, s.trailingWidth = leadingW, addW, trailingW
		services.Invalidate()
	})
	return stripRow, listEl, searchTriggerEl, dragFrom, retainedListFocus
}

func reconcileTabRevealAndFocus(
	c *ui.Context,
	local *tabsLocal,
	selectedID *string,
	elements []ui.Element,
	items []Item,
	selected, previousIndex int,
	o Options,
	hadListFocus, retainedListFocus, hadPanelFocus, windowHidden, rtl bool,
) {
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
	} else if selected < 0 && !hasRevealTarget {
		local.reveal = false
		local.revealID = ""
	}
	closeRemoved := local.closeFocusID != "" && tabIndexByID(items, local.closeFocusID) < 0
	local.closeFocusID = ""
	lostPanelFocus := false
	if hadPanelFocus && local.shownID != *selectedID {
		prev := tabIndexByID(items, local.shownID)
		lostPanelFocus = prev < 0 || items[prev].Disabled
	}
	searchFocusSelected := local.search.focusSelectedID != "" && selected >= 0 && items[selected].ID == local.search.focusSelectedID
	local.search.focusSelectedID = ""
	if !o.Disabled && !windowHidden && (searchFocusSelected || closeRemoved || lostPanelFocus || hadListFocus && !retainedListFocus) {
		if selected >= 0 {
			local.selected.Focus(c)
		} else if o.OnAdd != nil {
			local.add.Focus(c)
		}
	}
	local.shownID = *selectedID
}

func enabledTabIndex(items []Item, from int) int {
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

func tabRowHeight(o Options) float32 {
	switch o.Variant {
	case Deck:
		if o.Compact {
			return 28
		}
		return 34
	case Plucked:
		if o.Compact {
			return pluckedCompactVisibleHeight
		}
		return pluckedVisibleHeight
	default:
		if o.Compact {
			return 35
		}
		return 38
	}
}

func tabStripMinHeight(o Options) float32 {
	if o.Variant == Plucked {
		return tabRowHeight(o) + pluckedSwingRoomFor(o)
	}
	if o.Compact {
		return 36
	}
	if o.Variant == Deck {
		return tabRowHeight(o) + 6 // 3 DIP vertical list padding on each side.
	}
	return tabRowHeight(o)
}

func pluckedOverflowSeamColor(o Options, tok theme.Tokens) ui.Color {
	if o.Variant == Plucked {
		return pluckedSeamColor(o, tok)
	}
	return tok.Border.Subtle
}

func styleTabStrip(c *ui.Context, o Options, tok theme.Tokens) ui.Element {
	align := ui.Center
	if o.Variant == Plucked {
		align = ui.Start
	}
	row := ui.Row(c).FillWidth().MinWidth(0).Shrink(0).MinHeight(tabStripMinHeight(o)).AlignItems(align).Gap(theme.SpaceMicro)
	if o.Variant == Plucked {
		if o.Compact {
			return row.Height(tabStripMinHeight(o)).Shrink(0).Padding(0, theme.SpaceTight)
		}
		if o.StripInset > 0 {
			row.Padding(0, o.StripInset)
		}
		return row
	}
	if o.Compact {
		seam := tok.Border.Hairline
		if tok.Mode == theme.AppearanceLight {
			seam = tok.Border.Subtle
		}
		row.Height(36).Shrink(0).Border(theme.BorderWidthBase, seam).BorderWidth(0, 0, 1, 0)
		if o.Variant == Deck {
			return row.Background(tok.Surface.Inset).Padding(0, theme.SpaceTight)
		}
		return row.Padding(0, theme.SpaceTight)
	}
	if o.Variant == Deck {
		return tok.ApplyInset(row).Radius(theme.OuterRadius(tok.Radius.Control, 3))
	}
	row.Border(theme.BorderWidthBase, tok.Border.Subtle).BorderWidth(0, 0, 1, 0)
	if o.StripInset > 0 {
		row.Padding(0, o.StripInset)
	}
	return row
}

func cappedScrollTabOptions(o Options, local *tabsLocal, compress bool, count int) Options {
	if compress || o.Variant == Deck || local.overflow.width <= 0 {
		return o
	}
	// Use a stable cap independent of arrow visibility to avoid
	// fit/overflow oscillation with a few very long labels.
	limit := local.overflow.width - tabStripInsetH(o) - reserveWithGap(local.overflow.leadingWidth) - reserveWithGap(local.overflow.trailingWidth)
	if count > 1 {
		limit -= 64
	}
	limit = max(float32(40), limit)
	if o.OnAdd != nil {
		limit = max(float32(40), limit-tabAddReserve(o.Compact))
	}
	if o.MaxTabWidth <= 0 {
		o.MaxTabWidth = 260
	}
	o.MaxTabWidth = min(o.MaxTabWidth, limit)
	return o
}

func renderTabPanel(c *ui.Context, item Item, tabEl ui.Element, active bool, o Options, activeHandle *ui.Handle) {
	c.Key(item.ID)
	panel := ui.Column(c).FillWidth().MinWidth(0).MinHeight(0).Shrink(1).Role(ui.RoleRegion).Label(item.Label).LabelledBy(tabEl)
	if !o.MountActiveOnly && !active {
		panel.Hidden(true)
	}
	if o.FillContent {
		panel.Fill().Grow(1).MinWidth(0).MinHeight(0)
	}
	if active {
		panel.Bind(activeHandle)
	}
	tabEl.Controls(panel)
	if item.Content != nil {
		panel.Children(func() { item.Content() })
	}
}

func paintDeckDividers(elements, shells []ui.Element, items []Item, selected, index, dragFrom, dragTo int, rtl bool, divColor ui.Color) {
	for k := 0; k+1 < len(items); k++ {
		leftIdx, rightIdx := tabAtSlot(k, dragFrom, dragTo), tabAtSlot(k+1, dragFrom, dragTo)
		if leftIdx < 0 || rightIdx < 0 {
			continue
		}
		onLeft := selected >= 0 && index == leftIdx
		onRight := selected >= 0 && index == rightIdx
		left, right := elements[leftIdx], elements[rightIdx]
		leftShell, rightShell := shells[leftIdx], shells[rightIdx]
		if onLeft || onRight || (!left.IsDisabled() && leftShell.Hovered()) || (!right.IsDisabled() && rightShell.Hovered()) {
			continue
		}
		leftShell.Draw(func(p *ui.Painter, r ui.Rect) {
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

// renderTabItem builds one tab entry. When a close button is shown, it wraps
// the RoleTab and the RoleButton close action as siblings in a neutral shell so
// MyGo's leaf RoleTab never prunes the close button from the accessibility tree,
// while preserving full-tab hit geometry, focus ring, and drag translation.
func renderTabItem(
	c *ui.Context,
	tabs ui.TabsParts,
	local *tabsLocal,
	i int,
	item Item,
	count int,
	on, compress bool,
	tabW float32,
	reorderable, rtl bool,
	o Options,
	tok theme.Tokens,
	mark ui.Color,
) (tab, shell ui.Element, focused bool) {
	showClose := item.Closable
	showLabel := true
	if compress {
		showClose = item.Closable && (tabW >= compressCloseAllWidth || (on && tabW >= compressActiveCloseMinW))
		showLabel = tabW >= compressLabelMinWidth
	}
	closeLabel := ""
	if item.Closable {
		closeLabel = i18n.Text(c, "tabsClose", map[string]any{"label": item.Label})
	}
	controlSize := tabCloseButtonSize(o, compress, tabW)
	_, _, closePad, _ := resolveTabSpacing(o, showClose, showLabel, compress, tabW)

	buildTab := func(hoverEl ui.Element) ui.Element {
		t := tabs.Tab(i).Label(item.Label).Description(item.Attention).Disabled(item.Disabled)
		focused = t.Focused()
		closeTab := func() {
			if o.OnClose != nil && !item.Disabled && !o.Disabled {
				if focused || item.ID == local.shownID {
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
			if to >= 0 && to < count {
				local.revealID = item.ID
				o.OnReorder(item.ID, to)
			}
		}
		hovered := !t.IsDisabled() && (t.Hovered() || (hoverEl.Valid() && hoverEl.Hovered()))
		pressed := !t.IsDisabled() && t.Pressed()
		styleTab(c, t, on, hovered, pressed, showClose, showLabel, compress, tabW, reorderable, o, tok, mark)
		t.Checked(on)
		if reorderable {
			t.KeyShortcuts(ui.Alt|ui.Shift, ui.KeyLeft).KeyShortcuts(ui.Alt|ui.Shift, ui.KeyRight)
		}
		t.Children(func() {
			renderTabLabel(c, local, t, item, on, showLabel, compress, rtl, o, tok, mark)
			if showClose {
				// Reserve exact space for the sibling close button so labels
				// ellipsize before the × without colliding.
				ui.Box(c).Size(controlSize.Height(), 1).Shrink(0).AccessHidden(true)
			}
			if item.Closable && o.OnClose != nil {
				c.OnShortcut(0, ui.KeyDelete, closeTab)
			}
			if reorderable {
				leftStep, rightStep := -1, 1
				if rtl {
					leftStep, rightStep = 1, -1
				}
				c.OnShortcut(ui.Alt|ui.Shift, ui.KeyLeft, func() { reorderByStep(leftStep) })
				c.OnShortcut(ui.Alt|ui.Shift, ui.KeyRight, func() { reorderByStep(rightStep) })
			}
		})
		return t
	}

	if !showClose {
		c.Key(item.ID)
		tab = buildTab(ui.Element{})
		return tab, tab, focused
	}

	c.Key(item.ID)
	shell = ui.Box(c).Shrink(0)
	shell.Children(func() {
		c.Key("tab")
		tab = buildTab(shell)
		closeTab := func() {
			if o.OnClose != nil && !item.Disabled && !o.Disabled {
				if focused || item.ID == local.shownID {
					local.closeFocusID = item.ID
				}
				o.OnClose(item.ID)
			}
		}
		closeSize := controlSize.Height()
		tabH := tabRowHeight(o)
		topOffset := max(float32(0), (tabH-closeSize)/2)
		c.Key("close")
		closeBtn := button.IconButton(c, closeLabel, icons.X(), button.Style{
			Variant:      button.Quiet,
			Size:         controlSize,
			Disabled:     o.OnClose == nil || item.Disabled || o.Disabled,
			ReduceMotion: true,
		}).Absolute().Top(topOffset).TabStop(false).KeepFocus().OnClick(closeTab)
		if rtl {
			closeBtn.Left(closePad)
		} else {
			closeBtn.Right(closePad)
		}
	})
	return tab, shell, focused
}

func tabFontSize(tok theme.Tokens, compact bool) float32 {
	if compact {
		return tok.Typography.Caption
	}
	return tok.Typography.Body
}

func resolveTabSpacing(o Options, closable, showLabel, compress bool, tabW float32) (gap, sidePad, closePad, underlineInset float32) {
	gap = theme.SpaceInline
	sidePad = theme.SpaceControl
	closePad = 4
	if o.Compact {
		gap = theme.SpaceMicro
		sidePad = theme.SpaceTight
		closePad = theme.SpaceHairline
	}
	underlineInset = sidePad
	if compress {
		if !showLabel {
			if closable {
				gap = theme.SpaceHairline
				sidePad = theme.SpaceMicro
			} else {
				gap = 0
				sidePad = theme.SpaceHairline
			}
			closePad = theme.SpaceHairline
			underlineInset = theme.SpaceMicro
		} else if tabW < compressCloseAllWidth {
			gap = theme.SpaceMicro
			sidePad = theme.SpaceInline
			closePad = theme.SpaceHairline
			underlineInset = sidePad
		}
	}
	return gap, sidePad, closePad, underlineInset
}

func styleTab(c *ui.Context, tab ui.Element, on, hovered, pressed, closable, showLabel, compress bool, tabW float32, reorderable bool, o Options, tok theme.Tokens, mark ui.Color) {
	radius := tok.Radius.Control
	maxWidth := o.MaxTabWidth
	if maxWidth <= 0 {
		maxWidth = 260
	}
	disabled := tab.IsDisabled()
	if reorderable && !disabled {
		tab.Cursor(ui.CursorPointer)
	}
	gap, sidePad, closePad, underlineInset := resolveTabSpacing(o, closable, showLabel, compress, tabW)
	if compress {
		maxWidth = tabW
		tab.Width(tabW)
		if !showLabel {
			tab.Justify(ui.Center)
		}
	}
	tab.Gap(gap).MinWidth(0).MaxWidth(maxWidth).Shrink(0).
		FontSize(tabFontSize(tok, o.Compact)).FontWeight(500).TextColor(tok.Text.Muted).DimDisabled(false)
	tok.ConfigureFocusRing(tab, false)

	applyTabSurface(tab, o, tok, on, hovered, pressed, disabled)
	if disabled {
		mark = tok.Disabled.Icon
	}

	if closable && c.Direction() == ui.RightToLeft {
		tab.Padding(0, sidePad, 0, closePad)
	} else if closable {
		tab.Padding(0, closePad, 0, sidePad)
	} else {
		tab.Padding(0, sidePad, 0, sidePad)
	}

	applyTabVariantChrome(tab, o, tok, mark, on, hovered, pressed, disabled, radius, underlineInset)
}

func applyTabSurface(tab ui.Element, o Options, tok theme.Tokens, on, hovered, pressed, disabled bool) {
	if !on {
		if hovered || pressed {
			tab.TextColor(tok.Text.Primary)
		}
		if o.Variant == Plucked {
			tab.Background(ui.Transparent).BorderWidth(0)
		} else {
			tok.ApplyInteractive(tab, false, hovered, pressed).BorderWidth(0)
		}
	} else {
		ink := tok.Selection.Text
		if o.Accent.A != 0 {
			ink = o.Accent
		}
		tab.TextColor(ink).FontWeight(600)
		switch {
		case o.Variant == Plucked:
			tab.Background(ui.Transparent).BorderWidth(0)
		case o.Variant == Line && tok.Mode == theme.AppearanceBlack:
			switch {
			case pressed:
				tab.Background(tok.Surface.Pressed)
			case hovered:
				tab.Background(tok.Surface.Hover)
			default:
				tab.Background(ui.Transparent)
			}
		case pressed:
			tab.Background(tok.Selection.SurfacePressed)
		case hovered:
			tab.Background(tok.Selection.SurfaceHover)
		case tok.Mode == theme.AppearanceBlack:
			tab.Background(tok.Selection.Surface)
		case o.Variant != Line:
			tab.Background(tok.Surface.Raised)
		}
	}
	if disabled {
		tab.TextColor(tok.Disabled.Text)
	}
}

func applyTabVariantChrome(tab ui.Element, o Options, tok theme.Tokens, mark ui.Color, on, hovered, pressed, disabled bool, radius, underlineInset float32) {
	h := tabRowHeight(o)
	switch o.Variant {
	case Deck:
		edge := ui.Transparent
		switch {
		case on:
			edge = selectedTabEdge(tok, o.Accent)
			tok.Shadow.Subtle.Apply(tab)
		case pressed:
			edge = tok.Action.GhostBorderPressed
		case hovered && (tok.Mode == theme.AppearanceBlack || tok.HighContrast):
			edge = tok.Action.GhostBorderHover
		}
		tab.Height(h).AlignItems(ui.Center).Radius(radius).Border(theme.BorderWidthBase, edge).FocusRingOffset(-tok.Focus.Width - 2)
		return
	case Plucked:
		// Reserve clear separation between the inset focus ring and the resting
		// string while keeping full pluck amplitude inside the scroll viewport.
		tab.Height(h).AlignItems(ui.Center).Radius(radius, radius, 0, 0).FocusRingOffset(-tok.Focus.Width - 1)
		return
	case Card:
		edge := tok.Border.Control
		if disabled {
			edge = tok.Disabled.Border
		} else if on {
			edge = selectedTabEdge(tok, o.Accent)
		}
		tab.Border(theme.BorderWidthBase, edge).BorderWidth(1, 1, 0, 1)
	}
	// The inset ring and bottom selection marker occupy separate pixels,
	// including when High Contrast widens the ring.
	tab.Height(h).AlignItems(ui.Center).Radius(radius, radius, 0, 0).FocusRingOffset(-tok.Focus.Width - 3)
	if on {
		// Keep the inset underline independent of the native focus ring.
		inset := underlineInset
		tab.DrawOver(func(p *ui.Painter, r ui.Rect) {
			p.Fill(ui.Rect{X: r.X + inset, Y: r.Y + r.H - 2,
				W: max(float32(0), r.W-2*inset), H: 2}, mark, 1)
		})
	}
}

func styleDraggedTab(c *ui.Context, tab ui.Element, o Options, tok theme.Tokens, mark ui.Color) {
	radius := tok.Radius.Control
	face, edge := tok.Surface.Raised, selectedTabEdge(tok, o.Accent)
	switch o.Variant {
	case Card:
		tab.Radius(radius, radius, 0, 0).Background(face).Border(1, mark).BorderWidth(1, 1, 2, 1)
	case Line, Plucked:
		tab.Radius(radius).Background(face).Border(1, edge).BorderWidth(1, 1, 2, 1)
	default:
		tab.Radius(radius).Background(face).Border(1, edge)
	}
	tok.Shadow.Card.Apply(tab)
}

func tabMark(tok theme.Tokens, accent ui.Color) ui.Color {
	if accent.A != 0 {
		return accent
	}
	return tok.Selection.Mark
}

func selectedTabEdge(tok theme.Tokens, accent ui.Color) ui.Color {
	if accent.A != 0 {
		return tok.ToneFromSeed(accent).Border
	}
	if tok.Mode == theme.AppearanceBlack || tok.HighContrast {
		return tok.Selection.Border
	}
	return tok.Border.Base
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

func renderTabLabel(c *ui.Context, local *tabsLocal, tab ui.Element, item Item, on, showLabel, compress, rtl bool, o Options, tok theme.Tokens, mark ui.Color) {
	if !showLabel {
		if item.Icon != nil {
			ic := ui.Icon(c, item.Icon).Size(theme.IconSmall, theme.IconSmall).Shrink(0).AccessHidden(true)
			if o.Variant == Deck && on && !item.Disabled && !o.Disabled {
				ic.TextColor(mark)
			}
		} else {
			ui.Box(c).MinWidth(theme.IconSmall).Center().Shrink(0).AccessHidden(true).Children(func() {
				ui.Text(c, firstVisibleRune(item.Label)).SingleLine().Shrink(0).AccessHidden(true)
			})
		}
		tip := tabTooltipText(item, true)
		if tip != "" {
			tab.Tooltip(tip)
			// The full name is already supplied by Label.
			tab.Description(item.Attention)
		}
		if item.Attention != "" {
			dotInk := mark
			if tab.IsDisabled() {
				dotInk = tok.Disabled.Icon
			}
			tab.DrawOver(func(p *ui.Painter, r ui.Rect) {
				if r.W < 12 || r.H < 12 {
					return
				}
				const dot = float32(4)
				x := r.X + r.W - dot - 3
				if rtl {
					x = r.X + 3
				}
				p.Fill(ui.Rect{X: x, Y: r.Y + 4, W: dot, H: dot}, dotInk, dot/2)
			})
		}
		return
	}
	if item.Icon != nil {
		ic := ui.Icon(c, item.Icon).Size(theme.IconSmall, theme.IconSmall).Shrink(0).AccessHidden(true)
		if o.Variant == Deck && on && !item.Disabled && !o.Disabled {
			ic.TextColor(mark)
		}
	}
	label := ui.Text(c, item.Label).MinWidth(0).SingleLine()
	if compress {
		label.Grow(1).Ellipsis("…")
	}
	clipped := false
	if item.Subtitle == "" && item.Attention == "" && tab.LayoutBounds().W > 0 {
		weight := 500
		if on && (o.Variant == Deck || !tab.IsDisabled()) {
			weight = 600
		}
		width, _ := c.MeasureText(0, ui.Span{Text: item.Label, Font: tok.Typography.UIFont, Size: tabFontSize(tok, o.Compact), Weight: weight})
		clipped = width > label.LayoutBounds().W+.5
	}
	if tip := tabTooltipText(item, clipped); tip != "" {
		tab.Tooltip(tip)
		// The full name is already supplied by Label.
		tab.Description(item.Attention)
	}
	if item.Attention != "" {
		ink := mark
		if tab.IsDisabled() {
			ink = tok.Disabled.Icon
		}
		ui.Text(c, "\u2022").TextColor(ink).Shrink(0).AccessHidden(true)
	}
}

func tabTooltipText(item Item, forceLabel bool) string {
	if !forceLabel && item.Subtitle == "" && item.Attention == "" {
		return ""
	}
	tip := item.Label
	if item.Subtitle != "" {
		tip += "\n" + item.Subtitle
	}
	if item.Attention != "" {
		tip += "\n" + item.Attention
	}
	return tip
}
