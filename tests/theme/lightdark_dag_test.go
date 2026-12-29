package theme_test

import (
	"context"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestLightDarkDAGStamp(t *testing.T) {
	// Each pair references the same subtree twice with different alpha.
	color := s.Hex("#234567")
	for range 27 {
		color = s.LightDark(color, color.Alpha(.5))
	}
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	app.Theme.SurfaceHover = color

	var memo *ui.Memo[*theme.Tokens]
	budget, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()
	testkit.New(t, func() {
		memo = theme.AdoptAppearance(app)
		_ = memo.Peek()
	})
	tok := memo.Peek()
	if !tok.Recipes.ValidFor(tok) {
		t.Fatal("fresh adaptive recipe invalid")
	}
	if budget.Err() != nil {
		t.Fatal("adopting and validating shared adaptive colors exceeded one second")
	}
	changed := *tok
	changed.Surface.Hover = s.LightDark(color.Alpha(.5), color)
	if tok.Recipes.ValidFor(&changed) {
		t.Fatal("distinct adaptive pair kept the old stamp")
	}
}
