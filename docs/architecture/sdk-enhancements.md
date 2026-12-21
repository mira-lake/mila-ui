# MyGo SDK and component behavior

Mila UI builds the native Gallery, Web Gallery and standalone documentation examples against the same MyGo version. [go.mod](../../go.mod) pins `github.com/egoist/mygo` at `v1.0.0-beta.14`. [go.sum](../../go.sum) records its checksums.

## Build a consumer app

Import the component packages you need from `github.com/mira-lake/mila-ui/ui`. Use the Go version specified by the module, run `go mod tidy` in your application, then check the selected SDK and build.

```sh
go list -m github.com/egoist/mygo
go build ./...
```

To verify this checkout, run `python3 scripts/build_job.py -- python3 scripts/check-sdk.py`. The check compares the direct requirement, selected module and source files with the pinned version and checksum. A local replacement or modified SDK fails verification. The [standalone examples](../contributing/README.md) exercise the public imports.

## Selected row outline

Use `motion.RowSelectionBorderStyle` to draw a selected row's outline inside its bounds. The stroke leaves row geometry unchanged. A transparent color or a nonpositive or nonfinite width disables it. For a retained list or table, use `motion.ApplyRowMotion` or `motion.ApplyTableRowMotion` to control movement separately from selection.

## Markdown fence clipboard receipts

Treat copying as a request. Display success only when the clipboard write succeeds. If the source changes while a write is pending, keep that result associated with the original source. See the [Markdown reader](../components/markdown-reader.md).

## Overlapping range slider thumbs

When the values coincide, the first effective drag direction disambiguates the endpoints. Verify both directions at the overlap and the keyboard behavior of each thumb. See the [ordered range](../components/slider.md#ordered-range).

## Unknown-refresh repaint pacing

Use `motion.PaceOf` for the mounted drawing's cadence. `motion.FramePace.EffectiveFPS` resolves the rate for the actual rendering path. A positive rate caps redraws. A zero rate follows the display. Stop requesting paints once the animation settles or leaves the viewport, and cancel any `ui.Context.After` handle on hide and cleanup.

## Frame-scoped layout observation

Keep the anchor mounted while a popup is open. Use `ui.AttachTo` for a panel that must follow its anchor as the window scrolls or resizes. Read `ui.Element.AttachedPlacement` after layout to find which side the panel used.

## Streaming text reveal

Keep the authoritative text with its owner. Bind presentation to that text and let reduced motion skip intermediate visual states. A hidden or retired view should release its timers without altering the underlying stream.
