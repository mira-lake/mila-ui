# Information lists and timelines

`ui/list` composes native MyGo List selection, stable item keys, scrolling and
buttons for compact object presentation and selection. It does
not own object facts, execution, persistence, loading or time formatting.

| Form | Code | Purpose |
| --- | --- | --- |
| Compact rows | `List-01` | Names with optional leading icons and subdued context |
| Independent actions | `List-02` | Reserved trailing content and action slots |
| Finite window | `List-03` | Caller-chosen limit, expansion and explicit location |
| Timeline | `Timeline-01` | The same rows with markers and trimmed rails |

## Retained state and controlled selection

```go
package example

import (
    "github.com/egoist/mygo/ui"
    "github.com/mira-lake/mila-ui/ui/list"
)

type Panel struct {
    List list.State
    Selected, Opened string
    Expanded bool
}

func (p *Panel) View(c *ui.Context) {
    items := []list.Item{
        {ID: "notes", Title: "Design notes", Context: "documents/reference"},
        {ID: "review", Title: "Review history", Time: "12 min"},
        {ID: "export", Title: "Export assets", Disabled: true},
    }
    list.List(c, &p.List, items, list.Options{
        Label: "Documents", SelectedID: p.Selected,
        EmptyMessage: "No documents yet",
        OnSelect: func(id string) { p.Selected = id },
        OnActivate: func(id string) { p.Opened = id },
    }).Height(160)
}
```

Retain one non-nil `State` for each simultaneous mount/window; calling
`list.List(c, nil, ...)` panics. Set a stable `c.Key`
before construction. IDs must be unique and nonempty; title, context, order
and locale can change without changing IDs. Never retain a returned element,
slot Context or current-build row. `State.Focus(c)` uses a retained native handle.

Native row clicks and arrow/Home/End/type-ahead navigation request inspection
selection. With a nil `OnActivate`, the title is plain text. Otherwise it is a separate native button: a single click activates
without changing selection. Enter or double-click submits the selected native
row. Focusing the list does not activate an object. Tab reaches native title
and action controls. Applications decide what the resulting intent does.
Row submission requires focus on the native list, so Enter in a child control
cannot activate a different selected item. A focused title owns its own Enter.
When the host changes the source and selection in the same build as a key
event, native list input starts from the current host selection. Child focus
follows the stable row key within MyGo's retained-row lookup range. Moving a
focused row far outside both that range and the viewport can clear its focus.

`Item.Disabled` blocks its title and action controls, and suppresses native
submission. It remains selectable for inspection through the native list.
`Options.Disabled` disables the entire list and expansion button. Missing or
removed `SelectedID` renders no chosen row without rewriting caller data or
activating a neighbor. A collapsed window can hide a selection; expanding it
shows the same original ID again. Changing objects should use a new mount key
and separate state when their inspection/scroll state should remain separate.

## Stable trailing content and independent actions

```go
package example

import (
    "github.com/egoist/mygo/ui"
    "github.com/mira-lake/mila-ui/ui/button"
    "github.com/mira-lake/mila-ui/ui/icons"
    "github.com/mira-lake/mila-ui/ui/list"
)

type ActionPanel struct {
    List list.State
    Pinned string
}

func (p *ActionPanel) View(c *ui.Context) {
    items := []list.Item{{ID: "notes", Title: "Design notes", Icon: icons.FileText(),
        Trailing: func(c *ui.Context) { ui.Text(c, "Ready") },
        Actions: func(c *ui.Context) {
            pin := func() { p.Pinned = "notes" }
            button.IconButton(c, "Pin design notes", icons.Pin(), button.Style{
                Variant: button.Quiet, Size: button.Small,
            }).OnClick(pin).OnShortcut(0, ui.KeyEnter, pin)
        },
    }}
    list.List(c, &p.List, items, list.Options{
        Label: "Documents", TrailingWidth: 44, ActionsWidth: 28,
    })
}
```

Slots build synchronously inside the current row, under its disabled state.
Supply native controls with stable keys when several controls share a slot.
For custom buttons, bind Enter to the same action as OnClick, as above: the
pinned native list registers an ancestor Enter shortcut. CopyButton and
DiffStats already claim their own Enter.
An independent action must perform only its own intent. The default keeps
actions visible for pointer, keyboard and touch access. Set
`RevealActions: true` to reveal the reserved slots on row hover, focused native
selection or focus inside a row control. A concealed action stays available to
native assistive technology for direct activation. Pointer and Tab input reach
the action when its slot is revealed. Both modes reserve the same width.
Standalone `Row` callers can supply `ActionsRevealed` for their native
keyboard row.

Rows are 28 DIP with 6 DIP padding/gaps and a 14 DIP icon/marker gutter.
Supply `Item.Leading` (`func(*ui.Context)`) to render a custom leading graphic
(such as a colored file-type icon); precedence is `Timeline` rail > `Item.Leading` > `Item.Icon` > `RowOptions.ReserveLeading`.
Set `Options.Bordered` to frame a standalone list in a quiet container with a 5-DIP corner radius (`theme.TokensOf(c).Radius.Card`)
(subtle tonal tray in light/dark appearances, true `#000000` canvas with a
perimeter hairline in pure black OLED). Set `Options.Flush` (or
`RowOptions.Flush` for standalone rows) when the host already owns the
horizontal gutter; this omits outer framing and removes the extra row and
expansion button edge padding while preserving their shared columns and native
actions. Names use 13 DIP medium text; context and time use readable 12 DIP
subdued text separated by a quiet middle dot, with tabular digits on times.
Hovered rows use a calm surface highlight (or a crisp perimeter stroke in pure
black OLED) and brighten the leading icon without underlining the title or
moving neighbors; disabled items suppress hover highlights. Context shrinks
first, then the name elides on one line; full text remains in native accessible
labels and tooltips. Trailing and action slots default to 44 and 28 DIP. Set
widths explicitly for wider content or multiple actions. The application must
supply slots that fit the chosen viewport; unlimited fixed slots cannot fit an
arbitrarily narrow row. Selection pairs a quiet workbench fill with a subtle perimeter hairline (or a
crisp foreground outline on true `#000000` in pure black OLED) while slots retain
the caller appearance. Context fills available space without an artificial width cap.
Default height fits the visible rows; a bounded host height creates native
scrolling.

## Finite windows and explicit location

```go
// In the retained Panel's View, using the supplied items:
o := list.Options{
    Label: "Documents", SelectedID: p.Selected,
    Limit: 5, Expanded: p.Expanded,
    OnExpandedChange: func(open bool) { p.Expanded = open },
    OnSelect: func(id string) { p.Selected = id },
}
list.List(c, &p.List, items, o)

// In an explicit event handler:
p.Expanded = true
p.List.Reveal("review")
```

Zero or negative `Limit` shows all supplied items. A positive limit shows a
local window while `Expanded` is false. There is no library-wide threshold;
five is this example's choice. The expansion button is outside the native
selection list and never selects or activates an object. It follows the same
leading and name columns as the data rows. Lists with any icon or a disclosure
reserve one leading column for all items, including items without icons. Omit
`OnExpandedChange` to make that button unavailable.

By default the collapsed control shows the actual number of supplied hidden
items (for example, “3 more” or “还有 3 项”); expanded it shows “Show less” or
“收起”. MoreLabel and LessLabel override this text verbatim. No placeholder
parsing is applied; callers own any custom count formatting. Counts describe
only supplied items.
A window neither loads more objects nor establishes a server total. Native
List manages its own viewport rendering; the finite window is not advertised
as virtualization. `Reveal` scrolls by original ID after explicit expansion,
without moving selection or focus. A request for a supplied hidden item waits
until it can be shown. A later request supersedes any pending location even
while its target is collapsed. An empty or missing ID cancels the request.

## Timeline and standalone rows

Set `Options.Timeline = true` to reuse all row, selection and action behavior.
`Item.Time` is a caller-formatted string; `Trailing` overrides it with arbitrary
synchronous content. The first and last marker terminate the rail, including a
single-item timeline. The leading icon is replaced by a fine hollow timeline
ring. A disabled item dims its marker and controls while preserving the continuous rail.
No ordering, commit graph, step status, timestamp parsing or clock is inferred.

`Row(c, item, RowOptions{...})` is also available for a caller-owned container.
It builds the same content and title/action pipeline but does not invent list
selection or keyboard navigation. For a standalone timeline supply `Timeline`,
`First` and `Last` explicitly. `ReserveLeading` aligns mixed standalone
icon/plain rows, and `Selected` emphasizes an inspection marker. For native
selection and scrolling use `List`.

The Web SDK draws to a canvas. See [Web accessibility support](../architecture/publish-web.md#web-accessibility-support).

[Implementation](../../ui/list)
