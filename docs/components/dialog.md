# Dialogs

Import `github.com/mira-lake/mila-ui/ui/surface`. Dialog is a reusable modal
container, independent of any application workflow. Compose fields, readers,
choices and actions through its body and action slots.

| Code | Form | Composition |
| --- | --- | --- |
| `Dialog-01` | Basic Dialog | Content-sized window; optional footer |
| `Dialog-02` | Icon Dialog | Optional semantic icon beside the title |
| `Dialog-03` | Form Dialog | Native field, help, validation and caller-supplied busy state |
| `Dialog-04` | Scrollable Dialog | Independently scrolling body; stationary title and actions |
| `Dialog-05` | Confirmation Dialog | Alert-dialog role; explicit choice; backdrop does not dismiss |
| `Dialog-06` | Nested Dialog | Independent child scope; one-layer dismissal and focus return |

## Undo, hold and explicit confirmation

| What the person needs | Control and keyboard behavior | What the application owns |
| --- | --- | --- |
| A chance to take back a routine archive | A [timed undo button](button.md#timed-undo-and-reservoir-fill) starts a grace period on Enter or Space. A second activation or focused Escape cancels it. [Try ReversibleAction-01](https://ui.withmila.dev/#components/ReversibleAction-01). | Defer the archive until `OnCommit`, then report its outcome with the matching ticket. |
| Protection from an accidental press when the consequence is already clear | A [hold button](button.md#hold-to-confirm) confirms once after a continuous press of Space or Enter. Releasing early cancels. [Try Button-11](https://ui.withmila.dev/#components/Button-11). | Name the target in context, execute the action in response to `OnConfirm` and handle failure. |
| Time to read which records will be permanently removed before deciding | Use `surface.AlertDialog` with the consequence and an explicit confirm action. Give Cancel initial focus. Escape dismisses the dialog. [Try Dialog-05](https://ui.withmila.dev/#components/Dialog-05). | Only the confirm action starts deletion. Closing the dialog preserves the records. |

A timed undo button can delay committing an operation. Recovering something
that has already been deleted requires a restore operation in the application.

## Composition

```go
import (
    "github.com/egoist/mygo/ui"
    "github.com/mira-lake/mila-ui/ui/button"
    "github.com/mira-lake/mila-ui/ui/input"
    "github.com/mira-lake/mila-ui/ui/surface"
)
```

Retain `Open`, `Value` and `Scroll` on the original window model. Give each
instance a key before construction:

```go
button.StyleButton(c, ui.Button(c, "Open dialog"), button.Style{}).
    OnClick(func() { model.Open = true })
c.Key("details")
surface.Dialog(c, &model.Open, surface.DialogOptions{
    Title: "Enter information",
    Description: "Provide a value to continue.",
}, func() {
    input.SettingRow(c, input.FieldOptions{
        Label: "Content", Stacked: true,
        Help: "Closing does not clear the current input.",
    }, func() ui.Element {
        return input.Input(c, &model.Value, input.Options{
            Label: "Content", Placeholder: "Enter some content…",
        }).AutoFocus()
    })
}, func() {
    button.StyleButton(c, ui.Button(c, "Cancel"), button.Style{
        Variant: button.Quiet,
    }).OnClick(func() { model.Open = false })
    button.StyleButton(c, ui.Button(c, "Submit"), button.Style{
        Variant: button.Primary,
    }).OnClick(model.Submit)
}, &model.Scroll)
```

`model.Submit` is an application action: it validates current input, starts
execution when appropriate, and closes only according to the application's
result policy. The gallery provides complete copyable consumers for every form.

## Appearance and geometry

The default width is 440 DIP. Supply `Width` for compact or wide content; the
viewport normally leaves a 12 DIP inset on each side. The inset shrinks on tiny windows to leave room for the close control. Oversized headers and action areas have separate scroll limits. Width is a layout
option, not a separate component. Height follows content up to the same viewport
inset. A short dialog stays compact; long content scrolls while the title and
wrapping action row stay outside the scroll, and a subtle header divider
appears once the body scrolls. The header, body, and tonal action footer share
a 24 DIP horizontal gutter (stepping down to 18/16 DIP on narrow viewports),
17 DIP semibold title, 13 DIP supporting description, 6 DIP outer radius (`theme.TokensOf(c).Radius.Panel`), and
elevated overlay surface (`tok.Surface.Overlay`). Test unusually tall
custom footers and descriptions against the application's smallest supported
viewport.

`Icon` supplies a decorative 18 DIP icon in a 36 DIP rounded tile (`AlertDialog`
tints the tile with semantic danger tokens). Essential meaning must remain in
the title and description. The dialog inherits the active `theme.Adopt` /
`theme.WithAppearance` scope and uses the same overlay material as
[other surfaces](surface.md). With an adopted pure-black (OLED) theme, the
dialog keeps a true black interior and visible outline perimeter. Supply `nil`
actions to omit the footer; actions may contain any suitable native controls.
Use existing button variants for emphasis, disabled and busy states.

## Focus, dismissal and confirmation

`Dialog` uses native MyGo `DialogBase`. Opening traps focus within the modal;
`AutoFocus` chooses the initial field or action. Tab cycles within it. Escape,
close and backdrop presses dismiss it; closing returns focus to its trigger.
These only change the open value. Closing does not submit, cancel a job, clear
input or persist data. Keep current input with its original owner across builds.

`AlertDialog` shares the layout and slots but exposes `RoleAlertDialog`, omits
the header close control, and ignores backdrop presses. Escape still dismisses
without selecting an action. Put `AutoFocus` on the explicit cancel button for
consequential choices. Only the supplied confirm callback performs the action.
A pending operation and its dismissal policy remain with the host; the returned
build-scoped panel supports native `Dismissed()` for `Dialog` policy. A busy
button alone does not prevent the window from closing.

Build a nested dialog inside its parent's body, with its own key, open value and
scroll state. Native modal scopes dismiss the top layer first. Bind the child trigger to a
retained `ui.Handle` and request its focus when the child closes, as the nested
gallery consumer demonstrates. This keeps the exact return target on MyGo
v0.10.0, which can otherwise focus the parent's first control. Clear child presentation when intentionally discarding
the parent so reopening it does not resurrect a child window. Never retain
Elements across builds.

## Focus and confirmation

The dialog traps keyboard focus while open and restores focus to the trigger on close. The host handles confirmation and any resulting operation. The Web SDK draws to a canvas. See [Web accessibility support](../architecture/publish-web.md#web-accessibility-support).

[Implementation](../../ui/surface)
