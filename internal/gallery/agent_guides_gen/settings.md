---
packages: ["ui/settings"]
---

# Settings (`ui/settings`)

Composable settings page architecture providing reading-width pages, headers, secondary navigation (`SubNavLayout`), pinnable live-preview stages (`PinnedStage`), grouped/flat sections, preference-backed autosave switches (`AutoSaveSwitch`), and standardized rows with quiet inline reset actions.

## Use / Do Not Use

- Use `settings.Page`, `settings.PageHeader`, `settings.Section`, `settings.Scope` (`Scope.Row`, `Scope.StackedRow`, `Scope.DisclosureRow`, `Scope.Block`, `Scope.TintRow`), `settings.AutoSaveSwitch`, and `settings.Nested` to structure preference pages.
- Use `settings.SubNavLayout` for in-page navigation (`SubNavAuto`, `SubNavHorizontal`, `SubNavVertical`), `settings.PinnedStage` for live previews beside scrollable controls, and `settings.AutoSaveSwitch` with `*status.PreferenceField[bool]` for receipt-tracked async preferences (`OnSave`, `OnCheck`).
- Do not nest scrollable containers inside `SubNavLayout` when `PinnedStage` owns scrolling (`FillHeight` / `ViewportHeight`); set `SubNavOptions.PanelOwnsScroll: true`.
- Do not rely on `ui/settings` for default comparison, validation logic, or persistence; the host owns values, `Modified` / `ModifiedCount`, and `OnReset` / `OnSave` / `OnCheck` callbacks.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/settings` (`ui/prop` for `prop.Str`/`prop.Flag`; `ui/status` for `status.PreferenceField[bool]`).
- Layout & stage: `settings.Page(o, body)`, `settings.PageHeader(o)`, `settings.SubNavLayout(activeID, items, o, content)` (generic `V ui.ListValue[SubNavItem]`), `settings.PinnedStage(pinned, o, preview, body)`, `settings.Section(o, body)`, `settings.Nested(body)`.
- Rows & preferences (package-level or `*settings.Scope`): `settings.Row`, `settings.StackedRow`, `settings.DisclosureRow`, `settings.Block`, `settings.TintRow`, `settings.AutoSaveSwitch(field, o) ui.Element` (`*status.PreferenceField[bool]`, `settings.AutoSaveSwitchOptions`), `settings.SliderEdit` (`ElasticSlider`, `Preview`, `PreviewTint`, `ResetDraft`). Live fields accept `prop.Text` (`Title`, `Description`, `Context`, `BackLabel`, `Badge`, `Value`, `Notice`, `Summary`, `Status`, `Label`, `ResetLabel`), `prop.Bool` (`Modified`), `func() int` (`ModifiedCount`), `func() Tone` (`Tone`, `BadgeTone`, `NoticeTone`). Static fields (`Surface`, `Orientation`, `Style`, `RailWidth`, `MinLabelWidth`, `ViewportHeight`, `FillHeight`, `PanelOwnsScroll`, `MaxWidth`, `Gap`, `Global`, `Step`, `Flush`, `Divider`, `Card`) and `Leading` slots need `ui.DynamicOn` to swap. Disable via `Element.Disabled`; configure reduced motion via `theme.WithReducedMotion` or `motion.Adopt`.
- Config & enums: `settings.PageOptions`, `settings.PageHeaderOptions`, `settings.SubNavOptions`, `settings.SubNavItem`, `settings.PinnedStageOptions`, `settings.SectionOptions`, `settings.RowOptions`, `settings.StackedRowOptions`, `settings.DisclosureRowOptions`, `settings.BlockOptions`, `settings.TintRowOptions`, `settings.AutoSaveSwitchOptions`, `settings.SectionSurface` (`SurfaceGrouped`, `SurfaceFlat`), `settings.SubNavOrientation` (`SubNavAuto`, `SubNavHorizontal`, `SubNavVertical`), `settings.SubNavStyle` (`SubNavStyleDefault`, `SubNavStyleCard`), `settings.Tone` (`ToneNeutral`, `ToneAccent`, `ToneWarning`, `ToneDanger`).
- Forms: `Settings-01..Settings-02` (grouped vs flat sections, row primitives, inline/section reset, `SubNavLayout` + `PinnedStage`).

## State, Identity & Host Ownership

- Retain host signals (`*ui.Signal[bool]` for `PinnedStage`/`DisclosureRow`, `*ui.Signal[string]` for `SubNavLayout`, `*ui.Signal[theme.Tint]` for `TintRow`, `*ui.Signal[float64]` for `SliderEdit.ElasticSlider`), optional `*ui.ScrollState`, and `*settings.SliderEdit` (read `Preview`/`PreviewTint`, commit on signal, call `ResetDraft()` to drop drags) outside views. Chain `.Key(...)` on dynamic sections or rows.
- For `settings.AutoSaveSwitch`, retain `*status.PreferenceField[bool]` once per setting and window (never rebind in-flight); call `status.PreferenceField.Refresh()` after direct field edits, deliver detached `status.PreferenceRequest` receipts to `status.PreferenceField.Receive` on `Window.Update`, and reconcile unknown results in `OnCheck` without replaying writes.
- Call `status.PreferenceField.Close()` on permanent owner or window disposal to reject late receipts and clear pending work (temporary hiding keeps the field open). No `Close()` method exists on `ui/settings` types or `AutoSaveSwitchOptions`.

## Key Contracts & Pitfalls

- `SectionOptions.Surface` defaults to `settings.SurfaceGrouped` (rounded card with 1px hairlines); use `settings.SurfaceFlat` inside framed surfaces to avoid nested cards. Supply `PageHeaderOptions.BackLabel` and `OnBack` on drill-down pages.
- Truthy `RowOptions.Modified` or positive `SectionOptions.ModifiedCount` reveals inline/header reset when `OnReset` is set (or an accent dot when nil). `TintRowOptions.OnCancel` reports aborted tint drags.
- `PinnedStage` hides its pin toggle unless `ViewportHeight > 0` or `FillHeight: true`; pass a per-page `*ui.ScrollState` to restore scroll across tab switches.
- `SubNavOptions.Orientation` defaults to `settings.SubNavAuto` (`VerticalBreakpoint` default `720` DIP). `SubNavOptions.Style: settings.SubNavStyleCard` pairs a horizontal `tabs.Plucked` header and panel in one card (`SubNavAuto` stays horizontal; explicit `SubNavVertical` renders a rail; pair with `SurfaceFlat`), capping to `ViewportHeight` / available height with an edge-flush scrollbar.
- On `settings.AutoSaveSwitch`, unloaded (`Known: false`) or `nil` fields show unknown status without fabricating Off, and `SaveUnknown` locks writes until `OnCheck` reconciles the original request.

## Related & Next Hop

- Immediate switches and rows (`toggle.Switch`, `toggle.SwitchRow`): [toggle.md](toggle.md)
- Complete appearance & display settings page: [appearance.md](appearance.md)
- Specialized keyboard shortcut settings pattern: [keybindings-settings.md](keybindings-settings.md)
- Form rows and input controls: [patterns-forms.md](../patterns-forms.md)
