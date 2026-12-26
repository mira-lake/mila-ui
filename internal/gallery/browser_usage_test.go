package gallery

import (
	"bytes"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/settings"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/toggle"
	"github.com/mira-lake/mila-ui/x/toolcall"
)

type browserUsageToolCallRow struct {
	Open          *ui.Signal[bool]
	Input, Output codeblock.State
}

type browserUsageToolCallData struct {
	ID, Name, Summary, Status, Command, Result, ResultLanguage string
}

func browserUsageFallbackFoundation() {
	theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
}

func browserUsageFallbackSettings(autoSave *ui.Signal[bool]) {
	settings.Section(settings.SectionOptions{Title: prop.Str("General")}, func(s *settings.Scope) {
		s.Row(settings.RowOptions{Title: prop.Str("Auto save")}, func() {
			toggle.Switch(autoSave, toggle.SwitchOptions{Label: prop.Str("Auto save")})
		})
	})
}

func browserUsageFallbackToolCall(row *browserUsageToolCallRow, call browserUsageToolCallData) {
	toolcall.ToolCall(row.Open, toolcall.Options{
		Name: prop.Str(call.Name), Summary: prop.Str(call.Summary), Status: prop.Str(call.Status),
		Detail: func() {
			codeblock.CodeBlock(&row.Input, call.Command, codeblock.Options{
				Title: prop.Str("Input"), Language: prop.Str("sh"), Controls: true, Copy: true, MaxHeight: 300,
			})
			codeblock.CodeBlock(&row.Output, call.Result, codeblock.Options{
				Title: prop.Str("Output"), Language: prop.Str(call.ResultLanguage), Controls: true, Copy: true, MaxHeight: 300,
			})
		},
	}).Key(call.ID)
}

func browserUsageFallbackSurface(open *ui.Signal[bool], draft *ui.Signal[string], scroll *ui.ScrollState) {
	surface.Surface(open, surface.Options{Label: prop.Str("Notes"), Drawer: true}, func() {
		surface.PanelHeader(surface.PanelHeaderOptions{Title: prop.Str("Notes"), OnClose: func() { open.Set(false) }})
	}, func() {
		input.Input(draft, input.Options{Label: prop.Str("Note")})
	}, nil, scroll)
}

func formatBlockStmts(t *testing.T, fset *token.FileSet, body *ast.BlockStmt) string {
	t.Helper()
	var buf bytes.Buffer
	if err := format.Node(&buf, fset, body); err != nil {
		t.Fatalf("format block: %v", err)
	}
	return buf.String()
}

func parseCompiledFuncBodies(t *testing.T, names map[string]string) map[string]string {
	t.Helper()
	const filename = "browser_usage_test.go"
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, filename, nil, 0)
	if err != nil {
		t.Fatalf("parse %s: %v", filename, err)
	}
	byFunc := make(map[string]*ast.BlockStmt)
	for _, decl := range file.Decls {
		if fn, ok := decl.(*ast.FuncDecl); ok && fn.Recv == nil && fn.Body != nil {
			byFunc[fn.Name.Name] = fn.Body
		}
	}
	out := make(map[string]string, len(names))
	for topic, fnName := range names {
		body, ok := byFunc[fnName]
		if !ok {
			t.Fatalf("missing helper function %s for topic %q", fnName, topic)
		}
		out[topic] = formatBlockStmts(t, fset, body)
	}
	return out
}

func normalizeSnippetBlock(t *testing.T, topic, snippet string) string {
	t.Helper()
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, topic+".go", "package example\nfunc example() {\n"+snippet+"\n}", 0)
	if err != nil {
		t.Fatalf("browserUsage()[%q] failed to parse as Go: %v\n%s", topic, err, snippet)
	}
	fn := file.Decls[0].(*ast.FuncDecl)
	return formatBlockStmts(t, fset, fn.Body)
}

func TestBrowserUsageSnippetsValid(t *testing.T) {
	usage := browserUsage()

	// file-tree resolves automatically from its compiled gallery example.
	if got, want := usage["file-tree"], compiledExample("FileTree-02"); got != want {
		t.Fatalf("browserUsage()[file-tree] did not match compiled FileTree-02:\ngot:\n%s\nwant:\n%s", got, want)
	}

	// Each fallback usage string must match its compiled helper body exactly once formatted.
	expectedBodies := parseCompiledFuncBodies(t, map[string]string{
		"foundation": "browserUsageFallbackFoundation",
		"settings":   "browserUsageFallbackSettings",
		"tool-call":  "browserUsageFallbackToolCall",
		"surface":    "browserUsageFallbackSurface",
	})
	for topic, want := range expectedBodies {
		snippet := strings.TrimSpace(usage[topic])
		if snippet == "" {
			t.Fatalf("browserUsage()[%q] is empty", topic)
		}
		if got := normalizeSnippetBlock(t, topic, snippet); got != want {
			t.Fatalf("browserUsage()[%q] diverged from compiled helper:\ngot:\n%s\nwant:\n%s", topic, got, want)
		}
	}

	// Verify every topic returned by browserUsage is non-empty and parses as valid Go statements.
	for topic, snippet := range usage {
		if strings.TrimSpace(snippet) == "" {
			t.Errorf("browserUsage()[%q] is blank", topic)
			continue
		}
		normalizeSnippetBlock(t, topic, snippet)
	}
}

func TestBrowserUsageFallbackSnippetsMount(t *testing.T) {
	autoSave := ui.NewSignal(true)
	open := ui.NewSignal(false)
	draft := ui.NewSignal("")
	scroll := ui.NewScrollState()
	row := browserUsageToolCallRow{Open: ui.NewSignal(true)}
	call := browserUsageToolCallData{
		ID: "c1", Name: "Test", Summary: "Run tests", Status: "Done",
		Command: "go test ./...", Result: "ok", ResultLanguage: "txt",
	}

	tt := newGalleryTester(t, func() {
		browserUsageFallbackFoundation()
		ui.Column().Children(func() {
			browserUsageFallbackSettings(autoSave)
			browserUsageFallbackToolCall(&row, call)
			browserUsageFallbackSurface(open, draft, scroll)
		})
	}, 640, 640)

	for _, text := range []string{"General", "Auto save", "Test", "Input", "Output"} {
		if !tt.HasText(text) {
			t.Fatalf("mounted fallback snippets missing %q: texts=%v", text, tt.Texts())
		}
	}

	open.Set(true)
	tt.Frame()
	if !tt.HasText("Notes") {
		t.Fatalf("opened surface drawer missing header title \"Notes\": texts=%v", tt.Texts())
	}
	if _, ok := tt.AccessByRole(ui.RoleDialog, "Notes"); !ok {
		t.Fatal("opened surface drawer missing dialog accessibility label \"Notes\"")
	}
	if _, ok := tt.AccessByRole(ui.RoleTextField, "Note"); !ok {
		t.Fatal("opened surface drawer missing input field \"Note\"")
	}
}
