# Tags

`tag.Tag`, `tag.LinkTag`, `tag.CheckableTag` (`tag.go`) and `tag.AnimatedTags`
(`animated.go`) render compact pills for categorization, semantic status,
navigation, multi-select filtering and dual-zone animated tag transfer. Native
behavior stays separated by role rather than overloading one container with
ad-hoc click handlers:

Example imports for this page:

```go
import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/tag"
)
```

- **`tag.Tag`** renders static metadata, semantic status pills (with optional
  paint-driven icon rotation) and host-removable tags with a trailing native
  `ui.ButtonBase` close control.
- **`tag.LinkTag`** wraps native `ui.Link`, keeping `RoleLink`, Enter
  activation, Space page scrolling, and `ui.Router` / host URL dispatch.
- **`tag.CheckableTag`** exposes `RoleCheckBox` and updates a boolean signal
  on Space or pointer activation.
- **`tag.AnimatedTags`** renders dual `Selected` and `Available` transfer zones
  with soft-focus entrance/exit transitions, continuous multi-line flex-wrap
  sibling reflow, rolling tabular counters and optional host-controlled clearing.

## Basic, closable and Prevent Default tags

```go
tag.Tag("Tag 1", tag.Options{})

intercepted := ui.NewSignal(0)
tag.Tag("Prevent Default", tag.Options{
	OnClose: func() { intercepted.Update(func(n int) int { return n + 1 }) },
})

visible := ui.NewSignal(true)
ui.Show(visible, func() {
	tag.Tag("Tag 2", tag.Options{
		CloseIcon: icons.CircleX,
		OnClose:   func() { visible.Set(false) },
	})
})
```

When `OnClose` is non-nil, `Tag` appends an 18-DIP keyboard-focusable close
button (`Enter`, `Space`, `Delete` and `Backspace`) with a localized accessible
label (overrideable via `CloseLabel`) and custom `CloseIcon`
(defaulting to `icons.X()`). Because `Tag` owns no hidden visibility state,
`OnClose` is purely an intent: hosts remove the item from their slice or keep it
mounted to intercept closing. For a changing collection, use `ui.For` with a stable item ID as its key.

## Semantic status, variants and paint-driven spin

```go
tag.Tag("success", tag.Options{
	Tone: func() tag.Tone { return tag.Success }, Icon: icons.CircleCheck,
})
tag.Tag("processing", tag.Options{
	Tone: func() tag.Tone { return tag.Processing }, Icon: icons.RefreshCw, Spin: prop.True,
})
tag.Tag("error", tag.Options{
	Tone: func() tag.Tone { return tag.Danger }, Variant: tag.Solid, Icon: icons.CircleX,
})
```

`Tone` selects `Neutral`, `Brand`, `Processing`, `Success`,
`Warning` or `Danger`. `Variant` selects `Subtle` (tinted surface with
hairline border), `Solid` (filled status surface with WCAG contrast ink) or
`Outline` (transparent fill with semantic border). `Color` accepts a
custom `style.Color` and automatically resolves readable foreground/solid ink
across dark and light themes. `Borderless` removes borders on subtle and solid
pills while keeping outline borders intact. `Size` selects `tag.Medium` (the
default 24-DIP pill) or `tag.Micro` (dense inline pill for table cells and
compact metadata), `Monospace` renders the label in the theme monospace font,
`Pill` rounds corners to a full
capsule (`theme.RadiusPill`), and `Dot` renders a 6×6 semantic status dot
before the label when neither `Spin` nor `Icon` is set (`Spin` > `Icon` > `Dot`).

Setting `Spin: prop.True` rotates `Icon` in 24 discrete steps per 1.2s at paint time
with a cancellable `Context.After` timer. It triggers zero view rebuilds, leaves no
layout frame pending, pauses automatically when hidden or offscreen, and stays
static when disabled via `.Disabled(...)`, scoped `theme.WithReducedMotion`,
window `motion.Adopt`, or system `ReduceMotion`.

## Link tags and checkable filter tags

```go
tag.LinkTag("Repository", repoURL, tag.LinkTagOptions{
	Icon: icons.BookOpen, External: true,
})

filterMyGo := ui.NewSignal(false)
tag.CheckableTag(filterMyGo, "MyGo", tag.Options{
	Tone: func() tag.Tone { return tag.Processing },
})
```

`LinkTag` paints optional start/external icons via `DrawOver` on the single
native `ui.Link` node so focus, RTL geometry, accessible naming and disabled
semantics remain unified. `CheckableTag` rests in a quiet neutral state when
unchecked and adopts `Tone` or `Color` (defaulting to `Processing`) when
checked. Both states use the same label weight to keep neighboring tags in
place. Pass a writable `*ui.Signal[bool]` for toggling. A nil signal disables the control.

Disabled tags keep their labels in secondary ink against a softened face.
The native disabled state still blocks navigation, toggling and close actions.

## Dual-zone animated transfer tags

```go
items := []tag.AnimatedItem{
	{ID: "search", Label: "Code Search", Icon: icons.Search()},
	{ID: "terminal", Label: "Terminal", Icon: icons.Terminal()},
	{ID: "git", Label: "Git Worktree", Icon: icons.GitBranch()},
}

selected := ui.NewSignalFunc([]string(nil), nil)
tag.AnimatedTags(selected, items, tag.AnimatedTagsOptions{
	ShowClear: true,
	OnChange:  applyCapabilities,
})
```

`AnimatedTags` separates the host's catalog (`[]AnimatedItem`, keyed by stable
`ID`) into a recessed `Selected` tray and an `Available` pool. Clicking any
whole tag—or activating it with `Enter` or `Space` (`Delete` and `Backspace`
also remove focused selected tags)—transfers it between zones. Entering and
exiting tags transition through directional soft-focus blur, scale and opacity
while exiting copies remain input-inert; neighboring tags in both single-line
and multi-line wrapping rows spring continuously to their new positions, and
the `Available` zone glides synchronously with tray height changes.

The host owns the selected ID signal and the catalog. `AnimatedTagsOptions`
also provides `SelectedTitle`, `AvailableTitle`, `SelectedEmpty`, `AvailableEmpty`,
and `ClearLabel` (`prop.Text`) to override the localized zone headings, empty
placeholders, and Clear button label. Pass a signal or
function for a changing catalog. After a user transfer or default clear,
`OnChange` calls the host's `applyCapabilities` with a detached `[]string`
snapshot. `ShowClear` exposes a localized Clear button whenever one or more tags are selected; omit
`OnClear` to clear all unlocked selected items automatically, or supply
`OnClear` to intercept or confirm. Keyboard transfers preserve focus on the
next logical sibling (or on the moved tag when a zone empties). Reduced motion
(`theme.WithReducedMotion`, `motion.Adopt`, and system `ReduceMotion`) switches
transfers and sibling layout immediately with zero pending frames at rest. A nil `selected` pointer renders
disabled safely.

## Gallery forms

- `Tag-01` (`tag-basic`, `-page 187`): Basic and Link Tag
- `Tag-02` (`tag-closable`, `-page 188`): Closable Tag (`Prevent Default` and custom close icons)
- `Tag-03` (`tag-status`, `-page 189`): Status and Animated Tag (`subtle`, `solid` and optional `outline` rows)
- `Tag-04` (`tag-color`, `-page 190`): Icon and Colored Tag (semantic tones and custom hex colors)
- `Tag-05` (`tag-checkable`, `-page 191`): Checkable Tag (native checkbox filter pills)
- `Tag-06` (`tag-editable`, `-page 192`): Dynamic Editable Tags (keyed removal plus inline `New Tag` input)
- `Tag-07` (`tag-animated`, `-page 791`): Animated Transfer Tags (dual-zone soft-focus transfer and flex-wrap reflow)

[Implementation](../../ui/tag)
