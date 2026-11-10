package gallery

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// Compile and exercise the actual copyable snippet, not a second hand-written
// implementation. This also inherits the caller's official/enhanced SDK flags.
func TestPasswordUsageRetainsDynamicVisibility(t *testing.T) {
	source := `package mila_test
import (
 "testing"
 "github.com/egoist/mygo/ui"
 mila "github.com/mira-lake/mila-ui"
)
func TestCopiedPasswordVisibility(t *testing.T) {
 value, visible, disabled := "local-example", false, false
 tt := ui.NewTester(func(c *ui.Context) {
  ui.Column(c).Width(300).Children(func() {
` + inputCode("password-outside", &inputExample{}) + `
  })
 }, 390, 200)
 for _, step := range []struct{ button string; masked bool }{{"显示", false}, {"隐藏", true}} {
  if err := tt.Click(step.button); err != nil { t.Fatal(err) }
  field, ok := tt.Access("外置切换密码")
  if !ok || field.Password != step.masked || value != "local-example" {
   t.Fatalf("copied usage: masked=%v wanted=%v value=%q", field.Password, step.masked, value)
  }
 }
}
`
	testCopiedUsage(t, source, "TestCopiedPasswordVisibility")
}

func testCopiedUsage(t *testing.T, source, testName string) {
	t.Helper()
	dir := t.TempDir()
	file := filepath.Join(dir, "usage_test.go")
	if err := os.WriteFile(file, []byte(source), 0600); err != nil {
		t.Fatal(err)
	}
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	overlay, err := json.Marshal(map[string]any{"Replace": map[string]string{filepath.Join(root, "copied_usage_test.go"): file}})
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "overlay.json")
	if err := os.WriteFile(path, overlay, 0600); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("go", "test", "-overlay="+path, ".", "-run", "^"+testName+"$", "-count=1")
	cmd.Dir = root
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("copyable usage: %v\n%s", err, output)
	}
}
