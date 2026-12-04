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

func TestDualTrackPairFixtures(t *testing.T) {
	const official = "ui/example/layout_official.go"
	const enhanced = "ui/example/layout_enhanced.go"
	const officialHeader = "//go:build !mila_enhanced\n\npackage example\n"
	const enhancedHeader = "//go:build mila_enhanced\n\npackage example\n"
	const officialAPI = `import "example.org/tool"
func Apply(a, b tool.Value, fn func(x, y int) (z bool)) (out bool) { return false }
func (*State[T]) update(T) {}
func Pick[T any](T) T { panic("unused") }
`
	const enhancedAPI = `import sdk "example.org/tool"
func Apply(_, _ sdk.Value, _ func(int, int) bool) bool { return true }
func (s *State[V]) update(value V) {}
func Pick[V any](value V) V { return value }
func trackHelper() {}
func (engine) paint() {}
`
	for _, tc := range []struct {
		name, officialSource, enhancedSource, want string
	}{
		{"matching", officialHeader + officialAPI, enhancedHeader + enhancedAPI, ""},
		{"only official", officialHeader, "", "missing counterpart " + enhanced},
		{"only enhanced", "", enhancedHeader, "missing counterpart " + official},
		{"wrong official tag", enhancedHeader, enhancedHeader, official + ": want //go:build !mila_enhanced"},
		{"wrong enhanced tag", officialHeader, officialHeader, enhanced + ": want //go:build mila_enhanced"},
		{"missing tag", officialHeader, "package example", enhanced + ": want //go:build mila_enhanced"},
		{"misplaced tag", officialHeader, "package example\n//go:build mila_enhanced", enhanced + ": want //go:build mila_enhanced"},
		{"inline tag", officialHeader, "/* comment */ " + enhancedHeader, enhanced + ": want //go:build mila_enhanced"},
		{"extra tag", officialHeader, "//go:build mila_enhanced && linux\n\npackage example", enhanced + ": want //go:build mila_enhanced"},
		{"missing exported method", officialHeader + "func (State) Apply() {}", enhancedHeader, "State.Apply is missing"},
		{"missing exported function", officialHeader, enhancedHeader + "func Apply() {}", "Apply is missing"},
		{"shared private parameter", officialHeader + "func update(string) {}", enhancedHeader + "func update(int) {}", "update signature differs"},
		{"shared private result", officialHeader + "func (*State) update() bool { return true }", enhancedHeader + "func (*State) update() int { return 1 }", "State.update signature differs"},
		{"receiver form", officialHeader + "func (*State) update() {}", enhancedHeader + "func (State) update() {}", "State.update signature differs"},
		{"variadic", officialHeader + "func apply(...int) {}", enhancedHeader + "func apply([]int) {}", "apply signature differs"},
		{"different import", officialHeader + officialAPI, enhancedHeader + strings.Replace(enhancedAPI, "example.org/tool", "example.org/other", 1), "Apply signature differs"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			files := map[string]uiSource{}
			for name, source := range map[string]string{official: tc.officialSource, enhanced: tc.enhancedSource} {
				if source != "" {
					files[name] = uiSource{parseFixture(t, source), []byte(source)}
				}
			}
			problems := dualTrackProblems(files)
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

func TestPublicMotionOptionNamingFixtures(t *testing.T) {
	for _, tc := range []struct {
		pkg, decl string
		want      int
	}{
		{"ui/messagenav", "type Options struct { ReducedMotion bool }", 1},
		{"ui/tableofcontents", "type Options struct { ReducedMotion bool }", 1},
		{"ui/messagenav", "type Config struct { ReducedMotion bool }", 1},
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
}

func TestResponsibilityAndCycleFixtures(t *testing.T) {
	for _, edge := range [][2]string{
		{"internal/uikernel/gaugecore", "github.com/egoist/mygo/ui"},
		{"internal/uikernel/terraincore", modulePath + "/ui/theme"},
		{"internal/uikernel/terraincore", modulePath + "/internal/uishared/terrainnative"},
		{"ui/button", modulePath + "/ui/input"},
		{"ui/input", modulePath + "/ui/meter"},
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
		{"ui/meter", modulePath + "/ui/surface"},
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
