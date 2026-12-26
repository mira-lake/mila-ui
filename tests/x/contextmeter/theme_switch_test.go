package contextmeter_test

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/contextmeter"
)

func TestContextColorsTrackThemeSwitchWithExplicitTokens(t *testing.T) {
	snap := contextmeter.ContextSnapshot{
		Used:      contextmeter.ContextAmount{Known: true, Amount: 40000, Text: "40k"},
		Window:    contextmeter.ContextAmount{Known: true, Amount: 100000, Text: "100k"},
		Remaining: contextmeter.ContextAmount{Known: true, Amount: 60000, Text: "60k"},
	}

	testkit.AssertMeterTokenColor(t, func(tokens *theme.Tokens) style.Color {
		return contextmeter.ContextPercentColor(tokens, snap)
	})
}
