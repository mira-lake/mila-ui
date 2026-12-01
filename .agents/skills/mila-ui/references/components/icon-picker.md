---
packages: ["ui/iconpicker"]
---

# Icon Picker (`ui/iconpicker`)

Trigger-opened searchable, categorized icon selector over Mila's embedded Lucide and custom status glyphs, supporting both full field triggers and compact icon-only toolbar buttons.

## Use / Do Not Use

- Use `iconpicker.Picker` when users choose a canonical icon name by searching keywords or browsing semantic categories.
- Use `iconpicker.Options{IconOnly: true}` for compact entity or toolbar triggers bound to the same picker behavior.
- Do not use `ui/iconpicker` for arbitrary free-text names or unverified external SVGs; values bind to canonical embedded names.
- Do not pass `iconpicker.Options.Catalog` constructed inside a render closure; build restricted catalogs once outside rendering.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/iconpicker`.
- Primary call: `iconpicker.Picker(c, &value, &state, o)` with `iconpicker.Options` and `iconpicker.State`.
- Catalog API: `iconpicker.DefaultCatalog()` (full embedded inventory), `iconpicker.NewCatalog(entries, categories)` returning an immutable `*iconpicker.Catalog` from `iconpicker.Entry` and `iconpicker.Category`, plus `Catalog.Categories`, `Catalog.Entries`, and `Catalog.Len`.
- Forms: `IconPicker-01` (searchable categorized icon picker with full field trigger and compact `IconOnly` toolbar trigger).

## State, Identity & Host Ownership

- Key every `iconpicker.Picker` call with `c.Key(...)` among siblings.
- Retain one `iconpicker.State` per field and window; its zero value is ready. `State.Open`, `State.Query`, and `State.Category` control presentation only and never mutate the bound `*string` value.
- No public `Close()` method exists on `ui/iconpicker`; unmount cleanup runs automatically.
- The host owns the authoritative `*string` icon name, persistence, and `Options.OnChange` side effects (fired once on explicit click, grid Enter, or footer Clear, never during browsing).

## Key Contracts & Pitfalls

- `Search` Enter is reserved for text editing and IME confirmation and never selects an icon; press `Down` to enter the windowed grid, arrow keys to highlight, and `Enter` to confirm.
- `Escape`, outside press, or `Tab` leaving the popover dismisses without adopting a new choice; explicit confirmation and `Escape` return focus to the trigger.
- Replacing `Options.Catalog` never mutates an already selected icon name; values outside the active catalog remain readable and render as unavailable (`Options.UnavailableText`) until cleared or changed.
- `Options.Clearable` adds a footer clear action (`Options.ClearLabel`) that clears the bound value and closes, distinct from the search input's query-clear button (`Options.ClearSearchLabel`).

## Related & Next Hop

- Overlay placement and focus return: [patterns-overlays.md](../patterns-overlays.md)
- Form field composition: [patterns-forms.md](../patterns-forms.md)
