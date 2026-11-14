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
		query:             d.Query,
		itemCount:         len(d.Items),
		modifiedCount:     d.modifiedCount(),
	}
	return d.code.get(key, func() string {
		platExpr := "shortcut.PlatformAuto"
		if d.Mac {
			platExpr = "shortcut.PlatformMac"
		}
		searchLabel := keybindingsCopy(language, "SearchPlaceholder")
		addLabel := keybindingsCopy(language, "AddKeybinding")
		whenLabel := keybindingsCopy(language, "WhenLabel")
		return fmt.Sprintf(`// Host owns Query (%s), ScrollState, and %d grouped binding rows (%d modified).
ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(8).Children(func() {
    c.Key("search")
    ui.Row(c).Grow(1).MinWidth(0).Children(func() {
        c.Key("field")
        input.Input(c, &host.Query, input.InputOptions{
            Label:       %s,
            Placeholder: %s,
            Icon:        icons.Search(),
        })
    })
    c.Key("add")
    button.Button(c, %s, button.ButtonOptions{
        Icon:  icons.Plus(),
        Style: button.ButtonStyle{Variant: button.Neutral},
    }).OnClick(host.OpenAddKeybindingDialog)
})

c.Key("groups")
ui.Scroll(c).TrackScroll(&host.Scroll).FillWidth().MaxHeight(520).Gap(20).Children(func() {
    for _, group := range host.VisibleGroups() {
        c.Key(group.ID)
        ui.Column(c).FillWidth().Gap(10).Children(func() {
            ui.Text(c, group.Title).FontWeight(600)
            ui.Column(c).FillWidth().Radius(theme.RadiusPanel).Background(c.Theme().Surface).Border(1, c.Theme().Border).Children(func() {
                for pos, idx := range group.Indices {
                    item := &host.Items[idx]
                    c.Key(item.ID) // Stable binding ID preserves state across search filtering
                    row := ui.Row(c).FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.Center).Padding(12, 18)
                    if pos > 0 {
                        row.BorderWidth(1, 0, 0, 0).BorderColor(c.Theme().Border)
                    }
                    row.Children(func() {
                        ui.Column(c).Grow(1).MinWidth(0).Gap(5).Children(func() {
                            ui.Text(c, item.Title).FontWeight(500)
                            ui.Row(c).AlignItems(ui.Center).Gap(6).Children(func() {
                                ui.Text(c, %s).FontSize(theme.FontCaption).TextColor(c.Theme().TextMuted)
                                c.Key("when")
                                picker.Select(c, &item.Scope, host.WhenOptions, picker.SelectOptions{
                                    Variant: picker.SelectMinimal,
                                    Label:   item.Title + " When",
                                })
                            })
                        })
                        c.Key("recorder")
                        shortcut.Recorder(c, &item.Chord, &item.State, shortcut.RecorderOptions{
                            BindingID:       item.ID,
                            Scope:           item.Scope,
                            Label:           item.Title,
                            Platform:        %s,
                            Compact:         true,
                            AutoHideActions: true,
                            Clearable:       true,
                            HasReset:        !item.Custom,
                            ResetValue:      item.Default,
                            Bindings:        host.ActiveBindings(),
                            ScopesOverlap:   host.ScopesOverlap,
                            OnChange: func(d shortcut.ChangeDetail) {
                                host.ApplyKeybindingChange(d, %t)
                            },
                        })
                    })
                }
            })
        })
    }
})`,
			strconv.Quote(d.Query),
			len(d.Items),
			d.modifiedCount(),
			strconv.Quote(searchLabel),
			strconv.Quote(searchLabel),
			strconv.Quote(addLabel),
			strconv.Quote(whenLabel),
			platExpr,
			d.ReplaceOnConflict,
		)
	})
}
