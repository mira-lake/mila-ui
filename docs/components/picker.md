# Finite single and multiple selects

`Select` binds a caller-owned string ID; empty means unselected. `MultiSelect`
binds an ordered slice of unique IDs. Give each instance its own selection
and optional search query signals. Pass a slice for a fixed catalog or a
list signal for changing options. Option IDs must be unique and nonempty.
Labels may repeat. Unknown selected IDs are preserved and displayed using
`MissingLabels`, or the ID itself. No default or first result replaces them.

Use these imports for the window view examples.

```go
import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/prop"
)
```

```go
provider := ui.NewSignal("")
picker.Select(provider, choices, picker.SelectOptions{
	Label:     prop.Str(messages.Provider),
	Clearable: true,
	OnChange:  host.SelectionChanged,
})
// choices is []picker.SelectOption with stable IDs, labels and optional
// Group, Description, Icon and Disabled fields.
```

The host supplies localized labels in `messages` and zero-argument change
handlers that can read the updated signals.

The eight gallery entries 131–138 enumerate basic, editable search, multiple,
grouped, clearable, tag chips, provider icons and searchable multiple
selection. Their shared frame uses the existing inset field and theme tokens.
Icons appear in both candidates and selected tags. Contiguous group names render
nonselectable headings. Descriptions wrap, and long selected names truncate
visually while their full labels remain available to accessibility.

By default, `Select` uses a popup button. Passing a `*ui.Signal[string]`
in `Query` enables a combobox editor. The query is separate from the selected
ID. It filters finite local options by ID, label, group, description, and `Meta`, ignoring case.
Confirm with Enter or a click. Closing the popup discards the query without
changing the selected IDs. The closed field shows the selection, and reopening
starts with the full list. Confirmation also clears the query. The searchable
single-choice gallery example enables `Clearable`: its clear button removes the
selected ID as well as the query. Backspace edits the query, not the
separate selected label.

```go
providers := ui.NewSignalFunc([]string(nil), nil)
picker.MultiSelect(providers, choices, picker.MultiSelectOptions{
	SelectOptions: picker.SelectOptions{
		Label:     prop.Str(messages.Providers),
		Query:     ui.NewSignal(""),
		Clearable: true,
		OnChange:  host.SelectionChanged,
	},
	Removable: true,
})
```

Multiple selection uses the same native combobox navigation and focus. Explicit
confirmation toggles one ID, preserves order of others and keeps the popup open.
Without `Removable`, selected labels form a compact summary. With it, the
trigger displays selected values as compact chips without per-chip remove
buttons, keeping a single trigger-level clear-all action when `Clearable` is
set; individual toggling lives in the popup, and any selected IDs that are
disabled or absent from the catalog receive removable chips inside the popup
independently of active search filtering. Empty search text is not a new option
and Backspace does not implicitly remove a selection.

For searchable multi-selects, hovering over or tabbing to the trigger’s clear
button shows how many items it will clear. The count includes all selected
IDs, even those outside the search results or missing from the catalog.

Arrow keys navigate enabled candidates, Enter confirms and Escape dismisses.
Native clear/remove/disclosure buttons also support keyboard activation. Disabled
options remain readable and skip confirmation; disabling the field prevents
editing and actions. `Loading` or `Error` shows local availability instead of
candidates without discarding selections. The host supplies the actual loading,
error, retry and authoritative catalog. Library placeholder/status/action copy
is bilingual; business labels and errors are host-localized. `OnChange` is an
explicit selection callback, not a report of search typing or a persistence
receipt. These components perform no service I/O, remote paging or free tag
creation.

Single and searchable controls share a 12-DIP value/placeholder inset. When a
clear action is available it precedes the trailing disclosure arrow. The
disclosure chevron flips upward while the popup is open and keeps `TabStop(false)`
across single, multiple and popup-search modes so keyboard tab order stays on
the trigger. Values, search drafts and native selection behavior remain owned
by their original controls.

In pure black, selectors use black fields and the shared floating surface for
their panels. Thin neutral edges indicate pointer and keyboard navigation.
Check marks, mixed states and retained value chips show the current selection
independently of the active row. Field validation keeps its danger edge.

## `SearchSelect`

`SearchSelect(query, selectedID, options, searchOptions)` returns a
`*ui.TextInputElement`. Pass a query signal and adopt the confirmed ID in
`SearchOptions.OnSelect`. A nil query disables the control. The host owns
the selected ID and its display label. The query is a separate binding and remains
after the popup closes, including on Escape or blur, until the host clears it.

`SearchOptions.RetainOptions` keeps supplied candidates available during loading
or error states. The host determines which options are available. A nonempty
`BlockedReason` entry keyed by ID leaves the row readable and blocks confirmation.
Default placeholder, loading, empty, and error copy comes from the window locale.
Supply the corresponding `SearchOptions` fields to display your own text.

## Run the searchable selector

See the complete
[main.go](../../examples/apps/searchable-select/main.go) for `Select-02`,
save it in a new module, and follow the
[dependency setup and launch commands](../../README.md#run-the-example).
Type `tor` into the City field, then select Toronto or confirm it with Enter.
The selection below the field changes only when you confirm an option.

## Placement, metadata and popup search

`SelectOption.Meta` renders optional quiet trailing text (such as context window
size or version tag) ahead of the check mark, appends to the option's accessible
description, and participates in `MatchOption` filtering.

`SelectOptions.Placement` requests a preferred popup side and alignment
(`SelectAuto`, `SelectBelowStart`, `SelectBelowEnd`, `SelectAboveStart`,
`SelectAboveEnd`). Popups keep a 12-DIP window edge margin and 4-DIP gap from
the trigger, clamping their scroll height to the available space above or below
the trigger so upward menus in short viewports shrink cleanly without clipping.
`PopupWidth` and `PopupMaxHeight` override the default popup dimensions while
still respecting the current viewport.

Setting `PopupSearch: true` alongside a non-nil `Query` keeps the trigger a
fixed-width, non-editable button (`RolePopUpButton`) and hosts a compact
auto-focused search input inside the floating popup header (`SearchPlaceholder`
customizes its placeholder). Typing never expands the trigger, filters options
with `MatchOption`, and supports Up/Down navigation (skipping disabled options),
Enter confirmation and Escape focus restoration. Closing discards the draft
query; Tab and outside presses dismiss without reclaiming focus. In
`MultiSelect`, toggling an option keeps the popup open and focused in the
search input.

## Minimal triggers

`Variant: picker.SelectMinimal` uses a transparent, content-sized 24-DIP trigger
with no resting border or inset background. It keeps 13-DIP text inside an
8-DIP leading / 6-DIP trailing horizontal breathing inset and muted 20-DIP
nested action targets (`×` and disclosure); set `SelectOptions.FlushLeading`
under `SelectMinimal` to remove the leading horizontal inset for flush edge
alignment. Reduced motion (`theme.WithReducedMotion`, `motion.Adopt`, or system
reduced motion) suppresses trigger and chevron transitions. The outer field centers
vertically inside centered `ui.Row` containers while keeping the trigger
content-sized inside `ui.Column` containers. Light and dark use subtle
translucent fills for interaction. Pure black uses a 1-DIP edge for hover,
press, focus and open state. Invalid/error states keep their outline in all
appearances. A host may apply `.Style(s.Width(s.Fill))` or a bounded
width to the returned element using `s "github.com/egoist/mygo/style"`. The default `SelectDefault` keeps
the existing full-width inset field.

```go
edition := ui.NewSignal("")
picker.Select(edition, editions, picker.SelectOptions{
	Label:     prop.Str("Edition"),
	Variant:   picker.SelectMinimal,
	Query:     ui.NewSignal(""), // Omit for a noneditable trigger.
	Clearable: true,
	OnChange:  host.EditionChanged,
})
```

`Select-09` demonstrates minimal single selection; `Select-10` demonstrates its
searchable form. Both expose independent narrow-width, disabled, loading and
failure settings. The same options work with `MultiSelect`; this variant changes
presentation only. Native identity, keyboard navigation, selected IDs, draft
query, groups, unavailable options, clear and status content keep their existing
contracts. Changing the variant does not replace a search editor or commit its
query. Long values ellipsize visually on a single 24-DIP row while their
complete labels remain in tooltips and native semantics. When a single
searchable value is selected, the query is empty and no input method is
composing, the native editor stays
mounted in a narrow 2-DIP slot even on focus—so focusing never inflates the
trigger—and expands to match typed query text without replacing draft,
undo history or identity. Input-method preedit text temporarily receives editing
space without adopting a query or selected ID; cancelling composition restores
the compact geometry. The minimal popup prefers at least 280 DIPs,
capped by the viewport, independently of its compact trigger, and shares the
concentric 14/6-DIP floating surface and neutral `SurfaceHover` row highlight
used by `ui/menu`. Option descriptions wrap in a muted color and retain
sufficient contrast while highlighted.

The examples show a lightweight host label beside the control, with the same
reading edge and density as compact descriptions. Clear remains demonstrated in
`Select-09/10`; the channel in `Descriptions-09` omits that optional
action. Empty action-feedback regions are not mounted before an action occurs.

Compose a minimal Select in a [Descriptions](descriptions.md#rich-values-and-grouping)
value slot for editable metadata. Keep links and copy actions as separate
native controls. The library does not infer parent objects, branches or other
business meanings from labels or IDs.

## Tree single selection

`TreeSelect` (`Select-11`, numeric gallery alias `424`) adds a local hierarchy to
that same field, popup and selected-row appearance. Retain `TreeSelectState`
per instance and window. Its zero value starts with closed branches; use
`SetExpanded(id, true)` to open an initial branch once during initialization.
`Expanded(id)` reads the retained expansion. Keep the authoritative ID separately:
expansion and keyboard focus are presentation state, never candidate values.

```go
var tree picker.TreeSelectState
selectedID := ui.NewSignal("")
nodes := []picker.TreeSelectNode{
	{ID: "resources", Label: "Resources", Children: []picker.TreeSelectNode{
		{ID: "guides", Label: "Guides", Selectable: true},
		{ID: "archive", Label: "Archive", Selectable: true, Disabled: true},
	}},
	{ID: "shared", Label: "Shared collection", Selectable: true},
}
picker.TreeSelect(selectedID, &tree, nodes, picker.TreeSelectOptions{
	Label: prop.Str("Resource"), Placeholder: prop.Str("Choose a resource"), Clearable: true,
	OnChange: host.SelectionChanged,
})
```

Every node ID must be nonempty and unique across the whole finite tree; labels
may repeat. `Selectable` is explicit for both leaves and parents: its zero value
means category only. A category row toggles expansion. A selectable row confirms
and closes; its separate arrow only expands/collapses. Disabled nodes and their
subtrees remain readable when expanded but skip navigation and confirmation.

The tree provides a single Tab stop and navigation across visible,
available nodes. Up/Down move between rows, Right expands or enters the first
child, Left collapses or returns to the parent (mirrored for RTL), and Home/End
move to the first/last row. Enter or Space confirms a selectable node. Collapsing
a branch containing the active row returns focus to its visible ancestor.
Escape closes and restores trigger focus; Tab away and outside presses dismiss
without confirming. Pointer hover, keyboard focus and expansion never fire
`OnChange`. Confirming the same ID closes without a change callback. Explicit
clear changes the original host value even if its node is folded or absent.

Folded, disabled and temporarily absent selected IDs remain selected. External
host changes render directly and emit no callback. `MissingLabels` supplies an
absent node's label, otherwise its ID is displayed. `Loading`/`Error` display the
shared picker status without discarding values, and reduced motion
(`theme.WithReducedMotion`, `motion.Adopt`, or system reduced motion)
disables chevron motion. This single-choice API has no query editor, cascade, lazy loading, persistence or I/O. The native
semantic tree does not remove the SDK's documented
[Web accessibility limitation](../architecture/publish-web.md#web-accessibility-support).

The popover follows the focusable trigger in native Tab order. Tab moves to the
clear action (when present) or the next control; Shift+Tab returns to the trigger.
The outer field remains the pointer-dismissal boundary, including its disclosure
and clear actions.


## Tree multiple selection

`TreeMultiSelect` adds independent (`Select-12`, `select-tree-multiple`, alias
425) and cascading (`Select-13`, `select-tree-cascade`, alias 426) selection.
It shares the Select-11 field, tree rows and popup; marks use the Checkbox-01
and CheckboxGroup-02 native checkbox face. No search editor is added.

```go
// Reuse the nodes above with a separate expansion state.
var multiTree picker.TreeSelectState
selectedIDs := ui.NewSignalFunc([]string(nil), nil)
picker.TreeMultiSelect(selectedIDs, &multiTree, nodes,
	picker.TreeMultiSelectOptions{
		TreeSelectOptions: picker.TreeSelectOptions{
			Label: prop.Str("Resources"), Clearable: true, OnChange: host.SelectionChanged,
		},
		Cascade: true,
	})
```

Without `Cascade`, every `Selectable` node, including a parent, is an independent
choice. Categories have no checkbox and their row does nothing; only the arrow has a
pointer hover affordance. Keyboard focus still marks the category as a tree
navigation stop. In both modes,
only the disclosure arrow or Left/Right navigation expands; clicking a row or
mark and pressing Space/Enter only changes selection. The popup stays open for
successive choices and the set may be empty. Folding does not clear selections.

With `Cascade`, each branch summarizes its enabled selectable descendant leaves,
regardless of the branch's `Selectable` flag. Only those leaf IDs are added to
the output, in data order; branch IDs are never added or counted a second time.
A selectable parent is therefore an independent value only outside cascade mode.
A category leaf is not selectable. A disabled node blocks its entire subtree;
these leaves do not participate in ancestor state or batch edits. Some eligible
leaves selected means mixed; activating mixed selects all eligible leaves;
activating checked clears them. No eligible leaves means no active checkbox.
Existing selected disabled leaves still show their real check state.

The host owns ordered unique nonempty IDs and finite tree data. Rendering,
reordering, temporary absence, folding and disabling do not normalize or discard
IDs. Existing branch IDs in cascade mode are retained as explicit tags, without
contributing to aggregation. `MissingLabels` names temporarily absent IDs.
External replacement reflects immediately and never calls `OnChange`. A user
row/checkbox/group toggle, tag removal or clear calls it exactly once after the
value changes. Clear explicitly removes the entire host set, including unknown
and disabled IDs; removing a tag removes only that ID, independently of folding.

The field stays one line: first selected name plus `+N`, with clear-all and
disclosure kept as separate actions outside the value chip. Opening it exposes
every selected name as a compact wrapping removable chip above the tree,
including absent and disabled selections, while folded parent rows display a
subtle selected-descendant count. The selected region caps at two complete chip
rows and scrolls independently; a divider separates it from the tree viewport. Tree navigation and scrolling leave the
selected region in place, within the same bounded popup. Long names truncate with a full-name tooltip; tags never grow the
field indefinitely. Escape restores trigger focus, Shift+Tab from the tree
reaches the selected chips when selections exist (and returns to the trigger
from the first chip), Tab advances through chips and tree before leaving
without changing the set, and outside presses keep their destination focus.
Up/Down/Home/End and
Left/Right retain native tree navigation without selecting. The pinned SDK
exposes tree items as semantic leaves: their checked/mixed/disabled state and
names carry checkbox semantics; marks do not add Tab stops. The existing Web
accessibility limitation above still applies.

No animation is added to toggling or expansion. Shared field focus transitions
remain unchanged; there is no selection-driven per-frame window rebuild loop.

Tree rows use the shared `tok.InteractiveSurface` row fill (varying across
selected, highlighted and pressed states), adding a 1-DIP `tok.Focus.Ring`
outline on highlighted rows in pure black and high contrast. In
`TreeMultiSelect`, enabled checked and mixed native checkboxes are colored with
`tok.Selection.Mark` independently of row highlight state.

`Select-10` is Minimal Searchable Select. Its metadata picker remains an ordinary controlled choice.

[Implementation](../../ui/picker)
