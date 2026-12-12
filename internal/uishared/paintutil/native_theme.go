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

// subtreeTheme samples the current native scope without subscribing the caller.
func subtreeTheme() *ui.Theme { return ui.Untrack(ui.Current().Theme) }

// InitialThemeOverride captures a distinct native subtree theme before the
// first paint. Later paints update the probe as the subtree changes.
func InitialThemeOverride(base *theme.Tokens) *ui.Theme {
	native := subtreeTheme()
	if native == nil || MatchesNativeTheme(native, base) {
		return nil
	}
	snapshot := *native
	return &snapshot
}

// ScopedTokens reads the nearest native override, falling back to Base.
// While an override is active, changes to Base do not invalidate the reader.
type ScopedTokens struct {
	Base     ui.Reader[*theme.Tokens]
	Override *ui.Signal[*ui.Theme]
}

// Get subscribes to the active theme.
func (r ScopedTokens) Get() *theme.Tokens {
	if r.Override != nil {
		if native := r.Override.Get(); native != nil {
			return theme.TokensPtrFor(native)
		}
	}
	return r.Base.Get()
}

// Peek samples the active theme without subscribing.
func (r ScopedTokens) Peek() *theme.Tokens {
	if r.Override != nil {
		if native := r.Override.Peek(); native != nil {
			return theme.TokensPtrFor(native)
		}
	}
	return r.Base.Peek()
}
