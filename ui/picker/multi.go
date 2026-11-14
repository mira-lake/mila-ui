package picker

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
	"slices"
	"strings"
)

// MultiSelect edits an ordered caller-owned set of IDs. Native ComboboxBase
// keeps arrow navigation, highlight, focus and dismissal; explicit confirmation
// toggles one ID and retains the popup for further choices. No typed value is
// added unless it is an enabled provided option. Options OnChange observes one
// selection action, not search edits. Clear/removal never depend on current
// filtering and preserve other IDs, including those absent from the directory.
func MultiSelect(c *ui.Context, selected *[]string, choices []SelectOption, o MultiSelectOptions) ui.Element {
	return selectCombo(c, nil, selected, choices, o.SelectOptions, o.Removable)
}

func selectCombo(c *ui.Context, single *string, multiple *[]string, choices []SelectOption, o SelectOptions, removable bool) ui.Element {
	frame := selectFrame(c, o)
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
	inputHeight, chipHeight := float32(28), float32(28)
	if o.Variant == SelectMinimal {
		font = 13
		inputHeight, chipHeight = 24, 24
	}
	compactSummary := o.Variant == SelectMinimal && single != nil && len(ids) > 0 && *query == "" && !frame.FocusWithin()
	var cb ui.ComboboxParts
	frame.Children(func() {
		vertical, inset := float32(4), float32(12)
		if o.Variant == SelectMinimal {
			vertical, inset = 0, 0
		}
		values := ui.Row(c).MinWidth(0).Grow(1).Gap(theme.SpaceMicro).Padding(vertical, inset).AlignItems(ui.Center)
		// An inline single value without a clear action keeps its retained
		// editor on the same row. Wrapping the one-DIP idle editor after a
		// long summary shifts subsequent fields
		// when focus leaves the picker, moving the pointer target mid-click.
		if o.Variant != SelectMinimal || single == nil || o.Clearable {
			values.Wrap()
		}
		values.Children(func() {
			if removable {
				for _, id := range ids {
					c.Key("tag:" + id)
					label, glyph := selectLabel(c, id, choices, o)
					ui.Row(c).MaxWidthPercent(100).MinWidth(0).MinHeight(chipHeight).Gap(4).PaddingStart(8).Radius(4).Background(c.Theme().SurfacePressed).AlignItems(ui.Center).Children(func() {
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
						ui.Icon(c, glyph).Size(16, 16).Shrink(0).AccessHidden(true)
					}
				}
				text := ui.Text(c, summary).FontSize(font).SingleLine().MinWidth(0).MaxWidthPercent(75).Shrink(1).AccessHidden(true)
				if compactSummary {
					text.MaxWidthPercent(100)
				}
			}
			c.Key("query")
			cb = ui.ComboboxBase(c, query)
			placeholder := selectPlaceholder(c, o)
			if len(ids) > 0 {
				placeholder = ""
			}
			cb.Input.MinWidth(36).Grow(1).Height(inputHeight).Padding(0).FontSize(font).Label(o.Label).Description(summary).
				Placeholder(placeholder).ReadOnly(o.Query == nil).Disabled(o.Disabled).Busy(o.Loading).Invalid(o.Invalid || o.Error != "").FocusRing(false).AutoComplete(ui.AutoCompleteList)
			if compactSummary {
				// Keep the native editor mounted, so focus and query identity survive
				// the transition from a quiet selected value to editable search.
				cb.Input.MinWidth(0).Width(1).Grow(0).Shrink(0)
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
		selectAction(c, i18n.Text(c, "selectOpen", nil), icons.ChevronDown(), o.Disabled, o.Variant).OnClick(func() { cb.SetOpen(!cb.Open()); cb.Input.Focus() })
	})
	frame.OnClick(func() {
		if !o.Disabled {
			cb.Input.Focus()
			cb.SetOpen(true)
		}
	})
	if o.Disabled {
		cb.SetOpen(false)
	}
	highlighted := ""
	cb.Popup(func(panel ui.Element) {
		panel.Role(ui.RoleListBox).Multiselectable(multiple != nil).Label(o.Label)
		selectPopup(c, panel, frame, o, func() {
			if selectStatus(c, o) {
				return
			}
			group, count := "", 0
			needle := ""
			if cb.Filtering() {
				needle = strings.ToLower(strings.TrimSpace(*query))
			}
			for _, choice := range choices {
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
					item = cb.Item(choice.ID).Role(ui.RoleOption)
				}
				if !choice.Disabled && item.Highlighted() {
					highlighted = choice.ID
				}
				selectOptionFace(c, item, choice, slices.Contains(ids, choice.ID), multiple != nil)
				count++
			}
			if count == 0 {
				ui.Text(c, i18n.Text(c, "selectEmpty", nil)).Padding(8, 12).TextColor(c.Theme().TextMuted)
			}
		})
	})
	id, chosen := cb.Chosen()
	// The native read-only editor does not emit Submitted on Enter. Keep its
	// navigation/highlight, and confirm that highlighted option via its shortcut.
	if o.Query == nil && cb.Open() && highlighted != "" && cb.Input.Shortcut(0, ui.KeyEnter) {
		id, chosen = highlighted, true
		cb.SetOpen(false)
	}
	if chosen && !o.Disabled && !o.Loading && o.Error == "" {
		for _, choice := range choices {
			if choice.ID == id && !choice.Disabled {
				if multiple != nil {
					selectToggle(multiple, id)
					cb.SetOpen(true)
					selectChanged(o)
				} else if *single != id {
					*single = id
					selectChanged(o)
				}
				*query = ""
				break
			}
		}
	}
	selectFrameState(c, frame, o)
	return frame
}
