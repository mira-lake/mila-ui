# Table of contents

`ui/tableofcontents` owns a compact navigation landmark, heading lanes and reading
progress. It accepts document-order `Item` values with unique IDs, visible labels,
levels and measured content positions. Parsing, URL routing, persistence and the
actual article scroll belong to the host. Keep one `State` per mounted directory.

Pass the article's actual `ScrollState.Y()`, `MaxY()`, viewport height and top offset
as `Reading`. Use that same offset when handling `Options.OnNavigate`. `Progress`
returns the active section and its fraction; before the first heading it returns
-1, and near the bottom the reading line descends through the viewport so the
last short section can be reached. Directory height is bounded independently.
Native buttons provide Tab and Enter; arrows and Home/End move directory focus.

`TableOfContents-01` consumes the existing public Markdown reader with a real
long article. Enable `ReaderOptions.TrackHeadings`, then project
`reader.Headings()` to `Item`. `reader.ScrollToHeading(id, offset)` uses the
reader's own native smooth scroll, which manual scrolling interrupts.

The Markdown bridge inserts zero-height markers before the default native
heading renderer through the native block hook so the original
renderer, parser caches, source and continuous selection remain in place.
Heading identities combine a source revision digest and source byte offsets.
Never reuse positions after source replacement. Labels come from parser inline
text, including Unicode, repeated headings and formatting; fenced code contributes
no headings. Existing block hooks still run.

The reader publishes measured headings after layout. `Headings()` returns a
detached snapshot and subscribes reactive callers to changes. It can be empty
before the first measurement or during source replacement. The reader lays out
the full article.

Native manual scroll input cancels navigation; repeated clicks restart the same
measured jump. `NavigationHeading` keeps a clicked short section current after
its glide settles and clears on manual article input. Pass this as
`Reading.ActiveID` to control the text's current state while the line continues
following the actual reading position. Focus stays in the navigation, allowing
another keyboard choice without a second document reveal.

An active row is revealed inside the directory when its section changes. Manual
directory scrolling suppresses automatic reveal for two seconds; no timer runs
while it is idle. In narrow parents, switch the host layout container from a
row to a column so a shorter directory sits above the full article (`Navigation`
does not change outer row/column direction itself).
Rows wrap naturally and the measured lane follows their actual heights.

Scoped `theme.WithReducedMotion`, window `motion.Adopt`, and the native reduced-motion preference disable marker
easing. The full lane's sampled geometry and native path are cached by measured
rows and levels. The read stroke and marker use those same points; source text is
never parsed by the directory. The directory tracks viewport changes without
a polling worker.

## Host composition

Import `slices`, `github.com/egoist/mygo/ui`,
`github.com/mira-lake/mila-ui/ui/markdown`,
`github.com/mira-lake/mila-ui/ui/prop` and
`github.com/mira-lake/mila-ui/ui/tableofcontents`. Retain a `markdown.State`
named `reader` and a `tableofcontents.State` named `directory` per document
and window. Mount both in a column or put them in separate columns for a
side-by-side article. Pass the article as a string or a string signal.

```go
const height, offset = 460, 20
markdown.Reader(&reader, source,
	markdown.ReaderOptions{Height: height, TrackHeadings: true})

items := ui.NewMemoFunc(func() []tableofcontents.Item {
	headings := reader.Headings()
	items := make([]tableofcontents.Item, 0, len(headings))
	for _, h := range headings {
		if h.Level < 2 {
			continue // The article title already identifies the page.
		}
		items = append(items, tableofcontents.Item{
			ID: h.ID, Label: h.Label, Level: h.Level - 1, Position: h.Position,
		})
	}
	return items
}, slices.Equal)
scroll := reader.Scroll()
reading := ui.NewMemo(func() tableofcontents.Reading {
	return tableofcontents.Reading{
		Y: scroll.Y(), Max: scroll.MaxY(), Height: height, Offset: offset,
		ActiveID: reader.NavigationHeading(),
	}
})
tableofcontents.Navigation(&directory, items.Get, reading.Get, tableofcontents.Options{
	Label: prop.Str("On this page"), Height: 320,
	OnNavigate: func(id string) { reader.ScrollToHeading(id, offset) },
})
```

Passing `items` (`ui.ListValue[Item]`) and `reading` (`ReadingValue`) separately
lets scrolling update progress without rebuilding the heading list.
Caller-owned headings from other content engines can use the directory directly.

Current text uses the strongest native text role and weight; read text is quieter,
and the accent remains on the shared lane and marker. Hover fill and native
keyboard focus are distinct from reading state. Viewport size changes
reveal the current item again, with a small inset at the directory edges.

[Implementation](../../ui/tableofcontents)
