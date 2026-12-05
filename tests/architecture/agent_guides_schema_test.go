package architecture_test

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"

	"github.com/mira-lake/mila-ui/internal/catalogref"
	"github.com/mira-lake/mila-ui/internal/gallery"
)

// Every canonical component guide must be authored and validated.
const requireAllAgentGuides = true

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

// splitPackageCloseOwners binds every exported Close() type belonging to a
// package shared across multiple guides (or consumed across packages) to its
// canonical owning guide slug(s), independent of guide prose.
var splitPackageCloseOwners = map[string][]string{
	"ui/button.UndoButtonState":        {"button"},
	"ui/card.ToolGroupState":           {"tool-call"},
	"ui/composer.ExecutionState":       {"composer", "model-selector"},
	"ui/composer.GoalState":            {"composer"},
	"ui/composer.State":                {"composer"},
	"ui/hovercard.Scope":               {"hover-card", "project-navigation"},
	"ui/meter.ContextCapacityState":    {"context-meter"},
	"ui/shortcut.RecorderState":        {"shortcut", "keybindings-settings"},
	"ui/sidebar.ArchivedSessionsState": {"project-navigation"},
	"ui/status.PreferenceField":        {"toggle"},
}

var (
	agentGuideFilePattern     = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*\.md$`)
	agentGuideFormCodePattern = regexp.MustCompile(`\b([A-Z][A-Za-z0-9]*)-([0-9]{2,})(?:\.\.(?:([A-Z][A-Za-z0-9]*)-)?([0-9]{2,}))?\b`)
	agentGuideStructDump      = regexp.MustCompile(`\btype\s+[A-Z][A-Za-z0-9_]*\s+struct\s*\{`)
	agentGuideInternalPath    = regexp.MustCompile(`\binternal/`)
	agentGuideWindowsPath     = regexp.MustCompile(`[A-Za-z]:\\`)
	agentGuideMaintainerRef   = regexp.MustCompile(`\b(?:scripts/generate-[a-z0-9_-]+\.py|scripts/check(?:\.sh|-[a-z0-9_-]+\.py)|catalog_entries\.go|agent_guides_gen)\b`)
)

type agentGuideSpec struct {
	slug         string
	packages     []string
	extended     bool
	body         string
	sections     map[string]string
	sectionOrder []string
}

type closeOwnership struct {
	requiredBySlug map[string][]closeRequirement
	allCloseKeys   []string
}

type closeRequirement struct {
	pkgPath  string
	pkgName  string
	typeName string
}

func buildCloseOwnership(t *testing.T, idx *publicUITypeIndex) closeOwnership {
	t.Helper()

	guidesPerPackage := map[string][]string{}
	for slug, pkgs := range catalogref.CanonicalGuidePackages {
		for _, pkg := range pkgs {
			guidesPerPackage[pkg] = append(guidesPerPackage[pkg], slug)
		}
	}
	for pkg := range guidesPerPackage {
		slices.Sort(guidesPerPackage[pkg])
	}

	requiredBySlug := map[string][]closeRequirement{}
	addReq := func(slug, pkgPath, pkgName, typeName string) {
		req := closeRequirement{pkgPath: pkgPath, pkgName: pkgName, typeName: typeName}
		if !slices.Contains(requiredBySlug[slug], req) {
			requiredBySlug[slug] = append(requiredBySlug[slug], req)
		}
	}

	var allCloseKeys []string
	declaredCloseKeys := map[string]bool{}
	for _, pkgPath := range sortedMapKeys(idx.byPath) {
		pkg := idx.byPath[pkgPath]
		for _, typeName := range idx.closeTypes[pkgPath] {
			key := pkgPath + "." + typeName
			allCloseKeys = append(allCloseKeys, key)
			declaredCloseKeys[key] = true

			if owners, explicit := splitPackageCloseOwners[key]; explicit {
				if len(owners) == 0 {
					t.Errorf("splitPackageCloseOwners[%q] must name at least one guide slug", key)
					continue
				}
				for _, slug := range owners {
					if _, ok := catalogref.CanonicalGuidePackages[slug]; !ok {
						t.Errorf("splitPackageCloseOwners[%q] references unknown guide slug %q", key, slug)
						continue
					}
					addReq(slug, pkgPath, pkg.Name(), typeName)
				}
				continue
			}

			owners := guidesPerPackage[pkgPath]
			if len(owners) == 1 {
				addReq(owners[0], pkgPath, pkg.Name(), typeName)
				continue
			}
			t.Errorf("exported Close() type %s in split package %s (guides %v) must be assigned in splitPackageCloseOwners",
				key, pkgPath, owners)
		}
	}
	for key := range splitPackageCloseOwners {
		if !declaredCloseKeys[key] {
			t.Errorf("splitPackageCloseOwners contains stale or unknown Close() type %q", key)
		}
	}
	for slug := range requiredBySlug {
		slices.SortFunc(requiredBySlug[slug], func(a, b closeRequirement) int {
			if cmp := strings.Compare(a.pkgPath, b.pkgPath); cmp != 0 {
				return cmp
			}
			return strings.Compare(a.typeName, b.typeName)
		})
	}
	slices.Sort(allCloseKeys)
	return closeOwnership{requiredBySlug: requiredBySlug, allCloseKeys: allCloseKeys}
}

// TestAgentGuidesSchemaAndSymbols runs fail-closed structural, canonical
// package membership, symbol, independent Close() lifecycle, reverse form-set,
// and public-hygiene checks on every authored component guide as an individual
// named subtest.
func TestAgentGuidesSchemaAndSymbols(t *testing.T) {
	root := repoRoot(t)
	typeIndex := loadPublicUITypeIndex(t)
	ownership := buildCloseOwnership(t, typeIndex)

	formsByGuide := map[string][]string{}
	canonicalSlugs := map[string]bool{"surface": true}
	for _, entry := range gallery.Catalog() {
		if !catalogref.GuideSlugPattern.MatchString(entry.Guide) {
			t.Errorf("catalog entry %s (%s) has invalid Guide slug %q", entry.Code, entry.ID, entry.Guide)
			continue
		}
		if _, ok := catalogref.CanonicalGuidePackages[entry.Guide]; !ok {
			t.Errorf("catalog entry %s (%s) Guide %q is missing from catalogref.CanonicalGuidePackages", entry.Code, entry.ID, entry.Guide)
		}
		canonicalSlugs[entry.Guide] = true
		formsByGuide[entry.Guide] = append(formsByGuide[entry.Guide], entry.Code)
	}
	for slug := range formsByGuide {
		slices.Sort(formsByGuide[slug])
	}
	for slug, pkgs := range catalogref.CanonicalGuidePackages {
		if !canonicalSlugs[slug] {
			t.Errorf("canonical guide slug %q has no Gallery form and is not \"surface\"", slug)
		}
		for _, pkg := range pkgs {
			if typeIndex.byPath[pkg] == nil {
				t.Errorf("canonical guide %q lists unknown public package %q", slug, pkg)
			}
		}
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

	coveredCloseKeys := map[string]bool{}
	for _, filename := range filenames {
		slug := strings.TrimSuffix(filename, ".md")
		data := authored[slug]
		t.Run(slug, func(t *testing.T) {
			if !canonicalSlugs[slug] {
				t.Errorf("guide slug %q is not in the canonical catalog slug set", slug)
			}
			spec, errs := validateAgentGuide(slug, data, formsByGuide[slug], typeIndex, ownership)
			for _, msg := range errs {
				t.Error(msg)
			}
			if spec != nil {
				stateSection := spec.sections["State, Identity & Host Ownership"]
				for _, req := range ownership.requiredBySlug[slug] {
					if hasExplicitCloseReference(stateSection, req.pkgName, req.typeName) {
						coveredCloseKeys[req.pkgPath+"."+req.typeName] = true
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
		for _, key := range ownership.allCloseKeys {
			if !coveredCloseKeys[key] {
				t.Errorf("public Close() type %s is not documented in its owning component guide's State, Identity & Host Ownership section", key)
			}
		}
	}
}

func validateAgentGuide(slug string, raw []byte, wantForms []string, idx *publicUITypeIndex, ownership closeOwnership) (*agentGuideSpec, []string) {
	var errs []string
	addErr := func(format string, args ...any) {
		errs = append(errs, fmt.Sprintf(format, args...))
	}

	if !catalogref.GuideSlugPattern.MatchString(slug) {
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

	meta, body, err := catalogref.ParseGuide(slug, raw)
	if err != nil {
		addErr("frontmatter: %v", err)
		return nil, errs
	}
	if meta.Extended && !extendedAgentGuides[slug] {
		addErr("slug %q is not in the reviewed extended guide allowlist", slug)
	}
	for _, pkg := range meta.Packages {
		if idx.byPath[pkg] == nil {
			addErr("frontmatter package %q is not a real public ui/... package", pkg)
		}
	}

	// Enforce exact canonical slug -> packages set equality.
	if canonicalPkgs := catalogref.CanonicalPackagesFor(slug); canonicalPkgs != nil {
		gotPkgs := slices.Clone(meta.Packages)
		slices.Sort(gotPkgs)
		if !slices.Equal(gotPkgs, canonicalPkgs) {
			addErr("frontmatter packages %v do not match canonical packages %v for slug %q", gotPkgs, canonicalPkgs, slug)
		}
	}

	// Size & anti-dump checks.
	maxLines := 45
	maxBytes := 6144
	if meta.Extended {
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
	if homePath.MatchString(body) || agentGuideWindowsPath.MatchString(body) {
		addErr("guide must not contain local filesystem paths")
	}
	if match := agentGuideMaintainerRef.FindString(body); match != "" {
		addErr("guide must not contain gallery maintainer directive %q", match)
	}

	// Section skeleton checks.
	spec := &agentGuideSpec{
		slug:     slug,
		packages: meta.Packages,
		extended: meta.Extended,
		body:     body,
		sections: map[string]string{},
	}
	errs = append(errs, parseAndCheckSkeleton(spec)...)

	// Required package imports in Entry Points & Forms.
	entrySection := spec.sections["Entry Points & Forms"]
	for _, pkgPath := range meta.Packages {
		wantImport := modulePath + "/" + pkgPath
		if !strings.Contains(entrySection, wantImport) {
			addErr("## Entry Points & Forms must explicitly list import %q", wantImport)
		}
	}

	// Exact reverse form-set parity in Entry Points & Forms.
	errs = append(errs, checkReverseFormParity(entrySection, wantForms)...)

	// Full-path, type-checked Go symbol verification.
	errs = append(errs, checkAgentGuideSymbols(body, meta.Packages, idx)...)

	// Independent canonical Close() lifecycle coverage in State, Identity & Host Ownership.
	stateSection := spec.sections["State, Identity & Host Ownership"]
	for _, req := range ownership.requiredBySlug[slug] {
		if !hasExplicitCloseReference(stateSection, req.pkgName, req.typeName) {
			addErr("## State, Identity & Host Ownership must explicitly document %s.Close for %s", req.typeName, req.pkgPath)
		}
	}

	return spec, errs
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
	}

	for title, sl := range sectionLines {
		spec.sections[title] = strings.TrimSpace(strings.Join(sl, "\n"))
	}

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

// TestAgentGuidesSchemaRejectsDefects proves canonical package membership,
// independent Close() ownership, unified frontmatter rules, and structural
// gates all fail closed.
func TestAgentGuidesSchemaRejectsDefects(t *testing.T) {
	idx := loadPublicUITypeIndex(t)
	ownership := buildCloseOwnership(t, idx)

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
	if _, errs := validateAgentGuide("helptip", []byte(validHelpTip), wantForms, idx, ownership); len(errs) != 0 {
		t.Fatalf("baseline valid fixture failed: %v", errs)
	}

	// Block list YAML frontmatter is accepted identically across all consumers.
	blockHelpTip := strings.Replace(validHelpTip, "packages: [\"ui/helptip\"]\n", "packages:\n  - ui/helptip\n", 1)
	if _, errs := validateAgentGuide("helptip", []byte(blockHelpTip), wantForms, idx, ownership); len(errs) != 0 {
		t.Fatalf("valid block-list frontmatter failed: %v", errs)
	}

	// Split-package guides send-button and toggle-group do NOT own UndoButtonState.Close.
	validSendButton := `---
packages: ["ui/button"]
---

# Send Button (` + "`ui/button`" + `)

Chat send and stop action trigger.

## Use / Do Not Use

- Use ` + "`button.SendButton`" + ` for chat submission and stop triggers.
- Do not use for standard toolbar actions.

## Entry Points & Forms

- Import ` + "`github.com/mira-lake/mila-ui/ui/button`" + `.
- Call ` + "`button.SendButton(c, o)`" + ` with ` + "`button.SendButtonOptions`" + `.
- Forms: ` + "`SendButton-01`" + `.

## State, Identity & Host Ownership

- Key with ` + "`c.Key(...)`" + `. Host owns submission and cancellation.

## Key Contracts & Pitfalls

- Host controls ` + "`button.SendButtonOptions.Status`" + `.
- Stop state reflects active work only.
- Keep submit side effects outside rendering.
`
	if _, errs := validateAgentGuide("send-button", []byte(validSendButton), []string{"SendButton-01"}, idx, ownership); len(errs) != 0 {
		t.Fatalf("send-button should not be forced to document UndoButtonState.Close: %v", errs)
	}

	validToggleGroup := `---
packages: ["ui/button"]
---

# Toggle Group (` + "`ui/button`" + `)

Compact multi-select bordered toggle strip.

## Use / Do Not Use

- Use ` + "`button.ToggleGroup`" + ` for multi-select compact strips.
- Do not use for mutually exclusive tabs.

## Entry Points & Forms

- Import ` + "`github.com/mira-lake/mila-ui/ui/button`" + `.
- Call ` + "`button.ToggleGroup(c, items, o)`" + ` with ` + "`button.ToggleGroupOptions`" + `.
- Forms: ` + "`ToggleGroup-01..03`" + `.

## State, Identity & Host Ownership

- Key with ` + "`c.Key(...)`" + `. Caller owns each item's ` + "`*bool`" + `.

## Key Contracts & Pitfalls

- Single Tab stop with arrow navigation.
- Do not invert ` + "`*bool`" + ` inside ` + "`OnChange`" + `.
- Provide accessible labels for icon items.
`
	if _, errs := validateAgentGuide("toggle-group", []byte(validToggleGroup), []string{"ToggleGroup-01", "ToggleGroup-02", "ToggleGroup-03"}, idx, ownership); len(errs) != 0 {
		t.Fatalf("toggle-group should not be forced to document UndoButtonState.Close: %v", errs)
	}

	// tool-call omits card.ToolGroup from Entry Points & Forms, yet MUST still document ToolGroupState.Close!
	toolCallMissingClose := `---
packages: ["ui/card"]
---

# Tool Call (` + "`ui/card`" + `)

Tool invocation rows and grouped execution recaps.

## Use / Do Not Use

- Use ` + "`card.ToolCall`" + ` for single tool invocations.
- Do not use for generic disclosure panels.

## Entry Points & Forms

- Import ` + "`github.com/mira-lake/mila-ui/ui/card`" + `.
- Call ` + "`card.ToolCall(c, o)`" + ` with ` + "`card.ToolCallOptions`" + `.
- Forms: ` + "`ToolCall-01..07`" + `.

## State, Identity & Host Ownership

- Key every row with ` + "`c.Key(...)`" + `.

## Key Contracts & Pitfalls

- Share ` + "`NameWidth`" + ` across sibling calls.
- Host owns tool execution state.
- Keep detail closures lightweight.
`

	// model-selector drops ui/slider from frontmatter while still citing slider symbols.
	modelSelectorDroppedSlider := `---
packages: ["ui/composer"]
---

# Model Selector

Session model and reasoning selector.

## Use / Do Not Use

- Use ` + "`composer.ExecutionPicker`" + ` and ` + "`slider.ReasoningSlider`" + ` for model controls.
- Do not use for plain dropdowns.

## Entry Points & Forms

- Import ` + "`github.com/mira-lake/mila-ui/ui/composer`" + `.
- Call ` + "`composer.ExecutionPicker(c, state, o)`" + `.
- Forms: ` + "`ModelSelector-01..03`" + `.

## State, Identity & Host Ownership

- Call ` + "`ExecutionState.Close`" + ` on retire.

## Key Contracts & Pitfalls

- Host owns model selection persistence.
- Retain one ` + "`composer.ExecutionState`" + ` per window.
- Key triggers with ` + "`c.Key(...)`" + `.
`

	for _, tc := range []struct {
		name      string
		slug      string
		content   string
		forms     []string
		wantError string
	}{
		{
			name:      "tool-call cannot dodge ToolGroupState.Close by omitting ToolGroup",
			slug:      "tool-call",
			content:   toolCallMissingClose,
			forms:     []string{"ToolCall-01", "ToolCall-02", "ToolCall-03", "ToolCall-04", "ToolCall-05", "ToolCall-06", "ToolCall-07"},
			wantError: "must explicitly document ToolGroupState.Close",
		},
		{
			name:      "model-selector dropping ui/slider rejected",
			slug:      "model-selector",
			content:   modelSelectorDroppedSlider,
			forms:     []string{"ModelSelector-01", "ModelSelector-02", "ModelSelector-03"},
			wantError: "do not match canonical packages [ui/composer ui/slider]",
		},
		{
			name:      "bare Close() does not satisfy UndoButtonState.Close",
			slug:      "button",
			content:   strings.ReplaceAll(strings.ReplaceAll(validHelpTip, "ui/helptip", "ui/button"), "`helptip.HelpTip`", "`button.Button`") + "\n- Call `Close()` on retire.\n",
			forms:     wantForms,
			wantError: "must explicitly document UndoButtonState.Close",
		},
		{
			name:      "empty flow list entry rejected",
			slug:      "helptip",
			content:   strings.Replace(validHelpTip, "packages: [\"ui/helptip\"]\n", "packages: [\"ui/helptip\", ]\n", 1),
			forms:     wantForms,
			wantError: "empty list entry",
		},
		{
			name:      "malformed frontmatter quotes rejected",
			slug:      "helptip",
			content:   strings.Replace(validHelpTip, "packages: [\"ui/helptip\"]\n", "packages: [\"ui/helptip']\n", 1),
			forms:     wantForms,
			wantError: "malformed quotes",
		},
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
			name:      "reverse form parity mismatch rejected",
			slug:      "helptip",
			content:   strings.Replace(validHelpTip, "`HelpTip-01..03`", "`HelpTip-01..02`", 1),
			forms:     wantForms,
			wantError: "form-set mismatch",
		},
		{
			name:      "internal path rejected",
			slug:      "helptip",
			content:   strings.Replace(validHelpTip, "host side effects", "internal/gallery helper", 1),
			forms:     wantForms,
			wantError: "internal/ paths",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, errs := validateAgentGuide(tc.slug, []byte(tc.content), tc.forms, idx, ownership)
			if !slices.ContainsFunc(errs, func(e string) bool { return strings.Contains(e, tc.wantError) }) {
				t.Errorf("got errors %v, want substring %q", errs, tc.wantError)
			}
		})
	}
}
