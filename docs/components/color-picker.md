# Color picker

`colorpicker.ColorPicker` starts as a compact swatch capsule (`RoleColorWell`)
displaying the current color, field label, and tabular Hex readout (while
exposing the active formatted value to assistive technologies). Activating the
trigger opens an anchored floating panel with a 6 DIP gap below the trigger
(`AnchorBottomStart → AnchorTopStart`) when space allows, or 6 DIP above
(`AnchorTopStart → AnchorBottomStart`) when vertical room is tighter below,
housing a 2D saturation-brightness canvas, hue and opacity rails, format-cycling
CSS color input, backdrop-composited WCAG 2.1 contrast readout, and caller-owned
saved swatches.

`ColorPicker-01` demonstrates the standard form and companion host token card
under **Selection & Date → Color Picker** (`#components/ColorPicker-01`).

```go
package main

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/colorpicker"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type AccentEditor struct {
	Picker   colorpicker.State
	Accent   ui.Color
	Swatches []ui.Color
}

func (e *AccentEditor) View(c *ui.Context) {
	c.SetTheme(theme.Theme(false))
	backdrop := ui.Hex("#ffffff")
	ui.Column(c).Padding(24).Gap(12).Children(func() {
		c.Key("accent-color")
		colorpicker.ColorPicker(c, &e.Picker, &e.Accent, colorpicker.Options{
			Label:        "Accent",
			Background:   &backdrop,
			ShowContrast: true,
			Swatches:     e.Swatches,
			MaxSwatches:  7,
			OnSwatchesChange: func(next []ui.Color) {
				e.Swatches = next
			},
		})
	})
}

func main() {}
```

## State and caller ownership

- **Non-nil pointers required**: `ColorPicker` requires non-nil `state`
  (`*colorpicker.State`) and `color` (`*ui.Color`); passing `nil` for either
  parameter panics immediately.
- Retain `colorpicker.State` per original color field and window alongside the
  caller's `ui.Color` and optional `[]ui.Color` swatch slice. The state holds
  `Open` and `Format`. `Options.OnOpenChange func(bool)` observes open/close
  transitions detected during rendering. `Options.OnFormatChange func(Format)`
  runs after the user cycles the format. Any persistence belongs to the caller.
- `ColorPicker` mutates `*value` only in response to interactive 2D spectrum
  dragging/keyboard nudges, hue or opacity rail movement, valid CSS text edits,
  or saved-swatch selection, invoking `OnChange` once per interactive change.
  External updates to `*value` synchronize cleanly on the next frame whenever
  `value.SRGB()` differs from the previous frame without re-entering `OnChange`.
  To cancel an uncommitted draft while restoring the *same* current color, call
  `state.ResetDraft(*value)`.
- Working hue (`[0, 360)`) is retained in `colorpicker.State` while saturation
  reaches `0` (pure white/gray) or value reaches `0` (pure black), and cycling
  `Format` (`FormatHex` → `FormatRGB` → `FormatHSL` → `FormatOKLCH`) reformats
  the clean text readout without round-tripping `*value` through rounded display
  strings or jumping the 2D indicator. Editing non-hue channels on achromatic
  `hsl(0 0% L%)` or `oklch(L% 0 0)` strings also preserves the retained working
  hue and black saturation.
- Saved swatches (`Swatches`) and persistence belong to the caller. Selecting a
  swatch adopts its color; clicking the add tile, dragging a swatch horizontally,
  pressing `Alt+Left` / `Alt+Right`, pressing `Delete` / `Backspace`, or choosing
  **Move earlier**, **Move later**, or **Remove swatch** from the native context
  menu emits a detached `[]ui.Color` slice to `OnSwatchesChange`. `MaxSwatches`
  defaults to `7` when `<= 0`.

## CSS color input, formats, and sRGB gamut mapping

`ParseColor` and the inline text field accept case-insensitive CSS Color 4
values across four active formats (plus `transparent`):

- **Hex** (`FormatHex`) accepts `#rgb`, `#rgba`, `#rrggbb`, and `#rrggbbaa`.
  A leading `#` is optional for unambiguous hex digits. `FormatColor` emits
  `#RRGGBB` for opaque colors and `#RRGGBBAA` when `A < 255`.
- **RGB** (`FormatRGB`): legacy comma (`rgb(47, 107, 255)`,
  `rgba(47, 107, 255, 0.5)`) and CSS Color 4 space/slash syntax
  (`rgb(47 107 255 / 50%)`), with channel numbers or percentages clamped into
  8-bit sRGB.
- **HSL** (`FormatHSL`): comma and space/slash `hsl(...)` / `hsla(...)` with
  `deg`, `rad`, `grad`, or `turn` hue units and percentage saturation/lightness.
- **OKLCH** (`FormatOKLCH`): `oklch(L C H)` and `oklch(L C H / A)` with number or
  percentage lightness (`0..1` or `0%..100%`), non-negative chroma, angle units,
  and `none` keywords.

`FormatRGB`, `FormatHSL`, and `FormatOKLCH` emit trimmed 1-decimal alpha
percentages when `A < 255` so all 256 8-bit alpha values round-trip losslessly.

Valid edits update `*value` immediately while keeping the user's typed text in
the field until commit (`Enter`, editor blur, or closing the popover) or explicit
format switch. Unparseable drafts leave `*value` untouched and expose localized
error feedback through native `ErrorMessage` (`Invalid`).

Although MyGo's `ui.Color` can carry extended wide-gamut channels internally,
`ColorPicker` intentionally operates on an explicit 8-bit sRGB contract
(`Color.SRGB()`). Incoming `ui.Color` values and `Background` are projected via
`SRGB()`, and wide-gamut `oklch(...)` strings whose linear sRGB channels fall
outside `[0, 1]` are perceptually gamut-mapped to sRGB per W3C CSS Color 4 §13.2
(`deltaEOK < 0.02`, `epsilon = 0.0001`, `maxChroma = 1.0`) before 8-bit
quantization. When chroma reduction is noticeable, the field keeps the mapped
sRGB color and surfaces a non-error `DescribedBy` gamut notice (`State.Clamped()`).
The notice persists across `Enter` normalization, editor blur, and format cycling,
and clears on subsequent in-gamut edits, slider or swatch changes, host color
updates or rebinds, `ResetDraft`, or closing the popover.

### Draft lifecycle and `Escape`

- Explicit host backfill or clear calls `state.SetDraft(text)` directly,
  overwriting or clearing the current draft immediately without emptiness checks,
  concatenation, or confirmation prompts.
- Labels, committed color values, open state, and uncommitted text drafts
  survive appearance (`Light`/`Dark`), locale (`zh-Hans`/`en`), and viewport
  width changes without resetting.
- Pressing `Escape` while the text input holds an uncommitted or invalid draft
  reverts the draft to the formatted current `*value` and keeps the popover open.
  Pressing `Escape` when the draft is clean dismisses the popover and returns
  keyboard focus to the swatch trigger.

## Contrast readout honesty

When `ShowContrast` is true (or `Background != nil`), the contrast row evaluates
WCAG 2.1 contrast (`Contrast(foreground, background)`):

- **Opaque `Background` (`Background != nil && Background.SRGB().A == 255`)**:
  translucent foregrounds (`A < 255`) are alpha-composited over
  `Background.SRGB()` in sRGB before computing relative luminance, reporting the
  real composited ratio (for example `4.60:1`) and `ContrastAAA` (`≥ 7.0`),
  `ContrastAA` (`≥ 4.5`), `ContrastAALarge` (`≥ 3.0`), or `ContrastFail` (`< 3.0`).
- **Missing or translucent `Background`**: returns `ContrastUnknown` and renders
  localized `"Unknown background"` (`未知背景`) without fabricating a ratio or
  WCAG compliance badge.

## Keyboard, RTL, reduced motion, and platform boundaries

- **2D spectrum**: focusable `RoleSlider` (`Range(0, 100, S*100)`) supporting
  `ArrowLeft`/`ArrowRight` (saturation `±1%`, `Shift` `±10%`),
  `ArrowUp`/`ArrowDown` (value `±1%`, `Shift` `±10%`), `Home` (zero saturation),
  and `End` (full saturation `100%` and value `100%`).
- **Hue & Opacity**: native `ui.SliderBase` rails with keyboard arrow,
  `PageUp`/`PageDown`, `Home`/`End`, and automatic horizontal mirroring under
  `ui.RightToLeft` (`c.Direction() == ui.RightToLeft`). The 2D saturation axis,
  swatch drag delta, `Alt` reorder shortcuts, and swatch context-menu directional
  chevrons also mirror under `ui.RightToLeft`.
- **Disabled & ReadOnly**: `Disabled` blocks opening and dims the trigger;
  `ReadOnly` permits opening the surface, cycling display formats, and selecting
  or copying text from the native `ReadOnly` editor while disabling interactive
  actions on the 2D spectrum, hue/opacity rails, and swatch/add tiles (with
  `DimDisabled(false)` so the palette stays visually legible).
- **Reduced motion**: honors `ReduceMotion` and `c.Preferences().ReduceMotion`
  by skipping spring indicator travel and popover reveal transitions while
  preserving full state and focus behavior.
- **Screen eyedropper boundary**: pinned MyGo `v0.10.0` provides no cross-platform
  screen pixel-sampling or browser `EyeDropper` API in `github.com/egoist/mygo/ui`.
  `ColorPicker` therefore renders no fake or non-functional eyedropper button;
  hosts with platform-specific color capture can write the sampled `ui.Color`
  directly into `*value`.

[Implementation](../../ui/colorpicker)
