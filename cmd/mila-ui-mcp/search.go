package main

import (
	"io/fs"
	"slices"
	"strings"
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
	terms := strings.Fields(query)
	type match struct {
		score int
		form  form
	}
	var matches []match
	for _, m := range catalog.modules {
		for _, f := range m.forms {
			if group != "" && !strings.EqualFold(group, f.Group) && !strings.EqualFold(group, f.groupLocal) {
				continue
			}
			summary := catalog.guides[f.DocPath].summary + " " + catalog.packages[f.Package]
			cols := []string{
				f.Code, f.EnglishName, f.name, f.Module, f.moduleLocal, f.slug,
				f.Package, strings.TrimPrefix(f.Package, "ui/"), f.Group, f.groupLocal, summary,
			}
			for i, col := range cols {
				cols[i] = strings.ToLower(col)
			}
			score := relevance(query, terms, cols)
			if score > 0 {
				matches = append(matches, match{score, f})
			}
		}
	}
	slices.SortStableFunc(matches, func(a, b match) int { return b.score - a.score })
	result := make([]form, 0, min(len(matches), args.Limit))
	for _, hit := range matches[:min(len(matches), args.Limit)] {
		result = append(result, hit.form)
	}
	return result, nil
}

func relevance(query string, terms, fields []string) int {
	// Field order gives exact identity and visible names priority over summaries.
	for i, field := range fields {
		if field == query {
			return 100000 - i*1000
		}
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
		if score == 0 {
			return 0
		}
		total += score
	}
	return phrase + total/len(terms)
}
