package picker

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/pickercore"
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
		ps := ui.Local(frame, "single-scratch", func() pickerScratch { return pickerScratch{} })
		catalog := ps.bind(choices)
		var sel ui.SelectParts[string]
		frame.Children(func() {
			c.Key("trigger")
			sel = ui.SelectBase(c, &candidate)
			label, glyph := selectLabel(*selected, choices, catalog, nil, o)
			height, insetStart, insetEnd, gap, iconSize := button.Medium.Height()-2, float32(12), float32(12), float32(6), float32(16)
			if o.Variant == SelectMinimal {
				height, insetStart, insetEnd, gap, iconSize = 24, 8, 6, 6, 14
				if o.FlushLeading {
					insetStart = 0
				}
				sel.Trigger.FontSize(theme.TokensOf(c).Typography.Label)
			}
			sel.Trigger.MinWidth(0).Grow(1).Height(height).Padding(0).PaddingStart(insetStart).PaddingEnd(insetEnd).Gap(gap).Label(o.Label).Value(label).Tooltip(label).
				Disabled(o.Disabled).Invalid(o.Invalid || o.Error != "").Busy(o.Loading).FocusRing(false).
				OnChange(func() {
					if selectUnavailable(c, frame) || !frame.InView() || o.Loading || o.Error != "" {
						return
					}
					if next, changed := pickercore.ValidateSingleChoice(catalog, *selected, candidate); changed {
						*selected = next
						selectChanged(o)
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
					value.TextColor(theme.TokensOf(c).Text.Muted)
				}
			})
			ids := []string(nil)
			if *selected != "" {
				ids = []string{*selected}
			}
			selectClear(c, frame, o, ids, func() { *selected = ""; sel.SetOpen(false) })
			selectAction(c, i18n.Text(c, "selectOpen", nil), selectDiscloseIcon(sel.Open()), o.Disabled, o.Variant).TabStop(false).OnClick(func() { sel.SetOpen(!sel.Open()) })
		})
		watchNativePopup(c, frame, sel.Open(), sel.SetOpen)
		sel.Popup(func(panel ui.Element) {
			selectPopup(c, panel, frame, o, func() {
				if selectStatus(c, o) {
					return
				}
				unique := pickercore.UniqueIndices(catalog, &ps.scratch)
				reserveIcon := hasAnySelectIcon(choices, unique)
				var groups pickercore.GroupTracker
				for _, optIdx := range unique {
					choice := &choices[optIdx]
					if heading, ok := groups.Heading(choice.Group); ok {
						selectHeading(c, heading)
					}
					c.Key(pickerSafeKey("", choice.ID))
					item := sel.Item(choice.ID)
					selectOptionFace(c, item, choice, *selected == choice.ID, false, o.Variant == SelectMinimal, reserveIcon, pickercore.Query{})
				}
				if len(unique) == 0 {
					ui.Text(c, i18n.Text(c, "selectEmpty", nil)).Padding(8, 12).TextColor(theme.TokensOf(c).Text.Muted)
				}
			})
		})
		if !sel.Open() {
			ps.releasePopup()
		}
		selectFrameState(c, frame, o, sel.Open())
	})
}
