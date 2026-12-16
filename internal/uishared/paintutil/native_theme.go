package paintutil

import (
	"math"

	s "github.com/egoist/mygo/style"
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

func stampMix(h, v uint64) uint64 {
	h ^= v
	return h * 1099511628211
}

func stampFloat(h uint64, f float32) uint64 {
	return stampMix(h, uint64(math.Float32bits(f)))
}

func stampColor(h uint64, c s.Color) uint64 {
	return stampMix(h, uint64(c.R)|uint64(c.G)<<8|uint64(c.B)<<16|uint64(c.A)<<24)
}

func stampString(h uint64, str string) uint64 {
	h = stampMix(h, uint64(len(str)))
	for i := 0; i < len(str); i++ {
		h = stampMix(h, uint64(str[i]))
	}
	return h
}

func stampTone(h uint64, t theme.Tone) uint64 {
	h = stampColor(h, t.Text)
	h = stampColor(h, t.Mark)
	h = stampColor(h, t.Surface)
	h = stampColor(h, t.SurfaceHover)
	h = stampColor(h, t.SurfacePressed)
	h = stampColor(h, t.Border)
	h = stampColor(h, t.Fill)
	h = stampColor(h, t.FillHover)
	h = stampColor(h, t.FillPressed)
	h = stampColor(h, t.OnFill)
	return h
}

func stampShadow(h uint64, sh theme.ShadowSpec) uint64 {
	h = stampFloat(h, sh.X)
	h = stampFloat(h, sh.Y)
	h = stampFloat(h, sh.Blur)
	h = stampFloat(h, sh.Spread)
	return stampColor(h, sh.Color)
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
	h = stampMix(h, flags)
	h = stampMix(h, uint64(tok.Radius.Style))
	h = stampFloat(h, tok.Radius.Micro)
	h = stampFloat(h, tok.Radius.Control)
	h = stampFloat(h, tok.Radius.Card)
	h = stampFloat(h, tok.Radius.Panel)
	h = stampFloat(h, tok.Radius.Small)
	h = stampFloat(h, tok.Radius.Pill)
	h = stampString(h, tok.Typography.UIFont)
	h = stampString(h, tok.Typography.MonoFont)
	h = stampString(h, tok.Typography.ReadingFont)
	h = stampFloat(h, tok.Typography.ReadingSize)
	h = stampFloat(h, tok.Typography.Body)
	h = stampFloat(h, tok.Typography.Label)
	h = stampFloat(h, tok.Typography.Caption)
	h = stampFloat(h, tok.Typography.Micro)
	h = stampFloat(h, tok.Typography.Subheading)
	h = stampFloat(h, tok.Typography.Section)
	h = stampFloat(h, tok.Typography.Heading)
	h = stampFloat(h, tok.Typography.Title)
	h = stampFloat(h, tok.Typography.Display)
	h = stampColor(h, tok.Surface.Canvas)
	h = stampColor(h, tok.Surface.Subtle)
	h = stampColor(h, tok.Surface.Base)
	h = stampColor(h, tok.Surface.Inset)
	h = stampColor(h, tok.Surface.Raised)
	h = stampColor(h, tok.Surface.Hover)
	h = stampColor(h, tok.Surface.Pressed)
	h = stampColor(h, tok.Surface.Overlay)
	h = stampColor(h, tok.Surface.Scrim)
	h = stampColor(h, tok.Surface.ScrimSubtle)
	h = stampColor(h, tok.Surface.Inverse)
	h = stampColor(h, tok.Surface.Well)
	h = stampColor(h, tok.Surface.WellHighlight)
	h = stampColor(h, tok.Surface.Card)
	h = stampColor(h, tok.Surface.ActivePill)
	h = stampColor(h, tok.Surface.OverlayOpaque)
	h = stampColor(h, tok.Border.Hairline)
	h = stampColor(h, tok.Border.Subtle)
	h = stampColor(h, tok.Border.Base)
	h = stampColor(h, tok.Border.Control)
	h = stampColor(h, tok.Border.Strong)
	h = stampColor(h, tok.Border.Floating)
	h = stampColor(h, tok.Border.Frame)
	h = stampColor(h, tok.Border.FrameHover)
	h = stampColor(h, tok.Border.FrameFocus)
	h = stampColor(h, tok.Border.Separator)
	h = stampColor(h, tok.Border.Quiet)
	h = stampColor(h, tok.Border.ControlInset)
	h = stampColor(h, tok.Border.TopHighlight)
	h = stampColor(h, tok.Text.Primary)
	h = stampColor(h, tok.Text.Secondary)
	h = stampColor(h, tok.Text.Tertiary)
	h = stampColor(h, tok.Text.Muted)
	h = stampColor(h, tok.Text.Faint)
	h = stampColor(h, tok.Text.OnAccent)
	h = stampColor(h, tok.Text.OnInverse)
	h = stampColor(h, tok.Text.OnDestructive)
	h = stampColor(h, tok.Disabled.Text)
	h = stampColor(h, tok.Disabled.Icon)
	h = stampColor(h, tok.Disabled.Surface)
	h = stampColor(h, tok.Disabled.Border)
	h = stampColor(h, tok.Brand.Primary)
	h = stampColor(h, tok.Brand.Surface)
	h = stampColor(h, tok.Brand.Border)
	h = stampColor(h, tok.Brand.Text)
	h = stampColor(h, tok.Action.Primary)
	h = stampColor(h, tok.Action.PrimaryHover)
	h = stampColor(h, tok.Action.PrimaryPressed)
	h = stampColor(h, tok.Action.PrimaryBorder)
	h = stampColor(h, tok.Action.PrimaryBorderHover)
	h = stampColor(h, tok.Action.PrimaryBorderPressed)
	h = stampColor(h, tok.Action.OnPrimary)
	h = stampColor(h, tok.Action.InlineText)
	h = stampColor(h, tok.Action.InlineHover)
	h = stampColor(h, tok.Action.Secondary)
	h = stampColor(h, tok.Action.SecondaryHover)
	h = stampColor(h, tok.Action.SecondaryPressed)
	h = stampColor(h, tok.Action.SecondaryBorder)
	h = stampColor(h, tok.Action.SecondaryBorderHover)
	h = stampColor(h, tok.Action.SecondaryBorderPressed)
	h = stampColor(h, tok.Action.OnSecondary)
	h = stampColor(h, tok.Action.GhostHover)
	h = stampColor(h, tok.Action.GhostPressed)
	h = stampColor(h, tok.Action.GhostBorderHover)
	h = stampColor(h, tok.Action.GhostBorderPressed)
	h = stampColor(h, tok.Action.OnGhost)
	h = stampColor(h, tok.Action.DangerSurface)
	h = stampColor(h, tok.Action.DangerSurfaceHover)
	h = stampColor(h, tok.Action.DangerSurfacePressed)
	h = stampColor(h, tok.Action.DangerBorder)
	h = stampColor(h, tok.Action.DangerText)
	h = stampColor(h, tok.Action.DangerFill)
	h = stampColor(h, tok.Action.OnDangerFill)
	h = stampTone(h, tok.Status.Neutral)
	h = stampTone(h, tok.Status.Info)
	h = stampTone(h, tok.Status.Success)
	h = stampTone(h, tok.Status.Warning)
	h = stampTone(h, tok.Status.Danger)
	h = stampTone(h, tok.Accent.Brand)
	h = stampTone(h, tok.Accent.Blue)
	h = stampTone(h, tok.Accent.Indigo)
	h = stampTone(h, tok.Accent.Purple)
	h = stampTone(h, tok.Accent.Teal)
	h = stampTone(h, tok.Accent.Green)
	h = stampTone(h, tok.Accent.Amber)
	h = stampTone(h, tok.Accent.Rose)
	h = stampColor(h, tok.Focus.Ring)
	h = stampColor(h, tok.Focus.Halo)
	h = stampColor(h, tok.Focus.InvalidRing)
	h = stampColor(h, tok.Focus.InvalidHalo)
	h = stampFloat(h, tok.Focus.Width)
	h = stampFloat(h, tok.Focus.Offset)
	h = stampFloat(h, tok.Focus.CompactWidth)
	h = stampColor(h, tok.Selection.TextSurface)
	h = stampColor(h, tok.Selection.Surface)
	h = stampColor(h, tok.Selection.SurfaceHover)
	h = stampColor(h, tok.Selection.SurfacePressed)
	h = stampColor(h, tok.Selection.Border)
	h = stampColor(h, tok.Selection.Mark)
	h = stampColor(h, tok.Selection.Text)
	h = stampColor(h, tok.Selection.Track)
	h = stampColor(h, tok.Selection.Outline)
	h = stampColor(h, tok.Selection.MatchSurface)
	h = stampColor(h, tok.Selection.ControlFill)
	h = stampColor(h, tok.Selection.ControlInk)
	h = stampShadow(h, tok.Shadow.None)
	h = stampShadow(h, tok.Shadow.Subtle)
	h = stampShadow(h, tok.Shadow.Card)
	h = stampShadow(h, tok.Shadow.Floating)
	h = stampShadow(h, tok.Shadow.Modal)
	h = stampShadow(h, tok.Shadow.LightSubtle)
	h = stampColor(h, tok.Progress.Active)
	h = stampColor(h, tok.Progress.ActiveDim)
	h = stampColor(h, tok.Progress.Complete)
	h = stampColor(h, tok.Progress.Track)
	h = stampColor(h, tok.Chart.Axis)
	h = stampColor(h, tok.Chart.Grid)
	h = stampColor(h, tok.Chart.Cursor)
	h = stampColor(h, tok.Chart.Baseline)
	h = stampColor(h, tok.Chart.Live)
	h = stampColor(h, tok.Chart.Threshold)
	for i := range tok.Chart.Series {
		h = stampColor(h, tok.Chart.Series[i])
	}
	h = stampColor(h, tok.Diff.AddedText)
	h = stampColor(h, tok.Diff.AddedSurface)
	h = stampColor(h, tok.Diff.DeletedText)
	h = stampColor(h, tok.Diff.DeletedSurface)
	h = stampColor(h, tok.Diff.ModifiedText)
	h = stampColor(h, tok.Diff.ModifiedSurface)
	if n := tok.Native; n != nil {
		h = stampMix(h, 1)
		if n.Dark {
			h = stampMix(h, 2)
		}
		h = stampColor(h, n.Background)
		h = stampColor(h, n.Surface)
		h = stampColor(h, n.Text)
		h = stampColor(h, n.TextMuted)
		h = stampColor(h, n.Border)
		h = stampColor(h, n.BorderStrong)
		h = stampColor(h, n.Accent)
		h = stampColor(h, n.InactiveAccent)
		h = stampColor(h, n.Focus)
		h = stampFloat(h, n.FocusRingWidth)
		h = stampFloat(h, n.Radius)
		h = stampFloat(h, n.FontSize)
		h = stampString(h, n.Font)
	}
	return h | 1
}
