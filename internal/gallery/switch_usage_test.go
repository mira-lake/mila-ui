package gallery

import (
	"fmt"
	"strings"
	"testing"
)

func TestSwitchUsageRetainsDynamicValidation(t *testing.T) {
	for _, initial := range []bool{false, true} {
		d := switchDemo{}
		d.Values[0] = initial
		source := `package mila_test
import (
 "testing"
 "github.com/egoist/mygo/ui"
 mila "github.com/mira-lake/mila-ui"
)
func TestCopiedSwitchValidation(t *testing.T) {
 model := struct { Values [5]bool }{}
 INITIAL
 tt := ui.NewTester(func(c *ui.Context) {
  ` + switchCode(9, &d, "zh-Hans") + `
 }, 400, 200)
 for i:=0; i<3; i++ {
  a,ok := tt.AccessByRole(ui.RoleSwitch, "TITLE")
  if !ok || a.Invalid == model.Values[0] { t.Fatalf("value=%v invalid=%v",model.Values[0],a.Invalid) }
  tt.ClickAt(a.Bounds.X+10,a.Bounds.Y+20)
 }
}
`
		source = strings.ReplaceAll(source, "TITLE", galleryText("zh-Hans", "switchRequired"))
		source = strings.ReplaceAll(source, "INITIAL", fmt.Sprintf("model.Values[0] = %t", initial))
		testCopiedUsage(t, source, "TestCopiedSwitchValidation")
	}
}
