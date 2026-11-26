package tag

import (
	"fmt"
	"slices"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	animatedTagHeight    float32 = theme.ControlHeightSmall
	animatedTagRadius    float32 = theme.RadiusControl
	animatedTagPadX      float32 = 10
	animatedTagIconPad   float32 = 8
	animatedTagRemovePad float32 = 6
	animatedTagGap       float32 = 6
	animatedTagBadgeSize float32 = 16
	animatedTagGlyphSize float32 = 13
	animatedTagMicroIcon float32 = 11
	animatedTagTrayMinH  float32 = 52
	animatedTagTrayPad   float32 = 10
	animatedTagBlurSigma float32 = 4.5
)

var (
	animatedTagReflowSpring = ui.Animation{Spring: ui.SpringOptions{Duration: theme.DurationSpring, Bounce: 0.14}}
	animatedTagTraySpring   = ui.Animation{Spring: ui.SpringOptions{Duration: theme.DurationSpring, Bounce: 0.08}}
	animatedTagExitEase     = ui.CubicBezier(.22, 1, .36, 1)
	animatedTagInstant      = ui.ElementTransition{Duration: -1, ExitDuration: -1}
)

// AnimatedItem describes one transferable tag with a stable host-owned ID.
// Items with empty or duplicate IDs are ignored after their first occurrence.
type AnimatedItem struct {
	ID       string
	Label    string
	Icon     *ui.SVG
	Tone     Tone
	Color    ui.Color
	Disabled bool
}

// AnimatedTagsOptions configures dual-zone transferable tags with soft-focus
// entrance/exit motion and continuous multi-line flex-wrap sibling reflow.
// The host owns both the catalog items and the selected ID slice. When OnChange
// is provided, it receives an independent snapshot of selected IDs after each
// user-initiated transfer or clear.
type AnimatedTagsOptions struct {
	// SelectedTitle overrides the Selected zone heading.
	SelectedTitle string
	// AvailableTitle overrides the Available zone heading.
	AvailableTitle string
	// SelectedEmpty overrides the placeholder shown when Selected is empty.
	SelectedEmpty string
	// AvailableEmpty overrides the placeholder shown when Available is empty.
	AvailableEmpty string
	// ClearLabel overrides the optional Clear action button text.
	ClearLabel string
	// ShowClear displays an optional Clear button in the Selected header when
	// one or more tags are selected.
	ShowClear bool
	// OnClear runs when the Clear button is activated. When nil, Clear removes
	// all unlocked selected items from *selected and notifies OnChange.
	OnClear func()
	// OnChange receives a cloned snapshot of selected IDs after a transfer or clear.
	OnChange func([]string)
	// Tone selects the default semantic tone for selected tags when an item
	// leaves Tone and Color unset. TagNeutral uses the active selection role.
	Tone Tone
	// Variant selects the surface treatment for selected tags (default TagSubtle).
	Variant Variant
	// Disabled prevents all transfers and clearing.
	Disabled bool
	// ReduceMotion snaps transfers and sibling layout immediately, converging
	// with the system ReduceMotion preference.
	ReduceMotion bool
}

type animatedZone uint8

const (
	zoneNone animatedZone = iota
	zoneSelected
	zoneAvailable
)

type pendingTagFocus struct {
	zone animatedZone
	id   string
}

type animatedTagsStateKey struct{}

type animatedTagsState struct {
	pool         *handlepool.Pool
	selected     map[string]*ui.Handle
	available    map[string]*ui.Handle
	clearHandle  ui.Handle
	pendingFocus pendingTagFocus
}

// Close returns all leased handles to the owning window pool.
func (st *animatedTagsState) Close() error {
	if st.pool != nil {
		for _, h := range st.selected {
			st.pool.Put(*h)
		}
		for _, h := range st.available {
			st.pool.Put(*h)
		}
		st.pool.Put(st.clearHandle)
	}
	clear(st.selected)
	clear(st.available)
	st.clearHandle = ui.Handle{}
	st.pendingFocus = pendingTagFocus{}
	return nil
}

func (st *animatedTagsState) pruneHandles(pool *handlepool.Pool, selItems, availItems []AnimatedItem) {
	if st.selected == nil {
		st.selected = make(map[string]*ui.Handle)
	}
	if st.available == nil {
		st.available = make(map[string]*ui.Handle)
	}
	selActive := make(map[string]struct{}, len(selItems))
	for _, it := range selItems {
		selActive[it.ID] = struct{}{}
	}
	for id, h := range st.selected {
		if _, ok := selActive[id]; !ok {
			pool.Put(*h)
			delete(st.selected, id)
		}
	}
	availActive := make(map[string]struct{}, len(availItems))
	for _, it := range availItems {
		availActive[it.ID] = struct{}{}
	}
	for id, h := range st.available {
		if _, ok := availActive[id]; !ok {
			pool.Put(*h)
			delete(st.available, id)
		}
	}
}

func (st *animatedTagsState) handleFor(pool *handlepool.Pool, zone animatedZone, id string) *ui.Handle {
	target := st.available
	if zone == zoneSelected {
		target = st.selected
	}
	if h, ok := target[id]; ok {
		return h
	}
	h := pool.Take()
	target[id] = &h
	return target[id]
}

// AnimatedTags renders dual Selected and Available zones where clicking any
// tag transfers it smoothly between zones with soft-focus blur/opacity/offset
// transitions and continuous sibling reflow across multi-line flex wrap.
// Keep selected as a host-owned slice of item IDs; a nil pointer renders
// disabled safely. Set c.Key before construction when rendering multiple instances.
func AnimatedTags(c *ui.Context, selected *[]string, items []AnimatedItem, o AnimatedTagsOptions) ui.Element {
	tok := theme.TokensFor(c.Theme())
	disabled := o.Disabled || selected == nil
	root := ui.Column(c).FillWidth().MinWidth(0).Gap(theme.SpaceGroup).Disabled(disabled).DimDisabled(false)
	disabled = root.IsDisabled()
	if selected == nil {
		empty := []string(nil)
		selected = &empty
	}

	// Partition catalog items with stable ID deduplication while preserving
	// host selection order in Selected and catalog order in Available.
	byID := make(map[string]AnimatedItem, len(items))
	catalog := make([]AnimatedItem, 0, len(items))
	for _, it := range items {
		if it.ID == "" {
			continue
		}
		if _, dup := byID[it.ID]; dup {
			continue
		}
		byID[it.ID] = it
		catalog = append(catalog, it)
	}

	selectedSet := make(map[string]struct{}, len(*selected))
	selectedItems := make([]AnimatedItem, 0, len(*selected))
	for _, id := range *selected {
		if _, seen := selectedSet[id]; seen {
			continue
		}
		if it, ok := byID[id]; ok {
			selectedSet[id] = struct{}{}
			selectedItems = append(selectedItems, it)
		}
	}
	availableItems := make([]AnimatedItem, 0, len(catalog)-len(selectedItems))
	for _, it := range catalog {
		if _, ok := selectedSet[it.ID]; !ok {
			availableItems = append(availableItems, it)
		}
	}

	st := ui.Local(root, animatedTagsStateKey{}, func() animatedTagsState {
		return animatedTagsState{
			selected:  make(map[string]*ui.Handle),
			available: make(map[string]*ui.Handle),
		}
	})
	pool := handlepool.For(c)
	st.pool = pool
	st.pruneHandles(pool, selectedItems, availableItems)
	pool = handlepool.For(c)
	if st.clearHandle == (ui.Handle{}) {
		st.clearHandle = pool.Take()
	}

	reduced := o.ReduceMotion || c.Preferences().ReduceMotion || disabled || c.WindowHidden()

	selTitle := o.SelectedTitle
	if selTitle == "" {
		selTitle = i18n.Text(c, "animatedTagsSelected", nil)
	}
	availTitle := o.AvailableTitle
	if availTitle == "" {
		availTitle = i18n.Text(c, "animatedTagsAvailable", nil)
	}
	selEmpty := o.SelectedEmpty
	if selEmpty == "" {
		selEmpty = i18n.Text(c, "animatedTagsSelectedEmpty", nil)
	}
	availEmpty := o.AvailableEmpty
	if availEmpty == "" {
		availEmpty = i18n.Text(c, "animatedTagsAvailableEmpty", nil)
	}
	clearLabel := o.ClearLabel
	if clearLabel == "" {
		clearLabel = i18n.Text(c, "animatedTagsClear", nil)
	}

	// Build directional soft-focus + continuous sibling reflow transitions.
	trayTrans := animatedTagInstant
	availZoneTrans := animatedTagInstant
	emptyTrans := animatedTagInstant
	clearTrans := animatedTagInstant
	selectedItemTrans := animatedTagInstant
	availableItemTrans := animatedTagInstant
	if !reduced {
		trayTrans = ui.ElementTransition{
			Height:    true,
			Colors:    true,
			Animation: &animatedTagTraySpring,
		}
		availZoneTrans = ui.ElementTransition{
			Position:  true,
			Animation: &animatedTagTraySpring,
		}
		emptyTrans = ui.ElementTransition{
			Duration:     theme.DurationNormal,
			Ease:         animatedTagExitEase,
			ExitDuration: theme.DurationFast,
			ExitEase:     animatedTagExitEase,
			Enter:        &ui.Motion{Opacity: 0, Blur: 3},
			Exit:         &ui.Motion{Opacity: 0, Blur: 3},
		}
		clearTrans = ui.ElementTransition{
			Colors:       true,
			Duration:     theme.DurationNormal,
			Ease:         animatedTagExitEase,
			ExitDuration: theme.DurationFast,
			ExitEase:     animatedTagExitEase,
			Enter:        &ui.Motion{Opacity: 0, Scale: 0.92, Blur: 2.5},
			Exit:         &ui.Motion{Opacity: 0, Scale: 0.92, Blur: 2.5},
		}
		selectedItemTrans = ui.ElementTransition{
			Position:     true,
			Colors:       true,
			Animation:    &animatedTagReflowSpring,
			ExitDuration: theme.DurationNormal,
			ExitEase:     animatedTagExitEase,
			Enter:        &ui.Motion{Y: 8, Scale: 0.90, Opacity: 0, Blur: animatedTagBlurSigma},
			Exit:         &ui.Motion{Y: 6, Scale: 0.90, Opacity: 0, Blur: animatedTagBlurSigma},
		}
		availableItemTrans = ui.ElementTransition{
			Position:     true,
			Colors:       true,
			Animation:    &animatedTagReflowSpring,
			ExitDuration: theme.DurationNormal,
			ExitEase:     animatedTagExitEase,
			Enter:        &ui.Motion{Y: -8, Scale: 0.90, Opacity: 0, Blur: animatedTagBlurSigma},
			Exit:         &ui.Motion{Y: -6, Scale: 0.90, Opacity: 0, Blur: animatedTagBlurSigma},
		}
	}

	hasRemovableSelected := false
	for _, it := range selectedItems {
		if !it.Disabled {
			hasRemovableSelected = true
			break
		}
	}

	root.Children(func() {
		// Selected zone (visual hero with recessed active tray).
		c.Key("animated-tags-selected-zone")
		ui.Column(c).FillWidth().MinWidth(0).Gap(theme.SpaceTight).Children(func() {
			c.Key("selected-header")
			ui.Row(c).FillWidth().MinWidth(0).MinHeight(22).AlignItems(ui.Center).Gap(theme.SpaceTight).Children(func() {
				ui.Text(c, selTitle).FontSize(theme.FontCaption).FontWeight(600).
					TextColor(tok.Text.Secondary).SingleLine()
				c.Key("selected-count")
				animatedCountBadge(c, tok, len(selectedItems), len(selectedItems) > 0, disabled, reduced)
				ui.Box(c).Grow(1)
				if o.ShowClear && len(selectedItems) > 0 {
					c.Key("animated-tags-clear")
					clearDisabled := disabled || (o.OnClear == nil && !hasRemovableSelected)
					btn := ui.ButtonBase(c).Bind(&st.clearHandle).
						Height(22).Padding(0, 8).Gap(4).AlignItems(ui.Center).
						Radius(theme.RadiusSmall).Label(clearLabel).
						Disabled(clearDisabled).DimDisabled(false).
						Transition(clearTrans)
					tok.ConfigureFocusRing(btn, false)
					btnBg, btnFg := ui.Transparent, tok.Text.Secondary
					switch {
					case btn.IsDisabled():
						btnFg = tok.Disabled.Text
					case btn.Pressed():
						btnBg, btnFg = tok.Surface.Pressed, tok.Text.Primary
						btn.Cursor(ui.CursorPointer)
					case btn.Hovered():
						btnBg, btnFg = tok.Surface.Hover, tok.Text.Primary
						btn.Cursor(ui.CursorPointer)
					default:
						btn.Cursor(ui.CursorPointer)
					}
					btn.Background(btnBg)
					tagPressMotion(c, btn, reduced)
					btn.Children(func() {
						ui.Icon(c, icons.RotateCcw()).Size(animatedTagMicroIcon, animatedTagMicroIcon).
							TextColor(btnFg).Shrink(0).AccessHidden(true)
						ui.Text(c, clearLabel).FontSize(theme.FontCaption).FontWeight(500).
							TextColor(btnFg).SingleLine().AccessHidden(true)
					})
					btn.OnClick(func() {
						if disabled {
							return
						}
						if o.OnClear != nil {
							o.OnClear()
							return
						}
						next := make([]string, 0, len(*selected))
						changed := false
						for _, id := range *selected {
							if it, ok := byID[id]; ok && it.Disabled {
								next = append(next, id)
							} else {
								changed = true
							}
						}
						if !changed {
							return
						}
						*selected = next
						if firstID := firstEnabledCatalogID(catalog, next); firstID != "" {
							st.pendingFocus = pendingTagFocus{zone: zoneAvailable, id: firstID}
						}
						if o.OnChange != nil {
							o.OnChange(slices.Clone(*selected))
						}
					})
				}
			})

			trayBg, trayEdge := tok.Surface.Inset, tok.Border.Subtle
			if tok.Mode == theme.AppearanceBlack {
				trayBg, trayEdge = tok.Surface.Canvas, tok.Border.Base
			}
			if disabled {
				trayEdge = tok.Disabled.Border
			}
			c.Key("selected-tray")
			ui.Column(c).FillWidth().MinWidth(0).MinHeight(animatedTagTrayMinH).
				Padding(animatedTagTrayPad, animatedTagTrayPad).
				Radius(theme.RadiusPanel).
				Background(trayBg).Border(theme.BorderWidthBase, trayEdge).
				Transition(trayTrans).
				Children(func() {
					// Keep the wrapping row continuously mounted in cell (1, 1) so
					// even the first entering item plays its full soft-focus entrance.
					c.Key("selected-grid")
					ui.Grid(c).Columns(1).FillWidth().MinWidth(0).Children(func() {
						if len(selectedItems) == 0 {
							c.Key("selected-empty")
							ui.Row(c).ColumnStart(1).RowStart(1).FillWidth().MinWidth(0).
								MinHeight(animatedTagHeight).AlignItems(ui.Center).
								Transition(emptyTrans).Children(func() {
								ui.Text(c, selEmpty).FontSize(theme.FontCaption).
									TextColor(tok.Text.Muted).MinWidth(0)
							})
						}
						c.Key("selected-list")
						ui.Row(c).ColumnStart(1).RowStart(1).FillWidth().MinWidth(0).
							Wrap().Gap(animatedTagGap).AlignItems(ui.Center).Children(func() {
							for i, item := range selectedItems {
								idx := i
								it := item
								c.Key(it.ID)
								handle := st.handleFor(pool, zoneSelected, it.ID)
								itemDisabled := disabled || it.Disabled
								btn := renderAnimatedSelectedPill(c, tok, it, o, itemDisabled, reduced, selectedItemTrans, handle)
								removeFn := func() {
									if itemDisabled || !slices.Contains(*selected, it.ID) {
										return
									}
									*selected = slices.DeleteFunc(*selected, func(id string) bool { return id == it.ID })
									st.pendingFocus = nextFocusAfterRemoval(selectedItems, idx, it.ID)
									if o.OnChange != nil {
										o.OnChange(slices.Clone(*selected))
									}
								}
								btn.OnClick(removeFn)
								btn.OnShortcut(0, ui.KeyDelete, removeFn)
								btn.OnShortcut(0, ui.KeyBackspace, removeFn)
							}
						})
					})
				})
		})

		// Available zone glides synchronously with Selected tray height changes.
		c.Key("animated-tags-available-zone")
		ui.Column(c).FillWidth().MinWidth(0).Gap(theme.SpaceTight).Transition(availZoneTrans).Children(func() {
			c.Key("available-header")
			ui.Row(c).FillWidth().MinWidth(0).MinHeight(20).AlignItems(ui.Center).Gap(theme.SpaceTight).Children(func() {
				ui.Text(c, availTitle).FontSize(theme.FontCaption).FontWeight(600).
					TextColor(tok.Text.Secondary).SingleLine()
				c.Key("available-count")
				animatedCountBadge(c, tok, len(availableItems), false, disabled, reduced)
			})

			c.Key("available-grid")
			ui.Grid(c).Columns(1).FillWidth().MinWidth(0).Children(func() {
				if len(availableItems) == 0 {
					c.Key("available-empty")
					ui.Row(c).ColumnStart(1).RowStart(1).FillWidth().MinWidth(0).
						MinHeight(animatedTagHeight).AlignItems(ui.Center).
						Transition(emptyTrans).Children(func() {
						ui.Text(c, availEmpty).FontSize(theme.FontCaption).
							TextColor(tok.Text.Muted).MinWidth(0)
					})
				}
				c.Key("available-list")
				ui.Row(c).ColumnStart(1).RowStart(1).FillWidth().MinWidth(0).
					Wrap().Gap(animatedTagGap).AlignItems(ui.Center).Children(func() {
					for i, item := range availableItems {
						idx := i
						it := item
						c.Key(it.ID)
						handle := st.handleFor(pool, zoneAvailable, it.ID)
						itemDisabled := disabled || it.Disabled
						btn := renderAnimatedAvailablePill(c, tok, it, itemDisabled, reduced, availableItemTrans, handle)
						btn.OnClick(func() {
							if itemDisabled || slices.Contains(*selected, it.ID) {
								return
							}
							*selected = append(*selected, it.ID)
							st.pendingFocus = nextFocusAfterAdd(availableItems, idx, it.ID)
							if o.OnChange != nil {
								o.OnChange(slices.Clone(*selected))
							}
						})
					}
				})
			})
		})
	})

	// Apply deferred keyboard focus continuity once all handles are bound.
	if st.pendingFocus.zone != zoneNone {
		req := st.pendingFocus
		st.pendingFocus = pendingTagFocus{}
		if !disabled {
			if target := resolvePendingFocusHandle(st, req); target != nil {
				target.Focus(c)
			}
		}
	}
	return root
}

func animatedCountBadge(c *ui.Context, tok theme.Tokens, count int, emphasized, disabled, reduced bool) {
	bg, edge, fg := tok.Surface.Base, tok.Border.Subtle, tok.Text.Muted
	if tok.Mode == theme.AppearanceBlack {
		bg = tok.Surface.Canvas
	}
	if emphasized && !disabled {
		bg, edge, fg = tok.Selection.Surface, tok.Selection.Border, tok.Selection.Text
	} else if disabled {
		bg, edge, fg = tok.Disabled.Surface, tok.Disabled.Border, tok.Disabled.Text
	}
	ui.Row(c).MinHeight(18).Padding(0, 6).AlignItems(ui.Center).Justify(ui.Center).
		Radius(theme.RadiusPill).Background(bg).Border(theme.BorderWidthBase, edge).
		Children(func() {
			motion.NumericText(c, fmt.Sprintf("%d", count), float64(count), motion.NumericOptions{
				Tempo:        motion.NumericCompact,
				ReduceMotion: reduced,
			}).FontSize(theme.FontMicro).FontWeight(600).TextColor(fg).SingleLine()
		})
}

func resolveSelectedPillColors(tok theme.Tokens, accent ui.Color, item AnimatedItem, o AnimatedTagsOptions) tagFaceColors {
	tone := item.Tone
	if tone == TagNeutral && item.Color.A == 0 {
		tone = o.Tone
	}
	if tone != TagNeutral || item.Color.A != 0 {
		resolved := resolveTagTone(tok, accent, tone, item.Color)
		return resolveTagColors(tok, resolved, o.Variant, false)
	}
	if o.Variant == TagSolid {
		return resolveTagColors(tok, resolveTagTone(tok, accent, TagProcessing, ui.Color{}), TagSolid, false)
	}
	if o.Variant == TagOutline {
		return tagFaceColors{
			bg:      ui.Transparent,
			fg:      outlineTagInk(tok, tok.Selection.Text, tok.Selection.SurfaceHover, tok.Selection.SurfacePressed),
			edge:    tok.Selection.Border,
			hoverBg: tok.Selection.SurfaceHover,
			pressBg: tok.Selection.SurfacePressed,
		}
	}
	return tagFaceColors{
		bg:      tok.Selection.Surface,
		fg:      tok.Selection.Text,
		edge:    tok.Selection.Border,
		hoverBg: tok.Selection.SurfaceHover,
		pressBg: tok.Selection.SurfacePressed,
	}
}

func renderAnimatedSelectedPill(
	c *ui.Context,
	tok theme.Tokens,
	item AnimatedItem,
	o AnimatedTagsOptions,
	disabled, reduced bool,
	trans ui.ElementTransition,
	handle *ui.Handle,
) ui.Element {
	colors := resolveSelectedPillColors(tok, c.Theme().Accent, item, o)
	actionLabel := i18n.Text(c, "animatedTagRemove", map[string]any{"label": item.Label})
	padStart := animatedTagPadX
	if item.Icon != nil {
		padStart = animatedTagIconPad
	}

	btn := ui.ButtonBase(c).Bind(handle).
		MinWidth(0).MaxWidthPercent(100).MinHeight(animatedTagHeight).
		Padding(0, animatedTagPadX).PaddingStart(padStart).PaddingEnd(animatedTagRemovePad).
		Gap(animatedTagGap).AlignItems(ui.Center).
		Radius(animatedTagRadius).
		Label(actionLabel).
		Disabled(disabled).DimDisabled(false).
		Transition(trans)
	tok.ConfigureFocusRing(btn, false)

	trayBackdrop := tok.Surface.Inset
	if tok.Mode == theme.AppearanceBlack {
		trayBackdrop = tok.Surface.Canvas
	}
	bg, fg, edge := colors.bg, colors.fg, colors.edge
	badgeBg := ui.Transparent
	badgeFg := fg
	switch {
	case btn.IsDisabled():
		dc := disabledTagColors(tok, colors, o.Variant)
		bg, fg, edge = dc.bg, dc.fg, dc.edge
		badgeFg = tok.Disabled.Icon
	case btn.Pressed():
		bg = colors.pressBg
		if o.Variant != TagOutline && bg.A > 0 && bg.A < 255 {
			bg = theme.Composite(bg, trayBackdrop)
		}
		badgeBg = bg.Mix(fg, 0.16)
		btn.Cursor(ui.CursorPointer)
	case btn.Hovered():
		bg = colors.hoverBg
		if o.Variant != TagOutline && bg.A > 0 && bg.A < 255 {
			bg = theme.Composite(bg, trayBackdrop)
		}
		badgeBg = bg.Mix(fg, 0.12)
		btn.Cursor(ui.CursorPointer)
	default:
		if o.Variant != TagOutline && bg.A > 0 && bg.A < 255 {
			// Composite translucent tint fills over the tray surface so sliding
			// pills remain opaque and never bleed text during multi-line reflow.
			bg = theme.Composite(bg, trayBackdrop)
		}
		badgeFg = fg.Mix(bg, 0.24)
		btn.Cursor(ui.CursorPointer)
	}
	btn.Background(bg).Border(theme.BorderWidthBase, edge)
	tagPressMotion(c, btn, reduced)

	btn.Children(func() {
		if item.Icon != nil {
			ui.Icon(c, item.Icon).Size(animatedTagGlyphSize, animatedTagGlyphSize).
				TextColor(fg).Shrink(0).AccessHidden(true)
		}
		ui.Text(c, item.Label).FontSize(theme.FontLabel).FontWeight(500).LineHeight(1.33).
			TextColor(fg).MinWidth(0).SingleLine().Ellipsis("…").Shrink(1).AccessHidden(true)
		ui.Row(c).Size(animatedTagBadgeSize, animatedTagBadgeSize).Shrink(0).
			AlignItems(ui.Center).Justify(ui.Center).
			Radius(theme.RadiusPill).Background(badgeBg).AccessHidden(true).
			Children(func() {
				ui.Icon(c, icons.X()).Size(animatedTagMicroIcon, animatedTagMicroIcon).
					TextColor(badgeFg).AccessHidden(true)
			})
	})
	return btn
}

func renderAnimatedAvailablePill(
	c *ui.Context,
	tok theme.Tokens,
	item AnimatedItem,
	disabled, reduced bool,
	trans ui.ElementTransition,
	handle *ui.Handle,
) ui.Element {
	actionLabel := i18n.Text(c, "animatedTagAdd", map[string]any{"label": item.Label})
	btn := ui.ButtonBase(c).Bind(handle).
		MinWidth(0).MaxWidthPercent(100).MinHeight(animatedTagHeight).
		Padding(0, animatedTagPadX).PaddingStart(animatedTagIconPad).
		Gap(animatedTagGap).AlignItems(ui.Center).
		Radius(animatedTagRadius).
		Label(actionLabel).
		Disabled(disabled).DimDisabled(false).
		Transition(trans)
	tok.ConfigureFocusRing(btn, false)

	bg, edge, fg := tok.Surface.Base, tok.Border.Control, tok.Text.Primary
	glyphColor := tok.Text.Muted
	if tok.Mode == theme.AppearanceBlack {
		bg, edge = tok.Surface.Canvas, tok.Border.Base
	}
	switch {
	case btn.IsDisabled():
		bg, edge, fg = tok.Disabled.Surface, tok.Disabled.Border, tok.Disabled.Text
		glyphColor = tok.Disabled.Icon
	case btn.Pressed():
		bg, edge = tok.Surface.Pressed, tok.Border.Strong
		if tok.Mode == theme.AppearanceBlack {
			edge = tok.Text.Primary
		}
		glyphColor = fg
		btn.Cursor(ui.CursorPointer)
	case btn.Hovered():
		bg, edge = tok.Surface.Hover, tok.Border.Strong
		glyphColor = fg
		btn.Cursor(ui.CursorPointer)
	default:
		btn.Cursor(ui.CursorPointer)
	}
	if bg.A > 0 && bg.A < 255 {
		bg = theme.Composite(bg, tok.Surface.Canvas)
	}
	btn.Background(bg).Border(theme.BorderWidthBase, edge)
	tagPressMotion(c, btn, reduced)

	btn.Children(func() {
		if item.Icon != nil {
			ui.Icon(c, item.Icon).Size(animatedTagGlyphSize, animatedTagGlyphSize).
				TextColor(glyphColor).Shrink(0).AccessHidden(true)
			ui.Text(c, item.Label).FontSize(theme.FontLabel).FontWeight(500).LineHeight(1.33).
				TextColor(fg).MinWidth(0).SingleLine().Ellipsis("…").Shrink(1).AccessHidden(true)
			ui.Icon(c, icons.Plus()).Size(animatedTagMicroIcon, animatedTagMicroIcon).
				TextColor(glyphColor).Shrink(0).AccessHidden(true)
		} else {
			ui.Icon(c, icons.Plus()).Size(animatedTagMicroIcon, animatedTagMicroIcon).
				TextColor(glyphColor).Shrink(0).AccessHidden(true)
			ui.Text(c, item.Label).FontSize(theme.FontLabel).FontWeight(500).LineHeight(1.33).
				TextColor(fg).MinWidth(0).SingleLine().Ellipsis("…").Shrink(1).AccessHidden(true)
		}
	})
	return btn
}

func nextFocusAfterRemoval(items []AnimatedItem, removedIdx int, removedID string) pendingTagFocus {
	for i := removedIdx + 1; i < len(items); i++ {
		if !items[i].Disabled {
			return pendingTagFocus{zone: zoneSelected, id: items[i].ID}
		}
	}
	for i := removedIdx - 1; i >= 0; i-- {
		if !items[i].Disabled {
			return pendingTagFocus{zone: zoneSelected, id: items[i].ID}
		}
	}
	return pendingTagFocus{zone: zoneAvailable, id: removedID}
}

func nextFocusAfterAdd(items []AnimatedItem, addedIdx int, addedID string) pendingTagFocus {
	for i := addedIdx + 1; i < len(items); i++ {
		if !items[i].Disabled {
			return pendingTagFocus{zone: zoneAvailable, id: items[i].ID}
		}
	}
	for i := addedIdx - 1; i >= 0; i-- {
		if !items[i].Disabled {
			return pendingTagFocus{zone: zoneAvailable, id: items[i].ID}
		}
	}
	return pendingTagFocus{zone: zoneSelected, id: addedID}
}

func firstEnabledCatalogID(catalog []AnimatedItem, stillSelected []string) string {
	for _, it := range catalog {
		if !it.Disabled && !slices.Contains(stillSelected, it.ID) {
			return it.ID
		}
	}
	return ""
}

func resolvePendingFocusHandle(st *animatedTagsState, req pendingTagFocus) *ui.Handle {
	if req.zone == zoneSelected {
		if h, ok := st.selected[req.id]; ok {
			return h
		}
		if h, ok := st.available[req.id]; ok {
			return h
		}
	}
	if req.zone == zoneAvailable {
		if h, ok := st.available[req.id]; ok {
			return h
		}
		if h, ok := st.selected[req.id]; ok {
			return h
		}
	}
	return nil
}
