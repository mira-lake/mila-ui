package main

import (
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
	err  error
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
	searchText string
	doc        componentGuide
	err        error
}

type guideCatalog struct {
	bySlug          map[string]guideRecord
	byPackage       map[string][]string
	formsByGuide    map[string][]string
	errorsByPackage map[string]error
	readErr         error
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
	}
	for _, file := range files {
		slug := strings.TrimSuffix(file.name, ".md")
		var meta catalogref.GuideMeta
		var body string
		canonical := catalogref.CanonicalPackagesFor(slug)
		err := file.err
		if catalog.readErr == nil {
			catalog.readErr = err
		}
		if err == nil {
			if canonical != nil {
				meta, body, err = catalogref.ParseRegisteredGuide(slug, file.data)
			} else {
				meta, body, err = catalogref.ParseGuide(slug, file.data)
			}
		}
		if err != nil {
			catalog.bySlug[slug] = guideRecord{err: err}
			// A form can link to a guide owned by another package.
			affected := canonical
			if affected == nil {
				affected = sortedKeys(formPackagesByGuide[slug])
			}
			for _, pkg := range affected {
				if catalog.errorsByPackage[pkg] == nil {
					catalog.errorsByPackage[pkg] = err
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
		catalog.bySlug[slug] = guideRecord{doc: doc, searchText: guideSearchText(body)}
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

func guideSlugFromPath(target string) (string, bool) {
	if !strings.HasSuffix(target, ".md") || !fs.ValidPath(target) {
		return "", false
	}
	var name string
	if rest, ok := strings.CutPrefix(target, skillComponentGuidesRel+"/"); ok {
		name = rest
	} else if !strings.Contains(target, "/") {
		name = target
	} else {
		return "", false
	}
	if strings.Contains(name, "/") {
		return "", false
	}
	slug := strings.TrimSuffix(name, ".md")
	if !guideSlugPattern.MatchString(slug) {
		return "", false
	}
	return slug, true
}

func (c componentCatalog) guide(target string) (componentGuideResult, error) {
	target = strings.TrimSpace(target)
	if target == "" {
		return componentGuideResult{}, fmt.Errorf("target must be non-empty")
	}

	// Guide path form (references/components/<slug>.md or <slug>.md).
	if slug, ok := guideSlugFromPath(target); ok {
		if _, exists := c.guides.bySlug[slug]; exists {
			return c.singleGuide(target, slug)
		}
		if _, hasForms := c.guides.formsByGuide[slug]; hasForms {
			return c.singleGuide(target, slug)
		}
	}

	// Explicit public package path (ui/..., x/..., or modulePath/{ui,x}/...)
	// always resolves all matching guides for that package in sorted slug order.
	if explicit := stripModulePrefix(target); hasPublicPackagePrefix(explicit) {
		pkg := strings.TrimSuffix(explicit, "/doc.go")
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

	// Bare shorthand public Go package (for example "chart" or "icons/brands").
	pkg := normalizePackage(strings.TrimSuffix(target, "/doc.go"), c.packages.exists)
	if isPublicPackagePath(pkg) {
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
	if !isPublicPackagePath(pkg) {
		return componentGuideResult{}, fmt.Errorf("invalid public package %q", target)
	}
	if _, ok := c.packages.byPath[pkg]; !ok && len(c.guides.byPackage[pkg]) == 0 {
		return componentGuideResult{}, fmt.Errorf("no matching public package %q", pkg)
	}
	if err := c.guides.errorsByPackage[pkg]; err != nil {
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
