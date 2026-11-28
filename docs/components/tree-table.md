# TreeTable

`treetable.TreeTable` composes native MyGo `ui.OutlineTable`, the existing checkbox
square and shared table appearance. The gallery provides:

- `TreeTable-01`: hierarchical resource rows and sibling-only sorting.
- `TreeTable-02`: parent/child mixed selection and known-leaf totals.
- `TreeTable-03`: unloaded children, loading, failure and retry.

Example imports for this page:

```go
import (
    "github.com/mira-lake/mila-ui/ui/treetable"
)
```

## Model and ownership

Create one `treetable.State` per original window/instance. Rows describe stable
IDs, accessible labels and hierarchy; the host owns cell data and operations.
IDs must be nonempty and unique across the whole tree. `NewTreeTableState` and
`ReplaceRows` validate and copy metadata atomically. Invalid input preserves the
previous tree. `Children != nil` is a complete known child list (an empty list
is a terminal row). `HasChildren` with nil `Children` means unknown children.

```go
model, err := treetable.NewTreeTableState([]treetable.TreeTableRow{
    {ID: "platform", Label: "Platform", Children: []treetable.TreeTableRow{
        {ID: "api", Label: "API gateway"},
    }},
    {ID: "legacy", Label: "Legacy services", HasChildren: true},
})
if err != nil { return err }
model.SetExpanded("platform", true)

// In the view; provide at least the tree/name column.
treetable.TreeTable(c, model, columns, func(id string, col int) {
    renderResourceCell(c, records[id], col)
}, treetable.Options{
    Label: "Resources", Selectable: true,
    Compare: compareValues, // (columnID, leftID, rightID) ascending comparison
    OnLoad: loadOriginalChildren,
}).Height(480)
```

The native first column keeps its disclosure arrow/indent, followed by an
optional checkbox and caller content. Tree levels use 20-DIP indentation with a
6-DIP prefix gap. Thin guides stay in the name column and follow layout direction;
the name header starts at the root-content anchor. Column resizing, column layout,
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
The enhanced native row hook suppresses an extra double-click submit: two clicks
are two row actions. The official build uses native cell action regions with the
same model operations. Space on a current table row
changes its checkbox, and Ctrl/Cmd+A changes all eligible choices. A focused
checkbox keeps its own native Space operation. Collapsing a branch preserves
checks and moves an active descendant's current row back to its ancestor.
`ExpandLoaded` opens only known branches and never starts a fetch. `CollapseAll`
collapses every level and retains checkbox selection. Clear `Sort`
to restore the supplied sibling order while retaining checks. `EmptyMessage`
customizes the localized zero-row message without removing native headers.

Enhanced rows use a quiet current-row fill with normal text; checked facts stay
in the checkboxes. The official SDK retains its native current-row colors. In
both, merely moving the current row never changes checkbox selection.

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

The footer in the selection gallery example consumes these public methods;
its monetary total is local resource-fixture data, not a billing receipt.

## Requests and replies

`OnLoad` receives a `TreeTableRequest` from an actual input action. The library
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
post-`Close` replies return `ErrTreeTableStaleRequest`. Invalid child snapshots
fail visibly and preserve the previous data. `ReplaceRows` is an authoritative
full known snapshot. `Close()` permanently disables interaction and new child
requests, and releases the native expansion callback. After closing,
`ReplaceRows` returns `ErrTreeTableClosed`, while the last rows and checks remain
readable. Use a new `State` to mount an interactive tree again. The host is
responsible for cancelling its jobs and updating state on the original window
thread.

The delayed gallery fixture uses the native UI clock and local data. It can
fail the first Legacy services request and succeed on retry; it does not contact
a server. Its pending clock/receipt is cleared when the gallery closes.

## Motion and SDK scope

Both builds use native OutlineTable and the same model/selection/reply logic.
Official MyGo keeps native immediate row changes; after arrow expansion, its
unloaded notice has an explicit Load children button (Enter on the notice also
requests it). Enter expansion can issue the request directly.

The explicit [enhanced SDK](../architecture/sdk-enhancements.md) emits expansion input callbacks
for pointer, keyboard and accessibility actions, so the first expansion starts
the request once. It also supplies the accepted active-column background,
position springs and finite row reveal/exit poses. In Pure Black, the current
row has a black fill and a 1 DIP selection outline. Official MyGo uses its
native accent fill. Removing a row changes model
and keyboard focus immediately; any outgoing paint copy takes no input. This
is row position/opacity motion, not animated data or virtual row heights.
Scrolling cancels row exit copies; per-instance/system reduced motion flushes
movement, and completed transitions stop refreshing. The model still walks
visible hierarchy to flatten native rows; selection aggregation walks the known
tree on changes. A bounded viewport is not an O(visible) whole-data guarantee.

Keep body, module showcase and catalogue preview models independent: a native
OutlineState cannot be mounted as two lists in one build pass.

[Implementation](../../ui/treetable)
