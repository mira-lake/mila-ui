# Voice recorder

`recorder.Recorder` starts as a small microphone and expands into a single-line
capsule with Cancel, a rolling waveform, elapsed time and Finish. `Recorder-01`
demonstrates centered expansion under **Input & Editing → Recorder**. `Recorder-02`
shows a fixed microphone in a toolbar, with automatic, leftward and rightward
reveal settings and left/center/right placement controls. `Recorder-03`
shows the fixed-footprint in-place form (`Expansion: recorder.InPlace`) right
beside `sendbutton.Button`, switching between microphone, live recording
confirmation, and processing feedback without expanding or moving neighbors.
`Outline`, `Soft` and `Quiet` appearances and `SizeDefault` (40 DIP),
`SizeMedium` (36 DIP) and `SizeSmall` (28 DIP) sizes are shared across centered,
sliding and in-place forms.

The sliding example groups its utility controls and Send in normal layout on
one quiet toolbar surface. Its recording area occupies the space between those
groups; the center setting centers the microphone in that available area.
The recording capsule leaves the utility controls and Send visible and stationary.
Copied usage includes the same toolbar grouping and recording-area boundary.

```go
import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/recorder"
	"github.com/mira-lake/mila-ui/x/sendbutton"
)
```

Keep the phase, elapsed time and amplitude history on the window model.
Import `time` where you initialize elapsed time.
Initialize `phase` with `ui.NewSignal(recorder.Idle)`, `elapsed` with
`ui.NewSignal(time.Duration(0))` and `samples` with
`ui.NewSignalFunc([]float32(nil), nil)`. The three examples share these
signals and host callbacks. Publish fresh sample slices on the UI thread.
For asynchronous results, capture `ui.Current()` before starting work and
use its `Post` method to check the session and update the signals.

```go
recorder.Recorder(recorder.Options{
	Phase:     phase.Get,
	Elapsed:   elapsed.Get,
	Samples:   samples.Get,
	OnStart:   startCapture,
	OnConfirm: finishCapture,
	OnCancel:  cancelCapture,
})
```

## State and ownership

- `Idle` shows the microphone. `OnStart` requests capture; the host changes the
  phase to `Recording` once it is ready. Audio permissions belong to the host.
- `Recording` shows history ordered oldest to newest. Supply normalized
  amplitudes in `[0,1]`; only the newest 56 samples are retained for painting.
  Nonfinite amplitudes become silence and out-of-range values are clamped.
  Silence stays visible as a fine dotted line. New samples enter at the right;
  narrow strips show less old history without moving or wrapping the actions.
- `OnConfirm` requests stopping capture. The host can return straight to `Idle`
  or show `Processing` while it prepares the result. `Processing` replaces the
  waveform with a quiet text shimmer and a waiting ring at the fixed action
  center. Finish is disabled; Cancel remains usable. The ring conveys waiting,
  without inventing numerical progress or completing the caller's operation.
- `OnCancel` and focused Escape request cancellation. The host releases its
  capture and updates the original model; this component owns no draft or
  transcript and never inserts, appends, clears or saves text.

Callbacks run once per native activation, after construction. They never run
from drawing, timers, appearance changes or unmounting. Nil callbacks disable
their own actions. The host decides what disabling, hiding, navigation or window
closure means for its audio session and rejects obsolete asynchronous results.
The web gallery defaults to **Use microphone** in the detail and module examples.
Click the microphone and grant the browser's permission to drive the waveform
with your own voice. Web Audio reads a short PCM window every 70ms, converts its
RMS level to a normalized visual amplitude, and discards the window. Audio is
neither saved, uploaded, played back nor transcribed. Finish and Cancel release
the microphone immediately, without a simulated processing step.

Permission waiting is cancellable; permission denial, a missing/busy device and
unsupported browsers have localized feedback. A late grant after cancellation
stops its tracks instead of reopening the strip. Leaving the example, hiding
the browser tab or closing the gallery releases capture. Turn off **Use
microphone** to retain the synthetic signal and simulated processing receipt;
catalog cards always use the synthetic signal and never request permission.

Capture is an application adapter in `internal/gallery/microphone_js.go`, using
the browser's `getUserMedia` and Web Audio from Go/Wasm. The public recorder
receives capture data through `Samples`, `Elapsed` and `Phase`. The desktop
gallery simulates recording. Native capture requires a host adapter.

See [browser microphone access](https://developer.mozilla.org/en-US/docs/Web/API/MediaDevices/getUserMedia)
and [time-domain samples](https://developer.mozilla.org/en-US/docs/Web/API/AnalyserNode/getFloatTimeDomainData)
for the host APIs.

## Appearance, motion and input

### In-place fixed slot beside Send

Set `Expansion: recorder.InPlace` when the microphone lives directly inside a
compact toolbar (such as `composer.Composer`) and must never expand, slide over
siblings, or change its center or pointer target across phases. The control
stays a single fixed square (`40×40` for `SizeDefault`, `36×36` for
`SizeMedium`, `28×28` for `SizeSmall`):

- `Idle` renders the microphone in the chosen `Appearance` (`Quiet` keeps a
  transparent resting face matching adjacent quiet icon buttons).
- `Recording` switches in place to a calm `Accent.Blue`-tinted live listening
  button with four animated vertical equalizer bars (reactive to `Samples` when
  supplied and settling to a quiet baseline on silence, or smoothly animated on
  their own when `Samples` is `nil` or empty) and a subtle inner
  acoustic breath ring painted strictly within the button circle (static
  four-bar waveform under `ReduceMotion`, paused when hidden or inactive). Its
  visual weight stays calm and subordinate to an adjacent solid primary
  `sendbutton.Button`. Clicking confirms and finishes capture; elapsed `m:ss`
  time is surfaced in the button's accessible value and tooltip alongside the
  `Esc` cancel hint.
- `Processing` calms to a neutral framed waiting ring (`Accent.Blue.Mark` arc
  over `Progress.Track`), distinct from an empty disabled `SendButton`. Native
  accessibility marks the button disabled and busy while keeping keyboard focus
  in place so `Escape` can still call `OnCancel`. Because `InPlace` renders no
  clickable cancel button during `Processing`, provide a separate host cancel
  control when touch or pointer-only cancellation is needed.
- Pointer presses that cross a host-initiated phase change are rejected on
  release, and tooltips wait for pointer re-entry after an in-place phase
  change under a stationary cursor.

```go
ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
	recorder.Recorder(recorder.Options{
		Expansion:  recorder.InPlace,
		Size:       recorder.SizeSmall,
		Appearance: recorder.Quiet,
		Phase:      phase.Get,
		Elapsed:    elapsed.Get,
		OnStart:    startCapture,
		OnConfirm:  finishCapture,
		OnCancel:   cancelCapture,
	})
	sendbutton.Button(sendbutton.Options{
		Status: func() sendbutton.Status { return sendbutton.Idle },
		Size:   button.Small,
		Shape:  sendbutton.Round,
		OnSend: sendMessage,
	})
})
```

### Anchored slide in a toolbar

Set `Expansion: recorder.SlideAuto` to keep a fixed square layout slot matching
`Size` (`40×40` DIPs for `SizeDefault`, `36×36` for `SizeMedium`, `28×28` for
`SizeSmall`) wherever its parent places the microphone. The capsule prefers
leftward expansion if it fits; otherwise it selects the side with more space.
Finish shares the microphone's original center. Neighboring controls do not
resize or move. While active or retracting, the sliding capsule elevates to
`ZIndex(2)` so it cleanly overlays focused sibling controls (`ZIndex(1)`).
`SlideLeft` and `SlideRight` explicitly prefer a direction. If only the opposite
side fits both actions, they reverse to keep Cancel and Finish reachable.
Mounting in `Idle` renders the microphone immediately on the first frame without
hiding while slide bounds settle.

`SlideBounds` specifies the allowed horizontal area in window DIPs. Supply the
recording area's committed bounds, excluding persistent actions such as Send.
Omitting it uses the window; the component cannot infer which siblings should
remain visible or an ancestor's intended clipping region. Changes to window
width, `SlideBounds` or `Size` trigger a single remeasure without continuous
polling. Keep the microphone inside this area and permit its descendants to
paint into it. No global popup is opened. With a narrow area, the capsule
shortens to fit: below the hide-time threshold (`160` DIPs for `SizeDefault`,
`144` for `SizeMedium`, `128` for `SizeSmall`) it omits visual time/status text
to preserve room for the waveform; below `104`/`96`/`80` DIPs it shows only the
two actions. The group retains elapsed value and processing busy state for
native accessibility. Provide at least twice the slot width (`80`/`72`/`56` DIPs)
on one side, including the microphone, for both actions.

The automatic direction stays stable during recording, processing and exit;
resizing can switch it only if the selected side no longer fits the two actions.
Closing retains a bounded visual snapshot while its old actions become inert.
The returning microphone can reverse an unfinished close. A subsequent recording
can choose another side after the previous slide has finished.

The row has no committed bounds at mount. The example checks them when
the row paints and posts at most one pending update. The callback reads
the latest bounds after layout and ignores an unmounted row.

```go
window := ui.Current()
bounds := ui.NewSignal(ui.Rect{})
stage := ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Height(96),
	s.Justify(s.Center), s.Align(s.Center))
pending := false
stage.Draw(func(*ui.Painter, ui.Rect) {
	if pending || stage.Bounds() == bounds.Peek() {
		return
	}
	pending = true
	window.Post(func() {
		pending = false
		if stage.Valid() {
			bounds.Set(stage.Bounds())
		}
	})
})
stage.Children(func() {
	recorder.Recorder(recorder.Options{
		Expansion:   recorder.SlideAuto,
		SlideBounds: bounds.Get,
		Phase:       phase.Get,
		Elapsed:     elapsed.Get,
		Samples:     samples.Get,
		OnStart:     startCapture,
		OnConfirm:   finishCapture,
		OnCancel:    cancelCapture,
	})
})
```

`Size` defaults to `SizeDefault` (`40` DIPs high). `SizeMedium` (`36` DIPs) and
`SizeSmall` (`28` DIPs) align with `button.Medium`/`button.Small` and
`sendbutton.Button`, scaling the inner strip, cancel action, icons, processing
ring and waveform proportionally. `Width` defaults to 320 DIPs, clamps to each
size's minimum (`160`/`144`/`128` DIPs), and, for `Centered`, shrinks within
its parent. The centered form owns its animated width; align it through the
parent rather than setting another width on the returned element. Sliding forms
retain their fixed square slot and cap width to their available side. Centered
expansion requires at least the size's minimum target width of parent space.

`Appearance` selects the capsule chrome without changing state or sampling:
`Outline` uses a quiet border and the theme surface; `Soft` uses a softly filled
surface without a border; `Quiet` renders at rest as a bare quiet icon button
matching `button.IconButton` (`Variant: button.Quiet`) hover/press feedback and
smoothly reveals the lifted bordered capsule and soft elevation shadow as the
strip expands, avoiding visual competition with an adjacent round `SendButton`.
The slightly lifted neutral surface and inverse monochrome Finish separate the
primary action from quiet Cancel. Silence uses low-contrast round points;
amplitude adds height and ink, with a short fade on the oldest visible samples.
Native actions retain hover, press, keyboard focus and disabled feedback.

Opening and closing use a short, non-bouncing native spring. Appended history
columns keep their captured height and travel left at the observed sample cadence;
batched arrivals adjust that cadence gradually rather than accelerating the whole
trace to finish a fixed-duration tween. A following update continues from
their current position. Silence remains a stationary dotted rail. Replacement
snapshots retain a 90ms amplitude transition. These transitions repaint without
rebuilding the view on every animation frame and stop requesting frames once
settled. The microphone and finish glyphs hand over in separate portions of the
spring instead of superimposing at equal opacity. Processing shimmer travels
over the actual text width, starting when the caller enters that phase. The
processing shimmer, waiting ring and waveform animation all pause automatically
when the window is hidden or inactive, or when the element is clipped offscreen.
Reduced motion (`theme.WithReducedMotion`, `motion.Adopt`, or the system
preference) removes expansion, sample smoothing and shimmer, and leaves a static
waiting ring distinct from the completion check. Labels, time and actions remain
available. Supply samples and elapsed time on the UI thread and schedule their
updates in the host.

Tab navigates native actions, Enter/Space activate them, and Escape cancels
while focus is inside the open strip. Trigger focus moves to Cancel on opening
(or Finish when Cancel is unavailable) and returns to the microphone on closing. An externally opened strip does not
steal focus. Localized defaults can be overridden with `StartLabel`,
`CancelLabel`, `ConfirmLabel` and `BusyLabel` (`prop.Text`), or `.Label(...)`
on the returned element.
When the caller changes phase under a stationary pointer, the anchor's new
tooltip waits until the pointer leaves and returns. Its accessible name and
description remain available throughout the handover.

Native tests cover keyboard operation, focus, controlled state, bounded sample
input, disabled actions, motion settling and narrow layout. Native semantics do
not establish browser screen-reader support; see the
[Web accessibility limitation](../architecture/publish-web.md#web-accessibility-support).

[Implementation](../../ui/recorder)
