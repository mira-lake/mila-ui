---
packages: ["ui/toggle"]
---

# Toggle & Switch (`ui/toggle`)

Immediate-effect boolean switches (`toggle.Switch`) and labeled setting rows (`toggle.SwitchRow`).

## Use / Do Not Use

- Use `toggle.Switch` for standalone immediate boolean settings and `toggle.SwitchRow` for full-row settings with wrapping `Title`, `Description`, optional `Icon`, `Card`, `Warning`, and `Error`.
- Use `settings.AutoSaveSwitch` (in `ui/settings`) with `*settings.PreferenceField[bool]` when toggling triggers async persistence with saving/confirmed/failed/unknown receipt tracking.
- Do not use `ui/toggle` for choices submitted later inside a form (`ui/checkbox`), multi-item inline formatting strips (`button.ToggleGroup`), or mutually exclusive options (`ui/segmented`).
- Observe changes with `OnChange` and do not invert the bound signal again there; native `SwitchBase` mutates a writable `*ui.Signal[bool]` first. On `Switch` and `SwitchRow`, custom `OnClick` replaces click and keyboard activation but leaves drag enabled. A drag can commit via `OnChange` and then fire the custom click on release.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/toggle` (and `github.com/mira-lake/mila-ui/ui/prop` for `prop.Text` and `prop.Bool`).
- Primary calls: `toggle.Switch(on, o) ui.Element` (`*ui.Signal[bool]`, `toggle.SwitchOptions`) and `toggle.SwitchRow(on, o) ui.Element` (`*ui.Signal[bool]`, `toggle.SwitchRowOptions`).
- Options channels: text fields (`Label`, `OnText`, `OffText`, `Title`, `Description`, `Error`) are `prop.Text` (`prop.Str` or `func() string`), `Invalid`, `Busy`, `Locked`, and `Warning` are `prop.Bool` (`prop.True`/`prop.Flag` or `func() bool`), dynamic colors/icons (`OnColor`, `OffColor`, `OnIcon`, `OffIcon`, `Icon`) are closure getters (`func() s.Color` / `func() *ui.SVG`), and `TrackIcon`/`Card` are mount-time static options (wrap in `ui.DynamicOn` to switch dynamically).
- Forms: `Switch-01..07` (basic switch, custom `OnColor`/`OffColor`, fixed and changing thumb icons, track text and `TrackIcon`, accessible `SwitchOptions` labels, `Busy` and `Disabled` states), `AutoSaveSwitch-01` (autosave row via `settings.AutoSaveSwitch`), and `SwitchRow-01..02` (card row and validation error row).

## State, Identity & Host Ownership

- Pass a writable `*ui.Signal[bool]` to `toggle.Switch` / `toggle.SwitchRow` for interactive edits (passing `nil` renders a disabled Off display; wrap in `ui.DynamicOn` to swap the bound signal). Chain native `.Disabled(...)` on the returned `ui.Element` (or an ancestor) to disable interaction, and configure reduced motion via `theme.WithReducedMotion` or `motion.Adopt`.
- No `Close()` method exists on `ui/toggle`, `SwitchOptions`, or `SwitchRowOptions`.

## Key Contracts & Pitfalls

- `SwitchRow` wraps the whole row as one native switch input and single Tab stop (`Icon` is decorative and hidden from assistive technology); `SwitchRowOptions.Error` implies `Invalid`, and `SwitchRowOptions.Warning` highlights the card border in the warning mark when `Card: true`.
- `SwitchOptions.OnText` / `OffText` and `OnIcon` / `OffIcon` reserve the wider state's dimensions so toggling never shifts surrounding layout; always set `SwitchOptions.Label` to name the setting rather than repeating decoration.
- `SwitchOptions.Busy` locks input and renders a progress indicator inside the thumb without overriding caller `.Disabled(...)` on the returned root (ambient reduced motion renders a static loader without asserting completion).
- `SwitchOptions.Locked` locks input, sets assistive disabled state, removes the switch from Tab order, and paints the track in its disabled palette without showing progress or dimming surrounding `SwitchRow` copy (ancestor `.Disabled(...)` still applies natively).

## Related & Next Hop

- Preference-backed autosave switch (`settings.AutoSaveSwitch`): [settings.md](settings.md)
- Form rows, checkboxes, and validation patterns: [patterns-forms.md](../patterns-forms.md)
- Multi-select toolbar toggles: [toggle-group.md](toggle-group.md)
