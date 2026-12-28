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
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/list"
	"github.com/mira-lake/mila-ui/ui/prop"
)

type Panel struct {
	List             list.State
	Selected, Opened *ui.Signal[string]
	Expanded         *ui.Signal[bool]
}

func NewPanel() *Panel {
	return &Panel{
		Selected: ui.NewSignal(""),
		Opened:   ui.NewSignal(""),
		Expanded: ui.NewSignal(false),
	}
}

func (p *Panel) View() {
	items := []list.Item{
		{ID: "notes", Title: "Design notes", Context: "documents/reference"},
		{ID: "review", Title: "Review history", Time: "12 min"},
		{ID: "export", Title: "Export assets", Disabled: true},
	}
	list.List(&p.List, items, list.Options{
		Label:        prop.Str("Documents"),
		SelectedID:   p.Selected.Get,
		EmptyMessage: prop.Str("No documents yet"),
		OnSelect:     p.Selected.Set,
		OnActivate:   p.Opened.Set,
	}).Style(s.Height(160))
}
```

Create a panel with `NewPanel()` and mount its `View` once. Each simultaneous
mount needs its own non-nil `State`. Passing nil to `list.List` panics.
Use unique, nonempty item IDs that survive changes to titles, context, order
and locale. For changing data, pass a signal of `[]list.Item` or a function
that reads signals and returns the current slice. `SelectedID` (`prop.Text`)
binds the selection to the host signal (or pass `prop.Str(...)` for a fixed value).
`State.Focus()` requests native list focus, even if the list is hidden or empty.

Native row clicks and arrow/Home/End/type-ahead navigation request inspection
selection. With a nil `OnActivate`, the title is plain text. Otherwise it is
a separate native button. A single click activates without changing selection
in an ordinary list. In a timeline, activating a different title also requests
selection before activation. Enter or double-click submits the selected native
row. Focusing the list does not activate an object. Tab reaches native title
and action controls. Applications decide what the resulting intent does.
Row submission requires focus on the native list, so Enter in a child control
cannot activate a different selected item. A focused title owns its own Enter.
When the host changes the source and selection before a key
event, native list input starts from the current host selection. Child focus
follows the stable row key within MyGo's retained-row lookup range. Moving a
focused row far outside both that range and the viewport can clear its focus.

`Item.Disabled` blocks its title and action controls, and suppresses native
submission. It remains selectable for inspection through the native list.
Disabling the returned list element (via `.Disabled(...)`) disables the entire list and expansion button. Missing or
removed `SelectedID` renders no chosen row without rewriting caller data or
activating a neighbor. A collapsed window can hide a selection; expanding it
shows the same original ID again. Use separate mounts and state for
collections with independent selection and scroll positions.

## Stable trailing content and independent actions

Use `TrailingWidth` for an aligned metadata column. For short custom content such as a relative date, set `FitTrailing` on `list.Options` or `list.RowOptions` to let the slot follow its content. Changing the date then keeps the row mounted. Plain `Item.Time` values continue to use the reserved width.

```go
package example

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/list"
	"github.com/mira-lake/mila-ui/ui/prop"
)

type ActionPanel struct {
	List   list.State
	Pinned *ui.Signal[string]
}

func NewActionPanel() *ActionPanel {
	return &ActionPanel{Pinned: ui.NewSignal("")}
}

func (p *ActionPanel) View() {
	items := []list.Item{
		{
			ID:       "notes",
			Title:    "Design notes",
			Icon:     icons.FileText(),
			Trailing: func() { ui.Text("Ready") },
			Actions: func() {
				pin := func() { p.Pinned.Set("notes") }
				button.IconButton("Pin design notes", icons.Pin(), button.Style{
					Variant: button.Quiet,
					Size:    button.Small,
				}).OnClick(pin).OnShortcut(0, ui.KeyEnter, pin)
			},
		},
	}
	list.List(&p.List, items, list.Options{
		Label:         prop.Str("Documents"),
		TrailingWidth: 44,
		ActionsWidth:  28,
	})
}
```

Create the action panel with `NewActionPanel()`. Slots build synchronously
inside the current row, under its disabled state.
Keep slot callbacks stable for an unchanged item and bind changing values
inside each slot. The pin button uses the same handler for Enter and click
so keyboard activation stays with the focused action.
An independent action must perform only its own intent. The default keeps
actions visible for pointer, keyboard and touch access. Set
`RevealActions: true` to reveal the reserved slots on row hover, focused native
selection or focus inside a row control. A concealed action stays available to
native assistive technology for direct activation. Pointer and Tab input reach
the action when its slot is revealed. Both modes reserve the same width.
Standalone `Row` callers can supply `ActionsRevealed` for their native
keyboard row.

Rows are 28 DIP with 6 DIP padding/gaps and a 14 DIP icon/marker gutter.
Supply `Item.Leading` (`func()`) to render a custom leading graphic
(such as a colored file-type icon); precedence is `Timeline` rail > `Item.Leading` > `Item.Icon` > `RowOptions.ReserveLeading`.
Set `Options.Bordered` to frame a standalone list in a quiet container with a 5-DIP
corner radius (`Radius.Card`). It uses a subtle tonal tray in light and dark
appearances and a true `#000000` canvas with a perimeter hairline in pure
black OLED. Set `Options.Flush` (or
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

In `Panel.View`, use the following body inside a column with more than five
items, including one with ID `"review"`. Import `ui/button` as in the action
example.

```go
list.List(&p.List, items, list.Options{
	Label:            prop.Str("Documents"),
	SelectedID:       p.Selected.Get,
	Limit:            func() int { return 5 },
	Expanded:         p.Expanded.Get,
	OnExpandedChange: p.Expanded.Set,
	OnSelect:         p.Selected.Set,
})

button.Button("Locate review", button.Options{}).OnClick(func() {
	p.Expanded.Set(true)
	p.List.Reveal("review")
})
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

Timeline rows repaint the rail when an asynchronous `First` or `Last` getter first resolves.

Set `Options.Timeline = true` for timeline markers and title-driven selection.
`Item.Time` is a caller-formatted string; `Trailing` overrides it with arbitrary
synchronous content. The first and last marker terminate the rail, including a
single-item timeline. The leading icon is replaced by a fine hollow timeline
ring. A disabled item dims its marker and controls while preserving the continuous rail.
No ordering, commit graph, step status, timestamp parsing or clock is inferred.

`list.Row(item, list.RowOptions{...})` is also available for a caller-owned container.
It builds the same content and title/action pipeline but does not invent list
selection or keyboard navigation. For a standalone timeline supply `Timeline`,
`First` and `Last` explicitly. `ReserveLeading` aligns mixed standalone
icon/plain rows, and `Selected` emphasizes an inspection marker. For native
selection and scrolling use `List`.

The Web SDK draws to a canvas. See [Web accessibility support](../architecture/publish-web.md#web-accessibility-support).

[Implementation](../../ui/list)
