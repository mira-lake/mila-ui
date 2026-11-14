// Package shortcut provides keyboard shortcut keycap displays, chord normalization, and capture-scoped shortcut recorders for MyGo.
//
// Callers retain authoritative shortcut bindings, scopes, persistence, and command execution.
// Recorder captures keys only while focused and actively recording, leaving normal navigation
// and application shortcuts untouched once recording ends or cancels.
package shortcut
