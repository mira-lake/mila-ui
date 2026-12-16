// Package keybindings provides a reusable, caller-owned keyboard shortcut
// settings panel with live search, grouped command rows, inline "When" scope
// selection, capture-scoped shortcut recording, conflict banners, custom
// binding creation, and JSON override export.
//
// The host owns the authoritative Groups, Scopes, and Items data (passed as a
// static Data value or any reactive DataSource), persists changes reported
// through Options callbacks, and retains one State per mounted Panel. Call
// State.Reset when clearing or retiring the panel so active shortcut capture
// and native recorder mounts are released immediately.
package keybindings
