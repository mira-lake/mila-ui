# Horizontal sliders

Use `Slider` for a quantity, `RangeSlider` for an ordered pair and `Input`
when a quantity also needs direct numeric entry. The host retains the values,
labels and application effects, including saving values, filtering remote
data and running tasks.

Each example creates its signals once in a MyGo view. Pass existing host
signals if the values must survive unmounting. The host supplies
`previewVolume` and `saveVolume` as `func(float64)`, `updateLocalFilter`
as `func(float64, float64)` and `reportEffort` as `func(string)`.
The examples use these imports.

```go
import (
	"fmt"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/slider"
)
```

```go
volume := ui.NewSignal(60.0)
slider.Slider(volume, 0, 100, slider.Options{
	Label: prop.Str("Volume"), StartIcon: icons.Volume1(), EndIcon: icons.Volume2(),
	OnChange: func() { previewVolume(volume.Peek()) },
})
```

`Slider` uses a focusable MyGo element with `ui.RoleSlider` and handles pointer
capture and keyboard navigation. `RangeSlider` composes two focusable
`ui.RoleSlider` thumbs inside a `ui.RoleGroup`. Mila
paints a monochrome precision rail with a hollow circular ring thumb and an
active inverse value bubble drawn in a window overlay layer so parent clips do
not crop the readout. At rest the bubble stays hidden; pressing, dragging, or
keyboard focusing/stepping springs the inverse capsule above the active thumb
with tabular numerals (`tnum`), tilting gently against fast horizontal drag
velocity (capped at `±14°`) and settling upright on stop. Reduced motion
(`theme.WithReducedMotion`, `motion.Adopt`, or the system preference)
disables spring overshoot and tilt while keeping immediate
upright readouts and zero idle frames; an inactive or hidden window suppresses
the bubble immediately with zero idle frames. Supply an accessible `Label`;
decorative icons do not replace it. A persistent caption/current-value display
belongs to the consuming setting's layout.

## Continuous, stepped and labelled scales

Step zero allows continuous pointer values. Arrows move by a hundredth of the
range; Page Up/Down move by a tenth. Home/End reach the endpoints. A positive
`Step` snaps pointer values and arrow keys to evenly spaced stops. Bounds must
be finite and increasing; Step must be finite, nonnegative and divide the full
range into equal intervals. Marks must be finite and within the scale.
An invalid scale or mark causes a panic. Initialize the host signals with
finite values in range.

```go
quality := ui.NewSignal(50.0)
slider.Slider(quality, 0, 100, slider.Options{
	Label: prop.Str("Quality"), Step: 10,
	FormatBubble: func(v float64) string { return fmt.Sprintf("%.0f%%", v) },
	Marks: []slider.SliderMark{
		{Value: 0, Label: "0"},
		{Value: 50, Label: "50"},
		{Value: 100, Label: "100"},
	},
})
```

`FormatBubble` customizes the floating bubble text; when omitted, values format
automatically from `Step` and range precision. Set `HideBubble: true` to keep
only the precision track and ring thumb, or wrap with `theme.WithReducedMotion`
to disable spring bounce and drag tilt independently of the system preference.

`Marks` label positions without changing allowed values. Keep labels short and
sparse: each gets a 48 DIP reading slot, endpoints align inward and the outer
layout follows the 10 DIP thumb inset. The host chooses labels that fit its
narrowest layout. Step ticks are hidden when there would be more than 61;
stepping still works. This is an evenly spaced numeric scale, not a list of
arbitrary categorical stops. Right-to-left uses native mirrored positioning.

`Slider` returns the focusable `ui.Element`. Its `OnChange` callback runs
after a user edit writes the signal. Host writes update the display quietly.
Wrap `Slider` in `ui.DynamicOn` if the numeric bounds, step, or bound signal
owner changes across mounts. Chain `.Disabled(...)` on the returned element to
block pointer and key edits and suppress the floating bubble. Locale and appearance changes
preserve the binding.

## Ordered range

```go
low, high := ui.NewSignal(20.0), ui.NewSignal(80.0)
slider.RangeSlider(low, high, 0, 100, slider.Options{
	Label: prop.Str("Budget"), Step: 5,
	OnChange: func() { updateLocalFilter(low.Peek(), high.Peek()) },
})
```

Clicking the track moves the nearest thumb. Each thumb has its own Tab stop;
arrows, Page Up/Down, Home and End adjust the focused endpoint. The thumbs
cannot cross. Only the active endpoint shows a floating value bubble so close
or equal bounds never produce overlapping readouts. The group exposes two
slider nodes named with its Label plus `minimum` and `maximum`. The returned
element is the group and receives `OnChange` for either endpoint.
`RangeSlider` clamps and orders the endpoints within the supplied bounds.
Wrap in `ui.DynamicOn` to switch endpoint signal owners cleanly.

When both thumbs overlap at the same value, dragging waits for the first
effective movement to select the minimum when the value decreases or the
maximum when it increases, including in RTL, and keeps the selected thumb
active until release.

## Slider with numeric input

```go
volume := ui.NewSignal(60.0)
slider.Input(volume, 0, 100, slider.SliderInputOptions{
	Options:    slider.Options{Label: prop.Str("Volume"), Step: 1},
	InputLabel: prop.Str("Exact volume"),
})
```

The composition pairs the slider with a native text editor, 80 DIP wide by
default (override with `SliderInputOptions.InputWidth`; non-positive values
default to `80`). Give the editor its own accessible name (`InputLabel`). Typing edits a
local draft. Enter or moving focus away from the editor applies and formats
a finite, in-range draft. With Step, the value must also land on a stop.
Empty, incomplete, out-of-range, off-step or nonfinite drafts remain editable
with an associated localized error and preserve the pre-edit value. Editing
again clears the error until the next validation.

Slider pointer and value keys apply immediately, replacing the draft and its
error even when the slider stays at the same value. A new external value
also replaces the draft. Appearance changes and temporary
loss of window focus preserve the draft. Hiding or disabling a retained
editor preserves the draft and native undo history without committing it.

`OnChange` reports an adopted value once, regardless of which control changed it.
The composition returns its layout, so use the option callback for value changes.
Chain `.Disabled(...)` on the returned element to block both editing targets. Each mounted instance owns one local draft;
application values remain caller-owned. Numeric syntax uses Go's finite float64
parser with a period decimal separator. Use `numberinput.DecimalInput` for exact decimal
money/protocol strings; this control does not imply localized decimal editing.

The six gallery routes are `slider`, `slider-icons`, `slider-step`, `slider-marks`,
`slider-range` and `slider-input` (numeric aliases 139–144). Each has independent
state, below-preview disabled, hide-bubble and reduced-motion settings, and
configuration-matched usage. Vertical sliders and arbitrary stops are outside
the range control’s API.

Native Tester metadata is not a browser accessibility bridge. The pinned SDK's
Web accessibility limitation remains documented in [publishing](../architecture/publish-web.md#web-accessibility-support).

## Elastic segmented slider

`ElasticSlider` draws 48 fuller pill-ended ticks by default (capped to 4.2 DIP
width with a balanced 40% pitch ratio) inside a 48 DIP hit region.
Set `Segments` to any positive integer to customize the tick density
(clamped to `12..64`; zero uses the default 48 or `Slim` 56 density).
A taller 40 DIP continuous value indicator divides bright filled ticks (22 DIP
baseline) from quiet unfilled ticks (16 DIP baseline in theme-calibrated ≥3:1
neutral ink) along the reading direction, with a subtle resting shoulder around
the active value.

Dragging across ticks gives the trailing ticks behind the value indicator (up
to the nearest 14 segments) a tapered, restrained lift capped strictly below
the tall value indicator so they shrink back one tick at a time; pulling back
also eases newly unfilled ticks' height and luminance down smoothly.
Distant track clicks focus a compact ripple around the landing position.
Keyboard steps trigger a local ripple around the indicator. Native hover
adds a restrained specular wave (29 DIP crest, 190ms follow with subtle bounce,
260ms critically damped fade in place) that illuminates unfilled ticks neutrally
without leaking custom accent colors past the marker, and gently breathes the
value indicator; a captured primary press lifts the active bars slightly
further. Pulling outside an endpoint stretches the track and value indicator by
at most 12 DIP while anchoring the opposite edge before a 420ms elastic spring
returns them. The layout and actual numeric bounds never stretch. The keyboard
focus ring surrounds the track as it stretches and returns. Allow room beside
it for up to 12 DIP of stretch plus the theme's focus outline. No thumb or
extra Tab stop is introduced.

```go
volume := ui.NewSignal(60.0)
slider.ElasticSlider(volume, 0, 100, slider.ElasticSliderOptions{
	Label: prop.Str("Volume"), Step: 1,
	OnChange: func() { previewVolume(volume.Peek()) },
	OnCommit: func() { saveVolume(volume.Peek()) },
	OnCancel: func() { previewVolume(volume.Peek()) },
})
```

`OnChange` fires on every live value step, including pointer drag previews.
With `OnCommit`, a primary click or drag commits once on release if the value
changed from its starting point. Keyboard and accessibility changes commit
immediately. Canceling, disabling, hiding, unmounting or rebinding the control
discards an unfinished preview. `OnCancel` runs when the slider restores the
starting value, so the host can restore its preview too. A newer host write
takes precedence. Settings rows can pair `ElasticSlider` with
`settings.SliderEdit` to keep live preview readouts separate from committed
modified/reset state until release.

`Color` defaults to the theme foreground. Use `s.Palette.Accent` from
`s "github.com/egoist/mygo/style"` for ticks that follow the theme accent.
Adjacent grid ticks preserve uniform stroke width and dissolve
symmetrically inside the marker's clearance zone; hover waves fade in place
when the pointer leaves, narrow widths reduce drawn tick density automatically
to preserve clear inter-tick gaps without changing native input bounds,
external host value assignments synchronize quietly without spawning a drag
wake, and disabled states keep a monotonic luminance ramp from empty ticks
through the active value. Reduced motion (`theme.WithReducedMotion`, `motion.Adopt`,
or system reduced motion), `.Disabled(...)`, or hidden
and inactive windows immediately snap all per-segment wake, luminance
transitions, hover waves, and endpoint pull to rest with zero idle frames.
The same finite bounds and evenly dividing Step validation apply. Label/value
headers and contextual state icons belong to the consumer. Values and callbacks
are never delayed by animation. Pointer clicks and dragging use native absolute
positioning. Arrows, Page Up, Page Down, Home and End follow the scale and RTL
mirroring.

`Slider-07` (`slider-elastic`, numeric alias 255) demonstrates local alert
volume, with below-preview accent, 5% stepping, segment count, disabled and
reduced-motion settings.

### Slim ticks

Set `Slim: true` on the same `ElasticSliderOptions` for 56 finer ticks by
default (capped to 3.0 DIP width): 13 DIP empty baseline, 18 DIP filled body, a
36 DIP value indicator, a 25 DIP hover wave, and a 28 DIP capped trailing wake.
Setting `Segments` still overrides the default 56-tick density (clamped to
`12..64`). The 48 DIP hit area, native scale, keys, three-theme quiet contrast
and 420ms endpoint pull spring stay the same.

```go
volume := ui.NewSignal(60.0)
slider.ElasticSlider(volume, 0, 100, slider.ElasticSliderOptions{
	Label: prop.Str("Volume"), Slim: true,
})
```

`Slider-08` (`slider-elastic-slim`, numeric alias 256) is the independently
editable slim example. Standard, slim, and custom segment counts share one
implementation. Wrap in `ui.DynamicOn` if `Slim` or `Segments` changes at runtime.

## Unified reasoning bar height contract

All reasoning bars in `ui/slider` (`BasicReasoningSlider`, `ReasoningSlider`,
and any future model-family or custom `ExecutionPanel` `RenderLevel`) MUST share
the exact same vertical geometry exported from `ui/slider` so switching models
in `ModelSelector-01` never causes a vertical layout jump:

- `slider.ReasoningBarTrackHeight` = **`24 DIP`** (visual bar / track height)
- `slider.ReasoningBarControlHeight` = **`36 DIP`** (interactive slider hit box, matching the 36 DIP desktop slider row and giving protruding thumbs/focus rings breathing room)
- `slider.ReasoningBarGap` = **`6 DIP`** (vertical gap between the hit box and the label/readout row)
- `slider.ReasoningBarLabelHeight` = **`18 DIP`** (stop labels or compact single-line readout below the track)
- `slider.ReasoningBarTotalHeight` = **`60 DIP`** (`36 + 6 + 18`; also matched by `ExecutionPanel`'s automatic-reasoning fallback card, below a fixed `24 DIP` header row)

Both built-in reasoning sliders accept an optional `DefaultID` (`prop.Text`).
A small dot appears below the default label when the selected and default IDs
are valid and different. It disappears in the compact readout. Updating
`DefaultID` preserves the selection and leaves `OnChange` untouched.

## Basic reasoning bar

`BasicReasoningSlider` selects one discrete reasoning effort stop from an
ordered `[]ReasoningLevel` slice using neutral theme tokens: a 24 DIP rounded
track inside a 36 DIP hit target (total height 60 DIP, matching
`ReasoningSlider`), a flush tonal progress fill, subtle dot stop ticks, and a
narrow vertical pill handle (4×15 DIP resting, 4×19 DIP while dragging). When
maxed out at the final stop of a multi-stop scale, a neutral monochrome
Button-18-style 3×3 pixel field launches an accelerating entry surge and
sustains an accelerating chevron pixel stream toward the handle (with
phosphorescent trails and subtle pointer wake), fading back to zero idle frames
below max and freezing to a static snapshot under `ReduceMotion`, `Disabled`,
or inactive/hidden windows. Dragging tracks the pointer continuously and snaps
to the nearest stop on release (or jumps immediately when `ReduceMotion` is
enabled); clicks, keyboard arrows, `Home`/`End`, and RTL mirroring share the
same stops. Stop labels below the track automatically switch to a single-line
compact readout (`<active label>` + `i/n`) when the available width, stop
count, or label lengths would otherwise crowd or overlap.

```go
effort := ui.NewSignal("high")
slider.BasicReasoningSlider(effort, []slider.ReasoningLevel{
	{ID: "low", Label: "Low"},
	{ID: "medium", Label: "Medium"},
	{ID: "high", Label: "High"},
	{ID: "xhigh", Label: "Extra High", ShortLabel: "xhigh"},
}, slider.BasicReasoningSliderOptions{
	Label:    prop.Str("Reasoning effort"),
	OnChange: reportEffort,
})
```

Both reasoning controls write the selected ID to `effort` before calling
`reportEffort`. The callback can use the supplied ID directly.

`ModelSelector-02` (`model-selector-basic-reasoning`, page 783) in **AI
Conversation → Model Selector** demonstrates the universal neutral reasoning bar
across 3-, 4-, 5-long-label, and 7-stop presets, narrow 220 DIP layouts, and
reduced motion. `x/composer`'s `ExecutionPanel` uses `BasicReasoningSlider`
as its default reasoning control whenever neither `ExecutionModel.RenderLevel`
nor `ExecutionOptions.RenderLevel` is supplied.

## Reasoning effort capsule slider

`ReasoningSlider` selects one discrete reasoning effort stop from an ordered
`[]ReasoningLevel` slice on a 24 DIP capsule track inside a 36 DIP hit target.
Normal stops fill in semantic accent blue (`tok.Accent.Blue.Fill`), while stops marked `Ultra: true`
shift to a blue-violet gradient with ambient glow pools and 14 fine particles.
Set `Speed` (`ReasoningSpeedStandard`, `ReasoningSpeedFast`, or
`ReasoningSpeedUltrafast`) to control particle velocity and
tint independently of the chosen effort level: `ReasoningSpeedFast` streams
14 particles right-to-left, and `ReasoningSpeedUltrafast` shifts the track into
a luminous electric-cyan gradient (or cyan-to-violet plasma on `Ultra` stops)
with `1.85×` warp-velocity particles and comet tails. Endpoint ticks and the
white circular thumb share a 16 DIP horizontal inset so endpoints stay flush
inside the capsule without clipping, and continuous animation frames pause
automatically when `Speed == ReasoningSpeedStandard` and no `Ultra` stop is
active (or when `ReduceMotion` is enabled).

```go
effort := ui.NewSignal("high")
slider.ReasoningSlider(effort, []slider.ReasoningLevel{
	{ID: "low", Label: "Low"},
	{ID: "medium", Label: "Medium"},
	{ID: "high", Label: "High"},
	{ID: "xhigh", Label: "Extra High", ShortLabel: "Max", Ultra: true},
}, slider.ReasoningSliderOptions{
	Label:    prop.Str("Reasoning effort"),
	Speed:    func() slider.ReasoningSpeed { return slider.ReasoningSpeedUltrafast },
	OnChange: reportEffort,
})
```

The standalone workbench on page 748 in **AI Conversation → Model Selector**
shows four visual states and mutually exclusive Fast and Ultrafast toggles.
To use the capsule in `ExecutionPanel`, set `ExecutionModel.RenderLevel` to
`composer.ReasoningLevelRenderer()`.

[Implementation](../../ui/slider)
