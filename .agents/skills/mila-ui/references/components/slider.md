---
packages: ["ui/slider"]
---

# Slider (`ui/slider`)

Horizontal precision sliders (`Slider`, `RangeSlider`, `Input`), segmented elastic sliders (`ElasticSlider`), and discrete reasoning effort bars (`BasicReasoningSlider`, `ReasoningSlider`).

## Use / Do Not Use

- Use `slider.Slider` for a single continuous or stepped numeric value, `slider.RangeSlider` for an ordered low/high pair, and `slider.Input` when direct numeric text entry is also needed.
- Use `slider.ElasticSlider` for rich tick-segmented quantity scrubbing with separate live preview (`OnChange`) and release commit (`OnCommit`) callbacks.
- Use `slider.BasicReasoningSlider` or `slider.ReasoningSlider` for discrete AI reasoning-effort stops (`ui.ListValue[slider.ReasoningLevel]`).
- Do not use `ui/slider` for vertical sliders, arbitrary non-uniform category stops, or exact decimal money/protocol editing (use `ui/numberinput` `numberinput.DecimalInput` instead).

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/slider`.
- Numeric sliders: `slider.Slider(value, minVal, maxVal, o)`, `slider.RangeSlider(low, high, minVal, maxVal, o)`, `slider.Input(value, minVal, maxVal, o)`, `slider.ElasticSlider(value, lo, hi, o)` (each returning `ui.Element`) with `slider.Options`, `slider.SliderMark`, `slider.SliderInputOptions`, and `slider.ElasticSliderOptions`.
- Reasoning bars: `slider.BasicReasoningSlider(selected, levels, o)` and `slider.ReasoningSlider(selected, levels, o)` (returning `ui.Element`) with `slider.ReasoningLevel`, `slider.BasicReasoningSliderOptions`, `slider.ReasoningSliderOptions`, and `slider.ReasoningSpeed` (`slider.ReasoningSpeedStandard`, `slider.ReasoningSpeedFast`, `slider.ReasoningSpeedUltrafast`).
- Shared reasoning height constants: `slider.ReasoningBarTrackHeight` (24), `slider.ReasoningBarControlHeight` (36), `slider.ReasoningBarGap` (6), `slider.ReasoningBarLabelHeight` (18), `slider.ReasoningBarTotalHeight` (60).
- Reactive properties & modifiers: `Options.Label`, `SliderInputOptions.InputLabel`, `ElasticSliderOptions.Label`, `BasicReasoningSliderOptions.Label`, and `ReasoningSliderOptions.Label` accept `prop.Text`; `ElasticSliderOptions.Color` (`func() style.Color`) and `ReasoningSliderOptions.Speed` (`func() slider.ReasoningSpeed`) accept reactive getters. Disable controls via native `.Disabled(...)` on the returned element, and configure reduced motion via `theme.WithReducedMotion` or `motion.Adopt`.
- Forms: `Slider-01..08` (continuous precision slider, endpoint icons, stepped track, labeled `Marks`, `RangeSlider`, `Input`, standard `ElasticSlider`, `Slim` elastic slider).

## State, Identity & Host Ownership

- Caller owns all bound signals (`*ui.Signal[float64]` for numeric sliders, `*ui.Signal[string]` for reasoning bars) initialized outside the view to finite in-range values (or valid level IDs); wrap in `ui.DynamicOn` to swap bound signals cleanly.
- No public `Close()` method exists on `ui/slider`; internal draft and animation state retires automatically on unmount.
- The host owns persistence, remote updates, and distinguishing live preview (`OnChange`) from committed values (`OnCommit` / `OnCancel` on `ElasticSlider`).
- On both reasoning bars, optional `DefaultID` (`prop.Text`) marks the default label with a small dot when a different valid stop is selected. The compact readout omits it. Changes to the default never change selection or trigger `OnChange`.

## Key Contracts & Pitfalls

- `min` and `max` must be finite and strictly ascending (`min < max`), and `Step` must be finite, nonnegative, and divide `max - min` into equal intervals; invalid scale parameters panic explicitly.
- Always provide an accessible `Options.Label` (`prop.Text`); for `slider.Input`, also supply a distinct `SliderInputOptions.InputLabel` for the 80-DIP numeric text box.
- In `slider.Input`, typing edits a local draft without changing `value` until `Enter` or blur validates a finite in-range/on-step float; pointer/key slider changes or external `value` changes overwrite the draft.
- `slider.ElasticSlider` stretches visually up to 12 DIP past endpoints; reserve horizontal margin for stretch and focus rings, and note that `OnCommit` discards unfinished drags if canceled, disabled, hidden, rebound, or unmounted (invoking optional `OnCancel` when the preview changed from drag start).
- On `slider.RangeSlider`, thumbs cannot cross and only the active thumb shows the floating value bubble; on `BasicReasoningSlider` / `ReasoningSlider`, statically empty `levels` return a zero `ui.Element` while dynamic `levels` hide cleanly when empty.

## Related & Next Hop

- See [model-selector.md](model-selector.md) for `BasicReasoningSlider` in `ModelSelector-02`.

- Forms and numeric validation patterns: [patterns-forms.md](../patterns-forms.md)
- Model selector integration: [composer.md](composer.md)
