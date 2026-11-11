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

func TestCopiedTabsNavigationAndStepperUsage(t *testing.T) {
	tabDemo := newTabsDemo(0)
	groupedDemo := newSidebarForm(0)
	sessionDemo := newSidebarForm(6)
	stepDemo := newStepperDemo(0)
	source := `package mila_test
import (
	"strings"
	"testing"
	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
	"github.com/mira-lake/mila-ui/icons"
	"github.com/mira-lake/mila-ui/icons/brands"
)
func TestCopiedMilestoneSnippets(t *testing.T) {
	t.Run("tabs", func(t *testing.T) {
		type page struct { ID, Label, Description, Draft string }
		model := struct {
			Pages      []page
			SelectedID string
		}{
			Pages:      []page{{ID: "overview", Label: "概览", Description: "第一页"}, {ID: "plan", Label: "计划", Description: "第二页"}},
			SelectedID: "overview",
		}
		tt := ui.NewTester(func(c *ui.Context) {
` + tabsCode(0, &tabDemo, "zh-Hans") + `
		}, 480, 320)
		if err := tt.Click("本页备注"); err != nil {
			t.Fatal(err)
		}
		tt.Type("kept draft")
		if model.Pages[0].Draft != "kept draft" {
			t.Fatalf("copied tabs snippet discarded value-slice draft: %q", model.Pages[0].Draft)
		}
	})
	t.Run("grouped-sidebar", func(t *testing.T) {
		var model struct {
			Nodes []mila.SidebarNode
		}
		selectedID := "buttons"
		navigateOriginalDestination := func(id string) { selectedID = id }
		tt := ui.NewTester(func(c *ui.Context) {
` + sidebarFormCode(0, &groupedDemo, "zh-Hans") + `
		}, 360, 420)
		if err := tt.Click("图文按钮"); err != nil {
			t.Fatal(err)
		}
		if selectedID != "fields" {
			t.Fatalf("copied grouped sidebar did not update selectedID: %q", selectedID)
		}
	})
	t.Run("session-sidebar", func(t *testing.T) {
		model := struct {
			Projects    []mila.SessionProject
			Menus       map[string]*mila.ObjectMenuState
			Labels      map[string]string
			Scope       mila.SessionScope
			SearchOpen  bool
			SearchQuery string
		}{}
		selectedID := "session-ui"
		lastAction := ""
		navigateOriginalDestination := func(id string) { selectedID = id }
		requestOriginalObject := func(id, action string) { lastAction = action + ":" + id }
		tt := ui.NewTester(func(c *ui.Context) {
` + sidebarFormCode(6, &sessionDemo, "zh-Hans") + `
		}, 420, 940)
		if err := tt.RightClick("workspace-ui设计"); err != nil {
			t.Fatal(err)
		}
		if err := tt.Click("重命名"); err != nil {
			t.Fatalf("copied session sidebar menu closed or reset across frames: %v", err)
		}
		if lastAction != "rename:session-ui" {
			t.Fatalf("unexpected object action %q", lastAction)
		}
		if err := tt.Click("workspace · 6"); err != nil {
			t.Fatal(err)
		}
		if model.Projects[0].Expanded {
			t.Fatal("copied session sidebar reset project disclosure on rebuild")
		}
		_ = brands.OpenAI
	})
	t.Run("stepper", func(t *testing.T) {
		var model mila.StepperState
		tt := ui.NewTester(func(c *ui.Context) {
` + stepperCode(0, &stepDemo, "zh-Hans") + `
		}, 720, 240)
		if !model.Update("verify", mila.StatusDone, "校验通过") || !model.SetCurrent("pay") {
			t.Fatal("stepper update failed")
		}
		tt.Frame()
		if model.CurrentID != "pay" || !tt.HasText("校验通过") {
			t.Fatalf("copied stepper snippet reset host state on rebuild: current=%q", model.CurrentID)
		}
		_ = strings.TrimSpace
		_ = icons.Plus
	})
}
`
	testCopiedUsage(t, source, "TestCopiedMilestoneSnippets")
}
