---
packages: ["x/modelpicker"]
---

# Model Selector (`x/modelpicker`)

Unified AI model, provider, reasoning effort, execution speed, and permission posture selector combining experimental `modelpicker.Picker` or inline `modelpicker.Panel` with `modelpicker.ReasoningSlider` and `modelpicker.BasicSlider`.

## Use / Do Not Use

- Use `modelpicker.Picker` for a 28 DIP toolbar trigger capsule paired with an upward unified popover for provider filtering, searchable model selection, reasoning effort/speed, and permission mode.
- Use `modelpicker.Panel` when embedding the same unified panel directly inside a settings pane or drawer without a trigger button.
- Use `modelpicker.ReasoningLevelRenderer()` on `Model.RenderLevel` or `Options.RenderLevel` to swap the default neutral `modelpicker.BasicSlider` for the 24 DIP `modelpicker.ReasoningSlider` capsule.
- Do not use `x/modelpicker` when only a simple list of choices is needed; use `ui/picker` instead.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/x/modelpicker`.
- Primary calls: `modelpicker.Picker(state, o)`, `modelpicker.Panel(state, o, width)`, `modelpicker.ReasoningLevelRenderer()`, `modelpicker.UltrafastIcon()`, `modelpicker.ProviderFavorites`. `Options.Placement` sets the preferred `Picker` popover placement (default `surface.PlacementAboveEnd`), `Options.ShowPermissionInTrigger` displays non-warning/non-danger permission badges in the collapsed trigger, and `Options.OnSearchInput` receives the mounted `*ui.TextInputElement` search field.
- `modelpicker.BasicSlider(selected, levels, o)` and `modelpicker.ReasoningSlider(selected, levels, o)` take `selected *ui.Signal[string]` and `ui.ListValue[modelpicker.Level]`. `BasicSliderOptions` and `ReasoningSliderOptions` share `Label prop.Text`, `DefaultID prop.Text` and `OnChange`. The latter adds `Speed func() modelpicker.Speed` (`modelpicker.SpeedStandard`, `modelpicker.SpeedFast`, `modelpicker.SpeedUltrafast`). Both use `modelpicker.BarControlHeight`, `BarTrackHeight`, `BarGap`, `BarLabelHeight` and `BarTotalHeight`. Config uses `modelpicker.Options`, `modelpicker.State`, `modelpicker.Provider`, `modelpicker.Model`, `modelpicker.SpeedMode`, `modelpicker.Permission`, `modelpicker.PermissionTone`, `modelpicker.LevelContext`, `modelpicker.LevelRenderer`.
- Forms: `ModelPicker-01..ModelPicker-03` (Session Model Selector, Basic Reasoning Bar, Codex Ultra Reasoning Bar).

## State, Identity & Host Ownership

- Retain one `modelpicker.State` per mounted picker or panel per window. Both panic on nil state. Key sibling pickers, panels and sliders with `.Key(...)`.
- `State.Dismiss()` closes the popover and clears transient query/highlight state for reuse. Call `SetOpen` or `SetQuery` directly. After assigning `Open`, `Query` or `ActiveProvider`, call `Refresh()` because setters skip equal values.
- Pass live getters directly on `Options` (`Providers`, `Models`, `Permissions` as slice getters; `ProviderID`, `ModelID`, `LevelTitle`, `Effort`, `Speed`, `FastLabel`, `PermissionID`, `SearchPlaceholder` as `prop.Text`; `Fast` as `prop.Bool`) so built-in sliders remount only on `ModelID` changes and preserve active drags across same-model effort/speed/fast updates. Wrap in `ui.DynamicOn` to switch between non-nil `*State` owners, and pass a `modelpicker.LevelRenderer` (`func(ui.Reader[*modelpicker.LevelContext])`) on `Model.RenderLevel` (with optional `Model.RenderLevelKey` for per-model renderer identity) or `Options.RenderLevel` for a persistent custom level control that reads live `LevelContext` fields reactively.
- Host owns provider/model catalogs (`Options.Providers`, `Options.Models`), favorites (`OnToggleFavorite`), active selection (`ProviderID`, `ModelID`, `Effort`, `Speed`, `Fast`, `PermissionID`), and backend execution policies. Disable via native `Element.Disabled` on the returned element or an ancestor.
- Set `Options.OnOpenModelSettings` to show a shortcut beside search. The picker closes before the callback. An inline panel stays mounted. The host handles navigation.

## Key Contracts & Pitfalls

- Search results keep the name, source and capacity on one line when they fit. On crowded rows the source and capacity move below the name. The list keeps its height during filtering.
- `Options.ProviderID` takes precedence over `State.ActiveProvider`, falling back to the selected model's provider and rail defaults.
- `modelpicker.ReasoningSliderOptions.Speed` (`func() modelpicker.Speed` returning `SpeedStandard`, `SpeedFast`, or `SpeedUltrafast`) is independent of the selected reasoning effort stop; in `modelpicker.Options`, a true `Fast` (`prop.Bool`) with `SpeedStandard` promotes effective speed to `SpeedFast`.
- Both bars accept `DefaultID` to mark the default when another valid stop is selected. The compact readout omits this marker. Both bars return `ui.Element{}` for static empty levels and hide on dynamic empty lists, preserving sibling identity and focus. They share `modelpicker.BarTotalHeight` (60 DIP) with the automatic-reasoning card.
- `Model.DefaultEffort` marks the default label with a dot when another valid level is active. It never changes `Effort`.
- `Options.RenderLevel` and `Model.RenderLevel` (`LevelRenderer`, i.e., `func(ui.Reader[*LevelContext])`) keep options-level custom renderers mounted across model and effort/speed/fast updates (per-model renderers key by `Model.RenderLevelKey` or `Model.ID`, and built-in sliders remount only on `ModelID` change) so pointer dragging survives live same-model parameter updates.
- Scoped `theme.WithReducedMotion`, window motion policy (`motion.Adopt`), and system reduced motion snap slider tracks and particle motion immediately without idle animation frames.

## Related & Next Hop

- Full AI message composer shell: [composer.md](composer.md)
- AI workflow and selection patterns: [patterns-code-and-ai.md](../patterns-code-and-ai.md)
