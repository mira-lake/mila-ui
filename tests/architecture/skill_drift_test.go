package architecture_test

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"net/url"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/mira-lake/mila-ui/internal/gallery"
)

const skillDirectory = ".agents/skills/mila-ui"
const skillIndex = skillDirectory + "/references/catalog-index.md"

var indexPackageRow = regexp.MustCompile("(?m)^\\| `(ui/[^ `]+)` \\|")
var indexCodeRange = regexp.MustCompile(`([A-Za-z]+)-(\d+)(?:\.\.([A-Za-z]+)-(\d+))?`)
var skillPackageReference = regexp.MustCompile("`(?:github\\.com/mira-lake/mila-ui/)?(ui/[A-Za-z0-9_-]+(?:/[A-Za-z0-9_-]+)*)`")

// Range endpoints may share a Markdown code span or use separate spans.
var skillFormCode = regexp.MustCompile("\\b([A-Z][A-Za-z0-9]*-[0-9]{2,})(?:`?\\.\\.`?([0-9]+))?\\b")
var skillSymbolReference = regexp.MustCompile(`(?:^|[^A-Za-z0-9_./])([a-z][a-z0-9_]*)\.([A-Z][A-Za-z0-9_]*)(\*)?`)

func strictSkillIndex() bool {
	return os.Getenv("CI") != "" || os.Getenv("MILA_STRICT_SKILL") == "1"
}

func reportSkillIndexDrift(t *testing.T, format string, args ...any) {
	t.Helper()
	if strictSkillIndex() {
		t.Errorf(format, args...)
		return
	}
	t.Logf("NOTICE (run `python3 scripts/generate-skill-index.py` before push/release; set MILA_STRICT_SKILL=1 to enforce): "+format, args...)
}

// TestSkillCatalogIndexUpToDate keeps the generated index in sync with its
// sources and checks its displayed ranges against the running Gallery catalog.
// Locally it logs an actionable notice so WIP iterations stay fast; in CI or
// with MILA_STRICT_SKILL=1 it fails the test.
func TestSkillCatalogIndexUpToDate(t *testing.T) {
	root := repoRoot(t)
	data, err := os.ReadFile(filepath.Join(root, skillIndex))
	if err != nil {
		t.Fatal(err)
	}
	command := exec.Command("python3", "scripts/generate-skill-index.py", "--check")
	command.Dir = root
	if out, err := command.CombinedOutput(); err != nil {
		reportSkillIndexDrift(t, "regenerate the Skill catalog index: %v\n%s", err, out)
	}

	foundPackages := map[string]bool{}
	for _, match := range indexPackageRow.FindAllStringSubmatch(string(data), -1) {
		if foundPackages[match[1]] {
			reportSkillIndexDrift(t, "duplicate package row for %s", match[1])
		}
		foundPackages[match[1]] = true
	}
	packages, err := os.ReadDir(filepath.Join(root, "ui"))
	if err != nil {
		t.Fatal(err)
	}
	for _, pkg := range packages {
		if pkg.IsDir() && !foundPackages["ui/"+pkg.Name()] {
			reportSkillIndexDrift(t, "missing index row for ui/%s", pkg.Name())
		}
	}
	if !foundPackages["ui/icons/brands"] {
		reportSkillIndexDrift(t, "missing index row for ui/icons/brands")
	}
	checkIndexedCatalog(t, string(data))
}

func checkIndexedCatalog(t *testing.T, index string) {
	t.Helper()
	entries := map[string]gallery.CatalogEntry{}
	moduleSizes := map[[2]string]int{}
	for _, entry := range gallery.Catalog() {
		entries[entry.Code] = entry
		moduleSizes[[2]string{entry.NavigationGroup, entry.NavigationModule}]++
	}
	_, catalog, ok := strings.Cut(index, "## Gallery showroom")
	if !ok {
		t.Fatal("missing Gallery showroom table")
	}
	for line := range strings.Lines(catalog) {
		cells := strings.SplitN(strings.ReplaceAll(strings.TrimSpace(line), `\|`, "&#124;"), "|", 6)
		if len(cells) != 6 || !strings.Contains(cells[2], "`") {
			continue
		}
		label := strings.TrimSpace(cells[1])
		var module [2]string
		var codes, topics []string
		for _, item := range strings.Split(cells[2], ",") {
			codes = append(codes, expandIndexCodes(t, strings.Trim(strings.TrimSpace(item), "`"))...)
		}
		for i, code := range codes {
			entry, exists := entries[code]
			if !exists {
				reportSkillIndexDrift(t, "index contains unknown or repeated code %s", code)
				continue
			}
			delete(entries, code)
			if !slices.Contains(topics, entry.Topic) {
				topics = append(topics, entry.Topic)
			}
			key := [2]string{entry.NavigationGroup, entry.NavigationModule}
			if module == [2]string{} {
				module = key
			} else if module != key {
				reportSkillIndexDrift(t, "row %q mixes Gallery modules at %s", label, code)
			}
			if entry.NavigationOrder != i+1 {
				reportSkillIndexDrift(t, "%s is at position %d in the index and %d in Gallery", code, i+1, entry.NavigationOrder)
			}
		}
		if len(codes) != moduleSizes[module] {
			reportSkillIndexDrift(t, "row %q has %d forms, Gallery module has %d", label, len(codes), moduleSizes[module])
		}
		slices.Sort(topics)
		indexTopics := strings.Split(strings.Trim(strings.TrimSpace(cells[3]), "`"), "`, `")
		if !slices.Equal(indexTopics, topics) {
			reportSkillIndexDrift(t, "row %q topics = %v, Gallery topics = %v", label, indexTopics, topics)
		}
		links := markdownLinkTargets(cells[4])
		if len(links) == 0 {
			reportSkillIndexDrift(t, "row %q has no Gallery source", label)
		}
		for _, link := range links {
			if !strings.HasPrefix(link, "../../../../internal/gallery/") || filepath.Ext(link) != ".go" {
				reportSkillIndexDrift(t, "row %q has invalid Gallery source %q", label, link)
			}
		}
	}
	for code := range entries {
		reportSkillIndexDrift(t, "missing live Gallery code %s", code)
	}
}

func expandIndexCodes(t *testing.T, item string) []string {
	t.Helper()
	match := indexCodeRange.FindStringSubmatch(item)
	if match == nil || match[0] != item {
		t.Errorf("invalid index code or range %q", item)
		return nil
	}
	if match[3] == "" {
		return []string{item}
	}
	start, startErr := strconv.Atoi(match[2])
	end, endErr := strconv.Atoi(match[4])
	if match[1] != match[3] || startErr != nil || endErr != nil || end <= start || end-start > 1000 {
		t.Errorf("invalid index code range %q", item)
		return nil
	}
	codes := make([]string, 0, end-start+1)
	for n := start; n <= end; n++ {
		codes = append(codes, fmt.Sprintf("%s-%0*d", match[1], len(match[2]), n))
	}
	return codes
}

// TestSkillReferencesValid verifies the links, public symbols and registered
// Gallery codes used by the Skill.
func TestSkillReferencesValid(t *testing.T) {
	root := repoRoot(t)
	exports := loadPublicUIExports(t, root)
	forms := newSkillFormCatalog(t, gallery.Catalog())
	err := filepath.WalkDir(filepath.Join(root, skillDirectory), func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !entry.IsDir() && filepath.Ext(path) == ".md" {
			checkSkillMarkdownFile(t, root, path, exports, forms)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestPublicDocumentSymbols(t *testing.T) {
	root := repoRoot(t)
	exports := loadPublicUIExports(t, root)
	tree := os.DirFS(root)
	err := fs.WalkDir(tree, "docs", func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || filepath.Ext(path) != ".md" {
			return err
		}
		data, err := fs.ReadFile(tree, path)
		if err != nil {
			return err
		}
		for _, msg := range unknownDocumentSymbols(path, string(data), exports) {
			t.Error(msg)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// These prose spans describe a migration's old spelling and native MyGo
// members that share a package name with a Mila UI package.
var otherDocumentAPIs = map[string][]string{
	"docs/architecture/migration.md": {"`button.ButtonOptions{Style: button.ButtonStyle{}}`"},
	"docs/architecture/sdk-enhancements.md": {
		"`markdown.CodeBlockView.CopyButton`", "`markdown.Options.Find`", "`markdown.Reveal.Blur`",
	},
}

func TestDocumentSymbolExceptionSpans(t *testing.T) {
	root := repoRoot(t)
	for file, spans := range otherDocumentAPIs {
		data, err := os.ReadFile(filepath.Join(root, file))
		if err != nil {
			t.Error(err)
			continue
		}
		prose, _ := documentExamples(string(data))
		for _, span := range spans {
			if !strings.Contains(prose, span) {
				t.Errorf("%s: remove the unused symbol exception for %s", file, span)
			}
		}
	}
}

func unknownDocumentSymbols(filename, text string, exports map[string]map[string]bool) []string {
	prose, blocks := documentExamples(text)
	for _, span := range otherDocumentAPIs[filename] {
		prose = strings.ReplaceAll(prose, span, "")
	}
	var references strings.Builder
	references.WriteString(prose)
	var pageImports documentImports
	var hasImportBlock bool
	for _, file := range blocks {
		imports := pageImports
		explicit := len(file.Imports) > 0
		if explicit {
			imports = exampleImports(file)
			// Fragments inherit the page's import block, or the first example
			// that imports this library. Complete programs have their own scope.
			if isImportBlock(file) {
				pageImports, hasImportBlock = imports, true
			} else if !hasImportBlock && (pageImports.paths == nil || !pageImports.hasLibrary && imports.hasLibrary) {
				pageImports = imports
			}
		}
		ast.Inspect(file, func(n ast.Node) bool {
			sel, ok := n.(*ast.SelectorExpr)
			if !ok || !sel.Sel.IsExported() {
				return true
			}
			id, ok := sel.X.(*ast.Ident)
			if !ok || id.Obj != nil {
				return true // A field or method on a value declared in the example.
			}
			pkg := id.Name
			if imported, ok := imports.paths[id.Name]; ok {
				if !strings.HasPrefix(imported, milaUIPrefix) {
					return true
				}
				pkg = path.Base(imported)
			} else if explicit || imports.hasLibrary {
				return true // A host binding outside the documented imports.
			}
			fmt.Fprintf(&references, "\n%s.%s", pkg, sel.Sel.Name)
			return true
		})
	}
	return unknownSkillSymbols(filename, references.String(), exports)
}

func isImportBlock(file *ast.File) bool {
	for _, decl := range file.Decls {
		if group, ok := decl.(*ast.GenDecl); !ok || group.Tok != token.IMPORT {
			return false
		}
	}
	return len(file.Imports) != 0
}

type documentImports struct {
	paths      map[string]string
	hasLibrary bool
}

func exampleImports(file *ast.File) documentImports {
	imports := documentImports{paths: make(map[string]string, len(file.Imports))}
	for _, spec := range file.Imports {
		importPath, err := strconv.Unquote(spec.Path.Value)
		if err != nil {
			continue
		}
		name := path.Base(importPath)
		if spec.Name != nil {
			name = spec.Name.Name
		}
		imports.paths[name] = importPath
		imports.hasLibrary = imports.hasLibrary || strings.HasPrefix(importPath, milaUIPrefix)
	}
	return imports
}

var documentFence = regexp.MustCompile("^ {0,3}(`{3,}|~{3,})(.*)$")

// documentExamples separates prose from fenced content. Only Go blocks
// contribute selectors; strings, comments and non-Go samples are data.
func documentExamples(text string) (string, []*ast.File) {
	var prose, code strings.Builder
	var blocks []*ast.File
	var fence string
	var goBlock bool
	for line := range strings.Lines(text) {
		m := documentFence.FindStringSubmatch(strings.TrimRight(line, "\r\n"))
		switch {
		case fence == "" && (m == nil || (m[1][0] == '`' && strings.Contains(m[2], "`"))):
			prose.WriteString(line)
		case fence == "":
			info := strings.Fields(m[2])
			fence, goBlock = m[1], len(info) > 0 && info[0] == "go"
		case m != nil && strings.HasPrefix(m[1], fence) && strings.TrimSpace(m[2]) == "":
			if goBlock {
				blocks = append(blocks, parseDocumentExample(code.String()))
				code.Reset()
			}
			fence = ""
		case goBlock:
			code.WriteString(line)
		}
	}
	if fence != "" && goBlock {
		blocks = append(blocks, parseDocumentExample(code.String()))
	}
	return prose.String(), blocks
}

func parseDocumentExample(src string) *ast.File {
	fset := token.NewFileSet()
	if _, err := parser.ParseFile(fset, "", src, parser.PackageClauseOnly); err == nil {
		file, _ := parser.ParseFile(fset, "", src, 0)
		return file
	}
	const header = "package example\n"
	decls, err := parser.ParseFile(fset, "", header+src, 0)
	if err == nil || len(decls.Imports) > 0 || slices.ContainsFunc(decls.Decls, func(decl ast.Decl) bool {
		_, function := decl.(*ast.FuncDecl)
		return function
	}) {
		// Imports and named functions can only occur at file scope. Preserve
		// their parsed selectors when the body contains a placeholder.
		return decls
	}
	// Contextual snippets may contain placeholders. Use the parsed part of
	// the function body even when the complete example cannot compile alone.
	file, _ := parser.ParseFile(fset, "", header+"func example() {\n"+src+"\n}", 0)
	return file
}

func loadPublicUIExports(t *testing.T, root string) map[string]map[string]bool {
	t.Helper()
	exports := map[string]map[string]bool{}
	uiRoot := filepath.Join(root, "ui")
	entries, err := os.ReadDir(uiRoot)
	if err != nil {
		t.Fatal(err)
	}
	dirs := make([]string, 0, len(entries)+1)
	for _, entry := range entries {
		if entry.IsDir() {
			dirs = append(dirs, filepath.Join(uiRoot, entry.Name()))
		}
	}
	dirs = append(dirs, filepath.Join(uiRoot, "icons", "brands"))

	fset := token.NewFileSet()
	for _, dir := range dirs {
		files, err := os.ReadDir(dir)
		if err != nil {
			t.Fatal(err)
		}
		pkgName := filepath.Base(dir)
		symbols := map[string]bool{}
		for _, f := range files {
			if f.IsDir() || !strings.HasSuffix(f.Name(), ".go") || strings.HasSuffix(f.Name(), "_test.go") {
				continue
			}
			parsed, err := parser.ParseFile(fset, filepath.Join(dir, f.Name()), nil, 0)
			if err != nil {
				t.Fatalf("parse %s: %v", filepath.Join(dir, f.Name()), err)
			}
			for _, decl := range parsed.Decls {
				switch d := decl.(type) {
				case *ast.FuncDecl:
					if d.Recv == nil && d.Name.IsExported() {
						symbols[d.Name.Name] = true
					}
				case *ast.GenDecl:
					for _, spec := range d.Specs {
						switch s := spec.(type) {
						case *ast.TypeSpec:
							if s.Name.IsExported() {
								symbols[s.Name.Name] = true
							}
						case *ast.ValueSpec:
							for _, name := range s.Names {
								if name.IsExported() {
									symbols[name.Name] = true
								}
							}
						}
					}
				}
			}
		}
		exports[pkgName] = symbols
	}
	return exports
}

func checkSkillMarkdownFile(t *testing.T, root, path string, exports map[string]map[string]bool, forms skillFormCatalog) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Error(err)
		return
	}
	text := string(data)
	for _, target := range markdownLinkTargets(text) {
		if err := checkSkillLink(root, path, target); err != nil {
			t.Errorf("%s has invalid link %q: %v", path, target, err)
		}
	}
	for _, match := range skillPackageReference.FindAllStringSubmatch(text, -1) {
		info, err := os.Stat(filepath.Join(root, filepath.FromSlash(match[1])))
		if err != nil || !info.IsDir() {
			t.Errorf("%s refers to missing package %q", path, match[1])
		}
	}
	for _, msg := range forms.errorsIn(text) {
		t.Errorf("%s: %s", path, msg)
	}
	checkSkillSymbols(t, path, text, exports)
}

type skillFormCatalog struct {
	numberByCode map[string]int
	maxByName    map[string]int
}

func newSkillFormCatalog(t *testing.T, entries []gallery.CatalogEntry) skillFormCatalog {
	t.Helper()
	forms := skillFormCatalog{numberByCode: map[string]int{}, maxByName: map[string]int{}}
	for _, entry := range entries {
		code := strings.ToLower(entry.Code)
		name, suffix, _ := strings.Cut(code, "-")
		n, err := strconv.Atoi(suffix)
		if err != nil {
			t.Fatalf("invalid Gallery form %q: %v", entry.Code, err)
		}
		forms.numberByCode[code] = n
		forms.maxByName[name] = max(forms.maxByName[name], n)
	}
	return forms
}

func (forms skillFormCatalog) errorsIn(text string) []string {
	var errs []string
	for _, match := range skillFormCode.FindAllStringSubmatch(text, -1) {
		if _, ok := forms.numberByCode[strings.ToLower(match[1])]; !ok {
			errs = append(errs, fmt.Sprintf("unknown Gallery form %q", match[1]))
			continue
		}
		if match[2] == "" {
			continue
		}
		name, _, _ := strings.Cut(match[1], "-")
		end := name + "-" + match[2]
		number, ok := forms.numberByCode[strings.ToLower(end)]
		if !ok {
			errs = append(errs, fmt.Sprintf("unknown Gallery form %q in range %q", end, match[0]))
			continue
		}
		if want := forms.maxByName[strings.ToLower(name)]; number != want {
			errs = append(errs, fmt.Sprintf("Gallery range %q must end at %s-%02d", match[0], name, want))
		}
	}
	return errs
}

func TestSkillFormRanges(t *testing.T) {
	forms := newSkillFormCatalog(t, []gallery.CatalogEntry{
		{Code: "Menu-100"}, {Code: "Menu-01"}, {Code: "Menu-99"}, {Code: "Tag-01"}, {Code: "Tag-02"},
	})
	if got := forms.errorsIn("`Menu-01`..`100`, Menu-99..100, `Tag-01..02`, `Tag-01`"); len(got) != 0 {
		t.Errorf("valid Gallery forms: %v", got)
	}
	for _, tc := range []struct{ text, wantError string }{
		{"`Menu-01`..`99`", "must end at Menu-100"},
		{"Tag-01..02, `Menu-01..99`", "must end at Menu-100"},
		{"Menu-02..100", "unknown Gallery form \"Menu-02\""},
		{"Menu-01..02", "unknown Gallery form \"Menu-02\""},
		{"Menu-01..101", "unknown Gallery form \"Menu-101\""},
		{"Tag-01, Menu-00", "unknown Gallery form \"Menu-00\""},
	} {
		got := forms.errorsIn(tc.text)
		if len(got) != 1 || !strings.Contains(got[0], tc.wantError) {
			t.Errorf("checking %q: got %v, want %q", tc.text, got, tc.wantError)
		}
	}
}

func checkSkillSymbols(t *testing.T, path, text string, exports map[string]map[string]bool) {
	t.Helper()
	for _, msg := range unknownSkillSymbols(path, text, exports) {
		t.Error(msg)
	}
}

func unknownSkillSymbols(path, text string, exports map[string]map[string]bool) []string {
	seen := map[string]bool{}
	var errs []string
	for _, match := range skillSymbolReference.FindAllStringSubmatch(text, -1) {
		pkg, sym, wildcard := match[1], match[2], match[3] == "*"
		pkgExports, ok := exports[pkg]
		if !ok {
			continue
		}
		key := pkg + "." + sym
		if wildcard {
			key += "*"
		}
		if seen[key] {
			continue
		}
		seen[key] = true
		if wildcard {
			matched := false
			for exported := range pkgExports {
				if strings.HasPrefix(exported, sym) {
					matched = true
					break
				}
			}
			if !matched {
				errs = append(errs, fmt.Sprintf("%s refers to unknown exported symbol prefix %q in ui/%s", path, key, pkg))
			}
			continue
		}
		if !pkgExports[sym] {
			errs = append(errs, fmt.Sprintf("%s refers to unknown exported symbol %q in ui/%s", path, key, pkg))
		}
	}
	return errs
}

func TestSkillSymbolCheckDetectsStaleExports(t *testing.T) {
	exports := loadPublicUIExports(t, repoRoot(t))
	valid := "Use `button.Options`, `codeblock.CodeStyle*`, and `theme.TokensFor`."
	if got := unknownSkillSymbols("sample.md", valid, exports); len(got) != 0 {
		t.Fatalf("unexpected errors for valid symbols: %v", got)
	}
	stale := "Use `button.DoesNotExist` and `theme.NoSuchPrefix*`."
	if got := unknownSkillSymbols("sample.md", stale, exports); len(got) != 2 {
		t.Fatalf("expected 2 stale symbol errors, got %d: %v", len(got), got)
	}
}

func TestDocumentSymbolScopes(t *testing.T) {
	exports := map[string]map[string]bool{
		"chart": {"Plot": true}, "button": {"Options": true}, "settings": {"Row": true},
	}
	const text = `Use chart.StaleProse and chart.Pl*.
~~~go
import action "github.com/mira-lake/mila-ui/ui/button"
~~~
~~~go
package view

import (
	"github.com/mira-lake/mila-ui/ui/button"
	action "github.com/egoist/mygo/ui/chart"
)

func view() {
	_ = button.StaleProgram
	_ = action.Native
	button := struct{ Local int }{}
	_ = button.Local
}
var label = "button.StringLiteral" // button.Comment
~~~
~~~go
_ = action.Options{}
_ = action.StaleFragment
_ = settings.Email
~~~
~~~sh
echo chart.ShellOutput
~~~
`
	got := unknownDocumentSymbols("sample.md", text, exports)
	want := []string{"chart.StaleProse", "button.StaleProgram", "button.StaleFragment"}
	if len(got) != len(want) {
		t.Fatalf("symbol errors = %v, want only %v", got, want)
	}
	for i, symbol := range want {
		if !strings.Contains(got[i], symbol) {
			t.Errorf("error %d = %q, want %s", i, got[i], symbol)
		}
	}
}

func TestDocumentSymbolFragments(t *testing.T) {
	exports := map[string]map[string]bool{"chart": {"Plot": true}}
	for _, tc := range []struct{ name, text string }{
		{"SDK program before fragment", `~~~go
package example
import ui "github.com/egoist/mygo/ui"
var _ ui.Element
~~~
~~~go
_ = chart.Missing
~~~
`},
		{"only external page imports", `~~~go
import "time"
~~~
~~~go
_ = time.Second
_ = chart.Missing
~~~
`},
		{"partial declaration with import", `~~~go
import plots "github.com/mira-lake/mila-ui/ui/chart"
func draw() {
	_ = plots.Missing
	...
}
~~~
`},
		{"partial function declaration", "~~~go\nfunc draw() { _ = chart.Missing; ... }\n~~~\n"},
		{"annotated Go fence", "```go no-run\n_ = chart.Missing\n```\n"},
		{"prose after a code span", "```sample```\nUse `chart.Missing` here.\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := unknownDocumentSymbols("sample.md", tc.text, exports)
			if len(got) != 1 || !strings.Contains(got[0], "chart.Missing") {
				t.Errorf("symbol errors = %v, want only chart.Missing", got)
			}
		})
	}
}

func checkSkillLink(root, source, target string) error {
	parsed, err := url.Parse(strings.Trim(target, "<>"))
	if err != nil {
		return err
	}
	if parsed.IsAbs() || parsed.Host != "" || parsed.Path == "" {
		return relativeMarkdownLink(source, target, nil)
	}
	if filepath.IsAbs(parsed.Path) {
		return fmt.Errorf("expected a repository-relative path")
	}
	resolvedRoot, err := filepath.EvalSymlinks(root)
	if err != nil {
		return err
	}
	resolved, err := filepath.EvalSymlinks(filepath.Join(filepath.Dir(source), filepath.FromSlash(parsed.Path)))
	if err != nil {
		return err
	}
	rel, err := filepath.Rel(resolvedRoot, resolved)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return fmt.Errorf("target is outside the repository")
	}
	return relativeMarkdownLink(source, target, nil)
}
