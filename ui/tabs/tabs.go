package tabs

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/tabscore"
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

var tabStripMetrics = tabscore.StripMetrics{
	SpaceHairline:   theme.SpaceHairline,
	SpaceMicro:      theme.SpaceMicro,
	SpaceInline:     theme.SpaceInline,
	SpaceTight:      theme.SpaceTight,
	SpaceControl:    theme.SpaceControl,
	BorderWidthBase: theme.BorderWidthBase,
}

type tabItemList []Item

// Len returns the number of tabs in the slice.
func (l tabItemList) Len() int { return len(l) }

// TabAt projects the i-th tab into UI-independent metadata.
func (l tabItemList) TabAt(i int) tabscore.TabMeta {
	it := &l[i]
	return tabscore.TabMeta{
		ID:       it.ID,
		Label:    it.Label,
		Subtitle: it.Subtitle,
		Disabled: it.Disabled,
		Closable: it.Closable,
		HasIcon:  it.Icon != nil,
	}
}

func toCoreVariant(v Variant) tabscore.Variant {
	switch v {
	case Card:
		return tabscore.VariantCard
	case Deck:
		return tabscore.VariantDeck
	case Plucked:
		return tabscore.VariantPlucked
	default:
		return tabscore.VariantLine
	}
}

func toStripOptions(o Options) tabscore.StripOptions {
	overflow := tabscore.OverflowScroll
	if o.Overflow == TabOverflowCompress {
		overflow = tabscore.OverflowCompress
	}
	return tabscore.StripOptions{
		Variant:     toCoreVariant(o.Variant),
		Overflow:    overflow,
		Compact:     o.Compact,
		MaxTabWidth: o.MaxTabWidth,
		StripInset:  o.StripInset,
	}
}

type tabsLocal struct {
	add          *ui.Handle
	activePanel  *ui.Handle
	selected     *ui.Handle
	revealTarget *ui.Handle
	list         *ui.Handle
	strip        ui.ScrollState
	stripState   tabscore.StripState
	overflow     tabscore.OverflowState
	drag         tabDragHost
	plucked      tabsPluckedHost
	search       tabSearchHost
}

// Close releases retained drag, plucked, and search scratch buffers when MyGo
// retires this tab strip instance.
func (l *tabsLocal) Close() error {
	l.drag.core.ResetAll()
	l.plucked.core.Reset()
	l.search.core.Reset()
	return nil
}

// tabActionEnv is allocated at most once per frame when close or keyboard
// reorder callbacks are wired, so per-tab closures capture only an immutable
// string tab ID and re-validate live items on dispatch.
type tabActionEnv struct {
	local     *tabsLocal
	items     []Item
	disabled  bool
	focusedID string
	onClose   func(string)
	onReorder func(string, int)
}

func (e *tabActionEnv) closeByID(id string) {
	if !tabscore.CanCloseTab(tabItemList(e.items), id, e.disabled, e.onClose != nil) {
		return
	}
	e.local.stripState.RecordCloseFocus(id, e.focusedID == id)
	e.onClose(id)
}

func (e *tabActionEnv) reorderByID(id string, delta int) {
	to, ok := tabscore.ResolveKeyboardReorder(tabItemList(e.items), id, delta, e.disabled, e.onReorder != nil)
	if !ok {
		return
	}
	e.local.stripState.MarkRevealForID(id, false)
	e.onReorder(id, to)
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
			list:         handlepool.Local(c, root, "list-handle"),
			search: tabSearchHost{
				core:    tabscore.NewSearchState(),
				trigger: handlepool.Local(c, root, "search-trigger-handle"),
				input:   handlepool.Local(c, root, "search-input-handle"),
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
	hadListFocus := local.list.FocusWithin(c)
	hadPanelFocus := local.activePanel.FocusWithin(c)
	rtl := c.Direction() == ui.RightToLeft
	reduced := motion.Reduced(c, o.ReduceMotion)
	itemList := tabItemList(items)
	tabscore.ResolvePostCommitDrag(&local.drag.core, itemList, rtl, reduced)

	index, selected, previousIndex := tabscore.ResolveInitialSelection(&local.stripState, itemList, *selectedID)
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
	stripOpts := toStripOptions(o)

	compress := o.Overflow == TabOverflowCompress
	if len(items) == 0 {
		local.overflow.ListWidth = 0
		local.strip.X = 0
		if compress {
			local.drag.core.ResetAll()
		}
	}

	root.Children(func() {
		stripRow, listEl, searchTriggerEl, dragFrom, listFocused := buildTabStrip(
			c, local, selectedID, &index, &selected, elements, shells, items,
			o, stripOpts, tok, mark, divColor, compress, canReorder, rtl, reduced,
		)
		retainedListFocus = listFocused

		var suppressedID string
		index, suppressedID = tabscore.ApplyDragSelectionSuppression(&local.drag.core, itemList, index, indexBeforeInput)
		clicked := o.OnSelect != nil && !o.Disabled && index == indexBeforeInput &&
			index >= 0 && index < len(items) && !items[index].Disabled && elements[index].Clicked()
		var finalID string
		var fireOnSelect bool
		selected, finalID, fireOnSelect = tabscore.FinalizeSelection(&local.stripState, itemList, index, indexBeforeInput, suppressedID, clicked, o.Disabled)
		*selectedID = finalID
		if fireOnSelect && o.OnSelect != nil {
			o.OnSelect(finalID)
			c.Invalidate()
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
	stripOpts tabscore.StripOptions,
	tok theme.Tokens,
	mark, divColor ui.Color,
	compress, canReorder, rtl, reduced bool,
) (stripRow, listEl, searchTriggerEl ui.Element, dragFrom int, retainedListFocus bool) {
	c.Key("strip")
	stripRow = styleTabStrip(c, o, stripOpts, tok)
	dragFrom = -1
	hasLeading := o.Search != nil
	hasAdd := o.OnAdd != nil
	hasTrailing := o.Trailing != nil
	showNavigation := false
	if !compress && o.Variant != Deck && len(items) > 0 {
		showNavigation = local.overflow.NeedsNavigation(stripOpts, tabStripMetrics, hasAdd)
	}
	hasScroll := !compress || len(items) > 0
	var availViewportW, availTabW float32
	var compressMeasured bool
	var tabW float32
	if compress {
		availViewportW, availTabW, compressMeasured = local.overflow.CompressBudget(stripOpts, tabStripMetrics, hasLeading, hasAdd, hasTrailing)
		tabW = tabscore.CompressTabWidth(availTabW, len(items), stripOpts, tabStripMetrics, compressMeasured)
	}
	var scrollEl, addEl, trailingEl ui.Element
	rowH := tabscore.RowHeight(stripOpts)
	wrapPluckedSlot := func(key string, fn func()) {
		if o.Variant != Plucked {
			fn()
			return
		}
		ui.Row(c.Key(key)).Height(rowH).Shrink(0).AlignItems(ui.Center).Children(fn)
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
					list.AlignItems(ui.Start).Padding(0, 0, tabscore.PluckedSwingRoom(o.Compact), 0)
				}
				list.Bind(local.list)
				listEl = list
				list.Children(func() {
					tabStripOpts := stripOpts
					tabStripOpts.MaxTabWidth = local.overflow.CappedScrollMaxTabWidth(stripOpts, tabStripMetrics, len(items), hasAdd)
					var actionEnv *tabActionEnv
					if (o.OnClose != nil || canReorder) && !o.Disabled {
						actionEnv = &tabActionEnv{
							local:     local,
							items:     items,
							disabled:  o.Disabled,
							onClose:   o.OnClose,
							onReorder: o.OnReorder,
						}
					}
					for i, item := range items {
						on := *selected >= 0 && *index == i
						tab, shell, focused := renderTabItem(c, tabs, actionEnv, i, item, on, compress, tabW, canReorder && !item.Disabled, rtl, o, tabStripOpts, tok, mark)
						elements[i] = tab
						shells[i] = shell
						retainedListFocus = retainedListFocus || (focused && !tab.IsDisabled())
					}

					var dragTo int
					dragFrom, dragTo = stepTabDrag(c, local, list, scrollView, elements, shells, items, *selectedID, o, canReorder, rtl, reduced)
					if o.Variant == Deck {
						paintDeckDividers(elements, shells, len(items), *selected, *index, dragFrom, dragTo, rtl, divColor)
					}
				})
				// Flush composite tab input so drag suppression can inspect index cleanly.
				_ = list.Changed()
			})
			if o.Variant == Deck {
				baseRadius := theme.OuterRadius(tok.Radius.Control, 2)
				leftRadius, rightRadius := tabscore.DeckOverflowRadii(baseRadius, o.Compact, hasLeading, hasAdd, hasTrailing, rtl)
				drawTabOverflow(scrollView, listEl, tok.Surface.Inset, true, leftRadius, rightRadius)
			} else {
				seamH := float32(0)
				if o.Variant == Plucked {
					seamH = rowH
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
							if line, ok := tabscore.DeckAddDividerRect(toCoreRect(r), theme.SpaceMicro, divH, rtl); ok {
								p.Fill(fromCoreRect(line), divColor, .5)
							}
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
				trailingEl.Height(rowH)
			}
			trailingEl.Children(func() {
				o.Trailing()
			})
		}
	})
	leadingMargin := tabscore.LeadingMarginH(o.Compact)
	addMargin := tabscore.AddMarginH(stripOpts.Variant)
	drawPluckedSeam := o.Variant == Plucked
	pluckedSeamY := rowH
	pluckedSeamCol := pluckedSeamColor(o, tok)
	services := c.Services()
	stripRow.Draw(func(p *ui.Painter, r ui.Rect) {
		if drawPluckedSeam && r.W > 0 && r.H > pluckedSeamY {
			p.Fill(ui.Rect{X: r.X, Y: r.Y + pluckedSeamY, W: r.W, H: theme.BorderWidthBase}, pluckedSeamCol, 0)
		}
		if !stripRow.Valid() {
			return
		}
		m := tabscore.OverflowState{Width: r.W}
		if hasScroll {
			if scrollEl.Valid() {
				m.ViewportWidth = scrollEl.LayoutBounds().W
			}
			if listEl.Valid() {
				m.ListWidth = listEl.LayoutBounds().W
			}
		}
		if hasLeading && searchTriggerEl.Valid() {
			if lw := searchTriggerEl.LayoutBounds().W; lw > 0 {
				m.LeadingWidth = lw + leadingMargin
			}
		}
		if hasAdd && addEl.Valid() {
			if aw := addEl.LayoutBounds().W; aw > 0 {
				m.AddWidth = aw + addMargin
			}
		}
		if hasTrailing && trailingEl.Valid() {
			if tw := trailingEl.LayoutBounds().W; tw > 0 {
				m.TrailingWidth = tw
			}
		}
		changed, vpChanged := local.overflow.UpdateMeasurements(m)
		if !changed {
			return
		}
		if vpChanged {
			local.stripState.Reveal = true
		}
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
	itemList := tabItemList(items)
	hasRevealTarget := false
	if idx, ok := tabscore.ResolveRevealTarget(&local.stripState, itemList); ok {
		elements[idx].Bind(local.revealTarget)
		hasRevealTarget = true
	}

	var viewport, targetBounds tabscore.Rect
	if local.stripState.WillMeasureReveal(selected, *selectedID, previousIndex, hasRevealTarget) {
		viewport = toCoreRect(local.strip.Bounds(c))
		if hasRevealTarget {
			targetBounds = toCoreRect(local.revealTarget.Bounds(c))
		} else {
			targetBounds = toCoreRect(local.selected.Bounds(c))
		}
	}

	res := tabscore.ReconcileRevealAndFocus(&local.stripState, itemList, tabscore.ReconcileInput{
		Selected:              selected,
		SelectedID:            *selectedID,
		PreviousIndex:         previousIndex,
		HasRevealTarget:       hasRevealTarget,
		Viewport:              viewport,
		TargetBounds:          targetBounds,
		SearchFocusSelectedID: local.search.core.TakeFocusSelectedID(),
		StripDisabled:         o.Disabled,
		WindowHidden:          windowHidden,
		HasAdd:                o.OnAdd != nil,
		HadListFocus:          hadListFocus,
		RetainedListFocus:     retainedListFocus,
		HadPanelFocus:         hadPanelFocus,
		RTL:                   rtl,
	})
	if res.ScrollDelta != 0 {
		local.strip.X += res.ScrollDelta
	}
	if res.ScheduleFrame {
		c.After(0)
	}
	switch res.FocusTarget {
	case tabscore.FocusSelectedTab:
		local.selected.Focus(c)
	case tabscore.FocusAddButton:
		local.add.Focus(c)
	}
}

func pluckedOverflowSeamColor(o Options, tok theme.Tokens) ui.Color {
	if o.Variant == Plucked {
		return pluckedSeamColor(o, tok)
	}
	return tok.Border.Subtle
}

func styleTabStrip(c *ui.Context, o Options, stripOpts tabscore.StripOptions, tok theme.Tokens) ui.Element {
	align := ui.Center
	if o.Variant == Plucked {
		align = ui.Start
	}
	minH := tabscore.StripMinHeight(stripOpts)
	row := ui.Row(c).FillWidth().MinWidth(0).Shrink(0).MinHeight(minH).AlignItems(align).Gap(theme.SpaceMicro)
	if o.Variant == Plucked {
		if o.Compact {
			return row.Height(minH).Shrink(0).Padding(0, theme.SpaceTight)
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

func paintDeckDividers(elements, shells []ui.Element, itemCount, selected, index, dragFrom, dragTo int, rtl bool, divColor ui.Color) {
	for k := 0; k+1 < itemCount; k++ {
		leftIdx, rightIdx, ok := tabscore.DeckDividerPair(k, itemCount, dragFrom, dragTo)
		if !ok {
			continue
		}
		left, right := elements[leftIdx], elements[rightIdx]
		leftShell, rightShell := shells[leftIdx], shells[rightIdx]
		if !tabscore.ShouldDrawDeckDivider(leftIdx, rightIdx, selected, index, left.IsDisabled(), leftShell.Hovered(), right.IsDisabled(), rightShell.Hovered()) {
			continue
		}
		leftShell.Draw(func(p *ui.Painter, r ui.Rect) {
			if line, ok := tabscore.DeckTabDividerRect(toCoreRect(r), theme.SpaceMicro, rtl); ok {
				p.Fill(fromCoreRect(line), divColor, .5)
			}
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
	actionEnv *tabActionEnv,
	i int,
	item Item,
	on, compress bool,
	tabW float32,
	reorderable, rtl bool,
	o Options,
	stripOpts tabscore.StripOptions,
	tok theme.Tokens,
	mark ui.Color,
) (tab, shell ui.Element, focused bool) {
	layout := tabscore.ResolveTabLayout(stripOpts, tabStripMetrics, item.Closable, on, tabW)
	closeLabel := ""
	if item.Closable {
		closeLabel = i18n.Text(c, "tabsClose", map[string]any{"label": item.Label})
	}
	controlSize := toButtonSize(layout.CloseSize)
	id := item.ID
	var closeFn func()
	if item.Closable && actionEnv != nil && o.OnClose != nil && !item.Disabled && !o.Disabled {
		closeFn = func() { actionEnv.closeByID(id) }
	}

	buildTab := func(hoverEl ui.Element) ui.Element {
		t := tabs.Tab(i).Label(item.Label).Description(item.Attention).Disabled(item.Disabled)
		focused = t.Focused()
		if focused && actionEnv != nil {
			actionEnv.focusedID = id
		}
		hovered := !t.IsDisabled() && (t.Hovered() || (hoverEl.Valid() && hoverEl.Hovered()))
		pressed := !t.IsDisabled() && t.Pressed()
		styleTab(c, t, on, hovered, pressed, layout, compress, tabW, reorderable, o, stripOpts, tok, mark)
		t.Checked(on)
		if reorderable {
			t.KeyShortcuts(ui.Alt|ui.Shift, ui.KeyLeft).KeyShortcuts(ui.Alt|ui.Shift, ui.KeyRight)
		}
		t.Children(func() {
			renderTabLabel(c, t, item, on, layout.ShowLabel, compress, rtl, o, tok, mark)
			if layout.ShowClose {
				// Reserve exact space for the sibling close button so labels
				// ellipsize before the × without colliding.
				ui.Box(c).Size(controlSize.Height(), 1).Shrink(0).AccessHidden(true)
			}
			if closeFn != nil {
				c.OnShortcut(0, ui.KeyDelete, closeFn)
			}
			if reorderable && actionEnv != nil {
				leftStep, rightStep := tabscore.KeyboardReorderSteps(rtl)
				c.OnShortcut(ui.Alt|ui.Shift, ui.KeyLeft, func() { actionEnv.reorderByID(id, leftStep) })
				c.OnShortcut(ui.Alt|ui.Shift, ui.KeyRight, func() { actionEnv.reorderByID(id, rightStep) })
			}
		})
		return t
	}

	if !layout.ShowClose {
		c.Key(item.ID)
		tab = buildTab(ui.Element{})
		return tab, tab, focused
	}

	c.Key(item.ID)
	shell = ui.Box(c).Shrink(0)
	shell.Children(func() {
		c.Key("tab")
		tab = buildTab(shell)
		closeSize := controlSize.Height()
		tabH := tabscore.RowHeight(stripOpts)
		topOffset := max(float32(0), (tabH-closeSize)/2)
		c.Key("close")
		closeBtn := button.IconButton(c, closeLabel, icons.X(), button.Style{
			Variant:      button.Quiet,
			Size:         controlSize,
			Disabled:     o.OnClose == nil || item.Disabled || o.Disabled,
			ReduceMotion: true,
		}).Absolute().Top(topOffset).TabStop(false).KeepFocus()
		if closeFn != nil {
			closeBtn.OnClick(closeFn)
		}
		if rtl {
			closeBtn.Left(layout.ClosePad)
		} else {
			closeBtn.Right(layout.ClosePad)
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

func styleTab(c *ui.Context, tab ui.Element, on, hovered, pressed bool, layout tabscore.TabItemLayout, compress bool, tabW float32, reorderable bool, o Options, stripOpts tabscore.StripOptions, tok theme.Tokens, mark ui.Color) {
	radius := tok.Radius.Control
	disabled := tab.IsDisabled()
	if reorderable && !disabled {
		tab.Cursor(ui.CursorPointer)
	}
	if compress {
		tab.Width(tabW)
		if !layout.ShowLabel {
			tab.Justify(ui.Center)
		}
	}
	tab.Gap(layout.Gap).MinWidth(0).MaxWidth(layout.MaxWidth).Shrink(0).
		FontSize(tabFontSize(tok, o.Compact)).FontWeight(500).TextColor(tok.Text.Muted).DimDisabled(false)
	tok.ConfigureFocusRing(tab, false)

	applyTabSurface(tab, o, tok, on, hovered, pressed, disabled)
	if disabled {
		mark = tok.Disabled.Icon
	}

	if layout.ShowClose && c.Direction() == ui.RightToLeft {
		tab.Padding(0, layout.SidePad, 0, layout.ClosePad)
	} else if layout.ShowClose {
		tab.Padding(0, layout.ClosePad, 0, layout.SidePad)
	} else {
		tab.Padding(0, layout.SidePad, 0, layout.SidePad)
	}

	applyTabVariantChrome(tab, o, stripOpts, tok, mark, on, hovered, pressed, disabled, radius, layout.UnderlineInset)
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
		case o.Variant == Line && tok.Traits.FlatRestingSurfaces:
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
		case tok.Traits.FlatRestingSurfaces:
			tab.Background(tok.Selection.Surface)
		case o.Variant != Line:
			tab.Background(tok.Surface.Raised)
		}
	}
	if disabled {
		tab.TextColor(tok.Disabled.Text)
	}
}

func applyTabVariantChrome(tab ui.Element, o Options, stripOpts tabscore.StripOptions, tok theme.Tokens, mark ui.Color, on, hovered, pressed, disabled bool, radius, underlineInset float32) {
	h := tabscore.RowHeight(stripOpts)
	switch o.Variant {
	case Deck:
		edge := ui.Transparent
		switch {
		case on:
			edge = selectedTabEdge(tok, o.Accent)
			tok.Shadow.Subtle.Apply(tab)
		case pressed:
			edge = tok.Action.GhostBorderPressed
		case hovered && tok.Traits.StrongBorders:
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

func styleDraggedTab(tab ui.Element, o Options, tok theme.Tokens, mark ui.Color) {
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
	if tok.Traits.StrongBorders {
		return tok.Selection.Border
	}
	return tok.Border.Base
}

func renderTabLabel(c *ui.Context, tab ui.Element, item Item, on, showLabel, compress, rtl bool, o Options, tok theme.Tokens, mark ui.Color) {
	if !showLabel {
		if item.Icon != nil {
			ic := ui.Icon(c, item.Icon).Size(theme.IconSmall, theme.IconSmall).Shrink(0).AccessHidden(true)
			if o.Variant == Deck && on && !item.Disabled && !o.Disabled {
				ic.TextColor(mark)
			}
		} else {
			ui.Box(c).MinWidth(theme.IconSmall).Center().Shrink(0).AccessHidden(true).Children(func() {
				ui.Text(c, tabscore.FirstVisibleRune(item.Label)).SingleLine().Shrink(0).AccessHidden(true)
			})
		}
		if tip := tabscore.TooltipText(item.Label, item.Subtitle, item.Attention, true); tip != "" {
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
				if dot, ok := tabscore.AttentionDotRect(toCoreRect(r), rtl); ok {
					p.Fill(fromCoreRect(dot), dotInk, dot.W/2)
				}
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
	if tip := tabscore.TooltipText(item.Label, item.Subtitle, item.Attention, clipped); tip != "" {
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
