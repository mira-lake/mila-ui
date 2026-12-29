package main

import (
	"io/fs"
	"strings"
	"testing"
	"testing/fstest"
)

func TestRegisteredGuideErrorScope(t *testing.T) {
	c := sharedCheckoutCatalog(t)
	data, err := fs.ReadFile(checkout(t), componentGuidesDir+"/settings.md")
	if err != nil {
		t.Fatal(err)
	}
	catalog := *c
	catalog.guides = buildGuideCatalog([]guideSourceFile{{name: "toggle.md", data: []byte("bad")}, {name: "settings.md", data: data}}, catalog.modules)
	if _, err := catalog.guide("ui/settings"); err != nil {
		t.Error(err)
	}
	if _, err := catalog.guide("ui/toggle"); err == nil {
		t.Error("missing toggle error")
	}
}

func TestGuideReadFailureRecovery(t *testing.T) {
	source := &catalogTestFS{MapFS: sampleCatalog(), reads: map[string]int{}}
	const file = componentGuidesDir + "/other.md"
	source.MapFS[file] = &fstest.MapFile{Data: []byte("---\npackages: [\"ui/other\"]\n---\n\n# Other (`ui/other`)\n")}
	s := server{source: source}
	for _, blocked := range []string{"", file, ""} {
		source.blocked = blocked
		for tool, args := range map[string]string{"search_components": `{"query":"Sample-01"}`, "get_component_example": `{"target":"Sample-01"}`, "get_component_guide": `{"target":"ui/sample"}`} {
			result, err := s.callTool(tool, []byte(args))
			if err != nil || result.(toolResult).IsError {
				t.Errorf("%s: %v %v", tool, result, err)
			}
		}
		result, err := s.callTool("get_component_guide", []byte(`{"target":"other"}`))
		if err != nil {
			t.Fatal(err)
		}
		got := result.(toolResult)
		if got.IsError != (blocked != "") || got.IsError && (!strings.Contains(got.Content[0].Text, "other.md") || !strings.Contains(got.Content[0].Text, fs.ErrPermission.Error())) {
			t.Errorf("blocked %q: %v", blocked, got)
		}
	}
}

type deniedDocFS struct{ fstest.MapFS }

func (f deniedDocFS) Stat(name string) (fs.FileInfo, error) {
	if name == "ui/sample/doc.go" {
		return nil, fs.ErrPermission
	}
	return f.MapFS.Stat(name)
}

func TestPackageProbeFailure(t *testing.T) {
	source := deniedDocFS{sampleCatalog()}
	source.MapFS["x/sample/doc.go"] = source.MapFS["ui/sample/doc.go"]
	s := server{source: source}
	for _, pkg := range []string{"sample", "ui/sample"} {
		result, err := s.callTool("get_component_api", []byte(`{"pkg":"`+pkg+`"}`))
		if err != nil {
			t.Fatal(err)
		}
		got := result.(toolResult)
		if !got.IsError || !strings.Contains(got.Content[0].Text, "ui/sample/doc.go") || !strings.Contains(got.Content[0].Text, fs.ErrPermission.Error()) {
			t.Errorf("%s: %v", pkg, got)
		}
	}
}

func TestSkillIndexRejectsUnreadableGuide(t *testing.T) {
	source := &catalogTestFS{MapFS: sampleCatalog(), reads: map[string]int{}, blocked: componentGuidesDir + "/sample.md"}
	var out strings.Builder
	err := writeSkillIndex(&out, source)
	if err == nil || !strings.Contains(err.Error(), "sample.md") || !strings.Contains(err.Error(), fs.ErrPermission.Error()) || out.Len() != 0 {
		t.Errorf("index wrote %d bytes with error %v", out.Len(), err)
	}
}
