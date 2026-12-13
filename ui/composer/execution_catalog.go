package composer

import "github.com/mira-lake/mila-ui/internal/uikernel/composercore"

type executionScope = composercore.ExecutionScope

type executionCatalog = composercore.ExecutionCatalog

type executionRows = composercore.ExecutionRows

type providerList []ExecutionProvider

func (providers providerList) view(i int) composercore.ExecutionProviderView {
	p := &providers[i]
	return composercore.ExecutionProviderView{
		ID:       p.ID,
		Label:    p.Label,
		Badge:    p.Badge,
		Disabled: p.Disabled,
	}
}

type modelCatalog []ExecutionModel

func (models modelCatalog) view(i int) composercore.ExecutionModelView {
	return executionModelView(&models[i])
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
		providerList(providers).view,
		len(models),
		modelCatalog(models).view,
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
		providerList(providers).view,
		from,
		delta,
	)
}

func findExecutionProvider(providers []ExecutionProvider, id string) (ExecutionProvider, bool) {
	idx := composercore.FindExecutionProvider(
		len(providers),
		providerList(providers).view,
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
		modelCatalog(models).view,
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
		modelCatalog(models).view,
		scope,
	)
}

func highlightExecutionRow(rows executionRows, models []ExecutionModel, current, preferred string, queryChanged bool) string {
	return rows.Highlight(
		modelCatalog(models).view,
		current,
		preferred,
		queryChanged,
	)
}

func stepExecutionRow(rows executionRows, models []ExecutionModel, from string, delta int) (string, bool) {
	return rows.Step(
		modelCatalog(models).view,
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
		providerList(providers).view,
		disambiguateSource,
	)
}
