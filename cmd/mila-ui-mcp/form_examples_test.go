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
		target, code, doc, includes, excludes string
	}{
		{"button-01", "Button-01", "button", "button.Button(", "button.PixelButton("},
		{"Button-18", "Button-18", "button", "button.PixelButton(", "button.Button("},
		{"Drawer-01", "Drawer-01", "drawer", "surface.DrawerRight", "surface.DrawerLeft"},
		{"Drawer-02", "Drawer-02", "drawer", "surface.DrawerLeft", "surface.DrawerRight"},
		{"DateRangePicker-02", "DateRangePicker-02", "calendar", "calendar.DateRangePreset", "calendar.DatePicker(c,"},
		{"Composer-08", "Composer-08", "composer", "composer.Composer(", ""},
		{"CodeBlock-11", "CodeBlock-11", "code-block", "[3]codeblock.State", ""},
		{"ProjectNavigation-01", "ProjectNavigation-01", "project-navigation", "sidebar.Sidebar(", ""},
		{"Sidebar-09", "Sidebar-09", "sidebar", "GuideRowHeight: 34", "status.SessionStatusDot"},
	} {
		t.Run(tc.target, func(t *testing.T) {
			var got componentExample
			readToolResult(t, source, "get_component_example", fmt.Sprintf(`{"target":%q}`, tc.target), &got)
			if got.Code != tc.code || got.GalleryPath != "#components/"+tc.code ||
				got.DocPath != "docs/components/"+tc.doc+".md" || got.AssetStatus != "" || len(got.Sources) < 2 {
				t.Fatalf("unexpected form identity: %+v", got)
			}
			code := strings.Join(got.Examples, "\n")
			if !strings.Contains(code, tc.includes) || tc.excludes != "" && strings.Contains(code, tc.excludes) {
				t.Errorf("expected %q and excluded %q in %s", tc.includes, tc.excludes, code)
			}
			if tc.code == "ProjectNavigation-01" && (len(code) <= 8000 || !strings.Contains(code, "OnSelect: navigateOriginalDestination")) {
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

func TestFormExamplesIncludeTheCompletePrograms(t *testing.T) {
	source := checkout(t)
	for _, tc := range []struct{ code, filename, fragment string }{
		{"Select-02", "searchable-select", "Query: &model.Query"},
		{"CodeEditor-08", "code-completions", "view.OnCompletion"},
	} {
		t.Run(tc.code, func(t *testing.T) {
			data, err := fs.ReadFile(source, "internal/gallery/examples/"+tc.filename+"/main.go")
			if err != nil {
				t.Fatal(err)
			}
			var got componentExample
			readToolResult(t, source, "get_component_example", fmt.Sprintf(`{"target":%q}`, tc.code), &got)
			if !slices.Contains(got.Examples, string(data)) {
				t.Fatal("MCP did not return the complete program as copied by Gallery")
			}
			if !slices.ContainsFunc(got.Examples, func(example string) bool {
				return !strings.HasPrefix(example, "package ") && strings.Contains(example, tc.fragment)
			}) {
				t.Fatal("the settings-aware usage fragment is missing")
			}
		})
	}
}

func TestFormExamplesLinkToCompositionWithoutCopyCode(t *testing.T) {
	source := checkout(t)
	for _, tc := range []struct{ code, file, function string }{
		{"ToolCall-01", "tool_call_states.go", "renderToolCallStates"},
		{"ThreadInfo-01", "threadinfo.go", "renderThreadInfo"},
	} {
		t.Run(tc.code, func(t *testing.T) {
			var got componentExample
			readToolResult(t, source, "get_component_example", fmt.Sprintf(`{"target":%q}`, tc.code), &got)
			if got.AssetStatus != "" || len(got.Examples) != 0 || got.GalleryPath != "#components/"+tc.code {
				t.Fatalf("unexpected composition result: %+v", got)
			}
			if !slices.ContainsFunc(got.Sources, func(loc sourceLocation) bool {
				return loc.Kind == "composition" && loc.Path == "internal/gallery/"+tc.file && loc.Symbol == tc.function
			}) {
				t.Errorf("missing %s source: %+v", tc.function, got.Sources)
			}
		})
	}
}

func TestFormAssetCoversCurrentCatalog(t *testing.T) {
	source := checkout(t)
	catalog, err := readCatalog(source)
	if err != nil {
		t.Fatal(err)
	}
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

func TestFormSourcesSurviveUnavailableAsset(t *testing.T) {
	f := form{Code: "Button-18", sources: []sourceLocation{{Kind: "registration", Line: 1}}}
	for _, tc := range []struct {
		status string
		source fstest.MapFS
	}{
		{"missing", fstest.MapFS{}},
		{"unreadable", fstest.MapFS{galleryExamplesPath: {Data: []byte("{")}}},
		{"stale", fstest.MapFS{galleryExamplesPath: {Data: []byte(`{"Button-01":["button.Button()"]}`)}}},
	} {
		t.Run(tc.status, func(t *testing.T) {
			got := readFormExample(tc.source, f, "")
			if got.AssetStatus != tc.status || len(got.Examples) != 0 || !slices.Equal(got.Sources, f.sources) {
				t.Fatalf("unexpected fallback: %+v", got)
			}
		})
	}
}
