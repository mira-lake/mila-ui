---
packages: ["x/quotapool"]
---

# Quota Pool (`x/quotapool`)

Experimental compact subscription quota pool indicators, scrollable 52 DIP vertical navigation rail, and anchored multi-window detail cards showing remaining/used capacity and cycle reset pace.

## Use / Do Not Use

- Use `quotapool.Rail` with a retained `quotapool.RailState` when mounting multiple provider pools in a narrow sidebar with click/hover detail popovers.
- Use `quotapool.Indicator` or `quotapool.DetailCard` independently when embedding a single pool icon or inline quota breakdown card inside settings or dashboards.
- Do not confuse `Pool.PrimaryUnknown: true` (or `math.NaN()`) with `0%` remaining; unknown telemetry draws a dashed outline rather than an alert meniscus.
- Do not forget to store `DetailCardOptions.OnDisplayModeChange` / `RailOptions.OnDisplayModeChange` updates back in host state; `DetailCard` does not retain `DisplayMode` internally.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/x/quotapool` (experimental `x/*` package).
- Primary calls: `quotapool.Rail(&railState, pools, railOpts)` (accepting `ui.ListValue` of `Pool`: `[]Pool`, `func() []Pool`, `*ui.Signal[[]Pool]`, `*ui.Memo[[]Pool]`, or `*ui.Async[[]Pool]`), `quotapool.Indicator(pool, indOpts)` and `quotapool.DetailCard(pool, cardOpts)` (both accepting `func() Pool`).
- State & types: `quotapool.RailState` (`RailState.Scroll`, `RailState.OpenID`, `RailState.Pinned`, `RailState.Open`, `RailState.SetOpen`, `RailState.Dismiss`, `RailState.Reset`), `quotapool.Pool`, `quotapool.Group`, `quotapool.Window`, `quotapool.Variant` (`quotapool.VariantSubmergedLogo`, `quotapool.VariantCornerBadge`), `quotapool.DisplayMode` (`quotapool.DisplayUsed`, `quotapool.DisplayRemaining`), `quotapool.RailOptions` (`DisplayMode` as `func() DisplayMode`, `RenderCardFooter` as `func(ui.Reader[Pool])`, structural fields `Width`, `Horizontal`, `Variant`, `PoolSize`, `Gap`, `HidePercent`, `AlignBottom`, `OpenOnHover`, `CardWidth`, `CardMaxHeight`), `quotapool.IndicatorOptions` (`Variant`, `Size`, `HidePercent`, `Selected prop.Bool`, `Interactive`, `OnClick`), `quotapool.DetailCardOptions` (`DisplayMode` as `func() DisplayMode`, `RenderFooter` as `func(ui.Reader[Pool])`, `Width`, `MaxHeight`, `ShowClose`, `OnClose`). Disable via native `Element.Disabled` on the returned element or an ancestor (or `Pool.Disabled` per pool), control reduced motion via `theme.WithReducedMotion` or `motion.Adopt`, and wrap in `ui.DynamicOn` to swap `*RailState` owners or structural options.
- Forms: `QuotaPool-01..QuotaPool-04` (corner badge variant, submerged wave logo variant, 52 DIP rail & detail popover, workbench rail with display-mode and hover preferences).

## State, Identity & Host Ownership

- Give each `Pool`, `Group`, and `Window` a unique, stable `ID` (empty or duplicate IDs degrade safely to distinct internal keys).
- No public `Close()` method exists on `x/quotapool`. Retain one `quotapool.RailState` per rail and window; call `RailState.Dismiss()` to close the detail card without freezing rail motion/scroll, or `RailState.Reset()` to dismiss the card, stop scroll momentum, settle motion, and drop transient timers. Passing `nil` `*quotapool.RailState` falls back to mount-local state; wrap `quotapool.Rail` in `ui.DynamicOn` to switch between retained state owners. The state is reusable.
- Host owns telemetry polling (`OnRefresh`), `Pool.Refreshing`, local persistence of the Used/Remaining `DisplayMode` preference across `OnDisplayModeChange` (so reopening cards or restarting the app preserves the user's choice), and footer actions (`RenderCardFooter` / `RenderFooter` receive a `ui.Reader[Pool]` — read the live pool inside reactive closures and peek it inside event handlers).

## Key Contracts & Pitfalls

- `VariantSubmergedLogo` (default) renders a full 360-degree outer ring and splits the centered provider icon along the live liquid wave; `VariantCornerBadge` carves an upper-right arc cutout for the provider badge.
- Set `quotapool.Window.ResetsAt` once per observation. If any window has a reset time, missing and expired times show a dash. Hover or press the dash to distinguish a missing time from an expired timestamp. Known times also support keyboard focus. The countdown updates locally without invoking `OnRefresh` or changing quota. Pass the update caption once in `quotapool.Pool.Updated`.
- The rail shows remaining capacity. Use `quotapool.Group.Title` to identify the model family and `quotapool.Window.Detail` to label the rows that supply the rail reading and outer ring. The host supplies this mapping.
- The detail card defaults to `quotapool.DisplayUsed` (`100 - Remaining`). Switching to `quotapool.DisplayRemaining` changes the bar's scale. Hover the tick for `quotapool.Window.Elapsed` to read the fraction of the cycle that has elapsed.
- Healthy pools stay neutral smoked-glass until crossing `WarnAt` (default `25%`, amber) or `DangerAt` (default `10%`, coral red); overrides must be in `(0, 100]`. Other values use defaults.
- In `quotapool.Rail`, clicking opens a pool card and hovering neighbors switches immediately; setting `RailOptions.OpenOnHover: true` also opens on initial hover. Native `Element.Disabled` (or `Pool.Disabled`) disables interactive and non-interactive indicators and settles animations immediately.

## Layout & Sizing

- Give `quotapool.Rail` a bounded height along its scroll axis (or width when `Horizontal: true`). In a vertical `ui.Column` with siblings, style the rail or its wrapper with `.Style(s.Height(0), s.Grow(1), s.MinHeight(0))` to take the remaining height, or place it in a fixed-height container. Overflowing pools scroll within that height.

## Related & Next Hop

- Capacity bars and usage meters: [patterns-data.md](../patterns-data.md)
- Semantic warning and danger tokens: [theme-and-tokens.md](../theme-and-tokens.md)
