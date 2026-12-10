package composer

import "github.com/mira-lake/mila-ui/internal/uikernel/composercore"

type executionScope = composercore.ExecutionScope

type executionCatalog = composercore.ExecutionCatalog

type executionRows = composercore.ExecutionRows

func executionProviderView(p *ExecutionProvider) composercore.ExecutionProviderView {
	return composercore.ExecutionProviderView{
		ID:       p.ID,
		Label:    p.Label,
		Badge:    p.Badge,
		Disabled: p.Disabled,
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

func (s *ExecutionState) executionScope(o ExecutionOptions) executionScope {
	providers := o.Providers
	models := o.Models
	scope := composercore.ResolveExecutionScope(
		len(providers),
		func(i int) composercore.ExecutionProviderView { return executionProviderView(&providers[i]) },
		len(models),
		func(i int) composercore.ExecutionModelView { return executionModelView(&models[i]) },
		composercore.ExecutionScopeInput{
			ExplicitProviderID: o.ProviderID,
			ActiveProviderID:   s.ActiveProvider,
			ModelID:            o.ModelID,
			Query:              s.Query,
			HasToggleFavorite:  o.OnToggleFavorite != nil,
		},
	)
	if len(providers) > 0 && o.ProviderID == "" {
		s.ActiveProvider = scope.ProviderID
	}
	return scope
}

func stepExecutionProvider(scope executionScope, providers []ExecutionProvider, from string, delta int) string {
	return scope.StepProvider(
		len(providers),
		func(i int) composercore.ExecutionProviderView { return executionProviderView(&providers[i]) },
		from,
		delta,
	)
}

func findExecutionProvider(providers []ExecutionProvider, id string) (ExecutionProvider, bool) {
	idx := composercore.FindExecutionProvider(
		len(providers),
		func(i int) composercore.ExecutionProviderView { return executionProviderView(&providers[i]) },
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
		func(i int) composercore.ExecutionModelView { return executionModelView(&models[i]) },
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
		func(i int) composercore.ExecutionModelView { return executionModelView(&models[i]) },
		scope,
	)
}

func highlightExecutionRow(rows executionRows, models []ExecutionModel, current, preferred string, queryChanged bool) string {
	return rows.Highlight(
		func(i int) composercore.ExecutionModelView { return executionModelView(&models[i]) },
		current,
		preferred,
		queryChanged,
	)
}

func stepExecutionRow(rows executionRows, models []ExecutionModel, from string, delta int) (string, bool) {
	return rows.Step(
		func(i int) composercore.ExecutionModelView { return executionModelView(&models[i]) },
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
		func(i int) composercore.ExecutionProviderView { return executionProviderView(&providers[i]) },
		disambiguateSource,
	)
}
