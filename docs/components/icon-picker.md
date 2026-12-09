# Icon Picker

`IconPicker-01` uses `ui/iconpicker` for a trigger-opened searchable icon grid.
The gallery's project glyph changes with the bound canonical name. Its optional
icon trigger uses the same state and behavior, for compact object toolbars.

```go
package example

import (
    "github.com/egoist/mygo/ui"
    "github.com/mira-lake/mila-ui/ui/iconpicker"
    "github.com/mira-lake/mila-ui/ui/icons"
)

type Project struct {
    Icon string
    Picker iconpicker.State
}

func (p *Project) View(c *ui.Context) {
    if glyph, ok := icons.ByName(p.Icon); ok { ui.Icon(c, glyph).Size(24, 24) }
    c.Key("project-icon")
    iconpicker.Picker(c, &p.Icon, &p.Picker, iconpicker.Options{
        Label: "Project icon", Clearable: true,
    })
}
```

Retain one State per field/window. The host owns the bound canonical name,
adoption and persistence. Query, an optional host-controlled category filter, native editor cursor/undo,
windowed grid scroll and highlighted name belong to presentation. Browsing never
calls OnChange. Explicit click, grid Enter or clear calls it once when the value
changes. Search Enter is reserved for editing, including input-method confirmation;
Down enters the grid, arrows navigate and Enter confirms. Escape and outside
press cancel. Tab leaving the panel cancels without taking focus back. Explicit
confirmation and Escape return focus to the original trigger.

The default catalog includes all 2,020 canonical embedded names (2,015 Lucide
icons and 5 custom shapes), across 44 semantic categories, and is lazily
initialized via `sync.OnceValue` on first use. It excludes
historical aliases as values. Searching matches all words in canonical names,
plain tags and category IDs. Matching results remain under inline semantic group
headings; empty groups disappear. There is no category dropdown or extra name-button
strip. Every icon has one browsing location: the first matching category in the
catalog navigation order. Other memberships remain searchable. State.Category is
an optional host-controlled filter intersecting search; empty means all categories.
Tool labels are customizable through `Options`. The floating surface
inherits the active appearance. Category IDs remain separate from host-localized
heading labels.

For a restricted set, construct an immutable snapshot once, outside rendering:

```go
catalog, err := iconpicker.NewCatalog([]iconpicker.Entry{
    {Name: "folder", Categories: []string{"workspace"}},
    {Name: "notebook", Categories: []string{"workspace"}, Tags: []string{"notes"}},
}, []iconpicker.Category{{ID: "workspace", Label: "Workspace"}})
if err != nil { panic(err) }
_ = catalog // Supply as Options.Catalog.
```

NewCatalog copies inputs, rejects duplicate or unknown canonical names, and
requires supplied categories to cover referenced IDs. Nil category labels derive
English labels. Empty entries means an empty set; nil Options.Catalog means the
full catalog. Replacing the snapshot never changes the value. Values outside
the set remain readable and are marked unavailable in the panel. Disabled
fields retain their value and cannot open or confirm.

A native List constructs only visible heading/icon rows plus bounded overscan;
icons.ByName lazily parses their SVGs. Group membership is indexed once per
immutable catalog; filtering runs only when query/catalog/filter changes, and
row packing changes only with the current result or column count.
The component retains only the current filtered projection, not query history.
No animation or polling loop is added. Placement flips/clamps through native
PopoverBase; search stays above the bounded scrollable grouped grid. Section
headings remain visible while their rows scroll. Arrow navigation skips headings
and crosses groups; resize preserves the highlighted canonical identity.
Native accessibility labels include canonical names; names appear visually on
hover, never as a redundant icon-name button strip. Web screen-reader support
has the [pinned SDK limitation](../architecture/publish-web.md#web-accessibility-support).

Metadata comes from Lucide **1.66.0**, commit
`a630cec77eac6568b989e87e4947a8bfe45caacd`, under the retained
[ISC/MIT notice](../../ui/iconpicker/LICENSE). Categories resolve `$extends`
references recursively; search discards unresolved `$group` directives rather
than exposing them as user categories. Custom status shapes (`custom-dot-fill`,
`custom-stop-fill`) belong to `other`, while custom interface icons (`checkout`,
`star-filled`, `ultrafast`) belong to their matching semantic categories.

The search-side clear action resets only Query and keeps the panel open; the
footer's labelled Clear icon action clears the bound value and closes. Empty
results use a compact centered status. CountText localizes the count unit and
ClearSearchLabel names the query action. Keyboard navigation shows the current
canonical name in the footer, with a stronger cell ring and a separate check on
the selected icon. Pointer name tips are suppressed while the grid owns keyboard
focus, so a previous hover cannot mislabel the current candidate.

Initial selected-value reveal starts on a whole row below the sticky heading;
keyboard navigation keeps the current cell visible. Wheel scrolling remains
continuous and may clip a row at a viewport boundary.
Set `Options.IconOnly` for the compact trigger. When empty, it shows a muted
dashed add affordance. Its closed-state tooltip uses the field label.
