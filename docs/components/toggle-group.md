# Toggle Group

Group a short row of independent on/off formatting or filter toggles inside one
compact bordered strip—such as **Bold / Italic / Underline** or **Match Case /
Whole Word / Regex**—where zero, one, or multiple items can stay active at the
same time and adjacent active items merge into one continuous tinted shape.

Use [Segmented](segmented.md) when choices are mutually exclusive (`Segmented-01`..`07`),
[ToggleButton](button.md#persistent-onoff) (`Button-04`) for a standalone on/off
action, [Switches](toggle.md) for labeled settings rows, and [Checkboxes](checkbox.md)
for vertical checklists or nested batch selection.

## Complete consumer example

Call `NewToolbarModel()` once for each independent strip. Call
`RenderFormattingBar` inside the view. The host can set any signal directly
to reflect a change in the editor selection.

```go
package example

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
)

type ToolbarModel struct {
	Bold, Italic, Underline, Strikethrough *ui.Signal[bool]
}

func NewToolbarModel() *ToolbarModel {
	return &ToolbarModel{
		Bold:          ui.NewSignal(false),
		Italic:        ui.NewSignal(false),
		Underline:     ui.NewSignal(false),
		Strikethrough: ui.NewSignal(false),
	}
}

func RenderFormattingBar(m *ToolbarModel, onStyleChange func(id string, on bool)) {
	button.ToggleGroup([]button.ToggleItem{
		{ID: "bold", Label: "Bold", Icon: icons.Bold(), On: m.Bold},
		{ID: "italic", Label: "Italic", Icon: icons.Italic(), On: m.Italic},
		{ID: "underline", Label: "Underline", Icon: icons.Underline(), On: m.Underline},
		{ID: "strike", Label: "Strikethrough", Icon: icons.Strikethrough(), On: m.Strikethrough},
	}, button.ToggleGroupOptions{
		Label:    prop.Str("Text formatting"),
		IconOnly: true,
		OnChange: onStyleChange,
	})
}
```

## Forms

| Code | Form | Typical use |
| --- | --- | --- |
| `ToggleGroup-01` | Formatting Toggle Group | Square icon-only formatting strip (`Bold`, `Italic`, `Underline`, `Strikethrough`) with live combined text styles |
| `ToggleGroup-02` | Icon and Text Toggle Group | Intrinsic-width icon and label toggles (`Match Case`, `Whole Word`, `Regex`) with live candidate match filtering |
| `ToggleGroup-03` | Compact and Toolbar Toggle Groups | `Small` (28 DIP), `Medium` (36 DIP), and `Large` (44 DIP) item heights, plus side-by-side single-Tab-stop groups with independent state |

`button.ToggleItem` carries a stable nonempty unique `ID`, required `Label`
(used as both accessible name and `IconOnly` tooltip), optional `Description`,
optional `Icon`, `Disabled`, and caller-owned `On ui.Reader[bool]`. Pass a
distinct `*ui.Signal[bool]` for each editable item. A read-only reader follows
external updates while the item stays disabled. A nil binding renders an
unchecked, disabled item. In `IconOnly` mode an item without an icon shows
its label.

Pass a slice for a fixed set of items. For a changing set, pass a function
that reads signals and returns `[]button.ToggleItem`, or a list signal made
with `ui.NewSignalFunc(items, nil)`. Keep each ID and signal together when
reordering items.

`button.ToggleGroupOptions` configures group `Label` (`prop.Text`), `Size`
(`button.Medium` by default), `IconOnly`, and `OnChange func(id string, on bool)`.
Chain `.Disabled(...)` on the returned element to disable the strip, and control
reduced motion via `theme.WithReducedMotion` or `motion.Adopt`.
The outer bordered container adds `3` DIP padding and `1` DIP softened border
around a `2` DIP inter-item gap, yielding outer strip heights of `36` / `44` /
`52` DIP for `Small` (`28`), `Medium` (`36`), and `Large` (`44`) items. In
`Large` strips that show visible text labels (`!IconOnly`), icon glyphs cap at
`18` DIP so they stay balanced next to body-sized labels.

## State, keyboard navigation and connected motion

The strip exposes `ui.RoleGroup` with a horizontal focus group. Each item
exposes `ui.RoleToggleButton`. Use `ToggleGroupOptions.OnChange` to react
to edits. The group handles the signal write.

- **Selection** allows any combination of active items, including none or all.
- **Tab** enters the group once. Focus returns to the last focused enabled
  item, falling back to the first enabled active item and then the first
  enabled item. The next Tab moves past the group.
- **Left and Right** move focus, wrapping at the ends and mirroring in RTL.
  **Home and End** focus the first and last enabled items. Navigation skips
  disabled items, leaves selections intact and never calls `OnChange`. A
  standalone item shows an inset focus ring. A member of a joined active
  run shows a bottom focus bar and subtle tint to keep shared edges continuous.
- **Click, Space or Enter** toggles an item once. The group calls
  `OnChange(id, on)` after updating its signal.
- **Host updates** to signals, order or availability never emit `OnChange`.
  The group preserves host selections and never chooses defaults.

Each item paints its decorative fill through `Element.Draw`. The fill animates
without rebuilding the view or changing layout. Activating an item fades the
fill in over 110 ms and expands it over 135 ms, anchored to an adjacent active
edge where present. The bridge across the 2-DIP gap takes 140 ms and overlaps
the enabled active neighbor by 0.5 DIP. Shared inner corners become square.
Hover keeps the joined fill continuous.

Turning an item off fades the fill over 95 ms and restores separate corners
over 120 ms. Pressing scales only the icon and label content (0.93 for an
icon alone, 0.965 with text). Reduced motion (`theme.WithReducedMotion`,
`motion.Adopt`, and the system preference) applies settled geometry immediately.
Settled or hidden groups request no frames.

## Native implementation

The group uses MyGo's `ui.Row` and horizontal `FocusGroup` for navigation,
with paint colors from Mila `ui/theme` tokens. See
[Web accessibility support](../architecture/publish-web.md#web-accessibility-support)
for browser limitations.

[Implementation](../../ui/button)
