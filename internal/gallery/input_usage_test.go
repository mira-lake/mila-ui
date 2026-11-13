package gallery

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
)

var uiPkgCandidates = []string{
	"badge", "breadcrumb", "button", "calendar", "card", "chart", "checkbox",
	"checklist", "codeblock", "codeeditor", "descriptions", "diffviewer",
	"filetree", "gauge", "heatmap", "icons", "input", "link", "markdown",
	"menu", "menubar", "meter", "motion", "notification", "picker", "radiocard",
	"segmented", "sidebar", "slider", "split", "status", "stepper", "surface",
	"table", "tabs", "tag", "terrain", "textarea", "theme", "toggle", "treetable", "working",
}

func injectSnippetImports(source string) string {
	var imports []string
	for _, pkg := range uiPkgCandidates {
		re := regexp.MustCompile("\\b" + pkg + "\\.[A-Z]")
		if re.MatchString(source) {
			imp := "\"github.com/mira-lake/mila-ui/ui/" + pkg + "\""
			if !strings.Contains(source, imp) {
				imports = append(imports, "\t"+imp)
			}
		}
	}
	if regexp.MustCompile("\\bbrands\\.[A-Z]").MatchString(source) && !strings.Contains(source, "\"github.com/mira-lake/mila-ui/ui/icons/brands\"") {
		imports = append(imports, "\t\"github.com/mira-lake/mila-ui/ui/icons/brands\"")
	}
	sort.Strings(imports)
	if len(imports) == 0 {
		return source
	}
	return strings.Replace(source, "\"github.com/egoist/mygo/ui\"", "\"github.com/egoist/mygo/ui\"\n"+strings.Join(imports, "\n"), 1)
}

func testCopiedUsage(t *testing.T, source, testName string) {
	t.Helper()
	source = injectSnippetImports(source)
	dir := t.TempDir()
	file := filepath.Join(dir, "usage_test.go")
	if err := os.WriteFile(file, []byte(source), 0600); err != nil {
		t.Fatal(err)
	}
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(root, "tests", "input", "copied_usage_overlay_test.go")
	overlay, err := json.Marshal(map[string]any{"Replace": map[string]string{target: file}})
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "overlay.json")
	if err := os.WriteFile(path, overlay, 0600); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("go", "test", "-overlay="+path, "./tests/input", "-run", "^"+testName+"$", "-count=1")
	cmd.Dir = root
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("copyable usage: %v\n%s\n--- SOURCE ---\n%s", err, output, source)
	}
}

func TestPasswordUsageRetainsDynamicVisibility(t *testing.T) {
	source := `package input_test
import (
	"testing"
	"github.com/egoist/mygo/ui"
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

func TestCopiedTabsNavigationAndStepperUsage(t *testing.T) {
	tabDemo := newTabsDemo(0)
	groupedDemo := newSidebarForm(0)
	basicDemo := newSidebarForm(8)
	sessionDemo := newSidebarForm(6)
	agentDemo := newSidebarForm(7)
	stepDemo := newStepperDemo(0)
	source := `package input_test
import (
	"strings"
	"testing"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/icons/brands"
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
			Nodes []sidebar.SidebarNode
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
	t.Run("basic-collapsible-menu", func(t *testing.T) {
		var model struct { Nodes []sidebar.SidebarNode }
		selectedID := "buttons"
		navigateOriginalDestination := func(id string) { selectedID = id }
		tt := ui.NewTester(func(c *ui.Context) {
` + sidebarFormCode(8, &basicDemo, "en") + `
		}, 360, 380)
		for cycle := 0; cycle < 8; cycle++ {
			if err := tt.Click(model.Nodes[1].Label); err != nil { t.Fatal(err) }
			tt.Frame()
			if model.Nodes[1].Expanded || tt.HasText(model.Nodes[1].Children[0].Label) || selectedID != "buttons" {
				t.Fatal("copied basic menu reset disclosure or selection")
			}
			if err := tt.Click(model.Nodes[1].Label); err != nil { t.Fatal(err) }
			if !model.Nodes[1].Expanded || !tt.HasText(model.Nodes[1].Children[0].Label) {
				t.Fatal("copied basic menu failed to reopen")
			}
		}
	})
	t.Run("session-sidebar", func(t *testing.T) {
		model := struct {
			Projects    []sidebar.SessionProject
			Menus       map[string]*menu.ActionMenuState
			Labels      map[string]string
			Scope       sidebar.SessionScope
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
		if err := tt.RightClick("studio-app-ui设计"); err != nil {
			t.Fatal(err)
		}
		if err := tt.Click("重命名"); err != nil {
			t.Fatalf("copied session sidebar menu closed or reset across frames: %v", err)
		}
		if lastAction != "rename:session-ui" {
			t.Fatalf("unexpected object action %q", lastAction)
		}
		if err := tt.Click("studio-app · 6"); err != nil {
			t.Fatal(err)
		}
		if model.Projects[0].Expanded {
			t.Fatal("copied session sidebar reset project disclosure on rebuild")
		}
		_ = brands.OpenAI
	})
	t.Run("agent-session-tree", func(t *testing.T) {
		model := struct {
			Projects []sidebar.SessionProject
			Menus map[string]*menu.ActionMenuState
			Labels map[string]string
			Scope sidebar.SessionScope
			SearchOpen bool
			SearchQuery string
		}{}
		selectedID, lastAction := "agent-layout", ""
		navigateOriginalDestination := func(id string) { selectedID = id }
		requestOriginalObject := func(id, action string) { lastAction = action + ":" + id }
		tt := ui.NewTester(func(c *ui.Context) {
` + sidebarFormCode(7, &agentDemo, "en") + `
		}, 420, 760)
		if !tt.HasText("Hierarchy layout and connectors") || model.Labels["agent-layout"] != "Hierarchy layout and connectors" {
			t.Fatal("copied agent tree lost nested titles or menu labels")
		}
		if err := tt.RightClick("Hierarchy layout and connectors · Running"); err != nil { t.Fatal(err) }
		if err := tt.Click("Rename"); err != nil { t.Fatal(err) }
		if lastAction != "rename:agent-layout" || selectedID != "agent-layout" {
			t.Fatal("copied nested action lost original identity or selection")
		}
	})
	t.Run("stepper", func(t *testing.T) {
		var model stepper.StepperState
		tt := ui.NewTester(func(c *ui.Context) {
` + stepperCode(0, &stepDemo, "zh-Hans") + `
		}, 720, 240)
		if !model.Update("verify", status.StatusDone, "校验通过") || !model.SetCurrent("pay") {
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
