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
- Primary calls: `surface.Dialog(open, o, body, actions, scroll)` and `surface.AlertDialog(open, o, body, actions, scroll)` with `surface.DialogOptions`, plus `surface.Surface(open, o, header, body, footer, scroll)` with `surface.Options`.
- Reactive options: `DialogOptions` uses `prop.Text` for `Title` and `Description`; `Options` uses `prop.Text` for `Label` and `prop.Bool` for `Expanded`. Swap `open` or static options via `ui.DynamicOn`, and disable via the enclosing container.
- Forms: `Dialog-01..06` (basic dialog, icon dialog, form dialog, scrollable dialog, confirmation alert dialog, nested stacked dialog).

## State, Identity & Host Ownership

- Keep `open` (`*ui.Signal[bool]`), the draft and optional `*ui.ScrollState` on the window model. A nil `open` renders nothing. If the form shows a receipt, store the last successful submission separately so editing or dismissing the draft leaves the receipt intact.
- `body` and `actions` build while open and must not retain `ui.Element` values across unmounts.
- No public `Close()` method exists on `ui/surface`; native `ui.DialogBase` handles focus trapping, `Escape` handling, and returning focus to the opener.

## Key Contracts & Pitfalls

- Header close buttons, `Escape`, and backdrop presses set `Set(false)` and then run `OnDismiss` (setting `Set(true)` synchronously inside `OnDismiss` keeps the modal open); programmatic `Set(false)` bypasses `OnDismiss`. None of them validate forms or commit/roll back drafts, so keep validation, pending work, and confirmed side effects in explicit `actions` button handlers.
- `surface.AlertDialog` omits the header close button and ignores backdrop presses (only `Escape` or explicit action buttons close it), making it suited for destructive confirmations.
- Call `.AutoFocus()` on the intended initial control (or the safe cancel button in `AlertDialog`) inside `body`/`actions`; `DialogOptions.Width` defaults to 440 DIP and clamps to the viewport.
- Oversized headers and wrapping action rows scroll independently of `body`; nested dialogs stack cleanly in the top layer when mounted inside the parent `body` with their own `*ui.Signal[bool]` and optional `*ui.ScrollState` (disabling the dialog hides it while preserving `open`).

## Related & Next Hop

- Overlay selection and modality patterns: [patterns-overlays.md](../patterns-overlays.md)
- Edge-docked sheets in the same package: [drawer.md](drawer.md)
