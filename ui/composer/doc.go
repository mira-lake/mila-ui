// Package composer provides a native AI message composer shell with multiline
// editing, IME-safe keyboard ergonomics, prompt history navigation, Plan Mode
// framing, send-mode selection, voice recording integration, and synchronous
// layout extension slots for MyGo applications.
//
// The host owns request execution, message delivery, cancellation, history
// persistence, voice capture, and external context. Retain one State per
// composer instance and window, and key each Composer call with c.Key.
package composer
