---
packages: ["ui/tableofcontents"]
---

# Table of Contents (`ui/tableofcontents`)

Compact document-heading directory (`tableofcontents.Navigation`) with a continuous reading-progress lane, smooth active-marker tracking, and pure progress calculation (`tableofcontents.Progress`).

## Use / Do Not Use

- Use `tableofcontents.Navigation` beside or above long documents (such as `ui/markdown` `MarkdownReader` with `TrackHeadings: true`) to navigate headings and display reading progress.
- Use `tableofcontents.Progress` when computing the active heading index and lane fraction directly from host scroll metrics.
- Do not expect `ui/tableofcontents` to parse Markdown, perform article scrolling, or manage URL fragments; the host supplies `[]Item` and executes `Options.OnNavigate`.
- Do not use `tableofcontents.Navigation` as an application sidebar or tree navigation; use `x/sidebar`.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/tableofcontents`.
- Primary call & helper: `tableofcontents.Navigation(st, items, reading, o)` (`items` satisfies `ui.ListValue[tableofcontents.Item]`; `reading` satisfies `tableofcontents.ReadingValue`: static `tableofcontents.Reading` or a `func() tableofcontents.Reading` getter from a signal or memo, not `*ui.Signal` or `*ui.Memo` directly) and `tableofcontents.Progress(items, r)` returning `(activeIndex int, fraction float32)`.
- Types: `tableofcontents.State`, `tableofcontents.Item` (`ID`, `Label`, `Level`, `Position`), `tableofcontents.Reading` (`Y`, `Max`, `Height`, `Offset`, `ActiveID`), `tableofcontents.Options` (`Label prop.Text`, `Height`, `OnNavigate`). Configure reduced motion via `theme.WithReducedMotion` or `motion.Adopt`.
- Forms: `TableOfContents-01` (side-by-side or stacked article table of contents paired with `markdown.Reader`).

## State, Identity & Host Ownership

- Retain one `*tableofcontents.State` per mounted directory and window (never copy after first use); passing `nil` falls back to element-local state scoped to the mounted navigation.
- Caller owns `items` (`ui.ListValue[tableofcontents.Item]` in document order with measured content `Position` in DIPs) and `reading` (`tableofcontents.ReadingValue` derived from the article's `*ui.ScrollState`).
- Pass a reactive `ui.ListValue` for `items` and a `func() tableofcontents.Reading` getter (from a signal or memo) for `reading` (keeping them separate lets scrolling update progress without rebuilding headings) so updates apply in place without remounting rows or dropping focus.
- Call `tableofcontents.State.Reset()` to stop scrolling and clear pending reveals and manual scroll history. The state retains mounted rows and the active heading's position so an unchanged heading does not trigger another scroll. It is nil-safe and idempotent. Unmounting releases row references automatically and leaves the state ready for reuse.
- The host owns heading extraction, document scrolling inside `Options.OnNavigate(id)`, and matching `Reading.Offset` to the jump target offset.

## Key Contracts & Pitfalls

- Pass the exact same top `Offset` used in `Reading.Offset` when scrolling the article inside `Options.OnNavigate` (e.g., `markdown.State.ScrollToHeading`), and pass `markdown.State.NavigationHeading()` as `Reading.ActiveID` so clicked short headings near the bottom stay active after scrolling settles.
- Give each `Item` a unique nonempty `ID`; duplicate IDs keep separate focus slots in document order, while unique IDs are required for unambiguous navigation. Never reuse stale `Position` offsets after source replacement (`Progress` returns `-1` before the first heading and advances down through the viewport near the bottom).
- Bound directory height explicitly via `Options.Height` (default max height 360 DIP) or container constraints; manual scrolling inside the directory pauses auto-reveal of the active row for 2s without running an idle timer.
- Scoped `theme.WithReducedMotion`, window `motion.Adopt`, and system reduced motion snap marker easing and directory reveal immediately.

## Related & Next Hop

- Markdown reader integration (`TrackHeadings`): [markdown.md](markdown.md)
- Sidebar tree navigation: [sidebar.md](sidebar.md)
