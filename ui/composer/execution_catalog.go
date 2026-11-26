package composer

import (
	"slices"
	"strings"
)

type executionScope struct {
	providerID    string
	query         string
	showFavorites bool
}

func (s *ExecutionState) executionScope(o ExecutionOptions) executionScope {
	favorites := len(o.Providers) > 0 && (o.OnToggleFavorite != nil || anyExecutionModelFavorite(o.Models))
	id := resolveActiveExecutionProvider(s, o, favorites)
	if len(o.Providers) > 0 && o.ProviderID == "" {
		s.ActiveProvider = id
	}
	return executionScope{providerID: id, query: strings.TrimSpace(s.Query), showFavorites: favorites}
}

func (s executionScope) favorites() bool {
	return s.query == "" && s.providerID == ExecutionProviderFavorites
}

func (s executionScope) crossProvider() bool {
	return s.query != "" || s.favorites()
}

func (s executionScope) stepProvider(providers []ExecutionProvider, from string, delta int) string {
	var ids []string
	if s.showFavorites {
		ids = append(ids, ExecutionProviderFavorites)
	}
	for i := range providers {
		if !providers[i].Disabled {
			ids = append(ids, providers[i].ID)
		}
	}
	if len(ids) < 2 {
		return ""
	}
	current := max(0, slices.Index(ids, from))
	return ids[(current+delta+len(ids))%len(ids)]
}

func resolveActiveExecutionProvider(state *ExecutionState, o ExecutionOptions, showFavorites bool) string {
	if len(o.Providers) == 0 {
		return ""
	}
	isValid := func(id string) bool {
		if id == "" {
			return false
		}
		if id == ExecutionProviderFavorites && showFavorites {
			return true
		}
		_, ok := findExecutionProvider(o.Providers, id)
		return ok
	}
	if isValid(o.ProviderID) {
		return o.ProviderID
	}
	if isValid(state.ActiveProvider) {
		return state.ActiveProvider
	}
	if activeModel, ok := findExecutionModel(o.Models, o.ModelID); ok && isValid(activeModel.ProviderID) {
		return activeModel.ProviderID
	}
	if showFavorites {
		return ExecutionProviderFavorites
	}
	for _, p := range o.Providers {
		if !p.Disabled {
			return p.ID
		}
	}
	return o.Providers[0].ID
}

func findExecutionProvider(providers []ExecutionProvider, id string) (ExecutionProvider, bool) {
	for _, p := range providers {
		if p.ID == id && id != "" {
			return p, true
		}
	}
	return ExecutionProvider{}, false
}

func findExecutionModel(models []ExecutionModel, id string) (ExecutionModel, bool) {
	for i := range models {
		if models[i].ID == id && id != "" {
			return models[i], true
		}
	}
	return ExecutionModel{}, false
}

func anyExecutionModelFavorite(models []ExecutionModel) bool {
	for i := range models {
		if models[i].Favorite {
			return true
		}
	}
	return false
}

// The mounted panel owns search text and row positions. Models, renderers and
// action callbacks come from the host on each build.
type executionCatalog struct {
	search             []executionSearchEntry
	query, foldedQuery string
	rows               executionRows
}

type executionSearchFields struct {
	label, shortLabel, provider, providerID, meta, id string
}

type executionSearchEntry struct {
	fields executionSearchFields
	text   string
	match  bool
}

func (e *executionSearchEntry) matches(m *ExecutionModel, query string, queryChanged bool) bool {
	fields := executionSearchFields{
		label: m.Label, shortLabel: m.ShortLabel, provider: m.Provider,
		providerID: m.ProviderID, meta: m.Meta, id: m.ID,
	}
	if e.fields != fields || e.text == "" {
		e.fields = fields
		e.text = strings.ToLower(m.Label + " " + m.ShortLabel + " " + m.Provider + " " + m.ProviderID + " " + m.Meta + " " + m.ID)
		queryChanged = true
	}
	if queryChanged {
		e.match = strings.Contains(e.text, query)
	}
	return e.match
}

type executionRows struct {
	count   int
	indices []int
	sources []executionRowSource
}

// Without a filter, row positions already address the host's models.
func (rows executionRows) modelIndex(pos int) int {
	if rows.indices == nil {
		return pos
	}
	return rows.indices[pos]
}

type executionRowSource struct {
	label, group, provider string
	ambiguous              bool
}

// Resize the per-slot metadata as the host edits its catalog. Clear retired
// strings and release large backing arrays when the catalog contracts.
func resizeExecutionCache[T any](buf []T, size int) []T {
	if size < len(buf) {
		if size < cap(buf)/2 {
			return slices.Clone(buf[:size])
		}
		return slices.Delete(buf, size, len(buf))
	}
	return slices.Grow(buf, size-len(buf))[:size]
}

func (c *executionCatalog) project(models []ExecutionModel, scope executionScope) executionRows {
	queryChanged := scope.query != c.query
	if queryChanged {
		c.query = scope.query
		c.foldedQuery = strings.ToLower(scope.query)
	}
	if scope.query == "" || len(models) == 0 {
		c.search = nil
	} else {
		c.search = resizeExecutionCache(c.search, len(models))
	}
	if scope.query == "" && scope.providerID == "" {
		c.rows = executionRows{count: len(models)}
		return c.rows
	}

	indices := c.rows.indices[:0]
	if cap(indices)/2 > len(models) {
		indices = nil
	}
	for i := range models {
		m := &models[i]
		switch {
		case scope.query != "":
			if !c.search[i].matches(m, c.foldedQuery, queryChanged) {
				continue
			}
		case scope.favorites():
			if !m.Favorite {
				continue
			}
		case scope.providerID != "" && m.ProviderID != scope.providerID:
			continue
		}
		indices = append(indices, i)
	}
	c.rows.count = len(indices)
	c.rows.indices = indices
	c.rows.updateSources(models, scope.crossProvider())
	return c.rows
}

// Only cross-provider results need to distinguish equal names from different
// sources. A badge or provider label for such a row is read at render time.
func (rows *executionRows) updateSources(models []ExecutionModel, crossProvider bool) {
	if !crossProvider || len(rows.indices) < 2 {
		rows.sources = nil
		return
	}
	changed := len(rows.sources) != len(rows.indices)
	rows.sources = resizeExecutionCache(rows.sources, len(rows.indices))
	for pos, i := range rows.indices {
		m := &models[i]
		provider := strings.TrimSpace(m.ProviderID)
		if provider == "" {
			provider = strings.TrimSpace(m.Provider)
		}
		r := &rows.sources[pos]
		if r.label != m.Label {
			r.label = m.Label
			r.group = strings.ToLower(strings.TrimSpace(m.Label))
			changed = true
		}
		if r.provider != provider {
			r.provider = provider
			changed = true
		}
	}
	if !changed {
		return
	}

	type labelGroup struct {
		firstSource string
		multiple    bool
	}
	groups := make(map[string]labelGroup)
	for i := range rows.sources {
		r := &rows.sources[i]
		if r.group == "" {
			continue
		}
		group, seen := groups[r.group]
		if !seen {
			groups[r.group] = labelGroup{firstSource: r.provider}
		} else if group.firstSource != r.provider && !group.multiple {
			group.multiple = true
			groups[r.group] = group
		}
	}
	for i := range rows.sources {
		rows.sources[i].ambiguous = groups[rows.sources[i].group].multiple
	}
}

func (rows executionRows) highlight(models []ExecutionModel, current, preferred string, queryChanged bool) string {
	if queryChanged {
		current = ""
	}
	first := -1
	for pos := range rows.count {
		i := rows.modelIndex(pos)
		m := &models[i]
		if m.Disabled {
			continue
		}
		if current != "" && m.ID == current {
			return current
		}
		if current == "" && m.ID == preferred {
			return preferred
		}
		if first < 0 || m.ID == preferred {
			first = i
		}
	}
	if first >= 0 {
		return models[first].ID
	}
	return ""
}

func (rows executionRows) step(models []ExecutionModel, from string, delta int) (string, bool) {
	current := -1
	for pos := range rows.count {
		if models[rows.modelIndex(pos)].ID == from {
			current = pos
			break
		}
	}
	for range rows.count {
		current = (current + delta + rows.count) % rows.count
		m := &models[rows.modelIndex(current)]
		if !m.Disabled {
			return m.ID, true
		}
	}
	return "", false
}

func executionModelSourceBadge(m *ExecutionModel, providers []ExecutionProvider, disambiguateSource bool) string {
	var badge string
	if m.ProviderID != "" {
		if p, ok := findExecutionProvider(providers, m.ProviderID); ok {
			badge = strings.TrimSpace(p.Badge)
			if badge == "" && disambiguateSource {
				badge = strings.TrimSpace(p.Label)
			}
		}
	}
	if badge == "" && disambiguateSource {
		badge = strings.TrimSpace(m.Provider)
		if badge == "" {
			badge = strings.TrimSpace(m.ProviderID)
		}
	}
	return badge
}
