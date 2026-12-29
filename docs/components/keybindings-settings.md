# Keybindings Settings (`ui/keybindings`)

`github.com/mira-lake/mila-ui/ui/keybindings` provides `keybindings.Panel`, a caller-owned keyboard shortcut settings panel demonstrated in `Keybindings-01` under **Layout, Overlays & Settings → Keyboard Shortcut Settings** (`布局、浮层与设置 → 快捷键设置`).

## Capabilities

`keybindings.Panel` renders a responsive view over host-owned data.

1. **Header and live summary** show a localized heading (customizable via
   `Options.Heading`), the total or filtered count and the number of modified
   bindings (`ModifiedCount`). `Reset modified` returns focus to the search input.
2. **Search and actions** pair a clearable `input.SearchInput` with buttons
   to add a keybinding and view JSON overrides. `MatchesQuery` checks command
   titles, IDs, group headings, `SearchTerms` aliases, `When` expressions and
   formatted or spoken shortcut chords.
3. **Grouped list** places rounded group cards in a `ui.ScrollView`.
   `Options.MaxListHeight` defaults to 520 DIP. A negative value removes
   the cap. Desktop rows place `When` beside the title and a compact
   `shortcut.Recorder` on the right. Below 560 DIP, each binding spans two
   rows with touch-accessible Reset and Clear buttons. An active recording
   continues when the panel crosses this width.
4. **Conflict checking and dialogs** use an index of bindings and
   `Options.ScopesOverlap` (default `shortcut.ScopesCollide`). A full-width
   `shortcut.ConflictBanner` shows conflicts. In the Add dialog, `Escape`
   cancels recording or dismisses a pending conflict while leaving the
   dialog open. The JSON viewer uses `FormatOverridesJSON` or `Options.FormatJSON`.

## State and host ownership

Keep a `keybindings.State` at a stable address per panel and window. The zero
value is ready to use. `keybindings.NewState()` initializes the signals up
front. Call `state.Reset()` on the UI thread when clearing or unmounting the panel to
detach `AddRecorder` and all row recorders while keeping the state reusable. Use `ui.OnCleanup(state.Reset)`
when the view owns the state. Passing nil uses panel-local state. Wrap in
`ui.DynamicOn` when swapping panel state owners while mounted.

- **Data updates** use snapshots. `Panel` leaves the caller's slices untouched.
  Pass a signal, memo, or `func() keybindings.Data`
  for live data. Publish accepted changes from `OnChordChange`, `OnScopeChange`,
  `OnAdd` and `OnResetAll`. The panel displays chord and scope edits until
  the next snapshot. If you reject either edit, republish the current data
  so the row returns to its previous values. Omitting the first two makes the corresponding
  edits read-only. Omitting `OnAdd` hides the Add action.
- **Row identity** comes from `Item.ID`. Use a unique, non-empty ID per
  binding. Rows with empty IDs and later occurrences of a duplicate ID are
  read-only. Filtering out a recording row cancels capture on unmount.
  Removing it from the data also closes its retained recorder.
- **Conflict checks** include rows hidden by the search filter. Resetting
  a chord to a conflicting default requires `ReplaceOnConflict`. The host
  decides which bindings to keep in `OnChordChange`. Scope edits that add an
  overlap are rejected. `OnConflict` reports rejected resets and scope edits.
  An accepted scope change cancels the row's pending conflict.
- The **Add dialog** blocks saving until the user resolves a pending conflict.
  `AddRequest.ConfirmedConflict` indicates that confirmation covers all current
  conflicts for the submitted chord and scope. Returning an error from
  `OnAdd` keeps the dialog open and displays the message.

## Public API overview

| Symbol | Role |
| --- | --- |
| `Panel(state, data, o)` | Renders the complete keybindings settings panel and its dialogs |
| `State` | Caller-retained search, scroll, dialog, and per-row recorder state (`Reset`, `CancelAll`, `Recorder`, `OpenAddDialog`, `OpenJSONDialog`, `SubmitAdd`) |
| `DataSource`, `Data`, `Group`, `ScopeOption`, `Item` | Caller-owned groups, `When` choices, and binding rows (`Item.IsModified`) |
| `Options`, `AddRequest`, `JSONEntry` | Configuration callbacks, custom-binding submission payload, and JSON export record |
| `ModifiedCount`, `MatchesQuery`, `FindConflicts`, `FormatOverridesJSON` | Pure helpers for counts, filtering, scope-aware conflict lookup, and JSON override formatting |

## Usage example

This example keeps both bindings after a confirmed conflict or a permitted
reset. Edits copy the affected slice so `Reset modified` can restore the
original chords and scopes and remove custom rows in a single update.

```go
package main

import (
	"fmt"
	"log"
	"slices"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/keybindings"
	"github.com/mira-lake/mila-ui/ui/shortcut"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func view() {
	theme.Adopt(ui.NewSignal(theme.AppearanceDark))
	state := keybindings.NewState()
	ui.OnCleanup(state.Reset)

	defaults := keybindings.Data{
		Groups: []keybindings.Group{
			{ID: "navigation", Title: "Navigation"},
			{ID: "editor", Title: "Editor"},
		},
		Scopes: []keybindings.ScopeOption{
			{ID: "Always", Label: "Always"},
			{ID: "editorFocus", Label: "editorFocus"},
			{ID: "terminalFocus", Label: "terminalFocus"},
		},
		Items: []keybindings.Item{
			{
				ID: "chat.palette", Group: "navigation", Title: "Command Palette: Toggle",
				DefaultScope: "Always", Scope: "Always",
				Default: shortcut.MustParseChord("Ctrl+K"), Chord: shortcut.MustParseChord("Ctrl+K"),
			},
			{
				ID: "editor.find", Group: "editor", Title: "Editor: Find",
				DefaultScope: "editorFocus", Scope: "editorFocus",
				Default: shortcut.MustParseChord("Ctrl+F"), Chord: shortcut.MustParseChord("Ctrl+F"),
			},
		},
	}
	data := ui.NewSignalFunc(defaults, nil)
	edit := func(id string, change func(*keybindings.Item)) {
		next := data.Peek()
		for i, item := range next.Items {
			if item.ID == id {
				next.Items = slices.Clone(next.Items)
				change(&next.Items[i])
				data.Set(next)
				return
			}
		}
	}
	nextCustom := 0

	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24)).Children(func() {
		keybindings.Panel(state, data, keybindings.Options{
			ReplaceOnConflict: true,
			OnChordChange: func(id string, detail shortcut.ChangeDetail) {
				edit(id, func(item *keybindings.Item) { item.Chord = detail.Current })
			},
			OnScopeChange: func(id, scope string) {
				edit(id, func(item *keybindings.Item) { item.Scope = scope })
			},
			OnAdd: func(req keybindings.AddRequest) error {
				nextCustom++
				next := data.Peek()
				next.Items = append(slices.Clip(next.Items), keybindings.Item{
					ID:           fmt.Sprintf("custom.action_%d", nextCustom),
					Group:        req.Group,
					Title:        req.Title,
					DefaultScope: req.Scope,
					Scope:        req.Scope,
					Chord:        req.Chord,
					Custom:       true,
				})
				data.Set(next)
				return nil
			},
			OnResetAll: func() { data.Set(defaults) },
		})
	})
}

func main() {
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title: "Keybindings", Width: 960, Height: 760, Content: ui.View(view),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```
