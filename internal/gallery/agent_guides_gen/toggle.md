---
packages: ["ui/toggle"]
---

# Toggle & Switch (`ui/toggle`)

Immediate-effect boolean switches (`toggle.Switch`), labeled setting rows (`toggle.SwitchRow`), and preference-backed auto-saving rows (`toggle.AutoSaveSwitch` with `status.PreferenceField`).

## Use / Do Not Use

- Use `toggle.Switch` for standalone immediate boolean settings and `toggle.SwitchRow` for full-row settings with wrapping `Title`, `Description`, optional `Icon`, `Card`, and `Error`.
- Use `toggle.AutoSaveSwitch` with `*status.PreferenceField[bool]` when toggling triggers async persistence with saving/confirmed/failed/unknown receipt tracking (`OnSave`, `OnCheck`).
- Do not use `ui/toggle` for choices submitted later inside a form (`ui/checkbox`), multi-item inline formatting strips (`button.ToggleGroup`), or mutually exclusive options (`ui/segmented`).
- Do not invert the bound signal a second time inside `OnChange` or `OnClick`; native `SwitchBase` mutates a writable `*ui.Signal[bool]` before notifying `OnChange`.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/toggle` (and `github.com/mira-lake/mila-ui/ui/prop` for `prop.Text` and `prop.Bool`).
- Primary calls: `toggle.Switch(on, o) ui.Element` (`*ui.Signal[bool]`, `toggle.SwitchOptions`), `toggle.SwitchRow(on, o) ui.Element` (`*ui.Signal[bool]`, `toggle.SwitchRowOptions`), and `toggle.AutoSaveSwitch(field, o) ui.Element` (`*status.PreferenceField[bool]`, `toggle.AutoSaveSwitchOptions`).
- Options channels: text fields (`Label`, `OnText`, `OffText`, `Title`, `Description`, `Error`) are `prop.Text` (`prop.Str` or `func() string`), `Invalid` and `Busy` are `prop.Bool` (`prop.True`/`prop.Flag` or `func() bool`), dynamic colors/icons (`OnColor`, `OffColor`, `OnIcon`, `OffIcon`, `Icon`) are closure getters (`func() s.Color` / `func() *ui.SVG`), and `TrackIcon`/`Card` are mount-time static options (wrap in `ui.DynamicOn` to switch dynamically).
- Forms: `Switch-01..07` (basic switch, custom `OnColor`/`OffColor`, fixed and changing thumb icons, track text and `TrackIcon`, accessible `SwitchOptions` labels, `Busy` and `Disabled` states) and `SettingSwitch-01..03` (`SwitchRow` with icon/card/error, `AutoSaveSwitch` preference receipt lifecycle, `Card` selection row).

## State, Identity & Host Ownership

- Pass a writable `*ui.Signal[bool]` to `toggle.Switch` / `toggle.SwitchRow` for interactive edits (passing `nil` renders a disabled Off display; wrap in `ui.DynamicOn` to swap the bound signal). Chain native `.Disabled(...)` on the returned `ui.Element` (or an ancestor) to disable interaction, and configure reduced motion via `theme.WithReducedMotion` or `motion.Adopt`.
- For `toggle.AutoSaveSwitch`, retain `*status.PreferenceField[bool]` once per setting and window (never rebind an in-flight field); after direct edits to exported fields on `*status.PreferenceField[bool]`, call `status.PreferenceField.Refresh()` so reactive watchers update.
- Call `status.PreferenceField.Close()` on permanent owner or window disposal to reject late receipts and clear pending operations (temporary hiding keeps the field open). No `Close()` method exists on `SwitchOptions`, `SwitchRowOptions`, or `AutoSaveSwitchOptions`.
- The host owns real preference storage, delivering detached `status.PreferenceRequest` receipts to `status.PreferenceField.Receive` on `Window.Update`, and reconciling unknown results in `OnCheck` without blindly replaying writes.

## Key Contracts & Pitfalls

- `SwitchRow` wraps the whole row as one native switch input and single Tab stop (`Icon` is decorative and hidden from assistive technology); `SwitchRowOptions.Error` implies `Invalid`.
- `SwitchOptions.OnText` / `OffText` and `OnIcon` / `OffIcon` reserve the wider state's dimensions so toggling never shifts surrounding layout; always set `SwitchOptions.Label` to name the setting rather than repeating decoration.
- `SwitchOptions.Busy` locks input and renders a progress indicator inside the thumb without overriding caller `.Disabled(...)` on the returned root (ambient reduced motion renders a static loader without asserting completion).
- On `AutoSaveSwitch`, unloaded (`Known: false`) or `nil` fields show an unknown status without fabricating an Off switch, and `SaveUnknown` locks further writes until `OnCheck` reconciles the original request.

## Related & Next Hop

- Form rows, checkboxes, and validation patterns: [patterns-forms.md](../patterns-forms.md)
- Multi-select toolbar toggles: [toggle-group.md](toggle-group.md)
