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
- Primary call: `colorpicker.ColorPicker(c, state, color, o)` with `*colorpicker.State`, `*ui.Color`, and `colorpicker.Options`.
- Color & contrast helpers: `colorpicker.FormatColor`, `colorpicker.ParseColor`, `colorpicker.Contrast`, `colorpicker.ContrastReading`, and `colorpicker.Format` (`colorpicker.FormatHex`, `colorpicker.FormatRGB`, `colorpicker.FormatHSL`, `colorpicker.FormatOKLCH`).
- Forms: `ColorPicker-01` (spectrum, channel sliders, CSS Color 4 input, WCAG contrast readout, and saved swatches).

## State, Identity & Host Ownership

- Key `colorpicker.ColorPicker` with `c.Key(...)` and retain both `*colorpicker.State` and `*ui.Color` on the window/object model so draft text, working `State.Hue()`, and `State.Format` survive rebuilds.
- No public `Close()` method exists on `ui/colorpicker`; panel dismissal and unmount cleanup run automatically.
- The host owns the committed `*color` (`ui.Color`), `Options.Background`, `Options.Swatches`, and persistence callbacks (`Options.OnChange`, `Options.OnSwatchesChange`, `Options.OnOpenChange`, `Options.OnFormatChange`).

## Key Contracts & Pitfalls

- `colorpicker.ColorPicker` panics if `state` or `color` is nil. Passing a different `*ui.Color` pointer resets the prior draft and active input binding.
- `colorpicker.Contrast` returns `colorpicker.ContrastUnknown` with zero ratio whenever the background's `ui.Color.A` alpha channel is below 255 so non-opaque backdrops never fabricate WCAG grades.
- `State.SetDraft` updates text without mutating `*color` until interactive edits occur; to commit a color from host code, assign `*color` directly (which refreshes `State.Draft()` on the next frame) or call `State.ResetDraft` when `*color` already holds that sRGB value.
- Wide-gamut OKLCH inputs map perceptually into 8-bit sRGB and set `State.Clamped()` true until an in-gamut edit, swatch/slider pick, `ResetDraft`, or panel close clears it.

## Related & Next Hop

- Forms and specialized pickers: [patterns-forms.md](../patterns-forms.md)
- Semantic tokens and contrast rules: [theme-and-tokens.md](../theme-and-tokens.md)
