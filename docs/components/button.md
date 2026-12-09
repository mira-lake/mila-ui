# Buttons and actions

The button package provides text, icon, toggle, split, hold, slide-to-confirm and undo actions. The host supplies the label, state and activation callback. Each Gallery entry below shows a form of the same public package.

Example imports for this page:

```go
import (
    "time"

    "github.com/egoist/mygo/ui"
    "github.com/mira-lake/mila-ui/ui/button"
    "github.com/mira-lake/mila-ui/ui/icons"
    "github.com/mira-lake/mila-ui/ui/menu"
)
```

| Entry / numeric alias | Form | Contract |
| --- | --- | --- |
| `button` / 86 | Text | One action; primary, neutral, quiet and dangerous faces |
| `button-icon-text` / 87 | Icon with text | Explicit leading and trailing examples |
| `button-icon` / 88 | Icon only | Square target, accessible name and tooltip |
| `button-toggle` / 89 | On/off | A persistent pressed value; Fast and favorite examples |
| `button-mode` / 90 | In-place mode switch | One control changes fully from Plan to Build and back |
| `button-menu` / 91 | Menu | Text trigger and icon-only trigger; opening is not an action |
| `button-split` / 92 | Split action/menu | Main action executes; adjacent trigger opens alternatives |
| `button-loading` / 93 | Loading | Text, icon-with-text and icon-only outline progress |
| `button-motion` / 94 | Icon motion | Rotation on explicit click or state change |
| `button-hold-archive` / 199 | Hold to archive | Neutral, continuous 0.6-second confirmation |
| `button-hold-delete` / 200 | Hold to delete | Danger face, continuous 0.6-second confirmation |
| `button-hold-duration` / 201 | Custom hold duration | Revoke access with a 1- or 1.5-second confirmation |
| `button-copy-icon` / 252 | Icon copy | Clipboard feedback on the icon-only action |
| `button-copy-text` / 253 | Text copy | Label plus success/failure feedback |
| `button-expand` / 254 | Expanding copy | Label reveals on hover/focus; independent branch intent |
| `button-undo-icon` / 410 | Undo icon | Whole-face bottom-up fill; activate again to undo |
| `button-undo-text` / 411 | Undo with text | Stable width through waiting, work and receipts |
| `button-undo-row` / 412 | Undo archive row | Host-owned row exit after successful feedback |
| `send-button-standard` / 735 | Send and stop | One footprint: arrow, progress and stop; empty stays focusable |
| `button-pixel` / 741 | Pixel field | Quiet cell texture; pointer light, press ring and a folding Busy state |
| `button-slide-confirm` / 792 | Slide to confirm | High-weight horizontal safety-interlock capsule for irreversible actions |

All use the same palette, sizes, spacing, native focus and input foundations.
Use stable `c.Key` identity before construction, especially when content changes.
Returned elements and menu parts are valid only during the current build; retain
host data and `ui.Handle`, never a returned element or parts.

## Text and icons

```go
c.Key("add")
button.Button(c, "Add project", button.Options{
    Style: button.Style{Variant: button.Primary},
    Icon: icons.Plus(), // import github.com/mira-lake/mila-ui/ui/icons
}).OnClick(addProject)

c.Key("continue")
button.Button(c, "Continue", button.Options{
    EndIcon: icons.ArrowRight(),
}).OnClick(continueAction)

c.Key("copy")
button.IconButton(c, "Copy", icons.Copy(), button.Style{
    Variant: button.Quiet,
}).OnClick(copyAction)
```

To change an action in the `Button-03` (`button-icon`) gallery, edit its row in
[`iconActions`](../../internal/gallery/button_icon.go). For example, changing the
Copy row’s variant updates the detail and module previews, the directory card
and the Go returned by **Copy code**. The card shows Copy and Refresh. The
detail shows all five actions and copies the current disabled and reduced-motion
settings. Supply the five callbacks in your application. Use
[`CopyButton`](#copy-actions-and-expanding-labels) for the clipboard receipt
shown in `Button-13`.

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
// fast is a persistent bool owned by the host.
c.Key("fast")
button.ToggleButton(c, &fast, "Fast", button.Options{Icon: icons.Zap()})
```

MyGo `ToggleBase` owns input and pressed semantics. A click or Space toggles the
bound value; observe `OnChange` if needed. Do not invert it again in `OnClick`.
The label stays Fast while the persistent pressed state changes. Set
`Style.IconOnly` for the separate favorite/star presentation; its label supplies
both the accessible name and tooltip. Disabled/busy suppress changes. For a
compact bordered strip of multiple independent on/off toggles that share one Tab
stop and merge adjacent active fills (`ToggleGroup-01`..`03`), use
`button.ToggleGroup` as documented in [Toggle Group](toggle-group.md).

## In-place mode switching

```go
// buildMode is a persistent bool: false = Plan, true = Build.
c.Key("working-mode")
button.ModeButton(c, &buildMode,
    button.ButtonMode{Label: "Plan", Icon: icons.Lightbulb(), Variant: button.Neutral},
    button.ButtonMode{Label: "Build", Icon: icons.Wrench(), Variant: button.Primary},
    button.Style{},
)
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
// open is persistent.
c.Key("actions")
parts := button.MenuButton(c, &open, "Actions", button.Options{})
parts.Popup(func(panel ui.Element) {
    menu.StyleMenuPanel(c, panel)
    menu.StyleMenuItem(c, parts.Item()).Label("Archive").
        Children(func() { ui.Text(c, "Archive") }).OnClick(archive)
})
```

`MenuButton` returns native `ui.MenuParts`. Supply an ellipsis `Icon` and
`Style.IconOnly` for the icon-only form. Text triggers get a trailing chevron
unless `EndIcon` supplies another glyph. MyGo owns pointer/Enter/Space/Down
opening, item navigation, Escape/outside dismissal and focus return. Opening or
closing without choosing an item never executes an item callback.
An open trigger keeps an emphasized face after the pointer leaves; its default
chevron points up until dismissal. Caller-supplied trailing glyphs remain intact.

```go
c.Key("export")
action, parts := button.SplitButton(c, &exportOpen, "Export", "Other export options",
    button.Options{Icon: icons.Download()})
action.OnClick(exportDefault)
parts.Popup(func(panel ui.Element) {
    menu.StyleMenuPanel(c, panel).
        AttachTo(parts.Trigger, ui.AnchorBottomEnd, ui.AnchorTopEnd)
    menu.StyleMenuItem(c, parts.Item()).Label("Export JSON").
        Children(func() { ui.Text(c, "Export JSON") }).OnClick(exportJSON)
})
```

The joined halves keep their press scale fixed; progress still animates unless
the caller or system requests reduced motion.
The example's panel aligns with the joined control's logical end; placement is
owned by this popup composition, with native flipping at the window edge.

The main and menu targets are separate native controls and separate Tab stops.
Joined halves retain hover/press colors but omit scale movement so they cannot
pull apart. The icon-only menu half inherits the main action's face; standalone
icon-button transparency does not remove its background or perimeter. Keep
the non-nil `open` binding with the split's key. Becoming disabled or busy
closes the popup before it can dispatch a choice. The returned action and menu
parts expire after the current build. The caller owns the original object
identity and the work behind each action.

## Loading and icon motion

```go
// busy and done are persistent; start owns the actual job and its result.
// Set done only after success, and clear it when starting another attempt.
label, icon := "Submit", icons.Download()
if done {
    label, icon = "Submitted", icons.Check()
}
c.Key("submit")
button.LoadingButton(c, label, button.Options{
    Icon: icon, // omit for text progress, IconOnly for a square form
    Style: button.Style{Variant: button.Primary, Busy: busy},
}).AlignSelf(ui.Start).OnClick(start)
```

`LoadingButton` keeps the original text and icon, painting an indeterminate line
around the existing rounded outline while Busy. It adds no internal slot and
keeps content positions and target size unchanged. Reduced motion uses a static
outline. Setting Busy false does not claim success. Plain `StyleButton` keeps its
original behavior and does not add progress drawing.

After a successful result, the host can replace the label and icon with an
explicit completion state as above; failures should expose an error and allow
retry. Keep the control's key stable, and reserve the widest label and icon
combination when the surrounding layout must stay fixed. The Button-08 gallery
simulates 1.2 seconds of work, then retains “Submitted” and a check until the
next click. Its directory preview and three detail examples have independent
state; the library itself does not run this simulation.

In a stretching column, `.AlignSelf(ui.Start)` keeps the content-sized button
shown above. For an intentionally full-width form action, use `.FillWidth()`
instead. Loading itself never selects or changes the width policy.

```go
// angle is a persistent target; this example only demonstrates icon rotation.
c.Key("rotate")
button.Button(c, "Rotate icon", button.Options{
    Icon: icons.RefreshCw(), IconAngle: angle,
}).OnClick(func() { angle += 360 })
```

Only the leading glyph rotates, using native 200ms animation; text and target
stay still. `button.Style.ReduceMotion` or the system preference applies the
final angle immediately and removes press movement. For a stateful chevron,
use a `ToggleButton` and set `IconAngle` to 0/180 from its host-owned value.
This is rotation, not general SVG path morphing. No Morphicons runtime is added.

## Pixel field actions

```go
// running and unavailable are host-owned facts, not library timers.
label, icon := "Compact context", icons.Minimize2()
if done {
    label, icon = "Context compacted", icons.Check()
}
c.Key("compact")
button.PixelButton(c, label, button.PixelButtonOptions{
    Icon: icon,
    Style: button.Style{Size: button.Small, Busy: running, Disabled: unavailable},
}).MinWidth(156).OnClick(requestCompaction)
```

`PixelButton` paints a grid of 3-DIP cells on the existing face. At rest it
keeps a faint ink texture; pointer proximity lights cells, and a press or
keyboard activation sends a short ring outward. The field follows the existing
control height, radius, variant, hover and press faces, and disabled and busy
states. It adds no layout child and never changes the label, icon, content
positions or target size. When a completion state changes the label, reserve the
widest content if the surrounding layout must stay fixed.

Busy is an indeterminate, host-owned fact. While set, two narrow pixel fronts
cross the face toward the center with random pauses, and isolated cells spark
during a pass. The component reports no percentage, estimate or completion and
never changes Busy itself. Publish the real request state and add a separate
status sentence when the wait needs explanation. A reduced-motion Busy state
keeps a static texture and the family's static outline; a disabled button does
not animate. While a pass, ripple or pointer response is alive the field paints
at 30 frames a second; once a busy field has faded back to its rest texture, it
schedules one repaint for the next pass and asks for no frames meanwhile, so a
minutes-long action does not paint between passes. Idle or offscreen buttons
request no frames. Set `PixelButtonOptions.Motion` to `PixelThread`, `PixelDiamond` or `PixelStars` for a horizontal filament, a grid-aligned diamond or a sparse local constellation on entry and activation. The zero value keeps the circular ripple. All four share the same busy fold and reduced-motion behavior. Set `SummaryGlyph: true` for a summarization action: three short lines gather in the leading icon slot while the pixel fronts repeatedly converge across the face with a brief pause between passes. Supply an idle icon to retain that slot across phases. The Button-18 gallery shows an 8-second and a 30-second
host run.

Lit cells use the foreground ink on dark, primary and danger faces. A light
neutral face uses the accent for lit cells, so activity reads as light rather
than dark specks. The rest texture stays deliberately low-contrast: it is a
material on the face, not a status badge. Quiet and non-primary icon-only
actions keep the family's transparent rest face; the field reads most clearly
on a bordered or filled face.

Use `button.SummaryField` (or `button.SummaryFieldWithMotion` with an explicit `reduceMotion` flag) to paint the compaction texture on an existing disclosure. For a continuous retry wait, attach `button.RetryField` (or `button.RetryFieldWithMotion`) to the header while waiting. A soft wave moves through the shared pixel grid, and reduced motion keeps it still. Both decorations preserve the host control’s keyboard and disclosure behavior.

## Compatibility and action groups

Existing `StyleButton(c, ui.Button(...), style)` and `ActionGroup` remain valid.
`StyleButton` preserves the supplied native button's content and disabled state.
`Busy` blocks actions without adding progress content. Configure availability
before attaching `OnClick` and leave the resulting disabled flag in place.

`ActionGroup(c).Children(...)` is an aligned wrapping row. Every enabled action
is its own Tab stop; it is not a segmented choice or roving toolbar. Enter/Space
activate ordinary buttons, while native toggles use Space. Disabled/busy follow
MyGo's focus behavior; applications own focus recovery after asynchronous work.

The gallery settings and local feedback are demonstrations, not library state.
They sit below the preview, followed by matching usage. No button performs I/O,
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
Persistent selection belongs to `ToggleButton`, whose selected face remains
visible. Ordinary actions never acquire a persistent selected state.

## Hold to confirm

```go
// Retain confirmed per object and window; it describes intent, not success.
c.Key("delete-original-object")
button.HoldButton(c, &confirmed, "Hold to delete", button.HoldButtonOptions{
    Style: button.Style{Variant: button.Danger},
    Icon: icons.Trash2(),
    Duration: 600 * time.Millisecond,
    ConfirmedLabel: "Delete confirmed",
    OnConfirm: requestDelete,
})
```

`HoldButton` shares the native `ButtonBase`, Mila face and icon vocabulary.
Primary-pointer capture, focus, Tab and disabled semantics stay native. A
continuous pointer, Space or Enter hold confirms once at the threshold, sets
`confirmed` to true, shows a check and disables the control. The default
`Duration` (also for nonpositive values) is 0.6 seconds. `Style.IconOnly` is
ignored: a visible instruction is required. Use `Large` for a 44-DIP target.

Early release, moving outside the button, Escape, focus loss, hiding, disabling,
busy state or changing Duration cancels the active hold. A new press starts at
zero. While focused and enabled, the button takes unmodified Space and Enter
before enclosing shortcuts. Escape cancels the hold and still reaches any host
handler. Key auto-repeat cannot restart the timer.
Visibility is read from the last committed frame. When a host hides an ancestor,
also omit the button or set `Style.Disabled` from the same condition to cancel
in the build that applies the hide.
The progress tint requests paint-only updates at the display's refresh rate,
with one view wake-up at the deadline; reduced motion suppresses press scale
while keeping the essential timed fill.
There is no goroutine or background job.

The host owns the actual archive/delete/revoke operation and its receipt. The
callback runs once during the threshold action phase after the completed tree
permits activation; queue collection mutations in the host rather than mutating
a collection being rendered. Never retain build-scoped elements in it. Do not attach `OnClick` or
use `Clicked` on the returned element for the confirmation action. The return
value is for layout/focus configuration only. A nil `confirmed` disables the
control. Keep both its key and bool with the original object/window.

Set `confirmed` back to false after an undo, a failed request, or when allowing
another confirmation. A reset during the same held input cannot repeat it.
Busy blocks input; it does not mean the operation succeeded. `ConfirmedLabel`
defaults to a localized “Confirmed”, and the native description explains the
hold time and keyboard controls.

Use this when the consequence is already clear and preventing accidental
activation matters. A safe frequent action need not acquire this delay. Use a
dialog when the person must read additional consequences before agreeing.

Releasing resets progress immediately.

## Slide to confirm

```go
// Keep confirmed with the original object and window; reset after undo or failure.
c.Key("delete-worktree")
button.SlideConfirm(c, &confirmed, "Slide to delete worktree", button.SlideConfirmOptions{
    Variant:        button.SlideDanger,
    ArmedLabel:     "Release to delete",
    ConfirmedLabel: "Deletion confirmed",
    Busy:           running,
    OnConfirm:      requestDeleteWorktree,
})
```

`SlideConfirm` renders a high-weight capsule interlock (56 DIP default; 48 DIP
`Small`, 64 DIP `Large`) with a sculpted handle, recessed machined rail,
charged energy wake, and a threshold detent cradle at 88% travel by default
(`Threshold` clamps to `[0.55, 0.98]`). `Variant` defaults to `SlideDanger` for
destructive operations and also supports `SlidePrimary` (critical deployments or
commits) and `SlideNeutral` (high-contrast monochrome interlocks).

Dragging begins only from the visible thumb handle—including mid-return while
springing back—and tapping the empty track nudges the handle without confirming.
Only releasing the primary pointer button past threshold sets `*confirmed = true`
and runs `OnConfirm` once during the confirmation action phase after the
completed tree permits activation (if `OnConfirm` synchronously resets
`*confirmed = false`, the handle returns immediately to rest); secondary button releases are
ignored while primary capture stays active, retreating before release disarms
cleanly, and releasing below threshold springs back to rest.

Keyboard users step across the track with the logical forward arrow key
(`Right` in LTR, `Left` in RTL) in 25% increments or jump to the armed detent
with `End`, then press `Enter` or `Space` to commit; key auto-repeat is
blocked, and pressing `Enter`/`Space` before arming never confirms. `ArmedLabel`
customizes the pointer-drag release prompt while keyboard arming uses
`KeyArmedLabel` (defaulting to a localized Enter/Space prompt so pointer copy
never overrides keyboard instructions). `Escape`, focus loss, pointer cancel,
hiding, disabling, `Busy`, or changing the bound `confirmed` pointer or stable
`TargetKey` string immediately cancels any active gesture.

The host owns execution, `Busy`, and reset: `Busy` docks the handle with a
paint-only orbital indicator and blocks re-entry without claiming success or
auto-resetting. Reset `*confirmed = false` to rearm after failure, undo, or
completion. Both instance and system `ReduceMotion` suppress decorative shimmer,
spring bounce, detent impulse, and orbital rotation while keeping full dragging
and keyboard confirmation active. In RTL layouts, the handle, rail direction,
and arrow keys mirror automatically. The gallery exposes `Button-19`
(`button-slide-confirm`).

## Copy actions and expanding labels

`CopyButton` supplies an actual clipboard action, rather than treating a click
as successful. Keep a stable key with the original content owner and window:

```go
c.Key("copy-reply")
button.CopyButton(c, "Copy reply", replyText, button.CopyButtonOptions{
    Style: button.Style{Size: button.Small, Variant: button.Quiet, IconOnly: true},
})
```

Omit `IconOnly` for a visible label. `ExpandLabel: true` instead reveals the label
inside the button on hover or keyboard focus, suppressing the duplicate tooltip
while expanded (keeping it only when collapsed, disabled, or truncated beyond
the 200-DIP cap). Use the returned element only
for layout or focus configuration: copying is handled internally, so do not
attach `OnClick` or query `Clicked` for another copy.
CopyButton claims Enter itself, including inside a native list or tree, so an
ancestor's row-submission shortcut cannot swallow the copy action.

The native `Context.WriteClipboardThen` receipt determines feedback. Only a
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
immediately. Feedback expires with a finite native wake-up; there is no
background timer or goroutine. A consumer which replaces the original content
owner must replace its key too.

For other compact actions, attach the host action to `ExpandingIconButton`:

```go
c.Key("branch-reply")
button.ExpandingIconButton(c, "Branch from here", icons.GitFork(), button.Style{
    Size: button.Small, Variant: button.Quiet,
}).OnClick(branchFromOriginalReply)
```

It remains one native button, with its full accessible name and tooltip while
collapsed. Hover or focus reveals the label over 180 ms; leaving and blurring
collapses it. The leading glyph stays in its fixed size-dependent slot; trailing
text expands inside a clipping region, capped at 200 DIPs with ellipsis. Start
anchoring follows layout direction. Reduced motion changes width immediately.
Disabled/busy actions do not expand or activate. Touch, Enter and Space activate
on the first press without a separate reveal step. Each adjacent action remains
its own Tab stop; the row is not a roving toolbar. Native metadata does not
establish Web screen-reader support in the pinned SDK.

The gallery exposes `Button-13` (icon copy), `Button-14` (text copy), and
`Button-15` (expanding copy plus an independent branch intent). The branch action
is demonstrative; it does not create a session. These examples use the adopted
28-DIP Small face and 14-DIP icons. All public forms also accept the existing
36/44-DIP size options, shared face, press and focus treatment.

## Timed undo and reservoir fill

`UndoButton` belongs to the atomic `ui/button` family alongside `HoldButton`
(pause before confirming) and `CopyButton` (receipt feedback). It opens a short
undo window **after one activation**, rather than requiring a continuous hold.
The rising level represents elapsed time in that window, not application work
progress. It uses native `ButtonBase`, the shared face and native Painter; it
adds no notification, meter, scheduling service or rendering dependency.

`Button-16` is the square icon form; `Button-17` adds visible text with the largest
phase label reserved; `ReversibleAction-01` composes the same button into an archive row.
Default size is 36 DIP, with the existing 28/44 DIP options. Waiting changes the
icon to `Undo2`, actual success to `Check`, and failure to `TriangleAlert`, without
moving the glyph slot. The full face fills from bottom to top with a smooth feathered
meniscus, clipped to the native corner radius. A waiting icon action keeps a soft
full-size face after hover ends so the reservoir remains legible. Reduced motion removes the
feathered meniscus and press movement while retaining the essential timed level.

The host retains `UndoButtonState` with the original object/window and sets a
stable `c.Key` before construction. Do not copy it while active or reuse it for
another object. Nil state or `OnCommit` disables the button. `Style.IconOnly`
selects the square form; `Icon` defaults to `icons.Timer()`. Supply the actual
action icon, such as `icons.Archive()`. `UndoLabel`, `BusyLabel`, `SuccessLabel`
and `FailureLabel` override localized defaults. Icon-only buttons keep the same
phase-specific accessible name and tooltip as text buttons. Phase changes are
announced once, not on every fill frame.

- Click, touch, pen, Enter or Space starts the default **2.5-second** window.
  Set `Duration: 2 * time.Second` for the shorter form. Nonpositive durations
  use the default. Another activation cancels immediately; focused Escape also
  cancels. Hover and blur leave the clock running, and no global undo shortcut
  takes over an editor's undo command.
- Hiding, leaving the viewport, window hiding, disabling, becoming busy or
  changing Duration cancels waiting. Native unmount resets presentation and
  invalidates old tickets. Returning never submits a previously canceled window.
  Call `Close()` to detach the state explicitly when retiring the action.
- At the deadline, `OnCommit(ticket)` runs once and the button becomes busy.
  Its full reservoir now means the window has closed. Only a matching
  `Complete(ticket, nil)` produces success; an error produces retryable failure.
  Duplicate, stale, reset and detached receipts return false. There is no
  implicit success timeout, cancellation of host work, or automatic rollback.
- After a successful receipt, the check remains for **600ms** by default
  (`FeedbackDuration` overrides it). `Settled()` then stays true until `Reset`.
  A standalone host may reset a reusable action. A list host may now animate
  and remove its original row. Failure never settles or removes content.

`OnCommit` runs once during the deadline action phase after the completed tree
permits activation, like `HoldButton.OnConfirm`; enqueue host
jobs or collection changes rather than mutating a collection being rendered.
For asynchronous work, retain only the original model, ticket and window, then
publish the receipt through `Window.Update`. Apply the authoritative application
result separately: `Complete` governs button feedback only. Do not capture an
Element or Context in a worker. Do not attach an additional `OnClick` or query
`Clicked` on the return value; it is for current-build layout/focus only.

This complete consumer simulates a receipt, as the gallery does. Replace its
receipt scheduling with the application's actual result path:

```go
package example

import (
    "time"

    "github.com/egoist/mygo/ui"
    "github.com/mira-lake/mila-ui/ui/button"
    "github.com/mira-lake/mila-ui/ui/icons"
)

// ArchiveExample owns one original item's demonstration state.
type ArchiveExample struct {
    Undo button.UndoButtonState
    ticket uint64
    receiptAt time.Time
}

// View renders a labelled action with a simulated successful receipt.
func (a *ArchiveExample) View(c *ui.Context) {
    if a.ticket != 0 {
        if c.Now().Before(a.receiptAt) {
            c.After(a.receiptAt.Sub(c.Now()))
        } else {
            a.Undo.Complete(a.ticket, nil)
            a.ticket = 0
        }
    }
    c.Key("archive-original-item")
    button.UndoButton(c, &a.Undo, "Archive", button.UndoButtonOptions{
        Icon: icons.Archive(),
        Duration: 2500 * time.Millisecond,
        UndoLabel: "Undo archive", SuccessLabel: "Archived",
        OnCommit: func(ticket uint64) {
            a.ticket, a.receiptAt = ticket, c.Now().Add(400*time.Millisecond)
            c.After(400 * time.Millisecond)
        },
    })
}
```

The row example reads `Settled()` after building the child and drives a finite
200ms native height/opacity transition. It keeps the original title and row in
place through waiting, execution and successful feedback. This exit belongs to
the list host; the atomic button never deletes or hides a parent's content.
The gallery's 2-second, reduced-motion, disabled and failed-receipt settings
operate only their own example and update its copyable source.

Fill animation schedules repaint only, plus one view wake-up at the deadline;
receipt feedback has one finite wake-up. Unmounted instances have no background
job, and hidden pending instances cancel.

## Send and stop

`button.SendButton` is the composer form that keeps one target while the request
moves from ready to submitting to streaming. It is documented separately because
its empty and focus behavior differs from ordinary disabled actions:

```go
c.Key("send")
button.SendButton(c, button.SendButtonOptions{
    Status: status, // button.SendIdle, SendSubmitting or SendStreaming
    Empty:  strings.TrimSpace(draft) == "",
    OnSend: send,
    OnStop: stop,
})
```

See [Send and stop button](send-button.md) for the complete state machine,
shape/size options, accessibility contract and reduced-motion behavior. The
catalogue form is `SendButton-01` under **AI Conversation → Send Button**.

See [Timed undo and reservoir fill](#timed-undo-and-reservoir-fill) (`ReversibleAction-01`) for a reversible archive row alongside `Button-16` and `Button-17`. `Button-04` is 切换按钮 (Toggle Button); `Button-07` is 拆分按钮 (Split Button).

[Implementation](../../ui/button)
