// Package sendbuttonexamples contains canonical, compilable Mila UI send button usage examples.
package sendbuttonexamples

import (
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/sendbutton"
)

// Model holds host-owned state for send button examples.
type Model struct {
	Draft        *ui.Signal[string]
	Status       *ui.Signal[sendbutton.Status]
	ReduceMotion *ui.Signal[bool]
}

// SendButton01 demonstrates interactive send/stop lifecycle transitions plus shape and size options.
//
//mila:example SendButton-01
func SendButton01(model *Model, startRequest, cancelRequest, send, stop func()) {
	// Interactive send and stop button; retain model signals on the owning host.
	theme.WithReducedMotion(model.ReduceMotion, func() {
		sendbutton.Button(sendbutton.Options{
			Status: model.Status.Get,
			Empty:  func() bool { return strings.TrimSpace(model.Draft.Get()) == "" },
			Size:   button.Medium,
			Shape:  sendbutton.Round,
			OnSend: func() {
				model.Status.Set(sendbutton.Submitting)
				startRequest() // the host owns the request
			},
			OnStop: func() {
				cancelRequest()
				model.Status.Set(sendbutton.Idle) // after the real cancellation receipt
			},
		}).Key("send-interactive")
	})

	// Shape and size options
	sendbutton.Button(sendbutton.Options{
		Status: func() sendbutton.Status { return sendbutton.Idle },
		Empty:  func() bool { return strings.TrimSpace(model.Draft.Get()) == "" },
		Size:   button.Large,     // Small, Medium or Large
		Shape:  sendbutton.Round, // or sendbutton.Square
		OnSend: send,
		OnStop: stop,
	}).Key("send-large-round")
}
