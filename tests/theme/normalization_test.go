package theme_test

import (
	"encoding/json"
	"math"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestFontSnapshotHit(t *testing.T) {
	o := theme.AppearanceOptions{Typography: theme.TypographyOptions{UIFont: "Inter", MonoFont: "Mono", ReadingFont: "Book"}}
	if n := testing.AllocsPerRun(100, func() { theme.ResolveOptions(o, false) }); n != 0 {
		t.Errorf("resident lookup allocated %.0f times", n)
	}
}

func TestNonFiniteSnapshotInputs(t *testing.T) {
	for _, v := range []float32{float32(math.NaN()), float32(math.Inf(1)), float32(math.Inf(-1))} {
		if theme.OuterRadius(theme.RadiusPill, v) != 0 {
			t.Error("invalid pill inset")
		}
		o := theme.AppearanceOptions{Typography: theme.TypographyOptions{BaseSize: v, ReadingSize: v}}
		if _, err := json.Marshal(theme.AppearancePrefsFrom(o)); err != nil {
			t.Error(err)
		}
		if theme.ResolveOptions(o, false) != theme.ResolveOptions(o, false) {
			t.Error("unstable options")
		}
		app := theme.NewAppearance(o)
		app.Theme.Radius = v
		app.Theme.FontSize = v
		p := app.TokensPtr()
		if p != app.TokensPtr() || p.Radius.Control != 0 || p.Native.Radius != 0 {
			t.Error("invalid appearance snapshot")
		}
		if n := theme.TokensPtrFor(app.Theme); n != theme.TokensPtrFor(app.Theme) || n.Radius.Control != 0 {
			t.Error("invalid native snapshot")
		}
	}
}

func TestFrameStyleCache(t *testing.T) {
	tok := theme.Resolve(theme.AppearanceBlack, true)
	if n := testing.AllocsPerRun(100, func() { tok.OLEDFrameStyle(tok.Radius.Panel, theme.OLEDFrameFocus) }); n != 0 {
		t.Errorf("frame allocated %.0f times", n)
	}
}

func TestColorRoleCountLookup(t *testing.T) {
	if n := testing.AllocsPerRun(5, func() { theme.ColorRoleCount() }); n != 0 {
		t.Errorf("role count allocated %.0f times", n)
	}
}

func BenchmarkThemeLookups(b *testing.B) {
	o := theme.AppearanceOptions{Typography: theme.TypographyOptions{UIFont: "Inter", MonoFont: "Mono", ReadingFont: "Book"}}
	tok := theme.Resolve(theme.AppearanceBlack, false)
	b.Run("Fonts", func(b *testing.B) {
		for b.Loop() {
			theme.ResolveOptions(o, false)
		}
	})
	b.Run("Frame", func(b *testing.B) {
		for b.Loop() {
			tok.OLEDFrameStyle(tok.Radius.Card, theme.OLEDFrameFocus)
		}
	})
	b.Run("Tint", func(b *testing.B) {
		for b.Loop() {
			tok.TintTone(tok.Status.Danger, theme.TintAmount(.6))
		}
	})
	b.Run("Seed", func(b *testing.B) {
		for b.Loop() {
			tok.ToneFromSeed(tok.Status.Danger.Mark)
		}
	})
}

func TestScrollbarSnapshotInputs(t *testing.T) {
	for _, tc := range []struct {
		name  string
		field func(*ui.ScrollbarStyle) *float32
	}{
		{"TrackWidth", func(s *ui.ScrollbarStyle) *float32 { return &s.TrackWidth }},
		{"ThumbWidth", func(s *ui.ScrollbarStyle) *float32 { return &s.ThumbWidth }},
		{"Radius", func(s *ui.ScrollbarStyle) *float32 { return &s.Radius }},
		{"MinLength", func(s *ui.ScrollbarStyle) *float32 { return &s.MinLength }},
		{"MaxLengthRatio", func(s *ui.ScrollbarStyle) *float32 { return &s.MaxLengthRatio }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			app := theme.NewAppearance(theme.AppearanceOptions{})
			field := tc.field(&app.Theme.ScrollbarStyle)
			*field = 0
			want := theme.TokensPtrFor(app.Theme)
			for _, v := range []float32{float32(math.NaN()), float32(math.Inf(1)), float32(math.Inf(-1))} {
				*field = v
				got := theme.TokensPtrFor(app.Theme)
				if got != want || got != theme.TokensPtrFor(app.Theme) || *tc.field(&got.Native.ScrollbarStyle) != 0 {
					t.Errorf("unstable native snapshot for %v", v)
				}
				snap := app.TokensPtr()
				if snap != app.TokensPtr() || *tc.field(&snap.Native.ScrollbarStyle) != 0 {
					t.Errorf("invalid appearance snapshot for %v", v)
				}
			}
		})
	}
}

func fontVariants() []theme.AppearanceOptions {
	options := make([]theme.AppearanceOptions, 17)
	for i := range options {
		options[i].Typography.UIFont = "Inter" + strings.Repeat(" ", i)
	}
	return options
}

func TestFontWhitespaceSnapshotHit(t *testing.T) {
	options := fontVariants()
	first := theme.ResolveOptions(options[0], false)
	if n := testing.AllocsPerRun(50, func() {
		for _, o := range options {
			if theme.ResolveOptions(o, false) != first {
				t.Fatal("equivalent fonts missed snapshot")
			}
		}
	}); n != 0 {
		t.Errorf("allocated %.0f times per round", n)
	}
}

func BenchmarkFontWhitespace(b *testing.B) {
	options := fontVariants()
	b.ReportAllocs()
	for b.Loop() {
		for _, o := range options {
			theme.ResolveOptions(o, false)
		}
	}
}

func TestInvalidStrokeWidth(t *testing.T) {
	for _, width := range []float32{float32(math.NaN()), float32(math.Inf(1))} {
		if theme.InsideStrokeStyle(width, s.Hex("#ffffff")) != (s.Attr{}) {
			t.Errorf("accepted width %v", width)
		}
		tok := *theme.Resolve(theme.AppearanceBlack, false)
		tok.Focus.CompactWidth, tok.Focus.Width = width, width
		h := testkit.New(t, func() {
			ui.ButtonBase().Label("Compact").FocusRing(false).Style(s.Size(80, 24), tok.CompactControlStyle(false, false))
		}, testkit.WithSize(80, 24), testkit.WithMode(theme.AppearanceBlack))
		h.Key(0, ui.KeyTab)
		h.Frame()
		if !h.Focused("Compact") || h.Image().RGBAAt(40, 0) != rgbaOf(tok.Focus.Ring) || h.Image().RGBAAt(40, 1) == rgbaOf(tok.Focus.Ring) {
			t.Errorf("invalid compact width %v did not fall back to one pixel", width)
		}
	}
}
