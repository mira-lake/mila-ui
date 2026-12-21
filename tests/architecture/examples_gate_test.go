package architecture_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/printer"
	"go/token"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/mira-lake/mila-ui/internal/gallery"
	"github.com/mira-lake/mila-ui/internal/tools/genexamples/extract"
)

func examplesImportAllowed(impPath, selfPkg string, externalTest bool, std []string) bool {
	if externalTest && impPath == selfPkg {
		return true
	}
	if strings.Contains("/"+impPath+"/", "/internal/") || strings.Contains("/"+impPath+"/", "/vendor/") {
		return false
	}
	if impPath == modulePath+"/tests" || strings.HasPrefix(impPath, modulePath+"/tests/") {
		return false
	}
	return slices.Contains(std, impPath) ||
		impPath == sdkRuntimePath ||
		strings.HasPrefix(impPath, sdkRuntimePath+"/") ||
		isPublicImportPath(impPath)
}

// TestExamplesBlackBoxImports enforces external-consumer purity across examples/:
// production example files may import only Go stdlib, MyGo, and public ui/* or x/* packages;
// external *_test.go files may additionally import their own examples/<pkg> package.
func TestExamplesBlackBoxImports(t *testing.T) {
	root := repoRoot(t)
	examplesRoot := filepath.Join(root, "examples")
	std := standardLibraryImports(t, root)
	std = append(std, standardLibraryImports(t, root, "GOOS=js", "GOARCH=wasm")...)

	fset := token.NewFileSet()
	checkedFiles := 0
	hasTests := make(map[string]bool)
	err := filepath.WalkDir(examplesRoot, func(path string, d os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() || !strings.HasSuffix(d.Name(), ".go") {
			return nil
		}
		checkedFiles++
		dir := filepath.Dir(path)
		hasTests[dir] = hasTests[dir] || strings.HasSuffix(d.Name(), "_test.go")
		file, parseErr := parser.ParseFile(fset, path, nil, parser.ImportsOnly)
		if parseErr != nil {
			t.Errorf("parse %s: %v", path, parseErr)
			return nil
		}
		rel, _ := filepath.Rel(root, path)
		rel = filepath.ToSlash(rel)
		selfPkg := modulePath + "/" + filepath.ToSlash(filepath.Dir(rel))
		externalTest := strings.HasSuffix(d.Name(), "_test.go") && strings.HasSuffix(file.Name.Name, "_test")

		for _, imp := range file.Imports {
			impPath, unquoteErr := strconv.Unquote(imp.Path.Value)
			if unquoteErr != nil {
				t.Errorf("%s: invalid import literal %s: %v", rel, imp.Path.Value, unquoteErr)
				continue
			}
			if !examplesImportAllowed(impPath, selfPkg, externalTest, std) {
				t.Errorf("%s: canonical example must not import %s (only stdlib, MyGo, and public ui/* or x/* APIs are allowed)", rel, impPath)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walk %s: %v", examplesRoot, err)
	}
	for dir, found := range hasTests {
		if !found {
			t.Errorf("%s needs a *_test.go file", dir)
		}
	}
	if checkedFiles == 0 {
		t.Fatalf("expected at least one Go file under %s", examplesRoot)
	}
}

func TestExamplesImportPolicyFixtures(t *testing.T) {
	const self = modulePath + "/examples/button"
	for _, tc := range []struct {
		path           string
		external, want bool
	}{
		{"fmt", false, true},
		{"vendor/extra", false, false},
		{sdkRuntimePath + "/ui", false, true},
		{sdkRuntimePath + "/style", true, true},
		{milaUIPrefix + "button", false, true},
		{milaXPrefix + "session", false, true},
		{milaXPrefix + "session/internal", false, false},
		{milaXPrefix + "vendor", false, false},
		{modulePath + "/xfoo", false, false},
		{modulePath + "/x", false, false},
		{milaXPrefix, false, false},
		{modulePath + "/ui", false, false},
		{self, true, true},
		{self, false, false},
		{modulePath + "/examples/slider", true, false},
		{modulePath + "/internal/gallery", false, false},
		{modulePath + "/internal/uishared/paintutil", true, false},
		{modulePath + "/tests/internal/testkit", true, false},
		{modulePath + "/tests/button", true, false},
		{sdkRuntimePath + "/internal/reactive", false, false},
		{"example.org/other", false, false},
	} {
		if got := examplesImportAllowed(tc.path, self, tc.external, []string{"fmt", "vendor/extra"}); got != tc.want {
			t.Errorf("examplesImportAllowed(%q, external=%t) = %t, want %t", tc.path, tc.external, got, tc.want)
		}
	}
}

func listCompiledExampleFiles(root string) (map[string]bool, error) {
	cmd := exec.Command("go", "list", "-json", "./examples/...")
	cmd.Dir = root
	cmd.Env = append(os.Environ(), "CGO_ENABLED=0")
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("go list -json ./examples/...: %w: %s", err, strings.TrimSpace(stderr.String()))
	}
	type listPkg struct {
		Dir     string
		GoFiles []string
	}
	compiled := make(map[string]bool)
	dec := json.NewDecoder(&stdout)
	for {
		var pkg listPkg
		if err := dec.Decode(&pkg); err == io.EOF {
			break
		} else if err != nil {
			return nil, fmt.Errorf("decode go list output: %w", err)
		}
		for _, f := range pkg.GoFiles {
			compiled[filepath.Clean(filepath.Join(pkg.Dir, f))] = true
		}
	}
	return compiled, nil
}

func checkExampleSourcesCompiled(examplesDir string, examples []extract.Example, compiledFiles map[string]bool) []string {
	var problems []string
	for _, ex := range examples {
		abs := filepath.Clean(filepath.Join(examplesDir, filepath.FromSlash(ex.SourceFile)))
		if !compiledFiles[abs] {
			problems = append(problems, fmt.Sprintf("%s (%s): //mila:example source file is not part of compiled go list ./examples/...", ex.Code, ex.SourcePath))
		}
	}
	return problems
}

func TestCheckCompiledExampleSourcesFixtures(t *testing.T) {
	tmp := t.TempDir()
	examplesDir := filepath.Join(tmp, "examples")
	write := func(rel, content string) {
		t.Helper()
		p := filepath.Join(examplesDir, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("button/button.go", "package buttonexamples\n//mila:example Button-01\nfunc Button01() { _ = 1 }\n")
	write("button/_draft.go", "package buttonexamples\n//mila:example Button-02\nfunc Draft() { _ = 2 }\n")
	write("button/ignored.go", "//go:build ignore\n\npackage buttonexamples\n//mila:example Button-03\nfunc Ignored() { _ = 3 }\n")

	examples, err := extract.DiscoverExamples(examplesDir)
	if err != nil {
		t.Fatalf("DiscoverExamples: %v", err)
	}
	compiled := map[string]bool{
		filepath.Clean(filepath.Join(examplesDir, "button/button.go")): true,
	}
	problems := checkExampleSourcesCompiled(examplesDir, examples, compiled)
	if len(problems) != 2 {
		t.Fatalf("got %d problems, want 2 (_draft.go and ignored.go): %v", len(problems), problems)
	}
	joined := strings.Join(problems, "\n")
	for _, want := range []string{"_draft.go", "ignored.go"} {
		if !strings.Contains(joined, want) {
			t.Fatalf("expected problem naming %s, got:\n%s", want, joined)
		}
	}
	if strings.Contains(joined, "button/button.go") {
		t.Fatalf("compiled file should not be reported: %s", joined)
	}
}

func checkExampleMigrationCoverage(inspected map[string]gallery.FormCodeInspection, discovered map[string]bool) []string {
	var problems []string
	ordinaryCode := make(map[string]bool)
	readingForms := make(map[string]bool)
	for code, insp := range inspected {
		if insp.IsReading {
			readingForms[code] = true
			continue
		}
		if !insp.HasStatic && !insp.HasDynamic {
			continue
		}
		ordinaryCode[code] = true
	}
	ordinaryDiscovered := make(map[string]bool)
	for code := range discovered {
		formCode, section, hasSection := extract.SplitCode(code)
		if hasSection {
			if !extract.ValidSectionSlug(section) {
				problems = append(problems, fmt.Sprintf("%s: //mila:example has invalid section slug %q", code, section))
				continue
			}
			if !readingForms[formCode] {
				problems = append(problems, fmt.Sprintf("%s: //mila:example section directive targets non-reading form %s", code, formCode))
			}
			continue
		}
		ordinaryDiscovered[code] = true
		if !ordinaryCode[code] {
			problems = append(problems, fmt.Sprintf("%s: //mila:example targets a reading or zero-code form", code))
		}
	}
	for code := range ordinaryCode {
		if !ordinaryDiscovered[code] {
			problems = append(problems, fmt.Sprintf("%s: ordinary code-bearing form has no compiled //mila:example source under examples/", code))
		}
	}
	slices.Sort(problems)
	return problems
}

type readingSectionBinding struct {
	FormCode  string
	SectionID string
	BoundCode string // non-empty iff Code is literally compiledExample("<lit>")
	RawCode   string // non-empty when Code is present but not a direct compiledExample("<lit>") call
	Location  string
}

type readingPageInspection struct {
	SectionIDs       map[string][]string
	Bindings         map[string][]readingSectionBinding
	UnreachableCalls []string
}

func formatASTExpr(fset *token.FileSet, expr ast.Expr) string {
	var buf bytes.Buffer
	if err := printer.Fprint(&buf, fset, expr); err != nil {
		return fmt.Sprintf("%T", expr)
	}
	return buf.String()
}

func isNilExpr(expr ast.Expr) bool {
	id, ok := ast.Unparen(expr).(*ast.Ident)
	return ok && id.Name == "nil"
}

func litFieldExpr(lit *ast.CompositeLit, field string) ast.Expr {
	for _, elt := range lit.Elts {
		kv, ok := elt.(*ast.KeyValueExpr)
		if !ok {
			continue
		}
		if id, ok := kv.Key.(*ast.Ident); ok && id.Name == field {
			return kv.Value
		}
	}
	return nil
}

func evalGalleryStringExpr(expr ast.Expr, consts map[string]ast.Expr, visiting map[string]bool) (string, bool) {
	switch x := ast.Unparen(expr).(type) {
	case *ast.BasicLit:
		if x.Kind != token.STRING {
			return "", false
		}
		s, err := strconv.Unquote(x.Value)
		return s, err == nil
	case *ast.Ident:
		if visiting[x.Name] {
			return "", false
		}
		rhs, ok := consts[x.Name]
		if !ok {
			return "", false
		}
		visiting[x.Name] = true
		v, ok := evalGalleryStringExpr(rhs, consts, visiting)
		delete(visiting, x.Name)
		return v, ok
	case *ast.BinaryExpr:
		if x.Op != token.ADD {
			return "", false
		}
		l, lok := evalGalleryStringExpr(x.X, consts, visiting)
		r, rok := evalGalleryStringExpr(x.Y, consts, visiting)
		return l + r, lok && rok
	}
	return "", false
}

func extractCompiledExampleCall(expr ast.Expr) (string, bool) {
	call, ok := ast.Unparen(expr).(*ast.CallExpr)
	if !ok || len(call.Args) != 1 {
		return "", false
	}
	id, ok := ast.Unparen(call.Fun).(*ast.Ident)
	if !ok || id.Name != "compiledExample" {
		return "", false
	}
	lit, ok := ast.Unparen(call.Args[0]).(*ast.BasicLit)
	if !ok || lit.Kind != token.STRING {
		return "", false
	}
	code, err := strconv.Unquote(lit.Value)
	return code, err == nil && code != ""
}

func singleReturnExpr(body *ast.BlockStmt) ast.Expr {
	if body == nil {
		return nil
	}
	var ret ast.Expr
	count := 0
	ast.Inspect(body, func(n ast.Node) bool {
		if _, isLit := n.(*ast.FuncLit); isLit {
			return false
		}
		rs, ok := n.(*ast.ReturnStmt)
		if !ok {
			return true
		}
		if len(rs.Results) == 1 {
			ret = rs.Results[0]
			count++
		}
		return false
	})
	if count == 1 {
		return ret
	}
	return nil
}

func stateReceiverMethodName(fn *ast.FuncDecl) (string, bool) {
	if fn.Recv == nil || len(fn.Recv.List) != 1 || fn.Name == nil {
		return "", false
	}
	t := ast.Unparen(fn.Recv.List[0].Type)
	if star, ok := t.(*ast.StarExpr); ok {
		t = ast.Unparen(star.X)
	}
	id, ok := t.(*ast.Ident)
	return fn.Name.Name, ok && id.Name == "State"
}

func isDocumentExampleOptionsLit(lit *ast.CompositeLit) bool {
	if lit == nil || lit.Type == nil {
		return false
	}
	id, ok := ast.Unparen(lit.Type).(*ast.Ident)
	return ok && id.Name == "documentExampleOptions"
}

func inspectReadingPageBindings(galleryDir string) (readingPageInspection, error) {
	entries, err := os.ReadDir(galleryDir)
	if err != nil {
		return readingPageInspection{}, fmt.Errorf("read %s: %w", galleryDir, err)
	}
	fset := token.NewFileSet()
	files := make(map[string]*ast.File)
	consts := make(map[string]ast.Expr)
	topFuncs := make(map[string]*ast.FuncDecl)
	stateMethods := make(map[string]*ast.FuncDecl)

	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") || strings.HasPrefix(name, "examples_gen") {
			continue
		}
		f, parseErr := parser.ParseFile(fset, filepath.Join(galleryDir, name), nil, parser.SkipObjectResolution)
		if parseErr != nil {
			return readingPageInspection{}, fmt.Errorf("parse %s: %w", filepath.Join(galleryDir, name), parseErr)
		}
		files[name] = f
		for _, decl := range f.Decls {
			switch d := decl.(type) {
			case *ast.GenDecl:
				if d.Tok != token.CONST {
					continue
				}
				var prev []ast.Expr
				for _, spec := range d.Specs {
					vs, ok := spec.(*ast.ValueSpec)
					if !ok {
						continue
					}
					vals := vs.Values
					if len(vals) == 0 {
						vals = prev
					} else {
						prev = vals
					}
					for i, id := range vs.Names {
						if id.Name != "_" && i < len(vals) {
							consts[id.Name] = vals[i]
						}
					}
				}
			case *ast.FuncDecl:
				if d.Recv == nil && d.Name != nil {
					topFuncs[d.Name.Name] = d
				} else if methodName, ok := stateReceiverMethodName(d); ok {
					stateMethods[methodName] = d
				}
			}
		}
	}

	entriesFile, ok := files["catalog_entries.go"]
	if !ok {
		return readingPageInspection{}, fmt.Errorf("missing %s", filepath.Join(galleryDir, "catalog_entries.go"))
	}

	var sliceLit *ast.CompositeLit
	for _, decl := range entriesFile.Decls {
		gd, ok := decl.(*ast.GenDecl)
		if !ok || gd.Tok != token.VAR {
			continue
		}
		for _, spec := range gd.Specs {
			vs, ok := spec.(*ast.ValueSpec)
			if !ok {
				continue
			}
			for i, id := range vs.Names {
				if id.Name != "catalogEntries" || i >= len(vs.Values) {
					continue
				}
				val := ast.Unparen(vs.Values[i])
				if lit, ok := val.(*ast.CompositeLit); ok {
					sliceLit = lit
				} else if call, ok := val.(*ast.CallExpr); ok && len(call.Args) == 1 {
					if lit, ok := ast.Unparen(call.Args[0]).(*ast.CompositeLit); ok {
						sliceLit = lit
					}
				}
			}
		}
	}
	if sliceLit == nil {
		return readingPageInspection{}, fmt.Errorf("%s: missing catalogEntries table", filepath.Join(galleryDir, "catalog_entries.go"))
	}

	resolveCompositeReturn := func(expr ast.Expr) *ast.CompositeLit {
		switch x := ast.Unparen(expr).(type) {
		case *ast.CompositeLit:
			return x
		case *ast.CallExpr:
			var fn *ast.FuncDecl
			switch fun := ast.Unparen(x.Fun).(type) {
			case *ast.Ident:
				fn = topFuncs[fun.Name]
			case *ast.SelectorExpr:
				fn = stateMethods[fun.Sel.Name]
			}
			if fn == nil {
				return nil
			}
			if ret := singleReturnExpr(fn.Body); ret != nil {
				if lit, ok := ast.Unparen(ret).(*ast.CompositeLit); ok {
					return lit
				}
			}
		}
		return nil
	}

	locOf := func(pos token.Pos) string {
		p := fset.PositionFor(pos, false)
		return fmt.Sprintf("%s:%d", filepath.Base(p.Filename), p.Line)
	}

	out := readingPageInspection{
		SectionIDs: make(map[string][]string),
		Bindings:   make(map[string][]readingSectionBinding),
	}
	visitedExamples := make(map[*ast.CompositeLit]bool)

	for _, elt := range sliceLit.Elts {
		var (
			formCode        string
			readingSections ast.Expr
		)
		switch x := ast.Unparen(elt).(type) {
		case *ast.CompositeLit:
			rs := litFieldExpr(x, "readingSections")
			if rs == nil || isNilExpr(rs) {
				continue
			}
			codeExpr := litFieldExpr(x, "Code")
			code, ok := evalGalleryStringExpr(codeExpr, consts, map[string]bool{})
			if !ok {
				return readingPageInspection{}, fmt.Errorf("%s: unable to resolve reading page Code", locOf(x.Pos()))
			}
			formCode, readingSections = code, rs
		case *ast.CallExpr:
			id, ok := ast.Unparen(x.Fun).(*ast.Ident)
			if !ok || id.Name != "catalogIdentity" || len(x.Args) != 3 {
				continue
			}
			entryLit := resolveCompositeReturn(x.Args[2])
			if entryLit == nil {
				continue
			}
			rs := litFieldExpr(entryLit, "readingSections")
			if rs == nil || isNilExpr(rs) {
				continue
			}
			code, ok := evalGalleryStringExpr(x.Args[0], consts, map[string]bool{})
			if !ok {
				return readingPageInspection{}, fmt.Errorf("%s: unable to resolve reading page Code", locOf(x.Args[0].Pos()))
			}
			formCode, readingSections = code, rs
		default:
			continue
		}

		// Resolve readingSections: func(s *State) []documentReadingSection { return ... }
		fnLit, ok := ast.Unparen(readingSections).(*ast.FuncLit)
		if !ok {
			return readingPageInspection{}, fmt.Errorf("%s (%s): readingSections must be a function literal", formCode, locOf(readingSections.Pos()))
		}
		sectionsSlice := resolveCompositeReturn(singleReturnExpr(fnLit.Body))
		if sectionsSlice == nil {
			return readingPageInspection{}, fmt.Errorf("%s (%s): unable to statically resolve []documentReadingSection literal", formCode, locOf(fnLit.Pos()))
		}

		out.SectionIDs[formCode] = nil
		out.Bindings[formCode] = nil

		for _, secElt := range sectionsSlice.Elts {
			secLit := resolveCompositeReturn(secElt)
			if secLit == nil {
				return readingPageInspection{}, fmt.Errorf("%s (%s): unable to statically resolve documentReadingSection element", formCode, locOf(secElt.Pos()))
			}
			idExpr := litFieldExpr(secLit, "ID")
			sectionID, ok := evalGalleryStringExpr(idExpr, consts, map[string]bool{})
			if !ok || sectionID == "" {
				return readingPageInspection{}, fmt.Errorf("%s (%s): documentReadingSection missing static ID", formCode, locOf(secLit.Pos()))
			}
			out.SectionIDs[formCode] = append(out.SectionIDs[formCode], sectionID)

			bodyExpr := litFieldExpr(secLit, "Body")
			if bodyExpr == nil {
				continue
			}
			ast.Inspect(bodyExpr, func(n ast.Node) bool {
				call, ok := n.(*ast.CallExpr)
				if !ok || len(call.Args) != 1 {
					return true
				}
				sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
				if !ok || sel.Sel.Name != "documentExample" {
					return true
				}
				optLit, ok := ast.Unparen(call.Args[0]).(*ast.CompositeLit)
				if !ok {
					out.Bindings[formCode] = append(out.Bindings[formCode], readingSectionBinding{
						FormCode:  formCode,
						SectionID: sectionID,
						RawCode:   formatASTExpr(fset, call.Args[0]),
						Location:  locOf(call.Pos()),
					})
					return true
				}
				visitedExamples[optLit] = true
				codeExpr := litFieldExpr(optLit, "Code")
				if codeExpr == nil {
					return true
				}
				if s, isLit := evalGalleryStringExpr(codeExpr, nil, nil); isLit && s == "" {
					return true
				}
				binding := readingSectionBinding{
					FormCode:  formCode,
					SectionID: sectionID,
					Location:  locOf(codeExpr.Pos()),
				}
				if key, isCompiled := extractCompiledExampleCall(codeExpr); isCompiled {
					binding.BoundCode = key
				} else {
					binding.RawCode = formatASTExpr(fset, codeExpr)
				}
				out.Bindings[formCode] = append(out.Bindings[formCode], binding)
				return true
			})
		}
	}

	// Defense-in-depth: fail if any non-test documentExampleOptions with non-empty Code
	// lives outside the inspected reading-page sections.
	fileNames := make([]string, 0, len(files))
	for name := range files {
		fileNames = append(fileNames, name)
	}
	slices.Sort(fileNames)
	for _, name := range fileNames {
		ast.Inspect(files[name], func(n ast.Node) bool {
			lit, ok := n.(*ast.CompositeLit)
			if !ok || !isDocumentExampleOptionsLit(lit) || visitedExamples[lit] {
				return true
			}
			codeExpr := litFieldExpr(lit, "Code")
			if codeExpr == nil {
				return true
			}
			if s, isLit := evalGalleryStringExpr(codeExpr, nil, nil); isLit && s == "" {
				return true
			}
			out.UnreachableCalls = append(out.UnreachableCalls, fmt.Sprintf("%s: documentExampleOptions with non-empty Code (%s) is outside any inspected reading-page section", locOf(lit.Pos()), formatASTExpr(fset, codeExpr)))
			return true
		})
	}
	slices.Sort(out.UnreachableCalls)
	return out, nil
}

func checkReadingPageBindingsAndParity(
	inspected map[string]gallery.FormCodeInspection,
	readingInsp readingPageInspection,
	readingExamples map[string][]extract.Example,
	exported map[string][]string,
) []string {
	var problems []string
	problems = append(problems, readingInsp.UnreachableCalls...)

	readingForms := make([]string, 0)
	readingFormSet := make(map[string]bool)
	for code, insp := range inspected {
		if insp.IsReading {
			readingForms = append(readingForms, code)
			readingFormSet[code] = true
		}
	}
	slices.Sort(readingForms)

	for formCode, exs := range readingExamples {
		if !readingFormSet[formCode] {
			for _, ex := range exs {
				problems = append(problems, fmt.Sprintf("%s (%s): section directive targets non-reading form %s", ex.Code, ex.SourceFile, formCode))
			}
		}
	}

	for _, formCode := range readingForms {
		insp := inspected[formCode]
		staticIDs, hasStatic := readingInsp.SectionIDs[formCode]
		if !hasStatic {
			problems = append(problems, fmt.Sprintf("%s: reading page not resolved by static AST inspection", formCode))
			continue
		}
		if !slices.Equal(staticIDs, insp.ReadingSectionIDs) {
			problems = append(problems, fmt.Sprintf("%s: static reading section IDs %v differ from runtime sections %v", formCode, staticIDs, insp.ReadingSectionIDs))
		}

		exs := readingExamples[formCode]
		exampleByCode := make(map[string]extract.Example, len(exs))
		for _, ex := range exs {
			exampleByCode[ex.Code] = ex
		}

		bindings := readingInsp.Bindings[formCode]
		boundSeen := make(map[string]bool, len(bindings))
		wantSnippets := make([]string, 0, len(bindings))
		wantCodes := make([]string, 0, len(bindings))
		bindingsValid := true

		for _, b := range bindings {
			wantCode := formCode + "#" + b.SectionID
			if b.BoundCode == "" {
				bindingsValid = false
				problems = append(problems, fmt.Sprintf("%s (%s): reading-page documentExampleOptions.Code must call compiledExample(%q), got %s", wantCode, b.Location, wantCode, b.RawCode))
				continue
			}
			if b.BoundCode != wantCode {
				bindingsValid = false
				problems = append(problems, fmt.Sprintf("%s (%s): reading-page section misbound compiledExample(%q), want compiledExample(%q)", wantCode, b.Location, b.BoundCode, wantCode))
				continue
			}
			if boundSeen[b.BoundCode] {
				bindingsValid = false
				problems = append(problems, fmt.Sprintf("%s (%s): duplicate reading-page binding for %s", formCode, b.Location, b.BoundCode))
				continue
			}
			boundSeen[b.BoundCode] = true
			ex, ok := exampleByCode[b.BoundCode]
			if !ok {
				bindingsValid = false
				problems = append(problems, fmt.Sprintf("%s (%s): reading-page section binds compiledExample(%q) with no matching //mila:example under examples/", wantCode, b.Location, b.BoundCode))
				continue
			}
			wantSnippets = append(wantSnippets, ex.Snippet)
			wantCodes = append(wantCodes, ex.Code)
		}

		for _, ex := range exs {
			if !boundSeen[ex.Code] {
				problems = append(problems, fmt.Sprintf("%s (%s): discovered //mila:example has no matching reading-page documentExampleOptions binding in %s", ex.Code, ex.SourceFile, formCode))
			}
		}

		snippets, ok := exported[formCode]
		if !ok {
			problems = append(problems, fmt.Sprintf("%s: reading page missing from cmd/mila-ui-mcp/gallery-examples.json", formCode))
			continue
		}
		if bindingsValid {
			if len(snippets) != len(wantSnippets) {
				problems = append(problems, fmt.Sprintf("%s: gallery-examples.json has %d snippet(s), want %d in render order", formCode, len(snippets), len(wantSnippets)))
			}
			for i := range min(len(snippets), len(wantSnippets)) {
				if snippets[i] != wantSnippets[i] {
					problems = append(problems, fmt.Sprintf("%s: gallery-examples.json[%d] differs from rendered section %s in exact render order", formCode, i, wantCodes[i]))
				}
			}
		}
	}

	slices.Sort(problems)
	return problems
}

func TestExampleMigrationCoverageFixtures(t *testing.T) {
	inspected := map[string]gallery.FormCodeInspection{
		"Button-01":           {Code: "button.Button(...)", HasStatic: true},
		"Button-02":           {Code: "", HasDynamic: true},
		"FileTree-01":         {},
		"DesignFoundation-01": {IsReading: true, ReadingSectionIDs: []string{"surfaces", "colors", "governance"}},
	}
	// Complete 100% coverage (ordinary + reading-page section directives) passes.
	if probs := checkExampleMigrationCoverage(inspected, map[string]bool{
		"Button-01":                    true,
		"Button-02":                    true,
		"DesignFoundation-01#surfaces": true,
		"DesignFoundation-01#colors":   true,
	}); len(probs) != 0 {
		t.Fatalf("complete coverage reported problems: %v", probs)
	}
	// Silent regression: Button-01 directive removed while identical static Code remains.
	probs := checkExampleMigrationCoverage(inspected, map[string]bool{"Button-02": true})
	if len(probs) != 1 || !strings.Contains(probs[0], "Button-01") {
		t.Fatalf("expected silent regression error for Button-01, got: %v", probs)
	}
	// Reading or zero-code form targeted by bare directive fails.
	probs = checkExampleMigrationCoverage(inspected, map[string]bool{"Button-01": true, "Button-02": true, "FileTree-01": true})
	if len(probs) != 1 || !strings.Contains(probs[0], "FileTree-01") {
		t.Fatalf("expected zero-code target error, got: %v", probs)
	}
	probs = checkExampleMigrationCoverage(inspected, map[string]bool{"Button-01": true, "Button-02": true, "DesignFoundation-01": true})
	if len(probs) != 1 || !strings.Contains(probs[0], "DesignFoundation-01") {
		t.Fatalf("expected bare reading-page target error, got: %v", probs)
	}
	// Non-reading form targeted by section directive fails.
	probs = checkExampleMigrationCoverage(inspected, map[string]bool{"Button-01": true, "Button-02": true, "Button-01#primary": true})
	if len(probs) != 1 || !strings.Contains(probs[0], "Button-01#primary") {
		t.Fatalf("expected non-reading section directive error, got: %v", probs)
	}
}

func TestExamplesReadingPageBindingFixtures(t *testing.T) {
	inspected := map[string]gallery.FormCodeInspection{
		"DesignFoundation-01": {IsReading: true, ReadingSectionIDs: []string{"surfaces", "colors", "governance"}},
	}
	readingExamples := map[string][]extract.Example{
		"DesignFoundation-01": {
			{Code: "DesignFoundation-01#colors", FormCode: "DesignFoundation-01", Section: "colors", SourceFile: "foundation/overview.go", Snippet: "c := 2"},
			{Code: "DesignFoundation-01#surfaces", FormCode: "DesignFoundation-01", Section: "surfaces", SourceFile: "foundation/overview.go", Snippet: "s := 1"},
		},
	}

	writeFixture := func(t *testing.T, sectionsSrc string) readingPageInspection {
		t.Helper()
		dir := t.TempDir()
		write := func(name, content string) {
			if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		write("catalog_entries.go", `package gallery
var catalogEntries = organizeCatalog([]CatalogEntry{
	{Code: "DesignFoundation-01", readingSections: func(s *State) []documentReadingSection { return s.foundationSections() }},
})
`)
		write("foundation.go", sectionsSrc)
		res, err := inspectReadingPageBindings(dir)
		if err != nil {
			t.Fatalf("inspectReadingPageBindings: %v", err)
		}
		return res
	}

	validSrc := `package gallery
func (s *State) foundationSections() []documentReadingSection {
	return []documentReadingSection{
		{ID: "surfaces", Body: func(float32) {
			s.documentExample(documentExampleOptions{ID: "foundation-surfaces", Code: compiledExample("DesignFoundation-01#surfaces")})
		}},
		s.colorsSection(),
		{ID: "governance", Body: func(float32) {}},
	}
}
func (s *State) colorsSection() documentReadingSection {
	return documentReadingSection{ID: "colors", Body: func(float32) {
		s.documentExample(documentExampleOptions{ID: "foundation-colors", Code: compiledExample("DesignFoundation-01#colors")})
	}}
}
`
	t.Run("valid ordered bindings pass", func(t *testing.T) {
		res := writeFixture(t, validSrc)
		probs := checkReadingPageBindingsAndParity(inspected, res, readingExamples, map[string][]string{
			"DesignFoundation-01": {"s := 1", "c := 2"},
		})
		if len(probs) != 0 {
			t.Fatalf("expected 0 problems for valid reading page, got: %v", probs)
		}
	})

	t.Run("missing section binding fails", func(t *testing.T) {
		src := `package gallery
func (s *State) foundationSections() []documentReadingSection {
	return []documentReadingSection{
		{ID: "surfaces", Body: func(float32) {
			s.documentExample(documentExampleOptions{ID: "foundation-surfaces", Code: compiledExample("DesignFoundation-01#surfaces")})
		}},
		{ID: "colors", Body: func(float32) {}},
		{ID: "governance", Body: func(float32) {}},
	}
}
`
		res := writeFixture(t, src)
		probs := checkReadingPageBindingsAndParity(inspected, res, readingExamples, map[string][]string{
			"DesignFoundation-01": {"s := 1"},
		})
		joined := strings.Join(probs, "\n")
		if !strings.Contains(joined, "DesignFoundation-01#colors") || !strings.Contains(joined, "no matching reading-page documentExampleOptions binding") {
			t.Fatalf("expected missing binding error for DesignFoundation-01#colors, got:\n%s", joined)
		}
	})

	t.Run("same-text handwritten constant fails", func(t *testing.T) {
		src := `package gallery
const foundationSurfaceCode = "s := 1"
func (s *State) foundationSections() []documentReadingSection {
	return []documentReadingSection{
		{ID: "surfaces", Body: func(float32) {
			s.documentExample(documentExampleOptions{ID: "foundation-surfaces", Code: foundationSurfaceCode})
		}},
		{ID: "colors", Body: func(float32) {
			s.documentExample(documentExampleOptions{ID: "foundation-colors", Code: compiledExample("DesignFoundation-01#colors")})
		}},
		{ID: "governance", Body: func(float32) {}},
	}
}
`
		res := writeFixture(t, src)
		// Even with gallery-examples.json containing the exact same snippet text, handwritten constant must fail.
		probs := checkReadingPageBindingsAndParity(inspected, res, readingExamples, map[string][]string{
			"DesignFoundation-01": {"s := 1", "c := 2"},
		})
		joined := strings.Join(probs, "\n")
		if !strings.Contains(joined, "must call compiledExample") || !strings.Contains(joined, "foundationSurfaceCode") {
			t.Fatalf("expected handwritten constant rejection, got:\n%s", joined)
		}
	})

	t.Run("swapped or misbound section keys fail", func(t *testing.T) {
		src := `package gallery
func (s *State) foundationSections() []documentReadingSection {
	return []documentReadingSection{
		{ID: "surfaces", Body: func(float32) {
			s.documentExample(documentExampleOptions{ID: "foundation-surfaces", Code: compiledExample("DesignFoundation-01#colors")})
		}},
		{ID: "colors", Body: func(float32) {
			s.documentExample(documentExampleOptions{ID: "foundation-colors", Code: compiledExample("DesignFoundation-01#surfaces")})
		}},
		{ID: "governance", Body: func(float32) {}},
	}
}
`
		res := writeFixture(t, src)
		// Even if gallery-examples.json is regenerated to match the swapped render order, swapped keys must fail.
		probs := checkReadingPageBindingsAndParity(inspected, res, readingExamples, map[string][]string{
			"DesignFoundation-01": {"c := 2", "s := 1"},
		})
		joined := strings.Join(probs, "\n")
		if !strings.Contains(joined, `misbound compiledExample("DesignFoundation-01#colors"), want compiledExample("DesignFoundation-01#surfaces")`) ||
			!strings.Contains(joined, `misbound compiledExample("DesignFoundation-01#surfaces"), want compiledExample("DesignFoundation-01#colors")`) {
			t.Fatalf("expected swapped key rejection for both sections, got:\n%s", joined)
		}
	})

	t.Run("render-order mismatch in gallery-examples.json fails", func(t *testing.T) {
		res := writeFixture(t, validSrc)
		probs := checkReadingPageBindingsAndParity(inspected, res, readingExamples, map[string][]string{
			"DesignFoundation-01": {"c := 2", "s := 1"},
		})
		joined := strings.Join(probs, "\n")
		if !strings.Contains(joined, "gallery-examples.json[0]") || !strings.Contains(joined, "exact render order") {
			t.Fatalf("expected exact render-order mismatch error, got:\n%s", joined)
		}
	})

	t.Run("bound section without discovered directive fails", func(t *testing.T) {
		res := writeFixture(t, validSrc)
		partialExamples := map[string][]extract.Example{
			"DesignFoundation-01": {
				{Code: "DesignFoundation-01#surfaces", FormCode: "DesignFoundation-01", Section: "surfaces", SourceFile: "foundation/overview.go", Snippet: "s := 1"},
			},
		}
		probs := checkReadingPageBindingsAndParity(inspected, res, partialExamples, map[string][]string{
			"DesignFoundation-01": {"s := 1", "c := 2"},
		})
		joined := strings.Join(probs, "\n")
		if !strings.Contains(joined, `compiledExample("DesignFoundation-01#colors")`) || !strings.Contains(joined, "no matching //mila:example") {
			t.Fatalf("expected missing directive error for DesignFoundation-01#colors, got:\n%s", joined)
		}
	})

	t.Run("unreachable documentExampleOptions with handwritten Code fails", func(t *testing.T) {
		src := validSrc + `
func (s *State) sneakyHelper() {
	s.documentExample(documentExampleOptions{ID: "sneaky", Code: "handwritten := 1"})
}
`
		res := writeFixture(t, src)
		probs := checkReadingPageBindingsAndParity(inspected, res, readingExamples, map[string][]string{
			"DesignFoundation-01": {"s := 1", "c := 2"},
		})
		joined := strings.Join(probs, "\n")
		if !strings.Contains(joined, "outside any inspected reading-page section") {
			t.Fatalf("expected unreachable documentExampleOptions error, got:\n%s", joined)
		}
	})
}

// TestExamplesDirectivesAndGalleryParity enforces:
//  1. Static LoadCatalogCodes and LoadReadingCodes match runtime gallery metadata exactly.
//  2. Every //mila:example source file participates in compiled `go list ./examples/...`.
//  3. Generated lookup files match disk cleanly.
//  4. 100% of ordinary code-bearing Gallery forms have a compiled //mila:example
//     source (zero dynamic BuildCode and zero handwritten static regressions),
//     and reading-page section directives (<FormCode>#<section>) target reading pages only.
//  5. Migrated ordinary Gallery forms use static compiled Code (BuildCode == nil)
//     and match cmd/mila-ui-mcp/gallery-examples.json 1-to-1 verbatim; reading pages
//     export their compiled section snippets verbatim in cmd/mila-ui-mcp/gallery-examples.json.
func TestExamplesDirectivesAndGalleryParity(t *testing.T) {
	root := repoRoot(t)
	examplesDir := filepath.Join(root, "examples")
	galleryDir := filepath.Join(root, "internal", "gallery")

	staticCatalog, err := extract.LoadCatalogCodes(galleryDir)
	if err != nil {
		t.Fatalf("LoadCatalogCodes: %v", err)
	}
	staticReading, err := extract.LoadReadingCodes(galleryDir)
	if err != nil {
		t.Fatalf("LoadReadingCodes: %v", err)
	}
	runtimeCatalog := make(map[string]bool)
	for _, entry := range gallery.Catalog() {
		runtimeCatalog[entry.Code] = true
	}
	for code := range runtimeCatalog {
		if !staticCatalog[code] {
			t.Errorf("LoadCatalogCodes missed runtime catalog code %q", code)
		}
	}
	for code := range staticCatalog {
		if !runtimeCatalog[code] {
			t.Errorf("LoadCatalogCodes returned extra code %q not in gallery.Catalog()", code)
		}
	}

	inspected := gallery.InspectAllFormCodes()
	runtimeReading := make(map[string]bool)
	for code, insp := range inspected {
		if insp.IsReading {
			runtimeReading[code] = true
		}
	}
	for code := range runtimeReading {
		if !staticReading[code] {
			t.Errorf("LoadReadingCodes missed runtime reading form %q", code)
		}
	}
	for code := range staticReading {
		if !runtimeReading[code] {
			t.Errorf("LoadReadingCodes returned extra non-reading form %q", code)
		}
	}

	examples, err := extract.DiscoverExamples(examplesDir)
	if err != nil {
		t.Fatalf("discover canonical examples: %v", err)
	}
	if len(examples) == 0 {
		t.Fatal("expected at least one //mila:example canonical example under examples/")
	}
	if err := extract.ValidateCodes(examples, runtimeCatalog, runtimeReading); err != nil {
		t.Fatal(err)
	}

	compiledFiles, err := listCompiledExampleFiles(root)
	if err != nil {
		t.Fatal(err)
	}
	for _, problem := range checkExampleSourcesCompiled(examplesDir, examples, compiledFiles) {
		t.Error(problem)
	}

	outPath := filepath.Join(galleryDir, "examples_gen.go")
	if err := extract.SyncDir(outPath, "gallery", examples, 900, true); err != nil {
		t.Errorf("generated lookup drift: %v", err)
	}

	discoveredSet := make(map[string]bool, len(examples))
	for _, ex := range examples {
		discoveredSet[ex.Code] = true
	}
	for _, problem := range checkExampleMigrationCoverage(inspected, discoveredSet) {
		t.Error(problem)
	}

	assetPath := filepath.Join(root, "cmd", "mila-ui-mcp", "gallery-examples.json")
	rawJSON, err := os.ReadFile(assetPath)
	if err != nil {
		t.Fatalf("read %s: %v", assetPath, err)
	}
	var exported map[string][]string
	if err := json.Unmarshal(rawJSON, &exported); err != nil {
		t.Fatalf("decode %s: %v", assetPath, err)
	}

	readingExamples := make(map[string][]extract.Example)
	for _, ex := range examples {
		formCode, _, hasSection := extract.SplitCode(ex.Code)
		if hasSection {
			readingExamples[formCode] = append(readingExamples[formCode], ex)
			continue
		}

		insp := inspected[ex.Code]
		if insp.HasDynamic {
			t.Errorf("%s (%s): migrated gallery form must not use dynamic BuildCode", ex.Code, ex.SourceFile)
		}
		if !insp.HasStatic {
			t.Errorf("%s (%s): migrated gallery form has empty static Code", ex.Code, ex.SourceFile)
		} else if insp.Code != ex.Snippet {
			t.Errorf("%s (%s): gallery static Code differs from AST-extracted example\ngot:\n%s\nwant:\n%s", ex.Code, ex.SourceFile, insp.Code, ex.Snippet)
		}
		if insp.SourcePath != ex.SourcePath {
			t.Errorf("%s (%s): generated sourcePath = %q, want %q", ex.Code, ex.SourceFile, insp.SourcePath, ex.SourcePath)
		}

		snippets, ok := exported[ex.Code]
		if !ok {
			t.Errorf("%s: missing from cmd/mila-ui-mcp/gallery-examples.json", ex.Code)
			continue
		}
		if len(snippets) != 1 {
			t.Errorf("%s: gallery-examples.json has %d snippet(s), want 1", ex.Code, len(snippets))
			continue
		}
		if snippets[0] != ex.Snippet {
			t.Errorf("%s: gallery-examples.json differs from AST-extracted example\ngot:\n%s\nwant:\n%s", ex.Code, snippets[0], ex.Snippet)
		}
	}

	readingInsp, err := inspectReadingPageBindings(galleryDir)
	if err != nil {
		t.Fatalf("inspectReadingPageBindings: %v", err)
	}
	for _, problem := range checkReadingPageBindingsAndParity(inspected, readingInsp, readingExamples, exported) {
		t.Error(problem)
	}
}
