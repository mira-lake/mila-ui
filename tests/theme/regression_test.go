package theme_test

import (
	"testing"

	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestRecipesValidForDetectsSuppressShadowsMutation(t *testing.T) {
	tok := *theme.Resolve(theme.AppearanceDark, false)
	if !tok.Recipes.ValidFor(&tok) {
		t.Fatal("resolved Dark tokens unexpectedly reported invalid Recipes")
	}
	tok.Traits.SuppressShadows = !tok.Traits.SuppressShadows
	if tok.Recipes.ValidFor(&tok) {
		t.Fatal("Recipes.ValidFor returned true after mutating tok.Traits.SuppressShadows")
	}
}
