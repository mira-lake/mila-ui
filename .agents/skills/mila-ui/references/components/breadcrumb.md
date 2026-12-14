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

- Import `github.com/mira-lake/mila-ui/ui/breadcrumb` (and `github.com/mira-lake/mila-ui/ui/prop` for `prop.Text`).
- Primary call: `breadcrumb.Breadcrumb(items, o)` (`func Breadcrumb[V ui.ListValue[Item]](items V, o Options) ui.Element`) with `breadcrumb.Item` and `breadcrumb.Options`.
- Reactive inputs: `items` accepts `[]breadcrumb.Item`, `func() []breadcrumb.Item`, `*ui.Signal[[]breadcrumb.Item]` (created with `ui.NewSignalFunc`), `*ui.Memo[[]breadcrumb.Item]`, or `*ui.Async[[]breadcrumb.Item]` (for an interface `ui.Reader[[]breadcrumb.Item]`, pass its Get method as the getter). `Options.Label` is a `prop.Text` (`prop.Str` or `func() string`); `Separator`, `MaxItems`, and `Router` are mount-time static options (wrap in `ui.DynamicOn` if they must change dynamically).
- Forms: `Breadcrumb-01..05` (`breadcrumb-basic`, `breadcrumb-separator`, `breadcrumb-icons`, `breadcrumb-dropdown`, `breadcrumb-collapsed`: basic path trail, custom text separator, icon items, ancestor dropdown menus, collapsed overflow menu via `Options.MaxItems`).

## State, Identity & Host Ownership

- Give every `Item` a stable, non-empty, unique `Item.ID` (and unique IDs within each `Item.Children` menu). Reordering or updating an enabled menu trigger with a stable `ID` keeps its menu attached with the latest destinations; removing, disabling, or changing its role to link/text closes its menu.
- No caller-retained state struct or public `Close()` method exists on `ui/breadcrumb`; active open-menu state is tracked internally per slot and cleaned up on unmount.
- The host owns the path slice, `*ui.Router` / destination URLs, and navigation routing when links or menu items activate.

## Key Contracts & Pitfalls

- The final element in `items` is always rendered as non-interactive current-page text (`ui.CurrentPage`), even if `Item.URL` or `Item.Children` is populated.
- Setting `Item.Children` turns an ancestor into a native menu of destinations instead of a direct link to `Item.URL` (cycles in `Children` are detected and disabled).
- Inline relative links inside an enclosing `ui.Router.View` route automatically via native `ui.Link`. Destination menu popups render in an overlay layer outside `Router.View`, so pass `Options.Router` to route relative paths via `Router.Push`; otherwise relative popup targets and external URLs use `Context.OpenURL`.
- Setting `Options.MaxItems >= 3` folds middle ancestors into one overflow menu while keeping the first item and final `MaxItems - 2` items visible; values below `3` (including `0`) show all items.
- Chain native `.Disabled(...)` on the returned `ui.Element` (or an ancestor) to disable the trail and close open menus; `Item.Disabled` disables that item's link or entire submenu. Leaving `Options.Separator` empty renders a directional chevron (mirrored in RTL); leaving `Options.Label` nil or empty uses a localized navigation landmark label.

## Related & Next Hop

- Forms and navigation layout context: [patterns-forms.md](../patterns-forms.md)
- Overlay menu behavior: [patterns-overlays.md](../patterns-overlays.md)
