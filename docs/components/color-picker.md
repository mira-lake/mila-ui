# Color picker

`colorpicker.ColorPicker` starts as a compact swatch capsule (`ui.RoleColorWell`)
displaying the current color, field label, and tabular Hex readout (while
exposing the active formatted value to assistive technologies). Activating the
trigger opens a floating panel aligned to its start edge (`s.Start`). The panel
prefers a 6 DIP gap below the trigger and can flip above it when space is tight.
It includes a 2D saturation-brightness canvas, hue and opacity rails, a CSS
color input with a format switch, a WCAG 2.1 contrast readout and saved
swatches.

`ColorPicker-01` demonstrates the standard form and companion host token card
under **Selection & Date → Color Picker** (`#components/ColorPicker-01`).

```go
package main

import (
	"log"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/colorpicker"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func view() {
	theme.Adopt(ui.NewSignal(theme.AppearanceLight))
	var palette colorpicker.State
	accent := ui.NewSignal(s.Hex("#2F6BFF"))
	swatches := ui.NewSignalFunc([]s.Color{}, nil)

	ui.Column().Style(s.Padding(24), s.Gap(12)).Children(func() {
		colorpicker.ColorPicker(&palette, accent, colorpicker.Options{
			Label:            prop.Str("Accent"),
			Background:       func() s.Color { return s.Hex("#ffffff") },
			ShowContrast:     true,
			Swatches:         swatches.Get,
			MaxSwatches:      7,
			OnSwatchesChange: swatches.Set,
		})
	})
}

func main() {
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title: "Color picker", Width: 480, Height: 640, Content: ui.View(view),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```

## State and caller ownership

- Pass a `*colorpicker.State` and a writable `*ui.Signal[s.Color]`, where `s`
  is `github.com/egoist/mygo/style`. A nil state uses local state for the
  mounted picker. A nil color signal disables the trigger.
- Keep one state per logical color field and window. Its zero value starts
  closed in Hex. `colorpicker.NewState(open, format)` sets initial values.
  Read `Open()` and `Format()` in bindings and use `SetOpen` and `SetFormat`
  for host updates. `OnOpenChange` (`func(bool)`) observes open and close transitions.
  `OnFormatChange` (`func(colorpicker.Format)`) runs when the user cycles the format. `State.Dismiss()`
  closes the popover and clears clamped feedback while keeping the state reusable.
- Spectrum, rail, text and swatch edits write the signal before calling
  `OnChange` (`func(s.Color)`). Only changes to the resolved 8-bit sRGB value trigger a write
  and callback. An equivalent edit preserves the original wide-gamut value.
  Calling `accent.Set(color)` from the host updates the picker without firing
  `OnChange`. To discard a draft when the color is unchanged, call
  `palette.ResetDraft(accent.Peek())` for a concrete color.
- Use `ui.DynamicOn` when switching to a different `*colorpicker.State` or color signal owner; remounting retires the old draft and input capture cleanly.
- `colorpicker.State` retains the working hue (0° through 360°) at zero
  saturation (white or gray) and zero value (black). Cycling the format
  (`FormatHex` → `FormatRGB` → `FormatHSL` → `FormatOKLCH`) updates the clean
  text readout without rounding the bound color or moving the 2D indicator.
  Editing non-hue channels on achromatic
  `hsl(0 0% L%)` or `oklch(L% 0 0)` strings also preserves the retained working
  hue and black saturation.
- The host owns `Swatches` (a `func() []s.Color` getter) and persistence.
  Selecting a swatch adopts its color. Adding, reordering or removing
  swatches sends a detached `[]s.Color` slice to `OnSwatchesChange`. Publish
  that slice to accept the edit. The add tile respects `MaxSwatches`, which
  defaults to 7 for nonpositive values.
- During animated dismissal, the palette keeps its scroll position and paints only visible swatch rows.
- Drag a swatch horizontally or press `Alt+Left` / `Alt+Right` to move it.
  Press `Delete` / `Backspace` to remove it. The context menu also offers
  **Move earlier**, **Move later** and **Remove swatch**.

## CSS color input, formats, and sRGB gamut mapping

`ParseColor` and the inline text field accept case-insensitive CSS Color 4
values across four active formats (plus `transparent`).

- **Hex** (`FormatHex`) accepts `#rgb`, `#rgba`, `#rrggbb`, and `#rrggbbaa`.
  A leading `#` is optional for unambiguous hex digits. `FormatColor` emits
  `#RRGGBB` for opaque colors and `#RRGGBBAA` when `A < 255`.
- **RGB** (`FormatRGB`) accepts legacy comma (`rgb(47, 107, 255)`,
  `rgba(47, 107, 255, 0.5)`) and CSS Color 4 space/slash syntax
  (`rgb(47 107 255 / 50%)`), with channel numbers or percentages clamped into
  8-bit sRGB.
- **HSL** (`FormatHSL`) accepts comma and space/slash `hsl(...)` / `hsla(...)` with
  `deg`, `rad`, `grad`, or `turn` hue units and percentage saturation/lightness.
- **OKLCH** (`FormatOKLCH`) accepts `oklch(L C H)` and `oklch(L C H / A)` with number or
  percentage lightness (`0..1` or `0%..100%`), non-negative chroma, angle units,
  and `none` keywords.

`FormatRGB`, `FormatHSL`, and `FormatOKLCH` emit trimmed 1-decimal alpha
percentages when `A < 255` so all 256 8-bit alpha values round-trip losslessly.

Valid edits update the color signal immediately. The field keeps the typed
text until `Enter`, editor blur, popover dismissal or an explicit format
switch. Invalid drafts leave the color signal untouched and expose localized
feedback through `Invalid` and `ErrorMessage`.

MyGo's `s.Color` can carry wide-gamut channels. The picker resolves palette
tokens against the active theme before projecting colors and `Background` to
8-bit sRGB with `Color.SRGB()`. Pass concrete colors to the standalone
`FormatColor` and `Contrast` helpers. Wide-gamut `oklch(...)` strings whose
linear sRGB channels fall outside `[0, 1]` are perceptually gamut-mapped to
sRGB per W3C CSS Color 4 §13.2
(`deltaEOK < 0.02`, `epsilon = 0.0001`, `maxChroma = 1.0`) before 8-bit
quantization. When chroma reduction is noticeable, the field keeps the mapped
sRGB color and surfaces a non-error `DescribedBy` gamut notice (`State.Clamped()`).
The notice persists across `Enter` normalization, editor blur, and format cycling,
and clears on subsequent in-gamut edits, slider or swatch changes, host color
updates or rebinds, `ResetDraft`, or closing the popover.

### Draft lifecycle and `Escape`

- `palette.SetDraft(text)` replaces the draft and validates it. An empty string
  clears the field. This leaves the bound color unchanged even for valid CSS.
- Labels, committed color values, open state, and uncommitted text drafts
  survive appearance (`Light`/`Dark`), locale (`zh-Hans`/`en`), and viewport
  width changes without resetting.
- During IME composition, `Enter` and `Escape` preserve the draft and keep
  the popover open. Otherwise, `Escape` restores an invalid or noncanonical
  draft to the formatted current color and keeps the popover open. With a clean draft, `Escape` closes
  the popover and returns keyboard focus to the swatch trigger.

## Contrast readout honesty

The picker shows WCAG 2.1 contrast when `ShowContrast` is true or the
`Background` getter returns a set color (`bg.IsSet()`). The row uses `Contrast(foreground, background)`.

- With an **opaque background** (`A == 255`), the picker composites a
  translucent foreground (`A < 255`) over the resolved background in sRGB
  before computing relative luminance. It reports the composited ratio
  (for example `4.60:1`) and `ContrastAAA` (`≥ 7.0`),
  `ContrastAA` (`≥ 4.5`), `ContrastAALarge` (`≥ 3.0`), or `ContrastFail` (`< 3.0`).
- A **missing or translucent background** gives `ContrastUnknown` and displays
  localized `"Unknown background"` (`未知背景`) without fabricating a ratio or
  WCAG compliance badge.

## Keyboard, RTL, reduced motion, and platform boundaries

- The **2D spectrum** is a focusable `ui.RoleSlider`. It reports saturation
  from 0 to 100 and supports `ArrowLeft`/`ArrowRight` (saturation `±1%`,
  `Shift` `±10%`),
  `ArrowUp`/`ArrowDown` (value `±1%`, `Shift` `±10%`), `Home` (zero saturation),
  and `End` (full saturation `100%` and value `100%`).
- **Hue and opacity** use `ui.RoleSlider` rails with arrow keys,
  `PageUp`/`PageDown`, `Home`/`End`, and automatic horizontal mirroring under
  `ui.RightToLeft`. This also mirrors the 2D saturation axis, swatch drag
  direction, `Alt` reorder shortcuts and swatch menu chevrons.
- **Disabling** the returned `ui.Element` (via `.Disabled(...)`) blocks opening and applies the disabled trigger style.
  **`ReadOnly`** (`prop.Bool`) permits opening the panel, cycling display formats, and
  selecting or copying text. The spectrum, rails and swatch actions remain
  visible but inactive.
- **Reduced motion** follows `theme.WithReducedMotion`, the adopted motion policy and
  the system preference. It skips animated indicator travel and popover
  transitions while preserving state and focus behavior.
- A **screen eyedropper** requires platform-specific capture in the host.
  The picker has no built-in screen sampling control. Pass a sampled `s.Color`
  to `accent.Set(sample)` on the UI thread.

[Implementation](../../ui/colorpicker)
