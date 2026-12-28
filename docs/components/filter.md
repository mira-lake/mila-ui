# Condition Filter

`ui/filter` expresses a host-owned, flat **AND** set without executing queries.
The finite-choice toolbar follows this workflow: **Add filter → field → value**. Selecting a value immediately adds or
replaces that field's chip and closes the menu. There is no operator page,
search input, or Apply/Cancel footer. To change a filter, open Add filter and
choose that field again. Chip bodies are summaries; each has a separate remove
action. Back, Escape and outside dismissal make no changes.

The gallery exposes three forms sharing the same condition data:

| Form | Navigation | Placement |
| --- | --- | --- |
| `Filter-01` Condition Filter | `ClickMenu` (default): click a field to enter its values | wide toolbar, responsive below 520 DIP |
| `Filter-02` Sidebar Condition Filter | the same click navigation | 320 DIP sidebar with wrapped chips and actions |
| `Filter-03` Cascading Condition Filter | `CascadingMenu`: hover a field to open adjacent values, keeping fields visible | desktop toolbar with native side flipping |

Wide-toolbar actions stay beside the first chip row as conditions wrap. The
sidebar keeps its separate action row.

In either layout, clicking a chip summary dismisses the click menu. Hovering
an enabled row moves the keyboard highlight. Enter and Space confirm the
highlighted item once per press. A held key cannot both enter a field and
commit its first value.

The cascade keeps a continuous pointer route into the child menu. Fields remain
available for switching; hovering never replaces the parent page or applies a
condition. Clicking a field also opens its child, so hover is not required.
When the window is narrower than 800 DIP, `CascadingMenu` uses click navigation to
avoid overlapping two full-width menus. This threshold concerns the window,
not the toolbar width: a narrow sidebar in a wide window can still use cascading
menus. Field icons, current-value hints and checked selected options work in
both styles. Changing the effective menu style dismisses open menus without a
condition event.

## Public API and ownership

Import `github.com/egoist/mygo/ui` and `github.com/mira-lake/mila-ui/ui/filter`.

```go
var editor filter.State
conditions := ui.NewSignalFunc([]filter.Condition(nil), nil)
fields := []filter.Field{{
	ID: "status", Label: "Run status", Kind: filter.Choice,
	Operators:       []filter.Operator{{ID: "eq", Label: "is"}},
	DefaultOperator: "eq",
	Options: []filter.Option{
		{ID: "running", Label: "Running"},
		{ID: "idle", Label: "Idle"},
	},
}}
filter.Editor(&editor, conditions, fields, filter.Options{
	MenuStyle: filter.ClickMenu,
	OnChange:  conditions.Set,
})
```

`Options.Stacked` forces the narrow, stacked layout. With it unset, the toolbar
adapts to its width. `Options.Labels` can override `Add`, `Clear`, `Remove`,
`Field`, `All`, `Empty`, and `Invalid`. Empty fields use the library's localized
defaults.

Keep one `State` per mounted instance. Both conditions and fields accept a
slice, a function or a reactive list source, including an initially pending
`ui.Async` list. Bindings that read `editor.Open()` follow the same state
across unmounts and remounts. Here the conditions signal
updates the mounted editor. Call `editor.Dismiss()` (or remount via
`ui.DynamicOn`) when switching datasets or explicitly resetting filters. Accept `OnChange`
synchronously into host state. It receives a detached **complete snapshot** once
per value selection, removal or clear. Opening, navigation, typeahead,
dismissal and external updates never emit. The menu has only transient field
navigation; an incomplete predicate is never emitted as a committed change.
Selecting the already selected value is still an explicit selection event.

The toolbar creates at most one condition per field. Replacing a value preserves
its condition ID and position. New IDs use the field ID, with a collision-safe
local fallback if another caller condition already uses it. Field, option,
operator and condition IDs are host-owned, nonempty and unique in their
respective collections. Labels may repeat; option identity always uses IDs.
`DefaultOperator` selects the fixed facet predicate; an empty value uses the
first supplied operator. Operator IDs remain opaque to the component.

Call `editor.Dismiss()` on dataset/project switches or explicit host replacement
or clear; condition changes dismiss the current menu without emitting.
Dynamic field/option updates keep caller conditions intact and revalidate them.
Disabling the active cascading field closes its submenu. A checked option
requires a single matching condition with the primary operator, one value
and no free text.
If a field disappears while its value menu is open, navigation returns to the
field menu. A removed value is never replaced by the first available choice.

## Validation and retained data

Call `Validate(fields, conditions)` before consuming the set. Indexed problems
include unknown fields/operators, unavailable or disabled values, incomplete
values, duplicate IDs and multiple conditions for one field. `Problem.Message`
contains English validation text. Reject the whole set while problems exist
because dropping invalid predicates would widen the query. An empty set means no
restrictions. Invalid caller conditions stay visible with an attention mark.
The chip tooltip and remove action's accessible description use the editor's
active locale for the diagnostic. Users can remove the condition or repair it
by explicitly selecting a compatible value.
Unavailable option IDs use a localized readable value in the chip and field
menu. The tooltip and remove action's accessible description retain the original
ID for identification; the host's condition data is unchanged.

`Editor` edits **Choice** fields with finite options and a fixed non-unary
operator. A field with another kind, a conflicting existing operator or multiple
caller predicates remains visibly disabled in the field menu with a reason.
Its conditions remain visible/removable. Changing the host predicate is an
explicit host action, rather than a side effect of selecting a new value.

For existing consumers, `Text`, `Date`, `Multiple` and unary predicate storage
remain validated. `Condition.Text` stores nonblank text or an ISO civil date;
`Values` stores option IDs. Unused storage must be empty. Their value editing
belongs to the host; the basic toolbar does not provide free-text,
calendar, multiselect or operator editors. Nil `OnChange` allows
inspection and blocks mutation. Chaining `.Disabled(...)` blocks user interaction while
still accepting host updates. Disabling the editor or an ancestor, hiding the
window, losing a valid menu anchor, or unmounting the editor dismisses the
menu without emitting condition changes.

## Session compatibility verified

The gallery uses only the public API and synthetic finite vocabularies:

| Field | Option examples | Host predicate |
| --- | --- | --- |
| Project | distinct IDs with Atlas labels | equality |
| Run status | running, idle, failed | supplied status predicate |
| Unread | true, false | equality |
| Model / program | Nova, Orion, local program | equality |
| Last activity | past 24 hours, 7 days, 30 days | supplied period predicate |

Running and unread are independent conditions and can coexist. Pinned and
archived flags fit the same boolean Choice configuration. Activity periods are
host-defined IDs; the host resolves time boundaries and timezone. Arbitrary
text matching, dates, timestamp precision, multiple statuses and custom ranges
need host-owned value editing or a separately designed extension. No session
model or status inference is imported. The gallery exposes explicit host
replacement and project-option refresh to exercise retained invalid values.

## Input and implementation

In `ClickMenu`, Up/Down wrap and skip disabled rows; Home/End select the first
or last available row. Right enters a field, Left returns with its parent
highlight retained. Enter/Space select; letter keys use native list typeahead.
Escape closes the whole menu and returns focus to Add filter. A mouse hovering
over a field only highlights it; the field page does not change.

`CascadingMenu` delegates pointer and level ownership to native MyGo MenuBase
submenus. Hovering a field opens a side panel while the parent stays visible.
Move horizontally into that child, then to the desired value. Up/Down,
Home/End and typeahead navigate each level; Right/Enter open a child, Left or
Escape close that child while retaining the parent. Escape at the root,
Tab or outside press dismisses the full menu. Leaf selection closes both levels.
Touch uses the native tap-to-open child action; narrow windows use `ClickMenu`.
In right-to-left layouts, both styles mirror their chevrons and horizontal
navigation keys. Left enters a field and Right returns to its parent.

Chinese labels remain readable selectable options; neither style contains a
text-input editor. Selection and clear return focus to Add filter; removal
focuses a neighboring remove action or the trigger. Native announcements
describe changes. Reduced motion (`theme.WithReducedMotion`, `motion.Adopt`,
and system reduced motion) disables the short anchored transitions.

The implementation composes native MyGo buttons, lists, popovers and native submenus with library
tokens. The cascade displays each level in a native submenu.
Web screen-reader support is limited by the pinned SDK's accessibility bridge;
see [Web accessibility support](../architecture/publish-web.md#web-accessibility-support).

There is no result-list composition, request executor, server query,
persistence, saved view, team system or nested AND/OR editor. Those are separate
host responsibilities and do not form a second phase of this component task.

[Implementation](../../ui/filter)
