# Loading skeletons

`ui/skeleton` reserves the shape of content while the host loads it. Compose
`Block`, `Circle` and `Paragraph` inside `Group`; each shape is decorative and
the group supplies one named, noninteractive loading status. The library does
not fetch data, infer completion or decide whether an error is retryable.

| Code | Form | Use |
| --- | --- | --- |
| `Skeleton-01` | Paragraph | A title and text lines with a quiet pulse |
| `Skeleton-02` | Shapes | Circle, rounded block and square block primitives |
| `Skeleton-03` | Shimmer | A soft highlight moving in the reading direction |
| `Skeleton-04` | Avatar list | Stable avatar and two-line summary slots |
| `Skeleton-05` | Media card | Image, title and body inside the final card frame |
| `Skeleton-06` | Table | A header and rows sharing three column widths |
| `Skeleton-07` | Article | Title, metadata, cover and text |
| `Skeleton-08` | Content replacement | Host-controlled replacement in a fixed row slot |

These are distinct gallery examples using the same public primitives and native
MyGo containers. Adapt their geometry to the real content rather than assuming
that one preset knows an application's layout.

## Complete example

```go
package example

import (
    "github.com/egoist/mygo/ui"
    "github.com/mira-lake/mila-ui/ui/skeleton"
)

// Report is owned by the host window. Publish accepted request results through
// that window's Update path, after rejecting obsolete requests.
type Report struct {
    Loaded bool
    Title string
    Summary string
}

func View(c *ui.Context, report *Report) {
    ui.Column(c).FillWidth().MinWidth(0).Children(func() {
        if report.Loaded {
            ui.Column(c).FillWidth().MinWidth(0).Gap(16).Children(func() {
                ui.Text(c, report.Title).FontSize(18).FontWeight(600)
                ui.Text(c, report.Summary).FontSize(14).LineHeight(1.7)
            })
            return
        }
        style := skeleton.Style{Animation: skeleton.Pulse}
        skeleton.Group(c, "Loading report", func() {
            ui.Column(c).FillWidth().MinWidth(0).Gap(16).Children(func() {
                skeleton.Block(c, skeleton.BlockOptions{
                    Style: style, Height: 18, Radius: 4,
                }).WidthPercent(44)
                skeleton.Paragraph(c, skeleton.ParagraphOptions{
                    Style: style, Lines: 4,
                })
            })
        })
    })
}
```

The application should also present its actual empty and failed results. A
skeleton does not distinguish those results for the caller.

## Geometry and composition

- `BlockOptions`: nonpositive width fills available width; nonpositive height
  defaults to 80 DIPs. Radius defaults to square corners and is clamped to half
  the smaller painted dimension. Set `Radius: 6` for a rounded block.
- `Circle(c, diameter, style)`: a fixed, nonshrinking avatar/icon slot; diameter
  defaults to 40 DIPs. Keep it square when adapting fluent sizing.
- `ParagraphOptions`: defaults to 3 lines of 14 DIPs, a 10-DIP gap and a final
  line at .64 of the available width. `Lines` is capped at 64. Positive
  `LineHeight`, `Gap` and `LastLineWidth` override defaults; the last fraction
  is capped at 1. Right-to-left layouts start the short line at the right edge.
- Returned elements support native sizing such as `WidthPercent`, `MaxWidth`
  and `Height`. Shape corners belong to `BlockOptions.Radius`; changing the
  element's background or radius does not restyle its custom paint.
- Retain host data and native handles, never a returned `ui.Element`. There is
  no component state object, request cache, timer or worker to retain or close.

Reserve the same outer slot, avatar size and content insets as the eventual
content. Placeholder text lengths are approximate; real text may wrap more.
The replacement example holds an 84-DIP row for its short sample copy. Hosts
with longer content should use an appropriate minimum or natural height.

## Appearance and motion

`Style` is shared by value across a composition. Zero uses `Pulse`; `Static`
is a still fill; `Shimmer` sweeps a soft neutral highlight. Unknown animation
values render statically. Light mode uses `Border.Subtle` for the base and
`Border.Hairline` for the highlight. Dark and OLED modes swap those roles.

Both motion modes use a 1600 ms common clock and request paint frames at 30 fps.
They never rebuild the view to animate. A paragraph paints its lines in one
element; shapes in the same frame share phase. Each shimmer spans its own
shape, rather than masking an entire application screen. Shimmer follows the
active reading direction. Reduced motion from the system or
`Style.ReduceMotion` renders the same static fill and requests no frames.
Hidden, offscreen and removed placeholders stop requesting frames. Disabled
placeholders and inactive windows show the still fill and also pause scheduling.

For initial loading, mount the skeleton where content will appear. During a
refresh, prefer keeping accepted content with a small activity indicator.
Deciding when to reveal a skeleton for a very fast request belongs to the host;
this component adds no delay or minimum display time. Errors and empty results
replace the loading group promptly when the host has those facts.

## Accessibility

`Group` exposes `RoleStatus` with a caller-localized label; an empty label uses
the library's Chinese/English “Loading content” fallback. Children are hidden
from assistive technology and must be decorative, without actions or Tab stops.
Shapes are accessibility-hidden even outside a group; standalone shapes
therefore need an appropriate host status.

If the application's content region uses `Busy(true)`, keep the loading status
outside that busy region so its announcement is not delayed. `Group` itself
does not set busy, capture focus, expose a percentage or announce completion.
The host replaces it with the actual content or outcome. Gallery settings are
separate controls below the preview and do not issue requests.

Native black-box tests exercise names, Tab order, replacement, theme-dependent
paint, line geometry, reading direction, reduced motion and paint-only lifetime.
Gallery tests exercise the real forms and copied usage. These establish native
component behavior, not live desktop screen-reader integration or Web screen
reader support; see the [Web accessibility contract](../architecture/publish-web.md#web-accessibility-support).

[Implementation](../../ui/skeleton)
