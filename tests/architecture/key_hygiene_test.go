package architecture_test

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/gallery"
)

var forbiddenKeyFormatVerb = regexp.MustCompile(`%([+#])?[vp]`)

// TestUIKeyHygieneStaticAST enforces automation/accessibility key hygiene
// across all public ui/ packages.
func TestUIKeyHygieneStaticAST(t *testing.T) {
	uiRoot := filepath.Join("..", "..", "ui")
	fset := token.NewFileSet()
	var violations []string

	err := filepath.WalkDir(uiRoot, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(d.Name(), ".go") || strings.HasSuffix(d.Name(), "_test.go") {
			return nil
		}
		file, parseErr := parser.ParseFile(fset, path, nil, 0)
		if parseErr != nil {
			t.Fatalf("parse %s: %v", path, parseErr)
		}
		rel, _ := filepath.Rel(filepath.Join("..", ".."), path)
		rel = filepath.ToSlash(rel)

		ast.Inspect(file, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			sel, ok := call.Fun.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			var keyArg ast.Expr
			var kind string
			switch sel.Sel.Name {
			case "Key":
				if len(call.Args) == 1 {
					keyArg = ast.Unparen(call.Args[0])
					kind = "c.Key"
				}
			case "Owner":
				if id, ok := ast.Unparen(sel.X).(*ast.Ident); ok && id.Name == "overlay" && len(call.Args) == 2 {
					keyArg = ast.Unparen(call.Args[1])
					kind = "overlay.Owner"
				}
			}
			if keyArg == nil {
				return true
			}
			pos := fset.Position(keyArg.Pos())
			report := func(reason string) {
				violations = append(violations, fmt.Sprintf("%s:%d: %s: %s", rel, pos.Line, kind, reason))
			}

			switch expr := keyArg.(type) {
			case *ast.BasicLit:
				if expr.Kind == token.STRING {
					if s, err := strconv.Unquote(expr.Value); err == nil {
						if s == "editor" {
							report(`bare "editor" key collides across components`)
						}
						if strings.ContainsRune(s, '\x00') {
							report(`NUL byte (\x00) in element key`)
						}
					}
				}
			case *ast.UnaryExpr:
				if expr.Op == token.AND {
					report("pointer address (&...) passed directly as element key")
				}
			case *ast.CompositeLit:
				report("raw struct/composite literal passed as element key")
			}

			// Inspect sub-expressions for fmt.Sprintf with %v/%+v/%#v/%p or NUL bytes.
			ast.Inspect(keyArg, func(sub ast.Node) bool {
				switch s := sub.(type) {
				case *ast.BasicLit:
					if s.Kind == token.STRING {
						if unq, err := strconv.Unquote(s.Value); err == nil && strings.ContainsRune(unq, '\x00') {
							report(`NUL byte (\x00) in element key expression`)
						}
					}
				case *ast.CallExpr:
					if csel, ok := s.Fun.(*ast.SelectorExpr); ok && csel.Sel.Name == "Sprintf" && len(s.Args) >= 1 {
						if id, ok := ast.Unparen(csel.X).(*ast.Ident); ok && id.Name == "fmt" {
							if lit, ok := ast.Unparen(s.Args[0]).(*ast.BasicLit); ok && lit.Kind == token.STRING {
								if unq, err := strconv.Unquote(lit.Value); err == nil && forbiddenKeyFormatVerb.MatchString(unq) {
									report(fmt.Sprintf("fmt.Sprintf uses forbidden verb in format %q", unq))
								}
							}
						}
					}
				}
				return true
			})
			return true
		})
		return nil
	})
	if err != nil {
		t.Fatalf("walk ui/: %v", err)
	}
	for _, v := range violations {
		t.Error(v)
	}
}

var stringerType = reflect.TypeOf((*fmt.Stringer)(nil)).Elem()

func inspectElementTreeKeys(t *testing.T, root reflect.Value, route string, bareEditors *int, inspected *int) {
	t.Helper()
	var walk func(v reflect.Value)
	walk = func(v reflect.Value) {
		for v.IsValid() {
			if v.Kind() == reflect.Pointer {
				if v.IsNil() {
					return
				}
				v = v.Elem()
			}
			if v.Kind() != reflect.Struct {
				return
			}
			if kf := v.FieldByName("key"); kf.IsValid() && !kf.IsZero() {
				*inspected++
				var rendered string
				if kf.Kind() == reflect.Interface && !kf.IsNil() {
					elem := kf.Elem()
					switch elem.Kind() {
					case reflect.Pointer:
						// MyGo SDK primitives (e.g. ui.Checkbox/Switch/Collapsible/MenuBase)
						// default to *bool when the caller leaves key implicit; flag any
						// non-bool pointer key passed by library/gallery code.
						if elem.Type().Elem().Kind() != reflect.Bool {
							t.Errorf("%s: pointer element key %s", route, elem.Type().String())
						}
					case reflect.Struct:
						if !elem.Type().Implements(stringerType) {
							t.Errorf("%s: raw struct element key %s (missing fmt.Stringer)", route, elem.Type().String())
						}
					case reflect.String:
						rendered = elem.String()
					}
				}
				if rendered != "" {
					if rendered == "editor" {
						*bareEditors++
					}
					for _, bad := range []string{"0x", "&{", "%v", "\x00", "\n", "\r"} {
						if strings.Contains(rendered, bad) {
							t.Errorf("%s: forbidden substring %q in element key %q", route, bad, rendered)
						}
					}
					if len(rendered) > 160 {
						t.Errorf("%s: oversized element key (%d bytes > 160): %q", route, len(rendered), rendered)
					}
				}
			}
			if first := v.FieldByName("first"); first.IsValid() && first.Kind() == reflect.Pointer && !first.IsNil() {
				walk(first)
			}
			next := v.FieldByName("next")
			if !next.IsValid() || next.Kind() != reflect.Pointer || next.IsNil() {
				return
			}
			v = next
		}
	}
	walk(root)
}

func sweepContextKeys(t *testing.T, c *ui.Context, route string) int {
	t.Helper()
	rt := reflect.ValueOf(c).Elem().FieldByName("rt")
	if !rt.IsValid() || rt.IsNil() {
		return 0
	}
	ctx := rt.Elem().FieldByName("c")
	if !ctx.IsValid() {
		return 0
	}
	bareEditors := 0
	inspected := 0
	for _, field := range []string{"root", "overlay"} {
		f := ctx.FieldByName(field)
		if !f.IsValid() || f.IsNil() {
			continue
		}
		inspectElementTreeKeys(t, f, route, &bareEditors, &inspected)
	}
	if bareEditors > 1 {
		t.Errorf("%s: duplicate bare \"editor\" key collision (%d occurrences)", route, bareEditors)
	}
	return inspected
}

// TestGalleryRuntimeKeyHygieneSweep renders representative gallery modules and
// verifies rendered element keys contain zero pointer/struct dumps, control
// characters, oversized values, or duplicate bare "editor" collisions.
func TestGalleryRuntimeKeyHygieneSweep(t *testing.T) {
	routes := []string{
		"#components",
		"#components/DesignFoundation-01",
		"#components/DesignFoundation-02",
		"#components/ActionCluster-03",
		"#components/Button-01",
		"#components/Menu-01",
		"#components/SessionMenu-01",
		"#components/Tabs-01",
		"#components/Sidebar-01",
		"#components/Input-01",
		"#components/Select-01",
		"#components/Slider-01",
		"#components/Calendar-01",
		"#components/Table-01",
		"#components/TreeTable-01",
		"#components/Dialog-01",
		"#components/Drawer-01",
		"#components/FloatingPanel-01",
		"#components/HoverCard-01",
		"#components/Settings-03",
		"#components/LineChart-01",
		"#components/AreaChart-02",
		"#components/BarChart-01",
		"#components/PieChart-01",
		"#components/ActivityHeatmap-01",
		"#components/ActivityTerrain-01",
		"#components/FileTree-02",
		"#components/CodeBlock-01",
		"#components/CodeEditor-01",
		"#components/DiffViewer-04",
		"#components/MarkdownReader-01",
		"#components/MarkdownEditor-01",
		"#components/SearchResults-01",
		"#components/Composer-01",
		"#components/Composer-04",
		"#components/ModelSelector-01",
		"#components/SpeechBubble-01",
		"#components/ToolCall-01",
		"#components/Working-02",
		"#components/TaskCard-01",
		"#components/TaskMonitor-01",
		"#components/ThreadInfo-01",
		"#components/QuotaPool-01",
		"#components/module/tabs",
		"#components/module/working-state",
	}

	s := gallery.New()
	defer s.Close()
	s.ComponentsOnly = true

	var activeRoute string
	totalInspected := 0
	tt := ui.NewTesterWith(func(c *ui.Context) {
		s.View(c)
		if activeRoute != "" {
			totalInspected += sweepContextKeys(t, c, activeRoute)
		}
	}, 1440, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})

	for _, route := range routes {
		activeRoute = route
		s.RestoreBrowserLocation(route)
		tt.Frame()
		tt.Frame()
	}

	// Also sweep with the top-bar Appearance Drawer open.
	activeRoute = "#components+appearance-drawer"
	s.RestoreBrowserLocation("#components")
	s.Browser.AppearanceDrawerOpen = true
	tt.Frame()
	tt.Frame()
	s.Browser.AppearanceDrawerOpen = false

	// Also sweep with the gallery Command Palette open.
	activeRoute = "#components+command-palette"
	s.Browser.Palette.Open = true
	tt.Frame()
	tt.Frame()
	s.Browser.Palette.Open = false

	if totalInspected < 500 {
		t.Fatalf("runtime key sweep inspected too few keys (%d); check runtime tree traversal", totalInspected)
	}
}
