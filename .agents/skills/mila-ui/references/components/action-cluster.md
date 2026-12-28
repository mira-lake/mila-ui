---
packages: ["ui/actioncluster"]
---

# ActionCluster (`ui/actioncluster`)

Floating circular trigger button that expands into a fan, 90-degree corner quadrant, or straight line of secondary icon actions with liquid metaball adhesion.

## Use / Do Not Use

- Use `actioncluster.Cluster` for floating corner or inline radial tool palettes that expand secondary icon actions above content without shifting surrounding layout.
- Use `actioncluster.Options.Layout` (`actioncluster.LayoutAuto`, `actioncluster.LayoutFanUp`, `actioncluster.LayoutCornerTopLeft`, `actioncluster.LayoutLineLeft`) to match edge anchors or linear toolbars.
- Do not use for inline form actions or persistent button rows; use `ui/button` (`button.ActionGroup` or `button.MenuButton`) instead.
- Do not use for multi-level nested commands or rich text menus; use `ui/menu` (`menu.DropdownMenu` or `menu.ActionMenu`).

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/actioncluster`.
- Primary call: `actioncluster.Cluster(open, items, o)` (where `items` accepts any `ui.ListValue[actioncluster.Item]`: a static slice, `func() []actioncluster.Item`, or a reactive list signal/memo) with `actioncluster.Item`, `actioncluster.Options` (`Label` / `CloseLabel` `prop.Text`, `Icon` / `CloseIcon` `func() *ui.SVG`, `Layout`, `Size`, `Orbit`, `HoverOpen`, `OnSelect`), `actioncluster.Layout`, `actioncluster.Size` (`actioncluster.SizeSmall`, `actioncluster.SizeMedium`, `actioncluster.SizeLarge`), and `actioncluster.StatusTone` (`actioncluster.StatusNone`, `actioncluster.StatusSuccess`, `actioncluster.StatusInfo`, `actioncluster.StatusWarning`, `actioncluster.StatusDanger`).
- Forms: `ActionCluster-01..03` (liquid fan cluster, bottom-right corner cluster, corner stack and guard cluster).

## State, Identity & Host Ownership

- Key dynamic lists of clusters with `ui.For` using a stable cluster ID, and keep each `Item.ID` unique and stable within the cluster.
- Caller retains `open` (`*ui.Signal[bool]`); passing `open == nil` renders nothing and returns a zero `ui.Element`.
- No public `Close()` method exists on `ui/actioncluster`; unmount cleanup and focus restoration run automatically.
- The host owns all business side effects in `Options.OnSelect` and `Item.OnAction`.

## Key Contracts & Pitfalls

- In narrow viewports, actions can stagger along opposite edges near the trigger. Allow room for every required action since the cluster hides items that cannot fit safely.
- When an enabled item without `Item.KeepOpen` activates, `actioncluster.Cluster` calls `Set(false)` before invoking `Options.OnSelect` and `Item.OnAction`. A callback can cancel the pending focus return by reopening the cluster or moving focus elsewhere.
- During expansion, a press must start on the revealed part of an action within its final button. Arrow keys along a straight line follow its displayed direction, including after a layout flip.
- `Item.Shortcut` binds unmodified single ASCII letters or digits while expanded, suppresses shortcuts while text entry has focus, and skips disabled items or duplicate keys after the first enabled claimant.
- Disabling via native `.Disabled(...)` on the returned element or an ancestor closes any open expansion and blocks reopening, and reduced motion is configured via `theme.WithReducedMotion` or `motion.Adopt`; `Options.HoverOpen` opens after pointer dwell and retracts after leaving the cluster corridor unless toggled explicitly by click or keyboard.
- Always supply a descriptive `Item.Label`; it serves as both the accessible name and the hover/focus tooltip.
- `Item.KeepOpen` or `Item.Active` gives the item a checkbox role in the menu. `Item.Active` sets the accessible checked state. `Item.Status` dots occupy the lower trailing corner, clear of shortcut badges. `Item.Pulse` animates only visible indicators.

## Related & Next Hop

- Floating overlay patterns: [patterns-overlays.md](../patterns-overlays.md)
- Individual buttons and action groups: [button.md](button.md)
