# Segmented

## Visible choices and searchable lists

For a Day / Week / Month view, keep the three alternatives visible with
`segmented.Segmented`. Tab enters the group and the arrow keys select a range.
Bind the current range to its stable ID and update the view in `OnChange`.
[Try Segmented-01](https://ui.withmila.dev/#components/Segmented-01).

For a long project list where people know part of a name, use a searchable
[`picker.Select`](picker.md). Supply the finite options, the selected ID and
a separate query. Typing filters, arrows highlight, Enter confirms and Escape
closes the list. Fetching projects and acting on the confirmed ID belong to
the application. A long row of segments would make people scan every name.
[Try Select-02](https://ui.withmila.dev/#components/Select-02).

Use RadioCards when choices need descriptions, Toggle for independent filters,
and Tabs for navigable panels with retained content.

Example imports for this page:

```go
import (
    "github.com/mira-lake/mila-ui/ui/segmented"
)
```

```go
// Initialize model.Range = "week" outside View, on the original window model.
c.Key("range")
segmented.Segmented(c, &model.Range, []segmented.SegmentOption{
    {ID: "day", Label: "Day"},
    {ID: "week", Label: "Week"},
    {ID: "month", Label: "Month"},
}, segmented.Options{
    Label: "Time range",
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
`Disabled`, `ReduceMotion`, and `OnChange`. The track adds 4 DIP padding on each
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
Prefer short labels for this control. For custom native `SegmentedBase` or
`TabsBase` compositions, `segmented.StyleChoice` styles individual choices
while preserving the primitive's native radio or tab semantics.

## State, input and motion

Pass a non-nil `selected` pointer to a string-based host value. Native
RadioGroup/RadioBase are the same behavior primitives used by MyGo SegmentedBase;
the component binds stable IDs directly instead of translating through indices.
Tab enters the current choice as one group stop. Horizontal arrows or vertical
Up/Down choose and focus, skipping disabled items; Home/End go to the ends.
Click/Space select. Selecting the current item does not clear it or emit change.
`OnChange` observes the updated value after native input. Rendering, changing
labels, resizing and reordering never selects a default. Empty, unknown, removed
and disabled current IDs stay caller-owned until an explicit choice or host
update. If an option becomes disabled before its press is released, it leaves
the bound value alone and sends no change callback. No navigation or persistence
occurs automatically.

The shared selected face uses native matched-element spring transitions, scoped
to the keyed group. It continues from its current position during rapid changes,
interpolates between differently sized options, and settles without a timer.
System or instance reduced motion, a disabled group or late ancestor
`Disabled(true)`, and hidden or inactive windows place the selected face
immediately without spring motion. Availability, focus and selection remain
distinguishable without motion. Hidden state belongs to the host's original
keyed window tree, as for other native controls. The keyboard focus ring sits
inside its item. Disabling a selected option or the whole group dims both its
label and selected face while retaining its value.

## Browser accessibility

Browser accessibility follows the MyGo bridge limits in
[publishing](../architecture/publish-web.md#web-accessibility-support).

[Implementation](../../ui/segmented)
