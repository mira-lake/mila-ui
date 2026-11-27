package architecture_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestOverlayOwnership(t *testing.T) {
	// A component file leaves this table when its last raw overlay adopts an owner.
	limits := map[string]int{"ui/diffviewer/viewer.go": 1}
	root := repoRoot(t)
	paths, err := repositoryFiles(root)
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	for _, path := range paths {
		rel, ok := strings.CutPrefix(path, "ui/")
		if !ok || !strings.HasSuffix(rel, ".go") {
			continue
		}
		pkg, _, _ := strings.Cut(rel, "/")
		if pkg == "surface" || pkg == "sidebar" {
			continue
		}
		file, err := parser.ParseFile(fset, filepath.Join(root, path), nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		got := rawOverlayUses(file)
		if got == 0 {
			continue
		}
		limit := limits[path]
		if got > limit {
			t.Errorf("%s: raw ui.Overlay uses = %d, limit %d; use overlay.Owner", path, got, limit)
		} else if got < limit {
			t.Errorf("%s: lower the raw ui.Overlay limit from %d to %d", path, limit, got)
		}
		delete(limits, path)
	}
	for path := range limits {
		t.Errorf("%s: no raw ui.Overlay uses remain; remove its limit", path)
	}
}

// Count the SDK function itself so assigning or passing it still requires
// ownership. Parse with object resolution to distinguish a shadowing local.
func rawOverlayUses(file *ast.File) int {
	names := map[string]bool{}
	for _, spec := range file.Imports {
		path, _ := strconv.Unquote(spec.Path.Value)
		if path == mygoUIImportPath {
			name := "ui"
			if spec.Name != nil {
				name = spec.Name.Name
			}
			if name != "_" {
				names[name] = true
			}
		}
	}
	if len(names) == 0 {
		return 0
	}
	var count int
	if names["."] {
		for _, id := range file.Unresolved {
			if id.Name == "Overlay" {
				count++
			}
		}
	}
	for n := range ast.Preorder(file) {
		sel, ok := n.(*ast.SelectorExpr)
		if !ok || sel.Sel.Name != "Overlay" {
			continue
		}
		pkg, ok := ast.Unparen(sel.X).(*ast.Ident)
		if ok && pkg.Obj == nil && names[pkg.Name] {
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
		{"direct", `import "github.com/egoist/mygo/ui"`, `ui.Overlay(c, build)`, 1},
		{"alias", `import sdk "github.com/egoist/mygo/ui"`, `(sdk.Overlay)(c, build)`, 1},
		{"function value", `import sdk "github.com/egoist/mygo/ui"`, `show := sdk.Overlay; show(c, build)`, 1},
		{"multiple uses", `import "github.com/egoist/mygo/ui"`, `ui.Overlay(c, build); register(ui.Overlay)`, 2},
		{"dot", `import . "github.com/egoist/mygo/ui"`, `Overlay(c, build)`, 1},
		{"dot function value", `import . "github.com/egoist/mygo/ui"`, `register(Overlay); widgets.Overlay(c, build)`, 1},
		{"other package", `import "example.org/ui"`, `ui.Overlay(c, build)`, 0},
		{"blank import", `import _ "github.com/egoist/mygo/ui"`, `widgets.Overlay(c, build)`, 0},
		{"shadowed", `import "github.com/egoist/mygo/ui"`, `ui := widgets; ui.Overlay(c, build)`, 0},
		{"dot shadowed", `import . "github.com/egoist/mygo/ui"`, `Overlay := build; Overlay()`, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			file := parseFixture(t, "package sample\n"+tc.imports+"\nfunc draw() {"+tc.body+"}")
			if got := rawOverlayUses(file); got != tc.want {
				t.Fatalf("raw overlay uses = %d, want %d", got, tc.want)
			}
		})
	}
}
