package main

import (
	"fmt"
	"go/ast"
	"slices"
	"strings"

	"github.com/mira-lake/mila-ui/internal/catalogref"
)

type searchArguments struct {
	Query string `json:"query"`
	Group string `json:"group,omitempty"`
	Limit int    `json:"limit,omitempty"`
}

func (catalog componentCatalog) search(args searchArguments) []form {
	group := strings.TrimSpace(args.Group)
	inGroup := func(f *form) bool {
		return group == "" || strings.EqualFold(group, f.Group) || strings.EqualFold(group, f.groupLocal) ||
			slices.ContainsFunc(f.partitionNames, func(name string) bool { return strings.EqualFold(group, name) })
	}
	if args.Limit <= 0 {
		return nil
	}
	references := catalogReferences(catalog, args.Query)
	result := make([]form, 0, args.Limit)
	for _, f := range references {
		if inGroup(&f) {
			result = append(result, f)
			if len(result) == args.Limit {
				return result
			}
		}
	}
	query := catalogref.SearchText(strings.TrimSpace(args.Query))
	terms := strings.Fields(query)
	if len(terms) == 0 {
		return result
	}
	aliasPhrase := strings.Join(terms, " ")
	// Score each distinct term once, retaining repetitions in the average and phrase.
	var counts map[string]int
	if len(terms) > 1 {
		counts = map[string]int{}
		unique := terms[:0]
		for _, term := range terms {
			if counts[term] == 0 {
				unique = append(unique, term)
			}
			counts[term]++
		}
		terms = unique
	}
	var qualifiers []string
	if len(terms) > 1 {
		for _, term := range terms {
			if catalog.packages.exists(term) {
				qualifiers = append(qualifiers, term)
			}
		}
	}
	packageQuery := catalog.packages.exists(query)
	type match struct {
		score int
		form  *form
	}
	var matches []match
	for _, m := range catalog.modules {
		for i := range m.forms {
			f := &m.forms[i]
			if !inGroup(f) || slices.ContainsFunc(references, func(ref form) bool { return ref.Code == f.Code }) {
				continue
			}
			columns := searchFields{
				fields: f.searchCols, aliases: catalog.aliases[f.Code],
				symbols: catalog.packages.byPath[f.Package].symbols, examples: f.examples,
				qualifiers: qualifiers, primary: f.Package, usedPackages: f.usedPackages,
			}
			if len(qualifiers) > 0 && !slices.Contains(qualifiers, f.Package) {
				columns.symbols = nil
			}
			if len(references) == 0 {
				columns.guide = catalog.guides.bySlug[f.Guide].searchText
			}
			score := columns.relevance(query, aliasPhrase, terms, counts)
			// Rank type references and source-only calls between copyable calls and guide mentions.
			if packageQuery && score > 0 && f.Package != query && slices.Contains(f.usedPackages, query) &&
				!slices.ContainsFunc(f.examples, func(ex usageExample) bool { return ex.callsPackage(query) }) {
				score = 10
			}
			if score > 0 {
				matches = append(matches, match{score, f})
			}
		}
	}
	slices.SortStableFunc(matches, func(a, b match) int { return b.score - a.score })
	for _, hit := range matches[:min(len(matches), args.Limit-len(result))] {
		result = append(result, *hit.form)
	}
	return result
}

func (f form) searchColumns(packageSummary string) []string {
	summary := strings.Join([]string{f.purpose, f.purposeLocal, packageSummary, strings.Join(f.Controls, " "), strings.Join(f.usedPackages, " ")}, " ")
	cols := []string{
		f.Code, f.EnglishName, f.name, f.Module, f.moduleLocal, f.slug,
		f.Package, trimPublicPackageRoot(f.Package), f.Group, f.groupLocal, f.Topic, f.Guide, summary,
	}
	cols = append(cols, f.partitionNames...)
	for i, col := range cols {
		cols[i] = strings.ToLower(col)
	}
	return cols
}

func catalogReferences(catalog componentCatalog, query string) []form {
	if !strings.ContainsAny(query, "-#") {
		return nil
	}
	code := func(v string) string { return catalog.byCode[strings.ToLower(v)].Code }
	_, codes := catalogref.Read(query, code)
	out := make([]form, 0, len(codes))
	for _, c := range codes {
		out = append(out, catalog.byCode[strings.ToLower(c)])
	}
	return out
}

type searchFields struct {
	fields, aliases []string
	guide           string
	symbols         map[string]string
	examples        []usageExample
	qualifiers      []string
	primary         string
	usedPackages    []string
}

func (c searchFields) termScore(term string) int {
	if len(c.qualifiers) == 0 {
		return c.fieldScore(term)
	}
	if slices.Contains(c.qualifiers, term) && slices.Contains(c.usedPackages, term) {
		// A form dedicated to another package is a secondary example.
		if c.primary == term || c.primary == "" {
			return 64
		}
		return 52
	}
	// Symbol use complements the form's name, which distinguishes focused examples.
	return c.fieldScore(term) + c.exampleScore(term)
}

func (c searchFields) fieldScore(term string) int {
	for i, field := range c.fields {
		if strings.Contains(field, term) {
			return max(1, 100-i*8)
		}
	}
	if slices.ContainsFunc(c.aliases, func(alias string) bool { return strings.Contains(alias, term) }) {
		return 1
	}
	return 0
}

func (c searchFields) exampleScore(term string) int {
	// Prefer forms that actually use a public symbol over its package siblings.
	used := 0
	for _, ex := range c.examples {
		for pkg, symbols := range ex.symbols {
			if len(c.qualifiers) > 0 && !slices.Contains(c.qualifiers, pkg) || !slices.Contains(symbols, term) {
				continue
			}
			if pkg == c.primary {
				return 16
			}
			used = 12
		}
	}
	return used
}

func (c searchFields) capabilityScore(term string) int {
	if len(c.qualifiers) == 0 {
		if used := c.exampleScore(term); used != 0 {
			return used
		}
	}
	if c.symbols[term] != "" {
		return 4
	}
	if strings.Contains(c.guide, term) {
		return 1
	}
	return 0
}

func (c searchFields) relevance(query, aliasPhrase string, terms []string, counts map[string]int) int {
	fields, aliases := c.fields, c.aliases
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
			phrase = max(1, 1000-i*50)
			break
		}
	}
	total, weight := 0, 0
	split, supplemental := false, false
	for _, term := range terms {
		score := c.termScore(term)
		if score == 0 {
			score = c.capabilityScore(term)
			supplemental = true
		}
		if score == 0 {
			if !catalogref.MatchCompound(term, func(part string) bool { return c.termScore(part) > 0 || c.capabilityScore(part) > 0 }) {
				return 0
			}
			split = true
		}
		n := max(1, counts[term])
		total += score * n
		weight += n
	}
	if split {
		return 1
	}
	if weight == 0 {
		return 0
	}
	// Preserve the order of all original field and alias matches. Within
	// supplemental results, rank a contiguous guide phrase above fragments.
	if supplemental {
		if weight > 1 && strings.Contains(c.guide, aliasPhrase) {
			return 150
		}
		return 2 + total/weight
	}
	return 200 + phrase + total/weight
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
