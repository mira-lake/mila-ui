# Keybindings Settings composition

`Keybindings-01` is an interactive settings composition under the **Workbench & Scenarios → Keyboard Shortcut Settings** (`工作台与场景 → 快捷键设置`) module. It composes public controls in `internal/gallery`; it does not add a settings-page framework or push page-level state into `ui/shortcut`.

## Page model

The composition models a multi-group application keybindings page:

1. **Header & live summary**: section title (`Keybindings` / `快捷键`), total or filtered binding count, modified override count, and a quick reset action when overrides exist.
2. **Search & toolbar card**: wide search input (`Search keybindings`) matching command titles, group headings, `When` expressions, and key chords (`Ctrl+Shift+F`, `⌘ K`), paired with `+ Add keybinding` and `{}` JSON override actions.
3. **Grouped scrollable list**: five semantic groups (`Navigation`, `Threads`, `Editor`, `Terminal`, `Panels & Review`, 28 default bindings) rendered as rounded card surfaces with `1px` row dividers inside a bounded `ui.Scroll` container.
4. **Row-level scope & shortcut capture**: each row displays its command title, an interactive `When` context selector (`Always`, `!terminalFocus`, `editorFocus`, `terminalFocus`, `chatFocus`, `rightPanelOpen && !terminalFocus`, `!terminalFocus && !previewFocus`, `diffFocus`), and a right-aligned compact `shortcut.Recorder`.

## Public controls used

| Responsibility | Controls | Guide |
| --- | --- | --- |
| Search and modal command fields | `input.Input` | [Input](input.md) |
| Toolbar, dialog, and reset actions | `button.Button` | [Buttons](button.md) |
| Inline `When` context and group choices | `picker.Select` (`SelectMinimal` and default) | [Picker](picker.md) |
| Compact keycap display & shortcut capture | `shortcut.Recorder`, `shortcut.Keys`, `shortcut.Chord` | [Shortcut recorder](shortcut-recorder.md) |
| `+ Add keybinding` and `{}` JSON modals | `surface.Dialog` | [Dialog](dialog.md) |
| Cross-group vertical scrolling | Native `ui.Scroll` with retained `ui.ScrollState` | — |

## Interaction and state ownership

Retain the search query, `ui.ScrollState`, grouped binding slice (including each item's `Chord`, `Scope`, and `shortcut.RecorderState`), and modal draft fields on the original host model. Separate lazy owners back the detail page (`Form`), module page (`Module`), and catalog preview (`Preview`).

- **Stable row identity**: every row keys by its stable command ID (`c.Key(item.ID)`), never by filtered slice position. Filtering while a row is actively recording unmounts only the excluded row and automatically cancels its capture without leaking state across rows.
- **Boolean `When` scope overlap**: caller-owned `ScopesOverlap` evaluates boolean context expressions across mutually exclusive focus targets (`chatFocus`, `editorFocus`, `terminalFocus`, `previewFocus`, `diffFocus`, plus `rightPanelOpen`). Disjoint scopes such as `editorFocus` and `terminalFocus` accept identical chords (`Ctrl+F`) without conflict, whereas `Always` or overlapping negations (`!terminalFocus`) surface an inline conflict banner.
- **Modal `Escape` isolation**: inside `+ Add keybinding`, arming `shortcut.Recorder` or holding a pending conflict claims `Escape` at the focused control so pressing `Escape` cancels active capture or dismisses the conflict without closing `surface.Dialog`; pressing `Escape` while idle dismisses the dialog normally.
- **Flush right-edge alignment & full-width conflict footer**: desktop rows place When beside the title and enable `Compact: true`, `AutoHideActions: true`, and `HideConflictBanner: true`, rendering `shortcut.ConflictBanner` beneath the two-column header so unmodified and modified rows keep a single flush right keycap edge and long conflict notices span the full row width without squeezing titles. Narrow containers (`< 560` DIP) arrange `[Title ··· Keycaps]` above `[When + Select ··· Reset/Clear]` for compact two-row touch ergonomics.

## Composition example

```go
package main

import (
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/shortcut"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type bindingRow struct {
	ID, Group, Title, Scope string
	Default, Chord          shortcut.Chord
	State                   shortcut.RecorderState
}

type keybindingsHost struct {
	Query  string
	Scroll ui.ScrollState
	Rows   []bindingRow
}

func (h *keybindingsHost) View(c *ui.Context) {
	c.SetTheme(theme.Theme(true))
	whenChoices := []picker.SelectOption{
		{ID: "Always", Label: "Always"},
		{ID: "editorFocus", Label: "editorFocus"},
		{ID: "terminalFocus", Label: "terminalFocus"},
	}
	width, _ := c.Size()
	narrow := width > 0 && width < 560
	findConflict := func(chord shortcut.Chord, selfID, scope string) *shortcut.Conflict {
		for i := range h.Rows {
			other := &h.Rows[i]
			if other.ID != selfID && !chord.IsZero() && other.Chord.Equal(chord) && shortcut.ScopesCollide(scope, other.Scope) {
				return &shortcut.Conflict{ID: other.ID, Label: other.Title, Scope: other.Scope}
			}
		}
		return nil
	}

	ui.Column(c).Fill().Padding(24).Gap(16).Children(func() {
		c.Key("search")
		input.Input(c, &h.Query, input.Options{
			Label:       "Search keybindings",
			Placeholder: "Search keybindings",
			Icon:        icons.Search(),
		})

		c.Key("list")
		ui.Scroll(c).TrackScroll(&h.Scroll).FillWidth().MaxHeight(480).Gap(16).Children(func() {
			ui.Column(c).FillWidth().Radius(theme.RadiusPanel).Background(c.Theme().Surface).Border(1, c.Theme().Border).Children(func() {
				pos := 0
				for i := range h.Rows {
					item := &h.Rows[i]
					if h.Query != "" && !strings.Contains(strings.ToLower(item.Title), strings.ToLower(h.Query)) {
						continue
					}
					c.Key(item.ID)
					recOpts := shortcut.RecorderOptions{
						BindingID:          item.ID,
						Scope:              item.Scope,
						Label:              item.Title,
						Compact:            true,
						AutoHideActions:    true,
						HideConflictBanner: true,
						HideActionButtons:  narrow,
						Clearable:          true,
						HasReset:           true,
						ResetValue:         item.Default,
						ConflictFunc:       findConflict,
					}
					row := ui.Column(c).FillWidth().Padding(12, 18).Gap(8)
					if pos > 0 {
						row.BorderWidth(1, 0, 0, 0).BorderColor(c.Theme().Border)
					}
					pos++
					row.Children(func() {
						renderWhen := func() {
							c.Key("when")
							scope := item.Scope
							picker.Select(c, &scope, whenChoices, picker.SelectOptions{
								Variant: picker.SelectMinimal, Label: item.Title + " When",
								OnChange: func() {
									for i := range h.Rows {
										other := &h.Rows[i]
										if other.ID != item.ID && !item.Chord.IsZero() && other.Chord.Equal(item.Chord) &&
											shortcut.ScopesCollide(scope, other.Scope) && !shortcut.ScopesCollide(item.Scope, other.Scope) {
											return
										}
									}
									item.State.Cancel()
									item.Scope = scope
								},
							})
						}
						ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(8).Children(func() {
							ui.Row(c).Grow(1).MinWidth(0).Wrap().AlignItems(ui.Center).Gap(8).Children(func() {
								ui.Text(c, item.Title).FontWeight(500)
								if !narrow {
									renderWhen()
								}
							})
							c.Key("recorder")
							shortcut.Recorder(c, &item.Chord, &item.State, recOpts)
						})
						if narrow {
							ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(8).Children(func() {
								renderWhen()
								if !item.State.Recording() {
									if !item.Chord.Equal(item.Default) {
										ui.Button(c.Key("reset"), "Reset").Disabled(findConflict(item.Default, item.ID, item.Scope) != nil).OnClick(func() {
											item.State.Cancel()
											item.Chord = item.Default
										})
									}
									if !item.Chord.IsZero() {
										ui.Button(c.Key("clear"), "Clear").OnClick(func() {
											item.State.Cancel()
											item.Chord = shortcut.Chord{}
										})
									}
								}
							})
						}
						shortcut.ConflictBanner(c, &item.Chord, &item.State, recOpts)
					})
				}
			})
		})
	})
}

func main() {
	host := &keybindingsHost{
		Rows: []bindingRow{
			{ID: "chat.palette", Group: "Navigation", Title: "Command Palette: Toggle", Scope: "Always", Default: shortcut.MustParseChord("Ctrl+K"), Chord: shortcut.MustParseChord("Ctrl+K")},
			{ID: "editor.find", Group: "Editor", Title: "Editor: Find", Scope: "editorFocus", Default: shortcut.MustParseChord("Ctrl+F"), Chord: shortcut.MustParseChord("Ctrl+F")},
		},
	}
	_ = host.View
}
```

## Implementation

The retained [settings composition and dialogs](../../internal/gallery/keybindings.go), [grouped dataset and boolean When evaluator](../../internal/gallery/keybindings_data.go), and [dynamic Go snippet builder](../../internal/gallery/keybindings_source.go) are application composition source in `internal/gallery`. Adapt them to caller-owned persistence and command dispatch using the public `ui/shortcut`, `ui/input`, `ui/picker`, `ui/button`, and `ui/surface` packages.
