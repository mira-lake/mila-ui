package diffviewer_test

import (
	"fmt"
	"testing"

	st "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/ui/diffviewer"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestDiffViewerGutterAndOpenStatisticsContrast(t *testing.T) {
	for _, opts := range contrastAppearances() {
		app := theme.NewAppearance(opts)
		tok := app.Tokens()
		t.Run(fmt.Sprintf("%s/%s", opts.Mode, opts.LightPreset), func(t *testing.T) {
			d := editor.DiffState{
				Old:    editor.NewBuffer("package example\nvar total = 10\n"),
				New:    editor.NewBuffer("package example\nvar total = 155\n"),
				Layout: editor.DiffSplit,
			}
			tt := tester(t, func() {
				theme.AdoptAppearance(app)
				diffviewer.DiffViewer(&d, diffviewer.Options{HideHeader: true, HideStatus: true, Height: 96})
			}, 440, 110)
			img := tt.Image()
			for _, entry := range []struct {
				x   int
				ink st.Color
			}{{8, d.Theme.Deleted}, {228, d.Theme.Added}} {
				p := img.RGBAAt(entry.x, 30)
				bg := st.RGB(p.R, p.G, p.B)
				if ratio := theme.ContrastRatio(entry.ink, bg); ratio < theme.ContrastNormalText {
					t.Errorf("diff gutter ink %v on %v has contrast %.4f", entry.ink, bg, ratio)
				}
			}
			for _, host := range []st.Color{tok.Surface.Canvas, tok.Surface.Base, theme.Composite(tok.Surface.Overlay, tok.Surface.Canvas)} {
				stats := diffviewer.DiffCounts{Added: 888, Deleted: 444, Status: diffviewer.StatsPartial}
				snapshot := ui.NewSignal(stats)
				tt := tester(t, func() {
					theme.AdoptAppearance(app)
					ui.Column().Style(st.Size(st.Fill)).Style(st.Background(host)).Style(st.Padding(14)).Children(func() {
						diffviewer.DiffStats(snapshot.Get, diffviewer.DiffStatsOptions{Label: prop.Str("Changes"), Variant: diffviewer.StatsCompact})
					})
				}, 300, 150)
				tt.SetLocale("en")
				tt.SetScale(3)
				if err := tt.Click("Changes"); err != nil {
					t.Fatal(err)
				}
				r, ok := tt.AccessByRole(ui.RoleButton, "Changes")
				if !ok || !r.Expanded {
					t.Fatal("statistics did not open")
				}
				p := tt.Image().RGBAAt(int(3*(r.Bounds.X+2)), int(3*(r.Bounds.Y+r.Bounds.H/2)))
				bg := st.RGB(p.R, p.G, p.B)
				for _, label := range []string{"≥", "+888", "−444"} {
					checkTextContrast(t, tt, label, bg)
				}
				stats.Added = 0
				snapshot.Set(stats)
				tt.Frame()
				checkTextContrast(t, tt, "+0", bg)
			}
		})
	}
}

func contrastAppearances() []theme.AppearanceOptions {
	options := []theme.AppearanceOptions{{Mode: theme.AppearanceBlack}}
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark} {
		for _, preset := range theme.PresetsFor(mode) {
			options = append(options, theme.AppearanceOptions{Mode: mode, LightPreset: preset.ID, DarkPreset: preset.ID})
		}
	}
	return options
}

func checkTextContrast(t *testing.T, tt *ui.Tester, label string, bg st.Color) {
	t.Helper()
	r, ok := tt.Find(label)
	if !ok || r.W <= 0 || r.H <= 0 {
		t.Fatalf("missing text %q", label)
	}
	img := tt.Image()
	peak := 1.0
	for y := int(3*r.Y) + 1; y < int(3*(r.Y+r.H))-1; y++ {
		for x := int(3*r.X) + 1; x < int(3*(r.X+r.W))-1; x++ {
			p := img.RGBAAt(x, y)
			peak = max(peak, theme.ContrastRatio(st.RGB(p.R, p.G, p.B), bg))
		}
	}
	if peak < theme.ContrastNormalText {
		t.Errorf("%q strongest text pixel contrast = %.4f, want at least %.1f (background %v)", label, peak, theme.ContrastNormalText, bg)
	}
}
