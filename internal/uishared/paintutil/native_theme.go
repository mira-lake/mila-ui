package paintutil

import (
	"math"
	"weak"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// MatchesNativeTheme compares the colors as seen by the painter, allowing
// the SDK to adjust dimming and inherit an unspecified strong border.
func MatchesNativeTheme(pt *ui.Theme, tok *theme.Tokens) bool {
	if pt == nil || tok == nil || tok.Native == nil {
		return false
	}
	return SameNativeTheme(tok.Native, pt, true)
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
	window   weak.Pointer[ui.Context]
}

// Get subscribes to the active theme.
func (r ScopedTokens) Get() *theme.Tokens {
	if r.Override != nil {
		if native := r.Override.Get(); native != nil {
			if c := r.window.Value(); c != nil {
				return NativeTokens(native, c.Preferences())
			}
			return theme.TokensPtrFor(native)
		}
	}
	return r.Base.Get()
}

// Peek samples the active theme without subscribing.
func (r ScopedTokens) Peek() *theme.Tokens {
	if r.Override != nil {
		if native := r.Override.Peek(); native != nil {
			if c := r.window.Value(); c != nil {
				var prefs ui.Preferences
				readers.Untrack(func() { prefs = c.Preferences() })
				return NativeTokens(native, prefs)
			}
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
	if base != nil && SameNativeTheme(base.Native, native, active) {
		return base
	}
	return PaintTokens(base, native)
}

// WithPreferences applies contrast and transparency preferences to native
// overrides. The base palette already accounts for the host preferences.
func (r ScopedTokens) WithPreferences(c *ui.Context) ui.Reader[*theme.Tokens] {
	r.window = weak.Make(c)
	return ui.NewMemo(func() *theme.Tokens { return r.Get() })
}

func stampMix(h, v uint64) uint64 {
	h ^= v
	return h * 1099511628211
}

func stampFloat(h uint64, f float32) uint64 {
	return stampMix(h, uint64(math.Float32bits(f)))
}

func stampColor(h uint64, c s.Color) uint64 {
	return stampColorAt(h, c, 0)
}

func stampColorAt(h uint64, c s.Color, depth int) uint64 {
	v := uint64(c.R) | uint64(c.G)<<8 | uint64(c.B)<<16 | uint64(c.A)<<24 | uint64(c.Token())<<32
	if c.IsSet() {
		v |= 1 << 40
	}
	h = stampMix(h, v)
	if c.Themed() && c.Token() == 0 {
		if light, dark, ok := c.Pair(); ok {
			// Theme.Resolve stops following themed children after depth
			// eight. Shared pairs can otherwise expand exponentially.
			if depth > 8 {
				return stampMix(h, 1<<41)
			}
			return stampColorAt(stampColorAt(h, light, depth+1), dark, depth+1)
		}
	}
	if r, g, b, ok := c.Wide(); ok {
		return stampFloat(stampFloat(stampFloat(h, r), g), b)
	}
	return h
}

func stampString(h uint64, str string) uint64 {
	h = stampMix(h, uint64(len(str)))
	for i := 0; i < len(str); i++ {
		h = stampMix(h, uint64(str[i]))
	}
	return h
}

func stampColors(h uint64, colors []s.Color) uint64 {
	for i := range colors {
		h = stampColor(h, colors[i])
	}
	return h
}

func stampFloats(h uint64, values []float32) uint64 {
	for i := range values {
		h = stampFloat(h, values[i])
	}
	return h
}

func stampTone(h uint64, t theme.Tone) uint64 {
	return stampColors(h, []s.Color{
		t.Text, t.Mark,
		t.Surface, t.SurfaceHover, t.SurfacePressed,
		t.Border,
		t.Fill, t.FillHover, t.FillPressed, t.OnFill,
	})
}

func stampTones(h uint64, tones []theme.Tone) uint64 {
	for i := range tones {
		h = stampTone(h, tones[i])
	}
	return h
}

func stampShadows(h uint64, shadows []theme.ShadowSpec) uint64 {
	for i := range shadows {
		sh := shadows[i]
		h = stampFloats(h, []float32{sh.X, sh.Y, sh.Blur, sh.Spread})
		h = stampColor(h, sh.Color)
	}
	return h
}

// TokenStamp returns a deterministic nonzero fingerprint of tok's visual
// identity (0 for nil), letting retained watchers detect theme changes without
// pinning *theme.Tokens pointers across theme switches.
func TokenStamp(tok *theme.Tokens) uint64 {
	if tok == nil {
		return 0
	}
	var h uint64 = 14695981039346656037
	h = stampString(h, string(tok.Mode))
	h = stampString(h, string(tok.Preset))
	h = stampString(h, string(tok.SyntaxScheme))
	if tok.DefaultTint.IsSet() {
		h = stampMix(h, 1)
		h = stampFloat(h, tok.DefaultTint.Amount(0))
	} else {
		h = stampMix(h, 0)
	}
	h = stampMix(h, uint64(tok.PanelMaterial)+16)
	h = stampAppearance(h, tok)
	h = stampMix(h, uint64(tok.Radius.Style))
	h = stampString(h, tok.Typography.UIFont)
	h = stampString(h, tok.Typography.MonoFont)
	h = stampString(h, tok.Typography.ReadingFont)
	h = stampFloats(h, []float32{
		tok.Radius.Micro, tok.Radius.Control, tok.Radius.Card, tok.Radius.Panel, tok.Radius.Small, tok.Radius.Pill,
		tok.Typography.ReadingSize, tok.Typography.Body, tok.Typography.Label, tok.Typography.Caption, tok.Typography.Micro,
		tok.Typography.Subheading, tok.Typography.Section, tok.Typography.Heading, tok.Typography.Title, tok.Typography.Display,
		tok.Focus.Width, tok.Focus.Offset, tok.Focus.CompactWidth,
	})
	h = stampColors(h, []s.Color{
		tok.Surface.Canvas, tok.Surface.Subtle, tok.Surface.Base, tok.Surface.Inset,
		tok.Surface.Raised, tok.Surface.Hover, tok.Surface.Pressed, tok.Surface.Overlay,
		tok.Surface.Scrim, tok.Surface.ScrimSubtle, tok.Surface.Inverse, tok.Surface.Well,
		tok.Surface.WellHighlight, tok.Surface.Card, tok.Surface.ActivePill, tok.Surface.OverlayOpaque,
		tok.Border.Hairline, tok.Border.Subtle, tok.Border.Base, tok.Border.Control,
		tok.Border.Strong, tok.Border.Floating, tok.Border.Frame, tok.Border.FrameHover,
		tok.Border.FrameFocus, tok.Border.Separator, tok.Border.Quiet, tok.Border.ControlInset,
		tok.Border.TopHighlight,
		tok.Text.Primary, tok.Text.Secondary, tok.Text.Tertiary, tok.Text.Muted,
		tok.Text.Faint, tok.Text.OnAccent, tok.Text.OnInverse, tok.Text.OnDestructive,
		tok.Disabled.Text, tok.Disabled.Icon, tok.Disabled.Surface, tok.Disabled.Border,
		tok.Brand.Primary, tok.Brand.Surface, tok.Brand.Border, tok.Brand.Text,
		tok.Action.Primary, tok.Action.PrimaryHover, tok.Action.PrimaryPressed,
		tok.Action.PrimaryBorder, tok.Action.PrimaryBorderHover, tok.Action.PrimaryBorderPressed,
		tok.Action.OnPrimary, tok.Action.InlineText, tok.Action.InlineHover,
		tok.Action.Secondary, tok.Action.SecondaryHover, tok.Action.SecondaryPressed,
		tok.Action.SecondaryBorder, tok.Action.SecondaryBorderHover, tok.Action.SecondaryBorderPressed,
		tok.Action.OnSecondary, tok.Action.GhostHover, tok.Action.GhostPressed,
		tok.Action.GhostBorderHover, tok.Action.GhostBorderPressed, tok.Action.OnGhost,
		tok.Action.DangerSurface, tok.Action.DangerSurfaceHover, tok.Action.DangerSurfacePressed,
		tok.Action.DangerBorder, tok.Action.DangerText, tok.Action.DangerFill, tok.Action.OnDangerFill,
		tok.Focus.Ring, tok.Focus.Halo, tok.Focus.InvalidRing, tok.Focus.InvalidHalo,
		tok.Selection.TextSurface, tok.Selection.Surface, tok.Selection.SurfaceHover, tok.Selection.SurfacePressed,
		tok.Selection.Border, tok.Selection.Mark, tok.Selection.Text, tok.Selection.Track,
		tok.Selection.Outline, tok.Selection.MatchSurface, tok.Selection.ControlFill, tok.Selection.ControlInk,
		tok.Progress.Active, tok.Progress.ActiveDim, tok.Progress.Complete, tok.Progress.Track,
		tok.Chart.Axis, tok.Chart.Grid, tok.Chart.Cursor, tok.Chart.Baseline, tok.Chart.Live, tok.Chart.Threshold,
		tok.Diff.AddedText, tok.Diff.AddedSurface, tok.Diff.DeletedText, tok.Diff.DeletedSurface,
		tok.Diff.ModifiedText, tok.Diff.ModifiedSurface,
	})
	h = stampColors(h, tok.Chart.Series[:])
	h = stampTones(h, []theme.Tone{
		tok.Status.Neutral, tok.Status.Info, tok.Status.Success, tok.Status.Warning, tok.Status.Danger,
		tok.Accent.Brand, tok.Accent.Blue, tok.Accent.Indigo, tok.Accent.Purple,
		tok.Accent.Teal, tok.Accent.Green, tok.Accent.Amber, tok.Accent.Rose,
	})
	h = stampShadows(h, []theme.ShadowSpec{
		tok.Shadow.None, tok.Shadow.Subtle, tok.Shadow.Card,
		tok.Shadow.Floating, tok.Shadow.Modal, tok.Shadow.LightSubtle,
	})
	if n := tok.Native; n != nil {
		h = stampMix(h, 1)
		bar := n.ScrollbarStyle
		var nativeFlags uint64
		if n.Dark {
			nativeFlags |= 1
		}
		if n.DisableAutoDimming {
			nativeFlags |= 2
		}
		if bar.Square {
			nativeFlags |= 4
		}
		if bar.Flush {
			nativeFlags |= 8
		}
		h = stampMix(h, nativeFlags)
		h = stampColors(h, []s.Color{
			n.Background, n.Surface, n.Text, n.TextMuted,
			n.SurfaceHover, n.SurfacePressed, n.AccentHover, n.AccentPressed, n.AccentText,
			n.Success, n.Warning, n.Danger, n.Selection, n.Scrollbar, n.Inverse, n.InverseText,
			n.Border, n.BorderStrong, n.Accent, n.InactiveAccent, n.Focus, n.MenuHighlight, n.MenuHighlightText,
			bar.Track, bar.Thumb, bar.Hover, bar.Active,
		})
		h = stampFloats(h, []float32{
			n.FocusRingWidth, n.FocusRingOffset, n.Radius, n.FontSize, n.Spacing, n.DisabledOpacity, n.ScrollbarWidth,
			bar.TrackWidth, bar.ThumbWidth, bar.Radius, bar.MinLength, bar.MaxLengthRatio,
		})
		h = stampString(h, n.Font)
	}
	return h | 1
}

func stampAppearance(h uint64, tok *theme.Tokens) uint64 {
	var flags uint64
	if tok.HighContrast {
		flags |= 1 << 0
	}
	if tok.ReduceTransparency {
		flags |= 1 << 1
	}
	if tok.ReduceMotion {
		flags |= 1 << 2
	}
	if tok.Traits.FlatRestingSurfaces {
		flags |= 1 << 3
	}
	if tok.Traits.StrongBorders {
		flags |= 1 << 4
	}
	if tok.Traits.StrokeElevation {
		flags |= 1 << 5
	}
	if tok.Traits.OpaqueFloating {
		flags |= 1 << 6
	}
	if tok.Traits.SuppressShadows {
		flags |= 1 << 7
	}
	if tok.Traits.FocusHalo {
		flags |= 1 << 8
	}
	return stampMix(h, flags)
}
