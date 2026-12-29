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

func recessedFeedbackControl() {
	segmented.Segmented(ui.NewSignal("a"), []segmented.SegmentOption{
		{ID: "a", Label: "One"},
		{ID: "b", Label: "Plain"},
		{ID: "c", Label: "Menu", MenuOpen: ui.NewSignal(false), MenuLabel: "More", RenderMenu: func(*ui.MenuParts) {}},
	}, segmented.Options{Recessed: true})
}

func TestRecessedSegmentFeedback(t *testing.T) {
	for _, host := range []string{"card", "row", "nested"} {
		t.Run(host, func(t *testing.T) {
			row := func(sc *settings.Scope) {
				sc.Row(settings.RowOptions{Title: prop.Str("Choice")}, recessedFeedbackControl)
			}
			h := testkit.New(t, func() {
				switch host {
				case "row":
					settings.Section(settings.SectionOptions{}, row)
				case "nested":
					ui.Column().Style(s.Width(s.Fill), s.Background(theme.Color(func(tok *theme.Tokens) s.Color { return tok.Surface.Inset }))).Children(func() {
						settings.Nested(row)
					})
				default:
					ui.Column().Style(s.Width(s.Fill), s.Background(s.Palette.Surface)).Children(recessedFeedbackControl)
				}
			}, testkit.WithSize(520, 160), testkit.WithAppearanceOptions(theme.AppearanceOptions{}), testkit.WithReduceMotion(true))
			for _, opts := range []theme.AppearanceOptions{
				{Mode: theme.AppearanceLight},
				{Mode: theme.AppearanceLight, LightPreset: theme.PresetMistSlate},
				{Mode: theme.AppearanceDark},
				{Mode: theme.AppearanceDark, DarkPreset: theme.PresetQuietNoir},
				{Mode: theme.AppearanceBlack},
			} {
				h.SetAppearanceOptions(opts)
				tok := h.Tokens().Peek()
				labels := []string{"Plain", "Menu"}
				for i, label := range labels {
					r := h.MustAccessByRole(ui.RoleRadio, label).Bounds
					sibling := h.MustAccessByRole(ui.RoleRadio, labels[1-i]).Bounds
					sample := func(b ui.Rect) s.Color {
						p := h.Image().RGBAAt(int(b.Center().X), int(b.Y+4))
						return s.RGB(p.R, p.G, p.B)
					}
					h.MoveTo(r.Center())
					h.Frame()
					track, hover := sample(sibling), sample(r)
					h.Press(r.Center(), 0)
					press := sample(r)
					h.Release(ui.Point{X: 4, Y: 145})
					h.Frame()
					if opts.Mode == theme.AppearanceBlack {
						if hover != tok.Surface.Hover || press != tok.Surface.Pressed {
							t.Errorf("%s: black feedback changed to %v, %v", label, hover, press)
						}
						continue
					}
					a, b, c := theme.RelativeLuminance(track), theme.RelativeLuminance(hover), theme.RelativeLuminance(press)
					if opts.Mode == theme.AppearanceLight {
						a, c = c, a
					}
					// Keep at least four fifths of the default track's contrast gain.
					clear := func(fill, ref s.Color) bool {
						return theme.ContrastRatio(track, fill)-1 >= .8*(theme.ContrastRatio(tok.Surface.Base, ref)-1)
					}
					if !(a < b && b < c) || !clear(hover, tok.Surface.Hover) || !clear(press, tok.Surface.Pressed) {
						t.Errorf("%s %s: track %v, hover %v, pressed %v", tok.Preset, label, track, hover, press)
					}
				}
			}
		})
	}
}

func TestRecessedTrackUsesAppearanceDepth(t *testing.T) {
	for _, dark := range []bool{false, true} {
		native := theme.Theme(dark)
		native.Surface = s.RGB(153, 153, 153)
		var group ui.Element
		h := testkit.New(t, func() {
			ui.Themed(ui.NewSignal(native)).Style(s.Background(s.Palette.Surface)).Children(func() {
				group = segmented.Segmented(ui.NewSignal("a"), []segmented.SegmentOption{
					{ID: "a", Label: "One"}, {ID: "b", Label: "Two"},
				}, segmented.Options{Recessed: true})
			})
		}, testkit.WithSize(360, 100))
		r := group.Bounds()
		p := h.Image().RGBAAt(int(r.X+r.W*.75), int(r.Y+8))
		alpha := uint8(12)
		if dark {
			alpha = 92
		}
		if want := theme.Composite(theme.WithAlpha8(s.RGB(0, 0, 0), alpha), native.Surface); s.RGB(p.R, p.G, p.B) != want {
			t.Errorf("dark=%t: track %v, want %v", dark, p, want)
		}
	}
}

func TestRecessedHoverInkOnTintedCards(t *testing.T) {
	tone := ui.NewSignal(settings.ToneNeutral)
	h := testkit.New(t, func() {
		settings.Section(settings.SectionOptions{Tone: tone.Get}, func(sc *settings.Scope) {
			sc.Row(settings.RowOptions{Title: prop.Str("Choice")}, recessedFeedbackControl)
		})
	}, testkit.WithSize(520, 160), testkit.WithAppearanceOptions(theme.AppearanceOptions{}), testkit.WithReduceMotion(true))
	for _, opts := range []theme.AppearanceOptions{
		{Mode: theme.AppearanceLight},
		{Mode: theme.AppearanceLight, LightPreset: theme.PresetMistSlate},
		{Mode: theme.AppearanceDark},
		{Mode: theme.AppearanceBlack},
	} {
		h.SetAppearanceOptions(opts)
		tok := h.Tokens().Peek()
		ink := tok.Text.Primary
		if opts.Mode == theme.AppearanceBlack {
			ink = tok.Text.Secondary
		}
		for _, tt := range []settings.Tone{settings.ToneNeutral, settings.ToneAccent, settings.ToneWarning, settings.ToneDanger} {
			tone.Set(tt)
			h.Frame()
			for _, label := range []string{"Plain", "Menu"} {
				r := h.MustAccessByRole(ui.RoleRadio, label).Bounds
				h.MoveTo(r.Center())
				h.Frame()
				img := h.Image()
				fill := img.RGBAAt(int(r.Center().X), int(r.Y+4))
				ratio := testkit.PeakContrast(img, r, fill)
				t.Logf("%s %s tone %d %s contrast %.3f", opts.Mode, tok.Preset, tt, label, ratio)
				if testkit.CountColorIn(img, r, ink, 2) == 0 || ratio < theme.ContrastNormalText {
					t.Errorf("%s %s tone %d %s: want hover ink %v on %v, measured contrast %.3f", opts.Mode, tok.Preset, tt, label, ink, fill, ratio)
				}
			}
		}
	}
}
