package gallery

import (
	"fmt"
	"strconv"
)

func keybindingsCode(d *keybindingsDemo, language string) string {
	key := keybindingsCodeKey{
		language:          language,
		mac:               d.Mac,
		replaceOnConflict: d.ReplaceOnConflict,
		query:             d.Panel.Query,
		itemCount:         len(d.Items),
		modifiedCount:     d.modifiedCount(),
	}
	return d.code.get(key, func() string {
		platExpr := "shortcut.PlatformAuto"
		if d.Mac {
			platExpr = "shortcut.PlatformMac"
		}
		return fmt.Sprintf(`// Imports: github.com/mira-lake/mila-ui/ui/keybindings, ui/shortcut.
// Retain Panel state on the window model and call host.Panel.Close() on retire.
// Current query: %s · %d items (%d modified).
keybindings.Panel(c.Key("keybindings"), &host.Panel, keybindings.Data{
    Groups: host.Groups,
    Scopes: host.Scopes,
    Items:  host.Items,
}, keybindings.Options{
    Platform:          %s,
    ReplaceOnConflict: %t,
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
})`,
			strconv.Quote(d.Panel.Query),
			len(d.Items),
			d.modifiedCount(),
			platExpr,
			d.ReplaceOnConflict,
		)
	})
}
