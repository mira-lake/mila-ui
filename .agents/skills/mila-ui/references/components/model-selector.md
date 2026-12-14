---
packages: ["ui/composer", "ui/slider"]
---

# Model Selector (`ui/composer`, `ui/slider`)

Unified AI model, provider, reasoning effort, execution speed, and permission posture selector combining `composer.ExecutionPicker` or inline `composer.ExecutionPanel` with `slider.ReasoningSlider` and `slider.BasicReasoningSlider`.

## Use / Do Not Use

- Use `composer.ExecutionPicker` for a 28 DIP toolbar trigger capsule paired with an upward unified popover for provider filtering, searchable model selection, reasoning effort/speed, and permission mode.
- Use `composer.ExecutionPanel` when embedding the same unified panel directly inside a settings pane or drawer without a trigger button.
- Use `composer.ReasoningLevelRenderer()` on `ExecutionModel.RenderLevel` or `ExecutionOptions.RenderLevel` to swap the default neutral `slider.BasicReasoningSlider` for the 24 DIP `slider.ReasoningSlider` capsule.
- Do not use `ui/composer` or `ui/slider` alone when only a simple list of choices is needed; use `ui/picker` instead.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/composer` and `github.com/mira-lake/mila-ui/ui/slider`.
- Primary calls: `composer.ExecutionPicker(state, o)`, `composer.ExecutionPanel(state, o, width)`, `composer.ReasoningLevelRenderer()`, `composer.UltrafastIcon()`, `composer.ExecutionProviderFavorites`.
- Sliders & options: `slider.BasicReasoningSlider(selected, levels, o)` (`BasicReasoningSliderOptions`: `Label prop.Text`, `OnChange`), `slider.ReasoningSlider(selected, levels, o)` (`ReasoningSliderOptions`: `Label prop.Text`, `Speed func() slider.ReasoningSpeed`, `OnChange`) — both generic over a `ui.ListValue` of `slider.ReasoningLevel` with `selected *ui.Signal[string]`, `slider.ReasoningLevel`, `slider.ReasoningSpeed` (`slider.ReasoningSpeedStandard`, `slider.ReasoningSpeedFast`, `slider.ReasoningSpeedUltrafast`), height constants (`slider.ReasoningBarControlHeight`, `ReasoningBarTrackHeight`, `ReasoningBarGap`, `ReasoningBarLabelHeight`, `ReasoningBarTotalHeight`); config `composer.ExecutionOptions`, `composer.ExecutionState`, `composer.ExecutionProvider`, `composer.ExecutionModel`, `composer.ExecutionSpeedMode`, `composer.ExecutionPermission`, `composer.ExecutionPermissionTone`, `composer.ExecutionLevelContext`, `composer.ExecutionLevelRenderer`.
- Forms: `ModelSelector-01..ModelSelector-03` (Session Model Selector, Basic Reasoning Bar, Codex Ultra Reasoning Bar).

## State, Identity & Host Ownership

- Retain a separate `composer.ExecutionState` per mounted picker or panel and window, and chain `.Key(...)` on `ExecutionPicker`, `ExecutionPanel`, `BasicReasoningSlider`, or `ReasoningSlider` among siblings.
- `composer.ExecutionPicker` and `composer.ExecutionPanel` panic with a nil `*composer.ExecutionState`. Call `composer.ExecutionState.Close()` when discarding a host view or picker owner to close the popover and clear transient query/highlight state; call `ExecutionState.Refresh()` after mutating exported fields (`Open`, `Query`, `ActiveProvider`) directly.
- Use `ExecutionOptions.OptionsFunc` to return live configuration, `ExecutionOptions.StateFunc` to switch between non-nil `*ExecutionState` owners, `ExecutionOptions.EffortFunc` to drive selection without replacing the slider, and `ExecutionOptions.LevelView` (`func(read func() ExecutionLevelContext)`) for a persistent custom level control with a live context reader (bind `SelectedIDFunc` when supplied).
- Host owns provider/model catalogs (`ExecutionOptions.Providers`, `ExecutionOptions.Models`), favorites (`OnToggleFavorite`), active selection (`ProviderID`, `ModelID`, `Effort`, `Speed`, `Fast`, `PermissionID`), and backend execution policies.

## Key Contracts & Pitfalls

- `ExecutionOptions.ProviderID` takes precedence over `ExecutionState.ActiveProvider`, falling back to the selected model's provider and rail defaults.
- `slider.ReasoningSliderOptions.Speed` (`func() slider.ReasoningSpeed` returning `ReasoningSpeedStandard`, `ReasoningSpeedFast`, or `ReasoningSpeedUltrafast`) is independent of the selected reasoning effort stop; in `composer.ExecutionOptions`, setting `Fast: true` with `ReasoningSpeedStandard` promotes effective speed to `ReasoningSpeedFast`.
- Both `slider.BasicReasoningSlider` and `slider.ReasoningSlider` return a zero `ui.Element{}` when `levels` is statically empty, and hide cleanly when a dynamic `levels` list becomes empty without disturbing sibling identity or focus. Both share `slider.ReasoningBarTotalHeight` (`60` DIP) with `ExecutionPanel`'s automatic-reasoning card so model switches never jump vertically.
- `ExecutionOptions.RenderLevel` and `ExecutionModel.RenderLevel` (or `ExecutionOptions.LevelView`) keep slider identity stable across updates (`composer.ReasoningLevelRenderer` handles this) so pointer dragging survives view updates.
- `ExecutionOptions.ReduceMotion`, scoped `theme.WithReducedMotion`, window motion policy (`motion.Adopt`), and system reduced motion snap slider tracks and particle motion immediately without idle animation frames.

## Related & Next Hop

- Full AI message composer shell: [composer.md](composer.md)
- AI workflow and selection patterns: [patterns-code-and-ai.md](../patterns-code-and-ai.md)
