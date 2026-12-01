---
packages: ["ui/surface"]
---

# Dialog (`ui/surface`)

Centered modal dialogs (`Dialog`), confirmation alert dialogs (`AlertDialog`), and foundational modal surfaces (`Surface`) with scrolling bodies, stationary wrapping actions, focus trapping, and top-layer dismissal.

## Use / Do Not Use

- Use `surface.Dialog` for short focused forms, multi-field tasks, or scrollable detail modals with explicit primary/cancel buttons.
- Use `surface.AlertDialog` for destructive or irreversible confirmations where accidental backdrop clicks must not dismiss the modal (pair with `.AutoFocus()` on the cancel button).
- Do not use for edge-docked multi-section inspectors or anchored quick edits; use `surface.Drawer` ([drawer.md](drawer.md)), `surface.PopoverWith`, or `floatingpanel.Panel` ([floating-panel.md](floating-panel.md)).
- Do not mutate or commit application state inside `Dialog` close/dismiss alone; execute real mutations only inside explicit button action callbacks.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/surface`.
- Primary calls: `surface.Dialog(c, open, o, body, actions, scroll)` and `surface.AlertDialog(c, open, o, body, actions, scroll)` with `surface.DialogOptions`, plus `surface.Surface(c, open, o, header, body, footer, scroll)` with `surface.Options`.
- Forms: `Dialog-01..06` (basic dialog, icon dialog, form dialog, scrollable dialog, confirmation alert dialog, nested stacked dialog).

## State, Identity & Host Ownership

- Key every `surface.Dialog`, `surface.AlertDialog`, and `surface.Surface` with `c.Key(...)` before calling.
- Caller retains `open` (`*bool`), form drafts, and optional `*ui.ScrollState` on the window model; `body` and `actions` build synchronously while open and must not retain returned `ui.Element` values.
- No public `Close()` method exists on `ui/surface`; native `DialogBase` handles focus trapping, `Escape` handling, and returning focus to the opener.

## Key Contracts & Pitfalls

- Header close buttons, `Escape`, and backdrop presses only set `*open = false`; they never validate forms or commit/roll back drafts. Always put validation, pending work, and confirmed side effects in explicit `actions` button handlers.
- `surface.AlertDialog` omits the header close button and ignores backdrop presses (only `Escape` or explicit action buttons close it), making it mandatory for destructive deletes.
- Call `.AutoFocus()` on the intended initial control (or the safe cancel button in `AlertDialog`) inside `body`/`actions`; `DialogOptions.Width` defaults to 440 DIP and clamps to the viewport.
- Oversized headers and wrapping action rows scroll independently of `body`, and nested dialogs stack cleanly in the top layer when each has its own `c.Key(...)` and `*bool`.

## Related & Next Hop

- Overlay selection and modality patterns: [patterns-overlays.md](../patterns-overlays.md)
- Edge-docked sheets in the same package: [drawer.md](drawer.md)
