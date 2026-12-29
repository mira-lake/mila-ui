# TreeTable

`treetable.TreeTable` renders a flattened hierarchy with `table.Table` and
the shared checkbox control. The gallery provides:

- `TreeTable-01`: hierarchical resource rows and sibling-only sorting.
- `TreeTable-02`: parent/child mixed selection and known-leaf totals.
- `TreeTable-03`: unloaded children, loading, failure and retry.

Example imports for this page:

```go
import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/treetable"
)
```

## Model and ownership

Create one `treetable.State` per original window/instance. Rows describe stable
IDs, accessible labels and hierarchy; the host owns cell data and operations.
IDs must be nonempty and unique across the whole tree. `NewState` and
`ReplaceRows` validate and copy metadata atomically. Invalid input preserves the
previous tree. `Children != nil` is a complete known child list (an empty list
is a terminal row). `HasChildren` with nil `Children` means unknown children.

This example runs in a view helper that returns an error. The host provides
the records keyed by ID, the cell renderer, the comparison function and the
load handler. Return `nil` after mounting the table on success.

```go
model, err := treetable.NewState([]treetable.Row{
	{ID: "platform", Label: "Platform", Children: []treetable.Row{
		{ID: "api", Label: "API gateway"},
	}},
	{ID: "legacy", Label: "Legacy services", HasChildren: true},
})
if err != nil {
	return err
}
model.SetExpanded("platform", true)

// The view owns this model. The first column holds the tree.
ui.OnCleanup(model.Close)
columns := []ui.TableColumn{{ID: "name", Title: "Resource", Sortable: true}}
treetable.TreeTable(model, columns, func(id string, col int) {
	renderResourceCell(records[id], col)
}, treetable.Options{
	Label: prop.Str("Resources"), Selectable: prop.True,
	Compare: compareValues, // (columnID, leftID, rightID) ascending comparison
	OnLoad:  loadOriginalChildren,
}).Style(s.Height(480))
```

The first column shows the disclosure arrow and indentation, followed by an
optional checkbox and caller content. Tree levels use 20-DIP indentation and a
6-DIP gap after the disclosure control. An optional checkbox has an 8-DIP
gap before the content. Guides in the name column follow layout direction.
The name header starts at the root-content anchor. Column resizing, column layout,
horizontal scrolling and visible-row construction remain native. `Compare`
sorts roots and each sibling list separately; it never sorts a flattened tree.
Without `Compare`, rows keep supplied sibling order while `Sort` still reports
header requests. A sort request, an accepted `ReplaceRows` snapshot or an
accepted child-row reply recomputes sibling order.
Call `ReplaceRows` when source values used by `Compare` change, even if the
hierarchy has not changed. Stable IDs keep open/check state; omitted IDs and
in-flight loads are discarded. Labels never supply identity.

`CurrentID` names the current native row independently of checkbox selection.
Up/Down/Home/End remain native; Right/Left expand, collapse or navigate to a
child/parent. Enter toggles a parent or calls optional `OnActivate` for a leaf;
a single click on a parent row does the same, while a leaf click calls optional
`OnActivate`. Checkbox and embedded-button clicks keep their own operations.
Set `ExpandMode: treetable.ExpandOnChevronOrDoubleClick` to make a single
row click move the current row without toggling expansion. Use the chevron,
a double click or the keyboard to expand. Left and Right swap roles in RTL.
Space on the current row changes its checkbox, and Ctrl/Cmd+A changes all eligible choices. A focused
checkbox keeps its own native Space operation. Collapsing a branch preserves
checks and moves an active descendant's current row back to its ancestor.
`ExpandLoaded` opens only known branches and never starts a fetch. `CollapseAll`
collapses every level and retains checkbox selection. Call `model.SetSort(ui.SortOrder{})`
to restore the supplied sibling order while retaining checks. `EmptyMessage`
customizes the localized zero-row message without removing native headers.

The current row uses a quiet fill with normal text. Moving it leaves
checkbox selection unchanged. Bind other controls to `model.SortSignal()`
or `model.LayoutSignal()` to share sort or column layout state.

## Checks and totals

`CheckState` and `AllCheckState` are derived off/on/mixed values. `SetChecked`
changes eligible descendants; `SetAllChecked` changes eligible roots. Disabled
branches disable descendants without mutating their existing choices, and
unavailable groups do not prevent an aggregate all-state.

`CheckedLeafIDs`/`CheckedLeafCount` include only known terminal rows, excluding
ancestor rollups. Hosts can therefore total leaf values without double counting
parents. `PendingBranchIDs`/`PendingBranchCount` separately disclose checked
unknown children: unknown is not zero. A fully checked unloaded parent passes
its selection to newly received eligible children. Source replacement preserves
current derived check states rather than an obsolete earlier parent click.

Pass all known rows to `ReplaceRows` each time. Filtering by passing a subset
discards the omitted rows' selections. A returning ID is a new row and can
inherit its parent's check, even if nobody selected that row. For approvals,
keep the full snapshot and verify the selected IDs before submitting.

The footer in the selection gallery example consumes these public methods;
its monetary total is local resource-fixture data, not a billing receipt.

## Requests and replies

`OnLoad` receives a `Request` from an actual input action. The library
never starts host I/O from rendering. The host runs its operation outside the UI
thread and publishes on the original `Window.Update`:

```go
if err := model.ReceiveChildren(request, childRows, loadError); err != nil {
	// Stale requests are rejected. Invalid child data also keeps the old tree.
	return
}
// If loadError == nil, adopt the corresponding cell records in the same update.
```

One branch has at most one in-flight request. `RequestChildren` can explicitly
refresh a loaded branch; old rows remain visible while loading or after a
failure. A retry gets a new token. Late, duplicate, source-replaced and
post-`Close` replies return `ErrStaleRequest`. Invalid child snapshots
fail visibly and preserve the previous data. `ReplaceRows` is an authoritative
full known snapshot. `Close()` permanently disables interaction and rejects new
child requests. After closing,
`ReplaceRows` returns `ErrClosed`, while the last rows and checks remain
readable. Use a new `State` to mount an interactive tree again. The host is
responsible for cancelling its jobs and updating state on the original window
thread.

The delayed gallery fixture uses the native UI clock and local data. It can
fail the first Legacy services request and succeed on retry; it does not contact
a server. Its pending clock/receipt is cleared when the gallery closes.

## Motion and SDK scope

An interactive expansion of an unloaded branch dispatches one request
when `OnLoad` is set. Calling `SetExpanded` in host code only changes the
open state. Use `RequestChildren` to start an explicit load.

The tree grid shares the table's sorted-column background and retained
row movement. Pure Black adds a 1 DIP outline to the current row. Reduced
motion disables row travel and settles the disclosure chevron.

By default, `ReplaceRows` and successful child replies rerun cell builders.
Set `RetainCells: true` to keep mounted cells for surviving IDs. Bind their
changing values and retire callbacks when targets change. Use a fresh
`State` when switching to another source that reuses IDs. Rows outside the
virtual window can still unmount.

The model traverses the visible hierarchy to flatten rows. Selection
aggregation can visit the entire known tree even with a bounded viewport.

Give each independently mounted tree its own state. Pass a reactive
`ui.ListValue[ui.TableColumn]` source for `columns` when columns change, and
use `ui.DynamicOn` to swap `*treetable.State` owners cleanly. Cancel
outstanding work and close each retired model when its owner is done.

For full-height directory pages with a header search field, on-demand batch
selection toggle, empty state, and floating bulk-action bar, compose
`treetable.CollectionView` with `treetable.CollectionOptions`:

- **Header & layout**: `Title` (`prop.Text`), `Subtitle` (`prop.Text`, subdued secondary context beside `Title`), `MaxWidth` (`float32`, `<= 0` expands to available width), `Boxed` (`bool`, false renders borderless full-canvas), and `HeaderActions` (`func()`, extra trailing header controls).
- **Search**: `Query` (`*ui.Signal[string]`, nil omits search input), `SearchPlaceholder` (`prop.Text`), `SearchLabel` (`prop.Text`), `SearchWidth` (`float32`), and `OnSearchClear` (`func()`).
- **Batch selection & bulk bar**: `BatchMode` (`*ui.Signal[bool]`, nil omits batch toggle; leaving batch mode clears selections), `BatchEnterLabel` / `BatchExitLabel` (`prop.Text`), `BatchDisabled` (`prop.Bool`), `TotalLeaves` (`prop.Int`, reserves digit width in the floating bar), `BulkNoun` / `BulkNounPlural` (`prop.Text`), and `BulkActions` (`func() []selectionbar.Action`).
- **Empty state**: `Empty` (`prop.Bool`), `EmptyIcon` (`func() *ui.SVG`), `EmptyTitle` / `EmptyDetail` / `EmptyActionLabel` (`prop.Text`), and `OnEmptyAction` (`func()`).

[Implementation](../../ui/treetable)
