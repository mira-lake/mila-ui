# Help Tip (`ui/helptip`)

`ui/helptip` provides compact contextual help bubbles anchored to a subtle
circular `?` (`VariantHelp`) or `i` (`VariantInfo`) button. It fills the gap
between one-line `ui.Element.Tooltip` hints, read-only `ui/hovercard` entity
previews, and raw `surface.Popover` containers.

Use `helptip.RenderContent(c, options)` to render structured help inside a host container.

All three Gallery forms live under **Layout, Overlays & Settings → Help Tip**:

- **`HelpTip-01`** (`help-tip-basic`, page `788`): Lightweight Markdown field and metric help bubbles with inline code spans, bullets, hairline dividers, and optional footer actions.
- **`HelpTip-02`** (`help-tip-shortcuts`, page `789`): Panel corner `?` trigger collapsing keyboard legends into a summary sentence and divider-separated shortcut groups.
- **`HelpTip-03`** (`help-tip-sections`, page `790`): Multi-section bubbles combining Markdown, custom legend rows, and scoped hover warm handoff.

## Lightweight Markdown and divider-separated sections

`HelpTip` parses compact Markdown with zero external dependencies through
`internal/uikernel/helptipcore`:

- Paragraphs and unordered bullet items (`- `, `* `, `• `)
- Inline `**bold**`, `*italic*`, and `` `code` `` chips rendered with native `ui.RichText`, with `\*`, `` \` ``, and `\\` delimiter escapes (while leaving unrelated backslashes such as Windows paths untouched)
- Explicit horizontal rules (`---`) inside Markdown strings, plus automatic hairline dividers between top summary copy, consecutive non-empty `Sections`, and `Footer` actions

```go
package helptipbasicexample

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/helptip"
)

type Model struct {
	Notice string
}

func (m *Model) View(c *ui.Context) {
	ui.Row(c).AlignItems(ui.Center).Gap(6).Children(func() {
		ui.Text(c, "Workspace Quota")
		c.Key("quota-help")
		helptip.HelpTip(c, helptip.Options{
			Variant:  helptip.VariantHelp,
			Title:    "Workspace Quota",
			Markdown: "Tracks **active runs** and `cache` layers.\n\n- Resets daily at 00:00 UTC\n- Paused jobs do not consume quota",
			Footer: &helptip.Action{
				Label: "Inspect quota rules",
				OnClick: func() {
					m.Notice = "Opened quota rules"
				},
			},
		})
	})
}
```

## Grouped keyboard shortcut cheat sheets

Collapse permanent shortcut strips out of dense panels and dialogs into a
corner `?` button with `KeepFocus: true` so opening the bubble never steals
focus from an active input field.

```go
package helptipshortcutsexample

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/helptip"
)

type ToolbarModel struct{}

func (m *ToolbarModel) View(c *ui.Context) {
	c.Key("shortcuts-help")
	helptip.HelpTip(c, helptip.Options{
		Variant:   helptip.VariantHelp,
		Placement: helptip.PlacementBelowEnd,
		KeepFocus: true,
		Title:     "Navigation & Shortcuts",
		Markdown:  "Filter live or drill straight in. **Left and Right arrows** stay with the text cursor.",
		Sections: []helptip.Section{
			{
				Heading: "Navigation",
				Shortcuts: []helptip.ShortcutItem{
					{Label: "Move selection", Keys: []string{"↑", "↓"}},
					{Label: "Open folder", Keys: []string{"Tab", "/"}},
					{Label: "Go to parent", Keys: []string{"⌫"}},
				},
			},
			{
				Heading: "Selection & Tips",
				Shortcuts: []helptip.ShortcutItem{
					{Label: "Confirm target", Keys: []string{"↵"}},
					{Label: "Reveal dotfiles", Note: "Type leading `.`"},
					{Label: "Close / Cancel", Keys: []string{"Esc"}},
				},
			},
		},
	})
}
```

## Trigger modes and accessibility

- **`TriggerClick` (default)**: Opens an anchored `surface.PopoverWith` dialog on click, `Enter`, or `Space`, dismissing on `Escape` or outside click. Works consistently on mouse, keyboard, and touch devices without accidental hover occlusion near close buttons, and supports interactive `Footer` links or actions. When a non-empty `Footer` is supplied and `MaxHeight` is zero, the default popover `MaxHeight` relaxes from `360 DIP` to `480 DIP` (clamped to available viewport room). When both upper content and a footer are present and the bounded content height is at least `97 DIP`, only the upper content scrolls while the footer divider and action bar stay pinned at the bottom; below `97 DIP` the whole bubble falls back to the single outer scroll container so the footer remains reachable rather than clipped. `KeepFocus: true` prevents pointer activation from stealing focus from an active editor while preserving keyboard `Tab` reachability to the trigger.
- **`TriggerHover`**: `OpenDelay` sets the hover dwell (zero uses the default, negative opens immediately). Opens a read-only `hovercard.HoverCard` on hover or keyboard focus (optionally sharing a `*hovercard.Scope` across sibling triggers). Useful for compact read-only help triggers mounted inside an already open popover where opening a second modal popover would dismiss the parent. Custom `Section.Body` slots in `TriggerHover` mode are enforced read-only and must be reserved for static visuals such as legends; place interactive controls in `TriggerClick`.
- **Controlled or uncontrolled**: `Open` binds `TriggerClick` state (`TriggerHover` uses `Scope`). Omit `Open` for automatic component-local state with unmount, mode-switch, binding-switch, hidden, and disabled cleanup, or pass `Open: &model.HelpOpen` together with `OnOpenChange` for caller control. `OnOpenChange` reports user- and component-initiated transitions; direct host mutations to `*Open` sync silently without emitting redundant callbacks.
- **Appearances and motion**: Moon Light, Moon Dark, OLED Pure Black (with pure `#000000` canvas and hairline outlines), High Contrast, and `ReduceMotion` resolve automatically from `ui/theme`.
