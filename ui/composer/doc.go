// Package composer provides a native AI message composer shell with multiline
// editing, four-symbol trigger completion ('@', '#', '$', '/'), inline variant
// selection, native TextRanges highlighting, structured reference tracking,
// whole-card file drag-and-drop, text-safe clipboard image and file paste,
// compact attachment chips with ImageViewer inspection, long-paste auto-collapse
// cards, IME-safe keyboard ergonomics, Plan Mode
// framing, send-mode selection, voice recording integration, and synchronous
// layout extension slots for MyGo applications.
//
// The host owns request execution, message delivery, cancellation, candidate
// loading, upload networking, history persistence, voice capture, and external
// context. Retain one State per composer instance and window, and use
// Element.Key on the returned control to assign a stable host key.
package composer
