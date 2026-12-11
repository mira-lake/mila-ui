package picker

import (
	"math"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/pickercore"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/divider"
	"github.com/mira-lake/mila-ui/ui/tag"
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
		ps := ui.Local(frame, "combo-scratch", func() pickerScratch { return pickerScratch{} })
		catalog := ps.bind(choices)
		summary, tags := selectSummary(ids, choices, catalog, nil, o.MissingLabels, removable, &ps.scratch)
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
			composition.core.Reset()
			ps.queryCache.Clear()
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
					renderSelectedChips(c, choices, tags, chipHeight, nil)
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
						tw, _ := c.MeasureText(0, ui.Span{Text: display, Font: theme.TokensOf(c).Typography.UIFont, Size: font})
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
					*multiple, _ = pickercore.ClearIDs(*multiple)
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
		decision := composition.prepare(c, cb, *query, multiple != nil)
		watchNativePopup(c, frame, cb.Open(), cb.SetOpen)
		if multiple == nil || !cb.Open() || *query != "" {
			composition.core.ClearPin()
		}
		pinnedStep := composition.core.TakePinnedStep()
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
				renderUnavailableSelectedChips(c, panel, ids, multiple, catalog, o, &ps.scratch, func() bool {
					return !selectUnavailable(c, frame) && frame.InView() && !o.Loading && o.Error == "" && cb.Open()
				}, func() {
					cb.SetOpen(true)
					cb.Input.Focus()
				})
				selectedLookup := pickercore.NewSelectedLookup(ids, &ps.scratch)
				defer selectedLookup.Release()
				unique := pickercore.UniqueIndices(catalog, &ps.scratch)
				reserveIcon := hasAnySelectIcon(choices, unique)
				var coreQuery pickercore.Query
				if decision.FilterActive {
					coreQuery = ps.queryCache.Compile(*query)
				} else {
					ps.queryCache.Clear()
				}
				_, _, hasPtr := panel.PointerPosition()
				wx, wy, inWindow := c.Root().PointerPosition()
				ptrMoved := composition.core.SyncPin(catalog, unique, !coreQuery.Empty(), hasPtr, inWindow, wx, wy, pinnedStep)
				filtered := pickercore.FilterOptions(catalog, unique, coreQuery, &ps.scratch)
				pinnedID := composition.core.PinnedID()
				pinnedScroll := composition.core.PinnedScroll()
				var groups pickercore.GroupTracker
				for _, optIdx := range filtered {
					choice := &choices[optIdx]
					if heading, ok := groups.Heading(choice.Group); ok {
						selectHeading(c, heading)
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
						if pinnedID != "" {
							if ptrMoved && item.Hovered() && composition.core.HoverPinned(choice.ID) {
								pinnedID = composition.core.PinnedID()
								c.Invalidate()
							}
							isHL = choice.ID == pinnedID
							item.AccessSelected(isHL)
							if isHL && pinnedScroll {
								item.ScrollIntoView()
							}
						} else {
							isHL = item.Highlighted()
						}
						if isHL {
							highlighted = choice.ID
						}
					}
					selectOptionFaceState(c, item, choice, selectedLookup.Contains(choice.ID), multiple != nil, o.Variant == SelectMinimal, isHL, reserveIcon, coreQuery, nil, nil)
				}
				composition.core.ClearPinnedScroll()
				if len(filtered) == 0 {
					ui.Text(c, i18n.Text(c, "selectEmpty", nil)).Padding(8, 12).TextColor(theme.TokensOf(c).Text.Muted)
				}
			})
		})
		id, chosen := resolveComboChoice(decision.Mode, cb, highlighted, firstEnabled, multiple != nil)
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
			if _, ok := pickercore.ValidateEnabledChoice(catalog, id); ok {
				*query = ""
				composition.core.ClearFilterOnReopen()
				if multiple != nil {
					*multiple = pickercore.ToggleID(*multiple, id)
					wx, wy, inWindow := c.Root().PointerPosition()
					composition.core.PinAfterToggle(id, inWindow, wx, wy)
					cb.SetOpen(true)
					c.Invalidate()
					changed = true
				} else if *single != id {
					*single = id
					changed = true
				}
			}
		}
		// MyGo may dismiss the popup before constructing the next set of parts.
		if !cb.Open() {
			draft.discard()
			composition.core.ClearPin()
			ps.releasePopup()
		}
		draft.open = cb.Open()
		selectFrameState(c, frame, o, cb.Open())
		if changed {
			selectChanged(o)
		}
	})
}

func renderSelectedChips(c *ui.Context, choices []SelectOption, tags []pickercore.SummaryItem, chipHeight float32, onClick func()) {
	for i := range tags {
		item := &tags[i]
		c.Key(pickerSafeKey("tag:", item.ID))
		var glyph *ui.SVG
		if item.Index >= 0 {
			glyph = choices[item.Index].Icon
		}
		chip := tag.Tag(c, item.Label, tag.Options{
			Icon:       glyph,
			Borderless: true,
		}).MinHeight(chipHeight).Padding(0, 8)
		if onClick != nil {
			chip.OnClick(onClick)
		}
		styleSelectChip(c, chip)
	}
}

type unavailSelectedOwner struct {
	ptr *[]string
	key string
}

type unavailableChipEnv struct {
	multiple  *[]string
	onChange  func()
	canAct    func() bool
	onRemoved func()
}

func (e *unavailableChipEnv) remove(id string) {
	if e.canAct == nil || !e.canAct() {
		return
	}
	if updated, removed := pickercore.RemoveID(*e.multiple, id); removed {
		*e.multiple = updated
		if e.onRemoved != nil {
			e.onRemoved()
		}
		if e.onChange != nil {
			e.onChange()
		}
	}
}

// renderUnavailableSelectedChips exposes per-ID removal inside the popup for
// selected IDs that cannot be toggled via option rows (out-of-catalog or
// disabled choices), independent of active search filtering.
func renderUnavailableSelectedChips(c *ui.Context, owner ui.Element, ids []string, multiple *[]string, catalog pickercore.OptionCatalog, o SelectOptions, scratch *pickercore.IndexScratch, canAct func() bool, onRemoved func()) {
	if multiple == nil {
		return
	}
	tags := pickercore.UnavailableSelected(catalog, ids, o.MissingLabels, scratch)
	if len(tags) == 0 {
		return
	}
	track := ui.Local(owner, "unavailable-selected-owner", func() unavailSelectedOwner { return unavailSelectedOwner{} })
	if track.ptr != multiple || track.key == "" {
		track.ptr = multiple
		track.key = nextPickerKey("picker-unavail-")
	}
	env := &unavailableChipEnv{
		multiple:  multiple,
		onChange:  o.OnChange,
		canAct:    canAct,
		onRemoved: onRemoved,
	}
	disabled := o.Disabled || o.Loading || o.Error != ""
	c.Key(track.key)
	ui.Column(c).FillWidth().MinWidth(0).Children(func() {
		c.Key("unavailable-selected-tags")
		ui.Row(c).FillWidth().MinWidth(0).Wrap().Gap(4).Padding(4, 8).AlignItems(ui.Center).Children(func() {
			for i := range tags {
				id, label := tags[i].ID, tags[i].Label
				c.Key(pickerSafeKey("unavailable:", id))
				chip := tag.Tag(c, label, tag.Options{
					Borderless:   true,
					Disabled:     disabled,
					ReduceMotion: o.ReduceMotion,
					CloseLabel:   i18n.Text(c, "selectRemove", map[string]any{"label": label}),
					OnClose:      func() { env.remove(id) },
				}).Height(treeMultiChipHeight).Tooltip(label)
				styleSelectChip(c, chip)
			}
		})
		divider.Divider(c, divider.Options{Hairline: true, Decorative: true}).Margin(2, 0, 4, 0)
	})
}
