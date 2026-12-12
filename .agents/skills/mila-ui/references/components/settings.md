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

- Import `github.com/mira-lake/mila-ui/ui/settings`.
- Layout & stage calls: `settings.Page(o, body)`, `settings.PageHeader(o)`, `settings.SubNavLayout(activeID, items, o, content)` (generic over `V ui.ListValue[SubNavItem]`), `settings.PinnedStage(pinned, o, preview, body)`, `settings.Section(o, body)`, and `settings.Nested(body)`.
- Row calls (package-level or via `*settings.Scope`): `settings.Row(o, control)`, `settings.StackedRow(o, control)`, `settings.DisclosureRow(expanded, o, content)`, `settings.Block(o, content)`, `settings.TintRow(edit, tint, o)`, `settings.SliderEdit` (`SliderEdit.ElasticSlider(value, lo, hi, o)`, `SliderEdit.Preview`, `SliderEdit.PreviewTint`). Non-nil `*Func` option fields (such as `TitleFunc`, `DescriptionFunc`, `ModifiedFunc`, `ModifiedCountFunc`, `ValueFunc`, `DisabledFunc`, `ReduceMotionFunc`, `ActiveIDFunc`, `PinnedFunc`, `ExpandedFunc`, `TintFunc`) override their static counterparts reactively.
- Config & enums: `settings.PageOptions`, `settings.PageHeaderOptions`, `settings.SubNavOptions`, `settings.SubNavItem`, `settings.PinnedStageOptions`, `settings.SectionOptions`, `settings.RowOptions`, `settings.StackedRowOptions`, `settings.DisclosureRowOptions`, `settings.BlockOptions`, `settings.TintRowOptions`, `settings.SectionSurface` (`SurfaceGrouped`, `SurfaceFlat`), `settings.SubNavOrientation` (`SubNavAuto`, `SubNavHorizontal`, `SubNavVertical`), `settings.SubNavStyle` (`SubNavStyleDefault`, `SubNavStyleCard`), `settings.Tone` (`ToneNeutral`, `ToneAccent`, `ToneWarning`, `ToneDanger`).
- Forms: `Settings-01..Settings-02` (grouped vs flat sections and row primitives with inline/section reset, `SubNavLayout` + `PinnedStage` live preview).

## State, Identity & Host Ownership

- Retain host setting signals (`*ui.Signal[bool]` for `PinnedStage` / `DisclosureRow`, `*ui.Signal[string]` for `SubNavLayout` `activeID`, `*ui.Signal[theme.Tint]` for `TintRow`, `*ui.Signal[float64]` for `SliderEdit.ElasticSlider`), optional `*ui.ScrollState` (`ui.NewScrollState()`), and `*settings.SliderEdit` (zero value ready; read `Preview` / `PreviewTint` in bindings while using the committed signal for modified state and persistence) outside component bodies. Use a stable `.Key(...)` on the returned element when switching or listing sections, `SubNavLayout`, `PinnedStage`, or dynamic rows.
- Passing `nil` for `expanded` (`DisclosureRow`), `activeID` (`SubNavLayout`), or `Scroll` allocates mount-local state; passing `nil` for `pinned` (`PinnedStage`) requests pinning without showing a toggle.
- No public `Close()` method exists on `ui/settings`; local sub-nav and disclosure cleanup runs automatically on unmount.

## Key Contracts & Pitfalls

- `SectionOptions.Surface` defaults to `settings.SurfaceGrouped` (rounded card with 1px full-width dividers); use `settings.SurfaceFlat` for dense or embedded blocks without nested boxes. Supply `PageHeaderOptions.BackLabel` and `OnBack` on drill-down sub-pages to render a leading breadcrumb back button and `/` separator before `Title`.
- Setting `RowOptions.Modified: true` (or `SectionOptions.ModifiedCount > 0`) reveals the quiet inline or header reset affordance when `OnReset` is non-nil (or an accent dot when `OnReset` is nil). `TintRowOptions.OnCancel` reports aborted tint drags so hosts can restore live preview appearances without committing; `TintRowOptions.ReduceMotion` snaps slider motion alongside system reduced motion.
- `PinnedStage` hides its pin toggle and flows normally unless `PinnedStageOptions.ViewportHeight > 0` or `FillHeight: true` is set; pass a per-page `*ui.ScrollState` when restoring scroll across tab switches.
- `SubNavOptions.Orientation` defaults to `settings.SubNavAuto`, switching between vertical side rail and horizontal pill strip at `SubNavOptions.VerticalBreakpoint` (default `720` DIP); `SubNavOptions.ReduceMotion` snaps the active pill spring alongside system reduced motion. Setting `SubNavOptions.Style: settings.SubNavStyleCard` wraps a horizontal `tabs.Plucked` header and content panel in one theme card (staying horizontal under `SubNavAuto` so resizing never unmounts panel state; explicit `SubNavVertical` renders the side rail; pair with `SurfaceFlat` sections) that hugs short content tightly and caps to available height / `ViewportHeight` with a pinned header and edge-flush vertical scrollbar when overflowing (custom `PanelOwnsScroll` panels supply their own horizontal content padding; `PinnedStage` inherits the 20-DIP card inset automatically).

## Related & Next Hop

- Complete appearance & display settings page: [appearance.md](appearance.md)
- Specialized keyboard shortcut settings pattern: [keybindings-settings.md](keybindings-settings.md)
- Form rows and input controls: [patterns-forms.md](../patterns-forms.md)
