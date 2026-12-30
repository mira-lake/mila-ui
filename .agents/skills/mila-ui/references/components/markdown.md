---
packages: ["ui/markdown"]
extended: true
---

# Markdown Reader & Stream (`ui/markdown`)

Native Markdown reader and streaming prose renderer built on MyGo `ui/markdown`, with continuous text selection, syntax-themed code fences, heading tracking, a reading focus margin rail, and raw source view.

## Use / Do Not Use

- Use `markdown.Reader` for formatted technical prose, tables, alerts, code fences, and incremental AI message streaming.
- Use `markdown.FocusRail` and `FocusRailScope.Track` when coordinating a shared reading focus indicator across multi-message conversation containers.
- Use `markdown.RawBlock` for raw Markdown source mode.
- Do not use `ui/markdown` for editable documents or virtualized huge logs; use `x/inlineedit` or `ui/codeeditor`.
- Do not interpret `github.com/egoist/mygo/ui/markdown` `Revealed` status as host stream completion; `ReaderOptions.Streaming` reflects host transport truth.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/markdown` (and `github.com/egoist/mygo/ui` for `ui.StringValue`, `ui.Signal`, and `ui.Element`, plus `github.com/mira-lake/mila-ui/ui/prop` for `prop.Text` and `prop.Bool`).
- Reader & rails: `markdown.Reader(&state, source, o)` (`[S ui.StringValue]`, accepting static `string`, `func() string`, `*ui.Signal[string]`, `*ui.Memo[string]`, or `*ui.Async[string]`; for an interface `ui.Reader[string]`, pass its Get method as the getter), `markdown.FocusRail(&railState, railOpts, content)` (`content func(sc *FocusRailScope)`), `markdown.RawBlock(source, scroll, height)`, `markdown.ReadingMarkdown()`, `markdown.FormatJSON(source)`.
- Config & state types: `markdown.State` (with runtime `State.SetStyle`, `State.SetColorMode`, `State.SetFocusRail`, `State.SetWrapCode`, `State.SetFindOpen`, `State.SetFindQuery`), `markdown.ReaderOptions` (reactive `Title`, `Label` as `prop.Text`, `Streaming`, `Paused` as `prop.Bool`; mount-time static `Height`, `BodySize`, `Style`, `ColorMode`, `Theme`, `Controls`, `CopySource`, `CopyCode`, `HideHeader`, `TrackHeadings`, `FocusRail`, `Find`, `Actions`), `markdown.Heading`, `markdown.FocusRailState` (zero value enabled; toggle live via `FocusRailState.SetEnabled`), `markdown.FocusRailOptions` (`Height`), `markdown.FocusRailScope`, `markdown.FocusBlock`.
- Forms: `MarkdownReader-01..MarkdownReader-18` (typography, inline text, lists/tasks, quotes/alerts, tables, links/anchors, code fences, wrapping, palettes/density, source mode, fallbacks, TOC headings, focus margin rail, streaming append/incomplete syntax/selection/follow).

## State, Identity & Host Ownership

- No public `Close()` method exists on `ui/markdown`. Retain one zero-value `markdown.State` per document/message and window (passing `nil` uses an element-local fallback state; wrap in `ui.DynamicOn` to swap state owners or reconfigure static mount-time options). Chain `.Key(...)` on the returned `ui.Element` in lists, and use `FocusRailScope.Track(key, content)` with a stable sibling key inside `FocusRail`. Call `markdown.State.Reset()` and `markdown.FocusRailState.Reset()` to stop animation loops and clear transient mount state while keeping the states reusable.
- Host owns source strings, streaming append/completion (`ReaderOptions.Streaming` via `prop.Flag` or a `func() bool` getter), and link/image/custom-block callbacks on `State.Native` (call `State.Refresh()` after modifying `State.Native` on a mounted reader). Each mount reads `State.Native.WrapCode` before building the header. Use `State.SetWrapCode` for live changes. The first asynchronous source update refreshes heading tracking, table layout and copy feedback.

## Key Contracts & Pitfalls

- Set `ReaderOptions.Paused` (`prop.True`, `prop.Flag`, or a `func() bool` getter) when hiding a retained reader so streaming animations flush without canceling host work; remember that native MyGo clears shared selection when hidden.
- `ReaderOptions.CopySource` copies the exact supplied source string with a receipt badge, whereas `ReaderOptions.CopyCode` enables per-fence code copy once a fence closes. Documents with at most 32,768 nestable inline delimiters (`*`, `_`, `~`, `![`, including inside inline code spans) pass straight through with progressive reveal; above that total, updates appear at once until switching back within the ceiling, and any paragraph, heading, or table cell above 32,768 delimiters renders verbatim as plain text.
- Set `ReaderOptions.TrackHeadings: true` before reading `State.Headings()` or calling `State.ScrollToHeading(id, offset)`. In a bounded reader, host jumps while disabled or paused are immediate and still update `State.NavigationHeading()`. Use `State.SetFindOpen` / `State.SetFindQuery` / `State.FindCurrent` / `State.FindCount` to drive or bind document find state. A match in a bounded reader supersedes pending heading navigation. Search skips invisible inline anchors. Custom header actions stay mounted when find becomes unavailable. When find closes from the search bar or streaming hides the focused Find button, focus returns to the document without scrolling. If a focused code copy button disappears, focus moves to the open search field or back to the document. The document becomes focusable on handoff and stays out of the Tab order. With `State.Native.ShareSelection` enabled, the outer container still owns text selection. When that container is a `Selectable` `ui.List` using `FollowEnd()`, latch a pause on any non-empty `SelectedTexts()` while streaming and call `HoldPlace()` before layout while still at the end, visible, and growing. Once growth moves past the end, native `FollowEnd()` holds the position even if the selection clears, and calling `ScrollToEnd()` or letting the user scroll back to the end resumes following without re-pausing on the prior selection.
- `ReaderOptions.FocusRail` (toggled live via `State.SetFocusRail`) tracks the active top-level reading block in the leading margin (`State.FocusRailBlock`, `State.FocusRailRange`) while preserving `TrackHeadings` and caller `State.Native.Block` hooks.
- Chain native `.Disabled(...)` on the returned `ui.Element` to disable reader or rail interaction; configure reduced motion via `theme.WithReducedMotion` or `motion.Adopt` to snap reveal and focus-rail transitions immediately with zero idle frames.
- Without explicit host renderers (`State.Native`), `LoadImage`, math, HTML, and `mermaid` blocks fall back cleanly to readable descriptions or source blocks without network I/O or execution.

## Layout & Sizing

- Set `ReaderOptions.FileLinks` with a pure `FileLabel(dest)` for the full path tooltip and `OnOpen(dest)` for navigation. Return an empty label to preserve ordinary links. Optionally map inline code through `CodeTarget`. Fenced examples and source text stay intact. Validate access when opening.
- For long mixed replies use `markdown.Reader(nil, source, o)` with `ReaderOptions.HideHeader`, zero height and a per-message `*markdown.FlowLayout` in `ReaderOptions.Flow`. It keeps section heights across mounts. Opening the text context menu or invoking Select All can mount every section. A retained state, custom theme, find, heading tracking or focus rail keeps a single view.
- Set `ReaderOptions.Height` or `FocusRailOptions.Height` above zero for a bounded scroll viewport. At zero, the content determines the height and the rail does not track an outer scroll view.
- `ReaderOptions.BodySize` scales headings, code, and block spacing proportionally (`1.7` prose line height); `ReaderOptions.ColorMode` leaves automatic mode transparent over host surfaces.
- Native tables automatically tighten column widths to fit the available reader width. A positive `ReaderOptions.Theme.TableMaxColumn` takes precedence over automatic fitting. During streaming, a mounted reader can defer a column-only layout change until the stream ends.

## Related & Next Hop

- Streaming prose, code fences, and AI surfaces: [patterns-code-and-ai.md](../patterns-code-and-ai.md)
- Standalone single-image zoom stage: [image-viewer.md](image-viewer.md)
