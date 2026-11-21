package architecture_test

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/build/constraint"
	"go/format"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
)

const officialSuffix = "_official.go"
const enhancedSuffix = "_enhanced.go"

type uiSource struct {
	syntax *ast.File
	text   []byte
}

// TestDualTrackPairContracts checks both SDK variants directly from source.
func TestDualTrackPairContracts(t *testing.T) {
	files := map[string]uiSource{}
	err := walkUISource(t, func(name string) bool {
		return strings.HasSuffix(name, officialSuffix) || strings.HasSuffix(name, enhancedSuffix)
	}, func(name string, f uiSource) {
		files[name] = f
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, problem := range dualTrackProblems(files) {
		t.Error(problem)
	}
}

func dualTrackProblems(files map[string]uiSource) []string {
	var problems []string
	for name, f := range files {
		suffix, peerSuffix, tag := officialSuffix, enhancedSuffix, "!mila_enhanced"
		if strings.HasSuffix(name, enhancedSuffix) {
			suffix, peerSuffix, tag = enhancedSuffix, officialSuffix, "mila_enhanced"
		}
		if !hasTrackBuildConstraint(f, tag) {
			problems = append(problems, fmt.Sprintf("%s: want //go:build %s", name, tag))
		}
		peerName := strings.TrimSuffix(name, suffix) + peerSuffix
		peer, ok := files[peerName]
		if !ok {
			problems = append(problems, fmt.Sprintf("%s: missing counterpart %s", name, peerName))
			continue
		}
		if suffix == officialSuffix {
			for _, problem := range trackSignatureProblems(f.syntax, peer.syntax) {
				problems = append(problems, fmt.Sprintf("%s and %s: %s", name, peerName, problem))
			}
		}
	}
	sort.Strings(problems)
	return problems
}

func hasTrackBuildConstraint(f uiSource, want string) bool {
	found := false
	for _, group := range f.syntax.Comments {
		if group.Pos() > f.syntax.Package {
			break
		}
		for _, comment := range group.List {
			if !constraint.IsGoBuild(comment.Text) {
				continue
			}
			// The Go build scanner recognizes a directive on its own line.
			prefix := f.text[:comment.Slash-f.syntax.FileStart]
			line := prefix[bytes.LastIndexByte(prefix, '\n')+1:]
			if len(bytes.TrimSpace(bytes.TrimPrefix(line, []byte("\ufeff")))) != 0 {
				continue
			}
			expr, err := constraint.Parse(comment.Text)
			if found || err != nil || expr.String() != want {
				return false
			}
			found = true
		}
	}
	return found
}

type trackSignature struct {
	text     string
	exported bool
}

// The paired files share every exported function and method, plus every
// private declaration with the same name and receiver base type on both
// tracks. A private declaration present on just one track is implementation
// detail, as in working/text_enhanced.go. Init hooks have no callable name.
func trackSignatureProblems(official, enhanced *ast.File) []string {
	a, b := trackSignatures(official), trackSignatures(enhanced)
	var problems []string
	for name, sig := range a {
		peer, shared := b[name]
		switch {
		case !shared && sig.exported:
			problems = append(problems, name+" is missing from the enhanced track")
		case shared && sig.text != peer.text:
			problems = append(problems, fmt.Sprintf("%s signature differs (%s vs %s)", name, sig.text, peer.text))
		}
	}
	for name, sig := range b {
		if _, shared := a[name]; !shared && sig.exported {
			problems = append(problems, name+" is missing from the official track")
		}
	}
	return problems
}

// Compare source types with parameter and result names erased, including
// names in nested function types. Grouped names still count individually.
func trackSignatures(f *ast.File) map[string]trackSignature {
	signatures := map[string]trackSignature{}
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
		signatures[name] = trackSignature{formatTrackSignature(f, fn.Type, receiver), fn.Name.IsExported()}
	}
	return signatures
}

func formatTrackSignature(f *ast.File, signature *ast.FuncType, receiver ast.Expr) string {
	qualifiers := map[string]string{}
	for _, imp := range f.Imports {
		importPath, _ := strconv.Unquote(imp.Path.Value)
		name := path.Base(importPath)
		if imp.Name != nil {
			name = imp.Name.Name
		}
		qualifiers[name] = importPath
	}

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

// TestPublicMotionOptionNaming reserves ReduceMotion for new exported fields.
func TestPublicMotionOptionNaming(t *testing.T) {
	err := walkUISource(t, nil, func(name string, f uiSource) {
		for _, problem := range motionOptionProblems(path.Dir(name), f.syntax) {
			t.Errorf("%s: %s", name, problem)
		}
	})
	if err != nil {
		t.Fatal(err)
	}
}

func motionOptionProblems(pkg string, f *ast.File) []string {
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
				if typ.Name.Name == "Options" && (pkg == "ui/messagenav" || pkg == "ui/tableofcontents") && len(field.Names) > 0 {
					continue // Existing Options.ReducedMotion public fields.
				}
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

func walkUISource(t *testing.T, include func(string) bool, check func(string, uiSource)) error {
	t.Helper()
	root := repoRoot(t)
	return filepath.WalkDir(filepath.Join(root, "ui"), func(file string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() || filepath.Ext(file) != ".go" {
			return nil
		}
		name, err := filepath.Rel(root, file)
		if err != nil {
			return err
		}
		name = filepath.ToSlash(name)
		if include != nil && !include(name) {
			return nil
		}
		source, err := os.ReadFile(file)
		if err != nil {
			return err
		}
		f, err := parser.ParseFile(token.NewFileSet(), file, source, parser.ParseComments|parser.SkipObjectResolution)
		if err == nil {
			check(name, uiSource{f, source})
		}
		return err
	})
}
