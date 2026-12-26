package main

import (
	"fmt"
	"go/ast"
	"io/fs"
	"slices"
	"strings"
)

type form struct {
	Code        string   `json:"code"`
	EnglishName string   `json:"english_name"`
	Group       string   `json:"group"`
	Module      string   `json:"module"`
	Package     string   `json:"package"`
	Topic       string   `json:"topic"`
	Guide       string   `json:"guide"`
	DocPath     string   `json:"doc_path"`
	SourcePath  string   `json:"source_path"`
	Controls    []string `json:"controls,omitempty"`

	name, groupLocal, moduleLocal, slug string
	id                                  string
	page                                int
	hasPage                             bool
	sources                             []sourceLocation
	purpose, purposeLocal               string
	usedPackages                        []string
	partitionNames                      []string
	searchCols                          []string
	examples                            []usageExample
	assetStatus                         string
}

type catalogModule struct {
	group, name string
	forms       []form
}

type componentCatalog struct {
	modules     []catalogModule
	packages    publicPackages
	aliases     map[string][]string
	assetStatus string
	guides      guideCatalog
	byCode      map[string]form
	byID        map[string]string
	byPage      map[int]string
}

func readCatalog(source fs.FS) (componentCatalog, error) {
	inputs, err := readCatalogInputs(source)
	if err != nil {
		return componentCatalog{}, err
	}
	return inputs.build()
}

func (in catalogInputs) build() (componentCatalog, error) {
	packages, err := indexPublicPackages(in.packages)
	if err != nil {
		return componentCatalog{}, err
	}
	g, err := in.parseGallery(packages)
	if err != nil {
		return componentCatalog{}, err
	}
	asset := in.examples.decode()
	registrations, err := g.registrations()
	if err != nil {
		return componentCatalog{}, err
	}
	modules, err := g.navigation(registrations, packages, asset)
	if err != nil {
		return componentCatalog{}, err
	}
	aliases, err := g.discoveryAliases()
	if err != nil {
		return componentCatalog{}, err
	}
	catalog := componentCatalog{
		modules: modules, packages: packages, aliases: aliases, assetStatus: asset.status,
		guides: buildGuideCatalog(in.guides, modules),
		byCode: make(map[string]form, len(registrations)),
		byID:   make(map[string]string, len(registrations)),
		byPage: make(map[int]string, len(registrations)),
	}
	for _, module := range modules {
		for _, entry := range module.forms {
			catalog.byCode[strings.ToLower(entry.Code)] = entry
			if entry.id != "" {
				if prior, ok := catalog.byID[entry.id]; ok {
					return componentCatalog{}, fmt.Errorf("duplicate ID %q for %s and %s", entry.id, prior, entry.Code)
				}
				catalog.byID[entry.id] = entry.Code
			}
			if entry.hasPage {
				if prior, ok := catalog.byPage[entry.page]; ok {
					return componentCatalog{}, fmt.Errorf("duplicate Index %d for %s and %s", entry.page, prior, entry.Code)
				}
				catalog.byPage[entry.page] = entry.Code
			}
		}
	}
	return catalog, nil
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
				if row == nil {
					return nil, fmt.Errorf("%s: cannot resolve catalog entry %s", g.fset.Position(raw.Pos()), asString(g.eval(item.Args[0], nil, 0)))
				}
				row["Code"] = g.eval(item.Args[0], nil, 0)
				row["EnglishName"] = g.eval(item.Args[1], nil, 0)
			}
		}
		if row != nil {
			if id, exists := row["ID"]; exists && asString(id) == "" {
				return nil, fmt.Errorf("%s (%s): cannot resolve ID", g.fset.Position(raw.Pos()), asString(row["Code"]))
			}
			if index, exists := row["Index"]; exists {
				if _, ok := index.(int); !ok {
					return nil, fmt.Errorf("%s (%s): cannot resolve Index", g.fset.Position(raw.Pos()), asString(row["Code"]))
				}
			}
			key := "catalog_" + strings.ReplaceAll(asString(row["ID"]), "-", "_") + "_name"
			if localized := g.zh[key]; localized != "" {
				row["Name"] = localized
			} else if short := asString(row["ShortName"]); short != "" {
				row["Name"] = short
			}
		}
		for _, field := range []string{"Code", "EnglishName", "Name", "Topic", "Guide", "sourceFile"} {
			if asString(row[field]) == "" {
				return nil, fmt.Errorf("catalogEntries registration %d (%s): cannot resolve %s", len(rows)+1, asString(row["Code"]), field)
			}
		}
		if guide := asString(row["Guide"]); !guideSlugPattern.MatchString(guide) {
			return nil, fmt.Errorf("catalogEntries registration %d (%s): invalid Guide %q", len(rows)+1, asString(row["Code"]), guide)
		}
		code := asString(row["Code"])
		key := strings.ToLower(code)
		if _, exists := rows[key]; exists {
			return nil, fmt.Errorf("duplicate catalog code %s", code)
		}
		row["sources"] = g.formSources(raw, row)
		row["registration"] = raw
		rows[key] = row
	}
	return rows, nil
}

func (g *gallerySource) navigation(rows map[string]bindings, packages publicPackages, asset galleryExamples) ([]catalogModule, error) {
	names := map[string]string{}
	if literal, ok := g.globals["navigationEnglishNames"].(*ast.CompositeLit); ok {
		for _, elt := range literal.Elts {
			pair, ok := elt.(*ast.KeyValueExpr)
			if !ok {
				return nil, fmt.Errorf("navigationEnglishNames: expected a name and its English translation")
			}
			names[asString(g.eval(pair.Key, nil, 0))] = asString(g.eval(pair.Value, nil, 0))
		}
	}
	list, ok := g.eval(g.globals["catalogModules"], nil, 0).([]any)
	if !ok {
		return nil, fmt.Errorf("catalogModules: expected a module list")
	}
	groups, partitionNames, err := g.navigationGroups(names)
	if err != nil {
		return nil, err
	}
	var modules []catalogModule
	for _, item := range list {
		cols, ok := item.([]any)
		if !ok || len(cols) != 4 {
			return nil, fmt.Errorf("catalogModules: expected group, name, slug and codes")
		}
		group, name, slug := asString(cols[0]), asString(cols[1]), asString(cols[2])
		codes, ok := dataSlice(cols[3])
		if !ok || len(codes) == 0 || slug == "" || name == "" || !slices.Contains(groups, group) {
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
		for _, value := range codes {
			code := asString(value)
			key := strings.ToLower(code)
			row, ok := rows[key]
			if !ok || code != asString(row["Code"]) {
				return nil, fmt.Errorf("unregistered or repeated code %s in module %s", code, slug)
			}
			sources := row["sources"].([]sourceLocation)
			page, hasPage := row["Index"].(int)
			id := asString(row["ID"])
			purpose, purposeLocal := g.purposes(id, row)
			f := form{
				Code: code, EnglishName: asString(row["EnglishName"]), Group: englishGroup, Module: englishName,
				Topic: asString(row["Topic"]), Guide: asString(row["Guide"]), name: asString(row["Name"]), id: id,
				groupLocal: group, moduleLocal: name, slug: slug, page: page, hasPage: hasPage,
				purpose: purpose, purposeLocal: purposeLocal, sources: sources, partitionNames: partitionNames[group],
			}
			f.SourcePath = "internal/gallery/" + asString(row["sourceFile"])
			if _, ok := g.imports[f.SourcePath]; !ok {
				return nil, fmt.Errorf("%s refers to an unknown Gallery source file %q", code, f.SourcePath)
			}
			f.readUsage(g, row, packages, asset)
			f.searchCols = f.searchColumns(packages.byPath[f.Package].summary)
			m.forms = append(m.forms, f)
			delete(rows, key)
		}
		modules = append(modules, m)
	}
	if len(rows) != 0 {
		return nil, fmt.Errorf("unplaced catalog registrations: %s", strings.Join(sortedKeys(rows), ", "))
	}
	slices.SortStableFunc(modules, func(a, b catalogModule) int {
		return slices.Index(groups, a.forms[0].groupLocal) - slices.Index(groups, b.forms[0].groupLocal)
	})
	return modules, nil
}

func (g *gallerySource) navigationGroups(names map[string]string) ([]string, map[string][]string, error) {
	decl := g.globals["catalogPartitions"]
	if decl == nil {
		legacy, _ := g.eval(g.globals["browserGroups"], nil, 0).([]any)
		groups := make([]string, 0, len(legacy))
		for _, group := range legacy {
			groups = append(groups, asString(group))
		}
		return groups, nil, nil
	}
	list, ok := decl.(*ast.CompositeLit)
	if !ok {
		return nil, nil, fmt.Errorf("catalogPartitions: expected a partition list")
	}
	var groups []string
	partitionNames := map[string][]string{}
	for _, item := range list.Elts {
		partition, ok := item.(*ast.CompositeLit)
		if !ok {
			return nil, nil, fmt.Errorf("catalogPartitions: expected a partition literal")
		}
		fields := bindings{}
		for _, elt := range partition.Elts {
			if pair, ok := elt.(*ast.KeyValueExpr); ok {
				if key, ok := pair.Key.(*ast.Ident); ok {
					fields[key.Name] = g.eval(pair.Value, nil, 0)
				}
			}
		}
		name := asString(fields["name"])
		members, ok := fields["groups"].([]any)
		if !ok || name == "" || names[name] == "" {
			return nil, nil, fmt.Errorf("catalogPartitions: invalid partition %q", name)
		}
		labels := []string{names[name], name}
		if fields["id"] == "partition-ai" {
			labels = append(labels, "AI 组件", "AI组件")
		}
		for _, member := range members {
			group := asString(member)
			if group == "" || partitionNames[group] != nil {
				return nil, nil, fmt.Errorf("catalogPartitions: invalid or repeated group %q", group)
			}
			groups = append(groups, group)
			partitionNames[group] = labels
		}
	}
	return groups, partitionNames, nil
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for key := range m {
		keys = append(keys, key)
	}
	slices.Sort(keys)
	return keys
}
