# Selection toolbar

`selectionbar.Bar` is a compact contextual action surface for a host-owned
selection. It appears while the host reports a positive count, shows that count
and a list of bulk actions, and offers an explicit clear entry. It never owns
the selected objects, executes an action, clears a selection or decides what an
action result means.

| Entry | Form | Contract |
| --- | --- | --- |
| `SelectionToolbar-01` | Embedded and bounded floating | Count, bulk actions and clear over the host's selectable table |

Example imports for this page:

```go
import (
    "github.com/egoist/mygo/ui"
    "github.com/mira-lake/mila-ui/ui/icons"
    "github.com/mira-lake/mila-ui/ui/selectionbar"
)
```

```go
// selection and rows are host-owned. tableFocus is bound to the table.
options := selectionbar.Options{
    Count: selection.Len(), Total: len(rows),
    Noun: "project", NounPlural: "projects",
    Actions: []selectionbar.Action{
        {ID: "archive", Label: "Archive", Icon: icons.Archive(), OnClick: archiveSelected},
        {ID: "review", Label: "Mark reviewed", Icon: icons.CheckCheck(), Disabled: allReviewed(), OnClick: markReviewed},
        {ID: "delete", Label: "Delete", Icon: icons.Trash2(), Destructive: true, OnClick: deleteSelected},
    },
    OnClear: func() { selection.Clear() },
    ReturnFocus: &tableFocus,
}
c.Key("selection-bar")
selectionbar.Bar(c, options)
```

Key the original collection or bar before calling. Call `Bar` every pass of
that view, including while the count is zero: the return value is a zero-height
placement slot that lets an exit finish and keeps presentation state local to
that instance. It is not a selection model or a visibility flag.

## Host ownership

`Count` is the host's current selection size. The bar renders it as supplied and
does not add, remove or invent selected IDs. `Actions` is the host's ordered
list; each action's stable `ID` owns layout identity and must be unique in that
bar. `Label` may be translated or replaced without changing identity. An action
with `Disabled`, `Busy` or a nil `OnClick` stays readable and cannot activate.
Clicking an enabled action or the clear entry runs exactly one callback. The bar
does not clear the selection, change `Busy`, claim completion or start a
confirmation workflow; those remain with the application.

`Noun` and `NounPlural` describe the selected objects in the visible count and
the announced sentence. Empty values use the library's localized “item” and
“items”. If only `Noun` is supplied, it is used for every count, for languages
whose noun does not inflect.

## Count, motion and stable positions

The visible count is the number slot followed by the current noun. The number
uses native `ContentTransition` numeric movement, so a change from 2 to 3 rolls
the digit in place; the direction follows the host's increase or decrease.
`Total` is the number of selectable objects and reserves the widest count the
bar must show. The noun slot reserves the wider of its singular and plural
forms. Action buttons therefore keep their position while the count or noun
changes, including across digit boundaries and the 1/2 plural boundary.

Entrance and exit use native `AnimatePose`, not a second animation engine.
Entrance travels up and scales slightly unless reduced motion is active; exit is
shorter, sinks slightly and fades. The exiting surface stays in layout while it
fades, is disabled and hidden from assistive technology, then is removed by one
native `Context.After` wake-up. There is no invisible click layer, background
goroutine or external timer. Re-selecting during the exit reverses the same
pose and keeps the bar mounted; a new count during exit remains interactive as
soon as the host reports it.

After the host's build that supplies a new count or mounts the bar, the numeric
and noun transitions add no view rebuilds. Entrance uses one `Invalidate` to commit the initial pose, then animates through paint alone; the exit adds one native wake-up to remove the surface.
This is bounded to the bar's own view, not a library-wide performance claim.

## Embedded and floating

The default form is an inline strip with a bordered theme surface. Place it
after the collection in the host's layout. It is content-sized up to the
available width and wraps its children, so narrow containers keep every action
reachable.

Set `Floating: true` for the shared raised overlay surface and soft shadow. The
component still only returns a content-sized slot: the host owns the bounded
container, the inset and the position. A host can place the slot at the bottom
of its own table panel:

```go
ui.Box(c).FillWidth().Height(304).Clip().Children(func() {
    ui.Column(c).Fill().Padding(12).Children(func() {
        renderTable(c)
    })
    ui.Box(c).Absolute().Left(12).Right(12).Bottom(12).AlignItems(ui.Center).Children(func() {
        c.Key("selection-bar")
        options.Floating = true
        selectionbar.Bar(c, options)
    })
})
```

The bar is never fixed to the window edge. The host's bounded container decides
which content it may cover; outside that container the slot has no clickable
area. The gallery lets the floating bar overlay the table's lower inset. A host
that must keep every row exposed can reserve a bottom inset in its own table
column instead; the component does not impose either layout.

## Focus and keyboard

Appearing never requests focus. Every enabled action and the clear
entry is its own native Tab stop; Tab moves forward, Shift+Tab back, and Enter
or Space activates the focused button. Disabled and busy actions take no focus
and cannot activate. Escape does nothing because the bar has no popup to dismiss.

When the host's count becomes zero while keyboard focus is inside the bar,
`ReturnFocus`, if supplied, returns focus to the host's collection or trigger.
This includes an action that clears immediately, an asynchronous result that
clears later, and an external selection update. If focus moved outside the bar
before the count became zero, it stays there. Without `ReturnFocus`, the host
owns focus recovery after the bar leaves.

## Narrow containers and long labels

The bar uses a native wrapping row. At narrow widths the count, actions and
clear entry move onto additional lines instead of overflowing or hiding an
action. The noun slot and oversized actions shrink to the available inner width.
Action labels are capped to a compact content width and ellipsize
visually; the full `Label` remains the native accessible name. Use short action
verbs. A host that needs many long actions should group them in its own menu
outside this component rather than turning the bar into a full menu engine.

## Reduced motion

`ReduceMotion` and the system preference remove surface travel and digit
rolling, keeping fades for both the surface and count.
The count still updates and every action remains reachable; no behavior depends
on an animation completing. Once settled, the bar asks for no frames. Hiding a
window, unmounting the host view and closing the window leave no background
timer or callback alive.

## Accessibility and motion

The toolbar uses native announcements and a toolbar description. The [public tests](../../tests/selectionbar) cover disabled and busy actions, one-callback dispatch and focus return.

The detail explanation links back to Toolbar for persistent commands and overflow; this control owns actions on the current selection.

[Implementation](../../ui/selectionbar)
