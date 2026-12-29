# Divider

`ui/divider` provides horizontal section breaks with optional text or native
content. The default is a single hairline. For a plain horizontal or vertical
rule that adapts to its parent, MyGo already provides `ui.Divider()`.

| Code | Form | Treatment |
| --- | --- | --- |
| `Divider-01` | Single Line Divider | A hairline on the open sides of a label |
| `Divider-02` | Double Line Divider | Top and bottom rules framing the content |
| `Divider-03` | Filled Divider | A quiet themed surface strip |
| `Divider-04` | Divider with Controls | Native history toggle and unread tag |
| `Divider-05` | Event Divider | Muted event label, icon and inline summary action |
| `Divider-06` | Inset Action Divider | Short outer lead-in and an opposite-end summary popover |

## Usage

```go
package example

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/divider"
	"github.com/mira-lake/mila-ui/ui/prop"
)

type Activity struct{ Expanded *ui.Signal[bool] }

func NewActivity() *Activity {
	return &Activity{Expanded: ui.NewSignal(false)}
}

func (v *Activity) View() {
	ui.Column().Style(s.Width(s.Fill), s.Gap(16)).Children(func() {
		divider.Divider(divider.Options{Text: prop.Str("Today"), Align: divider.Start})
		ui.Show(v.Expanded, func() {
			ui.Text("09:18 · Review feedback collected.")
		})
		divider.Divider(divider.Options{
			Content: func() {
				label := func() string {
					if v.Expanded.Get() {
						return "Hide earlier activity"
					}
					return "Show earlier activity"
				}
				button.Button(label, button.Options{
					Style: button.Style{Size: button.Small, Variant: button.Quiet},
				}).Expanded(v.Expanded).OnClick(func() {
					v.Expanded.Set(!v.Expanded.Peek())
				})
			},
		})
	})
}
```

Mount `NewActivity().View` once. The same signal controls the earlier row,
the button label and the accessible expanded state.

The labeled gallery forms each show one section break between activity rows.
The history action in `Divider-04` uses the existing Quiet button: its face
becomes visible on hover/press while native input and expansion stay intact.
For a plain structural boundary, omit `Text`, `Content` and `Actions`.

```go
divider.Divider(divider.Options{Variant: divider.Double}).Label("Section break")
```

## Quiet events and inset actions

The event form keeps a small icon, caption and optional time in `Content`.
Place a compact quiet button in that same slot for an inline notice. Use
`Actions` to separate the button from the caption with the flexible rule.

```go
divider.Divider(divider.Options{
	Align: divider.Start,
	Inset: true,
	Content: func() {
		ui.Icon(icons.History()).Style(s.Size(14), s.NoShrink(true)).AccessHidden(true)
		ui.Text("Review point").Style(s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…"))
		ui.Text("· 10:42").Style(s.NoShrink(true))
	},
	Actions: func() {
		open := ui.NewSignal(false)
		tokens := theme.TokensOf()
		anchor := button.Button("View summary", button.Options{
			Style: button.Style{Size: button.Small, Variant: button.Quiet},
		}).Style(
			s.FontSize(func() float32 { return tokens.Get().Typography.Caption }),
			s.FontWeight(400),
		).HasPopup(ui.PopupDialog).Expanded(open)
		anchor.OnClick(func() { open.Set(!open.Peek()) })
		surface.PopoverWith(anchor, open, surface.PopoverOptions{
			Role:  ui.RoleDialog,
			Label: prop.Str("Review summary"),
		}, func() {
			ui.Text("Review summary").Style(s.FontWeight(600))
			ui.Text("Keep frequent destinations in place and align list labels.").Selectable()
		})
	},
})
```

Add `ui/icons`, `ui/theme` and `ui/surface` to the imports in the usage example.
`Divider-06` opens a [surface popover](surface.md) beside its button without
moving the transcript. Escape, outside presses and the gallery's named close
button dismiss the popover. Escape and the close button return focus to the
trigger. The popup also closes when the trigger scrolls out of view or is
unmounted. The trigger reports its dialog popup and expanded state, and the
named summary uses the native dialog role. `Divider-05` uses inline disclosure
and reports its expanded state on the button.
Checkpoint creation, restoration, summary data and navigation remain host-owned.
The divider package itself has no dependency on the higher-layer surface;
the caller composes it inside the action slot.

`Inset` adds a 16 DIP outer hairline in the single-line Start/End forms.
Decorative gaps and insets can compress when the row runs out of room.
`Actions` sits opposite the label: at the reading end for Start, at the reading
start for End. Center places it after the trailing rule and centers the label
in the remaining space. Switching `Align` between `Start` and `End` swaps the
order of `Content` and `Actions`, so avoid rebuilding a focused multi-action
divider with `ui.DynamicOn` while focus is inside it (defer the alignment
switch until focus leaves) to keep keyboard focus from moving to the other
action. Action content keeps its intrinsic width;
callers size it to fit the available host width and give it a meaningful name.

## Appearance and composition

- `Single` is the default; `Double` frames a section, and `Filled` uses the
  current theme's surface. No opaque background is painted behind single-line
  content, so it composes on the host's surface without a cutout mismatch.
- `Center` is the default alignment. `Start` and `End` follow reading direction.
  Single-line rules only occupy the open sides; framed/filled content uses the
  same alignment within a 12 DIP inset.
- Text and custom content inherit the adopted 12 DIP caption size and muted ink,
  while native controls retain their own styling. Rules use `Border.Subtle`, or `Border.Base` in high contrast. Text has 12 DIP gaps to
  rules. Single-line labels have a 24 DIP minimum height; double/filled forms
  have a 32 DIP minimum and grow to fit their content. Plain single breaks are
  1 DIP high; plain double/filled breaks are 8 DIP high. Callers own spacing
  between sections using parent gaps or the returned element's margin.
- `Content` replaces `Text` and runs synchronously inside a bounded native row.
  Compose buttons, tags, icons or compact controls there. Custom children must
  fit the available width; allow text to shrink or controls to wrap as needed.
  The caller owns data, child state and action execution. Bind `Text` (`prop.Text`)
  for a changing label without a custom `Content` slot, and wrap structural
  `Variant` or `Align` switches in `ui.DynamicOn` (deferring `Align` switches
  while focus is inside a divider with interactive `Content` and `Actions`).
- Set `Orientation: ui.Vertical` for a plain 1 DIP vertical rule. It ignores
  text and slots. `Length` fixes a plain rule's span, and `Decorative: true`
  hides it from assistive technology.
- Plain horizontal rules expose `RoleSeparator` with horizontal orientation and optional
  `.Label(...)`, and never take focus. Populated rules expose `RoleGroup`; decorative
  rail segments are hidden while native children retain their roles and input.
  Long `Text` is ellipsized visually and keeps its full accessible name.

## Host actions

Application execution stays with the caller.

The [public tests](../../tests/divider) exercise disclosure state and isolation between instances.

[Implementation](../../ui/divider)
