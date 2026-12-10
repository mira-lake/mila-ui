package composer

import (
	"sort"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/composercore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/textmeasure"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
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
		state.comp.queryCatalog.keys(nil, state.comp.lastVariants, state.comp.activeVariants)
	}
	if !session.open {
		return
	}

	session.popupAvailable = overlay.WatchAnchor(c, card, &state.comp.completionOpen, nil)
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

	placement := surface.PlacementAboveStart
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
			placement = surface.PlacementBelowStart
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

	c.Key(state.key("completion"))
	panel := surface.PopoverWith(c, card, &state.comp.completionOpen, surface.PopoverOptions{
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
				renderCategoryTab(c, state, session, 0, "", i18n.Text(c, "composerCompletionAll", nil), nil, o.ReduceMotion)
				for ci, cat := range session.categories {
					label := cat.Label
					if label == "" && session.trigger.Kind == composercore.TriggerMention {
						label = categoryGroupLabel(c, strings.ToLower(cat.ID), nil)
					}
					renderCategoryTab(c, state, session, ci+1, cat.ID, label, cat.Icon, o.ReduceMotion)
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
				item := session.matches[state.comp.activeIndex].item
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
		inp := input.SearchInput(c, &state.comp.chooserQuery, input.SearchOptions{
			Placeholder:        placeholder,
			HideIcon:           true,
			DisableEscapeClear: true,
			Size:               button.Compact,
			Appearance:         input.Borderless,
			ReduceMotion:       o.ReduceMotion,
		}).Bind(&state.comp.chooserFilterInput).SelectionColor(tok.Selection.TextSurface)
		if !state.comp.chooserAutoFocused {
			inp.AutoFocus()
			state.comp.chooserAutoFocused = true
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
	// Claim Escape before the search field dispatches its deferred clear action.
	if input.Shortcut(0, ui.KeyEscape) && dismissOnDelivery && available() {
		state.resetCompletionPopup()
		state.ed.editorHandle.Focus(c)
	}
	onUnmarkedTextKey(input, preedit, func(k ui.TextKey) bool {
		if *dismiss {
			return false
		}
		handled := session.navigateChooser(k, state, o)
		if handled && state.comp.chooserKind == "" {
			state.ed.editorHandle.Focus(c)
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
	reduced bool,
) {
	selected := strings.EqualFold(session.effectiveCategory, catID)
	c.Key("cat-" + strconv.Itoa(tabIdx) + "-" + keyPart(catID))
	tab := button.Button(c, label, button.Options{
		Style: button.Style{
			Size:         button.Compact,
			Variant:      button.Quiet,
			Selected:     selected,
			ReduceMotion: reduced,
		},
		Icon: icon,
	}).KeepFocus().TabStop(false)
	tab.OnClick(func() {
		if !session.popupAvailable() {
			return
		}
		selectCompletionCategory(state, session, catID, nil)
		if session.trigger.Explicit {
			state.comp.chooserFilterInput.Focus(c)
		} else {
			state.ed.editorHandle.Focus(c)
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

func buildCompletionVirtualSlots(c *ui.Context, session completionSession, dstSlots []completionVirtualSlot, dstMap []int) ([]completionVirtualSlot, []int, float32) {
	needSlots := len(session.matches) + session.groupHeaders
	var slots []completionVirtualSlot
	if cap(dstSlots) >= needSlots {
		slots = dstSlots[:0]
	} else {
		slots = make([]completionVirtualSlot, 0, needSlots)
	}
	var matchToSlot []int
	if cap(dstMap) >= len(session.matches) {
		matchToSlot = dstMap[:len(session.matches)]
	} else {
		matchToSlot = make([]int, len(session.matches))
	}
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
	if session.fromRankCache && state.comp.rankCache.valid {
		cache := &state.comp.rankCache
		if cache.slotsValid && cache.slotsLocale == locale {
			return cache.slots, cache.slotsMatchToIdx, cache.slotsTotalH
		}
		slots, matchToSlot, totalH := buildCompletionVirtualSlots(c, session, cache.slots, cache.slotsMatchToIdx)
		cache.slots = slots
		cache.slotsMatchToIdx = matchToSlot
		cache.slotsTotalH = totalH
		cache.slotsLocale = locale
		cache.slotsValid = true
		return slots, matchToSlot, totalH
	}
	return buildCompletionVirtualSlots(c, session, nil, nil)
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
		list = ui.Scroll(c).FillWidth().MinWidth(0).MaxHeight(listMaxH).TrackScroll(&state.comp.completionScroll).
			Padding(4, 6, 8, 6).Gap(completionRowGap)
		if bh := list.Bounds().H; bh > 0 {
			state.comp.completionViewportHeight = bh
		}
	} else {
		list = ui.Column(c).FillWidth().MinWidth(0).Padding(4, 6, 8, 6).Gap(completionRowGap)
	}
	measureCache := ui.Local(list, "measure-cache", func() textmeasure.Table { return textmeasure.Table{} })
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
			visH := state.comp.completionViewportHeight
			if visH <= 0 {
				visH = listMaxH
			}
			innerH := max(float32(completionRowEstimateHeight), visH-12)
			activeSlot := -1
			if state.comp.activeIndex >= 0 && state.comp.activeIndex < len(matchToSlot) {
				activeSlot = matchToSlot[state.comp.activeIndex]
			}
			if state.comp.scrollToActive && activeSlot >= 0 {
				rowTop := slots[activeSlot].y
				rowBot := rowTop + slots[activeSlot].height
				if rowTop < state.comp.completionScroll.Y {
					state.comp.completionScroll.Y = rowTop
				} else if rowBot > state.comp.completionScroll.Y+innerH {
					state.comp.completionScroll.Y = max(0, rowBot-innerH)
				}
			}
			maxScroll := max(float32(0), totalH-innerH)
			state.comp.completionScroll.Y = min(max(0, state.comp.completionScroll.Y), maxScroll)

			scrollY := state.comp.completionScroll.Y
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
			if state.comp.scrollToActive && activeSlot >= 0 {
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
			state.comp.lastHoveredKey = hoveredKey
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
		state.comp.lastHoveredKey = hoveredKey
	})
	state.comp.scrollToActive = false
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
	c.Key("group-" + keyPart(catKey))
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
