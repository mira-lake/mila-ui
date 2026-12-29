# Shortcut Keycaps and Recorder

`github.com/mira-lake/mila-ui/ui/shortcut` provides tactile keycap presentation (`Kbd`, `Keys`), platform-aware key chord value types (`Chord`), and capture-scoped shortcut recording (`Recorder`, `RecorderState`) for standalone settings rows and multi-row keybinding tables (`ShortcutKeys-01`, `ShortcutRecorder-01`, `ShortcutRecorder-02`, `ShortcutRecorder-03`).

## Usage

If `BindingID` or `Scope` reads a pending `ui.Async`, start capture after it resolves so the recording belongs to the resolved binding.

Retain the committed chord in a `*ui.Signal[shortcut.Chord]`. Give each mounted
recorder its own `RecorderState` or pass nil for state local to that mount.
Never copy an active state or share it across controls or windows. The recorder
captures keystrokes while armed. The host owns command execution, persistence
and any OS-global hotkeys.

```go
package example

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/shortcut"
)

type SettingsRow struct {
	PaletteChord *ui.Signal[shortcut.Chord]
	PaletteState shortcut.RecorderState
	PaletteOpen  *ui.Signal[bool]
}

func NewSettingsRow() *SettingsRow {
	return &SettingsRow{
		PaletteChord: ui.NewSignal(shortcut.NewChord(ui.Cmd, ui.KeyK)),
		PaletteOpen:  ui.NewSignal(false),
	}
}

func (row *SettingsRow) View() {
	ui.DynamicOn(row.PaletteChord.Get, func(chord shortcut.Chord) {
		if !chord.IsZero() {
			ui.Shortcut(chord.Modifiers, chord.Key, func() {
				row.PaletteOpen.Set(!row.PaletteOpen.Peek())
			})
		}
	})

	ui.Row().Style(s.Width(s.Fill), s.Justify(s.SpaceBetween), s.Align(s.Center), s.Gap(12)).Children(func() {
		ui.Column().Style(s.MinWidth(0), s.Gap(4)).Children(func() {
			ui.Text("Command Palette: Toggle")
			shortcut.Keys(row.PaletteChord, shortcut.KeysOptions{LivePressed: true})
		})

		shortcut.Recorder(row.PaletteChord, &row.PaletteState, shortcut.RecorderOptions{
			BindingID:  prop.Str("nav.palette"),
			Scope:      prop.Str("!terminalFocus"),
			Label:      prop.Str("Command Palette: Toggle"),
			Compact:    true,
			Clearable:  true,
			HasReset:   prop.True,
			ResetValue: func() shortcut.Chord { return shortcut.NewChord(ui.Cmd, ui.KeyK) },
		})
	})
}
```

Mount `NewSettingsRow().View` as the window view. The keycaps and recorder
share one signal. Only the window shortcut registration lives inside
`ui.DynamicOn`, so changing the chord removes the previous binding and
clearing it leaves no shortcut. The recorder stays mounted. `Scope` describes
conflict rules. The host decides when the window command may run.

## Keycaps and Chords (`ShortcutKeys-01`)

- `Chord` pairs runtime `ui.Modifiers` (`Ctrl`, `Alt`, `Shift`, `Super`) with a primary `ui.Key` (`A`–`Z`, `0`–`9`, `F1`–`F12`, navigation/editing keys, and punctuation). `ParseChord` / `ParseChordFor` parse portable strings such as `"Ctrl+Shift+F"`, `"mod+k"`, or `"⌘⇧P"`, and `Chord.String()` emits canonical portable storage text (`"Ctrl+Shift+F"`, `"Super+K"`) that round-trips cleanly across native and Web runtimes.
- `PlatformAuto` formats macOS symbols (`⌃`, `⌥`, `⇧`, `⌘`) on Darwin and macOS browsers while formatting standard labels (`Ctrl`, `Alt`, `Shift`, `Super`) elsewhere. On macOS browsers where Web runtimes map physical Command to `ui.Ctrl` and physical Control to `ui.Super`, `Chord` normalizes logical and runtime modifiers symmetrically across `String`, `ParseChordFor`, `Format`, `Spoken`, `ModifierParts`, and `Reserved` for both `PlatformAuto` and explicit `PlatformMac`.
- `Kbd` renders one keycap: tactile `CapMedium` with bottom-lip depth, or flat `CapSmall` for dense hints. Both support optional `Pressed` travel (`+1px`), `KbdOptions.Muted` (`prop.Bool`) to lower contrast for disabled or placeholder hints, and default or custom spoken screen-reader text (`⌘` announces `"Command"`, `⇧` announces `"Shift"`, `⏎` announces `"Enter"`).
- `Keys` renders a normalized chord group and optionally tracks live physical modifier/key presses when `LivePressed` is enabled. `KeysOptions.Muted` (`prop.Bool`) lowers contrast for disabled bindings; for unassigned chords, `KeysOptions.EmptyText` (`prop.Text`) supplies fallback text, or `KeysOptions.ShowEmpty: true` renders localized `"Unassigned"` text when `EmptyText` is empty (default false renders nothing).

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
- The focused trigger uses `ObserveInput` to track key and composition events
  and `OnKey` to consume captured keys. While recording, a bound chord such as
  `Ctrl+K` records without firing the window command. Escape cancels capture
  without closing a parent dialog.
- Candidate chords stay separate from the committed signal until completion.
  - Holding modifiers (`Ctrl`, `Shift`, `Alt`, `Super`) previews live depressed modifier keycaps.
  - Escape, focus loss (including Tab or Shift+Tab), disabling, hiding or
    unmounting the row cancels capture and clears pending focus requests.
    Pressing outside the recorder also cancels capture, even if the target keeps focus.
    The committed chord stays intact. Wrap the recorder in `ui.DynamicOn` to
    switch value or state owners. A pending capture cannot write into the replacement.
  - When `Clearable` is true, pressing `Backspace` / `Delete` while armed or clicking the clear icon clears the committed binding directly (`ChangeCleared`).
  - When `HasReset` is true and the current value differs from `ResetValue`, the reset icon restores `ResetValue` directly (`ChangeReset`). Set `RecorderOptions.HideActionButtons: true` to omit the inline reset/clear icon buttons when rendering external row actions (while preserving `Backspace`/`Delete` clearing).
- Non-modifier single keys require at least one modifier unless `AllowSingleKey` is enabled; `F1`–`F12` are always accepted without modifiers.
- When layout translation leaves `InputEvent.Key` unknown (for example
  `CodeNumpadAdd`), `ResolveEventKey` falls back to `InputEvent.Physical` and
  `InputEvent.Code`. `EventChord` converts non-repeating key presses.
  The recorder tracks `InputCompose` and `InputText` to exclude keystrokes
  used for composition.
- Capture depends on the OS or browser delivering the chord to the recorder. For
  a delivered chord that gets recorded, `Chord.Reserved(platform)` classifies
  common system or browser shortcuts. The recorder shows `NoticeReservedSystem`
  or `NoticeReservedBrowser` as applicable unless `SuppressReservedWarning` is set.

## Scoped Conflict Resolution (`ShortcutRecorder-02` & `ShortcutRecorder-03`)

- Supply `BindingID`, `Scope` and either `BindingIndex` (`func() *BindingIndex`)
  or `Bindings` (`func() []Binding`) to compare chord equality and scope overlap.
  Share a memo that calls `IndexBindings(bindings, scopesOverlap)` when
  the bindings change and pass its `Get` method as `BindingIndex`. By default,
  `ScopesCollide` trims scope strings, compares them without regard to case, and
  treats empty, `always`, `global`, and `*` as global scopes. Set `ScopesOverlap`
  to customize overlap while keeping built-in chord matching against `Bindings`.
  If the binding source is loading or has failed, the recorder keeps the current
  capture or confirmation open. Retry the chord or confirmation once the source is ready.
  A row reset leaves the value and focus unchanged until then.
- `ConflictFunc` runs synchronously, so the host must ensure its data is ready.
  Pair it with `ActiveConflicts` (`func() []Conflict`) to drive idle badges
  using the same rules.
- When a recorded chord collides with another binding in an overlapping scope,
  `Recorder` holds the candidate in `RecorderState` and names the conflicting
  action and scope in an inline prompt. Both committed bindings stay intact.
- `Use anyway` rechecks the conflict and commits the candidate to the signal
  on confirmation. `OnChange` reports `ChangeUseAnyway` and the conflict so the
  host can apply its replacement or coexistence policy. `Keep current` or
  Escape discards the candidate without dismissing an outer modal. While
  committed bindings overlap, each affected idle recorder shows a status
  badge with a tooltip and accessible trigger description. The badge clears
  when the overlap is resolved.
- In two-column settings rows where a right-aligned compact trigger shares
  horizontal space with a command title, set `HideConflictBanner: true` on
  `RecorderOptions`. Call `shortcut.ConflictBanner(chord, &state, opts)`
  beneath the row with the same signal, state and options so the notice
  spans the full row width without compressing the title column.
- `ShortcutRecorder-02` presents two-line scoped rows with a secondary `When`
  line. `ShortcutRecorder-03` uses `Compact: true` and `Size: button.Small` for
  a 28-DIP trigger and 24-DIP inline actions. Its title, scope and recorder
  share one line when they fit. At 330 DIPs or narrower the `Always` scope
  is hidden and context scope pills wrap beneath the title. Long chords or
  recording controls can move to a second line. With `AutoHideActions`, the
  Small recorder reserves room for Clear without moving the trigger.

Call `RecorderState.Reset()` on the UI thread when detaching or clearing the recorder.
It cancels capture and discards any unconfirmed candidate. The stored chord
stays with the host, and the state can mount again.

## Native implementation

The trigger exposes `ui.RoleButton` with a reactive `Checked` state.
The window supplies live modifiers, key state and announcements. The recording
indicator cancels its timer on cleanup and respects reduced motion.

[Implementation](../../ui/shortcut)
