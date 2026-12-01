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
        input.Input(c, &host.Query, input.Options{
            Label:       %s,
            Placeholder: %s,
            Icon:        icons.Search(),
        })
    })
    c.Key("add")
    button.Button(c, %s, button.Options{
        Icon:  icons.Plus(),
        Style: button.Style{Variant: button.Neutral},
    }).OnClick(host.OpenAddKeybindingDialog)
})

width, _ := c.Size()
narrow := width > 0 && width < 560
bindingIndex := shortcut.IndexBindings(host.Bindings(), host.ScopesOverlap)
c.Key("groups")
ui.Scroll(c).TrackScroll(&host.Scroll).FillWidth().MaxHeight(520).Gap(20).Children(func() {
    for _, group := range host.VisibleGroups() {
        c.Key(group.ID)
        ui.Column(c).FillWidth().Gap(8).Children(func() {
            ui.Row(c).FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.Center).Padding(0, 18).Children(func() {
                ui.Text(c, group.Title).FontSize(theme.TokensOf(c).Typography.ReadingSize).FontWeight(600)
                ui.Text(c, fmt.Sprint(len(group.Indices))).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(c.Theme().TextMuted)
            })
            ui.Column(c).FillWidth().Radius(theme.TokensOf(c).Radius.Panel).Background(c.Theme().Surface).Border(1, c.Theme().Border).Clip().Children(func() {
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
                        HideActionButtons:  narrow,
                        Clearable:          true,
                        HasReset:           !item.Custom,
                        ResetValue:         item.Default,
                        BindingIndex:       bindingIndex,
                        OnChange: func(d shortcut.ChangeDetail) {
                            host.ApplyKeybindingChange(d, %t)
                        },
                    }
                    row.Children(func() {
                        renderWhen := func() {
                            c.Key("when")
                            scope := item.Scope
                            picker.Select(c, &scope, host.WhenOptions, picker.SelectOptions{
                                Variant: picker.SelectMinimal,
                                Label: item.Title + " " + %s,
                                OnChange: func() {
                                    for _, other := range host.Items {
                                        if other.ID != item.ID && !item.Chord.IsZero() && item.Chord.Equal(other.Chord) &&
                                            host.ScopesOverlap(scope, other.Scope) && !host.ScopesOverlap(item.Scope, other.Scope) {
                                            return
                                        }
                                    }
                                    item.State.Cancel()
                                    item.Scope = scope
                                },
                            })
                        }
                        ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(8).Children(func() {
                            ui.Row(c).Grow(1).MinWidth(0).Wrap().AlignItems(ui.Center).Gap(8).Children(func() {
                                ui.Text(c, item.Title).FontWeight(500)
                                if !narrow {
                                    renderWhen()
                                }
                            })
                            c.Key("recorder")
                            shortcut.Recorder(c, &item.Chord, &item.State, opts)
                        })
                        if narrow {
                            ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(8).Children(func() {
                                renderWhen()
                                if !item.State.Recording() {
                                    if !item.Custom && !item.Chord.Equal(item.Default) {
                                        ui.Button(c.Key("reset"), "Reset").OnClick(func() {
                                            item.State.Cancel()
                                            opts.OnChange(shortcut.ChangeDetail{ID: item.ID, Scope: item.Scope, Previous: item.Chord, Current: item.Default, Reason: shortcut.ChangeReset})
                                        })
                                    }
                                    if !item.Chord.IsZero() {
                                        ui.Button(c.Key("clear"), "Clear").OnClick(func() {
                                            item.State.Cancel()
                                            opts.OnChange(shortcut.ChangeDetail{ID: item.ID, Scope: item.Scope, Previous: item.Chord, Reason: shortcut.ChangeCleared})
                                        })
                                    }
                                }
                            })
                        }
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
