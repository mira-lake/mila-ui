package main

import (
	"slices"
	"strings"
	"testing"
	"testing/fstest"
)

func checkoutPackages(t *testing.T, dirs ...string) publicPackages {
	t.Helper()
	source := checkout(t)
	var files []goPackageFiles
	for _, dir := range dirs {
		pkg, err := readGoPackage(source, dir)
		if err != nil {
			t.Fatal(err)
		}
		files = append(files, pkg)
	}
	packages, err := indexPublicPackages(files)
	if err != nil {
		t.Fatal(err)
	}
	return packages
}

func TestPublicControlSignatures(t *testing.T) {
	for _, tc := range []struct{ dir, controls, helpers string }{
		{"ui/button", "Button MenuButton SplitButton", "StyleFace StyleButton"},
		{"ui/table", "Table ValueBarCell", "ApplyStyle ValueBarEntranceProgress"},
		{"ui/input", "Input SearchInput", "StyleInput"},
		{"ui/codeinput", "Input", "NewState"},
		{"ui/textarea", "TextArea", ""},
		{"ui/picker", "Select SearchSelect", "MatchOption"},
		{"ui/hovercard", "HoverCard", ""},
		{"ui/surface", "InfoCard Dialog AlertDialog Drawer Surface Popover PopoverWith", "StylePopover"},
		{"ui/menu", "DropdownMenu ContextMenu BuildPopup", "NewActionMenuState StyleMenuItem"},
		{"ui/motion", "TextShimmer", "NewPanelReveal ApplyTableRowMotion Reduced"},
		{"ui/badge", "Badge", "PresenceText AccessibleSummary WithCutoutColor"},
		{"ui/icons/brands", "", "ByName Must"},
	} {
		t.Run(tc.dir, func(t *testing.T) {
			p := checkoutPackages(t, tc.dir).byPath[tc.dir]
			for _, name := range strings.Fields(tc.controls) {
				if !p.functions[name] {
					t.Errorf("%s.%s missing from rendering entry points", tc.dir, name)
				}
			}
			for _, name := range strings.Fields(tc.helpers) {
				if render, ok := p.functions[name]; !ok || render {
					t.Errorf("%s.%s: indexed=%t render=%t, want an indexed helper", tc.dir, name, ok, render)
				}
			}
		})
	}
}

func TestControlIndexUsesPackageImports(t *testing.T) {
	source := sampleCatalog()
	source["ui/sample/view.go"] = &fstest.MapFile{Data: []byte(`package sample
import (
	widget "github.com/egoist/mygo/ui"
	ui "example.org/ui"
)
func A() ui.Element
func B() *ui.TextInputElement
func C() widget.Reader[ui.Element]
func D() widget.Reader[bool]
func E() func() widget.Element
func F(build func() widget.Element)
func G() *widget.Signal[widget.Element]
func H(open *widget.Signal[bool])
func Bind(target widget.Element, enabled *widget.Signal[bool])
func Clear(parts *widget.MenuParts)
func Watch(enabled *widget.Signal[bool], fn func())
func Panel[T any](value T) (root widget.Element)
func (s State) Method() widget.Element
func hidden() widget.Element
`)}
	var out strings.Builder
	if err := writeSkillIndex(&out, source); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "| `Panel`, `A`, `B`, `Bind`, `C`, `Clear`, `D`, `E` |") {
		t.Errorf("unexpected selected API in %s", out.String())
	}
	catalog, err := readCatalog(source)
	if err != nil {
		t.Fatal(err)
	}
	pkg := catalog.packages.byPath["ui/sample"]
	if len(pkg.functions) != 12 {
		t.Fatalf("unexpected public functions: %v", pkg.functions)
	}
	for name, render := range pkg.functions {
		if render != (name == "Panel") {
			t.Errorf("sample.%s render=%t", name, render)
		}
	}
}

func TestExampleCallsRejectAmbiguousOrForeignQualifiers(t *testing.T) {
	source := sampleCatalog()
	for _, dir := range []string{"ui/widgets", "ui/nested/widgets"} {
		source[dir+"/doc.go"] = &fstest.MapFile{Data: []byte(`// Package widgets builds controls.
package widgets
import "github.com/egoist/mygo/ui"
func Card() ui.Element
`)}
	}
	catalog, err := readCatalog(source)
	if err != nil {
		t.Fatal(err)
	}
	for _, code := range []string{
		"widgets.Card()",
		`import widgets "example.org/widgets"
func draw() { widgets.Card() }`,
		`package example
func draw() { widgets.Card() }`,
	} {
		if calls, roots, _, _ := catalog.packages.exampleCalls(code); len(calls) != 0 || len(roots) != 0 {
			t.Errorf("%q resolved to %+v, roots %v", code, calls, roots)
		}
	}
	calls, _, _, _ := catalog.packages.exampleCalls(`package example
import panels "github.com/mira-lake/mila-ui/ui/nested/widgets"
func draw() { panels.Card() }`)
	if !slices.Equal(calls, []controlCall{{"ui/nested/widgets", "Card", true}}) {
		t.Errorf("aliased nested calls = %+v", calls)
	}
}

func TestNestedExampleControls(t *testing.T) {
	packages := checkoutPackages(t, "ui/button", "ui/surface", "ui/icons/brands")
	const code = `(surface.InfoCard()).Style(style).Children(func() {
		button.Button[string]("Save", button.Options{Icon: brands.Must("mark")})
		button.SplitButton[string, string](open, "Next", "More", button.Options{})
		{
			button := struct{ CopyButton func() }{func() {}}
			button.CopyButton()
		}
	})`
	f := form{Code: "Example-01"}
	f.readUsage(nil, nil, packages, galleryExamples{forms: map[string][]string{f.Code: {code}}})
	if f.Package != "ui/surface" || !slices.Equal(f.Controls, []string{"ui/button.Button", "ui/button.SplitButton", "ui/surface.InfoCard"}) {
		t.Errorf("nested controls: package %q, controls %v", f.Package, f.Controls)
	}
	if !slices.Equal(f.usedPackages, []string{"ui/button", "ui/icons/brands", "ui/surface"}) {
		t.Errorf("used packages = %v", f.usedPackages)
	}
}

func TestFormWithoutExampleFollowsRenderScopes(t *testing.T) {
	source := sampleCatalog()
	source["ui/parts/doc.go"] = &fstest.MapFile{Data: []byte(`// Package widget contains views.
package widget
import native "github.com/egoist/mygo/ui"
func Card() native.Element
func Hidden() native.Element
`)}
	source["internal/gallery/views.go"] = &fstest.MapFile{Data: []byte(`package gallery
import "github.com/mira-lake/mila-ui/ui/parts"
func renderCard() {
	widget.Card()
	renderDetails()
}
func renderDetails() {
	renderCard()
	widget := struct{ Hidden func() }{func() {}}
	widget.Hidden()
}
`)}
	file := source["internal/gallery/catalog.go"]
	file.Data = []byte(strings.Replace(string(file.Data), `sourceFile: "catalog.go"`, `sourceFile: "catalog.go", render: func() { renderCard() }`, 1))
	source[galleryExamplesPath].Data = []byte(`{"Sample-01":[]}`)
	var got componentExample
	readToolResult(t, source, "get_component_example", `{"target":"Sample-01"}`, &got)
	if got.AssetStatus != "" || len(got.Examples) != 0 || !slices.Equal(got.Controls, []string{"ui/parts.Card"}) {
		t.Fatalf("unexpected source-only composition: %+v", got)
	}
	if !slices.ContainsFunc(got.Sources, func(loc sourceLocation) bool {
		return loc.Kind == "composition" && loc.Symbol == "renderCard" && loc.Path == "internal/gallery/views.go"
	}) {
		t.Errorf("missing composition location: %v", got.Sources)
	}
}

func TestBuildsOverlaySupportsBoolValueAndPropBool(t *testing.T) {
	source := sampleCatalog()
	source["ui/overlaytest/doc.go"] = &fstest.MapFile{Data: []byte(`// Package overlaytest exercises overlay signature detection.
package overlaytest

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/prop"
)

type DialogOptions struct{}
type PopoverOptions struct{}

func GenericDialog[B ui.BoolValue](open B, o DialogOptions, body func()) {}
func PropDialog(open prop.Bool, o DialogOptions, body func()) {}
func GenericPopover[B ui.BoolValue](anchor ui.Element, open B, body func()) {}
func PropPopover(anchor ui.Element, open prop.Bool, o PopoverOptions) {}
func NonBoolHelper[S ui.StringValue](label S, o DialogOptions, body func()) {}
`)}
	catalog, err := readCatalog(source)
	if err != nil {
		t.Fatal(err)
	}
	pkg := catalog.packages.byPath["ui/overlaytest"]
	for name, want := range map[string]bool{
		"GenericDialog":  true,
		"PropDialog":     true,
		"GenericPopover": true,
		"PropPopover":    true,
		"NonBoolHelper":  false,
	} {
		if got, ok := pkg.functions[name]; !ok || got != want {
			t.Errorf("overlaytest.%s: indexed=%t render=%t, want indexed=true render=%t", name, ok, got, want)
		}
	}
}

func TestExampleCallsFollowsChainedElementModifiers(t *testing.T) {
	packages := checkoutPackages(t, "ui/button", "ui/prop")
	const code = `button.Button("Save", button.Options{}).Disabled(prop.True).Hidden(sig.Get).Tooltip("Save file")`
	calls, roots, _, _ := packages.exampleCalls(code)
	if !slices.Equal(roots, []string{"ui/button"}) {
		t.Errorf("roots = %v, want [ui/button]", roots)
	}
	if !slices.Contains(calls, controlCall{pkg: "ui/button", name: "Button", render: true}) {
		t.Errorf("calls = %+v, missing ui/button.Button", calls)
	}
}

func TestNamedRenderWithIncompleteExamples(t *testing.T) {
	for _, tc := range []struct {
		examples, status string
		count            int
	}{
		{"[]", "", 0}, {"null", "unreadable", 0}, {"[null]", "unreadable", 0}, {`[" "]`, "unreadable", 0}, {`["broken("]`, "unreadable", 0}, {`["broken(","one()"]`, "unreadable", 1},
	} {
		source := sampleCatalog()
		source["ui/sample/doc.go"].Data = []byte("// Package sample renders views.\npackage sample\nimport \"github.com/egoist/mygo/ui\"\nfunc Card() ui.Element")
		source["internal/gallery/views.go"] = &fstest.MapFile{Data: []byte(`package gallery
import "github.com/mira-lake/mila-ui/ui/sample"
func renderCard(){sample.Card()}`)}
		file := source["internal/gallery/catalog.go"]
		file.Data = []byte(strings.Replace(string(file.Data), `sourceFile: "catalog.go"`, `sourceFile: "catalog.go",render:(renderCard)`, 1))
		source[galleryExamplesPath].Data = []byte(`{"Sample-01":` + tc.examples + "}")
		var got componentExample
		readToolResult(t, source, "get_component_example", `{"target":"Sample-01"}`, &got)
		if got.AssetStatus != tc.status || len(got.Examples) != tc.count || !slices.Equal(got.Controls, []string{"ui/sample.Card"}) || !slices.ContainsFunc(got.Sources, func(loc sourceLocation) bool {
			return loc.Symbol == "renderCard" && loc.Path == "internal/gallery/views.go"
		}) {
			t.Errorf("%s: got %+v", tc.examples, got)
		}
	}
}

func TestRenderFunctionShadowedByLocal(t *testing.T) {
	source := sampleCatalog()
	file := source["internal/gallery/catalog.go"]
	data := strings.Replace(string(file.Data), `sourceFile: "catalog.go"`, `sourceFile: "catalog.go", render: func() {
		renderCard := func() {}
		renderCard()
	}`, 1)
	file.Data = []byte(data + "\nfunc renderCard() {}\n")
	source[galleryExamplesPath].Data = []byte(`{"Sample-01":[]}`)
	var got componentExample
	readToolResult(t, source, "get_component_example", `{"target":"Sample-01"}`, &got)
	for _, loc := range got.Sources {
		if loc.Symbol == "renderCard" {
			t.Errorf("shadowed package function in sources: %v", loc)
		}
	}
}

func TestGalleryUsage(t *testing.T) {
	c := sharedCheckoutCatalog(t)
	for code, pkg := range map[string]string{"markdownreader-10": "ui/markdown", "markdownreader-12": "ui/markdown", "dropzone-02": "ui/dropzone", "annotation-06": "ui/annotation"} {
		if got := c.byCode[code].Package; got != pkg {
			t.Errorf("%s package %q, want %s", code, got, pkg)
		}
	}
	for _, tc := range []struct {
		query, code string
		limit       int
	}{
		{"ui/recorder Quiet", "Recorder-03", 1},
		{"CompactAt ui/dropzone", "Dropzone-02", 1},
		{"TrackHeadings ui/markdown", "TableOfContents-01", 2},
		{"TrackHeadings ui/markdown", "MarkdownReader-12", 2},
	} {
		hits := c.search(searchArguments{Query: tc.query, Limit: tc.limit})
		if !slices.ContainsFunc(hits, func(f form) bool { return f.Code == tc.code }) {
			t.Errorf("%s misses %s in first %d", tc.query, tc.code, tc.limit)
		}
	}
	for pkg, code := range map[string]string{"ui/status": "Checklist-02", "x/modelpicker": "Composer-04", "ui/hovercard": "Sidebar-11", "ui/shortcut": "Keybindings-01"} {
		ex, err := c.example(pkg)
		if err != nil || !slices.ContainsFunc(ex.Sources, func(loc sourceLocation) bool { return loc.Symbol == code }) {
			t.Errorf("%s missing %s: %v %v", pkg, code, ex.Sources, err)
		}
	}
}

func TestPackageExamplesPreferCallsOverReferences(t *testing.T) {
	c := sharedCheckoutCatalog(t)
	hits := c.search(searchArguments{Query: "ui/theme", Limit: 50})
	if !slices.ContainsFunc(hits, func(f form) bool { return f.Code == "Appearance-01" }) {
		t.Error("source-only helpers displaced the appearance example")
	}
	for pkg, code := range map[string]string{"ui/icons": "Button-03", "ui/prop": "Compare-02"} {
		ex, err := c.example(pkg)
		if err != nil || !slices.ContainsFunc(ex.Sources, func(loc sourceLocation) bool { return loc.Symbol == code }) {
			t.Errorf("%s lost %s within the example budget: %v %v", pkg, code, ex.Sources, err)
		}
	}
}

func TestExampleSymbolVariants(t *testing.T) {
	packages := checkoutPackages(t, "ui/icons")
	for _, name := range []string{"Grid2x2", "Grid2X2"} {
		code := "icons." + name + "()"
		f := form{Code: "Sample-01", sources: []sourceLocation{{Kind: "registration"}}}
		f.readUsage(nil, nil, packages, galleryExamples{forms: map[string][]string{f.Code: {code + "; " + code}}})
		c := componentCatalog{packages: packages, modules: []catalogModule{{forms: []form{f}}}}
		example, err := c.example("ui/icons")
		if err != nil || len(example.Examples) != 1 {
			t.Errorf("%s lost from icon examples: %v", name, err)
		}
		if got := f.examples[0].symbols["ui/icons"]; !slices.Equal(got, []string{"grid2x2"}) {
			t.Errorf("%s indexed as %v", name, got)
		}
	}
}

func TestRenderedPackageOverridesUnusedFamily(t *testing.T) {
	packages := checkoutPackages(t, "ui/button", "ui/holdbutton")
	f := form{Code: "Button-10"}
	f.readUsage(nil, nil, packages, galleryExamples{forms: map[string][]string{f.Code: {`holdbutton.Button(confirmed, "Archive", holdbutton.Options{Style: button.Style{}})`}}})
	if f.Package != "ui/holdbutton" || f.DocPath != "ui/holdbutton/doc.go" {
		t.Fatalf("package %q doc %q controls %v", f.Package, f.DocPath, f.Controls)
	}
}

func TestPrimaryPackageExamplesPreferCalls(t *testing.T) {
	source := sampleCatalog()
	source["ui/sample/doc.go"].Data = []byte("// Package sample renders views.\npackage sample\nconst Primary = 1\nfunc Card(label string)")
	source[galleryExamplesPath].Data = []byte(`{"Sample-01":[
		"model.Style = sample.Primary", "sample.Card(\"Save\")", "sample.Card(\"Send\")",
		"sample.Card(\"Open\")", "sample.Card(\"Edit\")", "sample.Card(\"Close\")"
	]}`)
	var ex componentExample
	readToolResult(t, source, "get_component_example", `{"target":"ui/sample"}`, &ex)
	if len(ex.Examples) != 5 || !slices.Contains(ex.Examples, `sample.Card("Close")`) || !ex.Truncated {
		t.Errorf("examples %v, truncated %v", ex.Examples, ex.Truncated)
	}
}

func TestPackageReferenceFallback(t *testing.T) {
	packages := checkoutPackages(t, "ui/button")
	var forms []form
	for _, code := range []string{"Other-01", "Button-01"} {
		f := form{Code: code, sources: []sourceLocation{{Symbol: code}}}
		f.readUsage(nil, nil, packages, galleryExamples{forms: map[string][]string{
			"Other-01":  {"model.Style = button.Danger"},
			"Button-01": {"model.Style = button.Primary", `button.Button("Save", button.Options{})`},
		}})
		forms = append(forms, f)
	}
	c := componentCatalog{packages: packages, modules: []catalogModule{{forms: forms}}}
	ex, err := c.example("ui/button")
	want := []string{`button.Button("Save", button.Options{})`, "model.Style = button.Primary", "model.Style = button.Danger"}
	if err != nil || !slices.Equal(ex.Examples, want) {
		t.Errorf("examples %v, want %v, error %v", ex.Examples, want, err)
	}
}
