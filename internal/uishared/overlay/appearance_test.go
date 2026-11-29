package overlay

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestMatchThemeUsesWindowIdentity(t *testing.T) {
	host := ui.LightTheme()
	copy := *host
	for _, tc := range []struct {
		theme *ui.Theme
		want  ThemeMatch
	}{{host, WindowTheme}, {nil, MaterialOnly}, {&copy, ForeignTheme}} {
		if got := MatchTheme(host, tc.theme); got != tc.want {
			t.Errorf("theme classification = %v, want %v", got, tc.want)
		}
	}
}
