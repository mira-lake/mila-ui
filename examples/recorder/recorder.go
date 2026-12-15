// Package recorderexamples contains canonical, compilable Mila UI audio recorder usage examples.
package recorderexamples

import (
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/recorder"
	"github.com/mira-lake/mila-ui/x/sendbutton"
)

// Model holds host-owned recording phase, elapsed time, and audio level samples.
type Model struct {
	Phase   *ui.Signal[recorder.Phase]
	Elapsed *ui.Signal[time.Duration]
	Samples *ui.Signal[[]float32]
}

// NewModel initializes host-owned recorder signals at Idle.
func NewModel() *Model {
	return &Model{
		Phase:   ui.NewSignal(recorder.Idle),
		Elapsed: ui.NewSignal(time.Duration(0)),
		Samples: ui.NewSignalFunc([]float32{.2, .8, .4}, nil),
	}
}

// Recorder01 demonstrates a standalone expanding audio recorder pill.
//
//mila:example Recorder-01
func Recorder01(model *Model, startCapture, finishCapture, cancelCapture func()) {
	// Retain model.Phase, model.Elapsed, and model.Samples per object/window.
	// Capture callbacks update those signals; finishCapture may enter recorder.Processing.
	recorder.Recorder(recorder.Options{
		Phase:      model.Phase.Get,
		Elapsed:    model.Elapsed.Get,
		Samples:    model.Samples.Get,
		Appearance: recorder.Outline,
		OnStart:    startCapture,
		OnConfirm:  finishCapture,
		OnCancel:   cancelCapture,
	})
}

// Recorder02 demonstrates a sliding toolbar recorder bounded to its recording area.
//
//mila:example Recorder-02
func Recorder02(model *Model, startCapture, finishCapture, cancelCapture func()) {
	// Keep utility controls and Send outside the recording area's bounds.
	toolbar := ui.Row().Style(
		style.Width(style.Fill), style.MinWidth(0), style.Height(48),
		style.Padding(4, 0), style.Gap(8), style.Align(style.Center), style.Radius(12),
		style.Background(style.Palette.Surface),
	)
	toolbarSize := toolbar.Size()
	toolbar.Children(func() {
		ui.Row().Style(style.Gap(4), style.Align(style.Center), style.Shrink(0)).Children(func() {
			button.IconButton("Add tool (example)", icons.Plus(), button.Style{
				Variant: button.Quiet,
			}).Style(style.Size(32), style.Radius(16))
			ui.Show(func() bool { return toolbarSize.Get().Width >= 400 }, func() {
				button.Button("Model ▾", button.Options{Style: button.Style{Variant: button.Quiet}})
			})
		})
		area := ui.Row().Style(
			style.Grow(1), style.MinWidth(120), style.Height(40),
			style.Justify(style.End), style.Align(style.Center),
		)
		areaSize := area.Size()
		area.Children(func() {
			// Retain model.Phase, model.Elapsed, and model.Samples per object/window.
			recorder.Recorder(recorder.Options{
				Phase:       model.Phase.Get,
				Elapsed:     model.Elapsed.Get,
				Samples:     model.Samples.Get,
				Expansion:   recorder.SlideAuto,
				SlideBounds: func() ui.Rect { areaSize.Get(); return area.Bounds() },
				Appearance:  recorder.Outline,
				OnStart:     startCapture,
				OnConfirm:   finishCapture,
				OnCancel:    cancelCapture,
			})
		})
		button.IconButton("Send button (example)", icons.ArrowUp(), button.Style{
			Variant: button.Neutral,
		}).Style(style.Size(40))
	})
}

// Recorder03 demonstrates a fixed-slot InPlace recorder paired beside a round Send button.
//
//mila:example Recorder-03
func Recorder03(model *Model, startCapture, finishCapture, cancelCapture, sendMessage func()) {
	// Keep model.Phase and model.Elapsed in the host model per object/window.
	// InPlace keeps a fixed square slot beside Send.
	ui.Row().Style(style.Gap(6), style.Align(style.Center)).Children(func() {
		recorder.Recorder(recorder.Options{
			Expansion:  recorder.InPlace,
			Size:       recorder.SizeSmall,
			Appearance: recorder.Quiet,
			Phase:      model.Phase.Get,
			Elapsed:    model.Elapsed.Get,
			OnStart:    startCapture,
			OnConfirm:  finishCapture,
			OnCancel:   cancelCapture,
		})
		sendbutton.Button(sendbutton.Options{
			Status: func() sendbutton.Status { return sendbutton.Idle },
			Size:   button.Small,
			Shape:  sendbutton.Round,
			OnSend: sendMessage,
		})
	})
}
