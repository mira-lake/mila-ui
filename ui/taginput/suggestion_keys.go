package taginput

import (
	"slices"
	"strings"
	"unicode"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/searchmatch"
)

// Identity uses EqualFold classes. Substring search also accepts dotted I.
func fold(value string) string {
	return strings.Map(func(r rune) rune {
		if r > unicode.MaxASCII {
			first := r
			for next := unicode.SimpleFold(r); next != r; next = unicode.SimpleFold(next) {
				first = min(first, next)
			}
			r = first
		}
		if r >= 'A' && r <= 'Z' {
			return r + ('a' - 'A')
		}
		return r
	}, value)
}

const (
	candidatePrefix = "candidate:"
	createPrefix    = "create:"
)

func suggestionValue(key string) (value string, create bool) {
	if v, ok := strings.CutPrefix(key, createPrefix); ok {
		return v, true
	}
	return strings.TrimPrefix(key, candidatePrefix), false
}

type candidate struct {
	key, identity string
}

func selectedIdentities(tags *ui.Signal[[]string]) ui.Reader[map[string]bool] {
	return readers.MemoFunc(func() map[string]bool {
		values := tags.Get()
		ids := make(map[string]bool, len(values))
		for _, v := range values {
			ids[fold(strings.TrimSpace(v))] = true
		}
		return ids
	}, nil)
}

func suggestionKeys(directory ui.Reader[[]string], draft *ui.Signal[string], selected ui.Reader[map[string]bool]) *ui.Memo[[]string] {
	catalog := readers.MemoFunc(func() []candidate {
		raw := directory.Get()
		seen := make(map[string]bool, len(raw))
		entries := make([]candidate, 0, len(raw))
		for _, v := range raw {
			value := strings.TrimSpace(v)
			id := fold(value)
			if value != "" && !seen[id] {
				seen[id] = true
				entries = append(entries, candidate{candidatePrefix + value, id})
			}
		}
		return entries
	}, slices.Equal)
	return ui.NewMemoFunc(func() []string {
		query := strings.TrimSpace(draft.Get())
		id := fold(query)
		omit := selected.Get()
		q := searchmatch.Compile(query, searchmatch.ModeSubstring)
		entries := catalog.Get()
		keys := make([]string, 0, len(entries)+1)
		var exact string
		for _, e := range entries {
			if omit[e.identity] {
				continue
			}
			if e.identity == id {
				exact = e.key
			} else if q.Empty() || q.MatchAll(e.key[len(candidatePrefix):]) {
				keys = append(keys, e.key)
			}
		}
		if exact != "" {
			keys = slices.Insert(keys, 0, exact)
		} else if query != "" && !omit[id] {
			keys = append(keys, createPrefix+query)
		}
		return keys
	}, slices.Equal)
}

// Validate only the requested action against the live host, including the
// first spelling of a duplicate and changes between selection and creation.
func validSuggestion(key string, directory, selected []string, draft string) bool {
	if directory == nil {
		return false
	}
	query := strings.TrimSpace(draft)
	value, create := suggestionValue(key)
	for _, v := range selected {
		v = strings.TrimSpace(v)
		if strings.EqualFold(v, value) {
			return false
		}
	}
	if create {
		if query == "" || value != query {
			return false
		}
	} else if query != "" && !searchmatch.Compile(query, searchmatch.ModeSubstring).MatchAll(value) {
		return false
	}
	for _, v := range directory {
		v = strings.TrimSpace(v)
		if strings.EqualFold(v, value) {
			return !create && v == value
		}
	}
	return create
}
