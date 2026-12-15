package composer

import "github.com/mira-lake/mila-ui/internal/uikernel/composercore"

type executionScope = composercore.ExecutionScope

type executionCatalog = composercore.ExecutionCatalog

type executionRows = composercore.ExecutionRows

func providerViewAt(providers []ExecutionProvider) func(int) composercore.ExecutionProviderView {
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

func modelViewAt(models []ExecutionModel) func(int) composercore.ExecutionModelView {
	return func(i int) composercore.ExecutionModelView {
		return executionModelView(&models[i])
	}
}

func executionModelView(m *ExecutionModel) composercore.ExecutionModelView {
	return composercore.ExecutionModelView{
		ID:         m.ID,
		Label:      m.Label,
		ShortLabel: m.ShortLabel,
		Provider:   m.Provider,
		ProviderID: m.ProviderID,
		Meta:       m.Meta,
		Favorite:   m.Favorite,
		Disabled:   m.Disabled,
	}
}

func (s *ExecutionState) executionScope(providers []ExecutionProvider, models []ExecutionModel, explicitProviderID, modelID string, hasToggleFavorite bool) executionScope {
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

func stepExecutionProvider(scope executionScope, providers []ExecutionProvider, from string, delta int) string {
	return scope.StepProvider(
		len(providers),
		providerViewAt(providers),
		from,
		delta,
	)
}

func findExecutionProvider(providers []ExecutionProvider, id string) (ExecutionProvider, bool) {
	idx := composercore.FindExecutionProvider(
		len(providers),
		providerViewAt(providers),
		id,
	)
	if idx < 0 {
		return ExecutionProvider{}, false
	}
	return providers[idx], true
}

func findExecutionModel(models []ExecutionModel, id string) (ExecutionModel, bool) {
	idx := composercore.FindExecutionModel(
		len(models),
		modelViewAt(models),
		id,
	)
	if idx < 0 {
		return ExecutionModel{}, false
	}
	return models[idx], true
}

func projectExecutionCatalog(c *executionCatalog, models []ExecutionModel, scope executionScope) executionRows {
	return c.Project(
		len(models),
		modelViewAt(models),
		scope,
	)
}

func highlightExecutionRow(rows executionRows, models []ExecutionModel, current, preferred string, queryChanged bool) string {
	return rows.Highlight(
		modelViewAt(models),
		current,
		preferred,
		queryChanged,
	)
}

func stepExecutionRow(rows executionRows, models []ExecutionModel, from string, delta int) (string, bool) {
	return rows.Step(
		modelViewAt(models),
		from,
		delta,
	)
}

func syncExecutionProviders(c *executionCatalog, providers []ExecutionProvider) {
	c.SyncProviders(len(providers), func(i int) string { return providers[i].ID })
}

func executionModelSourceBadge(c *executionCatalog, m *ExecutionModel, providers []ExecutionProvider, disambiguateSource bool) string {
	return c.SourceBadge(
		executionModelView(m),
		len(providers),
		providerViewAt(providers),
		disambiguateSource,
	)
}
