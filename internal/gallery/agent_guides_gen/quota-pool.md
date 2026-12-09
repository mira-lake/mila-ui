---
packages: ["ui/quotapool"]
---

# Quota Pool (`ui/quotapool`)

Compact subscription quota pool indicators, scrollable 52 DIP vertical navigation rail, and anchored multi-window detail cards showing remaining/used capacity and cycle reset pace.

## Use / Do Not Use

- Use `quotapool.Rail` with a retained `quotapool.RailState` when mounting multiple provider pools in a narrow sidebar with click/hover detail popovers.
- Use `quotapool.Indicator` or `quotapool.DetailCard` independently when embedding a single pool icon or inline quota breakdown card inside settings or dashboards.
- Do not confuse `Pool.PrimaryUnknown: true` (or `math.NaN()`) with `0%` remaining; unknown telemetry draws a dashed outline rather than an alert meniscus.
- Do not forget to store `DetailCardOptions.OnDisplayModeChange` / `RailOptions.OnDisplayModeChange` updates back in host state; `DetailCard` does not retain `DisplayMode` internally.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/quotapool`.
- Primary calls: `quotapool.Rail(c, &railState, pools, railOpts)`, `quotapool.Indicator(c, pool, indOpts)`, `quotapool.DetailCard(c, pool, cardOpts)`.
- State & types: `quotapool.RailState` (`RailState.Open`, `RailState.Dismiss`, `RailState.Close`), `quotapool.Pool`, `quotapool.Group`, `quotapool.Window`, `quotapool.Variant` (`quotapool.VariantSubmergedLogo`, `quotapool.VariantCornerBadge`), `quotapool.DisplayMode` (`quotapool.DisplayUsed`, `quotapool.DisplayRemaining`).
- Forms: `QuotaPool-01..QuotaPool-04` (corner badge variant, submerged wave logo variant, 52 DIP rail & detail popover, workbench rail with display-mode and hover preferences).

## State, Identity & Host Ownership

- Key `quotapool.Rail`, `quotapool.Indicator`, and `quotapool.DetailCard` with `c.Key(...)`, and give each `Pool`, `Group`, and `Window` a unique `ID`.
- Retain one `quotapool.RailState` per rail and window, and call `RailState.Close()` when disposing the rail owner or window to dismiss its detail popover and reset transient hover timers. Passing `nil` `*quotapool.RailState` to `quotapool.Rail` falls back to element-local state. The state is reusable.
- Host owns telemetry polling (`OnRefresh`), `Pool.Refreshing`, local persistence of the Used/Remaining `DisplayMode` preference across `OnDisplayModeChange` (so reopening cards or restarting the app preserves the user's choice), and footer actions (`RenderCardFooter` / `RenderFooter`).

## Key Contracts & Pitfalls

- `VariantSubmergedLogo` (default) renders a full 360-degree outer ring and splits the centered provider icon along the live liquid wave; `VariantCornerBadge` carves an upper-right arc cutout for the provider badge.
- Compact pool basins always reflect remaining capacity (`Pool.Primary`, `Pool.Secondary`), whereas `DetailCard` defaults to `quotapool.DisplayUsed` (`100 - Remaining`) unless switched to `quotapool.DisplayRemaining`; when a cycle `Reference` marker is present, hovering the elapsed-cycle tick shows its dedicated elapsed-cycle tooltip.
- Healthy pools stay neutral smoked-glass until crossing `WarnAt` (default `25%`, amber) or `DangerAt` (default `10%`, coral red); overrides must be in `(0, 100]`. Other values use defaults.
- In `quotapool.Rail`, clicking opens a pool card and hovering neighbors switches immediately; setting `RailOptions.OpenOnHover: true` also opens on initial hover. `IndicatorOptions.Disabled` (or `Pool.Disabled`) disables interactive and non-interactive indicators and settles animations immediately.

## Layout & Sizing

- Give `quotapool.Rail` a bounded height. In a vertical `ui.Column` with siblings, use `Rail(...).Grow(1).MinHeight(0)` to take the remaining height, or place it in a fixed-height container. Overflowing pools scroll within that height.

## Related & Next Hop

- Capacity bars and usage meters: [patterns-data.md](../patterns-data.md)
- Semantic warning and danger tokens: [theme-and-tokens.md](../theme-and-tokens.md)
