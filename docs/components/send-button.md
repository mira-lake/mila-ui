# Send and stop button

`sendbutton.Button` (in the experimental `github.com/mira-lake/mila-ui/x/sendbutton`
package) is the fixed-footprint action at the end of an agent
composer. It shows an arrow when the draft is ready, a progress indicator while
the request is being accepted, and a stop mark while output is streaming. Every
state uses the same target and glyph box, so the composer does not move when the
action changes. Packages under `x/*` are experimental, are not covered by the
stable `ui/*` v1 compatibility commitment, and may change as domain patterns evolve.

Use it for the standard send action that becomes stop while a request is
running. See [Buttons and actions](button.md) for ordinary actions and
[Input with Action](input.md#actions-and-loading) for a text field with a
static action. The host owns the draft, request status, execution,
cancellation and results.

If the destination can change during a press, set `CaptureTarget`. Return
a predicate that checks the original destination on release. A false
result cancels the click. Keep the same checks in the host action for
keyboard and programmatic requests.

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
	"github.com/mira-lake/mila-ui/x/sendbutton"
)

type Composer struct {
	Draft  *ui.Signal[string]
	Status *ui.Signal[sendbutton.Status]
	Send   func()
	Stop   func()
}

func NewComposer(start func(string), stop func()) *Composer {
	m := &Composer{
		Draft:  ui.NewSignal(""),
		Status: ui.NewSignal(sendbutton.Idle),
		Stop:   stop,
	}
	if start != nil {
		m.Send = func() {
			draft := m.Draft.Peek()
			if m.Status.Peek() != sendbutton.Idle || strings.TrimSpace(draft) == "" {
				return
			}
			m.Status.Set(sendbutton.Submitting)
			start(draft)
		}
	}
	return m
}

func (m *Composer) Finish() {
	// Call after the request ends or cancellation is confirmed.
	m.Status.Set(sendbutton.Idle)
}

func RenderComposer(m *Composer) {
	empty := func() bool { return strings.TrimSpace(m.Draft.Get()) == "" }
	ui.Column().Style(s.Gap(8)).Children(func() {
		ui.TextInput(m.Draft).Label("Message").Style(s.Width(s.Fill))
		ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
			ui.Text(func() string {
				switch m.Status.Get() {
				case sendbutton.Submitting:
					return "Sending message"
				case sendbutton.Streaming:
					return "Receiving reply"
				}
				if empty() {
					return "Type a message"
				}
				return "Message is ready"
			}).Style(s.Grow(1))
			sendbutton.Button(sendbutton.Options{
				Status: m.Status.Get,
				Empty:  empty,
				OnSend: m.Send,
				OnStop: m.Stop,
			}).Key("send")
		})
	})
}
```

## States and ownership

| Status | Glyph | Activation |
| --- | --- | --- |
| `sendbutton.Idle` | Up arrow | `OnSend`, unless the draft is empty |
| `sendbutton.Submitting` | Progress | None while the host accepts the request |
| `sendbutton.Streaming` | Stop square | `OnStop` |

The host owns the draft, `Status` and `Empty`. The example sets
`sendbutton.Submitting` before calling `start` to prevent duplicate sends.
When output arrives, call `m.Status.Set(sendbutton.Streaming)`. Call
`m.Finish()` on failure, completion or confirmed cancellation. For background
work, capture `c := ui.Current()` on the UI thread before starting the
worker. Use `c.Post` to apply results on that thread and discard results
from requests that are no longer current.

`Empty` affects only `sendbutton.Idle`. An empty draft still allows Stop while
streaming. A nil `OnSend` or `OnStop` leaves the corresponding action
inactive and preserves focus. Chain `.Disabled(...)` on the returned element to
remove the button from the Tab order.

## Shapes and sizes

Here `draft` and `status` are the signals from the example above, and
`send` and `stop` are the two action callbacks.

```go
sendbutton.Button(sendbutton.Options{
	Status: status.Get,
	Empty:  func() bool { return strings.TrimSpace(draft.Get()) == "" },
	Size:   button.Large,
	Shape:  sendbutton.Square, // or sendbutton.Round
	OnSend: send,
	OnStop: stop,
})
```

The default is `Medium` (36 DIP) with `sendbutton.Round`. Other heights are
`Mini` (20), `Compact` (24), `Small` (28) and `Large` (44 DIP).
`sendbutton.Square` uses the theme's control corner radius. The glyph box scales
with the chosen size and the target keeps that size across state changes.

## Accessibility and keys

- The accessible name changes with the state, for example Send, Sending and
  Stop. Set `sendbutton.Labels` to localize these names. Blank names use
  the library catalog and can be overridden by `mila.sendButton*` messages.
- Set `Labels.SendTooltip` to supply a separate Idle tooltip, for example
  to include a shortcut. Nil or empty follows the button name. Stop and
  progress keep their own names and tooltips.
- Empty Idle and Submitting buttons stay focusable. Assistive technology
  reports them as unavailable, and Submitting also exposes the busy state.
- `OnSend` and `OnStop` run on activation. A pointer press must retain the
  same available action through release. Only the first successful click
  in a native multi-click series activates the button. A canceled or inactive
  press leaves the next click available. Holding Enter or Space activates once.
  A fresh click or key press can immediately send a retained draft.
- The host handles composer-level Enter and Escape shortcuts. `KeyShortcuts`
  only advertises them to assistive technology. Each call adds a shortcut
  for the lifetime of the element.

The following example assumes an enabled button with fixed `Status` and
`Empty` values and matching host shortcuts. For a button that switches
actions in place, advertise only shortcuts that remain valid throughout
its lifetime.

```go
send := sendbutton.Button(options).Key("send")
if options.Status != nil {
	switch options.Status() {
	case sendbutton.Streaming:
		if options.OnStop != nil {
			send.KeyShortcuts(0, ui.KeyEscape)
		}
	case sendbutton.Idle:
		if (options.Empty == nil || !options.Empty()) && options.OnSend != nil {
			send.KeyShortcuts(0, ui.KeyEnter)
		}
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

Reduced motion (`theme.WithReducedMotion`, `motion.Adopt`, or the system
preference) keeps the fade, removes blur, lift and scaling, and shows a static
loader in place of the orbit. Press feedback follows the shared button behavior
and respects reduced motion.

## API

`sendbutton.Button(options)` returns a `ui.Element` that remains valid
while mounted. Keep one button mounted across status changes to preserve
focus and the crossfade. Chain `.Key("send")` for automation and
`.Disabled(...)` to disable the control natively.

Read signals with `Get` in `Status` and `Empty` to update the mounted control.

| Field | Type | Contract |
| --- | --- | --- |
| `Status` | `func() sendbutton.Status` | Current request phase (`sendbutton.Idle`, `sendbutton.Submitting`, or `sendbutton.Streaming`) |
| `Empty` | `prop.Bool` | Current draft emptiness in Idle |
| `Size` | `theme.ControlSize` | `button.Mini`, `button.Compact`, `button.Small`, `button.Medium` or `button.Large` |
| `Shape` | `sendbutton.Shape` | `sendbutton.Round` or `sendbutton.Square` |
| `Labels` | `sendbutton.Labels` | Optional Send, Stop, Submitting and Empty text |
| `OnSend` | `func()` | Runs when the user activates Send |
| `OnStop` | `func()` | Runs when the user activates Stop |

[Implementation](../../x/sendbutton)
