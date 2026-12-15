// Package compareexamples contains canonical, compilable Mila UI compare usage examples.
package compareexamples

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/compare"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// SliderModel holds host-owned state for Compare01.
type SliderModel struct {
	Position *ui.Signal[float64]
}

// SplitModel holds host-owned state for Compare02.
type SplitModel struct {
	Split *ui.Signal[float64]
}

// WipeModel holds host-owned state for Compare03.
type WipeModel struct {
	Pane *ui.Signal[compare.Pane]
}

// Compare01 demonstrates a surface-drag scene comparison slider with labeled panes.
//
//mila:example Compare-01
func Compare01(model *SliderModel, wireframeView, renderedView func()) {
	// model.Position is a *ui.Signal[float64].
	tokens := theme.TokensOf()
	compare.Compare(model.Position, compare.Options{
		Label:       prop.Str("Scene comparison"),
		BeforeLabel: prop.Str("Wireframe"),
		AfterLabel:  prop.Str("Rendered"),
	}, func() {
		wireframeView()
	}, func() {
		renderedView()
	}).Style(style.Height(300), style.Radius(func() float32 { return tokens.Get().Radius.Panel }))
}

// Compare02 demonstrates handle-only comparison over two interactive panes.
//
//mila:example Compare-02
func Compare02(model *SplitModel, structuredView, consoleView func()) {
	// model.Split is a *ui.Signal[float64].
	tokens := theme.TokensOf()
	compare.Compare(model.Split, compare.Options{
		Label:       prop.Str("Workspace comparison"),
		Interaction: compare.HandleOnly,
	}, func() {
		structuredView()
	}, func() {
		consoleView()
	}).Style(style.Height(300), style.Radius(func() float32 { return tokens.Get().Radius.Panel }))
}

// Compare03 demonstrates a curtain-wipe transition controlled by a host pane signal.
//
//mila:example Compare-03
func Compare03(model *WipeModel, structuredView, consoleView func()) {
	// Retain model.Pane (a signal initialized to compare.Before) and toggle it from any button or shortcut.
	tokens := theme.TokensOf()
	compare.Wipe(model.Pane.Get, compare.WipeOptions{}, func() {
		structuredView()
	}, func() {
		consoleView()
	}).Style(style.Height(300), style.Radius(func() float32 { return tokens.Get().Radius.Panel }))
}
