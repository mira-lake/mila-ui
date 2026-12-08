# Resizable layouts

Six layout-only examples share native MyGo v0.10.0 split primitives. Their regions
contain only identifiers. No additional divider state machine or application
content is introduced.

Example imports for this page:

```go
import (
    "github.com/egoist/mygo/ui"
    "github.com/mira-lake/mila-ui/ui/split"
)
```

| Locator | Layout | Native owner |
| --- | --- | --- |
| Resizable-01 | Left/right | ui.Split |
| Resizable-02 | Above/below | ui.SplitVertical |
| Resizable-03 | Proportional | ui.SplitPercent |
| Resizable-04 | Three horizontal regions | Two nested ui.Split controls |
| Resizable-05 | Horizontal with vertical inner regions | ui.Split + ui.SplitVertical |
| Resizable-06 | Close, expand and restore | split.SplitLayout, stable keyed parents |

```go
// Initialize once on the original window model, outside View.
// FirstWidth = 180; FirstHeight = 130; FirstPercent = 40.
ui.Split(c, &model.FirstWidth, paneA, paneB).SplitReset(180).Fill()
ui.SplitVertical(c, &model.FirstHeight, paneA, paneB).SplitReset(130).Fill()
ui.SplitPercent(c, &model.FirstPercent, paneA, paneB).SplitReset(40).Fill()
```

These are independent examples, not three siblings to place into an unbounded
parent. Supply a bounded parent; set height or Grow in an allocated region.
Dimensions are DIPs; percent values are 0–100. With RTL use the original native
direction behavior. The example layouts use LTR.

```go
ui.Split(c, &model.FirstWidth, paneA, func() {
    ui.SplitVertical(c, &model.FirstHeight, paneB, paneC).
        SplitReset(130).Fill()
}).SplitReset(180).Fill()
```

Each native rail owns its pointer capture and keyboard focus. Tab focuses a
rail; horizontal arrows adjust horizontal splits, Up/Down vertical ones. Double
click restores the supplied value. Sizes remain user-owned during container
compression, then return when room becomes available. Native minimum is 40 DIP
with the Mila theme, not a useful minimum for every product surface.

Supply the bounded container’s available content width in `Options.Width`. Zero produces a zero-width layout. In `SplitBoth`, the native handle appears only when the width fits both pane minimums and the divider.

For close/expand, use `split.SplitLayout` with `split.Options` and retain
`SideWidth` and `SplitMode` in the host. Keep recovery actions outside the
split. Each pane retains its keyed parent. Switching to one pane ends the
current divider drag. When both panes
return, the divider takes a new press or keyboard focus to resize again. Native
inputs can lose focus while hidden. Hosts own editor focus and selection
restoration, persistence and process lifetime. Resizing is immediate and adds
no animation.

The separate [workbench shell layout](shell-layout.md) composes A1–C2.
Its B2 floats over B1 rather than becoming another resizable column.

## Cross-platform window title bar

`split.TitleBar` renders a full-width, draggable desktop window title bar configured by `split.TitleBarOptions` and `split.ChromeStyle` (`ChromeAuto`, `ChromeWindows`, `ChromeMac`, `ChromeWeb`). Use `split.ResolveChromeStyle` to detect whether the active host renders desktop chrome before mounting `ShellLayoutSlots.TitleBar`:

```go
var titleBarSlot func()
if split.ResolveChromeStyle(host.Chrome) != split.ChromeWeb {
    titleBarSlot = func() {
        split.TitleBar(c, split.TitleBarOptions{
            Chrome:    host.Chrome,
            RailWidth: 44,
            Leading:   renderSidebarToggle,
            WindowControls: &split.WindowControlsOptions{
                Maximized:        host.Maximized,
                OnMinimize:       host.OnMinimize,
                OnToggleMaximize: host.OnToggleMaximize,
                OnClose:          host.OnClose,
            },
        })
    }
}
```

- `Height` defaults to `34` DIP (matching `ShellLayout`'s default `TitleBarHeight`) and caps to 100% of its parent slot height so `TitleBar` fits inside `ShellLayoutSlots.TitleBar` without clipping its bottom seam.
- `RailWidth` defaults to `44` DIP so `Leading` centers directly above a 44-DIP navigation rail on `ChromeWindows`, while `ChromeMac` clears `Context.TitleBar().Left` with compact horizontal padding before `Leading` and omits `WindowControls`.
- `Background` defaults to the active theme surface token across Light, Dark, and OLED Pure Black appearances when its alpha is zero.
- On `ChromeWeb`, `TitleBar` safely returns a hidden zero-footprint element without invoking slot callbacks or painting Windows caption controls.

The catalog module is 可调分栏 / Resizable Panels; existing `Resizable-*` identities and split APIs are retained.

[Implementation](../../ui/split)
