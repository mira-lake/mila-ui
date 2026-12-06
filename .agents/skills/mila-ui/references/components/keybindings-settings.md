---
packages: ["ui/keybindings"]
---

# Keybindings Settings (`ui/keybindings`)

Reusable caller-owned keyboard shortcut settings panel with live search, grouped command rows, inline `When` scope selectors, capture-scoped shortcut recording, conflict banners, custom binding creation, and JSON override export.

## Use / Do Not Use

- Use `keybindings.Panel` for full application keybindings settings pages with grouped commands, `When` context rules, live conflict checks, and reset/clear/JSON override controls.
- Use `ui/settings` (`components/settings.md`) for general preference pages without shortcut capture, or `ui/shortcut` (`components/shortcut.md`) for standalone shortcut fields.
- Do not mutate `Data.Items` directly inside render or omit stable `Item.ID` values; `Panel` keys rows and per-item recorders by `Item.ID`.
- Do not omit `Options.ScopesOverlap` when host `When` expressions use custom boolean rules beyond default global/exact scope collision.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/keybindings`.
- Primary widget: `keybindings.Panel(c, state, data, o)` configured with `keybindings.State`, `keybindings.Data`, `keybindings.Group`, `keybindings.ScopeOption`, `keybindings.Item`, `keybindings.Options`, `keybindings.AddRequest`, and `keybindings.JSONEntry`.
- Helpers: `keybindings.ModifiedCount`, `keybindings.MatchesQuery`, `keybindings.FindConflicts`, `keybindings.FormatOverridesJSON`, and `Item.IsModified`.
- Forms: `Keybindings-01` (grouped searchable keybindings settings panel with `When` selector, compact flush-right recorder, full-width conflict banner, and add/JSON override modals).

## State, Identity & Host Ownership

- Retain one `keybindings.State` per mounted `Panel` at a stable address on the window model; key the panel with `c.Key(...)` when multiple instances coexist.
- Call `keybindings.State.Close()` on the UI thread when retiring the panel so `State.AddRecorder` and every retained per-row recorder release native mounts and active capture immediately.
- Use `State.Recorder(id)`, `State.CancelAll()`, `State.OpenAddDialog`, `State.OpenJSONDialog`, and `State.SubmitAdd` for imperative host control; removed item IDs are pruned and closed automatically on the next build.
- The host owns `Data.Groups`, `Data.Scopes`, `Data.Items`, persistence, command dispatch, and mutations applied in `Options.OnChordChange`, `Options.OnScopeChange`, `Options.OnAdd`, and `Options.OnResetAll`.

## Key Contracts & Pitfalls

- `Panel` never mutates `Data.Items` in place; handle updates in `Options.OnChordChange`, `Options.OnScopeChange`, `Options.OnAdd`, and `Options.OnResetAll`.
- When `Options.ReplaceOnConflict` is false, `Panel` rejects conflicting reset operations and invokes `Options.OnConflict` instead of `Options.OnChordChange`; scope edits that introduce a new overlap are similarly rejected via `Options.OnConflict`.
- Inside the Add dialog, active shortcut capture or a pending conflict claims `Escape` before dismissing the modal, and saving is blocked until the pending conflict is resolved.
- Provide `Item.SearchTerms` and `Group.SearchTerms` for alias or alternate-locale search matches; set `Options.NarrowWidth` (or constrain width below 560 DIP) for the two-row touch layout with explicit reset and clear buttons.

## Related & Next Hop

- Standalone shortcut keycaps and recorders: [shortcut.md](shortcut.md)
- General settings page structure: [settings.md](settings.md)
- Form layout and keyboard conventions: [patterns-forms.md](../patterns-forms.md)
