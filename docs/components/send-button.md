# Send and stop button

`button.SendButton` is the fixed-footprint action at the end of an agent
composer. It shows an arrow when the draft is ready, a progress indicator while
the request is being accepted, and a stop mark while output is streaming. Every
state uses the same target and glyph box, so the composer does not move when the
action changes.

Use it for the standard send action that becomes stop while a request is
running. For ordinary actions use [Buttons and actions](button.md); for a text
field with a static action use
[Input with Action](input.md#actions-and-loading). The host owns draft text, request
status, provider execution, cancellation and result receipts.

## Complete example

```go
package example

import (
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
)

type Composer struct {
	Draft  string
	Status button.SendStatus
}

func (m *Composer) Send() {
	if strings.TrimSpace(m.Draft) == "" {
		return
	}
	m.Status = button.SendSubmitting
	// Start the request in the host, then publish its real stream or failure.
}

func (m *Composer) Stop() {
	// Ask the host to cancel; it adopts the real receipt.
}

func (m *Composer) Finish() {
	// Call after the request ends or cancellation is confirmed.
	m.Status = button.SendIdle
}

func RenderComposer(c *ui.Context, m *Composer) {
	ui.Column(c).Gap(8).Children(func() {
		ui.TextInput(c, &m.Draft).Label("Message").FillWidth()
		ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
			ui.Text(c, "Message is ready").Grow(1)
			c.Key("send")
			button.SendButton(c, button.SendButtonOptions{
				Status: m.Status,
				Empty:  strings.TrimSpace(m.Draft) == "",
				OnSend: m.Send,
				OnStop: m.Stop,
			})
		})
	})
}
```

## States and ownership

| Status | Glyph | Activation |
| --- | --- | --- |
| `button.SendIdle` | Up arrow | `OnSend`, unless the draft is empty |
| `button.SendSubmitting` | Progress | None; the request is being accepted |
| `button.SendStreaming` | Stop square | `OnStop` |

`Status`, `Empty` and the draft are caller-owned. Set `SendSubmitting` when a
send is accepted, `SendStreaming` only after the host observes output, and
`SendIdle` after the request ends or cancellation is confirmed. A nil `OnSend`
or `OnStop` leaves that state inactive without dropping focus; use `Disabled`
for a control that is genuinely unavailable and should leave the Tab order.

`Empty` affects only `SendIdle`. While streaming, the same control remains an
active Stop even when the draft is empty. This is why an empty send action uses
assistive unavailable semantics rather than native disabling: stopping a
request often leaves an empty composer, and focus must not fall onto the page.

## Shapes and sizes

```go
button.SendButton(c, button.SendButtonOptions{
	Status: button.SendIdle,
	Empty:  strings.TrimSpace(draft) == "",
	Size:   button.Large,  // Small 28, Medium 36, Large 44 DIP
	Shape:  button.SendRound, // or button.SendSquare
	OnSend: send,
	OnStop: stop,
})
```

`Medium` and `SendRound` are the defaults. `SendSquare` uses the theme's control
corner radius. The inner glyph box stays proportional to the selected height, so
all three sizes keep the same visual rhythm and state transitions never change
the target size.

## Accessibility and keys

- The accessible name changes with the state, for example Send, Sending and
  Stop. Localize it with `SendButtonLabels`; blank fields use the library
  catalog and can be overridden by `mila.sendButton*` messages.
- An empty Idle button and a Submitting button stay focusable but are exposed
  as unavailable; activation is ignored. Submitting also exposes the busy state.
- `OnSend` and `OnStop` run during construction. Schedule host work instead of
  blocking the UI, and update the status from the real receipt or cancellation.
- `SendButton` does not install composer-level Enter or Escape bindings. When
  the host wires those keys, advertise them on the returned element:

```go
c.Key("send")
send := button.SendButton(c, options)
switch options.Status {
case button.SendStreaming:
	send.KeyShortcuts(0, ui.KeyEscape)
case button.SendIdle:
	if !options.Empty {
		send.KeyShortcuts(0, ui.KeyEnter)
	}
}
```

## Motion

Each glyph is a separate layer inside one fixed box. State changes crossfade
over 150 ms: the arrow lifts 4 DIP and shrinks to 0.9, the square grows from 0.5,
and both blur out or in over 2 DIP. While Submitting, normal motion paints a thin
arc with a crisp head and two trailing glow layers at the display frame rate.
The arc is paint-only: it creates no timers, goroutines, bitmaps or view rebuilds,
and stops scheduling frames when the button leaves Submitting, is disabled (either
directly or through an ancestor), is clipped outside the visible region, or the
window is hidden or inactive. `ReduceMotion` and the system preference keep the
crossfade but remove the blur, lift and glyph scaling, and show the static loader
glyph instead of the orbit. Press feedback follows the shared button behavior and
also respects reduced motion.

## API

`SendButtonOptions`:

| Field | Type | Contract |
| --- | --- | --- |
| `Status` | `button.SendStatus` | `SendIdle`, `SendSubmitting` or `SendStreaming` |
| `Empty` | `bool` | Host-owned draft emptiness; affects Idle only |
| `Disabled` | `bool` | Native unavailable state; removes focus |
| `ReduceMotion` | `bool` | Removes transform/blur motion and the submitting orbit; keeps the fade |
| `Size` | `button.Size` | `Small`, `Medium` or `Large` |
| `Shape` | `button.SendShape` | `SendRound` or `SendSquare` |
| `Labels` | `button.SendButtonLabels` | Optional Send, Stop, Submitting and Empty text |
| `OnSend` | `func()` | Called on an active Idle activation |
| `OnStop` | `func()` | Called on an active Streaming activation |

The returned element is build-scoped. Retain host state and `ui.Handle`, never
the returned element itself. Set `c.Key` before construction so the crossfade
keeps one identity across status changes.

[Implementation](../../ui/button)
