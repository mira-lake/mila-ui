package main

import (
	"fmt"
	"go/ast"
	"go/doc"
	"io/fs"
	"path"
	"regexp"
	"slices"
	"strings"
)

type form struct {
	Code        string `json:"code"`
	EnglishName string `json:"english_name"`
	Group       string `json:"group"`
	Module      string `json:"module"`
	Package     string `json:"package"`
	DocPath     string `json:"doc_path"`

	name, groupLocal, moduleLocal, slug string
	id                                  string
	page                                int
	hasPage                             bool
	sources                             []sourceLocation
}

type catalogModule struct {
	group, name string
	forms       []form
}

type componentCatalog struct {
	modules  []catalogModule
	packages map[string]string
	guides   map[string]componentGuide
	aliases  map[string][]string
}

type componentGuide struct {
	pkg, summary string
}

func readCatalog(source fs.FS) (componentCatalog, error) {
	packages, err := readPackageSummaries(source)
	if err != nil {
		return componentCatalog{}, err
	}
	guides, err := readGuides(source, packages)
	if err != nil {
		return componentCatalog{}, err
	}
	g, err := readGallerySource(source)
	if err != nil {
		return componentCatalog{}, err
	}
	registrations, err := g.registrations()
	if err != nil {
		return componentCatalog{}, err
	}
	modules, err := g.navigation(registrations, guides)
	if err != nil {
		return componentCatalog{}, err
	}
	aliases, err := g.discoveryAliases()
	if err != nil {
		return componentCatalog{}, err
	}
	return componentCatalog{modules: modules, packages: packages, guides: guides, aliases: aliases}, nil
}

func (g *gallerySource) registrations() (map[string]bindings, error) {
	call, ok := g.globals["catalogEntries"].(*ast.CallExpr)
	if !ok || len(call.Args) != 1 {
		return nil, fmt.Errorf("catalogEntries: expected organizeCatalog with one argument")
	}
	list, ok := call.Args[0].(*ast.CompositeLit)
	if !ok {
		return nil, fmt.Errorf("catalogEntries: expected a registration list")
	}
	rows := make(map[string]bindings, len(list.Elts))
	for _, raw := range list.Elts {
		var row bindings
		switch item := raw.(type) {
		case *ast.CompositeLit:
			row = g.entry(item, nil, 0)
		case *ast.CallExpr:
			id, ok := item.Fun.(*ast.Ident)
			if ok && id.Name == "catalogIdentity" && len(item.Args) == 3 {
				row, _ = g.eval(item.Args[2], nil, 0).(bindings)
				if row != nil {
					row["Code"] = g.eval(item.Args[0], nil, 0)
					row["EnglishName"] = g.eval(item.Args[1], nil, 0)
				}
			}
		}
		if row != nil {
			key := "catalog_" + strings.ReplaceAll(asString(row["ID"]), "-", "_") + "_name"
			if localized := g.zh[key]; localized != "" {
				row["Name"] = localized
			} else if short := asString(row["ShortName"]); short != "" {
				row["Name"] = short
			}
		}
		for _, field := range []string{"Code", "EnglishName", "Name", "Doc"} {
			if asString(row[field]) == "" {
				return nil, fmt.Errorf("catalogEntries registration %d (%s): cannot resolve %s", len(rows)+1, asString(row["Code"]), field)
			}
		}
		code := asString(row["Code"])
		key := strings.ToLower(code)
		if _, exists := rows[key]; exists {
			return nil, fmt.Errorf("duplicate catalog code %s", code)
		}
		row["sources"] = g.formSources(raw, row)
		rows[key] = row
	}
	return rows, nil
}

func (g *gallerySource) navigation(rows map[string]bindings, guides map[string]componentGuide) ([]catalogModule, error) {
	names := map[string]string{}
	if literal, ok := g.globals["navigationEnglishNames"].(*ast.CompositeLit); ok {
		for _, elt := range literal.Elts {
			pair := elt.(*ast.KeyValueExpr)
			names[asString(g.eval(pair.Key, nil, 0))] = asString(g.eval(pair.Value, nil, 0))
		}
	}
	list, ok := g.eval(g.globals["catalogModules"], nil, 0).([]any)
	if !ok {
		return nil, fmt.Errorf("catalogModules: expected a module list")
	}
	groups, _ := g.eval(g.globals["browserGroups"], nil, 0).([]any)
	var modules []catalogModule
	for _, item := range list {
		cols, ok := item.([]any)
		if !ok || len(cols) != 4 {
			return nil, fmt.Errorf("catalogModules: expected group, name, slug and codes")
		}
		group, name, slug := asString(cols[0]), asString(cols[1]), asString(cols[2])
		codes, ok := cols[3].([]string)
		if !ok || len(codes) == 0 || slug == "" || name == "" || !slices.Contains(groups, cols[0]) {
			return nil, fmt.Errorf("invalid catalog module %q", slug)
		}
		englishGroup, englishName := names[group], names[name]
		if englishGroup == "" {
			return nil, fmt.Errorf("no English navigation name for group %q", group)
		}
		if englishName == "" {
			// A module may use its source name in both locales.
			englishName = name
		}
		m := catalogModule{group: englishGroup, name: englishName}
		for _, code := range codes {
			key := strings.ToLower(code)
			row, ok := rows[key]
			if !ok || code != asString(row["Code"]) {
				return nil, fmt.Errorf("unregistered or repeated code %s in module %s", code, slug)
			}
			docPath := asString(row["Doc"])
			guide, ok := guides[docPath]
			if !ok {
				return nil, fmt.Errorf("%s points to missing guide %q", code, docPath)
			}
			sources, _ := row["sources"].([]sourceLocation)
			page, hasPage := row["Index"].(int)
			m.forms = append(m.forms, form{
				Code: code, EnglishName: asString(row["EnglishName"]), Group: englishGroup, Module: englishName,
				Package: guide.pkg, DocPath: docPath, name: asString(row["Name"]),
				groupLocal: group, moduleLocal: name, slug: slug, id: asString(row["ID"]), page: page, hasPage: hasPage,
				sources: sources,
			})
			delete(rows, key)
		}
		modules = append(modules, m)
	}
	if len(rows) != 0 {
		return nil, fmt.Errorf("unplaced catalog registrations: %s", strings.Join(sortedKeys(rows), ", "))
	}
	slices.SortStableFunc(modules, func(a, b catalogModule) int {
		return slices.Index(groups, any(a.forms[0].groupLocal)) - slices.Index(groups, any(b.forms[0].groupLocal))
	})
	return modules, nil
}

func readPackageSummaries(source fs.FS) (map[string]string, error) {
	patterns := []string{"ui/*/doc.go", "ui/icons/*/doc.go"}
	packages := map[string]string{}
	for _, pattern := range patterns {
		files, err := fs.Glob(source, pattern)
		if err != nil {
			return nil, err
		}
		for _, file := range files {
			summary, err := packageSynopsis(source, file)
			if err != nil {
				return nil, err
			}
			packages[path.Dir(file)] = summary
		}
	}
	return packages, nil
}

var packageReference = regexp.MustCompile(`(?:github\.com/mira-lake/mila-ui/)(ui/[a-z]+(?:/[a-z]+)?)\b`)

// These guides compose several packages or use a name with no matching import.
// The primary package is the one that owns the API described by the guide.
var guideOwners = map[string]string{
	"context-window":       "ui/meter",
	"expandable-card":      "ui/card",
	"foundation":           "ui/theme",
	"keybindings-settings": "ui/shortcut",
	"markdown-reader":      "ui/markdown",
	"project-navigation":   "ui/sidebar",
	"reorderable-list":     "ui/reorderlist",
	"selection-toolbar":    "ui/selectionbar",
	"thread-info":          "",
	"tool-call":            "ui/card",
	"working-state":        "ui/status",
}

func readGuides(source fs.FS, packages map[string]string) (map[string]componentGuide, error) {
	files, err := fs.Glob(source, "docs/components/*.md")
	if err != nil {
		return nil, err
	}
	result := make(map[string]componentGuide, len(files))
	for _, file := range files {
		data, err := fs.ReadFile(source, file)
		if err != nil {
			return nil, err
		}
		stem := strings.TrimSuffix(path.Base(file), ".md")
		pkg, explicit := guideOwners[stem]
		if !explicit {
			pkg = "ui/" + strings.ReplaceAll(stem, "-", "")
			if _, ok := packages[pkg]; !ok {
				pkg = ""
				if match := packageReference.FindSubmatch(data); match != nil {
					pkg = string(match[1])
				}
			}
		}
		if _, ok := packages[pkg]; pkg != "" && !ok {
			return nil, fmt.Errorf("%s refers to missing package %s", file, pkg)
		}
		result[file] = componentGuide{pkg: pkg, summary: doc.Synopsis(strings.Join(strings.Fields(guideOverview(string(data))), " "))}
	}
	return result, nil
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for key := range m {
		keys = append(keys, key)
	}
	slices.Sort(keys)
	return keys
}
