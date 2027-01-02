package main

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime/debug"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/fstest"
	"unicode/utf8"
)

func TestGalleryDataScopes(t *testing.T) {
	const source = `package gallery
func example() string {
	name := "outer"
	suffix := "unused"
	if name := "if"; name == "if" {
		name := "body"
		_ = name
	}
	{
		name := "block"
		_ = name
		suffix = " suffix"
	}
	switch name := name + suffix; name {
	case "outer suffix":
		return name
	default:
		return "wrong"
	}
}
`
	file, err := parser.ParseFile(token.NewFileSet(), "catalog.go", source, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	gallery := &gallerySource{}
	body := file.Decls[0].(*ast.FuncDecl).Body.List
	got, returned := gallery.evalBlock(body, evalScope{}, 0)
	if !returned || got != "outer suffix" {
		t.Fatalf("gallery helper returned %v (returned %t), want outer suffix", got, returned)
	}
}

// checkoutFS identifies the repository fixture among the test filesystems.
type checkoutFS struct{ fs.FS }

var openCheckout = sync.OnceValues(func() (checkoutFS, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return checkoutFS{}, err
	}
	dir, _, err := findRoot("", cwd, "")
	return checkoutFS{os.DirFS(dir)}, err
})

func checkout(t *testing.T) checkoutFS {
	t.Helper()
	source, err := openCheckout()
	if err != nil {
		t.Fatal(err)
	}
	return source
}

var loadCheckoutCatalog = sync.OnceValues(func() (catalogCache, error) {
	source, err := openCheckout()
	if err != nil {
		return catalogCache{}, err
	}
	var cache catalogCache
	_, err = cache.read(source)
	return cache, err
})

// Each server gets its own cache metadata and reads the shared catalog.
func sharedCheckoutCache(t *testing.T) catalogCache {
	t.Helper()
	cache, err := loadCheckoutCatalog()
	if err != nil {
		t.Fatal(err)
	}
	return cache
}

func sharedCheckoutCatalog(t *testing.T) *componentCatalog {
	t.Helper()
	return sharedCheckoutCache(t).catalog
}

func TestStdioProtocol(t *testing.T) {
	input := strings.Join([]string{
		"{bad json",
		"[]",
		`{"jsonrpc":"2.0","method":"initialize","id":"init","params":{"protocolVersion":"2024-11-05","capabilities":{},"clientInfo":{"name":"test","version":"1"}}}`,
		`{"jsonrpc":"2.0","method":"notifications/initialized"}`,
		`{"jsonrpc":"2.0","method":"ping","id":9007199254740993}`,
		`{"jsonrpc":"2.0","method":"tools/list","id":3}`,
		`{"jsonrpc":"2.0","method":"unknown","id":4}`,
		`{"jsonrpc":"2.0","method":"tools/call","params":{"name":"unknown"},"id":5}`,
		`{"jsonrpc":"2.0","method":"ping","params":[],"id":6}`,
		`{"jsonrpc":"2.0","method":"initialize","params":{"protocolVersion":"2099-01-01"},"id":7}`,
		`{"jsonrpc":"2.0","method":"tools/call","params":{"name":"get_component_example","arguments":{"target":"Button-01"}},"id":8}`,
	}, "\n")
	var out bytes.Buffer
	if err := serve(strings.NewReader(input), &out, checkout(t), "dev"); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSuffix(out.String(), "\n"), "\n")
	ids := []string{"null", "null", `"init"`, "9007199254740993", "3", "4", "5", "6", "7", "8"}
	errors := []int{-32700, -32600, 0, 0, 0, -32601, -32602, -32602, 0, 0}
	if len(lines) != len(ids) {
		t.Fatalf("got %d response lines, want %d", len(lines), len(ids))
	}
	for i, line := range lines {
		var rpc struct {
			JSONRPC string          `json:"jsonrpc"`
			ID      json.RawMessage `json:"id"`
			Result  json.RawMessage `json:"result"`
			Error   *rpcError       `json:"error"`
		}
		if err := json.Unmarshal([]byte(line), &rpc); err != nil {
			t.Fatalf("response %d: %v", i, err)
		}
		if string(rpc.ID) != ids[i] || rpc.JSONRPC != "2.0" {
			t.Errorf("response %d envelope: %+v", i, rpc)
		}
		if errors[i] != 0 {
			if rpc.Error == nil || rpc.Error.Code != errors[i] || rpc.Result != nil {
				t.Errorf("response %d = %s, want error %d", i, line, errors[i])
			}
			continue
		}
		if rpc.Error != nil || rpc.Result == nil {
			t.Fatalf("response %d = %s, want a result", i, line)
		}
		switch ids[i] {
		case `"init"`, "7":
			if !strings.Contains(string(rpc.Result), `"protocolVersion":"2024-11-05"`) ||
				!strings.Contains(string(rpc.Result), `"version":"dev"`) ||
				!strings.Contains(string(rpc.Result), `"tools":{}`) {
				t.Errorf("bad initialization: %s", rpc.Result)
			}
		case "3":
			var list struct {
				Tools []toolDefinition `json:"tools"`
			}
			if err := json.Unmarshal(rpc.Result, &list); err != nil {
				t.Fatal(err)
			}
			var names []string
			for _, tool := range list.Tools {
				names = append(names, tool.Name)
				if tool.InputSchema["type"] != "object" || tool.InputSchema["properties"] == nil {
					t.Errorf("invalid schema for %s: %v", tool.Name, tool.InputSchema)
				}
			}
			want := []string{"search_components", "get_component_guide", "get_component_api", "get_component_example", "list_theme_tokens"}
			if !slices.Equal(names, want) {
				t.Errorf("tools = %v, want %v", names, want)
			}
		case "8":
			var result toolResult
			if err := json.Unmarshal(rpc.Result, &result); err != nil {
				t.Fatal(err)
			}
			if result.IsError || len(result.Content) != 1 ||
				!strings.Contains(result.Content[0].Text, "#components/Button-01") ||
				!strings.Contains(result.Content[0].Text, "button.Button(") {
				t.Errorf("example: %+v", result)
			}
		}
	}
}

func TestToolArguments(t *testing.T) {
	for _, tc := range []struct{ name, args string }{
		{"search_components", "{}"},
		{"search_components", `{"query":"  "}`},
		{"search_components", `{"query":5}`},
		{"search_components", `{"query":"button","limit":0}`},
		{"search_components", `{"query":"button","limit":51}`},
		{"search_components", `{"query":"button","limit":1.5}`},
		{"search_components", `{"query":"button","limit":null}`},
		{"search_components", `{"query":"button","sort":true}`},
		{"get_component_guide", "{}"},
		{"get_component_guide", `{"target":""}`},
		{"get_component_guide", `{"target":"   "}`},
		{"get_component_guide", `{"target":"button","extra":true}`},
		{"get_component_api", `{"pkg":"ui/../internal"}`},
		{"get_component_api", `{"pkg":"/ui/button"}`},
		{"get_component_api", "{}"},
		{"get_component_example", `{"target":""}`},
		{"list_theme_tokens", `{"section":"unknown"}`},
		{"list_theme_tokens", "null"},
	} {
		t.Run(tc.name+tc.args, func(t *testing.T) {
			_, err := new(server).callTool(tc.name, json.RawMessage(tc.args))
			if err == nil || err.Code != -32602 {
				t.Errorf("got error %+v, want invalid params", err)
			}
		})
	}
}

func TestSearchComponents(t *testing.T) {
	source := checkout(t)
	catalog := sharedCheckoutCatalog(t)
	for _, tc := range []struct{ query, group, code, pkg, topic, guide string }{
		{"button-01", "", "Button-01", "ui/button", "button", "button"},
		{"Text Button", "Actions & Navigation", "Button-01", "ui/button", "button", "button"},
		{"文字按钮", "操作与导航", "Button-01", "ui/button", "button", "button"},
		{"Toolbar & Model Selector", "AI Conversation", "Composer-04", "x/composer", "composer", "composer"},
		{"Calendar-01", "Selection & Date", "Calendar-01", "ui/calendar", "calendar", "calendar"},
		{"Sidebar-10", "", "Sidebar-10", "x/sidebar", "project-navigation", "project-navigation"},
		{"#components/Sidebar-09", "", "Sidebar-09", "x/sidebar", "sidebar", "sidebar"},
		{"Connected Icon Sidebar", "Actions & Navigation", "Sidebar-09", "x/sidebar", "sidebar", "sidebar"},
		{"图标树线侧栏", "操作与导航", "Sidebar-09", "x/sidebar", "sidebar", "sidebar"},
		{"selectable rich paragraphs", "", "Annotation-04", "ui/annotation", "text-annotation", "annotation"},
		{"ui/heatmap", "", "ActivityHeatmap-01", "ui/heatmap", "activity-heatmap", "heatmap"},
		{"thread-info", "", "ThreadPanel-01", "x/threadpanel", "thread-info", "thread-info"},
		{"Inspect thread context", "", "ThreadPanel-01", "x/threadpanel", "thread-info", "thread-info"},
		{"ChangesPanel-01", "", "ChangesPanel-01", "x/changespanel", "changes-panel", "changes-panel"},
		{"ModelPicker-01", "", "ModelPicker-01", "x/modelpicker", "model-selector", "model-selector"},
		{"FilePanel-01", "", "FilePanel-01", "x/filepanel", "file-panel", "file-panel"},
	} {
		t.Run(tc.query, func(t *testing.T) {
			hits := catalog.search(searchArguments{Query: tc.query, Group: tc.group, Limit: 1})
			if len(hits) != 1 || hits[0].Code != tc.code || hits[0].Package != tc.pkg || hits[0].Topic != tc.topic || hits[0].Guide != tc.guide {
				t.Fatalf("search results = %+v, want %s in %s (guide %s)", hits, tc.code, tc.topic, tc.guide)
			}
			hit := hits[0]
			if info, err := fs.Stat(source, hit.DocPath); err != nil || info.IsDir() {
				t.Fatalf("unreadable form reference %q: %v", hit.DocPath, err)
			}
			if tc.pkg != "" && hit.DocPath != tc.pkg+"/doc.go" || tc.pkg == "" && !strings.HasPrefix(hit.DocPath, "internal/gallery/") {
				t.Errorf("unexpected reference for %s: %s", tc.code, hit.DocPath)
			}
		})
	}
	for _, tc := range []struct {
		args string
		want int
	}{
		{`{"query":"Actions & Navigation"}`, 15},
		{`{"query":"Actions & Navigation","limit":50}`, 50},
		{`{"query":"Button-01","group":"Reading & Developer"}`, 0},
		{`{"query":"no-such-form"}`, 0},
	} {
		var got []form
		readToolResult(t, source, "search_components", tc.args, &got)
		if len(got) != tc.want || got == nil {
			t.Errorf("%s returned %d matches, want %d", tc.args, len(got), tc.want)
		}
	}
}

func TestSearchComponentsCopiedReferences(t *testing.T) {
	source := checkout(t)
	for _, tc := range []struct {
		query, group string
		limit        int
		codes        []string
	}{
		{"\x60contextmeter-02\x60", "", 5, []string{"ContextMeter-02"}},
		{"Compare ContextMeter-02 and Button-01, ContextMeter-02.", "", 5, []string{"ContextMeter-02", "Button-01"}},
		{"看ContextMeter-02、Button-01", "操作与导航", 5, []string{"Button-01"}},
		{"See ContextMeter-02 and Button-01", "", 1, []string{"ContextMeter-02"}},
		{"[Context](https://gallery.example.test/?font=system#components/ContextMeter-02?q=Button-01)", "", 5, []string{"ContextMeter-02"}},
		{"https://commit.preview.example.test/#components/Button-01", "", 5, []string{"Button-01"}},
		{"https://commit.preview.example.test/#components/button", "", 5, nil},
		{"#components/86?next=ContextMeter-02", "", 5, nil},
		{"https://example.test/topics/ContextMeter-02?q=Button-01", "", 5, nil},
		{"http://gallery.example.test:8000/#components/ContextMeter-02", "", 5, []string{"ContextMeter-02"}},
		{"https://example.test/style/gallery/#components/ContextMeter-02", "", 5, []string{"ContextMeter-02"}},
		{"https://example.test/#notes/ContextMeter-02", "", 5, nil},
		{"#components?search=ContextMeter-02", "", 5, nil},
		{"ContextMeter-020", "", 5, nil},
	} {
		t.Run(tc.query, func(t *testing.T) {
			var hits []form
			readToolResult(t, source, "search_components", fmt.Sprintf(`{"query":%q,"group":%q,"limit":%d}`, tc.query, tc.group, tc.limit), &hits)
			var codes []string
			for _, hit := range hits {
				codes = append(codes, hit.Code)
			}
			if !slices.Equal(codes, tc.codes) {
				t.Fatalf("search codes = %v, want %v", codes, tc.codes)
			}
		})
	}
}

func TestSearchComponentDiscoveryAliases(t *testing.T) {
	source := checkout(t)
	for _, tc := range []struct{ query, group, first string }{
		{"拖拽网格", "", "ReorderList-07"},
		{"卡片排序", "", "ReorderList-07"},
		{"拖动标题", "", "ReorderList-06"},
		{"行内明细", "", "Table-04"},
		{"预估条", "", "CapacityBar-03"},
		{"header drag", "", "ReorderList-06"},
		{"行内展开", "", "Table-04"},
		{"数值条", "", "Table-03"},
		{"时间进度", "", "CapacityBar-02"},
		{"actual vs projected", "", "CapacityBar-03"},
		{"重置倒计时", "", "ReadingRow-05"},
		{"额度图例", "", "ReadingRow-06"},
		{"数值指标", "", "Statistic-01"},
		{"品牌图标", "", "Badge-05"},
		{"TileTint", "", "Badge-05"},
		{"表格自适应高度", "", "Table-04"},
		{"FitContent", "", "Table-04"},
		{"用量对比", "", "CapacityBar-03"},
		{"配额池", "", "QuotaPool-01"},
		{"笔记", "", "TextArea-01"},
		{"笔记编辑", "", "MarkdownEditor-01"},
		{"CoMboBoX", "", "Select-02"},
		{"combo  box", "", "Select-02"},
		{"组合框", "", "Select-02"},
		{"autocomplete", "", "Select-02"},
		{"自动补全", "", "Select-02"},
		{"下拉选择", "", "Select-01"},
		{"searchable select", "", "Select-02"},
		{"Select-08", "", "Select-08"},
		{"autocomplete ui/codeeditor", "", "CodeEditor-08"},
		{"code autocomplete", "", "CodeEditor-08"},
		{"代码补全", "", "CodeEditor-08"},
		{"tag autocomplete", "", "TagInput-02"},
		{"autocomplete", "阅读与开发", "CodeEditor-08"},
		{"autocomplete", "AI Conversation", "Composer-02"},
		{"combobox", "Reading & Developer", ""},
		{"combobox impossible-word", "", ""},
	} {
		t.Run(tc.query+"/"+tc.group, func(t *testing.T) {
			var hits []form
			readToolResult(t, source, "search_components", fmt.Sprintf(`{"query":%q,"group":%q}`, tc.query, tc.group), &hits)
			first := ""
			if len(hits) > 0 {
				first = hits[0].Code
			}
			if first != tc.first {
				t.Errorf("first match = %q, want %q", first, tc.first)
			}
			if tc.query == "下拉选择" {
				for _, code := range []string{"Select-02", "InputGroup-03"} {
					if !slices.ContainsFunc(hits, func(f form) bool { return f.Code == code }) {
						t.Errorf("missing %s", code)
					}
				}
			}
		})
	}
}

func TestComponentAPI(t *testing.T) {
	source := checkout(t)
	var button packageAPI
	readToolResult(t, source, "get_component_api", `{"pkg":"button"}`, &button)
	if !strings.Contains(button.Doc, "provides native action buttons") {
		t.Errorf("unexpected package doc %q", button.Doc)
	}
	expectDeclaration(t, button.Functions, "Button", "func Button[S ui.StringValue](label S, o Options) ui.Element")
	expectDeclaration(t, button.Types, "Options", "Style")
	primary := expectDeclaration(t, button.Constants, "Primary", "const Primary")
	if primary.Type != "Variant" || primary.Value != "iota" || primary.Iota == nil || *primary.Iota != 1 {
		t.Errorf("Primary enum context: %+v", primary)
	}

	var composer packageAPI
	readToolResult(t, source, "get_component_api", `{"pkg":"x/composer"}`, &composer)
	close := slices.IndexFunc(composer.Methods, func(d declaration) bool {
		return d.Name == "Close" && d.Receiver == "*State" && d.Signature == "func (s *State) Close()"
	})
	if close < 0 {
		t.Error("missing (*composer.State).Close")
	}

	var brands packageAPI
	readToolResult(t, source, "get_component_api", `{"pkg":"ui/icons/brands"}`, &brands)
	expectDeclaration(t, brands.Functions, "Codex", "func Codex(")
}

func TestAPISourceChangesAndTestFiles(t *testing.T) {
	source := fstest.MapFS{
		"ui/check/doc.go":        {Data: []byte("// Package check checks source.\npackage check\n")},
		"ui/check/check.go":      {Data: []byte("package check\ntype State struct { Name string; private bool }\nfunc Make[T any](value T) T { return value }")},
		"ui/check/check_test.go": {Data: []byte("package check_test\nfunc TestsOnly() {}")},
	}
	api, err := readPackageAPI(source, "ui/check")
	if err != nil {
		t.Fatal(err)
	}
	if got := expectDeclaration(t, api.Types, "State", "Name string").Signature; strings.Contains(got, "private") {
		t.Errorf("signature exposed internal field: %s", got)
	}
	if len(api.Functions) != 1 || api.Functions[0].Signature != "func Make[T any](value T) T" {
		t.Errorf("functions = %+v", api.Functions)
	}
	source["ui/check/check.go"] = &fstest.MapFile{Data: []byte("package check\nfunc Changed(argument int) {}")}
	api, err = readPackageAPI(source, "ui/check")
	if err != nil {
		t.Fatal(err)
	}
	expectDeclaration(t, api.Functions, "Changed", "func Changed(argument int)")
}

func TestComponentExamples(t *testing.T) {
	source := checkout(t)
	for _, target := range []string{"ui/button", "button", "button.md", modulePath + "/ui/button", "ui/button/doc.go"} {
		t.Run(target, func(t *testing.T) {
			var got componentExample
			readToolResult(t, source, "get_component_example", fmt.Sprintf(`{"target":%q}`, target), &got)
			if got.DocPath != "ui/button/doc.go" || !strings.Contains(got.Overview, "provides native action buttons") || len(got.Examples) < 2 ||
				got.Code != "" || len(got.Sources) == 0 ||
				!slices.Equal(got.GuidePaths, []string{"references/components/button.md", "references/components/toggle-group.md"}) ||
				!strings.Contains(strings.Join(got.Examples, "\n"), "button.Button(") {
				t.Errorf("example result: path=%s, guides=%v, overview=%q, examples=%d", got.DocPath, got.GuidePaths, got.Overview, len(got.Examples))
			}
		})
	}
	unknown, err := callTestTool(t, source, "get_component_example", `{"target":"../../README.md"}`)
	if err != nil || !unknown.(toolResult).IsError {
		t.Errorf("invalid target should return a tool error: %v, %v", unknown, err)
	}
}

func TestExamplesPreserveWholeCodeAndBoundOverview(t *testing.T) {
	purpose := strings.Repeat("漢", maxExampleOverview)
	first := strings.Repeat("界", maxExampleBytes/3)
	f := form{Guide: "sample", purpose: purpose, examples: []usageExample{{code: first}, {code: "next()"}}}
	guides := guideCatalog{
		bySlug: map[string]guideRecord{
			"sample": {doc: componentGuide{
				Slug:     "sample",
				Path:     "references/components/sample.md",
				Markdown: strings.Repeat("guide body ", 2000),
			}},
		},
	}
	got := f.example(publicPackages{}, guides)
	if !got.Truncated || !slices.Equal(got.Examples, []string{first}) ||
		!slices.Equal(got.GuidePaths, []string{"references/components/sample.md"}) ||
		len(got.Overview) > maxExampleOverview || !utf8.ValidString(got.Overview) {
		t.Errorf("overview bytes=%d, examples=%d, guides=%v, truncated=%v", len(got.Overview), len(got.Examples), got.GuidePaths, got.Truncated)
	}
}

func TestThemeContract(t *testing.T) {
	var result themeContract
	source := checkout(t)
	readToolResult(t, source, "list_theme_tokens", "{}", &result)
	if result.Tokens == nil || result.Appearances == nil || result.Syntax == nil {
		t.Fatalf("default did not return all sections: %+v", result)
	}
	expectDeclaration(t, result.Tokens.Types, "Tokens", "SurfaceTokens")
	expectDeclaration(t, result.Tokens.Types, "SurfaceTokens", "Canvas")
	expectDeclaration(t, result.Tokens.Types, "TextRole", "type TextRole")
	expectDeclaration(t, result.Tokens.Types, "TextStyle", "type TextStyle")
	expectDeclaration(t, result.Tokens.Types, "Recipes", "Panel")
	expectDeclaration(t, result.Tokens.Types, "Recipes", "PopupPanel")
	expectDeclaration(t, result.Tokens.Types, "RowSurface", "Fill")
	expectDeclaration(t, result.Tokens.Methods, "ValidFor", "func (r *Recipes) ValidFor(tok *Tokens) bool")
	expectDeclaration(t, result.Tokens.Methods, "SelectableRow", "func (r *Recipes) SelectableRow(")
	expectDeclaration(t, result.Tokens.Methods, "Attr", "func (t TypographyTokens) Attr(r TextRole) s.Attr")
	expectDeclaration(t, result.Tokens.Methods, "Attr", "func (ts TextStyle) Attr() s.Attr")
	expectDeclaration(t, result.Tokens.Functions, "TokensOf", "TokensOf() ui.Reader[*Tokens]")
	expectDeclaration(t, result.Tokens.Functions, "TextRoleStyle", "TextRoleStyle(role TextRole) s.Attr")
	expectDeclaration(t, result.Tokens.Functions, "ZoomLevels", "ZoomLevels() [5]float32")
	expectDeclaration(t, result.Tokens.Functions, "StepZoom", "StepZoom(current float32, dir int)")
	expectDeclaration(t, result.Appearances.Methods, "Tokens", "Tokens() Tokens")
	expectDeclaration(t, result.Appearances.Types, "AppearanceOptions", "ReduceMotion")
	expectDeclaration(t, result.Appearances.Types, "PresetID", "type PresetID")
	expectDeclaration(t, result.Appearances.Types, "PresetInfo", "type PresetInfo")
	expectDeclaration(t, result.Appearances.Types, "PanelMaterial", "type PanelMaterial")
	expectDeclaration(t, result.Appearances.Types, "RadiusStyle", "type RadiusStyle")
	expectDeclaration(t, result.Appearances.Types, "TypographyOptions", "type TypographyOptions")
	expectDeclaration(t, result.Appearances.Functions, "PresetsFor", "PresetsFor(mode AppearanceMode)")
	expectDeclaration(t, result.Appearances.Functions, "WithOptions", "WithOptions(opts ui.Reader[AppearanceOptions], build func()) ui.Element")
	expectDeclaration(t, result.Appearances.Functions, "WithReducedMotion", "WithReducedMotion(local ui.Reader[bool], build func()) ui.Element")
	expectDeclaration(t, result.Appearances.Constants, "AppearanceBlack", `"black"`)
	expectDeclaration(t, result.Appearances.Constants, "PanelTranslucent", "PanelTranslucent")
	expectDeclaration(t, result.Appearances.Constants, "RadiusSoft", "RadiusSoft")
	expectDeclaration(t, result.Syntax.Functions, "CodeStyles", "func CodeStyles() []CodeStyle")
	expectDeclaration(t, result.Syntax.Functions, "ResolveStyleFor", "ResolveStyleFor(style CodeStyle, preset theme.PresetID) CodeStyle")
	var styles []string
	for _, style := range result.Syntax.Styles {
		expectDeclaration(t, result.Syntax.Constants, style.Name, fmt.Sprintf("CodeStyle = %q", style.Value))
		styles = append(styles, style.Value)
		if style.Value != "mila" && len(style.Faces) != 2 {
			t.Errorf("missing light/dark faces for %s", style.Value)
		}
	}
	if want := []string{"mila", "classic", "catppuccin", "github", "tokyo-night", "dracula"}; !slices.Equal(styles, want) {
		t.Errorf("styles = %v, want %v", styles, want)
	}
	for _, section := range []string{"tokens", "appearances", "syntax"} {
		var picked map[string]json.RawMessage
		readToolResult(t, source, "list_theme_tokens", fmt.Sprintf(`{"section":%q}`, section), &picked)
		if len(picked) != 1 || picked[section] == nil {
			t.Errorf("%s returned keys %v", section, sortedKeys(picked))
		}
	}
}

func TestThemeContractTracksSyntaxSources(t *testing.T) {
	source := fstest.MapFS{
		"ui/codeblock/theme.go": {Data: []byte(`package codeblock
type CodeStyle string
const CodeStylePaper CodeStyle = "paper"
const CodeStyleInk CodeStyle = "ink"
func CodeStyles() []CodeStyle
`)},
		"internal/uikernel/codeblockcore/palettes.go": {Data: []byte(`package codeblockcore
type Style string
const first Style = "paper"
const second Style = "ink"
func BuiltInStyles() [2]Style { return [2]Style{second, first} }
func syntaxPaletteFor(style Style, dark bool) *palette {
	switch style {
	case second:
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
	if len(got.Styles) != 2 || got.Styles[0].Name != "CodeStyleInk" || got.Styles[1].Name != "CodeStylePaper" ||
		!slices.Equal(got.Styles[0].Faces, []string{"night", "day"}) || len(got.Styles[1].Faces) != 0 {
		t.Fatalf("unexpected syntax style order or faces: %+v", got.Styles)
	}
	file := source["ui/codeblock/theme.go"]
	file.Data = bytes.Replace(file.Data, []byte(`"ink"`), []byte(`"print"`), 1)
	if _, err := readSyntaxAPI(source); err == nil {
		t.Fatal("expected an error for a palette with no matching public style")
	}
}

func TestThemeContractCoversAllUIThemeExports(t *testing.T) {
	source := checkout(t)
	full, err := readPackageAPI(source, "ui/theme")
	if err != nil {
		t.Fatal(err)
	}
	var result themeContract
	readToolResult(t, source, "list_theme_tokens", `{"section":"all"}`, &result)
	if result.Tokens == nil || result.Appearances == nil {
		t.Fatalf("missing tokens or appearances section: %+v", result)
	}

	checkGroup := func(kind string, want, tokDecls, appDecls []declaration) {
		t.Helper()
		key := func(d declaration) string {
			if d.Receiver != "" {
				return d.Receiver + "." + d.Name
			}
			return d.Name
		}
		tokSet := make(map[string]bool, len(tokDecls))
		for _, d := range tokDecls {
			tokSet[key(d)] = true
		}
		appSet := make(map[string]bool, len(appDecls))
		for _, d := range appDecls {
			k := key(d)
			if tokSet[k] {
				t.Errorf("ui/theme %s %s appears in both tokens and appearances", kind, k)
			}
			appSet[k] = true
		}
		for _, d := range want {
			k := key(d)
			if !tokSet[k] && !appSet[k] {
				t.Errorf("ui/theme %s %s is missing from list_theme_tokens", kind, k)
			}
		}
	}

	checkGroup("type", full.Types, result.Tokens.Types, result.Appearances.Types)
	checkGroup("function", full.Functions, result.Tokens.Functions, result.Appearances.Functions)
	checkGroup("method", full.Methods, result.Tokens.Methods, result.Appearances.Methods)
	checkGroup("constant", full.Constants, result.Tokens.Constants, result.Appearances.Constants)
	checkGroup("variable", full.Variables, result.Tokens.Variables, result.Appearances.Variables)
}

func TestFindRoot(t *testing.T) {
	t.Setenv("GOWORK", "off")
	dir := t.TempDir()
	root := filepath.Join(dir, "checkout")
	nested := filepath.Join(root, "cmd", "mila-ui-mcp")
	if err := os.MkdirAll(nested, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "go.mod"), []byte("module "+modulePath+"\n"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ explicit, cwd, executable string }{
		{root, dir, ""},
		{"", nested, ""},
		{"", dir, filepath.Join(nested, "mila-ui-mcp")},
	} {
		got, version, err := findRoot(tc.explicit, tc.cwd, tc.executable)
		if err != nil || got != root || version != "dev" {
			t.Errorf("findRoot(%+v) = %q, %v, want %s", tc, got, err, root)
		}
	}
	if _, _, err := findRoot("", dir, ""); err == nil || !strings.Contains(err.Error(), "--root") {
		t.Errorf("invalid root yielded %v", err)
	}
}

func callTestTool(t *testing.T, source fs.FS, name, args string) (any, *rpcError) {
	t.Helper()
	s := server{source: source}
	if _, ok := source.(checkoutFS); ok {
		switch name {
		case "search_components", "get_component_guide", "get_component_example":
			s.catalog = sharedCheckoutCache(t)
		}
	}
	return s.callTool(name, json.RawMessage(args))
}

func readToolResult(t *testing.T, source fs.FS, name, args string, into any) {
	t.Helper()
	raw, rpcErr := callTestTool(t, source, name, args)
	if rpcErr != nil {
		t.Fatalf("%s RPC error: %+v", name, rpcErr)
	}
	result := raw.(toolResult)
	if result.IsError || len(result.Content) != 1 {
		t.Fatalf("%s tool error: %+v", name, result)
	}
	if err := json.Unmarshal([]byte(result.Content[0].Text), into); err != nil {
		t.Fatalf("%s decode result: %v", name, err)
	}
}

func expectDeclaration(t *testing.T, declarations []declaration, name, signature string) declaration {
	t.Helper()
	for _, decl := range declarations {
		if decl.Name == name && strings.Contains(decl.Signature, signature) {
			return decl
		}
	}
	t.Fatalf("missing %s declaration containing %q", name, signature)
	return declaration{}
}

func TestStdioOversizedLines(t *testing.T) {
	const ping = `{"jsonrpc":"2.0","id":3,"method":"ping"}`
	for _, tc := range []struct {
		input   string
		replies int
	}{
		{strings.Repeat(" ", 1<<20) + "\n" + ping, 1},
		{strings.Repeat("x", 2<<20) + "\n" + ping, 2},
		{strings.Repeat("x", 2<<20), 1},
	} {
		var out bytes.Buffer
		if err := serve(strings.NewReader(tc.input), &out, nil, "dev"); err != nil {
			t.Fatal(err)
		}
		if bytes.Count(out.Bytes(), []byte("\n")) != tc.replies || strings.HasSuffix(tc.input, ping) != strings.Contains(out.String(), `"id":3`) || strings.HasPrefix(tc.input, "x") != strings.Contains(out.String(), `"code":-32700`) {
			t.Errorf("unexpected output %s", out.String())
		}
	}
}

func TestToolArgumentSpelling(t *testing.T) {
	s := server{source: sampleCatalog()}
	for _, args := range []string{`{"QUERY":"Sample"}`, `{"query":"Sample","QUERY":"other"}`} {
		if _, err := s.callTool("search_components", json.RawMessage(args)); err == nil || err.Code != -32602 {
			t.Errorf("%s: got %v", args, err)
		}
	}
}

func TestSyntaxReturnValues(t *testing.T) {
	f, err := parser.ParseFile(token.NewFileSet(), "styles.go", `package styles
func styles() []style { _=func()[]style{return []style{extra}}; return []style{classic} }
func faces() *face {switch theme {case classic: log(&extra); if dark{return &night}; return &day;default:return nil}}
`, 0)
	if err != nil {
		t.Fatal(err)
	}
	if got := codeStyleOrder(f.Decls[0].(*ast.FuncDecl).Body); !slices.Equal(got, []string{"classic"}) {
		t.Errorf("styles: %v", got)
	}
	if got := syntaxFaces(f.Decls[1].(*ast.FuncDecl).Body); !slices.Equal(got["classic"], []string{"night", "day"}) {
		t.Errorf("faces: %v", got)
	}
}

func TestProjectModuleFile(t *testing.T) {
	t.Setenv("GOWORK", "off")
	dir := t.TempDir()
	for _, name := range []string{"stable", "dev"} {
		root := filepath.Join(dir, name)
		if err := os.Mkdir(root, 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, "go.mod"), []byte("module "+modulePath+"\n"), 0600); err != nil {
			t.Fatal(err)
		}
		file := "go.mod"
		if name == "dev" {
			file = "go.dev.mod"
		}
		mod := "module example.org/app\n\nrequire " + modulePath + " v0.1.0\nreplace " + modulePath + " => ./" + name + "\n"
		if err := os.WriteFile(filepath.Join(dir, file), []byte(mod), 0600); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("GOFLAGS", "-e -modfile=go.dev.mod -f={{.Path}}")
	if root, _, err := findRoot("", dir, ""); err != nil || root != filepath.Join(dir, "dev") {
		t.Errorf("selected %q, err %v", root, err)
	}
	t.Setenv("GOFLAGS", "-modfile=missing.mod")
	if root, _, err := findRoot("", dir, filepath.Join(dir, "stable", "mila-ui-mcp")); err == nil {
		t.Errorf("ignored missing modfile and selected %q", root)
	}
}

func TestOfflineProjectSelection(t *testing.T) {
	dir := t.TempDir()
	checkout := filepath.Join(dir, "checkout")
	app := filepath.Join(dir, "app")
	for _, p := range []string{checkout, app} {
		if err := os.Mkdir(p, 0700); err != nil {
			t.Fatal(err)
		}
	}
	write := func(path, body string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write(filepath.Join(checkout, "go.mod"), "module "+modulePath+"\n\ngo 1.24\n")
	t.Setenv("GOMODCACHE", filepath.Join(dir, "cache"))
	t.Setenv("GOWORK", "off")
	t.Setenv("GOFLAGS", "")
	exe := filepath.Join(checkout, "mila-ui-mcp")
	for _, mode := range []string{"unrelated", "unrelated-work", "flags", "work", "missing", "local-work", "vendor"} {
		t.Run(mode, func(t *testing.T) {
			dep := modulePath
			switch mode {
			case "flags":
				t.Setenv("GOFLAGS", "-f={{.Path}} -versions -e")
				fallthrough
			case "unrelated", "unrelated-work":
				dep = "example.org/other"
			case "vendor":
				if err := os.MkdirAll(filepath.Join(app, "vendor", modulePath, "ui/button"), 0700); err != nil {
					t.Fatal(err)
				}
				write(filepath.Join(app, "vendor/modules.txt"), "# "+modulePath+" v0.1.0\n## explicit; go 1.24\n"+modulePath+"/ui/button\n")
				t.Setenv("GOFLAGS", "-mod=vendor")
			}
			write(filepath.Join(app, "go.mod"), "module example.org/app\n\ngo 1.24\nrequire "+dep+" v0.1.0\n")
			if strings.HasSuffix(mode, "work") {
				work := filepath.Join(dir, "go.work")
				data := "go 1.24\nuse ./app\n"
				if mode == "local-work" {
					data += "use ./checkout\n"
				}
				write(work, data)
				t.Setenv("GOWORK", work)
			}
			got, _, err := findRoot("", app, exe)
			if dep != modulePath || mode == "local-work" {
				if err != nil || got != checkout {
					t.Fatalf("checkout %q, err %v", got, err)
				}
			} else if err == nil || !strings.Contains(err.Error(), "go mod download "+modulePath) || !strings.Contains(err.Error(), "--root") || strings.Contains(err.Error(), "GOPROXY") {
				t.Fatalf("root %q, missing download instructions: %v", got, err)
			}
		})
	}
}

func TestEscapeModuleString(t *testing.T) {
	for _, tc := range []struct{ in, want string }{
		{"github.com/mira-lake/mila-ui", "github.com/mira-lake/mila-ui"},
		{"github.com/Mira-Lake/Mila-UI", "github.com/!mira-!lake/!mila-!u!i"},
		{"v0.2.1-RC1", "v0.2.1-!r!c1"},
		{"", ""},
	} {
		if got := escapeModuleString(tc.in); got != tc.want {
			t.Errorf("escapeModuleString(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestFindRootBuildInfoFallback(t *testing.T) {
	t.Setenv("GOWORK", "off")
	t.Setenv("GOFLAGS", "")
	dir := t.TempDir()
	cache := filepath.Join(dir, "modcache")
	emptyCwd := filepath.Join(dir, "empty")
	if err := os.MkdirAll(emptyCwd, 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GOMODCACHE", cache)

	writeMod := func(root string) {
		t.Helper()
		if err := os.MkdirAll(root, 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, "go.mod"), []byte("module "+modulePath+"\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	cachedV2 := filepath.Join(cache, filepath.FromSlash(modulePath+"@v0.2.1"))
	writeMod(cachedV2)

	t.Run("main-module-hit", func(t *testing.T) {
		read := func() (*debug.BuildInfo, bool) {
			return &debug.BuildInfo{Main: debug.Module{Path: modulePath, Version: "v0.2.1"}}, true
		}
		got, ver, err := findRootWithBuildInfo("", emptyCwd, "", read)
		if err != nil || got != cachedV2 || ver != "v0.2.1" {
			t.Fatalf("got (%q, %q, %v), want (%q, %q, nil)", got, ver, err, cachedV2, "v0.2.1")
		}
	})

	t.Run("deps-module-hit", func(t *testing.T) {
		read := func() (*debug.BuildInfo, bool) {
			return &debug.BuildInfo{
				Main: debug.Module{Path: "example.org/wrapper", Version: "v1.0.0"},
				Deps: []*debug.Module{{Path: modulePath, Version: "v0.2.1"}},
			}, true
		}
		got, ver, err := findRootWithBuildInfo("", emptyCwd, "", read)
		if err != nil || got != cachedV2 || ver != "v0.2.1" {
			t.Fatalf("got (%q, %q, %v), want (%q, %q, nil)", got, ver, err, cachedV2, "v0.2.1")
		}
	})

	t.Run("uppercase-escaped-replace", func(t *testing.T) {
		upperCache := filepath.Join(cache, filepath.FromSlash("github.com/!mira-!lake/!mila-!u!i@v0.2.1-!r!c1"))
		writeMod(upperCache)
		read := func() (*debug.BuildInfo, bool) {
			return &debug.BuildInfo{
				Main: debug.Module{
					Path:    modulePath,
					Version: "v0.2.1",
					Replace: &debug.Module{Path: "github.com/Mira-Lake/Mila-UI", Version: "v0.2.1-RC1"},
				},
			}, true
		}
		got, ver, err := findRootWithBuildInfo("", emptyCwd, "", read)
		if err != nil || got != upperCache || ver != "v0.2.1-RC1" {
			t.Fatalf("got (%q, %q, %v), want (%q, %q, nil)", got, ver, err, upperCache, "v0.2.1-RC1")
		}
	})

	for _, skipVer := range []string{"", "(devel)"} {
		t.Run("skip-"+skipVer, func(t *testing.T) {
			read := func() (*debug.BuildInfo, bool) {
				return &debug.BuildInfo{Main: debug.Module{Path: modulePath, Version: skipVer}}, true
			}
			if got, ver, err := findRootWithBuildInfo("", emptyCwd, "", read); err == nil || !strings.Contains(err.Error(), "--root") {
				t.Fatalf("version %q yielded (%q, %q, %v), want --root error", skipVer, got, ver, err)
			}
		})
	}

	t.Run("missing-cache-dir", func(t *testing.T) {
		read := func() (*debug.BuildInfo, bool) {
			return &debug.BuildInfo{Main: debug.Module{Path: modulePath, Version: "v0.9.9"}}, true
		}
		if got, ver, err := findRootWithBuildInfo("", emptyCwd, "", read); err == nil || !strings.Contains(err.Error(), "--root") {
			t.Fatalf("missing cache yielded (%q, %q, %v), want --root error", got, ver, err)
		}
	})

	t.Run("project-pin-precedence", func(t *testing.T) {
		projectDir := filepath.Join(dir, "consumer")
		pinnedRoot := filepath.Join(dir, "pinned")
		writeMod(pinnedRoot)
		if err := os.MkdirAll(projectDir, 0o700); err != nil {
			t.Fatal(err)
		}
		mod := "module example.org/app\n\ngo 1.24\nrequire " + modulePath + " v0.1.0\nreplace " + modulePath + " => ../pinned\n"
		if err := os.WriteFile(filepath.Join(projectDir, "go.mod"), []byte(mod), 0o600); err != nil {
			t.Fatal(err)
		}
		read := func() (*debug.BuildInfo, bool) {
			return &debug.BuildInfo{Main: debug.Module{Path: modulePath, Version: "v0.2.1"}}, true
		}
		got, ver, err := findRootWithBuildInfo("", projectDir, "", read)
		if err != nil || got != pinnedRoot || ver != "dev" {
			t.Fatalf("project pin lost to build info: got (%q, %q, %v), want (%q, dev, nil)", got, ver, err, pinnedRoot)
		}
	})

	t.Run("project-missing-go-no-fallback", func(t *testing.T) {
		projectDir := filepath.Join(dir, "consumer-missing-go")
		nestedDir := filepath.Join(projectDir, "sub")
		if err := os.MkdirAll(nestedDir, 0o700); err != nil {
			t.Fatal(err)
		}
		mod := "module example.org/app\n\ngo 1.24\nrequire " + modulePath + " v0.1.1\n"
		if err := os.WriteFile(filepath.Join(projectDir, "go.mod"), []byte(mod), 0o600); err != nil {
			t.Fatal(err)
		}
		t.Setenv("PATH", filepath.Join(dir, "no-such-bin"))
		read := func() (*debug.BuildInfo, bool) {
			return &debug.BuildInfo{Main: debug.Module{Path: modulePath, Version: "v0.2.1"}}, true
		}
		got, ver, err := findRootWithBuildInfo("", nestedDir, "", read)
		if err == nil || got != "" || ver != "" || !strings.Contains(err.Error(), "go list:") || !strings.Contains(err.Error(), "--root") {
			t.Fatalf("project with missing go unexpectedly fell back: got (%q, %q, %v)", got, ver, err)
		}
	})

	t.Run("explicit-gowork-missing-go-no-fallback", func(t *testing.T) {
		t.Setenv("GOWORK", filepath.Join(dir, "go.work"))
		t.Setenv("PATH", filepath.Join(dir, "no-such-bin"))
		read := func() (*debug.BuildInfo, bool) {
			return &debug.BuildInfo{Main: debug.Module{Path: modulePath, Version: "v0.2.1"}}, true
		}
		got, ver, err := findRootWithBuildInfo("", emptyCwd, "", read)
		if err == nil || got != "" || ver != "" || !strings.Contains(err.Error(), "go list:") || !strings.Contains(err.Error(), "--root") {
			t.Fatalf("explicit GOWORK with missing go unexpectedly fell back: got (%q, %q, %v)", got, ver, err)
		}
	})

	t.Run("no-project-missing-go-uses-gopath", func(t *testing.T) {
		gopath := filepath.Join(dir, "gopath")
		gopathMod := filepath.Join(gopath, "pkg", "mod", filepath.FromSlash(modulePath+"@v0.2.1"))
		writeMod(gopathMod)
		t.Setenv("PATH", filepath.Join(dir, "no-such-bin"))
		t.Setenv("GOMODCACHE", "")
		t.Setenv("GOPATH", gopath)
		read := func() (*debug.BuildInfo, bool) {
			return &debug.BuildInfo{Main: debug.Module{Path: modulePath, Version: "v0.2.1"}}, true
		}
		got, ver, err := findRootWithBuildInfo("", emptyCwd, "", read)
		if err != nil || got != gopathMod || ver != "v0.2.1" {
			t.Fatalf("no-project missing go GOPATH fallback: got (%q, %q, %v), want (%q, v0.2.1, nil)", got, ver, err, gopathMod)
		}
	})

	t.Run("no-project-gowork-auto-missing-go-uses-gopath", func(t *testing.T) {
		gopath := filepath.Join(dir, "gopath-auto")
		gopathMod := filepath.Join(gopath, "pkg", "mod", filepath.FromSlash(modulePath+"@v0.2.1"))
		writeMod(gopathMod)
		t.Setenv("GOWORK", "auto")
		t.Setenv("PATH", filepath.Join(dir, "no-such-bin"))
		t.Setenv("GOMODCACHE", "")
		t.Setenv("GOPATH", gopath)
		read := func() (*debug.BuildInfo, bool) {
			return &debug.BuildInfo{Main: debug.Module{Path: modulePath, Version: "v0.2.1"}}, true
		}
		got, ver, err := findRootWithBuildInfo("", emptyCwd, "", read)
		if err != nil || got != gopathMod || ver != "v0.2.1" {
			t.Fatalf("no-project GOWORK=auto missing go GOPATH fallback: got (%q, %q, %v), want (%q, v0.2.1, nil)", got, ver, err, gopathMod)
		}
	})
}

func TestStandaloneCompiledBinaryColdStartInitialize(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping standalone module build test in short mode")
	}
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	repoRoot, _, err := findRoot("", cwd, "")
	if err != nil {
		t.Fatal(err)
	}

	const testVer = "v0.99.0"
	tmp := t.TempDir()
	proxyDir := filepath.Join(tmp, "proxy")
	modVerDir := filepath.Join(proxyDir, filepath.FromSlash(modulePath+"/@v"))
	if err := os.MkdirAll(modVerDir, 0o700); err != nil {
		t.Fatal(err)
	}
	goDirective := "go 1.27.3"
	if rawMod, err := os.ReadFile(filepath.Join(repoRoot, "go.mod")); err == nil {
		for line := range strings.Lines(string(rawMod)) {
			if fields := strings.Fields(line); len(fields) == 2 && fields[0] == "go" {
				goDirective = "go " + fields[1]
				break
			}
		}
	}
	modContent := "module " + modulePath + "\n\n" + goDirective + "\n"
	if err := os.WriteFile(filepath.Join(modVerDir, "list"), []byte(testVer+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(modVerDir, testVer+".info"), []byte(`{"Version":"`+testVer+`"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(modVerDir, testVer+".mod"), []byte(modContent), 0o600); err != nil {
		t.Fatal(err)
	}

	var zipBuf bytes.Buffer
	zw := zip.NewWriter(&zipBuf)
	addZipFile := func(rel string, data []byte) {
		t.Helper()
		w, err := zw.Create(modulePath + "@" + testVer + "/" + rel)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write(data); err != nil {
			t.Fatal(err)
		}
	}
	addZipFile("go.mod", []byte(modContent))
	for _, pattern := range []string{
		"cmd/mila-ui-mcp/*.go",
		"internal/catalogref/*.go",
		"cmd/mila-ui-mcp/gallery-snapshot.json",
		"cmd/mila-ui-mcp/gallery-examples.json",
		"ui/button/doc.go",
	} {
		matches, err := filepath.Glob(filepath.Join(repoRoot, filepath.FromSlash(pattern)))
		if err != nil {
			t.Fatal(err)
		}
		for _, match := range matches {
			if strings.HasSuffix(match, "_test.go") {
				continue
			}
			rel, err := filepath.Rel(repoRoot, match)
			if err != nil {
				t.Fatal(err)
			}
			data, err := os.ReadFile(match)
			if err != nil {
				t.Fatal(err)
			}
			addZipFile(filepath.ToSlash(rel), data)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(modVerDir, testVer+".zip"), zipBuf.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}

	emptyDir := filepath.Join(tmp, "empty")
	modCache := filepath.Join(tmp, "modcache")
	if err := os.MkdirAll(emptyDir, 0o700); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = filepath.WalkDir(modCache, func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				return nil
			}
			if d.IsDir() {
				_ = os.Chmod(p, 0o700)
			} else {
				_ = os.Chmod(p, 0o600)
			}
			return nil
		})
	})
	proxyURL := "file://" + filepath.ToSlash(proxyDir)
	if !strings.HasPrefix(proxyURL, "file:///") {
		proxyURL = "file:///" + filepath.ToSlash(proxyDir)
	}

	cmd := exec.Command("go", "run", modulePath+"/cmd/mila-ui-mcp@"+testVer)
	cmd.Dir = emptyDir
	cmd.Env = append(os.Environ(),
		"GOMODCACHE="+modCache,
		"GOWORK=off",
		"GOFLAGS=",
		"GOPROXY="+proxyURL,
		"GONOPROXY=none",
		"GOSUMDB=off",
		"GOTOOLCHAIN=local",
	)
	cmd.Stdin = strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2024-11-05","capabilities":{},"clientInfo":{"name":"test","version":"1"}}}` + "\n")
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		t.Fatalf("standalone cold start failed: %v\nstderr:\n%s\nstdout:\n%s", err, stderr.String(), stdout.String())
	}
	out := stdout.String()
	if !strings.Contains(out, `"name":"mila-ui-mcp"`) || !strings.Contains(out, `"version":"`+testVer+`"`) {
		t.Fatalf("unexpected initialize output: %s", out)
	}
}

func TestListThemeTokensDescriptionRecommendsSection(t *testing.T) {
	for _, def := range toolDefinitions {
		if def.Name == "list_theme_tokens" {
			for _, want := range []string{"section", "appearances", "syntax", "tokens"} {
				if !strings.Contains(def.Description, want) {
					t.Errorf("list_theme_tokens description missing %q: %q", want, def.Description)
				}
			}
			return
		}
	}
	t.Fatal("missing list_theme_tokens tool definition")
}
