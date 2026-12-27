package composer

import (
	"sort"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/composercore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/textmeasure"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/prop"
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

func completionPopupKey(sess completionSession) int {
	if !sess.open {
		return 0
	}
	var code int
	switch sess.trigger.Kind {
	case composercore.TriggerMention:
		code = 1
	case composercore.TriggerEntity:
		code = 2
	case composercore.TriggerSkill:
		code = 3
	case composercore.TriggerCommand:
		code = 4
	case composercore.TriggerAttachment:
		code = 5
	default:
		code = 6
	}
	if sess.trigger.Explicit {
		return -code
	}
	return code
}

func (b *composerBinding) completion(card ui.Element) {
	state := b.state
	mount.KeyedInt(func() int {
		return completionPopupKey(b.frame.Get().session)
	}, func(k int) {
		if k == 0 {
			state.comp.queryCatalog.keys(nil, state.comp.lastVariants, state.comp.activeVariants)
			return
		}
		b.renderPopup(card)
	})
}

func computeCompletionGeometry(card ui.Element, c *ui.Context, o resolvedOptions, groupHeaders int) (popupWidth, maxH, listMaxH, popoverMaxH float32, placement surface.Placement, clampedZero bool) {
	maxVisible := o.Completion.MaxVisible
	if maxVisible <= 0 {
		maxVisible = defaultCompletionMaxVisible
	}
	groupExtra := float32(groupHeaders) * 24
	maxH = float32(completionHeaderHeight) + float32(maxVisible)*completionRowEstimateHeight + groupExtra + 16
	if maxH > completionPopupMaxHeightCap {
		maxH = completionPopupMaxHeightCap
	}

	popupWidth = card.Bounds().W
	if popupWidth <= 0 {
		w := c.Size().Peek().Width
		if o.MaxWidth > 0 && o.MaxWidth < w {
			popupWidth = o.MaxWidth
		} else {
			popupWidth = max(0, w-24)
		}
	}
	if popupWidth > completionPopupMaxWidth {
		popupWidth = completionPopupMaxWidth
	}

	placement = surface.PlacementAboveStart
	vh := c.Size().Peek().Height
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
	listMaxH = max(float32(0), maxH-chromeAllowance)
	popoverMaxH = maxH
	if clampedRoom && maxH <= 0 {
		// Pass a non-zero positive bound so PopoverWith does not treat 0 as
		// unbounded, then clamp the panel to zero height after construction.
		popoverMaxH = 1
		clampedZero = true
	}
	return
}

func (b *composerBinding) renderPopup(card ui.Element) {
	state := b.state
	f := b.frame.Peek()
	o, session := f.o, f.session
	trackFocus := session.trigger.Kind == composercore.TriggerMention && o.Completion.OnMentionQuery != nil
	tokens := ui.NewMemo(func() *theme.Tokens { return b.frame.Get().tok })
	measureCache := new(textmeasure.Table)
	c := ui.Current()
	open := ui.NewSignal(true)
	guard := overlay.WatchAnchor(card, open, nil)
	available := func() bool {
		return b.enabled() && !readers.PeekBool(b.o.ReadOnly) && state.comp.completionOpen && guard()
	}
	_, _, _, popoverMaxH, placement, clampedZero := computeCompletionGeometry(card, c, o, session.groupHeaders)

	surface.PopoverWith(card, open, surface.PopoverOptions{
		Role: ui.RolePopup, Label: func() string { return i18n.Text("composerCompletionPopupLabel", nil) },
		Configure: func(panel ui.Element) {
			panel.Style(s.Dynamic(func() s.Attr {
				_ = card.Size().Get()
				_ = c.Size().Get()
				cur := b.frame.Get()
				_, _, _, maxH, _, zero := computeCompletionGeometry(card, c, cur.o, cur.session.groupHeaders)
				if zero {
					return s.MaxHeight(0)
				}
				return s.MaxHeight(maxH)
			}))
			if clampedZero {
				panel.Style(s.MaxHeight(0))
			}
			if !session.trigger.Explicit || trackFocus {
				panel.KeepFocus()
			}
		},
		OnDismiss: func() {
			if b.current() {
				state.comp.completionOpen = false
				state.Refresh()
			}
		},
		Placement:        placement,
		MatchAnchorWidth: true,
		MaxWidth:         completionPopupMaxWidth,
		NoPadding:        true,
		MaxHeight:        popoverMaxH,
	}, func() {
		ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(0)).Children(func() {
			ui.Row().Key("completion-header").Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Gap(6), s.Padding(6, 10), s.BorderColor(func() s.Color { return tokens.Get().Border.Subtle }), s.BorderWidth(0, 0, 1, 0)).Children(func() {
				ui.Dynamic(func() {
					cur := b.frame.Get()
					sess := cur.session
					sess.popupAvailable = available
					if sess.open {
						renderCompletionHeader(state, cur.o, sess, *cur.tok)
					}
				})
				if session.trigger.Explicit {
					b.chooser(available, tokens, trackFocus)
				}
			})
			// Expansion can move the card after layout without changing the
			// list dimensions. Keep the measured rows alive in that case.
			listSize := ui.NewMemo(func() ui.Size {
				_ = card.Size().Get()
				_ = c.Size().Get()
				cur := b.frame.Get()
				w, _, lh, _, _, _ := computeCompletionGeometry(card, c, cur.o, cur.session.groupHeaders)
				return ui.Size{Width: w, Height: lh}
			})
			ui.Dynamic(func() {
				cur := b.frame.Get()
				sess := cur.session
				sess.popupAvailable = available
				if sess.open {
					size := listSize.Get()
					renderCompletionList(state, cur.o, sess, cur.palette, size.Width, size.Height, tokens, b.gate.Dir, measureCache)
				}
			})
		})
	})
}

func renderCompletionHeader(state *State, o resolvedOptions, session completionSession, tok theme.Tokens) {
	if len(session.categories) > 0 {
		renderCategoryTab(state, session, 0, "", i18n.Text("composerCompletionAll", nil), nil, o.reduced, o.OnTextChange)
		for ci, cat := range session.categories {
			label := cat.Label
			if label == "" && session.trigger.Kind == composercore.TriggerMention {
				label = categoryGroupLabel(strings.ToLower(cat.ID), nil)
			}
			renderCategoryTab(state, session, ci+1, cat.ID, label, cat.Icon, o.reduced, o.OnTextChange)
		}
	} else {
		ui.Text(triggerSectionTitle(session.trigger.Kind)).
			Style(s.FontSize(tok.Typography.Caption), s.FontWeight(600), s.TextColor(tok.Text.Muted), s.SingleLine(true))
	}

	ui.Spacer().Style(s.MinWidth(4))

	if session.trigger.Explicit {
		return
	} else if session.trigger.RawQuery != "" {
		queryText := string(session.trigger.Rune) + session.trigger.RawQuery
		ui.Row().Style(s.Shrink(1), s.MinWidth(0), s.Padding(2, 6), s.Radius(tok.Radius.Small), s.Background(neutralFace(tok, tok.Surface.Hover)), s.BorderWidth(1), s.BorderColor(tok.Border.Subtle)).
			Children(func() {
				ui.Text(queryText).
					Style(s.Font(tok.Typography.MonoFont), s.FontSize(tok.Typography.Micro), s.FontWeight(500), s.TextColor(tok.Text.Muted), s.SingleLine(true), s.MinWidth(0), s.Ellipsis("…"))
			})
	} else if len(session.matches) > 0 {
		item := session.matches[session.cursor.active.Get()].item
		hint := ""
		if isFolderMention(session.trigger.Kind, item) {
			if !o.Completion.DisableFolderDrillDown {
				hint = "composerCompletionFolderDrillHint"
			}
		} else if key, mods := o.Completion.VariantCycleKey.resolved(); len(item.Variants) > 1 && key == ui.KeyTab && mods == 0 {
			hint = "composerCompletionVariantHint"
		}
		if hint != "" {
			ui.Text(i18n.Text(hint, nil)).
				Style(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Muted), s.SingleLine(true), s.MinWidth(0), s.Ellipsis("…"))
		}
	}
}

func controlSurfaceStyle(tok *theme.Tokens) s.Attr { return tok.ControlStyle() }

func (b *composerBinding) chooser(available func() bool, tokens ui.Reader[*theme.Tokens], trackFocus bool) {
	state := b.state
	value := ui.NewSignal(state.comp.chooserQuery)
	ui.Watch(value.Get, func(v, _ string) {
		if v != state.comp.chooserQuery && available() {
			state.comp.chooserQuery = v
			state.Refresh()
		}
	})
	readers.WatchSnapshot(b.frame.Get, func(_, _ *composerFrame) { value.Set(state.comp.chooserQuery) })
	c := ui.Current()
	placeholder := func() string {
		return i18n.TextFor(i18n.ResolveLocaleIn(c), "composerCompletionFilterPlaceholder", nil)
	}
	box := ui.Row().Key("chooser-filter-wrap").Style(s.Width(136), s.MinWidth(76), s.Shrink(1), s.MinHeight(24), s.Padding(0, 6), s.Gap(4), s.Align(s.Center))
	box.Style(s.Dynamic(func() s.Attr { return controlSurfaceStyle(tokens.Get()) }))
	overlay.ApplySearchRowFocus(box, 0)
	if trackFocus {
		ui.Watch(box.FocusWithin, func(focused, wasFocused bool) {
			if !b.current() || state.comp.chooserKind != TriggerMention {
				return
			}
			if focused {
				// Loading can change before the native input receives focus.
				state.comp.chooserAutoFocused = true
			} else if wasFocused {
				state.comp.completionOpen = false
				state.Refresh()
			}
		})
	}
	box.Children(func() {
		ui.Icon(icons.Search()).Style(s.Width(11.5), s.Height(11.5), paintutil.MutedText(tokens), s.NoShrink(true)).AccessHidden(true)

		inp := input.SearchInput(value, input.SearchOptions{
			Placeholder:        placeholder,
			HideIcon:           true,
			DisableEscapeClear: true,
			Size:               button.Compact,
			Appearance:         input.Borderless,
		})
		inp.Ref(&state.comp.chooserFilterInput).Style(s.SelectionColor(func() s.Color { return tokens.Get().Selection.TextSurface }))

		inp.AutoFocus()
		if !trackFocus {
			state.comp.chooserAutoFocused = true
		}
		hub := overlay.NewInputHub()
		mount.ObserveInput(box, func(ev ui.InputEvent) { hub.Dispatch(ev) })
		preedit := overlay.TrackPreedit(inp, hub)
		inp.OnTextKey(func(k ui.TextKey) bool {
			if preedit.Composing(k) {
				return k.Key == ui.KeyTab || k.Key == ui.KeyEnter || k.Key == ui.KeyEscape
			}
			if !available() {
				return true
			}
			f := b.frame.Peek()
			if f.session.trigger.RawQuery == k.Text() && f.session.moveRow(k, state) {
				return true
			}
			defer state.Refresh()
			if k.Key == ui.KeyEscape && k.Mods == 0 {
				state.resetCompletionPopup()
				state.ed.editorHandle.Focus()
				return true
			}
			handled := f.session.navigateChooser(k, state, f.o)
			if handled && state.comp.chooserKind == "" {
				state.ed.editorHandle.Focus()
			}
			return handled
		})
	})
}

func renderCategoryTab(
	state *State,
	session completionSession,
	tabIdx int,
	catID string,
	label string,
	icon *ui.SVG,
	reduced bool,
	onTextChange func(string),
) {
	selected := strings.EqualFold(session.effectiveCategory, catID)

	tab := button.Button(label, button.Options{
		Style: button.Style{
			Size:     button.Compact,
			Variant:  button.Quiet,
			Selected: prop.Flag(selected),
		},
		Icon: func() *ui.SVG { return icon },
	}).KeepFocus().TabStop(false)
	mount.BindGuardedClick(tab, func() bool { return session.popupAvailable() }, func() {
		selectCompletionCategory(state, session, catID, nil, onTextChange)
		state.Refresh()
		if session.trigger.Explicit {
			state.comp.chooserFilterInput.Focus()
		} else {
			state.ed.editorHandle.Focus()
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

func buildCompletionVirtualSlots(session completionSession, dstSlots []completionVirtualSlot, dstMap []int) ([]completionVirtualSlot, []int, float32) {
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
				if categoryGroupLabel(catKey, session.categories) != "" {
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

func resolveCompletionVirtualSlots(state *State, session completionSession) ([]completionVirtualSlot, []int, float32) {
	c := ui.Current()
	locale := c.Locale()
	if session.fromRankCache && state.comp.rankCache.valid {
		cache := &state.comp.rankCache
		if cache.slotsValid && cache.slotsLocale == locale {
			return cache.slots, cache.slotsMatchToIdx, cache.slotsTotalH
		}
		slots, matchToSlot, totalH := buildCompletionVirtualSlots(session, cache.slots, cache.slotsMatchToIdx)
		cache.slots = slots
		cache.slotsMatchToIdx = matchToSlot
		cache.slotsTotalH = totalH
		cache.slotsLocale = locale
		cache.slotsValid = true
		return slots, matchToSlot, totalH
	}
	return buildCompletionVirtualSlots(session, nil, nil)
}

func renderCompletionList(
	state *State,
	o resolvedOptions,
	session completionSession,
	palette composerPalette,
	popupWidth float32,
	listMaxH float32,
	tokens ui.Reader[*theme.Tokens],
	dir ui.Reader[ui.Direction],
	measureCache *textmeasure.Table,
) {
	virtualize := len(session.matches) > completionVirtualThreshold
	if virtualize && session.hasVariantRows {
		tok := *tokens.Peek()
		for i := range session.matches {
			item := &session.matches[i].item
			if len(item.Variants) > 0 && !isFolderMention(session.trigger.Kind, *item) && shouldStackVariants(measureCache, tok, popupWidth, *item) {
				virtualize = false
				break
			}
		}
	}

	if state.comp.completionScroll == nil {
		state.comp.completionScroll = ui.NewScrollState()
	}
	list := ui.ScrollView().Style(s.Width(s.Fill), s.MinWidth(0), s.MinHeight(0), s.Overflow(s.Scroll), s.MaxHeight(listMaxH), s.Padding(4, 6, 8, 6), s.Gap(completionRowGap)).TrackScroll(state.comp.completionScroll)
	readers.WatchFloat32(func() float32 { return list.Size().Get().Height }, func(h, _ float32) {
		if h > 0 {
			state.comp.completionViewportHeight = h
		}
	})
	if len(session.matches) > max(1, o.Completion.MaxVisible) && len(session.matches)*completionRowEstimateHeight > int(listMaxH) {
		list.Style(s.Height(listMaxH))
	}
	cursor := session.cursor
	cursor.rows = nil
	cursor.reveal = nil
	var slots []completionVirtualSlot
	var matchToSlot []int
	var totalH float32
	if virtualize {
		slots, matchToSlot, totalH = resolveCompletionVirtualSlots(state, session)
		scroll := state.comp.completionScroll
		cursor.reveal = func(index int) {
			slot := slots[matchToSlot[index]]
			h := state.comp.completionViewportHeight
			if h <= 0 {
				h = listMaxH
			}
			inner := max(float32(completionRowEstimateHeight), h-12)
			if slot.y < scroll.Y() {
				scroll.ScrollTo(0, slot.y)
			} else if bottom := slot.y + slot.height; bottom > scroll.Y()+inner {
				scroll.ScrollTo(0, max(0, bottom-inner))
			}
		}
	}
	list.Children(func() {
		ui.Dynamic(func() {
			// The enclosing frame owns content and font changes. Scrolling
			// virtual rows also needs the current typography and path palette.
			tok := *tokens.Peek()
			if o.compLoading && len(session.matches) == 0 {
				ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8), s.Padding(10, 8)).Children(func() {
					if o.reduced {
						theme.WithReducedMotion(readers.FlagOf(prop.True), func() {
							spinner.Spinner(spinner.Options{Size: spinner.Small}).AccessHidden(true)
						}).Style(s.NoShrink(true))
					} else {
						spinner.Spinner(spinner.Options{Size: spinner.Small}).AccessHidden(true)
					}
					ui.Text(i18n.Text("composerCompletionLoading", nil)).
						Style(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Muted))
				})
				return
			}
			if len(session.matches) == 0 {
				empty := prop.ReadText(o.Completion.EmptyText)
				if empty == "" {
					empty = i18n.Text("composerCompletionEmpty", nil)
				}
				ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Padding(10, 8)).Children(func() {
					ui.Text(empty).Style(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Muted))
				})
				return
			}

			clear(cursor.rows)
			cursor.rows = cursor.rows[:0]
			rows := completionRows{active: cursor.active,
				state: state, options: o, session: session, palette: palette, tokens: tokens, dir: dir,
				measure: measureCache, width: popupWidth,
				pathIcons: icons.NewFileTypePalette(&tok, tok.Text.Muted),
			}
			if virtualize {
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
					cursor.reveal(state.comp.activeIndex)
				}
				maxScroll := max(float32(0), totalH-innerH)
				if state.comp.completionScroll.Y() > maxScroll {
					state.comp.completionScroll.ScrollTo(0, maxScroll)
				}

				scrollY := state.comp.completionScroll.Y()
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
						ui.Box().Key("virt-top").Style(s.Width(s.Fill), s.Height(topH), s.NoShrink(true)).AccessHidden(true)
					}
				}
				for si := startSlot; si < endSlot; si++ {
					slot := slots[si]
					if slot.isHeader {
						renderGroupCaption(slot.catKey, session.categories, slot.topSpace, tok)
						continue
					}
					rows.render(slot.matchIdx)
				}
				if endSlot < len(slots) && endSlot > 0 {
					lastBottom := slots[endSlot-1].y + slots[endSlot-1].height
					if botH := totalH - lastBottom - completionRowGap; botH > 0 {
						ui.Box().Key("virt-bottom").Style(s.Width(s.Fill), s.Height(botH), s.NoShrink(true)).AccessHidden(true)
					}
				}
				return
			}

			lastGroup := ""
			for i := range session.matches {
				m := &session.matches[i]
				if session.groupHeaders > 0 {
					catKey := completionGroupKey(m.item.Category)
					if catKey != lastGroup {
						lastGroup = catKey
						renderGroupCaption(catKey, session.categories, i > 0, tok)
					}
				}
				rows.render(i)
			}
		})
	})
	state.comp.scrollToActive = false
}

func renderGroupCaption(catKey string, categories []CompletionCategory, topSpace bool, tok theme.Tokens) {
	title := categoryGroupLabel(catKey, categories)
	if title == "" {
		return
	}
	padTop := float32(4)
	if topSpace {
		padTop = 7
	}
	ui.Row().Key("group-"+keyPart(catKey)).Style(s.Width(s.Fill), s.Padding(padTop, 8, 2, 8)).Children(func() {
		ui.Text(title).Style(s.FontSize(tok.Typography.Caption), s.FontWeight(600), s.TextColor(tok.Text.Muted), s.SingleLine(true))
	})
}

func triggerSectionTitle(kind composercore.TriggerKind) string {
	switch kind {
	case composercore.TriggerMention:
		return i18n.Text("composerCompletionFiles", nil)
	case composercore.TriggerEntity:
		return i18n.Text("composerCompletionEntities", nil)
	case composercore.TriggerSkill:
		return i18n.Text("composerCompletionSkills", nil)
	case composercore.TriggerCommand:
		return i18n.Text("composerCompletionCommands", nil)
	default:
		return i18n.Text("composerCompletionEntities", nil)
	}
}

func categoryGroupLabel(catKey string, categories []CompletionCategory) string {
	for _, cat := range categories {
		if strings.EqualFold(strings.TrimSpace(cat.ID), catKey) && cat.Label != "" {
			return cat.Label
		}
	}
	switch catKey {
	case "file":
		return i18n.Text("composerCompletionFileCategory", nil)
	case "folder":
		return i18n.Text("composerCompletionFolderCategory", nil)
	case "model":
		return i18n.Text("composerCompletionModels", nil)
	case "session":
		return i18n.Text("composerCompletionSessions", nil)
	default:
		return catKey
	}
}
