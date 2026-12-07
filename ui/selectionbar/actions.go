package selectionbar

import (
	"fmt"
	"hash/fnv"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
)

func selectionActionKey(index int, id string) string {
	if id == "" {
		return "sb-act-i-" + strconv.Itoa(index)
	}
	clean := len(id) <= 48 && !strings.ContainsAny(id, "\x00\r\n{}")
	if clean {
		for i := range len(id) {
			if id[i] < 0x20 || id[i] == 0x7f {
				clean = false
				break
			}
		}
	}
	if clean {
		return "sb-act-k-" + id
	}
	h := fnv.New64a()
	_, _ = h.Write([]byte(id))
	return fmt.Sprintf("sb-act-h-%016x", h.Sum64())
}

// actionButton renders one host action as a native button. The stable action
// ID owns layout identity; the visible label only describes the action and may
// be translated or replaced without moving the callback to another action.
func actionButton(c *ui.Context, o Options, index int, a Action) {
	c.Key(selectionActionKey(index, a.ID))
	style := button.Style{
		Variant:      button.Quiet,
		Size:         button.Small,
		Disabled:     a.Disabled || a.OnClick == nil,
		Busy:         a.Busy,
		ReduceMotion: o.ReduceMotion,
	}
	if a.Destructive {
		style.Variant = button.Danger
	}
	b := button.Button(c, a.Label, button.Options{Style: style, Icon: a.Icon}).
		MaxWidth(actionMaxWidth).MinWidth(0).Shrink(1)
	if a.OnClick != nil {
		b.OnClick(a.OnClick)
	}
}

// clearButton is the explicit selection-clearing entry. It reports one host
// callback and never changes the selection itself.
func clearButton(c *ui.Context, o Options) {
	c.Key("selection-clear")
	b := button.IconButton(c, i18n.Text(c, "selectionBarClear", nil), icons.X(), button.Style{
		Variant:      button.Quiet,
		Size:         button.Small,
		IconOnly:     true,
		Disabled:     o.OnClear == nil,
		ReduceMotion: o.ReduceMotion,
	})
	if o.OnClear != nil {
		b.OnClick(o.OnClear)
	}
}
