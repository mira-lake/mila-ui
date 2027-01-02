package themerecipe

import (
	s "github.com/egoist/mygo/style"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// BadgeAccent resolves a seed that has already passed through the native theme.
func BadgeAccent(tok *theme.Tokens, accent s.Color) theme.Tone {
	if tok == nil {
		return theme.Tone{}
	}
	if accent.A != 0 && (tok.Mode == theme.AppearanceLight || accent != theme.DefaultAccent(tok.Mode, tok.Preset, tok.HighContrast)) {
		return tok.ToneFromSeed(accent)
	}
	return tok.Status.Info
}

func DividerEdge(t *theme.Tokens, hairline bool) s.Color {
	if t == nil {
		return s.Color{}
	}
	if t.HighContrast {
		return t.Border.Base
	}
	if hairline {
		return t.Border.Hairline
	}
	return t.Border.Subtle
}

type EdgePlan struct {
	Width float32
	Color s.Color
}

func DividerFrame(tok *theme.Tokens, edge s.Color) EdgePlan {
	if tok == nil {
		return EdgePlan{}
	}
	if tok.Traits.StrokeElevation {
		return EdgePlan{theme.BorderWidthBase, edge}
	}
	return EdgePlan{Color: s.Transparent}
}

// GroupEdge supplies the same width to layout and overlay borders.
func GroupEdge(tok *theme.Tokens) EdgePlan {
	if tok == nil {
		return EdgePlan{}
	}
	if tok.Traits.StrongBorders {
		return EdgePlan{theme.BorderWidthBase, tok.Border.Base}
	}
	return EdgePlan{}
}

type HintPlan struct {
	Radius     float32
	NativeRing bool
	Ink        s.Color
}

// HintTrigger leaves focus to the row border on compact square triggers.
func HintTrigger(tok *theme.Tokens) HintPlan {
	if tok == nil {
		return HintPlan{}
	}
	plan := HintPlan{Radius: theme.RadiusPill, NativeRing: true, Ink: tok.Text.Muted}
	if tok.Traits.StrokeElevation {
		plan.Radius, plan.NativeRing = tok.Radius.Small, false
	}
	if tok.Traits.FlatRestingSurfaces {
		plan.Ink = tok.Text.Secondary
	}
	return plan
}
