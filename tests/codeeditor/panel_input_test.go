package codeeditor_test

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/ui/codeeditor"
)

func TestFindPanelWhitespace(t *testing.T) {
	source := strings.Repeat("match this line\n", 16)
	state := editor.State{Buffer: editor.NewBuffer(source)}
	tt := ui.NewTester(func(c *ui.Context) {
		codeeditor.CodeEditor(c, &state, codeeditor.Options{Title: "Source", Controls: true, Height: 420})
	}, 700, 640)
	tt.SetLocale("en")
	if err := tt.Click("Find and replace"); err != nil {
		t.Fatal(err)
	}
	bounds := func(role ui.Role, name string) ui.Rect {
		t.Helper()
		a, ok := tt.AccessByRole(role, name)
		if !ok {
			t.Fatalf("missing %q", name)
		}
		return a.Bounds
	}
	panel := bounds(ui.RoleToolbar, "Find")
	query := bounds(ui.RoleTextField, "Find text")
	replace := bounds(ui.RoleTextField, "Replacement text")
	action := bounds(ui.RoleButton, "Replace all")
	for _, point := range []struct {
		name string
		x, y float32
	}{
		{"padding", panel.X + 3, query.Y + query.H/2},
		{"row gap", query.X + query.W/2, query.Y + query.H + 2},
		{"action row", replace.X + replace.W - 8, action.Y + action.H/2},
	} {
		tt.ClickAt(panel.X+panel.W+20, point.y)
		tt.Key(0, ui.KeyHome)
		before := state.Selection()
		tt.ClickAt(point.x, point.y)
		tt.Key(0, ui.KeyEnd)
		tt.Type("marker")
		if state.Focused() || state.Selection() != before || state.Buffer.String() != source {
			t.Fatalf("%s sent input to the document: focused=%t selection=%v text=%q", point.name, state.Focused(), state.Selection(), state.Buffer.String())
		}
	}
	tt.Key(0, ui.KeyTab)
	tt.Type("match")
	if n, _ := state.FindMatches(); n != 16 {
		t.Fatalf("query after Tab found %d matches", n)
	}
	tt.ClickAt(panel.X+panel.W+20, replace.Y+replace.H/2)
	tt.Type("outside")
	if !strings.Contains(state.Buffer.String(), "outside") {
		t.Fatal("click beside the open panel did not allow editing")
	}
}

func TestGoToLinePanelWhitespace(t *testing.T) {
	const source = "first line\nsecond line\n"
	state := editor.State{Buffer: editor.NewBuffer(source)}
	tt := ui.NewTester(func(c *ui.Context) {
		codeeditor.CodeEditor(c, &state, codeeditor.Options{Title: "Source"})
	}, 700, 480)
	tt.SetLocale("en")
	focusNativeCode(t, tt, "Source")
	tt.Key(ui.Ctrl, ui.KeyG)
	panel, ok := tt.AccessByRole(ui.RoleDialog, "Go to line")
	if !ok {
		t.Fatal("missing go-to-line panel")
	}
	tt.ClickAt(panel.Bounds.X+panel.Bounds.W+12, panel.Bounds.Y+panel.Bounds.H/2)
	tt.Key(ui.Ctrl, ui.KeyEnd)
	tt.Type("outside")
	if got := state.Buffer.String(); got != source+"outside" {
		t.Fatalf("editing beside the open panel produced %q", got)
	}
	tt.Key(0, ui.KeyHome)
	before := state.Selection()
	tt.ClickAt(panel.Bounds.X+3, panel.Bounds.Y+panel.Bounds.H/2)
	tt.Key(0, ui.KeyEnd)
	tt.Type("marker")
	if state.Focused() || state.Selection() != before || state.Buffer.String() != source+"outside" {
		t.Fatal("go-to-line padding sent input to the document")
	}
	tt.Key(0, ui.KeyEscape)
	if _, open := tt.AccessByRole(ui.RoleDialog, "Go to line"); open || !state.Focused() {
		t.Fatal("Escape from the panel did not close it and return focus to the document")
	}
}
