# Buttons and actions

The button family (`ui/button`, `ui/holdbutton`, `ui/slideconfirm`, `ui/undobutton`, and `ui/pixelbutton`) provides text, icon, toggle, split, hold, slide-to-confirm, undo, and pixel-field actions. The host supplies the label, state and activation callback. Each Gallery entry below shows a form of this button family.

If an action target may change, call `button.BindClick(element, capture, action)` in place of `OnClick`. The `capture` function runs on pointer or Space press and returns a predicate. Returning false from the predicate cancels the release. Pass nil for `capture` to protect against an interrupted press alone. Recheck action availability in the callback as well.

The independent snippets below use these imports. Keep the ones you need.

```go
import (
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/holdbutton"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/pixelbutton"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/slideconfirm"
	"github.com/mira-lake/mila-ui/ui/undobutton"
	"github.com/mira-lake/mila-ui/x/sendbutton"
)
```

| Code | Form | Contract |
| --- | --- | --- |
| `Button-01` | Text | One action; primary, neutral, quiet and dangerous faces |
| `Button-02` | Icon with text | Explicit leading and trailing examples |
| `Button-03` | Icon only | Square target, accessible name and tooltip |
| `Button-04` | On/off | A persistent pressed value; Fast and favorite examples |
| `Button-05` | In-place mode switch | One control changes fully from Plan to Build and back |
| `Button-06` | Menu | Text trigger and icon-only trigger; opening is not an action |
| `Button-07` | Split action/menu | Main action executes; adjacent trigger opens alternatives |
| `Button-08` | Loading | Text, icon-with-text and icon-only outline progress |
| `Button-09` | Icon motion | Rotation on explicit click or state change |
| `HoldButton-01` | Hold to archive | Neutral, continuous 0.6-second confirmation |
| `HoldButton-02` | Hold to delete | Danger face, continuous 0.6-second confirmation |
| `HoldButton-03` | Custom hold duration | Revoke access with a 1- or 1.5-second confirmation |
| `Button-10` | Icon copy | Clipboard feedback on the icon-only action |
| `Button-11` | Text copy | Label plus success/failure feedback |
| `Button-12` | Expanding copy | Label reveals on hover/focus; independent branch intent |
| `UndoButton-01` | Undo icon | Whole-face bottom-up fill; activate again to undo |
| `UndoButton-02` | Undo with text | Stable width through waiting, work and receipts |
| `UndoButton-03` | Undo archive row | Host-owned row exit after successful feedback |
| `SendButton-01` | Send and stop | One footprint: arrow, progress and stop; empty stays focusable |
| `PixelButton-01` | Pixel field | Quiet cell texture; pointer light, press ring and a folding Busy state |
| `SlideConfirm-01` | Slide to confirm | High-weight horizontal safety-interlock capsule for irreversible actions |

All use the same palette, sizes, spacing, native focus and input foundations.
Build each control once in the view. Its element remains valid while mounted.
Keep signals with the object and window they describe. In a changing list, key
`ui.For` by the original object ID. `OnClick` and `OnConfirm` both take `func()`.
Bind changing labels directly to a string signal or a `func() string`.
Reactive boolean states such as `Style.Busy` and `Style.Selected` take `prop.Bool`
(`prop.True`, `prop.Flag`, or a `func() bool`); disable buttons using native
`.Disabled(...)` on the returned element or an ancestor.

## Text and icons

```go
button.Button("Add project", button.Options{
	Style: button.Style{Variant: button.Primary},
	Icon:  icons.Plus,
}).OnClick(addProject)

button.Button("Continue", button.Options{
	EndIcon: icons.ArrowRight,
}).OnClick(continueAction)

button.IconButton("Copy", icons.Copy(), button.Style{
	Variant: button.Quiet,
}).OnClick(copyAction)
```

To change an action in the `Button-03` gallery, edit its row in
[`iconActions`](../../internal/gallery/button_icon.go). For example, changing the
Copy row’s variant updates the detail and module previews, the directory card
and the Go returned by **Copy code**. The card shows Copy and Refresh. The
detail shows all five actions and copies the current disabled and reduced-motion
settings. Supply the five callbacks in your application. Use
[`CopyButton`](#copy-actions-and-expanding-labels) for the clipboard receipt
shown in `Button-10`.

Omit icons for text-only actions. `Icon` is leading and `EndIcon` trailing in the
native layout direction. Both are decorative; the button owns the meaningful
name. Supply `Options.Content` (`func()`) to replace the default icon/label face
with custom synchronous children while keeping native button chrome, activation,
and the accessible `label`. `IconButton` fixes a square target and supplies its label and tooltip.
Custom SVGs work too; shared assets are returned read-only by the `icons` package.

`Neutral` is ordinary bordered, `Primary` identifies the main action, `Quiet`
reduces visual emphasis, and `Danger` accompanies an explicit destructive verb.
`button.Size` is a type alias for `theme.ControlSize`. `Small`, `Medium`, and
`Large` keep the body text scale and control radius, while `Mini` and `Compact`
use caption text and small radius for dense inline tools:

| Size | Height | Glyph | Horizontal padding | Icon/text gap |
| --- | --- | --- | --- | --- |
| Mini | 20 | 12 | 5 | 3 |
| Compact | 24 | 12 | 6 | 4 |
| Small | 28 | 14 | 8 | 4 |
| Medium | 36 | 16 | 12 | 6 |
| Large | 44 | 20 | 16 | 8 |

Padding and gaps follow the host theme's spacing unit; the table uses its default
4 DIP unit. Mode and timed-undo buttons reserve their widest content using the
same spacing. Icon-only targets stay square. Use the larger size where touch
comfort matters.

## Persistent on/off

```go
fast := ui.NewSignal(false)
button.ToggleButton(fast, "Fast", button.Options{Icon: icons.Zap})
```

A click or Space toggles the bound `*ui.Signal[bool]`. Observe the updated
value in `OnChange` and leave the native click handler in place. A nil binding
shows an unavailable, unchecked toggle.
The label stays Fast while the persistent pressed state changes. Set
`Style.IconOnly` for the separate favorite/star presentation; its label supplies
both the accessible name and tooltip. Disabled/busy suppress changes. For a
compact bordered strip of multiple independent on/off toggles that share one Tab
stop and merge adjacent active fills (`ToggleGroup-01`..`03`), use
`button.ToggleGroup` as documented in [Toggle Group](toggle-group.md).

## In-place mode switching

```go
buildMode := ui.NewSignal(false) // false selects Plan, true selects Build.
button.ModeButton(buildMode, [2]button.ButtonMode{
	{Label: prop.Str("Plan"), Icon: icons.Lightbulb, Variant: button.Neutral},
	{Label: prop.Str("Build"), Icon: icons.Wrench, Variant: button.Primary},
}, button.Style{})
```

This shows exactly one mode. Clicking or Space replaces its text, glyph and
face at the same position; clicking again switches back. Both labels are
measured to reserve a stable minimum width. Use short mode names. Native toggle
semantics expose the second mode as pressed; the accessible name says which
mode is current and which comes next. `OnChange` observes the updated value.
It does not become a segmented choice or open a selection menu.

The example deliberately demonstrates different per-mode emphasis; switching
modes does not require a primary face. Alongside a separate main action, start
with neutral faces for both modes and let their labels and icons identify the
choice. See [color meaning and emphasis](foundation.md#color-meaning-and-emphasis)
and the foundation gallery's composed toolbar.

## Menu and split action

```go
open := ui.NewSignal(false)
parts := button.MenuButton(open, "Actions", button.Options{})
parts.Popup(func(panel ui.Element) {
	menu.StyleMenuPanel(panel)
	menu.StyleMenuItem(parts.Item()).Label("Archive").
		Children(func() { ui.Text("Archive") }).OnClick(archive)
})
```

`MenuButton` returns native `*ui.MenuParts`. Give each menu its own open signal.
Supply an ellipsis `Icon` and `Style.IconOnly` for the icon-only form. Text
triggers get a trailing chevron unless `EndIcon` supplies
another glyph. MyGo owns pointer/Enter/Space/Down
opening, item navigation, Escape/outside dismissal and focus return. Opening or
closing without choosing an item never executes an item callback.
An open trigger keeps an emphasized face after the pointer leaves; its default
chevron points up until dismissal. Caller-supplied trailing glyphs remain intact.

```go
exportOpen := ui.NewSignal(false)
action, parts := button.SplitButton(exportOpen, "Export", button.SplitOptions{
	Button:    button.Options{Icon: icons.Download},
	MenuLabel: prop.Str("Other export options"),
})
action.OnClick(exportDefault)
parts.Popup(func(panel ui.Element) {
	menu.StyleMenuPanel(panel)
	menu.StyleMenuItem(parts.Item()).Label("Export JSON").
		Children(func() { ui.Text("Export JSON") }).OnClick(exportJSON)
}, ui.Placement{Side: ui.SideBottom, Align: s.End})
```

The `ui.Placement` argument aligns the popup with the trigger's logical end.
MyGo can flip the panel to fit the window. Outline progress still animates
unless the caller or system requests reduced motion.

The main and menu targets are separate native controls and separate Tab stops.
Joined halves retain hover/press colors but omit scale movement so they cannot
pull apart. The icon-only menu half inherits the main action's face; standalone
icon-button transparency does not remove its background or perimeter. Keep
the nonnil open signal with the split action. A nil signal disables both
halves. Becoming disabled or busy closes the popup before it can dispatch a
choice. Build each item inside `Popup`. Choosing a regular item closes the menu
before its `OnClick` runs. The host owns the work behind each action.

## Loading and icon motion

Here `busy` and `done` are host-owned `*ui.Signal[bool]` values. The `start`
handler clears `done` and sets `busy`. Clear `busy` when the job ends and
set `done` only on success. Omit `Icon` for text alone or set
`Style.IconOnly` for a square action.

```go
label := func() string {
	if done.Get() {
		return "Submitted"
	}
	return "Submit"
}
button.LoadingButton(label, button.Options{
	Icon: func() *ui.SVG {
		if done.Get() {
			return icons.Check()
		}
		return icons.Download()
	},
	Style: button.Style{Variant: button.Primary, Busy: busy.Get},
}).Style(s.AlignSelf(s.Start)).OnClick(start)
```

`LoadingButton` keeps the original text and icon, painting an indeterminate line
around the existing rounded outline while Busy. It adds no internal slot and
keeps content positions and target size unchanged. Reduced motion uses a static
outline. Setting Busy false does not claim success. Plain `StyleButton` keeps its
original behavior and does not add progress drawing.

After a successful result, the host can replace the label and icon with an
explicit completion state as above; failures should expose an error and allow
retry. Keep the control mounted and reserve the widest label and icon
combination when the surrounding layout must stay fixed. The Button-08 gallery
simulates 1.2 seconds of work, then retains “Submitted” and a check until the
next click. Its directory preview and three detail examples have independent
state; the library itself does not run this simulation.

In a stretching column, `.Style(s.AlignSelf(s.Start))` keeps the content-sized button
shown above. For an intentionally full-width form action, use `.Style(s.Width(s.Fill))`
instead. Loading itself never selects or changes the width policy.

```go
angle := ui.NewSignal(float32(0))
button.Button("Rotate icon", button.Options{
	Icon: icons.RefreshCw, IconAngle: angle.Get,
}).OnClick(func() { angle.Update(func(v float32) float32 { return v + 360 }) })
```

Only the leading glyph rotates, using native 200ms animation; text and target
stay still. Scoped `theme.WithReducedMotion`, `motion.Adopt`, or the system
preference applies the final angle immediately and removes press movement. For
a stateful chevron, use a `ToggleButton` with an `IconAngle` closure that reads
the toggle signal and returns 0 or 180 degrees.

## Pixel field actions

The host supplies `running`, `unavailable` and `done` as boolean signals.
`requestCompaction` starts the job and the host publishes its outcome.

```go
label := func() string {
	if done.Get() {
		return "Context compacted"
	}
	return "Compact context"
}
pixelbutton.Button(label, pixelbutton.Options{
	Icon: func() *ui.SVG {
		if done.Get() {
			return icons.Check()
		}
		return icons.Minimize2()
	},
	Style: button.Style{Size: button.Small, Busy: running.Get},
}).Disabled(unavailable.Get).Style(s.MinWidth(156)).OnClick(requestCompaction)
```

`pixelbutton.Button` paints a grid of 3-DIP cells on the existing face. At rest it
keeps a faint ink texture; pointer proximity lights cells, and a press or
keyboard activation sends a short ring outward. The field follows the existing
control height, radius, variant, hover and press faces, and disabled and busy
states. The field paints behind the content without moving the label or icon
or resizing the target. When a completion state changes the label, reserve the
widest content if the surrounding layout must stay fixed.

Busy is an indeterminate, host-owned fact. While set, two narrow pixel fronts
cross the face toward the center with random pauses, and isolated cells spark
during a pass. The component reports no percentage, estimate or completion and
never changes Busy itself. Publish the real request state and add a separate
status sentence when the wait needs explanation. A reduced-motion Busy state
keeps a static texture and the family's static outline; a disabled button does
not animate. While a pass, ripple or pointer response is alive the field paints
at a target rate capped at 24 frames per second. Once a busy field has faded back to rest, it
schedules one repaint for the next pass and asks for no frames meanwhile, so a
minutes-long action does not paint between passes. Idle or offscreen buttons
request no frames. Set `pixelbutton.Options.Motion` to `pixelbutton.Thread`, `pixelbutton.Diamond` or `pixelbutton.Stars` for a horizontal filament, a grid-aligned diamond or a sparse local constellation on entry and activation. The zero value (`pixelbutton.Ripple`) keeps the circular ripple. All four share the same busy fold and reduced-motion behavior. Set `SummaryGlyph: true` for a summarization action: three short lines gather in the leading icon slot while the pixel fronts repeatedly converge across the face with a brief pause between passes. Supply an idle icon to retain that slot across phases. The PixelButton-01 gallery shows an 8-second and a 30-second
host run.

Lit cells use the foreground ink on dark, primary and danger faces. A light
neutral face uses the accent for lit cells, so activity reads as light rather
than dark specks. The rest texture stays deliberately low-contrast: it is a
material on the face, not a status badge. Quiet and non-primary icon-only
actions keep the family's transparent rest face; the field reads most clearly
on a bordered or filled face.

Use `pixelbutton.SummaryField` to paint the compaction texture on an existing disclosure. For a continuous retry wait, attach `pixelbutton.RetryField` to the header while waiting. A soft wave moves through the shared pixel grid, and scoped or system reduced motion keeps it still. Both decorations preserve the host control’s keyboard and disclosure behavior.

## Compatibility and action groups

Use `button.StyleButton(ui.Button("Save"), style)` to style a native button.
It preserves the content and the element's native disabled state. `Busy` blocks
actions without adding progress content. Configure availability before attaching
`OnClick`.

In a decision row, including icon buttons and destructive actions, place Confirm or Continue at the trailing edge (far right in left-to-right layouts), Cancel, Reject or Keep before it, and the most consequential refusal (such as “Reject and Stop”) at the leading edge. Match Tab order to the visual order. For destructive or consequential choices, focus the safe option by default. Otherwise keep the component’s usual initial focus. When a control ends the action it started, keep it in place.

`button.ActionGroup().Children(...)` builds an aligned wrapping row.
Every enabled action has its own Tab stop. Enter or Space activates an
ordinary button. Space toggles a focused toggle. Applications own focus
recovery after asynchronous work.

The gallery manages its own settings and feedback below the preview, followed
by matching usage. No button performs I/O,
persistence or authoritative application work during rendering.

## Outline loading and icon action states

`LoadingButton` / `button.Options.Progress` paint an indeterminate traveling line
on the existing rounded outline while `Busy`. Idle and busy keep the exact same
label, icon, content positions and target size; no internal spinner slot is
reserved. Reduced motion keeps a static outline. Painting schedules repaint
only, and offscreen buttons do not animate. Busy remains caller-owned, blocks
activation and exposes the native accessibility state. Busy content retains its
normal contrast; explicitly disabled buttons and disabled parent groups still dim.

Standalone non-primary icon-only actions use a transparent resting face. Hover/press show
a soft face; destructive icons keep their danger ink and danger feedback.
Use `ToggleButton` for an on/off action with a persistent selected face. For a host-controlled destination or active filter, bind
`Style.Selected` (`prop.Bool`). It exposes checked semantics.
Neutral and quiet actions also show a selected face.

## Hold to confirm

```go
confirmed := ui.NewSignal(false)
holdbutton.Button(confirmed, "Hold to delete", holdbutton.Options{
	Style:          button.Style{Variant: button.Danger},
	Icon:           icons.Trash2,
	Duration:       600 * time.Millisecond,
	ConfirmedLabel: prop.Str("Delete confirmed"),
	OnConfirm:      requestDelete,
})
```

`holdbutton.Button` shares the native `ButtonBase`, Mila face and icon vocabulary.
Primary-pointer capture, focus, Tab and disabled semantics stay native. A
continuous pointer, Space or Enter hold confirms once at the threshold, sets
the `confirmed` signal to true, shows a check and disables the control. The default
`Duration` (also for nonpositive values) is 0.6 seconds. For a square target,
set `Style.IconOnly` and supply an icon. The label remains the accessible name
and tooltip. Use `Large` for a 44-DIP target.

Early release, moving outside the button, Escape, focus loss, hiding, disabling,
busy state or changing Duration cancels the active hold. A new press starts at
zero. While focused and enabled, the button takes unmodified Space and Enter
before enclosing shortcuts. Escape cancels the hold and still reaches any host
handler. Key auto-repeat cannot restart the timer.

Bind native `.Disabled(...)` or `Style.Busy` to changing availability.
When hiding an ancestor during a hold, use the same condition to disable
the button or unmount it with `ui.Show` so the deadline cannot fire first.
Wrap the control in `ui.DynamicOn` to switch confirmation signals cleanly. Progress needs only paint updates and one deadline timer. Reduced
motion suppresses press scale while keeping the essential timed fill.

The host owns the actual archive, delete or revoke operation and its receipt.
`OnConfirm` runs once after the signal changes, provided the button is still
mounted and enabled. Use the returned element for layout and focus. Leave
its click handler in place. A nil confirmation signal disables the control.

Keep a separate signal per object and window. Call `confirmed.Set(false)`
after an undo, a failed request or when allowing another confirmation.
Resetting during the same held input cannot repeat the action. Busy blocks
input without claiming success. `ConfirmedLabel` defaults to a localized
“Confirmed”, and the native description explains the hold time and keyboard
controls.

Use this when the consequence is already clear and preventing accidental
activation matters. A safe frequent action need not acquire this delay. Use a
dialog when the person must read additional consequences before agreeing.

Early release cancels the deadline immediately. The fill retracts unless
reduced motion is active.

## Slide to confirm

Bind the host's `running` boolean signal to block input while a request runs.
The returned slider is the focus target. A nil confirmation signal disables it.

```go
confirmed := ui.NewSignal(false)
slideconfirm.Confirm(confirmed, "Slide to delete worktree", slideconfirm.Options{
	Variant:        slideconfirm.Danger,
	ArmedLabel:     prop.Str("Release to delete"),
	ConfirmedLabel: prop.Str("Deletion confirmed"),
	Busy:           running.Get,
	OnConfirm:      requestDeleteWorktree,
})
```

The slider is 336 DIPs wide by default and shrinks to fit its parent. Its
height is 56 DIPs at `theme.ControlMedium`, 48 at `theme.ControlSmall`, `theme.ControlCompact` or `theme.ControlMini`, and 64 at
`theme.ControlLarge`. The handle follows the pointer until it snaps to the end of the
rail. The default threshold is 88% of travel. Positive finite `Threshold`
values are clamped to `[0.55, 0.98]`. Other values use the default.
`slideconfirm.Danger` is the default variant for destructive operations. Use
`slideconfirm.Primary` for critical deployments or commits and `slideconfirm.Neutral` for
a monochrome control.

Dragging begins only from the visible thumb handle—including mid-return while
springing back—and tapping the empty track nudges the handle without confirming.
Release the primary pointer at or beyond the threshold to set `confirmed`
to true and run `OnConfirm` once. The control checks the actual release
position, including on a fast drag. Retreating below the threshold disarms
the control and releasing there springs back to rest. A secondary or middle
button event during the drag cancels it. If `OnConfirm` calls
`confirmed.Set(false)` synchronously, the handle returns to rest.

Keyboard users step across the track with the logical forward arrow key
(`Right` in LTR, `Left` in RTL) in 25% increments or jump to the armed detent
with `End`, then press `Enter` or `Space` to commit; key auto-repeat is
blocked, and pressing `Enter`/`Space` before arming never confirms. `ArmedLabel`
customizes the pointer-drag release prompt while keyboard arming uses
`KeyArmedLabel` (defaulting to a localized Enter/Space prompt so pointer copy
never overrides keyboard instructions). `ArmedIcon` (`func() *ui.SVG`,
defaults to `icons.LockKeyholeOpen()`) and `ConfirmedIcon` (`func() *ui.SVG`,
defaults to `icons.Check()`) override the thumb glyph once past the threshold
and in the confirmed state. Moving more than one track height above or below
the track cancels the drag, even if the pointer returns before release.
`Escape`, focus loss, pointer cancel,
hiding, disabling or `Busy` cancels any active gesture. When switching targets
or signals dynamically, wrap `slideconfirm.Confirm` in `ui.DynamicOn` keyed by
both the target's stable business ID and the owner `*ui.Signal[bool]` pointer
so switching targets—or swapping signals under the same ID—remounts the control,
binds the new signal, and cancels any armed gesture (keying by ID alone keeps
writing to the previous signal).

The host manages execution and reset. `Busy` docks the handle with a
paint-only orbital indicator and blocks re-entry without claiming success or
auto-resetting. Call `confirmed.Set(false)` to rearm after failure, undo, or
completion. Both instance and system `ReduceMotion` suppress the springs,
handle nudges and orbital rotation while keeping full dragging
and keyboard confirmation active. In RTL layouts, the handle, rail direction,
and arrow keys mirror automatically. The gallery exposes `SlideConfirm-01`.

## Copy actions and expanding labels

`CopyButton` writes the supplied text to the clipboard. Pass a string for fixed
content or a string signal such as `replyText` for a changing reply.

```go
button.CopyButton("Copy reply", replyText, button.CopyButtonOptions{
	Style: button.Style{Size: button.Small, Variant: button.Quiet, IconOnly: true},
})
```

Omit `IconOnly` for a visible label. `ExpandLabel: true` instead reveals the label
inside the button on hover or keyboard focus, suppressing the duplicate tooltip
while expanded (keeping it only when collapsed, disabled, or truncated beyond
the 200-DIP cap). Use the returned element only
for layout or focus configuration. Leave the internal click handler in place.
Set `RetainFocus` to keep pointer focus while copying. A receipt never moves
focus back from another control. Use `OnCopied` to observe the text after a
successful write. When building the text is expensive, pass a `func() string`
and set `SourceVersion` to a revision reader: the text is built only when the
user copies, and any change of the revision retires the current receipt.
CopyButton claims Enter itself, including inside a native list or tree, so an
ancestor's row-submission shortcut cannot swallow the copy action.

The native `WriteClipboardThen` receipt determines feedback. Only a
successful write shows a check and localized “Copied”; a refused write shows an
alert and “Copy failed” and remains retryable. The copied string is unchanged,
including newlines and whitespace. Empty strings are valid content. Pending
writes expose busy state and block duplicate activation. Feedback lasts three
seconds by default; set `FeedbackDuration` to a positive duration to change it.
A new copy restarts the deadline. Changing `content` clears feedback and ignores
an older outstanding receipt. Hidden/unmounted instances never share feedback
with another instance. No clipboard I/O occurs merely from building the view.

Text forms reserve the largest idle/success/failure label width, including while
expanded, so receipt changes do not move neighboring controls. The icon slot
crossfades/scales over 150 ms without moving the text. Reduced motion swaps
immediately. Feedback expires on a native timer. When replacing the content
owner, mount a separate action for the new object even if the text is identical.

For other compact actions, attach the host action to `ExpandingIconButton`.

```go
button.ExpandingIconButton("Branch from here", icons.GitFork(), button.Style{
	Size: button.Small, Variant: button.Quiet,
}).OnClick(branchFromOriginalReply)
```

It remains one native button, with its full accessible name and tooltip while
collapsed. Hover or focus reveals the label over 180 ms. Leaving and blurring
collapses it unless `Style.Selected` keeps it open.
The glyph stays in its fixed size-dependent slot. Text expands inside a
clipping region, capped at 200 DIPs with ellipsis. By default the glyph
anchors at the logical start. An end-aligned message footer anchors it at
the logical end. In message actions and round footers, transient labels
extend inward over neighboring content and leave the icons in place.
Only the original icon receives clicks. When the full
label cannot fit before the opposite edge of the visible row, the tooltip
supplies it. A partially clipped icon stays collapsed. Buttons with
`Style.Selected` continue to reserve space for their labels. Reduced motion
changes width immediately.
Disabled/busy actions do not expand or activate. Touch, Enter and Space activate
on the first press without a separate reveal step. Each adjacent action remains
its own Tab stop; the row is not a roving toolbar. Native metadata does not
establish Web screen-reader support in the pinned SDK.

The gallery exposes `Button-10` (icon copy), `Button-11` (text copy), and
`Button-12` (expanding copy plus an independent branch intent). The branch action
is demonstrative; it does not create a session. These examples use the adopted
28-DIP Small face and 14-DIP icons. All public forms also accept the existing
36/44-DIP size options, shared face, press and focus treatment.

## Timed undo and reservoir fill

`undobutton.Button` opens a short undo window **after one activation**. The rising
level shows elapsed time in the undo window. The host starts work only when
the window expires and `OnCommit` fires. The control uses native `ButtonBase`,
the shared button face and the native painter. It needs no separate
notification, meter or scheduling service.

`UndoButton-01` is the square icon form; `UndoButton-02` adds visible text with the largest
phase label reserved; `UndoButton-03` composes the same button into an archive row.
Default size is 36 DIP, with the existing 28/44 DIP options. Waiting changes the
icon to `Undo2`, actual success to `Check`, and failure to `TriangleAlert`, without
moving the glyph slot. The full face fills from bottom to top with a smooth feathered
meniscus, clipped to the native corner radius. A waiting icon action keeps a soft
full-size face after hover ends so the reservoir remains legible. Reduced motion removes the
feathered meniscus and press movement while retaining the essential timed level.

Keep one `undobutton.State` per object and window. Its zero value is ready.
Do not copy it while active or reuse it for another object. When switching
objects dynamically, wrap the control in `ui.DynamicOn`.
Nil state or `OnCommit` disables the button. `Style.IconOnly`
selects the square form; `Icon` defaults to `icons.Timer()`. Supply the actual
action icon, such as `icons.Archive()`. `UndoLabel`, `BusyLabel`, `SuccessLabel`
and `FailureLabel` override localized defaults. Icon-only buttons keep the same
phase-specific accessible name and tooltip as text buttons. Phase changes are
announced once, not on every fill frame.

- Click, touch, pen, Enter or Space starts the default **2.5-second** window.
  Set `Duration: 2 * time.Second` for the shorter form. Nonpositive durations
  use the default. Only another activation of the button or `State.Reset()`
  cancels a pending window; `Escape` does not cancel and propagates normally,
  and no global undo shortcut takes over an editor's undo command.
- Countdown, commit callback/ticket, and feedback settlement belong to `State`,
  not the mounted element. Scrolling out of view, collapsing a parent,
  unmounting a row, virtual recycling, switching pages, hiding or deactivating
  the window, modal covers, losing focus, disabling the button or an ancestor,
  changing `Busy` or `Duration` (an active countdown keeps its original
  duration), or switching theme or locale do not cancel waiting. While disabled
  or `Busy`, user activation cannot cancel the countdown and the undo hint is
  hidden until the button is enabled again before the deadline; host `Reset()`
  still cancels immediately. Remounting
  the same `State` resumes displaying the remaining progress (where another
  activation still cancels) or the current post-commit phase. Call `Reset()`
  to stop timers and return the state to `Idle` explicitly while keeping it
  reusable; closing the window drops pending timers without committing and lets
  the window context be reclaimed (hosts should `Reset()` or discard `State`
  when retiring a window rather than reusing an active state across windows).
- At the deadline, `OnCommit(ticket)` runs once using the callback captured at
  activation and the button becomes busy. Its full reservoir now means the
  window has closed. Only a matching `Complete(ticket, nil)` produces success;
  an error produces retryable failure. `Complete` remains valid while unmounted;
  duplicate, stale, and reset receipts return false. There is no implicit
  success timeout, cancellation of host work, or automatic rollback.
- After a successful receipt, the check remains for **600ms** by default
  (`FeedbackDuration` overrides it). `Settled()` becomes true on schedule even
  while unmounted and stays true until `Reset`. A standalone host may reset a
  reusable action. A list host may now animate and remove its original row.
  Failure never settles or removes content.

Use `OnCommit` for the action and the returned element for layout and focus.
Keep the native click handler in place. For asynchronous work, capture
`c := ui.Current()` on the UI thread and post the receipt with
`c.Post(func() { state.Complete(ticket, err) })`. Retain the original state
and ticket for that attempt. Apply the authoritative application result
separately. `Complete` governs button feedback only.

This complete consumer simulates a successful receipt 400 ms after commit.
The example owns the simulated receipt timer so unmounting the view does not
strand the button in `Committing`; call `Reset()` to cancel it or on retirement.
Replace the simulation with the application's actual result path.

```go
package example

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/undobutton"
)

// ArchiveExample owns one original item's demonstration state.
type ArchiveExample struct {
	Undo          undobutton.State
	cancelReceipt func()
}

// Reset stops any active countdown or simulated receipt and returns to Idle.
func (a *ArchiveExample) Reset() {
	if a.cancelReceipt != nil {
		a.cancelReceipt()
		a.cancelReceipt = nil
	}
	a.Undo.Reset()
}

// View renders a labelled action with a simulated successful receipt.
func (a *ArchiveExample) View() {
	c := ui.Current()
	undobutton.Button(&a.Undo, "Archive", undobutton.Options{
		Icon:         icons.Archive,
		Duration:     2500 * time.Millisecond,
		UndoLabel:    prop.Str("Undo archive"),
		SuccessLabel: prop.Str("Archived"),
		OnCommit: func(ticket uint64) {
			if a.cancelReceipt != nil {
				a.cancelReceipt()
			}
			a.cancelReceipt = c.After(400*time.Millisecond, func() {
				a.cancelReceipt = nil
				a.Undo.Complete(ticket, nil)
			})
		},
	})
}
```

Read `Phase()` and `Settled()` in bindings or effects to follow the action.
The row example uses settlement to start a finite 200 ms native height and
opacity transition. It keeps the original title and row in place through
waiting, execution and successful feedback. This exit belongs to
the list host; the atomic button never deletes or hides a parent's content.
The gallery's 2-second, reduced-motion, disabled and failed-receipt settings
operate only their own example and update its copyable source.

The timed fill repaints without rebuilding the view. The deadline and
receipt feedback each use a one-shot timer owned by `State`. Countdown and
feedback timers survive unmount or hiding; `Reset()` or window close stops them.

## Send and stop

`sendbutton.Button` is the composer form that keeps one target while the request
moves from ready to submitting to streaming. It is documented separately because
its empty and focus behavior differs from ordinary disabled actions.
Bind `status` as a `*ui.Signal[sendbutton.Status]` and `draft` as a
`*ui.Signal[string]`. Set the status to `sendbutton.Idle`, `sendbutton.Submitting`
or `sendbutton.Streaming` as the request progresses.

```go
sendbutton.Button(sendbutton.Options{
	Status: status.Get,
	Empty:  func() bool { return strings.TrimSpace(draft.Get()) == "" },
	OnSend: send,
	OnStop: stop,
})
```

See [Send and stop button](send-button.md) for the complete state machine,
shape/size options, accessibility contract and reduced-motion behavior. The
catalogue form is `SendButton-01` under **AI Conversation → Send Button**.

See [Timed undo and reservoir fill](#timed-undo-and-reservoir-fill)
(`UndoButton-03`) for a reversible archive row alongside `UndoButton-01` and
`UndoButton-02`. The gallery also includes Toggle Button (`Button-04`) and Split
Button (`Button-07`).

[Implementation](../../ui/button)
