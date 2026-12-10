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
- Layout & stage calls: `settings.Page`, `settings.PageHeader`, `settings.SubNavLayout`, `settings.PinnedStage`, `settings.Section`, `settings.Nested`, `settings.SubNavSpacer`.
- Row calls (package-level or via `*settings.Scope`): `settings.Row`, `settings.StackedRow`, `settings.DisclosureRow`, `settings.Block`, `settings.TintRow`, `settings.SliderEdit` (`SliderEdit.ElasticSlider`, `SliderEdit.Preview`, `SliderEdit.PreviewTint`).
- Config & enums: `settings.PageOptions`, `settings.PageHeaderOptions`, `settings.SubNavOptions`, `settings.SubNavItem`, `settings.PinnedStageOptions`, `settings.SectionOptions`, `settings.RowOptions`, `settings.StackedRowOptions`, `settings.DisclosureRowOptions`, `settings.BlockOptions`, `settings.TintRowOptions`, `settings.SectionSurface` (`SurfaceGrouped`, `SurfaceFlat`), `settings.SubNavOrientation` (`SubNavAuto`, `SubNavHorizontal`, `SubNavVertical`), `settings.SubNavStyle` (`SubNavStyleDefault`, `SubNavStyleCard`), `settings.Tone` (`ToneNeutral`).
- Forms: `Settings-01..Settings-02` (grouped vs flat sections and row primitives with inline/section reset, `SubNavLayout` + `PinnedStage` live preview).

## State, Identity & Host Ownership

- Key `settings.Section`, `settings.SubNavLayout`, `settings.PinnedStage`, and every row with `c.Key(...)`.
- Retain host setting values, `*bool` (`PinnedStage`, `DisclosureRow`), `*string` (`SubNavLayout` `activeID`), optional `*ui.ScrollState`, and `*settings.SliderEdit` (zero value ready) outside rendering.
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
