# Optional MyGo SDK Enhancements

Mila UI targets the official `github.com/egoist/mygo` `v0.10.0` module in `go.mod` and compiles cleanly with stock `go build` / `go test` (`scripts/check.sh official`).

For optional native capabilities and fixes unavailable in `v0.10.0`, `enhancements/mygo-v0.10.0/` stores small, auditable, hash-verified patches applied in an isolated derived workspace via `enhancements/mygo-v0.10.0/build.py` (`scripts/check.sh enhanced`).

For the range slider, use this build when a pointer drag must separate equal
endpoints. Track clicks and keyboard adjustments work on either SDK. Both SDKs
currently need an accessible host alternative for Web screen-reader use. See
[the range behavior](#overlapping-range-slider-thumbs) and [Web accessibility](publish-web.md#web-accessibility-support).

The [patch manifest](../../enhancements/mygo-v0.10.0/manifest.json) identifies the upstream version and files that provide the additional capabilities.

## Build a consumer app

From the app module, resolve dependencies with `go mod tidy`. The verified build host runs Linux with Python 3 and the project's Go toolchain on PATH.
Run the wrapper from the selected Mila UI revision with the same package targets
as `go build` and `go test`. The wrapper inherits Go’s target
settings and sets `CGO_ENABLED=0`. Desktop targets run with the native runtime libraries for Linux, macOS or Windows. The Web Gallery targets `GOOS=js GOARCH=wasm`
and runs in a browser.

```sh
mila_ui_dir=$(go list -m -f '{{.Dir}}' github.com/mira-lake/mila-ui)
python3 "$mila_ui_dir/enhancements/mygo-v0.10.0/build.py" build .
python3 "$mila_ui_dir/enhancements/mygo-v0.10.0/build.py" test ./...
```

The wrapper reads the installed official v0.10.0 sources and applies the
verified changes inside a temporary workspace. Run ordinary `go build .`
from the same module for the official SDK.

## Invariants

- **Official compatibility is mandatory**: Every package in `ui/...`, `tests/...`, `internal/...`, and `cmd/...` must vet, test, and build under both `scripts/check.sh official` and `scripts/check.sh enhanced`.
- **Verification cadence**: Check affected behavior during development through the [fast preview flow](publish-web.md#fast-ui-preview-loop). Run both full suites on the final batch before pushing it to GitHub, or on an explicit full-check request.
- **Pinned provenance**: `scripts/check-sdk.py` verifies the upstream base hash and patch manifest before running Go checks. Never mutate the global Go module cache.
- **Host state preservation**: The gallery host retains its own navigation history, flow, scroll, and record handles independently of whether optional SDK motion hooks are active.

Call the same Mila API on both tracks, for example `motion.SetTableSelectionBorder`.
If an app accesses enhanced MyGo fields directly, put that implementation in a
file with the Go build constraint `mila_enhanced`. Give the same helper an
official implementation under the complementary constraint `!mila_enhanced`
that omits those field accesses. [Enhanced helper](../../ui/motion/row_enhanced.go) · [Official helper](../../ui/motion/row_official.go)

## Selected row outline

`ui.ListState.SelectedBorder` and `SelectedBorderWidth` add a layout-neutral
inner outline to chosen rows in List, Table, Outline and OutlineTable.
Callers set the width in DIPs. Transparent color, nonpositive width or
nonfinite width disables the outline. The native painter follows the row's
corners and scroll clip. Cell blocks continue to use `CellsStyle`.

`motion.SetTableSelectionBorder` reports capability and configures these fields
before the collection is built. The enhanced keyed row transitions also
preserve immediate scrolling and finite Outline exit poses. They take precedence
when both row animation options are set. Mila Table's subtle row selection and
TreeTable's current row use a 1 DIP selection outline on the pure-black
canvas. Official MyGo retains native accent selection.

## Markdown fence clipboard receipts

The native `markdown.CodeBlockView.CopyButton` issues one text write per
activation and waits for its platform receipt. A refused write shows
“Copy failed” and the button can retry immediately. Success and failure
captions last two seconds. A closed fence keeps its receipt while the stream
appends prose. Replacing the document or removing the button retires the
receipt, even if the host continues to render the code body.

The native catalog still owns the action, idle and success labels. Its new
`mygo.copyFailed` message supports the same host overrides, optional Japanese,
Simplified Chinese and Traditional Chinese packs, and English fallback.
This applies to native MyGo fences and the default
[Mila Markdown reader](../components/markdown-reader.md). Stock v0.10.0
shows success on activation even when the write fails.

## Overlapping range slider thumbs

The native range slider waits for the first value change when both thumbs
share a value. It chooses the minimum for a decrease or the maximum for an
increase after RTL mapping and step snapping. The original pointer capture
continues to deliver movement, and the chosen thumb receives focus and owns
the rest of the drag. Both endpoints remain keyboard-focusable and appear in
the native accessibility tree.

The build wrapper applies this fix to all native MyGo range sliders in the
consumer build, including Mila UI's [Slider-05](../components/slider.md#ordered-range).
Stock v0.10.0 retains its original overlapping-thumb behavior. It uses the same
Mila UI API and dependency pin.

## Unknown-refresh repaint pacing

The enhanced runtime uses a time interval for pure `AnimationFrameRate(fps)`
repaints when the surface does not report its refresh rate (notably Web).
Known-refresh pacing keeps the existing display-divisor behavior. Early rAF
callbacks can still arrive, but they skip paint/presentation until due, with a
small clock tolerance; the browser itself is not throttled. Input and application
updates rebuild immediately, finite view animations and `AnimationFrame()` keep
their unrestricted rate, and multiple drawing requests keep the highest rate.
Immediate-frame surfaces wait on their existing repaint timer instead of spinning.

The official SDK is unchanged. Apply this enhancement to obtain the fallback;
the published gallery uses this explicit build path. Derived regression
`ui/repaint_rate_test.go` covers unknown-rate 60/90/120-callback clocks, immediate
input/updates, competing/full-rate requests, finite animations, hidden/static
states and immediate-frame timers. Existing known-refresh tests remain in force.
See [the measured navigation result](performance.md#animation-pacing).

## Frame-scoped layout observation

The optional `ui.AfterLayout(c, fn)` callback runs after final-pass committed
layout and before painting. Superseded-pass callbacks are discarded and final
callbacks released in the same frame. The Markdown heading bridge uses it to
read persistent handles and invalidate only when measured geometry changes.
It does not retain an Element, run a timer or write state from painting.

Toolbar also uses this existing callback in its `mila_enhanced` helper to compare
committed outer width with the current partition budget, invalidating only on
mismatch. Stock SDK builds preserve window-resize settling and support
parent-only changes through explicit `Options.Width`; see the
[Toolbar support boundary](../components/toolbar.md#keyboard-focus-recovery-and-layout-stability).
No dependency or SDK patch change is required for this consumer.

Markdown document find reuses the existing enhanced native paragraph decorations
and range-reveal pipeline. A small `markdown.Options.Find` hook collects visible
paragraph/code text at the renderer's original recording points. It does not
replace parsing, selection, syntax tokens, code Body, or native layouts. The
public reader's `FindAvailable()` distinguishes this capability from official
v0.10.0; official builds compile with the original reading behavior.

A native paragraph-focus bridge returns from find without making that paragraph
an independent focusable control, preserving shared cross-block selection.

## Streaming text reveal

The optional native `markdown.Reveal.Blur` (DIPs) and `Rise` (ems) apply only
to freshly revealed prose spans, using the existing source-offset reveal marks
and `ui.TextMotionFrame` glyph painting. Both zero retain the SDK's original
fade curve. A nonzero blur or rise uses the soft arrival Bezier; the library
reader supplies its default values without mutating the host's configuration.
Blur masks are quantized to quarter-DIP diameters; opacity and baseline movement
remain continuous. The curve is resolved once per active mark per frame, outside
the byte-level source lookup. Completed spans return to ordinary native painting.
Parsing, line layout, text selection and source copying keep their native owners.
Source corrections discard obsolete reveal marks. The existing accepted-event
`Options.Tail` path keeps its separate timing and event contract.

The official build keeps native pacing and opacity; it does not expose these
optional fields. See [Markdown streaming](../components/markdown-reader.md#streaming-and-visibility).
