# Command Palette

`CommandPalette-01` is one standard grouped command dialog in
`github.com/mira-lake/mila-ui/ui/commandpalette`. Actions, objects and destinations
share `Item`; loading, errors, unavailable items and empty results are states.

## Usage

Keep `State` on the original window model. Give the component a stable key and
call it every frame, including while closed. A new opening may explicitly clear
`Query`; dismissal itself preserves the current query. Register the opener's
shortcut in the host's appropriate scope.

```go
package example

import (
    "github.com/egoist/mygo/ui"
    "github.com/mira-lake/mila-ui/ui/commandpalette"
    "github.com/mira-lake/mila-ui/ui/icons"
)

type Model struct {
    Palette commandpalette.State
    Destination string
    SearchQuery string
}

func (m *Model) View(c *ui.Context) {
    open := func() { m.Palette.Query = ""; m.Palette.Open = true }
    ui.Button(c, "Search or jump to…").OnClick(open)
    c.OnShortcut(ui.Ctrl, ui.KeyK, open)
    c.OnShortcut(ui.Cmd, ui.KeyK, open)
    items := []commandpalette.Item{
        {ID: "new-note", Label: "Create note", Group: "Suggestions",
            Icon: icons.Plus(), Shortcut: []string{"N"}},
        {ID: "handbook", Label: "Team handbook", Group: "Recent documents",
            Icon: icons.FileText(), Meta: "DOC-109", Keywords: "guide"},
        {ID: "home", Label: "Go to Home", Group: "Navigation",
            Icon: icons.House(), Shortcut: []string{"G", "H"}},
    }
    c.Key("commands")
    commandpalette.Palette(c, &m.Palette, items, commandpalette.Options{
        OnChoose: func(id string) { m.Destination = id },
        OnSearch: func(query string) { m.SearchQuery = query },
    })
}
```

Replace the example assignments with host command dispatch and a real search
workflow. The component dismisses before either callback. Callbacks run once per
explicit activation; rendering never executes commands. `OnChoose == nil` makes
confirmation inert. The host remains responsible for authoritative availability,
permissions and errors from execution.

## Interaction and results

- Opening focuses the native search editor. Up/Down cycle through available
  results and scroll the selected row into view. Enter or a single click confirms
  a stable ID. Escape or a backdrop click dismisses and returns native focus.
- IDs are nonempty and unique; labels may repeat. Contiguous `Group` values form
  headings. Icons and optional `IconColor` convey host-supplied meaning; `Detail`
  adds readable context; `Meta` displays an object number. Shortcut keycaps are
  hints and register no actual shortcuts.
- Local filtering matches every whitespace-separated query word, ignoring case,
  against `ID`, `Label`, `Detail`, `Meta` and `Keywords`. It preserves caller order.
  `HostFiltered` accepts prepared results unchanged; the host owns retrieval,
  cancellation and rejection of stale asynchronous responses.
- `Loading` or a nonempty `Error` replaces all results and prevents confirmation. Long status text scrolls inside
  the body, preserving the search header and keyboard footer.
  `EmptyText`, `LoadingText`, `Placeholder` and `Title` override localized defaults.
  Disabled rows remain readable but arrows skip them and clicks cannot invoke.
- Tab appears as a search-mode hint only with `OnSearch`. It dismisses and passes
  the current query to the host. It does not create a nested command hierarchy or
  a global search service. During IME preedit, Enter, Tab and Escape leave the palette open without dispatching a command or search. Without that callback, native Tab focus remains.

## Appearance, sizing and access

The default panel is 640 DIP wide and at most 600 DIP high, with 12 DIP side and bottom margins. Its top offset is 14% of the window height, rounded and clamped to 12–120 DIP. It has a fixed search header and footer, and a native virtual result list. Rows
have a 38 DIP minimum height; supporting text can increase it. `Width` and
`MaxHeight` configure this instance; the panel inherits the active
`theme.Adopt` / `theme.WithAppearance` scope. Mila's light/dark theme,
font fallback, neutral selection and native focus ring stay in use. Changing
locale or appearance does not replace the query/editor state.

Result shortcuts, the header's Esc hint and footer hints reuse
[`shortcut.Kbd`](shortcut-recorder.md#keycaps-and-chords-shortcutkeys-01)
with `CapSmall`: a flat 18 × 18 DIP single-character slot and centered text.
Single-letter keys therefore form stable columns (including narrow letters
such as I); longer key names expand naturally. Result sequences stay aligned
to the trailing edge. Each footer hint wraps together with its description.
These hints remain decorative and register no keyboard bindings.

Native semantics expose a dialog, a labeled combo box controlling a list box,
selected options and status copy. The Web SDK draws to a canvas. See [Web accessibility support](../architecture/publish-web.md#web-accessibility-support).

## Search action

Tab can hand off to broader categorized search through `OnSearch`.

The palette composes MyGo’s `DialogBase`, `TextInputBase`, `List` and `ButtonBase`.

[Implementation](../../ui/commandpalette)
