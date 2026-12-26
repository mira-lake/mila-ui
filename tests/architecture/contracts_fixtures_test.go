package architecture_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func parseFixture(t *testing.T, source string) *ast.File {
	t.Helper()
	f, err := parser.ParseFile(token.NewFileSet(), "fixture.go", source, parser.ParseComments)
	if err != nil {
		t.Fatal(err)
	}
	return f
}

func TestSDKModuleManifestFixtures(t *testing.T) {
	ui := goListPkg{ImportPath: sdkModulePath + "/ui", Module: &goListModule{Path: sdkModulePath, Version: "v1.0.0"}}
	style := goListPkg{ImportPath: sdkModulePath + "/style", Module: ui.Module}
	if problem := sdkModuleProblem([]goListPkg{ui, style}); problem != "" {
		t.Fatal(problem)
	}
	if sdkModuleProblem([]goListPkg{{ImportPath: "example.org/tool"}}) == "" {
		t.Fatal("missing SDK accepted")
	}
	for _, m := range []*goListModule{
		nil,
		{Path: sdkModulePath, Version: "v0.1.0"},
		{Path: sdkModulePath, Version: "v1.0.1"},
		{Path: style.ImportPath, Version: "v1.0.0"},
		{Path: sdkModulePath, Version: "v1.0.0", Replace: &goListModule{Path: "example.org/tool"}},
	} {
		style.Module = m
		if sdkModuleProblem([]goListPkg{ui, style}) == "" {
			t.Errorf("unexpected SDK module accepted: %+v", m)
		}
	}
}

func TestPlatformManifestFixtures(t *testing.T) {
	const native = nativePlatform
	const web = webPlatform
	const entry = "\nfunc hostEnv() int { return 0 }\n"
	const nativeHeader = "//go:build !js\n\npackage example\n"
	const webHeader = "//go:build js\n\npackage example\n"
	const nativeAPI = `import "example.org/tool"
func Apply(a, b tool.Value, fn func(x, y int) (z bool)) (out bool) { return false }
func (*State[T]) update(T) {}
func Pick[T any](T) T { panic("unused") }
`
	const webAPI = `import sdk "example.org/tool"
func Apply(_, _ sdk.Value, _ func(int, int) bool) bool { return true }
func (s *State[V]) update(value V) {}
func Pick[V any](value V) V { return value }
func webHelper() {}
func (engine) paint() {}
`
	for _, tc := range []struct {
		name, nativeSource, webSource, want string
	}{
		{"matching", nativeHeader + nativeAPI + entry, webHeader + webAPI + entry, ""},
		{"byte order mark", "\ufeff" + nativeHeader + entry, webHeader + entry, ""},
		{"only native", nativeHeader, "", "missing platform source " + web},
		{"only web", "", webHeader, "missing platform source " + native},
		{"wrong native tag", webHeader, webHeader, native + ": want //go:build !js"},
		{"wrong web tag", nativeHeader, nativeHeader, web + ": want //go:build js"},
		{"missing tag", nativeHeader, "package example", web + ": want //go:build js"},
		{"misplaced tag", nativeHeader, "package example\n//go:build js", web + ": want //go:build js"},
		{"inline tag", nativeHeader, "/* comment */ " + webHeader, web + ": want //go:build js"},
		{"extra tag", nativeHeader, "//go:build js && linux\n\npackage example", web + ": want //go:build js"},
		{"duplicate tag", nativeHeader, "//go:build js\n" + webHeader, web + ": want //go:build js"},
		{"invalid tag", nativeHeader, "//go:build js &&\n\npackage example", web + ": want //go:build js"},
		{"mixed tags", nativeHeader, "// +build js\n" + webHeader, web + ": want //go:build js"},
		{"trailing tag", nativeHeader + "//go:build !js\n", webHeader, native + ": want //go:build !js"},
		{"different package", nativeHeader + entry, strings.Replace(webHeader+entry, "example", "other", 1), "package names differ"},
		{"missing native entry", nativeHeader, webHeader + entry, "hostEnv is missing from the native"},
		{"missing web entry", nativeHeader + entry, webHeader, "hostEnv is missing from the web"},
		{"entry signature", nativeHeader + entry, webHeader + "func hostEnv() bool { return false }", "hostEnv signature differs"},
		{"missing exported method", nativeHeader + entry + "func (State) Apply() {}", webHeader + entry, "State.Apply is missing"},
		{"missing exported function", nativeHeader + entry, webHeader + entry + "func Apply() {}", "Apply is missing"},
		{"shared private parameter", nativeHeader + entry + "func update(string) {}", webHeader + entry + "func update(int) {}", "update signature differs"},
		{"shared private result", nativeHeader + entry + "func (*State) update() bool { return true }", webHeader + entry + "func (*State) update() int { return 1 }", "State.update signature differs"},
		{"receiver form", nativeHeader + entry + "func (*State) update() {}", webHeader + entry + "func (State) update() {}", "State.update signature differs"},
		{"variadic", nativeHeader + entry + "func apply(...int) {}", webHeader + entry + "func apply([]int) {}", "apply signature differs"},
		{"different import", nativeHeader + nativeAPI + entry, webHeader + strings.Replace(webAPI, "example.org/tool", "example.org/other", 1) + entry, "Apply signature differs"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			files := map[string]uiSource{}
			for name, source := range map[string]string{native: tc.nativeSource, web: tc.webSource} {
				if source != "" {
					files[name] = uiSource{parseFixture(t, source), []byte(source)}
				}
			}
			problems := platformPairProblems(files)
			if tc.want == "" {
				if len(problems) != 0 {
					t.Fatalf("matching pair rejected: %v", problems)
				}
			} else if len(problems) != 1 || !strings.Contains(problems[0], tc.want) {
				t.Fatalf("got %v, want one problem containing %q", problems, tc.want)
			}
		})
	}
}

func TestPortableSourceManifestFixtures(t *testing.T) {
	const src = "package example\n"
	for _, tc := range []struct {
		name, source, want string
	}{
		{"ui/example/view.go", src, ""},
		{"ui/example/view.go", "//go:build custom\n\n" + src, "unexpected build constraint"},
		{"ui/example/view.go", "//go:build !custom\n\n" + src, "unexpected build constraint"},
		{"ui/example/view.go", "//go:build js && wasm\n\n" + src, "unexpected build constraint"},
		{"internal/uishared/example/view.go", "// +build custom\n\n" + src, "unexpected build constraint"},
		{"internal/uikernel/example/view.go", src + "//go:build js", "unexpected build constraint"},
		{"ui/example/view_offi" + "cial.go", src, "single implementation"},
		{"ui/example/view_enhan" + "ced.go", src, "single implementation"},
	} {
		got := portableSourceProblem(tc.name, parseFixture(t, tc.source))
		if (tc.want == "" && got != "") || !strings.Contains(got, tc.want) {
			t.Errorf("%s (%q): got %q, want %q", tc.name, tc.source, got, tc.want)
		}
	}
}

func TestPublicMotionOptionNamingFixtures(t *testing.T) {
	for _, tc := range []struct {
		pkg, decl string
		want      int
	}{
		{"x/messagenav", "type Options struct { ReducedMotion bool }", 1},
		{"ui/tableofcontents", "type Options struct { ReducedMotion bool }", 1},
		{"x/messagenav", "type Config struct { ReducedMotion bool }", 1},
		{"ui/tableofcontents", "type Options struct { ReducedMotion }", 1},
		{"ui/example", "type Options struct { ReducedMotion bool }", 1},
		{"ui/example", "type ( Config struct { Active, ReducedMotion bool }; Appearance struct { *motion.ReducedMotion } )", 2},
		{"ui/example", "type Config struct { ReduceMotion bool }; type state struct { ReducedMotion bool }", 0},
	} {
		f := parseFixture(t, "package fixture; "+tc.decl)
		if problems := motionOptionProblems(f); len(problems) != tc.want {
			t.Errorf("%s %s: got %v, want %d naming problems", tc.pkg, tc.decl, problems, tc.want)
		}
	}
}

func TestRootMetadataAndForbiddenFilenameFixtures(t *testing.T) {
	for _, content := range []string{"gitdir: ../repo/.git/worktrees/branch\n", "gitdir: /repo/.git/worktrees/branch\r\n"} {
		if !validGitFile(content) {
			t.Fatalf("standard Git worktree metadata rejected: %q", content)
		}
	}
	for _, content := range []string{"", "gitdir: \n", "arbitrary metadata", "gitdir: ../one\ngitdir: ../two\n"} {
		if validGitFile(content) {
			t.Fatalf("invalid gitfile accepted: %q", content)
		}
	}
	for _, name := range []string{"types_extra.go", "common.go", "control_parts.go"} {
		if !forbiddenComponentFilename(name) {
			t.Fatalf("forbidden name escaped the gate: %s", name)
		}
	}
	if forbiddenComponentFilename("state.go") {
		t.Fatal("responsibility-specific filename rejected")
	}
}

func TestRootInventoryUsesShippableFiles(t *testing.T) {
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "out"), 0o755); err != nil {
		t.Fatal(err)
	}
	for path, content := range map[string]string{
		".gitignore": "/out/\n/gallery\n*.exe\n", "README.md": "readme",
		"gallery": "", "out/capture.md": "", "program.exe": "", "stray.go": "package stray",
	} {
		if err := os.WriteFile(filepath.Join(root, path), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	check := func(wantFiles, wantUnexpected []string) {
		t.Helper()
		files, err := repositoryFiles(root)
		if err != nil {
			t.Fatal(err)
		}
		slices.Sort(files)
		if !slices.Equal(files, wantFiles) {
			t.Errorf("files = %q, want %q", files, wantFiles)
		}
		if got := unexpectedRootEntries(files); !slices.Equal(got, wantUnexpected) {
			t.Errorf("unexpected root entries = %q, want %q", got, wantUnexpected)
		}
	}
	all := []string{".gitignore", "README.md", "gallery", "out/capture.md", "program.exe", "stray.go"}
	check(all, []string{"gallery", "out/", "program.exe", "stray.go"}) // source archive

	// A fixture under a Git hook must use its own worktree and index.
	metadata := filepath.Join(root, ".git")
	t.Setenv("GIT_DIR", metadata)
	t.Setenv("GIT_WORK_TREE", root)
	t.Setenv("GIT_INDEX_FILE", filepath.Join(metadata, "index"))
	git := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = root
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v (%s)", args, err, out)
		}
	}
	git("init", "-q")
	git("config", "core.excludesFile", os.DevNull)
	check([]string{".gitignore", "README.md", "stray.go"}, []string{"stray.go"})
	git("add", "-f", "out/capture.md", "program.exe")
	check([]string{".gitignore", "README.md", "out/capture.md", "program.exe", "stray.go"},
		[]string{"out/", "program.exe", "stray.go"})
}

func TestMirrorImportFixtures(t *testing.T) {
	for _, source := range []string{
		`package filetree_test; import "github.com/mira-lake/mila-ui/internal/uikernel/filetreecore"`,
		`package filetree_test; import _ "github.com/mira-lake/mila-ui/ui/filetree"`,
		`package filetree_test; import "github.com/mira-lake/mila-ui/ui/gauge"`,
		`package filetree_test; import ("github.com/mira-lake/mila-ui/ui/filetree"; "github.com/mira-lake/mila-ui/internal/uishared/i18n")`,
	} {
		if len(mirrorImportProblems(parseFixture(t, source), "filetree")) == 0 {
			t.Fatalf("mirrored tests bypassed the public component: %s", source)
		}
	}
	f := parseFixture(t, `package filetree_test; import "github.com/mira-lake/mila-ui/ui/filetree"`)
	if problems := mirrorImportProblems(f, "filetree"); len(problems) != 0 {
		t.Fatal(problems)
	}
	for _, source := range []string{
		`package session_test; import "github.com/mira-lake/mila-ui/ui/session"`,
		`package session_test; import _ "github.com/mira-lake/mila-ui/x/session"`,
		`package session_test; import "github.com/mira-lake/mila-ui/x/contextmeter"`,
		`package session_test; import ("github.com/mira-lake/mila-ui/x/session"; "github.com/mira-lake/mila-ui/internal/uishared/i18n")`,
	} {
		if len(mirrorImportProblems(parseFixture(t, source), "x/session")) == 0 {
			t.Fatalf("mirrored x/ tests bypassed the public x/ component: %s", source)
		}
	}
	fx := parseFixture(t, `package session_test; import "github.com/mira-lake/mila-ui/x/session"`)
	if problems := mirrorImportProblems(fx, "x/session"); len(problems) != 0 {
		t.Fatal(problems)
	}
}

func TestResponsibilityAndCycleFixtures(t *testing.T) {
	for _, edge := range [][2]string{
		{"internal/uikernel/gaugecore", "github.com/egoist/mygo/ui"},
		{"internal/uikernel/terraincore", modulePath + "/ui/theme"},
		{"internal/uikernel/terraincore", modulePath + "/internal/uishared/terrainnative"},
		{"ui/button", modulePath + "/ui/input"},
		{"ui/input", modulePath + "/ui/gauge"},
		{"ui/menu", modulePath + "/ui/surface"},
		{"ui/gauge", modulePath + "/internal/gallery"},
		{"ui/gauge", modulePath + "/cmd/gallery"},
		{"ui/gauge", modulePath + "/tests/gauge"},
	} {
		if libraryImportProblem(edge[0], edge[1]) == "" {
			t.Fatalf("forbidden responsibility edge accepted: %v", edge)
		}
	}
	for _, edge := range [][2]string{
		{"ui/input", modulePath + "/ui/button"},
		{"ui/helptip", modulePath + "/ui/surface"},
		{"ui/gauge", modulePath + "/ui/surface"},
		{"ui/codeeditor", modulePath + "/ui/filetree"},
		{"internal/uikernel/gaugecore", "math"},
		{"internal/uishared/terrainnative", modulePath + "/internal/uikernel/terraincore"},
	} {
		if problem := libraryImportProblem(edge[0], edge[1]); problem != "" {
			t.Fatal(problem)
		}
	}
	if dependencyCycle(map[string][]string{"a": {"b"}, "b": {"c"}, "c": {"a"}}) == "" {
		t.Fatal("cycle escaped the graph check")
	}
	if cycle := dependencyCycle(map[string][]string{"a": {"b", "c"}, "b": {"c"}}); cycle != "" {
		t.Fatal(cycle)
	}
}

func TestXNamespaceDAGAndDomainTermFixtures(t *testing.T) {
	// Live xDependencies must be acyclic and reference only declared packages.
	if problems := xDependenciesProblems(xDependencies); len(problems) != 0 {
		t.Fatalf("xDependencies invalid: %v", problems)
	}

	// ui -> x and internal/uishared -> x are hard-forbidden; undeclared x -> x is forbidden.
	for _, edge := range [][2]string{
		{"ui/button", modulePath + "/x/session"},
		{"ui/status", modulePath + "/x/session"},
		{"ui/theme", modulePath + "/x"},
		{"internal/uishared/paintutil", modulePath + "/x/session"},
		{"internal/uikernel/statuscore", modulePath + "/x/session"},
		{"x/session", modulePath + "/x/contextmeter"},
		{"x/quotapool", modulePath + "/x/contextmeter"},
		{"ui/meter", modulePath + "/x/contextmeter"},
		{"x/composer", modulePath + "/x/sidebar"},
		{"x/taskcard", modulePath + "/x/contextmeter"},
		{"x/unknown", modulePath + "/ui/button"},
		{"x/composer", modulePath + "/x/unknown"},
		{"x/composer", modulePath + "/internal/gallery"},
		{"x/composer", modulePath + "/tests/x/composer"},
	} {
		if problem := libraryImportProblem(edge[0], edge[1]); problem == "" {
			t.Errorf("forbidden x/ edge accepted: %v", edge)
		}
	}

	// Declared x -> x, x -> ui, and x -> internal shared/kernel edges are allowed.
	for _, edge := range [][2]string{
		{"x/composer", modulePath + "/x/contextmeter"},
		{"x/composer", modulePath + "/x/sendbutton"},
		{"x/quotapool", modulePath + "/ui/meter"},
		{"x/sidebar", modulePath + "/x/session"},
		{"x/taskcard", modulePath + "/x/session"},
		{"x/threadpanel", modulePath + "/x/session"},
		{"x/composer", modulePath + "/ui/button"},
		{"x/composer", modulePath + "/internal/uishared/paintutil"},
		{"x/composer", modulePath + "/internal/uikernel/composercore"},
		{"x/session", "github.com/egoist/mygo/ui"},
	} {
		if problem := libraryImportProblem(edge[0], edge[1]); problem != "" {
			t.Errorf("valid x/ edge rejected %v: %s", edge, problem)
		}
	}

	// Valid depth-2 x/ DAG passes both xDependenciesProblems and edge checks.
	depth2 := map[string][]string{
		"base": nil,
		"mid":  {"base"},
		"top":  {"mid"},
	}
	if problems := xDependenciesProblems(depth2); len(problems) != 0 {
		t.Fatalf("valid depth-2 x DAG rejected: %v", problems)
	}
	for _, edge := range [][2]string{
		{"x/top", modulePath + "/x/mid"},
		{"x/mid", modulePath + "/x/base"},
	} {
		if problem := libraryImportProblemWithX(edge[0], edge[1], responsibilityLayer, peerComposition, depth2); problem != "" {
			t.Errorf("valid depth-2 edge rejected %v: %s", edge, problem)
		}
	}
	if problem := libraryImportProblemWithX("x/top", modulePath+"/x/base", responsibilityLayer, peerComposition, depth2); problem == "" {
		t.Error("undeclared transitive edge x/top -> x/base accepted")
	}

	// Cycle detection in xDependencies catches direct, multi-hop, self-loop, and undeclared targets.
	for name, graph := range map[string]map[string][]string{
		"two-node cycle":    {"a": {"b"}, "b": {"a"}},
		"three-node cycle":  {"a": {"b"}, "b": {"c"}, "c": {"a"}},
		"self loop":         {"a": {"a"}},
		"undeclared target": {"a": {"missing"}},
	} {
		if problems := xDependenciesProblems(graph); len(problems) == 0 {
			t.Errorf("%s escaped xDependenciesProblems", name)
		}
	}

	// TestPublicUIForbidsDomainTerms catches synthetic ui/foo exporting SessionState,
	// exported struct fields, and interface methods containing domain terms, while
	// ignoring false positives, unexported symbols, and x/*.
	synthFiles := map[string]*ast.File{
		"ui/foo/foo.go": parseFixture(t, `package foo
type SessionState struct{}
type WorktreeRef struct{}
type ProviderInfo struct{}
type QuotaBar struct{}
func AgentView() {}
func AISession() {}
func Session2() {}
type Options struct {
	ProviderID string
	session    string
}
type Runner interface {
	AgentName() string
	agentInternal()
}
type Obsession struct{}
type Quotation struct{}
type Reagent struct{}
type sessionState struct {
	SessionField string
}
func (sessionState) SessionID() {}
`),
		"x/session/session.go": parseFixture(t, `package session
type SessionState struct{}
type WorktreeBranch struct{}
`),
	}
	got := publicUIDomainTermProblems(synthFiles, nil)
	if len(got) != 9 {
		t.Fatalf("got %d domain term violations (%v), want 9", len(got), got)
	}
	joined := strings.Join(got, "\n")
	for _, want := range []string{"SessionState", "WorktreeRef", "ProviderInfo", "QuotaBar", "AgentView", "AISession", "Session2", "Options.ProviderID", "Runner.AgentName"} {
		if !strings.Contains(joined, want) {
			t.Errorf("missing expected domain violation for %s in:\n%s", want, joined)
		}
	}
	for _, avoid := range []string{"Obsession", "Quotation", "Reagent", "SessionID", "SessionField", "agentInternal", "x/session/session.go"} {
		if strings.Contains(joined, avoid) {
			t.Errorf("false positive %s in:\n%s", avoid, joined)
		}
	}

	// Exact-symbol allowlist permits only the named symbol, not siblings in the same file.
	filtered := publicUIDomainTermProblems(map[string]*ast.File{
		"ui/ref/ref.go": parseFixture(t, `package ref
type FileRef struct {
	Session string
	Agent   string
}`),
	}, map[string]bool{"ui/ref.FileRef.Session": true})
	if len(filtered) != 1 || !strings.Contains(filtered[0], "FileRef.Agent") {
		t.Fatalf("expected only unallowlisted FileRef.Agent violation, got %v", filtered)
	}

	// Stale allowlist entries are rejected.
	stale := publicUIDomainTermProblems(map[string]*ast.File{
		"ui/clean/clean.go": parseFixture(t, `package clean; type Button struct{}`),
	}, map[string]bool{"ui/clean.Button.Session": true})
	if len(stale) != 1 || !strings.Contains(stale[0], "stale domain-term allowlist") {
		t.Fatalf("expected stale allowlist diagnostic, got %v", stale)
	}
}

func TestComponentPackageLayoutXFixtures(t *testing.T) {
	root := t.TempDir()
	write := func(rel, content string) {
		t.Helper()
		full := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("ui/button/doc.go", "// Package button provides buttons.\npackage button\n")
	write("x/README.md", "# Experimental packages\n")
	write("x/session/doc.go", "// Package session provides session indicators.\npackage session\n")
	write("x/session/dot.go", "package session\n")

	if problems, err := componentPackageLayoutProblems(root); err != nil || len(problems) != 0 {
		t.Fatalf("valid ui/ + x/ layout rejected: err=%v problems=%v", err, problems)
	}

	write("x/nodoc/view.go", "package nodoc\n")
	write("x/session/bad_test.go", "package session\n")
	write("x/session/mismatch.go", "package wrong\n")
	write("x/session/internal/secret.go", "package internal\n")
	problems, err := componentPackageLayoutProblems(root)
	if err != nil {
		t.Fatal(err)
	}
	joined := strings.Join(problems, "\n")
	for _, want := range []string{
		"x/nodoc is missing doc.go",
		"x/session/bad_test.go is forbidden",
		`x/session/mismatch.go declares package "wrong"; want "session"`,
		"forbidden internal/ directory inside public x/: x/session/internal",
	} {
		if !strings.Contains(joined, want) {
			t.Errorf("layout problems missing %q:\n%s", want, joined)
		}
	}
}

func TestDocGoDeclarationFixtures(t *testing.T) {
	// doc.go's package overview must not suppress its declaration checks.
	f := parseFixture(t, "// Package fixture provides controls.\npackage fixture\ntype State struct{}\nfunc (*State) Apply() {}\n")
	if problems := declarationDocProblems(f); len(problems) != 2 {
		t.Fatalf("undocumented declarations in doc.go escaped: %v", problems)
	}
	f = parseFixture(t, "// Package fixture provides controls.\npackage fixture\n// State retains a snapshot.\ntype State struct{}\n// Apply adopts a confirmed snapshot on the UI thread.\nfunc (*State) Apply() {}\n")
	if problems := declarationDocProblems(f); len(problems) != 0 {
		t.Fatal(problems)
	}
}

func TestAliasAndPrivateModelFixtures(t *testing.T) {
	path := modulePath + "/internal/uikernel/fixture"
	for _, core := range []string{
		"package fixture; type State struct { Name string }; func (*State) Model() *model { return nil }; type model struct { Draft string }",
		"package fixture; type State uint8; func (State) Prepare() {}",
	} {
		public := parseFixture(t, `package component; import core "`+path+`"; type State = core.State`)
		if problems := publicModelProblems([]*ast.File{public}, map[string][]*ast.File{path: {parseFixture(t, core)}}, nil); len(problems) == 0 {
			t.Fatal("alias published an internal mutable model or inherited methods")
		}
	}
	publicPointer := parseFixture(t, `package component; import core "`+path+`"; type State = *core.State`)
	if problems := publicModelProblems([]*ast.File{publicPointer}, map[string][]*ast.File{path: {parseFixture(t, "package fixture; type State struct{}")}}, nil); len(problems) == 0 {
		t.Fatal("pointer alias published an internal model")
	}
	public := parseFixture(t, "package component; type model struct { Name string }; type State struct{}; func (*State) Prepare() *model { return nil }")
	if problems := publicModelProblems([]*ast.File{public}, nil, nil); len(problems) == 0 {
		t.Fatal("direct public method leaked a private mutable model")
	}
	public = parseFixture(t, `package component; import core "`+path+`"; type Phase = core.Phase`)
	core := parseFixture(t, "package fixture; type Phase uint8")
	if problems := publicModelProblems([]*ast.File{public}, map[string][]*ast.File{path: {core}}, nil); len(problems) != 0 {
		t.Fatal(problems)
	}
}

func TestRelativeMarkdownAnchorFixtures(t *testing.T) {
	dir := t.TempDir()
	page := filepath.Join(dir, "page.md")
	text := "# State & `Identity`\n## `ui/<component>`\n## 重试与回执\n## Repeat\n## Repeat\n<a id=\"stable\"></a>\n~~~md\n# Not a heading\n~~~\n"
	if err := os.WriteFile(page, []byte(text), 0600); err != nil {
		t.Fatal(err)
	}
	for _, link := range []string{"#state--identity", "#uicomponent", "page.md#repeat", "page.md#repeat-1", "page.md#%E9%87%8D%E8%AF%95%E4%B8%8E%E5%9B%9E%E6%89%A7", "#stable", "https://example.com/missing#remote"} {
		if err := relativeMarkdownLink(page, link, nil); err != nil {
			t.Fatalf("valid link %q: %v", link, err)
		}
	}
	for _, link := range []string{"#missing", "page.md#not-a-heading", "page.md#repeat-2", "missing.md#stable"} {
		if err := relativeMarkdownLink(page, link, nil); err == nil {
			t.Fatalf("broken anchor escaped file-existence check: %q", link)
		}
	}
	if markdownAnchors(strings.ReplaceAll(text, "~~~", "```"))["not-a-heading"] {
		t.Fatal("fenced example became a document anchor")
	}
}

func TestPublishedLinksExcludeLocalFiles(t *testing.T) {
	root := t.TempDir()
	page := filepath.Join(root, "README.md")
	local := filepath.Join(root, "notes.md")
	link := filepath.Join(root, "linked.md")
	for _, path := range []string{page, local} {
		if err := os.WriteFile(path, []byte("# Component\\n"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	published := map[string]bool{root: true, page: true}
	for _, target := range []string{"notes.md", local, "file://" + local} {
		if err := relativeMarkdownLink(page, target, published); err == nil {
			t.Errorf("local-only document resolved: %s", target)
		}
	}
	if err := os.Symlink(local, link); err == nil {
		published[link] = true
		if err := relativeMarkdownLink(page, "linked.md", published); err == nil {
			t.Fatal("published symlink exposed an unshipped document")
		}
	}
}

func TestMarkdownLinkTargetsIgnoreCode(t *testing.T) {
	for _, source := range []string{
		"[Real](ok.md) `[Literal](bad.md)`",
		"`` a ` [Literal](bad.md) `` [Real](ok.md)",
		"~~~md\n[Literal](bad.md)\n~~~\n[Real](ok.md)",
		"inline ``unclosed [Real](ok.md)",
		"\\`[Real](ok.md)\\`",
		"[Joined]`code`(bad.md) [Real](ok.md)",
		"[Real][note]\n\n[note]: ok.md \"Title\"",
		"[Real][note]\n\n[note]:\n  ok.md",
		"~~~md\n[note]: bad.md\n~~~\n[Real](ok.md)",
	} {
		if targets := markdownLinkTargets(source); len(targets) != 1 || targets[0] != "ok.md" {
			t.Fatalf("links in %q = %v; want only ok.md", source, targets)
		}
	}
}

func TestUnusedPeerComposition(t *testing.T) {
	allowed := map[string]map[string]bool{"a": {"b": true}}
	graph := map[string][]string{"a": {"c"}}
	if len(unusedPeerCompositionEdges(graph, allowed)) != 1 {
		t.Fatal("missing edge accepted")
	}
	graph["a"] = append(graph["a"], "b") // Import contributed by a platform-specific file.
	if unused := unusedPeerCompositionEdges(graph, allowed); len(unused) != 0 {
		t.Fatal(unused)
	}
}

func TestVisibleModelTypeFixtures(t *testing.T) {
	public := parseFixture(t, `package fixture
 type model struct{}
 type Box[T any] struct{}
 type embedded struct{}
 type State struct{model; hidden model; Public func([]*model); Box[embedded]}
 type Source interface{Next() model}; type Handler func(model); type List []model
 var Default,unused model
 type PublicSource interface{Next() State}; type PublicHandler func(State); type PublicList []State
 var PublicDefault State
 func Accept(value model){}
 func(State) Set(callback func(map[string]model)){}
 func(model) Internal(value model){}
 func Generic[model any](v model){}
 func Named(model int){}
 `)
	got := publicModelProblems([]*ast.File{public}, nil, nil)
	want := []string{"Accept exposes private model model", "Default exposes private model model", "Handler exposes private model model", "List exposes private model model", "Set exposes private model model", "Source exposes private model model", "State exposes private model embedded", "State exposes private model model"}
	slices.Sort(got)
	if !slices.Equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestInternalTestImportBoundaryFixtures(t *testing.T) {
	impSrc := `package sample
import _ "` + internalTestImportPath + `"
`
	subImpSrc := `package sample
import _ "` + internalTestImportPath + `/sub"
`
	cleanSrc := `package sample
import _ "fmt"
`
	for _, tc := range []struct {
		rel  string
		src  string
		want int
	}{
		{"ui/button/button_test.go", impSrc, 0},
		{"internal/gallery/gallery_test.go", subImpSrc, 0},
		{"internal/internaltest/sub/helper.go", impSrc, 0},
		{"ui/button/button.go", cleanSrc, 0},
		{"ui/button/button.go", impSrc, 1},
		{"x/composer/composer.go", subImpSrc, 1},
		{"internal/gallery/page.go", impSrc, 1},
		{"cmd/gallery/main.go", impSrc, 1},
		{"examples/button/button.go", impSrc, 1},
	} {
		f := parseFixture(t, tc.src)
		got := internalTestImportProblems(tc.rel, f)
		if len(got) != tc.want {
			t.Errorf("%s: got %d problems (%v), want %d", tc.rel, len(got), got, tc.want)
		}
	}
}

func TestExportedConstFieldDocFixtures(t *testing.T) {
	fset := token.NewFileSet()
	src := `package sample

// GoodConst has a matching prefix.
const GoodConst = 1

// WrongPrefix does not match the identifier.
const BadConst = 2

const (
	// GoodGrouped documents the constant.
	GoodGrouped = iota
	BadGrouped
	InlineGood = 3 // InlineGood uses a trailing GoDoc comment.
)

// GoodVar documents the variable.
var GoodVar = 1

var BadVar = 2

// Options configures the sample control.
type Options struct {
	// GoodField documents the field.
	GoodField string
	BadField  int
	// WrongFieldPrefix lacks the field name prefix.
	MismatchedField bool
	InlineField     string // InlineField uses a trailing comment.
	unexported      int
}

// ExtendedOptions embeds Options; anonymous embedded fields inherit the embedded type's GoDoc.
type ExtendedOptions struct {
	Options
	// Extra documents the additional field.
	Extra bool
}

type privateStruct struct {
	ExportedOnPrivate int
}
`
	file, err := parser.ParseFile(fset, "sample.go", src, parser.ParseComments)
	if err != nil {
		t.Fatal(err)
	}
	got := exportedConstFieldDocProblems(fset, "ui/sample/sample.go", file)
	wantSubstrings := []string{
		"BadConst",
		"BadGrouped",
		"BadVar",
		"Options.BadField",
		"Options.MismatchedField",
	}
	if len(got) != len(wantSubstrings) {
		t.Fatalf("got %d problems (%v), want %d", len(got), got, len(wantSubstrings))
	}
	joined := strings.Join(got, "\n")
	for _, want := range wantSubstrings {
		if !strings.Contains(joined, want) {
			t.Errorf("missing expected problem %q in:\n%s", want, joined)
		}
	}
}
