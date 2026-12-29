package main

import (
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"slices"

	"github.com/mira-lake/mila-ui/internal/catalogref"
)

type webCatalogExport struct {
	Groups   []string            `json:"groups"`
	Modules  []webCatalogModule  `json:"modules"`
	Packages []webCatalogPackage `json:"packages"`
}

type webCatalogModule struct {
	Partition string           `json:"partition"`
	Group     string           `json:"group"`
	Name      string           `json:"name"`
	Slug      string           `json:"slug"`
	Forms     []webCatalogForm `json:"forms"`
}

type webCatalogForm struct {
	Code     string   `json:"code"`
	Name     string   `json:"name"`
	Packages []string `json:"packages"`
}

type webCatalogPackage struct {
	Path    string `json:"path"`
	Summary string `json:"summary"`
}

func writeWebCatalog(out io.Writer, source fs.FS) error {
	catalog, err := readCatalog(source)
	if err != nil {
		return err
	}
	payload, err := buildWebCatalogExport(catalog)
	if err != nil {
		return err
	}
	encoder := json.NewEncoder(out)
	encoder.SetEscapeHTML(false)
	return encoder.Encode(payload)
}

func buildWebCatalogExport(catalog componentCatalog) (webCatalogExport, error) {
	groups := make([]string, 0, len(catalog.modules))
	seenGroups := make(map[string]bool, len(catalog.modules))
	modules := make([]webCatalogModule, 0, len(catalog.modules))
	for _, module := range catalog.modules {
		if len(module.forms) == 0 {
			continue
		}
		if !seenGroups[module.group] {
			seenGroups[module.group] = true
			groups = append(groups, module.group)
		}
		partition := ""
		if len(module.forms[0].partitionNames) > 0 {
			partition = module.forms[0].partitionNames[0]
		}
		forms := make([]webCatalogForm, 0, len(module.forms))
		for _, f := range module.forms {
			pkgs := webCatalogFormPackages(f, catalog.guides)
			if len(pkgs) == 0 {
				return webCatalogExport{}, fmt.Errorf("form %s has no resolved public package", f.Code)
			}
			forms = append(forms, webCatalogForm{
				Code:     f.Code,
				Name:     f.EnglishName,
				Packages: pkgs,
			})
		}
		modules = append(modules, webCatalogModule{
			Partition: partition,
			Group:     module.group,
			Name:      module.name,
			Slug:      module.forms[0].slug,
			Forms:     forms,
		})
	}
	pkgPaths := sortedKeys(catalog.packages.byPath)
	packages := make([]webCatalogPackage, 0, len(pkgPaths))
	for _, pkg := range pkgPaths {
		packages = append(packages, webCatalogPackage{
			Path:    pkg,
			Summary: indexSummary(pkg, catalog.packages.byPath[pkg].summary),
		})
	}
	return webCatalogExport{
		Groups:   groups,
		Modules:  modules,
		Packages: packages,
	}, nil
}

func webCatalogFormPackages(f form, guides guideCatalog) []string {
	if f.Package != "" {
		return []string{f.Package}
	}
	if canonical := catalogref.CanonicalPackagesFor(f.Guide); len(canonical) > 0 {
		matched := make([]string, 0, len(canonical))
		for _, pkg := range canonical {
			if slices.Contains(f.usedPackages, pkg) {
				matched = append(matched, pkg)
			}
		}
		if len(matched) > 0 {
			return matched
		}
		return slices.Clone(canonical)
	}
	if doc, ok := guides.valid(f.Guide); ok && len(doc.Packages) > 0 {
		return slices.Clone(doc.Packages)
	}
	return slices.Clone(f.usedPackages)
}
