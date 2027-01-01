package gallery

import (
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

var uiPkgCandidates = []string{
	"badge", "breadcrumb", "button", "calendar", "card", "chart", "checkbox",
	"checklist", "codeblock", "codeeditor", "codeinput", "colorpicker", "descriptions", "diffviewer",
	"filetree", "floatinput", "gauge", "heatmap", "holdbutton", "hovercard", "icons", "imageviewer", "input", "link", "markdown",
	"menu", "menubar", "motion", "notification", "numberinput", "picker", "pixelbutton", "prop", "radiocard", "recorder",
	"segmented", "skeleton", "slideconfirm", "slider", "speechbubble", "split", "status", "stepper", "surface",
	"table", "tabs", "tag", "terrain", "textarea", "theme", "toggle", "treetable", "undobutton",
}

var xPkgCandidates = []string{
	"changespanel", "composer", "filepanel", "machineview", "meter", "quotapool", "sendbutton", "session",
	"sessioncanvas", "shell", "sidebar", "taskcard", "taskmonitor", "threadpanel", "working",
}

func injectSnippetImports(source string) string {
	file, err := parser.ParseFile(token.NewFileSet(), "usage_test.go", source, 0)
	if err != nil {
		return source // Let the compiler report the original syntax error.
	}
	// Consider free selectors only. A local variable named card, for example,
	// can have an exported field without referring to the card package.
	needed := make(map[string]bool)
	ast.Inspect(file, func(node ast.Node) bool {
		if sel, ok := node.(*ast.SelectorExpr); ok && sel.Sel.IsExported() {
			if id, ok := sel.X.(*ast.Ident); ok && id.Obj == nil {
				needed[id.Name] = true
			}
		}
		return true
	})
	var imports []string
	add := func(name, path string) {
		imp := fmt.Sprintf("%q", path)
		if needed[name] && !strings.Contains(source, imp) {
			imports = append(imports, "\t"+imp)
		}
	}
	for _, pkg := range uiPkgCandidates {
		add(pkg, "github.com/mira-lake/mila-ui/ui/"+pkg)
	}
	for _, pkg := range xPkgCandidates {
		add(pkg, "github.com/mira-lake/mila-ui/x/"+pkg)
	}
	add("brands", "github.com/mira-lake/mila-ui/ui/icons/brands")
	add("style", "github.com/egoist/mygo/style")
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
	model := struct {
		Value, Secondary, Tertiary *ui.Signal[string]
		Reveal, Visible            *ui.Signal[bool]
	}{
		Value:     ui.NewSignal(""),
		Secondary: ui.NewSignal(""),
		Tertiary:  ui.NewSignal("demo-only"),
		Reveal:    ui.NewSignal(false),
		Visible:   ui.NewSignal(false),
	}
	tt := ui.NewTester(func() {
		ui.Column().Style(style.Width(300)).Children(func() {
` + compiledExample("Input-08") + `
		})
	}, 390, 260)
	defer tt.Close()
	if err := tt.Click("Password with separate toggle"); err != nil {
		t.Fatal(err)
	}
	tt.Type("local-example")
	for _, step := range []struct{ button string; masked bool }{{"Show", false}, {"Hide", true}} {
		if err := tt.Click(step.button); err != nil { t.Fatal(err) }
		field, ok := tt.AccessNamed("Password with separate toggle")
		if !ok || field.Password != step.masked || model.Secondary.Get() != "local-example" {
			t.Fatalf("copied usage: masked=%v wanted=%v value=%q", field.Password, step.masked, model.Secondary.Get())
		}
	}
}
`
	testCopiedUsage(t, source, "TestCopiedPasswordVisibility")
}

func TestCopiedTabsNavigationAndStepperUsage(t *testing.T) {
	source := `package input_test
import (
	"errors"
	"strings"
	"slices"
	"strconv"
	"time"
	"testing"
	"github.com/egoist/mygo/ui"
	sidebarexamples "github.com/mira-lake/mila-ui/examples/sidebar"
	"github.com/mira-lake/mila-ui/ui/icons"
)
func TestCopiedMilestoneSnippets(t *testing.T) {
	t.Run("tabs", func(t *testing.T) {
		type page struct {
			ID, Label, Description string
			Draft *ui.Signal[string]
		}
		model := struct {
			Pages      *ui.Signal[[]page]
			SelectedID *ui.Signal[string]
		}{
			Pages: ui.NewSignalFunc([]page{
				{ID: "overview", Label: "概览", Description: "第一页", Draft: ui.NewSignal("")},
				{ID: "plan", Label: "计划", Description: "第二页", Draft: ui.NewSignal("")},
			}, nil),
			SelectedID: ui.NewSignal("overview"),
		}
		tt := ui.NewTester(func() {
` + compiledExample("Tabs-01") + `
		}, 480, 320)
		defer tt.Close()
		if err := tt.Click("Page notes"); err != nil {
			t.Fatal(err)
		}
		tt.Type("kept draft")
		if model.Pages.Get()[0].Draft.Get() != "kept draft" {
			t.Fatalf("copied tabs snippet discarded value-slice draft: %q", model.Pages.Get()[0].Draft.Get())
		}
	})
	t.Run("grouped-sidebar", func(t *testing.T) {
		var model struct {
			Nodes []sidebar.SidebarNode
		}
		selectedID := ui.NewSignal("buttons")
		navigateOriginalDestination := selectedID.Set
		tt := ui.NewTester(func() {
` + compiledExample("Sidebar-01") + `
		}, 360, 420)
		defer tt.Close()
		if err := tt.Click("Icon and text button"); err != nil {
			t.Fatal(err)
		}
		if selectedID.Get() != "fields" {
			t.Fatalf("copied grouped sidebar did not update selectedID: %q", selectedID.Get())
		}
	})
	t.Run("basic-collapsible-menu", func(t *testing.T) {
		var model struct { Nodes []sidebar.SidebarNode }
		selectedID := ui.NewSignal("buttons")
		navigateOriginalDestination := selectedID.Set
		tt := ui.NewTester(func() {
` + compiledExample("Sidebar-07") + `
		}, 360, 380)
		defer tt.Close()
		for cycle := 0; cycle < 8; cycle++ {
			if err := tt.Click(model.Nodes[1].Label); err != nil { t.Fatal(err) }
			tt.Frame()
			if model.Nodes[1].Expanded || tt.HasText(model.Nodes[1].Children[0].Label) || selectedID.Get() != "buttons" {
				t.Fatal("copied basic menu reset disclosure or selection")
			}
			if err := tt.Click(model.Nodes[1].Label); err != nil { t.Fatal(err) }
			if !model.Nodes[1].Expanded || !tt.HasText(model.Nodes[1].Children[0].Label) {
				t.Fatal("copied basic menu failed to reopen")
			}
		}
	})
	t.Run("arrowless-collapsible-menu", func(t *testing.T) {
		var model struct { Nodes []sidebar.SidebarNode }
		selectedID := ui.NewSignal("buttons")
		navigateOriginalDestination := selectedID.Set
		tt := ui.NewTester(func() {
` + compiledExample("Sidebar-08") + `
		}, 360, 380)
		defer tt.Close()
		for cycle := 0; cycle < 8; cycle++ {
			if err := tt.Click(model.Nodes[1].Label); err != nil { t.Fatal(err) }
			tt.Frame()
			if model.Nodes[1].Expanded || tt.HasText(model.Nodes[1].Children[0].Label) || selectedID.Get() != "buttons" {
				t.Fatal("copied basic menu reset disclosure or selection")
			}
			if err := tt.Click(model.Nodes[1].Label); err != nil { t.Fatal(err) }
			if !model.Nodes[1].Expanded || !tt.HasText(model.Nodes[1].Children[0].Label) {
				t.Fatal("copied basic menu failed to reopen")
			}
		}
	})
	t.Run("project-session-list", func(t *testing.T) {
		var model sidebarexamples.ProjectNavModel
		defer model.Close()
		selectedID, lastAction := ui.NewSignal("conversation-spacing"), ""
		homeCalls := 0
		requestHome := func() { homeCalls++ }
		navigateOriginalDestination := func(id string) { selectedID.Set(id) }
		requestOriginalObject := func(id, action string) { lastAction = action + ":" + id }
        var archiveResult error
        deferArchiveReceipt := false
        var archiveReceipt func(error)
        requestArchive := func(id string, ticket uint64, complete func(error)) {
            lastAction = "archive:" + id
            if ticket == 0 { t.Fatal("copied archive lost its ticket") }
            if deferArchiveReceipt { archiveReceipt = complete; return }
            complete(archiveResult)
        }
        readReady := true
        confirmOriginalRead := func(id string) {
            if !readReady { return }
            observation, ok := model.Observations[id]
            if !ok { return }
            observation.Unread = false
            if observation.Tone == session.Unread { observation.Tone = session.Idle }
            model.Observations[id] = observation
        }
		tt := ui.NewTester(func() {
			model.WatchArchives()
` + compiledExample("Sidebar-10") + `
		}, 390, 720)
		defer tt.Close()
        if err := tt.Click("Show more · 2"); err != nil { t.Fatal(err) }
        if !model.ShowAll["project-studio"] || selectedID.Peek() != "conversation-spacing" || lastAction != "" { t.Fatal("copied more action changed navigation") }
        tt.Advance(250*time.Millisecond)
        if err := tt.Click("Scrolling and performance review"); err != nil { t.Fatal(err) }
        if err := tt.Click("Show less"); err != nil { t.Fatal(err) }
        tt.Advance(250*time.Millisecond)
        if _, ok := tt.Find("Scrolling and performance review"); !ok { t.Fatal("copied collapse hid the current conversation") }
        if model.ShowAll["project-studio"] || selectedID.Peek() != "conversation-performance" { t.Fatal("copied collapse lost its caller state") }
        if err := tt.Click("Sidebar spacing and hierarchy"); err != nil { t.Fatal(err) }
        if spacingRow, ok := tt.AccessNamed("Sidebar spacing and hierarchy · " + session.StatusText(session.Running)); !ok || model.Observations["conversation-spacing"].Unread || model.Nodes[0].Children[0].IconColor != (style.Color{}) || strings.Contains(spacingRow.Name, "Unread") { t.Fatalf("copied opening did not clear unread: ok=%v unread=%v color=%+v", ok, model.Observations["conversation-spacing"].Unread, model.Nodes[0].Children[0].IconColor) }
        if r, ok := tt.Find("studio-app"); ok { tt.MoveTo(ui.Point{X:r.X+r.W/2,Y:r.Y+r.H/2}) } else { t.Fatal("project missing") }
		if err := tt.Click("New conversation · studio-app"); err != nil { t.Fatal(err) }
		if lastAction != "new:project-studio" || !model.Nodes[0].Expanded || selectedID.Peek() != "conversation-spacing" {
			t.Fatal("copied new action folded or selected its project")
		}
        if r, ok := tt.Find("Design notes and decisions"); ok { tt.MoveTo(ui.Point{X:r.X+r.W/2,Y:r.Y+r.H/2}) } else { t.Fatal("conversation missing") }
		if err := tt.Click("Archive · Design notes and decisions"); err != nil { t.Fatal(err) }
        if lastAction != "new:project-studio" || model.Archives["conversation-notes"].Phase() != undobutton.Pending { t.Fatal("copied archive skipped its undo window") }
        tt.MoveTo(ui.Point{X:388,Y:718})
        tt.Advance(time.Second)
        if err := tt.Click("Undo archive · Design notes and decisions"); err != nil { t.Fatal(err) }
        tt.Advance(2*time.Second)
        if lastAction != "new:project-studio" { t.Fatal("copied canceled archive committed") }
        if r, ok := tt.Find("Design notes and decisions"); ok { tt.MoveTo(ui.Point{X:r.X+r.W/2,Y:r.Y+r.H/2}) } else { t.Fatal("conversation missing after undo") }
        if err := tt.Click("Archive · Design notes and decisions"); err != nil { t.Fatal(err) }
        tt.Advance(2500*time.Millisecond)
        if lastAction != "archive:conversation-notes" || selectedID.Peek() != "conversation-spacing" || !model.Observations["conversation-notes"].Unread { t.Fatal("copied archive lost original ID or selection/unread") }
        tt.Advance(600*time.Millisecond)
        tt.Advance(250*time.Millisecond)
        tt.Advance(time.Millisecond)
        if tt.HasText("Design notes and decisions") { t.Fatal("copied successful archive did not remove its own row") }
		// The row hosts its context menu on a separate hit target over the title.
		review, ok := tt.Find("Review component interactions")
		if !ok || review.W <= 0 || review.H <= 0 { t.Fatal("review row is not visible") }
		tt.RightClickAt(review.Center())
		if !model.RowMenus["conversation-review"].IsContextOpen() || selectedID.Peek() != "conversation-spacing" {
			t.Fatal("right-click did not open the original row's menu with selection intact")
		}
		if err := tt.Click("Rename"); err != nil { t.Fatal(err) }
		if lastAction != "rename:conversation-review" || selectedID.Peek() != "conversation-spacing" {
			t.Fatal("copied context menu changed selection or lost its original object")
		}
		for cycle := 0; cycle < 6; cycle++ {
			if err := tt.Click("studio-app"); err != nil { t.Fatal(err) }
			tt.Frame()
			if model.Nodes[0].Expanded || tt.HasText("Sidebar spacing and hierarchy") { t.Fatal("selected child forced the copied project open") }
			if err := tt.Click("studio-app"); err != nil { t.Fatal(err) }
		}
        tt.Advance(250*time.Millisecond)
        observation := model.Observations["conversation-review"]
        observation.Unread = true
        model.Observations["conversation-review"] = observation
        readReady = false
        tt.Frame()
        if err:=tt.Click("Review component interactions");err!=nil {t.Fatal(err)}
        if !model.Observations["conversation-review"].Unread {t.Fatal("an unaccepted read cleared unread")}
        readReady = true
        if err:=tt.Click("Review component interactions");err!=nil {t.Fatal(err)}
        if o:=model.Observations["conversation-review"];o.Unread || o.Tone!=session.Waiting {t.Fatal("reopening the current row did not accept the read independently of selection")}
        archiveResult = errors.New("archive unavailable")
        if r,ok:=tt.Find("Review component interactions");ok {tt.MoveTo(ui.Point{X:r.X+r.W/2,Y:r.Y+r.H/2})} else {t.Fatal("review missing")}
        action,ok:=tt.Find("Archive · Review component interactions")
        if !ok {t.Fatal("current archive missing")}
        tt.ClickAt(ui.Point{X:action.X+action.W/2,Y:action.Y+action.H/2})
        tt.Advance(2500*time.Millisecond)
        if selectedID.Peek()!="conversation-review" || homeCalls!=0 || model.Archives["conversation-review"].Phase()!=undobutton.Failed {t.Fatal("failed archive navigated home")}
        archiveResult = nil
        tt.ClickAt(ui.Point{X:action.X+action.W/2,Y:action.Y+action.H/2})
        if selectedID.Peek()!="conversation-review" || homeCalls!=0 {t.Fatal("undo window navigated home")}
        tt.Advance(2500*time.Millisecond)
        if selectedID.Peek()!="" || homeCalls!=1 {t.Fatal("accepted current archive did not return home exactly once")}
        tt.Advance(time.Second)
        selectedID.Set("conversation-spacing")
        deferArchiveReceipt = true
        tt.Frame()
        if r,ok:=tt.Find("Sidebar spacing and hierarchy");ok {tt.MoveTo(ui.Point{X:r.X+10,Y:r.Y+r.H/2})} else {t.Fatal("spacing missing")}
        if err:=tt.Click("Archive · Sidebar spacing and hierarchy");err!=nil {t.Fatal(err)}
        tt.Advance(2500*time.Millisecond)
        if archiveReceipt==nil {t.Fatal("archive receipt was not retained")}
        selectedID.Set("conversation-performance")
        archiveReceipt(nil)
        tt.Frame()
        if selectedID.Peek()!="conversation-performance" || homeCalls!=1 {t.Fatal("late archive receipt stole the new destination")}

	})
	t.Run("stepper", func(t *testing.T) {
		var model stepper.State
		if err := model.Replace([]stepper.StepItem{
			{ID: "verify", Title: "Verification", State: status.Running},
			{ID: "pay", Title: "Pay", State: status.Pending},
		}, "verify"); err != nil { t.Fatal(err) }
		tt := ui.NewTester(func() {
` + compiledExample("Stepper-01") + `
		}, 720, 240)
		defer tt.Close()
		if !model.Update("verify", status.Done, "Verified") || !model.SetCurrent("pay") {
			t.Fatal("stepper update failed")
		}
		tt.Frame()
		if model.Current() != "pay" || !tt.HasText("Verified") {
			t.Fatalf("copied stepper snippet reset host state on rebuild: current=%q", model.Current())
		}
		_ = strings.TrimSpace
		_ = icons.Plus
	})
}
`
	testCopiedUsage(t, source, "TestCopiedMilestoneSnippets")
}

func TestCopiedSegmentedSamplesUsePublicPackages(t *testing.T) {
	var views strings.Builder
	for i := range segmentedCodes {
		fmt.Fprintf(&views, "ui.Column().Key(%d).Children(func() {\n%s\n})\n", i, compiledExample(segmentedCodes[i]))
	}
	source := `package input_test
import (
    "testing"
    "github.com/egoist/mygo/ui"
)
func TestCopiedSegmentedSamples(t *testing.T) {
    model := struct {
        Selected *ui.Signal[string]
        MenuKind *ui.Signal[string]
        MenuOpen *ui.Signal[bool]
    }{Selected: ui.NewSignal("week"), MenuKind: ui.NewSignal("agent"), MenuOpen:ui.NewSignal(false)}
    tt := ui.NewTester(func() {
        ui.Column().Style(style.Width(500)).Children(func() {
` + views.String() + `
        })
    }, 600, 1000)
		defer tt.Close()
    tt.Frame()
}
`
	testCopiedUsage(t, source, "TestCopiedSegmentedSamples")
}
