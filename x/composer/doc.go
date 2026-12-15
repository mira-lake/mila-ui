// Package composer provides an experimental native AI message composer shell
// with multiline editing, four-symbol trigger completion ('@', '#', '$', '/'),
// inline variant selection, native TextRanges highlighting, structured
// reference tracking, whole-card file drag-and-drop, text-safe clipboard image
// and file paste, compact attachment chips with ImageViewer inspection,
// long-paste auto-collapse cards, IME-safe keyboard ergonomics, Plan Mode
// framing, send-mode selection, voice recording integration, and synchronous
// layout extension slots for MyGo applications.
//
// Experimental: packages under x/ are not covered by the stable ui/* v1
// compatibility commitment and may change as domain patterns evolve.
//
// The host owns request execution, message delivery, cancellation, candidate
// loading, upload networking, history persistence, voice capture, and external
// context. Retain one State per composer instance and window, and use
// Element.Key on the returned control to assign a stable host key.
package composer
