# Send and stop button

`button.SendButton` is the fixed-footprint action at the end of an agent
composer. It shows an arrow when the draft is ready, a progress indicator while
the request is being accepted, and a stop mark while output is streaming. Every
state uses the same target and glyph box, so the composer does not move when the
action changes.

Use it for the standard send action that becomes stop while a request is
running. See [Buttons and actions](button.md) for ordinary actions and
[Input with Action](input.md#actions-and-loading) for a text field with a
static action. The host owns the draft, request status, execution,
cancellation and results.

## Complete example

Create the model once with `NewComposer(start, stop)` and call
`RenderComposer(m)` in the window view. The host supplies a nonblocking
`start` that takes the draft and a `stop` that requests cancellation.
The text input writes to `Draft`. Both the status text and the button
follow the same signals.

```go
package example

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
)

type Composer struct {
	Draft  *ui.Signal[string]
	Status *ui.Signal[button.SendStatus]
	Send   func()
	Stop   func()
}

func NewComposer(start func(string), stop func()) *Composer {
	m := &Composer{
		Draft:  ui.NewSignal(""),
		Status: ui.NewSignal(button.SendIdle),
		Stop:   stop,
	}
	if start != nil {
		m.Send = func() {
			draft := m.Draft.Peek()
			if m.Status.Peek() != button.SendIdle || strings.TrimSpace(draft) == "" {
				return
			}
			m.Status.Set(button.SendSubmitting)
			start(draft)
		}
	}
	return m
}

func (m *Composer) Finish() {
	// Call after the request ends or cancellation is confirmed.
	m.Status.Set(button.SendIdle)
}

func RenderComposer(m *Composer) {
	empty := func() bool { return strings.TrimSpace(m.Draft.Get()) == "" }
	ui.Column().Style(s.Gap(8)).Children(func() {
		ui.TextInput(m.Draft).Label("Message").Style(s.Width(s.Fill))
		ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
			ui.Text(func() string {
				switch m.Status.Get() {
				case button.SendSubmitting:
					return "Sending message"
				case button.SendStreaming:
					return "Receiving reply"
				}
				if empty() {
					return "Type a message"
				}
				return "Message is ready"
			}).Style(s.Grow(1))
			button.SendButton(button.SendButtonOptions{
				StatusFunc: m.Status.Get,
				EmptyFunc:  empty,
				OnSend:     m.Send,
				OnStop:     m.Stop,
			}).Key("send")
		})
	})
}
```

## States and ownership

| Status | Glyph | Activation |
| --- | --- | --- |
| `button.SendIdle` | Up arrow | `OnSend`, unless the draft is empty |
| `button.SendSubmitting` | Progress | None while the host accepts the request |
| `button.SendStreaming` | Stop square | `OnStop` |

The host owns the draft, `Status` and `Empty`. The example sets
`SendSubmitting` before calling `start` to prevent duplicate sends.
When output arrives, call `m.Status.Set(button.SendStreaming)`. Call
`m.Finish()` on failure, completion or confirmed cancellation. For background
work, capture `c := ui.Current()` on the UI thread before starting the
worker. Use `c.Post` to apply results on that thread and discard results
from requests that are no longer current.

`Empty` affects only `SendIdle`. An empty draft still allows Stop while
streaming. A nil `OnSend` or `OnStop` leaves the corresponding action
inactive and preserves focus. Use `Disabled` to remove the button from
the Tab order.

## Shapes and sizes

Here `draft` and `status` are the signals from the example above, and
`send` and `stop` are the two action callbacks.

```go
button.SendButton(button.SendButtonOptions{
	StatusFunc: status.Get,
	EmptyFunc:  func() bool { return strings.TrimSpace(draft.Get()) == "" },
	Size:       button.Large,
	Shape:      button.SendRound, // or button.SendSquare
	OnSend:     send,
	OnStop:     stop,
})
```

The default is `Medium` (36 DIP) with `SendRound`. Other heights are
`Mini` (20), `Compact` (24), `Small` (28) and `Large` (44 DIP).
`SendSquare` uses the theme's control corner radius. The glyph box scales
with the chosen size and the target keeps that size across state changes.

## Accessibility and keys

- The accessible name changes with the state, for example Send, Sending and
  Stop. Set `SendButtonLabels` to localize these names. Blank fields use
  the library catalog and can be overridden by `mila.sendButton*` messages.
- Empty Idle and Submitting buttons stay focusable. Assistive technology
  reports them as unavailable, and Submitting also exposes the busy state.
- `OnSend` and `OnStop` run on activation. A pointer press must retain the
  same available action through release. Holding Enter or Space activates
  the focused button only on the initial key press.
- The host handles composer-level Enter and Escape shortcuts. `KeyShortcuts`
  only advertises them to assistive technology. Each call adds a shortcut
  for the lifetime of the element.

The following example assumes an enabled button with fixed `Status` and
`Empty` values and matching host shortcuts. For a button that switches
actions in place, advertise only shortcuts that remain valid throughout
its lifetime.

```go
send := button.SendButton(options).Key("send")
switch options.Status {
case button.SendStreaming:
	if options.OnStop != nil {
		send.KeyShortcuts(0, ui.KeyEscape)
	}
case button.SendIdle:
	if !options.Empty && options.OnSend != nil {
		send.KeyShortcuts(0, ui.KeyEnter)
	}
}
```

## Motion

Each glyph is a separate layer inside one fixed box. State changes crossfade
over 150 ms. The arrow lifts 4 DIP and shrinks to 0.9, the square grows
from 0.5, and both blur by up to 2 DIP. During submission, the button
paints a thin arc with a crisp head and two trailing glow layers at the
ambient motion cadence. The orbit needs no layout work, goroutines or
bitmaps. It stops requesting frames when its layer fades out, the button
is disabled directly or through an ancestor, it is fully clipped, or the
window is hidden or inactive.

`ReduceMotion` and the system preference keep the fade, remove blur,
lift and scaling, and show a static loader in place of the orbit. Press
feedback follows the shared button behavior and respects reduced motion.

## API

`button.SendButton(options)` returns a `ui.Element` that remains valid
while mounted. Keep one button mounted across status changes to preserve
focus and the crossfade. An optional `.Key("send")` names it for automation.

In `button.SendButtonOptions`, each non-nil `Func` field takes precedence
over its matching value. Read signals with `Get` in these functions to
update the mounted control.

| Field | Type | Contract |
| --- | --- | --- |
| `Status` | `button.SendStatus` | `SendIdle`, `SendSubmitting` or `SendStreaming` |
| `StatusFunc` | `func() button.SendStatus` | Current request phase |
| `Empty` | `bool` | Draft emptiness in Idle |
| `EmptyFunc` | `func() bool` | Current draft emptiness |
| `Disabled` | `bool` | Native unavailable state that removes focus |
| `DisabledFunc` | `func() bool` | Current disabled state |
| `ReduceMotion` | `bool` | Keeps the fade and removes transforms, blur and the orbit |
| `ReduceMotionFunc` | `func() bool` | Local motion preference combined with system settings |
| `Size` | `button.Size` | `Mini`, `Compact`, `Small`, `Medium` or `Large` |
| `Shape` | `button.SendShape` | `SendRound` or `SendSquare` |
| `Labels` | `button.SendButtonLabels` | Optional Send, Stop, Submitting and Empty text |
| `LabelsFunc` | `func() button.SendButtonLabels` | Current labels and empty hint |
| `OnSend` | `func()` | Runs when the user activates Send |
| `OnStop` | `func()` | Runs when the user activates Stop |

[Implementation](../../ui/button)
