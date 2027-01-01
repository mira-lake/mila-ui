# Resizable layouts

Six layout-only examples share native MyGo v1.0.0-beta.17 split primitives. Their regions
contain only identifiers. No additional divider state machine or application
content is introduced.

Example imports for this page:

```go
import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/ui/split"
)
```

| Locator | Layout | Native owner |
| --- | --- | --- |
| Split-01 | Left/right | ui.Split |
| Split-02 | Above/below | ui.SplitVertical |
| Split-03 | Proportional | ui.SplitPercent |
| Split-04 | Three horizontal regions | Two nested ui.Split controls |
| Split-05 | Horizontal with vertical inner regions | ui.Split + ui.SplitVertical |
| Split-06 | Close, expand and restore | split.Layout, retained panes |

```go
// Choose one split for a bounded region.
ui.Split(model.FirstWidth, paneA, paneB).Handle(9).Reset(180).Style(s.Size(s.Fill))
ui.SplitVertical(model.FirstHeight, paneA, paneB).Handle(9).Reset(130).Style(s.Size(s.Fill))
ui.SplitPercent(model.FirstPercent, paneA, paneB).Handle(9).Reset(40).Style(s.Size(s.Fill))
```

Initialize the three model fields once per window with
`ui.NewSignal(float32(180))`, `ui.NewSignal(float32(130))` and
`ui.NewSignal(float32(40))`, respectively. Each line is an independent
example. Give the parent a height or use `s.Grow(1)` in an allocated region.
Dimensions are DIPs; percent values are 0–100. With RTL use the original native
direction behavior. The example layouts use LTR.

```go
ui.Split(model.FirstWidth, paneA, func() {
	ui.SplitVertical(model.FirstHeight, paneB, paneC).
		Handle(9).Reset(130).Style(s.Size(s.Fill))
}).Handle(9).Reset(180).Style(s.Size(s.Fill))
```

Each native rail owns its pointer capture and keyboard focus. Tab focuses a
rail; horizontal arrows adjust horizontal splits, Up/Down vertical ones. Double
click restores the supplied value. Sizes remain user-owned during container
compression, then return when room becomes available. Native minimum is 40 DIP
with the Mila theme, not a useful minimum for every product surface.

For `split.Layout`, leave `Options.Width` zero to size automatically from
the container (falling back to the window width before first layout), or pass
an explicit positive content width in DIPs. In `Both`, the handle appears
only when the width fits both pane minimums and the divider.

To close or expand a pane, keep
`SideWidth` as a `*ui.Signal[float32]` in the host. Bind `Mode` to a
`*ui.Signal[split.SplitMode]` via its `Get` method. Use `OnWidthCommit` to
persist the result of a drag, reset or keyboard step. Keep recovery actions outside the
split. Both panes stay mounted. Switching to one pane ends the
current divider drag. When both panes
return, the divider takes a new press or keyboard focus to resize again. Native
inputs can lose focus while hidden. Hosts own editor focus and selection
restoration, persistence and process lifetime. Resizing is immediate and adds
no animation.

The separate [workbench shell layout](shell-layout.md) adds a navigation rail and a tool pane.
Its cards float over the conversation without taking column space.

## Cross-platform window title bar

`split.TitleBar` renders a full-width, draggable desktop window title bar configured by `split.TitleBarOptions` and `split.ChromeStyle` (`ChromeAuto`, `ChromeWindows`, `ChromeMac`, `ChromeWeb`). Use `split.ResolveChromeStyle` to detect whether the active host renders desktop chrome before mounting a shell `TitleBar` slot (such as `shell.Slots.TitleBar` in `x/shell`). The host keeps its maximized state in a boolean signal.

```go
var titleBarSlot func()
if split.ResolveChromeStyle(host.Chrome) != split.ChromeWeb {
	titleBarSlot = func() {
		split.TitleBar(split.TitleBarOptions{
			Chrome:    host.Chrome,
			RailWidth: 44,
			Leading:   renderSidebarToggle,
			WindowControls: &split.WindowControlsOptions{
				Maximized:        host.Maximized.Get,
				OnMinimize:       host.OnMinimize,
				OnToggleMaximize: host.OnToggleMaximize,
				OnClose:          host.OnClose,
			},
		})
	}
}
```

- `Height` defaults to `34` DIP (matching `x/shell`'s default `TitleBarHeight`) and caps to 100% of its parent slot height so `TitleBar` fits inside a 34-DIP `TitleBar` slot without clipping its bottom seam.
- `RailWidth` defaults to `44` DIP so `Leading` centers directly above a 44-DIP navigation rail on `ChromeWindows`, while `ChromeMac` clears the left inset from `ui.Current().TitleBar().Get().Left` with compact horizontal padding before `Leading` and omits `WindowControls`.
- `Background` defaults to the active theme surface token across Light, Dark, and OLED Pure Black appearances when its alpha is zero.
- `TitleBarOptions.HideLeading` (`prop.Bool`) reactively hides a non-nil `Leading` slot (`nil` defaults to false), and `TitleBarOptions.Center` (`func()`) renders optional centered content inside the open draggable bar.
- On `WindowControlsOptions`, `ButtonWidth` overrides each caption button width in DIPs (`0` uses `46` DIP); `MinimizeLabel`, `MaximizeLabel`, `RestoreLabel`, and `CloseLabel` (`prop.Text`) override localized button labels/tooltips; `MinimizeDisabled`, `MaximizeDisabled`, and `CloseDisabled` (`prop.Bool`) disable individual caption buttons even when their callbacks are set.
- On `ChromeWeb`, `TitleBar` safely returns a hidden zero-footprint element without invoking slot callbacks or painting Windows caption controls.

Find the six `Resizable-*` examples under **Resizable Panels**.

[Implementation](../../ui/split)
