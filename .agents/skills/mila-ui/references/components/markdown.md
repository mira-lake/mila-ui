---
packages: ["ui/markdown"]
extended: true
---

# Markdown Reader & Stream (`ui/markdown`)

Native Markdown reader and streaming prose renderer built on MyGo `ui/markdown`, with continuous text selection, syntax-themed code fences, heading tracking, a reading focus margin rail, raw source view, and media preview support.

## Use / Do Not Use

- Use `markdown.Reader` for formatted technical prose, tables, alerts, code fences, and incremental AI message streaming.
- Use `markdown.FocusRail` and `FocusRailScope.Track` when coordinating a shared reading focus indicator across multi-message conversation containers.
- Use `markdown.MediaCard` and `markdown.ImagePreviewSurface` for Markdown attachment cards and scrollable image preview dialogs, or `markdown.RawBlock` for raw Markdown source mode.
- Do not use `ui/markdown` for editable documents or virtualized huge logs; use `ui/inlineedit` or `ui/codeeditor`.
- Do not interpret `github.com/egoist/mygo/ui/markdown` `Revealed` status as host stream completion; `MarkdownReaderOptions.Streaming` reflects host transport truth.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/markdown` (and `github.com/egoist/mygo/ui` for `ui.StringValue`, `ui.Signal`, and `ui.Element`, plus `github.com/mira-lake/mila-ui/ui/prop` for `prop.Text` and `prop.Bool`).
- Reader & rails: `markdown.Reader(&state, source, o)` (`[S ui.StringValue]`, accepting static `string`, `func() string`, `*ui.Signal[string]`, `*ui.Memo[string]`, or `*ui.Async[string]`; for an interface `ui.Reader[string]`, pass its Get method as the getter), `markdown.FocusRail(&railState, railOpts, content)` (`content func(sc *FocusRailScope)`), `markdown.RawBlock(source, scroll, height)`, `markdown.ReadingMarkdown()`, `markdown.FormatJSON(source)`.
- Media preview: `markdown.MediaCard(item)`, `markdown.ImagePreviewSurface(&preview, actions...)` with `markdown.ImagePreview`, `markdown.MediaItem`, `markdown.MediaRef`, `markdown.MediaRequest`, `markdown.MediaAvailability`.
- Config & state types: `markdown.State` (with runtime `State.SetStyle`, `State.SetColorMode`, `State.SetFocusRail`, `State.SetWrapCode`, `State.SetFindOpen`, `State.SetFindQuery`), `markdown.MarkdownReaderOptions` (reactive `Title`, `Label` as `prop.Text`, `Streaming`, `Paused` as `prop.Bool`; mount-time static `Height`, `BodySize`, `Style`, `ColorMode`, `Theme`, `Controls`, `CopySource`, `CopyCode`, `HideHeader`, `TrackHeadings`, `FocusRail`, `Find`, `Actions`), `markdown.Heading`, `markdown.FocusRailState` (zero value enabled; toggle live via `FocusRailState.SetEnabled`), `markdown.FocusRailOptions` (`Height`), `markdown.FocusRailScope`, `markdown.FocusBlock`.
- Forms: `MarkdownReader-01..MarkdownReader-14`, `MarkdownStream-01..MarkdownStream-04` (typography, inline text, lists/tasks, quotes/alerts, tables, links/anchors, code fences, wrapping, palettes/density, source mode, fallbacks, TOC headings, focus margin rail, streaming append/incomplete syntax/selection/follow).

## State, Identity & Host Ownership

- No public `Close()` method exists on `ui/markdown`. Retain one zero-value `markdown.State` per document/message and window (passing `nil` uses an element-local fallback state; wrap in `ui.DynamicOn` to swap state owners or reconfigure static mount-time options). Chain `.Key(...)` on the returned `ui.Element` in lists, and use `FocusRailScope.Track(key, content)` with a stable sibling key inside `FocusRail`. Call `markdown.State.Reset()` and `markdown.FocusRailState.Reset()` to stop animation loops and clear transient mount state while keeping the states reusable.
- Keep `markdown.ImagePreviewSurface` mounted alongside its `markdown.ImagePreview` state; call `ImagePreview.Dismiss()` (or `ImagePreview.Invalidate(ref)` on occurrence removal) to close the active modal overlay, stop scroll inertia, and drop stale async `ImagePreview.Apply` updates while keeping the preview reusable via `Open`.
- Host owns source strings, streaming append/completion (`MarkdownReaderOptions.Streaming` via `prop.Flag` or a `func() bool` getter), link/image/custom-block callbacks on `State.Native` (call `State.Refresh()` after modifying `State.Native` on a mounted reader), and `MediaItem.Preview`/`MediaItem.OnDownload` actions.

## Key Contracts & Pitfalls

- Set `MarkdownReaderOptions.Paused` (`prop.True`, `prop.Flag`, or a `func() bool` getter) when hiding a retained reader so streaming animations flush without canceling host work; remember that native MyGo clears shared selection when hidden.
- `MarkdownReaderOptions.CopySource` copies the exact supplied source string with a receipt badge, whereas `MarkdownReaderOptions.CopyCode` enables per-fence code copy once a fence closes.
- Set `MarkdownReaderOptions.TrackHeadings: true` before reading `State.Headings()` or calling `State.ScrollToHeading(id, offset)`. Use `State.SetFindOpen` / `State.SetFindQuery` / `State.FindCurrent` / `State.FindCount` to drive or bind document find state.
- `MarkdownReaderOptions.FocusRail` (toggled live via `State.SetFocusRail`) tracks the active top-level reading block in the leading margin (`State.FocusRailBlock`, `State.FocusRailRange`) while preserving `TrackHeadings` and caller `State.Native.Block` hooks.
- Chain native `.Disabled(...)` on the returned `ui.Element` to disable reader or rail interaction; configure reduced motion via `theme.WithReducedMotion` or `motion.Adopt` to snap reveal and focus-rail transitions immediately with zero idle frames.
- Without explicit host renderers (`State.Native`), `LoadImage`, math, HTML, and `mermaid` blocks fall back cleanly to readable descriptions or source blocks without network I/O or execution.

## Layout & Sizing

- Set `MarkdownReaderOptions.FileLinks` with a pure `FileLabel(dest)` for the full path tooltip and `OnOpen(dest)` for navigation. Return an empty label to preserve ordinary links. Optionally map inline code through `CodeTarget`. Fenced examples and source text stay intact. Validate access when opening.
- For long mixed replies use `markdown.Reader(nil, source, o)` with `MarkdownReaderOptions.HideHeader`, zero height and a per-message `*markdown.FlowLayout` in `MarkdownReaderOptions.Flow`. It keeps section heights across mounts. Select All can mount every section. A retained state, custom theme, find, heading tracking or focus rail keeps a single view.
- Positive `MarkdownReaderOptions.Height` creates a bounded scrollable reader viewport; zero `Height` flows inline inside parent message lists.
- `MarkdownReaderOptions.BodySize` scales headings, code, and block spacing proportionally (`1.7` prose line height); `MarkdownReaderOptions.ColorMode` leaves automatic mode transparent over host surfaces.
- Native tables automatically tighten column widths to fit the available reader width. A positive `MarkdownReaderOptions.Theme.TableMaxColumn` takes precedence over automatic fitting. During streaming, a mounted reader can defer a column-only layout change until the stream ends.

## Related & Next Hop

- Streaming prose, code fences, and AI surfaces: [patterns-code-and-ai.md](../patterns-code-and-ai.md)
- Standalone single-image zoom stage: [image-viewer.md](image-viewer.md)
