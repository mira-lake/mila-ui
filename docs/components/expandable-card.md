# Expandable cards

`ExpandableCard` is a reusable information panel with a native disclosure header,
optional description, short summary and independent header actions. The gallery
provides five useful forms: `ExpandableCard-01` compact, `-02` descriptive,
`-03` updating summary, `-04` independent actions and `-05` width morphing.
The first four keep the host column width; morphing is a separate presentation
for layouts with spare horizontal room.

Two additional forms use the explicit `Flat` presentation: `ExpandableCard-06`
is a single information section and `-07` stacks independent sections. Existing
card forms keep their original appearance.

`ExpandableCard-08` demonstrates a **summary strip**: the traditional header,
an independently interactive always-visible band, and folding details.

Example imports for this page:

```go
import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/meter"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)
```

```go
card.ExpandableCard(model.Open, card.ExpandableCardOptions{
	Title: prop.Str("Environment"), Description: prop.Str("Local workspace"),
	Icon:    icons.Monitor(),
	Summary: func() { ui.Text("Ready").Style(s.SingleLine(true)) },
	Actions: func() {
		button.IconButton("Refresh", icons.RefreshCw(), button.Style{
			Variant: button.Quiet, Size: button.Small,
		}).OnClick(model.RequestRefresh)
	},
}, func() {
	ui.Text(model.Workspace).Selectable()
})
```

Give each object its own `Open` signal, for example `ui.NewSignal(false)`.
The caller owns data, action outcomes and stable object identity. Bind a
changing workspace name with a string signal. Slots build their contents at
mount. Start I/O from actions outside the slot builder.
`Summary` is short, noninteractive metadata; put controls in `Actions`, which
is a sibling of the disclosure trigger. Invoking an action does not fold the
card. A nil open signal keeps a static open panel without a disclosure.

Native Enter/Space toggles the header and exposes its expanded accessibility
state. Escape from inside an open panel folds it and returns focus to the
header; more deeply scoped native controls retain their own Escape handling.
Folded details remain built with `Hidden`, preserving native editor undo,
selection and scroll state. They take no layout room, input or accessibility
focus while folded. This is suitable for bounded information panels, not an
eager substitute for a large or virtualized tree.

`Leading` optionally replaces `Icon` with a custom noninteractive leading
control—for example, `ExpandableCard-03` renders `progressring.Ring` in
`Leading` alongside its numeric summary counter and an inline
`todo.List` (`x/todo`) in the expandable body. `Overview` builds an optional
always-visible region below the header for readouts that must remain visible
while folded, such as `ContextUsage`'s actual percentage and usage track. The
details use a softer surface and a painted divider; the divider does not add a
layout gap. The shared appearance uses Mila typography, a 5-DIP radius (`tok.Radius.Card` with the default radius scale),
softened edge and weak shadow. Card header icons leave 12 DIP before the
title/description group, keeping single-line and two-line headings comfortably
separated from their leading mark.

Opening reveals real intrinsic height and fades the content after room appears;
closing reverses the same native progress. Rapid toggles reverse from the
current position. Height and optional width changes follow `theme.WithReducedMotion`
and system reduced motion; native hover-color transitions may still fade. Content and data
updates remain independent of disclosure state.

Omit widths for a fixed host column. Optional positive `Width` and
`ExpandedWidth` specify closed/open target widths, clamped to the host.
Changing width reflows text rather than scaling it; use short content or allow
the resulting height change. Width morphing is unsuitable for aligned sidebar
stacks. Long details should wrap; keep title and summary short. The component
does not install a fixed body scroll, global expansion preference, accordion
policy, persistence or application data collector.

`Footer` is an additional synchronous slot below the details that stays visible
while folded. `ContextWindow` uses it for an ongoing operation or receipt; nil
omits the region and its padding. Footer content and actions remain caller-owned.

## Remembering disclosure locally

The caller controls `expanded *ui.Signal[bool]`. Keep it in the original
session's local view preferences, keyed by stable session and section IDs.
Initialize the default once when that preference is first created; `false` is
a saved folded choice, not a missing value. A render or navigation callback
must not reset the preference to the initial default.

When the same session/section appears at another location, bind that control to
the same preference. Each mounted card has its own element identity.
Use the session and section IDs as the preference key. Separate sessions retain separate choices. This preserves disclosure
across navigation without any server request. It does not promise that native
editor history survives an unmount; retained child state while folded has its
own lifetime contract above.

For restart persistence, the host may serialize these boolean preferences in its
existing local settings store and restore them before constructing the view.
The component does not know application session IDs and owns no disk, browser
storage or server synchronization policy.

## Summary strip

Set `OverviewStyle: card.OverviewStrip` with the existing `Overview` slot to
present an independent summary band between the traditional header and details.
The band uses an 8-DIP vertical inset, the shared 12-DIP reading inset, a quiet
theme surface and a softened top divider. It has no fixed height; its supplied
content determines the height. The header retains its existing hover and native
disclosure behavior. Details retain their quieter surface and divider.

```go
usage := model.Usage
usage.Layout = func(overview, breakdown func()) {
	card.ExpandableCard(model.Open, card.ExpandableCardOptions{
		Title:         prop.Str("Storage"),
		Description:   prop.Str("Project files and attachments"),
		OverviewStyle: card.OverviewStrip,
		Overview:      overview,
	}, breakdown)
}
meter.UsageMeter(model.Used, model.Limit, usage)
```

Use `meter.UsageMeterOptions` for `model.Usage`. Pass reactive `ui.FloatValue`
arguments (`model.Used`, `model.Limit`) and a `Segments` closure to update totals
and segments in place. The band
may contain native interactive controls: it is a sibling of the disclosure,
never a child of its button. Hover, clicks, keyboard focus and scoped Escape
handling belong to those controls; clicking empty band space does not fold the
card. Only the details fold. Summary inspection and updates remain available
while folded and survive opening/closing. Content owns its labels, inspection
state and host actions; `ui/card` has no meter dependency.

In `ExpandableCard-08`, the meter's `Layout` places its overview in the summary
band and its real interactive breakdown in the details. Both consume the same
inspection state: hovering a span highlights its matching breakdown, hovering
a breakdown item highlights its span, and pinning works from either region.
The preference for which details are folded is separate from meter inspection.

The zero style `card.OverviewInline` preserves the existing overview layout.
An absent `Overview` adds no band, divider or padding. `Flat` sections retain
their own existing presentation and ignore `OverviewStyle`. The `Summary` slot
remains short noninteractive metadata inside the header; it is separate from
the independently interactive `Overview` band. ContextUsage uses this
summary-strip presentation; ContextWindow retains its existing inline overview.

## Flat sections

Set `Flat: true` for a compact information section with a transparent body,
13-DIP semibold title and a thin bottom divider. The summary sits beside its
title; a small, always-visible disclosure arrow stays at the trailing edge.
`LeadingDisclosure: true` moves that arrow before the title in a flat section,
so a stack keeps one disclosure column even when only some headers have actions.
`RevealActions: true` reserves the action slots while revealing their contents
only on header hover or focus within. Set it false while an action such as
search is open; keyboard focus and activation remain native and independent.
The native trigger has room for its keyboard focus ring inside the section.
Hover adds a faint neutral wash and brightens the arrow; keyboard focus retains
its native ring. No outer card frame or shadow is added.

Stack sections in a zero-gap column. Their 12-DIP reading inset, warm theme and
disclosure behavior match the card family, while tighter title-to-body spacing
and more space across dividers establish a continuous chapter rhythm.
Content owns its row/column alignment; the section does not prescribe a list
model. Prefer plain section headings and reserve optional icons for actual
objects in the content. `Icon` remains available for sections that need one.

```go
// Count styling belongs to the caller; Summary also accepts plain metadata.
count := func(value string) {
	ui.Text(value).Style(
		theme.Style(func(tok *theme.Tokens) s.Attr {
			return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Muted))
		}),
		s.FontFeatures("tnum"),
	)
}
ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.MaxWidth(360), s.Gap(0)).Children(func() {
	card.ExpandableCard(model.DocumentsOpen, card.ExpandableCardOptions{
		Flat: true, Title: prop.Str("Reference documents"),
		Summary: func() { count("3") },
		Actions: func() {
			button.IconButton("Refresh documents", icons.RefreshCw(), button.Style{
				Variant: button.Quiet, Size: button.Small,
			}).OnClick(model.RequestRefresh)
		},
	}, func() {
		ui.Text("Editorial checklist")
		ui.Text("Image guidelines")
		ui.Text("Release notes")
	})
	card.ExpandableCard(model.SavedOpen, card.ExpandableCardOptions{
		Flat: true, Title: prop.Str("Saved views"),
		Summary: func() { count("0") },
	}, func() { ui.Text("No saved views yet.") })
})
```

Flat sections use only `Width` (or fill the host when it is omitted);
`ExpandedWidth` is ignored so a stack keeps a stable column. Titles truncate
visually in narrow hosts while the native disclosure keeps the full accessible
name. Summaries stay caller-styled; a plain muted count is an example composition,
not a built-in interpretation of every summary. Long titles give space to a
bounded summary without pushing out the independent actions. Reserve short
summaries for metadata and place interactive controls in
`Actions`, which stay available while folded. An empty-state body is ordinary
caller content; nil content creates a static header, as with the card form.
Nil expansion signals keep content visible without a disclosure. Keep one
open signal per object and separate scroll states per mounted body and window.
For a changing list, use stable object IDs as the keys for `ui.For`.

The gallery supplies a bounded host column with top and side boundaries; the
sections supply the dividers and final bottom edge. Applications own that
surrounding host; the component itself stays unframed.

The same Enter/Space, Escape, retained editor/undo, hidden-input, reversible
height and reduced-motion contracts apply to both presentations. `Flat` adds
no section registry, accordion policy, persistence, background work or clock.

[Implementation](../../ui/card)
