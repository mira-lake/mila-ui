---
packages: ["ui/button"]
---

# Send Button (`ui/button`)

Fixed-footprint AI conversation submit and stop trigger (`button.SendButton`) transitioning in place between `SendIdle`, `SendSubmitting`, and `SendStreaming` without shifting neighboring toolbar controls.

## Use / Do Not Use

- Use `button.SendButton` as the primary submit/stop trigger at the end of chat composers and AI input bars.
- Use `button.Button` (`components/button.md`) for general actions or `input.ActionInput` (`components/input.md`) for single-line form fields with a static submit action.
- Do not manage send/stop availability by mounting and unmounting separate buttons; keep one mounted `button.SendButton` (optionally chained with `.Key(...)` among siblings) so focus and crossfades survive transitions (for example, stopping a stream when the draft is empty).
- Do not infer request acceptance or stream start inside `SendButton`; drive `SendButtonOptions.Status` / `StatusFunc` and `Empty` / `EmptyFunc` from host request state.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/button`.
- Primary call: `button.SendButton(o)` with `button.SendButtonOptions` and `button.SendButtonLabels`.
- Status & shape enums: `button.SendStatus` (`button.SendIdle`, `button.SendSubmitting`, `button.SendStreaming`), `button.SendShape` (`button.SendRound`, `button.SendSquare`), and shared `button.Size` (`button.Mini`, `button.Compact`, `button.Small`, `button.Medium`, `button.Large`).
- Forms: `SendButton-01` (Send and Stop Button: send/submitting/stop state transitions, empty-draft accessibility, `SendRound` vs `SendSquare`, and `Mini`/`Compact`/`Small`/`Medium`/`Large` sizes).

## State, Identity & Host Ownership

- Chain `.Key(...)` on `button.SendButton(o)` when needed among siblings or for automation, and keep one mounted control across status changes.
- `button.SendButton` has no widget-owned state struct or `Close()` method (`button.UndoButtonState.Close` belongs to [button.md](button.md)); the host owns draft text (`Empty`/`EmptyFunc`), request phase (`Status`/`StatusFunc`), `OnSend`, `OnStop`, and request cancellation. For background work, capture `c := ui.Current()` before starting and apply updates on the UI thread with `c.Post`.

## Key Contracts & Pitfalls

- Reactive `*Func` fields on `SendButtonOptions` (`StatusFunc`, `EmptyFunc`, `DisabledFunc`, `ReduceMotionFunc`, `LabelsFunc`) read host `*ui.Signal`s and override their static counterparts (`Status`, `Empty`, `Disabled`, `ReduceMotion`, `Labels`) in place without remounting.
- `SendButtonOptions.Empty` / `EmptyFunc` only make `button.SendIdle` inactive while keeping the button focusable and readable for assistive technology; `button.SendStreaming` always offers `OnStop` even when empty.
- `SendButtonOptions.Disabled` / `DisabledFunc` apply native unavailable semantics and remove the button from the `Tab` order, unlike `Empty: true`.
- A nil `OnSend` or `OnStop` leaves that specific phase inactive without dropping focus; callbacks fire on initial key-down (`Enter`/`Space`) or complete pointer press within the same available phase.
- `SendButtonOptions.Size` defaults to `button.Medium` (`36` DIP) and `Shape` defaults to `button.SendRound`; `SendButtonOptions.ReduceMotion` / `ReduceMotionFunc` combine with the system preference to keep the crossfade while removing transforms/blur and showing a static loader glyph.

## Related & Next Hop

- Full composer shell and toolbar pairing: [composer.md](composer.md)
- In-place voice recorder pairing: [recorder.md](recorder.md)
