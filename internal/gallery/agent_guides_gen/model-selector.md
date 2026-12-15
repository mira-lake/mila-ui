---
packages: ["ui/slider", "x/composer"]
---

# Model Selector (`ui/slider`, `x/composer`)

Unified AI model, provider, reasoning effort, execution speed, and permission posture selector combining experimental `composer.ExecutionPicker` or inline `composer.ExecutionPanel` (`x/composer`) with `slider.ReasoningSlider` and `slider.BasicReasoningSlider`.

## Use / Do Not Use

- Use `composer.ExecutionPicker` for a 28 DIP toolbar trigger capsule paired with an upward unified popover for provider filtering, searchable model selection, reasoning effort/speed, and permission mode.
- Use `composer.ExecutionPanel` when embedding the same unified panel directly inside a settings pane or drawer without a trigger button.
- Use `composer.ReasoningLevelRenderer()` on `ExecutionModel.RenderLevel` or `ExecutionOptions.RenderLevel` to swap the default neutral `slider.BasicReasoningSlider` for the 24 DIP `slider.ReasoningSlider` capsule.
- Do not use `x/composer` or `ui/slider` alone when only a simple list of choices is needed; use `ui/picker` instead.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/x/composer` (experimental `x/*` package) and `github.com/mira-lake/mila-ui/ui/slider`.
- Primary calls: `composer.ExecutionPicker(state, o)`, `composer.ExecutionPanel(state, o, width)`, `composer.ReasoningLevelRenderer()`, `composer.UltrafastIcon()`, `composer.ExecutionProviderFavorites`.
- Sliders & options: `slider.BasicReasoningSlider(selected, levels, o)` (`BasicReasoningSliderOptions`: `Label prop.Text`, `OnChange`), `slider.ReasoningSlider(selected, levels, o)` (`ReasoningSliderOptions`: `Label prop.Text`, `Speed func() slider.ReasoningSpeed`, `OnChange`) — both generic over a `ui.ListValue` of `slider.ReasoningLevel` with `selected *ui.Signal[string]`, `slider.ReasoningLevel`, `slider.ReasoningSpeed` (`slider.ReasoningSpeedStandard`, `slider.ReasoningSpeedFast`, `slider.ReasoningSpeedUltrafast`), height constants (`slider.ReasoningBarControlHeight`, `ReasoningBarTrackHeight`, `ReasoningBarGap`, `ReasoningBarLabelHeight`, `ReasoningBarTotalHeight`); config `composer.ExecutionOptions`, `composer.ExecutionState`, `composer.ExecutionProvider`, `composer.ExecutionModel`, `composer.ExecutionSpeedMode`, `composer.ExecutionPermission`, `composer.ExecutionPermissionTone`, `composer.ExecutionLevelContext`, `composer.ExecutionLevelRenderer`.
- Forms: `ModelSelector-01..ModelSelector-03` (Session Model Selector, Basic Reasoning Bar, Codex Ultra Reasoning Bar).

## State, Identity & Host Ownership

- Retain a separate `composer.ExecutionState` per mounted picker or panel and window, and chain `.Key(...)` on `ExecutionPicker`, `ExecutionPanel`, `BasicReasoningSlider`, or `ReasoningSlider` among siblings.
- `composer.ExecutionPicker` and `composer.ExecutionPanel` panic with a nil `*composer.ExecutionState`. Call `composer.ExecutionState.Close()` when discarding a host view or picker owner to close the popover and clear transient query/highlight state; either call `ExecutionState.SetOpen` / `ExecutionState.SetQuery` directly, or mutate exported fields (`Open`, `Query`, `ActiveProvider`) directly and call `ExecutionState.Refresh()` (never assign a field first and then call its setter, which early-returns on equality).
- Pass live getters directly on `ExecutionOptions` (`Providers`, `Models`, `Permissions` as slice getters; `ProviderID`, `ModelID`, `LevelTitle`, `Effort`, `Speed`, `FastLabel`, `PermissionID`, `SearchPlaceholder` as `prop.Text`; `Fast` as `prop.Bool`) so built-in sliders remount only on `ModelID` changes and preserve active drags across same-model effort/speed/fast updates. Wrap in `ui.DynamicOn` to switch between non-nil `*ExecutionState` owners, and pass a `composer.ExecutionLevelRenderer` (`func(ui.Reader[*composer.ExecutionLevelContext])`) on `ExecutionModel.RenderLevel` (with optional `ExecutionModel.RenderLevelKey` for per-model renderer identity) or `ExecutionOptions.RenderLevel` for a persistent custom level control that reads live `ExecutionLevelContext` fields reactively.
- Host owns provider/model catalogs (`ExecutionOptions.Providers`, `ExecutionOptions.Models`), favorites (`OnToggleFavorite`), active selection (`ProviderID`, `ModelID`, `Effort`, `Speed`, `Fast`, `PermissionID`), and backend execution policies. Disable via native `Element.Disabled` on the returned element or an ancestor.

## Key Contracts & Pitfalls

- `ExecutionOptions.ProviderID` takes precedence over `ExecutionState.ActiveProvider`, falling back to the selected model's provider and rail defaults.
- `slider.ReasoningSliderOptions.Speed` (`func() slider.ReasoningSpeed` returning `ReasoningSpeedStandard`, `ReasoningSpeedFast`, or `ReasoningSpeedUltrafast`) is independent of the selected reasoning effort stop; in `composer.ExecutionOptions`, a true `Fast` (`prop.Bool`) with `ReasoningSpeedStandard` promotes effective speed to `ReasoningSpeedFast`.
- Both `slider.BasicReasoningSlider` and `slider.ReasoningSlider` return a zero `ui.Element{}` when `levels` is statically empty, and hide cleanly when a dynamic `levels` list becomes empty without disturbing sibling identity or focus. Both share `slider.ReasoningBarTotalHeight` (`60` DIP) with `ExecutionPanel`'s automatic-reasoning card so model switches never jump vertically.
- `ExecutionOptions.RenderLevel` and `ExecutionModel.RenderLevel` (`ExecutionLevelRenderer`, i.e., `func(ui.Reader[*ExecutionLevelContext])`) keep options-level custom renderers mounted across model and effort/speed/fast updates (per-model renderers key by `ExecutionModel.RenderLevelKey` or `ExecutionModel.ID`, and built-in sliders remount only on `ModelID` change) so pointer dragging survives live same-model parameter updates.
- Scoped `theme.WithReducedMotion`, window motion policy (`motion.Adopt`), and system reduced motion snap slider tracks and particle motion immediately without idle animation frames.

## Related & Next Hop

- Full AI message composer shell: [composer.md](composer.md)
- AI workflow and selection patterns: [patterns-code-and-ai.md](../patterns-code-and-ai.md)
