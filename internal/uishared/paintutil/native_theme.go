package paintutil

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// MatchesNativeTheme compares the colors as seen by the painter, allowing
// the SDK to adjust dimming and inherit an unspecified strong border.
func MatchesNativeTheme(pt *ui.Theme, tok *theme.Tokens) bool {
	if pt == nil || tok == nil || tok.Native == nil {
		return false
	}
	a, b := *pt, *tok.Native
	a.DisableAutoDimming = b.DisableAutoDimming
	if !a.BorderStrong.IsSet() {
		a.BorderStrong = b.BorderStrong
	}
	return a == b
}

// InitialThemeOverride captures a distinct native subtree theme before the
// first paint. Later paints update the probe as the subtree changes.
func InitialThemeOverride(base *theme.Tokens) *ui.Theme {
	native := ui.Untrack(ui.Current().Theme)
	if native == nil || MatchesNativeTheme(native, base) {
		return nil
	}
	snapshot := *native
	return &snapshot
}
