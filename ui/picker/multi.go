package picker

import (
	"math"
	"slices"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/searchmatch"
	"github.com/mira-lake/mila-ui/ui/divider"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// MultiSelect edits an ordered caller-owned set of IDs. Native ComboboxBase
// keeps arrow navigation, highlight, focus and dismissal (or a popup-hosted
// search header when Query != nil and PopupSearch is set); explicit
// confirmation toggles one ID and retains the popup for further choices. No
// typed value is added unless it is an enabled provided option. Options
// OnChange observes one selection action, not search edits. Clear/removal never
// depend on current filtering and preserve other IDs, including those absent
// from the directory.
func MultiSelect(c *ui.Context, selected *[]string, choices []SelectOption, o MultiSelectOptions) ui.Element {
	if o.Query != nil && o.PopupSearch {
		return selectPopupSearch(c, nil, selected, choices, o.SelectOptions, o.Removable)
	}
	return selectCombo(c, nil, selected, choices, o.SelectOptions, o.Removable)
}

func selectCombo(c *ui.Context, single *string, multiple *[]string, choices []SelectOption, o SelectOptions, removable bool) ui.Element {
	return selectField(c, o, func(frame ui.Element) {
		unavailable := selectUnavailable(c, frame)
		query := o.Query
		if query == nil {
			query = ui.Local(frame, "query", func() string { return "" })
		}
		ids := []string(nil)
		if multiple != nil {
			ids = *multiple
		} else if *single != "" {
			ids = []string{*single}
		}
		summary, tags := selectSummary(frame, ids, choices, o.MissingLabels, removable)
		font := theme.TokensOf(c).Typography.Body
		inputHeight, chipHeight, iconSize := float32(28), float32(28), float32(16)
		if o.Variant == SelectMinimal {
			font = theme.TokensOf(c).Typography.Label
			inputHeight, chipHeight, iconSize = 24, 24, 14
		}
		compactSingle := o.Variant == SelectMinimal && single != nil && len(ids) > 0 && *query == ""
		compactMulti := o.Variant == SelectMinimal && multiple != nil && len(ids) > 0 && *query == "" && !frame.FocusWithin()
		compactEditor := compactSingle || compactMulti
		var cb ui.ComboboxParts
		draft := ui.Local(frame, "search-draft", func() selectDraft { return selectDraft{} })
		composition := ui.Local(frame, "search-composition", func() comboComposition { return comboComposition{} })
		panelHandle := handlepool.Local(c, frame, "combo-popup-handle")
		if draft.query != query || draft.key == "" {
			draft.discard()
			draft.query = query
			draft.key = nextPickerKey("picker-combo-")
			*composition = comboComposition{}
		}
		frame.Children(func() {
			vertical, insetStart, insetEnd, gap := float32(4), float32(12), float32(12), float32(6)
			if o.Variant == SelectMinimal {
				vertical, insetStart, insetEnd = 0, 8, 6
				if removable && len(ids) > 0 {
					insetStart = 4
				}
				if o.FlushLeading {
					insetStart = 0
				}
				if compactSingle {
					// Summary text + gap + 2px editor slot preserves SelectMinimal's trailing inset.
					insetEnd = 0
				}
			}
			values := ui.Row(c).MinWidth(0).Grow(1).Gap(gap).Padding(vertical, 0).PaddingStart(insetStart).PaddingEnd(insetEnd).AlignItems(ui.Center)
			// Single-choice SelectMinimal stays on one 24-DIP row regardless of Clearable,
			// so the retained editor never wraps below a long label when focused.
			if o.Variant != SelectMinimal || single == nil {
				values.Wrap()
			}
			if o.Variant == SelectMinimal && single != nil && summary.text != "" && *query == "" {
				values.Tooltip(summary.text)
			}
			values.Children(func() {
				var selectedIcon, selectedText ui.Element
				if removable {
					renderSelectedChips(c, ids, tags, font, chipHeight, nil)
				} else if len(ids) > 0 && *query == "" {
					if single != nil && summary.icon != nil {
						selectedIcon = ui.Icon(c, summary.icon).Size(iconSize, iconSize).Shrink(0).AccessHidden(true)
					}
					selectedText = ui.Text(c, summary.text).FontSize(font).SingleLine().MinWidth(0).MaxWidthPercent(75).Shrink(1).AccessHidden(true)
					if compactEditor {
						selectedText.MaxWidthPercent(100)
					}
				}
				c.Key(draft.key)
				cb = ui.ComboboxBase(c, query)
				placeholder := selectPlaceholder(c, o)
				if len(ids) > 0 {
					placeholder = ""
				}
				cb.Input.Height(inputHeight).Padding(0).FontSize(font).Label(o.Label).Description(summary.text).
					Placeholder(placeholder).ReadOnly(o.Query == nil).Disabled(o.Disabled).Busy(o.Loading).Invalid(o.Invalid || o.Error != "").FocusRing(false).AutoComplete(ui.AutoCompleteList)
				if o.Variant == SelectMinimal {
					composing := cb.Input.Composing()
					if composing && single != nil {
						// Preedit text is not in query until the input method commits it.
						// Give it the same space as typed search without changing the ID.
						selectedIcon.Hidden(true)
						selectedText.Hidden(true)
						values.PaddingEnd(6).Tooltip("")
					}
					if compactEditor && !composing {
						// Keep the native editor mounted, so focus and query identity survive
						// the transition from a quiet selected value to editable search.
						cb.Input.MinWidth(0).Width(2).Shrink(0)
					} else {
						display := *query
						if display == "" && len(ids) == 0 && !composing {
							display = placeholder
						}
						tw, _ := c.MeasureText(0, ui.Span{Text: display, Font: c.Theme().Font, Size: font})
						target := float32(math.Ceil(float64(tw))) + 2
						if composing || *query != "" || (multiple != nil && frame.FocusWithin()) {
							target = max(float32(math.Ceil(float64(tw)))+6, 72)
						}
						cb.Input.MinWidth(0).Width(target)
					}
				} else {
					cb.Input.MinWidth(36).Grow(1)
				}
			})
			if draft.open && !unavailable && !cb.Open() && panelHandle.FocusWithin(c) {
				cb.SetOpen(true)
			}
			selectClear(c, frame, o, ids, func() {
				if multiple != nil {
					*multiple = nil
				} else {
					*single = ""
				}
				*query = ""
				cb.SetOpen(false)
			})
			c.Key("disclose")
			selectAction(c, i18n.Text(c, "selectOpen", nil), selectDiscloseIcon(cb.Open()), o.Disabled, o.Variant).TabStop(false).OnClick(func() {
				open := !cb.Open()
				if !open {
					*query = ""
				}
				cb.SetOpen(open)
				cb.Input.Focus()
			})
		})
		frame.OnClick(func() {
			if !unavailable {
				cb.Input.Focus()
				cb.SetOpen(true)
			}
		})
		submit := composition.prepare(c, cb, *query, multiple != nil)
		watchNativePopup(c, frame, cb.Open(), cb.SetOpen)
		if multiple == nil || !cb.Open() || *query != "" {
			composition.clearPin()
		}
		pinnedStep := composition.pinnedStep
		composition.pinnedStep = 0
		highlighted, firstEnabled := "", ""
		cb.Popup(func(panel ui.Element) {
			panel.Bind(panelHandle).Role(ui.RoleListBox).Multiselectable(multiple != nil).Label(o.Label)
			if panel.OverlayShortcut(0, ui.KeyEscape) {
				cb.SetOpen(false)
				cb.Input.Focus()
			}
			selectPopup(c, panel, frame, o, func() {
				if selectStatus(c, o) {
					return
				}
				renderUnavailableSelectedChips(c, panel, ids, multiple, choices, o, func() bool {
					return !selectUnavailable(c, frame) && frame.InView() && !o.Loading && o.Error == "" && cb.Open()
				}, func() {
					cb.SetOpen(true)
					cb.Input.Focus()
				})
				selectedSet := populateSelectedSet(panel, ids)
				if selectedSet != nil {
					defer clear(selectedSet)
				}
				unique := uniqueChoices(choices, selectOptionID)
				reserveIcon := hasAnySelectIcon(unique)
				group, count := "", 0
				var matchQuery searchmatch.Query
				if cb.Filtering() || composition.filterOnReopen {
					matchQuery = searchmatch.Compile(*query, searchmatch.ModeSubstring)
				}
				ptrMoved := false
				if composition.pinnedID != "" {
					if !matchQuery.Empty() {
						composition.clearPin()
					} else {
						_, _, hasPtr := panel.PointerPosition()
						wx, wy, inWindow := c.Root().PointerPosition()
						ptrMoved = hasPtr && inWindow && composition.hasPinnedPtr && overlay.PointerMoved(wx, wy, composition.pinnedPtr[0], composition.pinnedPtr[1], 1e-3)
						if inWindow {
							composition.pinnedPtr, composition.hasPinnedPtr = [2]float32{wx, wy}, true
						}
						pinnedIdx := popupSearchIndexByID(unique, composition.pinnedID)
						if pinnedIdx < 0 {
							composition.clearPin()
						} else if pinnedStep != 0 {
							delta := 1
							steps := pinnedStep
							if steps < 0 {
								delta, steps = -1, -steps
							}
							for range steps {
								if next := popupSearchStep(unique, pinnedIdx, delta); next >= 0 {
									pinnedIdx = next
								}
							}
							composition.pinnedID = unique[pinnedIdx].ID
							composition.pinnedScroll = true
						}
					}
				}
				for _, choice := range unique {
					if !matchOptionQuery(choice, matchQuery) {
						continue
					}
					if choice.Group != group {
						group = choice.Group
						if group != "" {
							selectHeading(c, group)
						}
					}
					c.Key(pickerSafeKey("", choice.ID))
					var item ui.Element
					if choice.Disabled {
						item = ui.Row(c).Role(ui.RoleOption)
					} else {
						if firstEnabled == "" {
							firstEnabled = choice.ID
						}
						item = cb.Item(choice.ID).Role(ui.RoleOption)
					}
					isHL := false
					if !choice.Disabled {
						if composition.pinnedID != "" {
							if ptrMoved && item.Hovered() && choice.ID != composition.pinnedID {
								composition.pinnedID = choice.ID
								c.Invalidate()
							}
							isHL = choice.ID == composition.pinnedID
							item.AccessSelected(isHL)
							if isHL && composition.pinnedScroll {
								item.ScrollIntoView()
							}
						} else {
							isHL = item.Highlighted()
						}
						if isHL {
							highlighted = choice.ID
						}
					}
					selectOptionFaceState(c, item, choice, isSelectedID(ids, selectedSet, choice.ID), multiple != nil, o.Variant == SelectMinimal, isHL, reserveIcon, matchQuery, nil, nil)
					count++
				}
				composition.pinnedScroll = false
				if count == 0 {
					ui.Text(c, i18n.Text(c, "selectEmpty", nil)).Padding(8, 12).TextColor(c.Theme().TextMuted)
				}
			})
		})
		id, chosen := submit.chosen(cb, highlighted, firstEnabled, multiple != nil)
		// The native read-only editor does not emit Submitted on Enter. Keep its
		// navigation/highlight, and confirm that highlighted option via its shortcut.
		if o.Query == nil && cb.Open() && highlighted != "" && cb.Input.Shortcut(0, ui.KeyEnter) {
			id, chosen = highlighted, true
			if multiple == nil {
				cb.SetOpen(false)
			}
		}
		id, chosen = composition.confirmed(c, frame, frame, id, chosen)
		changed := false
		if chosen && !unavailable && frame.InView() && !o.Loading && o.Error == "" {
			for _, choice := range choices {
				if choice.ID != id {
					continue
				}
				if !choice.Disabled {
					*query = ""
					composition.filterOnReopen = false
					if multiple != nil {
						selectToggle(multiple, id)
						composition.pinnedID = id
						composition.pinnedScroll = true
						if wx, wy, ok := c.Root().PointerPosition(); ok {
							composition.pinnedPtr, composition.hasPinnedPtr = [2]float32{wx, wy}, true
						} else {
							composition.hasPinnedPtr = false
						}
						cb.SetOpen(true)
						c.Invalidate()
						changed = true
					} else if *single != id {
						*single = id
						changed = true
					}
				}
				break
			}
		}
		// MyGo may dismiss the popup before constructing the next set of parts.
		if !cb.Open() {
			draft.discard()
			composition.clearPin()
		}
		draft.open = cb.Open()
		selectFrameState(c, frame, o, cb.Open())
		if changed {
			selectChanged(o)
		}
	})
}

func renderSelectedChips(c *ui.Context, ids []string, tags []selectValueLabel, font, chipHeight float32, onClick func()) {
	for i, id := range ids {
		c.Key(pickerSafeKey("tag:", id))
		label, glyph := tags[i].text, tags[i].icon
		chip := ui.Row(c).MaxWidthPercent(100).MinWidth(0).MinHeight(chipHeight).Gap(4).Padding(0, 8).Radius(theme.TokensOf(c).Radius.Small).AlignItems(ui.Center)
		if onClick != nil {
			chip.OnClick(onClick)
		}
		styleSelectChip(c, chip).Children(func() {
			if glyph != nil {
				ui.Icon(c, glyph).Size(14, 14).Shrink(0).AccessHidden(true)
			}
			ui.Text(c, label).FontSize(font).SingleLine().MinWidth(0).Shrink(1)
		})
	}
}

func populateSelectedSet(owner ui.Element, ids []string) map[string]struct{} {
	if len(ids) <= 8 {
		return nil
	}
	const maxReusableIDs = 256
	var set map[string]struct{}
	if len(ids) <= maxReusableIDs {
		// Reuse empty map storage on the popup without retaining host IDs
		// between builds or pinning a large selection's peak capacity.
		set = *ui.Local(owner, "selected-id-set", func() map[string]struct{} {
			return make(map[string]struct{}, len(ids))
		})
	} else {
		set = make(map[string]struct{}, len(ids))
	}
	for _, id := range ids {
		set[id] = struct{}{}
	}
	return set
}

func isSelectedID(ids []string, set map[string]struct{}, id string) bool {
	if set != nil {
		_, ok := set[id]
		return ok
	}
	return slices.Contains(ids, id)
}

type unavailableSelectedTag struct {
	id, label string
}

func collectUnavailableSelectedTags(ids []string, choices []SelectOption, missing map[string]string) []unavailableSelectedTag {
	if len(ids) == 0 {
		return nil
	}
	var byID map[string]*SelectOption
	var seen map[string]struct{}
	if len(ids) > 8 {
		if len(choices) > 8 {
			byID = make(map[string]*SelectOption, len(ids))
			indexSelectedOptions(byID, ids, choices)
		} else {
			seen = make(map[string]struct{}, len(ids))
		}
	}
	var out []unavailableSelectedTag
	for _, id := range ids {
		var choice *SelectOption
		if byID != nil {
			var ok bool
			choice, ok = byID[id]
			if !ok {
				continue
			}
			delete(byID, id)
		} else {
			if seen != nil {
				if _, dup := seen[id]; dup {
					continue
				}
				seen[id] = struct{}{}
			} else if slices.ContainsFunc(out, func(tag unavailableSelectedTag) bool { return tag.id == id }) {
				continue
			}
			choice = firstSelectOption(id, choices)
		}
		if choice != nil && !choice.Disabled {
			continue
		}
		out = append(out, unavailableSelectedTag{
			id:    id,
			label: optionLabel(id, choice, missing).text,
		})
	}
	return out
}

type unavailSelectedOwner struct {
	ptr *[]string
	key string
}

// renderUnavailableSelectedChips exposes per-ID removal inside the popup for
// selected IDs that cannot be toggled via option rows (out-of-catalog or
// disabled choices), independent of active search filtering.
func renderUnavailableSelectedChips(c *ui.Context, owner ui.Element, ids []string, multiple *[]string, choices []SelectOption, o SelectOptions, canAct func() bool, onRemoved func()) {
	if multiple == nil {
		return
	}
	tags := collectUnavailableSelectedTags(ids, choices, o.MissingLabels)
	if len(tags) == 0 {
		return
	}
	tok := theme.TokensOf(c)
	track := ui.Local(owner, "unavailable-selected-owner", func() unavailSelectedOwner { return unavailSelectedOwner{} })
	if track.ptr != multiple || track.key == "" {
		track.ptr = multiple
		track.key = nextPickerKey("picker-unavail-")
	}
	c.Key(track.key)
	ui.Column(c).FillWidth().MinWidth(0).Children(func() {
		c.Key("unavailable-selected-tags")
		ui.Row(c).FillWidth().MinWidth(0).Wrap().Gap(4).Padding(4, 8).AlignItems(ui.Center).Children(func() {
			for _, item := range tags {
				c.Key(pickerSafeKey("unavailable:", item.id))
				id, label := item.id, item.label
				chip := ui.Row(c).MaxWidthPercent(100).MinWidth(0).Height(treeMultiChipHeight).Gap(2).PaddingStart(8).PaddingEnd(2).Radius(tok.Radius.Small).AlignItems(ui.Center)
				styleSelectChip(c, chip).Children(func() {
					ui.Text(c, label).FontSize(tok.Typography.Caption).SingleLine().Ellipsis("…").MinWidth(0).Shrink(1).Tooltip(label)
					selectAction(c, i18n.Text(c, "selectRemove", map[string]any{"label": label}), icons.X(), o.Disabled || o.Loading || o.Error != "", SelectMinimal).KeepFocus().OnClick(func() {
						if canAct == nil || !canAct() {
							return
						}
						if idx := slices.Index(*multiple, id); idx >= 0 {
							*multiple = slices.Delete(*multiple, idx, idx+1)
							if onRemoved != nil {
								onRemoved()
							}
							selectChanged(o)
						}
					})
				})
			}
		})
		divider.Divider(c, divider.Options{Hairline: true, Decorative: true}).Margin(2, 0, 4, 0)
	})
}
