---
packages: ["ui/button"]
---

# Send Button (`ui/button`)

Fixed-footprint AI conversation submit and stop trigger (`button.SendButton`) transitioning in place between `SendIdle`, `SendSubmitting`, and `SendStreaming` without shifting neighboring toolbar controls.

## Use / Do Not Use

- Use `button.SendButton` as the primary submit/stop trigger at the end of chat composers and AI input bars.
- Use `button.Button` (`components/button.md`) for general actions or `input.ActionInput` (`components/input.md`) for single-line form fields with a static submit action.
- Do not manage send/stop availability by mounting and unmounting separate buttons; keep one keyed `button.SendButton` so focus survives transitions (for example, stopping a stream when the draft is empty).
- Do not infer request acceptance or stream start inside `SendButton`; set `SendButtonOptions.Status` from host request state.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/button`.
- Primary call: `button.SendButton(c, o)` with `button.SendButtonOptions` and `button.SendButtonLabels`.
- Status & shape enums: `button.SendStatus` (`button.SendIdle`, `button.SendSubmitting`, `button.SendStreaming`), `button.SendShape` (`button.SendRound`, `button.SendSquare`), and shared `button.Size` (`button.Small`, `button.Medium`, `button.Large`).
- Forms: `SendButton-01` (send/submitting/stop state transitions, empty-draft accessibility, `SendRound` vs `SendSquare`, and `Small`/`Medium`/`Large` sizes).

## State, Identity & Host Ownership

- Key `button.SendButton` with `c.Key(...)` among siblings.
- `button.SendButton` has no widget-owned state struct or `Close()` method (`button.UndoButtonState.Close` belongs to `components/button.md`); the host owns draft text (`Empty`), `SendButtonOptions.Status`, `OnSend`, `OnStop`, and request cancellation.

## Key Contracts & Pitfalls

- `SendButtonOptions.Empty` only makes `button.SendIdle` inactive while keeping the button focusable and readable for assistive technology; `button.SendStreaming` always offers `OnStop` even when `Empty: true`.
- `SendButtonOptions.Disabled` applies native unavailable semantics and removes the button from the `Tab` order, unlike `Empty: true`.
- A nil `OnSend` or `OnStop` leaves that specific phase inactive without dropping focus; callbacks fire on initial key-down (`Enter`/`Space`) or complete pointer press within the same available phase.
- `SendButtonOptions.Size` defaults to `button.Medium` (`36` DIP) and `Shape` defaults to `button.SendRound`; `SendButtonOptions.ReduceMotion` replaces submitting arc/glow motion with a static loader glyph.

## Related & Next Hop

- Full composer shell and toolbar pairing: [composer.md](composer.md)
- In-place voice recorder pairing: [recorder.md](recorder.md)
