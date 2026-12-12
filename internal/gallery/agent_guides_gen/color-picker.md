---
packages: ["ui/colorpicker"]
---

# ColorPicker (`ui/colorpicker`)

Anchored 44-DIP color well trigger expanding into an 8-bit sRGB spectrum, channel sliders, multi-format CSS Color 4 parser/editor, WCAG contrast readout, and swatch strip.

## Use / Do Not Use

- Use `colorpicker.ColorPicker` when users inspect or pick arbitrary colors in Hex, RGB, HSL, or OKLCH with live contrast checking and saved swatches.
- Use `colorpicker.ParseColor`, `colorpicker.FormatColor`, and `colorpicker.Contrast` for host-side CSS color parsing, formatting, or WCAG 2.1 contrast grading (`colorpicker.ContrastUnknown`, `colorpicker.ContrastFail`, `colorpicker.ContrastAALarge`, `colorpicker.ContrastAA`, `colorpicker.ContrastAAA`).
- Do not use for selecting from a small fixed palette or theme preset; use `ui/radiocard` or `ui/segmented`.
- Do not expect `ui/colorpicker` to persist user swatches or infer opaque backdrop colors; supply `Options.Background` and persist via `Options.OnSwatchesChange`.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/colorpicker`.
- Pass `*colorpicker.State`, `*ui.Signal[style.Color]` (with `github.com/egoist/mygo/style`), and `colorpicker.Options` to `colorpicker.ColorPicker(state, color, o)`, or construct an initialized state with `colorpicker.NewState(open, format)`. Non-nil `*Func` option fields (`StateFunc`, `ColorFunc`, `LabelFunc`, `BackgroundFunc`, `ShowContrastFunc`, `SwatchesFunc`, `MaxSwatchesFunc`, `DisabledFunc`, `ReadOnlyFunc`, `ReduceMotionFunc`, `OnChangeFunc`, `OnOpenChangeFunc`) override their static counterparts reactively.
- Color & contrast helpers: `colorpicker.FormatColor`, `colorpicker.ParseColor`, `colorpicker.Contrast`, `colorpicker.ContrastReading`, `colorpicker.ContrastGrade` (`colorpicker.ContrastUnknown`, `colorpicker.ContrastFail`, `colorpicker.ContrastAALarge`, `colorpicker.ContrastAA`, `colorpicker.ContrastAAA`), and `colorpicker.Format` (`colorpicker.FormatHex`, `colorpicker.FormatRGB`, `colorpicker.FormatHSL`, `colorpicker.FormatOKLCH`).
- Forms: `ColorPicker-01` (spectrum, channel sliders, CSS Color 4 input, WCAG contrast readout, and saved swatches).

## State, Identity & Host Ownership

- Retain one `*colorpicker.State` and committed `*ui.Signal[style.Color]` per logical field and window; use a stable `.Key(...)` on the returned element when rendering multiple or dynamically switched pickers.
- `State` getters (`Open`, `Format`, `Draft`, `Invalid`, `Clamped`, `Hue`) track reactive reads inside bindings; `SetOpen` and `SetFormat` mutate state from host code, and `colorpicker.State.Close()` dismisses the popover and clears active interactions.
- The host owns the committed color signal, `Options.Background`/`BackgroundFunc`, `Options.Swatches`/`SwatchesFunc`, and persistence callbacks (`Options.OnChange`/`OnChangeFunc`, `Options.OnSwatchesChange`, `Options.OnOpenChange`/`OnOpenChangeFunc`, `Options.OnFormatChange`).

## Key Contracts & Pitfalls

- A `nil` `state` uses local fallback state for the mounted picker, whereas a `nil` `color` signal disables the trigger. Swapping `Options.StateFunc` or `Options.ColorFunc` to a new owner discards the previous draft and active input capture cleanly.
- `colorpicker.Contrast` returns `colorpicker.ContrastUnknown` with zero ratio whenever the background is missing or translucent (`A < 255`) so non-opaque backdrops never fabricate WCAG grades.
- `State.SetDraft` edits the text draft without mutating the bound signal. To commit from the host, call `color.Set(value)` (which updates the field without firing `OnChange`). Use `State.ResetDraft(value)` to restore canonical text when the signal already holds that 8-bit sRGB color.
- Wide-gamut `oklch(...)` inputs map perceptually into 8-bit sRGB and set `State.Clamped()` true until an in-gamut edit, slider/swatch pick, host color update or rebind, `ResetDraft`, or panel close clears it.

## Related & Next Hop

- Forms and specialized pickers: [patterns-forms.md](../patterns-forms.md)
- Semantic tokens and contrast rules: [theme-and-tokens.md](../theme-and-tokens.md)
