---
packages: ["ui/slider"]
---

# Slider (`ui/slider`)

Horizontal precision sliders (`Slider`, `RangeSlider`, `Input`) and segmented elastic sliders (`ElasticSlider`).

## Use / Do Not Use

- Use `slider.Slider` for a single continuous or stepped numeric value, `slider.RangeSlider` for an ordered low/high pair, and `slider.Input` when direct numeric text entry is also needed.
- Use `slider.ElasticSlider` for rich tick-segmented quantity scrubbing with separate live preview (`OnChange`) and release commit (`OnCommit`) callbacks.
- Do not use `ui/slider` for vertical sliders, arbitrary non-uniform category stops, or exact decimal money/protocol editing (use `ui/numberinput` `numberinput.DecimalInput` instead).

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/slider`.
- Numeric sliders: `slider.Slider(value, minVal, maxVal, o)`, `slider.RangeSlider(low, high, minVal, maxVal, o)`, `slider.Input(value, minVal, maxVal, o)`, `slider.ElasticSlider(value, lo, hi, o)` (each returning `ui.Element`) with `slider.Options`, `slider.SliderMark`, `slider.SliderInputOptions`, and `slider.ElasticSliderOptions`.
- Reactive properties & modifiers: `Options.Label`, `SliderInputOptions.InputLabel`, `ElasticSliderOptions.Label` accept `prop.Text`; `ElasticSliderOptions.Color` (`func() style.Color`) accepts a reactive getter. The first color from a pending `ui.Async` repaints the idle slider. Disable controls via native `.Disabled(...)` on the returned element, and configure reduced motion via `theme.WithReducedMotion` or `motion.Adopt`.
- Forms: `Slider-01..08` (continuous precision slider, endpoint icons, stepped track, labeled `Marks`, `RangeSlider`, `Input`, standard `ElasticSlider`, `Slim` elastic slider).

## State, Identity & Host Ownership

- Caller owns all bound signals (`*ui.Signal[float64]`) initialized outside the view to finite in-range values; wrap in `ui.DynamicOn` to swap bound signals cleanly.
- No public `Close()` method exists on `ui/slider`; internal draft and animation state retires automatically on unmount.
- The host owns persistence, remote updates, and distinguishing live preview (`OnChange`) from committed values (`OnCommit` / `OnCancel` on `ElasticSlider`).

## Key Contracts & Pitfalls

- `min` and `max` must be finite and strictly ascending (`min < max`), and `Step` must be finite, nonnegative, and divide `max - min` into equal intervals; invalid scale parameters panic explicitly.
- Always provide an accessible `Options.Label` (`prop.Text`); for `slider.Input`, also supply a distinct `SliderInputOptions.InputLabel` for the numeric text box. Only a finite positive `InputWidth` overrides its 80-DIP default.
- In `slider.Input`, typing edits a local draft without changing `value` until `Enter` or blur validates a finite in-range/on-step float; pointer/key slider changes or external `value` changes overwrite the draft and discard marked IME text. Programmatic blur validates a visible, enabled editor. Hiding or disabling it preserves the draft.
- `slider.ElasticSlider` stretches visually up to 12 DIP past endpoints; reserve horizontal margin for stretch and focus rings, and note that `OnCommit` discards unfinished drags if canceled, disabled, hidden, rebound, or unmounted (invoking optional `OnCancel` when the preview changed from drag start).
- Chaining `.OnPressOutside(...)` on `Slider`, `RangeSlider` or `ElasticSlider` preserves drag cancellation.
- On `slider.RangeSlider`, thumbs cannot cross and only the active thumb shows the floating value bubble.

## Related & Next Hop

- See [model-selector.md](model-selector.md) for `modelpicker.BasicSlider` in `ModelSelector-02`.

- Forms and numeric validation patterns: [patterns-forms.md](../patterns-forms.md)
