package selectionbar

import (
	"strconv"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// actionButton renders one host action as a native button. The stable action
// ID owns layout identity; the visible label only describes the action and may
// be translated or replaced without moving the callback to another action.
func actionButton(c *ui.Context, st *barState, o Options, index int, a Action) {
	key := a.ID
	if key == "" {
		key = "position-" + strconv.Itoa(index)
	}
	c.Key("selection-action:" + key)
	style := button.ButtonStyle{
		Variant:      button.Quiet,
		Size:         button.Small,
		Disabled:     a.Disabled || a.OnClick == nil,
		Busy:         a.Busy,
		ReduceMotion: o.ReduceMotion,
	}
	if a.Destructive {
		style.Variant = button.Danger
	}
	b := button.StyleButton(c, ui.Button(c, ""), style).Label(a.Label).MaxWidth(actionMaxWidth).MinWidth(0)
	b.Children(func() {
		if a.Icon != nil {
			c.Key("icon")
			ui.Box(c).Size(theme.IconSmall, theme.IconSmall).Shrink(0).Center().AccessHidden(true).Children(func() {
				ui.Icon(c, a.Icon).Size(theme.IconSmall, theme.IconSmall).AccessHidden(true)
			})
		}
		// The shared face constrains long labels; keep the full host label as
		// the accessible name while the visible line ends in an ellipsis.
		ui.Text(c, a.Label).MinWidth(0).SingleLine().Ellipsis("…")
	})
	if a.OnClick != nil {
		b.OnClick(func() { activate(c, st, o, a.OnClick) })
	}
}

// clearButton is the explicit selection-clearing entry. It reports one host
// callback and never changes the selection itself.
func clearButton(c *ui.Context, st *barState, o Options) {
	c.Key("selection-clear")
	b := button.IconButton(c, i18n.Text(c, "selectionBarClear", nil), icons.X(), button.ButtonStyle{
		Variant:      button.Quiet,
		Size:         button.Small,
		IconOnly:     true,
		Disabled:     o.OnClear == nil,
		ReduceMotion: o.ReduceMotion,
	})
	if o.OnClear != nil {
		b.OnClick(func() { activate(c, st, o, o.OnClear) })
	}
}

// activate runs one host callback and remembers whether focus was inside the
// bar. The host decides whether the selection changes; the bar only returns
// focus after it actually leaves.
func activate(c *ui.Context, st *barState, o Options, fn func()) {
	if fn == nil {
		return
	}
	if o.ReturnFocus != nil && st.focus.FocusWithin(c) {
		st.pendingFocus = true
	}
	fn()
}
