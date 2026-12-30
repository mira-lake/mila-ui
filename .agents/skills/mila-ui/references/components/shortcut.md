---
packages: ["ui/shortcut"]
---

# Shortcut (`ui/shortcut`)

Tactile keycap badges (`Kbd`, `Keys`), platform-aware `Chord` parsing/formatting, and capture-scoped `Recorder` controls with scoped conflict resolution and inline conflict banners.

## Use / Do Not Use

- Use `shortcut.Kbd` and `shortcut.Keys` for keycap hints in menus, palettes, tooltips, and settings descriptions.
- Use `shortcut.Recorder` (and `shortcut.ConflictBanner` for compact two-column settings rows) for interactive shortcut capture and conflict confirmation.
- Do not expect `ui/shortcut` to register OS-global hotkeys, persist keymaps, or execute application commands; the host owns `ui.Shortcut` registrations and persistence.
- Do not use `shortcut.Recorder` for arbitrary text input; use `ui/input`.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/shortcut`.
- Display & chord helpers: `shortcut.Kbd(text, o)` (`S ui.StringValue`), `shortcut.Keys(chord, o)` (`V ChordSource`), `shortcut.NewChord(mods, key)`, `shortcut.ParseChord(text)`, `shortcut.ParseChordFor(text, platform)`, `shortcut.MustParseChord(text)`, `shortcut.EventChord(ev)`, `shortcut.ResolveEventKey(ev)`, `shortcut.IndexBindings(bindings, scopesOverlap)`, and `shortcut.ScopesCollide(scopeA, scopeB)`.
- Recorder entry points: `shortcut.Recorder(value, state, o)` (`*ui.Signal[Chord]`, `*RecorderState`, `RecorderOptions`) and `shortcut.ConflictBanner(value, state, o)` with `shortcut.RecorderOptions` (`BindingID`, `Scope`, `Label`, `Placeholder`, `RecordingPrompt` `prop.Text`; `HasReset prop.Bool`; `HideActionButtons`; `ResetValue func() shortcut.Chord`; `BindingIndex func() *shortcut.BindingIndex`; `Bindings func() []shortcut.Binding`; `ActiveConflicts func() []shortcut.Conflict`; `ConflictFunc`; `ScopesOverlap`; `OnChange`), `shortcut.KbdOptions` (`Muted prop.Bool`), `shortcut.KeysOptions` (`Muted prop.Bool`, `EmptyText prop.Text`, `ShowEmpty`), `shortcut.Binding`, `shortcut.Conflict`, `shortcut.BindingIndex`, and `shortcut.ChangeDetail`. Disable via native `.Disabled(...)` on the returned element.
- Key enums: `shortcut.PlatformAuto`, `shortcut.PlatformStandard`, `shortcut.PlatformMac`, `shortcut.CapMedium`, `shortcut.CapSmall`, `shortcut.ChangeRecorded`, `shortcut.ChangeUseAnyway`, `shortcut.ChangeCleared`, `shortcut.ChangeReset`.
- Forms: `ShortcutKeys-01` (tactile keycaps, chords, and live physical presses) and `ShortcutRecorder-01..03` (basic capture lifecycle, comfortable two-line scoped conflict resolution, compact right-aligned settings row).

## State, Identity & Host Ownership

- Retain `*ui.Signal[shortcut.Chord]` and `*shortcut.RecorderState` in caller-owned storage; give each mounted recorder its own `RecorderState` (zero value is ready; never copy an active state or share one pointer across controls). A `nil` `state` uses mount-local fallback state for `Recorder` (and renders no `ConflictBanner`). Use a stable `.Key(...)` on the returned element when switching or listing sibling recorders.
- Wrap `shortcut.Recorder` and `shortcut.ConflictBanner` in `ui.DynamicOn` when switching `value` or `state` owners so active capture and pending conflicts retire cleanly and cannot write into the replacement signal.
- No public `Close()` method exists on `ui/shortcut`. Call `RecorderState.Reset()` on the UI thread to cancel active capture, detach the mount, clear focus requests, and discard any unconfirmed candidate while leaving the host's stored `Chord` intact and the state reusable.
- The host owns persistence, command dispatch (`ui.Shortcut` inside `ui.DynamicOn`), and conflict coexistence policy when `OnChange` delivers `ChangeDetail{Reason: ChangeUseAnyway}`.

## Key Contracts & Pitfalls

- If `BindingID` or `Scope` reads a pending `ui.Async`, start capture after it resolves so the recording belongs to the resolved binding.
- Capture arms only on the active trigger, tracks `InputCompose`/`InputText` to exclude composition keystrokes, and uses `ObserveInput`/`OnKey` so bound chords record without firing window commands or closing parent modals.
- Pressing `Escape`, moving focus via `Tab`/`Shift+Tab`, pressing outside (even on a control that keeps focus), disabling via `.Disabled(true)`, hiding, or unmounting cancels capture without mutating the bound `*ui.Signal[Chord]`.
- Non-modifier keys require at least one modifier unless `AllowSingleKey` is true (`F1`–`F12` are always accepted); set `Clearable` for `Backspace`/`Delete` clearing and `HasReset`/`ResetValue` for restore.
- Supply `BindingID`, `Scope`, and either `BindingIndex` (returning a shared `IndexBindings` memo) or `Bindings` for built-in collision checks. Pending or failed binding reads leave capture or confirmation open for retry and block row resets. The host must ensure data is ready for synchronous `ConflictFunc` calls and supply `ActiveConflicts` for matching idle badges.
- Set `HideConflictBanner: true` on `shortcut.RecorderOptions` when using `shortcut.ConflictBanner` below compact right-aligned rows.

## Related & Next Hop

- Forms and settings patterns: [patterns-forms.md](../patterns-forms.md)
- Keybinding settings composition: [keybindings-settings.md](keybindings-settings.md)
