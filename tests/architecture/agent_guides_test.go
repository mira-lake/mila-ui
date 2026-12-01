package architecture_test

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/token"
	"io/fs"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"

	"github.com/mira-lake/mila-ui/internal/gallery"
)

const (
	agentGuidesSourceDir = ".agents/skills/mila-ui/references/components"
	agentGuidesEmbedDir  = "internal/gallery/agent_guides_gen"

	// Flip to true once every canonical component guide has been authored.
	requireAllAgentGuides = false
)

var extendedAgentGuides = map[string]bool{
	"button":            true,
	"calendar":          true,
	"code-editor":       true,
	"composer":          true,
	"design-foundation": true,
	"diff-viewer":       true,
	"file-tree":         true,
	"input":             true,
	"markdown":          true,
	"menu":              true,
	"picker":            true,
	"table":             true,
	"working":           true,
}

var (
	agentGuideSlugPattern     = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)
	agentGuideFilePattern     = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*\.md$`)
	agentGuideFormCodePattern = regexp.MustCompile(`\b([A-Z][A-Za-z0-9]*)-([0-9]{2,})(?:\.\.(?:([A-Z][A-Za-z0-9]*)-)?([0-9]{2,}))?\b`)
	agentGuideStructDump      = regexp.MustCompile(`\btype\s+[A-Z][A-Za-z0-9_]*\s+struct\s*\{`)
	agentGuideLayerTag        = regexp.MustCompile(`\bL[0-3]\b`)
	agentGuideInternalPath    = regexp.MustCompile(`\binternal/`)
	agentGuideWindowsPath     = regexp.MustCompile(`[A-Za-z]:\\`)
	agentGuideMaintainerRef   = regexp.MustCompile(`\b(?:scripts/generate-[a-z0-9_-]+\.py|scripts/check(?:\.sh|-[a-z0-9_-]+\.py)|catalog_entries\.go|agent_guides_gen)\b`)
	agentGuideWildcardSym     = regexp.MustCompile(`\b[A-Za-z][A-Za-z0-9_]*\.[A-Z][A-Za-z0-9_]*\*`)
	agentGuideQualifiedSym    = regexp.MustCompile(`(?:^|[^A-Za-z0-9_./])([a-z][a-z0-9_]*)\.([A-Z][A-Za-z0-9_]*(?:\[[^\]]+\])?(?:\.[A-Z][A-Za-z0-9_]*(?:\[[^\]]+\])?)*)`)
	agentGuideUnqualifiedSym  = regexp.MustCompile(`(?:^|[^A-Za-z0-9_./])([A-Z][A-Za-z0-9_]*)(?:\[[^\]]+\])?\.([A-Z][A-Za-z0-9_]*(?:\[[^\]]+\])?(?:\.[A-Z][A-Za-z0-9_]*(?:\[[^\]]+\])?)*)`)
)

// TestSkillStandalonePortability verifies that copying only .agents/skills/mila-ui/
// into an isolated directory leaves zero escaping, broken, or missing-anchor links.
func TestSkillStandalonePortability(t *testing.T) {
	root := repoRoot(t)
	srcSkill := filepath.Join(root, skillDirectory)
	dstSkill := filepath.Join(t.TempDir(), "mila-ui")

	err := filepath.WalkDir(srcSkill, func(srcPath string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(srcSkill, srcPath)
		if err != nil {
			return err
		}
		dstPath := filepath.Join(dstSkill, rel)
		if d.IsDir() {
			return os.MkdirAll(dstPath, 0o755)
		}
		data, err := os.ReadFile(srcPath)
		if err != nil {
			return err
		}
		return os.WriteFile(dstPath, data, 0o644)
	})
	if err != nil {
		t.Fatalf("copy standalone skill tree: %v", err)
	}

	resolvedRoot, err := filepath.EvalSymlinks(dstSkill)
	if err != nil {
		t.Fatal(err)
	}

	mdCount := 0
	err = filepath.WalkDir(dstSkill, func(filePath string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || filepath.Ext(filePath) != ".md" {
			return err
		}
		mdCount++
		relFile, _ := filepath.Rel(dstSkill, filePath)
		data, err := os.ReadFile(filePath)
		if err != nil {
			t.Errorf("%s: read: %v", relFile, err)
			return nil
		}
		for _, target := range markdownLinkTargets(string(data)) {
			if err := checkStandaloneSkillLink(resolvedRoot, filePath, target); err != nil {
				t.Errorf("%s: invalid link %q: %v", filepath.ToSlash(relFile), target, err)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if mdCount == 0 {
		t.Fatal("standalone skill tree contained zero Markdown files")
	}
}

func checkStandaloneSkillLink(skillRoot, sourceFile, rawTarget string) error {
	target := strings.TrimSpace(rawTarget)
	if strings.HasPrefix(target, "<") && strings.HasSuffix(target, ">") {
		target = strings.TrimSuffix(strings.TrimPrefix(target, "<"), ">")
	}
	if target == "" {
		return fmt.Errorf("empty link target")
	}
	parsed, err := url.Parse(target)
	if err != nil {
		return err
	}
	switch strings.ToLower(parsed.Scheme) {
	case "http", "https", "mailto":
		return nil
	case "":
		if parsed.Host != "" {
			return fmt.Errorf("protocol-relative external link %q is not allowed", target)
		}
	default:
		return fmt.Errorf("unsupported URI scheme %q", parsed.Scheme)
	}
	if filepath.IsAbs(filepath.FromSlash(parsed.Path)) {
		return fmt.Errorf("absolute path escapes standalone skill")
	}
	dest := sourceFile
	if parsed.Path != "" {
		dest = filepath.Join(filepath.Dir(sourceFile), filepath.FromSlash(parsed.Path))
	}
	cleaned := filepath.Clean(dest)
	rel, err := filepath.Rel(skillRoot, cleaned)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return fmt.Errorf("target escapes standalone skill root")
	}
	info, err := os.Stat(cleaned)
	if err != nil {
		return fmt.Errorf("target does not exist in standalone skill: %w", err)
	}
	resolved, err := filepath.EvalSymlinks(cleaned)
	if err != nil {
		return err
	}
	relResolved, err := filepath.Rel(skillRoot, resolved)
	if err != nil || relResolved == ".." || strings.HasPrefix(relResolved, ".."+string(filepath.Separator)) {
		return fmt.Errorf("target resolves outside standalone skill root")
	}
	if parsed.Fragment == "" || !strings.EqualFold(filepath.Ext(cleaned), ".md") || info.IsDir() {
		return nil
	}
	targetData, err := os.ReadFile(cleaned)
	if err != nil {
		return err
	}
	if !markdownAnchors(string(targetData))[parsed.Fragment] {
		return fmt.Errorf("missing Markdown anchor #%s", parsed.Fragment)
	}
	return nil
}

// TestAgentGuidesEmbedParity enforces exact filename and byte-for-byte parity
// between canonical Skill component guides and Gallery embedded copies.
func TestAgentGuidesEmbedParity(t *testing.T) {
	root := repoRoot(t)
	canonical := readMarkdownDirExact(t, filepath.Join(root, agentGuidesSourceDir))
	embedded := readMarkdownDirExact(t, filepath.Join(root, agentGuidesEmbedDir))

	if len(canonical) == 0 {
		t.Fatalf("no component guides found under %s", agentGuidesSourceDir)
	}
	for name, want := range canonical {
		got, ok := embedded[name]
		if !ok {
			t.Errorf("%s: missing embedded copy for %s (run python3 scripts/generate-agent-guides.py)", agentGuidesEmbedDir, name)
			continue
		}
		if !bytes.Equal(got, want) {
			t.Errorf("%s/%s differs from canonical %s/%s (run python3 scripts/generate-agent-guides.py)", agentGuidesEmbedDir, name, agentGuidesSourceDir, name)
		}
	}
	for name := range embedded {
		if _, ok := canonical[name]; !ok {
			t.Errorf("%s: orphan embedded guide %s has no canonical source under %s", agentGuidesEmbedDir, name, agentGuidesSourceDir)
		}
	}
}

func readMarkdownDirExact(t *testing.T, dir string) map[string][]byte {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read %s: %v", dir, err)
	}
	files := make(map[string][]byte, len(entries))
	for _, entry := range entries {
		if entry.IsDir() {
			t.Errorf("%s: unexpected subdirectory %s", dir, entry.Name())
			continue
		}
		if filepath.Ext(entry.Name()) != ".md" {
			t.Errorf("%s: unexpected non-Markdown file %s", dir, entry.Name())
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, entry.Name()))
		if err != nil {
			t.Fatalf("read %s/%s: %v", dir, entry.Name(), err)
		}
		files[entry.Name()] = data
	}
	return files
}

type uiTypeSymbol struct {
	methods  map[string]bool
	fields   map[string]string // exported field name -> declared type ident (when simple/pointer in package)
	embedded []string
	hasClose bool
}

type uiPackageSymbols struct {
	relPath       string
	pkgName       string
	symbols       map[string]bool
	types         map[string]*uiTypeSymbol
	closeTypes    []string
	funcCloseDeps map[string]map[string]bool // exported func/type -> close types referenced in its signature/struct
}

type publicUISymbolIndex struct {
	byPath map[string]*uiPackageSymbols
	byName map[string][]string // package clause name -> full relative package paths
}

func loadPublicUISymbolIndex(t *testing.T) *publicUISymbolIndex {
	t.Helper()
	idx := &publicUISymbolIndex{
		byPath: map[string]*uiPackageSymbols{},
		byName: map[string][]string{},
	}
	type rawPkgAST struct {
		pkg   *uiPackageSymbols
		files []*ast.File
	}
	raw := map[string]*rawPkgAST{}

	walkPublicUIPackages(t, func(rel string, _ *token.FileSet, source uiSource) {
		if strings.HasSuffix(rel, "_test.go") {
			return
		}
		pkgPath := path.Dir(rel)
		entry := raw[pkgPath]
		if entry == nil {
			pkg := &uiPackageSymbols{
				relPath:       pkgPath,
				pkgName:       source.syntax.Name.Name,
				symbols:       map[string]bool{},
				types:         map[string]*uiTypeSymbol{},
				funcCloseDeps: map[string]map[string]bool{},
			}
			entry = &rawPkgAST{pkg: pkg}
			raw[pkgPath] = entry
			idx.byPath[pkgPath] = pkg
			idx.byName[pkg.pkgName] = append(idx.byName[pkg.pkgName], pkgPath)
		}
		entry.files = append(entry.files, source.syntax)
	})

	for pkgName := range idx.byName {
		slices.Sort(idx.byName[pkgName])
	}

	for _, entry := range raw {
		pkg := entry.pkg
		ensureType := func(name string) *uiTypeSymbol {
			ts := pkg.types[name]
			if ts == nil {
				ts = &uiTypeSymbol{
					methods: map[string]bool{},
					fields:  map[string]string{},
				}
				pkg.types[name] = ts
			}
			return ts
		}
		// Pass 1: collect exported symbols, structs, methods, and Close() types.
		for _, file := range entry.files {
			for _, decl := range file.Decls {
				switch d := decl.(type) {
				case *ast.FuncDecl:
					if !d.Name.IsExported() {
						continue
					}
					if d.Recv == nil {
						pkg.symbols[d.Name.Name] = true
						continue
					}
					if len(d.Recv.List) > 0 {
						recvName := receiverBaseTypeName(d.Recv.List[0].Type)
						if recvName != "" && ast.IsExported(recvName) {
							ts := ensureType(recvName)
							ts.methods[d.Name.Name] = true
							if d.Name.Name == "Close" {
								ts.hasClose = true
							}
						}
					}
				case *ast.GenDecl:
					for _, spec := range d.Specs {
						switch s := spec.(type) {
						case *ast.TypeSpec:
							if !s.Name.IsExported() {
								continue
							}
							pkg.symbols[s.Name.Name] = true
							ts := ensureType(s.Name.Name)
							if st, ok := s.Type.(*ast.StructType); ok && st.Fields != nil {
								for _, f := range st.Fields.List {
									typeName := simpleTypeIdent(f.Type)
									if len(f.Names) == 0 {
										if typeName != "" && ast.IsExported(typeName) {
											ts.fields[typeName] = typeName
											ts.embedded = append(ts.embedded, typeName)
										}
										continue
									}
									for _, name := range f.Names {
										if name.IsExported() {
											ts.fields[name.Name] = typeName
										}
									}
								}
							}
						case *ast.ValueSpec:
							for _, name := range s.Names {
								if name.IsExported() {
									pkg.symbols[name.Name] = true
								}
							}
						}
					}
				}
			}
		}

		// Promote fields and methods from same-package embedded structs.
		for range 4 {
			changed := false
			for _, ts := range pkg.types {
				for _, emb := range ts.embedded {
					parent := pkg.types[emb]
					if parent == nil {
						continue
					}
					for m := range parent.methods {
						if !ts.methods[m] {
							ts.methods[m] = true
							changed = true
						}
					}
					for f, ft := range parent.fields {
						if _, exists := ts.fields[f]; !exists {
							ts.fields[f] = ft
							changed = true
						}
					}
					if parent.hasClose && !ts.hasClose {
						ts.hasClose = true
						changed = true
					}
				}
			}
			if !changed {
				break
			}
		}

		closeSet := map[string]bool{}
		for name, ts := range pkg.types {
			if ts.hasClose {
				pkg.closeTypes = append(pkg.closeTypes, name)
				closeSet[name] = true
			}
		}
		slices.Sort(pkg.closeTypes)

		// Pass 2: record direct same-package type references per exported func/type
		// so split guides can determine which Close() types their entry points use.
		directRefs := map[string]map[string]bool{}
		addRef := func(owner, target string) {
			if target == "" {
				return
			}
			if directRefs[owner] == nil {
				directRefs[owner] = map[string]bool{}
			}
			directRefs[owner][target] = true
		}
		for _, file := range entry.files {
			for _, decl := range file.Decls {
				switch d := decl.(type) {
				case *ast.FuncDecl:
					if d.Recv != nil || !d.Name.IsExported() {
						continue
					}
					collectIdentsInFieldList(d.Type.Params, func(id string) { addRef(d.Name.Name, id) })
					collectIdentsInFieldList(d.Type.Results, func(id string) { addRef(d.Name.Name, id) })
				case *ast.GenDecl:
					for _, spec := range d.Specs {
						if ts, ok := spec.(*ast.TypeSpec); ok && ts.Name.IsExported() {
							ast.Inspect(ts.Type, func(n ast.Node) bool {
								if id, ok := n.(*ast.Ident); ok && ast.IsExported(id.Name) {
									addRef(ts.Name.Name, id.Name)
								}
								return true
							})
						}
					}
				}
			}
		}
		for owner := range pkg.symbols {
			deps := map[string]bool{}
			visited := map[string]bool{}
			var walk func(name string)
			walk = func(name string) {
				if visited[name] {
					return
				}
				visited[name] = true
				if closeSet[name] {
					deps[name] = true
				}
				for ref := range directRefs[name] {
					if _, isType := pkg.types[ref]; isType {
						walk(ref)
					}
				}
			}
			walk(owner)
			if len(deps) > 0 {
				pkg.funcCloseDeps[owner] = deps
			}
		}
	}
	return idx
}

func receiverBaseTypeName(expr ast.Expr) string {
	for {
		switch e := expr.(type) {
		case *ast.StarExpr:
			expr = e.X
		case *ast.IndexExpr:
			expr = e.X
		case *ast.IndexListExpr:
			expr = e.X
		case *ast.Ident:
			return e.Name
		default:
			return ""
		}
	}
}

func simpleTypeIdent(expr ast.Expr) string {
	switch e := expr.(type) {
	case *ast.Ident:
		return e.Name
	case *ast.StarExpr:
		return simpleTypeIdent(e.X)
	case *ast.IndexExpr:
		return simpleTypeIdent(e.X)
	case *ast.IndexListExpr:
		return simpleTypeIdent(e.X)
	default:
		return ""
	}
}

func collectIdentsInFieldList(list *ast.FieldList, visit func(string)) {
	if list == nil {
		return
	}
	for _, field := range list.List {
		ast.Inspect(field.Type, func(n ast.Node) bool {
			if id, ok := n.(*ast.Ident); ok && ast.IsExported(id.Name) {
				visit(id.Name)
			}
			return true
		})
	}
}

type agentGuideSpec struct {
	slug            string
	packages        []string
	extended        bool
	body            string
	sections        map[string]string
	sectionOrder    []string
	nonblankLines   int
	totalBytes      int
	summaryNonEmpty bool
}

// TestAgentGuidesSchemaAndSymbols runs fail-closed structural, symbol, Close()
// lifecycle, reverse form-set, and public-hygiene checks on every authored
// component guide as an individual named subtest.
func TestAgentGuidesSchemaAndSymbols(t *testing.T) {
	root := repoRoot(t)
	symbolIndex := loadPublicUISymbolIndex(t)

	formsByGuide := map[string][]string{}
	canonicalSlugs := map[string]bool{"surface": true}
	for _, entry := range gallery.Catalog() {
		if !agentGuideSlugPattern.MatchString(entry.Guide) {
			t.Errorf("catalog entry %s (%s) has invalid Guide slug %q", entry.Code, entry.ID, entry.Guide)
			continue
		}
		canonicalSlugs[entry.Guide] = true
		formsByGuide[entry.Guide] = append(formsByGuide[entry.Guide], entry.Code)
	}
	for slug := range formsByGuide {
		slices.Sort(formsByGuide[slug])
	}

	guidesDir := filepath.Join(root, agentGuidesSourceDir)
	entries, err := os.ReadDir(guidesDir)
	if err != nil {
		t.Fatalf("read %s: %v", agentGuidesSourceDir, err)
	}

	authored := map[string][]byte{}
	var filenames []string
	for _, entry := range entries {
		if entry.IsDir() {
			t.Errorf("%s: unexpected subdirectory %s", agentGuidesSourceDir, entry.Name())
			continue
		}
		if !agentGuideFilePattern.MatchString(entry.Name()) {
			t.Errorf("%s: invalid component guide filename %q", agentGuidesSourceDir, entry.Name())
			continue
		}
		data, err := os.ReadFile(filepath.Join(guidesDir, entry.Name()))
		if err != nil {
			t.Fatalf("read %s/%s: %v", agentGuidesSourceDir, entry.Name(), err)
		}
		slug := strings.TrimSuffix(entry.Name(), ".md")
		authored[slug] = data
		filenames = append(filenames, entry.Name())
	}
	slices.Sort(filenames)

	coveredCloseTypes := map[string]bool{}
	for _, filename := range filenames {
		slug := strings.TrimSuffix(filename, ".md")
		data := authored[slug]
		t.Run(slug, func(t *testing.T) {
			if !canonicalSlugs[slug] {
				t.Errorf("guide slug %q is not in the canonical catalog slug set", slug)
			}
			spec, errs := validateAgentGuide(slug, data, formsByGuide[slug], symbolIndex)
			for _, msg := range errs {
				t.Error(msg)
			}
			if spec != nil {
				stateSection := spec.sections["State, Identity & Host Ownership"]
				for _, pkgPath := range spec.packages {
					if pkg := symbolIndex.byPath[pkgPath]; pkg != nil {
						for _, typeName := range pkg.closeTypes {
							if hasExplicitCloseReference(stateSection, pkg.pkgName, typeName) {
								coveredCloseTypes[pkgPath+"."+typeName] = true
							}
						}
					}
				}
			}
		})
	}

	if requireAllAgentGuides {
		var missing []string
		for slug := range canonicalSlugs {
			if _, ok := authored[slug]; !ok {
				missing = append(missing, slug)
			}
		}
		slices.Sort(missing)
		if len(missing) > 0 {
			t.Errorf("missing canonical component guides (%d): %s", len(missing), strings.Join(missing, ", "))
		}
		for _, pkgPath := range sortedMapKeys(symbolIndex.byPath) {
			pkg := symbolIndex.byPath[pkgPath]
			for _, typeName := range pkg.closeTypes {
				key := pkgPath + "." + typeName
				if !coveredCloseTypes[key] {
					t.Errorf("public Close() type %s is not documented in any component guide's State, Identity & Host Ownership section", key)
				}
			}
		}
	}
}

func validateAgentGuide(slug string, raw []byte, wantForms []string, idx *publicUISymbolIndex) (*agentGuideSpec, []string) {
	var errs []string
	addErr := func(format string, args ...any) {
		errs = append(errs, fmt.Sprintf(format, args...))
	}

	if !agentGuideSlugPattern.MatchString(slug) {
		addErr("invalid guide slug %q", slug)
	}
	if !utf8.Valid(raw) {
		addErr("file must be valid UTF-8")
		return nil, errs
	}
	if bytes.ContainsRune(raw, '\r') {
		addErr("file must use LF-only line endings (found CR)")
	}
	if !bytes.HasSuffix(raw, []byte("\n")) || bytes.HasSuffix(raw, []byte("\n\n")) {
		addErr("file must end with a single trailing newline")
	}

	text := string(raw)
	for _, r := range text {
		if unicode.Is(unicode.Han, r) {
			addErr("component guide must be English prose only (found Han rune %q)", r)
			break
		}
	}

	packages, extended, body, fmErrs := parseStrictAgentGuideFrontmatter(slug, text, idx)
	errs = append(errs, fmErrs...)
	if body == "" {
		addErr("guide body is empty")
		return nil, errs
	}

	// Size & anti-dump checks.
	maxLines := 45
	maxBytes := 6144
	if extended {
		maxLines = 80
		maxBytes = 12288
	}
	nonblank := 0
	for line := range strings.SplitSeq(body, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed != "" {
			nonblank++
		}
		if strings.HasPrefix(trimmed, "```") || strings.HasPrefix(trimmed, "~~~") {
			addErr("fenced code blocks are forbidden in component guides; keep runnable snippets in Go examples")
		}
	}
	if nonblank > maxLines {
		addErr("body has %d nonblank lines (limit %d)", nonblank, maxLines)
	}
	if len(raw) > maxBytes {
		addErr("file size is %d bytes (limit %d)", len(raw), maxBytes)
	}
	if agentGuideStructDump.MatchString(body) {
		addErr("full Go struct dumps are forbidden in component guides")
	}

	// Generic public hygiene checks.
	if agentGuideInternalPath.MatchString(body) {
		addErr("guide must not reference internal/ paths")
	}
	if agentGuideLayerTag.MatchString(body) {
		addErr("guide must not use internal layer tags (L0-L3)")
	}
	if homePath.MatchString(body) || agentGuideWindowsPath.MatchString(body) {
		addErr("guide must not contain local filesystem paths")
	}
	if match := agentGuideMaintainerRef.FindString(body); match != "" {
		addErr("guide must not contain gallery maintainer directive %q", match)
	}

	// Section skeleton checks.
	spec := &agentGuideSpec{
		slug:          slug,
		packages:      packages,
		extended:      extended,
		body:          body,
		sections:      map[string]string{},
		nonblankLines: nonblank,
		totalBytes:    len(raw),
	}
	skeletonErrs := parseAndCheckSkeleton(spec)
	errs = append(errs, skeletonErrs...)

	// Required package imports in Entry Points & Forms.
	entrySection := spec.sections["Entry Points & Forms"]
	for _, pkgPath := range packages {
		wantImport := modulePath + "/" + pkgPath
		if !strings.Contains(entrySection, wantImport) {
			addErr("## Entry Points & Forms must explicitly list import %q", wantImport)
		}
	}

	// Exact reverse form-set parity in Entry Points & Forms.
	formErrs := checkReverseFormParity(entrySection, wantForms)
	errs = append(errs, formErrs...)

	// Full-path, method-aware & field-aware Go symbol verification.
	symErrs := checkAgentGuideSymbols(body, packages, idx)
	errs = append(errs, symErrs...)

	// Mandatory Close() lifecycle coverage in State, Identity & Host Ownership.
	closeErrs := checkAgentGuideCloseCoverage(slug, packages, entrySection, spec.sections["State, Identity & Host Ownership"], idx)
	errs = append(errs, closeErrs...)

	return spec, errs
}

func parseStrictAgentGuideFrontmatter(slug, text string, idx *publicUISymbolIndex) ([]string, bool, string, []string) {
	var errs []string
	if !strings.HasPrefix(text, "---\n") {
		return nil, false, "", []string{"missing YAML frontmatter starting with ---"}
	}
	rest := text[len("---\n"):]
	end := strings.Index(rest, "\n---\n")
	if end < 0 {
		return nil, false, "", []string{"unterminated YAML frontmatter"}
	}
	header := rest[:end]
	body := strings.TrimSpace(rest[end+len("\n---\n"):])

	var packages []string
	var extended, sawPackages, sawExtended bool
	lines := strings.Split(header, "\n")
	for i := 0; i < len(lines); i++ {
		line := strings.TrimSpace(lines[i])
		if line == "" {
			continue
		}
		key, val, ok := strings.Cut(line, ":")
		if !ok {
			errs = append(errs, fmt.Sprintf("invalid frontmatter line %q", line))
			continue
		}
		key = strings.TrimSpace(key)
		val = strings.TrimSpace(val)
		switch key {
		case "packages":
			if sawPackages {
				errs = append(errs, "duplicate frontmatter key \"packages\"")
				continue
			}
			sawPackages = true
			if val == "" {
				for i+1 < len(lines) {
					next := strings.TrimSpace(lines[i+1])
					if !strings.HasPrefix(next, "- ") {
						break
					}
					i++
					item := strings.Trim(strings.TrimSpace(next[2:]), `"'`)
					if item != "" {
						packages = append(packages, item)
					}
				}
			} else if strings.HasPrefix(val, "[") && strings.HasSuffix(val, "]") {
				inner := strings.TrimSpace(val[1 : len(val)-1])
				if inner != "" {
					for part := range strings.SplitSeq(inner, ",") {
						item := strings.Trim(strings.TrimSpace(part), `"'`)
						if item != "" {
							packages = append(packages, item)
						}
					}
				}
			} else {
				errs = append(errs, fmt.Sprintf("frontmatter packages must be a list, got %q", val))
			}
		case "extended":
			if sawExtended {
				errs = append(errs, "duplicate frontmatter key \"extended\"")
				continue
			}
			sawExtended = true
			switch val {
			case "true":
				extended = true
				if !extendedAgentGuides[slug] {
					errs = append(errs, fmt.Sprintf("slug %q is not in the reviewed extended guide allowlist", slug))
				}
			case "false":
				extended = false
			default:
				errs = append(errs, fmt.Sprintf("frontmatter extended must be true or false, got %q", val))
			}
		default:
			errs = append(errs, fmt.Sprintf("unknown frontmatter key %q (only packages and optional extended are allowed)", key))
		}
	}
	if !sawPackages || len(packages) == 0 {
		errs = append(errs, "frontmatter must declare a non-empty packages list")
	}
	seen := map[string]bool{}
	for _, pkg := range packages {
		if seen[pkg] {
			errs = append(errs, fmt.Sprintf("frontmatter repeats package %q", pkg))
			continue
		}
		seen[pkg] = true
		if idx.byPath[pkg] == nil {
			errs = append(errs, fmt.Sprintf("frontmatter package %q is not a real public ui/... package", pkg))
		}
	}
	return packages, extended, body, errs
}

func parseAndCheckSkeleton(spec *agentGuideSpec) []string {
	var errs []string
	lines := strings.Split(spec.body, "\n")

	requiredH2 := []string{
		"Use / Do Not Use",
		"Entry Points & Forms",
		"State, Identity & Host Ownership",
		"Key Contracts & Pitfalls",
	}
	optionalH2 := []string{
		"Layout & Sizing",
		"SDK Differences",
		"Related & Next Hop",
	}

	h1Count := 0
	var currentH2 string
	var summaryLines []string
	sectionLines := map[string][]string{}

	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "#") {
			hashes := 0
			for hashes < len(trimmed) && trimmed[hashes] == '#' {
				hashes++
			}
			if hashes < len(trimmed) && trimmed[hashes] == ' ' {
				title := strings.TrimSpace(trimmed[hashes+1:])
				switch hashes {
				case 1:
					h1Count++
					if i != 0 {
						errs = append(errs, "H1 title must be the first line after frontmatter")
					}
					if title == "" {
						errs = append(errs, "H1 title cannot be empty")
					}
				case 2:
					if _, dup := spec.sections[title]; dup {
						errs = append(errs, fmt.Sprintf("duplicate H2 section %q", title))
					}
					currentH2 = title
					spec.sectionOrder = append(spec.sectionOrder, title)
					spec.sections[title] = ""
				default:
					errs = append(errs, fmt.Sprintf("H%d heading %q is forbidden; use only H1 and allowed H2 headings", hashes, title))
				}
				continue
			}
		}
		if currentH2 == "" {
			if h1Count == 1 && trimmed != "" {
				summaryLines = append(summaryLines, trimmed)
			}
		} else {
			sectionLines[currentH2] = append(sectionLines[currentH2], line)
		}
	}

	if h1Count != 1 {
		errs = append(errs, fmt.Sprintf("expected exactly 1 H1 heading, found %d", h1Count))
	}
	if len(summaryLines) == 0 {
		errs = append(errs, "missing non-empty summary paragraph between H1 and first H2")
	} else {
		spec.summaryNonEmpty = true
	}

	for title, sl := range sectionLines {
		spec.sections[title] = strings.TrimSpace(strings.Join(sl, "\n"))
	}

	// Verify exact required H2 order followed by optional H2 subsequence.
	if len(spec.sectionOrder) < len(requiredH2) {
		errs = append(errs, fmt.Sprintf("missing required H2 sections: got %v, want prefix %v", spec.sectionOrder, requiredH2))
	} else {
		for i, want := range requiredH2 {
			if spec.sectionOrder[i] != want {
				errs = append(errs, fmt.Sprintf("H2 #%d is %q, want %q", i+1, spec.sectionOrder[i], want))
			}
		}
		optPos := -1
		for _, title := range spec.sectionOrder[len(requiredH2):] {
			idx := slices.Index(optionalH2, title)
			if idx < 0 {
				errs = append(errs, fmt.Sprintf("disallowed H2 section %q (optional H2s allowed: %v)", title, optionalH2))
				continue
			}
			if idx <= optPos {
				errs = append(errs, fmt.Sprintf("optional H2 section %q is out of order (expected order: %v)", title, optionalH2))
			}
			optPos = idx
		}
	}

	// Check section non-emptiness and bullet bounds.
	for _, title := range spec.sectionOrder {
		if spec.sections[title] == "" {
			errs = append(errs, fmt.Sprintf("## %s cannot be empty", title))
		}
	}

	if useSec := spec.sections["Use / Do Not Use"]; useSec != "" {
		bullets := countTopLevelBullets(useSec)
		maxUse := 4
		if spec.extended {
			maxUse = 5
		}
		if bullets < 2 || bullets > maxUse {
			errs = append(errs, fmt.Sprintf("## Use / Do Not Use has %d bullets (want 2..%d)", bullets, maxUse))
		}
	}
	if pitSec := spec.sections["Key Contracts & Pitfalls"]; pitSec != "" {
		bullets := countTopLevelBullets(pitSec)
		if bullets < 3 || bullets > 6 {
			errs = append(errs, fmt.Sprintf("## Key Contracts & Pitfalls has %d bullets (want 3..6)", bullets))
		}
	}

	return errs
}

func countTopLevelBullets(section string) int {
	count := 0
	for line := range strings.SplitSeq(section, "\n") {
		if strings.HasPrefix(line, "- ") {
			count++
		}
	}
	return count
}

func checkReverseFormParity(entrySection string, wantForms []string) []string {
	var errs []string
	seen := map[string]bool{}
	var got []string
	for _, match := range agentGuideFormCodePattern.FindAllStringSubmatch(entrySection, -1) {
		family, startStr, endFamily, endStr := match[1], match[2], match[3], match[4]
		if endStr == "" {
			code := family + "-" + startStr
			if seen[code] {
				errs = append(errs, fmt.Sprintf("duplicate form code %q in ## Entry Points & Forms", code))
				continue
			}
			seen[code] = true
			got = append(got, code)
			continue
		}
		if endFamily != "" && endFamily != family {
			errs = append(errs, fmt.Sprintf("mismatched form range %q in ## Entry Points & Forms", match[0]))
			continue
		}
		startNum, err1 := strconv.Atoi(startStr)
		endNum, err2 := strconv.Atoi(endStr)
		if err1 != nil || err2 != nil || endNum <= startNum || endNum-startNum > 500 {
			errs = append(errs, fmt.Sprintf("invalid form range %q in ## Entry Points & Forms", match[0]))
			continue
		}
		width := len(startStr)
		for n := startNum; n <= endNum; n++ {
			code := fmt.Sprintf("%s-%0*d", family, width, n)
			if seen[code] {
				errs = append(errs, fmt.Sprintf("overlapping form code %q from range %q", code, match[0]))
				continue
			}
			seen[code] = true
			got = append(got, code)
		}
	}
	slices.Sort(got)
	want := slices.Clone(wantForms)
	slices.Sort(want)

	if !slices.Equal(got, want) {
		var missing, extra []string
		wantSet := map[string]bool{}
		for _, c := range want {
			wantSet[c] = true
			if !seen[c] {
				missing = append(missing, c)
			}
		}
		for _, c := range got {
			if !wantSet[c] {
				extra = append(extra, c)
			}
		}
		errs = append(errs, fmt.Sprintf("## Entry Points & Forms form-set mismatch: missing=%v extra=%v", missing, extra))
	}
	return errs
}

var knownExternalQualifiers = map[string]bool{
	// MyGo & Go standard library packages commonly cited in usage notes.
	"ui": true, "editor": true, "time": true, "context": true, "image": true,
	"color": true, "io": true, "os": true, "fmt": true, "strings": true,
	"slices": true, "math": true, "errors": true, "sync": true, "unicode": true, "utf8": true,
	// Conventional local variable names in concise call/field expressions.
	"c": true, "o": true, "s": true, "w": true, "m": true, "p": true, "v": true,
	"r": true, "d": true, "el": true, "ev": true, "tok": true, "app": true,
	"req": true, "res": true, "ctx": true, "cfg": true, "opt": true, "opts": true,
	"btn": true, "row": true, "col": true, "item": true, "node": true, "tab": true,
	"doc": true, "buf": true, "state": true, "scope": true, "view": true, "win": true,
	"window": true, "panel": true, "field": true, "model": true,
}

var knownExternalTypes = map[string]map[string]bool{
	"Window": {
		"Update": true, "Close": true, "SetTitle": true, "Focus": true,
		"Invalidate": true, "Clipboard": true,
	},
	"Context": {
		"Key": true, "Theme": true, "Preferences": true, "Focus": true, "Window": true,
	},
	"Element": {
		"Tooltip": true, "Bind": true, "OnClick": true, "AutoFocus": true,
		"Width": true, "Height": true, "MaxWidth": true, "MinWidth": true,
		"MaxHeight": true, "MinHeight": true, "Grow": true, "FillWidth": true,
		"FillHeight": true, "Hidden": true, "Padding": true, "Gap": true,
	},
	"ListState":   {"Columns": true, "Sort": true, "ScrollTo": true},
	"ScrollState": {"ScrollTo": true},
	"Handle":      {"Bounds": true},
}

func checkAgentGuideSymbols(body string, claimedPackages []string, idx *publicUISymbolIndex) []string {
	var errs []string
	claimedByName := map[string][]*uiPackageSymbols{}
	claimedPkgs := make([]*uiPackageSymbols, 0, len(claimedPackages))
	for _, pkgPath := range claimedPackages {
		if pkg := idx.byPath[pkgPath]; pkg != nil {
			claimedPkgs = append(claimedPkgs, pkg)
			claimedByName[pkg.pkgName] = append(claimedByName[pkg.pkgName], pkg)
		}
	}

	seenErr := map[string]bool{}
	addErr := func(msg string) {
		if !seenErr[msg] {
			seenErr[msg] = true
			errs = append(errs, msg)
		}
	}

	for _, span := range extractInlineCodeSpans(body) {
		trimmed := strings.TrimSpace(span)
		if trimmed == "" || strings.Contains(trimmed, "/") || strings.HasPrefix(trimmed, "#") {
			continue
		}
		if agentGuideFormCodePattern.MatchString(trimmed) && !strings.Contains(trimmed, ".") {
			continue
		}
		if match := agentGuideWildcardSym.FindString(trimmed); match != "" {
			addErr(fmt.Sprintf("wildcard symbol reference %q is forbidden; name exact exported symbols", match))
			continue
		}

		// Strip call arguments and composite literal bodies to keep symbol checks clean,
		// while still scanning the outer expression(s).
		cleaned := stripCodeSpanCalls(trimmed)

		// Track byte ranges consumed by qualified pkg.X chains so unqualified Type.Member
		// scanning does not re-check the tail of pkg.Type.Member.
		qualMatches := agentGuideQualifiedSym.FindAllStringSubmatchIndex(cleaned, -1)
		covered := make([]bool, len(cleaned))
		for _, loc := range qualMatches {
			qStart, qEnd := loc[2], loc[3]
			sStart, sEnd := loc[4], loc[5]
			for i := qStart; i < sEnd; i++ {
				covered[i] = true
			}
			qual := cleaned[qStart:qEnd]
			chain := splitSymbolChain(cleaned[sStart:sEnd])

			// 1. Check claimed packages first.
			if matches := claimedByName[qual]; len(matches) == 1 {
				if err := verifyPackageSymbolChain(matches[0], chain); err != nil {
					addErr(fmt.Sprintf("in `%s`: %v", trimmed, err))
				}
				continue
			} else if len(matches) > 1 {
				addErr(fmt.Sprintf("in `%s`: ambiguous qualifier %q across claimed packages", trimmed, qual))
				continue
			}

			// 2. Check all public ui/* packages by package name (must be unambiguous).
			if paths := idx.byName[qual]; len(paths) == 1 {
				if err := verifyPackageSymbolChain(idx.byPath[paths[0]], chain); err != nil {
					addErr(fmt.Sprintf("in `%s`: %v", trimmed, err))
				}
				continue
			} else if len(paths) > 1 {
				addErr(fmt.Sprintf("in `%s`: ambiguous package qualifier %q matches %v", trimmed, qual, paths))
				continue
			}

			// 3. Allow explicit stdlib/MyGo qualifiers & common local receivers.
			if knownExternalQualifiers[qual] {
				continue
			}
			addErr(fmt.Sprintf("in `%s`: unknown qualifier %q in %s.%s", trimmed, qual, qual, strings.Join(chain, ".")))
		}

		// Unqualified Type.Member chains against claimed packages and known MyGo types.
		unqualMatches := agentGuideUnqualifiedSym.FindAllStringSubmatchIndex(cleaned, -1)
		for _, loc := range unqualMatches {
			tStart, tEnd := loc[2], loc[3]
			mStart, mEnd := loc[4], loc[5]
			if tStart < len(covered) && covered[tStart] {
				continue
			}
			typeName := cleaned[tStart:tEnd]
			members := splitSymbolChain(cleaned[mStart:mEnd])

			if extMembers, ok := knownExternalTypes[typeName]; ok {
				if len(members) == 1 && extMembers[members[0]] {
					continue
				}
			}

			var foundIn []*uiPackageSymbols
			for _, pkg := range claimedPkgs {
				if _, ok := pkg.types[typeName]; ok {
					foundIn = append(foundIn, pkg)
				}
			}
			if len(foundIn) == 0 {
				addErr(fmt.Sprintf("in `%s`: unqualified %s.%s refers to type %q not declared in claimed packages %v",
					trimmed, typeName, strings.Join(members, "."), typeName, claimedPackages))
				continue
			}
			valid := false
			var lastErr error
			for _, pkg := range foundIn {
				if err := verifyTypeMemberChain(pkg, typeName, members); err == nil {
					valid = true
					break
				} else {
					lastErr = err
				}
			}
			if !valid {
				addErr(fmt.Sprintf("in `%s`: %v", trimmed, lastErr))
			}
		}
	}
	return errs
}

func splitSymbolChain(raw string) []string {
	parts := strings.Split(raw, ".")
	for i, p := range parts {
		if idx := strings.IndexByte(p, '['); idx >= 0 {
			parts[i] = p[:idx]
		}
	}
	return parts
}

func verifyPackageSymbolChain(pkg *uiPackageSymbols, chain []string) error {
	if len(chain) == 0 {
		return nil
	}
	sym := chain[0]
	if !pkg.symbols[sym] {
		return fmt.Errorf("unknown exported symbol %s.%s in %s", pkg.pkgName, sym, pkg.relPath)
	}
	if len(chain) == 1 {
		return nil
	}
	return verifyTypeMemberChain(pkg, sym, chain[1:])
}

func verifyTypeMemberChain(pkg *uiPackageSymbols, typeName string, members []string) error {
	curName := typeName
	cur := pkg.types[curName]
	if cur == nil {
		return fmt.Errorf("%s.%s is not a type in %s", pkg.pkgName, typeName, pkg.relPath)
	}
	for i, member := range members {
		if cur.methods[member] {
			if i+1 < len(members) {
				return fmt.Errorf("method %s.%s cannot be chained with .%s", curName, member, members[i+1])
			}
			return nil
		}
		fieldType, isField := cur.fields[member]
		if !isField {
			return fmt.Errorf("%s.%s has no exported method or field %q in %s", pkg.pkgName, curName, member, pkg.relPath)
		}
		if i+1 < len(members) {
			next := pkg.types[fieldType]
			if next == nil {
				return fmt.Errorf("cannot verify chained member %s.%s.%s (field type %q is outside %s)", curName, member, members[i+1], fieldType, pkg.relPath)
			}
			curName = fieldType
			cur = next
		}
	}
	return nil
}

func extractInlineCodeSpans(text string) []string {
	var spans []string
	for len(text) > 0 {
		start := strings.IndexByte(text, '`')
		if start < 0 {
			break
		}
		n := 1
		for start+n < len(text) && text[start+n] == '`' {
			n++
		}
		rest := text[start+n:]
		end := -1
		for i := 0; i < len(rest); {
			next := strings.IndexByte(rest[i:], '`')
			if next < 0 {
				break
			}
			i += next
			length := 1
			for i+length < len(rest) && rest[i+length] == '`' {
				length++
			}
			if length == n {
				end = i
				break
			}
			i += length
		}
		if end < 0 {
			text = rest
			continue
		}
		spans = append(spans, rest[:end])
		text = rest[end+n:]
	}
	return spans
}

// stripCodeSpanCalls removes balanced (...) and {...} suffixes while preserving
// any outer qualified or unqualified Go symbol expressions.
func stripCodeSpanCalls(span string) string {
	var out strings.Builder
	parenDepth := 0
	braceDepth := 0
	for i := 0; i < len(span); i++ {
		ch := span[i]
		switch ch {
		case '(':
			parenDepth++
			out.WriteByte(' ')
		case ')':
			if parenDepth > 0 {
				parenDepth--
			}
			out.WriteByte(' ')
		case '{':
			braceDepth++
			out.WriteByte(' ')
		case '}':
			if braceDepth > 0 {
				braceDepth--
			}
			out.WriteByte(' ')
		default:
			if parenDepth == 0 && braceDepth == 0 {
				out.WriteByte(ch)
			}
		}
	}
	return out.String()
}

func checkAgentGuideCloseCoverage(slug string, packages []string, entrySection, stateSection string, idx *publicUISymbolIndex) []string {
	var errs []string
	for _, pkgPath := range packages {
		pkg := idx.byPath[pkgPath]
		if pkg == nil || len(pkg.closeTypes) == 0 {
			continue
		}
		// Primary guide for a package (single claimed package whose stem matches
		// the slug, e.g. "button" -> "ui/button", "hover-card" -> "ui/hovercard")
		// must document all Close() types declared in that package.
		// Split or multi-package composition guides must document every Close()
		// type referenced by their own Entry Points & Forms signatures.
		isPrimary := len(packages) == 1 && strings.ReplaceAll(slug, "-", "") == path.Base(pkgPath)
		required := map[string]bool{}
		if isPrimary {
			for _, t := range pkg.closeTypes {
				required[t] = true
			}
		} else {
			for _, span := range extractInlineCodeSpans(entrySection) {
				cleaned := stripCodeSpanCalls(span)
				for _, m := range agentGuideQualifiedSym.FindAllStringSubmatch(cleaned, -1) {
					if m[1] != pkg.pkgName {
						continue
					}
					sym := splitSymbolChain(m[2])[0]
					for closeType := range pkg.funcCloseDeps[sym] {
						required[closeType] = true
					}
				}
			}
		}
		for _, typeName := range sortedMapKeys(required) {
			if !hasExplicitCloseReference(stateSection, pkg.pkgName, typeName) {
				errs = append(errs, fmt.Sprintf("## State, Identity & Host Ownership must explicitly document %s.Close for %s", typeName, pkgPath))
			}
		}
	}
	return errs
}

func hasExplicitCloseReference(section, pkgName, typeName string) bool {
	pattern := regexp.MustCompile(`(?:^|[^A-Za-z0-9_])(?:` + regexp.QuoteMeta(pkgName) + `\.)?` + regexp.QuoteMeta(typeName) + `(?:\[[^\]]+\])?\.Close\b`)
	return pattern.MatchString(section)
}

func sortedMapKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}

// TestAgentGuidesLinterRejectsDefects proves that every fail-closed gate in
// validateAgentGuide catches real violations.
func TestAgentGuidesLinterRejectsDefects(t *testing.T) {
	idx := loadPublicUISymbolIndex(t)
	validHelpTip := `---
packages: ["ui/helptip"]
---

# HelpTip (` + "`ui/helptip`" + `)

Compact contextual help bubble anchored to a trigger button.

## Use / Do Not Use

- Use ` + "`helptip.HelpTip`" + ` for concise inline explanations.
- Do not use for multi-step forms.

## Entry Points & Forms

- Import ` + "`github.com/mira-lake/mila-ui/ui/helptip`" + `.
- Call ` + "`helptip.HelpTip(c, o)`" + ` with ` + "`helptip.Options`" + ` and ` + "`Section.Body`" + `.
- Forms: ` + "`HelpTip-01..03`" + `.

## State, Identity & Host Ownership

- Key with ` + "`c.Key(...)`" + `.

## Key Contracts & Pitfalls

- Default trigger is ` + "`helptip.TriggerClick`" + `.
- ` + "`helptip.Options.Open`" + ` is ignored in hover mode.
- ` + "`Action.OnClick`" + ` runs host side effects.
`
	wantForms := []string{"HelpTip-01", "HelpTip-02", "HelpTip-03"}
	if _, errs := validateAgentGuide("helptip", []byte(validHelpTip), wantForms, idx); len(errs) != 0 {
		t.Fatalf("baseline valid fixture failed: %v", errs)
	}

	for _, tc := range []struct {
		name      string
		slug      string
		content   string
		forms     []string
		wantError string
	}{
		{
			name:      "unauthorized extended flag",
			slug:      "helptip",
			content:   strings.Replace(validHelpTip, "packages: [\"ui/helptip\"]\n", "packages: [\"ui/helptip\"]\nextended: true\n", 1),
			forms:     wantForms,
			wantError: "extended guide allowlist",
		},
		{
			name:      "han characters rejected",
			slug:      "helptip",
			content:   strings.Replace(validHelpTip, "Compact contextual", "紧凑提示", 1),
			forms:     wantForms,
			wantError: "English prose only",
		},
		{
			name:      "crlf rejected",
			slug:      "helptip",
			content:   strings.ReplaceAll(validHelpTip, "\n", "\r\n"),
			forms:     wantForms,
			wantError: "LF-only",
		},
		{
			name:      "fenced code block rejected",
			slug:      "helptip",
			content:   validHelpTip + "\n```go\nhelptip.HelpTip(c, o)\n```\n",
			forms:     wantForms,
			wantError: "fenced code blocks",
		},
		{
			name:      "struct dump rejected",
			slug:      "helptip",
			content:   validHelpTip + "\n- type Options struct { Open *bool }\n",
			forms:     wantForms,
			wantError: "struct dumps",
		},
		{
			name:      "h3 heading rejected",
			slug:      "helptip",
			content:   validHelpTip + "\n### Extra\n\nText.\n",
			forms:     wantForms,
			wantError: "H3 heading",
		},
		{
			name:      "wildcard symbol rejected",
			slug:      "helptip",
			content:   strings.Replace(validHelpTip, "`helptip.TriggerClick`", "`helptip.Trigger*`", 1),
			forms:     wantForms,
			wantError: "wildcard symbol",
		},
		{
			name:      "unknown package symbol rejected",
			slug:      "helptip",
			content:   strings.Replace(validHelpTip, "`helptip.TriggerClick`", "`helptip.NoSuchTrigger`", 1),
			forms:     wantForms,
			wantError: "unknown exported symbol helptip.NoSuchTrigger",
		},
		{
			name:      "unknown struct field rejected",
			slug:      "helptip",
			content:   strings.Replace(validHelpTip, "`Section.Body`", "`Section.NoSuchField`", 1),
			forms:     wantForms,
			wantError: "has no exported method or field \"NoSuchField\"",
		},
		{
			name:      "unknown generic method rejected",
			slug:      "helptip",
			content:   strings.Replace(validHelpTip, "`helptip.TriggerClick`", "`status.PreferenceField[bool].NoSuchMethod`", 1),
			forms:     wantForms,
			wantError: "has no exported method or field \"NoSuchMethod\"",
		},
		{
			name:      "unknown qualifier rejected",
			slug:      "helptip",
			content:   strings.Replace(validHelpTip, "`helptip.TriggerClick`", "`boguspkg.TriggerClick`", 1),
			forms:     wantForms,
			wantError: "unknown qualifier \"boguspkg\"",
		},
		{
			name:      "reverse form parity mismatch rejected",
			slug:      "helptip",
			content:   strings.Replace(validHelpTip, "`HelpTip-01..03`", "`HelpTip-01..02`", 1),
			forms:     wantForms,
			wantError: "form-set mismatch",
		},
		{
			name: "bare Close() does not satisfy UndoButtonState.Close",
			slug: "button",
			content: strings.ReplaceAll(
				strings.ReplaceAll(
					strings.ReplaceAll(validHelpTip, "ui/helptip", "ui/button"),
					"`helptip.HelpTip`", "`button.Button`",
				),
				"`helptip.HelpTip(c, o)` with `helptip.Options` and `Section.Body`",
				"`button.Button(c, label, o)` and `button.UndoButton`",
			) + "\n- Call `Close()` on retire.\n",
			forms:     wantForms,
			wantError: "must explicitly document UndoButtonState.Close",
		},
		{
			name:      "internal path rejected",
			slug:      "helptip",
			content:   strings.Replace(validHelpTip, "host side effects", "internal/gallery helper", 1),
			forms:     wantForms,
			wantError: "internal/ paths",
		},
		{
			name:      "layer tag rejected",
			slug:      "helptip",
			content:   strings.Replace(validHelpTip, "host side effects", "L2 guide contract", 1),
			forms:     wantForms,
			wantError: "layer tags",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, errs := validateAgentGuide(tc.slug, []byte(tc.content), tc.forms, idx)
			if !slices.ContainsFunc(errs, func(e string) bool { return strings.Contains(e, tc.wantError) }) {
				t.Errorf("got errors %v, want substring %q", errs, tc.wantError)
			}
		})
	}
}
