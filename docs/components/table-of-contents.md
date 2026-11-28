# Table of contents

`ui/tableofcontents` owns a compact navigation landmark, heading lanes and reading
progress. It accepts document-order `Item` values with unique IDs, visible labels,
levels and measured content positions. Parsing, URL routing, persistence and the
actual article scroll belong to the host. Keep one `State` per mounted directory.

Pass the article's actual `ScrollState.Y`, `MaxY`, viewport height and top offset
as `Reading`. Use that same offset when handling `Options.OnNavigate`. `Progress`
returns the active section and its fraction; before the first heading it returns
-1, and near the bottom the reading line descends through the viewport so the
last short section can be reached. Directory height is bounded independently.
Native buttons provide Tab and Enter; arrows and Home/End move directory focus.

`TableOfContents-01` consumes the existing public Markdown reader with a real
long article. Enable `MarkdownReaderOptions.TrackHeadings`, then project
`reader.Headings(c)` to `Item`. `reader.ScrollToHeading(c, id, offset)` uses the
reader's own native smooth scroll, which manual scrolling interrupts.

The Markdown bridge inserts zero-height markers before the default native
heading renderer through `Options.Block`, returning false so the original
renderer, parser caches, source and continuous selection remain in place.
Heading identities combine a source revision digest and source byte offsets.
Never reuse positions after source replacement. Labels come from parser inline
text, including Unicode, repeated headings and formatting; fenced code contributes
no headings. Existing block hooks still run.

The enhanced SDK's frame-scoped `ui.AfterLayout` publishes committed geometry
and requests a further view only when dimensions or heading positions change.
This covers reflow and asynchronous image size changes. The official SDK branch
compiles and measures the previous committed layout on subsequent views; it
has no post-layout notification and cannot promise immediate asynchronous layout
refresh. Neither branch virtualizes Markdown blocks.

Native manual scroll input cancels navigation; repeated clicks restart the same
measured jump. `NavigationHeading` keeps a clicked short section current after
its glide settles and clears on manual article input. Pass this as
`Reading.ActiveID` to control the text's current state while the line continues
following the actual reading position. Focus stays in the navigation, allowing
another keyboard choice without a second document reveal.

An active row is revealed inside the directory when its section changes. Manual
directory scrolling suppresses automatic reveal for two seconds; no timer runs
while it is idle. Narrow parents put a shorter directory above the full article.
Rows wrap naturally and the measured lane follows their actual heights.

`Options.ReduceMotion` and the native reduced-motion preference disable marker
easing. The full lane's sampled geometry and native path are cached by measured
rows and levels. The read stroke and marker use those same points; source text is
never parsed by the directory. The optional layout callback is event driven,
without a persistent timer or polling worker.

## Host composition

When upgrading, rename `Options.ReducedMotion` to `Options.ReduceMotion` in
field references and keyed literals.

```go
// Retain reader (markdown.State) and directory
// (tableofcontents.State) independently for each document/window.
markdown.MarkdownReader(c.Key("article"), &reader, source,
    markdown.MarkdownReaderOptions{Height: 460, TrackHeadings: true})
headings := reader.Headings(c)
items := make([]tableofcontents.Item, 0, len(headings))
for _, h := range headings {
    if h.Level < 2 { continue } // The article title already identifies the page.
    items = append(items, tableofcontents.Item{
        ID: h.ID, Label: h.Label, Level: h.Level - 1, Position: h.Position,
    })
}
tableofcontents.Navigation(c.Key("contents"), &directory, items,
    tableofcontents.Reading{
        Y: reader.Scroll.Y, Max: reader.Scroll.MaxY, Height: 460, Offset: 20,
        ActiveID: reader.NavigationHeading(),
    }, tableofcontents.Options{
        Label: "On this page", Height: 320,
        OnNavigate: func(id string) { reader.ScrollToHeading(c, id, 20) },
    })
```

Import `github.com/mira-lake/mila-ui/ui/markdown` and
`github.com/mira-lake/mila-ui/ui/tableofcontents`. Arrange the two calls in
separate native columns for a side-by-side article. Caller-owned headings from
other content engines can use the directory directly without Markdown.

Current text uses the strongest native text role and weight; read text is quieter,
and the accent remains on the shared lane and marker. Hover fill and native
keyboard focus are distinct from reading state. The official SDK measures committed geometry in the first paint callback after each build. The enhanced SDK measures in `AfterLayout`. On either SDK, viewport size changes
reveal the current item again, with a small inset at the directory edges.

[Implementation](../../ui/tableofcontents)
