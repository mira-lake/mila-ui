package main

import (
	"fmt"
	"go/ast"
	"io/fs"
	"slices"
	"strconv"
	"strings"

	"github.com/mira-lake/mila-ui/internal/catalogref"
)

type searchArguments struct {
	Query string `json:"query"`
	Group string `json:"group,omitempty"`
	Limit int    `json:"limit,omitempty"`
}

func searchComponents(source fs.FS, args searchArguments) ([]form, error) {
	catalog, err := readCatalog(source)
	if err != nil {
		return nil, err
	}
	query := strings.ToLower(strings.TrimSpace(args.Query))
	group := strings.TrimSpace(args.Group)
	inGroup := func(f form) bool {
		return group == "" || strings.EqualFold(group, f.Group) || strings.EqualFold(group, f.groupLocal)
	}
	references := catalogReferences(catalog, args.Query)
	result := make([]form, 0, args.Limit)
	for _, f := range references {
		if len(result) == args.Limit {
			return result, nil
		}
		if inGroup(f) {
			result = append(result, f)
		}
	}
	terms := strings.Fields(query)
	aliasPhrase := strings.Join(terms, " ")
	type match struct {
		score int
		form  form
	}
	var matches []match
	for _, m := range catalog.modules {
		for _, f := range m.forms {
			if !inGroup(f) || slices.ContainsFunc(references, func(ref form) bool { return ref.Code == f.Code }) {
				continue
			}
			summary := strings.Join([]string{f.purpose, f.purposeLocal, catalog.packages.byPath[f.Package].summary, strings.Join(f.Controls, " "), strings.Join(f.usedPackages, " ")}, " ")
			cols := []string{
				f.Code, f.EnglishName, f.name, f.Module, f.moduleLocal, f.slug,
				f.Package, strings.TrimPrefix(f.Package, "ui/"), f.Group, f.groupLocal, f.Topic, summary,
			}
			for i, col := range cols {
				cols[i] = strings.ToLower(col)
			}
			score := relevance(query, aliasPhrase, terms, cols, catalog.aliases[f.Code])
			if score > 0 {
				matches = append(matches, match{score, f})
			}
		}
	}
	slices.SortStableFunc(matches, func(a, b match) int { return b.score - a.score })
	for _, hit := range matches[:min(len(matches), args.Limit-len(result))] {
		result = append(result, hit.form)
	}
	return result, nil
}

func catalogReferences(catalog componentCatalog, query string) []form {
	if !strings.ContainsAny(query, "-#") {
		return nil
	}
	byCode := make(map[string]form)
	byID := make(map[string]string)
	byPage := make(map[int]string)
	for _, module := range catalog.modules {
		for _, entry := range module.forms {
			byCode[strings.ToLower(entry.Code)] = entry
			byID[entry.id] = entry.Code
			if entry.hasPage {
				byPage[entry.page] = entry.Code
			}
		}
	}
	code := func(v string) string { return byCode[strings.ToLower(v)].Code }
	route := func(v string) string {
		if v == "" {
			return ""
		}
		if match := code(v); match != "" {
			return match
		}
		if match := byID[v]; match != "" {
			return match
		}
		page, err := strconv.Atoi(v)
		if err != nil {
			return ""
		}
		return byPage[page]
	}
	_, codes := catalogref.Read(query, code, route)
	out := make([]form, 0, len(codes))
	for _, c := range codes {
		out = append(out, byCode[strings.ToLower(c)])
	}
	return out
}

func relevance(query, aliasPhrase string, terms, fields, aliases []string) int {
	// Field order gives exact identity and visible names priority over summaries.
	for i, field := range fields {
		if field == query {
			return 100000 - i*1000
		}
	}
	if slices.Contains(aliases, aliasPhrase) {
		return 2000
	}
	phrase := 0
	for i, field := range fields {
		if strings.Contains(field, query) {
			phrase = 1000 - i*50
			break
		}
	}
	total := 0
	for _, term := range terms {
		score := 0
		for i, field := range fields {
			if strings.Contains(field, term) {
				score = 100 - i*8
				break
			}
		}
		if score == 0 && slices.ContainsFunc(aliases, func(alias string) bool { return strings.Contains(alias, term) }) {
			score = 1
		}
		if score == 0 {
			return 0
		}
		total += score
	}
	return phrase + total/len(terms)
}

// discoveryAliases reads the same table Gallery uses from the selected checkout.
// Earlier checkouts have no alias table.
func (g *gallerySource) discoveryAliases() (map[string][]string, error) {
	decl := g.globals["catalogDiscoveryAliases"]
	if decl == nil {
		return nil, nil
	}
	literal, ok := decl.(*ast.CompositeLit)
	if !ok {
		return nil, fmt.Errorf("catalogDiscoveryAliases: expected a map literal")
	}
	aliases := make(map[string][]string, len(literal.Elts))
	for _, item := range literal.Elts {
		entry, ok := item.(*ast.KeyValueExpr)
		if !ok {
			return nil, fmt.Errorf("catalogDiscoveryAliases: expected a form code and phrases")
		}
		code := asString(g.eval(entry.Key, nil, 0))
		phrases, ok := g.eval(entry.Value, nil, 0).([]any)
		if code == "" || !ok {
			return nil, fmt.Errorf("catalogDiscoveryAliases: cannot read form %q", code)
		}
		for _, value := range phrases {
			text := strings.ToLower(asString(value))
			if text == "" {
				return nil, fmt.Errorf("catalogDiscoveryAliases: empty phrase for %s", code)
			}
			aliases[code] = append(aliases[code], text)
		}
	}
	return aliases, nil
}
