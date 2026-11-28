# Overlay & Popup Patterns

Package sources include [surface](../../../../ui/surface), [floatingpanel](../../../../ui/floatingpanel), [hovercard](../../../../ui/hovercard), [menu](../../../../ui/menu), [notification](../../../../ui/notification), [notificationcenter](../../../../ui/notificationcenter).

## 1. Choosing the Right Overlay

| Component | Trigger | Modality & Focus | Best For |
| --- | --- | --- | --- |
| `ui.Element.Tooltip` | Hover / focus | Non-interactive | Short 1-line label or shortcut hint |
| `hovercard.HoverCard` | Hover / focus | Non-interactive, no focus steal | Rich read-only file, session, or link previews (`HoverCard-01`..`03`) |
| `surface.Popover` / `PopoverWith` | Click / key | Anchored interactive popup | Filters, inline settings, pickers with controls |
| `floatingpanel.Panel` / `TextPanel` | Click / trigger | Anchored modal w/ `ScrimSubtle` | Rename with helpers, quick notes (`FloatingPanel-01`..`03`) |
| `surface.Dialog` | Host `open *bool` | Centered modal, close button | Short forms, multi-field tasks (`Dialog-01`..`06`) |
| `surface.AlertDialog` | Host `open *bool` | Centered modal, no backdrop close | Destructive / irreversible confirmation |
| `surface.Drawer` | Host `open *bool` | Window-edge modal (`DrawerLeft`/`DrawerRight`) | Detail inspectors, slide-over sheets (`Drawer-01`..`02`) |
| `menu.DropdownMenu` / `ContextMenu` / `ActionMenu` | Click / right-click | Native menu navigation | Commands, row actions, hold-to-confirm, view/filter controls (`Menu-01`..`12`, `ActionMenu-01`..`02`) |

## 2. Key Composition Patterns

### Anchored Interactive Popover (`ui/surface`)

Key the anchor before calling `Popover` / `PopoverWith`, and retain `open` on the window model:

```go
c.Key("filter-btn")
btn := button.Button(c, "Filter", button.Options{
    Style: button.Style{Variant: button.Neutral},
})
btn.OnClick(func() { w.filterOpen = !w.filterOpen })
surface.PopoverWith(c, btn, &w.filterOpen, surface.PopoverOptions{
    Placement:  surface.PopoverBelowStart,
    Width:      280,
    Appearance: w.appearance,
}, func() {
    // Interactive controls build synchronously here
})
```

### Anchored Contextual Edit Panel (`ui/floatingpanel`)

Use `floatingpanel` when an inline `editabletext` field is too narrow or needs helper buttons (e.g. prefix insert or AI title suggestion). Retain `State` per panel and call `state.Close()` when retiring:

```go
floatingpanel.Panel(c, &w.renameState, floatingpanel.PanelOptions{
    Title:      "Rename Session",
    Width:      360,
    Backdrop:   floatingpanel.BackdropScrim,
    Appearance: w.appearance,
    OnClose:    func() { w.draftErr = "" },
}, func() {
    c.Key("name")
    input.Input(c, &w.draftName, input.Options{Placeholder: "Session name"}).AutoFocus()
}, func() {
    button.Button(c, "Cancel", button.Options{}).OnClick(func() { w.renameState.Close() })
    button.Button(c, "Save", button.Options{Style: button.Style{Variant: button.Primary}}).OnClick(w.commitRename)
})
```

### Read-Only Preview (`ui/hovercard`) & Menus (`ui/menu`)

- Share a `*hovercard.Scope` across sibling rows/links (`Scope.Close()` on teardown) to get single-open exclusivity and fast warm handoff (`WarmWindow`).
- For row actions, prefer `menu.ActionMenu` with `ActionItem.Hold` for destructive items (`ActionMenu-02`) and `MenuIdentity` headers (`Menu-09` and `Menu-10`).

### Toasts & Persistent Inbox (`ui/notification`, `ui/notificationcenter`)

- Mount one `notification.NotificationViewportWithOptions(c, &w.toastState, notification.NotificationViewportOptions{Stack: notification.NotificationStackCollapsible, Appearance: w.appearance})` at the root window layer (`Notification-01`..`07`).
- Use `notificationcenter.Center` (`NotificationCenter-01`) when users need a searchable/filterable inbox with host-handled `OnIntent` / `OnAction` IDs.

## 3. Common Anti-Patterns

- **Never put inputs or buttons inside `hovercard.HoverCard`**: HoverCards do not trap focus and dismiss on pointer leave; use `surface.PopoverWith` or `floatingpanel.Panel` for interactive controls.
- **Never use `surface.Dialog` for irreversible deletes**: Use `surface.AlertDialog` so backdrop clicks cannot accidentally dismiss without an explicit choice, and give the cancel button `.AutoFocus()`.
- **Never mutate app state inside `Dialog` close alone**: `Close`, `Escape`, and backdrop presses only flip `*open`; keep validation and side effects in explicit action callbacks.
- **Never omit `Close()` on retained overlay states**: Call `Close()` on `floatingpanel.State`, `hovercard.Scope`, and `imageviewer.State` when retiring owners.
- Use `notices.Dismiss(c, id)` for one active notice. Empty and unknown IDs have no effect. `DismissAll(c)` dismisses the original stack and preserves notices opened or replaced by callbacks.
