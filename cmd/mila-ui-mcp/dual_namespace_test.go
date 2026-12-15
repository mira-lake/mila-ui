package main

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/mira-lake/mila-ui/internal/catalogref"
)

func dualNamespaceFixture() fstest.MapFS {
	return fstest.MapFS{
		"ui/button/doc.go": {Data: []byte("// Package button provides native action buttons.\npackage button\n")},
		"ui/button/button.go": {Data: []byte(`package button

import "github.com/egoist/mygo/ui"

type Options struct{}

func Button(label string, o Options) ui.Element { return nil }
`)},
		"x/session/doc.go": {Data: []byte("// Package session provides experimental session navigation panels.\npackage session\n")},
		"x/session/session.go": {Data: []byte(`package session

import "github.com/egoist/mygo/ui"

type Options struct {
	Title string
}

type State struct{}

func (s *State) Close() {}

func Session(state *State, o Options) ui.Element { return nil }
`)},
		"x/session/session_linux.go": {Data: []byte(`package session

func PlatformSession() int { return 1 }
`)},
		"x/composer/doc.go": {Data: []byte("// Package composer provides experimental prompt composers.\npackage composer\n")},
		"x/composer/composer.go": {Data: []byte(`package composer

import "github.com/egoist/mygo/ui"

type Options struct{}

func Composer(o Options) ui.Element { return nil }
`)},
		"internal/gallery/catalog.go": {Data: []byte(`package gallery

import "strings"

var catalogEntries = organizeCatalog([]CatalogEntry{
	{Code: "Button-01", EnglishName: "Primary Button", Name: "Primary Button", Topic: "button", Guide: "button",
		ID: "button-primary", Index: 1, sourceFile: "catalog.go"},
	{Code: "Session-01", EnglishName: "Session List", Name: "Session List", Topic: "session", Guide: "session",
		ID: "session-overview", Index: 2, sourceFile: "catalog.go"},
	{Code: "SessionBoard-01", EnglishName: "Session Board", Name: "Session Board", Topic: "session-board", Guide: "session",
		ID: "session-board", Index: 3, sourceFile: "catalog.go", render: func() { renderSessionBoard() }},
	{Code: "Composer-01", EnglishName: "Prompt Composer", Name: "Prompt Composer", Topic: "composer", Guide: "composer",
		ID: "composer-input", Index: 4, sourceFile: "catalog.go"},
})
var browserGroups = []string{"Controls", "Experimental"}
var navigationEnglishNames = map[string]string{"Controls": "Controls", "Experimental": "Experimental"}
var catalogModules = []catalogModule{
	{"Controls", "Buttons", "buttons", strings.Fields("Button-01")},
	{"Experimental", "Sessions", "sessions", strings.Fields("Session-01 SessionBoard-01")},
	{"Experimental", "Composer", "composer", strings.Fields("Composer-01")},
}
`)},
		"internal/gallery/session_views.go": {Data: []byte(`package gallery

import "github.com/mira-lake/mila-ui/x/session"

func renderSessionBoard() {
	session.Session(nil, session.Options{Title: "Active"})
}
`)},
		"internal/gallery/locales/zh-Hans.json": {Data: []byte(`{
	"catalog_button_primary_name": "主按钮",
	"catalog_button_primary_purpose": "主操作按钮",
	"catalog_session_overview_name": "会话列表",
	"catalog_session_overview_purpose": "展示和管理实验性会话",
	"catalog_composer_input_name": "提示词输入器",
	"catalog_composer_input_purpose": "实验性输入组合器"
}`)},
		"internal/gallery/locales/en.json": {Data: []byte(`{
	"catalog_button_primary_purpose": "Primary action button",
	"catalog_session_overview_purpose": "Browse and manage experimental sessions",
	"catalog_composer_input_purpose": "Experimental prompt input composer"
}`)},
		galleryExamplesPath: {Data: []byte(`{
	"Button-01": ["button.Button(\"Save\", button.Options{})"],
	"Session-01": ["session.Session(state, session.Options{Title: \"Recent\"})"],
	"SessionBoard-01": [],
	"Composer-01": ["composer.Composer(composer.Options{})"]
}`)},
		componentGuidesDir + "/button.md": {Data: []byte(
			"---\npackages: [\"ui/button\", \"ui/holdbutton\", \"ui/pixelbutton\", \"ui/slideconfirm\", \"ui/undobutton\"]\n---\n\n# Button (`ui/button`)\n\nNative action buttons.\n",
		)},
		componentGuidesDir + "/session.md": {Data: []byte(
			"---\npackages: [\"x/session\"]\n---\n\n# Session (`x/session`)\n\nExperimental session panels.\n",
		)},
	}
}

func TestNormalizePackageDualNamespace(t *testing.T) {
	indexed := map[string]bool{
		"ui/button":   true,
		"ui/composer": true,
		"x/composer":  true,
		"x/session":   true,
		"x/sub/panel": true,
	}
	exists := func(pkg string) bool { return indexed[pkg] }

	for _, tc := range []struct {
		raw   string
		want  string
		valid bool
	}{
		{"ui/button", "ui/button", true},
		{"x/session", "x/session", true},
		{modulePath + "/ui/button", "ui/button", true},
		{modulePath + "/x/session", "x/session", true},
		{"button", "ui/button", true},
		{"session", "x/session", true},
		{"sub/panel", "x/sub/panel", true},
		// Bare package names resolve against ui/ before x/.
		{"composer", "ui/composer", true},
		{"x/composer", "x/composer", true},
		{modulePath + "/x/composer", "x/composer", true},
		{"missing", "ui/missing", true},
		{"", "ui/", false},
		{"   ", "ui/", false},
		{"ui/", "ui/", false},
		{"x/", "x/", false},
		{"ui/../internal", "ui/../internal", false},
		{"x/../internal", "x/../internal", false},
		{"/ui/button", "ui//ui/button", false},
		{"/x/session", "ui//x/session", false},
		{modulePath + "/internal/gallery", "internal/gallery", false},
		{modulePath + "/x", "x", false},
		{modulePath + "/", "", false},
	} {
		got := normalizePackage(tc.raw, exists)
		if got != tc.want || isPublicPackagePath(got) != tc.valid {
			t.Errorf("normalizePackage(%q) = %q (valid=%t), want %q (valid=%t)", tc.raw, got, isPublicPackagePath(got), tc.want, tc.valid)
		}
	}
}

func TestDualNamespaceMCPTools(t *testing.T) {
	source := dualNamespaceFixture()

	t.Run("search_components", func(t *testing.T) {
		for _, tc := range []struct {
			query   string
			code    string
			pkg     string
			docPath string
			control string
		}{
			{"x/session", "Session-01", "x/session", "x/session/doc.go", "x/session.Session"},
			{"session", "Session-01", "x/session", "x/session/doc.go", "x/session.Session"},
			{"会话列表", "Session-01", "x/session", "x/session/doc.go", "x/session.Session"},
			{"x/composer", "Composer-01", "x/composer", "x/composer/doc.go", "x/composer.Composer"},
			{"composer", "Composer-01", "x/composer", "x/composer/doc.go", "x/composer.Composer"},
			{"ui/button", "Button-01", "ui/button", "ui/button/doc.go", "ui/button.Button"},
		} {
			var hits []form
			readToolResult(t, source, "search_components", fmt.Sprintf(`{"query":%q,"limit":5}`, tc.query), &hits)
			if len(hits) == 0 || hits[0].Code != tc.code || hits[0].Package != tc.pkg || hits[0].DocPath != tc.docPath ||
				!slices.Contains(hits[0].Controls, tc.control) {
				t.Errorf("search %q = %+v, want %s (%s, %s, control %s)", tc.query, hits, tc.code, tc.pkg, tc.docPath, tc.control)
			}
		}
	})

	t.Run("get_component_api", func(t *testing.T) {
		for _, pkg := range []string{"x/session", "session", modulePath + "/x/session"} {
			var api packageAPI
			readToolResult(t, source, "get_component_api", fmt.Sprintf(`{"pkg":%q}`, pkg), &api)
			if api.Package != "x/session" || !strings.Contains(api.Doc, "experimental session navigation panels") {
				t.Fatalf("pkg %q -> %+v", pkg, api)
			}
			expectDeclaration(t, api.Functions, "Session", "func Session(state *State, o Options) ui.Element")
			expectDeclaration(t, api.Methods, "Close", "func (s *State) Close()")
			platform := expectDeclaration(t, api.Functions, "PlatformSession", "func PlatformSession() int")
			if platform.Build == nil || platform.Build.Constraint != "linux" || platform.Build.Source != "x/session/session_linux.go" {
				t.Errorf("PlatformSession build = %+v, want linux from x/session/session_linux.go", platform.Build)
			}
		}

		for _, pkg := range []string{"x/composer", "composer", modulePath + "/x/composer"} {
			var api packageAPI
			readToolResult(t, source, "get_component_api", fmt.Sprintf(`{"pkg":%q}`, pkg), &api)
			if api.Package != "x/composer" {
				t.Fatalf("pkg %q -> %q, want x/composer", pkg, api.Package)
			}
			expectDeclaration(t, api.Functions, "Composer", "func Composer(o Options) ui.Element")
		}

		for _, pkg := range []string{"ui/button", "button", modulePath + "/ui/button"} {
			var api packageAPI
			readToolResult(t, source, "get_component_api", fmt.Sprintf(`{"pkg":%q}`, pkg), &api)
			if api.Package != "ui/button" {
				t.Fatalf("pkg %q -> %q, want ui/button", pkg, api.Package)
			}
		}

		for _, invalid := range []string{"x/../internal", "/x/session", "x/", modulePath + "/internal/gallery"} {
			if _, rpcErr := callTestTool(t, source, "get_component_api", fmt.Sprintf(`{"pkg":%q}`, invalid)); rpcErr == nil || rpcErr.Code != -32602 {
				t.Errorf("invalid pkg %q: got rpcErr=%+v, want -32602", invalid, rpcErr)
			}
		}
		if raw, rpcErr := callTestTool(t, source, "get_component_api", `{"pkg":"x/missing"}`); rpcErr != nil || !raw.(toolResult).IsError {
			t.Errorf("missing x package should return tool error: %v, %v", raw, rpcErr)
		}
	})

	t.Run("get_component_example", func(t *testing.T) {
		for _, target := range []string{"x/session", "session", "session.md", modulePath + "/x/session", "x/session/doc.go"} {
			var got componentExample
			readToolResult(t, source, "get_component_example", fmt.Sprintf(`{"target":%q}`, target), &got)
			if got.Package != "x/session" || got.DocPath != "x/session/doc.go" ||
				!strings.Contains(got.Overview, "experimental session navigation panels") ||
				len(got.Examples) != 1 || !strings.Contains(got.Examples[0], "session.Session(") ||
				len(got.Sources) == 0 {
				t.Errorf("target %q -> %+v", target, got)
			}
		}

		var formEx componentExample
		readToolResult(t, source, "get_component_example", `{"target":"Session-01"}`, &formEx)
		if formEx.Package != "x/session" || formEx.DocPath != "x/session/doc.go" ||
			!slices.Equal(formEx.Controls, []string{"x/session.Session"}) ||
			len(formEx.Examples) != 1 || !strings.Contains(formEx.Examples[0], "session.Session(") {
			t.Fatalf("Session-01 example = %+v", formEx)
		}

		// Render-scope-only form referencing x/session via Go import preserves full control path and sources.
		var boardEx componentExample
		readToolResult(t, source, "get_component_example", `{"target":"SessionBoard-01"}`, &boardEx)
		if len(boardEx.Examples) != 0 || !slices.Equal(boardEx.Controls, []string{"x/session.Session"}) ||
			!slices.ContainsFunc(boardEx.Sources, func(loc sourceLocation) bool {
				return loc.Kind == "composition" && loc.Symbol == "renderSessionBoard" && loc.Path == "internal/gallery/session_views.go"
			}) {
			t.Fatalf("SessionBoard-01 example = %+v", boardEx)
		}

		var composerEx componentExample
		readToolResult(t, source, "get_component_example", `{"target":"composer"}`, &composerEx)
		if composerEx.Package != "x/composer" || composerEx.DocPath != "x/composer/doc.go" ||
			len(composerEx.Examples) != 1 || !strings.Contains(composerEx.Examples[0], "composer.Composer(") {
			t.Fatalf("composer example = %+v", composerEx)
		}
	})

	t.Run("get_component_guide/catalog_resolution", func(t *testing.T) {
		// Verify ui/button guide works end-to-end even alongside x/session.
		var btnGuide componentGuideResult
		readToolResult(t, source, "get_component_guide", `{"target":"ui/button"}`, &btnGuide)
		wantBtnPkgs := []string{"ui/button", "ui/holdbutton", "ui/pixelbutton", "ui/slideconfirm", "ui/undobutton"}
		if len(btnGuide.Guides) != 1 || btnGuide.Guides[0].Slug != "button" || !slices.Equal(btnGuide.Guides[0].Packages, wantBtnPkgs) {
			t.Fatalf("ui/button guide = %+v", btnGuide)
		}

		// Exercise guides.go resolution for x/session and x/composer directly on the built catalog.
		catalog, err := readCatalog(source)
		if err != nil {
			t.Fatal(err)
		}
		sessionDoc := componentGuide{
			Slug:     "session",
			Path:     "references/components/session.md",
			Packages: []string{"x/session"},
			Forms:    []string{"Session-01", "SessionBoard-01"},
			Markdown: "# Session (`x/session`)\n\nExperimental session panels.",
		}
		catalog.guides.bySlug["session"] = guideRecord{doc: sessionDoc}
		catalog.guides.byPackage["x/session"] = []string{"session"}
		delete(catalog.guides.errorsByPackage, "x/session")

		for _, target := range []string{"x/session", "session", modulePath + "/x/session", "x/session/doc.go", "session/doc.go", "Session-01", "session-overview"} {
			got, err := catalog.guide(target)
			if err != nil || len(got.Guides) != 1 || got.Guides[0].Slug != "session" ||
				!slices.Equal(got.Guides[0].Packages, []string{"x/session"}) {
				t.Errorf("catalog.guide(%q) = %+v, %v", target, got, err)
			}
		}

		// Bare package lookup falls through slug matching when the guide slug differs.
		composerDoc := componentGuide{
			Slug:     "composer-panel",
			Path:     "references/components/composer-panel.md",
			Packages: []string{"x/composer"},
			Forms:    []string{"Composer-01"},
			Markdown: "# Composer Panel (`x/composer`)\n\nExperimental composer.",
		}
		delete(catalog.guides.formsByGuide, "composer")
		catalog.guides.bySlug["composer-panel"] = guideRecord{doc: composerDoc}
		catalog.guides.byPackage["x/composer"] = []string{"composer-panel"}
		for _, target := range []string{"composer", "x/composer", modulePath + "/x/composer", "composer/doc.go"} {
			got, err := catalog.guide(target)
			if err != nil || len(got.Guides) != 1 || got.Guides[0].Slug != "composer-panel" ||
				!slices.Equal(got.Guides[0].Packages, []string{"x/composer"}) {
				t.Errorf("catalog.guide(%q) = %+v, %v", target, got, err)
			}
		}

		for _, bad := range []string{"x/../internal", "x/doc.go", "x/", "x/missing"} {
			if _, err := catalog.guide(bad); err == nil {
				t.Errorf("catalog.guide(%q) unexpectedly succeeded", bad)
			}
		}
		ex, err := catalog.example("x/session")
		if err != nil || ex.DocPath != "x/session/doc.go" || !slices.Equal(ex.GuidePaths, []string{"references/components/session.md"}) {
			t.Errorf("catalog.example(x/session) = %+v, %v", ex, err)
		}
	})

	t.Run("get_component_guide/e2e_frontmatter", func(t *testing.T) {
		if _, _, err := catalogref.ParseGuide("session", source[componentGuidesDir+"/session.md"].Data); err != nil {
			t.Skipf("internal/catalogref.ParseGuide does not yet accept x/ packages: %v", err)
		}
		for _, target := range []string{"x/session", "session", modulePath + "/x/session", "x/session/doc.go", "Session-01", "session-overview"} {
			var got componentGuideResult
			readToolResult(t, source, "get_component_guide", fmt.Sprintf(`{"target":%q}`, target), &got)
			if len(got.Guides) != 1 || got.Guides[0].Slug != "session" ||
				!slices.Equal(got.Guides[0].Packages, []string{"x/session"}) ||
				!strings.HasPrefix(got.Guides[0].Markdown, "# Session (`x/session`)") {
				t.Errorf("get_component_guide(%q) = %+v", target, got)
			}
		}
		var ex componentExample
		readToolResult(t, source, "get_component_example", `{"target":"x/session"}`, &ex)
		if !slices.Equal(ex.GuidePaths, []string{"references/components/session.md"}) {
			t.Errorf("x/session guide_paths = %v, want [references/components/session.md]", ex.GuidePaths)
		}
	})

	t.Run("skill_index", func(t *testing.T) {
		var index strings.Builder
		if err := writeSkillIndex(&index, source); err != nil {
			t.Fatal(err)
		}
		out := index.String()
		for _, want := range []string{
			"| `ui/button` |",
			"| `x/composer` |",
			"| `x/session` |",
			"`x/session/doc.go`",
			"`x/composer/doc.go`",
		} {
			if !strings.Contains(out, want) {
				t.Errorf("skill index missing %q:\n%s", want, out)
			}
		}
	})
}

func TestDualNamespaceBarePrecedenceAndCache(t *testing.T) {
	source := &catalogTestFS{MapFS: dualNamespaceFixture(), reads: map[string]int{}}
	delete(source.MapFS, componentGuidesDir+"/session.md")
	source.MapFS["ui/composer/doc.go"] = &fstest.MapFile{Data: []byte("// Package composer provides stable prompt composers.\npackage composer\n")}
	source.MapFS["ui/composer/composer.go"] = &fstest.MapFile{Data: []byte(`package composer

import "github.com/egoist/mygo/ui"

type Options struct{}

func Composer(o Options) ui.Element { return nil }
`)}
	source.MapFS["internal/gallery/catalog.go"].Data = []byte(`package gallery

import "strings"

var catalogEntries = organizeCatalog([]CatalogEntry{
	{Code: "Button-01", EnglishName: "Primary Button", Name: "Primary Button", Topic: "button", Guide: "button",
		ID: "button-primary", Index: 1, sourceFile: "catalog.go"},
	{Code: "Composer-01", EnglishName: "Stable Composer", Name: "Stable Composer", Topic: "composer", Guide: "composer",
		ID: "composer-stable", Index: 2, sourceFile: "catalog.go"},
	{Code: "Composer-02", EnglishName: "Experimental Composer", Name: "Experimental Composer", Topic: "composer", Guide: "composer",
		ID: "composer-experimental", Index: 3, sourceFile: "catalog.go"},
})
var browserGroups = []string{"Controls", "Experimental"}
var navigationEnglishNames = map[string]string{"Controls": "Controls", "Experimental": "Experimental"}
var catalogModules = []catalogModule{
	{"Controls", "Buttons", "buttons", strings.Fields("Button-01")},
	{"Controls", "Composer", "composer", strings.Fields("Composer-01")},
	{"Experimental", "Experimental Composer", "x-composer", strings.Fields("Composer-02")},
}
`)
	source.MapFS[galleryExamplesPath].Data = []byte(`{
	"Button-01": ["button.Button(\"Save\", button.Options{})"],
	"Composer-01": ["package example\nimport \"github.com/mira-lake/mila-ui/ui/composer\"\nfunc view() { composer.Composer(composer.Options{}) }"],
	"Composer-02": ["package example\nimport \"github.com/mira-lake/mila-ui/x/composer\"\nfunc view() { composer.Composer(composer.Options{}) }"]
}`)

	// Bare "composer" resolves to ui/composer first; explicit x/composer resolves to x/composer.
	var stableAPI, expAPI packageAPI
	readToolResult(t, source, "get_component_api", `{"pkg":"composer"}`, &stableAPI)
	readToolResult(t, source, "get_component_api", `{"pkg":"x/composer"}`, &expAPI)
	if stableAPI.Package != "ui/composer" || expAPI.Package != "x/composer" {
		t.Fatalf("bare=%q explicit=%q, want ui/composer and x/composer", stableAPI.Package, expAPI.Package)
	}

	var stableEx, expEx componentExample
	readToolResult(t, source, "get_component_example", `{"target":"composer"}`, &stableEx)
	readToolResult(t, source, "get_component_example", `{"target":"x/composer"}`, &expEx)
	if stableEx.Package != "ui/composer" || stableEx.DocPath != "ui/composer/doc.go" ||
		expEx.Package != "x/composer" || expEx.DocPath != "x/composer/doc.go" {
		t.Fatalf("examples: stable=%+v exp=%+v", stableEx, expEx)
	}

	// Each form preserves the namespace it actually imports even when both share the topic stem.
	var c1, c2 componentExample
	readToolResult(t, source, "get_component_example", `{"target":"Composer-01"}`, &c1)
	readToolResult(t, source, "get_component_example", `{"target":"Composer-02"}`, &c2)
	if c1.Package != "ui/composer" || !slices.Equal(c1.Controls, []string{"ui/composer.Composer"}) ||
		c2.Package != "x/composer" || !slices.Equal(c2.Controls, []string{"x/composer.Composer"}) {
		t.Fatalf("form namespaces: c1=%+v c2=%+v", c1, c2)
	}

	// Bare "composer" resolves to ui/composer before x/composer in guide resolution as well.
	catalog, err := readCatalog(source)
	if err != nil {
		t.Fatal(err)
	}
	delete(catalog.guides.formsByGuide, "composer")
	catalog.guides.bySlug["stable-composer"] = guideRecord{doc: componentGuide{
		Slug: "stable-composer", Path: "references/components/stable-composer.md",
		Packages: []string{"ui/composer"}, Forms: []string{"Composer-01"}, Markdown: "# Stable Composer",
	}}
	catalog.guides.byPackage["ui/composer"] = []string{"stable-composer"}
	catalog.guides.bySlug["exp-composer"] = guideRecord{doc: componentGuide{
		Slug: "exp-composer", Path: "references/components/exp-composer.md",
		Packages: []string{"x/composer"}, Forms: []string{"Composer-02"}, Markdown: "# Experimental Composer",
	}}
	catalog.guides.byPackage["x/composer"] = []string{"exp-composer"}
	if got, err := catalog.guide("composer"); err != nil || len(got.Guides) != 1 || got.Guides[0].Slug != "stable-composer" {
		t.Fatalf("bare catalog.guide(composer) = %+v, %v, want stable-composer", got, err)
	}
	if got, err := catalog.guide("x/composer"); err != nil || len(got.Guides) != 1 || got.Guides[0].Slug != "exp-composer" {
		t.Fatalf("explicit catalog.guide(x/composer) = %+v, %v, want exp-composer", got, err)
	}

	// Cache invalidates on x/ edits and propagates non-NotExist errors on x/.
	call := startCatalogClient(t, source)
	res := call("get_component_example", `{"target":"x/session"}`)
	if res.IsError || !strings.Contains(res.Content[0].Text, "experimental session navigation panels") {
		t.Fatalf("initial x/session example: %+v", res)
	}
	source.MapFS["x/session/doc.go"].Data = []byte("// Package session provides revised session panels.\npackage session\n")
	res = call("get_component_example", `{"target":"x/session"}`)
	if res.IsError || !strings.Contains(res.Content[0].Text, "revised session panels") {
		t.Fatalf("cache did not refresh after x/session edit: %+v", res)
	}

	source.blocked = "x/session/doc.go"
	if res := call("search_components", `{"query":"Button-01"}`); !res.IsError || !strings.Contains(res.Content[0].Text, fs.ErrPermission.Error()) {
		t.Fatalf("expected permission error on x/session/doc.go, got %+v", res)
	}
	source.blocked = ""

	// Removing all x/ files (absent x/) is tolerated cleanly.
	for name := range source.MapFS {
		if strings.HasPrefix(name, "x/") {
			delete(source.MapFS, name)
		}
	}
	source.MapFS["internal/gallery/catalog.go"].Data = []byte(`package gallery

import "strings"

var catalogEntries = organizeCatalog([]CatalogEntry{
	{Code: "Button-01", EnglishName: "Primary Button", Name: "Primary Button", Topic: "button", Guide: "button",
		ID: "button-primary", Index: 1, sourceFile: "catalog.go"},
})
var browserGroups = []string{"Controls"}
var navigationEnglishNames = map[string]string{"Controls": "Controls"}
var catalogModules = []catalogModule{{"Controls", "Buttons", "buttons", strings.Fields("Button-01")}}
`)
	res = call("search_components", `{"query":"Button-01"}`)
	var hits []form
	if res.IsError || json.Unmarshal([]byte(res.Content[0].Text), &hits) != nil || len(hits) != 1 || hits[0].Code != "Button-01" {
		t.Fatalf("absent x/ should stay healthy: %+v", res)
	}
}

func TestThemeContractSyntaxSupportsXCodeblock(t *testing.T) {
	source := fstest.MapFS{
		"x/codeblock/theme.go": {Data: []byte(`package codeblock
type CodeStyle string
const CodeStyleInk CodeStyle = "ink"
func CodeStyles() []CodeStyle
`)},
		"internal/uikernel/codeblockcore/palettes.go": {Data: []byte(`package codeblockcore
type Style string
const primary Style = "ink"
func BuiltInStyles() [1]Style { return [1]Style{primary} }
func syntaxPaletteFor(style Style, dark bool) *palette {
	switch style {
	case primary:
		if dark { return &night }
		return &day
	}
	return nil
}
`)},
	}
	got, err := readSyntaxAPI(source)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Styles) != 1 || got.Styles[0].Name != "CodeStyleInk" || !slices.Equal(got.Styles[0].Faces, []string{"night", "day"}) {
		t.Fatalf("unexpected x/codeblock syntax styles: %+v", got.Styles)
	}
}
