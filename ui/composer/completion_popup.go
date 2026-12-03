package composer

import (
	"fmt"
	"sort"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/composercore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/spinner"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	defaultCompletionMaxVisible    = 7
	completionRowEstimateHeight    = 36
	completionRowMinHeight         = 34
	completionRowGap               = 2
	completionGroupHeaderHeight    = 22
	completionGroupHeaderTopHeight = 25
	completionHeaderHeight         = 36
	completionPopupMaxHeightCap    = 372
	completionVirtualThreshold     = 40
	completionVirtualOverscan      = 4
	// completionPopupMaxWidth caps the completion popover on wide containers so
	// standard and expanded composers keep flush alignment without stretching
	// into an overly wide banner on ultrawide hosts.
	completionPopupMaxWidth = 960
)

func renderCompletionPopup(
	c *ui.Context,
	card ui.Element,
	state *State,
	o Options,
	session completionSession,
	tok theme.Tokens,
	palette composerPalette,
) {
	if !session.open || o.Completion.Query == nil {
		state.queryCatalog.keys(nil, state.lastVariants, state.activeVariants)
	}
	if !session.open {
		return
	}

	session.popupAvailable = overlay.WatchAnchor(c, card, &state.completionOpen, nil)
	if session.popupAvailable == nil {
		return
	}

	maxVisible := o.Completion.MaxVisible
	if maxVisible <= 0 {
		maxVisible = defaultCompletionMaxVisible
	}
	groupExtra := float32(session.groupHeaders) * 24
	maxH := float32(completionHeaderHeight) + float32(maxVisible*completionRowEstimateHeight) + groupExtra + 16
	if maxH > completionPopupMaxHeightCap {
		maxH = completionPopupMaxHeightCap
	}

	popupWidth := card.Bounds().W
	if popupWidth <= 0 {
		w, _ := c.Size()
		if o.MaxWidth > 0 && o.MaxWidth < w {
			popupWidth = o.MaxWidth
		} else {
			popupWidth = max(0, w-24)
		}
	}
	if popupWidth > completionPopupMaxWidth {
		popupWidth = completionPopupMaxWidth
	}

	placement := surface.PopoverAboveStart
	_, vh := c.Size()
	anchorRect := card.Bounds()
	clampedRoom := false
	if anchorRect.W > 0 || anchorRect.H > 0 {
		const (
			edge           = float32(12)
			gap            = float32(6)
			desktopTopSafe = float32(64)
		)
		topSafe := edge
		if vh >= 520 {
			topSafe = desktopTopSafe
		}
		spaceAbove := max(float32(0), anchorRect.Y-topSafe-gap)
		spaceBelow := max(float32(0), vh-(anchorRect.Y+anchorRect.H)-edge-gap)
		minAboveRoom := min(maxH, float32(completionHeaderHeight+3*completionRowEstimateHeight+12))
		var room float32
		if spaceAbove < minAboveRoom && spaceBelow > spaceAbove {
			placement = surface.PopoverBelowStart
			room = spaceBelow
		} else {
			room = spaceAbove
		}
		maxH = min(maxH, room)
		clampedRoom = true
	}

	const chromeAllowance = float32(completionHeaderHeight + 4)
	listMaxH := max(float32(0), maxH-chromeAllowance)
	popoverMaxH := maxH
	if clampedRoom && maxH <= 0 {
		// Pass a non-zero positive bound so PopoverWith does not treat 0 as
		// unbounded, then clamp the panel to zero height after construction.
		popoverMaxH = 1
	}

	c.Key(&state.completionOpen)
	panel := surface.PopoverWith(c, card, &state.completionOpen, surface.PopoverOptions{
		Placement:        placement,
		MatchAnchorWidth: true,
		MaxWidth:         completionPopupMaxWidth,
		NoPadding:        true,
		MaxHeight:        popoverMaxH,
	}, func() {
		ui.Column(c).FillWidth().MinWidth(0).Gap(0).Children(func() {
			renderCompletionHeader(c, state, o, session, tok)
			renderCompletionList(c, state, o, session, palette, popupWidth, listMaxH, tok)
		})
	})
	if panel != (ui.Element{}) {
		if clampedRoom && maxH <= 0 {
			panel.MaxHeight(0)
		}
		panel.Role(ui.RolePopup).Label(i18n.Text(c, "composerCompletionPopupLabel", nil))
		if !session.trigger.Explicit {
			panel.KeepFocus()
		}
	}
}

func renderCompletionHeader(
	c *ui.Context,
	state *State,
	o Options,
	session completionSession,
	tok theme.Tokens,
) {
	c.Key("completion-header")
	ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(6).
		Padding(6, 10, 6, 10).
		BorderWidth(0, 0, 1, 0).BorderColor(tok.Border.Subtle).
		Children(func() {
			if len(session.categories) > 0 {
				renderCategoryTab(c, state, session, 0, "", i18n.Text(c, "composerCompletionAll", nil), nil, tok)
				for ci, cat := range session.categories {
					label := cat.Label
					if label == "" && session.trigger.Kind == composercore.TriggerMention {
						label = categoryGroupLabel(c, strings.ToLower(cat.ID), nil)
					}
					renderCategoryTab(c, state, session, ci+1, cat.ID, label, cat.Icon, tok)
				}
			} else {
				ui.Text(c, triggerSectionTitle(c, session.trigger.Kind)).
					FontSize(tok.Typography.Caption).FontWeight(600).TextColor(tok.Text.Muted).SingleLine()
			}

			ui.Spacer(c).MinWidth(4)

			if session.trigger.Explicit {
				renderChooserFilterInput(c, state, o, session, tok)
			} else if session.trigger.RawQuery != "" {
				queryText := string(session.trigger.Rune) + session.trigger.RawQuery
				ui.Row(c).Shrink(1).MinWidth(0).Padding(2, 6).Radius(tok.Radius.Small).
					Background(neutralFace(tok, tok.Surface.Hover)).Border(1, tok.Border.Subtle).
					Children(func() {
						ui.Text(c, queryText).
							Font(tok.Typography.MonoFont).FontSize(tok.Typography.Micro).FontWeight(500).
							TextColor(tok.Text.Muted).SingleLine().MinWidth(0).Ellipsis("…")
					})
			} else if len(session.matches) > 0 {
				item := session.matches[state.activeIndex].item
				hint := ""
				if isFolderMention(session.trigger.Kind, item) {
					if !o.Completion.DisableFolderDrillDown {
						hint = "composerCompletionFolderDrillHint"
					}
				} else if len(item.Variants) > 1 {
					hint = "composerCompletionVariantHint"
				}
				if hint != "" {
					ui.Text(c, i18n.Text(c, hint, nil)).
						FontSize(tok.Typography.Caption).TextColor(tok.Text.Muted).SingleLine().MinWidth(0).Ellipsis("…")
				}
			}
		})
}

func renderChooserFilterInput(
	c *ui.Context,
	state *State,
	o Options,
	session completionSession,
	tok theme.Tokens,
) {
	placeholder := i18n.Text(c, "composerCompletionFilterPlaceholder", nil)
	c.Key("chooser-filter-wrap")
	box := ui.Row(c).Width(136).MinWidth(76).Shrink(1).MinHeight(24).Padding(0, 6).Gap(4).
		AlignItems(ui.Center)
	tok.ApplyControl(box)
	overlay.ApplySearchRowFocus(tok, box, tok.Radius.Control)
	box.Children(func() {
		ui.Icon(c, icons.Search()).Size(11.5, 11.5).TextColor(tok.Text.Muted).Shrink(0).AccessHidden(true)
		c.Key("chooser-filter-input")
		inp := ui.TextInputBase(c, &state.chooserQuery).
			Bind(&state.chooserFilterInput).
			Grow(1).MinWidth(0).MinHeight(22).
			Placeholder(placeholder).PlaceholderColor(tok.Text.Muted).SelectionColor(tok.Selection.TextSurface).
			FontSize(tok.Typography.Caption).
			TextColor(tok.Text.Primary).
			Padding(0).
			FocusRing(false).
			Label(placeholder)
		if !state.chooserAutoFocused {
			inp.AutoFocus()
			state.chooserAutoFocused = true
		}
		bindChooserKeys(c, inp, state, o, session)
	})
}

func bindChooserKeys(c *ui.Context, input ui.Element, state *State, o Options, session completionSession) {
	available := session.popupAvailable
	// A scoped Escape takes precedence over a shortcut on the enclosing window.
	// Record the mark at the press, before later text or composition in the batch.
	dismiss := ui.Local(input, "dismiss-on-escape", func() bool { return false })
	dismissOnDelivery := *dismiss
	*dismiss = false
	preedit := overlay.TrackPreeditOn(input, input, func(ev ui.InputEvent, marked bool) {
		if ev.Kind == ui.InputKeyDown && ev.Key == ui.KeyEscape && ev.Mods == 0 && !marked {
			*dismiss = true
		}
	})
	input.OnShortcut(0, ui.KeyEscape, func() {
		if dismissOnDelivery && available() {
			state.resetCompletionPopup()
			state.editorHandle.Focus(c)
		}
	})
	onUnmarkedTextKey(input, preedit, func(k ui.TextKey) bool {
		if *dismiss {
			return false
		}
		handled := session.navigateChooser(k, state, o)
		if handled && state.chooserKind == "" {
			state.editorHandle.Focus(c)
		}
		return handled
	})
}

func renderCategoryTab(
	c *ui.Context,
	state *State,
	session completionSession,
	tabIdx int,
	catID string,
	label string,
	icon *ui.SVG,
	tok theme.Tokens,
) {
	selected := strings.EqualFold(session.effectiveCategory, catID)
	c.Key(fmt.Sprintf("cat-%d-%s", tabIdx, catID))
	tab := ui.ButtonBase(c).Height(24).Radius(tok.Radius.Control).Shrink(0).
		AlignItems(ui.Center).
		Label(label).AccessSelected(selected).KeepFocus().TabStop(false)
	if icon != nil {
		tab.Padding(0, 8, 0, 6).Gap(5)
	} else {
		tab.Padding(0, 9)
	}
	if selected {
		tab.Background(tok.Selection.Surface).Border(1, tok.Selection.Border).TextColor(tok.Selection.Text)
	} else if tab.Hovered() {
		tab.Background(neutralFace(tok, tok.Surface.Hover)).TextColor(tok.Text.Primary)
	} else {
		tab.TextColor(tok.Text.Muted)
	}
	oledControl(tok, tab, selected, false)
	tab.Children(func() {
		if icon != nil {
			ui.Icon(c, icon).Size(12, 12).Shrink(0).AccessHidden(true)
		}
		weight := 500
		if selected {
			weight = 600
		}
		ui.Text(c, label).FontSize(tok.Typography.Caption).FontWeight(weight).SingleLine()
	})
	tab.OnClick(func() {
		if !session.popupAvailable() {
			return
		}
		selectCompletionCategory(state, session, catID, nil)
		if session.trigger.Explicit {
			state.chooserFilterInput.Focus(c)
		} else {
			state.editorHandle.Focus(c)
		}
	})
}

type completionVirtualSlot struct {
	isHeader bool
	catKey   string
	topSpace bool
	matchIdx int
	y        float32
	height   float32
}

func buildCompletionVirtualSlots(c *ui.Context, session completionSession) ([]completionVirtualSlot, []int, float32) {
	slots := make([]completionVirtualSlot, 0, len(session.matches)+session.groupHeaders)
	matchToSlot := make([]int, len(session.matches))
	var cursorY float32
	lastGroup := ""
	for i := range session.matches {
		m := &session.matches[i]
		if session.groupHeaders > 0 {
			catKey := completionGroupKey(m.item.Category)
			if catKey != lastGroup {
				lastGroup = catKey
				if categoryGroupLabel(c, catKey, session.categories) != "" {
					h := float32(completionGroupHeaderHeight)
					if i > 0 {
						h = completionGroupHeaderTopHeight
					}
					slots = append(slots, completionVirtualSlot{
						isHeader: true,
						catKey:   catKey,
						topSpace: i > 0,
						matchIdx: -1,
						y:        cursorY,
						height:   h,
					})
					cursorY += h + completionRowGap
				}
			}
		}
		matchToSlot[i] = len(slots)
		slots = append(slots, completionVirtualSlot{
			matchIdx: i,
			y:        cursorY,
			height:   completionRowMinHeight,
		})
		cursorY += completionRowMinHeight + completionRowGap
	}
	totalH := max(float32(0), cursorY-completionRowGap)
	return slots, matchToSlot, totalH
}

func resolveCompletionVirtualSlots(c *ui.Context, state *State, session completionSession) ([]completionVirtualSlot, []int, float32) {
	locale := c.Locale()
	if session.fromRankCache && state.rankCache.valid {
		cache := &state.rankCache
		if cache.slotsValid && cache.slotsLocale == locale {
			return cache.slots, cache.slotsMatchToIdx, cache.slotsTotalH
		}
		slots, matchToSlot, totalH := buildCompletionVirtualSlots(c, session)
		cache.slots = slots
		cache.slotsMatchToIdx = matchToSlot
		cache.slotsTotalH = totalH
		cache.slotsLocale = locale
		cache.slotsValid = true
		return slots, matchToSlot, totalH
	}
	return buildCompletionVirtualSlots(c, session)
}

func renderCompletionList(
	c *ui.Context,
	state *State,
	o Options,
	session completionSession,
	palette composerPalette,
	popupWidth float32,
	listMaxH float32,
	tok theme.Tokens,
) {
	largeList := len(session.matches) > completionVirtualThreshold
	// Only enable fixed-height spacer virtualization when all rows share uniform
	// height; variable-height variant rows render in the full scroll column so
	// native layout geometry and ScrollIntoView stay exact.
	virtualize := largeList && !session.hasVariantRows
	c.Key("completion-list")
	var list ui.Element
	if largeList {
		list = ui.Scroll(c).FillWidth().MinWidth(0).MaxHeight(listMaxH).TrackScroll(&state.completionScroll).
			Padding(4, 6, 8, 6).Gap(completionRowGap)
		if bh := list.Bounds().H; bh > 0 {
			state.completionViewportHeight = bh
		}
	} else {
		list = ui.Column(c).FillWidth().MinWidth(0).Padding(4, 6, 8, 6).Gap(completionRowGap)
	}
	measureCache := ui.Local(list, "measure-cache", func() completionMeasureCache { return completionMeasureCache{} })
	list.Children(func() {
		if o.Completion.Loading && len(session.matches) == 0 {
			ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(8).Padding(10, 8).Children(func() {
				spinner.Spinner(c, spinner.Options{Size: spinner.Small, ReduceMotion: o.ReduceMotion}).AccessHidden(true)
				ui.Text(c, i18n.Text(c, "composerCompletionLoading", nil)).
					FontSize(tok.Typography.Caption).TextColor(tok.Text.Muted)
			})
			return
		}
		if len(session.matches) == 0 {
			empty := o.Completion.EmptyText
			if empty == "" {
				empty = i18n.Text(c, "composerCompletionEmpty", nil)
			}
			ui.Row(c).FillWidth().AlignItems(ui.Center).Padding(10, 8).Children(func() {
				ui.Text(c, empty).FontSize(tok.Typography.Caption).TextColor(tok.Text.Muted)
			})
			return
		}

		rows := completionRows{
			state: state, options: o, session: session, palette: palette, tokens: tok,
			measure: measureCache, width: popupWidth,
			pathIcons: icons.NewFileTypePalette(tok, tok.Text.Muted),
		}
		var hoveredKey composercore.ItemKey
		if virtualize {
			slots, matchToSlot, totalH := resolveCompletionVirtualSlots(c, state, session)
			visH := state.completionViewportHeight
			if visH <= 0 {
				visH = listMaxH
			}
			innerH := max(float32(completionRowEstimateHeight), visH-12)
			activeSlot := -1
			if state.activeIndex >= 0 && state.activeIndex < len(matchToSlot) {
				activeSlot = matchToSlot[state.activeIndex]
			}
			if state.scrollToActive && activeSlot >= 0 {
				rowTop := slots[activeSlot].y
				rowBot := rowTop + slots[activeSlot].height
				if rowTop < state.completionScroll.Y {
					state.completionScroll.Y = rowTop
				} else if rowBot > state.completionScroll.Y+innerH {
					state.completionScroll.Y = max(0, rowBot-innerH)
				}
			}
			maxScroll := max(float32(0), totalH-innerH)
			state.completionScroll.Y = min(max(0, state.completionScroll.Y), maxScroll)

			scrollY := state.completionScroll.Y
			firstVis := sort.Search(len(slots), func(k int) bool {
				return slots[k].y+slots[k].height >= scrollY
			})
			if firstVis >= len(slots) {
				firstVis = max(0, len(slots)-1)
			}
			viewEnd := scrollY + visH
			afterVis := sort.Search(len(slots), func(k int) bool {
				return slots[k].y > viewEnd
			})
			lastVis := max(firstVis, afterVis-1)
			startSlot := max(0, firstVis-completionVirtualOverscan)
			endSlot := min(len(slots), lastVis+1+completionVirtualOverscan)
			if state.scrollToActive && activeSlot >= 0 {
				if activeSlot < startSlot {
					startSlot = activeSlot
				}
				if activeSlot >= endSlot {
					endSlot = activeSlot + 1
				}
			}
			if startSlot > 0 {
				if topH := slots[startSlot].y - completionRowGap; topH > 0 {
					c.Key("virt-top")
					ui.Box(c).FillWidth().Height(topH).Shrink(0).AccessHidden(true)
				}
			}
			for si := startSlot; si < endSlot; si++ {
				slot := slots[si]
				if slot.isHeader {
					renderGroupCaption(c, slot.catKey, session.categories, slot.topSpace, tok)
					continue
				}
				if rows.render(c, slot.matchIdx) {
					hoveredKey = session.matches[slot.matchIdx].rowKey
				}
			}
			if endSlot < len(slots) && endSlot > 0 {
				lastBottom := slots[endSlot-1].y + slots[endSlot-1].height
				if botH := totalH - lastBottom - completionRowGap; botH > 0 {
					c.Key("virt-bottom")
					ui.Box(c).FillWidth().Height(botH).Shrink(0).AccessHidden(true)
				}
			}
			state.lastHoveredKey = hoveredKey
			return
		}

		lastGroup := ""
		for i := range session.matches {
			m := &session.matches[i]
			if session.groupHeaders > 0 {
				catKey := completionGroupKey(m.item.Category)
				if catKey != lastGroup {
					lastGroup = catKey
					renderGroupCaption(c, catKey, session.categories, i > 0, tok)
				}
			}
			if rows.render(c, i) {
				hoveredKey = m.rowKey
			}
		}
		state.lastHoveredKey = hoveredKey
	})
	state.scrollToActive = false
}

func renderGroupCaption(c *ui.Context, catKey string, categories []CompletionCategory, topSpace bool, tok theme.Tokens) {
	title := categoryGroupLabel(c, catKey, categories)
	if title == "" {
		return
	}
	padTop := float32(4)
	if topSpace {
		padTop = 7
	}
	c.Key("group-" + catKey)
	ui.Row(c).FillWidth().Padding(padTop, 8, 2, 8).Children(func() {
		ui.Text(c, title).FontSize(tok.Typography.Caption).FontWeight(600).TextColor(tok.Text.Muted).SingleLine()
	})
}

func triggerSectionTitle(c *ui.Context, kind composercore.TriggerKind) string {
	switch kind {
	case composercore.TriggerMention:
		return i18n.Text(c, "composerCompletionFiles", nil)
	case composercore.TriggerEntity:
		return i18n.Text(c, "composerCompletionEntities", nil)
	case composercore.TriggerSkill:
		return i18n.Text(c, "composerCompletionSkills", nil)
	case composercore.TriggerCommand:
		return i18n.Text(c, "composerCompletionCommands", nil)
	default:
		return i18n.Text(c, "composerCompletionEntities", nil)
	}
}

func categoryGroupLabel(c *ui.Context, catKey string, categories []CompletionCategory) string {
	for _, cat := range categories {
		if strings.EqualFold(strings.TrimSpace(cat.ID), catKey) && cat.Label != "" {
			return cat.Label
		}
	}
	switch catKey {
	case "file":
		return i18n.Text(c, "composerCompletionFileCategory", nil)
	case "folder":
		return i18n.Text(c, "composerCompletionFolderCategory", nil)
	case "model":
		return i18n.Text(c, "composerCompletionModels", nil)
	case "session":
		return i18n.Text(c, "composerCompletionSessions", nil)
	default:
		return catKey
	}
}
