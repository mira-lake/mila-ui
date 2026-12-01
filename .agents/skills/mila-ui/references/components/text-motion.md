---
packages: ["ui/motion"]
---

# Text Motion (`ui/motion`)

Native text animation primitives (`BlurOutUp`, `TextShimmer`, `TextSwap` / `RenderTextSwap`, `NumericText` / `ApplyNumeric`) alongside shared motion policy (`Policy`, `Adopt`, `Reduced`, `PaceOf`, `PanelReveal`, `SetRowMotion`).

## Use / Do Not Use

- Use `motion.BlurOutUp` for calm blur-and-rise headline reveals/updates, `motion.TextShimmer` for busy status sweeps (e.g., `"Thinking..."`), `motion.TextSwap` for stable-width status label handoffs, and `motion.NumericText` / `motion.ApplyNumeric` for rolling tabular figures.
- Use `motion.TextSwapState` via `ui.Local` + `TextSwapState.Step` + `motion.RenderTextSwap` when a composite control must gate or suppress label transitions across visibility changes.
- Do not split multilingual strings on ASCII spaces to animate words manually; `BlurOutUpStaggered` handles Latin words and CJK/emoji graphemes automatically.
- Do not use `ui/motion` text primitives to replace domain-owned streaming or concealment controls (`ui/markdown`, `ui/working`, `ui/spoiler`).

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/motion`.
- Text primitives: `motion.BlurOutUp(c, text, o)` (`BlurOutUpOptions`, `BlurOutUpStaggered`, `BlurOutUpWhole`, `BlurOutUpGrapheme`), `motion.TextShimmer(c, text, o)` (`TextShimmerOptions`, `ShimmerPeriodDefault`), `motion.TextSwap(c, text, o)` (`TextSwapOptions`, `TextSwapUp`, `TextSwapDown`), `motion.RenderTextSwap(c, frame, text, o)` (`TextSwapState`, `TextSwapStepOptions`), `motion.NumericText(c, text, value, o)` / `motion.ApplyNumeric(c, el, value, o)` (`NumericOptions`, `NumericDefault`, `NumericCompact`, `NumericMetric`).
- Shared helpers: `motion.Reduced(c, local)`, `motion.PaceOf(c, cadence)`, `motion.Adopt(c, policy)`, `motion.PolicyOf(c)`, `motion.SetRowMotion(state, reduced)`, `motion.PanelReveal(c, open, o, body)`.
- Forms: `TextMotion-01` (live comparison of `BlurOutUp`, `TextShimmer`, `TextSwap`, and `NumericText`).

## State, Identity & Host Ownership

- Key every `motion.BlurOutUp`, `motion.TextShimmer`, `motion.TextSwap`, `motion.RenderTextSwap`, and `motion.NumericText` call with `c.Key(...)` so transition baselines persist across rebuilds.
- `BlurOutUpOptions.Key` must be comparable and reflexive (`NaN` normalizes to a sentinel); store `motion.TextSwapState` via `ui.Local` on a stable parent element that survives child branch swaps.
- No public `Close()` method exists on `ui/motion` (`TextSwapState`, `PanelRevealState`); settled animations schedule zero idle frames and retire automatically.
- The host owns the underlying status strings, numeric values, and `ReduceMotion` overrides.

## Key Contracts & Pitfalls

- `BlurOutUpOptions.RevealOnMount` defaults to `false` (initial mount settles immediately); set `RevealOnMount: true` to animate on first appearance, and supply comparable `Key` values to replay identical text.
- Set typography and colors on `TextShimmerOptions` (`BaseColor`, `HighlightColor`, `FontSize`, `FontWeight`, `SingleLine`) rather than chaining text modifiers afterwards so measurement and painted sheen stay aligned; inactive, offscreen, disabled, or `ReduceMotion` states schedule zero frames.
- `TextSwap` anchors container width to `max(old, new)` and marks exiting text `AccessHidden(true)` so neighboring controls never shift or double-announce.
- `NumericText` enables `"tnum"` by default (set `InheritFontFeatures: true` to opt out) and rolls changing values directionally unless `RollUpOnly: true`.

## SDK Differences

- Enhanced SDK builds animate `BlurOutUpStaggered` and `BlurOutUpGrapheme` per Unicode segment in paint-only frames; official MyGo v0.10.0 builds degrade `BlurOutUp` smoothly to single-element motion (`BlurOutUpWhole`), and `TextShimmer` falls back to static `ui.Text` on overflowing single-line ellipsis or explicit line breaks.

## Related & Next Hop

- Motion tokens and cadence policies: [theme-and-tokens.md](../theme-and-tokens.md)
- Tool-call status swaps: [tool-call.md](tool-call.md)
