package architecture_test

import (
	"errors"
	"fmt"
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
	"testing/fstest"

	"github.com/mira-lake/mila-ui/internal/gallery"
)

const skillDirectory = ".agents/skills/mila-ui"
const skillIndex = skillDirectory + "/references/catalog-index.md"

var indexPackageRow = regexp.MustCompile("(?m)^\\| `((?:ui|x)/[^ `]+)` \\|")
var indexCodeRange = regexp.MustCompile(`([A-Za-z]+)-(\d+)(?:\.\.([A-Za-z]+)-(\d+))?`)
var skillPackageReference = regexp.MustCompile("`(?:github\\.com/mira-lake/mila-ui/)?((?:ui|x)/[A-Za-z0-9_-]+(?:/[A-Za-z0-9_-]+)*)`")

// Range endpoints may share a Markdown code span or use separate spans.
var skillFormCode = regexp.MustCompile("\\b([A-Z][A-Za-z0-9]*-[0-9]{2,})(?:`?\\.\\.`?([0-9]+))?\\b")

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
	if os.Getenv("MILA_SKIP_SKILL_INDEX_CHECK") != "1" {
		command := exec.Command("python3", "scripts/generate-skill-index.py", "--check")
		command.Dir = root
		if out, err := command.CombinedOutput(); err != nil {
			reportSkillIndexDrift(t, "regenerate the Skill catalog index: %v\n%s", err, out)
		}
	}

	foundPackages := map[string]bool{}
	for _, match := range indexPackageRow.FindAllStringSubmatch(string(data), -1) {
		if foundPackages[match[1]] {
			reportSkillIndexDrift(t, "duplicate package row for %s", match[1])
		}
		foundPackages[match[1]] = true
	}
	missing, err := missingPackageRows(os.DirFS(root), foundPackages)
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range missing {
		reportSkillIndexDrift(t, "missing index row for %s", name)
	}
	checkIndexedCatalog(t, root, string(data))
}

func missingPackageRows(tree fs.FS, indexed map[string]bool) ([]string, error) {
	var missing []string
	for _, rootDir := range publicRootDirs {
		if rootDir != "ui" {
			if _, err := fs.Stat(tree, rootDir); errors.Is(err, fs.ErrNotExist) {
				continue
			}
		}
		err := fs.WalkDir(tree, rootDir, func(name string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() && (d.Name() == "testdata" || d.Name() == "vendor" || strings.HasPrefix(d.Name(), ".") || strings.HasPrefix(d.Name(), "_")) {
				return fs.SkipDir
			}
			if d.Name() == "doc.go" && !d.IsDir() && !indexed[path.Dir(name)] {
				data, err := fs.ReadFile(tree, name)
				if err != nil {
					return err
				}
				f, err := parser.ParseFile(token.NewFileSet(), name, data, parser.PackageClauseOnly)
				if err != nil {
					return err
				}
				if f.Name.Name != "main" && !strings.HasSuffix(f.Name.Name, "_test") {
					missing = append(missing, path.Dir(name))
				}
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	return missing, nil
}

func TestNestedPackageRows(t *testing.T) {
	tree := fstest.MapFS{}
	for _, p := range []string{"ui/parent", "ui/parent/nested", "ui/testdata/child"} {
		tree[p+"/doc.go"] = &fstest.MapFile{Data: []byte("package sample")}
	}
	got, err := missingPackageRows(tree, map[string]bool{"ui/parent": true})
	if err != nil || !slices.Equal(got, []string{"ui/parent/nested"}) {
		t.Fatalf("%v, %v", got, err)
	}

	tree["x/session/doc.go"] = &fstest.MapFile{Data: []byte("package session")}
	got, err = missingPackageRows(tree, map[string]bool{"ui/parent": true, "ui/parent/nested": true})
	if err != nil || !slices.Equal(got, []string{"x/session"}) {
		t.Fatalf("with x/session: got %v, err=%v; want [x/session]", got, err)
	}
	if m := indexPackageRow.FindStringSubmatch("| `x/session` | desc |"); len(m) != 2 || m[1] != "x/session" {
		t.Fatalf("indexPackageRow did not match x/session: %v", m)
	}
	if m := skillPackageReference.FindStringSubmatch("See `github.com/mira-lake/mila-ui/x/session`."); len(m) != 2 || m[1] != "x/session" {
		t.Fatalf("skillPackageReference did not match x/session: %v", m)
	}
}

func checkIndexedCatalog(t *testing.T, root, index string) {
	t.Helper()
	entries := map[string]gallery.CatalogEntry{}
	moduleSizes := map[[2]string]int{}
	moduleSeen := map[[2]string]int{}
	for _, entry := range gallery.Catalog() {
		entries[entry.Code] = entry
		moduleSizes[[2]string{entry.NavigationGroup, entry.NavigationModule}]++
	}
	_, catalog, ok := strings.Cut(index, "## Gallery showroom")
	if !ok {
		t.Fatal("missing Gallery showroom table")
	}
	for line := range strings.Lines(catalog) {
		cells := strings.SplitN(strings.ReplaceAll(strings.TrimSpace(line), `\|`, "&#124;"), "|", 7)
		if len(cells) != 7 || !strings.Contains(cells[2], "`") {
			continue
		}
		label := strings.TrimSpace(cells[1])
		var module [2]string
		var rowGuide string
		var codes, topics []string
		for _, item := range strings.Split(cells[2], ",") {
			codes = append(codes, expandIndexCodes(t, strings.Trim(strings.TrimSpace(item), "`"))...)
		}
		lastOrder := 0
		for _, code := range codes {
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
			if rowGuide == "" {
				rowGuide = entry.Guide
			} else if rowGuide != entry.Guide {
				reportSkillIndexDrift(t, "row %q mixes guides %q and %q at %s", label, rowGuide, entry.Guide, code)
			}
			if entry.NavigationOrder <= lastOrder {
				reportSkillIndexDrift(t, "%s is out of Gallery navigation order in row %q", code, label)
			}
			lastOrder = entry.NavigationOrder
			moduleSeen[module]++
		}
		slices.Sort(topics)
		indexTopics := strings.Split(strings.Trim(strings.TrimSpace(cells[3]), "`"), "`, `")
		if !slices.Equal(indexTopics, topics) {
			reportSkillIndexDrift(t, "row %q topics = %v, Gallery topics = %v", label, indexTopics, topics)
		}
		guideCell := strings.TrimSpace(cells[4])
		guideFile := filepath.Join(root, skillDirectory, "references", "components", rowGuide+".md")
		wantGuide := "`components/" + rowGuide + ".md`"
		if _, err := os.Stat(guideFile); err == nil {
			wantGuide = fmt.Sprintf("[%s](components/%s.md)", rowGuide, rowGuide)
		}
		if rowGuide != "" && guideCell != wantGuide {
			reportSkillIndexDrift(t, "row %q guide cell = %q, want %q", label, guideCell, wantGuide)
		}
		sourceCell := strings.TrimSpace(cells[5])
		if len(markdownLinkTargets(sourceCell)) != 0 {
			reportSkillIndexDrift(t, "row %q Gallery source must use inline code paths, not links: %q", label, sourceCell)
		}
		sources := strings.Split(sourceCell, ",")
		if len(sources) == 0 || sourceCell == "" {
			reportSkillIndexDrift(t, "row %q has no Gallery source", label)
		}
		for _, item := range sources {
			src := strings.Trim(strings.TrimSpace(item), "`")
			if !strings.HasPrefix(src, "internal/gallery/") || filepath.Ext(src) != ".go" {
				reportSkillIndexDrift(t, "row %q has invalid Gallery source %q", label, src)
			}
		}
	}
	for mod, want := range moduleSizes {
		if got := moduleSeen[mod]; got != want {
			reportSkillIndexDrift(t, "module %v has %d indexed forms, Gallery has %d", mod, got, want)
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
	exports := loadPublicUIExports(t)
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
		if err != nil {
			t.Errorf("%s refers to missing package %q", path, match[1])
			continue
		}
		if strings.HasSuffix(match[1], "/LICENSE") {
			if !info.Mode().IsRegular() {
				t.Errorf("%s refers to non-file license %q", path, match[1])
			}
			continue
		}
		if !info.IsDir() {
			t.Errorf("%s refers to missing package %q", path, match[1])
		}
	}
	relPath, _ := filepath.Rel(filepath.Join(root, skillDirectory), path)
	relSlash := filepath.ToSlash(relPath)
	requireFamilyMax := relSlash != "references/catalog-index.md" && !strings.HasPrefix(relSlash, "references/components/")
	for _, msg := range forms.errorsIn(text, requireFamilyMax) {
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

func (forms skillFormCatalog) errorsIn(text string, requireFamilyMax bool) []string {
	var errs []string
	for _, match := range skillFormCode.FindAllStringSubmatch(text, -1) {
		startNumber, ok := forms.numberByCode[strings.ToLower(match[1])]
		if !ok {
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
		if number <= startNumber {
			errs = append(errs, fmt.Sprintf("invalid Gallery range %q", match[0]))
			continue
		}
		if requireFamilyMax {
			if want := forms.maxByName[strings.ToLower(name)]; number != want {
				errs = append(errs, fmt.Sprintf("Gallery range %q must end at %s-%02d", match[0], name, want))
			}
		}
	}
	return errs
}

func TestSkillFormRanges(t *testing.T) {
	forms := newSkillFormCatalog(t, []gallery.CatalogEntry{
		{Code: "Menu-100"}, {Code: "Menu-01"}, {Code: "Menu-99"}, {Code: "Tag-01"}, {Code: "Tag-02"},
	})
	if got := forms.errorsIn("`Menu-01`..`100`, Menu-99..100, `Tag-01..02`, `Tag-01`", true); len(got) != 0 {
		t.Errorf("valid Gallery forms: %v", got)
	}
	if got := forms.errorsIn("`Menu-01..99`", false); len(got) != 0 {
		t.Errorf("split-guide partial range should be allowed when exact parity checks apply: %v", got)
	}
	for _, tc := range []struct{ text, wantError string }{
		{"`Menu-01`..`99`", "must end at Menu-100"},
		{"Tag-01..02, `Menu-01..99`", "must end at Menu-100"},
		{"Menu-02..100", "unknown Gallery form \"Menu-02\""},
		{"Menu-01..02", "unknown Gallery form \"Menu-02\""},
		{"Menu-01..101", "unknown Gallery form \"Menu-101\""},
		{"Tag-01, Menu-00", "unknown Gallery form \"Menu-00\""},
	} {
		got := forms.errorsIn(tc.text, true)
		if len(got) != 1 || !strings.Contains(got[0], tc.wantError) {
			t.Errorf("checking %q: got %v, want %q", tc.text, got, tc.wantError)
		}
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
		return fmt.Errorf("expected a skill-relative path")
	}
	resolvedSkillRoot, err := filepath.EvalSymlinks(filepath.Join(root, skillDirectory))
	if err != nil {
		return err
	}
	resolved, err := filepath.EvalSymlinks(filepath.Join(filepath.Dir(source), filepath.FromSlash(parsed.Path)))
	if err != nil {
		return err
	}
	rel, err := filepath.Rel(resolvedSkillRoot, resolved)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return fmt.Errorf("target escapes %s", skillDirectory)
	}
	return relativeMarkdownLink(source, target, nil)
}
