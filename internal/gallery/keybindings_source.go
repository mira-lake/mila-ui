package gallery

import (
	"fmt"
	"strconv"
)

func keybindingsCode(d *keybindingsDemo, language string) string {
	key := keybindingsCodeKey{
		language:          language,
		mac:               d.Mac.Get(),
		narrow:            d.Narrow.Get(),
		replaceOnConflict: d.ReplaceOnConflict.Get(),
		query:             d.Panel.Query(),
		itemCount:         len(*d.Items.Get()),
		modifiedCount:     d.modifiedCount(),
	}
	if d.code.matches(key) {
		return d.code.text
	}
	return d.code.build(key, func() string {
		platExpr := "shortcut.PlatformAuto"
		if key.mac {
			platExpr = "shortcut.PlatformMac"
		}
		widthOption, widthStyle := "", ""
		if key.narrow {
			widthOption = "    NarrowWidth:       360,\n"
			widthStyle = ".Style(style.MaxWidth(360))"
		}
		return fmt.Sprintf(`// Imports: github.com/mira-lake/mila-ui/ui/keybindings and github.com/mira-lake/mila-ui/ui/shortcut.
// Retain Panel state on the window model and call host.Panel.Close() on retire.
// Current query: %s · %d items (%d modified).
// host.Items is a signal. Publish the new items in each host action.
keybindings.Panel(&host.Panel, func() keybindings.Data {
    return keybindings.Data{
        Groups: host.Groups,
        Scopes: host.Scopes,
        Items:  host.Items.Get(),
    }
}, keybindings.Options{
    Platform:          %s,
%s    ReplaceOnConflict: %t,
    ScopesOverlap:     host.ScopesOverlap,
    OnChordChange: func(id string, detail shortcut.ChangeDetail) {
        host.ApplyChordChange(id, detail)
    },
    OnScopeChange: func(id, scope string) {
        host.ApplyScopeChange(id, scope)
    },
    OnAdd: func(req keybindings.AddRequest) error {
        return host.AddCustomBinding(req)
    },
    OnResetAll: host.ResetAll,
})%s`,
			strconv.Quote(key.query),
			key.itemCount,
			key.modifiedCount,
			platExpr,
			widthOption, key.replaceOnConflict, widthStyle,
		)
	})
}
