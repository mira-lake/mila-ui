# Segmented

## Visible choices and searchable lists

For a Day / Week / Month view, keep the three alternatives visible with
`segmented.Segmented`. Tab enters the group and the arrow keys select a range.
Bind the current range to its stable ID and update the view in `OnChange`.
See [Segmented-01](#forms).

For a long project list where people know part of a name, use a searchable
[`picker.Select`](picker.md). Supply the finite options, the selected ID and
a separate query. Typing filters, arrows highlight, Enter confirms and Escape
closes the list. Fetching projects and acting on the confirmed ID belong to
the application. A long row of segments would make people scan every name.
See [Select-02](picker.md#run-the-searchable-selector).

Use RadioCards when choices need descriptions, Toggle for independent filters,
and Tabs for navigable panels with retained content.

Use these imports for the window view examples.

```go
import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/segmented"
)
```

```go
visibleRange := ui.NewSignal("week")
segmented.Segmented(visibleRange, []segmented.SegmentOption{
	{ID: "day", Label: "Day"},
	{ID: "week", Label: "Week"},
	{ID: "month", Label: "Month"},
}, segmented.Options{
	Label:    prop.Str("Time range"),
	OnChange: func(id string) { host.SetVisibleRange(id) },
})
```

## Forms

| Code | Form | Typical use |
| --- | --- | --- |
| `Segmented-01` | Text | Short ranges or modes |
| `Segmented-02` | Icon and text | Recognizable view modes |
| `Segmented-03` | Icon only | Dense toolbars; labels remain accessible and become tooltips |
| `Segmented-04` | Block | Equal-width choices across the actual parent |
| `Segmented-05` | Sizes | Small 28, Medium 36, Large 44 DIP minimum item height |
| `Segmented-06` | Round | Capsule track and selection face |
| `Segmented-07` | Vertical | A short stack in a tool panel |

`SegmentOption` holds stable nonempty unique `ID`, meaningful `Label`, optional
`Icon`, accessible `Description`, and `Disabled`. `IconOnly` still requires a
label; an item without an icon falls back to visible text. Do not nest actions.
`segmented.Options` adds `Size` (Medium by default), `Block`, `Round`, `Vertical`,
`Recessed`, `IconOnly`, and `OnChange`. Set `Recessed` on cards that share the
default track color (`Surface.Base`), such as grouped settings cards. Leave it
off on `Surface.Canvas` and flat settings rows. Pure black keeps its default
track and interaction colors. Chain `.Disabled(...)` on the returned element to
disable the group, and control reduced motion via `theme.WithReducedMotion` or
`motion.Adopt`. The track adds 4 DIP padding on each
side. Large supports a 44 DIP item target; Small is for pointer-driven density.
Horizontal item padding follows the size: 6/12/16 DIP for Small/Medium/Large.
Icon-only items remain square; short text in a round track retains a capsule.
Natural-width horizontal tracks enable wrapping only when the observed track
width is more than 0.5 DIP narrower than the items' natural single-line width
(preventing sub-pixel rounding wraps), while long labels wrap within each item.
`Block` rows split parent width equally across the container and wrap onto
additional rows when the uniform minimum item width still fits within the track
but exceeds a single equal-width row (if the track is even narrower than that
uniform minimum, the minimum width falls back to `0` so items shrink instead of
overflowing); `Vertical` stacks items. Very small parents still need room for
their icon and padding.
A positive `SegmentOption.Width` fixes the width on a horizontal, non-block
track. Pair `MenuOpen` with `RenderMenu` to add a menu. The chevron and the
selected segment body toggle the menu. An unselected body selects its ID.
Prefer short labels for this control. For custom native `SegmentedBase` or
`TabsBase` compositions, `segmented.StyleChoice` styles individual choices
while preserving the primitive's native radio or tab semantics.

## State, input and motion

Pass a writable `*ui.Signal[T]` with a string or named string type for `T`.
A nil signal disables selection. The group takes a shallow copy of
a static slice at mount. For a changing list, pass `func() []segmented.SegmentOption`
or a `*ui.Signal`, `*ui.Memo` or `*ui.Async` that supplies `[]segmented.SegmentOption`.
The group binds each choice by ID.
Tab enters the current choice as one group stop. Horizontal arrows or vertical
Up/Down choose and focus, skipping disabled items; Home/End go to the ends.
Click/Space select. Selecting the current item does not clear it or emit change.
`OnChange` observes the updated value after native input. Rendering, changing
labels, resizing and reordering never selects a default. Empty, unknown, removed
and disabled current IDs stay caller-owned until an explicit choice or host
update. If an option becomes disabled before its press is released, it leaves
the bound value alone and sends no change callback. No navigation or persistence
occurs automatically.

Each group animates the position and size of its selected face with a
spring during painting. It continues from its current position during rapid changes,
interpolates between differently sized options, and settles without a timer.
System or instance reduced motion, a disabled group or late ancestor
`Disabled(true)`, and hidden or inactive windows place the selected face
immediately without spring motion. Availability, focus and selection remain
distinguishable without motion. Hidden state belongs to the host's original
window tree, as for other native controls. The keyboard focus ring sits
inside its item. Disabling a selected option or the whole group dims both its
label and selected face while retaining its value.

## Browser accessibility

Browser accessibility follows the MyGo bridge limits in
[publishing](../architecture/publish-web.md#web-accessibility-support).

[Implementation](../../ui/segmented)
