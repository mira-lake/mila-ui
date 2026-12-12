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

// NativeSpace resolves spacing units even before a native theme is available.
func NativeSpace(tok *theme.Tokens, n float32) float32 {
	if tok != nil && tok.Native != nil {
		return tok.Native.Space(n)
	}
	return n * 4
}

// WindowTokens preserves the active palette through window dimming.
func WindowTokens(p *ui.Painter, base *theme.Tokens, active bool) *theme.Tokens {
	native := p.Theme()
	if !active && native != nil && base != nil && base.Native != nil {
		b := base.Native
		if native.Dark == b.Dark && native.Background == b.Background &&
			native.Surface == b.Surface && native.Text == b.Text &&
			native.Border == b.Border && native.InactiveAccent == b.InactiveAccent {
			return base
		}
	}
	return PaintTokens(base, native)
}

// WithPreferences applies contrast and transparency preferences to native
// overrides. The base palette already accounts for the host preferences.
func (r ScopedTokens) WithPreferences(c *ui.Context) ui.Reader[*theme.Tokens] {
	return ui.NewMemo(func() *theme.Tokens {
		var nt *ui.Theme
		if r.Override != nil {
			nt = r.Override.Get()
		}
		if nt == nil {
			return r.Base.Get()
		}
		prefs := c.Preferences()
		tok := theme.TokensFor(nt)
		if prefs.HighContrast && !tok.HighContrast {
			cp := *nt
			hc := theme.NewAppearance(theme.AppearanceOptions{Mode: tok.Mode, HighContrast: true}).Theme
			cp.Border = hc.Border
			cp.Focus = hc.Focus
			tok = theme.TokensFor(&cp)
		}
		if prefs.ReduceTransparency {
			tok.ReduceTransparency = true
		}
		return &tok
	})
}
