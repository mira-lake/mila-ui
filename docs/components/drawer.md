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
Width is a layout option rather than a separate form. `Width` defaults to 460
DIP, is constrained to the viewport, and fills windows below 720 DIP. The title
and close control stay above the independently scrolling body; optional wrapping
actions stay below it. A quiet theme border separates the stationary header from scrolling text.
Content aligns to a shared 20 DIP gutter. The panel uses
the active theme's overlay material. In OLED mode, a
docked panel draws one line against the exposed page. A full-width panel reaches
the window edges without an outer frame.

## Host contract

`DrawerRight` follows logical end and `DrawerLeft` follows logical start, so both mirror in RTL. Narrow drawers compress the content gutters to preserve the close control. Tall headers and footers scroll independently within their height limits. Replacing the open pointer resets drawer motion.

Keep the open value, draft and `ui.ScrollState` on the original window model.
Give each instance a stable key and **call Drawer every build, even when closed**.
The body and actions build synchronously while visible, including during exit.
Do not retain Elements or Context. Supply `nil` actions for reading without a
footer. Put `AutoFocus` on the intended initial field or action.

```go
package main

import (
 "fmt"
 "github.com/egoist/mygo/ui"
 "github.com/mira-lake/mila-ui/ui/button"
 "github.com/mira-lake/mila-ui/ui/input"
 "github.com/mira-lake/mila-ui/ui/surface"
)

type model struct {
 Open, Saved bool
 Draft string
 Scroll ui.ScrollState
}

func (m *model) View(c *ui.Context) {
 button.StyleButton(c, ui.Button(c, "Open panel"), button.Style{}).OnClick(func() { m.Open = true })
 if m.Saved { ui.Text(c, "Preferences saved").Role(ui.RoleStatus) }
 c.Key("preferences")
 surface.Drawer(c, &m.Open, surface.DrawerOptions{
  Title: "Reading preferences", Description: "Prepare a comfortable workspace for your next reading session.", Side: surface.DrawerRight,
 }, func() {
  input.SettingRow(c, input.FieldOptions{Label: "Workspace name", Stacked: true}, func() ui.Element {
   return input.Input(c, &m.Draft, input.Options{Label: "Workspace name"}).AutoFocus()
  })
  for i := range 14 {
   c.Key(i)
   ui.Column(c).Gap(6).Children(func() {
    ui.Text(c, fmt.Sprintf("%02d · Reading and organization", i+1)).FontWeight(500)
    ui.Text(c, "Keep related materials in a workspace, with a clear title and source for each note. Arrange reading by topic and return to where you left off.").TextColor(c.Theme().TextMuted).LineHeight(1.6)
   })
  }
 }, func() {
  button.StyleButton(c, ui.Button(c, "Save preferences"), button.Style{Variant: button.Primary}).OnClick(func() { m.Saved = true; m.Open = false })
 }, &m.Scroll)
}
```

Imports used above are `github.com/egoist/mygo/ui` and the library's `ui/button`,
`ui/input`, and `ui/surface` packages. Only a host action saves or submits data.
Close, Escape and backdrop dismissal change the open value immediately; they do
not discard a draft, reset scrolling or cancel work. Content may update while
open without replacing the instance. Use separate model fields and keys for
independent instances.

## Motion and dismissal

A native, finite 300 ms spring drives the panel offset and backdrop opacity
together. Reversing open during exit continues from the current position and
velocity. The same native DialogBase remains present and modal until the exit
reaches zero: it blocks backdrop click-through and keeps focus inside while the
panel is still visible. Focus then returns to the opener. A backdrop press that
initiates dismissal is consumed, including during exit. Instance-level
`DrawerOptions.ReduceMotion` and the system reduced-motion preference make
changes immediate. At rest no animation frames are requested. Resizing uses the
current viewport and progress; removing the component immediately removes its
presentation. To animate closing, retain the call until closed.

The title is capped to a fraction of window height so pathological text does not
push the close control or body out of reach; the full title remains the dialog's
accessible name. Keep custom action rows proportionate to the supported viewport.

Buttons and keyboard remain the dismissal paths. Legacy
`surface.Options.Drawer` and Dialog retain their geometry and immediate
dismissal behavior.

[Implementation](../../ui/surface)
