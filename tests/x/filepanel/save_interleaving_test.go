package filepanel_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/x/filepanel"
)

func TestResetDuringSaveConfirmation(t *testing.T) {
	var state filepanel.ViewState
	var receipt func(string, error)
	doc := ui.NewSignal(&filepanel.Document{Path: "a.md", Revision: "1", Content: "A"})
	reset := false
	tt := panelTester(t, func() {
		filepanel.View(&state, doc, filepanel.ViewOptions{OnSave: func(_ filepanel.SaveRequest, done func(string, error)) { receipt = done }})
		ui.Watch(state.Markdown.Dirty, func(dirty, was bool) {
			if was && !dirty && !reset {
				reset = true
				state.Reset()
			}
		})
	}, 760, 560)
	tt.Frame()
	clickEditorBody(t, tt, "a.md")
	tt.Type("B")
	tt.Frame()
	tt.Key(ui.Cmd, ui.KeyS)
	tt.Frame()
	if receipt == nil {
		t.Fatal("missing write")
	}
	receipt("2", nil)
	if !reset {
		t.Fatal("reset not observed")
	}
}
