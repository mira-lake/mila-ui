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
        ui.Column(c).FillWidth().Gap(8).Children(func() {
            ui.Row(c).FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.Center).Padding(0, 18).Children(func() {
                ui.Text(c, group.Title).FontSize(theme.FontReading).FontWeight(600)
                ui.Text(c, fmt.Sprint(len(group.Indices))).FontSize(theme.FontCaption).TextColor(c.Theme().TextMuted)
            })
            ui.Column(c).FillWidth().Radius(theme.RadiusPanel).Background(c.Theme().Surface).Border(1, c.Theme().Border).Clip().Children(func() {
                for pos, idx := range group.Indices {
                    item := host.Items[idx] // Each row has a stable address across append and reset.
                    c.Key(item.ID) // Stable binding ID preserves state across search filtering
                    row := ui.Column(c).FillWidth().Gap(8).Padding(12, 18)
                    if pos > 0 {
                        row.BorderWidth(1, 0, 0, 0).BorderColor(c.Theme().Border)
                    }
                    opts := shortcut.RecorderOptions{
                        BindingID:          item.ID,
                        Scope:              item.Scope,
                        Label:              item.Title,
                        Platform:           %s,
                        Compact:            true,
                        AutoHideActions:    true,
                        HideConflictBanner: true,
                        Clearable:          true,
                        HasReset:           !item.Custom,
                        ResetValue:         item.Default,
                        ConflictFunc:       host.FindConflict,
                        OnChange: func(d shortcut.ChangeDetail) {
                            host.ApplyKeybindingChange(d, %t)
                        },
                    }
                    row.Children(func() {
                        ui.Row(c).FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.Center).Gap(16).Children(func() {
                            ui.Column(c).Grow(1).MinWidth(0).Gap(5).Children(func() {
                                ui.Text(c, item.Title).FontWeight(500)
                                ui.Row(c).AlignItems(ui.Center).Gap(6).Children(func() {
                                    ui.Text(c, %s).FontSize(theme.FontCaption).TextColor(c.Theme().TextMuted)
                                    c.Key("when")
                                    scope := item.Scope
                                    picker.Select(c, &scope, host.WhenOptions, picker.SelectOptions{
                                        Variant:  picker.SelectMinimal,
                                        Label:    item.Title + " When",
                                        OnChange: func() { host.ChangeScope(item, scope) },
                                    }).Font("monospace").FontSize(theme.FontCaption)
                                })
                            })
                            c.Key("recorder")
                            shortcut.Recorder(c, &item.Chord, &item.State, opts)
                        })
                        if item.State.HasConflict() {
                            c.Key("conflict")
                            shortcut.ConflictBanner(c, &item.Chord, &item.State, opts)
                        }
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
			platExpr,
			d.ReplaceOnConflict,
			strconv.Quote(whenLabel),
		)
	})
}
