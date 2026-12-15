# Help Tip (`ui/helptip`)

`ui/helptip` provides compact contextual help bubbles anchored to a subtle
circular `?` (`VariantHelp`) or `i` (`VariantInfo`) button. It fills the gap
between one-line `ui.Element.Tooltip` hints, read-only `ui/hovercard` entity
previews, and raw `surface.Popover` containers.

Use `helptip.RenderContent(options)` to render structured help inside a host container.

All three Gallery forms live under **Layout, Overlays & Settings → Help Tip**:

- **`HelpTip-01`** (`help-tip-basic`, page `788`): Lightweight Markdown field and metric help bubbles with inline code spans, bullets, hairline dividers, and optional footer actions.
- **`HelpTip-02`** (`help-tip-shortcuts`, page `789`): Panel corner `?` trigger collapsing keyboard legends into a summary sentence and divider-separated shortcut groups.
- **`HelpTip-03`** (`help-tip-sections`, page `790`): Multi-section bubbles combining Markdown, custom legend rows, and scoped hover warm handoff.

## Lightweight Markdown and divider-separated sections

`HelpTip` parses compact Markdown without an external parser.

- Paragraphs and unordered bullet items (`- `, `* `, `• `)
- Inline `**bold**`, `*italic*`, and `` `code` `` chips rendered with native `ui.Spans`, with `\*`, `` \` ``, and `\\` delimiter escapes (while leaving unrelated backslashes such as Windows paths untouched)
- Explicit horizontal rules (`---`) inside Markdown strings, plus automatic hairline dividers between top summary copy, consecutive non-empty `Sections`, and `Footer` actions

```go
package helptipbasicexample

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/helptip"
	"github.com/mira-lake/mila-ui/ui/prop"
)

type Model struct {
	Notice string
}

func (m *Model) View() {
	ui.Row().Style(s.Align(s.Center), s.Gap(6)).Children(func() {
		ui.Text("Workspace Quota")

		helptip.HelpTip(helptip.Options{
			Variant:  helptip.VariantHelp,
			Title:    prop.Str("Workspace Quota"),
			Markdown: prop.Str("Tracks **active runs** and `cache` layers.\n\n- Resets daily at 00:00 UTC\n- Paused jobs do not consume quota"),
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
corner `?` button. Set `KeepFocus: true` to keep the editor focused when the
user clicks the trigger.

```go
package helptipshortcutsexample

import (
	"github.com/mira-lake/mila-ui/ui/helptip"
	"github.com/mira-lake/mila-ui/ui/prop"
)

type ToolbarModel struct{}

func (m *ToolbarModel) View() {
	helptip.HelpTip(helptip.Options{
		Variant:   helptip.VariantHelp,
		Placement: helptip.PlacementBelowEnd,
		KeepFocus: true,
		Title:     prop.Str("Navigation & Shortcuts"),
		Markdown:  prop.Str("Filter live or drill straight in. **Left and Right arrows** stay with the text cursor."),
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
- **Bind click state** with `Open` and a caller-owned signal created with
  `ui.NewSignal(false)`. Omit `Open` for local state. `OnOpenChange` reports
  user and component transitions. Calling `Set` directly on the signal
  updates the popover silently. Switching modes or bindings, hiding,
  disabling or unmounting the trigger closes its previous click session.
  Hover triggers use `Scope` and ignore `Open`.
- **Bind live content** directly through `Title`, `Markdown`, `Label`, or
  `Tooltip` (`prop.Text` readers). Wrap changing `Sections` or `Footer`
  configurations in `ui.DynamicOn`.
- **Appearances and motion**: Moon Light, Moon Dark, OLED Pure Black (with pure `#000000` canvas and hairline outlines), High Contrast, and `ReduceMotion` resolve automatically from `ui/theme`.
