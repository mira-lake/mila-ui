package gallery

import (
	"fmt"
	"strings"
)

func shortcutCode(index int, d *shortcutDemo, language string) string {
	d.ensureInit()
	key := shortcutCodeKey{
		index:                index,
		language:             language,
		mac:                  d.Mac.Get(),
		smallCaps:            d.SmallCaps.Get(),
		livePressed:          d.LivePressed.Get(),
		muted:                d.Muted.Get(),
		allowSingleKey:       d.AllowSingleKey.Get(),
		disabled:             d.Disabled.Get(),
		narrow:               d.Narrow.Get(),
		replaceOnConflictUse: d.ReplaceOnConflict.Get(),
		primaryChord:         d.PrimaryChord.Get(),
	}
	if d.code.matches(key) {
		return d.code.text
	}
	return d.code.build(key, func() string {
		source := shortcutUsage(key)
		if key.narrow {
			return fmt.Sprintf("ui.Column().Style(style.Width(style.Fill), style.MaxWidth(%d)).Children(func() {\n    %s\n})", compactShortcutNarrowWidth, strings.ReplaceAll(source, "\n", "\n    "))
		}
		return source
	})
}

func shortcutUsage(key shortcutCodeKey) string {
	platExpr := "shortcut.PlatformAuto"
	if key.mac {
		platExpr = "shortcut.PlatformMac"
	}
	switch key.index {
	case 0:
		sizeExpr := "shortcut.CapMedium"
		if key.smallCaps {
			sizeExpr = "shortcut.CapSmall"
		}
		mutedExpr := "prop.False"
		if key.muted {
			mutedExpr = "prop.True"
		}
		return fmt.Sprintf(`chord := shortcut.NewChord(shortcut.PrimaryModifier(%s) | ui.Shift, ui.KeyF)
ui.Row().Style(style.Gap(8), style.Align(style.Center)).Children(func() {
    shortcut.Kbd("Esc", shortcut.KbdOptions{
        Size: %s, Muted: %s,
    }).Label("Escape")
    shortcut.Keys(chord, shortcut.KeysOptions{
        Platform: %s, Size: %s, LivePressed: %t, Muted: %s,
    })
})`, platExpr, sizeExpr, mutedExpr, platExpr, sizeExpr, key.livePressed, mutedExpr)
	case 1:
		currentExpr := fmt.Sprintf("shortcut.MustParseChord(%q)", key.primaryChord.String())
		if key.primaryChord.IsZero() {
			currentExpr = "shortcut.Chord{}"
		}
		return fmt.Sprintf(`// Retain model.Chord (ui.NewSignal(%s)) and model.RecorderState in caller state.
shortcut.Recorder(model.Chord, &model.RecorderState, shortcut.RecorderOptions{
    BindingID:      prop.Str("command.palette"),
    Label:          prop.Str(%q),
    Platform:       %s,
    Clearable:      true,
    HasReset:       prop.True,
    ResetValue:     func() shortcut.Chord { return shortcut.NewChord(ui.Cmd, ui.KeyK) },
    AllowSingleKey: %t,
    OnChange:       host.ApplyShortcutChange,
}).Disabled(%t)`, currentExpr, shortcutCopy(key.language, "PrimaryActionTitle"), platExpr, key.allowSingleKey, key.disabled)
	case 2:
		return fmt.Sprintf(`// Bindings carry stable IDs and When scopes so disjoint contexts allow identical keys.
// The host owns and rebuilds this index via shortcut.IndexBindings(host.CurrentBindings(), nil)
// on initialization and whenever a chord is recorded, cleared, reset, replaced on conflict, or rescoped.
// row.Chord and the shared binding index are signals.
// The host replaces overlapping bindings on confirmation when enabled (currently %t).
bindingIndex := host.BindingIndex()
for i := range rows {
    row := &rows[i]
    state := host.RecorderState(row.ID)
    opts := shortcut.RecorderOptions{
        BindingID:          prop.Str(row.ID),
        Scope:              prop.Str(row.Scope),
        Label:              prop.Str(row.Title),
        Platform:           %s,
        Compact:            true,
        AutoHideActions:    %t,
        HideConflictBanner: true,
        Clearable:          true,
        HasReset:           prop.True,
        ResetValue:         func() shortcut.Chord { return row.Default },
        BindingIndex:       bindingIndex.Get,
        OnChange:           host.ResolveScopedChange,
    }
    ui.Column().Key(row.ID).Style(style.Width(style.Fill), style.Gap(8)).Children(func() {
        ui.Row().Style(style.Width(style.Fill), style.Justify(style.SpaceBetween), style.Align(style.Center)).Children(func() {
            ui.Text(row.Title)
            shortcut.Recorder(row.Chord, state, opts).Disabled(%t)
        })
        ui.Show(state.HasConflict, func() {
            shortcut.ConflictBanner(row.Chord, state, opts).Disabled(%t)
        })
    })
}`, key.replaceOnConflictUse, platExpr, !key.narrow, key.disabled, key.disabled)
	default:
		return fmt.Sprintf(`// Fit against the parent content width. Allow long chords to move to a second line.
// The host owns and rebuilds this index via shortcut.IndexBindings(host.CurrentBindings(), nil)
// on initialization and whenever a chord is recorded, cleared, reset, replaced on conflict, or rescoped.
// row.Chord and the shared binding index are signals.
// The host replaces overlapping bindings on confirmation when enabled (currently %t).
bindingIndex := host.BindingIndex()
// parentWidth is the current width in a ui.Reader[float32].
for i := range rows {
    row := &rows[i]
    state := host.RecorderState(row.ID)
    opts := shortcut.RecorderOptions{
        BindingID:          prop.Str(row.ID),
        Scope:              prop.Str(row.Scope),
        Label:              prop.Str(row.Title),
        Platform:           %s,
        Size:               theme.ControlSmall,
        Compact:            true,
        AutoHideActions:    true,
        HideConflictBanner: true,
        Clearable:          true,
        HasReset:           prop.True,
        ResetValue:         func() shortcut.Chord { return row.Default },
        BindingIndex:       bindingIndex.Get,
        OnChange:           host.ResolveScopedChange,
    }
    ui.Column().Key(row.ID).Style(style.Width(style.Fill), style.Gap(6), style.Padding(5, 12)).Children(func() {
        ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Wrap(true), style.Align(style.Center), style.GapX(10), style.GapY(4)).Children(func() {
            ui.Row().Style(style.Basis(116), style.Grow(1), style.MinWidth(0), style.Wrap(true), style.Align(style.Center), style.GapX(8), style.GapY(3)).Children(func() {
                ui.Text(row.Title).Style(style.FontSize(13), style.FontWeight(500), style.SingleLine(true),
                    style.Ellipsis("…"), style.MinWidth(0), style.MaxWidth(style.Percent(100))).Tooltip(row.Title)
                ui.Show(func() bool { return row.Scope != "Always" || parentWidth.Get() > 330 }, func() {
                    tokens := theme.TokensOf()
                    ui.Text(row.Scope).Style(style.Font(func() string { return tokens.Get().Typography.MonoFont }),
                        style.FontSize(11), style.SingleLine(true), style.Ellipsis("…"),
                        style.MinWidth(0), style.MaxWidth(style.Percent(100)), style.NoShrink(true))
                })
            })
            shortcut.Recorder(row.Chord, state, opts).Style(style.MarginStart(style.AutoMargin)).Disabled(%t)
        })
        ui.Show(state.HasConflict, func() {
            shortcut.ConflictBanner(row.Chord, state, opts).Disabled(%t)
        })
    })
}`, key.replaceOnConflictUse, platExpr, key.disabled, key.disabled)
	}
}
