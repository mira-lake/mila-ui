package architecture_test

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"maps"
	"path"
	"slices"
	"strings"
	"testing"
	"unicode"
)

var forbiddenPublicUIDomainTerms = map[string]bool{
	"Session":     true,
	"Sessions":    true,
	"Worktree":    true,
	"Worktrees":   true,
	"Provider":    true,
	"Providers":   true,
	"Quota":       true,
	"Quotas":      true,
	"Agent":       true,
	"Agents":      true,
	"Turn":        true,
	"Turns":       true,
	"Compaction":  true,
	"Compactions": true,
	"Reasoning":   true,
	"Workbench":   true,
	"Workbenches": true,
	"Recap":       true,
	"Recaps":      true,
}

var forbiddenPublicUIDomainCompoundTerms = map[string]bool{
	"ToolCall":   true,
	"ToolCalls":  true,
	"ToolGroup":  true,
	"ToolGroups": true,
}

func splitCamelWords(ident string) []string {
	runes := []rune(ident)
	var words []string
	start := 0
	for i := range runes {
		r := runes[i]
		if r == '_' {
			if i > start {
				words = append(words, string(runes[start:i]))
			}
			start = i + 1
			continue
		}
		if i > start {
			prev := runes[i-1]
			digitBoundary := unicode.IsDigit(r) != unicode.IsDigit(prev)
			nextLower := i+1 < len(runes) && unicode.IsLower(runes[i+1])
			upperBoundary := unicode.IsUpper(r) && (!unicode.IsUpper(prev) || nextLower)
			if digitBoundary || upperBoundary {
				words = append(words, string(runes[start:i]))
				start = i
			}
		}
	}
	if start < len(runes) {
		words = append(words, string(runes[start:]))
	}
	return words
}

func forbiddenDomainTerm(ident string) string {
	words := splitCamelWords(ident)
	for i, w := range words {
		if forbiddenPublicUIDomainTerms[w] {
			return w
		}
		if i+1 < len(words) {
			pair := w + words[i+1]
			if forbiddenPublicUIDomainCompoundTerms[pair] {
				return pair
			}
		}
	}
	return ""
}

// legacyPublicUIDomainSymbolAllowlist pins pre-existing generic identifiers
// whose names overlap forbidden domain words; entries are exact pkg.Symbol keys.
var legacyPublicUIDomainSymbolAllowlist = map[string]bool{
	"ui/filetree.FileRef.Session":    true,
	"ui/motion.DisclosureTurn":       true, // Rotational angular turn for a disclosure indicator, not a conversation turn.
	"ui/motion.DisclosureTurnSpring": true, // Rotational angular turn for a disclosure indicator, not a conversation turn.
}

func publicUIDomainTermProblems(files map[string]*ast.File, allowlist map[string]bool) []string {
	var problems []string
	matched := map[string]bool{}
	for _, rel := range slices.Sorted(maps.Keys(files)) {
		if !strings.HasPrefix(rel, "ui/") {
			continue
		}
		f := files[rel]
		pkgDir := path.Dir(rel)
		check := func(symbol, ident string) {
			if !ast.IsExported(ident) {
				return
			}
			term := forbiddenDomainTerm(ident)
			// Context and token also name generic UI concepts in other packages.
			if pkgDir == "ui/meter" && term == "" {
				for _, word := range splitCamelWords(ident) {
					switch word {
					case "Context", "Contexts", "Token", "Tokens":
						term = word
					}
				}
			}
			if term == "" {
				return
			}
			key := pkgDir + "." + symbol
			matched[key] = true
			if !allowlist[key] {
				problems = append(problems, fmt.Sprintf("%s: exported identifier %s contains forbidden domain term %q (belongs in x/*)", rel, symbol, term))
			}
		}
		for _, decl := range f.Decls {
			switch d := decl.(type) {
			case *ast.FuncDecl:
				if d.Recv != nil {
					recv := ast.Unparen(d.Recv.List[0].Type)
					if star, ok := recv.(*ast.StarExpr); ok {
						recv = ast.Unparen(star.X)
					}
					switch t := recv.(type) {
					case *ast.IndexExpr:
						recv = ast.Unparen(t.X)
					case *ast.IndexListExpr:
						recv = ast.Unparen(t.X)
					}
					if id, ok := recv.(*ast.Ident); ok && !id.IsExported() {
						continue
					}
					if id, ok := recv.(*ast.Ident); ok {
						check(id.Name+"."+d.Name.Name, d.Name.Name)
						continue
					}
				}
				check(d.Name.Name, d.Name.Name)
			case *ast.GenDecl:
				for _, spec := range d.Specs {
					switch s := spec.(type) {
					case *ast.TypeSpec:
						check(s.Name.Name, s.Name.Name)
						if !s.Name.IsExported() {
							continue
						}
						switch t := s.Type.(type) {
						case *ast.StructType:
							for _, field := range t.Fields.List {
								for _, name := range field.Names {
									check(s.Name.Name+"."+name.Name, name.Name)
								}
							}
						case *ast.InterfaceType:
							for _, method := range t.Methods.List {
								for _, name := range method.Names {
									check(s.Name.Name+"."+name.Name, name.Name)
								}
							}
						}
					case *ast.ValueSpec:
						for _, id := range s.Names {
							check(id.Name, id.Name)
						}
					}
				}
			}
		}
	}
	for _, key := range slices.Sorted(maps.Keys(allowlist)) {
		if allowlist[key] && !matched[key] {
			problems = append(problems, fmt.Sprintf("%s: stale domain-term allowlist entry (no matching domain identifier remains)", key))
		}
	}
	return problems
}

// TestPublicUIForbidsDomainTerms ensures stable ui/* packages do not introduce
// domain-specific exported identifiers, struct fields, or interface methods
// (Session, Worktree, Provider, Quota, Agent, Turn, Compaction, Workbench,
// Recap, ToolCall, ToolGroup) that belong in experimental x/*.
func TestPublicUIForbidsDomainTerms(t *testing.T) {
	files := map[string]*ast.File{}
	walkPublicUIPackages(t, func(rel string, _ *token.FileSet, src uiSource) {
		if strings.HasPrefix(rel, "ui/") && !strings.HasSuffix(rel, "_test.go") {
			files[rel] = src.syntax
		}
	})
	for _, problem := range publicUIDomainTermProblems(files, legacyPublicUIDomainSymbolAllowlist) {
		t.Error(problem)
	}
}

func TestForbiddenDomainTerms(t *testing.T) {
	cases := []struct {
		ident string
		want  string
	}{
		{"SessionCard", "Session"},
		{"ArchivedSessions", "Sessions"},
		{"WorktreeBadge", "Worktree"},
		{"WorktreesList", "Worktrees"},
		{"ProviderIcon", "Provider"},
		{"ProvidersMenu", "Providers"},
		{"QuotaBar", "Quota"},
		{"QuotasPanel", "Quotas"},
		{"AgentStatus", "Agent"},
		{"AgentsView", "Agents"},
		{"TurnChanges", "Turn"},
		{"TurnsCounter", "Turns"},
		{"CompactionBanner", "Compaction"},
		{"CompactionsHistory", "Compactions"},
		{"WorkbenchPane", "Workbench"},
		{"WorkbenchesGrid", "Workbenches"},
		{"RecapCard", "Recap"},
		{"RecapsList", "Recaps"},
		{"ToolCallRow", "ToolCall"},
		{"ToolCallsGroup", "ToolCalls"},
		{"ToolGroupState", "ToolGroup"},
		{"ToolGroupsList", "ToolGroups"},
		{"PenTool", ""},
		{"ToolCase", ""},
		{"Toolbar", ""},
		{"Tooltip", ""},
		{"ReturnValue", ""},
		{"DiffViewer", ""},
		{"ReadOnlyPreview", ""},
		{"PreviewOptions", ""},
	}
	for _, tc := range cases {
		if got := forbiddenDomainTerm(tc.ident); got != tc.want {
			t.Errorf("forbiddenDomainTerm(%q) = %q, want %q", tc.ident, got, tc.want)
		}
	}

	fset := token.NewFileSet()
	parse := func(src string) *ast.File {
		t.Helper()
		f, err := parser.ParseFile(fset, "fixture.go", src, 0)
		if err != nil {
			t.Fatal(err)
		}
		return f
	}
	files := map[string]*ast.File{
		"ui/motion/disclosure.go": parse(`package motion
func DisclosureTurn() {}
func DisclosureTurnSpring() {}
`),
		"ui/meter/domain.go": parse(`package meter
func ContextUsage() {}
type TokenBudget struct {}
`),
		"ui/sample/domain.go": parse(`package sample
type CompactionsNotice struct {
	Workbenches int
}
func TurnSummary() {}
`),
	}
	allow := map[string]bool{
		"ui/motion.DisclosureTurn":       true,
		"ui/motion.DisclosureTurnSpring": true,
	}
	problems := publicUIDomainTermProblems(files, allow)
	if len(problems) != 5 {
		t.Fatalf("got %d problems (%v), want 5", len(problems), problems)
	}
	joined := strings.Join(problems, "\n")
	for _, want := range []string{`Compactions`, `Workbenches`, `Turn`, `Context`, `Token`} {
		if !strings.Contains(joined, want) {
			t.Errorf("missing expected domain-term diagnostic for %q in:\n%s", want, joined)
		}
	}
}
