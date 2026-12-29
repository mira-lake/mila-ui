# Drawer

Import `github.com/mira-lake/mila-ui/ui/surface`. `surface.Drawer` presents a
full-height temporary panel from the window edge for reading or editing while
keeping the underlying page in context.

| Code | Form | Configuration |
| --- | --- | --- |
| `Drawer-01` | Right Drawer | Default trailing edge, 460 DIP |
| `Drawer-02` | Left Drawer | `Side: surface.DrawerLeft`, 460 DIP |

Both forms provide an editable workspace name, long reading content and a fixed
save action. Their complete public consumers are available in the gallery.
The `Width` layout option defaults to 460 DIP and is constrained to the
viewport. The drawer fills windows narrower than 720 DIP. The title
and close control stay above the independently scrolling body. Optional wrapping
actions stay below it. A quiet theme border separates the stationary header from scrolling text.
Content aligns to a shared 20 DIP gutter. The panel uses
the active theme's overlay material. In OLED mode, a
docked panel draws one line against the exposed page. A full-width panel reaches
the window edges without an outer frame.

## Host contract

`DrawerRight` follows logical end and `DrawerLeft` follows logical start, so both mirror in RTL. Narrow drawers compress the content gutters to preserve the close control. Tall headers and footers scroll independently within their height limits.

Mount `surface.Drawer` once and **keep it mounted while closed**. Pass a
`*ui.Signal[bool]` for visibility. Create the draft signal and scroll state
outside the body so both survive dismissal. The drawer builds its body and
actions when the panel mounts and keeps them through the exit animation.
`Configure` runs once per panel mount. Reopening during exit reuses that
panel and its bindings.
Supply `nil` actions for reading without a footer. Put `AutoFocus` on the
intended initial field or action.

```go
package main

import (
	"fmt"
	"log"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func preferences() {
	open := ui.NewSignal(false)
	saved := ui.NewSignal(false)
	draft := ui.NewSignal("")
	scroll := ui.NewScrollState()

	ui.Column().Style(s.Padding(theme.SpaceSection), s.Gap(theme.SpaceControl)).Children(func() {
		button.Button("Open panel", button.Options{}).OnClick(func() { open.Set(true) })
		ui.Show(saved, func() { ui.Text("Preferences saved").Role(ui.RoleStatus) })
	})
	surface.Drawer(open, surface.DrawerOptions{
		Title:       prop.Str("Reading preferences"),
		Description: prop.Str("Prepare a comfortable workspace for your next reading session."),
		Side:        surface.DrawerRight,
	}, func() {
		input.SettingRow(input.FieldOptions{Label: prop.Str("Workspace name"), Stacked: true}, func() ui.Element {
			return input.Input(draft, input.Options{Label: prop.Str("Workspace name")}).AutoFocus()
		})
		for i := range 14 {
			ui.Column().Style(s.Gap(theme.SpaceInline)).Children(func() {
				ui.Text(fmt.Sprintf("%02d · Reading and organization", i+1)).Style(s.FontWeight(s.Medium))
				ui.Text("Keep related materials in a workspace, with a clear title and source for each note. Arrange reading by topic and return to where you left off.").Style(
					s.TextColor(s.Palette.TextMuted), s.LineHeight(1.6),
				)
			})
		}
	}, func() {
		button.Button("Save preferences", button.Options{
			Style: button.Style{Variant: button.Primary},
		}).OnClick(func() {
			saved.Set(true)
			open.Set(false)
		})
	}, scroll)
}

func main() {
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:   "Reading preferences",
			Width:   960,
			Height:  640,
			Content: ui.View(preferences),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```

Only a host action saves or submits data. The example shows a local confirmation
on Save. Close, Escape and backdrop dismissal set the open signal to false
before calling `OnDismiss`. They leave the draft, scroll state and pending work
with the host. Calling `open.Set(false)` directly skips `OnDismiss`.

Give independent drawers separate signals and scroll states. Use bindings
inside the body or `prop.Text` getters (`Title`, `Description`) to update a
mounted drawer, and `ui.DynamicOn` to switch `open` signals or static geometry (`Side`, `Width`). A nil open signal shows no panel.
Disabling the enclosing container hides the drawer and preserves the host's open signal.

## Motion and dismissal

A native, finite 300 ms spring drives the panel offset and backdrop opacity
together. Reversing open during exit continues from the current position and
velocity. The same native `ui.DialogBase` remains present and modal until the exit
reaches zero. It blocks backdrop click-through and keeps focus inside while the
panel is still visible. Focus then returns to the opener. A backdrop press that
initiates dismissal is consumed, including during exit. Scoped
`theme.WithReducedMotion` and the system reduced-motion preference make
changes immediate. At rest no animation frames are requested. Resizing uses the
current viewport and progress. Unmounting the drawer removes it immediately.
To animate closing, change the open signal and leave the drawer mounted.

The title is capped to a fraction of window height so long titles cannot
push the close control or body out of reach. The full title remains the dialog's
accessible name. Keep custom action rows proportionate to the supported viewport.

`DrawerOptions.Scrim` accepts `DrawerScrimDefault`, `DrawerScrimSubtle` or
`DrawerScrimTransparent`. Even a transparent backdrop intercepts outside
presses. `surface.Surface` with `Options.Drawer` and `surface.Dialog` each
use their own geometry and dismiss immediately.

[Implementation](../../ui/surface)
