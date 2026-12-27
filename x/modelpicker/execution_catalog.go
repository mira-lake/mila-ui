package modelpicker

import "github.com/mira-lake/mila-ui/internal/uikernel/composercore"

type executionScope = composercore.ExecutionScope

type executionCatalog = composercore.ExecutionCatalog

type executionRows = composercore.ExecutionRows

func providerViewAt(providers []Provider) func(int) composercore.ExecutionProviderView {
	return func(i int) composercore.ExecutionProviderView {
		p := &providers[i]
		return composercore.ExecutionProviderView{
			ID:       p.ID,
			Label:    p.Label,
			Badge:    p.Badge,
			Disabled: p.Disabled,
		}
	}
}

func modelViewAt(models []Model) func(int) composercore.ExecutionModelView {
	return func(i int) composercore.ExecutionModelView {
		return executionModelView(&models[i])
	}
}

func executionModelView(m *Model) composercore.ExecutionModelView {
	return composercore.ExecutionModelView{
		ID:         m.ID,
		Label:      m.Label,
		ShortLabel: m.ShortLabel,
		Provider:   m.Provider,
		ProviderID: m.ProviderID,
		Meta:       m.Meta,
		Favorite:   m.Favorite,
		Disabled:   m.ID == "" || m.Disabled,
	}
}

func (s *State) executionScope(providers []Provider, models []Model, explicitProviderID, modelID string, hasToggleFavorite bool) executionScope {
	scope := composercore.ResolveExecutionScope(
		len(providers),
		providerViewAt(providers),
		len(models),
		modelViewAt(models),
		composercore.ExecutionScopeInput{
			ExplicitProviderID: explicitProviderID,
			ActiveProviderID:   s.ActiveProvider,
			ModelID:            modelID,
			Query:              s.Query,
			HasToggleFavorite:  hasToggleFavorite,
		},
	)
	if len(providers) > 0 && explicitProviderID == "" {
		s.ActiveProvider = scope.ProviderID
	}
	return scope
}

func stepExecutionProvider(scope executionScope, providers []Provider, from string, delta int) string {
	return scope.StepProvider(
		len(providers),
		providerViewAt(providers),
		from,
		delta,
	)
}

func findExecutionProvider(providers []Provider, id string) (Provider, bool) {
	idx := composercore.FindExecutionProvider(
		len(providers),
		providerViewAt(providers),
		id,
	)
	if idx < 0 {
		return Provider{}, false
	}
	return providers[idx], true
}

func findExecutionModel(models []Model, id string) (Model, bool) {
	idx := composercore.FindExecutionModel(
		len(models),
		modelViewAt(models),
		id,
	)
	if idx < 0 {
		return Model{}, false
	}
	return models[idx], true
}

func projectExecutionCatalog(c *executionCatalog, models []Model, scope executionScope) executionRows {
	return c.Project(
		len(models),
		modelViewAt(models),
		scope,
	)
}

func highlightExecutionRow(rows executionRows, models []Model, current, preferred string, queryChanged bool) string {
	return rows.Highlight(
		modelViewAt(models),
		current,
		preferred,
		queryChanged,
	)
}

func stepExecutionRow(rows executionRows, models []Model, from string, delta int) (string, bool) {
	return rows.Step(
		modelViewAt(models),
		from,
		delta,
	)
}

func syncExecutionProviders(c *executionCatalog, providers []Provider) {
	c.SyncProviders(len(providers), func(i int) string { return providers[i].ID })
}

func executionModelSourceBadge(c *executionCatalog, m *Model, providers []Provider, disambiguateSource bool) string {
	return c.SourceBadge(
		executionModelView(m),
		len(providers),
		providerViewAt(providers),
		disambiguateSource,
	)
}

// uniqueItems borrows well-formed input and never mutates the host's catalog.
func uniqueItems[T any](items []T, keepEmpty bool, idOf func(*T) string) []T {
	seen := make(map[string]bool, len(items))
	var out []T
	for i := range items {
		id := idOf(&items[i])
		if id == "" && !keepEmpty || seen[id] {
			if out == nil {
				out = make([]T, i, len(items))
				copy(out, items[:i])
			}
			continue
		}
		seen[id] = true
		if out != nil {
			out = append(out, items[i])
		}
	}
	if out == nil {
		return items
	}
	return out
}
