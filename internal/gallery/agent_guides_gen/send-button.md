---
packages: ["x/sendbutton"]
---

# Send Button (`x/sendbutton`)

Experimental fixed-footprint AI conversation submit and stop trigger (`sendbutton.Button`) transitioning in place between `sendbutton.Idle`, `sendbutton.Submitting`, and `sendbutton.Streaming` without shifting neighboring toolbar controls.

## Use / Do Not Use

- Use `sendbutton.Button` as the primary submit/stop trigger at the end of chat composers and AI input bars.
- Use `button.Button` ([button.md](button.md)) for general actions or `input.ActionInput` ([input.md](input.md)) for single-line form fields with a static submit action.
- Do not manage send/stop availability by mounting and unmounting separate buttons; keep one mounted `sendbutton.Button` (optionally chained with `.Key(...)` among siblings) so focus and crossfades survive transitions (for example, stopping a stream when the draft is empty).
- Do not infer request acceptance or stream start inside `sendbutton.Button`; drive `Options.Status` (`func() sendbutton.Status`) and `Empty` (`prop.Bool`) from host request state.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/x/sendbutton` (experimental `x/*` package; plus `github.com/mira-lake/mila-ui/ui/prop` for `prop.Bool` / `prop.Text` and `github.com/mira-lake/mila-ui/ui/button` or `ui/theme` for control sizes).
- Pass `sendbutton.Options` to `sendbutton.Button(o)`. Use `sendbutton.Labels` to override `Send`, `Stop`, `Submitting` and `Empty` with `prop.Text`. Set `Labels.SendTooltip` for a separate Idle tooltip. Nil or empty follows the button name.
- Status & shape enums: `sendbutton.Status` (`sendbutton.Idle`, `sendbutton.Submitting`, `sendbutton.Streaming`), `sendbutton.Shape` (`sendbutton.Round`, `sendbutton.Square`), and `theme.ControlSize` (`button.Mini`, `button.Compact`, `button.Small`, `button.Medium`, `button.Large`).
- Forms: `SendButton-01` (Send and Stop Button: send/submitting/stop state transitions, empty-draft accessibility, `sendbutton.Round` vs `sendbutton.Square`, and `Mini`/`Compact`/`Small`/`Medium`/`Large` sizes).

## State, Identity & Host Ownership

- Chain `.Key(...)` on `sendbutton.Button(o)` when needed among siblings or for automation, and keep one mounted control across status changes.
- By default `OnSend` starts a brief arrow animation. If an editor also sends, supply `sendbutton.Options.SendRevision` and advance a shared counter once per dispatch from either source. Only changes after mounting play the animation. The host still controls `Status`.
- `sendbutton.Button` has no widget-owned state struct or `Close()` method; the host owns draft text (`Empty`), request phase (`Status`), `OnSend`, `OnStop`, and request cancellation. For background work, capture `c := ui.Current()` before starting and apply updates on the UI thread with `c.Post`.

## Key Contracts & Pitfalls

- Reactive fields on `sendbutton.Options` (`Status`, `Empty`, and `sendbutton.Labels`'s `prop.Text` readers) read host `*ui.Signal`s in place without remounting; pass live closures (not frozen `prop.Str` copies) for localized custom labels.
- Use `CaptureTarget` to snapshot the destination on press. Return a predicate that checks the original destination again on release.
- `sendbutton.Options.Empty` only makes `sendbutton.Idle` inactive while keeping the button focusable and readable for assistive technology; `sendbutton.Streaming` always offers `OnStop` even when empty.
- Chain native `.Disabled(...)` on the returned `ui.Element` (or an ancestor) for unavailable state, which removes the button from the `Tab` order, unlike `Empty`.
- A nil `OnSend` or `OnStop` leaves that phase inactive without dropping focus. Holding Enter or Space activates once. Only the first successful click of a native multi-click series activates the button. Canceled and inactive presses leave the next click available. A fresh press can immediately resend a retained draft.
- `sendbutton.Options.Size` defaults to `theme.ControlMedium` (`36` DIP) and `Shape` defaults to `sendbutton.Round`; reduced motion inherits from `theme.WithReducedMotion`, `motion.Adopt`, and system preferences to keep the crossfade while removing transforms/blur and showing a static loader glyph.

## Related & Next Hop

- Full composer shell and toolbar pairing: [composer.md](composer.md)
- In-place voice recorder pairing: [recorder.md](recorder.md)
