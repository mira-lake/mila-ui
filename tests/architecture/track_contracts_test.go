package architecture_test

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/build/constraint"
	"go/format"
	"go/parser"
	"go/token"
	"maps"
	"sort"
	"strconv"
	"strings"
	"testing"
)

const (
	nativePlatform = "ui/shortcut/platform_native.go"
	webPlatform    = "ui/shortcut/platform_js.go"
)

type uiSource struct {
	syntax *ast.File
	text   []byte
}

// Check declarations on disk even when the current build excludes the file.
func TestLibraryBuildManifest(t *testing.T) {
	walkLibrarySources(t, func(name string, f *ast.File) {
		if name == nativePlatform || name == webPlatform {
			return
		}
		if problem := portableSourceProblem(name, f); problem != "" {
			t.Errorf("%s: %s", name, problem)
		}
	})

	sources, err := uiSourceFiles()
	if err != nil {
		t.Fatal(err)
	}
	pair := map[string]uiSource{}
	for _, name := range []string{nativePlatform, webPlatform} {
		src, ok := sources.files[name]
		if !ok {
			continue
		}
		// Signature normalization edits its input, so give it a private tree.
		file, err := parser.ParseFile(token.NewFileSet(), name, src.text, parser.ParseComments|parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		pair[name] = uiSource{file, src.text}
	}
	for _, problem := range platformPairProblems(pair) {
		t.Error(problem)
	}
}

func portableSourceProblem(name string, f *ast.File) string {
	// SDK-specific filenames are reserved even without a build directive.
	if strings.HasSuffix(name, "_offi"+"cial.go") || strings.HasSuffix(name, "_enhan"+"ced.go") {
		return "use a single implementation for the module SDK"
	}
	for _, group := range f.Comments {
		for _, c := range group.List {
			if constraint.IsGoBuild(c.Text) || constraint.IsPlusBuild(c.Text) {
				return "unexpected build constraint " + c.Text
			}
		}
	}
	return ""
}

func platformPairProblems(files map[string]uiSource) []string {
	var problems []string
	for name, tag := range map[string]string{nativePlatform: "!js", webPlatform: "js"} {
		f, ok := files[name]
		switch {
		case !ok:
			problems = append(problems, "missing platform source "+name)
		case !hasPlatformConstraint(f, tag):
			problems = append(problems, fmt.Sprintf("%s: want //go:build %s", name, tag))
		}
	}
	if len(problems) == 0 {
		a, b := files[nativePlatform].syntax, files[webPlatform].syntax
		if a.Name.Name != b.Name.Name {
			problems = append(problems, "platform package names differ")
		}
		for _, problem := range platformSignatureProblems(a, b) {
			problems = append(problems, fmt.Sprintf("%s and %s: %s", nativePlatform, webPlatform, problem))
		}
	}
	sort.Strings(problems)
	return problems
}

func hasPlatformConstraint(f uiSource, want string) bool {
	found := false
	for _, group := range f.syntax.Comments {
		for _, comment := range group.List {
			if constraint.IsPlusBuild(comment.Text) {
				return false
			}
			if !constraint.IsGoBuild(comment.Text) {
				continue
			}
			// The Go build scanner recognizes a directive on its own line.
			prefix := f.text[:comment.Slash-f.syntax.FileStart]
			line := prefix[bytes.LastIndexByte(prefix, '\n')+1:]
			if len(bytes.TrimSpace(bytes.TrimPrefix(line, []byte("\ufeff")))) != 0 {
				return false
			}
			expr, err := constraint.Parse(comment.Text)
			if found || comment.Pos() > f.syntax.Package || err != nil || expr.String() != want {
				return false
			}
			found = true
		}
	}
	return found
}

type platformSignature struct {
	text     string
	exported bool
}

// Both platforms provide hostEnv and the same public API. Private helpers
// may be platform-specific, but shared names must have matching signatures.
func platformSignatureProblems(native, web *ast.File) []string {
	a, b := platformSignatures(native), platformSignatures(web)
	var problems []string
	if _, ok := a["hostEnv"]; !ok {
		problems = append(problems, "hostEnv is missing from the native implementation")
	}
	if _, ok := b["hostEnv"]; !ok {
		problems = append(problems, "hostEnv is missing from the web implementation")
	}
	for name, sig := range a {
		peer, shared := b[name]
		switch {
		case !shared && sig.exported:
			problems = append(problems, name+" is missing from the web implementation")
		case shared && sig.text != peer.text:
			problems = append(problems, fmt.Sprintf("%s signature differs (%s vs %s)", name, sig.text, peer.text))
		}
	}
	for name, sig := range b {
		if _, shared := a[name]; !shared && sig.exported {
			problems = append(problems, name+" is missing from the native implementation")
		}
	}
	return problems
}

// Compare source types with parameter and result names erased, including
// names in nested function types. Grouped names still count individually.
func platformSignatures(f *ast.File) map[string]platformSignature {
	signatures := map[string]platformSignature{}
	for _, decl := range f.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Name.Name == "_" || (fn.Recv == nil && fn.Name.Name == "init") {
			continue
		}
		name := fn.Name.Name
		var receiver ast.Expr
		if fn.Recv != nil {
			receiver = fn.Recv.List[0].Type
			name = embeddedTypeName(receiver) + "." + name
		}
		signatures[name] = platformSignature{formatPlatformSignature(f, fn.Type, receiver), fn.Name.IsExported()}
	}
	return signatures
}

func formatPlatformSignature(f *ast.File, signature *ast.FuncType, receiver ast.Expr) string {
	qualifiers := maps.Collect(fileImports(f))

	typeParams := map[string]string{}
	paramIndex := 0
	addTypeParam := func(expr ast.Expr) {
		if id, ok := expr.(*ast.Ident); ok {
			typeParams[id.Name] = fmt.Sprintf("$%d", paramIndex)
			paramIndex++
		}
	}
	if signature.TypeParams != nil {
		for _, field := range signature.TypeParams.List {
			for _, name := range field.Names {
				addTypeParam(name)
			}
		}
	}
	receiver = ast.Unparen(receiver)
	star, pointerReceiver := receiver.(*ast.StarExpr)
	if pointerReceiver {
		receiver = ast.Unparen(star.X)
	}
	switch recv := receiver.(type) {
	case *ast.IndexExpr:
		addTypeParam(recv.Index)
	case *ast.IndexListExpr:
		for _, index := range recv.Indices {
			addTypeParam(index)
		}
	}

	// Normalize only the declaration types. Bodies and receiver variable names
	// are outside the contract. Format with no original layout information.
	var visit func(ast.Node) bool
	visit = func(node ast.Node) bool {
		switch n := node.(type) {
		case *ast.FuncType:
			for _, fields := range []*ast.FieldList{n.TypeParams, n.Params, n.Results} {
				if fields == nil {
					continue
				}
				var positional []*ast.Field
				for _, field := range fields.List {
					copy := &ast.Field{Type: field.Type}
					ast.Inspect(copy.Type, visit)
					for range max(1, len(field.Names)) {
						if fields == n.TypeParams {
							positional = append(positional, &ast.Field{
								Names: []*ast.Ident{ast.NewIdent(fmt.Sprintf("$%d", len(positional)))},
								Type:  field.Type,
							})
						} else {
							positional = append(positional, copy)
						}
					}
				}
				fields.List = positional
			}
			return false
		case *ast.Field:
			// Struct field and interface method names are part of their types.
			ast.Inspect(n.Type, visit)
			return false
		case *ast.Ident:
			if name, ok := typeParams[n.Name]; ok {
				n.Name = name
			}
		case *ast.SelectorExpr:
			if pkg, ok := n.X.(*ast.Ident); ok {
				if importPath, ok := qualifiers[pkg.Name]; ok {
					pkg.Name = strconv.Quote(importPath)
				}
			}
			return false
		}
		return true
	}
	ast.Inspect(signature, visit)
	var out strings.Builder
	if pointerReceiver {
		out.WriteString("pointer receiver ")
	}
	if err := format.Node(&out, token.NewFileSet(), signature); err != nil {
		panic(err)
	}
	return out.String()
}

// TestPublicMotionOptionNaming enforces ReduceMotion for public motion options.
func TestPublicMotionOptionNaming(t *testing.T) {
	walkPublicUIPackages(t, func(name string, _ *token.FileSet, f uiSource) {
		for _, problem := range motionOptionProblems(f.syntax) {
			t.Errorf("%s: %s", name, problem)
		}
	})
}

func motionOptionProblems(f *ast.File) []string {
	var problems []string
	for _, decl := range f.Decls {
		group, ok := decl.(*ast.GenDecl)
		if !ok || group.Tok != token.TYPE {
			continue
		}
		for _, spec := range group.Specs {
			typ := spec.(*ast.TypeSpec)
			body, ok := ast.Unparen(typ.Type).(*ast.StructType)
			if !ok || !typ.Name.IsExported() {
				continue
			}
			for _, field := range body.Fields.List {
				for _, name := range field.Names {
					if name.Name == "ReducedMotion" {
						problems = append(problems, typ.Name.Name+".ReducedMotion: use ReduceMotion")
					}
				}
				if len(field.Names) == 0 && embeddedTypeName(field.Type) == "ReducedMotion" {
					problems = append(problems, typ.Name.Name+".ReducedMotion: use ReduceMotion")
				}
			}
		}
	}
	return problems
}

func embeddedTypeName(expr ast.Expr) string {
	switch typ := ast.Unparen(expr).(type) {
	case *ast.Ident:
		return typ.Name
	case *ast.StarExpr:
		return embeddedTypeName(typ.X)
	case *ast.SelectorExpr:
		return typ.Sel.Name
	case *ast.IndexExpr:
		return embeddedTypeName(typ.X)
	case *ast.IndexListExpr:
		return embeddedTypeName(typ.X)
	}
	return ""
}
