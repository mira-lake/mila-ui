---
packages: ["ui/recorder"]
---

# Voice Recorder (`ui/recorder`)

Controlled voice capture trigger and waveform capsule supporting centered expansion, directional toolbar sliding, and fixed-footprint in-place recording beside send buttons.

## Use / Do Not Use

- Use `recorder.Recorder` for microphone capture triggers and live amplitude visualization across `recorder.Idle`, `recorder.Recording`, and `recorder.Processing` phases.
- Use `recorder.Options{Expansion: recorder.InPlace}` inside compact composer toolbars (beside `sendbutton.Button`) where the button must stay a fixed square without shifting neighbors.
- Use `recorder.SlideLeft`, `recorder.SlideRight`, or `recorder.SlideAuto` for toolbars with unclipped horizontal space (`Options.SlideBounds`), or `recorder.Centered` for standalone centered strips.
- Do not expect `ui/recorder` to access microphone hardware, run speech-to-text, or own `Phase`, `Elapsed`, or `Samples`; audio capture and transcription belong to the host.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/recorder`.
- Primary call: `recorder.Recorder(o)` configured with `recorder.Options` (`Appearance`, `Size`, `Expansion`, `Width`; reactive getters `Phase func() recorder.Phase`, `Elapsed func() time.Duration`, `Samples func() []float32`, `SlideBounds func() ui.Rect`; `StartLabel`, `CancelLabel`, `ConfirmLabel`, `BusyLabel` `prop.Text`; and `OnStart`, `OnConfirm`, `OnCancel`). Disable via native `.Disabled(...)` on the returned element, and configure reduced motion via `theme.WithReducedMotion` or `motion.Adopt`.
- Enums: `recorder.Phase` (`recorder.Idle`, `recorder.Recording`, `recorder.Processing`), `recorder.Expansion` (`recorder.Centered`, `recorder.SlideLeft`, `recorder.SlideRight`, `recorder.SlideAuto`, `recorder.InPlace`), `recorder.Appearance` (`recorder.Outline`, `recorder.Soft`, `recorder.Quiet`), `recorder.Size` (`recorder.SizeDefault`, `recorder.SizeMedium`, `recorder.SizeSmall`).
- Forms: `Recorder-01..Recorder-03` (centered expansion, sliding toolbar recorder with bounds/alignment options, fixed-footprint `InPlace` recorder beside `sendbutton.Button`).

## State, Identity & Host Ownership

- Use a stable `.Key(...)` on the returned element when switching or listing sibling `recorder.Recorder` instances.
- No retained widget state struct or public `Close()` method exists on `ui/recorder`; host retains `Phase`, `Elapsed`, and `[]float32` `Samples` signals, publishes async updates on the UI thread (capturing `ui.Current()` and calling `Post`), and cancels/releases audio streams on `OnCancel`, `OnConfirm`, disable, or unmount.

## Key Contracts & Pitfalls

- `Options.Samples` expects normalized `[0, 1]` amplitudes ordered oldest to newest (retaining the newest 56 samples; non-finite values render as silence).
- `Options.OnStart`, `Options.OnConfirm`, and `Options.OnCancel` run once per user action and never from rendering or timers; nil callbacks disable their corresponding actions.
- In `recorder.Processing`, Finish is disabled while expanded forms keep Cancel (`Escape` or button click) active so stuck permissions or transcription waits stay cancellable. In `recorder.InPlace`, the button is disabled and busy during `Processing` while retaining focus for `Escape`; provide a separate host cancel control if touch or pointer-only cancellation is needed.
- In `recorder.InPlace` mode, pointer presses crossing a host-initiated phase change are rejected on release, and `SizeDefault`/`SizeMedium`/`SizeSmall` align (`40`/`36`/`28` DIP) with `sendbutton.Button`.

## Related & Next Hop

- Composer toolbar integration: [composer.md](composer.md)
- Send/stop button pairing: [send-button.md](send-button.md)
