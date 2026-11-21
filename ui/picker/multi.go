package picker

import (
	"math"
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type comboComposition struct {
	enter          bool
	filterOnReopen bool
}

func (s *comboComposition) prepare(cb ui.ComboboxParts) bool {
	composing := cb.Input.Composing()
	cb.Input.OnTextKey(func(k ui.TextKey) bool {
		s.enter = composing && k.Key == ui.KeyEnter
		return false
	})
	suppress := s.enter
	s.enter = false
	if suppress {
		if _, chosen := cb.Chosen(); chosen {
			// MyGo can commit preedit and confirm an old candidate on the
			// same Enter. Keep the committed text and restore its results.
			cb.SetOpen(true)
			s.filterOnReopen = true
		}
	}
	if !cb.Open() || cb.Filtering() {
		s.filterOnReopen = false
	}
	return suppress
}

func (s *comboComposition) chosen(cb ui.ComboboxParts, firstEnabled string) (string, bool) {
	id, chosen := cb.Chosen()
	if !chosen && s.filterOnReopen && firstEnabled != "" && cb.Input.Submitted() {
		cb.SetOpen(false)
		return firstEnabled, true
	}
	return id, chosen
}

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
		summary := selectSummary(c, ids, choices, o)
		font := theme.FontBody
		inputHeight, chipHeight, iconSize := float32(28), float32(28), float32(16)
		if o.Variant == SelectMinimal {
			font = 13
			inputHeight, chipHeight, iconSize = 24, 24, 14
		}
		compactSingle := o.Variant == SelectMinimal && single != nil && len(ids) > 0 && *query == ""
		compactMulti := o.Variant == SelectMinimal && multiple != nil && len(ids) > 0 && *query == "" && !frame.FocusWithin()
		compactEditor := compactSingle || compactMulti
		var cb ui.ComboboxParts
		draft := ui.Local(frame, "search-draft", func() selectDraft { return selectDraft{} })
		composition := ui.Local(frame, "search-composition", func() comboComposition { return comboComposition{} })
		if draft.query != query {
			draft.discard()
			draft.query = query
			*composition = comboComposition{}
		}
		frame.Children(func() {
			vertical, insetStart, insetEnd, gap := float32(4), float32(12), float32(12), float32(6)
			if o.Variant == SelectMinimal {
				vertical, insetStart, insetEnd = 0, 8, 6
				if removable && len(ids) > 0 {
					insetStart = 4
				}
				if compactSingle {
					// Summary text + gap + 2px editor slot matches Select-09's trailing inset.
					insetEnd = 0
				}
			}
			values := ui.Row(c).MinWidth(0).Grow(1).Gap(gap).Padding(vertical, 0).PaddingStart(insetStart).PaddingEnd(insetEnd).AlignItems(ui.Center)
			// Single-choice SelectMinimal stays on one 24-DIP row regardless of Clearable,
			// so the retained editor never wraps below a long label when focused.
			if o.Variant != SelectMinimal || single == nil {
				values.Wrap()
			}
			if o.Variant == SelectMinimal && single != nil && summary != "" && *query == "" {
				values.Tooltip(summary)
			}
			values.Children(func() {
				var selectedIcon, selectedText ui.Element
				if removable {
					for _, id := range ids {
						c.Key("tag:" + id)
						label, glyph := selectLabel(c, id, choices, o)
						chip := ui.Row(c).MaxWidthPercent(100).MinWidth(0).MinHeight(chipHeight).Gap(4).PaddingStart(8).Radius(4).AlignItems(ui.Center)
						styleSelectChip(c, chip).Children(func() {
							if glyph != nil {
								ui.Icon(c, glyph).Size(14, 14).Shrink(0).AccessHidden(true)
							}
							ui.Text(c, label).FontSize(font).SingleLine().MinWidth(0).Shrink(1)
							selectAction(c, i18n.Text(c, "selectRemove", map[string]any{"label": label}), icons.X(), o.Disabled || o.Loading, o.Variant).OnClick(func() {
								if i := slices.Index(*multiple, id); i >= 0 {
									*multiple = slices.Delete(*multiple, i, i+1)
									selectChanged(o)
								}
							})
						})
					}
				} else if len(ids) > 0 && *query == "" {
					if single != nil {
						_, glyph := selectLabel(c, *single, choices, o)
						if glyph != nil {
							selectedIcon = ui.Icon(c, glyph).Size(iconSize, iconSize).Shrink(0).AccessHidden(true)
						}
					}
					selectedText = ui.Text(c, summary).FontSize(font).SingleLine().MinWidth(0).MaxWidthPercent(75).Shrink(1).AccessHidden(true)
					if compactEditor {
						selectedText.MaxWidthPercent(100)
					}
				}
				c.Key(query)
				cb = ui.ComboboxBase(c, query)
				placeholder := selectPlaceholder(c, o)
				if len(ids) > 0 {
					placeholder = ""
				}
				cb.Input.Height(inputHeight).Padding(0).FontSize(font).Label(o.Label).Description(summary).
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
		suppress := composition.prepare(cb)
		if unavailable {
			cb.SetOpen(false)
		}
		highlighted, firstEnabled := "", ""
		cb.Popup(func(panel ui.Element) {
			panel.Role(ui.RoleListBox).Multiselectable(multiple != nil).Label(o.Label)
			selectPopup(c, panel, frame, o, func() {
				if selectStatus(c, o) {
					return
				}
				group, count := "", 0
				needle := ""
				if cb.Filtering() || composition.filterOnReopen {
					needle = strings.ToLower(strings.TrimSpace(*query))
				}
				for _, choice := range uniqueChoices(choices, selectOptionID) {
					if !MatchOption(choice, needle) {
						continue
					}
					if choice.Group != group {
						group = choice.Group
						if group != "" {
							selectHeading(c, group)
						}
					}
					c.Key(choice.ID)
					var item ui.Element
					if choice.Disabled {
						item = ui.Row(c).Role(ui.RoleOption)
					} else {
						if firstEnabled == "" {
							firstEnabled = choice.ID
						}
						item = cb.Item(choice.ID).Role(ui.RoleOption)
					}
					if !choice.Disabled && item.Highlighted() {
						highlighted = choice.ID
					}
					selectOptionFace(c, item, choice, slices.Contains(ids, choice.ID), multiple != nil, o.Variant == SelectMinimal)
					count++
				}
				if count == 0 {
					ui.Text(c, i18n.Text(c, "selectEmpty", nil)).Padding(8, 12).TextColor(c.Theme().TextMuted)
				}
			})
		})
		id, chosen := composition.chosen(cb, firstEnabled)
		// The native read-only editor does not emit Submitted on Enter. Keep its
		// navigation/highlight, and confirm that highlighted option via its shortcut.
		if o.Query == nil && cb.Open() && highlighted != "" && cb.Input.Shortcut(0, ui.KeyEnter) {
			id, chosen = highlighted, true
			cb.SetOpen(false)
		}
		changed := false
		if chosen && !suppress && !unavailable && !o.Loading && o.Error == "" {
			for _, choice := range choices {
				if choice.ID != id {
					continue
				}
				if !choice.Disabled {
					*query = ""
					composition.filterOnReopen = false
					if multiple != nil {
						selectToggle(multiple, id)
						cb.SetOpen(true)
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
		}
		draft.open = cb.Open()
		selectFrameState(c, frame, o, cb.Open())
		if changed {
			selectChanged(o)
		}
	})
}
