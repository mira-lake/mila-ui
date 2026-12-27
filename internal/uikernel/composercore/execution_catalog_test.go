package composercore_test

import (
	"fmt"
	"math"
	"slices"
	"testing"

	"github.com/mira-lake/mila-ui/internal/uikernel/composercore"
)

func TestExecutionScopeResolutionAndStepping(t *testing.T) {
	providers := []composercore.ExecutionProviderView{
		{ID: "off", Label: "Off", Disabled: true},
		{ID: "east", Label: "East", Badge: "EA"},
		{ID: "west", Label: "West"},
	}
	models := []composercore.ExecutionModelView{
		{ID: "m1", Label: "Alpha", ProviderID: "east"},
		{ID: "m2", Label: "Beta", ProviderID: "west", Favorite: true},
	}
	pAt := func(i int) composercore.ExecutionProviderView { return providers[i] }
	mAt := func(i int) composercore.ExecutionModelView { return models[i] }

	// Empty/nil guards.
	if composercore.FindExecutionProvider(len(providers), pAt, "") != -1 ||
		composercore.FindExecutionProvider(0, pAt, "east") != -1 ||
		composercore.FindExecutionProvider(len(providers), nil, "east") != -1 {
		t.Fatal("FindExecutionProvider guard failed")
	}
	if composercore.FindExecutionModel(len(models), mAt, "") != -1 ||
		composercore.FindExecutionModel(0, mAt, "m1") != -1 ||
		composercore.FindExecutionModel(len(models), nil, "m1") != -1 {
		t.Fatal("FindExecutionModel guard failed")
	}
	if composercore.AnyExecutionModelFavorite(0, mAt) || composercore.AnyExecutionModelFavorite(len(models), nil) {
		t.Fatal("AnyExecutionModelFavorite guard failed")
	}
	if got := composercore.ResolveActiveExecutionProvider(0, pAt, len(models), mAt, "east", "", "", false); got != "" {
		t.Fatalf("empty providers resolved %q", got)
	}

	// Precedence: explicit > active > model provider > favorites > first enabled > first provider.
	scope := composercore.ResolveExecutionScope(len(providers), pAt, len(models), mAt, composercore.ExecutionScopeInput{
		ExplicitProviderID: "east",
		ActiveProviderID:   "west",
		ModelID:            "m2",
		Query:              "  alpha ",
	})
	if scope.ProviderID != "east" || scope.Query != "alpha" || !scope.ShowFavorites || scope.Favorites() || !scope.CrossProvider() {
		t.Fatalf("explicit scope = %+v", scope)
	}

	// Invalid explicit falls back to active; active Favorites requires ShowFavorites.
	scope = composercore.ResolveExecutionScope(len(providers), pAt, len(models), mAt, composercore.ExecutionScopeInput{
		ExplicitProviderID: "unknown",
		ActiveProviderID:   composercore.ExecutionProviderFavorites,
	})
	if scope.ProviderID != composercore.ExecutionProviderFavorites || !scope.Favorites() || !scope.CrossProvider() {
		t.Fatalf("active favorites scope = %+v", scope)
	}

	// Falls back to selected model's provider.
	scope = composercore.ResolveExecutionScope(len(providers), pAt, len(models), mAt, composercore.ExecutionScopeInput{
		ModelID: "m1",
	})
	if scope.ProviderID != "east" || scope.CrossProvider() {
		t.Fatalf("model provider fallback = %+v", scope)
	}

	// No model match, favorites enabled -> Favorites.
	scope = composercore.ResolveExecutionScope(len(providers), pAt, len(models), mAt, composercore.ExecutionScopeInput{
		HasToggleFavorite: true,
	})
	if scope.ProviderID != composercore.ExecutionProviderFavorites {
		t.Fatalf("favorites fallback = %+v", scope)
	}

	// No favorites -> skips disabled "off", picks "east".
	noFavModels := []composercore.ExecutionModelView{{ID: "m1", Label: "Alpha", ProviderID: "unknown"}}
	scope = composercore.ResolveExecutionScope(len(providers), pAt, len(noFavModels), func(i int) composercore.ExecutionModelView { return noFavModels[i] }, composercore.ExecutionScopeInput{})
	if scope.ProviderID != "east" || scope.ShowFavorites {
		t.Fatalf("first enabled fallback = %+v", scope)
	}

	// All providers disabled -> falls back to providers[0].
	allDisabled := []composercore.ExecutionProviderView{{ID: "only", Disabled: true}}
	if got := composercore.ResolveActiveExecutionProvider(1, func(i int) composercore.ExecutionProviderView { return allDisabled[i] }, 0, nil, "", "", "", false); got != "only" {
		t.Fatalf("all disabled fallback = %q, want only", got)
	}

	// StepProvider skips disabled providers, wraps both ways, and allocates 0 bytes.
	favScope := composercore.ExecutionScope{ShowFavorites: true}
	if got := favScope.StepProvider(len(providers), pAt, composercore.ExecutionProviderFavorites, 1); got != "east" {
		t.Fatalf("step +1 from fav = %q, want east", got)
	}
	if got := favScope.StepProvider(len(providers), pAt, composercore.ExecutionProviderFavorites, -1); got != "west" {
		t.Fatalf("step -1 from fav = %q, want west", got)
	}
	if got := favScope.StepProvider(len(providers), pAt, "west", 1); got != composercore.ExecutionProviderFavorites {
		t.Fatalf("step +1 wrap = %q, want favorites", got)
	}
	if got := favScope.StepProvider(len(providers), pAt, "", -4); got != "west" {
		t.Fatalf("step -4 from empty = %q, want west", got)
	}
	if got := favScope.StepProvider(len(providers), pAt, "east", 0); got != "" {
		t.Fatalf("delta 0 returned %q", got)
	}
	if got := (composercore.ExecutionScope{}).StepProvider(1, func(i int) composercore.ExecutionProviderView { return providers[1] }, "east", 1); got != "" {
		t.Fatalf("single enabled provider stepped to %q", got)
	}
	if allocs := testing.AllocsPerRun(50, func() {
		_ = favScope.StepProvider(len(providers), pAt, "east", 1)
	}); allocs != 0 {
		t.Fatalf("StepProvider allocs = %v, want 0", allocs)
	}
}

func TestExecutionSourceAgreement(t *testing.T) {
	scope := composercore.ExecutionScope{ProviderID: composercore.ExecutionProviderFavorites}
	var cat composercore.ExecutionCatalog
	for _, tc := range []struct {
		first, second, channel string
		want                   bool
	}{
		{" Twin ", "TWIN", "other", true},
		{"Twin", "twin", "same", false},
		{"σ", "ς", "other", false},
		{"İ", "i", "other", true},
		{" ", " ", "other", false},
	} {
		models := []composercore.ExecutionModelView{
			{ID: "1", Label: tc.first, ProviderID: " same ", Favorite: true},
			{ID: "2", Label: tc.second, Provider: tc.channel, Favorite: true},
		}
		at := func(i int) composercore.ExecutionModelView { return models[i] }
		rows := cat.Project(len(models), at, scope)
		for i, m := range models {
			if got := m.AmbiguousSource(len(models), at); got != tc.want || rows.Ambiguous(i) != got {
				t.Errorf("%+v: model %d source ambiguity = %t, list = %t", tc, i, got, rows.Ambiguous(i))
			}
		}
	}
}

func TestExecutionCatalogProjectHighlightStepAndZeroAllocHotPath(t *testing.T) {
	var nilCatalog *composercore.ExecutionCatalog
	if rows := nilCatalog.Project(0, nil, composercore.ExecutionScope{}); rows.Count() != 0 {
		t.Fatal("nil catalog returned rows")
	}

	providers := []composercore.ExecutionProviderView{
		{ID: "east", Label: "East", Badge: "EA"},
		{ID: "west", Label: "West"},
	}
	models := []composercore.ExecutionModelView{
		{ID: "a", Label: "Twin", ShortLabel: "T1", ProviderID: "east", Meta: "8k ctx", Favorite: true},
		{ID: "b", Label: "TWIN", ShortLabel: "T2", ProviderID: "west", Meta: "16k context", Disabled: true},
		{ID: "c", Label: "Solo", ShortLabel: "CD", Provider: "Direct", Meta: "32k"},
	}
	pAt := func(i int) composercore.ExecutionProviderView { return providers[i] }
	mAt := func(i int) composercore.ExecutionModelView { return models[i] }

	var cat composercore.ExecutionCatalog

	// Unfiltered fast path addresses models directly.
	all := cat.Project(len(models), mAt, composercore.ExecutionScope{})
	if all.Count() != 3 || all.ModelIndex(2) != 2 || all.Ambiguous(0) || all.Ambiguous(-1) || all.Ambiguous(99) {
		t.Fatalf("unfiltered projection mismatch: count=%d idx2=%d", all.Count(), all.ModelIndex(2))
	}

	// Cross-provider search detects ambiguous normalized labels and matches across field boundaries.
	searchScope := composercore.ExecutionScope{ProviderID: "east", Query: "twin", ShowFavorites: true}
	rows := cat.Project(len(models), mAt, searchScope)
	if rows.Count() != 2 || !rows.Ambiguous(0) || !rows.Ambiguous(1) {
		t.Fatalf("search rows = %d ambiguous=(%v,%v)", rows.Count(), rows.Ambiguous(0), rows.Ambiguous(1))
	}
	// Source badges: explicit provider badge, provider label when disambiguating, model fallback.
	if b := nilCatalog.SourceBadge(models[0], len(providers), pAt, true); b != "EA" {
		t.Fatalf("badge a = %q, want EA", b)
	}
	if b := nilCatalog.SourceBadge(models[1], len(providers), pAt, true); b != "West" {
		t.Fatalf("badge b disambiguated = %q, want West", b)
	}
	if b := nilCatalog.SourceBadge(models[1], len(providers), pAt, false); b != "" {
		t.Fatalf("badge b non-disambiguated = %q, want empty", b)
	}
	if b := nilCatalog.SourceBadge(models[2], len(providers), pAt, true); b != "Direct" {
		t.Fatalf("badge c fallback = %q, want Direct", b)
	}
	if b := nilCatalog.SourceBadge(composercore.ExecutionModelView{ProviderID: "orphan"}, len(providers), pAt, true); b != "orphan" {
		t.Fatalf("orphan provider badge = %q, want orphan", b)
	}

	// Steady-state per-frame hot path must incur zero allocations.
	allocs := testing.AllocsPerRun(50, func() {
		r := cat.Project(len(models), mAt, searchScope)
		_ = models[0].AmbiguousSource(len(models), mAt)
		_ = r.Highlight(mAt, "a", "a", false)
		_, _ = r.Step(mAt, "a", 1)
	})
	if allocs != 0 {
		t.Fatalf("steady-state catalog hot path allocs = %v, want 0", allocs)
	}

	// Editing a model field in place invalidates cached search text.
	models[2].Label = "Model AB"
	crossField := cat.Project(len(models), mAt, composercore.ExecutionScope{Query: "b c"})
	if crossField.Count() != 1 || crossField.ModelIndex(0) != 2 {
		t.Fatalf("cross-field search failed: count=%d", crossField.Count())
	}

	// Favorites filtering & provider filtering.
	favRows := cat.Project(len(models), mAt, composercore.ExecutionScope{ProviderID: composercore.ExecutionProviderFavorites, ShowFavorites: true})
	if favRows.Count() != 1 || favRows.ModelIndex(0) != 0 {
		t.Fatalf("favorites rows = %d", favRows.Count())
	}
	westRows := cat.Project(len(models), mAt, composercore.ExecutionScope{ProviderID: "west"})
	if westRows.Count() != 1 || westRows.ModelIndex(0) != 1 {
		t.Fatalf("west rows = %d", westRows.Count())
	}

	// Highlight and Step skip disabled rows and handle queryChanged / empty / negative deltas.
	all = cat.Project(len(models), mAt, composercore.ExecutionScope{})
	if got := all.Highlight(mAt, "b", "c", false); got != "c" {
		t.Fatalf("Highlight skipped disabled b -> %q, want c", got)
	}
	if got := all.Highlight(mAt, "a", "c", true); got != "c" {
		t.Fatalf("Highlight queryChanged -> %q, want preferred c", got)
	}
	if got := all.Highlight(mAt, "a", "c", false); got != "a" {
		t.Fatalf("Highlight kept current -> %q, want a", got)
	}
	if got, ok := all.Step(mAt, "a", 1); !ok || got != "c" {
		t.Fatalf("Step +1 from a skipped disabled b -> %q, %v", got, ok)
	}
	if got, ok := all.Step(mAt, "c", -1); !ok || got != "a" {
		t.Fatalf("Step -1 from c skipped disabled b -> %q, %v", got, ok)
	}
	if got, ok := all.Step(mAt, "", -5); !ok || (got != "a" && got != "c") {
		t.Fatalf("Step -5 from empty -> %q, %v", got, ok)
	}
	if _, ok := all.Step(mAt, "a", 0); ok {
		t.Fatal("Step delta 0 succeeded")
	}
	if got := westRows.Highlight(mAt, "b", "b", false); got != "" {
		t.Fatalf("all-disabled highlight = %q", got)
	}
	if _, ok := westRows.Step(mAt, "b", 1); ok {
		t.Fatal("all-disabled step succeeded")
	}

	// Shrinking catalog exercises cache contraction path cleanly.
	big := make([]composercore.ExecutionModelView, 32)
	for i := range big {
		big[i] = composercore.ExecutionModelView{ID: "m", Label: "item"}
	}
	_ = cat.Project(len(big), func(i int) composercore.ExecutionModelView { return big[i] }, composercore.ExecutionScope{Query: "item"})
	small := cat.Project(1, func(i int) composercore.ExecutionModelView { return big[i] }, composercore.ExecutionScope{Query: "item"})
	if small.Count() != 1 {
		t.Fatalf("contracted catalog count = %d, want 1", small.Count())
	}
	empty := cat.Project(0, nil, composercore.ExecutionScope{Query: "item"})
	if empty.Count() != 0 {
		t.Fatalf("empty catalog count = %d, want 0", empty.Count())
	}

	// FormatExecutionCompactMeta trims context suffixes case-insensitively.
	metaGot := []string{
		composercore.FormatExecutionCompactMeta("8k ctx"),
		composercore.FormatExecutionCompactMeta("16k CONTEXT "),
		composercore.FormatExecutionCompactMeta(" 32k "),
	}
	if want := []string{"8k", "16k", "32k"}; !slices.Equal(metaGot, want) {
		t.Fatalf("FormatExecutionCompactMeta = %q, want %q", metaGot, want)
	}
}

func TestExecutionCatalogSyncProvidersAndSourceBadge(t *testing.T) {
	providers := make([]composercore.ExecutionProviderView, 120)
	for i := range providers {
		providers[i] = composercore.ExecutionProviderView{
			ID:    fmt.Sprintf("p-%03d", i),
			Label: fmt.Sprintf("Provider %03d", i),
			Badge: fmt.Sprintf("B%03d", i),
		}
	}
	// Duplicate ID must preserve first-entry precedence.
	providers[119] = composercore.ExecutionProviderView{ID: "p-005", Label: "Duplicate", Badge: "DUP"}

	var cat composercore.ExecutionCatalog
	cat.SyncProviders(len(providers), func(i int) string { return providers[i].ID })

	reads := 0
	providerAt := func(i int) composercore.ExecutionProviderView {
		reads++
		return providers[i]
	}
	got := cat.SourceBadge(composercore.ExecutionModelView{ProviderID: "p-005"}, len(providers), providerAt, true)
	if got != "B005" || reads != 1 {
		t.Fatalf("SourceBadge(p-005) = (%q, reads=%d), want (B005, 1)", got, reads)
	}

	// Updating live badge without changing ID list reflects immediately with 0 Sync allocs.
	providers[5].Badge = "B005-LIVE"
	allocs := testing.AllocsPerRun(50, func() {
		cat.SyncProviders(len(providers), func(i int) string { return providers[i].ID })
		if b := cat.SourceBadge(composercore.ExecutionModelView{ProviderID: "p-005"}, len(providers), func(i int) composercore.ExecutionProviderView { return providers[i] }, true); b != "B005-LIVE" {
			t.Fatalf("live badge = %q, want B005-LIVE", b)
		}
	})
	if allocs != 0 {
		t.Fatalf("steady-state SyncProviders + SourceBadge allocs = %v, want 0", allocs)
	}
}

func TestExecutionMultiStepDeltaWrapsByStride(t *testing.T) {
	providers := []composercore.ExecutionProviderView{
		{ID: "a", Label: "A"},
		{ID: "b", Label: "B"},
		{ID: "c", Label: "C"},
	}
	pAt := func(i int) composercore.ExecutionProviderView { return providers[i] }
	scope := composercore.ExecutionScope{ProviderID: "a"}
	if got := scope.StepProvider(len(providers), pAt, "a", 2); got != "c" {
		t.Fatalf("StepProvider(a, +2) = %q, want c", got)
	}
	if got := scope.StepProvider(len(providers), pAt, "a", -2); got != "b" {
		t.Fatalf("StepProvider(a, -2) = %q, want b", got)
	}

	models := []composercore.ExecutionModelView{
		{ID: "m1", ProviderID: "a", Label: "M1"},
		{ID: "m2", ProviderID: "a", Label: "M2"},
		{ID: "m3", ProviderID: "a", Label: "M3"},
	}
	mAt := func(i int) composercore.ExecutionModelView { return models[i] }
	var cat composercore.ExecutionCatalog
	rows := cat.Project(len(models), mAt, scope)
	if got, ok := rows.Step(mAt, "m1", 2); !ok || got != "m3" {
		t.Fatalf("ExecutionRows.Step(m1, +2) = (%q, %v), want (m3, true)", got, ok)
	}
	if got, ok := rows.Step(mAt, "m1", -2); !ok || got != "m2" {
		t.Fatalf("ExecutionRows.Step(m1, -2) = (%q, %v), want (m2, true)", got, ok)
	}
}

func TestExecutionRowsStepNegativeFromEmptyStartsAtLast(t *testing.T) {
	models := []composercore.ExecutionModelView{
		{ID: "m1", ProviderID: "a", Label: "M1"},
		{ID: "m2", ProviderID: "a", Label: "M2"},
		{ID: "m3", ProviderID: "a", Label: "M3"},
	}
	mAt := func(i int) composercore.ExecutionModelView { return models[i] }
	var cat composercore.ExecutionCatalog
	rows := cat.Project(len(models), mAt, composercore.ExecutionScope{ProviderID: "a"})

	if got, ok := rows.Step(mAt, "", -1); !ok || got != "m3" {
		t.Fatalf("Step(\"\", -1) = (%q, %v), want (m3, true)", got, ok)
	}
	if got, ok := rows.Step(mAt, "absent", -1); !ok || got != "m3" {
		t.Fatalf("Step(\"absent\", -1) = (%q, %v), want (m3, true)", got, ok)
	}
	if got, ok := rows.Step(mAt, "", 1); !ok || got != "m1" {
		t.Fatalf("Step(\"\", +1) = (%q, %v), want (m1, true)", got, ok)
	}
	models[2].Disabled = true
	if got, ok := rows.Step(mAt, "", -1); !ok || got != "m2" {
		t.Fatalf("Step(\"\", -1) with disabled last = (%q, %v), want (m2, true)", got, ok)
	}
}

func TestExecutionStepsOverDisabledRows(t *testing.T) {
	models := []composercore.ExecutionModelView{{ID: "a"}, {ID: "b", Disabled: true}, {ID: "c"}, {ID: "d", Disabled: true}}
	at := func(i int) composercore.ExecutionModelView { return models[i] }
	var cat composercore.ExecutionCatalog
	var scope composercore.ExecutionScope
	rows := cat.Project(4, at, scope)
	for _, tc := range []struct {
		from  string
		delta int
		want  string
	}{{"", 2, "c"}, {"", -2, "a"}, {"b", 2, "a"}, {"b", -2, "c"}, {"a", 2, "a"}} {
		if got, ok := rows.Step(at, tc.from, tc.delta); !ok || got != tc.want {
			t.Errorf("step(%q,%d) = %q, want %q", tc.from, tc.delta, got, tc.want)
		}
	}
	models[1].Disabled = false
	rows = cat.Project(3, at, scope)
	provider := func(i int) composercore.ExecutionProviderView {
		return composercore.ExecutionProviderView{ID: models[i].ID}
	}
	for _, delta := range []int{math.MaxInt, math.MinInt} {
		want := models[(4+delta%3)%3].ID
		if got, ok := rows.Step(at, "b", delta); !ok || got != want {
			t.Errorf("model step %d = %q, want %q", delta, got, want)
		}
		if got := scope.StepProvider(3, provider, "b", delta); got != want {
			t.Errorf("provider step %d = %q, want %q", delta, got, want)
		}
	}
}
