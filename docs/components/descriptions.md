# Descriptions

`Descriptions` presents read-only fields for one object or topic. It composes
native MyGo text and list semantics, with selectable labels, values and details.
It has no editing, row selection, sorting, clock or application data model.
The caller may replace values when observations change.

Example imports for this page:

```go
import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/descriptions"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/prop"
)
```

```go
descriptions.Descriptions([]descriptions.DescriptionItem{
	{ID: "name", Label: prop.Str("Name"), Value: prop.Str("Atlas Desktop")},
	{ID: "model", Label: prop.Str("Model"), Value: prop.Str("Sol")},
}, descriptions.Options{
	Label: prop.Str("Application"),
})
```

Each `DescriptionItem.ID` must be stable and unique within the list. Labels, formatted values, units,
unknown wording and supporting detail belong to the caller. An empty string
remains empty; `0`, unknown and missing are never inferred or interchanged.
Values use tabular numerals without shortening their precision. Long text wraps.

## Forms

| Gallery code | Purpose | Options |
| --- | --- | --- |
| `Descriptions-01` | Ordinary object details | Defaults |
| `Descriptions-02` | Dense numeric readings | `Compact`, `ValueEnd` |
| `Descriptions-03` | Row-by-row comparison | `Bordered` |
| `Descriptions-04` | Compact version of the bordered form | `Compact: true`, `Bordered: true` |
| `Descriptions-05` | Responsive field pairs and a full row | `MinColumnWidth: 240`, `FullWidth` item |
| `Descriptions-06` | Labels above values | `Vertical`, `MinColumnWidth: 140` |
| `Descriptions-07` | Grouped content, status and long text | Two lists, host headings, `Content`, `Detail` |
| `Descriptions-08` | Compact metadata with aligned icons | `Icon`, `SingleLine`, `PathValue` |
| `Descriptions-09` | Independently interactive values | Existing Link, CopyButton, status and minimal Select in `Content` |

Defaults are 14-DIP text with 10 DIPs above/below each field. Compact uses
13-DIP text with 5 DIPs above/below. Supporting text uses the existing caption
scale. Horizontal labels default to 112 DIPs and at most 42% of their field;
`LabelWidth` overrides the preferred width. `ValueEnd` aligns plain value text
to the trailing edge; ordinary descriptions start-align their values.

Use `Inline: true` for short readings in a detail panel. Each label sits
beside its value, and the pair moves to the next line when space runs out.
Inline fields have no vertical padding. They ignore `LabelWidth` and
`MinColumnWidth`. Use `Compact` for smaller text or `FullWidth` on an item
that needs its own row. `Bordered` and `Vertical` disable inline layout.

`MinColumnWidth > 0` enables native flex wrapping of complete field pairs.
Fields prefer that width and share each row; a narrow container shrinks the
last remaining field rather than overflowing. The last row may stretch.
`FullWidth` starts a field on its own row. There is no window-width breakpoint
or fixed column count: the actual container determines the layout.

`Bordered` adds a `tok.Radius.Card` frame (5 DIP by default, `0` with `RadiusSharp`, `10` with `RadiusSoft`), subtle separators and a shaded label region. Long field labels align
with the first line of their content.
`Vertical` stacks a field's label above its content. These options share the
same implementation rather than introducing independent table layouts.

## Standalone statistic

Use `Statistic-01` for one prominent reading. Supply the complete value,
including units and missing-value text. The number uses tabular figures and
stays on one line. Hover for the full value. The supporting detail can wrap.

```go
descriptions.Statistic("96.8%", descriptions.StatisticOptions{
    Label: prop.Str("Cache hit rate"),
    Detail: prop.Str("24,006 hits"),
    ValueEnd: true,
})
```

For side-by-side readings, use equal-width columns and the same `Compact`
setting. Align their tops so a longer note leaves both readings in place.
A nil `Detail` omits the note. An empty reader preserves one line.
`Color` sets the value ink independently of the label and note. Set
`InlineLabel: true` to place `Label` quietly before `Value` on the same
baseline, compressing multi-column summary cells from three lines to two while
preserving `ValueEnd` alignment.

## Compact bordered form

`Descriptions-04` is a denser variant of `Descriptions-03`, using the same
fields, shaded label column, `tok.Radius.Card` frame (default 5 DIP) and fine row dividers. It combines
existing `Compact` and `Bordered` options: 13-DIP text and 5 DIPs above/below
each field. Ordinary short rows take about 30 DIPs instead of 42 DIPs. Long
values continue wrapping naturally; the form adds no row actions or truncation.
The gallery has independent narrow-width and long-text settings.

```go
descriptions.Descriptions([]descriptions.DescriptionItem{
	{ID: "name", Label: prop.Str("Name"), Value: prop.Str("Editor")},
	{ID: "model", Label: prop.Str("Model"), Value: prop.Str("Sol")},
	{ID: "mode", Label: prop.Str("Mode"), Value: prop.Str("Build")},
	{ID: "region", Label: prop.Str("Region"), Value: prop.Str("US West")},
}, descriptions.Options{
	Label: prop.Str("Application"), Compact: true, Bordered: true,
})
```

## Rich values and grouping

`Content func()` builds immediately and replaces `Value`. Compose native tags,
links or other content there; its focus and interaction remain native and
caller-owned. `ValueEnd` affects plain text, so a rich slot owns its alignment.
`Detail` remains below either kind of value. Bind changing text through
`prop.Text` on `Label`, `Value`, or `Detail`, pass `Icon` as `func() *ui.SVG`,
and pass a reactive `items` list (`ui.ListValue[DescriptionItem]`) for a changing field list.
Change `ContentKey` to remount the value slot when a closure from the same
factory captures a different target or when you bind the same method to a
different receiver. Lists have no actions unless the caller
explicitly supplies interactive content.

Group related lists with host headings and spacing. A group title, header
action, card or disclosure belongs to that composition, not every description
list. The default list adds no card or title. MyGo exposes list and item
accessibility roles; this component does not claim a specialized description
term/definition role or interactive grid semantics.

## Compact metadata and paths

Set an item's `Icon` to a shared read-only SVG. If any item has an icon, the
list reserves a 14-DIP icon slot and a 6-DIP gap for every label, including
labels without an icon. This preserves the label text edge within each field;
values keep their existing column edge. Icons are decorative. Lists without
icons retain their original label edge.

`SingleLine` opts a field's label and plain value into native end ellipsis.
The full strings remain available for selection, copying, accessibility and
tooltips. It leaves `Detail` and rich `Content` unconstrained. Single-line labels
without supporting detail center beside compact controls; wrapping labels
continue to align with the first line. This option is per item: ordinary notes
and long prose still wrap by default.

Compact horizontal single-line fields without detail reserve a 24-DIP content
slot with 4 DIPs above/below, giving a 32-DIP minimum row. Both columns center
within that slot. Taller caller content expands the row; it is never clipped
to this minimum. The ordinary compact, wrapping and vertical forms keep their
existing spacing. `Descriptions-08` and `Descriptions-09` use shorter initial copy and an isolated
long-text setting; their label widths are 88 DIPs in Chinese and 108 in English.

`PathValue(original, PathValueOptions{Compact: true})` is a noninteractive,
single-line path display. It fits a middle ellipsis to the actual container,
prioritizing the final segment and its preceding separator. If that segment is
too long, its ending remains visible in whole grapheme clusters. The text
aligns to the surrounding layout's reading start and refits when a locale
change affects text measurement. Both `/` and `\` delimit segments without
filesystem access, home-directory expansion or path normalization. Tabs and
Unicode line breaks paint as spaces to keep the display on one line.
Its tooltip and native accessible name contain the original string. The painted display is not
selectable; use the original value with the existing `CopyButton` for copying.
Never reconstruct a path from its abbreviated display.

```go
channel := ui.NewSignal("stable")
channels := []picker.SelectOption{
	{ID: "stable", Label: "Stable"},
	{ID: "preview", Label: "Preview"},
}
original := "/collections/northstar/observations/reference-index.md"
descriptions.Descriptions([]descriptions.DescriptionItem{
	{ID: "path", Label: prop.Str("Path"), Icon: icons.FolderOpen, SingleLine: true,
		Content: func() {
			ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(6), s.Align(s.Center)).Children(func() {
				descriptions.PathValue(original, descriptions.PathValueOptions{Compact: true}).Style(s.Grow(1))
				button.CopyButton("Copy full path", original, button.CopyButtonOptions{
					Style: button.Style{Variant: button.Quiet, Size: button.Small, IconOnly: true},
				}).Style(s.Size(24), s.Shrink(0))
			})
		}},
	{ID: "channel", Label: prop.Str("Channel"), Icon: icons.GitBranch, SingleLine: true,
		Content: func() {
			picker.Select(channel, channels, picker.SelectOptions{
				Label: prop.Str("Channel"), Variant: picker.SelectMinimal, Clearable: true,
			})
		}},
}, descriptions.Options{
	Compact: true, LabelWidth: 108,
})
```

Rich value controls keep separate hit targets and native focus. Clicking a
field label performs no action. The list neither forwards clicks to a value
control nor turns a row into a button. The application owns choices, business
facts, loading, persistence and execution. Reordering stable field IDs preserves
the native state of their content; keep references to controls local to their mounted lifetime.

## Metrics details

`WorkingBar` and `RoundMetrics` share compact description lists inside their
existing native popover. They retain exact values and original observation
identity, quality, provenance, request count, optional speed-basis disclosure
and settings intent. The status bar's one-line summaries are independent.

[Implementation](../../ui/descriptions)
