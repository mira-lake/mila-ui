---
packages: ["ui/toggle"]
---

# Toggle & Switch (`ui/toggle`)

Immediate-effect boolean switches (`toggle.Switch`), labeled setting rows (`toggle.SwitchRow`), and preference-backed auto-saving rows (`toggle.AutoSaveSwitch` with `status.PreferenceField`).

## Use / Do Not Use

- Use `toggle.Switch` for standalone immediate boolean settings and `toggle.SwitchRow` for full-row settings with wrapping `Title`, `Description`, optional `Icon`, `Card`, and `Error`.
- Use `toggle.AutoSaveSwitch` with `*status.PreferenceField[bool]` when toggling triggers async persistence with saving/confirmed/failed/unknown receipt tracking (`OnSave`, `OnCheck`).
- Do not use `ui/toggle` for choices submitted later inside a form (`ui/checkbox`), multi-item inline formatting strips (`button.ToggleGroup`), or mutually exclusive options (`ui/segmented`).
- Do not invert `*on` a second time inside `OnChange`; native `SwitchBase` mutates `*on` before notifying.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/toggle`.
- Primary calls: `toggle.Switch(c, on, o)` (`toggle.SwitchOptions`), `toggle.SwitchRow(c, on, o)` (`toggle.SwitchRowOptions`), and `toggle.AutoSaveSwitch(c, field, o)` (`toggle.AutoSaveSwitchOptions`).
- Forms: `Switch-01..07` (basic switch, custom `OnColor`/`OffColor`, fixed and changing thumb icons, track text and `TrackIcon`, accessible `SwitchOptions` labels, `Busy` and `Disabled` states) and `SettingSwitch-01..03` (`SwitchRow` with icon/card/error, `AutoSaveSwitch` preference receipt lifecycle, `Card` selection row).

## State, Identity & Host Ownership

- Key every `toggle.Switch`, `toggle.SwitchRow`, and `toggle.AutoSaveSwitch` call with `c.Key(...)` among siblings.
- Caller owns `*on` (`*bool`, outside the render closure) or `*status.PreferenceField[bool]` (initialized once per setting and window; never rebind an in-flight field).
- Call `status.PreferenceField.Close()` on permanent owner or window disposal to reject late receipts and clear pending operations (temporary hiding keeps the field open). No `Close()` method exists on `SwitchOptions` or `SwitchRowOptions`.
- The host owns real preference storage, delivering detached `status.PreferenceRequest` receipts to `status.PreferenceField.Receive` on `Window.Update`, and reconciling unknown results in `OnCheck` without blindly replaying writes.

## Key Contracts & Pitfalls

- `SwitchRow` wraps the whole row as one native switch input and single Tab stop (`Icon` is decorative and hidden from assistive technology); `SwitchRowOptions.Error` implies `Invalid`.
- `SwitchOptions.OnText` / `OffText` and `OnIcon` / `OffIcon` reserve the wider state's dimensions so toggling never shifts surrounding layout; always set `SwitchOptions.Label` to name the setting rather than repeating decoration.
- `SwitchOptions.Busy` locks input and renders a progress indicator inside the thumb (`ReduceMotion` renders a static loader without asserting completion).
- On `AutoSaveSwitch`, unloaded values (`Known: false`) show an unknown status without fabricating an Off switch, and `SaveUnknown` locks further writes until `OnCheck` reconciles the original request.

## Related & Next Hop

- Form rows, checkboxes, and validation patterns: [patterns-forms.md](../patterns-forms.md)
- Multi-select toolbar toggles: [toggle-group.md](toggle-group.md)
