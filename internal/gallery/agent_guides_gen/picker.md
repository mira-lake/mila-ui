---
packages: ["ui/picker"]
extended: true
---

# Picker & Select (`ui/picker`)

Finite single-choice, multi-choice, inline-searchable, popup-searchable, and hierarchical tree selectors sharing native `SelectBase` / `ComboboxBase` semantics, keyboard navigation, and theme-adaptive popups.

## Use / Do Not Use

- Use `picker.Select` for single-choice string IDs, optionally enabling search via `SelectOptions.Query` (inline `ComboboxBase` when `PopupSearch` is false, or popup search header when `PopupSearch: true`).
- Use `picker.MultiSelect` for ordered unique `[]string` IDs with either a compact summary or selected chips (`MultiSelectOptions.Removable: true`).
- Use `picker.TreeSelect` or `picker.TreeMultiSelect` with `*picker.TreeSelectState` for hierarchical tree choices, or `picker.SearchSelect` when the host owns a custom query-driven result list (`SearchOptions`).
- Do not use `ui/picker` for free-text creation of arbitrary new tags (`ui/taginput` handles free tag entry) or multi-column datasets (`ui/table`).

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/picker` (and `github.com/mira-lake/mila-ui/ui/prop` for `prop.Text` and `prop.Bool`).
- Primary calls: `picker.Select(selected, choices, o) ui.Element`, `picker.MultiSelect(selected, choices, multiOpts) ui.Element`, `picker.TreeSelect(selected, state, nodes, treeOpts) ui.Element`, `picker.TreeMultiSelect(selected, state, nodes, treeMultiOpts) ui.Element`, `picker.SearchSelect(query, selectedID, options, searchOpts) *ui.TextInputElement`. List arguments accept slices, getter functions, signals, or memos (`ui.ListValue`). Tree pickers snapshot static node slices at mount for both display and selection. Supply a reactive list for later changes.
- Helpers & options: `picker.MatchOption`, `picker.SelectOption`, `picker.SelectOptions`, `picker.MultiSelectOptions` (embeds `SelectOptions` plus static `Removable`), `picker.TreeSelectNode`, `picker.TreeSelectState` (`TreeSelectState.Expanded`, `TreeSelectState.SetExpanded`, `TreeSelectState.Toggle`), `picker.TreeSelectOptions`, `picker.TreeMultiSelectOptions` (embeds `TreeSelectOptions` plus static `Cascade`), `picker.SearchOption`, `picker.SearchOptions`, variants `picker.SelectDefault`, `picker.SelectMinimal`, placements `picker.SelectAuto`, `picker.SelectBelowStart`, `picker.SelectBelowEnd`, `picker.SelectAboveStart`, `picker.SelectAboveEnd`.
- Reactive vs static options: text fields (`Label`, `Placeholder`, `SearchPlaceholder`, `Error`, `LoadingText`, `ErrorPrefix`, `EmptyText`) are `prop.Text` (`prop.Str` or `func() string`), boolean state flags (`Invalid`, `Loading`) are `prop.Bool` (`prop.True`/`prop.Flag` or `func() bool`), and lookup maps (`MissingLabels`, `Detail`, `BlockedReason`) are `func() map[string]string` getters. Structural config (`Variant`, `Placement`, `FlushLeading`, `PopupWidth`, `PopupMaxHeight`, `PopupSearch`, `Clearable`, `Removable`, `Cascade`, `RetainOptions`, `Query`) is mount-time static (wrap in `ui.DynamicOn` to reconfigure).
- Forms: `Select-01..Select-13` (basic, searchable combobox, multiple select, grouped options, clearable, removable chips, leading icons, searchable multi-select, metadata tags, minimal single/searchable, tree single/multi-select).

## State, Identity & Host Ownership

- Retain selected `*ui.Signal[string]` or `*ui.Signal[[]string]` values, optional `*ui.Signal[string]` `Query` pointers, and `*picker.TreeSelectState` (zero-value ready) outside rendering; give every `SelectOption`, `SearchOption`, and `TreeSelectNode` a unique, non-empty `ID` (labels may repeat). Passing a `nil` selection or query signal renders safely disabled; passing `nil` for `state` uses a local zero-value `TreeSelectState`.
- No public `Close()` method exists on `ui/picker`; popups dismiss automatically on selection (for single select), `Escape`, outside click, or unmount.
- Host owns candidate loading (`Loading`, `Error`), out-of-catalog label recovery (`SelectOptions.MissingLabels`), and persistence on `OnChange` / `SearchOptions.OnSelect` (never fired during search typing).

## Key Contracts & Pitfalls

- Unknown selected IDs are preserved and displayed via `SelectOptions.MissingLabels` (or the raw ID), never silently overwritten by the first candidate.
- For `picker.Select` and `picker.MultiSelect`, closing the popup or confirming an option clears `SelectOptions.Query` automatically; in `picker.SearchSelect`, the host owns `selectedID` (`ui.StringValue`) and clearing `query`, adopting the confirmed ID inside `SearchOptions.OnSelect(id)`.
- `MultiSelect` keeps its popup open while toggling items; setting `MultiSelectOptions.Removable: true` renders compact chips in the trigger while keeping individual toggling in the popup (and `Clearable` provides trigger-level clear-all).
- `SearchOptions.BlockedReason` disables confirmation (including keyboard Enter) while keeping rows readable; `SearchOptions.RetainOptions` keeps existing rows visible during background refresh.
- Setting `SelectOptions.Loading` or `SelectOptions.Error` suppresses candidates in `Select`/`MultiSelect`/`TreeSelect` without altering current selections.
- `SelectOptions.Variant` (`picker.SelectMinimal`) offers a compact borderless trigger for inline metadata rows (pair with `SelectOptions.FlushLeading` to drop its leading inset for flush alignment) while retaining shared focus, invalid, and popup behavior; chain native `.Disabled(...)` on the returned `ui.Element` (or `*ui.TextInputElement` from `picker.SearchSelect`) to disable controls, and configure reduced motion via `theme.WithReducedMotion` or `motion.Adopt`.

## Layout & Sizing

- Popups default to `SelectAuto` placement with a 12 DIP window edge margin and 4 DIP trigger gap, flipping vertically when constrained; override dimensions with `SelectOptions.PopupWidth` and `SelectOptions.PopupMaxHeight`.

## Related & Next Hop

- Form field ergonomics and validation: [patterns-forms.md](../patterns-forms.md)
- Overlay anchoring and keyboard dismissal: [patterns-overlays.md](../patterns-overlays.md)
