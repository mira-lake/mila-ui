package taskcard

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestNoObservationLeavesTraceUninitialized(t *testing.T) {
	ui.TakeTurn(t)
	state := NewState()
	tt := ui.NewTester(func() {
		Card(state, Options{ToolName: prop.Str("Dispatch")})
	}, 440, 200)
	defer tt.Close()
	tt.Frame()
	if state.signal.seen {
		t.Fatal("a tool row without an observation registered a dispatch phase")
	}
}
