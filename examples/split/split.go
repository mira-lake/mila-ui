// Package splitexamples contains canonical, compilable Mila UI resizable split layout examples.
package splitexamples

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/split"
)

// Model holds host-owned split pane dimensions and mode signals.
type Model struct {
	FirstWidth   *ui.Signal[float32]
	SecondWidth  *ui.Signal[float32]
	FirstHeight  *ui.Signal[float32]
	FirstPercent *ui.Signal[float32]
	SideWidth    *ui.Signal[float32]
	Mode         *ui.Signal[split.SplitMode]
}

// NewModel initializes host-owned split dimension signals with default sizes.
func NewModel() *Model {
	return &Model{
		FirstWidth:   ui.NewSignal(float32(180)),
		SecondWidth:  ui.NewSignal(float32(180)),
		FirstHeight:  ui.NewSignal(float32(130)),
		FirstPercent: ui.NewSignal(float32(40)),
		SideWidth:    ui.NewSignal(float32(180)),
		Mode:         ui.NewSignal(split.Both),
	}
}

// Resizable01 demonstrates a horizontal two-pane split with double-click reset.
//
//mila:example Split-01
func Resizable01(model *Model, paneA, paneB func()) {
	// Keep each dimension as a *ui.Signal[float32] on the window model.
	ui.Split(model.FirstWidth, paneA, paneB).Handle(9).Reset(180).Style(style.Width(style.Fill), style.Height(style.Fill))
}

// Resizable02 demonstrates a vertical two-pane split with double-click reset.
//
//mila:example Split-02
func Resizable02(model *Model, paneA, paneB func()) {
	// Keep each dimension as a *ui.Signal[float32] on the window model.
	ui.SplitVertical(model.FirstHeight, paneA, paneB).Handle(9).Reset(130).Style(style.Width(style.Fill), style.Height(style.Fill))
}

// Resizable03 demonstrates a proportional percentage-based horizontal split.
//
//mila:example Split-03
func Resizable03(model *Model, paneA, paneB func()) {
	// Keep each dimension as a *ui.Signal[float32] on the window model.
	// Initialize FirstPercent to 40 (0–100).
	ui.SplitPercent(model.FirstPercent, paneA, paneB).Handle(9).Reset(40).Style(style.Width(style.Fill), style.Height(style.Fill))
}

// Resizable04 demonstrates a three-column split layout with minimum pane constraints.
//
//mila:example Split-04
func Resizable04(model *Model, paneA, paneB, paneC func()) {
	// Keep each dimension as a *ui.Signal[float32] on the window model.
	ui.Split(model.FirstWidth, paneA, func() {
		ui.Split(model.SecondWidth, paneB, paneC).Handle(9).Reset(180).Style(style.Width(style.Fill), style.Height(style.Fill))
	}).Limits(ui.SplitLimits{SecondMin: 2*40 + 1}).Handle(9).Reset(180).Style(style.Width(style.Fill), style.Height(style.Fill))
}

// Resizable05 demonstrates a horizontal split paired with a nested vertical split.
//
//mila:example Split-05
func Resizable05(model *Model, paneA, paneB, paneC func()) {
	// Keep each dimension as a *ui.Signal[float32] on the window model.
	ui.Split(model.FirstWidth, paneA, func() {
		ui.SplitVertical(model.FirstHeight, paneB, paneC).Handle(9).Reset(130).Style(style.Width(style.Fill), style.Height(style.Fill))
	}).Handle(9).Reset(180).Style(style.Width(style.Fill), style.Height(style.Fill))
}

// Resizable06 demonstrates split.Layout with host-controlled visibility modes and width restoration.
//
//mila:example Split-06
func Resizable06(model *Model, paneA, paneB func()) {
	// Keep SideWidth (ui.NewSignal(float32(180))) and Mode (ui.NewSignal(split.Both)) on the window model.
	// Leave Width zero to fill the parent container.
	split.Layout(split.Options{
		SideWidth: model.SideWidth,
		Reset:     180,
		Mode:      model.Mode.Get,
	}, paneA, paneB).Style(style.Height(style.Fill))
}
