package main

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
)

func TestFormExamplesComeFromGalleryDetails(t *testing.T) {
	source := checkout(t)
	for _, tc := range []struct {
		target, code, pkg, includes, excludes string
	}{
		{"button-01", "Button-01", "ui/button", "button.Button(", "pixelbutton.Button("},
		{"PixelButton-01", "PixelButton-01", "ui/pixelbutton", "pixelbutton.Button(", "button.Primary"},
		{"AutoSaveSwitch-01", "AutoSaveSwitch-01", "ui/settings", "settings.AutoSaveSwitch(", ""},
		{"NumberInput-01", "NumberInput-01", "ui/numberinput", "numberinput.NumberInput(", ""},
		{"Drawer-01", "Drawer-01", "ui/surface", "surface.DrawerRight", "surface.DrawerLeft"},
		{"Drawer-02", "Drawer-02", "ui/surface", "surface.DrawerLeft", "surface.DrawerRight"},
		{"DateRangePicker-02", "DateRangePicker-02", "ui/calendar", "calendar.DateRangePreset", "calendar.DatePicker("},
		{"ModelPicker-01", "ModelPicker-01", "x/modelpicker", "modelpicker.Picker(", ""},
		{"ModelPicker-02", "ModelPicker-02", "x/modelpicker", "modelpicker.BasicSlider(", ""},
		{"Composer-08", "Composer-08", "x/composer", "composer.Composer(", ""},
		{"CodeBlock-11", "CodeBlock-11", "ui/codeblock", "[3]codeblock.State", ""},
		{"Sidebar-10", "Sidebar-10", "x/sidebar", "sidebar.Sidebar(", ""},
		{"Sidebar-09", "Sidebar-09", "x/sidebar", "GuideRowHeight: 34", "session.StatusDot"},
		{"ChangesPanel-01", "ChangesPanel-01", "x/changespanel", "changespanel.Panel(", "threadpanel."},
		{"FilePanel-01", "FilePanel-01", "x/filepanel", "filepanel.Panel(", "threadpanel."},
		{"MarkdownReader-10", "MarkdownReader-10", "ui/markdown", "markdown.Reader(", ""},
		{"MarkdownReader-12", "MarkdownReader-12", "ui/markdown", "markdown.Reader(", ""},
		{"Icons-01", "Icons-01", "ui/icons", "icons.Morph(", ""},
		{"Dropzone-02", "Dropzone-02", "ui/dropzone", "dropzone.View(", ""},
		{"Annotation-06", "Annotation-06", "ui/annotation", "annotation.Reader(", ""},
		{"FloatInput-01", "FloatInput-01", "ui/floatinput", "floatinput.Input(", ""},
	} {
		t.Run(tc.target, func(t *testing.T) {
			var got componentExample
			readToolResult(t, source, "get_component_example", fmt.Sprintf(`{"target":%q}`, tc.target), &got)
			if got.Code != tc.code || got.GalleryPath != "#components/"+tc.code ||
				got.DocPath != tc.pkg+"/doc.go" || got.AssetStatus != "" || len(got.Sources) < 2 {
				t.Fatalf("unexpected form identity: %+v", got)
			}
			code := strings.Join(got.Examples, "\n")
			if !strings.Contains(code, tc.includes) || tc.excludes != "" && strings.Contains(code, tc.excludes) {
				t.Errorf("expected %q and excluded %q in %s", tc.includes, tc.excludes, code)
			}
			if tc.code == "Sidebar-10" && (len(code) <= 8000 || !strings.Contains(code, "OnSelect: navigateOriginalDestination")) {
				t.Error("long Gallery composition should be returned intact")
			}
			if tc.code == "DateRangePicker-02" {
				registration := got.Sources[0]
				data, err := fs.ReadFile(source, registration.Path)
				if err != nil {
					t.Fatal(err)
				}
				if !strings.Contains(strings.Split(string(data), "\n")[registration.Line-1], "calendarCatalogEntry(12)") {
					t.Errorf("wrong range picker registration: %+v", registration)
				}
			}
		})
	}
}

func TestFormExamplesReturnSingleUsageSnippet(t *testing.T) {
	source := checkout(t)
	for _, tc := range []struct{ code, fragment string }{
		{"Select-02", "Query:       model.Query"},
		{"CodeEditor-08", "view.OnCompletion"},
	} {
		t.Run(tc.code, func(t *testing.T) {
			var got componentExample
			readToolResult(t, source, "get_component_example", fmt.Sprintf(`{"target":%q}`, tc.code), &got)
			if len(got.Examples) != 1 {
				t.Fatalf("got %d examples, want 1 clean usage snippet: %+v", len(got.Examples), got.Examples)
			}
			if strings.HasPrefix(got.Examples[0], "package ") || !strings.Contains(got.Examples[0], tc.fragment) {
				t.Fatalf("unexpected usage snippet for %s: %s", tc.code, got.Examples[0])
			}
			if tc.code == "Select-02" && (!strings.Contains(got.Examples[0], "model.Query") || !slices.Contains(got.Controls, "ui/picker.Select")) {
				t.Errorf("missing query signal or select control: %+v", got)
			}
		})
	}
}

func TestFormExamplesLinkToCompositionWithoutCopyCode(t *testing.T) {
	source := checkout(t)
	for _, tc := range []struct{ code, file, function string }{
		{"ToolCall-01", "tool_call_states.go", "renderToolCallStates"},
	} {
		t.Run(tc.code, func(t *testing.T) {
			var got componentExample
			readToolResult(t, source, "get_component_example", fmt.Sprintf(`{"target":%q}`, tc.code), &got)
			if got.AssetStatus != "" || len(got.Examples) == 0 || got.ExamplesFallback != "package" || got.GalleryPath != "#components/"+tc.code {
				t.Fatalf("unexpected composition fallback result: %+v", got)
			}
			if !strings.Contains(strings.Join(got.Examples, "\n"), "toolcall.ToolCall(") {
				t.Errorf("fallback examples missing toolcall usage: %v", got.Examples)
			}
			if !slices.ContainsFunc(got.Controls, func(control string) bool { return strings.HasPrefix(control, "x/toolcall.") }) {
				t.Errorf("missing toolcall control in %s: %v", tc.code, got.Controls)
			}
			if !slices.ContainsFunc(got.Sources, func(loc sourceLocation) bool {
				return loc.Kind == "composition" && loc.Path == "internal/gallery/"+tc.file && loc.Symbol == tc.function
			}) {
				t.Errorf("missing %s source: %+v", tc.function, got.Sources)
			}
		})
	}
}

func TestFormExamplesFallbackToPackage(t *testing.T) {
	source := checkout(t)
	for _, tc := range []struct{ code, pkg, snippet string }{
		{"Settings-01", "ui/settings", "settings."},
		{"Settings-02", "ui/settings", "settings."},
		{"FileTree-01", "ui/filetree", "filetree."},
		{"ToolCall-01", "x/toolcall", "toolcall.ToolCall("},
		{"ToolCall-08", "x/toolcall", "toolcall.Thinking("},
	} {
		t.Run("fallback/"+tc.code, func(t *testing.T) {
			var got componentExample
			readToolResult(t, source, "get_component_example", fmt.Sprintf(`{"target":%q}`, tc.code), &got)
			if got.Code != tc.code || got.Package != tc.pkg || got.AssetStatus != "" {
				t.Fatalf("unexpected identity for %s: %+v", tc.code, got)
			}
			if len(got.Examples) == 0 || got.ExamplesFallback != "package" {
				t.Fatalf("%s did not fall back to package examples: fallback=%q count=%d", tc.code, got.ExamplesFallback, len(got.Examples))
			}
			if !strings.Contains(strings.Join(got.Examples, "\n"), tc.snippet) {
				t.Errorf("%s fallback examples missing %q", tc.code, tc.snippet)
			}
		})
	}

	for _, code := range []string{"Table-01", "FileTree-02", "PixelButton-01"} {
		t.Run("inline/"+code, func(t *testing.T) {
			raw, rpcErr := callTestTool(t, source, "get_component_example", fmt.Sprintf(`{"target":%q}`, code))
			if rpcErr != nil {
				t.Fatalf("RPC error: %+v", rpcErr)
			}
			res := raw.(toolResult)
			if res.IsError || len(res.Content) != 1 {
				t.Fatalf("tool error: %+v", res)
			}
			if strings.Contains(res.Content[0].Text, `"examples_fallback"`) {
				t.Fatalf("%s unexpectedly set examples_fallback: %s", code, res.Content[0].Text)
			}
			var got componentExample
			if err := json.Unmarshal([]byte(res.Content[0].Text), &got); err != nil {
				t.Fatal(err)
			}
			if got.Code != code || len(got.Examples) == 0 || got.ExamplesFallback != "" {
				t.Fatalf("%s inline example mismatch: %+v", code, got)
			}
		})
	}

	t.Run("missing", func(t *testing.T) {
		raw, rpcErr := callTestTool(t, source, "get_component_example", `{"target":"DoesNotExist-99"}`)
		if rpcErr != nil || !raw.(toolResult).IsError {
			t.Fatalf("expected tool error for unknown target, got %+v, %+v", raw, rpcErr)
		}
	})
}

func TestPackageExampleFileFallbackTruncationAndLimit(t *testing.T) {
	t.Run("oversized-single-file-marks-truncated", func(t *testing.T) {
		source := sampleCatalog()
		source[galleryExamplesPath] = &fstest.MapFile{Data: []byte(`{"Sample-01":[]}`)}
		oversized := "package sampleexamples\nimport _ \"" + modulePath + "/ui/sample\"\n// " + strings.Repeat("x", maxExampleBytes+128) + "\n"
		source["examples/sample/big.go"] = &fstest.MapFile{Data: []byte(oversized)}

		var pkgGot componentExample
		readToolResult(t, source, "get_component_example", `{"target":"ui/sample"}`, &pkgGot)
		if len(pkgGot.Examples) != 0 || !pkgGot.Truncated {
			t.Fatalf("ui/sample oversized file: len=%d truncated=%v", len(pkgGot.Examples), pkgGot.Truncated)
		}

		var formGot componentExample
		readToolResult(t, source, "get_component_example", `{"target":"Sample-01"}`, &formGot)
		if len(formGot.Examples) != 0 || !formGot.Truncated || formGot.ExamplesFallback != "" {
			t.Fatalf("Sample-01 oversized fallback: len=%d truncated=%v fallback=%q", len(formGot.Examples), formGot.Truncated, formGot.ExamplesFallback)
		}
	})

	t.Run("more-than-five-files-capped-and-truncated", func(t *testing.T) {
		source := sampleCatalog()
		source[galleryExamplesPath] = &fstest.MapFile{Data: []byte(`{"Sample-01":[]}`)}
		for i := range 6 {
			name := fmt.Sprintf("examples/sample/ex%d.go", i)
			body := fmt.Sprintf("package sampleexamples\nimport _ %q\nfunc Ex%d() {}\n", modulePath+"/ui/sample", i)
			source[name] = &fstest.MapFile{Data: []byte(body)}
		}

		var pkgGot componentExample
		readToolResult(t, source, "get_component_example", `{"target":"ui/sample"}`, &pkgGot)
		if len(pkgGot.Examples) != maxPackageExamples || !pkgGot.Truncated {
			t.Fatalf("ui/sample >5 files: len=%d truncated=%v", len(pkgGot.Examples), pkgGot.Truncated)
		}

		var formGot componentExample
		readToolResult(t, source, "get_component_example", `{"target":"Sample-01"}`, &formGot)
		if len(formGot.Examples) != maxPackageExamples || !formGot.Truncated || formGot.ExamplesFallback != "package" {
			t.Fatalf("Sample-01 >5 files: len=%d truncated=%v fallback=%q", len(formGot.Examples), formGot.Truncated, formGot.ExamplesFallback)
		}
	})
}

func TestCustomRenderFormsIndexControlsAndRenderSource(t *testing.T) {
	catalog := sharedCheckoutCatalog(t)
	byCode := map[string]form{}
	for _, m := range catalog.modules {
		for _, f := range m.forms {
			byCode[f.Code] = f
		}
	}
	fileTree, ok := byCode["FileTree-01"]
	if !ok {
		t.Fatal("missing form FileTree-01")
	}
	if len(fileTree.Controls) == 0 {
		t.Errorf("FileTree-01 indexed zero controls (usedPackages=%v sources=%+v)", fileTree.usedPackages, fileTree.sources)
	}
	for _, code := range []string{
		"DesignFoundation-01", "FileTree-01", "Filter-01", "NotificationCenter-01",
		"Pagination-01", "Settings-01", "Settings-02", "Appearance-02",
		"TableOfContents-01", "ThreadPanel-01", "ToolCall-01", "ToolCall-02", "ToolCall-03", "ToolCall-04",
	} {
		f, ok := byCode[code]
		if !ok {
			t.Fatalf("missing form %s", code)
		}
		if !slices.ContainsFunc(f.sources, func(loc sourceLocation) bool { return loc.Kind == "render" }) {
			t.Errorf("%s missing render source location: %+v", code, f.sources)
		}
	}
}

func TestFormAssetCoversCurrentCatalog(t *testing.T) {
	source := checkout(t)
	catalog := sharedCheckoutCatalog(t)
	data, err := fs.ReadFile(source, galleryExamplesPath)
	if err != nil {
		t.Fatal(err)
	}
	var examples map[string][]string
	if err := json.Unmarshal(data, &examples); err != nil {
		t.Fatal(err)
	}
	lines := map[string][]string{}
	for _, module := range catalog.modules {
		for _, form := range module.forms {
			for _, file := range []string{form.DocPath, form.SourcePath} {
				if info, err := fs.Stat(source, file); !fs.ValidPath(file) || !strings.HasSuffix(file, ".go") || err != nil || info.IsDir() {
					t.Errorf("%s has invalid source reference %q: %v", form.Code, file, err)
				}
			}
			if form.assetStatus != "" {
				t.Errorf("%s: unexpected asset status %s", form.Code, form.assetStatus)
			}
			if _, ok := examples[form.Code]; !ok {
				t.Errorf("missing %s from Gallery usage asset", form.Code)
			}
			delete(examples, form.Code)
			if len(form.sources) < 2 || form.sources[0].Kind != "registration" || form.sources[0].Symbol != form.Code {
				t.Errorf("%s has no registered rendering source: %+v", form.Code, form.sources)
			}
			for _, loc := range form.sources {
				content, ok := lines[loc.Path]
				if !ok {
					data, err := fs.ReadFile(source, loc.Path)
					if err != nil {
						t.Fatal(err)
					}
					content = strings.Split(string(data), "\n")
					lines[loc.Path] = content
				}
				if loc.Line < 1 || loc.EndLine < loc.Line || loc.EndLine > len(content) {
					t.Errorf("%s invalid source range: %+v", form.Code, loc)
					continue
				}
				if loc.Kind == "registration" && !strings.Contains(content[loc.Line-1], form.Code) &&
					!strings.Contains(content[loc.Line-1], "catalogIdentity(") {
					t.Errorf("%s is not at its registration location: %+v", form.Code, loc)
				}
			}
		}
	}
	if len(examples) != 0 {
		t.Errorf("unregistered forms in usage asset: %v", sortedKeys(examples))
	}
}

func readTestExampleAsset(source fs.FS) exampleAsset {
	data, err := fs.ReadFile(source, galleryExamplesPath)
	if status := exampleAssetStatus(err); status != "" {
		return exampleAsset{status: status}
	}
	return exampleAsset{data: data}
}

func TestFormSourcesSurviveUnavailableAsset(t *testing.T) {
	f := form{Code: "PixelButton-01", sources: []sourceLocation{{Kind: "registration", Line: 1}}}
	for _, tc := range []struct {
		status string
		source fstest.MapFS
	}{
		{"missing", fstest.MapFS{}},
		{"unreadable", fstest.MapFS{galleryExamplesPath: {Data: []byte("{")}}},
		{"stale", fstest.MapFS{galleryExamplesPath: {Data: []byte(`{"Button-01":["button.Button()"]}`)}}},
	} {
		t.Run(tc.status, func(t *testing.T) {
			f.readUsage(&gallerySource{}, nil, publicPackages{}, readTestExampleAsset(tc.source).decode())
			got := f.example(publicPackages{}, guideCatalog{})
			if got.AssetStatus != tc.status || len(got.Examples) != 0 || !slices.Equal(got.Sources, f.sources) {
				t.Fatalf("unexpected fallback: %+v", got)
			}
		})
	}
}

// Exercise the source reader with exactly the files distributed for discovery.
func TestSourceOnlyComponentExamples(t *testing.T) {
	source := fstest.MapFS{}
	checkout := checkout(t)
	for _, pattern := range []string{
		"ui/*/*.go", "ui/icons/*/*.go", "x/*/*.go", "internal/gallery/*.go",
		"internal/gallery/locales/*.json", galleryExamplesPath,
	} {
		paths, err := fs.Glob(checkout, pattern)
		if err != nil {
			t.Fatal(err)
		}
		for _, name := range paths {
			if strings.HasSuffix(name, "_test.go") {
				continue
			}
			data, err := fs.ReadFile(checkout, name)
			if err != nil {
				t.Fatal(err)
			}
			source[name] = &fstest.MapFile{Data: data}
		}
	}

	var hits []form
	readToolResult(t, source, "search_components", `{"query":"thread-info","limit":1}`, &hits)
	if len(hits) != 1 || hits[0].Package != "x/threadpanel" || hits[0].Code != "ThreadPanel-01" ||
		!slices.Contains(hits[0].Controls, "x/threadpanel.Overview") {
		t.Fatalf("unexpected threadpanel form: %+v", hits)
	}
	catalog, err := readCatalog(source)
	if err != nil {
		t.Fatal(err)
	}
	for _, target := range []string{hits[0].Code, "thread-info.md", hits[0].SourcePath} {
		example, err := catalog.example(target)
		if err != nil || example.Code != hits[0].Code || example.Topic != hits[0].Topic || example.Package != "x/threadpanel" || example.DocPath != "x/threadpanel/doc.go" ||
			example.Overview == "" || len(example.Sources) < 2 || len(example.Examples) != 1 {
			t.Fatalf("%s: %+v, %v", target, example, err)
		}
	}
	brands, err := catalog.example("ui/icons/brands")
	if err != nil || brands.DocPath != "ui/icons/brands/doc.go" || len(brands.Examples) == 0 {
		t.Fatalf("nested package example: %+v, %v", brands, err)
	}
	for _, example := range brands.Examples {
		if !strings.Contains(example, "brands.") {
			t.Errorf("expected a brand mark usage in %q", example)
		}
	}
}

func TestExampleCallsUseTheGoImportAndItsScope(t *testing.T) {
	packages := checkoutPackages(t, "ui/button")
	const program = `package example
import (
	"github.com/egoist/mygo/ui"
	action "github.com/mira-lake/mila-ui/ui/button"
	button "example.org/button"
)
func draw() {
	action.Button("Apply", action.Options{})
	button.Button()
	{
		action := struct{ Button func() }{func() {}}
		action.Button()
	}
	ui.Text("action.Button(label, options)")
	// action.Button(label, options)
}`
	calls, _, _, _ := packages.exampleCalls(program)
	if !slices.Equal(calls, []controlCall{{"ui/button", "Button", true}}) {
		t.Fatalf("public calls in program = %+v", calls)
	}
}

func TestApprovalExamplesUnderToolCalls(t *testing.T) {
	catalog := sharedCheckoutCatalog(t)
	hits := catalog.search(searchArguments{Query: "x/approval", Limit: 15})
	for _, code := range []string{"Approval-01", "Approval-02", "Approval-03", "Approval-04"} {
		if !slices.ContainsFunc(hits, func(f form) bool {
			return f.Code == code && f.Module == "Tool Calls" && f.Package == "x/approval" && f.Guide == "approval" && f.Topic == "request-review"
		}) {
			t.Errorf("missing %s under Tool Calls for x/approval", code)
		}
	}
	example, err := catalog.example("x/approval")
	if err != nil || len(example.Examples) != 4 || example.Truncated {
		t.Fatalf("x/approval examples = %d, truncated = %v, error = %v", len(example.Examples), example.Truncated, err)
	}
}

func TestGallerySourceOnlyControls(t *testing.T) {
	c := sharedCheckoutCatalog(t)
	for _, tc := range []struct{ code, want, exclude, method string }{
		{"ToolCall-08", "x/toolcall.Thinking", "", "render"},
		{"Settings-01", "ui/settings.Nested", "ui/settings.SubNavLayout", "renderSectionsShowcase"},
		{"Settings-02", "ui/settings.SubNavLayout", "ui/settings.Nested", "renderSubNavShowcase"},
	} {
		ex, err := c.example(tc.code)
		if err != nil || !slices.Contains(ex.Controls, tc.want) || slices.Contains(ex.Controls, tc.exclude) || !slices.ContainsFunc(ex.Sources, func(loc sourceLocation) bool { return loc.Symbol == tc.method }) {
			t.Errorf("%s: %v controls %v sources %v", tc.code, err, ex.Controls, ex.Sources)
		}
	}
}

func TestGalleryMountWrappers(t *testing.T) {
	c := sharedCheckoutCatalog(t)
	hits := c.search(searchArguments{Query: "x/toolcall.Group", Limit: 15})
	if !slices.ContainsFunc(hits, func(f form) bool { return f.Code == "ToolCall-03" }) {
		t.Error("group search missed the execution group demo")
	}
	for _, code := range []string{"ToolCall-03", "ToolCall-06", "ToolCall-07"} {
		ex, err := c.example(code)
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Contains(ex.Controls, "x/toolcall.Group") || !slices.Contains(ex.Controls, "x/toolcall.ToolCall") {
			t.Errorf("%s: %v", code, ex.Controls)
		}
		for _, loc := range ex.Sources {
			if loc.Kind == "composition" && loc.Symbol == "" {
				t.Errorf("%s repeated inline callback at %v", code, loc)
			}
		}
	}
}

func TestRenderFactoryBranches(t *testing.T) {
	for _, tc := range []struct{ name, expr, body string }{
		{"else if", "factory(1)", `if index==0 {renderOther()} else if index==1 {renderSelected()} else {renderOther()}`},
		{"runtime choice", "factory(1)", `if active() {renderSelected()} else if index==0 {renderOther()} else {renderSelected()}`},
		{"runtime prefix", "factory(1)", `if strings.HasPrefix(s.locale, "zh") {renderSelected()}`},
		{"runtime suffix", "factory(1)", `if strings.HasSuffix("en", s.locale) {return}; renderSelected()`},
		{"runtime replacement", "factory(1)", `if strings.HasPrefix(strings.ReplaceAll(s.locale, "_", "-"), "zh") {renderSelected()}`},
		{"runtime fields", "factory(1)", `if len(strings.Fields(s.query)) == 0 {return}; renderSelected()`},
		{"runtime sprint", "factory(1)", `if fmt.Sprint(s.mode) == "compact" {renderSelected()}`},
		{"runtime sprintf", "factory(1)", `if fmt.Sprintf("%s", s.locale) == "zh" {renderSelected()}`},
		{"runtime translation", "factory(1)", `if galleryText("zh-Hans", s.key) != "" {renderSelected()}`},
		{"known prefix", "factory(1)", `if strings.HasPrefix("en", "zh") {renderOther()} else {renderSelected()}`},
		{"else return", "factory(1)", `if index==0 {renderOther()} else {renderSelected(); return}; renderOther()`},
		{"captured parameter", "outer(1)", `if index==1 {renderSelected()} else {renderOther()}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := sampleCatalog()
			file := source["internal/gallery/catalog.go"]
			data := string(file.Data)
			start, end := strings.Index(data, "{Code:"), strings.Index(data, "\n})")
			file.Data = []byte(data[:start] + `catalogIdentity("Sample-01","Sample",` + tc.expr + `),` + data[end:] + `
func renderSelected(){renderCard()}
func renderOther(){}
func factory(index int) CatalogEntry {
 return CatalogEntry{Name:"Sample",Topic:"sample",Guide:"sample",key:"sample",sourceFile:"catalog.go",customRender:func(){` + tc.body + `}}
}
func outer(index int) CatalogEntry {
 return wrapper(0, func(){` + tc.body + `})
}
func wrapper(index int, body func()) CatalogEntry {
 return CatalogEntry{Name:"Sample",Topic:"sample",Guide:"sample",key:"sample",sourceFile:"catalog.go",customRender:func(){body()}}
}`)
			ex := sampleRenderExample(t, source)
			if !slices.Equal(ex.Controls, []string{"ui/sample.Card"}) {
				t.Errorf("controls %v", ex.Controls)
			}
			var renderers []string
			for _, loc := range ex.Sources {
				if strings.HasPrefix(loc.Symbol, "render") {
					renderers = append(renderers, loc.Symbol)
				}
			}
			if !slices.Equal(renderers, []string{"renderSelected", "renderCard"}) {
				t.Errorf("traced %v", renderers)
			}
		})
	}
}

func TestForwardedRenderCallback(t *testing.T) {
	source := sampleCatalog()
	file := source["internal/gallery/catalog.go"]
	data := string(file.Data)
	start, end := strings.Index(data, "{Code:"), strings.Index(data, "\n})")
	file.Data = []byte(data[:start] + `catalogIdentity("Sample-01","Sample",factory(func(){renderCard()})),` + data[end:] + `
func factory(body func()) CatalogEntry {
 return CatalogEntry{Name:"Sample",Topic:"sample",Guide:"sample",key:"sample",sourceFile:"catalog.go",customRender:body}
}`)
	ex := sampleRenderExample(t, source)
	if !slices.Equal(ex.Controls, []string{"ui/sample.Card"}) {
		t.Errorf("controls %v", ex.Controls)
	}
}

func sampleRenderExample(t *testing.T, source fstest.MapFS) componentExample {
	t.Helper()
	source["ui/sample/doc.go"].Data = []byte("// Package sample renders views.\npackage sample\nimport \"github.com/egoist/mygo/ui\"\nfunc Card() ui.Element")
	source["internal/gallery/views.go"] = &fstest.MapFile{Data: []byte(`package gallery
import "github.com/mira-lake/mila-ui/ui/sample"
func renderCard(){sample.Card()}`)}
	source[galleryExamplesPath].Data = []byte(`{"Sample-01":[]}`)
	var ex componentExample
	readToolResult(t, source, "get_component_example", `{"target":"Sample-01"}`, &ex)
	return ex
}
