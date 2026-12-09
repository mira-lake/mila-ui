---
packages: ["ui/surface"]
---

# Surface (`ui/surface`)

Shared themed overlay, banner, and card primitives (`Surface`, `Dialog`, `AlertDialog`, `Drawer`, `Popover`, `PopoverWith`, `StylePopover`, `PanelHeader`, `Banner`, `Card`, `InfoCard`) wrapping MyGo `DialogBase` and `PopoverBase`.

## Use / Do Not Use

- Use `surface.Dialog` / `surface.AlertDialog` for short modal tasks and confirmations, `surface.Drawer` for edge-anchored reading/editing panels, and `surface.Surface` for fixed-height modals or legacy drawers.
- Use `surface.Popover` / `surface.PopoverWith` (or `surface.StylePopover` on a custom `ui.PopoverBase`) for nonmodal anchored content, and `surface.Card` / `surface.InfoCard` / `surface.PanelHeader` for shared surface chrome.
- Do not use `surface.Popover` for passive text-only hints; use native `Element.Tooltip` or `ui/helptip`.
- Do not retain build-scoped `ui.Element` values or trigger I/O inside `PanelHeaderOptions.Actions` or slot closures.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/surface`.
- Modal surfaces: `surface.Surface(c, open, o, header, body, footer, scroll...)`, `surface.Dialog(c, open, o, body, actions, scroll...)`, `surface.AlertDialog(c, open, o, body, actions, scroll...)`, `surface.Drawer(c, open, o, body, actions, scroll...)`, `surface.PanelHeader(c, o)`.
- Popovers, banners & cards: `surface.Popover(c, anchor, open, body)`, `surface.PopoverWith(c, anchor, open, o, body)`, `surface.StylePopover(c, panel)`, `surface.Banner(c, o)`, `surface.Card(c, kind)`, `surface.InfoCard(c)`.
- Key types & enums: `surface.Options`, `surface.DialogOptions`, `surface.DrawerOptions`, `surface.DrawerSide` (`surface.DrawerRight`, `surface.DrawerLeft`), `surface.PopoverOptions`, `surface.Placement` (`surface.PlacementAuto`, `surface.PlacementBelowStart`, `surface.PlacementBelowEnd`, `surface.PlacementAboveStart`, `surface.PlacementAboveEnd`), `surface.PanelHeaderOptions`, `surface.BannerOptions`, `surface.BannerTone` (`surface.BannerNeutral`, `surface.BannerInfo`, `surface.BannerWarning`, `surface.BannerDanger`, `surface.BannerSuccess`), `surface.CardKind` (`surface.CardInfo`, `surface.CardMedia`, `surface.CardRequest`, `surface.CardQuestion`).
- Forms: no standalone Gallery form; consumed across overlays, dialogs, drawers, floating panels, and cards.

## State, Identity & Host Ownership

- Key every overlay, popover, and card with `c.Key(...)` tied to the owning object; keep `*open` (`*bool`), drafts, and optional `*ui.ScrollState` on the window model.
- No public `Close()` method exists on `ui/surface`; native backdrop clicks, `Escape`, and unmount automatically drive modal dismissal and focus return.
- The host owns submission, confirmation, cancellation side effects, and clearing descendant open flags when discarding local overlay state.

## Key Contracts & Pitfalls

- `surface.Surface` keeps one `DialogBase` construction path across window resizes; `Options.Drawer` fills the viewport below 720 DIP (wide drawers default to 460 DIP), `Options.Expanded` fills the viewport at any width, and `DrawerOptions.ReduceMotion` snaps drawer slide/fade transitions alongside system reduced motion.
- `surface.PopoverWith` sizes upward placements (`PlacementAboveStart`, `PlacementAboveEnd`) against space above the anchor when at least 80 DIP is available (otherwise the larger side), resolves width as `PopoverOptions.MatchAnchorWidth` > `PopoverOptions.Width` > `PopoverOptions.AutoWidth` (default 340 DIP), skips the outer scroll wrapper when `PopoverOptions.NoScroll` is set, and tracks live anchor bounds without idle rebuilds.
- In `PanelHeaderOptions`, nil `OnExpand` or `OnClose` callbacks omit their buttons; `Title` is a real button that reveals its full text in a popover when truncated and shrinks before controls. In `BannerOptions`, `Flush` removes outer padding/radius, `HideIcon` suppresses the leading tone icon, and `Wrap` wraps body copy across lines.
- In OLED pure black, `CardInfo`, `CardMedia`, and `CardRequest` apply a uniform quiet 1-DIP perimeter border with zero shadow, while `CardQuestion` stays borderless; `StylePopover` applies full theme borders without shadows.

## Related & Next Hop

- Overlay ownership, dismissal, and layer order: [patterns-overlays.md](../patterns-overlays.md)
- Contextual help triggers anchored with popovers: [helptip.md](helptip.md)
- Semantic tokens and OLED surface behavior: [theme-and-tokens.md](../theme-and-tokens.md)
