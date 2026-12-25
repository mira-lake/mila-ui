# Icon Picker

`IconPicker-01` uses `ui/iconpicker` for a trigger-opened searchable icon grid.
The gallery's project glyph changes with the bound canonical name. Its optional
icon trigger uses the same state and behavior, for compact object toolbars.

```go
package example

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/iconpicker"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
)

type Project struct {
	Icon   *ui.Signal[string]
	Picker iconpicker.State
}

func (p *Project) View() {
	if p.Icon == nil {
		p.Icon = ui.NewSignal("")
	}
	glyph := ui.NewMemo(func() *ui.SVG {
		icon, _ := icons.ByName(p.Icon.Get())
		return icon
	})
	ui.Icon(glyph).Style(s.Size(24)).Hidden(func() bool { return glyph.Get() == nil })
	iconpicker.Picker(p.Icon, &p.Picker, iconpicker.Options{
		Label: prop.Str("Project icon"), Clearable: true,
	})
}
```

Keep a `*ui.Signal[string]` for the canonical name and one `State` per field
and window (create one with `iconpicker.NewState()` for pre-initialized `Open`,
`Query`, and `Category` signals, or pass a zero `&iconpicker.State{}` whose nil
signals `Picker` initializes lazily on mount; a `nil` `value` locks out the
picker, while a `nil` `state` uses local presentation for that mount). The host
owns adoption and persistence. Keep the state's signal identities stable for
its lifetime. Wrap the picker in `ui.DynamicOn` to switch value or state
owners so the previous popup retires cleanly. Call `State.Dismiss()` on the owning UI thread to close
the popover and clear transient highlight tracking while keeping the picker
state reusable.
The query, category filter, native editor cursor/undo,
windowed grid scroll and highlighted name belong to presentation. Browsing never
calls `OnChange`. Explicit click, grid Enter or clear calls it once when the value
changes. Search Enter is reserved for editing, including input-method confirmation;
Down enters the grid, arrows navigate and Enter confirms. Escape and outside
press cancel. Tab leaving the panel cancels without taking focus back. Explicit
confirmation and Escape return focus to the original trigger.

`iconpicker.DefaultCatalog()` returns the shared immutable default catalog
without network I/O or SVG parsing. It includes all 2,020 canonical embedded
names (2,015 Lucide
icons and 5 custom shapes), across 44 semantic categories, and is lazily
initialized via `sync.OnceValue` on first use (inspect or derive subsets with
`Catalog.Entries()`, `Catalog.Categories()`, and `Catalog.Len()`). It excludes
historical aliases as values. Searching matches all words in canonical names,
plain tags and category IDs. Matching results remain under inline semantic group
headings; empty groups disappear. There is no category dropdown or extra name-button
strip. Every icon has one browsing location: the first matching category in the
catalog navigation order. Other memberships remain searchable. Call
`state.Category.Set(id)` to filter the search by category. An empty ID includes
all categories. Tool labels are customizable through `Options`. The floating surface
inherits the active appearance. Category IDs remain separate from host-localized
heading labels.

For a restricted set, construct an immutable snapshot once during setup.

```go
catalog, err := iconpicker.NewCatalog([]iconpicker.Entry{
	{Name: "folder", Categories: []string{"workspace"}},
	{Name: "notebook", Categories: []string{"workspace"}, Tags: []string{"notes"}},
}, []iconpicker.Category{{ID: "workspace", Label: "Workspace"}})
if err != nil {
	panic(err)
}
_ = catalog // Supply as Options.Catalog: func() *iconpicker.Catalog { return catalog }.
```

`NewCatalog` copies inputs and rejects duplicate or unknown canonical names.
Supplied categories must cover all referenced IDs. Passing a nil category
slice derives English labels. An empty entry list creates an empty set.
A nil `Options.Catalog` (or one returning `nil`) selects `iconpicker.DefaultCatalog()`; pass a reactive getter such as
`catalogSig.Get` to bind a changing snapshot. Replacing the snapshot preserves the current value.
Values outside the set remain readable and are marked unavailable in the
panel. Disabled fields retain their value and cannot open or confirm.

A native `ui.List` constructs visible heading and icon rows with two rows of
overscan at each edge. `icons.ByName` lazily parses their SVGs. Group membership is indexed
once per immutable catalog. While the popup is open, the picker recomputes
the filtered rows when the catalog, query, category or column count changes.
It retains only the current results and requires no animation or polling loop.

`ui.PopoverBase` flips and clamps the panel. Search stays above the bounded,
scrollable grid. Section headings remain visible while their rows scroll.
Arrow navigation skips headings and crosses groups. Resizing preserves the
highlighted canonical name. Native accessibility labels include canonical
names. Hovering a cell shows its name in a tooltip. See the
[Web accessibility limits](../architecture/publish-web.md#web-accessibility-support).

Metadata comes from Lucide **1.66.0**, commit
`a630cec77eac6568b989e87e4947a8bfe45caacd`, under the retained
[ISC/MIT notice](../../ui/iconpicker/LICENSE). Categories resolve `$extends`
references recursively; search discards unresolved `$group` directives rather
than exposing them as user categories. Custom status shapes (`custom-dot-fill`,
`custom-stop-fill`) belong to `other`, while custom interface icons (`checkout`,
`star-filled`, `ultrafast`) belong to their matching semantic categories.

The search-side clear action resets only Query and keeps the panel open; the
footer's labelled Clear icon action clears the bound value and closes. Empty
results use a compact centered status (`Options.EmptyText`, falling back to the
localized default when nil or empty). `Options.Placeholder` supplies the trigger
label shown when no icon is selected (nil or empty falls back to the localized
default). `CountText` localizes the count unit and `ClearSearchLabel` names the
query action. Keyboard navigation shows the current canonical name in the footer,
with a stronger cell ring and a separate check on the selected icon. Pointer name
tips are suppressed while the grid owns keyboard focus, so a previous hover cannot
mislabel the current candidate.

Initial selected-value reveal starts on a whole row below the sticky heading;
keyboard navigation keeps the current cell visible. Wheel scrolling remains
continuous and may clip a row at a viewport boundary.
Set `Options.IconOnly` for the compact trigger. When empty, it shows a muted
dashed add affordance. Its closed-state tooltip uses the field label.
