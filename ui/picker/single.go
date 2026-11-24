package picker

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Select edits a single caller-owned ID. Without Query it uses SelectBase;
// editable search uses ComboboxBase unless PopupSearch is set, which keeps a
// non-editable trigger and hosts search in the floating popup header. Arrows
// highlight, Enter confirms and Escape dismisses. Empty ID means no choice. No
// first-option fallback or free creation occurs. Key before construction, and
// observe options OnChange for selection changes only. Query editing alone
// never reports a selection change.
func Select(c *ui.Context, selected *string, choices []SelectOption, o SelectOptions) ui.Element {
	if o.Query != nil {
		if o.PopupSearch {
			return selectPopupSearch(c, selected, nil, choices, o, false)
		}
		return selectCombo(c, selected, nil, choices, o, false)
	}
	return selectField(c, o, func(frame ui.Element) {
		// Native keyboard confirmation can read candidates from the previous frame.
		// Validate that choice against the current host data before publishing it.
		candidate := *selected
		unavailable := selectUnavailable(c, frame)
		var sel ui.SelectParts[string]
		frame.Children(func() {
			c.Key("trigger")
			sel = ui.SelectBase(c, &candidate)
			label, glyph := selectLabel(c, *selected, choices, o)
			height, insetStart, insetEnd, gap, iconSize := button.Medium.Height()-2, float32(12), float32(12), float32(6), float32(16)
			if o.Variant == SelectMinimal {
				height, insetStart, insetEnd, gap, iconSize = 24, 8, 6, 6, 14
				sel.Trigger.FontSize(theme.FontLabel)
			}
			sel.Trigger.MinWidth(0).Grow(1).Height(height).Padding(0).PaddingStart(insetStart).PaddingEnd(insetEnd).Gap(gap).Label(o.Label).Value(label).Tooltip(label).
				Disabled(o.Disabled).Invalid(o.Invalid || o.Error != "").Busy(o.Loading).FocusRing(false).
				OnChange(func() {
					if candidate == "" || candidate == *selected || unavailable || o.Loading || o.Error != "" {
						return
					}
					for _, choice := range choices {
						if choice.ID == candidate {
							if !choice.Disabled {
								*selected = candidate
								selectChanged(o)
							}
							return
						}
					}
				}).Children(func() {
				if glyph != nil {
					ui.Icon(c, glyph).Size(iconSize, iconSize).Shrink(0).AccessHidden(true)
				}
				text := label
				if *selected == "" {
					text = selectPlaceholder(c, o)
				}
				value := ui.Text(c, text).Grow(1).MinWidth(0).SingleLine().AccessHidden(true)
				if *selected == "" {
					value.TextColor(c.Theme().TextMuted)
				}
			})
			ids := []string(nil)
			if *selected != "" {
				ids = []string{*selected}
			}
			selectClear(c, frame, o, ids, func() { *selected = ""; sel.SetOpen(false) })
			selectAction(c, i18n.Text(c, "selectOpen", nil), selectDiscloseIcon(sel.Open()), o.Disabled, o.Variant).TabStop(false).OnClick(func() { sel.SetOpen(!sel.Open()) })
		})
		wasOpen := ui.Local(frame, "flat-popup-open", func() bool { return false })
		if unavailable || *wasOpen && !frame.InView() {
			sel.SetOpen(false)
		}
		sel.Popup(func(panel ui.Element) {
			selectPopup(c, panel, frame, o, func() {
				if selectStatus(c, o) {
					return
				}
				group, count := "", 0
				for _, choice := range uniqueChoices(choices, selectOptionID) {
					if choice.Group != group {
						group = choice.Group
						if group != "" {
							selectHeading(c, group)
						}
					}
					c.Key(choice.ID)
					item := sel.Item(choice.ID)
					selectOptionFace(c, item, choice, *selected == choice.ID, false, o.Variant == SelectMinimal)
					count++
				}
				if count == 0 {
					ui.Text(c, i18n.Text(c, "selectEmpty", nil)).Padding(8, 12).TextColor(c.Theme().TextMuted)
				}
			})
		})
		*wasOpen = sel.Open()
		selectFrameState(c, frame, o, sel.Open())
	})
}
