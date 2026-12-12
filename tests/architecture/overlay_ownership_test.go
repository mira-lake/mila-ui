package architecture_test

import (
	"go/ast"
	"go/types"
	"strings"
	"testing"
)

func TestOverlayOwnership(t *testing.T) {
	for _, msg := range overlayProblems(libraryFiles(t)) {
		t.Error(msg)
	}
}

func overlayProblems(files map[string]productionFile) []string {
	const owner = "internal/uishared/overlay/owner.go Owner"
	actual := map[string]int{}
	for path, f := range files {
		if f.info == nil {
			if n := rawOverlayUses(f.file); n != 0 {
				actual[path] = n
			}
			continue
		}
		declarationNodes(f.file, func(symbol string, decl ast.Decl) {
			if count := typedOverlayUses(decl, f.info); count != 0 {
				key := path + " " + symbol
				if key == owner && !namedFunction(decl, "Owner") {
					key += " (non-function)"
				}
				actual[key] += count
			}
		})
	}
	return symbolDifferences(actual, map[string]int{owner: 1})
}

func namedFunction(d ast.Decl, name string) bool {
	fn, ok := d.(*ast.FuncDecl)
	return ok && fn.Recv == nil && fn.Name.Name == name
}

func packageFunction(obj types.Object, path, name string) bool {
	fn, ok := obj.(*types.Func)
	return ok && fn.Pkg() != nil && fn.Pkg().Path() == path && fn.Name() == name && fn.Parent() == fn.Pkg().Scope()
}

func typedOverlayUses(node ast.Node, info *types.Info) int {
	count := 0
	for n := range ast.Preorder(node) {
		if id, ok := n.(*ast.Ident); ok && packageFunction(info.Uses[id], mygoUIImportPath, "Overlay") {
			count++
		}
	}
	return count
}

// Count the SDK function itself so assigning or passing it still requires
// ownership. Parse with object resolution to distinguish a shadowing local.
func rawOverlayUses(file *ast.File) int {
	imports := importedNames(file)
	var count int
	for ref := range controlReferences(file) {
		if syntaxImportMember(ref, imports, mygoUIImportPath) == "Overlay" {
			count++
		}
	}
	return count
}

func TestRawOverlayUses(t *testing.T) {
	for _, tc := range []struct {
		name, imports, body string
		want                int
	}{
		{"direct", `import "github.com/egoist/mygo/ui"`, `ui.Overlay(build)`, 1},
		{"alias", `import sdk "github.com/egoist/mygo/ui"`, `(sdk.Overlay)(build)`, 1},
		{"function value", `import sdk "github.com/egoist/mygo/ui"`, `show := sdk.Overlay; show(build)`, 1},
		{"multiple uses", `import "github.com/egoist/mygo/ui"`, `ui.Overlay(build); register(ui.Overlay)`, 2},
		{"dot", `import . "github.com/egoist/mygo/ui"`, `Overlay(build)`, 1},
		{"dot function value", `import . "github.com/egoist/mygo/ui"`, `register(Overlay); widgets.Overlay(build)`, 1},
		{"field", `import _ "github.com/egoist/mygo/ui"`, `w:=struct{Overlay func()}{build};w.Overlay()`, 0},
		{"local function", `import _ "github.com/egoist/mygo/ui"`, `Overlay()`, 0},
		{"dot field key", `import . "github.com/egoist/mygo/ui"`, `_ = Element{}; _ = struct{Overlay func()}{Overlay: build}`, 0},
		{"shared owner", `import "github.com/mira-lake/mila-ui/internal/uishared/overlay"`, `overlay.Owner(nil, nil)`, 0},
		{"blank import", `import _ "github.com/egoist/mygo/ui"`, `widgets.Overlay(build)`, 0},
		{"shadowed", `import "github.com/egoist/mygo/ui"`, `ui := widgets; ui.Overlay(build)`, 0},
		{"dot shadowed", `import . "github.com/egoist/mygo/ui"`, `Overlay := build; Overlay()`, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			imports := tc.imports
			use := ""
			if tc.name == "shadowed" {
				use = "var _ ui.Element"
			}
			if tc.name == "dot shadowed" {
				use = "var _ Element"
			}
			if tc.name == "local function" {
				use = "func Overlay(){}"
			}
			src := imports + "\n" + use + `
// The widget method has the same name as the imported function.
type widget struct{}
func(widget) Overlay(func()){}
var widgets widget
func build(){}
func register(func(func())){}
func draw(){` + tc.body + "}"
			f := packageFixture(t, src)[0]
			if got := typedOverlayUses(f.file, f.info); got != tc.want {
				t.Errorf("typed overlay uses = %d, want %d", got, tc.want)
			}
			if got := rawOverlayUses(f.file); got != tc.want {
				t.Fatalf("raw overlay uses = %d, want %d", got, tc.want)
			}
		})
	}
}

func TestRawOverlayOtherPackage(t *testing.T) {
	file, info := runtimeFixture(t, "fixture", `package sample
import "example.org/ui"
var show = ui.Overlay`)
	if typedOverlayUses(file, info) != 0 || rawOverlayUses(file) != 0 {
		t.Fatal("counted another package's Overlay")
	}
}

func TestOverlayOwnerReferenceCount(t *testing.T) {
	const path = "internal/uishared/overlay/owner.go"
	for count := 0; count <= 2; count++ {
		src := `import "github.com/egoist/mygo/ui"
var _ ui.Element
func Owner(){` + strings.Repeat("_=ui.Overlay;", count) + "}"
		f := packageFixture(t, src)[0]
		problems := overlayProblems(map[string]productionFile{path: f})
		if (len(problems) == 0) != (count == 1) {
			t.Errorf("%d owner references: %v", count, problems)
		}
	}
}

func TestOverlayOwnerMustBeFunction(t *testing.T) {
	f := packageFixture(t, `import "github.com/egoist/mygo/ui"
var Owner = ui.Overlay`)[0]
	if len(overlayProblems(map[string]productionFile{"internal/uishared/overlay/owner.go": f})) == 0 {
		t.Fatal("variable received the function exemption")
	}
}

func TestOverlayInactiveFile(t *testing.T) {
	file := parseFixture(t, `package overlay
 import "github.com/egoist/mygo/ui"
 var show=ui.Overlay`)
	files := map[string]productionFile{"internal/uishared/overlay/other_js.go": {file: file}}
	issues := overlayProblems(files)
	if len(issues) != 2 || !strings.Contains(strings.Join(issues, "\n"), "other_js.go") {
		t.Fatal(issues)
	}
}

func TestOverlayOwnershipOutsideOwner(t *testing.T) {
	const path = "internal/uishared/overlay/owner.go"
	f := packageFixture(t, `import sdk "github.com/egoist/mygo/ui"
func Owner(){ sdk.Overlay(func(){}) }
func popover(){ sdk.Overlay(func(){}) }`)[0]
	issues := overlayProblems(map[string]productionFile{path: f})
	if len(issues) != 1 || !strings.Contains(issues[0], path+" popover") {
		t.Errorf("expected only the bypass in popover, got %v", issues)
	}
}
