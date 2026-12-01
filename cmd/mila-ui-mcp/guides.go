package main

import (
	"errors"
	"fmt"
	"io/fs"
	"path"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"
)

const (
	componentGuidesDir      = ".agents/skills/mila-ui/references/components"
	skillComponentGuidesRel = "references/components"
)

var guideSlugPattern = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)

type guideSourceFile struct {
	name string
	data []byte
}

type componentGuide struct {
	Slug     string   `json:"slug"`
	Path     string   `json:"path"`
	Packages []string `json:"packages"`
	Forms    []string `json:"forms"`
	Markdown string   `json:"markdown"`
}

type componentGuideResult struct {
	Target string           `json:"target"`
	Guides []componentGuide `json:"guides"`
}

type guideRecord struct {
	doc componentGuide
	err error
}

type guideCatalog struct {
	bySlug       map[string]guideRecord
	byPackage    map[string][]string
	formsByGuide map[string][]string
	parseErrors  map[string]error
}

func readGuideFiles(source fs.FS) ([]guideSourceFile, error) {
	entries, err := fs.ReadDir(source, componentGuidesDir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var files []guideSourceFile
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".md") {
			continue
		}
		data, err := fs.ReadFile(source, componentGuidesDir+"/"+entry.Name())
		if err != nil {
			return nil, err
		}
		files = append(files, guideSourceFile{name: entry.Name(), data: data})
	}
	slices.SortFunc(files, func(a, b guideSourceFile) int {
		return strings.Compare(a.name, b.name)
	})
	return files, nil
}

func buildGuideCatalog(files []guideSourceFile, modules []catalogModule) guideCatalog {
	formsByGuide := map[string][]string{}
	for _, module := range modules {
		for _, f := range module.forms {
			formsByGuide[f.Guide] = append(formsByGuide[f.Guide], f.Code)
		}
	}
	for slug := range formsByGuide {
		slices.Sort(formsByGuide[slug])
	}

	catalog := guideCatalog{
		bySlug:       make(map[string]guideRecord, len(files)),
		byPackage:    map[string][]string{},
		formsByGuide: formsByGuide,
		parseErrors:  map[string]error{},
	}
	for _, file := range files {
		slug := strings.TrimSuffix(file.name, ".md")
		pkgs, body, err := parseGuideDocument(slug, file.data)
		if err != nil {
			catalog.bySlug[slug] = guideRecord{err: err}
			catalog.parseErrors[slug] = err
			continue
		}
		forms := slices.Clone(formsByGuide[slug])
		if forms == nil {
			forms = []string{}
		}
		doc := componentGuide{
			Slug:     slug,
			Path:     skillComponentGuidesRel + "/" + file.name,
			Packages: pkgs,
			Forms:    forms,
			Markdown: body,
		}
		catalog.bySlug[slug] = guideRecord{doc: doc}
		for _, pkg := range pkgs {
			if !slices.Contains(catalog.byPackage[pkg], slug) {
				catalog.byPackage[pkg] = append(catalog.byPackage[pkg], slug)
			}
		}
	}
	for pkg := range catalog.byPackage {
		slices.Sort(catalog.byPackage[pkg])
	}
	return catalog
}

func (g guideCatalog) exists(slug string) bool {
	rec, ok := g.bySlug[slug]
	return ok && rec.err == nil
}

func (g guideCatalog) valid(slug string) (componentGuide, bool) {
	rec, ok := g.bySlug[slug]
	if !ok || rec.err != nil {
		return componentGuide{}, false
	}
	return rec.doc, true
}

func (g guideCatalog) firstParseError() error {
	for _, slug := range sortedKeys(g.parseErrors) {
		return g.parseErrors[slug]
	}
	return nil
}

func (g guideCatalog) pathsForPackage(pkg string) []string {
	slugs := g.byPackage[pkg]
	if len(slugs) == 0 {
		return nil
	}
	paths := make([]string, 0, len(slugs))
	for _, slug := range slugs {
		if doc, ok := g.valid(slug); ok {
			paths = append(paths, doc.Path)
		}
	}
	return paths
}

func (c componentCatalog) guide(target string) (componentGuideResult, error) {
	target = strings.TrimSpace(target)
	if target == "" {
		return componentGuideResult{}, fmt.Errorf("target must be non-empty")
	}

	// Explicit public package path (ui/... or modulePath/ui/...) always resolves
	// all matching guides for that package in sorted slug order.
	if strings.HasPrefix(target, "ui/") || strings.HasPrefix(target, modulePath+"/ui/") {
		pkg := normalizePackage(strings.TrimSuffix(target, "/doc.go"))
		return c.guidesForPackage(target, pkg)
	}

	// Exact Gallery form code (case-insensitive).
	if f, ok := c.byCode[strings.ToLower(target)]; ok {
		return c.singleGuide(target, f.Guide)
	}

	// Exact guide slug (authored, invalid, or referenced by a registered form).
	if guideSlugPattern.MatchString(target) {
		if _, exists := c.guides.bySlug[target]; exists {
			return c.singleGuide(target, target)
		}
		if _, hasForms := c.guides.formsByGuide[target]; hasForms {
			return c.singleGuide(target, target)
		}
	}

	// Stable Gallery form ID.
	if code, ok := c.byID[target]; ok {
		f := c.byCode[strings.ToLower(code)]
		return c.singleGuide(target, f.Guide)
	}

	// Bare shorthand public Go package (for example "chart" or "icons/brands").
	pkg := normalizePackage(strings.TrimSuffix(target, "/doc.go"))
	if fs.ValidPath(pkg) && pkg != "ui" && strings.HasPrefix(pkg, "ui/") {
		if _, ok := c.packages.byPath[pkg]; ok {
			return c.guidesForPackage(target, pkg)
		}
	}

	return componentGuideResult{}, fmt.Errorf("no matching component guide for %q", target)
}

func (c componentCatalog) singleGuide(target, slug string) (componentGuideResult, error) {
	rec, ok := c.guides.bySlug[slug]
	if !ok {
		return componentGuideResult{}, fmt.Errorf("component guide %q is not authored", slug)
	}
	if rec.err != nil {
		return componentGuideResult{}, rec.err
	}
	return componentGuideResult{
		Target: target,
		Guides: []componentGuide{rec.doc},
	}, nil
}

func (c componentCatalog) guidesForPackage(target, pkg string) (componentGuideResult, error) {
	if !fs.ValidPath(pkg) || pkg == "ui" || !strings.HasPrefix(pkg, "ui/") {
		return componentGuideResult{}, fmt.Errorf("invalid public package %q", target)
	}
	if _, ok := c.packages.byPath[pkg]; !ok && len(c.guides.byPackage[pkg]) == 0 {
		return componentGuideResult{}, fmt.Errorf("no matching public package %q", pkg)
	}
	if err := c.guides.firstParseError(); err != nil {
		return componentGuideResult{}, err
	}
	slugs := c.guides.byPackage[pkg]
	if len(slugs) == 0 {
		return componentGuideResult{}, fmt.Errorf("no authored component guide for package %q", pkg)
	}
	docs := make([]componentGuide, 0, len(slugs))
	for _, slug := range slugs {
		rec := c.guides.bySlug[slug]
		if rec.err != nil {
			return componentGuideResult{}, rec.err
		}
		docs = append(docs, rec.doc)
	}
	return componentGuideResult{
		Target: target,
		Guides: docs,
	}, nil
}

func parseGuideDocument(slug string, data []byte) ([]string, string, error) {
	if !guideSlugPattern.MatchString(slug) {
		return nil, "", fmt.Errorf("invalid guide slug %q", slug)
	}
	if !utf8.Valid(data) {
		return nil, "", fmt.Errorf("guide %q is not valid UTF-8", slug)
	}
	raw := string(data)
	if strings.ContainsRune(raw, '\r') {
		return nil, "", fmt.Errorf("guide %q must use LF line endings", slug)
	}
	if !strings.HasPrefix(raw, "---\n") {
		return nil, "", fmt.Errorf("guide %q is missing YAML frontmatter", slug)
	}
	rest := raw[len("---\n"):]
	end := strings.Index(rest, "\n---\n")
	if end < 0 {
		return nil, "", fmt.Errorf("guide %q has unterminated YAML frontmatter", slug)
	}
	header := rest[:end]
	body := strings.TrimSpace(rest[end+len("\n---\n"):])
	if body == "" {
		return nil, "", fmt.Errorf("guide %q has an empty body", slug)
	}

	var packages []string
	var sawPackages, sawExtended bool
	lines := strings.Split(header, "\n")
	for i := 0; i < len(lines); i++ {
		line := strings.TrimSpace(lines[i])
		if line == "" {
			continue
		}
		key, val, ok := strings.Cut(line, ":")
		if !ok {
			return nil, "", fmt.Errorf("guide %q has invalid frontmatter line %q", slug, line)
		}
		key = strings.TrimSpace(key)
		val = strings.TrimSpace(val)
		switch key {
		case "packages":
			if sawPackages {
				return nil, "", fmt.Errorf("guide %q declares duplicate packages frontmatter", slug)
			}
			sawPackages = true
			if val == "" {
				for i+1 < len(lines) {
					next := strings.TrimSpace(lines[i+1])
					if !strings.HasPrefix(next, "- ") {
						break
					}
					i++
					item, err := parseFrontmatterScalar(strings.TrimSpace(next[2:]))
					if err != nil {
						return nil, "", fmt.Errorf("guide %q frontmatter packages: %w", slug, err)
					}
					packages = append(packages, item)
				}
			} else {
				var err error
				packages, err = parseFrontmatterFlowList(val)
				if err != nil {
					return nil, "", fmt.Errorf("guide %q frontmatter packages: %w", slug, err)
				}
			}
		case "extended":
			if sawExtended {
				return nil, "", fmt.Errorf("guide %q declares duplicate extended frontmatter", slug)
			}
			sawExtended = true
			if val != "true" && val != "false" {
				return nil, "", fmt.Errorf("guide %q frontmatter extended must be true or false", slug)
			}
		default:
			return nil, "", fmt.Errorf("guide %q has unknown frontmatter key %q", slug, key)
		}
	}
	if !sawPackages || len(packages) == 0 {
		return nil, "", fmt.Errorf("guide %q frontmatter must list at least one public package", slug)
	}
	seen := make(map[string]bool, len(packages))
	for _, pkg := range packages {
		clean := path.Clean(pkg)
		if clean != pkg || !fs.ValidPath(pkg) || pkg == "ui" || !strings.HasPrefix(pkg, "ui/") {
			return nil, "", fmt.Errorf("guide %q has invalid package %q", slug, pkg)
		}
		if seen[pkg] {
			return nil, "", fmt.Errorf("guide %q repeats package %q", slug, pkg)
		}
		seen[pkg] = true
	}
	return packages, body, nil
}

func parseFrontmatterFlowList(raw string) ([]string, error) {
	if !strings.HasPrefix(raw, "[") || !strings.HasSuffix(raw, "]") {
		return nil, fmt.Errorf("expected a list like [\"ui/button\"]")
	}
	inner := strings.TrimSpace(raw[1 : len(raw)-1])
	if inner == "" {
		return nil, fmt.Errorf("package list cannot be empty")
	}
	parts := strings.Split(inner, ",")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		item, err := parseFrontmatterScalar(strings.TrimSpace(part))
		if err != nil {
			return nil, err
		}
		out = append(out, item)
	}
	return out, nil
}

func parseFrontmatterScalar(raw string) (string, error) {
	if raw == "" {
		return "", fmt.Errorf("empty list entry")
	}
	if len(raw) >= 2 && ((raw[0] == '"' && raw[len(raw)-1] == '"') || (raw[0] == '\'' && raw[len(raw)-1] == '\'')) {
		raw = raw[1 : len(raw)-1]
	}
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", fmt.Errorf("empty list entry")
	}
	return raw, nil
}
