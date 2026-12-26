package main

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
)

func TestGetComponentGuideFromCheckout(t *testing.T) {
	source := checkout(t)
	buttonPkgs := []string{"ui/button", "ui/slideconfirm", "ui/undobutton", "ui/holdbutton", "ui/pixelbutton"}
	buttonHeading := "# Button (`ui/button`, `ui/slideconfirm`, `ui/undobutton`, `ui/holdbutton`, `ui/pixelbutton`)"
	for _, tc := range []struct {
		target      string
		slug        string
		pkgs        []string
		wantForms   []string
		wantHeading string
	}{
		{"HelpTip-01", "helptip", []string{"ui/helptip"}, []string{"HelpTip-01", "HelpTip-02", "HelpTip-03"}, "# HelpTip (`ui/helptip`)"},
		{"helptip", "helptip", []string{"ui/helptip"}, []string{"HelpTip-01", "HelpTip-02", "HelpTip-03"}, "# HelpTip (`ui/helptip`)"},
		{"ui/helptip", "helptip", []string{"ui/helptip"}, []string{"HelpTip-01", "HelpTip-02", "HelpTip-03"}, "# HelpTip (`ui/helptip`)"},
		{"Button-19", "button", buttonPkgs, []string{"Button-01", "Button-19", "ReversibleAction-01"}, buttonHeading},
		{"button-hold-archive", "button", buttonPkgs, []string{"Button-01", "Button-19", "ReversibleAction-01"}, buttonHeading},
		// A combined guide must be indexed under secondary packages too.
		{"ui/holdbutton", "button", buttonPkgs, []string{"Button-01", "Button-19", "ReversibleAction-01"}, buttonHeading},
		{"pixelbutton", "button", buttonPkgs, []string{"Button-01", "Button-19", "ReversibleAction-01"}, buttonHeading},
		{"button", "button", buttonPkgs, []string{"Button-01", "Button-19", "ReversibleAction-01"}, buttonHeading},
		{"Composer-07", "composer", []string{"x/composer"}, []string{"Composer-01", "Composer-07", "Composer-08"}, "# Composer (`x/composer`)"},
		{"composer", "composer", []string{"x/composer"}, []string{"Composer-01", "Composer-07", "Composer-08"}, "# Composer (`x/composer`)"},
		{"Keybindings-01", "keybindings-settings", []string{"ui/keybindings"}, []string{"Keybindings-01"}, "# Keybindings Settings (`ui/keybindings`)"},
		{"ui/keybindings", "keybindings-settings", []string{"ui/keybindings"}, []string{"Keybindings-01"}, "# Keybindings Settings (`ui/keybindings`)"},
		{"ThreadInfo-03", "changes-panel", []string{"x/changespanel"}, []string{"ThreadInfo-03"}, "# Changes Panel (`x/changespanel`)"},
		{"x/changespanel", "changes-panel", []string{"x/changespanel"}, []string{"ThreadInfo-03"}, "# Changes Panel (`x/changespanel`)"},
		{"ThreadInfo-05", "file-panel", []string{"x/filepanel"}, []string{"ThreadInfo-05"}, "# File Panel (`x/filepanel`)"},
		{"x/filepanel", "file-panel", []string{"x/filepanel"}, []string{"ThreadInfo-05"}, "# File Panel (`x/filepanel`)"},
		{"x/goal", "goal", []string{"x/goal"}, nil, "# Goal (`x/goal`)"},
		{"ModelSelector-01", "model-selector", []string{"x/modelpicker"}, []string{"ModelSelector-01", "ModelSelector-02", "ModelSelector-03"}, "# Model Selector (`x/modelpicker`)"},
		{"x/sessioncanvas", "session-canvas", []string{"x/sessioncanvas"}, nil, "# Session Canvas (`x/sessioncanvas`)"},
		{"ThreadInfo-01", "thread-info", []string{"x/threadpanel"}, []string{"ThreadInfo-01", "ThreadInfo-02", "ThreadInfo-04", "ThreadInfo-06"}, "# Session Panels (`x/threadpanel`)"},
	} {
		t.Run(tc.target, func(t *testing.T) {
			var got componentGuideResult
			readToolResult(t, source, "get_component_guide", fmt.Sprintf(`{"target":%q}`, tc.target), &got)
			if got.Target != tc.target || len(got.Guides) != 1 {
				t.Fatalf("unexpected guide result: %+v", got)
			}
			guide := got.Guides[0]
			if guide.Slug != tc.slug || guide.Path != "references/components/"+tc.slug+".md" {
				t.Errorf("unexpected guide identity: %+v", guide)
			}
			if !slices.Equal(guide.Packages, tc.pkgs) {
				t.Errorf("packages = %v, want %v", guide.Packages, tc.pkgs)
			}
			for _, formCode := range tc.wantForms {
				if !slices.Contains(guide.Forms, formCode) {
					t.Errorf("missing expected form %s in %v", formCode, guide.Forms)
				}
			}
			if strings.HasPrefix(guide.Markdown, "---") {
				t.Errorf("frontmatter was not stripped: %q", guide.Markdown[:min(len(guide.Markdown), 40)])
			}
			if !strings.HasPrefix(guide.Markdown, tc.wantHeading) {
				t.Errorf("markdown starts with %q, want %q", guide.Markdown[:min(len(guide.Markdown), 60)], tc.wantHeading)
			}
		})
	}

	// Verify multi-guide split-package lookups from the full live checkout.
	for _, tc := range []struct {
		target    string
		wantSlugs []string
	}{
		{"ui/button", []string{"button", "toggle-group"}},
		{"x/composer", []string{"composer"}},
		{"ui/slider", []string{"slider"}},
		{"ui/surface", []string{"dialog", "drawer", "surface"}},
	} {
		t.Run("split/"+tc.target, func(t *testing.T) {
			var got componentGuideResult
			readToolResult(t, source, "get_component_guide", fmt.Sprintf(`{"target":%q}`, tc.target), &got)
			var gotSlugs []string
			for _, g := range got.Guides {
				gotSlugs = append(gotSlugs, g.Slug)
			}
			if !slices.Equal(gotSlugs, tc.wantSlugs) {
				t.Fatalf("target %q slugs = %v, want %v", tc.target, gotSlugs, tc.wantSlugs)
			}
		})
	}

	// Verify form ID lookup for HelpTip-01 and Composer-07 as well.
	catalog := sharedCheckoutCatalog(t)
	for _, tc := range []struct{ code, slug string }{
		{"HelpTip-01", "helptip"},
		{"Composer-07", "composer"},
	} {
		id := catalog.byCode[strings.ToLower(tc.code)].id
		if id == "" {
			t.Fatalf("missing ID for %s", tc.code)
		}
		var got componentGuideResult
		readToolResult(t, source, "get_component_guide", fmt.Sprintf(`{"target":%q}`, id), &got)
		if len(got.Guides) != 1 || got.Guides[0].Slug != tc.slug {
			t.Fatalf("form ID %s -> %+v, want slug %s", id, got, tc.slug)
		}
	}

	// Verify get_component_example returns guide_paths for authored forms.
	var helptipExample componentExample
	readToolResult(t, source, "get_component_example", `{"target":"HelpTip-01"}`, &helptipExample)
	if !slices.Equal(helptipExample.GuidePaths, []string{"references/components/helptip.md"}) {
		t.Errorf("HelpTip-01 guide_paths = %v", helptipExample.GuidePaths)
	}

	// Unknown targets return a tool error.
	for _, bad := range []string{"NoSuchForm-01", "does-not-exist", "ui/not-a-package", "../../README.md"} {
		raw, rpcErr := callTestTool(t, source, "get_component_guide", fmt.Sprintf(`{"target":%q}`, bad))
		if rpcErr != nil || !raw.(toolResult).IsError {
			t.Errorf("target %q: want tool error, got %v, %v", bad, raw, rpcErr)
		}
	}
}

func splitGuideFixture() fstest.MapFS {
	return fstest.MapFS{
		"ui/surface/doc.go":    {Data: []byte("// Package surface provides dialogs, drawers, and popovers.\npackage surface\n")},
		"x/modelpicker/doc.go": {Data: []byte("// Package modelpicker provides model selectors.\npackage modelpicker\n")},
		"ui/unauthored/doc.go": {Data: []byte("// Package unauthored has no guide yet.\npackage unauthored\n")},
		"internal/gallery/catalog.go": {Data: []byte(`package gallery
import "strings"

var catalogEntries = organizeCatalog([]CatalogEntry{
	{Code: "Dialog-01", EnglishName: "Dialog", Name: "Dialog", Topic: "dialog", Guide: "dialog",
		ID: "dialog-confirm", Index: 1, sourceFile: "catalog.go"},
	{Code: "Drawer-01", EnglishName: "Drawer", Name: "Drawer", Topic: "drawer", Guide: "drawer",
		ID: "drawer-right", Index: 2, sourceFile: "catalog.go"},
	{Code: "ModelSelector-01", EnglishName: "Model Selector", Name: "Model Selector", Topic: "model-selector", Guide: "model-selector",
		ID: "model-selector-panel", Index: 3, sourceFile: "catalog.go"},
	{Code: "Unauthored-01", EnglishName: "Unauthored", Name: "Unauthored", Topic: "unauthored", Guide: "unauthored",
		ID: "unauthored-form", Index: 4, sourceFile: "catalog.go"},
})
var browserGroups = []string{"Controls"}
var navigationEnglishNames = map[string]string{"Controls": "Controls"}
var catalogModules = []catalogModule{
	{"Controls", "Overlays", "overlays", strings.Fields("Dialog-01 Drawer-01")},
	{"Controls", "Workbench", "workbench", strings.Fields("ModelSelector-01 Unauthored-01")},
}
`)},
		"internal/gallery/locales/zh-Hans.json": {Data: []byte(`{}`)},
		"internal/gallery/locales/en.json":      {Data: []byte(`{}`)},
		galleryExamplesPath:                     {Data: []byte(`{"Dialog-01":["surface.Dialog()"],"Drawer-01":["surface.Drawer()"],"ModelSelector-01":[],"Unauthored-01":[]}`)},
		componentGuidesDir + "/surface.md": {Data: []byte(
			"---\npackages: [\"ui/surface\"]\n---\n\n# Surface (`ui/surface`)\n\nShared popovers and surface primitives.\n",
		)},
		componentGuidesDir + "/dialog.md": {Data: []byte(
			"---\npackages: [\"ui/surface\"]\n---\n\n# Dialog (`ui/surface`)\n\nModal dialogs.\n",
		)},
		componentGuidesDir + "/drawer.md": {Data: []byte(
			"---\npackages: [\"ui/surface\"]\n---\n\n# Drawer (`ui/surface`)\n\nWindow-edge drawers.\n",
		)},
		componentGuidesDir + "/model-selector.md": {Data: []byte(
			"---\npackages: [\"x/modelpicker\"]\n---\n\n# Model Selector\n\nModel selection.\n",
		)},
	}
}

func TestGetComponentGuideSplitPackagesCompositionsAndCache(t *testing.T) {
	source := &catalogTestFS{MapFS: splitGuideFixture(), reads: map[string]int{}}
	call := startCatalogClient(t, source)

	decodeGuide := func(target string) componentGuideResult {
		t.Helper()
		res := call("get_component_guide", fmt.Sprintf(`{"target":%q}`, target))
		if res.IsError {
			t.Fatalf("get_component_guide(%q) returned error: %+v", target, res)
		}
		var got componentGuideResult
		if err := json.Unmarshal([]byte(res.Content[0].Text), &got); err != nil {
			t.Fatalf("decode %q: %v", target, err)
		}
		return got
	}

	// Split package returns every matching guide in sorted slug order.
	surfacePkg := decodeGuide("ui/surface")
	var slugs []string
	for _, g := range surfacePkg.Guides {
		slugs = append(slugs, g.Slug)
	}
	if !slices.Equal(slugs, []string{"dialog", "drawer", "surface"}) {
		t.Fatalf("ui/surface guides = %v, want [dialog drawer surface]", slugs)
	}
	if len(surfacePkg.Guides[2].Forms) != 0 || surfacePkg.Guides[2].Forms == nil {
		t.Errorf("surface guide forms = %#v, want empty non-nil slice", surfacePkg.Guides[2].Forms)
	}

	// get_component_example for split package returns all guide_paths in sorted order.
	exRes := call("get_component_example", `{"target":"ui/surface"}`)
	var surfaceExample componentExample
	if exRes.IsError || json.Unmarshal([]byte(exRes.Content[0].Text), &surfaceExample) != nil {
		t.Fatalf("get_component_example(ui/surface): %+v", exRes)
	}
	wantPaths := []string{
		"references/components/dialog.md",
		"references/components/drawer.md",
		"references/components/surface.md",
	}
	if !slices.Equal(surfaceExample.GuidePaths, wantPaths) {
		t.Errorf("ui/surface guide_paths = %v, want %v", surfaceExample.GuidePaths, wantPaths)
	}

	// Guide slug "surface" returns only surface.md; single form returns its 1 guide.
	if onlySurface := decodeGuide("surface"); len(onlySurface.Guides) != 1 || onlySurface.Guides[0].Slug != "surface" {
		t.Fatalf("guide slug surface = %+v", onlySurface)
	}
	if onlyDialog := decodeGuide("Dialog-01"); len(onlyDialog.Guides) != 1 || onlyDialog.Guides[0].Slug != "dialog" || !slices.Equal(onlyDialog.Guides[0].Forms, []string{"Dialog-01"}) {
		t.Fatalf("Dialog-01 guide = %+v", onlyDialog)
	}
	if byID := decodeGuide("drawer-right"); len(byID.Guides) != 1 || byID.Guides[0].Slug != "drawer" {
		t.Fatalf("drawer-right guide = %+v", byID)
	}

	// Model selection resolves by slug, form code, form ID, and package.
	for _, target := range []string{"model-selector", "ModelSelector-01", "model-selector-panel", "x/modelpicker", "modelpicker"} {
		got := decodeGuide(target)
		if len(got.Guides) != 1 || got.Guides[0].Slug != "model-selector" ||
			!slices.Equal(got.Guides[0].Packages, []string{"x/modelpicker"}) ||
			!slices.Equal(got.Guides[0].Forms, []string{"ModelSelector-01"}) {
			t.Errorf("target %q -> %+v", target, got)
		}
	}

	// Unauthored guide and unknown targets return tool errors (never empty list).
	for _, bad := range []string{"Unauthored-01", "unauthored", "ui/unauthored", "unknown-slug"} {
		if res := call("get_component_guide", fmt.Sprintf(`{"target":%q}`, bad)); !res.IsError {
			t.Errorf("target %q should fail, got %+v", bad, res)
		}
	}

	// Markdown-only edit immediately invalidates cached guide and guide_paths.
	source.MapFS[componentGuidesDir+"/dialog.md"].Data = []byte(
		"---\npackages: [\"ui/surface\"]\n---\n\n# Dialog (`ui/surface`)\n\nUpdated modal dialogs.\n",
	)
	if updated := decodeGuide("Dialog-01"); !strings.Contains(updated.Guides[0].Markdown, "Updated modal dialogs.") {
		t.Fatalf("markdown edit did not invalidate cache: %+v", updated)
	}

	// Malformed frontmatter fails affected targets (dialog / Dialog-01 / ui/surface)
	// without breaking unrelated packages (x/modelpicker / model-selector).
	source.MapFS[componentGuidesDir+"/dialog.md"].Data = []byte("missing frontmatter\n")
	for _, target := range []string{"Dialog-01", "dialog", "ui/surface"} {
		if res := call("get_component_guide", fmt.Sprintf(`{"target":%q}`, target)); !res.IsError {
			t.Errorf("malformed guide should fail for %q, got %+v", target, res)
		}
	}
	if unaffected := decodeGuide("x/modelpicker"); len(unaffected.Guides) != 1 || unaffected.Guides[0].Slug != "model-selector" {
		t.Fatalf("unrelated package x/modelpicker should stay healthy when dialog.md is malformed: %+v", unaffected)
	}
	if unaffected := decodeGuide("Drawer-01"); len(unaffected.Guides) != 1 || unaffected.Guides[0].Slug != "drawer" {
		t.Fatalf("unrelated form Drawer-01 should stay healthy when dialog.md is malformed: %+v", unaffected)
	}

	// Registered guide claiming a non-canonical package fails its canonical targets
	// and is not silently indexed under the mismatched package.
	source.MapFS[componentGuidesDir+"/dialog.md"].Data = []byte(
		"---\npackages: [\"x/modelpicker\"]\n---\n\n# Dialog (`x/modelpicker`)\n\nMismatched package claim.\n",
	)
	for _, target := range []string{"Dialog-01", "dialog", "ui/surface"} {
		if res := call("get_component_guide", fmt.Sprintf(`{"target":%q}`, target)); !res.IsError {
			t.Errorf("mismatched canonical package should fail for %q, got %+v", target, res)
		}
	}
	if modelpickerGuides := decodeGuide("x/modelpicker"); len(modelpickerGuides.Guides) != 1 || modelpickerGuides.Guides[0].Slug != "model-selector" {
		t.Fatalf("x/modelpicker should not absorb mismatched dialog guide: %+v", modelpickerGuides)
	}
}

func TestUnregisteredGuideErrorsStayLocal(t *testing.T) {
	source := sampleCatalog()
	source[componentGuidesDir+"/unfinished.md"] = &fstest.MapFile{Data: []byte("draft")}
	c, err := readCatalog(source)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.guide("ui/sample"); err != nil {
		t.Error(err)
	}
	if _, err := c.guide("unfinished"); err == nil || !strings.Contains(err.Error(), "frontmatter") {
		t.Errorf("draft error: %v", err)
	}
}
