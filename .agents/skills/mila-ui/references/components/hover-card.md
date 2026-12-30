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
- `hovercard.HoverCard(anchor, o, content)` takes `hovercard.Options` and returns a `ui.Reader[ui.Element]` for the open panel; dynamic option fields use `prop.Text` (`Label`) and `prop.Bool` (`Disabled`, `Hovered`) directly, and reduced motion follows `theme.WithReducedMotion` and system preferences. Use `hovercard.Summary(o)` with `hovercard.SummaryOptions` (`Icon`, `IconColor`, `Leading`, `Title`, `Subtitle`, `Status`, `Body`, `Extra`, `Metrics`, `Footer` as `prop.Text` where applicable) for structured read-only content.
- State, options & timing constants: `hovercard.Scope`, `hovercard.Options` (including `Hovered prop.Bool` for composite rows and `CloseDelay` overriding `DefaultCloseDelay` with negative closing immediately), `hovercard.SummaryOptions`, `hovercard.Metric`, `hovercard.Placement` (`hovercard.PlacementAuto`, `hovercard.BottomStart`, `hovercard.Bottom`, `hovercard.BottomEnd`, `hovercard.TopStart`, `hovercard.Top`, `hovercard.TopEnd`, `hovercard.EndStart`, `hovercard.End`, `hovercard.StartStart`, `hovercard.Start`), `hovercard.DefaultOpenDelay`, `hovercard.SlowOpenDelay`, `hovercard.SlowWarmDelay`, `hovercard.DefaultCloseDelay`, `hovercard.DefaultWarmWindow`, and `hovercard.DefaultWarmDelay`.
- Forms: `HoverCard-01..03` (inline reference preview, scoped list preview with warm handoff, placement and scrollable preview).

## State, Identity & Host Ownership

- Call `hovercard.HoverCard(anchor, o, content)` immediately after creating `anchor`; in dynamic lists, key each row or trigger with `ui.For` using a stable item ID.
- Retain one `hovercard.Scope` per window, list, or document region on the host view model (zero value is ready; never store in package-global state) to coordinate sibling exclusivity and warm handoff. Read `Scope.Open()` and `Scope.ActiveID()` reactively inside bindings or memos.
- No public `Close()` method exists on `ui/hovercard`. Call `Scope.Dismiss()` to immediately close any open card, cancel pending hover timers, and clear the warm handoff window while keeping the scope reusable.
- `OnOpenChange(true)` precedes panel publication. If the callback disables the card or transfers ownership, it receives `false` even if no content was built. On close the reader clears immediately. Reopening during fade-out can reuse the mounted panel.
- The host owns navigation clicks on `anchor` and any interactive actions inside `content`.

## Key Contracts & Pitfalls

- Touch-only devices without hover pointers skip hover opening so tapping `anchor` performs its primary click or link action directly.
- Default read-only cards use `ui.RoleTooltip` with `KeepFocus` and expose card copy via `DescribedBy` (when `Options.Label` is empty); `hovercard.Summary` keeps text selectable without moving keyboard focus.
- With `Options.Interactive: true`, the card uses `ui.RoleDialog` without `KeepFocus` or `DescribedBy` and returns focus to `anchor` when Escape dismisses the card. The card stays open after the pointer leaves while focus remains in the panel or in a popup belonging to a click-triggered help tip, a plain Select, `TreeSelect`, `TreeMultiSelect`, a picker with popup search, or a DropdownMenu built directly in the card’s content.
- Container anchors detect ancestor and self `Disabled` state automatically, while directly disabled leaf `ui.Text` anchors must pass `Options.Disabled` (or wrap the text in a container).
- `Options.Width` defaults to `320` DIP, `Options.MaxHeight` to `340` DIP (engaging internal scroll), and `Options.Offset` to `6` DIP; set `Options.WarmWindow < 0` to disable warm handoff even when sharing a `*hovercard.Scope`.

## Related & Next Hop

- Overlay patterns and hover scopes: [patterns-overlays.md](../patterns-overlays.md)
- Contextual help triggers using `hovercard.Scope`: [helptip.md](helptip.md)
