package architecture_test

import (
	"fmt"
	"net/url"
	"os"
	"os/exec"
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
var skillLinkDefinition = regexp.MustCompile(`(?m)^ {0,3}\[[^\]\n]+\]:\s*(<[^>]+>|\S+)`)

// TestSkillCatalogIndexUpToDate keeps the generated index in sync with its
// sources and checks its displayed ranges against the running Gallery catalog.
func TestSkillCatalogIndexUpToDate(t *testing.T) {
	root := repoRoot(t)
	data, err := os.ReadFile(filepath.Join(root, skillIndex))
	if err != nil {
		t.Fatal(err)
	}
	command := exec.Command("python3", "scripts/generate-skill-index.py", "--check")
	command.Dir = root
	if out, err := command.CombinedOutput(); err != nil {
		t.Errorf("regenerate the Skill catalog index: %v\n%s", err, out)
	}

	foundPackages := map[string]bool{}
	for _, match := range indexPackageRow.FindAllStringSubmatch(string(data), -1) {
		if foundPackages[match[1]] {
			t.Errorf("duplicate package row for %s", match[1])
		}
		foundPackages[match[1]] = true
	}
	packages, err := os.ReadDir(filepath.Join(root, "ui"))
	if err != nil {
		t.Fatal(err)
	}
	for _, pkg := range packages {
		if pkg.IsDir() && !foundPackages["ui/"+pkg.Name()] {
			t.Errorf("missing index row for ui/%s", pkg.Name())
		}
	}
	if !foundPackages["ui/icons/brands"] {
		t.Error("missing index row for ui/icons/brands")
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
		cells := strings.SplitN(strings.ReplaceAll(strings.TrimSpace(line), `\|`, "&#124;"), "|", 5)
		if len(cells) != 5 || !strings.Contains(cells[2], "`") {
			continue
		}
		label := strings.TrimSpace(cells[1])
		var module [2]string
		var codes []string
		var docs []string
		for _, item := range strings.Split(cells[2], ",") {
			codes = append(codes, expandIndexCodes(t, strings.Trim(strings.TrimSpace(item), "`"))...)
		}
		for _, code := range codes {
			entry, exists := entries[code]
			if !exists {
				t.Errorf("index contains unknown or repeated code %s", code)
				continue
			}
			delete(entries, code)
			key := [2]string{entry.NavigationGroup, entry.NavigationModule}
			if module == [2]string{} {
				module = key
			} else if module != key {
				t.Errorf("row %q mixes Gallery modules at %s", label, code)
			}
			if !slices.Contains(docs, "../../../../"+entry.Doc) {
				docs = append(docs, "../../../../"+entry.Doc)
			}
		}
		if len(codes) != moduleSizes[module] {
			t.Errorf("row %q has %d forms, Gallery module has %d", label, len(codes), moduleSizes[module])
		}
		slices.Sort(docs)
		links := markdownLinkTargets(cells[3])
		slices.Sort(links)
		if !slices.Equal(links, docs) {
			t.Errorf("row %q guides = %v, Gallery guides = %v", label, links, docs)
		}
	}
	for code := range entries {
		t.Errorf("missing live Gallery code %s", code)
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

// TestSkillReferencesValid verifies links and import references throughout the Skill.
func TestSkillReferencesValid(t *testing.T) {
	root := repoRoot(t)
	err := filepath.WalkDir(filepath.Join(root, skillDirectory), func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !entry.IsDir() && filepath.Ext(path) == ".md" {
			rel, err := filepath.Rel(root, path)
			if err != nil {
				return err
			}
			// Remove the filename condition once the authored Skill and its
			// references have been replaced in Phase 3-A.
			checkSkillMarkdownFile(t, root, path, filepath.ToSlash(rel) == skillIndex)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func checkSkillMarkdownFile(t *testing.T, root, path string, rejectRetired bool) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Error(err)
		return
	}
	text := string(data)
	links := markdownLinkTargets(text)
	for _, match := range skillLinkDefinition.FindAllStringSubmatch(markdownWithoutFences(text), -1) {
		links = append(links, match[1])
	}
	for _, target := range links {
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
	if rejectRetired {
		for _, retired := range retiredSkillReferences {
			if match := retired.FindString(text); match != "" {
				t.Errorf("%s contains retired reference %q", path, match)
			}
		}
	}
}

var retiredSkillReferences = []*regexp.Regexp{
	regexp.MustCompile(`\b(?:ButtonOptions|ButtonStyle|BadgeOptions|TagOptions|TagTone|TabsVariant|FileTreeState|CodeBlockOptions|TableOptions|TreeTableState)\b`),
	// Codes reused by live registrations are validated against Gallery above.
	regexp.MustCompile(`\b(?:WorkingState-01|ContextPercent-01|Button-19|Button-20)\b`),
}

func checkSkillLink(root, source, target string) error {
	parsed, err := url.Parse(strings.Trim(target, "<>"))
	if err != nil {
		return err
	}
	if parsed.IsAbs() || parsed.Host != "" || parsed.Path == "" {
		return relativeMarkdownLink(source, target)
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
	return relativeMarkdownLink(source, target)
}
