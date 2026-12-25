---
packages: ["ui/iconpicker"]
---

# Icon Picker (`ui/iconpicker`)

Trigger-opened searchable, categorized icon selector over Mila's embedded Lucide and custom status glyphs, supporting both full field triggers and compact icon-only toolbar buttons.

## Use / Do Not Use

- Use `iconpicker.Picker` when users choose a canonical icon name by searching keywords or browsing semantic categories.
- Use `iconpicker.Options{IconOnly: true}` for compact entity or toolbar triggers bound to the same picker behavior.
- Do not use `ui/iconpicker` for arbitrary free-text names or unverified external SVGs; values bind to canonical embedded names.
- Do not construct `*iconpicker.Catalog` values inside reactive bindings or views; build restricted catalogs once during setup and return the current snapshot from `Options.Catalog` (`func() *iconpicker.Catalog`).

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/iconpicker`.
- Primary call: `iconpicker.Picker(value, state, o)` (`*ui.Signal[string]`, `*iconpicker.State`, `iconpicker.Options` with `prop.Text` label fields including `Label`, `Placeholder`, `SearchLabel`, `EmptyText`, `ClearLabel`, `UnavailableText`, `ClearSearchLabel`, `CountText`, plus `Catalog func() *iconpicker.Catalog`, `Clearable`, `IconOnly`, and `OnChange`) and `iconpicker.NewState()`. Disable via native `.Disabled(...)` on the returned element.
- Catalog API: `iconpicker.DefaultCatalog()` (full embedded inventory), `iconpicker.NewCatalog(entries, categories)` returning an immutable `(*iconpicker.Catalog, error)` from `iconpicker.Entry` and `iconpicker.Category`, plus `Catalog.Categories`, `Catalog.Entries`, and `Catalog.Len`.
- Forms: `IconPicker-01` (searchable categorized icon picker with full field trigger and compact `IconOnly` toolbar trigger).

## State, Identity & Host Ownership

- Retain one `*ui.Signal[string]` for the canonical icon name and one `iconpicker.State` per field and window; use a stable `.Key(...)` on the returned element among siblings or dynamic lists.
- `State` holds `Open *ui.Signal[bool]`, `Query *ui.Signal[string]`, and `Category *ui.Signal[string]` (`Picker` initializes nil signals on mount; keep their identities stable). Read or update presentation via `.Get()` / `.Set(...)` (for example `state.Category.Set(id)`); they never mutate the bound `*ui.Signal[string]` value. A `nil` `value` disables the picker, while a `nil` `state` uses local presentation for that mount.
- Wrap `iconpicker.Picker` in `ui.DynamicOn` when switching `value` or `state` owners so the previous popup retires cleanly.
- No public `Close()` method exists on `ui/iconpicker`. Call `State.Dismiss()` on the owning UI thread to close the popover and clear transient highlight tracking while keeping the state reusable.
- The host owns the authoritative `*ui.Signal[string]` icon name, persistence, and `Options.OnChange` side effects (fired once on explicit click, grid `Enter`, or footer Clear when the value changes, never during browsing).

## Key Contracts & Pitfalls

- `Search` `Enter` is reserved for text editing and IME confirmation and never selects an icon; press `Down` to enter the windowed grid, arrow keys to highlight, and `Enter` to confirm.
- `Escape`, outside press, or `Tab` leaving the popover dismisses without adopting a new choice; explicit confirmation and `Escape` return focus to the trigger.
- Replacing the catalog returned by `Options.Catalog` never mutates an already selected icon name; values outside the active catalog remain readable and render as unavailable (`Options.UnavailableText`) until cleared or changed.
- `Options.Clearable` adds a footer clear action (`Options.ClearLabel`) that clears the bound value and closes, distinct from the search input's query-clear button (`Options.ClearSearchLabel`).

## Related & Next Hop

- Overlay placement and focus return: [patterns-overlays.md](../patterns-overlays.md)
- Form field composition: [patterns-forms.md](../patterns-forms.md)
