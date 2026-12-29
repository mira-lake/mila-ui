package settings_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/settings"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestSegmentedTrackFollowsSettingsCard(t *testing.T) {
	tone := ui.NewSignal(settings.ToneNeutral)
	disabled := ui.NewSignal(false)
	visible := ui.NewSignal(false)
	var page, flat, grouped ui.Element
	control := func(recessed bool) ui.Element {
		return segmented.Segmented(ui.NewSignal("a"), []segmented.SegmentOption{
			{ID: "a", Label: "One"}, {ID: "b", Label: "Two"},
		}, segmented.Options{Recessed: recessed})
	}
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Background(theme.Color(func(tok *theme.Tokens) s.Color { return tok.Surface.Canvas }))).Children(func() {
			page = control(false)
			settings.Section(settings.SectionOptions{Surface: settings.SurfaceFlat}, func(sc *settings.Scope) {
				sc.Row(settings.RowOptions{Title: prop.Str("Flat")}, func() { flat = control(true) })
			})
			settings.Section(settings.SectionOptions{Tone: tone.Get}, func(sc *settings.Scope) {
				sc.Row(settings.RowOptions{Title: prop.Str("Grouped")}, func() {
					ui.Show(visible, func() { grouped = control(true) })
				}).Disabled(disabled)
			})
		})
	}, testkit.WithSize(520, 300), testkit.WithAppearanceOptions(theme.AppearanceOptions{}), testkit.WithReduceMotion(true))
	visible.Set(true)
	h.SettleFrames(2)
	sample := func(el ui.Element) (card, track, face s.Color) {
		r := el.Bounds()
		if r.W < 50 || r.H < 16 {
			t.Fatalf("invalid control bounds %v", r)
		}
		img := h.Image()
		pixel := func(x float32) s.Color {
			p := img.RGBAAt(int(x), int(r.Y+8))
			return s.RGB(p.R, p.G, p.B)
		}
		return pixel(200), pixel(r.X + r.W*.75), pixel(r.X + r.W*.25)
	}
	for _, opts := range []theme.AppearanceOptions{
		{Mode: theme.AppearanceLight},
		{Mode: theme.AppearanceDark},
		{Mode: theme.AppearanceDark, DarkPreset: theme.PresetMidnightSlate},
		{Mode: theme.AppearanceLight, LightPreset: theme.PresetMistSlate},
		{Mode: theme.AppearanceLight, HighContrast: true},
		{Mode: theme.AppearanceDark, HighContrast: true},
		{Mode: theme.AppearanceBlack},
		{Mode: theme.AppearanceBlack, HighContrast: true},
	} {
		h.SetAppearanceOptions(opts)
		tok := h.Tokens().Peek()
		_, defaultTrack, defaultFace := sample(page)
		if defaultTrack != tok.Surface.Base || defaultFace != theme.Composite(tok.Selection.Surface, defaultTrack) {
			t.Fatalf("%s page: track %v face %v", opts.Mode, defaultTrack, defaultFace)
		}
		canvas, flatTrack, _ := sample(flat)
		if opts.Mode != theme.AppearanceBlack && theme.RelativeLuminance(flatTrack) >= theme.RelativeLuminance(canvas) {
			t.Errorf("%s flat track %v on %v", opts.Mode, flatTrack, canvas)
		}
		var neutralTrack s.Color
		for _, tt := range []settings.Tone{settings.ToneNeutral, settings.ToneAccent, settings.ToneWarning, settings.ToneDanger} {
			tone.Set(tt)
			h.Frame()
			card, track, face := sample(grouped)
			r := grouped.Bounds()
			h.MoveTo(ui.Point{X: 200, Y: r.Y + r.H/2})
			h.Frame()
			hover, overTrack, overFace := sample(grouped)
			h.MoveTo(ui.Point{X: 4, Y: 290})
			disabled.Set(true)
			h.Frame()
			_, disabledTrack, disabledFace := sample(grouped)
			disabled.Set(false)
			h.Frame()
			if tt == settings.ToneNeutral {
				neutralTrack = track
			}
			if hover == card || overFace != face || disabledTrack != track || disabledFace != theme.Composite(tok.Disabled.Surface, neutralTrack) {
				t.Errorf("%s tone %d: card %v hover %v track %v hover track %v disabled %v face %v", opts.Mode, tt, card, hover, track, overTrack, disabledTrack, disabledFace)
			}
			if face != theme.Composite(tok.Selection.Surface, neutralTrack) {
				t.Errorf("%s tone %d: face %v does not follow track %v", opts.Mode, tt, face, track)
			}
			if opts.Mode == theme.AppearanceBlack {
				if track != tok.Surface.Base || overTrack != track {
					t.Errorf("black track changed to %v", track)
				}
				continue
			}
			if theme.RelativeLuminance(track) >= theme.RelativeLuminance(card) ||
				theme.RelativeLuminance(overTrack) >= theme.RelativeLuminance(hover) ||
				min(theme.ContrastRatio(track, card), theme.ContrastRatio(overTrack, hover)) < 1.08 {
				t.Errorf("%s tone %d: track %v needs separation from card %v and hover %v", opts.Mode, tt, track, card, hover)
			}
			if min(theme.ContrastRatio(tok.Text.Secondary, track), theme.ContrastRatio(tok.Text.Secondary, overTrack),
				theme.ContrastRatio(tok.Text.Primary, face)) < theme.ContrastNormalText {
				t.Errorf("%s tone %d: insufficient label contrast", opts.Mode, tt)
			}
		}
	}
}

func TestRecessedTrackUsesCurrentNativeTheme(t *testing.T) {
	native := ui.NewSignal(theme.Theme(false))
	var group ui.Element
	h := testkit.New(t, func() {
		ui.Themed(native).Style(s.Background(s.Palette.Surface)).Children(func() {
			group = segmented.Segmented(ui.NewSignal("a"), []segmented.SegmentOption{
				{ID: "a", Label: "One"}, {ID: "b", Label: "Two"},
			}, segmented.Options{Recessed: true})
		})
	}, testkit.WithSize(360, 100))
	for _, dark := range []bool{true, false, true} {
		next := theme.Theme(dark)
		native.Set(next)
		h.Frame()
		r := group.Bounds()
		img := h.Image()
		c := img.RGBAAt(int(r.X+r.W*.75), int(r.Y+8))
		track := s.RGB(c.R, c.G, c.B)
		ratio := theme.ContrastRatio(track, next.Surface)
		if theme.RelativeLuminance(track) >= theme.RelativeLuminance(next.Surface) || ratio < 1.08 || ratio > 1.25 {
			t.Errorf("dark=%t: track %v on %v, contrast %.3f", dark, track, next.Surface, ratio)
		}
	}
}
