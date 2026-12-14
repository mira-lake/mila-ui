---
packages: ["ui/settings"]
---

# Settings (`ui/settings`)

Composable settings page architecture providing reading-width pages, headers, horizontal/vertical secondary navigation (`SubNavLayout`), pinnable live-preview stages (`PinnedStage`), grouped/flat sections, and standardized rows with quiet inline reset actions.

## Use / Do Not Use

- Use `settings.Page`, `settings.PageHeader`, `settings.Section`, `settings.Scope` (`Scope.Row`, `Scope.StackedRow`, `Scope.DisclosureRow`, `Scope.Block`, `Scope.TintRow`), and `settings.Nested` to structure preference pages consistently.
- Use `settings.SubNavLayout` for in-page secondary navigation (`SubNavAuto`, `SubNavHorizontal`, `SubNavVertical`) and `settings.PinnedStage` when pairing a live preview with scrollable controls.
- Do not nest scrollable containers inside `SubNavLayout` when `PinnedStage` owns scrolling (`FillHeight` / `ViewportHeight`); set `SubNavOptions.PanelOwnsScroll: true` so only one scroller is active.
- Do not rely on `ui/settings` for default comparison, validation logic, or persistence; the host owns setting values, `Modified` / `ModifiedCount`, and `OnReset` callbacks.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/settings` (and `github.com/mira-lake/mila-ui/ui/prop` for `prop.Str` / `prop.Flag`).
- Layout & stage calls: `settings.Page(o, body)`, `settings.PageHeader(o)`, `settings.SubNavLayout(activeID, items, o, content)` (generic over `V ui.ListValue[SubNavItem]`: slice, getter, `*ui.Signal[[]SubNavItem]`, `*ui.Memo[[]SubNavItem]`, or `*ui.Async[[]SubNavItem]`), `settings.PinnedStage(pinned, o, preview, body)`, `settings.Section(o, body)`, and `settings.Nested(body)`.
- Row calls (package-level or `*settings.Scope`): `settings.Row`, `settings.StackedRow`, `settings.DisclosureRow`, `settings.Block`, `settings.TintRow`, and `settings.SliderEdit` (`ElasticSlider`, `Preview`, `PreviewTint`, `ResetDraft`). Live display fields accept `prop.Text` (`Title`, `Description`, `Context`, `BackLabel`, `Badge`, `Value`, `Notice`, `Summary`, `Status`, `Label`, `ResetLabel`), `prop.Bool` (`Modified`), `func() int` (`ModifiedCount`), and `func() Tone` (`Tone`, `BadgeTone`, `NoticeTone`). Structural fields (`Surface`, `Orientation`, `Style`, `ViewportHeight`, `FillHeight`, `PanelOwnsScroll`, `MaxWidth`, `Gap`, `Global`, `Step`, `Flush`, `Divider`) are static at mount (wrap in `ui.DynamicOn` to swap). Disable via `Element.Disabled`; control reduced motion via `theme.WithReducedMotion` or `motion.Adopt`.
- Config & enums: `settings.PageOptions`, `settings.PageHeaderOptions`, `settings.SubNavOptions`, `settings.SubNavItem`, `settings.PinnedStageOptions`, `settings.SectionOptions`, `settings.RowOptions`, `settings.StackedRowOptions`, `settings.DisclosureRowOptions`, `settings.BlockOptions`, `settings.TintRowOptions`, `settings.SectionSurface` (`SurfaceGrouped`, `SurfaceFlat`), `settings.SubNavOrientation` (`SubNavAuto`, `SubNavHorizontal`, `SubNavVertical`), `settings.SubNavStyle` (`SubNavStyleDefault`, `SubNavStyleCard`), `settings.Tone` (`ToneNeutral`, `ToneAccent`, `ToneWarning`, `ToneDanger`).
- Forms: `Settings-01..Settings-02` (grouped vs flat sections, row primitives, inline/section reset, `SubNavLayout` + `PinnedStage`).

## State, Identity & Host Ownership

- Retain host signals (`*ui.Signal[bool]` for `PinnedStage` / `DisclosureRow`, `*ui.Signal[string]` for `SubNavLayout`, `*ui.Signal[theme.Tint]` for `TintRow`, `*ui.Signal[float64]` for `SliderEdit.ElasticSlider`), optional `*ui.ScrollState`, and `*settings.SliderEdit` (zero value ready; read `Preview` / `PreviewTint` in bindings, commit persistence on the signal, and call `ResetDraft()` to drop an in-flight drag outside a cancel callback) outside views. Chain `.Key(...)` on dynamic sections, layouts, or rows.
- Passing `nil` for `expanded`, `activeID`, or `Scroll` allocates mount-local state; `nil` `pinned` requests pinning without showing a toggle.
- No public `Close()` method exists on `ui/settings`; local sub-nav and disclosure cleanup runs automatically on unmount.

## Key Contracts & Pitfalls

- `SectionOptions.Surface` defaults to `settings.SurfaceGrouped` (rounded card with 1px full-width dividers); use `settings.SurfaceFlat` inside framed surfaces to avoid nested cards. Supply `PageHeaderOptions.BackLabel` and `OnBack` on drill-down pages for a leading breadcrumb back button.
- Truthy `RowOptions.Modified` (or positive `SectionOptions.ModifiedCount`) reveals inline or header reset actions when `OnReset` is non-nil (or an accent dot when `OnReset` is nil). `TintRowOptions.OnCancel` reports aborted tint drags so hosts can restore live previews.
- `PinnedStage` hides its pin toggle unless `ViewportHeight > 0` or `FillHeight: true`; pass a per-page `*ui.ScrollState` to restore scroll across tab switches.
- `SubNavOptions.Orientation` defaults to `settings.SubNavAuto` (switching vertical/horizontal at `VerticalBreakpoint`, default `720` DIP). `SubNavOptions.Style: settings.SubNavStyleCard` pairs a horizontal `tabs.Plucked` header and panel in one card (staying horizontal under `SubNavAuto` so resizing keeps panel state; explicit `SubNavVertical` renders a rail; pair with `SurfaceFlat`), capping to available height / `ViewportHeight` with a pinned header and edge-flush scrollbar (`PinnedStage` inherits the 20-DIP inset; custom `PanelOwnsScroll` panels supply their own horizontal padding).

## Related & Next Hop

- Complete appearance & display settings page: [appearance.md](appearance.md)
- Specialized keyboard shortcut settings pattern: [keybindings-settings.md](keybindings-settings.md)
- Form rows and input controls: [patterns-forms.md](../patterns-forms.md)
