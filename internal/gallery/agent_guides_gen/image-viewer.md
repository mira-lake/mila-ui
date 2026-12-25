---
packages: ["ui/imageviewer"]
---

# Image Viewer (`ui/imageviewer`)

Single-image zoom and pan modal stage with continuous shared-bounds flight from a live thumbnail trigger, cursor-anchored zooming, clamped drag panning, and generation-checked asynchronous image upgrades.

## Use / Do Not Use

- Use `imageviewer.Thumbnail` with `imageviewer.Viewer` for single-image inspection that expands from an inline card or trigger and flies back on dismissal.
- Use `State.Open` and `State.Apply` when upgrading a preview image asynchronously to a higher-resolution decoded `*ui.Bitmap` or `*ui.SVG`.
- Do not use `ui/imageviewer` for multi-image galleries, masonry grids, or Markdown attachment previews (`components/markdown.md` owns `markdown.MediaCard` and `markdown.ImagePreview`).
- Do not share one `imageviewer.State` across multiple windows or store mounted `ui.Element` values inside it.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/imageviewer`.
- Primary calls: `imageviewer.Thumbnail(&state, item, thumbOpts)` (generic over `imageviewer.ItemValue`, accepting a static `imageviewer.Item` or a `func() imageviewer.Item` getter such as a signal or memo getter, paired with `imageviewer.ThumbnailOptions` including `Radius` defaulting to panel radius when non-positive) and `imageviewer.Viewer(&state, opts)` (with `imageviewer.Options`: `Label`, `Actions`, `HideCaption`). Dynamic labels use `prop.Text`; disable via `.Disabled(...)` on the returned `ui.Element` and control reduced motion via `theme.WithReducedMotion`.
- Types: `imageviewer.State`, `imageviewer.Trigger`, `imageviewer.Item`, `imageviewer.ItemValue`, `imageviewer.Origin`, `imageviewer.Request`, `imageviewer.Options`, `imageviewer.ThumbnailOptions`.
- Forms: `ImageViewer-01..ImageViewer-02` (standard shared-bounds diagram viewer with caption/actions; aspect-ratio switcher across tall, wide, and compact images).

## State, Identity & Host Ownership

- Retain one `imageviewer.State` per window or owner (passing nil `state` to `Viewer` returns an empty `ui.Element{}`). `Thumbnail` binds `Item.Trigger` (or a local `Trigger`) automatically; for custom openers, retain an `imageviewer.Trigger` and call `Trigger.Bind(el)` inside that opener's branch. Key dynamic thumbnail lists with `ui.For`.
- Every `imageviewer.Item` carries `Item.Origin` (`Origin{Window, Source, Item}`) identifying a distinct occurrence so focus return, flight geometry, and invalidation never cross-wire repeated assets.
- No public `Close()` method exists on `ui/imageviewer`. Call `State.Dismiss()` to dismiss unconditionally, advance the generation token, and release retained `Image` and `Trigger` references while keeping the state reusable via `Open`; call `State.Invalidate(origin)` to dismiss only if that occurrence is active.
- Host loaders mutate `State` on the UI thread (via `Window.Update` or `c.Post`) with `State.Apply(req, updatedItem)`, which rejects stale generations or mismatched origins; inside `Options.Actions`, capture `State.Request()` when built and verify it on click.

## Key Contracts & Pitfalls

- Initial fit uses `min(1.0, min(stageW/iw, stageH/ih))` so small emblems render crisp at `100%` (`1:1`) without blurry upscaling while large diagrams fit the stage.
- Manual zoom upgrades via `State.Apply` preserve the on-screen DIP width proportionally so higher-resolution replacements do not cause a sudden viewport jump.
- When `Item.Trigger` points to an unmounted or offscreen `imageviewer.Trigger` with zero bounds, open and close degrade cleanly to a centered scale-fade instead of flying to `(0, 0)`.
- `State.ActualSize()` (`1` key), `State.Fit()` / `State.Reset()` (`0` key), `State.ZoomIn()` (`=`/`+`), `State.ZoomOut()` (`-`), arrow panning, wheel/double-click cursor zoom, and `Escape` dismissal share unified viewport math; dragging never misfires backdrop click dismissal.

## Related & Next Hop

- Modal scrim, focus return, and overlay layers: [patterns-overlays.md](../patterns-overlays.md)
- Semantic tokens and surface behavior: [theme-and-tokens.md](../theme-and-tokens.md)
