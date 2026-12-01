---
packages: ["ui/settings", "ui/shortcut"]
---

# Keybindings Settings (`ui/settings`, `ui/shortcut`)

Interactive multi-group keyboard shortcut management pattern pairing `ui/shortcut` capture recorders and conflict detection with `ui/settings` layout structure, search filtering, and `When` scope selectors.

## Use / Do Not Use

- Use this composition when building an application keybindings settings page with grouped commands, `When` context rules, live conflict checks, and reset/clear controls.
- Use `ui/settings` alone (`components/settings.md`) for general preference pages without shortcut capture, or `ui/shortcut` alone (`components/shortcut.md`) for single shortcut fields.
- Do not index rows by filtered slice position; filtering out an actively recording row would leak capture state across rows.
- Do not skip `BindingIndex` or `ScopesOverlap` when bindings share keys across mutually exclusive focus scopes such as `editorFocus` and `terminalFocus`.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/settings` and `github.com/mira-lake/mila-ui/ui/shortcut`.
- Shortcut primitives: `shortcut.Recorder`, `shortcut.ConflictBanner`, `shortcut.Keys`, `shortcut.IndexBindings`, `shortcut.Binding`, `shortcut.BindingIndex`, `shortcut.RecorderOptions`, `shortcut.RecorderState`, `shortcut.Chord`, `shortcut.Conflict`.
- Settings layout primitives: `settings.Page`, `settings.PageHeader`, `settings.Section`, `settings.Row`, `settings.Scope`.
- Forms: `Keybindings-01` (grouped searchable keybindings page with `When` context picker, compact flush-right `Recorder`, full-width `ConflictBanner`, and add/JSON override modals).

## State, Identity & Host Ownership

- Key every command row by its stable command ID (`c.Key(id)`), never by loop index after filtering, so removing a row cleanly cancels only its capture.
- Retain one `shortcut.RecorderState` per command binding alongside the host's authoritative `shortcut.Chord`, `Scope` (`When` expression), search query, and `ui.ScrollState`.
- Call `shortcut.RecorderState.Close()` when retiring or deleting a binding row so active key capture and mount registrations are released immediately.
- The host owns persistence, command dispatch, `ScopesOverlap` boolean context evaluation, and JSON override import/export.

## Key Contracts & Pitfalls

- Set `RecorderOptions.Compact`, `RecorderOptions.AutoHideActions`, and `RecorderOptions.HideConflictBanner` to `true` in dense table rows so right-aligned keycap edges stay flush while `shortcut.ConflictBanner` spans the full row below.
- Pass a pre-built `*shortcut.BindingIndex` from `shortcut.IndexBindings(bindings, scopesOverlap)` to avoid O(N^2) conflict scanning across large command lists.
- On narrow viewports (`< 560` DIP), set `RecorderOptions.HideActionButtons: true` and place reset/clear buttons on a secondary touch row so command titles are not squeezed.
- Inside a modal dialog, `shortcut.Recorder` claims `Escape` while actively recording or holding a pending conflict notice so `Escape` cancels capture before dismissing the dialog.

## Related & Next Hop

- General settings page structure: [settings.md](settings.md)
- Form layout and keyboard conventions: [patterns-forms.md](../patterns-forms.md)
