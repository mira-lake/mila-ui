---
packages: ["ui/keybindings"]
---

# Keybindings Settings (`ui/keybindings`)

Reusable caller-owned keyboard shortcut settings panel with live search, grouped command rows, inline `When` scope selectors, capture-scoped shortcut recording, conflict banners, custom binding creation, and JSON override export.

## Use / Do Not Use

- Use `keybindings.Panel` for full application keybindings settings pages with grouped commands, `When` context rules, live conflict checks, and reset/clear/JSON override controls.
- Use `ui/settings` ([settings.md](settings.md)) for general preference pages without shortcut capture, or `ui/shortcut` ([shortcut.md](shortcut.md)) for standalone shortcut fields.
- Do not mutate `Data.Items` directly inside reactive scopes or omit unique non-empty `Item.ID` values; `Panel` keys rows and per-item recorders by `Item.ID`, and rows with empty or duplicate IDs are read-only.
- Do not omit `Options.ScopesOverlap` when host `When` expressions use custom boolean rules beyond default global/exact scope collision.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/keybindings` (and `github.com/mira-lake/mila-ui/ui/prop` for static `prop.Str` headings).
- Primary widget: `keybindings.Panel(state, data, o)` (`*State`, `V DataSource` accepting `Data`, `func() Data`, `*ui.Signal[Data]`, or `*ui.Memo[Data]`, and `Options`), configured with `keybindings.State` (`keybindings.NewState`), `keybindings.Data`, `keybindings.Group`, `keybindings.ScopeOption`, `keybindings.Item`, `keybindings.Options`, `keybindings.AddRequest`, and `keybindings.JSONEntry`. `Options.Heading` accepts `prop.Text` (`func() string`); structural fields (`Platform`, `MaxListHeight`, `NarrowWidth`, `ReplaceOnConflict`, `HideAddButton`, `HideJSONButton`) are static at mount (wrap in `ui.DynamicOn` to swap). Disable via native `Element.Disabled` on the returned `ui.Element` or an ancestor, and control reduced motion via `theme.WithReducedMotion` or `motion.Adopt`.
- Helpers: `keybindings.ModifiedCount`, `keybindings.MatchesQuery`, `keybindings.FindConflicts`, `keybindings.FormatOverridesJSON`, and `Item.IsModified`.
- Forms: `Keybindings-01` (grouped searchable keybindings settings panel with `When` selector, compact flush-right recorder, full-width conflict banner, and add/JSON override modals).

## State, Identity & Host Ownership

- Retain one `keybindings.State` per mounted `Panel` at a stable address on the window model (its zero value is ready; `keybindings.NewState()` initializes its signals eagerly; passing `nil` uses panel-local state). Use a stable `.Key(...)` on the returned element when multiple instances coexist, and wrap in `ui.DynamicOn` when swapping panel state owners.
- No public `Close()` method exists on `ui/keybindings`. Call `keybindings.State.Reset()` on the UI thread when clearing or unmounting the panel (or register `ui.OnCleanup(state.Reset)` when the view owns `state`) so `State.AddRecorder` and every retained per-row recorder detach active capture and clear caches while keeping the state reusable.
- Use `State.Recorder(id)`, `State.CancelAll()`, `State.OpenAddDialog`, `State.OpenJSONDialog`, `State.SubmitAdd`, and the `Query` / `Add*` / `JSONOpen` / `*Scroll` accessors for imperative or reactive host control; removed item IDs are pruned and closed automatically on updates. `State.OpenAddDialog` with an empty default scope falls back to the first `Data.Scopes` entry. Explicitly setting `""` via `State.SetAddScope` or `State.AddScopeSignal().Set("")` selects global scope.
- The host owns `Data.Groups`, `Data.Scopes`, `Data.Items`, persistence, command dispatch, and snapshot updates applied in `Options.OnChordChange`, `Options.OnScopeChange`, `Options.OnAdd`, and `Options.OnResetAll`.

## Key Contracts & Pitfalls

- `Panel` never mutates `Data.Items` in place; handle updates in `Options.OnChordChange`, `Options.OnScopeChange`, `Options.OnAdd`, and `Options.OnResetAll`. The panel displays chord and scope edits until the next snapshot. Republish the current data even on rejection to restore the previous values.
- A direct scope edit that creates an overlap is rejected via `Options.OnConflict`. A row reset checks the default chord in the target scope and asks for confirmation on conflict. **Keep current** leaves bindings unchanged. **Share** (default) keeps overlapping bindings. For **Transfer** (`Options.ReplaceOnConflict`), clear overlapping bindings in `OnChordChange` using the target scope from the callback, never in `OnScopeChange`.
- A row reset calls `Options.OnScopeChange` for a changed scope first, then rechecks conflicts against the latest data. New conflicts require confirmation. The panel calls `Options.OnChordChange` if the chord changes or a confirmed conflict still applies. Without `OnScopeChange`, the reset uses the current scope. Without `OnChordChange`, row resets are unavailable. When a focused Clear or Reset button disappears, focus returns to the idle recorder unless the host moved it. Holding Enter or Space through that transition does not start recording.
- `State.SubmitAdd` returns true when `Options.OnAdd` accepts the binding. If the callback edits or replaces the draft, the dialog stays open and the new draft receives no error from the previous submission. Calling `SubmitAdd` inside `OnAdd` does not invoke the callback again.
- Inside the Add dialog, active shortcut capture or a pending conflict claims `Escape` before dismissing the modal, and saving is blocked until the pending conflict is resolved.
- Provide `Item.SearchTerms` and `Group.SearchTerms` for alias or alternate-locale search matches; set `Options.NarrowWidth` (or constrain width below 560 DIP) for the two-row touch layout with explicit reset and clear buttons. Resizing across the breakpoint keeps an active recorder mounted.

## Related & Next Hop

- Standalone shortcut keycaps and recorders: [shortcut.md](shortcut.md)
- General settings page structure: [settings.md](settings.md)
- Form layout and keyboard conventions: [patterns-forms.md](../patterns-forms.md)
