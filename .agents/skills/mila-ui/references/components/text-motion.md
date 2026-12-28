---
packages: ["ui/motion"]
---

# Text Motion (`ui/motion`)

Native text animation primitives (`BlurOutUp`, `TextShimmer`, `TextSwap` / `TextSwapController.Render`, `NumericText` / `ApplyNumeric`) alongside shared motion policy (`Policy`, `Adopt`, `PolicyOf`, `Reduced`, `PaceOf`, `PanelReveal`, `ApplyRowMotion`, `ApplyTableRowMotion`).

## Use / Do Not Use

- Use `motion.BlurOutUp` for calm blur-and-rise headline reveals/updates, `motion.TextShimmer` for busy status sweeps (e.g., `"Thinking…"`), `motion.TextSwap` for stable-width status label handoffs, and `motion.NumericText` / `motion.ApplyNumeric` for rolling tabular figures.
- Use `motion.NewTextSwap(owner, text, o)` and `TextSwapController.Render(o)` for a composite control with a separate label surface that needs `Visible`, `Suppress`, `Cancel`, or `AllowEnterFromHidden` gating.
- Do not split multilingual strings on ASCII spaces to animate words manually; `BlurOutUpStaggered` handles Latin words and CJK/emoji graphemes automatically.
- Do not use `ui/motion` text primitives to replace domain-owned streaming or concealment controls (`ui/markdown`, `x/working`, `ui/spoiler`).

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/motion`.
- Text primitives: `motion.BlurOutUp(text, o)` (`BlurOutUpOptions` with `Distance`, `Stagger` overriding per-segment delay when `> 0`, `BlurOutUpStaggered`, `BlurOutUpWhole`, `BlurOutUpGrapheme`), `motion.TextShimmer(text, o)` (`TextShimmerOptions` with `Started`, `Spread`, `ShimmerPeriodDefault`, `ShimmerPeriodFast`), `motion.TextSwap(text, o)` (`TextSwapOptions` with `Shift`, `TextSwapUp`, `TextSwapDown`), `motion.NewTextSwap(owner, text, o)` / `TextSwapController.Render(o)` (`TextSwapController`, `TextSwapStepOptions` with `Shift`), `motion.NumericText(text, value, o)` / `motion.ApplyNumeric(el, value, o)` (`NumericOptions` with `Animation`, `NumericDefault`, `NumericCompact`, `NumericMetric`).
- Signal vs static inputs: `text` accepts any `ui.StringValue` (`string`, `func() string`, `*ui.Signal[string]`, or `*ui.Memo[string]`), `value` accepts `ui.FloatValue`, `BlurOutUpOptions.Key` is `func() any`, `TextShimmerOptions.Active` and `TextSwapStepOptions.{Visible,Suppress,AllowEnterFromHidden,Cancel}` use `prop.Bool`, and `Color`/`BaseColor`/`HighlightColor` use `func() style.Color`. Configure reduced motion via `theme.WithReducedMotion` or `motion.Adopt`.
- Shared helpers: `motion.Reduced()`, `motion.PaceOf(cadence)`, `motion.PaceFor(policy, cadence, windowActive)`, `motion.RequestFrame(p, pace)`, `motion.Adopt(policy)`, `motion.PolicyOf()`, `motion.ApplyRowMotion(list, reduce)`, `motion.ApplyTableRowMotion(table, reduce)`, `motion.PanelReveal(open, o, body)`.
- Forms: `TextMotion-01` (live comparison of `BlurOutUp`, `TextShimmer`, `TextSwap`, and `NumericText`).

## State, Identity & Host Ownership

- Keep the text owner mounted and bind changing text, keys, and numbers to signals or reactive getters so transitions compare against the previous value in place; key dynamic lists via `ui.For`.
- `BlurOutUpOptions.Key` identifies a presentation revision (`NaN` normalizes to a stable sentinel). Mount `motion.TextSwapController` on a persistent `owner` outside `ui.Show` so it tracks updates while hidden, and call `TextSwapController.WatchDisabled(owner)` when ancestor disablement should settle active swaps.
- No public `Close()` method exists on `ui/motion` (`TextSwapController`, `PanelRevealController`); settled animations schedule zero idle frames and clean up automatically via `ui.OnCleanup`.
- The host owns the underlying status strings, numeric values, and scoped `theme.WithReducedMotion` / `motion.Adopt` policy.

## Key Contracts & Pitfalls

- When text or a replay key reads a pending `ui.Async`, `RevealOnMount` applies to the first readable pair. `NumericText` displays the first readable text and value together without rolling.
- `BlurOutUpOptions.RevealOnMount` defaults to `false` (initial mount settles immediately); set `RevealOnMount: true` to animate on first appearance into view, and supply a changing `Key` getter to replay identical text. `BlurOutUpStaggered` and `BlurOutUpGrapheme` animate per-segment opacity via `ui.Spans` (`28 ms` default stagger, capped at `240 ms`), preserving shaping, RTL, selection, and accessibility; `BlurOutUpWhole` animates one `ui.Text` node (`560 ms` `EaseOutExpo`, `10 DIP` rise, `6 DIP` blur).
- Set typography and colors on `TextShimmerOptions` (`BaseColor`, `HighlightColor`, `Font`, `FontSize`, `FontWeight`, `TextAlign`, `SingleLine`, `Ellipsis`) rather than chaining text modifiers afterwards so measurement and painted sheen stay aligned; when the theme has no `Font`, set `Font` explicitly to match a family inherited from a styled ancestor (`Padding`, `BorderWidth`, and `Width` chain safely on the returned wrapper). Inactive, offscreen, disabled, or reduced-motion states schedule zero frames; overflowing RTL single-line text or explicit line breaks fall back cleanly to static native text.
- `TextSwap` anchors container width to `max(old, new)` across active swaps and marks exiting ghost layers `PassThrough`, `IgnoreInput`, `Unselectable`, and `AccessHidden(true)` so neighboring controls never shift or double-announce.
- `NumericText` and `ApplyNumeric` enable `"tnum"` by default (set `InheritFontFeatures: true` to opt out); `NumericText` rolls differing right-aligned digits directionally (`RollUpOnly: true` forces upward rolls), ignores non-finite values (`NaN`/`Inf`), and synchronizes formatting-only changes with equal finite `value` immediately unless `AnimateFormatChanges: true`. Text updates that arrive within the animation interval of a value change belong to that roll. `ApplyNumeric` replaces any `Draw` handler on the element, and chaining `Draw` afterwards drops its disabled-state and format handling; use `NumericText` when you need your own `Draw`.

## Related & Next Hop

- Motion tokens and cadence policies: [theme-and-tokens.md](../theme-and-tokens.md)
- Tool-call status swaps: [tool-call.md](tool-call.md)
