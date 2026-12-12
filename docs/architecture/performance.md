# Rendering and retained state

A MyGo view can build more than once for one input event. Keep parsing, indexes and stable geometry with their data owner. Replace cached data when its inputs change. For native editors, preserve the handle and model across frames and release them when their instance is retired.

## Gallery viewports

The Gallery mounts a bounded window of previews and retains state for forms that need it. A hidden parent can still build its children. Guard expensive native editors, active paint timers and offscreen work at their owning component. [Lifetime tests](../../internal/gallery/performance_lifecycle_test.go) exercise scrolling, switching pages and idle frames.

## Project navigation

The [navigation benchmarks](../../internal/gallery/project_navigation_performance_test.go) exercise sidebar rows, selection and retained route state. Use the same row count, viewport and expanded branches when comparing allocations. Reported time per Go operation describes that workload.

## Animation pacing

Resolve `motion.PaceOf` once when the drawing mounts. In a paint callback, use the reader's current value with `motion.RequestFrame` while an animation needs another sample. Respect reduced motion, visibility and the window's activity. For timed updates that must stop as soon as the drawing disappears, store the cancellation function returned by `ui.Context.After` and call it on hide and cleanup. See [animation pacing](sdk-enhancements.md#unknown-refresh-repaint-pacing).

## Reproduce a benchmark

Run the [Gallery benchmarks](../../internal/gallery/performance_test.go) through the job wrapper to reuse the Go cache while isolating temporary outputs.

```sh
python3 scripts/build_job.py -- go test ./internal/gallery -run '^$' -bench . -benchmem
```
