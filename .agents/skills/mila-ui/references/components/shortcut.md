---
packages: ["ui/shortcut"]
---

# Shortcut (`ui/shortcut`)

Tactile keycap badges (`Kbd`, `Keys`), platform-aware `Chord` parsing/formatting, and capture-scoped `Recorder` controls with scoped conflict resolution and inline conflict banners.

## Use / Do Not Use

- Use `shortcut.Kbd` and `shortcut.Keys` for keycap hints in menus, palettes, tooltips, and settings descriptions.
- Use `shortcut.Recorder` (and `shortcut.ConflictBanner` for compact two-column settings rows) for interactive shortcut capture and conflict confirmation.
- Do not expect `ui/shortcut` to register OS-global hotkeys, persist keymaps, or execute application commands; the host owns `c.OnWindowShortcut` and persistence.
- Do not use `shortcut.Recorder` for arbitrary text input; use `ui/input`.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/shortcut`.
- Display & chord helpers: `shortcut.Kbd(c, text, o)`, `shortcut.Keys(c, chord, o)`, `shortcut.NewChord(mods, key)`, `shortcut.ParseChord(text)`, `shortcut.ParseChordFor(text, platform)`, `shortcut.MustParseChord(text)`, `shortcut.EventChord(ev)`, `shortcut.IndexBindings(bindings, scopesOverlap)`, `shortcut.ScopesCollide(scopeA, scopeB)`.
- Recorder entry points: `shortcut.Recorder(c, value, state, o)` and `shortcut.ConflictBanner(c, value, state, o)` with `shortcut.RecorderOptions`, `shortcut.KbdOptions`, `shortcut.KeysOptions`, `shortcut.Binding`, `shortcut.Conflict`, and `shortcut.ChangeDetail`.
- Key enums: `shortcut.PlatformAuto`, `shortcut.PlatformStandard`, `shortcut.PlatformMac`, `shortcut.CapMedium`, `shortcut.CapSmall`, `shortcut.ChangeRecorded`, `shortcut.ChangeUseAnyway`, `shortcut.ChangeCleared`, `shortcut.ChangeReset`.
- Forms: `ShortcutKeys-01` (tactile keycaps, chords, and live physical presses) and `ShortcutRecorder-01..03` (basic capture lifecycle, comfortable two-line scoped conflict resolution, compact right-aligned settings row).

## State, Identity & Host Ownership

- Key every `shortcut.Recorder` with `c.Key(...)` among siblings.
- Caller owns both `*shortcut.Chord` and `*shortcut.RecorderState`; retain one `RecorderState` per mounted recorder and window (zero value is ready; never copy an active state or share one pointer across controls).
- Call `RecorderState.Close()` on the UI thread when retiring a recorder to cancel active capture, clear focus requests, and discard any unconfirmed candidate while leaving the host's stored `Chord` intact.
- The host owns persistence, command dispatch, and conflict coexistence policy when `OnChange` delivers `ChangeDetail{Reason: ChangeUseAnyway}`.

## Key Contracts & Pitfalls

- Capture arms only on the active trigger, disables IME during capture, ignores `InputCompose`/`InputText` streams, and registers element shortcuts so bound chords record without firing window commands or closing parent modals.
- Pressing `Escape`, moving focus via `Tab`/`Shift+Tab`, clicking outside, setting `Disabled: true`, or unmounting cancels capture without mutating `*Chord`.
- Non-modifier keys require at least one modifier unless `AllowSingleKey` is true (`F1`–`F12` are always accepted); set `Clearable` for `Backspace`/`Delete` clearing and `HasReset`/`ResetValue` for restore.
- Supply `BindingID`, `Scope`, and either `BindingIndex` (built once per frame) or `Bindings` for built-in collision checks; when using custom `ConflictFunc`, also supply `ActiveConflicts` so idle badges stay consistent.
- Set `HideConflictBanner: true` on `shortcut.RecorderOptions` when using `shortcut.ConflictBanner` below compact right-aligned rows.

## Related & Next Hop

- Forms and settings patterns: [patterns-forms.md](../patterns-forms.md)
- Keybinding settings composition: `components/keybindings-settings.md`
