# Overlay & Popup Patterns

Packages covered include `ui/surface`, `ui/floatingpanel`, `ui/hovercard`, `ui/helptip` ([helptip](components/helptip.md)), `ui/menu`, `ui/notification`, and `ui/notificationcenter`.

## 1. Choosing the Right Overlay

| Component | Trigger | Modality & Focus | Best For |
| --- | --- | --- | --- |
| `ui.Element.Tooltip` | Hover / focus | Non-interactive | Short 1-line label or shortcut hint |
| `hovercard.HoverCard` | Hover / focus | Read-only by default. Set `Interactive: true` for controls | Rich read-only file, session, or link previews (`HoverCard-01`..`03`) |
| `surface.Popover` / `PopoverWith` | Click / key | Anchored interactive popup | Filters, inline settings, pickers with controls |
| `floatingpanel.Panel` / `TextPanel` | Click / trigger | Anchored modal w/ `ScrimSubtle` | Rename with helpers, quick notes (`FloatingPanel-01`..`03`) |
| `surface.Dialog` | Host `open *ui.Signal[bool]` | Centered modal, close button | Short forms, multi-field tasks (`Dialog-01`..`06`) |
| `surface.AlertDialog` | Host `open *ui.Signal[bool]` | Centered modal, no backdrop close | Destructive / irreversible confirmation |
| `surface.Drawer` | Host `open *ui.Signal[bool]` | Window-edge modal (`DrawerLeft`/`DrawerRight`) | Detail inspectors, slide-over sheets (`Drawer-01`..`02`) |
| `menu.DropdownMenu` / `ContextMenu` / `ActionMenu` | Click / right-click | Native menu navigation | Commands, row actions, hold-to-confirm, view/filter controls (`Menu-01`..`12`, `ActionMenu-01`..`03`) |

## 2. Key Composition Patterns

In a decision row, including icon buttons and destructive actions, place Confirm or Continue at the trailing edge (far right in left-to-right layouts), Cancel, Reject or Keep before it, and the most consequential refusal (such as “Reject and Stop”) at the leading edge. Match Tab order to the visual order. For destructive or consequential choices, focus the safe option by default. Otherwise keep the component’s usual initial focus. When a control ends the action it started, keep it in place. An informational dialog with only a tool such as Copy and a Close button falls outside this rule.

Adopt the window appearance once when mounting the root so its overlays share the same material. Use `theme.WithAppearance` for a subtree with its own appearance.

```go
func (w *Window) View() {
    theme.AdoptAppearance(w.appearance)
    w.buildContent()
}
```

### Anchored Interactive Popover (`ui/surface`)

Pass the mounted trigger to `Popover` or `PopoverWith`. Initialize `w.filterOpen` with `ui.NewSignal(false)` once on the window model.

```go
btn := button.Button("Filter", button.Options{
    Style: button.Style{Variant: button.Neutral},
})
btn.OnClick(func() { w.filterOpen.Set(!w.filterOpen.Peek()) })
surface.PopoverWith(btn, w.filterOpen, surface.PopoverOptions{
    Placement:  surface.PlacementBelowStart,
    Width:      280,
}, func() {
    // Interactive controls build synchronously here
})
```

### Anchored Contextual Edit Panel (`ui/floatingpanel`)

Use `floatingpanel` when an inline `editabletext` field is too narrow or needs helper buttons (e.g. prefix insert or AI title suggestion). Retain a `floatingpanel.State` and a `floatingpanel.Anchor` on the window. Use string signals for the draft and its validation message.

```go
trigger := button.Button("Rename", button.Options{})
w.renameAnchor.Bind(trigger).OnClick(func() {
    w.renameState.Open(&w.renameAnchor)
})
floatingpanel.Panel(&w.renameState, floatingpanel.PanelOptions{
    Title:      prop.Str("Rename Session"),
    Width:      360,
    Backdrop:   floatingpanel.BackdropScrim,
    OnClose:    func() { w.draftErr.Set("") },
}, func() {
    input.Input(w.draftName, input.Options{Placeholder: prop.Str("Session name")}).AutoFocus()
}, func() {
    button.Button("Cancel", button.Options{}).OnClick(func() { w.renameState.Dismiss() })
    button.Button("Save", button.Options{Style: button.Style{Variant: button.Primary}}).OnClick(w.commitRename)
})
```

### Read-Only Preview (`ui/hovercard`) & Menus (`ui/menu`)

- Share a `*hovercard.Scope` across sibling rows/links (`Scope.Dismiss()` to close active previews and clear warmth) to get single-open exclusivity and fast warm handoff (`WarmWindow`).
- For row actions, prefer `menu.ActionMenu` with a positive `ActionItem.HoldDuration` (`time.Duration`) for hold-to-confirm leaf actions (`ActionMenu-02`) and `MenuIdentity` headers (`Menu-09` and `Menu-10`).

### Toasts & Persistent Inbox (`ui/notification`, `ui/notificationcenter`)

- Mount one `notification.Viewport(&w.toastState, notification.ViewportOptions{Stack: notification.StackCollapsible})` at the root window layer (`Notification-01`..`07`).
- Emit from the same window state with `id := w.toastState.Show(notification.Notice{Title: "Saved"})`. Retain the returned ID for dismissal.
- Use `notificationcenter.Center` (`NotificationCenter-01`) when users need a searchable/filterable inbox with host-handled `OnIntent` / `OnAction` IDs.

## 3. Common Anti-Patterns

- Keep default HoverCard previews read-only. Enable `Interactive` when the content needs input.
- **Never use `surface.Dialog` for irreversible deletes**: Use `surface.AlertDialog` so backdrop clicks cannot accidentally dismiss without an explicit choice, and give the cancel button `.AutoFocus()`.
- **Never mutate app state inside `Dialog` close alone**: `Close`, `Escape`, and backdrop presses update the open signal; keep validation and side effects in explicit action callbacks.
- **Dismiss retained overlay states cleanly**: Cancel with `w.renameState.Dismiss()` and reuse the same state on reopen. Call `Dismiss()` on `hovercard.Scope` and `imageviewer.State` when switching views or retiring owners, then release the host reference.
- Use `w.toastState.Dismiss(id)` for one active notice. Empty and unknown IDs have no effect. `DismissAll()` dismisses the original stack and preserves notices opened or replaced by callbacks.
