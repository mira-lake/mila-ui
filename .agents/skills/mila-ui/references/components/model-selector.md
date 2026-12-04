---
packages: ["ui/composer", "ui/slider"]
---

# Model Selector (`ui/composer`, `ui/slider`)

Unified AI model, provider, reasoning effort, execution speed, and permission posture selector combining `composer.ExecutionPicker` or inline `composer.ExecutionPanel` with `slider.ReasoningSlider` and `slider.BasicReasoningSlider`.

## Use / Do Not Use

- Use `composer.ExecutionPicker` for a 28 DIP toolbar trigger capsule paired with an upward unified popover for provider filtering, searchable model selection, reasoning effort/speed, and permission mode.
- Use `composer.ExecutionPanel` when embedding the same unified panel directly inside a settings pane or drawer without a trigger button.
- Use `composer.CodexLevelRenderer` on `ExecutionModel.RenderLevel` or `ExecutionOptions.RenderLevel` to swap the default neutral `slider.BasicReasoningSlider` for the 24 DIP `slider.ReasoningSlider` capsule.
- Do not use `ui/composer` or `ui/slider` alone when only a simple list of choices is needed; use `ui/picker` instead.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/composer` and `github.com/mira-lake/mila-ui/ui/slider`.
- Primary calls: `composer.ExecutionPicker(c, &state, o)`, `composer.ExecutionPanel(c, &state, o, width)`, `composer.CodexLevelRenderer(c, ctx)`.
- Sliders & options: `slider.BasicReasoningSlider`, `slider.ReasoningSlider`, `slider.BasicReasoningSliderOptions`, `slider.ReasoningSliderOptions`, `slider.ReasoningLevel`, `slider.ReasoningSpeedStandard`, `slider.ReasoningSpeedFast`, `slider.ReasoningSpeedUltrafast`; config `composer.ExecutionOptions`, `composer.ExecutionState`.
- Forms: `ModelSelector-01..ModelSelector-03` (session model selector, basic reasoning bar, Codex ultra reasoning bar).

## State, Identity & Host Ownership

- Key every `composer.ExecutionPicker` and `composer.ExecutionPanel` call with `c.Key(...)` and retain one `composer.ExecutionState` per picker instance and window (`Open`, `Query`, `ActiveProvider`).
- `composer.ExecutionPicker` and `composer.ExecutionPanel` panic with a nil `*composer.ExecutionState`. Call `composer.ExecutionState.Close()` when discarding a host view or picker owner to close the popover and clear transient query/highlight state.
- Host owns provider/model catalogs (`ExecutionOptions.Providers`, `ExecutionOptions.Models`), favorites (`OnToggleFavorite`), active selection (`ProviderID`, `ModelID`, `Effort`, `Speed`, `Fast`, `PermissionID`), and backend execution policies.

## Key Contracts & Pitfalls

- `ExecutionOptions.ProviderID` takes precedence over `ExecutionState.ActiveProvider`, falling back to the selected model's provider and rail defaults.
- `slider.ReasoningSliderOptions.Speed` (`ReasoningSpeedStandard`, `ReasoningSpeedFast`, `ReasoningSpeedUltrafast`) is independent of the selected reasoning effort stop; `Fast: true` with `ReasoningSpeedStandard` promotes effective speed to `ReasoningSpeedFast`.
- `ExecutionOptions.RenderLevel` and `ExecutionModel.RenderLevel` must use a model-scoped key (`composer.CodexLevelRenderer` handles this) so pointer dragging survives view rebuilds.
- `ExecutionOptions.ReduceMotion` and `ReasoningSliderOptions.ReduceMotion` snap slider tracks and particle motion immediately without idle animation frames.

## Related & Next Hop

- Full AI message composer shell: [composer.md](composer.md)
- AI workflow and selection patterns: [patterns-code-and-ai.md](../patterns-code-and-ai.md)
