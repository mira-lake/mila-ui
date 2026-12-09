# Rendering and retained state

A MyGo view can build more than once for one input event. Keep parsing, indexes and stable geometry with their data owner. Replace cached data when its inputs change. For native editors, preserve the handle and model across frames and release them when their instance is retired.

## Gallery viewports

The Gallery mounts a bounded window of previews and retains state for forms that need it. A hidden parent can still build its children. Guard expensive native editors, active paint timers and offscreen work at their owning component. [Lifetime tests](../../internal/gallery/performance_lifecycle_test.go) exercise scrolling, switching pages and idle frames.

## Project navigation

The [navigation benchmarks](../../internal/gallery/project_navigation_performance_test.go) exercise sidebar rows, selection and retained route state. Use the same row count, viewport and expanded branches when comparing allocations. Reported time per Go operation describes that workload.

## Animation pacing

An active animation can request another frame. Static or hidden content releases that request. During custom painting, pass the resolved `motion.FramePace` to `motion.RequestFrame(p, pace)` so frames honor the window's `motion.Policy`. During view builds, use `motion.RequestContextFrame(c)` for continuous animation sampling (without altering window frame pacing policy) and `motion.RequestLayoutFrame(c)` when requesting a single frame for layout or geometry convergence. The [enhanced SDK](sdk-enhancements.md#unknown-refresh-repaint-pacing) also handles continuous animation when the display refresh rate is unavailable.

## Reproduce a benchmark

Run the [Gallery benchmarks](../../internal/gallery/performance_test.go) through the job wrapper to reuse the Go cache while isolating temporary outputs.

```sh
python3 scripts/build_job.py -- go test ./internal/gallery -run '^$' -bench . -benchmem
```
