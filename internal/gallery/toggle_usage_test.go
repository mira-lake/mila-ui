package gallery

import (
	"fmt"
	"strings"
	"testing"
)

func TestSwitchUsageRetainsDynamicValidation(t *testing.T) {
	for _, initial := range []bool{false, true} {
		d := newSwitchDemo(9, "validation")
		d.Values[0].Set(initial)
		source := `package input_test
import (
	"testing"
	"github.com/egoist/mygo/ui"
)
func TestCopiedSwitchValidation(t *testing.T) {
	model := struct { Values [5]*ui.Signal[bool] }{}
	INITIAL
	tt := ui.NewTester(func() {
		` + switchCode(9, &d, "zh-Hans") + `
	}, 400, 200)
	defer tt.Close()
	for i := 0; i < 3; i++ {
		a, ok := tt.AccessByRole(ui.RoleSwitch, "TITLE")
		if !ok || a.Invalid == model.Values[0].Peek() {
			t.Fatalf("value=%v invalid=%v", model.Values[0].Peek(), a.Invalid)
		}
		before := model.Values[0].Peek()
		tt.ClickAt(ui.Point{X: a.Bounds.X+10, Y: a.Bounds.Y+20})
		if model.Values[0].Peek() == before {
			t.Fatal("validation switch did not accept the edit")
		}
	}
}
`
		source = strings.ReplaceAll(source, "TITLE", galleryText("zh-Hans", "switchRequired"))
		source = strings.ReplaceAll(source, "INITIAL", fmt.Sprintf("model.Values[0] = ui.NewSignal(%t)", initial))
		testCopiedUsage(t, source, "TestCopiedSwitchValidation")
	}
}
