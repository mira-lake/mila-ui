package gallery

import "fmt"

func shortcutCode(index int, d *shortcutDemo, language string) string {
	key := shortcutCodeKey{
		index:                index,
		language:             language,
		mac:                  d.Mac,
		smallCaps:            d.SmallCaps,
		livePressed:          d.LivePressed,
		muted:                d.Muted,
		allowSingleKey:       d.AllowSingleKey,
		disabled:             d.Disabled,
		narrow:               d.Narrow,
		replaceOnConflictUse: d.ReplaceOnConflict,
		primaryChord:         d.PrimaryChord.String(),
		row0:                 d.Rows[0].Chord.String(),
		row1:                 d.Rows[1].Chord.String(),
		row2:                 d.Rows[2].Chord.String(),
		row3:                 d.Rows[3].Chord.String(),
	}
	return d.code.get(key, func() string {
		platExpr := "shortcut.PlatformAuto"
		if d.Mac {
			platExpr = "shortcut.PlatformMac"
		}
		switch index {
		case 0:
			sizeExpr := "shortcut.CapMedium"
			if d.SmallCaps {
				sizeExpr = "shortcut.CapSmall"
			}
			return fmt.Sprintf(`chord := shortcut.MustParseChord("Ctrl+Shift+F")
ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
    shortcut.Kbd(c, "Esc", shortcut.KbdOptions{
        Size: %s, SpokenLabel: "Escape", Muted: %t,
    })
    shortcut.Keys(c, chord, shortcut.KeysOptions{
        Platform: %s, Size: %s, LivePressed: %t, Muted: %t,
    })
})`, sizeExpr, d.Muted, platExpr, sizeExpr, d.LivePressed, d.Muted)
		case 1:
			currentExpr := fmt.Sprintf("shortcut.MustParseChord(%q)", d.PrimaryChord.String())
			if d.PrimaryChord.IsZero() {
				currentExpr = "shortcut.Chord{}"
			}
			return fmt.Sprintf(`// Retain model.Chord (%s) and model.RecorderState in caller state.
c.Key("command-palette")
shortcut.Recorder(c, &model.Chord, &model.RecorderState, shortcut.RecorderOptions{
    BindingID:      "command.palette",
    Label:          %q,
    Platform:       %s,
    Clearable:      true,
    HasReset:       true,
    ResetValue:     shortcut.NewChord(ui.Ctrl, ui.KeyK),
    AllowSingleKey: %t,
    Disabled:       %t,
    OnChange:       host.ApplyShortcutChange,
})`, currentExpr, shortcutCopy(language, "PrimaryActionTitle"), platExpr, d.AllowSingleKey, d.Disabled)
		case 2:
			return fmt.Sprintf(`// Bindings carry stable IDs and When scopes so disjoint contexts allow identical keys.
// The host owns and rebuilds this index via shortcut.IndexBindings(host.CurrentBindings(), nil)
// on initialization and whenever a chord is recorded, cleared, reset, replaced on conflict, or rescoped.
bindingIndex := host.BindingIndex()
for i := range rows {
    row := &rows[i]
    c.Key(row.ID)
    state := host.RecorderState(row.ID)
    opts := shortcut.RecorderOptions{
        BindingID:          row.ID,
        Scope:              row.Scope,
        Label:              row.Title,
        Platform:           %s,
        Compact:            true,
        AutoHideActions:    true,
        HideConflictBanner: true,
        Clearable:          true,
        HasReset:           true,
        ResetValue:         row.Default,
        Disabled:           %t,
        BindingIndex:       bindingIndex,
        OnChange:           host.ResolveScopedChange,
    }
    ui.Column(c).FillWidth().Gap(8).Children(func() {
        ui.Row(c).FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.Center).Children(func() {
            ui.Text(c, row.Title)
            c.Key("recorder")
            shortcut.Recorder(c, &row.Chord, state, opts)
        })
        if state.HasConflict() {
            c.Key("conflict")
            shortcut.ConflictBanner(c, &row.Chord, state, opts)
        }
    })
}`, platExpr, d.Disabled)
		default:
			return fmt.Sprintf(`// Fit against the parent content width. Allow long chords to move to a second line.
// The host owns and rebuilds this index via shortcut.IndexBindings(host.CurrentBindings(), nil)
// on initialization and whenever a chord is recorded, cleared, reset, replaced on conflict, or rescoped.
bindingIndex := host.BindingIndex()
showGlobalScope := parentWidth > 330
for i := range rows {
    row := &rows[i]
    c.Key(row.ID)
    state := host.RecorderState(row.ID)
    opts := shortcut.RecorderOptions{
        BindingID:          row.ID,
        Scope:              row.Scope,
        Label:              row.Title,
        Platform:           %s,
        Size:               button.Small,
        Compact:            true,
        AutoHideActions:    true,
        HideConflictBanner: true,
        Clearable:          true,
        HasReset:           true,
        ResetValue:         row.Default,
        Disabled:           %t,
        BindingIndex:       bindingIndex,
        OnChange:           host.ResolveScopedChange,
    }
    ui.Column(c).FillWidth().Gap(6).Padding(5, 12).Children(func() {
        ui.Row(c).FillWidth().MinWidth(0).Wrap().AlignItems(ui.Center).GapX(10).GapY(4).Children(func() {
            ui.Row(c).Basis(116).Grow(1).MinWidth(0).Wrap().AlignItems(ui.Center).GapX(8).GapY(3).Children(func() {
                ui.Text(c, row.Title).FontSize(13).FontWeight(500).SingleLine().Ellipsis("…").
                    MinWidth(0).MaxWidthPercent(100).Tooltip(row.Title)
                if row.Scope != "Always" || showGlobalScope {
                    ui.Text(c, row.Scope).Font(theme.TokensOf(c).Typography.MonoFont).FontSize(11).SingleLine().Ellipsis("…").
                        MinWidth(0).MaxWidthPercent(100).Shrink(0)
                }
            })
            c.Key("recorder")
            shortcut.Recorder(c, &row.Chord, state, opts).MarginStart(ui.Auto)
        })
        if state.HasConflict() {
            c.Key("conflict")
            shortcut.ConflictBanner(c, &row.Chord, state, opts)
        }
    })
}`, platExpr, d.Disabled)
		}
	})
}
