# Shortcut Keycaps and Recorder

`github.com/mira-lake/mila-ui/ui/shortcut` provides tactile keycap presentation (`Kbd`, `Keys`), platform-aware key chord value types (`Chord`), and capture-scoped shortcut recording (`Recorder`, `RecorderState`) for standalone settings rows and multi-row keybinding tables (`ShortcutKeys-01`, `ShortcutRecorder-01`, `ShortcutRecorder-02`, `ShortcutRecorder-03`).

## Usage

Retain both the bound `Chord` and `RecorderState` in caller-owned state and give each recorder a stable `c.Key(...)`. Each mounted `Recorder` requires its own `RecorderState` instance; do not copy an active `RecorderState` by value or share one pointer across multiple mounted controls or windows. The component captures keystrokes only while armed; it never registers OS-global hotkeys, mutates persistence files, or executes host commands.

```go
package example

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/shortcut"
)

type SettingsRow struct {
	PaletteChord shortcut.Chord
	PaletteState shortcut.RecorderState
	PaletteOpen  bool
}

func NewSettingsRow() *SettingsRow {
	return &SettingsRow{
		PaletteChord: shortcut.NewChord(ui.Cmd, ui.KeyK),
	}
}

func (s *SettingsRow) View(c *ui.Context) {
	if !s.PaletteChord.IsZero() {
		c.OnWindowShortcut(s.PaletteChord.Modifiers, s.PaletteChord.Key, func() {
			s.PaletteOpen = !s.PaletteOpen
		})
	}

	ui.Row(c).FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.Center).Gap(12).Children(func() {
		ui.Column(c).MinWidth(0).Gap(4).Children(func() {
			ui.Text(c, "Command Palette: Toggle")
			shortcut.Keys(c, s.PaletteChord, shortcut.KeysOptions{LivePressed: true})
		})

		c.Key("palette-recorder")
		shortcut.Recorder(c, &s.PaletteChord, &s.PaletteState, shortcut.RecorderOptions{
			BindingID:  "nav.palette",
			Scope:      "!terminalFocus",
			Label:      "Command Palette: Toggle",
			Compact:    true,
			Clearable:  true,
			HasReset:   true,
			ResetValue: shortcut.NewChord(ui.Cmd, ui.KeyK),
		})
	})
}
```

## Keycaps and Chords (`ShortcutKeys-01`)

- `Chord` pairs runtime `ui.Modifiers` (`Ctrl`, `Alt`, `Shift`, `Super`) with a primary `ui.Key` (`A`–`Z`, `0`–`9`, `F1`–`F12`, navigation/editing keys, and punctuation). `ParseChord` / `ParseChordFor` parse portable strings such as `"Ctrl+Shift+F"`, `"mod+k"`, or `"⌘⇧P"`, and `Chord.String()` emits canonical portable storage text (`"Ctrl+Shift+F"`, `"Super+K"`) that round-trips cleanly across native and Web runtimes.
- `PlatformAuto` formats macOS symbols (`⌃`, `⌥`, `⇧`, `⌘`) on Darwin and macOS browsers while formatting standard labels (`Ctrl`, `Alt`, `Shift`, `Super`) elsewhere. On macOS browsers where Web runtimes map physical Command to `ui.Ctrl` and physical Control to `ui.Super`, `Chord` normalizes logical and runtime modifiers symmetrically across `String`, `ParseChordFor`, `Format`, `Spoken`, `ModifierParts`, and `Reserved` for both `PlatformAuto` and explicit `PlatformMac`.
- `Kbd` renders one keycap: tactile `CapMedium` with bottom-lip depth, or flat `CapSmall` for dense hints. Both support optional `Pressed` travel (`+1px`) and default or custom spoken screen-reader text (`⌘` announces `"Command"`, `⇧` announces `"Shift"`, `⏎` announces `"Enter"`).
- `Keys` renders a normalized chord group and optionally tracks live physical modifier/key presses when `LivePressed` is enabled.

Single-character keycaps use a fixed centered slot: 18 × 18 DIP for `CapSmall`
and 28 × 24 DIP for `CapMedium`. Narrow and wide letters (I and W) therefore
occupy the same width, including while pressed. Longer key names such as Ctrl,
Esc and Space expand with horizontal padding. This geometry is shared by
standalone keys, chord displays, recorders and command-palette hints.
The small scale uses a 3 DIP radius, 10 DIP medium-weight text, a single-pixel
border and a faint theme-derived fill. It retains readable key names without
the standard scale's bottom lip.

## Capture Lifecycle and Isolation (`ShortcutRecorder-01`)

- Clicking the trigger (or pressing `Enter` / `Space` while focused) arms capture on that instance (`RecorderState.Recording()`) and marks the trigger `Checked` for assistive technology throughout active capture.
- On the exact frame capture starts, `Recorder` registers capture-scoped `Element.Shortcut` bindings alongside `HandleInput` / `ObserveInput` fallback handlers on the focused trigger. Because MyGo dispatches focused-ancestor element shortcuts before `OverlayShortcut` and `OnWindowShortcut`, pressing a bound chord such as `Ctrl+K` or `Escape` inside an active recorder records or cancels cleanly without firing window commands or closing a parent dialog.
- Candidate chords stay separate from the committed `*Chord` until completed:
  - Holding modifiers (`Ctrl`, `Shift`, `Alt`, `Super`) previews live depressed modifier keycaps.
  - Pressing `Escape`, pressing `Tab` / `Shift+Tab` to move focus, clicking outside (blur), disabling (`Disabled: true`), or unmounting/hiding the row (`Bounds` empty on a subsequent frame) cancels capture, clears pending focus requests, and leaves the committed `*Chord` untouched.
  - When `Clearable` is true, pressing `Backspace` / `Delete` while armed or clicking the clear icon clears the committed binding directly (`ChangeCleared`).
  - When `HasReset` is true and the current value differs from `ResetValue`, the reset icon restores `ResetValue` directly (`ChangeReset`).
- Non-modifier single keys require at least one modifier unless `AllowSingleKey` is enabled; `F1`–`F12` are always accepted without modifiers.
- When keyboard layout translation leaves `InputEvent.Key` unknown (for example Shift-only non-US physical keys or numpad `Code` events such as `CodeNumpadAdd`), `Recorder` falls back through `InputEvent.PhysicalKey` and `InputEvent.Code` (`EventChord`), while disabling IME on the armed trigger and ignoring active `InputCompose` / `InputText` streams so dead keys and input methods never synthesize fake chords.
- Capture depends on the OS or browser delivering the chord to the recorder. For
  a delivered chord that gets recorded, `Chord.Reserved(platform)` classifies
  common system or browser shortcuts. The recorder shows `NoticeReservedSystem`
  or `NoticeReservedBrowser` as applicable unless `SuppressReservedWarning` is set.

## Scoped Conflict Resolution (`ShortcutRecorder-02` & `ShortcutRecorder-03`)

- Supply `BindingID`, `Scope`, and either `BindingIndex` (built once per frame via
  `IndexBindings(bindings, scopesOverlap)` for shared chord-bucketed lookups across
  lists) or `Bindings` to compare chord equality and scope overlap. By default,
  `ScopesCollide` trims scope strings, compares them without regard to case, and
  treats empty, `always`, `global`, and `*` as global scopes. Set `ScopesOverlap`
  to customize overlap while keeping built-in chord matching against `Bindings`.
  Set `ConflictFunc` to provide custom confirmation-time conflict checks, paired
  with `ActiveConflicts` when custom rules should also drive idle conflict badges.
- When a recorded chord collides with another binding in an overlapping scope, `Recorder` holds the candidate in `RecorderState` and displays an inline conflict prompt naming the conflicting action and scope without mutating `*Chord` or unbinding the other entry behind the caller's back.
- Explicit confirmation (`Use anyway`) commits the candidate to `*Chord` and reports `ChangeDetail{Reason: ChangeUseAnyway, Conflict: ...}` so the host can apply its own replacement or coexistence policy; `Keep current` or `Escape` discards the candidate without dismissing any outer modal. While committed bindings remain in conflict, each affected idle recorder shows a muted status badge (with tooltip and accessible trigger description) that clears automatically once the overlap is resolved.
- In two-column settings rows where a right-aligned compact trigger shares horizontal space with a command title, set `HideConflictBanner: true` on `RecorderOptions` and call `shortcut.ConflictBanner(c, &chord, &state, opts)` beneath the row so long conflict notices span the full row width without compressing the title column.
- `ShortcutRecorder-02` presents comfortable two-line scoped rows with a secondary `When` line. `ShortcutRecorder-03` uses `Compact: true` and `Size: button.Small` for a 28-DIP trigger and 24-DIP inline actions. Its title, scope and recorder share one line when they fit. At 330 DIPs or narrower the `Always` scope is hidden, and context scope pills wrap beneath the title rather than clipping to an empty pill while long chords or recording controls can move to a second line. With `AutoHideActions`, the Small recorder reserves room for Clear to appear without moving the trigger.

Call `RecorderState.Close()` on the UI thread when retiring the recorder.
It cancels capture and discards any unconfirmed candidate. The stored chord
stays with the host, and the state can mount again.

## Native implementation

`ui/shortcut` uses MyGo v0.10.0 `Row`/`RoleButton` (`Checked`), `Shortcut`, `HandleInput`, `ObserveInput`, `InputMethod`, `Local`, `Context.Modifiers`/`KeyDown`, `Announce`, and `Painter` frame-rate animation.

[Implementation](../../ui/shortcut)
