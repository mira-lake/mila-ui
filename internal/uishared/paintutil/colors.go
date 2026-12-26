package paintutil

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// SameTheme compares optional native theme snapshots by value.
func SameTheme(a, b *ui.Theme) bool {
	return a == b || a != nil && b != nil && *a == *b
}

// PaintTokens keeps the component tokens when the painter has no override.
func PaintTokens(base *theme.Tokens, native *ui.Theme) *theme.Tokens {
	if base == nil || native != nil && !SameTheme(native, base.Native) {
		return theme.TokensPtrFor(native)
	}
	return base
}

// PainterTokens preserves the original tokens across the painter's automatic
// dimming and default border adjustments.
func PainterTokens(native *ui.Theme, base *theme.Tokens) *theme.Tokens {
	if MatchesNativeTheme(native, base) {
		return base
	}
	if native != nil && base != nil && SameNativeTheme(base.Native, native, false) && !ui.Current().WindowActive().Peek() {
		return base
	}
	return PaintTokens(base, native)
}

// Color resolves a symbolic color against an optional native theme.
func Color(native *ui.Theme, col s.Color) s.Color {
	if native != nil && col.Themed() {
		return native.Resolve(col)
	}
	return col
}

// TokenColor resolves a color when the caller has only component tokens.
func TokenColor(tok *theme.Tokens, col s.Color) s.Color {
	if tok == nil {
		return col
	}
	return Color(tok.Native, col)
}

// PainterColor prefers the current paint theme for symbolic colors.
func PainterColor(p *ui.Painter, tok *theme.Tokens, col s.Color) s.Color {
	if !col.Themed() {
		return col
	}
	if p != nil {
		if t := p.Theme(); t != nil {
			return t.Resolve(col)
		}
	}
	return TokenColor(tok, col)
}

// SameNativeTheme compares native themes allowing an inactive window's dimmed accent.
func SameNativeTheme(refNative, paintTheme *ui.Theme, winActive bool) bool {
	if refNative == paintTheme {
		return true
	}
	if refNative == nil || paintTheme == nil {
		return false
	}
	if *refNative == *paintTheme {
		return true
	}
	ca, cb := *refNative, *paintTheme
	var unset s.Color
	// Tokens.Native sets DisableAutoDimming = true and fills unset BorderStrong.
	ca.DisableAutoDimming, cb.DisableAutoDimming = false, false
	if !cb.BorderStrong.IsSet() {
		ca.BorderStrong = unset
	}
	if !ca.BorderStrong.IsSet() {
		cb.BorderStrong = unset
	}
	if ca == cb {
		return true
	}
	if winActive || !ca.InactiveAccent.IsSet() {
		return false
	}
	// Match exactly the painter's inactive accent and selection alpha.
	accent := ca.Resolve(ca.InactiveAccent)
	ca.Accent, ca.AccentHover, ca.AccentPressed = accent, accent, accent
	if ca.Selection != cb.Selection {
		selection := theme.WithAlpha8(accent, refNative.Resolve(refNative.Selection).A)
		ca.Selection = selection
	}
	return ca == cb
}

// NativeTokens applies the active accessibility preferences to a native override.
func NativeTokens(t *ui.Theme, prefs ui.Preferences) *theme.Tokens {
	if t == nil {
		return theme.ResolveOptions(theme.AppearanceOptions{
			Mode:         theme.AppearanceLight,
			HighContrast: prefs.HighContrast,
		}, prefs.ReduceTransparency)
	}
	tok := theme.TokensPtrFor(t)
	if prefs.HighContrast && !tok.HighContrast {
		hc := *t
		if hc.FocusRingWidth < 3 {
			hc.FocusRingWidth = 3
		}
		hc.Scrollbar = hc.TextMuted
		tok = theme.TokensPtrFor(&hc)
	}
	if prefs.ReduceTransparency && !tok.ReduceTransparency {
		return opaqueTokens(tok)
	}
	return tok
}

// Keys are immutable native snapshots. Keep their opaque copies alive
// across interleaved paints without retaining windows or caller themes.
var opaqueCache struct {
	entries [4]struct{ base, opaque *theme.Tokens }
	next    int
}

// Precompiled styles are unavailable for this reduced-transparency snapshot.
func opaqueTokens(base *theme.Tokens) *theme.Tokens {
	for _, entry := range opaqueCache.entries {
		if entry.base == base {
			return entry.opaque
		}
	}
	opaque := *base
	opaque.ReduceTransparency = true
	opaque.Surface.Overlay = theme.WithAlpha8(opaque.Surface.Overlay, 255)
	entry := &opaqueCache.entries[opaqueCache.next]
	entry.base, entry.opaque = base, &opaque
	opaqueCache.next = (opaqueCache.next + 1) % len(opaqueCache.entries)
	return &opaque
}

// LiveTokens returns the painted tokens and whether a native override replaced the scoped tokens.
func LiveTokens(p *ui.Painter, tok *theme.Tokens, overrideRaw *ui.Theme, winActive bool) (*theme.Tokens, bool) {
	pt := p.Theme()
	var ref *ui.Theme
	if overrideRaw != nil {
		ref = overrideRaw
	} else if tok != nil {
		ref = tok.Native
	}
	if tok != nil && SameNativeTheme(ref, pt, winActive) {
		return tok, false
	}
	return NativeTokens(pt, p.Preferences()), true
}

// ContrastSwatch shows the backdrop on the left and the composited color on
// the right. The surrounding label supplies the accessible description.
func ContrastSwatch(tokens ui.Reader[*theme.Tokens], colors func(*theme.Tokens) (backdrop, composite, border s.Color)) {
	swatch := ui.Box().Style(s.Width(14), s.Height(14), s.NoShrink(true)).AccessHidden(true)
	type sample struct {
		left, right, edge s.Color
		radius            float32
	}
	read := Bind(func() sample {
		tok := tokens.Get()
		left, right, edge := colors(tok)
		// Match the contrast calculation even when the window dims its accent.
		return sample{TokenColor(tok, left).SRGB(), TokenColor(tok, right).SRGB(), TokenColor(tok, edge), tok.Radius.Control}
	}, swatch)
	swatch.Draw(func(p *ui.Painter, r ui.Rect) {
		current := read()
		p.Clip(r, current.radius, func() {
			half := r
			half.W /= 2
			p.Fill(half, current.left, 0)
			half.X += half.W
			p.Fill(half, current.right, 0)
		})
		p.Border(r, current.edge, 1, current.radius)
	})
}
