---
packages: ["ui/hovercard"]
---

# HoverCard (`ui/hovercard`)

Anchored hover- and focus-triggered rich preview overlay (`HoverCard`) with structured `Summary` layouts and shared `Scope` coordination for single-open exclusivity and warm handoff.

## Use / Do Not Use

- Use `hovercard.HoverCard` paired with `hovercard.Summary` for structured previews of files, sessions, links, or inline references without stealing keyboard focus or hijacking trigger clicks.
- Use `Options.Interactive: true` only when a deliberate hover card hosts a small clickable action (such as opening a detail drawer); keep default previews read-only.
- Do not use for short one-line labels; use `ui.Element.Tooltip`.
- Do not use for multi-field forms, filters, or click-toggled panels; use `surface.PopoverWith` or `floatingpanel.Panel` ([floating-panel.md](floating-panel.md)).

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/hovercard`.
- Primary calls: `hovercard.HoverCard(c, anchor, o, content)` and `hovercard.Summary(c, o)`.
- State, options & timing constants: `hovercard.Scope`, `hovercard.Options`, `hovercard.SummaryOptions`, `hovercard.Metric`, `hovercard.Placement` (zero value `hovercard.PlacementAuto`, resolving to `hovercard.BottomStart` in `hovercard` and `hovercard.EndStart` in `sidebar`; plus `hovercard.BottomStart`, `hovercard.Bottom`, `hovercard.BottomEnd`, `hovercard.TopStart`, `hovercard.Top`, `hovercard.TopEnd`, `hovercard.EndStart`, `hovercard.End`, `hovercard.StartStart`, `hovercard.Start`), `hovercard.DefaultOpenDelay`, `hovercard.SlowOpenDelay`, `hovercard.SlowWarmDelay`, `hovercard.DefaultCloseDelay`, `hovercard.DefaultWarmWindow`, and `hovercard.DefaultWarmDelay`.
- Forms: `HoverCard-01..03` (inline reference preview, scoped list preview with warm handoff, placement and scrollable preview).

## State, Identity & Host Ownership

- Key the trigger `anchor` element with `c.Key(...)` and call `hovercard.HoverCard` immediately after building `anchor`.
- Retain one `hovercard.Scope` per window, list, or document region on the host view model (zero value is ready; never store in package-global state) to coordinate sibling exclusivity and warm handoff.
- Call `Scope.Close` when retiring the owning container or dismissing active previews programmatically; it immediately closes any open card, cancels pending hover timers, and clears the warm handoff window.
- The host owns navigation clicks on `anchor` and any interactive actions inside `content`.

## Key Contracts & Pitfalls

- Touch-only devices without hover pointers skip hover opening so tapping `anchor` performs its primary click or link action directly.
- Default read-only cards use `RoleTooltip` with `KeepFocus` and expose card copy via `DescribedBy` (when `Options.Label` is empty); `hovercard.Summary` keeps text selectable without moving keyboard focus.
- Setting `Options.Interactive: true` switches to `RoleDialog` without `KeepFocus`/`DescribedBy`, stays open while focus remains inside the panel, and returns focus to `anchor` on `Escape`.
- `Options.Width` defaults to `320` DIP, `Options.MaxHeight` to `340` DIP (engaging internal scroll), and `Options.Offset` to `6` DIP; set `Options.WarmWindow < 0` to disable warm handoff even when sharing a `*hovercard.Scope`.

## Related & Next Hop

- Overlay patterns and hover scopes: [patterns-overlays.md](../patterns-overlays.md)
- Contextual help triggers using `hovercard.Scope`: [helptip.md](helptip.md)
