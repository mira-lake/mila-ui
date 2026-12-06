# Keybindings Settings (`ui/keybindings`)

`github.com/mira-lake/mila-ui/ui/keybindings` provides `keybindings.Panel`, a caller-owned keyboard shortcut settings panel demonstrated in `Keybindings-01` under **Layout, Overlays & Settings → Keyboard Shortcut Settings** (`布局、浮层与设置 → 快捷键设置`).

## Capabilities

`keybindings.Panel` renders a complete, responsive keybindings management view over host-owned data:

1. **Header & live summary**: localized section heading (`Options.Heading` overrideable), total or filtered binding count, modified override count (`ModifiedCount`), and a `Reset modified` action that restores keyboard focus to the search input.
2. **Search & actions toolbar**: clearable `input.SearchInput` matching command titles, IDs, group headings, `SearchTerms` aliases, `When` expressions, and formatted or spoken shortcut chords (`MatchesQuery`), paired with `+ Add keybinding` and `{}` JSON overrides modal actions.
3. **Grouped scrollable list**: rounded group cards inside a bounded `ui.Scroll` container (`Options.MaxListHeight`, default `520` DIP, `< 0` uncapped) with single-row desktop alignment (`When` beside the title and compact flush-right `shortcut.Recorder`) and two-row narrow layout (`< 560` DIP) with touch-accessible Reset and Clear buttons.
4. **Conflict checking & modals**: pre-indexed scope-aware conflict detection (`Options.ScopesOverlap`, defaulting to `shortcut.ScopesCollide`) with full-width `shortcut.ConflictBanner`, `+ Add keybinding` modal with `Escape` capture isolation and pending-conflict save guard, and `{}` JSON overrides modal (`FormatOverridesJSON` or custom `Options.FormatJSON`).

## State and host ownership

Retain one `keybindings.State` at a stable address on the owning window model and call `State.Close()` on the UI thread when retiring the panel so `State.AddRecorder` and every retained per-row recorder release native mounts immediately.

- **Non-mutating data flow**: `Panel` never writes into `Data.Items` directly. Apply host updates in `Options.OnChordChange`, `Options.OnScopeChange`, `Options.OnAdd`, and `Options.OnResetAll`.
- **Stable row identity & pruning**: every binding row keys by its stable `Item.ID`. Filtering out an actively recording row cancels only that row's capture on unmount; deleting an item from `Data.Items` prunes and closes its retained recorder on the next build.
- **Conflict policy**: when `Options.ReplaceOnConflict` is false, resetting a binding whose default collides with another item is rejected and reported through `Options.OnConflict`. Scope edits that introduce a new overlap are rejected through `Options.OnConflict`, while valid scope edits cancel any stale pending conflict candidate on that row.

## Public API overview

| Symbol | Role |
| --- | --- |
| `Panel(c, state, data, o)` | Renders the complete keybindings settings panel and its dialogs |
| `State` | Caller-retained search, scroll, dialog, and per-row recorder state (`Close`, `CancelAll`, `Recorder`, `OpenAddDialog`, `OpenJSONDialog`, `SubmitAdd`) |
| `Data`, `Group`, `ScopeOption`, `Item` | Caller-owned groups, `When` choices, and binding rows (`Item.IsModified`) |
| `Options`, `AddRequest`, `JSONEntry` | Configuration callbacks, custom-binding submission payload, and JSON export record |
| `ModifiedCount`, `MatchesQuery`, `FindConflicts`, `FormatOverridesJSON` | Pure helpers for counts, filtering, scope-aware conflict lookup, and JSON override formatting |

## Usage example

```go
package main

import (
	"fmt"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/keybindings"
	"github.com/mira-lake/mila-ui/ui/shortcut"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type keybindingsHost struct {
	Appearance *theme.Appearance
	Panel      keybindings.State
	Groups     []keybindings.Group
	Scopes     []keybindings.ScopeOption
	Items      []keybindings.Item
	NextCustom int
}

func (h *keybindingsHost) View(c *ui.Context) {
	theme.Adopt(c, h.Appearance)
	ui.Column(c).Fill().Padding(24).Children(func() {
		keybindings.Panel(c.Key("keybindings"), &h.Panel, keybindings.Data{
			Groups: h.Groups,
			Scopes: h.Scopes,
			Items:  h.Items,
		}, keybindings.Options{
			ReplaceOnConflict: true,
			OnChordChange: func(id string, detail shortcut.ChangeDetail) {
				for i := range h.Items {
					if h.Items[i].ID == id {
						h.Items[i].Chord = detail.Current
						return
					}
				}
			},
			OnScopeChange: func(id, scope string) {
				for i := range h.Items {
					if h.Items[i].ID == id {
						h.Items[i].Scope = scope
						return
					}
				}
			},
			OnAdd: func(req keybindings.AddRequest) error {
				h.NextCustom++
				h.Items = append(h.Items, keybindings.Item{
					ID:           fmt.Sprintf("custom.action_%d", h.NextCustom),
					Group:        req.Group,
					Title:        req.Title,
					DefaultScope: req.Scope,
					Scope:        req.Scope,
					Chord:        req.Chord,
					Custom:       true,
				})
				return nil
			},
			OnResetAll: func() {
				kept := h.Items[:0]
				for _, it := range h.Items {
					if it.Custom {
						continue
					}
					it.Chord = it.Default
					it.Scope = it.DefaultScope
					kept = append(kept, it)
				}
				h.Items = kept
			},
		})
	})
}

func main() {
	host := &keybindingsHost{
		Appearance: theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}),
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
	defer host.Panel.Close()
	_ = host.View
}
```
