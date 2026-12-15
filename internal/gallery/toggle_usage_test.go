package gallery

import (
	"fmt"
	"strings"
	"testing"
)

func TestSwitchUsageRetainsDynamicValidation(t *testing.T) {
	for _, initial := range []bool{false, true} {
		source := `package input_test
import (
	"testing"
	"github.com/egoist/mygo/ui"
)
func TestCopiedSwitchValidation(t *testing.T) {
	model := struct { AcceptedTerms *ui.Signal[bool] }{}
	INITIAL
	tt := ui.NewTester(func() {
		` + compiledExample("SettingSwitch-03") + `
	}, 400, 200)
	defer tt.Close()
	for i := 0; i < 3; i++ {
		a, ok := tt.AccessByRole(ui.RoleSwitch, "Accept the terms of use")
		if !ok || a.Invalid == model.AcceptedTerms.Peek() {
			t.Fatalf("value=%v invalid=%v", model.AcceptedTerms.Peek(), a.Invalid)
		}
		before := model.AcceptedTerms.Peek()
		tt.ClickAt(ui.Point{X: a.Bounds.X+10, Y: a.Bounds.Y+20})
		if model.AcceptedTerms.Peek() == before {
			t.Fatal("validation switch did not accept the edit")
		}
	}
}
`
		source = strings.ReplaceAll(source, "INITIAL", fmt.Sprintf("model.AcceptedTerms = ui.NewSignal(%t)", initial))
		testCopiedUsage(t, source, "TestCopiedSwitchValidation")
	}
}
