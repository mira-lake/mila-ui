---
packages: ["ui/markdown"]
extended: true
---

# Markdown Reader & Stream (`ui/markdown`)

Native Markdown reader and streaming prose renderer built on MyGo `ui/markdown`, with continuous text selection, syntax-themed code fences, heading tracking, a reading focus margin rail, raw source view, and media preview support.

## Use / Do Not Use

- Use `markdown.MarkdownReader` for formatted technical prose, tables, alerts, code fences, and incremental AI message streaming.
- Use `markdown.FocusRail` and `FocusRailScope.Track` when coordinating a shared reading focus indicator across multi-message conversation containers.
- Use `markdown.MediaCard` and `markdown.ImagePreviewSurface` for Markdown attachment cards and scrollable image preview dialogs, or `markdown.RawBlock` for raw Markdown source mode.
- Do not use `ui/markdown` for editable documents or virtualized huge logs; use `ui/inlineedit` or `ui/codeeditor`.
- Do not interpret `github.com/egoist/mygo/ui/markdown` `Revealed` status as host stream completion; `MarkdownReaderOptions.Streaming` reflects host transport truth.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/markdown`.
- Reader & rails: `markdown.MarkdownReader(c, &state, source, o)`, `markdown.FocusRail(c, &railState, railOpts, content)`, `markdown.RawBlock(c, source, scroll, height)`, `markdown.ReadingMarkdown(c)`.
- Capability & formatting helpers: `markdown.FindAvailable()`, `markdown.HeadingTrackingAvailable()`, `markdown.FormatJSON(source)`.
- Media preview: `markdown.MediaCard(c, item)`, `markdown.ImagePreviewSurface(c, &preview, actions...)` with `markdown.ImagePreview`, `markdown.MediaItem`, `markdown.MediaRef`, `markdown.MediaRequest`, `markdown.MediaAvailability`.
- Config & state types: `markdown.State`, `markdown.MarkdownReaderOptions`, `markdown.Heading`, `markdown.FocusRailState`, `markdown.FocusRailOptions`, `markdown.FocusRailScope`, `markdown.FocusBlock`.
- Forms: `MarkdownReader-01..MarkdownReader-14`, `MarkdownStream-01..MarkdownStream-04` (typography, inline text, lists/tasks, quotes/alerts, tables, links/anchors, code fences, wrapping, palettes/density, source mode, fallbacks, TOC headings, focus margin rail, streaming append/incomplete syntax/selection/follow).

## State, Identity & Host Ownership

- Key every `markdown.MarkdownReader` with a stable `c.Key(...)` matching the document or message identity; retain one `markdown.State` per mounted surface and never copy it after first use (`State.Native` holds caches and `State.Scroll`).
- Keep `markdown.ImagePreviewSurface` mounted alongside its `markdown.ImagePreview` state; call `ImagePreview.Close()` when retiring the preview owner (or `ImagePreview.Invalidate(ref)` on occurrence removal) to clear the active modal state and drop stale async `ImagePreview.Apply` updates.
- Host owns source strings, streaming append/completion (`MarkdownReaderOptions.Streaming`), link/image/custom-block callbacks on `State.Native`, and `MediaItem.Preview`/`MediaItem.OnDownload` actions.

## Key Contracts & Pitfalls

- Set `MarkdownReaderOptions.Paused: true` when hiding a retained reader so streaming animations flush without canceling host work; remember that native MyGo clears shared selection when hidden.
- `MarkdownReaderOptions.CopySource` copies the exact supplied source string with a receipt badge, whereas `MarkdownReaderOptions.CopyCode` enables per-fence code copy once a fence closes.
- Set `MarkdownReaderOptions.TrackHeadings: true` before reading `State.Headings(c)` or calling `State.ScrollToHeading(c, id, offset)`; `HeadingTrackingAvailable()` and `FindAvailable()` report native SDK capability.
- `MarkdownReaderOptions.FocusRail` tracks the active top-level reading block in the leading margin (`State.FocusRailBlock`, `State.FocusRailRange`) while preserving `TrackHeadings` and caller `State.Native.Block` hooks.
- Setting `MarkdownReaderOptions.ReduceMotion: true` snaps reveal and focus-rail transitions immediately with zero idle frames.
- Without explicit host renderers (`State.Native`), `LoadImage`, math, HTML, and `mermaid` blocks fall back cleanly to readable descriptions or source blocks without network I/O or execution.

## Layout & Sizing

- Positive `MarkdownReaderOptions.Height` creates a bounded scrollable reader viewport; zero `Height` flows inline inside parent message lists.
- `MarkdownReaderOptions.BodySize` scales headings, code, and block spacing proportionally (`1.7` prose line height); `MarkdownReaderOptions.ColorMode` leaves automatic mode transparent over host surfaces.
- Native tables automatically tighten column widths to fit the available reader width. A positive `MarkdownReaderOptions.Theme.TableMaxColumn` takes precedence over automatic fitting.

## Related & Next Hop

- Streaming prose, code fences, and AI surfaces: [patterns-code-and-ai.md](../patterns-code-and-ai.md)
- Standalone single-image zoom stage: [image-viewer.md](image-viewer.md)
