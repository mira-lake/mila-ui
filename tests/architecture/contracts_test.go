package architecture_test

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"maps"
	"net/url"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
	"sync"
	"testing"
	"unicode"
)

func validGitFile(content string) bool {
	line := strings.TrimSuffix(strings.TrimSuffix(content, "\n"), "\r")
	return strings.HasPrefix(line, "gitdir: ") && strings.TrimSpace(strings.TrimPrefix(line, "gitdir: ")) != "" && !strings.ContainsAny(line, "\r\n\x00")
}

func forbiddenComponentFilename(name string) bool {
	switch name {
	case "panels.go", "fields.go", "collections.go", "misc.go", "utils.go", "helpers.go", "common.go", "types_extra.go":
		return true
	}
	return strings.HasSuffix(name, "_parts.go")
}

func mirrorImportProblems(f *ast.File, target string) []string {
	var problems []string
	var public string
	if isPublicRelPath(target) {
		public = modulePath + "/" + target
	} else {
		public = modulePath + "/ui/" + target
	}
	found := false
	for name, path := range fileImports(f) {
		if strings.HasPrefix(path, modulePath+"/internal/") {
			problems = append(problems, "black-box tests must not import "+path)
		}
		if strings.HasPrefix(path, modulePath+"/tests/internal/") && path != modulePath+"/"+testkitDir {
			problems = append(problems, "black-box tests must not import "+path)
		}
		if (path == public || strings.HasPrefix(path, public+"/")) && name != "_" {
			found = true
		}
	}
	if !found {
		problems = append(problems, "must exercise the public "+public+" package")
	}
	return problems
}

// These are responsibilities, not compilation ranks. In particular, popover
// pickers own surfaces (L2).
var responsibilityLayer = map[string]int{
	"ui/prop": 0, "ui/theme": 0, "ui/icons": 0, "ui/icons/brands": 0, "ui/motion": 0,
	"internal/uishared/composerface": 0, "internal/uishared/sliderface": 0,
	"internal/uishared/buttonface": 0, "internal/uishared/choiceface": 0, "internal/uishared/choiceinput": 0, "internal/uishared/clipboard": 0, "internal/uishared/dashpath": 0, "internal/uishared/diffspans": 0, "internal/uishared/filedrag": 0, "internal/uishared/i18n": 0, "internal/uishared/hold": 0,
	"internal/uishared/handlepool": 0, "internal/uishared/inputframe": 0, "internal/uishared/mount": 0, "internal/uishared/overlay": 0, "internal/uishared/overlaychrome": 1,
	"internal/uishared/dragmotion": 0, "internal/uishared/keyutil": 0, "internal/uishared/uimath": 0,
	"internal/uishared/themerecipe": 0, "internal/uishared/paintutil": 0, "internal/uishared/readers": 0, "internal/uishared/seamdivider": 0, "internal/uishared/searchmatch": 0,
	"internal/uishared/spinnerpaint": 0, "internal/uishared/tablecolumns": 0, "internal/uishared/terrainnative": 0, "internal/uishared/textmeasure": 0,
	"internal/uishared/metertrack":  1,
	"ui/meter":                      2,
	"internal/uishared/navrow":      2,
	"internal/uishared/panelchrome": 3,
	"ui/backdrop":                   1, "ui/divider": 1, "ui/editabletext": 1, "ui/badge": 1, "ui/button": 1, "ui/checkbox": 1, "ui/codeinput": 1, "ui/floatinput": 1, "ui/holdbutton": 1, "ui/input": 1, "ui/link": 1, "ui/numberinput": 1, "ui/pixelbutton": 1, "ui/slideconfirm": 1, "ui/undobutton": 1,
	"ui/checkboxcard": 1, "ui/progressring": 1, "ui/radiocard": 1, "ui/scrollprogress": 1, "ui/segmented": 1, "ui/shortcut": 1, "ui/skeleton": 1, "ui/spinner": 1, "ui/slider": 1, "ui/status": 1,
	"ui/expandabletext": 1, "ui/taginput": 2, "ui/spoiler": 1, "ui/tag": 1, "ui/textarea": 1, "ui/toggle": 1,
	"ui/breadcrumb": 2, "ui/card": 2, "ui/checklist": 2, "ui/colorpicker": 2, "ui/descriptions": 2,
	"ui/iconpicker": 2,
	"ui/list":       2, "ui/helptip": 2, "ui/hovercard": 2, "ui/menu": 2, "ui/menubar": 2, "ui/notification": 2, "ui/picker": 2, "ui/commandpalette": 2,
	"ui/reorderlist": 2, "ui/stepper": 2, "ui/surface": 2, "ui/tableofcontents": 2, "ui/tabs": 2, "ui/toolbar": 2, "internal/uishared/codechrome": 2,
	"ui/notificationcenter": 2,
	"ui/searchresults":      2,
	"ui/pagetransition":     2,
	"ui/compare":            2,
	"ui/selectionbar":       2,
	"ui/settings":           2,
	"ui/statusbar":          2,
	"ui/enveditor":          3,
	"ui/actioncluster":      2,
	"ui/floatingpanel":      2,
	"ui/filter":             3, "ui/recorder": 3, "ui/dropzone": 3,
	"ui/imageviewer": 3,
	"ui/calendar":    3, "ui/chart": 3, "ui/codeblock": 3, "ui/codeeditor": 3,
	"ui/annotation":  3,
	"ui/appearance":  3,
	"ui/keybindings": 3, "ui/textdiff": 3, "ui/diffviewer": 3, "ui/filetree": 3, "ui/gauge": 3, "ui/heatmap": 3,
	"ui/markdown": 3, "ui/markdowneditor": 3, "ui/pathpicker": 3, "ui/split": 3,
	"ui/table": 3, "ui/terrain": 3, "ui/timer": 3, "ui/treetable": 3,
}

var peerComposition = map[string]map[string]bool{
	"internal/uikernel/codeblockcore":   {"internal/uikernel/designcore": true},
	"internal/uikernel/colorcore":       {"internal/uikernel/designcore": true},
	"internal/uikernel/diffviewercore":  {"internal/uikernel/pathcore": true, "internal/uikernel/textdiffcore": true},
	"internal/uikernel/keybindingscore": {"internal/uikernel/shortcutcore": true},
	"internal/uikernel/menucore":        {"internal/uikernel/colorcore": true},
	"internal/uikernel/toolbarcore":     {"internal/uikernel/colorcore": true},
	"internal/uishared/composerface":    {"internal/uishared/themerecipe": true, "internal/uishared/mount": true, "internal/uishared/overlay": true, "internal/uishared/paintutil": true, "internal/uishared/readers": true, "ui/motion": true, "ui/prop": true, "ui/theme": true}, // Theme recipes for native focus ring.
	"internal/uishared/sliderface":      {"internal/uikernel/slidercore": true, "internal/uishared/paintutil": true, "ui/theme": true, "ui/prop": true},
	"internal/uishared/buttonface":      {"internal/uishared/themerecipe": true, "internal/uishared/mount": true, "internal/uishared/paintutil": true, "internal/uishared/readers": true, "ui/motion": true, "ui/prop": true, "ui/theme": true}, // Theme recipes for action strokes.
	"internal/uishared/choiceface":      {"internal/uishared/keyutil": true, "internal/uishared/mount": true, "internal/uishared/overlay": true, "internal/uishared/paintutil": true, "internal/uishared/readers": true, "internal/uishared/uimath": true, "ui/icons": true, "ui/motion": true, "ui/theme": true},
	"internal/uishared/choiceinput":     {"internal/uishared/readers": true},
	"internal/uishared/clipboard":       {"internal/uishared/mount": true, "internal/uishared/paintutil": true},
	"internal/uishared/diffspans":       {"internal/uishared/themerecipe": true, "internal/uikernel/textdiffcore": true, "ui/theme": true}, // Theme recipes for inline text contrast.
	"internal/uishared/i18n":            {"ui/prop": true},
	"internal/uishared/inputframe":      {"internal/uishared/themerecipe": true, "internal/uishared/i18n": true, "internal/uishared/mount": true, "internal/uishared/paintutil": true, "internal/uishared/readers": true, "ui/icons": true, "ui/prop": true, "ui/theme": true}, // Theme recipes for filled field stroke.
	"internal/uishared/mount":           {"internal/uishared/paintutil": true, "ui/motion": true, "internal/uishared/readers": true, "ui/prop": true, "ui/theme": true},
	"internal/uishared/hold":            {"internal/uishared/mount": true, "ui/theme": true},
	"internal/uishared/overlay":         {"internal/uishared/mount": true, "internal/uishared/paintutil": true, "internal/uishared/readers": true, "ui/motion": true, "ui/theme": true},
	"internal/uishared/overlaychrome":   {"ui/button": true},
	"internal/uishared/themerecipe": {
		"ui/theme":                        true,
		"internal/uikernel/menucore":      true, // Menu glyph opacity and entry palettes.
		"internal/uikernel/colorcore":     true, // RGBA palette conversion.
		"internal/uikernel/toolbarcore":   true, // Toolbar face, filter and overflow recipes.
		"internal/uikernel/chartcore":     true, // ChartLineDimColor calls chartcore.LineDimFactor.
		"internal/uikernel/codeblockcore": true, // CodeHighlight and CodeSyntaxChromeAlpha use codeblockcore.UseGutterMarks and alpha constants.
		"internal/uikernel/slidercore":    true, // PrecisionThumbGeometry calls slidercore.ComputePrecisionThumb.
	},
	"internal/uishared/paintutil":     {"internal/uishared/themerecipe": true, "internal/uishared/readers": true, "ui/prop": true, "ui/theme": true},
	"internal/uishared/readers":       {"ui/prop": true},
	"internal/uishared/seamdivider":   {"internal/uishared/mount": true, "internal/uishared/themerecipe": true, "internal/uishared/overlay": true, "internal/uishared/paintutil": true, "internal/uishared/readers": true, "ui/theme": true}, // Theme recipes for pane strokes. Track direction on the mounted rail.
	"internal/uishared/searchmatch":   {"ui/theme": true},
	"internal/uishared/spinnerpaint":  {"internal/uishared/paintutil": true},
	"ui/icons":                        {"internal/uishared/readers": true, "ui/motion": true, "internal/uishared/paintutil": true, "ui/theme": true},
	"ui/motion":                       {"internal/uishared/readers": true, "internal/uishared/paintutil": true, "internal/uishared/uimath": true, "ui/prop": true, "ui/theme": true},
	"ui/theme":                        {"internal/uishared/readers": true, "internal/uishared/uimath": true, "internal/uikernel/designcore": true},
	"internal/uishared/terrainnative": {"internal/uikernel/terraincore": true},
	"ui/codeinput":                    {"ui/input": true},
	"ui/editabletext":                 {"ui/button": true},
	"ui/expandabletext":               {"ui/button": true},
	"ui/floatinput":                   {"ui/button": true, "ui/input": true},
	"ui/holdbutton":                   {"ui/button": true},
	"ui/input":                        {"ui/button": true},
	"ui/numberinput":                  {"ui/button": true, "ui/input": true},
	"ui/pixelbutton":                  {"ui/button": true},
	"ui/segmented":                    {"ui/button": true},
	"ui/shortcut":                     {"ui/button": true},
	"ui/slider":                       {"ui/input": true},
	"ui/status":                       {"ui/spinner": true},
	"ui/tag":                          {"ui/button": true},
	"ui/undobutton":                   {"ui/button": true},
	"ui/breadcrumb":                   {"ui/menu": true},
	"ui/helptip":                      {"ui/surface": true, "ui/hovercard": true},
	"ui/menubar":                      {"ui/menu": true},
	"ui/notificationcenter":           {"ui/surface": true},
	"ui/picker":                       {"ui/surface": true},
	"ui/settings":                     {"ui/tabs": true},
	"ui/tabs":                         {"ui/surface": true},
	"ui/toolbar":                      {"ui/menu": true},
	"ui/codeeditor":                   {"ui/codeblock": true, "ui/filetree": true, "ui/markdown": true},
	"ui/annotation":                   {"ui/textdiff": true},
	"ui/appearance":                   {"ui/codeblock": true, "ui/markdown": true},
	"ui/diffviewer":                   {"ui/codeblock": true},
	"ui/markdown":                     {"ui/codeblock": true},
	"ui/markdowneditor":               {"ui/codeeditor": true, "ui/codeblock": true},
	"ui/treetable":                    {"ui/table": true},
}

var (
	stdlibOnce sync.Once
	stdlibSet  map[string]bool
)

func isStdlibImportPath(dependency string) bool {
	if dependency == "" || dependency == "C" || strings.HasPrefix(dependency, "vendor/") || strings.HasPrefix(dependency, ".") {
		return false
	}
	stdlibOnce.Do(func() {
		out, err := exec.Command("go", "list", "std").Output()
		if err != nil {
			return
		}
		set := make(map[string]bool, 320)
		for _, pkg := range strings.Fields(string(out)) {
			if !strings.HasPrefix(pkg, "vendor/") {
				set[pkg] = true
			}
		}
		stdlibSet = set
	})
	return stdlibSet[dependency]
}

// xDependencies declares the permitted acyclic x/<pkg> -> x/<dep> edges within
// the experimental namespace. Base-layer packages have no x/* dependencies;
// dependent packages may import only the listed x/* targets (plus stable ui/*
// and shared internal library layers).
var xDependencies = map[string][]string{
	// Base layer (no x/* dependencies).
	"changespanel": nil,
	"contextmeter": nil,
	"filepanel":    nil,
	"goal":         nil,
	"inlineedit":   nil,
	"machineview":  nil,
	"messagenav":   nil,
	"modelpicker":  nil,
	"quotapool":    nil,
	"sendbutton":   nil,
	"session":      nil,
	"shell":        nil,
	"speechbubble": nil,
	"taskmonitor":  nil,
	"todo":         nil,
	"toolcall":     nil,
	"turnchanges":  nil,
	"working":      nil,
	// Dependent layer.
	"approval":      {"toolcall"},
	"composer":      {"contextmeter", "modelpicker", "sendbutton"},
	"planreview":    {"toolcall"},
	"sessioncanvas": {"session", "speechbubble", "todo"},
	"sidebar":       {"session"},
	"taskcard":      {"session", "toolcall"},
	"threadpanel":   {"session"},
}

func xDependenciesProblems(deps map[string][]string) []string {
	var problems []string
	pkgs := slices.Sorted(maps.Keys(deps))
	for _, pkg := range pkgs {
		for _, target := range deps[pkg] {
			if target == pkg {
				problems = append(problems, fmt.Sprintf("self-dependency x/%s -> x/%s", pkg, target))
				continue
			}
			if _, ok := deps[target]; !ok {
				problems = append(problems, fmt.Sprintf("x/%s depends on unregistered x/%s", pkg, target))
			}
		}
	}
	if cycle := dependencyCycle(deps); cycle != "" {
		problems = append(problems, "dependency cycle: "+cycle)
	}
	slices.Sort(problems)
	return problems
}

func libraryImportProblem(source, dependency string) string {
	return libraryImportProblemWithX(source, dependency, responsibilityLayer, peerComposition, xDependencies)
}

func libraryImportProblemWith(source, dependency string, layers map[string]int, peers map[string]map[string]bool) string {
	return libraryImportProblemWithX(source, dependency, layers, peers, xDependencies)
}

func layerOf(layers map[string]int, pkg string) (int, bool) {
	if pkg == "internal/uikernel/kernelbase" {
		return -1, true
	}
	if strings.HasPrefix(pkg, "internal/uikernel/") {
		return 0, true
	}
	layer, ok := layers[pkg]
	return layer, ok
}

func libraryImportProblemWithX(source, dependency string, layers map[string]int, peers map[string]map[string]bool, xDeps map[string][]string) string {
	if source == recipePackage && dependency != milaThemeImportPath && dependency != sdkModulePath && !strings.HasPrefix(dependency, sdkModulePath+"/") && !isStdlibImportPath(dependency) {
		dep, ok := strings.CutPrefix(dependency, modulePath+"/")
		if !ok || path.Dir(dep) != "internal/uikernel" || !strings.HasSuffix(dep, "core") || !peers[source][dep] {
			return "shared paint recipes must depend only on the theme, declared numeric kernels, and SDK: " + dependency
		}
	}
	kernel := strings.HasPrefix(source, "internal/uikernel/")
	srcLayer, srcKnown := layerOf(layers, source)
	if srcKnown && srcLayer < 0 {
		if !kernel {
			return fmt.Sprintf("only internal/uikernel packages may occupy layer %d: %s", srcLayer, source)
		}
		if !isStdlibImportPath(dependency) {
			return fmt.Sprintf("layer %d kernel foundation must use Go standard library imports only: %s -> %s", srcLayer, source, dependency)
		}
		return ""
	}
	if kernel && (dependency == "github.com/egoist/mygo" || strings.HasPrefix(dependency, "github.com/egoist/mygo/")) {
		return "numeric kernels must have zero MyGo dependencies: " + dependency
	}
	if !strings.HasPrefix(dependency, modulePath+"/") {
		return ""
	}
	dep := strings.TrimPrefix(dependency, modulePath+"/")
	if kernel && !strings.HasPrefix(dep, "internal/uikernel/") {
		return "numeric kernels cannot depend on UI or shared chrome: " + dep
	}
	depIsX := dep == "x" || strings.HasPrefix(dep, "x/")
	if srcX, isX := strings.CutPrefix(source, "x/"); isX {
		allowedDeps, registered := xDeps[srcX]
		if !registered {
			return "unregistered experimental x package: " + source
		}
		if depIsX {
			depX, hasPkg := strings.CutPrefix(dep, "x/")
			if !hasPkg || depX == "" {
				return "invalid experimental x dependency: " + source + " -> " + dep
			}
			if _, ok := xDeps[depX]; !ok {
				return "unregistered experimental x dependency: " + source + " -> " + dep
			}
			if !slices.Contains(allowedDeps, depX) {
				return "undeclared experimental x dependency: " + source + " -> " + dep
			}
			return ""
		}
		if _, ok := layerOf(layers, dep); !ok {
			return "unregistered library dependency: " + source + " -> " + dep
		}
		return ""
	}
	if depIsX {
		if strings.HasPrefix(source, "ui/") {
			return "stable ui package cannot import experimental x package: " + source + " -> " + dep
		}
		return "shared library package cannot import experimental x package: " + source + " -> " + dep
	}
	depLayer, depKnown := layerOf(layers, dep)
	if !srcKnown || !depKnown {
		return "unregistered library dependency: " + source + " -> " + dep
	}
	if depLayer < srcLayer || (depLayer == srcLayer && peers[source][dep]) {
		return ""
	}
	return fmt.Sprintf("responsibility violation: %s (L%d) -> %s (L%d)", source, srcLayer, dep, depLayer)
}

func TestLayerMinusOneKernelFoundationRules(t *testing.T) {
	layers := maps.Clone(responsibilityLayer)
	layers["internal/uishared/badbase"] = -1

	allowed := [][2]string{
		{"internal/uikernel/kernelbase", "math"},
		{"internal/uikernel/kernelbase", "math/bits"},
		{"internal/uikernel/kernelbase", "strings"},
		{"internal/uikernel/kernelbase", "unicode/utf8"},
		{"internal/uikernel/tablecore", modulePath + "/internal/uikernel/kernelbase"},
		{"internal/uikernel/pathcore", modulePath + "/internal/uikernel/kernelbase"},
		{"internal/uishared/uimath", modulePath + "/internal/uikernel/kernelbase"},
		{"internal/uishared/navrow", modulePath + "/internal/uikernel/kernelbase"},
	}
	for _, edge := range allowed {
		if problem := libraryImportProblemWith(edge[0], edge[1], layers, peerComposition); problem != "" {
			t.Errorf("expected %s -> %s to be allowed, got: %s", edge[0], edge[1], problem)
		}
	}

	rejected := [][2]string{
		{"internal/uikernel/kernelbase", "github.com/egoist/mygo/ui"},
		{"internal/uikernel/kernelbase", "github.com/sergi/go-diff/diffmatchpatch"},
		{"internal/uikernel/kernelbase", modulePath + "/internal/uikernel/pathcore"},
		{"internal/uikernel/kernelbase", modulePath + "/internal/uishared/uimath"},
		{"internal/uikernel/kernelbase", modulePath + "/ui/theme"},
		{"internal/uikernel/kernelbase", "vendor/example"},
		{"internal/uikernel/kernelbase", "C"},
		{"internal/uikernel/kernelbase", "localreplace/pkg"},
		{"internal/uishared/badbase", "math"},
	}
	for _, edge := range rejected {
		if problem := libraryImportProblemWith(edge[0], edge[1], layers, peerComposition); problem == "" {
			t.Errorf("expected %s -> %s to be rejected", edge[0], edge[1])
		}
	}
}

func dependencyCycle(graph map[string][]string) string {
	state := map[string]int{}
	var stack []string
	var visit func(string) string
	visit = func(node string) string {
		if state[node] == 1 {
			return strings.Join(append(append([]string(nil), stack...), node), " -> ")
		}
		if state[node] == 2 {
			return ""
		}
		state[node] = 1
		stack = append(stack, node)
		for _, dep := range graph[node] {
			if cycle := visit(dep); cycle != "" {
				return cycle
			}
		}
		stack = stack[:len(stack)-1]
		state[node] = 2
		return ""
	}
	var nodes []string
	for node := range graph {
		nodes = append(nodes, node)
	}
	sort.Strings(nodes)
	for _, node := range nodes {
		if cycle := visit(node); cycle != "" {
			return cycle
		}
	}
	return ""
}

func declarationDocProblems(f *ast.File) []string {
	var problems []string
	check := func(name string, doc *ast.CommentGroup) {
		if doc == nil || !hasSymbolPrefix(strings.TrimSpace(doc.Text()), name) {
			problems = append(problems, "exported declaration "+name+" needs attached GoDoc starting with its identifier")
		}
	}
	for _, decl := range f.Decls {
		switch d := decl.(type) {
		case *ast.FuncDecl:
			if d.Name.IsExported() {
				check(d.Name.Name, d.Doc)
			}
		case *ast.GenDecl:
			if d.Tok != token.TYPE {
				continue
			}
			for _, spec := range d.Specs {
				ts := spec.(*ast.TypeSpec)
				if !ts.Name.IsExported() {
					continue
				}
				doc := ts.Doc
				if doc == nil && len(d.Specs) == 1 {
					doc = d.Doc
				}
				check(ts.Name.Name, doc)
			}
		}
	}
	return problems
}

// Exported aliases may share a local public contract. An internal alias is
// allowed only for a method-free scalar vocabulary; it must not publish an
// internal state object's fields or inherited methods. Public signatures and visible
// fields must use types that callers can name.
func publicModelProblems(files []*ast.File, internalTypes map[string][]*ast.File, typed map[*ast.File]*types.Info) []string {
	var problems []string
	private := map[string]bool{}
	for _, f := range files {
		for _, decl := range f.Decls {
			if d, ok := decl.(*ast.GenDecl); ok && d.Tok == token.TYPE {
				for _, spec := range d.Specs {
					ts := spec.(*ast.TypeSpec)
					private[ts.Name.Name] = !ts.Name.IsExported()
				}
			}
		}
	}
	for _, f := range files {
		imports := maps.Collect(fileImports(f))
		for _, decl := range f.Decls {
			switch d := decl.(type) {
			case *ast.FuncDecl:
				if !d.Name.IsExported() {
					continue
				}
				hidden := maps.Clone(private)
				if d.Recv != nil {
					recv := d.Recv.List[0].Type
					if star, ok := recv.(*ast.StarExpr); ok {
						recv = star.X
					}
					switch r := recv.(type) {
					case *ast.IndexExpr:
						delete(hidden, types.ExprString(r.Index))
						recv = r.X
					case *ast.IndexListExpr:
						for _, v := range r.Indices {
							delete(hidden, types.ExprString(v))
						}
						recv = r.X
					}
					if private[types.ExprString(recv)] {
						continue
					}
				}
				hideTypeParams(hidden, d.Type.TypeParams)
				problems = append(problems, exposedModelTypes(d.Name.Name, d.Type, hidden, typed[f])...)
			case *ast.GenDecl:
				for _, spec := range d.Specs {
					if v, ok := spec.(*ast.ValueSpec); ok && v.Type != nil {
						for _, id := range v.Names {
							if id.IsExported() {
								problems = append(problems, exposedModelTypes(id.Name, v.Type, private, typed[f])...)
							}
						}
					}
					ts, ok := spec.(*ast.TypeSpec)
					if !ok || !ts.Name.IsExported() {
						continue
					}
					hidden := maps.Clone(private)
					hideTypeParams(hidden, ts.TypeParams)
					if id, ok := ts.Type.(*ast.Ident); ok && ts.Assign.IsValid() && hidden[id.Name] {
						problems = append(problems, ts.Name.Name+" aliases a private model")
					} else {
						problems = append(problems, exposedModelTypes(ts.Name.Name, ts.Type, hidden, typed[f])...)
					}
					if !ts.Assign.IsValid() {
						continue
					}
					ast.Inspect(ts.Type, func(n ast.Node) bool {
						sel, ok := n.(*ast.SelectorExpr)
						if !ok {
							return true
						}
						qualifier, ok := sel.X.(*ast.Ident)
						if ok && strings.HasPrefix(imports[qualifier.Name], modulePath+"/internal/") && !methodFreeScalar(sel.Sel.Name, internalTypes[imports[qualifier.Name]]) {
							problems = append(problems, ts.Name.Name+" aliases internal state or methods")
						}
						return true
					})
				}
			}
		}
	}
	return problems
}

func hideTypeParams(hidden map[string]bool, params *ast.FieldList) {
	if params != nil {
		for _, f := range params.List {
			for _, id := range f.Names {
				delete(hidden, id.Name)
			}
		}
	}
}

func exposedModelTypes(owner string, root ast.Node, private map[string]bool, info *types.Info) []string {
	var problems []string
	var inspect func(ast.Node) bool
	inspect = func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.StructType:
			for _, field := range x.Fields.List {
				if len(field.Names) == 0 && token.IsExported(embeddedTypeName(field.Type)) || slices.ContainsFunc(field.Names, (*ast.Ident).IsExported) {
					ast.Inspect(field.Type, inspect)
				}
			}
			return false
		case *ast.Field:
			ast.Inspect(x.Type, inspect)
			return false
		case *ast.ArrayType:
			ast.Inspect(x.Elt, inspect)
			return false
		case *ast.SelectorExpr:
			return false
		case *ast.Ident:
			if info != nil {
				obj, ok := info.Uses[x].(*types.TypeName)
				if !ok || obj.Pkg() == nil || obj.Parent() != obj.Pkg().Scope() {
					return false
				}
			}
			if private[x.Name] {
				problems = append(problems, owner+" exposes private model "+x.Name)
			}
		}
		return true
	}
	ast.Inspect(root, inspect)
	return problems
}

func methodFreeScalar(name string, files []*ast.File) bool {
	scalar := false
	for _, f := range files {
		for _, decl := range f.Decls {
			switch d := decl.(type) {
			case *ast.GenDecl:
				if d.Tok != token.TYPE {
					continue
				}
				for _, spec := range d.Specs {
					ts := spec.(*ast.TypeSpec)
					if ts.Name.Name == name {
						if id, ok := ts.Type.(*ast.Ident); ok {
							switch id.Name {
							case "bool", "string", "int", "int8", "int16", "int32", "int64", "uint", "uint8", "uint16", "uint32", "uint64", "uintptr", "float32", "float64", "complex64", "complex128":
								scalar = true
							}
						}
					}
				}
			case *ast.FuncDecl:
				if d.Recv == nil || !d.Name.IsExported() {
					continue
				}
				recv := d.Recv.List[0].Type
				if pointer, ok := recv.(*ast.StarExpr); ok {
					recv = pointer.X
				}
				if id, ok := recv.(*ast.Ident); ok && id.Name == name {
					return false
				}
			}
		}
	}
	return scalar
}

func TestPublicModelsAndAliasMethodSets(t *testing.T) {
	packages := map[string][]*ast.File{}
	walkLibrarySources(t, func(name string, file *ast.File) {
		key := modulePath + "/" + path.Dir(name)
		packages[key] = append(packages[key], file)
	})
	typed := map[*ast.File]*types.Info{}
	for _, f := range libraryFiles(t) {
		typed[f.file] = f.info
	}
	for pkg, files := range packages {
		if isPublicImportPath(pkg) {
			for _, problem := range publicModelProblems(files, packages, typed) {
				t.Errorf("%s: %s", pkg, problem)
			}
		}
	}
}

func markdownWithoutFences(text string) string {
	var out strings.Builder
	fence := byte(0)
	length := 0
	for _, line := range strings.Split(text, "\n") {
		trimmed := strings.TrimLeft(line, " ")
		if len(line)-len(trimmed) <= 3 && len(trimmed) >= 3 && (trimmed[0] == '`' || trimmed[0] == '~') {
			n := 0
			for n < len(trimmed) && trimmed[n] == trimmed[0] {
				n++
			}
			if n >= 3 && fence == 0 {
				fence, length = trimmed[0], n
				continue
			}
			if trimmed[0] == fence && n >= length && strings.TrimSpace(trimmed[n:]) == "" {
				fence, length = 0, 0
				continue
			}
		}
		if fence == 0 {
			out.WriteString(line)
			out.WriteByte('\n')
		}
	}
	return out.String()
}

// markdownLinkTargets shares link discovery between hygiene and record gates.
// Inline code can use several backticks and contain shorter backtick runs.
func markdownLinkTargets(text string) []string {
	text = markdownWithoutFences(text)
	var prose strings.Builder
	for len(text) > 0 {
		start := strings.IndexByte(text, '`')
		if start < 0 {
			prose.WriteString(text)
			break
		}
		escapes := 0
		for i := start - 1; i >= 0 && text[i] == '\\'; i-- {
			escapes++
		}
		if escapes%2 != 0 {
			prose.WriteString(text[:start+1])
			text = text[start+1:]
			continue
		}
		n := 1
		for start+n < len(text) && text[start+n] == '`' {
			n++
		}
		end := -1
		for i := start + n; i < len(text); {
			next := strings.IndexByte(text[i:], '`')
			if next < 0 {
				break
			}
			i += next
			length := 1
			for i+length < len(text) && text[i+length] == '`' {
				length++
			}
			if length == n {
				end = i + n
				break
			}
			i += length
		}
		if end < 0 {
			prose.WriteString(text[:start+n])
			text = text[start+n:]
			continue
		}
		prose.WriteString(text[:start])
		prose.WriteByte(' ')
		// Preserve table rows and paragraph boundaries while hiding code links.
		prose.WriteString(strings.Repeat("\n", strings.Count(text[start:end], "\n")))
		text = text[end:]
	}
	var targets []string
	for _, match := range markdownLink.FindAllStringSubmatch(prose.String(), -1) {
		targets = append(targets, strings.TrimSpace(match[2]))
	}
	for _, match := range markdownLinkDefinition.FindAllStringSubmatch(prose.String(), -1) {
		targets = append(targets, match[1])
	}
	return targets
}

var markdownLink = regexp.MustCompile(`\[([^\]]+)\]\(([^)]+)\)`)
var markdownLinkDefinition = regexp.MustCompile(`(?m)^ {0,3}\[[^\]\n]+\]:[ \t]*(?:\n[ \t]*)?(<[^>\n]+>|\S+)`)
var markdownHeading = regexp.MustCompile(`^ {0,3}#{1,6}\s+(.+?)\s*#*\s*$`)
var explicitAnchor = regexp.MustCompile(`(?i)<(?:a|[a-z][a-z0-9]*)\s+[^>]*?(?:id|name)=["']([^"']+)["']`)
var markdownLabel = regexp.MustCompile(`!?\[([^\]]+)\]\([^)]*\)`)
var htmlTag = regexp.MustCompile(`<[^>]+>`)

// Inline code is literal text: <component> inside backticks is not an HTML tag.
func headingText(heading string) string {
	var out strings.Builder
	for len(heading) > 0 {
		start := strings.IndexByte(heading, '`')
		if start < 0 {
			out.WriteString(htmlTag.ReplaceAllString(heading, ""))
			break
		}
		out.WriteString(htmlTag.ReplaceAllString(heading[:start], ""))
		n := 1
		for start+n < len(heading) && heading[start+n] == '`' {
			n++
		}
		heading = heading[start+n:]
		end := strings.Index(heading, strings.Repeat("`", n))
		if end < 0 {
			out.WriteString(heading)
			break
		}
		out.WriteString(heading[:end])
		heading = heading[end+n:]
	}
	return markdownLabel.ReplaceAllString(out.String(), "$1")
}

func markdownAnchors(text string) map[string]bool {
	text = markdownWithoutFences(text)
	anchors := map[string]bool{}
	generated := map[string]bool{}
	for _, match := range explicitAnchor.FindAllStringSubmatch(text, -1) {
		anchors[match[1]] = true
	}
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		heading := ""
		if match := markdownHeading.FindStringSubmatch(line); match != nil {
			heading = match[1]
		} else if i+1 < len(lines) && strings.TrimSpace(line) != "" {
			under := strings.TrimSpace(lines[i+1])
			if len(under) > 0 && (strings.Trim(under, "=") == "" || strings.Trim(under, "-") == "") {
				heading = line
			}
		}
		if heading == "" {
			continue
		}
		heading = headingText(heading)
		var slug strings.Builder
		for _, r := range strings.ToLower(heading) {
			if unicode.IsLetter(r) || unicode.IsNumber(r) || r == '_' || r == '-' {
				slug.WriteRune(r)
			} else if unicode.IsSpace(r) {
				slug.WriteByte('-')
			}
		}
		base, id := slug.String(), slug.String()
		for suffix := 1; generated[id]; suffix++ {
			id = fmt.Sprintf("%s-%d", base, suffix)
		}
		generated[id], anchors[id] = true, true
	}
	return anchors
}

func relativeMarkdownLink(source, target string, published map[string]bool) error {
	if strings.HasPrefix(target, "<") && strings.HasSuffix(target, ">") {
		target = strings.TrimSuffix(strings.TrimPrefix(target, "<"), ">")
	}
	parsed, err := url.Parse(target)
	if err != nil {
		return err
	}
	if strings.EqualFold(parsed.Scheme, "file") {
		return fmt.Errorf("local file URL cannot be opened from the repository")
	}
	if parsed.IsAbs() || parsed.Host != "" || target == "" {
		return nil
	}
	if filepath.IsAbs(filepath.FromSlash(parsed.Path)) {
		return fmt.Errorf("expected a repository-relative path")
	}
	path := source
	if parsed.Path != "" {
		path = filepath.Join(filepath.Dir(source), filepath.FromSlash(parsed.Path))
	}
	if published != nil {
		if !published[path] {
			return fmt.Errorf("target is outside the published files")
		}
		resolved, err := filepath.EvalSymlinks(path)
		if err != nil {
			return err
		}
		if !published[resolved] {
			return fmt.Errorf("target resolves outside the published files")
		}
	}
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	if parsed.Fragment == "" || !strings.EqualFold(filepath.Ext(path), ".md") || info.IsDir() {
		return nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if !markdownAnchors(string(data))[parsed.Fragment] {
		return fmt.Errorf("missing Markdown anchor #%s", parsed.Fragment)
	}
	return nil
}

const (
	internalTestImportPath      = modulePath + "/internal/internaltest"
	ruleExportedConstFieldGoDoc = "exported_const_field_godoc"
)

func isInternalTestImport(imp string) bool {
	return imp == internalTestImportPath || strings.HasPrefix(imp, internalTestImportPath+"/")
}

// internalTestImportProblems reports production files outside internal/internaltest
// that import internal/internaltest or any of its subpackages.
func internalTestImportProblems(relPath string, f *ast.File) []string {
	relPath = filepath.ToSlash(relPath)
	if strings.HasSuffix(relPath, "_test.go") ||
		relPath == "internal/internaltest" ||
		strings.HasPrefix(relPath, "internal/internaltest/") {
		return nil
	}
	var problems []string
	for _, imp := range fileImports(f) {
		if isInternalTestImport(imp) {
			problems = append(problems, fmt.Sprintf("production file %s must not import test-only package %s", relPath, imp))
		}
	}
	return problems
}

// TestInternalTestImportBoundary ensures internal/internaltest (when present)
// is imported only by *_test.go files or helpers inside internal/internaltest/,
// never by production code, without requiring it in responsibilityLayer.
func TestInternalTestImportBoundary(t *testing.T) {
	root := repoRoot(t)
	parsed := productionFiles(t)
	repoFiles, err := repositoryFiles(root)
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	for _, rel := range repoFiles {
		if !strings.HasSuffix(rel, ".go") || strings.HasSuffix(rel, "_test.go") {
			continue
		}
		if strings.HasPrefix(rel, "internal/internaltest/") {
			continue
		}
		var file *ast.File
		if pf, ok := parsed[rel]; ok && pf.file != nil {
			file = pf.file
		} else {
			full := filepath.Join(root, filepath.FromSlash(rel))
			data, err := os.ReadFile(full)
			if err != nil {
				if os.IsNotExist(err) {
					continue
				}
				t.Errorf("read %s: %v", rel, err)
				continue
			}
			if !bytes.Contains(data, []byte("internal/internaltest")) {
				continue
			}
			f, err := parser.ParseFile(fset, full, data, parser.ImportsOnly)
			if err != nil {
				t.Errorf("parse %s: %v", rel, err)
				continue
			}
			file = f
		}
		for _, problem := range internalTestImportProblems(rel, file) {
			t.Error(problem)
		}
	}
}

// exportedConstFieldDocProblems reports exported package-level const/var
// declarations and named exported fields of exported struct types that lack
// GoDoc comments starting with their exported identifier. Anonymous embedded
// fields inherit documentation from the embedded type and are intentionally
// exempt.
func exportedConstFieldDocProblems(fset *token.FileSet, relPath string, f *ast.File) []string {
	var problems []string
	checkDoc := func(name, label string, pos token.Pos, doc, lineComment *ast.CommentGroup) {
		chosen := doc
		if chosen == nil {
			chosen = lineComment
		}
		if chosen == nil || !hasSymbolPrefix(strings.TrimSpace(chosen.Text()), name) {
			problems = append(problems, fmt.Sprintf("%s %s", posLabel(fset, relPath, pos), label))
		}
	}
	var checkStructFields func(owner string, st *ast.StructType)
	checkStructFields = func(owner string, st *ast.StructType) {
		if st == nil || st.Fields == nil {
			return
		}
		for _, field := range st.Fields.List {
			for _, id := range field.Names {
				if !id.IsExported() {
					continue
				}
				label := owner + "." + id.Name
				checkDoc(id.Name, label, id.Pos(), field.Doc, field.Comment)
				if nested, ok := ast.Unparen(field.Type).(*ast.StructType); ok {
					checkStructFields(label, nested)
				}
			}
		}
	}
	for _, decl := range f.Decls {
		gd, ok := decl.(*ast.GenDecl)
		if !ok {
			continue
		}
		switch gd.Tok {
		case token.CONST, token.VAR:
			for _, spec := range gd.Specs {
				vs := spec.(*ast.ValueSpec)
				doc := vs.Doc
				if doc == nil && len(gd.Specs) == 1 {
					doc = gd.Doc
				}
				for _, id := range vs.Names {
					if !id.IsExported() {
						continue
					}
					checkDoc(id.Name, id.Name, id.Pos(), doc, vs.Comment)
				}
			}
		case token.TYPE:
			for _, spec := range gd.Specs {
				ts := spec.(*ast.TypeSpec)
				if !ts.Name.IsExported() {
					continue
				}
				if st, ok := ast.Unparen(ts.Type).(*ast.StructType); ok {
					checkStructFields(ts.Name.Name, st)
				}
			}
		}
	}
	return problems
}

// TestExportedConstVarAndFieldGoDoc ratchets exported const/var and exported
// struct-field GoDoc coverage across public ui/* and x/* packages without
// weakening TestGoDocCommentConventions on exported types and functions.
func TestExportedConstVarAndFieldGoDoc(t *testing.T) {
	counts := map[string]int{}
	details := map[string][]string{}
	walkPublicUIPackages(t, func(rel string, fset *token.FileSet, src uiSource) {
		if strings.HasSuffix(rel, "_test.go") {
			return
		}
		pkg := path.Dir(rel)
		for _, problem := range exportedConstFieldDocProblems(fset, rel, src.syntax) {
			counts[pkg]++
			details[pkg] = append(details[pkg], problem)
		}
	})
	checkCountRatchet(t, ruleExportedConstFieldGoDoc, counts, details)
}
