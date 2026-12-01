package main

import (
	"errors"
	"fmt"
	"io/fs"
	"slices"
	"strings"

	"github.com/mira-lake/mila-ui/internal/catalogref"
)

const (
	componentGuidesDir      = ".agents/skills/mila-ui/references/components"
	skillComponentGuidesRel = "references/components"
)

var guideSlugPattern = catalogref.GuideSlugPattern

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
	bySlug          map[string]guideRecord
	byPackage       map[string][]string
	formsByGuide    map[string][]string
	errorsByPackage map[string]error
	unscopedErrors  map[string]error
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
	formPackagesByGuide := map[string]map[string]bool{}
	for _, module := range modules {
		for _, f := range module.forms {
			formsByGuide[f.Guide] = append(formsByGuide[f.Guide], f.Code)
			if f.Package != "" {
				if formPackagesByGuide[f.Guide] == nil {
					formPackagesByGuide[f.Guide] = map[string]bool{}
				}
				formPackagesByGuide[f.Guide][f.Package] = true
			}
		}
	}
	for slug := range formsByGuide {
		slices.Sort(formsByGuide[slug])
	}

	catalog := guideCatalog{
		bySlug:          make(map[string]guideRecord, len(files)),
		byPackage:       map[string][]string{},
		formsByGuide:    formsByGuide,
		errorsByPackage: map[string]error{},
		unscopedErrors:  map[string]error{},
	}
	for _, file := range files {
		slug := strings.TrimSuffix(file.name, ".md")
		var (
			meta catalogref.GuideMeta
			body string
			err  error
		)
		if catalogref.CanonicalPackagesFor(slug) != nil {
			meta, body, err = catalogref.ParseRegisteredGuide(slug, file.data)
		} else {
			meta, body, err = catalogref.ParseGuide(slug, file.data)
		}
		if err != nil {
			catalog.bySlug[slug] = guideRecord{err: err}
			// Scope parse errors to packages associated with this slug so
			// unrelated package lookups keep working.
			affected := map[string]bool{}
			for _, pkg := range catalogref.CanonicalPackagesFor(slug) {
				affected[pkg] = true
			}
			for pkg := range formPackagesByGuide[slug] {
				affected[pkg] = true
			}
			if len(affected) == 0 {
				catalog.unscopedErrors[slug] = err
			} else {
				for _, pkg := range sortedKeys(affected) {
					if catalog.errorsByPackage[pkg] == nil {
						catalog.errorsByPackage[pkg] = err
					}
				}
			}
			continue
		}
		forms := slices.Clone(formsByGuide[slug])
		if forms == nil {
			forms = []string{}
		}
		doc := componentGuide{
			Slug:     slug,
			Path:     skillComponentGuidesRel + "/" + file.name,
			Packages: meta.Packages,
			Forms:    forms,
			Markdown: body,
		}
		catalog.bySlug[slug] = guideRecord{doc: doc}
		for _, pkg := range meta.Packages {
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

func (g guideCatalog) packageError(pkg string) error {
	if err := g.errorsByPackage[pkg]; err != nil {
		return err
	}
	for _, slug := range sortedKeys(g.unscopedErrors) {
		return g.unscopedErrors[slug]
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
	if err := c.guides.packageError(pkg); err != nil {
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
