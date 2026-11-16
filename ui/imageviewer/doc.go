// Package imageviewer provides a standard single-image zoom viewer and trigger
// control for MyGo interfaces.
//
// Callers retain [State] on the window model and supply already decoded
// [ui.ImageSource] values ([*ui.Bitmap] or [*ui.SVG]) together with an explicit
// [Origin] identifying the occurrence in the current window incarnation.
// Network fetching, image decoding, permissions, and file saving remain with
// the host application.
//
// Opening freezes a [Request] generation token so asynchronous high-resolution
// replacements delivered through [State.Apply] are rejected once closed,
// replaced, or invalidated via [State.Invalidate]. When an opening [Item] binds
// a live [*ui.Handle] trigger, [Viewer] flies continuously from the trigger's
// committed window bounds into the fitted stage and returns to the live slot on
// dismissal while restoring focus through native [ui.DialogBase] scoping. When
// reduced motion is active or no live trigger bounds exist, opening and closing
// fall back to a calm in-place fade.
//
// Scale 1.0 (1:1) maps one source image unit or pixel to one device-independent
// pixel (DIP) in the enclosing MyGo window.
package imageviewer
