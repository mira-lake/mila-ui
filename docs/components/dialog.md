# Dialogs

Import `github.com/mira-lake/mila-ui/ui/surface`. Dialog is a reusable modal
container, independent of any application workflow. Compose fields, readers,
choices and actions through its body and action slots.

| Code | Form | Composition |
| --- | --- | --- |
| `Dialog-01` | Basic Dialog | Content-sized window; optional footer |
| `Dialog-02` | Icon Dialog | Optional semantic icon beside the title |
| `Dialog-03` | Form Dialog | Resumable draft, validation, busy state and last simulated submission |
| `Dialog-04` | Scrollable Dialog | Independently scrolling body; stationary title and actions |
| `Dialog-05` | Confirmation Dialog | Alert-dialog role; explicit choice; backdrop does not dismiss |
| `Dialog-06` | Nested Dialog | Independent child scope; one-layer dismissal and focus return |

## Undo, hold and explicit confirmation

| What the person needs | Control and keyboard behavior | What the application owns |
| --- | --- | --- |
| A chance to take back a routine archive | A [timed undo button](button.md#timed-undo-and-reservoir-fill) starts a grace period on Enter or Space. Only a second activation (or host `Reset`) cancels it; Escape propagates normally. | Defer the archive until `OnCommit`, then report its outcome with the matching ticket. |
| Protection from an accidental press when the consequence is already clear | A [hold button](button.md#hold-to-confirm) confirms once after a continuous press of Space or Enter. Releasing early cancels. | Name the target in context, execute the action in response to `OnConfirm` and handle failure. |
| Time to read which records will be permanently removed before deciding | Use `surface.AlertDialog` with the consequence and an explicit confirm action. Give Cancel initial focus. Escape dismisses the dialog. | Only the confirm action starts deletion. Closing the dialog preserves the records. |

A timed undo button can delay committing an operation. Recovering something
that has already been deleted requires a restore operation in the application.

## Composition

```go
import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/surface"
)
```

Create the open and text signals and the scroll state once per window
instance, outside the body and action builders. This keeps the draft across
dismissals. Pass the application's submit handler to the view.

```go
func detailsDialog(submit func(string, *ui.Signal[bool])) {
	open := ui.NewSignal(false)
	value := ui.NewSignal("")
	scroll := ui.NewScrollState()
	button.StyleButton(ui.Button("Open dialog"), button.Style{}).
		OnClick(func() { open.Set(true) })
	surface.Dialog(open, surface.DialogOptions{
		Title:       prop.Str("Enter information"),
		Description: prop.Str("Provide a value to continue."),
	}, func() {
		input.SettingRow(input.FieldOptions{
			Label: prop.Str("Content"), Stacked: true,
			Help: prop.Str("Closing does not clear the current input."),
		}, func() ui.Element {
			return input.Input(value, input.Options{
				Label: prop.Str("Content"), Placeholder: prop.Str("Enter some content…"),
			}).AutoFocus()
		})
	}, func() {
		button.StyleButton(ui.Button("Cancel"), button.Style{
			Variant: button.Quiet,
		}).OnClick(func() { open.Set(false) })
		button.StyleButton(ui.Button("Submit"), button.Style{
			Variant: button.Primary,
		}).OnClick(func() { submit(value.Peek(), open) })
	}, scroll)
}
```

The `submit` callback validates the current text and starts work when
appropriate. Call `open.Set(false)` when the application's result policy
allows dismissal. The gallery provides complete copyable consumers for every form.

## Appearance and geometry

The default width is 440 DIP. Supply `Width` for compact or wide content; the
viewport normally leaves a 12 DIP inset on each side. The inset shrinks on tiny windows to leave room for the close control. Oversized headers and action areas have separate scroll limits. Width is a layout
option, not a separate component. Height follows content up to the same viewport
inset. A short dialog stays compact; long content scrolls while the title and
wrapping action row stay outside the scroll, and a subtle header divider
appears once the body scrolls. The header, body, and tonal action footer share
a 24 DIP horizontal gutter (stepping down to 18/16 DIP on narrow viewports),
17 DIP semibold title, 13 DIP supporting description, 6 DIP outer radius (`tok.Radius.Panel`), and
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

In a decision row, including icon buttons and destructive actions, place Confirm or Continue at the trailing edge (far right in left-to-right layouts), Cancel, Reject or Keep before it, and the most consequential refusal (such as “Reject and Stop”) at the leading edge. Match Tab order to the visual order. For destructive or consequential choices, focus the safe option by default. Otherwise keep the component’s usual initial focus. When a control ends the action it started, keep it in place. An informational dialog with only a tool such as Copy and a Close button falls outside this rule.

`Dialog` uses native MyGo `DialogBase`. Opening traps focus within the modal;
`AutoFocus` chooses the initial field or action. Tab cycles within it. Escape,
close and backdrop presses dismiss it; closing returns focus to its trigger.
Dismissal changes the open signal. It does not submit, cancel a job, clear
input or persist data. Keep the draft signal outside the modal body.

In `Dialog-03`, submitting “Two” records it as the last simulated submission.
Edit the text to “Three” and cancel. The next opening resumes “Three” while
the receipt still shows “Two”. Only a successful submission updates the
receipt. For an asynchronous operation, retain the value sent to the host
and record that value on success. Keep both signals on the window model
if the entire form can unmount.

`AlertDialog` shares the layout and slots but exposes `RoleAlertDialog`, omits
the header close control, and ignores backdrop presses. Escape still dismisses
without selecting an action. Put `AutoFocus` on the explicit cancel button for
consequential choices. Only the supplied confirm callback performs the action.
Use `DialogOptions.Configure` to customize the mounted panel. On user
dismissal, `DialogOptions.OnDismiss` runs after the open signal becomes false.
To keep the dialog open during a pending operation, set it back to true in
that callback. Programmatic changes to the signal bypass `OnDismiss`. A busy
button alone does not prevent the window from closing.

Mount a nested dialog inside its parent's body with its own open signal and
scroll state. Escape dismisses the top layer first and restores focus to the
surviving child trigger. If the host keeps the child signal outside the parent,
clear it when discarding the parent so reopening the parent starts with the
child closed.

## Focus and confirmation

The dialog traps keyboard focus while open and restores focus to the trigger on close. The host handles confirmation and any resulting operation. The Web SDK draws to a canvas. See [Web accessibility support](../architecture/publish-web.md#web-accessibility-support).

[Implementation](../../ui/surface)
