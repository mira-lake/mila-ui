---
packages: ["ui/breadcrumb"]
---

# Breadcrumb (`ui/breadcrumb`)

Hierarchical path navigation trail with native links, ancestor dropdown menus, overflow folding, and localized separators.

## Use / Do Not Use

- Use `breadcrumb.Breadcrumb` to display the current location inside a deep folder, workspace, or settings hierarchy and jump to parent levels.
- Use `Item.Children` on ancestor nodes when users need to switch among sibling destinations directly from a trail segment.
- Do not use for linear multi-step workflows or wizard progress; use `ui/stepper`.
- Do not use for browser history back/forward stacks or primary sidebar navigation; use `ui/sidebar`.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/breadcrumb`.
- Primary call: `breadcrumb.Breadcrumb(c, items, o)` with `breadcrumb.Item` and `breadcrumb.Options`.
- Forms: `Breadcrumb-01..05` (basic path trail, custom text separator, icon items, ancestor dropdown menus, collapsed overflow menu via `Options.MaxItems`).

## State, Identity & Host Ownership

- Key `breadcrumb.Breadcrumb` with `c.Key(...)` when sibling layout can reorder, and give every `Item` a stable, non-empty, unique `Item.ID` (and unique IDs within each `Item.Children` menu).
- No caller-retained state struct or public `Close()` method exists on `ui/breadcrumb`; only the currently open menu ID is kept locally across builds.
- The host owns the path slice, destination URLs, and navigation routing when links or menu items activate.

## Key Contracts & Pitfalls

- The final element in `items` is always rendered as non-interactive current-page text, even if `Item.URL` is populated.
- Setting `Item.Children` turns an ancestor into a native menu of destinations instead of a direct link to `Item.URL`.
- Setting `Options.MaxItems >= 3` folds middle ancestors into one overflow menu while keeping the first item and final `MaxItems - 2` items visible; `0` shows all items.
- Leaving `Options.Separator` empty renders a directional chevron; leaving `Options.Label` empty uses a localized navigation landmark label.

## Related & Next Hop

- Forms and navigation layout context: [patterns-forms.md](../patterns-forms.md)
- Overlay menu behavior: [patterns-overlays.md](../patterns-overlays.md)
