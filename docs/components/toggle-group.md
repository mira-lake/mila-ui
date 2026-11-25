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

```go
package example

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
)

type ToolbarModel struct {
	Bold, Italic, Underline, Strikethrough bool
}

func RenderFormattingBar(c *ui.Context, m *ToolbarModel, onStyleChange func(id string, on bool)) {
	c.Key("text-formatting")
	button.ToggleGroup(c, []button.ToggleItem{
		{ID: "bold", Label: "Bold", Icon: icons.Bold(), On: &m.Bold},
		{ID: "italic", Label: "Italic", Icon: icons.Italic(), On: &m.Italic},
		{ID: "underline", Label: "Underline", Icon: icons.Underline(), On: &m.Underline},
		{ID: "strike", Label: "Strikethrough", Icon: icons.Strikethrough(), On: &m.Strikethrough},
	}, button.ToggleGroupOptions{
		Label:    "Text formatting",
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
optional `Icon`, `Disabled`, and caller-owned `On *bool`. A `nil` `On` pointer
renders unchecked and disabled without panicking. When `IconOnly` is set, an
item missing an `Icon` falls back to its visible `Label` text rather than
rendering an empty square.

`button.ToggleGroupOptions` configures group `Label`, `Size` (`button.Medium` by
default), `IconOnly`, `Disabled`, `ReduceMotion`, and `OnChange func(id string, on bool)`.
The outer bordered container adds `3` DIP padding and `1` DIP softened border
around a `2` DIP inter-item gap, yielding outer strip heights of `36` / `44` /
`52` DIP for `Small` (`28`), `Medium` (`36`), and `Large` (`44`) items. In
`Large` strips that show visible text labels (`!IconOnly`), icon glyphs cap at
`18` DIP so they stay balanced next to body-sized labels.

## State, keyboard navigation and connected motion

Each item binds directly to its caller-owned `On *bool` through native MyGo
`ToggleBase` inside a `ToggleGroup` container (`RoleGroup` with horizontal
`FocusGroup`). Do not invert `*item.On` again in an `OnClick` handler:

- **Multiple & all-off states**: Any combination of items—including none or all—can
  remain active simultaneously.
- **Single Tab stop**: `Tab` enters the group once (returning to the last
  focused enabled item, else first active or first enabled item) and the next
  `Tab` moves past the group.
- **Focus without selection side effects**: `Left`/`Right` (mirrored in RTL,
  wrapping around ends) and `Home`/`End` move focus across enabled items only,
  skipping disabled items without toggling values or firing `OnChange`. Standalone
  items render an inset rounded focus ring, while members of a joined active run
  render a bottom focus bar and subtle tint without slicing shared vertical seams.
- **Explicit activation**: Pointer click, `Space`, or `Enter` toggles the
  focused item once and invokes `OnChange(id, on)` after `*item.On` updates.
- **Host ownership & stable identity**: Rendering, external host updates, option
  reordering, and disabling never mutate `*item.On`, invent defaults, or alias
  state by slice index.

Each item owns a non-interactive decorative fill painted directly via
`Element.Draw` and `Painter.AnimationFrame`, advancing through MyGo's
`repaintParts` fast path without triggering full-window `View` rebuilds across
the animation tail. Activating an item eases its fill opacity in (`110ms`) and
expands scale (`135ms`, anchored to any adjacent active edge so vertical height
stays flush across shared seams) while bridging the `2` DIP gap (`140ms`,
continuously tucking `0.5` DIP under enabled active neighbors) and squaring
shared inner corners to `0`; hovering an active member keeps the joined run
monolithic. Turning an item off fades opacity quickly (`95ms`) while restoring
corner radii and splitting neighbor bridges (`120ms`). Active pointer press
scales only the inner icon/label content (`0.93` icon-only, `0.965` with label)
with zero trailing rebuild frames. Both `ReduceMotion` on `ToggleGroupOptions`
and `Context.Preferences().ReduceMotion` apply settled geometry immediately with
zero pending frames, and settled or hidden groups schedule zero background
wakeups.

## Native implementation

The group uses
pinned MyGo v0.10.0 native `ToggleGroup`, `ToggleBase`, `FocusGroup`, and
`Painter.AnimationFrame` primitives on Mila `ui/theme` tokens. Browser accessibility
remains subject to the pinned SDK bridge note in
[publishing](../architecture/publish-web.md#web-accessibility-support).

[Implementation](../../ui/button)
