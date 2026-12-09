---
packages: ["ui/picker"]
extended: true
---

# Picker & Select (`ui/picker`)

Finite single-choice, multi-choice, inline-searchable, popup-searchable, and hierarchical tree selectors sharing native `SelectBase` / `ComboboxBase` semantics, keyboard navigation, and theme-adaptive popups.

## Use / Do Not Use

- Use `picker.Select` for single-choice string IDs, optionally enabling search via `SelectOptions.Query` (inline `ComboboxBase` when `PopupSearch` is false, or popup search header when `PopupSearch: true`).
- Use `picker.MultiSelect` for ordered unique `[]string` IDs with either a compact summary or selected chips (`MultiSelectOptions.Removable: true`).
- Use `picker.TreeSelect` or `picker.TreeMultiSelect` with `picker.TreeSelectState` for hierarchical tree choices, or `picker.SearchSelect` when the host owns a custom query-driven result list (`SearchOptions`).
- Do not use `ui/picker` for free-text creation of arbitrary new tags (`ui/taginput` handles free tag entry) or multi-column datasets (`ui/table`).

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/picker`.
- Primary calls: `picker.Select(c, &selected, choices, o)`, `picker.MultiSelect(c, &selected, choices, multiOpts)`, `picker.TreeSelect(c, &selected, &treeState, nodes, treeOpts)`, `picker.TreeMultiSelect(c, &selected, &treeState, nodes, treeMultiOpts)`, `picker.SearchSelect(c, &query, selectedID, options, searchOpts)`.
- Helpers & options: `picker.MatchOption`, `picker.SelectOption`, `picker.SelectOptions`, `picker.MultiSelectOptions`, `picker.TreeSelectNode`, `picker.TreeSelectState` (`TreeSelectState.Expanded`, `TreeSelectState.SetExpanded`), `picker.TreeSelectOptions`, `picker.TreeMultiSelectOptions`, `picker.SearchOption`, `picker.SearchOptions`, variants `picker.SelectDefault`, `picker.SelectMinimal`, placements `picker.SelectAuto`, `picker.SelectBelowStart`, `picker.SelectBelowEnd`, `picker.SelectAboveStart`, `picker.SelectAboveEnd`.
- Forms: `Select-01..Select-13` (basic, searchable combobox, multiple select, grouped options, clearable, removable chips, leading icons, searchable multi-select, metadata tags, popup search header, minimal variant, tree single/multi-select, placement).

## State, Identity & Host Ownership

- Key every `picker.Select`, `picker.MultiSelect`, `picker.TreeSelect`, `picker.TreeMultiSelect`, and `picker.SearchSelect` with `c.Key(...)`.
- Retain selected `*string` or `*[]string` values, optional `*string` `Query` pointers, and `*picker.TreeSelectState` outside rendering; give every `SelectOption` and `TreeSelectNode` a unique, non-empty `ID` (labels may repeat).
- No public `Close()` method exists on `ui/picker`; popups dismiss automatically on selection (for single select), `Escape`, outside click, or unmount.
- Host owns candidate loading (`Loading`, `Error`), out-of-catalog label recovery (`SelectOptions.MissingLabels`), and persistence on `OnChange` (never fired during search typing).

## Key Contracts & Pitfalls

- Unknown selected IDs are preserved and displayed via `SelectOptions.MissingLabels` (or the raw ID), never silently overwritten by the first candidate.
- For `picker.Select` and `picker.MultiSelect`, closing the popup or confirming an option clears `SelectOptions.Query` automatically; in `picker.SearchSelect`, the host owns clearing `query`, and should adopt the returned ID only when the returned confirmation `bool` is true.
- `MultiSelect` keeps its popup open while toggling items; setting `MultiSelectOptions.Removable: true` renders compact chips in the trigger while keeping individual toggling in the popup (and `Clearable` provides trigger-level clear-all).
- `SearchOptions.BlockedReason` disables confirmation (including keyboard Enter) while keeping rows readable; `SearchOptions.RetainOptions` keeps existing rows visible during background refresh.
- Setting `SelectOptions.Loading` or `SelectOptions.Error` suppresses candidates in `Select`/`MultiSelect`/`TreeSelect` without altering current selections.
- `SelectOptions.Variant` (`picker.SelectMinimal`) offers a compact borderless trigger for inline metadata rows (pair with `SelectOptions.FlushLeading` to drop its leading inset for flush alignment) while retaining shared focus, invalid, and popup behavior; `SelectOptions.ReduceMotion` and `TreeSelectOptions.ReduceMotion` snap control motion alongside system reduced motion.

## Layout & Sizing

- Popups default to `SelectAuto` placement with a 12 DIP window edge margin and 4 DIP trigger gap, flipping vertically when constrained; override dimensions with `SelectOptions.PopupWidth` and `SelectOptions.PopupMaxHeight`.

## Related & Next Hop

- Form field ergonomics and validation: [patterns-forms.md](../patterns-forms.md)
- Overlay anchoring and keyboard dismissal: [patterns-overlays.md](../patterns-overlays.md)
